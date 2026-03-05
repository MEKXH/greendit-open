import http from 'k6/http';
import { check, fail } from 'k6';
import { Counter, Rate } from 'k6/metrics';

const baseURL = (__ENV.BASE_URL || 'http://localhost:8080').replace(/\/+$/, '');
const method = (__ENV.METHOD || 'GET').toUpperCase();
const endpointPath = interpolatePath(__ENV.ENDPOINT_PATH || '/health');
const endpointName = `${method} ${endpointPath}`;
const requestTimeout = __ENV.HTTP_TIMEOUT || '10s';
const gracefulStop = __ENV.GRACEFUL_STOP || '30s';
const setupTimeout = __ENV.SETUP_TIMEOUT || '2m';
const allow429 = (__ENV.ALLOW_429 || 'false').toLowerCase() === 'true';
const discardResponseBodies = (__ENV.DISCARD_RESPONSE_BODIES || 'true').toLowerCase() !== 'false';
const noConnectionReuse = (__ENV.NO_CONNECTION_REUSE || 'false').toLowerCase() === 'true';
const startRate = envPositiveInt('START_RATE', 100);
const preAllocatedVUs = envPositiveInt('PRE_ALLOCATED_VUS', 100);
const maxVUs = envPositiveInt('MAX_VUS', Math.max(preAllocatedVUs, 1000));
const maxUnexpectedStatus = envNonNegativeInt('MAX_UNEXPECTED_STATUS', 0);
const maxThrottledStatus = envNonNegativeInt('MAX_THROTTLED_STATUS', 0);
const rateStages = parseRateStages(__ENV.RATE_STAGES || '30s:100,30s:200,30s:400,30s:800');

if (rateStages.length === 0) {
  throw new Error('RATE_STAGES is invalid. Example: 30s:100,30s:200,30s:400');
}

const expectedStatuses = parseExpectedStatuses(__ENV.EXPECTED_STATUSES || '200', allow429);
const authMode = String(__ENV.AUTH_MODE || 'none').toLowerCase();
const fixedBearerToken = __ENV.BEARER_TOKEN || '';
const authLoginPath = __ENV.AUTH_LOGIN_PATH || '/api/v1/auth/login';
const authTokenPath = __ENV.AUTH_TOKEN_PATH || 'data.access_token';
const authUsername = __ENV.AUTH_USERNAME || __ENV.STRESS_USERNAME || '';
const authPassword = __ENV.AUTH_PASSWORD || __ENV.STRESS_PASSWORD || '';
const staticHeaders = parseJSON(__ENV.HEADERS_JSON || '{}', 'HEADERS_JSON');
const requestBody = resolveRequestBody();

const unexpectedStatusTotal = new Counter('unexpected_status_total');
const throttledStatusTotal = new Counter('throttled_status_total');
const endpointSuccessRate = new Rate('endpoint_success_rate');

export const options = {
  setupTimeout,
  discardResponseBodies,
  noConnectionReuse,
  // Keep only low-cardinality tags so k6 overhead does not bias ceiling tests.
  systemTags: ['status', 'method', 'name', 'group', 'check', 'error', 'error_code', 'scenario', 'expected_response'],
  scenarios: {
    endpoint_max: {
      executor: 'ramping-arrival-rate',
      exec: 'runEndpoint',
      startRate,
      timeUnit: '1s',
      preAllocatedVUs,
      maxVUs,
      stages: rateStages,
      gracefulStop,
    },
  },
  thresholds: {
    checks: ['rate>0.99'],
    endpoint_success_rate: ['rate>0.99'],
    http_req_failed: ['rate<0.01'],
    unexpected_status_total: [`count<=${maxUnexpectedStatus}`],
    throttled_status_total: [`count<=${maxThrottledStatus}`],
  },
};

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

function parseRateStages(raw) {
  const parts = String(raw)
    .split(',')
    .map((part) => part.trim())
    .filter(Boolean);

  const stages = [];
  for (const part of parts) {
    const pair = part.split(':');
    if (pair.length !== 2) {
      continue;
    }
    const duration = pair[0].trim();
    const target = Number(pair[1].trim());
    if (!duration || !Number.isFinite(target) || target < 0) {
      continue;
    }
    stages.push({ duration, target: Math.floor(target) });
  }
  return stages;
}

