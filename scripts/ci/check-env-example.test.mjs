// Tests for check-env-example (F001-AC-02, T003, T026). Run: node --test scripts/ci/check-env-example.test.mjs
import { test } from 'node:test';
import assert from 'node:assert/strict';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { checkFile, checkRepo, moduleKeys, parseDotenv, valueProblem } from './check-env-example.mjs';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');

test('the committed .env.example files declare §4 with local values and .env is ignored (F001-AC-02)', () => {
  assert.deepEqual(checkRepo(root), []);
});

test('parseDotenv keeps keys, drops comments and inline comments', () => {
  assert.deepEqual(parseDotenv('# c\nA_B=1   # note\n\nEW_X=\nbad line\n'), [
    ['A_B', '1', 2],
    ['EW_X', '', 4],
    [null, 'bad line', 5],
  ]);
});

test('a missing required variable is reported', () => {
  const keys = moduleKeys('chat');
  const text = keys.filter((k) => k !== 'EW_DB_CHAT_PURGER_DSN').map((k) => `${k}=`).join('\n');
  assert.deepEqual(checkFile('chat/.env.example', text, keys), ['chat/.env.example: missing EW_DB_CHAT_PURGER_DSN (LOCAL_DEVELOPMENT §4)']);
});

test('a real-looking secret, a remote host or a password in a URL fails on its line', () => {
  const text = [
    'EW_KC_ADMIN_CLIENT_SECRET=s3cr3t-from-prod',
    'EW_DB_X_DSN=postgres://x_app:hunter2@db.prod.internal:5432/x',
    'EW_CORS_ALLOWED_ORIGINS=http://localhost:5173,https://portal.example.com',
    'EW_GAME_IP_HASH_KEY_FILE=/run/secrets/real',
    'EW_ENV=local',
    'EW_ENV=local',
  ].join('\n');
  const got = checkFile('f', text, []).map((p) => p.split(': ').slice(0, 2).join(': '));
  assert.deepEqual(got, [
    'f:1: EW_KC_ADMIN_CLIENT_SECRET',
    'f:2: EW_DB_X_DSN',
    'f:3: EW_CORS_ALLOWED_ORIGINS',
    'f:4: EW_GAME_IP_HASH_KEY_FILE',
    'f:6: EW_ENV declared twice (line 5)',
  ]);
});

test('local sample values pass', () => {
  for (const [k, v] of [
    ['EW_S3_SECRET_KEY', 'test'],
    ['EW_CDN_SIGNING_KEY', 'change-me-local'],
    ['EW_DB_CHAT_DSN', 'postgres://chat_app:change-me-local@localhost:5432/eduworld_chat?sslmode=disable'],
    ['EW_SMTP_FROM', 'no-reply@eduworld.local'],
    ['EW_EFFICACY_PSEUDONYM_KEY_FILE', './deploy/compose/secrets/efficacy_pseudonym_key'],
    ['EW_KC_TOKEN_TIMEOUT', '3s'],
    ['EW_KC_PASSWORD_TIMEOUT', '10s'],
    ['EW_SMTP_PASSWORD', ''],
  ]) {
    assert.equal(valueProblem(k, v), null, `${k}=${v}`);
  }
});
