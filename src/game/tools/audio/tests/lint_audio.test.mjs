// Tests of lint_audio.mjs, audio_rules.mjs and manifest.mjs (F137 T020/T038; F137-AC-12…AC-16, F137-AC-29;
// TC-UI-017, TC-PERF-026). Fixtures are built in a temp dir: the .ogg files are TEST DOUBLES — Ogg pages with a
// Vorbis identification header and an end granule, no audio data (enough for the format/channel/duration checks;
// the loudness checks use the recorded values, the ffmpeg measure is covered by normalize.test.sh and the CI run).
// Run: node --test src/game/tools/audio/tests/   (after `npm ci --prefix scripts` for ajv)
import { test } from 'node:test';
import assert from 'node:assert/strict';
import crypto from 'node:crypto';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { lintAudio } from '../lint_audio.mjs';
import { inspectOgg, parseConfigDefaults, readConfigDefaults } from '../lib/audio_rules.mjs';
import { mergeMeasurements } from '../manifest.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const LINT = path.join(here, '..', 'lint_audio.mjs');
const REPO = path.resolve(here, '..', '..', '..', '..', '..');
const GAME = path.join(REPO, 'src', 'game');
const REAL_CONFIG = path.join(REPO, 'docs', '00-overview', 'CONFIG_DEFAULTS.md');

/** TEST DOUBLE: a minimal Ogg Vorbis file (identification header page + end page carrying the granule position). */
function fakeOgg({ channels = 1, rate = 44100, seconds = 0.2, codec = 'vorbis', salt = '' } = {}) {
  const page = (type, granule, seq, body) => {
    const h = Buffer.alloc(27 + 1);
    h.write('OggS', 0, 'latin1');
    h[5] = type;
    h.writeBigInt64LE(BigInt(granule), 6);
    h.writeUInt32LE(7, 14);
    h.writeUInt32LE(seq, 18);
    h[26] = 1;
    h[27] = body.length;
    return Buffer.concat([h, body]);
  };
  const id = Buffer.alloc(30);
  if (codec === 'opus') id.write('OpusHead', 0, 'latin1');
  else {
    id.write('\x01vorbis', 0, 'latin1');
    id[11] = channels;
    id.writeUInt32LE(rate, 12);
  }
  return Buffer.concat([page(2, 0, 0, id), page(4, Math.round(seconds * rate), 1, Buffer.from(`x${salt}`))]);
}

const CONFIG = `| Tham số | Giá trị | Đơn vị | Nơi | Trạng thái | Sở hữu |
|---|---|---|---|---|---|
| \`audio_loudness_targets\` | nhạc −20 LUFS; ambience −26 LUFS; SFX/UI/stinger −18 LUFS; true peak ≤ −1 dBTP; dung sai ±1 LU | LUFS / dBTP | code | x | x |
| \`audio_core_budget\` | 6 (âm thanh lõi) | MB nén | code | x | x |
| \`audio_zone_budget\` | 8 (mỗi vùng) | MB nén | code | x | x |
`;

const sha = (b) => crypto.createHash('sha256').update(b).digest('hex');

function record(rel, bytes, over = {}) {
  const kind = over.kind ?? 'ui';
  return {
    path: rel,
    source_url: 'https://kenney.nl/assets/interface-sounds',
    source_file: 'Audio/drop_002.ogg',
    author: 'Kenney',
    license: 'CC0-1.0',
    license_evidence: { page: 'License: Creative Commons CC0' },
    sha256: sha(bytes),
    source_sha256: sha(Buffer.from('source')),
    retrieved: '2026-11-29',
    kind,
    loudness_lufs: { music: -20, ambience: -26 }[kind] ?? -18,
    true_peak_dbtp: -2,
    duration_s: 0.2,
    channels: 1,
    review: { calm: true, reviewer: 'test', date: '2026-11-29' },
    ...over,
  };
}

