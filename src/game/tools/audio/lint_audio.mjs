#!/usr/bin/env node
// lint_audio (F137 T022, F137-AC-12…AC-16, F137-AC-29; ADR-0106; WORLD_RENDERING §8.4).
// Checks the audio of the game project against src/game/assets/audio/audio_manifest.json and
// src/game/resources/audio/audio_catalog.json:
//   - every audio file under src/game/ (except tests/, addons/, tools/audio/tests/) has exactly one manifest record,
//     and every record has its file (no orphan records);
//   - licence ∈ {CC0-1.0, MIT} (ADR-0106 §4: no Public-Domain without CC0, CC-BY, -SA, -NC, -ND, GPL, paid packs);
//   - sha256 of the committed file matches, the file is Ogg Vorbis (no .wav/.mp3), channels per kind, duration limits
//     (SFX/UI ≤ 1 s, stinger ≤ 3 s), the recorded loudness within ±tolerance of `audio_loudness_targets` and true peak
//     ≤ the maximum; with --measure the loudness is measured again with ffmpeg (ebur128);
//   - catalog: schema, unique ids, every file (and reduced-motion variant) in the manifest with the same kind, the bus
//     of the kind, `visual_cue` on every sfx/ui/stinger event (F137-AC-23), `review.calm = true` (F137-AC-12); every
//     `music_id`/`ambience_id` set in a scene is a catalog id;
//   - with --budget: bytes per `bundle_id` (core ≤ `audio_core_budget`, each zone ≤ `audio_zone_budget`).
// Numbers come from docs/00-overview/CONFIG_DEFAULTS.md (R33). JSON Schemas: tools/audio/schemas/ (ajv from
// scripts/node_modules: run `npm ci --prefix scripts` once).
// Usage: node src/game/tools/audio/lint_audio.mjs [--root=src/game] [--config-defaults=<md>] [--measure]
//        [--ffmpeg=ffmpeg] [--budget] [--json=<report.json>]
// Exit 0 clean, 1 violations, 2 usage/setup error.
import crypto from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import { createRequire } from 'node:module';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import {
  ALLOWED_LICENSES, AUDIO_EXTENSIONS, BUS, CHANNELS, MAX_DURATION_S, MEASURE_MIN_S, SKIPPED_PREFIXES, fromRes,
  inspectOgg, readConfigDefaults,
} from './lib/audio_rules.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const REPO = path.resolve(here, '..', '..', '..', '..');
export const MANIFEST_PATH = 'assets/audio/audio_manifest.json';
export const CATALOG_PATH = 'resources/audio/audio_catalog.json';
const DURATION_SLACK_S = 0.05;
const MEASURE_SLACK_LU = 0.5;

let validators = null;
function schemaValidators() {
  if (validators) return validators;
  const require = createRequire(path.join(REPO, 'scripts', 'package.json'));
  let Ajv;
  let addFormats;
  try {
    Ajv = require('ajv/dist/2020').default;
    addFormats = require('ajv-formats').default;
  } catch {
    throw new Error('ajv is missing: run `npm ci --prefix scripts` first');
  }
  const ajv = new Ajv({ allErrors: true, strict: true });
  addFormats(ajv);
  const load = (name) => JSON.parse(fs.readFileSync(path.join(here, 'schemas', name), 'utf8'));
  validators = { manifest: ajv.compile(load('audio-manifest.schema.json')), catalog: ajv.compile(load('audio-catalog.schema.json')) };
  return validators;
}

const sha256 = (file) => crypto.createHash('sha256').update(fs.readFileSync(file)).digest('hex');

function walk(root, rel = '') {
  const out = [];
  for (const e of fs.readdirSync(path.join(root, rel), { withFileTypes: true })) {
    const p = rel ? `${rel}/${e.name}` : e.name;
    if (SKIPPED_PREFIXES.some((s) => `${p}/`.startsWith(s) || p.startsWith(s))) continue;
    if (e.isDirectory()) out.push(...walk(root, p));
    else out.push(p);
  }
  return out;
}

