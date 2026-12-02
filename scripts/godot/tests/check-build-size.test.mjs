// Tests of check-build-size.mjs (F133 T009/T012, F133-AC-04, NFR-PERF-006, PERFORMANCE_BUDGET §11). The limits come
// from the owner document (R33); the fixtures use a small budget text so no 300 MB file is written.
// Run: node --test scripts/godot/
import { test } from 'node:test';
import assert from 'node:assert/strict';
import crypto from 'node:crypto';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { parseBudget, measure, renderReport } from '../check-build-size.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const MB = 1_000_000;
const tiny = `## 11. Thời gian tải và dung lượng

| Chỉ số | Mục tiêu (Tầm trung) |
|---|---|
| Bản cài Android (APK/AAB base) | ≤ 0,01 MB |
| Bản cài iOS | ≤ 0,01 MB |
| Web tải đầu (wasm + pck lõi, đã nén) | ≤ 0,02 MB; phần còn lại tải theo vùng |
| Gói nội dung mỗi vùng (PCK) | ≤ 0,01 MB nén |
| Bộ nhớ cache nội dung trên thiết bị | ≤ 1,5 GB, xóa LRU theo vùng ít dùng |

## 12. Pin
`;

function tmp() { return fs.mkdtempSync(path.join(os.tmpdir(), 'bsize-')); }
const rand = (n) => crypto.randomBytes(n);

test('limits are read from PERFORMANCE_BUDGET §11 (build_size: 300/300/40/40 MB, cache 1.5 GB)', () => {
  const doc = fs.readFileSync(path.join(here, '..', '..', '..', 'docs', '08-game-client', 'PERFORMANCE_BUDGET.md'), 'utf8');
  const b = parseBudget(doc);
  assert.equal(b.android, 300 * MB);
  assert.equal(b.ios, 300 * MB);
  assert.equal(b.web, 40 * MB);
  assert.equal(b.bundle, 40 * MB);
  assert.equal(b.cache, 1.5 * 1000 * MB);
  assert.throws(() => parseBudget('## 11. x\n| a | b |\n'), /Android/);
});

