#!/usr/bin/env node
// Toxics for local network-fault tests (WP-10, LOCAL_DEVELOPMENT §6.6) against the opt-in Toxiproxy of
// deploy/compose (profile `chaos`, `make up-chaos`). Only talks to the Toxiproxy admin API; never to the stack.
//
// Usage: node scripts/dev/toxiproxy.mjs <command> [args] [--for=<seconds>]
//   list                                   proxies, enabled flag and toxics
//   reset                                  enable every proxy and remove every toxic (POST /reset)
//   down <proxy|all>                       disable the proxy: open connections close, new ones are refused
//   up <proxy|all>                         enable the proxy again
//   latency <proxy|all> <ms> [jitter_ms]   add delay to the data going back to the client (downstream)
//   bandwidth <proxy|all> <KB/s>           limit downstream throughput
//   timeout <proxy|all> <ms>               stop all data, close after <ms> (0 = hold until removed: black hole)
//   remove <proxy|all> <toxic>             remove one toxic (names: ew_latency, ew_bandwidth, ew_timeout)
// --for=<s> applies the change, waits <s> seconds, then reverts it (down -> up, toxic -> removed), so a test can
// say "cut the network for 120 s" in one call. Admin URL: EW_TOXIPROXY_URL, else EDUWORLD_IT_TOXIPROXY_URL,
// else http://127.0.0.1:8474. Proxies: ew-gateway (REST), ew-realtime (WebSocket) — deploy/toxiproxy/toxiproxy.json.
import path from 'node:path';
import { fileURLToPath } from 'node:url';

export const DEFAULT_URL = 'http://127.0.0.1:8474';
export const PROXIES = ['ew-gateway', 'ew-realtime'];
const NAME_RE = /^[A-Za-z0-9_-]{1,64}$/;
const TOXIC_NAMES = { latency: 'ew_latency', bandwidth: 'ew_bandwidth', timeout: 'ew_timeout' };

export class UsageError extends Error {}

function nonNegInt(value, what) {
  if (!/^\d{1,9}$/.test(String(value ?? ''))) throw new UsageError(`${what} must be a non-negative integer (got "${value ?? ''}")`);
  return Number(value);
}

function targets(proxy) {
  if (proxy === 'all') return [...PROXIES];
  if (!NAME_RE.test(proxy ?? '')) throw new UsageError(`proxy must be "all" or a name like ew-gateway (got "${proxy ?? ''}")`);
  return [proxy];
}

/** argv (without node and script) → { command, args, forSeconds }. */
export function parseArgs(argv) {
  let forSeconds = null;
  const rest = [];
  for (const a of argv) {
    if (a.startsWith('--for=')) forSeconds = nonNegInt(a.slice(6), '--for');
    else if (a.startsWith('--')) throw new UsageError(`unknown option ${a}`);
    else rest.push(a);
  }
  const [command, ...args] = rest;
  if (!command) throw new UsageError('missing command');
  return { command, args, forSeconds };
}

function toxicBody(type, attributes) {
  return { name: TOXIC_NAMES[type], type, stream: 'downstream', toxicity: 1, attributes };
}

/** Command → { apply: [request], revert: [request] }; a request is { method, path, body? }. */
export function plan({ command, args, forSeconds }) {
  const per = (proxy, fn) => targets(proxy).map(fn);
  switch (command) {
    case 'list':
      return { apply: [{ method: 'GET', path: '/proxies' }], revert: [] };
    case 'reset':
      return { apply: [{ method: 'POST', path: '/reset' }], revert: [] };
    case 'down':
    case 'up': {
      const enabled = command === 'up';
      const req = (p, on) => ({ method: 'POST', path: `/proxies/${p}`, body: { enabled: on } });
      return { apply: per(args[0], (p) => req(p, enabled)), revert: forSeconds === null ? [] : per(args[0], (p) => req(p, !enabled)) };
    }
    case 'latency':
    case 'bandwidth':
    case 'timeout': {
      let attributes;
      if (command === 'latency') attributes = { latency: nonNegInt(args[1], 'ms'), jitter: args[2] === undefined ? 0 : nonNegInt(args[2], 'jitter_ms') };
      else if (command === 'bandwidth') attributes = { rate: nonNegInt(args[1], 'KB/s') };
      else attributes = { timeout: nonNegInt(args[1], 'ms') };
      const body = toxicBody(command, attributes);
      return {
        apply: per(args[0], (p) => ({ method: 'POST', path: `/proxies/${p}/toxics`, body })),
        revert: forSeconds === null ? [] : per(args[0], (p) => ({ method: 'DELETE', path: `/proxies/${p}/toxics/${body.name}` })),
      };
    }
    case 'remove': {
      if (!NAME_RE.test(args[1] ?? '')) throw new UsageError(`toxic name required (got "${args[1] ?? ''}")`);
      if (forSeconds !== null) throw new UsageError('--for does not apply to remove');
      return { apply: per(args[0], (p) => ({ method: 'DELETE', path: `/proxies/${p}/toxics/${args[1]}` })), revert: [] };
    }
    default:
      throw new UsageError(`unknown command ${command}`);
  }
}

async function send(fetchImpl, base, req) {
  const res = await fetchImpl(new URL(req.path, base), {
    method: req.method,
    headers: req.body ? { 'content-type': 'application/json' } : {},
    body: req.body ? JSON.stringify(req.body) : undefined,
  });
  const text = await res.text();
  if (!res.ok) throw new Error(`${req.method} ${req.path} -> ${res.status} ${text.trim()}`);
  return text ? JSON.parse(text) : null;
}

/** Runs one command; returns the process exit code. Injectable fetch/sleep/log for tests. */
export async function run(argv, { env = process.env, fetchImpl = globalThis.fetch, sleep = (ms) => new Promise((r) => setTimeout(r, ms)), log = console.log, error = console.error } = {}) {
  let parsed;
  let steps;
  try {
    parsed = parseArgs(argv);
    steps = plan(parsed);
  } catch (e) {
    if (e instanceof UsageError) {
      error(`toxiproxy: ${e.message}\nusage: node scripts/dev/toxiproxy.mjs list|reset|down|up|latency|bandwidth|timeout|remove … [--for=<s>]`);
      return 2;
    }
    throw e;
  }
  const base = env.EW_TOXIPROXY_URL || env.EDUWORLD_IT_TOXIPROXY_URL || DEFAULT_URL;
  try {
    for (const req of steps.apply) {
      const out = await send(fetchImpl, base, req);
      if (parsed.command === 'list') {
        for (const p of Object.values(out ?? {})) {
          const toxics = (p.toxics ?? []).map((t) => `${t.name}(${t.type} ${JSON.stringify(t.attributes)})`).join(', ') || '-';
          log(`${p.name}\t${p.enabled ? 'up' : 'DOWN'}\t${p.listen} -> ${p.upstream}\t${toxics}`);
        }
      } else log(`ok ${req.method} ${req.path}`);
    }
    if (parsed.forSeconds !== null && steps.revert.length) {
      log(`waiting ${parsed.forSeconds} s before reverting`);
      await sleep(parsed.forSeconds * 1000);
      for (const req of steps.revert) {
        await send(fetchImpl, base, req);
        log(`reverted ${req.method} ${req.path}`);
      }
    }
    return 0;
  } catch (e) {
    error(`toxiproxy: ${e.message} (admin API ${base}; is \`make up-chaos\` running?)`);
    return 1;
  }
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  process.exitCode = await run(process.argv.slice(2));
}
