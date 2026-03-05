import http from 'k6/http';
import { check, fail, sleep } from 'k6';
import exec from 'k6/execution';
import { Counter, Rate } from 'k6/metrics';

const baseURL = __ENV.BASE_URL || 'http://localhost:8080';
const thinkTime = Number(__ENV.THINK_TIME || '0.05');
const writeRatio = clamp(Number(__ENV.WRITE_RATIO || '0.20'), 0, 1);
const allow429 = (__ENV.ALLOW_429 || 'false').toLowerCase() === 'true';
const requestTimeout = __ENV.HTTP_TIMEOUT || '30s';
const setupTimeout = __ENV.SETUP_TIMEOUT || '15m';
const rampUpDuration = __ENV.RAMP_UP || '2m';
const steadyDuration = __ENV.STEADY || '5m';
const rampDownDuration = __ENV.RAMP_DOWN || '2m';

const autoUser = (__ENV.STRESS_AUTO_USER || 'true').toLowerCase() === 'true';
const autoPassword = __ENV.STRESS_AUTO_PASSWORD || 'Password123!';
const setupUsername = __ENV.STRESS_USERNAME || '';
const setupPassword = __ENV.STRESS_PASSWORD || '';
const targetVUs = envPositiveInt('TARGET_VUS', 100);
const setupUserPool = envPositiveInt(
  'STRESS_USER_POOL',
  setupUsername && setupPassword ? 1 : Math.min(targetVUs, 200),
);
const setupPostPool = envPositiveInt(
  'STRESS_POST_POOL',
  Math.max(64, Math.min(setupUserPool * 2, 1000)),
);
const maxDuplicateVoteConflict = envNonNegativeInt('MAX_DUPLICATE_VOTE_CONFLICT', 0);

const unexpectedStatusTotal = new Counter('unexpected_status_total');
const throttledStatusTotal = new Counter('throttled_status_total');
const duplicateVoteConflictTotal = new Counter('duplicate_vote_conflict_total');
const businessSuccessRate = new Rate('business_success_rate');
const voteStateByActorAndPost = {};
const responseCallbackCache = {};

export const options = {
  // Drop high-cardinality URL tags to avoid k6-side memory pressure.
  systemTags: ['status', 'method', 'name', 'group', 'check', 'error', 'error_code', 'scenario', 'expected_response'],
  setupTimeout,
  stages: [
    { duration: rampUpDuration, target: targetVUs },
    { duration: steadyDuration, target: targetVUs },
    { duration: rampDownDuration, target: 0 },
  ],
  thresholds: {
    checks: ['rate>0.99'],
    business_success_rate: ['rate>0.99'],
    http_req_failed: ['rate<0.01'],
    duplicate_vote_conflict_total: [`count<=${maxDuplicateVoteConflict}`],
    'http_req_duration{flow:read}': ['p(95)<1200', 'p(99)<2500'],
    'http_req_duration{flow:write}': ['p(95)<2500', 'p(99)<5000'],
  },
};

function clamp(value, min, max) {
  if (!Number.isFinite(value)) {
    return min;
  }
  return Math.min(max, Math.max(min, value));
}

function envPositiveInt(name, fallback) {
  const raw = __ENV[name];
  if (!raw) {
    return fallback;
  }
  const value = Number(raw);
  if (!Number.isFinite(value) || value <= 0) {
    return fallback;
  }
  return Math.floor(value);
}

function envNonNegativeInt(name, fallback) {
  const raw = __ENV[name];
  if (!raw) {
    return fallback;
  }
  const value = Number(raw);
  if (!Number.isFinite(value) || value < 0) {
    return fallback;
  }
  return Math.floor(value);
}

function getResponseCallback(expected) {
  const statuses = Array.isArray(expected) ? [...expected] : [200];
  if (allow429 && !statuses.includes(429)) {
    statuses.push(429);
  }
  statuses.sort((a, b) => a - b);
  const key = statuses.join(',');
  if (!responseCallbackCache[key]) {
    responseCallbackCache[key] = http.expectedStatuses(...statuses);
  }
  return responseCallbackCache[key];
}

function randomSuffix() {
  const left = (Date.now() % 1679616).toString(36);
  const right = Math.floor(Math.random() * 1679616).toString(36).padStart(4, '0');
  return `${left}${right}`.slice(0, 8);
}

function randomCommunityName(prefix = 'k6c') {
  // Backend community name limit: 3-21 chars, lower-case/number/underscore/hyphen.
  const base = `${prefix}_${randomSuffix()}`.toLowerCase();
  return base.length <= 21 ? base : base.slice(0, 21);
}

function asJSON(res) {
  try {
    return JSON.parse(res.body || '{}');
  } catch (_) {
    return {};
  }
}

function dataID(res) {
  return Number(asJSON(res)?.data?.id || 0);
}

