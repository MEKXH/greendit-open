import http from 'k6/http';
import { check, fail, sleep } from 'k6';

const baseURL = __ENV.BASE_URL || 'http://localhost:8080';
const username = __ENV.SMOKE_USERNAME || '';
const password = __ENV.SMOKE_PASSWORD || '';
const skipAuth = (__ENV.SMOKE_SKIP_AUTH || 'false').toLowerCase() === 'true';
const allow429 = (__ENV.ALLOW_429 || 'false').toLowerCase() === 'true';

export const options = {
  vus: 1,
  iterations: 1,
  thresholds: {
    checks: ['rate>0.99'],
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<1200', 'p(99)<2500'],
  },
};

function asJSON(res) {
  try {
    return JSON.parse(res.body || '{}');
  } catch (_) {
    return {};
  }
}

function request(method, path, cfg = {}) {
  const {
    token = '',
    jsonBody,
    expected = [200],
    name = `${method} ${path}`,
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

  const res = http.request(method, `${baseURL}${path}`, body, { headers });
  const ok = expected.includes(res.status) || (allow429 && res.status === 429);
  check(res, {
    [`${name} status ok`]: () => ok,
  });
  return res;
}

export default function () {
  request('GET', '/health', {
    expected: [200],
    name: 'GET /health',
  });
  request('GET', '/livez', {
    expected: [200],
    name: 'GET /livez',
  });
  request('GET', '/readyz', {
    expected: [200],
    name: 'GET /readyz',
  });
  request('GET', '/api/v1/posts?limit=10', {
    expected: [200],
    name: 'GET /api/v1/posts',
  });

  if (!username || !password) {
    if (!skipAuth) {
      fail('SMOKE_USERNAME/SMOKE_PASSWORD not set. Set credentials or SMOKE_SKIP_AUTH=true.');
    }
    sleep(0.1);
    return;
  }

  const login = request('POST', '/api/v1/auth/login', {
    jsonBody: { username, password },
    expected: [200],
    name: 'POST /api/v1/auth/login',
  });

  const token = asJSON(login)?.data?.access_token || '';
  if (!token) {
    fail('login succeeded but access_token is empty');
  }

  request('GET', '/api/v1/auth/profile', {
    token,
    expected: [200],
    name: 'GET /api/v1/auth/profile',
  });

  sleep(0.1);
}
