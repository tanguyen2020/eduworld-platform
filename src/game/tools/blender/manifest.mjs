#!/usr/bin/env node
// SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0107).
// Merges a Blender build report (build_characters.py --report=…) into src/game/assets/models/model_manifest.json:
// one record per built file (path, kind, slot, budget class, licence, sources with source sha256, sha256, generator),
// keeping the `packs` section (licence evidence is written by hand from the source page) and the review flags of
// existing records. Licence: files derived from a pack keep the pack licence (CC0-1.0) with the EduWorld changes
// released MIT (`derivative_license`); files drawn/modelled by the scripts alone are MIT (ADR-0102 §3).
// Usage: node src/game/tools/blender/manifest.mjs merge --report=<build_report.json> [--manifest=<json>]
//        [--agent-checked]
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const REPO = path.resolve(here, '..', '..', '..', '..');
const DEFAULT_MANIFEST = path.join(REPO, 'src', 'game', 'assets', 'models', 'model_manifest.json');
const PACK = 'kenney-mini-characters';
const ACC_SLOTS = { cap: 'acc_head', glasses: 'acc_face', backpack: 'acc_back', flag: 'acc_hand' };

export function describe(p) {
  const name = path.basename(p, path.extname(p));
  if (p.endsWith('.png')) return { kind: 'texture', budget_class: 'character_texture' };
  if (name.startsWith('anim_')) return { kind: 'character_clips', budget_class: 'character_clips' };
  if (name.startsWith('chr_face_')) return { kind: 'character_face', budget_class: 'character', slot: 'expression' };
  if (name.startsWith('chr_body_')) return { kind: 'character_part', budget_class: 'character', slot: 'body' };
  if (name.startsWith('chr_hair_')) return { kind: 'character_part', budget_class: 'character', slot: 'hair' };
  if (name.startsWith('chr_outfit_')) return { kind: 'character_part', budget_class: 'character', slot: 'outfit' };
  if (name.startsWith('chr_npc_')) return { kind: 'character_npc', budget_class: 'character', slot: 'npc' };
  if (name.startsWith('chr_acc_')) {
    const key = name.replace(/^chr_acc_/, '').split('_')[0];
    return { kind: 'character_part', budget_class: 'character', slot: ACC_SLOTS[key] };
  }
  throw new Error(`cannot describe ${p}`);
}

/**
 * Replaces the records written by the report's generator script and keeps every other record (another feature's kit).
 * A report entry may carry its own `kind`, `budget_class`, `zone`, `module_length_m`, `collision` (environment models,
 * F140); a source may name its `pack` (default: the F138 character pack).
 */
export function merge(manifest, report, { agentChecked = false } = {}) {
  const old = new Map((manifest.files || []).map((r) => [r.path, r]));
  const script = report.generator.script;
  const files = (manifest.files || []).filter((r) => r.generator?.script !== script && !(r.path in report.files));
  for (const [p, f] of Object.entries(report.files).sort(([a], [b]) => a.localeCompare(b))) {
    const d = f.kind && f.budget_class ? { kind: f.kind, budget_class: f.budget_class } : describe(p);
    const sources = (f.sources || []).map((s) => ({ pack: report.sources[s].pack || PACK, file: report.sources[s].file, source_sha256: report.sources[s].source_sha256 }));
    const derived = sources.length > 0;
    const packAuthors = [...new Set(sources.map((s) => manifest.packs?.[s.pack]?.author || 'Kenney (www.kenney.nl)'))].join(', ');
    const rec = {
      path: p,
      kind: d.kind,
      budget_class: d.budget_class,
      ...(d.slot ? { slot: d.slot } : {}),
      ...(f.zone ? { zone: f.zone } : {}),
      ...(f.module_length_m !== undefined ? { module_length_m: f.module_length_m } : {}),
      ...(f.collision !== undefined ? { collision: f.collision } : {}),
      license: derived ? 'CC0-1.0' : 'MIT',
      ...(derived ? { derivative_license: 'MIT' } : {}),
      author: derived ? `${packAuthors}; modified by EduWorld (src/game/tools/blender, MIT)` : 'EduWorld (src/game/tools/blender)',
      sources,
      sha256: f.sha256,
      generator: report.generator,
      review: old.get(p)?.review ?? { agent_checked: agentChecked, owner_approved: false },
    };
    if (agentChecked) rec.review = { ...rec.review, agent_checked: true };
    files.push(rec);
  }
  files.sort((a, b) => a.path.localeCompare(b.path));
  return { ...manifest, schema_version: 1, files };
}

function main(argv) {
  const [cmd, ...rest] = argv;
  const opt = Object.fromEntries(rest.map((a) => { const [k, v] = a.replace(/^--/, '').split('='); return [k, v ?? true]; }));
  if (cmd !== 'merge' || !opt.report) {
    console.error('usage: manifest.mjs merge --report=<build_report.json> [--manifest=<json>] [--agent-checked]');
    return 2;
  }
  const mpath = opt.manifest || DEFAULT_MANIFEST;
  const manifest = fs.existsSync(mpath) ? JSON.parse(fs.readFileSync(mpath, 'utf8')) : { schema_version: 1, packs: {}, files: [] };
  const report = JSON.parse(fs.readFileSync(opt.report, 'utf8'));
  const out = merge(manifest, report, { agentChecked: Boolean(opt['agent-checked']) });
  fs.writeFileSync(mpath, `${JSON.stringify(out, null, 2)}\n`);
  console.log(`manifest: ${out.files.length} file record(s) → ${path.relative(REPO, mpath)}`);
  return 0;
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  process.exit(main(process.argv.slice(2)));
}
