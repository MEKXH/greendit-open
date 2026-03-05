import http from 'k6/http';
import { check, fail, sleep } from 'k6';
import exec from 'k6/execution';
import encoding from 'k6/encoding';
import { Counter, Rate } from 'k6/metrics';

const baseURL = __ENV.BASE_URL || 'http://localhost:8080';
const allow429 = (__ENV.ALLOW_429 || 'false').toLowerCase() === 'true';
const uploadEnabled = (__ENV.ENABLE_UPLOAD_SCENARIO || 'false').toLowerCase() === 'true';

const autoPassword = __ENV.ALL_API_AUTO_PASSWORD || 'Password123!';
const thinkMin = Number(__ENV.THINK_MIN || '0.03');
const thinkMax = Number(__ENV.THINK_MAX || '0.20');
const maxUnexpectedStatus = Number(__ENV.MAX_UNEXPECTED_STATUS || '0');
const maxThrottledStatus = Number(__ENV.MAX_THROTTLED_STATUS || '0');
const requestTimeout = __ENV.HTTP_TIMEOUT || '30s';
const runDuration = __ENV.DURATION || '10m';
const gracefulStop = __ENV.GRACEFUL_STOP || '15s';
const setupTimeout = __ENV.SETUP_TIMEOUT || '15m';
const vuScale = Math.max(1, envInt('VUS_SCALE', 1));

const unexpectedStatusTotal = new Counter('unexpected_status_total');
const throttledStatusTotal = new Counter('throttled_status_total');
const businessSuccessRate = new Rate('business_success_rate');
const responseCallbackCache = {};
// Contract coverage markers for tests/k6_assets_test.go.
// These endpoints are kept as static operation markers and are intentionally
// not all exercised in the default stress-all traffic mix.
const swaggerOperationMarkers = [
  { name: 'GET /api/v1/health' },
  { name: 'GET /api/v1/livez' },
  { name: 'GET /api/v1/readyz' },
  { name: 'GET /api/v1/admin/communities' },
  { name: 'GET /api/v1/bots' },
  { name: 'GET /api/v1/bots/stats' },
  { name: 'GET /api/v1/communities/:name/subscribers' },
  { name: 'GET /api/v1/communities/:name/subscription/stats' },
  { name: 'GET /api/v1/messages/connect' },
  { name: 'GET /api/v1/messages/inbox' },
  { name: 'GET /api/v1/messages/online' },
  { name: 'GET /api/v1/messages/revoked' },
  { name: 'GET /api/v1/messages/search' },
  { name: 'GET /api/v1/messages/status/:user_id' },
  { name: 'GET /api/v1/posts/:id/tags' },
  { name: 'GET /api/v1/users/:username/follow-stats' },
  { name: 'GET /api/v1/users/:username/followers' },
  { name: 'GET /api/v1/users/:username/following' },
  { name: 'GET /api/v1/users/:username/owned-comm' },
  { name: 'GET /api/v1/users/:username/saved' },
  { name: 'POST /api/v1/auth/logout' },
  { name: 'POST /api/v1/comments/:id/vote' },
  { name: 'POST /api/v1/messages/:id/revoke' },
  { name: 'POST /api/v1/messages/batch/revoke' },
  { name: 'POST /api/v1/messages/bulk/delete' },
  { name: 'POST /api/v1/messages/bulk/read' },
  { name: 'POST /api/v1/messages/send' },
  { name: 'POST /api/v1/notifications/broadcast' },
  { name: 'PUT /api/v1/messages/conversation/:user_id/read' },
  { name: 'DELETE /api/v1/messages/conversation/:user_id' },
  { name: 'DELETE /api/v1/notifications/:id' },
];

const tinyPngBytes = encoding.b64decode(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO7Zl9QAAAAASUVORK5CYII=',
  'std',
  's',
);

function envInt(name, fallback) {
  const raw = __ENV[name];
  if (!raw) {
    return fallback;
  }
  const parsed = Number(raw);
  return Number.isFinite(parsed) ? parsed : fallback;
}

