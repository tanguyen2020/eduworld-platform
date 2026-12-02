// CORS of the local CDN stand-in (DEPLOYMENT §9 "CDN media/gói", ADR-0044, open question F058-HLS-1 closed
// 2026-11-29 [Confirmed — owner "chốt hết"]): media GETs answer Access-Control-Allow-Origin only for the configured portal
// origins (EW_CORS_ALLOWED_ORIGINS) and the game Web origins (EW_CORS_GAME_ORIGINS) — the exact Origin echoed, never "*",
// never credentials —, methods GET/HEAD/OPTIONS, exposed Content-Length/Content-Range/Accept-Ranges, Vary: Origin; a
// preflight is answered before the token checks; signed-URL checks (403/410) and byte ranges (206) are unchanged.
//   node --test deploy/cdn/tests/
// Static checks always run. The live checks run against a running cdn when EW_CDN_LIVE_URL is set (e.g.
// http://localhost:8090) with EW_CDN_LIVE_HLS_DIR (media/<sha256>/hls_<n>/ of ew-media-private), EW_CDN_LIVE_MP4_KEY
// (media/<sha256>/mp4_<n>.mp4 of ew-media-private) and EW_CDN_LIVE_PUBLIC_KEY (a key of ew-media-public); the signing
// key is EW_CDN_SIGNING_KEY (local default of compose). Signed URLs are never printed (R14).
import test from 'node:test';
import assert from 'node:assert/strict';
import crypto from 'node:crypto';
import fs from 'node:fs';
import http from 'node:http';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const read = (f) => fs.readFileSync(path.join(DIR, f), 'utf8');

async function loadCors() {
  const src = read('cors.js');
  return (await import(`data:text/javascript;base64,${Buffer.from(src).toString('base64')}`)).default;
}

const PORTAL = 'http://localhost:5173';
const GAME = 'http://localhost:8060';
const FOREIGN = 'https://evil.example';

test('corsOrigin echoes only an exact configured origin (portal + game Web), never "*"', async () => {
  const cors = await loadCors();
  const env = { EW_CORS_ALLOWED_ORIGINS: `${PORTAL}, https://portal.staging.eduworld.example`, EW_CORS_GAME_ORIGINS: GAME };
  const origin = (o) => cors.originFor(o, env);
  assert.equal(origin(PORTAL), PORTAL);
  assert.equal(origin('https://portal.staging.eduworld.example'), 'https://portal.staging.eduworld.example');
  assert.equal(origin(GAME), GAME);
  for (const o of [FOREIGN, 'http://localhost:5174', `${PORTAL}/`, 'http://LOCALHOST:5173.evil.example', 'null', '', undefined, '*'])
    assert.equal(origin(o), '', `not allowed: ${o}`);
});

test('configured entries that are "*", carry a path, credentials or another scheme are ignored', async () => {
  const cors = await loadCors();
  const env = { EW_CORS_ALLOWED_ORIGINS: '*, https://a.example/path, https://u:p@b.example, ftp://c.example, https://ok.example', EW_CORS_GAME_ORIGINS: '' };
  assert.deepEqual(cors.allowedOrigins(env), ['https://ok.example']);
  assert.equal(cors.originFor('*', env), '');
  assert.equal(cors.originFor('https://a.example', env), '');
  assert.deepEqual(cors.allowedOrigins({}), []);
});

test('the njs entry point reads the Origin request header and process.env', async () => {
  const cors = await loadCors();
  const saved = { a: process.env.EW_CORS_ALLOWED_ORIGINS, g: process.env.EW_CORS_GAME_ORIGINS };
  try {
    process.env.EW_CORS_ALLOWED_ORIGINS = PORTAL;
    process.env.EW_CORS_GAME_ORIGINS = GAME;
    assert.equal(cors.corsOrigin({ headersIn: { Origin: PORTAL } }), PORTAL);
    assert.equal(cors.corsOrigin({ headersIn: { Origin: FOREIGN } }), '');
    assert.equal(cors.corsOrigin({ headersIn: {} }), '');
  } finally {
    for (const [k, v] of [['EW_CORS_ALLOWED_ORIGINS', saved.a], ['EW_CORS_GAME_ORIGINS', saved.g]]) v === undefined ? delete process.env[k] : (process.env[k] = v);
  }
});