/** A valid fixture project (one UI sound, one music loop, catalog, a zone scene) in a temp dir. */
function project({ config = CONFIG } = {}) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'lint-audio-'));
  const write = (rel, data) => {
    fs.mkdirSync(path.dirname(path.join(root, rel)), { recursive: true });
    fs.writeFileSync(path.join(root, rel), data);
  };
  const tap = fakeOgg({ seconds: 0.2 });
  const music = fakeOgg({ channels: 2, seconds: 60 });
  write('assets/audio/ui/ui_tap_a.ogg', tap);
  write('assets/audio/music/music_hub_a.ogg', music);
  const manifest = {
    version: 1,
    files: [
      record('assets/audio/ui/ui_tap_a.ogg', tap),
      record('assets/audio/music/music_hub_a.ogg', music, { kind: 'music', channels: 2, duration_s: 60, true_peak_dbtp: -5 }),
    ],
  };
  const catalog = {
    version: 1,
    entries: [
      { id: 'ui_tap', kind: 'ui', file: 'res://assets/audio/ui/ui_tap_a.ogg', bus: 'SFX', bundle_id: 'core', loop: false, visual_cue: 'button_pressed' },
      { id: 'hub', kind: 'music', file: 'res://assets/audio/music/music_hub_a.ogg', bus: 'Music', bundle_id: 'core', loop: true },
    ],
  };
  write('scenes/world/zones/main_hub/Zone.tscn', '[node name="Zone"]\nmusic_id = "hub"\n');
  write('cfg.md', config);
  const save = () => {
    write('assets/audio/audio_manifest.json', JSON.stringify(manifest, null, 2));
    write('resources/audio/audio_catalog.json', JSON.stringify(catalog, null, 2));
  };
  save();
  const run = (opts = {}) => {
    save();
    return lintAudio({ root, configDefaults: path.join(root, 'cfg.md'), ...opts });
  };
  return { root, write, manifest, catalog, run };
}

const messages = (r) => r.violations.map((v) => `${v.path}: ${v.message}`);
const expectOne = (r, re) => {
  const hit = messages(r).filter((m) => re.test(m));
  assert.ok(hit.length >= 1, `expected ${re} in ${JSON.stringify(messages(r), null, 1)}`);
};

test('CONFIG_DEFAULTS owner values are read, not hard-coded (R33)', () => {
  const real = readConfigDefaults(REAL_CONFIG);
  assert.deepEqual(real.targets, { music: -20, ambience: -26, sfx: -18, ui: -18, stinger: -18 });
  assert.equal(real.truePeakMax, -1);
  assert.equal(real.tolerance, 1);
  assert.equal(real.coreBudget, 6e6);
  assert.equal(real.zoneBudget, 8e6);
  assert.throws(() => parseConfigDefaults('| `x` | 1 |'), /audio_loudness_targets/);
});

test('inspectOgg reads Vorbis channels, rate and duration; rejects Opus and non-Ogg', () => {
  const info = inspectOgg(fakeOgg({ channels: 2, rate: 48000, seconds: 1.5 }));
  assert.deepEqual({ ok: info.ok, ch: info.channels, sr: info.sampleRate, d: info.durationS }, { ok: true, ch: 2, sr: 48000, d: 1.5 });
  assert.match(inspectOgg(fakeOgg({ codec: 'opus' })).reason, /Opus/);
  assert.match(inspectOgg(Buffer.from('RIFF....WAVEfmt ' + ' '.repeat(60))).reason, /not an Ogg/);
});

test('a valid project has no violation (F137-AC-13)', () => {
  const p = project();
  const r = p.run({ budget: true });
  assert.deepEqual(messages(r), []);
  assert.equal(r.counts.files, 2);
  assert.deepEqual(r.budget.map((b) => [b.bundle, b.ok]), [['core', true]]);
});

test('an audio file without a manifest record fails with its path', () => {
  const p = project();
  p.write('assets/audio/sfx/sfx_new_a.ogg', fakeOgg());
  expectOne(p.run(), /^assets\/audio\/sfx\/sfx_new_a\.ogg: no record/);
});

test('licences outside CC0-1.0/MIT fail: CC-BY-4.0, Public-Domain, CC-BY-SA (ADR-0106 §4)', () => {
  for (const license of ['CC-BY-4.0', 'Public-Domain', 'CC-BY-SA-4.0', 'OGA-BY-3.0']) {
    const p = project();
    p.manifest.files[0].license = license;
    expectOne(p.run(), new RegExp(`ui_tap_a\\.ogg: licence "${license}" is not allowed`));
  }
  const ok = project();
  ok.manifest.files[0].license = 'MIT';
  assert.deepEqual(messages(ok.run()), []);
});

test('sha256 mismatch fails', () => {
  const p = project();
  p.write('assets/audio/ui/ui_tap_a.ogg', fakeOgg({ salt: 'changed' }));
  expectOne(p.run(), /ui_tap_a\.ogg: sha256 does not match/);
});

