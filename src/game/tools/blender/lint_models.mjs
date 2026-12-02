#!/usr/bin/env node
// SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0107).
// lint_models (F138 T008, F140 T004; F138-AC-08…AC-13, F140-AC-09…AC-11; WORLD_RENDERING §8.5).
// Checks the imported graphics of the game project against src/game/assets/models/model_manifest.json:
//   - JSON Schema of the manifest (every string bounded, R28);
//   - every .glb/.png under assets/models/**/textured/ has exactly one record and every record its file; only .glb
//     and .png there; no .blend/.fbx/.obj/.gltf/.zip anywhere under assets/ (repo keeps final assets only);
//   - sha256 of the committed file; licence ∈ {CC0-1.0, MIT} for the file and every source pack, the pack licence
//     text file exists; the first matching row of assets/LICENSES.md has the same licence;
//   - budgets read from the .glb/.png itself per budget_class: triangles per _LOD0/_LOD1/_LOD2, joints, bone
//     influences per vertex, materials, embedded images, texture size (power of two); for characters the heaviest
//     avatar (body + expression + hair + outfit + one accessory per slot) per LOD and the distinct materials;
//   - environment models (prop/env/veg, F140): one material (the zone atlas, no embedded image), a `_LOD1` when LOD0
//     is heavier than the LOD1 budget of a large prop, pivot at the bottom centre (Y-up, 1 unit = 1 m) or, for a modular
//     fence/path piece (`module_length_m`), at the segment start, inside its tile along +X (exact joins: modules.test.mjs); `collision: true` needs
//     `-colonly` nodes; per zone (`zone`): terrain triangles ≤ the terrain budget and every file of the zone ≤ the
//     zone package of `build_size`.
// Budgets come from docs/00-overview/CONFIG_DEFAULTS.md (`character_asset_budget`) and PERFORMANCE_BUDGET §8 (R33).
// Usage: node src/game/tools/blender/lint_models.mjs [--root=src/game] [--config-defaults=<md>]
//        [--performance-budget=<md>] [--json=<report.json>]
// Exit 0 clean, 1 violations, 2 usage/setup error.
import crypto from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import { createRequire } from 'node:module';
import { fileURLToPath } from 'node:url';
import { glbBounds, glbStats, parseGlb, pngSize } from './glb.mjs';
import { readBudgets } from './budgets.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const REPO = path.resolve(here, '..', '..', '..', '..');
export const MANIFEST_PATH = 'assets/models/model_manifest.json';
export const LICENSES_PATH = 'assets/LICENSES.md';
export const ALLOWED = ['CC0-1.0', 'MIT'];
const FORBIDDEN_EXT = ['.blend', '.blend1', '.fbx', '.obj', '.gltf', '.zip', '.7z', '.rar'];
const ENV_CLASSES = ['prop_small', 'prop_large', 'building', 'vegetation', 'terrain'];
const AVATAR_SLOTS = ['body', 'expression', 'hair', 'outfit', 'acc_head', 'acc_face', 'acc_back', 'acc_hand'];

let validate = null;
function schemaValidator() {
  if (validate) return validate;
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
  validate = ajv.compile(JSON.parse(fs.readFileSync(path.join(here, 'schemas', 'model-manifest.schema.json'), 'utf8')));
  return validate;
}

const sha256 = (buf) => crypto.createHash('sha256').update(buf).digest('hex');
const isPow2 = (n) => n > 0 && (n & (n - 1)) === 0;

function walk(dir, rel = '') {
  if (!fs.existsSync(dir)) return [];
  const out = [];
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    const r = rel ? `${rel}/${e.name}` : e.name;
    if (e.isDirectory()) out.push(...walk(path.join(dir, e.name), r));
    else out.push(r);
  }
  return out;
}

/** Same glob semantics as tools/lib/art_rules.gd: `**` any path, `*` one segment. */
export function globMatches(glob, rel) {
  let re = '^';
  for (let i = 0; i < glob.length; i++) {
    const c = glob[i];
    if (c === '*' && glob[i + 1] === '*') { re += '.*'; i++; } else if (c === '*') re += '[^/]*';
    else if ('.()[]+?^$|{}\\'.includes(c)) re += `\\${c}`;
    else re += c;
  }
  return new RegExp(`${re}$`).test(rel);
}