test('every media location of nginx.conf includes the CORS snippet first; health/deny/404 locations do not', () => {
  const conf = read('nginx.conf');
  const blocks = conf
    .split('\n  location ')
    .slice(1)
    .map((b) => ({ head: b.slice(0, b.indexOf(' {\n')), body: b.slice(b.indexOf(' {\n') + 3, b.indexOf('\n  }')) }));
  const media = blocks.filter((b) => b.body.includes('proxy_pass'));
  assert.equal(media.length, 4, 'four media locations (public hashed, private HLS token, private signed, public other)');
  for (const b of media) {
    const first = b.body.split('\n').map((l) => l.trim()).find((l) => l && !l.startsWith('#'));
    assert.equal(first, 'include /etc/nginx/snippets/cors.conf;', `${b.head}: CORS snippet first (preflight before limit_except/secure_link)`);
    for (const l of b.body.match(/limit_except [^{]*/g) ?? []) assert.equal(l.trim(), 'limit_except GET OPTIONS', `${b.head}: OPTIONS reaches the preflight, every other method but GET/HEAD denied`);
  }
  for (const b of blocks.filter((x) => !x.body.includes('proxy_pass'))) assert.ok(!b.body.includes('cors.conf'), b.head);
  assert.match(conf, /js_set \$cors_origin cors\.corsOrigin;/);
  assert.doesNotMatch(conf, /Access-Control-Allow-Origin\s+"?\*/);
});

test('the CORS snippet: echoed origin, no credentials, GET/HEAD/OPTIONS, exposed range headers, Vary, upstream CORS hidden', () => {
  const s = read('cors.conf');
  assert.match(s, /if \(\$request_method = OPTIONS\) \{ return 204; \}/);
  assert.match(s, /add_header Access-Control-Allow-Origin \$cors_origin always;/);
  assert.match(s, /add_header Vary Origin always;/);
  assert.doesNotMatch(s, /add_header Access-Control-Allow-Credentials/i);
  assert.doesNotMatch(s, /"\*"|\s\*;/);
  const maps = read('nginx.conf');
  assert.match(maps, /"Content-Length, Content-Range, Accept-Ranges"/);
  assert.match(maps, /"GET, HEAD, OPTIONS"/);
  for (const h of ['Access-Control-Allow-Origin', 'Access-Control-Allow-Credentials', 'Access-Control-Expose-Headers', 'Access-Control-Allow-Methods', 'Access-Control-Allow-Headers', 'Access-Control-Max-Age'])
    assert.match(s, new RegExp(`proxy_hide_header ${h};`), `upstream ${h} hidden`);
});

test('compose: the cdn gets both origin lists from env with local defaults, the njs module and the snippet; main conf passes the env', () => {
  const compose = fs.readFileSync(path.join(DIR, '..', 'compose', 'docker-compose.yml'), 'utf8');
  const cdn = compose.slice(compose.indexOf('\n  cdn:'), compose.indexOf('\n  sis-mock:'));
  assert.match(cdn, /EW_CORS_ALLOWED_ORIGINS: \$\{EW_CDN_CORS_ALLOWED_ORIGINS:-http:\/\/localhost:5173\}/);
  assert.match(cdn, /EW_CORS_GAME_ORIGINS: \$\{EW_CDN_CORS_GAME_ORIGINS:-http:\/\/localhost:8060\}/);
  assert.match(cdn, /\.\.\/cdn\/cors\.js:\/etc\/nginx\/njs\/cors\.js:ro/);
  assert.match(cdn, /\.\.\/cdn\/cors\.conf:\/etc\/nginx\/snippets\/cors\.conf:ro/);
  const main = read('nginx-main.conf');
  assert.match(main, /^env EW_CORS_ALLOWED_ORIGINS;$/m);
  assert.match(main, /^env EW_CORS_GAME_ORIGINS;$/m);
});

// ---------- live checks against a running cdn ----------
const LIVE = process.env.EW_CDN_LIVE_URL;
const KEY = process.env.EW_CDN_SIGNING_KEY || 'change-me-local';
const md5 = (s) => crypto.createHash('md5').update(s).digest('base64url');
const exp = () => String(Math.floor(Date.now() / 1000) + 600);
/** HLS directory token of CONTENT_MODEL §7 (CdnSigner.tokenPath). */
function hlsUrl(dir, file) {
  const e = exp();
  return `/ew-media-private/t/${md5(`${e}/ew-media-private/${dir} ${KEY}`)}/${e}/${dir}${file}`;
}
/** Query-style signed URL (CdnSigner.URL). */
function signedUrl(key) {
  const e = exp();
  const uri = `/ew-media-private/${key}`;
  return `${uri}?md5=${md5(`${e}${uri} ${KEY}`)}&expires=${e}`;
}
function req(method, p, headers = {}) {
  const u = new URL(p, LIVE);
  return new Promise((resolve, reject) => {
    const r = http.request(u, { method, headers }, (res) => {
      res.resume();
      res.on('end', () => resolve({ status: res.statusCode, h: res.headers }));
    });
    r.on('error', reject);
    r.end();
  });
}
const liveSkip = !LIVE ? 'EW_CDN_LIVE_URL not set' : false;

test('live: signed HLS playlist — allowed portal origin echoed, foreign origin gets none, no credentials', { skip: liveSkip || (!process.env.EW_CDN_LIVE_HLS_DIR && 'EW_CDN_LIVE_HLS_DIR not set') }, async () => {
  const dir = process.env.EW_CDN_LIVE_HLS_DIR;
  const ok = await req('GET', hlsUrl(dir, 'index.m3u8'), { Origin: PORTAL });
  assert.equal(ok.status, 200);
  assert.equal(ok.h['access-control-allow-origin'], PORTAL);
  assert.equal(ok.h['access-control-allow-credentials'], undefined);
  assert.match(ok.h['vary'] ?? '', /Origin/);
  assert.match(ok.h['access-control-expose-headers'] ?? '', /Content-Range/);
  const game = await req('GET', hlsUrl(dir, 'index.m3u8'), { Origin: GAME });
  assert.equal(game.h['access-control-allow-origin'], GAME);
  const bad = await req('GET', hlsUrl(dir, 'index.m3u8'), { Origin: FOREIGN });
  assert.equal(bad.status, 200);
  assert.equal(bad.h['access-control-allow-origin'], undefined);
  assert.equal(bad.h['access-control-expose-headers'], undefined);
  const tampered = await req('GET', hlsUrl(dir, 'index.m3u8').replace(/\/t\/[A-Za-z0-9_-]{4}/, '/t/AAAA'), { Origin: PORTAL });
  assert.equal(tampered.status, 403, 'token check unchanged');
});

test('live: preflight answered before the token checks (204 + methods/headers only for an allowed origin)', { skip: liveSkip || (!process.env.EW_CDN_LIVE_HLS_DIR && 'EW_CDN_LIVE_HLS_DIR not set') }, async () => {
  const dir = process.env.EW_CDN_LIVE_HLS_DIR;
  const pre = { Origin: PORTAL, 'Access-Control-Request-Method': 'GET', 'Access-Control-Request-Headers': 'range' };
  const ok = await req('OPTIONS', hlsUrl(dir, 'seg_000.ts'), pre);
  assert.equal(ok.status, 204);
  assert.equal(ok.h['access-control-allow-origin'], PORTAL);
  assert.equal(ok.h['access-control-allow-methods'], 'GET, HEAD, OPTIONS');
  assert.match(ok.h['access-control-allow-headers'] ?? '', /Range/i);
  assert.ok(Number(ok.h['access-control-max-age']) > 0);
  const bad = await req('OPTIONS', hlsUrl(dir, 'seg_000.ts'), { ...pre, Origin: FOREIGN });
  assert.equal(bad.status, 204);
  assert.equal(bad.h['access-control-allow-origin'], undefined);
  assert.equal(bad.h['access-control-allow-methods'], undefined);
});

test('live: byte range of a signed MP4 stays 206 with CORS; missing signature stays 403', { skip: liveSkip || (!process.env.EW_CDN_LIVE_MP4_KEY && 'EW_CDN_LIVE_MP4_KEY not set') }, async () => {
  const key = process.env.EW_CDN_LIVE_MP4_KEY;
  const r = await req('GET', signedUrl(key), { Origin: PORTAL, Range: 'bytes=0-99' });
  assert.equal(r.status, 206);
  assert.equal(r.h['content-range']?.startsWith('bytes 0-99/'), true);
  assert.equal(r.h['access-control-allow-origin'], PORTAL);
  assert.equal((await req('GET', `/ew-media-private/${key}`, { Origin: PORTAL })).status, 403);
  assert.equal((await req('HEAD', signedUrl(key), { Origin: PORTAL })).h['access-control-allow-origin'], PORTAL);
});

test('live: public media get CORS for allowed origins only', { skip: liveSkip || (!process.env.EW_CDN_LIVE_PUBLIC_KEY && 'EW_CDN_LIVE_PUBLIC_KEY not set') }, async () => {
  const p = `/ew-media-public/${process.env.EW_CDN_LIVE_PUBLIC_KEY}`;
  const ok = await req('GET', p, { Origin: PORTAL });
  assert.equal(ok.status, 200);
  assert.equal(ok.h['access-control-allow-origin'], PORTAL);
  assert.equal((await req('GET', p, { Origin: FOREIGN })).h['access-control-allow-origin'], undefined);
  assert.equal((await req('GET', p)).h['access-control-allow-origin'], undefined);
});
