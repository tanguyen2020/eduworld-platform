// Tests for scripts/dev/tls-fixture.mjs + tls-echo-server.mjs (F092 T030 prep). Certificates are generated at
// test time into the OS temp dir (TEST-ONLY, 1 day) and removed afterwards; nothing is committed.
// Needs the openssl CLI (skipped with a reason otherwise). Run: node --test scripts/dev/tests/
import { test, before, after } from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import crypto from 'node:crypto';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import tls from 'node:tls';
import { generate, insideRepo, REPO_ROOT, FILES, VALID_DAYS } from '../tls-fixture.mjs';
import { start, encodeFrame, decodeFrames } from '../tls-echo-server.mjs';

let hasOpenssl = true;
try { execFileSync(process.env.OPENSSL || 'openssl', ['version'], { stdio: 'ignore' }); } catch { hasOpenssl = false; }
const skip = hasOpenssl ? false : 'openssl CLI not found';

let dir;
let server;
before(async () => {
  if (!hasOpenssl) return;
  dir = fs.mkdtempSync(path.join(os.tmpdir(), 'ew-tls-fixture-test-'));
  generate({ dir });
  server = await start({ dir, port: 0 });
});
after(async () => {
  await server?.close();
  if (dir) fs.rmSync(dir, { recursive: true, force: true });
});

function handshake(port, ca, host = '127.0.0.1') {
  return new Promise((resolve) => {
    const s = tls.connect({ host, servername: 'localhost', port, ca, rejectUnauthorized: true }, () => {
      s.end();
      resolve({ ok: true });
    });
    s.on('error', (e) => resolve({ ok: false, code: e.code }));
  });
}

test('the fixture never goes inside the repository', () => {
  assert.equal(insideRepo(REPO_ROOT), true);
  assert.equal(insideRepo(path.join(REPO_ROOT, 'src', 'game', 'config', 'tls')), true);
  assert.equal(insideRepo(path.join(os.tmpdir(), 'eduworld-tls-fixture')), false);
  assert.throws(() => generate({ dir: path.join(REPO_ROOT, 'tmp', 'tls') }), /refusing to write TEST-ONLY keys inside the repository/);
});

test('certificates are TEST-ONLY, short-lived and name localhost + 127.0.0.1', { skip }, () => {
  const manifest = JSON.parse(fs.readFileSync(path.join(dir, FILES.manifest), 'utf8'));
  assert.equal(manifest.test_only, true);
  for (const leaf of ['trusted', 'rogue', 'selfsigned']) {
    const cert = new crypto.X509Certificate(fs.readFileSync(path.join(dir, FILES[leaf])));
    const lifeMs = Date.parse(cert.validTo) - Date.parse(cert.validFrom);
    assert.ok(lifeMs <= VALID_DAYS * 86400000 + 60000, `${leaf} lives ${lifeMs} ms`);
    assert.match(cert.subjectAltName, /DNS:localhost/);
    assert.match(cert.subjectAltName, /IP Address:127\.0\.0\.1/);
    assert.match(cert.subject, /TEST-ONLY/);
  }
  const bundle = new crypto.X509Certificate(fs.readFileSync(path.join(dir, FILES.bundle)));
  assert.match(bundle.subject, /EduWorld TEST-ONLY trusted CA/);
  assert.equal(bundle.ca, true);
});

test('with the CA bundle as the only trust anchor: trusted accepted, rogue and self-signed rejected', { skip }, async () => {
  const ca = fs.readFileSync(server.bundle);
  assert.deepEqual(await handshake(server.ports.trusted, ca), { ok: true });
  const rogue = await handshake(server.ports.rogue, ca);
  const self = await handshake(server.ports.selfsigned, ca);
  assert.equal(rogue.ok, false);
  assert.equal(self.ok, false);
  assert.match(`${rogue.code} ${self.code}`, /UNABLE_TO_VERIFY_LEAF_SIGNATURE|SELF_SIGNED|UNABLE_TO_GET_ISSUER/);
  const v6 = await handshake(server.ports.trusted, ca, '::1');
  if (v6.code !== 'ECONNREFUSED' && v6.code !== 'EADDRNOTAVAIL') assert.deepEqual(v6, { ok: true }, 'IPv6 loopback listener');
});

test('the trusted listener echoes WebSocket frames and accepts the offered sub-protocol', { skip }, async () => {
  const ca = fs.readFileSync(server.bundle);
  const key = crypto.randomBytes(16).toString('base64');
  const reply = await new Promise((resolve, reject) => {
    const s = tls.connect({ host: '127.0.0.1', servername: 'localhost', port: server.ports.trusted, ca }, () => {
      s.write(`GET /realtime/v1 HTTP/1.1\r\nHost: localhost\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: ${key}\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Protocol: eduworld.v1\r\n\r\n`);
    });
    let buf = Buffer.alloc(0);
    let head = null;
    s.on('data', (chunk) => {
      buf = Buffer.concat([buf, chunk]);
      if (!head) {
        const i = buf.indexOf('\r\n\r\n');
        if (i < 0) return;
        head = buf.subarray(0, i).toString();
        buf = buf.subarray(i + 4);
        const mask = crypto.randomBytes(4);
        const payload = Buffer.from('ping-echo');
        const masked = Buffer.from(payload.map((b, j) => b ^ mask[j % 4]));
        s.write(Buffer.concat([Buffer.from([0x81, 0x80 | payload.length]), mask, masked]));
      }
      const { frames } = decodeFrames(buf);
      if (frames.length) { s.end(); resolve({ head, frame: frames[0] }); }
    });
    s.on('error', reject);
  });
  assert.match(reply.head, /^HTTP\/1\.1 101/);
  assert.match(reply.head, new RegExp(`Sec-WebSocket-Accept: ${crypto.createHash('sha1').update(`${key}258EAFA5-E914-47DA-95CA-C5AB0DC85B11`).digest('base64').replace(/[+/=]/g, '\\$&')}`));
  assert.match(reply.head, /Sec-WebSocket-Protocol: eduworld\.v1/);
  assert.equal(reply.frame.opcode, 1);
  assert.equal(reply.frame.payload.toString(), 'ping-echo');
});

test('frame codec round-trips short, 16-bit and 64-bit lengths', () => {
  for (const n of [5, 300, 70000]) {
    const { frames, rest } = decodeFrames(encodeFrame(2, Buffer.alloc(n, 7)));
    assert.equal(frames.length, 1);
    assert.equal(frames[0].payload.length, n);
    assert.equal(rest.length, 0);
  }
});