export function licenseRows(text) {
  const rows = [];
  text.split('\n').forEach((raw, i) => {
    const line = raw.trim();
    if (!line.startsWith('|') || line.startsWith('|---') || line.startsWith('| Path')) return;
    const cells = line.replace(/^\|/, '').replace(/\|$/, '').split('|').map((c) => c.trim());
    if (cells.length < 5) return;
    rows.push({ glob: cells[0].replace(/^`|`$/g, ''), license: cells[3], line: i + 1 });
  });
  return rows;
}

function slotOf(rec) {
  return rec.slot || null;
}

export function lintModels(opts = {}) {
  const root = path.resolve(opts.root || path.join(REPO, 'src', 'game'));
  const v = [];
  const add = (where, msg) => v.push(`${where}: ${msg}`);
  const budgets = readBudgets(opts.configDefaults || path.join(REPO, 'docs', '00-overview', 'CONFIG_DEFAULTS.md'),
    opts.performanceBudget || path.join(REPO, 'docs', '08-game-client', 'PERFORMANCE_BUDGET.md'));
  const assetsFiles = walk(path.join(root, 'assets')).map((r) => `assets/${r}`);
  for (const f of assetsFiles) {
    if (FORBIDDEN_EXT.includes(path.extname(f).toLowerCase())) add(f, 'source/pack file in the repo (ADR-0107: final .glb/.png only)');
  }
  // Godot import side files: `.import` and the UV2 `.unwrap_cache` of "Static Lightmaps" (F140, git-ignored).
  const textured = assetsFiles.filter((f) => /^assets\/models\/[^/]+\/textured\//.test(f) && !f.endsWith('.import')
    && !f.endsWith('.unwrap_cache'));
  for (const f of textured) if (!/\.(glb|png)$/.test(f)) add(f, 'only .glb and .png belong in a textured/ folder');
  const manifestFile = path.join(root, MANIFEST_PATH);
  if (!fs.existsSync(manifestFile)) {
    if (textured.length) add(MANIFEST_PATH, 'missing while imported files exist');
    return { violations: v, report: {} };
  }
  const manifest = JSON.parse(fs.readFileSync(manifestFile, 'utf8'));
  const ok = schemaValidator()(manifest);
  if (!ok) for (const e of validate.errors) add(MANIFEST_PATH, `schema ${e.instancePath || '/'} ${e.message}`);
  const packs = manifest.packs || {};
  for (const [id, p] of Object.entries(packs)) {
    if (!ALLOWED.includes(p.license)) add(`${MANIFEST_PATH} pack ${id}`, `licence ${p.license} not in ${ALLOWED.join(', ')} (ADR-0107)`);
    if (!p.license_file || !fs.existsSync(path.join(root, p.license_file))) add(`${MANIFEST_PATH} pack ${id}`, `licence text ${p.license_file} missing`);
  }
  const rows = fs.existsSync(path.join(root, LICENSES_PATH)) ? licenseRows(fs.readFileSync(path.join(root, LICENSES_PATH), 'utf8')) : [];
  const records = new Map();
  for (const rec of manifest.files || []) {
    if (records.has(rec.path)) add(rec.path, 'duplicate manifest record');
    records.set(rec.path, rec);
  }
  for (const f of textured.filter((x) => /\.(glb|png)$/.test(x))) if (!records.has(f)) add(f, `no record in ${MANIFEST_PATH}`);
  const stats = {};
  const zones = {};
  for (const rec of records.values()) {
    if (rec.zone && fs.existsSync(path.join(root, rec.path))) (zones[rec.zone] ||= { terrain: 0, bytes: 0 }).bytes += fs.statSync(path.join(root, rec.path)).size;
  }
  for (const rec of records.values()) {
    const file = path.join(root, rec.path);
    if (!fs.existsSync(file)) { add(rec.path, 'record without file'); continue; }
    const buf = fs.readFileSync(file);
    if (sha256(buf) !== rec.sha256) add(rec.path, `sha256 ${sha256(buf)} != manifest ${rec.sha256}`);
    // F138 hybrid (coordinator 2026-12-03): only the first-party clip set may ship in release without owner_approved.
    if (rec.review?.release_adopted && (rec.kind !== 'character_clips' || rec.license !== 'MIT' || (rec.sources || []).length)) {
      add(rec.path, 'review.release_adopted is only for a first-party clip set (kind character_clips, MIT, no pack source)');
    }
    if (!ALLOWED.includes(rec.license)) add(rec.path, `licence ${rec.license} not in ${ALLOWED.join(', ')} (ADR-0107)`);
    for (const s of rec.sources || []) {
      if (!packs[s.pack]) add(rec.path, `source pack ${s.pack} not in manifest packs`);
    }
    const row = rows.find((r) => globMatches(r.glob, rec.path));
    if (!row) add(rec.path, `no row in ${LICENSES_PATH}`);
    else if (row.license !== rec.license) add(rec.path, `${LICENSES_PATH}:${row.line} says ${row.license}, manifest says ${rec.license}`);
    try {
      if (rec.path.endsWith('.png')) {
        const { width, height } = pngSize(buf);
        stats[rec.path] = { width, height };
        const max = rec.budget_class === 'character_texture' ? budgets.character.atlas : budgets.env.zone_atlas;
        if (!isPow2(width) || !isPow2(height)) add(rec.path, `texture ${width}×${height} is not a power of two`);
        if (width > max || height > max) add(rec.path, `texture ${width}×${height} > ${max}² (${rec.budget_class})`);
        continue;
      }
      const st = glbStats(parseGlb(buf));
      stats[rec.path] = st;
      const cb = budgets.character;
      if (rec.budget_class.startsWith('character')) {
        if (st.joints > cb.bones) add(rec.path, `${st.joints} joints > ${cb.bones}`);
        if (st.influences > cb.influences) add(rec.path, `${st.influences} bone influences per vertex > ${cb.influences}`);
        if (st.materials.length > cb.materials) add(rec.path, `${st.materials.length} materials > ${cb.materials}`);
        if (st.images > 0) add(rec.path, `${st.images} embedded image(s): character .glb share the atlas (ADR-0107)`);
        if (rec.budget_class === 'character') {
          for (let i = 0; i < 3; i++) if (st.tris[i] > cb.tris[i]) add(rec.path, `LOD${i} ${st.tris[i]} triangles > ${cb.tris[i]}`);
        }
      } else if (ENV_CLASSES.includes(rec.budget_class)) {
        const eb = budgets.env[rec.budget_class];
        for (let i = 0; i < 3; i++) if (st.tris[i] > eb.tris[i]) add(rec.path, `LOD${i} ${st.tris[i]} triangles > ${eb.tris[i]} (${rec.budget_class})`);
        lintEnvironment(rec, st, glbBounds(parseGlb(buf)), budgets.env, add);
        if (rec.zone) {
          const z = (zones[rec.zone] ||= { terrain: 0, bytes: 0 });
          if (rec.budget_class === 'terrain') z.terrain += st.tris[0];
        }
      }
    } catch (e) {
      add(rec.path, `unreadable: ${e.message}`);
    }
  }
  for (const [zone, z] of Object.entries(zones)) {
    const tb = budgets.env.terrain.tris[0];
    if (z.terrain > tb) add(`zone ${zone}`, `terrain ${z.terrain} triangles > ${tb} (terrain budget per zone)`);
    const mb = z.bytes / (1024 * 1024);
    if (mb > budgets.env.zone_package_mb) add(`zone ${zone}`, `imported models ${mb.toFixed(1)} MB > ${budgets.env.zone_package_mb} MB zone package (build_size)`);
  }
  // heaviest avatar per LOD (CHARACTER_SYSTEM §4.2: body + expression + hair + outfit + one accessory per slot)
  const bySlot = {};
  for (const rec of records.values()) {
    const s = slotOf(rec);
    if (!s || !AVATAR_SLOTS.includes(s) || !stats[rec.path]?.tris) continue;
    (bySlot[s] ||= []).push(stats[rec.path]);
  }
  const avatar = { tris: [0, 0, 0], materials: new Set() };
  if (Object.keys(bySlot).length) {
    for (const list of Object.values(bySlot)) {
      for (let i = 0; i < 3; i++) avatar.tris[i] += Math.max(...list.map((x) => x.tris[i]));
      for (const x of list) for (const m of x.materials) avatar.materials.add(m);
    }
    for (let i = 0; i < 3; i++) {
      if (avatar.tris[i] > budgets.character.tris[i]) add('avatar', `heaviest avatar LOD${i} ${avatar.tris[i]} triangles > ${budgets.character.tris[i]} (character_asset_budget)`);
    }
    if (avatar.materials.size > budgets.character.materials) add('avatar', `${avatar.materials.size} distinct materials > ${budgets.character.materials}`);
  }
  return { violations: v, report: { files: records.size, zones, avatar: { tris: avatar.tris, materials: [...avatar.materials].sort() }, budgets, stats } };
}