function parseExpectedStatuses(raw, include429) {
  const statuses = String(raw)
    .split(',')
    .map((item) => Number(item.trim()))
    .filter((status) => Number.isInteger(status) && status >= 100 && status <= 599);

  if (statuses.length === 0) {
    statuses.push(200);
  }
  if (include429 && !statuses.includes(429)) {
    statuses.push(429);
  }
  statuses.sort((a, b) => a - b);
  return statuses;
}

function parseJSON(raw, name) {
  try {
    return JSON.parse(raw || '{}');
  } catch (err) {
    throw new Error(`${name} must be valid JSON: ${err}`);
  }
}

function interpolatePath(path) {
  return String(path).replace(/\{([A-Za-z0-9_]+)\}/g, (_, key) => {
    const value = __ENV[`VAR_${key}`];
    if (value === undefined || value === '') {
      throw new Error(`missing env var: VAR_${key}`);
    }
    return encodeURIComponent(String(value));
  });
}

function interpolateJSONTemplate(raw) {
  return String(raw).replace(/\{([A-Za-z0-9_]+)\}/g, (_, key) => {
    const value = __ENV[`VAR_${key}`];
    if (value === undefined || value === '') {
      throw new Error(`missing env var: VAR_${key}`);
    }
    return String(value);
  });
}

function resolveRequestBody() {
  const bodyJSON = __ENV.BODY_JSON || '';
  if (!bodyJSON) {
    return null;
  }
  const interpolated = interpolateJSONTemplate(bodyJSON);
  // Validate JSON here to fail fast before pressure run.
  parseJSON(interpolated, 'BODY_JSON');
  return interpolated;
}

function parseResponseJSON(res) {
  try {
    return JSON.parse(res.body || '{}');
  } catch (_) {
    return {};
  }
}

function getByPath(source, path) {
  return String(path)
    .split('.')
    .reduce((value, segment) => {
      if (!segment || value === null || value === undefined) {
        return undefined;
      }
      return value[segment];
    }, source);
}

export function setup() {
  if (authMode === 'none') {
    return { token: '' };
  }

  if ((authMode === 'bearer' || authMode === 'login') && fixedBearerToken) {
    return { token: fixedBearerToken };
  }

  if (authMode !== 'login') {
    fail(`AUTH_MODE must be one of: none, bearer, login. got=${authMode}`);
  }
  if (!authUsername || !authPassword) {
    fail('AUTH_MODE=login requires AUTH_USERNAME and AUTH_PASSWORD (or STRESS_USERNAME/STRESS_PASSWORD)');
  }

  const res = http.post(
    `${baseURL}${authLoginPath}`,
    JSON.stringify({ username: authUsername, password: authPassword }),
    {
      headers: { 'Content-Type': 'application/json' },
      timeout: requestTimeout,
      responseCallback: http.expectedStatuses(200),
      tags: { endpoint: 'POST /api/v1/auth/login', name: 'POST /api/v1/auth/login' },
    },
  );

  if (res.status !== 200) {
    fail(`AUTH login failed: status=${res.status}`);
  }
  const payload = parseResponseJSON(res);
  const token = String(getByPath(payload, authTokenPath) || '');
  if (!token) {
    fail(`AUTH token not found at AUTH_TOKEN_PATH=${authTokenPath}`);
  }
  return { token };
}

export function runEndpoint(data) {
  const headers = { ...staticHeaders };
  if (requestBody !== null && !headers['Content-Type']) {
    headers['Content-Type'] = 'application/json';
  }

  const token = String(data?.token || '');
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const tags = { endpoint: endpointName, name: endpointName };
  const res = http.request(method, `${baseURL}${endpointPath}`, requestBody, {
    headers,
    tags,
    timeout: requestTimeout,
    responseCallback: http.expectedStatuses(...expectedStatuses),
  });

  const throttled = res.status === 429;
  if (throttled) {
    throttledStatusTotal.add(1, tags);
  }

  const ok = expectedStatuses.includes(res.status);
  check(res, {
    [`${endpointName} status ok`]: () => ok,
  });
  endpointSuccessRate.add(ok ? 1 : 0, tags);

  if (!ok) {
    unexpectedStatusTotal.add(1, { ...tags, status: String(res.status) });
  }
}