function request(method, path, cfg = {}) {
  const {
    token = '',
    jsonBody,
    expected = [200],
    endpoint = `${method} ${path}`,
    flow = 'unknown',
    accept = null,
  } = cfg;

  const headers = {};
  let body = null;
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  if (jsonBody !== undefined) {
    headers['Content-Type'] = 'application/json';
    body = JSON.stringify(jsonBody);
  }

  const tags = { endpoint, flow, name: endpoint };
  const res = http.request(method, `${baseURL}${path}`, body, {
    headers,
    tags,
    timeout: requestTimeout,
    responseCallback: getResponseCallback(expected),
  });
  const throttled = res.status === 429;
  if (throttled) {
    throttledStatusTotal.add(1, tags);
  }

  const acceptedByRule = typeof accept === 'function' ? Boolean(accept(res, tags)) : false;
  const ok = expected.includes(res.status) || (allow429 && throttled) || acceptedByRule;
  check(res, {
    [`${endpoint} status ok`]: () => ok,
  });
  businessSuccessRate.add(ok ? 1 : 0, tags);

  if (!ok) {
    unexpectedStatusTotal.add(1, { ...tags, status: String(res.status) });
  }
  return res;
}

function login(username, password) {
  const res = request('POST', '/api/v1/auth/login', {
    jsonBody: { username, password },
    expected: [200],
    endpoint: 'POST /api/v1/auth/login',
    flow: 'setup',
  });
  if (res.status !== 200) {
    return { token: '', refreshToken: '' };
  }

  const body = asJSON(res);
  return {
    token: String(body?.data?.access_token || ''),
    refreshToken: String(body?.data?.refresh_token || ''),
  };
}

function registerAndLogin(prefix) {
  for (let i = 0; i < 8; i += 1) {
    const username = `${prefix}_${randomSuffix()}`;
    const password = autoPassword;

    const register = request('POST', '/api/v1/auth/register', {
      jsonBody: {
        username,
        email: `${username}@k6.local`,
        password,
      },
      expected: [201],
      endpoint: 'POST /api/v1/auth/register',
      flow: 'setup',
    });

    if (register.status !== 201) {
      continue;
    }

    const logged = login(username, password);
    if (logged.token) {
      return {
        username,
        password,
        token: logged.token,
        refreshToken: logged.refreshToken,
      };
    }
  }
  fail(`failed to auto register/login stress user for prefix=${prefix}`);
  return { username: '', password: '', token: '', refreshToken: '' };
}

function resolveUsers() {
  const users = [];

  if (setupUsername && setupPassword) {
    const logged = login(setupUsername, setupPassword);
    if (!logged.token) {
      fail(`failed to login with STRESS_USERNAME=${setupUsername}`);
    }
    users.push({
      username: setupUsername,
      password: setupPassword,
      token: logged.token,
      refreshToken: logged.refreshToken,
    });

    if (setupUserPool <= 1) {
      return users;
    }
    if (!autoUser) {
      fail('STRESS_USER_POOL>1 requires STRESS_AUTO_USER=true when STRESS_USERNAME/STRESS_PASSWORD are provided');
    }
  }

  if (!autoUser && users.length === 0) {
    fail('STRESS_AUTO_USER=false but STRESS_USERNAME/STRESS_PASSWORD not provided');
  }

  for (let i = users.length; i < setupUserPool; i += 1) {
    users.push(registerAndLogin(`k6stress${i.toString(36)}`));
  }

  if (users.length === 0) {
    fail('no stress users available');
  }
  return users;
}

function ensureSeedCommunityAndPosts(users) {
  const fromEnvPostID = Number(__ENV.STRESS_POST_ID || '0');
  if (fromEnvPostID > 0) {
    const verify = request('GET', `/api/v1/posts/${fromEnvPostID}`, {
      expected: [200],
      endpoint: 'GET /api/v1/posts/:id',
      flow: 'setup',
    });
    if (verify.status !== 200) {
      fail(`STRESS_POST_ID=${fromEnvPostID} is not accessible`);
    }
    return {
      communityID: 0,
      postID: fromEnvPostID,
      posts: [{ id: fromEnvPostID, ownerIndex: -1 }],
    };
  }

  const bootstrapOwner = users[0];
  const communityName = randomCommunityName('k6stress');
  const community = request('POST', '/api/v1/communities', {
    token: bootstrapOwner.token,
    jsonBody: {
      name: communityName,
      title: 'k6 stress community',
      description: 'k6 stress seed community',
    },
    expected: [201],
    endpoint: 'POST /api/v1/communities',
    flow: 'setup',
  });
  if (community.status !== 201) {
    fail('failed to create seed community');
  }
  const communityID = dataID(community);
  if (communityID <= 0) {
    fail('seed community id is empty');
  }

  const posts = [];
  for (let i = 0; i < setupPostPool; i += 1) {
    const ownerIndex = i % users.length;
    const postOwner = users[ownerIndex];
    const post = request('POST', '/api/v1/posts', {
      token: postOwner.token,
      jsonBody: {
        title: `k6 stress post ${i}_${randomSuffix()}`,
        community_id: communityID,
        content_blocks: [{ type: 'text', content: `k6 stress seed post content ${i}` }],
      },
      expected: [201],
      endpoint: 'POST /api/v1/posts',
      flow: 'setup',
    });
    if (post.status !== 201) {
      fail(`failed to create seed post at index=${i}`);
    }
    const postID = dataID(post);
    if (postID <= 0) {
      fail(`seed post id is empty at index=${i}`);
    }
    posts.push({ id: postID, ownerIndex });
  }

  if (posts.length === 0) {
    fail('no seed posts created');
  }

  return {
    communityID,
    postID: posts[0].id,
    posts,
  };
}