test('.wav / .mp3 anywhere in the project fail (Ogg Vorbis only), tests/ and addons/ are skipped', () => {
  const p = project();
  p.write('scenes/sounds/beep.wav', Buffer.from('RIFF'));
  p.write('assets/audio/music/song.mp3', Buffer.from('ID3'));
  p.write('tests/fixtures/audio/tone.wav', Buffer.from('RIFF'));
  p.write('addons/x/click.mp3', Buffer.from('ID3'));
  const r = p.run();
  expectOne(r, /^scenes\/sounds\/beep\.wav: format \.wav is not allowed/);
  expectOne(r, /^assets\/audio\/music\/song\.mp3: format \.mp3/);
  assert.ok(!messages(r).some((m) => m.startsWith('tests/') || m.startsWith('addons/')));
});

test('an Ogg Opus file recorded as audio fails the format check', () => {
  const p = project();
  const opus = fakeOgg({ codec: 'opus' });
  p.write('assets/audio/ui/ui_tap_a.ogg', opus);
  p.manifest.files[0].sha256 = sha(opus);
  expectOne(p.run(), /ui_tap_a\.ogg: not Ogg Vorbis: Ogg Opus/);
});

test('SFX/UI longer than 1 s and stingers longer than 3 s fail (F137-AC-14)', () => {
  const p = project();
  const long = fakeOgg({ seconds: 2 });
  p.write('assets/audio/ui/ui_tap_a.ogg', long);
  Object.assign(p.manifest.files[0], { sha256: sha(long), duration_s: 2 });
  expectOne(p.run(), /ui_tap_a\.ogg: ui is 2\.00 s, longer than 1 s/);
  const s = project();
  const st = fakeOgg({ seconds: 3.5 });
  s.write('assets/audio/sfx/stinger_win_a.ogg', st);
  s.manifest.files.push(record('assets/audio/sfx/stinger_win_a.ogg', st, { kind: 'stinger', duration_s: 3.5 }));
  expectOne(s.run(), /stinger_win_a\.ogg: stinger is 3\.50 s, longer than 3 s/);
});

test('channels per kind: SFX/UI mono, music/ambience stereo; manifest must match the file', () => {
  const p = project();
  const stereo = fakeOgg({ channels: 2 });
  p.write('assets/audio/ui/ui_tap_a.ogg', stereo);
  p.manifest.files[0].sha256 = sha(stereo);
  const r = p.run();
  expectOne(r, /ui_tap_a\.ogg: 2 channel\(s\); ui must be mono/);
  expectOne(r, /manifest says 1 channel\(s\), file has 2/);
});

test('loudness outside target ±1 LU (−10 LUFS) and true peak above −1 dBTP fail', () => {
  const p = project();
  p.manifest.files[0].loudness_lufs = -10;
  p.manifest.files[0].true_peak_dbtp = 0;
  const r = p.run();
  expectOne(r, /recorded loudness -10 LUFS is outside -18 ±1 LU for ui/);
  expectOne(r, /recorded true peak 0 dBTP is above -1 dBTP/);
  const edge = project();
  edge.manifest.files[1].loudness_lufs = -21; // music −20 ±1: edge accepted
  assert.deepEqual(messages(edge.run()), []);
});

test('manifest record without file (orphan) and duplicate records fail', () => {
  const p = project();
  p.manifest.files.push(record('assets/audio/sfx/sfx_gone_a.ogg', Buffer.from('x')));
  p.manifest.files.push({ ...p.manifest.files[0] });
  const r = p.run();
  expectOne(r, /sfx_gone_a\.ogg: manifest record without file/);
  expectOne(r, /ui_tap_a\.ogg: more than one manifest record/);
});

test('schema: missing licence evidence, unbounded strings and bad paths fail (R28)', () => {
  const p = project();
  delete p.manifest.files[0].license_evidence;
  p.manifest.files[1].author = 'a'.repeat(201);
  p.manifest.files[1].path = 'assets/audio/music/Bad Name.ogg';
  const r = p.run();
  expectOne(r, /audio_manifest\.json: schema: \/files\/0 must have required property 'license_evidence'/);
  expectOne(r, /schema: \/files\/1\/author must NOT have more than 200 characters/);
  expectOne(r, /schema: \/files\/1\/path must match pattern/);
});

