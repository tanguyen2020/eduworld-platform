// Tests for scripts/dev/toxiproxy.mjs (WP-10). No Toxiproxy needed: fetch is faked.
// Run: node --test scripts/dev/tests/
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { parseArgs, plan, run, DEFAULT_URL } from '../toxiproxy.mjs';

function fakeFetch(responses = {}) {
  const calls = [];
  const impl = async (url, init) => {
    const u = new URL(url);
    calls.push({ url: u.href, method: init.method, body: init.body ? JSON.parse(init.body) : undefined });
    const r = responses[`${init.method} ${u.pathname}`] ?? { status: 200, body: '{}' };
    return { ok: r.status < 300, status: r.status, text: async () => r.body };
  };
  return { calls, impl };
}

const quiet = { log: () => {}, error: () => {}, sleep: async () => {} };

test('down all disables both proxies of deploy/toxiproxy/toxiproxy.json', () => {
  const p = plan(parseArgs(['down', 'all']));
  assert.deepEqual(p.apply, [
    { method: 'POST', path: '/proxies/ew-gateway', body: { enabled: false } },
    { method: 'POST', path: '/proxies/ew-realtime', body: { enabled: false } },
  ]);
  assert.deepEqual(p.revert, []);
});

test('latency adds a downstream toxic with jitter; bandwidth and timeout use their attribute', () => {
  const lat = plan(parseArgs(['latency', 'ew-gateway', '200', '50'])).apply[0];
  assert.deepEqual(lat, {
    method: 'POST', path: '/proxies/ew-gateway/toxics',
    body: { name: 'ew_latency', type: 'latency', stream: 'downstream', toxicity: 1, attributes: { latency: 200, jitter: 50 } },
  });
  assert.deepEqual(plan(parseArgs(['bandwidth', 'ew-realtime', '125'])).apply[0].body.attributes, { rate: 125 });
  assert.deepEqual(plan(parseArgs(['timeout', 'ew-realtime', '0'])).apply[0].body.attributes, { timeout: 0 });
});

test('--for reverts: down -> up, toxic -> deleted', () => {
  const d = plan(parseArgs(['down', 'ew-realtime', '--for=10']));
  assert.deepEqual(d.revert, [{ method: 'POST', path: '/proxies/ew-realtime', body: { enabled: true } }]);
  const l = plan(parseArgs(['latency', 'all', '300', '--for=5']));
  assert.deepEqual(l.revert.map((r) => `${r.method} ${r.path}`), [
    'DELETE /proxies/ew-gateway/toxics/ew_latency', 'DELETE /proxies/ew-realtime/toxics/ew_latency',
  ]);
});

test('bad input is a usage error (exit 2) and sends nothing', async () => {
  for (const argv of [[], ['nope'], ['down'], ['down', '../admin'], ['latency', 'all', '-5'], ['latency', 'all', 'abc'],
    ['bandwidth', 'all'], ['remove', 'all'], ['remove', 'all', 'ew_latency', '--for=3'], ['down', 'all', '--for=x'], ['list', '--dry']]) {
    const f = fakeFetch();
    assert.equal(await run(argv, { ...quiet, fetchImpl: f.impl, env: {} }), 2, JSON.stringify(argv));
    assert.equal(f.calls.length, 0);
  }
});

test('run uses EW_TOXIPROXY_URL, then EDUWORLD_IT_TOXIPROXY_URL, then the loopback default', async () => {
  for (const [env, base] of [[{ EW_TOXIPROXY_URL: 'http://127.0.0.1:9999', EDUWORLD_IT_TOXIPROXY_URL: 'http://x:1' }, 'http://127.0.0.1:9999'],
    [{ EDUWORLD_IT_TOXIPROXY_URL: 'http://127.0.0.1:8475' }, 'http://127.0.0.1:8475'], [{}, DEFAULT_URL]]) {
    const f = fakeFetch();
    assert.equal(await run(['reset'], { ...quiet, fetchImpl: f.impl, env }), 0);
    assert.equal(f.calls[0].url, `${base}/reset`);
    assert.equal(f.calls[0].method, 'POST');
  }
});

test('--for applies, sleeps the given seconds, then reverts in order', async () => {
  const f = fakeFetch();
  const slept = [];
  const code = await run(['down', 'all', '--for=120'], { ...quiet, sleep: async (ms) => { slept.push([ms, f.calls.length]); }, fetchImpl: f.impl, env: {} });
  assert.equal(code, 0);
  assert.deepEqual(slept, [[120000, 2]]);
  assert.deepEqual(f.calls.map((c) => c.body), [{ enabled: false }, { enabled: false }, { enabled: true }, { enabled: true }]);
});

test('an API error is exit 1 and stops before reverting', async () => {
  const f = fakeFetch({ 'POST /proxies/ew-gateway/toxics': { status: 409, body: 'toxic already exists' } });
  const errors = [];
  const code = await run(['latency', 'ew-gateway', '100', '--for=1'], { ...quiet, error: (m) => errors.push(m), fetchImpl: f.impl, env: {} });
  assert.equal(code, 1);
  assert.equal(f.calls.length, 1);
  assert.match(errors[0], /409 toxic already exists/);
});

test('list prints one line per proxy with its toxics', async () => {
  const body = JSON.stringify({
    'ew-gateway': { name: 'ew-gateway', enabled: true, listen: '[::]:19080', upstream: 'apisix:9080', toxics: [] },
    'ew-realtime': { name: 'ew-realtime', enabled: false, listen: '[::]:19081', upstream: 'apisix:9080', toxics: [{ name: 'ew_latency', type: 'latency', attributes: { latency: 200, jitter: 0 } }] },
  });
  const f = fakeFetch({ 'GET /proxies': { status: 200, body } });
  const lines = [];
  assert.equal(await run(['list'], { ...quiet, log: (l) => lines.push(l), fetchImpl: f.impl, env: {} }), 0);
  assert.equal(lines.length, 2);
  assert.match(lines[0], /^ew-gateway\tup\t/);
  assert.match(lines[1], /^ew-realtime\tDOWN\t.*ew_latency\(latency/);
});