export function setup() {
  const users = resolveUsers();
  const seed = ensureSeedCommunityAndPosts(users);
  return {
    users,
    seed,
  };
}

const readActions = [
  { path: '/health', endpoint: 'GET /health' },
  { path: '/readyz', endpoint: 'GET /readyz' },
  { path: '/api/v1/posts?limit=20', endpoint: 'GET /api/v1/posts' },
  { path: '/api/v1/communities?limit=20', endpoint: 'GET /api/v1/communities' },
  { path: '/api/v1/tags/popular', endpoint: 'GET /api/v1/tags/popular' },
];

function pickActor(data) {
  const users = data?.users || [];
  if (!Array.isArray(users) || users.length === 0) {
    fail('no users in setup data');
  }
  const actorIndex = (exec.vu.idInTest - 1) % users.length;
  return { actor: users[actorIndex], actorIndex };
}

function pickPost(seed, actorIndex) {
  const posts = seed?.posts || [];
  if (!Array.isArray(posts) || posts.length === 0) {
    const postID = Number(seed?.postID || 0);
    if (postID <= 0) {
      fail('no seed posts available');
    }
    return { id: postID, ownerIndex: -1 };
  }

  const start = (exec.vu.iterationInScenario + exec.vu.idInTest) % posts.length;
  for (let i = 0; i < posts.length; i += 1) {
    const candidate = posts[(start + i) % posts.length];
    if (posts.length === 1 || candidate.ownerIndex !== actorIndex) {
      return candidate;
    }
  }
  return posts[start];
}

function nextVoteType(actorIndex, postID) {
  const key = `${actorIndex}:${postID}`;
  const prev = voteStateByActorAndPost[key] || 0;
  let next = 1;

  if (prev === 1) {
    next = Math.random() < 0.20 ? 0 : -1;
  } else if (prev === -1) {
    next = Math.random() < 0.20 ? 0 : 1;
  } else {
    next = Math.random() < 0.5 ? 1 : -1;
  }

  voteStateByActorAndPost[key] = next;
  return next;
}

function isDuplicateVoteValidation(res) {
  if (res.status !== 400) {
    return false;
  }
  const body = asJSON(res);
  const code = String(body?.error?.code || '');
  const message = String(body?.error?.message || body?.message || '').toLowerCase();
  return code === 'VALIDATION_ERROR' && (message.includes('相同类型') || message.includes('same'));
}

function runReadFlow(data) {
  const action = readActions[Math.floor(Math.random() * readActions.length)];
  request('GET', action.path, {
    expected: [200],
    endpoint: action.endpoint,
    flow: 'read',
  });

  const post = pickPost(data?.seed || {}, -1);
  if (post.id > 0) {
    request('GET', `/api/v1/posts/${post.id}`, {
      expected: [200],
      endpoint: 'GET /api/v1/posts/:id',
      flow: 'read',
    });
  }
}

function runWriteFlow(data) {
  const { actor, actorIndex } = pickActor(data);
  const post = pickPost(data?.seed || {}, actorIndex);
  const token = String(actor?.token || '');
  const postID = Number(post?.id || 0);
  if (!token || postID <= 0) {
    fail('write flow missing token or seed post');
  }

  const voteType = nextVoteType(actorIndex, postID);
  request('POST', `/api/v1/posts/${postID}/vote`, {
    token,
    jsonBody: { vote_type: voteType },
    expected: [200, 409],
    endpoint: 'POST /api/v1/posts/:id/vote',
    flow: 'write',
    accept: (res, tags) => {
      if (!isDuplicateVoteValidation(res)) {
        return false;
      }
      duplicateVoteConflictTotal.add(1, tags);
      return true;
    },
  });

  const comment = request('POST', `/api/v1/posts/${postID}/comments`, {
    token,
    jsonBody: { content: `k6 stress comment ${randomSuffix()}` },
    expected: [201],
    endpoint: 'POST /api/v1/posts/:id/comments',
    flow: 'write',
  });
  if (comment.status !== 201) {
    return;
  }

  const commentID = dataID(comment);
  if (commentID <= 0) {
    fail('created comment id is empty');
  }

  request('PUT', `/api/v1/comments/${commentID}`, {
    token,
    jsonBody: { content: `k6 stress comment updated ${randomSuffix()}` },
    expected: [200],
    endpoint: 'PUT /api/v1/comments/:id',
    flow: 'write',
  });

  request('DELETE', `/api/v1/comments/${commentID}`, {
    token,
    expected: [200, 204],
    endpoint: 'DELETE /api/v1/comments/:id',
    flow: 'write',
  });
}

export default function (data) {
  if (Math.random() < writeRatio) {
    runWriteFlow(data);
  } else {
    runReadFlow(data);
  }
  sleep(thinkTime);
}
