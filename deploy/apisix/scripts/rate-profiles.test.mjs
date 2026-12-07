// F004 T046 — ew-api-rate profile per route group of API_DESIGN §8 (gateway-level rows): the operation of each row
// is served by a route carrying its profile, counts come from the environment (CONFIG_DEFAULTS api_rate_default,
// answer_rate — never a literal in routes.yaml, R33), keys are per `sub` (never per IP, R30), and check-routes
// refuses malformed profiles or regex routes. The Lua side (counting, key, 429) is tests/lua/ew_api_rate_test.lua.
//   node --test deploy/apisix/scripts/rate-profiles.test.mjs
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { render } from './render.mjs';
import { check, route } from './check-routes.mjs';
import { yaml, ROOT, loadEnv, loadRoutes } from './lib.mjs';

const env = loadEnv('local.env');
const src = loadRoutes(env);

// API_DESIGN §8 rows enforced at the gateway → [method, path of a real operation, profile, gateways].
const ROWS = [
  ['GET', '/api/v1/auth/me', 'auth', ['public', 'internal']],
  ['POST', '/api/v1/auth/logout', 'auth', ['public']],
  ['POST', '/api/v1/auth/sessions:revoke-all', 'auth', ['public']],
  ['POST', '/api/v1/auth/game/logout', 'auth', ['public']],
  ['POST', '/api/v1/learning/activity-attempts/x/responses', 'answer', ['public']],
  ['POST', '/api/v1/cms/media:presign-upload', 'media_presign', ['public', 'internal']],
  ['POST', '/api/v1/schools/x/sis-imports', 'school_import', ['public', 'internal']],
  ['POST', '/api/v1/game/telemetry', 'telemetry', ['public']],
  ['POST', '/api/v1/chat/reports', 'chat_report', ['public']],
  // "Đọc chung"/"Ghi chung" stay on the default profile, including siblings of the rows above.
  ['GET', '/api/v1/game/profile', 'api', ['public']],
  ['POST', '/api/v1/learning/activity-attempts/x:submit', 'api', ['public']],
  ['GET', '/api/v1/learning/activity-attempts/x/review', 'api', ['public']],
  ['GET', '/api/v1/schools/x/sis-imports/y', 'api', ['public', 'internal']],
  ['GET', '/api/v1/cms/media', 'api', ['public', 'internal']],
  ['GET', '/api/v1/auth/session', 'session', ['public']],
  ['GET', '/api/v1/chat/channels', 'api', ['public']],
  ['POST', '/api/v1/chat/channels/x/messages', 'api', ['public']],
];

test('every gateway-level row of API_DESIGN §8 is served by a route with its profile', () => {
  for (const [method, uri, profile, gateways] of ROWS) {
    for (const gw of gateways) {
      const r = route(src, gw, method, uri);
      assert.ok(r, `${gw} ${method} ${uri}: no route`);
      assert.equal(r.rate, profile, `${gw} ${method} ${uri} → route ${r.id}`);
    }
  }
});

