#!/usr/bin/env node
// manifest.mjs (F137 T023, F137-AC-15): write the measurements printed by normalize.sh into audio_manifest.json.
//   sh normalize.sh ... > results.jsonl            (one JSON line per file, "out" = path of the written .ogg)
//   node src/game/tools/audio/manifest.mjs merge results.jsonl [--root=src/game] [--strip=<prefix of "out">]
// For each line the record whose `path` equals `out` (after removing --strip and making it relative to the root) gets
// sha256, loudness_lufs, true_peak_dbtp, duration_s, channels and sample_rate; the source fields (URL, author,
// licence, evidence, review) stay as written by the person who checked the licence. Unknown paths are an error, so a
// file never enters the manifest without its licence record.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { MANIFEST_PATH } from './lint_audio.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));

/** Returns the updated manifest object (pure, for tests). */
export function mergeMeasurements(manifest, lines, strip = '') {
  const byPath = new Map(manifest.files.map((r) => [r.path, r]));
  for (const line of lines) {
    const m = JSON.parse(line);
    const rel = String(m.out).replace(strip, '').replace(/^\/+/, '');
    const rec = byPath.get(rel);
    if (!rec) throw new Error(`${rel}: no manifest record — add the source/licence record first (ADR-0106 §5)`);
    Object.assign(rec, {
      sha256: m.sha256, loudness_lufs: m.loudness_lufs, true_peak_dbtp: m.true_peak_dbtp, duration_s: m.duration_s,
      channels: m.channels, sample_rate: m.sample_rate,
    });
  }
  return manifest;
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const [cmd, file, ...rest] = process.argv.slice(2);
  let root = path.resolve(here, '..', '..');
  let strip = '';
  for (const a of rest) {
    if (a.startsWith('--root=')) root = path.resolve(a.slice(7));
    else if (a.startsWith('--strip=')) strip = a.slice(8);
  }
  if (cmd !== 'merge' || !file) {
    console.error('usage: node manifest.mjs merge <results.jsonl> [--root=src/game] [--strip=<prefix>]');
    process.exit(2);
  }
  const target = path.join(root, MANIFEST_PATH);
  const manifest = JSON.parse(fs.readFileSync(target, 'utf8'));
  const lines = fs.readFileSync(file, 'utf8').split(/\r?\n/).filter((l) => l.trim().startsWith('{'));
  try {
    fs.writeFileSync(target, `${JSON.stringify(mergeMeasurements(manifest, lines, strip), null, 2)}\n`);
  } catch (err) {
    console.error(`manifest: ${err.message}`);
    process.exit(1);
  }
  console.log(`manifest: ${lines.length} record(s) updated in ${MANIFEST_PATH}`);
}