const TOL_MODULE = 0.001; // ± 1 mm (F140-AC-08)
const TOL_FLOOR = 0.01;

/** Environment rules of F140-AC-08, AC-10, AC-11 on one record (stats + world bounds from the .glb). */
export function lintEnvironment(rec, st, bounds, envBudgets, add) {
  if (st.materials.length > 1) add(rec.path, `${st.materials.length} materials > 1: environment models share the zone atlas material (PERFORMANCE_BUDGET §8)`);
  if (st.images > 0) add(rec.path, `${st.images} embedded image(s): environment .glb use the zone atlas by material name (ADR-0107)`);
  if (st.joints > 0) add(rec.path, `${st.joints} joints: environment models are static`);
  if (st.tris[0] > envBudgets.lod_required_above && !st.meshNodes.some((n) => /_LOD1$/.test(n))) {
    add(rec.path, `LOD0 ${st.tris[0]} triangles > ${envBudgets.lod_required_above} without a _LOD1 mesh (WORLD_RENDERING §8.1)`);
  }
  const { min, max } = bounds.render;
  if (!Number.isFinite(min[0])) { add(rec.path, 'no render mesh'); return; }
  if (Math.abs(min[1]) > TOL_FLOOR) add(rec.path, `pivot: lowest point at y=${min[1].toFixed(3)} m, expected 0 (bottom, Y-up)`);
  if (rec.module_length_m !== undefined) {
    const L = rec.module_length_m;
    if (Math.abs(min[0]) > TOL_MODULE || max[0] > L + TOL_MODULE || Math.max(-min[2], max[2]) > L / 2 + TOL_MODULE) {
      add(rec.path, `module: x from ${min[0].toFixed(4)} to ${max[0].toFixed(4)} m, z ±${Math.max(-min[2], max[2]).toFixed(4)} m, expected start at 0 and inside the ${L} m tile ± 1 mm (pivot at the segment start)`);
    }
  } else {
    const size = Math.max(max[0] - min[0], max[2] - min[2]);
    const tol = Math.max(0.05, 0.05 * size);
    const cx = (min[0] + max[0]) / 2;
    const cz = (min[2] + max[2]) / 2;
    if (Math.abs(cx) > tol || Math.abs(cz) > tol) add(rec.path, `pivot: footprint centre at x=${cx.toFixed(2)} z=${cz.toFixed(2)} m, expected the bottom centre`);
  }
  if (rec.collision === true && !st.collisionNodes.length) add(rec.path, 'collision: true but no -colonly node');
  if (rec.collision === false && st.collisionNodes.length) add(rec.path, `collision: false but ${st.collisionNodes.length} collision node(s)`);
}

function main(argv) {
  const opts = {};
  for (const a of argv) {
    const [k, val] = a.replace(/^--/, '').split('=');
    if (k === 'root') opts.root = val;
    else if (k === 'config-defaults') opts.configDefaults = val;
    else if (k === 'performance-budget') opts.performanceBudget = val;
    else if (k === 'json') opts.json = val;
    else { console.error(`unknown option ${a}`); return 2; }
  }
  let res;
  try {
    res = lintModels(opts);
  } catch (e) {
    console.error(`lint_models: ${e.message}`);
    return 2;
  }
  for (const line of res.violations) console.error(`VIOLATION ${line}`);
  if (opts.json) fs.writeFileSync(opts.json, `${JSON.stringify(res.report, null, 2)}\n`);
  const a = res.report.avatar;
  console.log(`lint_models: ${res.report.files ?? 0} file(s)${a ? `, heaviest avatar LOD0/1/2 ${a.tris.join('/')} triangles, materials ${a.materials.join(',')}` : ''}, ${res.violations.length} violation(s)`);
  return res.violations.length ? 1 : 0;
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  process.exit(main(process.argv.slice(2)));
}