function readJson(file, label, add) {
  try {
    return JSON.parse(fs.readFileSync(file, 'utf8'));
  } catch (err) {
    add(label, `cannot read JSON: ${err.message}`);
    return null;
  }
}

/** EBU R128 integrated loudness and true peak of `file` (short clips looped to MEASURE_MIN_S, like normalize.sh). */
export function measureLoudness(file, durationS, ffmpeg = 'ffmpeg') {
  const loops = durationS > 0 && durationS < MEASURE_MIN_S ? Math.ceil(MEASURE_MIN_S / durationS) - 1 : 0;
  const args = ['-nostdin', '-hide_banner', '-nostats', ...(loops ? ['-stream_loop', String(loops)] : []), '-i', file,
    '-af', 'ebur128=peak=true', '-f', 'null', '-'];
  const r = spawnSync(ffmpeg, args, { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 });
  if (r.error || r.status !== 0) throw new Error(`ffmpeg failed on ${file}: ${r.error?.message ?? r.stderr.slice(-300)}`);
  const summary = r.stderr.slice(r.stderr.lastIndexOf('Summary:'));
  const i = summary.match(/I:\s+(-?[\d.]+|-inf)\s+LUFS/);
  const tp = summary.match(/True peak:\s+Peak:\s+(-?[\d.]+|-inf)\s+dBFS/);
  if (!i || !tp) throw new Error(`ffmpeg ebur128 summary not found for ${file}`);
  const v = (s) => (s === '-inf' ? -70 : Number(s));
  return { lufs: v(i[1]), truePeak: v(tp[1]) };
}

/**
 * Lint the game project at `root`. Returns {violations: [{path, message}], budget: [{bundle, bytes, limit, ok}], counts}.
 */
