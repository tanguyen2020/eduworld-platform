// F004 T044 (F004-AC-28, TC-AUTH-099/100 gateway part, configuration level) — the portal auth routes pass the
// Set-Cookie of core-api through untouched (no plugin rewrites response headers other than HSTS, no global rule,
// credentialed CORS only for the portal origin) and carry the portal login limiter (per normalized
// username/identifier, per device_id, global → 429 RATE_LIMITED; nothing per IP). Behaviour of the limiter is
// tests/lua/ew_login_key_test.lua; the live run (real cookies from core-api) is the smoke test of F012.
//   node --test deploy/apisix/scripts/portal-auth-routes.test.mjs
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { render } from './render.mjs';
import { yaml, loadEnv, loadRoutes } from './lib.mjs';

const PORTAL_ROUTES = ['public-auth-portal', 'public-auth-parent'];
// Plugins allowed on a cookie route: none of them writes Set-Cookie or removes response headers.
const ALLOWED = new Set(['request-id', 'prometheus', 'opentelemetry', 'cors', 'client-control', 'ew-login-key', 'redirect', 'response-rewrite']);

const rendered = (envFile) => {
  const env = loadEnv(envFile);
  return { env, d: yaml.load(render(loadRoutes(env), env, 'public').replace(/#END\s*$/, '')) };
};

test('Set-Cookie passes through: only header-neutral plugins, HSTS is the only response header set', () => {
  for (const envFile of ['local.env', 'staging.env.example']) {
    const { env, d } = rendered(envFile);
    assert.equal(d.global_rules, undefined, `${envFile}: no global rule on the public gateway`);
    for (const id of PORTAL_ROUTES) {
      const r = d.routes.find((x) => x.id === id);
      assert.ok(r, `${envFile} ${id}`);
      for (const p of Object.keys(r.plugins)) assert.ok(ALLOWED.has(p), `${envFile} ${id}: plugin ${p} may touch response headers`);
      const rw = r.plugins['response-rewrite'];
      if (rw) {
        assert.deepEqual(Object.keys(rw), ['headers'], `${envFile} ${id}: response-rewrite only sets headers`);
        assert.deepEqual(Object.keys(rw.headers), ['set'], `${envFile} ${id}: no header removed`);
        assert.deepEqual(Object.keys(rw.headers.set), ['Strict-Transport-Security'], `${envFile} ${id}: only HSTS`);
      }
      assert.doesNotMatch(JSON.stringify(r.plugins), /set-cookie/i, `${envFile} ${id}: no plugin mentions Set-Cookie`);
      // The refresh cookie is first-party with credentials: CORS echoes only the portal origin, never the play origin.
      assert.equal(r.plugins.cors.allow_credential, true);
      assert.deepEqual(r.plugins.cors.allow_origins.split(','), env.EW_CORS_ALLOWED_ORIGINS.split(','), `${envFile} ${id} origins`);
      assert.equal(r.host, env.EW_PORTAL_HOST, `${envFile} ${id}: portal host only`);
    }
  }
});

test('429 per username: portal routes carry the portal login limiter of portal_login_rate, never per IP', () => {
  for (const envFile of ['local.env', 'staging.env.example']) {
    const { env, d } = rendered(envFile);
    for (const id of PORTAL_ROUTES) {
      const r = d.routes.find((x) => x.id === id);
      const k = r.plugins['ew-login-key'];
      assert.deepEqual(k.fields, ['username', 'identifier'], `${id}: username (login) and identifier (password:forgot)`);
      assert.equal(k.user_count, Number(env.EW_RATE_PORTAL_USER_PER_MIN));
      assert.equal(k.device_count, Number(env.EW_RATE_PORTAL_DEVICE_PER_MIN));
      assert.equal(k.global_count, Number(env.EW_RATE_PORTAL_GLOBAL_PER_SEC));
      assert.equal(k.global_code, 'RATE_LIMITED');
      assert.equal(k.name, 'portal-login');
      assert.doesNotMatch(JSON.stringify(k), /remote_addr|forwarded|"ip|_ip"/i, `${id}: no IP key`);
      assert.equal(r.plugins['openid-connect'], undefined);
      assert.equal(r.plugins['ew-api-rate'], undefined, 'no per-sub counter before login');
      assert.equal(r.plugins['limit-count'], undefined, 'no built-in limiter (IP key, non-Problem body)');
    }
  }
});
