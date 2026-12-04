#!/usr/bin/env node
// F001-AC-02 (T003, T026): the committed `.env.example` files declare every required variable of
// docs/11-operations/LOCAL_DEVELOPMENT.md §4 with local-only values, and the real `.env` files are git-ignored.
// Only `.env.example` files are read; a real `.env` is never opened (it is checked with `git check-ignore`).
// Run: node scripts/ci/check-env-example.mjs [repo root]
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

export const MODULES = ['identity', 'learning', 'game', 'competition', 'chat'];

// Variables of the §4 table every root `.env.example` carries besides the root dotenv block (T003).
const ROOT_TABLE_KEYS = ['EW_HTTP_ADDR', 'EW_ADMIN_ADDR', 'EW_WORKER_PROFILE', 'EW_KC_ADMIN_CLIENT_ID', 'EW_KC_ADMIN_CLIENT_SECRET'];

// Per-module variables (T026: DSN of every role, Valkey ACL user; module-specific roles of §4).
export function moduleKeys(mod) {
  const m = mod.toUpperCase();
  const keys = [`EW_DB_${m}_DSN`, `EW_DB_${m}_READ_DSN`, `EW_DB_${m}_PLATFORM_DSN`, `EW_DB_${m}_RELAY_DSN`, `EW_DB_${m}_MIGRATOR_DSN`,
    `EW_VALKEY_${m}_USER`];
  if (mod === 'chat') keys.push('EW_DB_CHAT_PURGER_DSN');
  if (mod === 'identity') keys.push('EW_DB_IDENTITY_PARTITION_ADMIN_DSN');
  return keys;
}

// parseDotenv returns the [key, value, line] entries of a dotenv text (comments and blank lines skipped, inline
// "  # comment" removed).
export function parseDotenv(text) {
  const out = [];
  text.split(/\r?\n/).forEach((raw, i) => {
    const line = raw.trim();
    if (!line || line.startsWith('#')) return;
    const m = /^([A-Z][A-Z0-9_]*)=(.*)$/.exec(line);
    if (!m) {
      out.push([null, line, i + 1]);
      return;
    }
    out.push([m[1], m[2].replace(/\s+#.*$/, '').trim(), i + 1]);
  });
  return out;
}

// docBlocks returns the dotenv code blocks of §4 of LOCAL_DEVELOPMENT.md: [root block, chat example block].
export function docBlocks(md) {
  const start = md.indexOf('## 4. Biến môi trường');
  const end = md.indexOf('\n## 5', start);
  const sec = md.slice(start, end < 0 ? undefined : end);
  return [...sec.matchAll(/```dotenv\n([\s\S]*?)```/g)].map((m) => m[1]);
}

const LOCAL_HOSTS = new Set(['localhost', '127.0.0.1', '::1']);

// valueProblem says why a value is not a local-only sample, or returns null.
export function valueProblem(key, value) {
  if (value === '') return null;
  if (/_FILE$/.test(key)) {
    return value.startsWith('./deploy/compose/secrets/') ? null : 'a *_FILE value must be empty or under ./deploy/compose/secrets/';
  }
  // a *_TIMEOUT is a duration even when its name says PASSWORD (EW_KC_PASSWORD_TIMEOUT)
  if (/(SECRET|PASSWORD|SIGNING_KEY|CURSOR_KEY|_TOKEN$)/.test(key) && !/_TIMEOUT$/.test(key)) {
    return value === 'test' || value.includes('change-me') ? null : 'a secret must be empty, "test" (floci) or a change-me placeholder';
  }
  for (const item of value.split(',')) {
    const url = /^[a-z][a-z0-9+]*:\/\/([^/?#]*)/i.exec(item.trim());
    if (!url) continue;
    const auth = url[1].split('@');
    const host = auth[auth.length - 1].replace(/:\d+$/, '').replace(/^\[|\]$/g, '');
    if (auth.length > 1 && !/:change-me/.test(auth[0]) && auth[0].includes(':')) return 'a URL password must be a change-me placeholder';
    if (!LOCAL_HOSTS.has(host) && !host.endsWith('.local')) return `the host ${host} is not local`;
  }
  return null;
}

// checkFile returns the problems of one `.env.example` text against its required keys.
export function checkFile(name, text, required) {
  const problems = [];
  const seen = new Map();
  for (const [key, value, line] of parseDotenv(text)) {
    if (key === null) {
      problems.push(`${name}:${line}: not KEY=value`);
      continue;
    }
    if (seen.has(key)) problems.push(`${name}:${line}: ${key} declared twice (line ${seen.get(key)})`);
    seen.set(key, line);
    const p = valueProblem(key, value);
    if (p) problems.push(`${name}:${line}: ${key}: ${p}`);
  }
  for (const key of required) {
    if (!seen.has(key)) problems.push(`${name}: missing ${key} (LOCAL_DEVELOPMENT §4)`);
  }
  return problems;
}

function git(root, args) {
  try {
    execFileSync('git', args, { cwd: root, stdio: 'ignore' });
    return true;
  } catch {
    return false;
  }
}

// checkRepo checks the root and module `.env.example` files of root and the ignore rules of the real `.env`.
export function checkRepo(root) {
  const problems = [];
  const md = fs.readFileSync(path.join(root, 'docs/11-operations/LOCAL_DEVELOPMENT.md'), 'utf8');
  const blocks = docBlocks(md);
  if (blocks.length < 2) return ['LOCAL_DEVELOPMENT §4: the root and chat dotenv blocks were not found'];
  const rootKeys = [...parseDotenv(blocks[0]).map(([k]) => k).filter(Boolean), ...ROOT_TABLE_KEYS];
  const chatKeys = parseDotenv(blocks[1]).map(([k]) => k).filter(Boolean);
  const files = [['.env.example', rootKeys]];
  for (const mod of MODULES) {
    const req = moduleKeys(mod);
    files.push([`src/backend/modules/${mod}/.env.example`, mod === 'chat' ? [...new Set([...req, ...chatKeys])] : req]);
  }
  for (const [rel, required] of files) {
    const abs = path.join(root, rel);
    if (!fs.existsSync(abs)) {
      problems.push(`${rel}: missing`);
      continue;
    }
    problems.push(...checkFile(rel, fs.readFileSync(abs, 'utf8'), required));
    if (!git(root, ['ls-files', '--error-unmatch', rel])) problems.push(`${rel}: not tracked by git`);
    if (git(root, ['check-ignore', '-q', '--no-index', rel])) problems.push(`${rel}: ignored by .gitignore (it must be committed)`);
    const real = path.join(path.dirname(rel), '.env');
    if (!git(root, ['check-ignore', '-q', '--no-index', real])) problems.push(`${real}: not ignored by .gitignore (AGENTS R4)`);
  }
  return problems;
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const root = path.resolve(process.argv[2] ?? path.join(path.dirname(fileURLToPath(import.meta.url)), '../..'));
  const problems = checkRepo(root);
  for (const p of problems) console.error(p);
  console.log(`check-env-example: ${1 + MODULES.length} files, ${problems.length} problem(s)`);
  process.exit(problems.length ? 1 : 0);
}