test('every platform and bundle over its limit fails; within the limit passes with a report', () => {
  const budget = parseBudget(tiny);
  const d = tmp();
  fs.writeFileSync(path.join(d, 'big.apk'), rand(20_000));
  fs.writeFileSync(path.join(d, 'ok.apk'), rand(5_000));
  fs.writeFileSync(path.join(d, 'big.ipa'), rand(20_000));
  fs.mkdirSync(path.join(d, 'web'));
  fs.writeFileSync(path.join(d, 'web', 'index.wasm'), rand(30_000));
  fs.writeFileSync(path.join(d, 'web', 'index.html'), '<html></html>');
  fs.mkdirSync(path.join(d, 'bundles'));
  fs.writeFileSync(path.join(d, 'bundles', 'a.pck'), rand(20_000));
  fs.writeFileSync(path.join(d, 'bundles', 'b.pck'), Buffer.alloc(50_000)); // compresses well → within "nén" limit
  const rows = measure({ android: [path.join(d, 'big.apk'), path.join(d, 'ok.apk')], ios: [path.join(d, 'big.ipa')],
    web: path.join(d, 'web'), bundles: path.join(d, 'bundles') }, budget);
  const by = Object.fromEntries(rows.map((r) => [r.name, r]));
  assert.equal(by['android big.apk'].ok, false);
  assert.equal(by['android ok.apk'].ok, true);
  assert.equal(by['ios big.ipa'].ok, false);
  assert.equal(by['web first download'].ok, false);
  assert.equal(by['bundle a.pck'].ok, false);
  assert.equal(by['bundle b.pck'].ok, true);
  const text = renderReport(rows, budget);
  assert.match(text, /\| android big\.apk \| .* \| ❌/);
  assert.match(text, /PERFORMANCE_BUDGET.md` §11/);
  fs.rmSync(d, { recursive: true, force: true });
});

test('CLI exits 1 over budget, 0 within it, and writes the report file', () => {
  const d = tmp();
  fs.writeFileSync(path.join(d, 'budget.md'), tiny);
  fs.writeFileSync(path.join(d, 'a.apk'), rand(20_000));
  fs.writeFileSync(path.join(d, 'b.apk'), rand(1_000));
  const run = (...a) => spawnSync(process.execPath, [path.join(here, '..', 'check-build-size.mjs'), `--budget=${path.join(d, 'budget.md')}`, ...a], { encoding: 'utf8' });
  assert.equal(run(`--android=${path.join(d, 'a.apk')}`).status, 1);
  const r = run(`--android=${path.join(d, 'b.apk')}`, `--report=${path.join(d, 'report.md')}`);
  assert.equal(r.status, 0, r.stderr);
  assert.match(fs.readFileSync(path.join(d, 'report.md'), 'utf8'), /\| android b\.apk \|/);
  assert.equal(run().status, 2, 'nothing to measure is a usage error');
  assert.equal(run(`--android=${path.join(d, 'missing.apk')}`).status, 2);
  fs.rmSync(d, { recursive: true, force: true });
});

// F137 T038, F137-AC-29 (TC-PERF-026): the release size report also carries the audio budget of `lint_audio.mjs
// --budget --json` (core ≤ audio_core_budget, each zone ≤ audio_zone_budget — limits from CONFIG_DEFAULTS via the lint,
// R33), and the CLI blocks when one of them, or the Web first download (≤ 40 MB), is over.
test('F137-AC-29: audio budget rows of lint_audio --budget --json block next to the Web first download', () => {
  const budget = parseBudget(tiny);
  const d = tmp();
  fs.mkdirSync(path.join(d, 'web'));
  fs.writeFileSync(path.join(d, 'web', 'index.html'), '<html></html>');
  const audio = { violations: [], budget: [
    { bundle: 'core', bytes: 7 * MB, limit: 6 * MB, ok: false, files: 39 },
    { bundle: 'zone.learning_zone.math', bytes: 1.76 * MB, limit: 8 * MB, ok: true, files: 2 },
  ] };
  const rows = measure({ web: path.join(d, 'web'), audio }, budget);
  const by = Object.fromEntries(rows.map((r) => [r.name, r]));
  assert.equal(by['web first download'].ok, true);
  assert.equal(by['audio core'].ok, false);
  assert.equal(by['audio core'].limit, 6 * MB);
  assert.equal(by['audio zone.learning_zone.math'].ok, true);
  const text = renderReport(rows, budget);
  assert.match(text, /\| audio core \| lint_audio --budget \(39 files\) \| 7\.00 MB \| 6\.00 MB \| ❌ vượt \|/);

  const file = path.join(d, 'audio-budget.json');
  fs.writeFileSync(path.join(d, 'budget.md'), tiny);
  const run = (...a) => spawnSync(process.execPath, [path.join(here, '..', 'check-build-size.mjs'), `--budget=${path.join(d, 'budget.md')}`, ...a], { encoding: 'utf8' });
  fs.writeFileSync(file, JSON.stringify(audio));
  const over = run(`--web=${path.join(d, 'web')}`, `--audio=${file}`);
  assert.equal(over.status, 1);
  assert.match(over.stderr, /audio core 7\.00 MB > 6\.00 MB \(audio_core_budget\)/);
  audio.budget[0] = { ...audio.budget[0], bytes: 3.55 * MB, ok: true };
  fs.writeFileSync(file, JSON.stringify(audio));
  const ok = run(`--web=${path.join(d, 'web')}`, `--audio=${file}`);
  assert.equal(ok.status, 0, ok.stderr);
  assert.match(ok.stdout, /\| audio zone\.learning_zone\.math \|/);
  fs.writeFileSync(file, JSON.stringify({ budget: [] }));
  assert.equal(run(`--web=${path.join(d, 'web')}`, `--audio=${file}`).status, 2, 'a report without budget rows is a usage error (lint run without --budget)');
  fs.rmSync(d, { recursive: true, force: true });
});

// F138 T035, F138-AC-26 (TC-PERF-027): the textured character kit inside the Web core PCK (imported `.glb` scenes +
// atlas of assets/models/chr/textured, read from the PCK file table) stays ≤ `chr_textured_core_budget` (CONFIG_DEFAULTS,
// R33) next to the 40 MB first download; the F068 code meshes (`chr_*.res`) and other kits (`env_*`) are not counted.
/** TEST DOUBLE: a Godot 4.4+ PCK (format 3, relative file base, directory at the end) holding `files` {path: Buffer}. */
function fakePck(files, version = 3) {
  const names = Object.keys(files);
  const header = Buffer.alloc(version === 3 ? 104 : 96);
  header.write('GDPC', 0, 'latin1');
  header.writeUInt32LE(version, 4);
  header.writeUInt32LE(4, 8); header.writeUInt32LE(7, 12); header.writeUInt32LE(2, 16);
  header.writeUInt32LE(2, 20); // PACK_REL_FILEBASE
  const dir = (offsets) => Buffer.concat([u32(names.length), ...names.map((n, i) => {
    const p = Buffer.from(n, 'utf8');
    const padded = Buffer.concat([p, Buffer.alloc((4 - (p.length % 4)) % 4)]);
    return Buffer.concat([u32(padded.length), padded, u64(offsets[i]), u64(files[n].length), Buffer.alloc(16), u32(0)]);
  })]);
  const data = [];
  const offsets = [];
  let at = 0;
  for (const n of names) { offsets.push(at); data.push(files[n]); at += files[n].length; }
  const body = Buffer.concat(data);
  if (version === 3) {
    header.writeBigUInt64LE(BigInt(header.length), 24); // file base
    header.writeBigUInt64LE(BigInt(header.length + body.length), 32); // directory
    return Buffer.concat([header, body, dir(offsets)]);
  }
  const d = dir(offsets);
  header.writeBigUInt64LE(BigInt(header.length + d.length), 24);
  return Buffer.concat([header, d, body]);
}
function u32(n) { const b = Buffer.alloc(4); b.writeUInt32LE(n); return b; }
function u64(n) { const b = Buffer.alloc(8); b.writeBigUInt64LE(BigInt(n)); return b; }

test('F138-AC-26: textured character kit of the Web PCK is measured from its file table against chr_textured_core_budget', async () => {
  const { pckEntries, chrTexturedBytes, parseChrBudget } = await import('../check-build-size.mjs');
  const defaults = fs.readFileSync(path.join(here, '..', '..', '..', 'docs', '00-overview', 'CONFIG_DEFAULTS.md'), 'utf8');
  assert.equal(parseChrBudget(defaults), 4 * MB);
  assert.throws(() => parseChrBudget('| `x` | 1 |'), /chr_textured_core_budget/);
  const files = {
    'res://.godot/imported/chr_body_kid_a.glb-0123456789abcdef0123456789abcdef.scn': rand(30_000),
    '.godot/imported/chr_kit_a_albedo.png-0123456789abcdef0123456789abcdef.s3tc.ctex': rand(10_000),
    'assets/models/chr/textured/anim_kid_a.glb.import': Buffer.from('[remap]\n'),
    'assets/models/chr/chr_body_kid_a.res': rand(50_000),
    '.godot/imported/env_playground_gate_a.glb-0123456789abcdef0123456789abcdef.scn': rand(40_000),
  };
  for (const version of [2, 3]) {
    const pck = fakePck(files, version);
    const entries = pckEntries(pck);
    assert.equal(entries.length, 5, `format ${version}`);
    const counted = chrTexturedBytes(pck);
    assert.equal(counted.files, 3, `format ${version}`);
    assert.ok(counted.bytes > 39_000 && counted.bytes < 41_500, `${counted.bytes}`);
  }
  assert.throws(() => pckEntries(Buffer.from('nope')), /GDPC/);

  const budget = parseBudget(tiny);
  const d = tmp();
  fs.mkdirSync(path.join(d, 'web'));
  fs.writeFileSync(path.join(d, 'web', 'index.pck'), fakePck(files));
  const rows = measure({ web: path.join(d, 'web'), chr: 30_000 }, budget);
  const chr = rows.find((r) => r.name === 'chr textured core');
  assert.equal(chr.ok, false);
  assert.equal(chr.limit, 30_000);
  assert.match(renderReport(rows, budget), /\| chr textured core \| Brotli, 3 files of index\.pck \|/);
  assert.equal(measure({ web: path.join(d, 'web'), chr: 4 * MB }, budget).find((r) => r.name === 'chr textured core').ok, true);
  // CLI: the limit comes from CONFIG_DEFAULTS (--defaults), blocking like the other rows.
  const doc = path.join(d, 'defaults.md');
  fs.writeFileSync(doc, '| `chr_textured_core_budget` | 0,03 (test) | MB nén | code | x | y |\n');
  fs.writeFileSync(path.join(d, 'budget.md'), tiny.replace('≤ 0,02 MB', '≤ 1 MB').replace('≤ 0,01 MB nén', '≤ 1 MB nén'));
  const run = (...a) => spawnSync(process.execPath, [path.join(here, '..', 'check-build-size.mjs'), `--budget=${path.join(d, 'budget.md')}`, ...a], { encoding: 'utf8' });
  const over = run(`--web=${path.join(d, 'web')}`, `--defaults=${doc}`);
  assert.equal(over.status, 1, over.stdout + over.stderr);
  assert.match(over.stderr, /chr textured core .* > 0\.03 MB \(chr_textured_core_budget\)/);
  fs.writeFileSync(doc, '| `chr_textured_core_budget` | 4 (test) | MB nén | code | x | y |\n');
  const ok = run(`--web=${path.join(d, 'web')}`, `--defaults=${doc}`);
  assert.equal(ok.status, 0, ok.stdout + ok.stderr);
  fs.rmSync(d, { recursive: true, force: true });
});

test('F140-AC-16: the social_zone playground content of the Web PCK is measured against the zone package limit (build_size)', async () => {
  const { zoneKitBytes } = await import('../check-build-size.mjs');
  const files = {
    '.godot/imported/prop_playground_slide_a.glb-0123456789abcdef0123456789abcdef.scn': rand(30_000),
    '.godot/imported/env_playground_a_albedo.png-0123456789abcdef0123456789abcdef.s3tc.ctex': rand(10_000),
    '.godot/imported/veg_tree_oak_a.glb-0123456789abcdef0123456789abcdef.scn': rand(5_000),
    'scenes/world/zones/social_zone/Playground.tscn.remap': Buffer.from('[remap]\n'),
    '.godot/exported/133200997/export-0123456789abcdef0123456789abcdef-Playground.scn': rand(8_000),
    'scenes/world/zones/social_zone/navmesh_social_zone.res': rand(4_000),
    '.godot/imported/chr_body_kid_a.glb-0123456789abcdef0123456789abcdef.scn': rand(20_000),
    'assets/models/env/env_social_terrain_a.res': rand(9_000),
  };
  const pck = fakePck(files);
  const counted = zoneKitBytes(pck, 'social_zone');
  assert.equal(counted.files, 6);
  assert.ok(counted.bytes > 57_000 && counted.bytes < 60_000, `${counted.bytes}`);
  const budget = parseBudget(tiny);
  const d = tmp();
  fs.mkdirSync(path.join(d, 'web'));
  fs.writeFileSync(path.join(d, 'web', 'index.pck'), pck);
  const row = measure({ web: path.join(d, 'web') }, budget).find((r) => r.name === 'zone social_zone playground');
  assert.ok(row, 'row of the playground package');
  assert.equal(row.kind, 'bundle');
  assert.equal(row.limit, budget.bundle);
  assert.equal(row.ok, row.bytes <= budget.bundle);
  fs.rmSync(d, { recursive: true, force: true });
});