export function lintAudio({ root, configDefaults, measure = false, ffmpeg = 'ffmpeg', budget = false }) {
  const violations = [];
  const add = (p, message) => violations.push({ path: p, message });
  const cfg = readConfigDefaults(configDefaults);
  const { manifest: validManifest, catalog: validCatalog } = schemaValidators();

  // --- manifest
  const manifestFile = path.join(root, MANIFEST_PATH);
  const manifest = fs.existsSync(manifestFile) ? readJson(manifestFile, MANIFEST_PATH, add) : null;
  if (!manifest && !fs.existsSync(manifestFile)) add(MANIFEST_PATH, 'manifest is missing (ADR-0106 §6)');
  if (manifest && !validManifest(manifest)) {
    for (const e of validManifest.errors) add(MANIFEST_PATH, `schema: ${e.instancePath || '/'} ${e.message}`);
  }
  const records = new Map();
  for (const rec of manifest?.files ?? []) {
    if (typeof rec?.path !== 'string') continue;
    if (records.has(rec.path)) add(rec.path, 'more than one manifest record for this file');
    records.set(rec.path, rec);
  }

  // --- files on disk
  const audioFiles = walk(root).filter((p) => AUDIO_EXTENSIONS.includes(path.extname(p).toLowerCase()));
  for (const p of audioFiles) {
    if (path.extname(p).toLowerCase() !== '.ogg') add(p, `format ${path.extname(p)} is not allowed: Ogg Vorbis (.ogg) only (ADR-0106 §7)`);
    if (!records.has(p)) add(p, `no record in ${MANIFEST_PATH} (ADR-0106 §6)`);
  }

  // --- records
  for (const [p, rec] of records) {
    const file = path.join(root, p);
    if (!fs.existsSync(file)) {
      add(p, 'manifest record without file (remove the record or restore the file)');
      continue;
    }
    if (!ALLOWED_LICENSES.includes(rec.license)) {
      add(p, `licence "${rec.license}" is not allowed for audio: only ${ALLOWED_LICENSES.join(' or ')} (ADR-0106 §4)`);
    }
    if (rec.license_evidence?.text && !fs.existsSync(path.join(root, rec.license_evidence.text))) {
      add(p, `licence text ${rec.license_evidence.text} is missing`);
    }
    if (typeof rec.sha256 === 'string' && sha256(file) !== rec.sha256) add(p, 'sha256 does not match the committed file');
    const ogg = inspectOgg(fs.readFileSync(file));
    if (!ogg.ok) {
      add(p, `not Ogg Vorbis: ${ogg.reason}`);
      continue;
    }
    const kind = rec.kind;
    if (CHANNELS[kind] && ogg.channels !== CHANNELS[kind]) {
      add(p, `${ogg.channels} channel(s); ${kind} must be ${CHANNELS[kind] === 1 ? 'mono' : 'stereo'} (ADR-0106 §7)`);
    }
    if (rec.channels !== ogg.channels) add(p, `manifest says ${rec.channels} channel(s), file has ${ogg.channels}`);
    if (typeof rec.duration_s === 'number' && Math.abs(rec.duration_s - ogg.durationS) > DURATION_SLACK_S) {
      add(p, `manifest duration ${rec.duration_s} s, file is ${ogg.durationS.toFixed(3)} s`);
    }
    if (MAX_DURATION_S[kind] !== undefined && ogg.durationS > MAX_DURATION_S[kind] + 1e-3) {
      add(p, `${kind} is ${ogg.durationS.toFixed(2)} s, longer than ${MAX_DURATION_S[kind]} s (F137-AC-14)`);
    }
    const target = cfg.targets[kind];
    const checkLoudness = (lufs, tp, what) => {
      if (target !== undefined && Math.abs(lufs - target) > cfg.tolerance + 1e-9) {
        add(p, `${what} loudness ${lufs} LUFS is outside ${target} ±${cfg.tolerance} LU for ${kind} (audio_loudness_targets)`);
      }
      if (tp > cfg.truePeakMax + 1e-9) add(p, `${what} true peak ${tp} dBTP is above ${cfg.truePeakMax} dBTP`);
    };
    if (typeof rec.loudness_lufs === 'number' && typeof rec.true_peak_dbtp === 'number') {
      checkLoudness(rec.loudness_lufs, rec.true_peak_dbtp, 'recorded');
    }
    if (measure) {
      const m = measureLoudness(file, ogg.durationS, ffmpeg);
      checkLoudness(m.lufs, m.truePeak, 'measured');
      if (Math.abs(m.lufs - rec.loudness_lufs) > MEASURE_SLACK_LU) {
        add(p, `measured ${m.lufs} LUFS differs from the manifest (${rec.loudness_lufs}); re-run normalize.sh`);
      }
    }
  }

  // --- catalog
  const catalogFile = path.join(root, CATALOG_PATH);
  const catalog = fs.existsSync(catalogFile) ? readJson(catalogFile, CATALOG_PATH, add) : null;
  const ids = new Set();
  const bundles = new Map();
  if (catalog) {
    if (!validCatalog(catalog)) for (const e of validCatalog.errors) add(CATALOG_PATH, `schema: ${e.instancePath || '/'} ${e.message}`);
    for (const entry of catalog.entries ?? []) {
      const where = `${CATALOG_PATH}#${entry.id}`;
      if (ids.has(entry.id)) add(where, 'duplicate catalog id');
      ids.add(entry.id);
      for (const res of [entry.file, entry.reduced_motion_file].filter(Boolean)) {
        const rel = fromRes(res);
        const rec = records.get(rel);
        if (!rec) {
          add(where, `${res} has no manifest record`);
          continue;
        }
        if (rec.kind !== entry.kind) add(where, `kind ${entry.kind} but the manifest says ${rec.kind} for ${res}`);
        if (rec.review?.calm !== true) add(where, `${res} is not reviewed calm (review.calm = true, F137-AC-12)`);
        if (!bundles.has(entry.bundle_id)) bundles.set(entry.bundle_id, new Set());
        bundles.get(entry.bundle_id).add(rel);
      }
      if (BUS[entry.kind] && entry.bus !== BUS[entry.kind]) add(where, `bus ${entry.bus}; ${entry.kind} plays on ${BUS[entry.kind]}`);
      if (['sfx', 'ui', 'stinger'].includes(entry.kind) && !entry.visual_cue) add(where, 'event without visual_cue (F137-AC-23, NFR-A11Y-001)');
      if (['music', 'ambience'].includes(entry.kind) && entry.loop !== true) add(where, `${entry.kind} must loop`);
    }
  }
  // music_id / ambience_id set in scenes must be catalog ids.
  for (const scene of walk(root).filter((p) => p.endsWith('.tscn'))) {
    const text = fs.readFileSync(path.join(root, scene), 'utf8');
    for (const m of text.matchAll(/^(music_id|ambience_id)\s*=\s*"([^"]*)"/gm)) {
      if (m[2] && !ids.has(m[2])) add(scene, `${m[1]} "${m[2]}" is not an id of ${CATALOG_PATH}`);
    }
  }

  // --- budget
  const report = [];
  if (budget) {
    for (const [bundle, files] of [...bundles].sort()) {
      const bytes = [...files].reduce((s, rel) => s + fs.statSync(path.join(root, rel)).size, 0);
      const limit = bundle === 'core' ? cfg.coreBudget : cfg.zoneBudget;
      const ok = bytes <= limit;
      report.push({ bundle, bytes, limit, ok, files: files.size });
      if (!ok) add(`bundle ${bundle}`, `${(bytes / 1e6).toFixed(2)} MB of audio, over ${(limit / 1e6).toFixed(2)} MB (${bundle === 'core' ? 'audio_core_budget' : 'audio_zone_budget'})`);
    }
  }
  return { violations, budget: report, counts: { files: audioFiles.length, records: records.size, entries: ids.size } };
}