test('the rendered plugin carries the profile counts of the environment; CSV import per school per hour', () => {
  for (const envFile of ['local.env', 'staging.env.example']) {
    const e = loadEnv(envFile);
    const d = yaml.load(render(loadRoutes(e), e, 'public').replace(/#END\s*$/, ''));
    const conf = (id) => d.routes.find((r) => r.id === `public-${id}`).plugins['ew-api-rate'];
    const want = {
      'auth-other': ['auth', e.EW_RATE_AUTH_PER_MIN], principal: ['auth', e.EW_RATE_AUTH_PER_MIN],
      'learning-answer': ['answer', e.EW_RATE_ANSWER_PER_MIN], 'media-presign': ['media_presign', e.EW_RATE_MEDIA_PRESIGN_PER_MIN],
      'game-telemetry': ['telemetry', e.EW_RATE_TELEMETRY_PER_MIN], 'school-sis-import': ['school_import', e.EW_RATE_SCHOOL_IMPORT_PER_HOUR],
      'chat-report': ['chat_report', e.EW_RATE_CHAT_REPORT_PER_HOUR],
    };
    for (const [id, [name, count]] of Object.entries(want)) {
      const c = conf(id);
      assert.equal(c.name, name, `${envFile} ${id}`);
      assert.equal(c.read_count, Number(count), `${envFile} ${id} read_count`);
      assert.equal(c.write_count, Number(count), `${envFile} ${id} write_count`);
    }
    assert.equal(conf('school-sis-import').window, 3600);
    assert.equal(conf('school-sis-import').key_uri_segment, 4, '{school_id} is segment 4 of /api/v1/schools/{id}/sis-imports');
    assert.equal(conf('learning-answer').window, undefined, 'per minute (plugin default 60 s)');
    // SECURITY_ARCHITECTURE §14: 20 reports per reporter per hour, keyed by sub only (no path segment, no reason exemption).
    assert.equal(conf('chat-report').window, 3600, 'chat reports per hour');
    assert.equal(conf('chat-report').key_uri_segment, undefined, 'one counter per reporter');
    const report = d.routes.find((r) => r.id === 'public-chat-report');
    assert.deepEqual(report.methods, ['POST']);
    assert.deepEqual(report.uris, ['/api/v1/chat/reports']);
    assert.ok(report.plugins['openid-connect'], 'counted per verified sub');
    const school = d.routes.find((r) => r.id === 'public-school-sis-import');
    assert.deepEqual(school.vars, [['uri', '~~', '^/api/v1/schools/[^/]+/sis-imports$']]);
    assert.deepEqual(school.methods, ['POST']);
  }
});

test('R33: profile counts are environment variables in routes.yaml, never literals', () => {
  const raw = readFileSync(new URL('routes/routes.yaml', ROOT), 'utf8');
  const block = raw.slice(raw.indexOf('\nrate_profiles:'), raw.indexOf('\nroutes:'));
  const counts = [...block.matchAll(/(read_count|write_count):\s*(\$\{[^}]*\}|[^,}\s]+)/g)];
  assert.ok(counts.length >= 14, 'all profiles found');
  for (const [, k, v] of counts) assert.match(v, /^\$\{EW_RATE_[A-Z_]+\}$/, `${k}: ${v}`);
  for (const e of ['local.env', 'staging.env.example']) {
    const vals = loadEnv(e);
    for (const k of ['EW_RATE_AUTH_PER_MIN', 'EW_RATE_ANSWER_PER_MIN', 'EW_RATE_MEDIA_PRESIGN_PER_MIN', 'EW_RATE_TELEMETRY_PER_MIN',
      'EW_RATE_SCHOOL_IMPORT_PER_HOUR', 'EW_RATE_CHAT_REPORT_PER_HOUR', 'EW_RATE_PORTAL_FORGOT_USER_PER_HOUR',
      'EW_RATE_PORTAL_FORGOT_DEVICE_PER_HOUR', 'EW_RATE_PORTAL_REFRESH_DEVICE_PER_MIN']) assert.match(vals[k] ?? '', /^[1-9]\d*$/, `${e} ${k}`);
  }
});

test('R30: no rate profile or plugin keys on the client IP', () => {
  for (const [name, prof] of Object.entries(src.rate_profiles)) {
    for (const k of Object.keys(prof)) assert.ok(['read_count', 'write_count', 'window', 'key_uri_segment'].includes(k), `${name}.${k}`);
  }
  const lua = readFileSync(new URL('plugins/ew-api-rate.lua', ROOT), 'utf8').split('\n').filter((l) => !/^\s*--/.test(l)).join('\n');
  assert.doesNotMatch(lua, /remote_addr|x[-_]forwarded[-_]for|x[-_]real[-_]ip|get_ip/i);
});

test('check-routes refuses an unanchored uri_regex, a bad profile name or count, and a rate without OIDC', () => {
  const base = () => ({
    rate_profiles: { api: { read_count: 300, write_count: 60 } },
    routes: [{ id: 'p', gateway: 'public', uris: ['/api/v1/game/*'], upstream: 'core-api', modules: ['game'], auth: 'oidc', rate: 'api',
      tenant_header: 'required' }],
  });
  const none = { paths: {} };
  assert.deepEqual(check(base(), none), []);
  let s = base();
  s.routes[0].uri_regex = '/api/v1/game/[^/]+/x';
  assert.match(check(s, none).join('\n'), /uri_regex must be anchored/);
  s = base();
  s.rate_profiles['api:x'] = { read_count: 1, write_count: 1 };
  assert.match(check(s, none).join('\n'), /rate profile api:x: name/);
  s = base();
  s.rate_profiles.api.write_count = '60';
  assert.match(check(s, none).join('\n'), /write_count must be a positive integer/);
  s = base();
  s.routes[0].auth = 'none';
  assert.match(check(s, none).join('\n'), /rate profile without openid-connect/);
});

test('route() honours uri_regex: the regex route only takes its own URIs', () => {
  const s = {
    routes: [
      { id: 'all', gateway: 'public', uris: ['/api/v1/schools/*'], priority: 100 },
      { id: 'imp', gateway: 'public', uris: ['/api/v1/schools/*'], uri_regex: '^/api/v1/schools/[^/]+/sis-imports$', methods: ['POST'], priority: 150 },
    ],
  };
  assert.equal(route(s, 'public', 'POST', '/api/v1/schools/x/sis-imports').id, 'imp');
  assert.equal(route(s, 'public', 'POST', '/api/v1/schools/x/sis-imports/y').id, 'all');
  assert.equal(route(s, 'public', 'GET', '/api/v1/schools/x/sis-imports').id, 'all');
});