test('catalog: unknown file, kind/bus mismatch, missing visual_cue, review.calm false, scene id not in catalog', () => {
  const p = project();
  p.catalog.entries.push({ id: 'ui_new', kind: 'ui', file: 'res://assets/audio/ui/ui_new_a.ogg', bus: 'SFX', bundle_id: 'core', loop: false, visual_cue: 'x' });
  p.catalog.entries[0].bus = 'Music';
  delete p.catalog.entries[0].visual_cue;
  p.manifest.files[1].review.calm = false;
  p.write('scenes/world/zones/math/Zone.tscn', 'music_id = "zone.math"\nambience_id = ""\n');
  const r = p.run();
  expectOne(r, /#ui_new: res:\/\/assets\/audio\/ui\/ui_new_a\.ogg has no manifest record/);
  expectOne(r, /#ui_tap: bus Music; ui plays on SFX/);
  expectOne(r, /#ui_tap: event without visual_cue/);
  expectOne(r, /#hub: .*not reviewed calm/);
  expectOne(r, /math\/Zone\.tscn: music_id "zone\.math" is not an id/);
  assert.ok(!messages(r).some((m) => /ambience_id ""/.test(m)), 'an empty id keeps the zone music (no error)');
});

test('budget: core over audio_core_budget and a zone over audio_zone_budget fail (F137-AC-29)', () => {
  const tiny = CONFIG.replace('| 6 (âm thanh lõi)', '| 0.0001 (âm thanh lõi)').replace('| 8 (mỗi vùng)', '| 0.00005 (mỗi vùng)');
  const p = project({ config: tiny });
  const amb = fakeOgg({ channels: 2, seconds: 30, salt: 'y'.repeat(80) });
  p.write('assets/audio/ambience/amb_math_a.ogg', amb);
  p.manifest.files.push(record('assets/audio/ambience/amb_math_a.ogg', amb, { kind: 'ambience', channels: 2, duration_s: 30 }));
  p.catalog.entries.push({ id: 'amb.learning_zone.math', kind: 'ambience', file: 'res://assets/audio/ambience/amb_math_a.ogg', bus: 'SFX', bundle_id: 'zone.learning_zone.math', loop: true });
  const r = p.run({ budget: true });
  expectOne(r, /^bundle core: .* over 0\.00 MB \(audio_core_budget\)/);
  expectOne(r, /^bundle zone\.learning_zone\.math: .*audio_zone_budget/);
  assert.equal(r.budget.length, 2);
});

test('CLI exit codes: 0 clean, 1 violations, 2 setup error', () => {
  const p = project();
  p.run();
  const cli = (...a) => spawnSync(process.execPath, [LINT, `--root=${p.root}`, `--config-defaults=${path.join(p.root, 'cfg.md')}`, ...a], { encoding: 'utf8' });
  const ok = cli('--budget');
  assert.equal(ok.status, 0, ok.stderr);
  assert.match(ok.stdout, /0 violation\(s\)/);
  p.write('assets/audio/ui/extra.wav', Buffer.from('RIFF'));
  const bad = cli();
  assert.equal(bad.status, 1);
  assert.match(bad.stderr, /lint_audio: assets\/audio\/ui\/extra\.wav: format \.wav/);
  const setup = spawnSync(process.execPath, [LINT, `--root=${p.root}`, '--config-defaults=/nope.md'], { encoding: 'utf8' });
  assert.equal(setup.status, 2);
});

test('manifest merge writes normalize.sh measurements and refuses unknown files (F137-AC-15)', () => {
  const m = { version: 1, files: [record('assets/audio/ui/ui_tap_a.ogg', Buffer.from('a'))] };
  const line = JSON.stringify({ out: '/out/assets/audio/ui/ui_tap_a.ogg', sha256: 'b'.repeat(64), loudness_lufs: -18.1, true_peak_dbtp: -2.4, duration_s: 0.188, channels: 1, sample_rate: 44100 });
  const out = mergeMeasurements(m, [line], '/out/');
  assert.equal(out.files[0].loudness_lufs, -18.1);
  assert.equal(out.files[0].sha256, 'b'.repeat(64));
  assert.equal(out.files[0].license, 'CC0-1.0', 'licence fields untouched');
  assert.throws(() => mergeMeasurements(m, [line.replace('ui_tap_a', 'ui_x_a')], '/out/'), /no manifest record/);
});

test('the committed game audio passes the lint (manifest ↔ files ↔ sha256 ↔ licence ↔ catalog ↔ budget)', () => {
  const r = lintAudio({ root: GAME, configDefaults: REAL_CONFIG, budget: true });
  assert.deepEqual(messages(r), []);
  assert.ok(r.counts.records > 0);
  for (const b of r.budget) assert.ok(b.ok, `${b.bundle} ${b.bytes}`);
});