function parseArgs(argv) {
  const opts = { root: path.resolve(here, '..', '..'), configDefaults: '', measure: false, ffmpeg: process.env.AUDIO_FFMPEG || 'ffmpeg', budget: false, json: '' };
  for (const a of argv) {
    const [k, v] = a.split(/=(.*)/s);
    if (k === '--root') opts.root = path.resolve(v);
    else if (k === '--config-defaults') opts.configDefaults = path.resolve(v);
    else if (k === '--measure') opts.measure = true;
    else if (k === '--ffmpeg') opts.ffmpeg = v;
    else if (k === '--budget') opts.budget = true;
    else if (k === '--json') opts.json = v;
    else throw new Error(`unknown argument ${a}`);
  }
  if (!opts.configDefaults) opts.configDefaults = path.join(REPO, 'docs', '00-overview', 'CONFIG_DEFAULTS.md');
  return opts;
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  let opts;
  let result;
  try {
    opts = parseArgs(process.argv.slice(2));
    result = lintAudio(opts);
  } catch (err) {
    console.error(`lint_audio: ${err.message}`);
    process.exit(2);
  }
  for (const v of result.violations) console.error(`lint_audio: ${v.path}: ${v.message}`);
  for (const b of result.budget) {
    console.log(`lint_audio: budget ${b.bundle}: ${(b.bytes / 1e6).toFixed(2)} / ${(b.limit / 1e6).toFixed(2)} MB (${b.files} files) ${b.ok ? 'ok' : 'OVER'}`);
  }
  if (opts.json) fs.writeFileSync(opts.json, `${JSON.stringify(result, null, 2)}\n`);
  const { files, records, entries } = result.counts;
  console.log(`lint_audio: ${files} audio files, ${records} manifest records, ${entries} catalog ids${opts.measure ? ', loudness measured' : ''} — ${result.violations.length} violation(s)`);
  process.exit(result.violations.length ? 1 : 0);
}
