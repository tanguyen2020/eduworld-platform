#!/usr/bin/env node
// TEST-ONLY TLS + WebSocket echo server for the F092 T030 client test (LOCAL_DEVELOPMENT §6.7). Serves the
// certificates of scripts/dev/tls-fixture.mjs on loopback: one listener per leaf (trusted, rogue, selfsigned).
// A client with TLSOptions.client(<ca-bundle.pem>) must reach "open" on the trusted URL and fail the TLS handshake
// on the other two. Each listener answers GET with "ok" and echoes WebSocket text/binary frames (first offered
// sub-protocol is accepted). Prints one JSON line {"ready":true,…} with the URLs, then runs until killed.
// Usage: node scripts/dev/tls-echo-server.mjs [--dir=<fixture dir>] [--port=18443] [--generate]
//   ports: trusted = port, rogue = port+1, selfsigned = port+2 (--port=0 picks free ports).
//   --generate (re)creates the fixture first; without it a missing fixture is generated too.
import crypto from 'node:crypto';
import fs from 'node:fs';
import https from 'node:https';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { DEFAULT_DIR, FILES, generate } from './tls-fixture.mjs';

const WS_GUID = '258EAFA5-E914-47DA-95CA-C5AB0DC85B11';
export const LEAVES = ['trusted', 'rogue', 'selfsigned'];

/** Minimal RFC 6455 framing: decode client frames (masked), encode server frames (unmasked). */
export function encodeFrame(opcode, payload) {
  const len = payload.length;
  let head;
  if (len < 126) head = Buffer.from([0x80 | opcode, len]);
  else if (len < 65536) { head = Buffer.alloc(4); head[0] = 0x80 | opcode; head[1] = 126; head.writeUInt16BE(len, 2); }
  else { head = Buffer.alloc(10); head[0] = 0x80 | opcode; head[1] = 127; head.writeBigUInt64BE(BigInt(len), 2); }
  return Buffer.concat([head, payload]);
}

export function decodeFrames(buf) {
  const frames = [];
  let off = 0;
  while (buf.length - off >= 2) {
    const opcode = buf[off] & 0x0f;
    const masked = (buf[off + 1] & 0x80) !== 0;
    let len = buf[off + 1] & 0x7f;
    let p = off + 2;
    if (len === 126) { if (buf.length < p + 2) break; len = buf.readUInt16BE(p); p += 2; }
    else if (len === 127) { if (buf.length < p + 8) break; len = Number(buf.readBigUInt64BE(p)); p += 8; }
    const maskLen = masked ? 4 : 0;
    if (buf.length < p + maskLen + len) break;
    const mask = masked ? buf.subarray(p, p + 4) : null;
    const payload = Buffer.from(buf.subarray(p + maskLen, p + maskLen + len));
    if (mask) for (let i = 0; i < payload.length; i++) payload[i] ^= mask[i % 4];
    frames.push({ opcode, payload });
    off = p + maskLen + len;
  }
  return { frames, rest: buf.subarray(off) };
}

function onUpgrade(req, socket) {
  const key = req.headers['sec-websocket-key'];
  if (!key || String(req.headers.upgrade).toLowerCase() !== 'websocket') { socket.destroy(); return; }
  const accept = crypto.createHash('sha1').update(key + WS_GUID).digest('base64');
  const proto = String(req.headers['sec-websocket-protocol'] ?? '').split(',')[0].trim();
  socket.write(['HTTP/1.1 101 Switching Protocols', 'Upgrade: websocket', 'Connection: Upgrade',
    `Sec-WebSocket-Accept: ${accept}`, ...(proto ? [`Sec-WebSocket-Protocol: ${proto}`] : []), '', ''].join('\r\n'));
  let pending = Buffer.alloc(0);
  socket.on('data', (chunk) => {
    const { frames, rest } = decodeFrames(Buffer.concat([pending, chunk]));
    pending = rest;
    for (const f of frames) {
      if (f.opcode === 0x8) { socket.end(encodeFrame(0x8, f.payload.subarray(0, 2))); return; }
      if (f.opcode === 0x9) socket.write(encodeFrame(0xa, f.payload));
      else if (f.opcode === 0x1 || f.opcode === 0x2) socket.write(encodeFrame(f.opcode, f.payload));
    }
  });
  socket.on('error', () => socket.destroy());
}

function listen(server, port, host) {
  return new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(port, host, () => { server.off('error', reject); resolve(server.address().port); });
  });
}

/** Starts the three listeners on loopback only (127.0.0.1, plus ::1 when the host has IPv6, so "localhost"
 *  works whichever address the client resolves first); resolves { urls, ports, bundle, close() }. */
export async function start({ dir = DEFAULT_DIR, port = 18443, regenerate = false } = {}) {
  if (regenerate || !fs.existsSync(path.join(dir, FILES.manifest))) generate({ dir });
  const key = fs.readFileSync(path.join(dir, FILES.key));
  const servers = [];
  const ports = {};
  for (const [i, leaf] of LEAVES.entries()) {
    const make = () => {
      const server = https.createServer({ key, cert: fs.readFileSync(path.join(dir, FILES[leaf])) }, (req, res) => {
        res.writeHead(200, { 'content-type': 'text/plain' });
        res.end('ok\n');
      });
      server.on('upgrade', onUpgrade);
      server.on('tlsClientError', () => {}); // expected for rogue/selfsigned: the client aborts the handshake
      return server;
    };
    const v4 = make();
    ports[leaf] = await listen(v4, port === 0 ? 0 : port + i, '127.0.0.1');
    servers.push(v4);
    const v6 = make();
    try {
      await listen(v6, ports[leaf], '::1');
      servers.push(v6);
    } catch {
      // no IPv6 loopback on this host: 127.0.0.1 alone is enough
    }
  }
  const urls = Object.fromEntries(LEAVES.map((l) => [l, `wss://localhost:${ports[l]}/`]));
  return {
    urls,
    ports,
    bundle: path.join(dir, FILES.bundle),
    close: () => Promise.all(servers.map((s) => new Promise((r) => { s.closeAllConnections?.(); s.close(() => r()); }))),
  };
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const arg = (name) => process.argv.slice(2).find((a) => a.startsWith(`--${name}=`))?.slice(name.length + 3);
  const port = arg('port') === undefined ? 18443 : Number(arg('port'));
  if (!Number.isInteger(port) || port < 0 || port > 65533) {
    console.error('tls-echo-server: --port must be 0..65533');
    process.exit(2);
  }
  try {
    const s = await start({ dir: arg('dir') ? path.resolve(arg('dir')) : DEFAULT_DIR, port, regenerate: process.argv.includes('--generate') });
    console.log(JSON.stringify({ ready: true, test_only: true, bundle: s.bundle, urls: s.urls }));
    const stop = () => s.close().then(() => process.exit(0));
    process.on('SIGINT', stop);
    process.on('SIGTERM', stop);
  } catch (e) {
    console.error(`tls-echo-server: ${e.message}`);
    process.exit(1);
  }
}