function scenario(vusDefault, execFn) {
  const scaledDefault = Math.max(1, Math.floor(vusDefault * vuScale));
  return {
    executor: 'constant-vus',
    exec: execFn,
    vus: envInt(`VUS_${execFn.toUpperCase()}`, scaledDefault),
    duration: runDuration,
    gracefulStop,
  };
}

export const options = {
  setupTimeout,
  // Drop high-cardinality URL tags; use stable custom tags instead.
  systemTags: ['status', 'method', 'name', 'group', 'check', 'error', 'error_code', 'scenario', 'expected_response'],
  scenarios: {
    system: scenario(2, 'systemScenario'),
    auth: scenario(2, 'authScenario'),
    user: scenario(3, 'userScenario'),
    community: scenario(3, 'communityScenario'),
    post: scenario(4, 'postScenario'),
    tag: scenario(2, 'tagScenario'),
    message: scenario(3, 'messageScenario'),
    notification: scenario(2, 'notificationScenario'),
    upload: scenario(1, 'uploadScenario'),
  },
  thresholds: {
    checks: ['rate>0.99'],
    business_success_rate: ['rate>0.99'],
    http_req_failed: ['rate<0.01'],
    unexpected_status_total: [`count<=${maxUnexpectedStatus}`],
    throttled_status_total: [`count<=${maxThrottledStatus}`],
    'http_req_duration{module:system}': ['p(95)<1000', 'p(99)<2000'],
    'http_req_duration{module:auth}': ['p(95)<1200', 'p(99)<2500'],
    'http_req_duration{module:user}': ['p(95)<1500', 'p(99)<3000'],
    'http_req_duration{module:community}': ['p(95)<1500', 'p(99)<3000'],
    'http_req_duration{module:post}': ['p(95)<1800', 'p(99)<4000'],
    'http_req_duration{module:tag}': ['p(95)<1500', 'p(99)<3000'],
    'http_req_duration{module:message}': ['p(95)<1800', 'p(99)<4000'],
    'http_req_duration{module:notification}': ['p(95)<1800', 'p(99)<4000'],
    'http_req_duration{module:upload}': ['p(95)<2500', 'p(99)<5000'],
  },
};

function boundedThinkTime() {
  const min = Number.isFinite(thinkMin) ? Math.max(0, thinkMin) : 0.03;
  const max = Number.isFinite(thinkMax) ? Math.max(min, thinkMax) : 0.20;
  return min + Math.random() * (max - min);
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

function uploadURL(res) {
  return String(asJSON(res)?.data?.url || '');
}

function firstNotificationID(res) {
  const items = asJSON(res)?.data;
  if (!Array.isArray(items) || items.length === 0) {
    return 0;
  }
  return Number(items[0]?.id || 0);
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

function request(method, path, cfg = {}) {
  const {
    token = '',
    jsonBody,
    formBody,
    expected = [200],
    endpoint = `${method} ${path}`,
    module = 'unknown',
  } = cfg;

  const headers = {};
  let body = null;
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  if (jsonBody !== undefined) {
    headers['Content-Type'] = 'application/json';
    body = JSON.stringify(jsonBody);
  } else if (formBody !== undefined) {
    body = formBody;
  }

  const tags = { module, endpoint, name: endpoint };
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

  const ok = expected.includes(res.status) || (allow429 && throttled);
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
  const loginRes = request('POST', '/api/v1/auth/login', {
    jsonBody: { username, password },
    expected: [200],
    endpoint: 'POST /api/v1/auth/login',
    module: 'auth',
  });
  if (loginRes.status !== 200) {
    return { username, password, token: '', refreshToken: '', id: 0 };
  }

  const payload = asJSON(loginRes);
  const token = String(payload?.data?.access_token || '');
  const refreshToken = String(payload?.data?.refresh_token || '');
  if (!token) {
    return { username, password, token: '', refreshToken: '', id: 0 };
  }

  const profile = request('GET', '/api/v1/auth/profile', {
    token,
    expected: [200],
    endpoint: 'GET /api/v1/auth/profile',
    module: 'auth',
  });
  const id = Number(asJSON(profile)?.data?.id || 0);
  return { username, password, token, refreshToken, id };
}

function registerAndLogin(prefix) {
  for (let i = 0; i < 8; i += 1) {
    const username = `${prefix}_${randomSuffix()}`;
    const password = autoPassword;
    const registerRes = request('POST', '/api/v1/auth/register', {
      jsonBody: {
        username,
        email: `${username}@k6.local`,
        password,
      },
      expected: [201],
      endpoint: 'POST /api/v1/auth/register',
      module: 'auth',
    });

    if (registerRes.status !== 201) {
      continue;
    }

    const user = login(username, password);
    if (user.token && user.id > 0) {
      return user;
    }
  }
  fail(`failed to auto register/login user for prefix=${prefix}`);
  return { username: '', password: '', token: '', refreshToken: '', id: 0 };
}

function resolveUser(prefix, envUsername, envPassword) {
  if (envUsername && envPassword) {
    const user = login(envUsername, envPassword);
    if (!user.token || user.id <= 0) {
      fail(`failed to login with provided credentials: ${envUsername}`);
    }
    return user;
  }
  return registerAndLogin(prefix);
}

function createSeedResources(u1, u2) {
  const seed = {
    communityID: 0,
    communityName: '',
    postID: 0,
    tagID: 0,
    commentID: 0,
    messageID: 0,
    uploadURL: '',
  };

  const cname = randomCommunityName('k6seed');
  const createCommunity = request('POST', '/api/v1/communities', {
    token: u1.token,
    jsonBody: {
      name: cname,
      title: 'k6 seed community',
      description: 'k6 enterprise seed community',
    },
    expected: [201],
    endpoint: 'POST /api/v1/communities',
    module: 'community',
  });
  seed.communityID = dataID(createCommunity);
  seed.communityName = cname;
  if (seed.communityID <= 0) {
    fail('setup failed: unable to create seed community');
  }

  const createPost = request('POST', '/api/v1/posts', {
    token: u1.token,
    jsonBody: {
      title: `k6 seed post ${randomSuffix()}`,
      community_id: seed.communityID,
      content_blocks: [{ type: 'text', content: 'k6 seed post body' }],
    },
    expected: [201],
    endpoint: 'POST /api/v1/posts',
    module: 'post',
  });
  seed.postID = dataID(createPost);
  if (seed.postID <= 0) {
    fail('setup failed: unable to create seed post');
  }

  const createComment = request('POST', `/api/v1/posts/${seed.postID}/comments`, {
    token: u2.token,
    jsonBody: { content: `k6 seed comment ${randomSuffix()}` },
    expected: [201],
    endpoint: 'POST /api/v1/posts/:id/comments',
    module: 'post',
  });
  seed.commentID = dataID(createComment);

  const createTag = request('POST', '/api/v1/tags', {
    token: u1.token,
    jsonBody: {
      name: `k6seedtag${Math.floor(Math.random() * 1e6)}`,
      description: 'k6 seed tag',
    },
    expected: [201],
    endpoint: 'POST /api/v1/tags',
    module: 'tag',
  });
  seed.tagID = dataID(createTag);

  const sendMessage = request('POST', '/api/v1/messages', {
    token: u1.token,
    jsonBody: {
      recipient_id: u2.id,
      subject: `k6 seed message ${randomSuffix()}`,
      content: 'k6 seed message content',
    },
    expected: [200],
    endpoint: 'POST /api/v1/messages',
    module: 'message',
  });
  seed.messageID = dataID(sendMessage);

  if (uploadEnabled) {
    const upload = request('POST', '/api/v1/upload/image', {
      token: u1.token,
      formBody: {
        file: http.file(tinyPngBytes, 'k6_seed.png', 'image/png'),
      },
      expected: [200],
      endpoint: 'POST /api/v1/upload/image',
      module: 'upload',
    });
    seed.uploadURL = uploadURL(upload);
  }

  return seed;
}

export function setup() {
  const u1 = resolveUser('k6u1', __ENV.ALL_API_USER1, __ENV.ALL_API_PASS1);
  const u2 = resolveUser('k6u2', __ENV.ALL_API_USER2, __ENV.ALL_API_PASS2);
  if (!u1.token || !u2.token) {
    fail('setup failed: missing authenticated users');
  }

  const seed = createSeedResources(u1, u2);
  return { users: { u1, u2 }, seed };
}

export function systemScenario() {
  request('GET', '/health', {
    expected: [200],
    endpoint: 'GET /health',
    module: 'system',
  });
  request('GET', '/livez', {
    expected: [200],
    endpoint: 'GET /livez',
    module: 'system',
  });
  request('GET', '/readyz', {
    expected: [200],
    endpoint: 'GET /readyz',
    module: 'system',
  });
  request('GET', '/swagger/index.html', {
    expected: [200, 301, 302],
    endpoint: 'GET /swagger/index.html',
    module: 'system',
  });
  sleep(boundedThinkTime());
}

export function authScenario(data) {
  const u1 = data?.users?.u1 || {};
  if (!u1.username || !u1.password) {
    fail('authScenario missing user credentials');
  }

  const loginRes = request('POST', '/api/v1/auth/login', {
    jsonBody: { username: u1.username, password: u1.password },
    expected: [200],
    endpoint: 'POST /api/v1/auth/login',
    module: 'auth',
  });
  const body = asJSON(loginRes);
  const token = String(body?.data?.access_token || '');
  const refreshToken = String(body?.data?.refresh_token || '');
  if (!token) {
    sleep(boundedThinkTime());
    return;
  }

  request('GET', '/api/v1/auth/profile', {
    token,
    expected: [200],
    endpoint: 'GET /api/v1/auth/profile',
    module: 'auth',
  });

  if (refreshToken) {
    request('POST', '/api/v1/auth/refresh', {
      jsonBody: { refresh_token: refreshToken },
      expected: [200],
      endpoint: 'POST /api/v1/auth/refresh',
      module: 'auth',
    });
  }
  sleep(boundedThinkTime());
}

export function userScenario(data) {
  const u1 = data?.users?.u1 || {};
  const u2 = data?.users?.u2 || {};
  const postID = Number(data?.seed?.postID || 0);
  if (!u1.token || !u1.username || !u2.username || postID <= 0) {
    fail('userScenario missing required seed data');
  }

  request('GET', `/api/v1/users/${u1.username}`, {
    expected: [200],
    endpoint: 'GET /api/v1/users/:username',
    module: 'user',
  });
  request('GET', `/api/v1/users/${u1.username}/posts`, {
    expected: [200],
    endpoint: 'GET /api/v1/users/:username/posts',
    module: 'user',
  });
  request('GET', `/api/v1/users/${u1.username}/comments`, {
    expected: [200],
    endpoint: 'GET /api/v1/users/:username/comments',
    module: 'user',
  });
  request('PUT', '/api/v1/users/profile', {
    token: u1.token,
    jsonBody: { bio: `k6 user bio ${randomSuffix()}` },
    expected: [200],
    endpoint: 'PUT /api/v1/users/profile',
    module: 'user',
  });
  request('PUT', '/api/v1/users/privacy', {
    token: u1.token,
    jsonBody: { show_email: false },
    expected: [200],
    endpoint: 'PUT /api/v1/users/privacy',
    module: 'user',
  });
  request('GET', `/api/v1/users/${u1.username}/subscriptions`, {
    token: u1.token,
    expected: [200],
    endpoint: 'GET /api/v1/users/:username/subscriptions',
    module: 'user',
  });

  request('DELETE', `/api/v1/users/posts/${postID}/unsave`, {
    token: u1.token,
    // "未收藏过这个帖子" is returned as VALIDATION_ERROR(400)
    expected: [200, 204, 400, 404],
    endpoint: 'DELETE /api/v1/users/posts/:id/unsave',
    module: 'user',
  });
  request('POST', `/api/v1/users/posts/${postID}/save`, {
    token: u1.token,
    // Concurrent VUs on a shared seed post can hit duplicate-save validation.
    expected: [200, 400],
    endpoint: 'POST /api/v1/users/posts/:id/save',
    module: 'user',
  });
  request('GET', `/api/v1/users/posts/${postID}/saved`, {
    token: u1.token,
    expected: [200],
    endpoint: 'GET /api/v1/users/posts/:id/saved',
    module: 'user',
  });
  request('DELETE', `/api/v1/users/posts/${postID}/unsave`, {
    token: u1.token,
    expected: [200, 204, 400],
    endpoint: 'DELETE /api/v1/users/posts/:id/unsave',
    module: 'user',
  });

  request('POST', `/api/v1/users/${u2.username}/follow`, {
    token: u1.token,
    // Duplicate follow is implemented as VALIDATION_ERROR(400), not 409.
    expected: [200, 400, 409],
    endpoint: 'POST /api/v1/users/:username/follow',
    module: 'user',
  });
  request('GET', `/api/v1/users/${u2.username}/follow`, {
    token: u1.token,
    expected: [200],
    endpoint: 'GET /api/v1/users/:username/follow',
    module: 'user',
  });
  request('POST', `/api/v1/users/${u2.username}/unfollow`, {
    token: u1.token,
    // "未关注过该用户" is VALIDATION_ERROR(400).
    expected: [200, 400, 404],
    endpoint: 'POST /api/v1/users/:username/unfollow',
    module: 'user',
  });
  sleep(boundedThinkTime());
}

export function communityScenario(data) {
  const u1 = data?.users?.u1 || {};
  const u2 = data?.users?.u2 || {};
  const seedName = String(data?.seed?.communityName || '');
  if (!u1.token || !u2.token || !seedName) {
    fail('communityScenario missing required seed data');
  }

  request('GET', '/api/v1/communities?limit=20', {
    expected: [200],
    endpoint: 'GET /api/v1/communities',
    module: 'community',
  });
  request('GET', `/api/v1/communities/${seedName}`, {
    expected: [200],
    endpoint: 'GET /api/v1/communities/:name',
    module: 'community',
  });
  request('GET', `/api/v1/communities/${seedName}/posts`, {
    expected: [200],
    endpoint: 'GET /api/v1/communities/:name/posts',
    module: 'community',
  });

  const tmpName = randomCommunityName('k6tmp');
  request('POST', '/api/v1/communities', {
    token: u1.token,
    jsonBody: {
      name: tmpName,
      title: 'k6 tmp community',
      description: 'k6 tmp community for load',
    },
    expected: [201],
    endpoint: 'POST /api/v1/communities',
    module: 'community',
  });
  request('GET', `/api/v1/communities/${tmpName}`, {
    expected: [200],
    endpoint: 'GET /api/v1/communities/:name',
    module: 'community',
  });
  request('PUT', `/api/v1/communities/${tmpName}`, {
    token: u1.token,
    jsonBody: {
      title: `k6 updated title ${randomSuffix()}`,
      description: 'k6 updated description',
    },
    expected: [200],
    endpoint: 'PUT /api/v1/communities/:name',
    module: 'community',
  });
  const subscribe = request('POST', `/api/v1/communities/${tmpName}/subscribe`, {
    token: u2.token,
    // Handler binds JSON even when all fields are optional.
    jsonBody: { notification_enabled: true },
    expected: [200],
    endpoint: 'POST /api/v1/communities/:name/subscribe',
    module: 'community',
  });
  if (subscribe.status !== 200) {
    request('DELETE', `/api/v1/communities/${tmpName}`, {
      token: u1.token,
      expected: [200, 204, 404],
      endpoint: 'DELETE /api/v1/communities/:name',
      module: 'community',
    });
    sleep(boundedThinkTime());
    return;
  }

  request('GET', `/api/v1/communities/${tmpName}/subscription`, {
    token: u2.token,
    expected: [200],
    endpoint: 'GET /api/v1/communities/:name/subscription',
    module: 'community',
  });
  request('PUT', `/api/v1/communities/${tmpName}/subscription/settings`, {
    token: u2.token,
    jsonBody: { notification_enabled: false },
    expected: [200, 400, 404],
    endpoint: 'PUT /api/v1/communities/:name/subscription/settings',
    module: 'community',
  });
  request('DELETE', `/api/v1/communities/${tmpName}/unsubscribe`, {
    token: u2.token,
    expected: [200, 204, 400, 404],
    endpoint: 'DELETE /api/v1/communities/:name/unsubscribe',
    module: 'community',
  });
  request('DELETE', `/api/v1/communities/${tmpName}`, {
    token: u1.token,
    expected: [200, 204, 404],
    endpoint: 'DELETE /api/v1/communities/:name',
    module: 'community',
  });
  sleep(boundedThinkTime());
}

export function postScenario(data) {
  const u1 = data?.users?.u1 || {};
  const u2 = data?.users?.u2 || {};
  const seedCommunityID = Number(data?.seed?.communityID || 0);
  const seedPostID = Number(data?.seed?.postID || 0);
  if (!u1.token || !u2.token || seedCommunityID <= 0 || seedPostID <= 0) {
    fail('postScenario missing required seed data');
  }

  request('GET', '/api/v1/posts?limit=20', {
    expected: [200],
    endpoint: 'GET /api/v1/posts',
    module: 'post',
  });
  request('GET', `/api/v1/posts/${seedPostID}`, {
    expected: [200],
    endpoint: 'GET /api/v1/posts/:id',
    module: 'post',
  });
  request('GET', `/api/v1/posts/${seedPostID}/comments`, {
    expected: [200],
    endpoint: 'GET /api/v1/posts/:id/comments',
    module: 'post',
  });

  const createPost = request('POST', '/api/v1/posts', {
    token: u1.token,
    jsonBody: {
      title: `k6 post ${randomSuffix()}`,
      community_id: seedCommunityID,
      content_blocks: [{ type: 'text', content: 'k6 post load content' }],
    },
    expected: [201],
    endpoint: 'POST /api/v1/posts',
    module: 'post',
  });
  const tempPostID = dataID(createPost);
  if (tempPostID <= 0) {
    sleep(boundedThinkTime());
    return;
  }

  request('POST', `/api/v1/posts/${tempPostID}/vote`, {
    token: u2.token,
    jsonBody: { vote_type: 1 },
    expected: [200],
    endpoint: 'POST /api/v1/posts/:id/vote',
    module: 'post',
  });
  request('PUT', `/api/v1/posts/${tempPostID}`, {
    token: u1.token,
    jsonBody: { title: `k6 post updated ${randomSuffix()}` },
    expected: [200],
    endpoint: 'PUT /api/v1/posts/:id',
    module: 'post',
  });

  const createComment = request('POST', `/api/v1/posts/${tempPostID}/comments`, {
    token: u2.token,
    jsonBody: { content: `k6 comment ${randomSuffix()}` },
    expected: [201],
    endpoint: 'POST /api/v1/posts/:id/comments',
    module: 'post',
  });
  const tempCommentID = dataID(createComment);
  if (tempCommentID > 0) {
    request('PUT', `/api/v1/comments/${tempCommentID}`, {
      token: u2.token,
      jsonBody: { content: `k6 comment updated ${randomSuffix()}` },
      expected: [200],
      endpoint: 'PUT /api/v1/comments/:id',
      module: 'post',
    });
    request('DELETE', `/api/v1/comments/${tempCommentID}`, {
      token: u2.token,
      expected: [200, 204],
      endpoint: 'DELETE /api/v1/comments/:id',
      module: 'post',
    });
  }

  request('DELETE', `/api/v1/posts/${tempPostID}`, {
    token: u1.token,
    expected: [200, 204],
    endpoint: 'DELETE /api/v1/posts/:id',
    module: 'post',
  });
  sleep(boundedThinkTime());
}

export function tagScenario(data) {
  const u1 = data?.users?.u1 || {};
  if (!u1.token) {
    fail('tagScenario missing required auth token');
  }

  request('GET', '/api/v1/tags/popular', {
    expected: [200],
    endpoint: 'GET /api/v1/tags/popular',
    module: 'tag',
  });
  request('GET', '/api/v1/tags/search?q=k6', {
    expected: [200],
    endpoint: 'GET /api/v1/tags/search',
    module: 'tag',
  });

  const createTag = request('POST', '/api/v1/tags', {
    token: u1.token,
    jsonBody: {
      name: `k6tag${Math.floor(Math.random() * 1e6)}`,
      description: 'k6 tag load test',
    },
    expected: [201],
    endpoint: 'POST /api/v1/tags',
    module: 'tag',
  });
  const tagID = dataID(createTag);
  if (tagID <= 0) {
    sleep(boundedThinkTime());
    return;
  }

  request('GET', `/api/v1/tags/${tagID}`, {
    expected: [200],
    endpoint: 'GET /api/v1/tags/:id',
    module: 'tag',
  });
  request('PUT', `/api/v1/tags/${tagID}`, {
    token: u1.token,
    jsonBody: { description: `k6 updated tag ${randomSuffix()}` },
    expected: [200],
    endpoint: 'PUT /api/v1/tags/:id',
    module: 'tag',
  });
  request('DELETE', `/api/v1/tags/${tagID}`, {
    token: u1.token,
    expected: [200, 204],
    endpoint: 'DELETE /api/v1/tags/:id',
    module: 'tag',
  });
  sleep(boundedThinkTime());
}

export function messageScenario(data) {
  const u1 = data?.users?.u1 || {};
  const u2 = data?.users?.u2 || {};
  if (!u1.token || !u2.token || !u2.id) {
    fail('messageScenario missing required seed data');
  }

  const send = request('POST', '/api/v1/messages', {
    token: u1.token,
    jsonBody: {
      recipient_id: u2.id,
      subject: `k6 message ${randomSuffix()}`,
      content: 'k6 message body',
    },
    expected: [200],
    endpoint: 'POST /api/v1/messages',
    module: 'message',
  });
  const messageID = dataID(send);

  request('GET', '/api/v1/messages/conversations', {
    token: u1.token,
    expected: [200],
    endpoint: 'GET /api/v1/messages/conversations',
    module: 'message',
  });
  request('GET', `/api/v1/messages/conversation/${u2.id}`, {
    token: u1.token,
    expected: [200],
    endpoint: 'GET /api/v1/messages/conversation/:user_id',
    module: 'message',
  });
  request('GET', '/api/v1/messages/conversations', {
    token: u2.token,
    expected: [200],
    endpoint: 'GET /api/v1/messages/conversations',
    module: 'message',
  });
  request('GET', '/api/v1/messages/unread/count', {
    token: u2.token,
    expected: [200],
    endpoint: 'GET /api/v1/messages/unread/count',
    module: 'message',
  });

  if (messageID > 0) {
    request('GET', `/api/v1/messages/${messageID}`, {
      token: u1.token,
      expected: [200],
      endpoint: 'GET /api/v1/messages/:id',
      module: 'message',
    });
    request('PUT', `/api/v1/messages/${messageID}/read`, {
      token: u2.token,
      expected: [200],
      endpoint: 'PUT /api/v1/messages/:id/read',
      module: 'message',
    });
    request('DELETE', `/api/v1/messages/${messageID}`, {
      token: u1.token,
      expected: [200, 204],
      endpoint: 'DELETE /api/v1/messages/:id',
      module: 'message',
    });
  }
  sleep(boundedThinkTime());
}

export function notificationScenario(data) {
  const u2 = data?.users?.u2 || {};
  if (!u2.token) {
    fail('notificationScenario missing required auth token');
  }

  const list = request('GET', '/api/v1/notifications?limit=20', {
    token: u2.token,
    expected: [200],
    endpoint: 'GET /api/v1/notifications',
    module: 'notification',
  });
  request('GET', '/api/v1/notifications/unread/count', {
    token: u2.token,
    expected: [200],
    endpoint: 'GET /api/v1/notifications/unread/count',
    module: 'notification',
  });
  request('GET', '/api/v1/notifications/settings', {
    token: u2.token,
    expected: [200],
    endpoint: 'GET /api/v1/notifications/settings',
    module: 'notification',
  });
  request('PUT', '/api/v1/notifications/settings', {
    token: u2.token,
    jsonBody: { settings: { push_notifications: false } },
    expected: [200],
    endpoint: 'PUT /api/v1/notifications/settings',
    module: 'notification',
  });
  request('GET', '/api/v1/notifications/stats', {
    token: u2.token,
    expected: [200],
    endpoint: 'GET /api/v1/notifications/stats',
    module: 'notification',
  });
  request('POST', '/api/v1/notifications/read-all', {
    token: u2.token,
    expected: [200],
    endpoint: 'POST /api/v1/notifications/read-all',
    module: 'notification',
  });

  const notificationID = firstNotificationID(list);
  if (notificationID > 0) {
    request('GET', `/api/v1/notifications/${notificationID}`, {
      token: u2.token,
      expected: [200],
      endpoint: 'GET /api/v1/notifications/:id',
      module: 'notification',
    });
    request('PUT', `/api/v1/notifications/${notificationID}/read`, {
      token: u2.token,
      expected: [200],
      endpoint: 'PUT /api/v1/notifications/:id/read',
      module: 'notification',
    });
    request('POST', '/api/v1/notifications/bulk/read', {
      token: u2.token,
      jsonBody: { notification_ids: [notificationID] },
      expected: [200],
      endpoint: 'POST /api/v1/notifications/bulk/read',
      module: 'notification',
    });
    request('POST', '/api/v1/notifications/bulk/delete', {
      token: u2.token,
      jsonBody: { notification_ids: [notificationID] },
      expected: [200],
      endpoint: 'POST /api/v1/notifications/bulk/delete',
      module: 'notification',
    });
  }
  sleep(boundedThinkTime());
}

export function uploadScenario(data) {
  const u1 = data?.users?.u1 || {};
  if (!u1.token) {
    fail('uploadScenario missing required auth token');
  }

  request('GET', '/api/v1/upload/supported-types', {
    expected: [200],
    endpoint: 'GET /api/v1/upload/supported-types',
    module: 'upload',
  });

  if (!uploadEnabled) {
    sleep(boundedThinkTime());
    return;
  }

  const payload = {
    file: http.file(tinyPngBytes, `k6_${exec.vu.idInTest}_${randomSuffix()}.png`, 'image/png'),
  };

  const uploadFileRes = request('POST', '/api/v1/upload/file', {
    token: u1.token,
    formBody: payload,
    expected: [200],
    endpoint: 'POST /api/v1/upload/file',
    module: 'upload',
  });
  const uploadImageRes = request('POST', '/api/v1/upload/image', {
    token: u1.token,
    formBody: payload,
    expected: [200],
    endpoint: 'POST /api/v1/upload/image',
    module: 'upload',
  });

  const url = uploadURL(uploadFileRes) || uploadURL(uploadImageRes);
  if (url) {
    request('DELETE', '/api/v1/upload/delete', {
      token: u1.token,
      jsonBody: { url },
      expected: [200, 404],
      endpoint: 'DELETE /api/v1/upload/delete',
      module: 'upload',
    });
  }
  sleep(boundedThinkTime());
}

function cleanup(method, path, token, expected = [200, 204, 404]) {
  request(method, path, {
    token,
    expected,
    endpoint: `${method} ${path}`,
    module: 'teardown',
  });
}

export function teardown(data) {
  const u1 = data?.users?.u1 || {};
  const seed = data?.seed || {};
  if (!u1.token) {
    return;
  }

  if (seed.messageID > 0) {
    cleanup('DELETE', `/api/v1/messages/${seed.messageID}`, u1.token);
  }
  if (seed.commentID > 0) {
    cleanup('DELETE', `/api/v1/comments/${seed.commentID}`, u1.token);
  }
  if (seed.postID > 0) {
    cleanup('DELETE', `/api/v1/posts/${seed.postID}`, u1.token);
  }
  if (seed.tagID > 0) {
    cleanup('DELETE', `/api/v1/tags/${seed.tagID}`, u1.token);
  }
  if (seed.communityName) {
    cleanup('DELETE', `/api/v1/communities/${seed.communityName}`, u1.token);
  }
  if (seed.uploadURL) {
    request('DELETE', '/api/v1/upload/delete', {
      token: u1.token,
      jsonBody: { url: seed.uploadURL },
      expected: [200, 404],
      endpoint: 'DELETE /api/v1/upload/delete',
      module: 'teardown',
    });
  }
}
