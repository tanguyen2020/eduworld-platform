// SPDX-License-Identifier: MIT — EduWorld first-party.
// F138 T007 (F138-AC-08…F138-AC-13, TC-UI-019): lint_models.mjs against TEST DOUBLE roots (fixtures.mjs).
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { lintModels, globMatches } from '../lint_models.mjs';
import { readBudgets } from '../budgets.mjs';
import { makeEnvRoot, makeGlb, makePng, makeRoot, sha } from './fixtures.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const REPO = path.resolve(here, '..', '..', '..', '..', '..');
const has = (res, re) => res.violations.some((v) => re.test(v));

test('a valid root passes and reports the heaviest avatar', () => {
  const { root } = makeRoot();
  const res = lintModels({ root });
  assert.deepEqual(res.violations, []);
  assert.deepEqual(res.report.avatar.tris, [4900, 830, 360]);
});

test('file without record, record without file, duplicate record', () => {
  const r = makeRoot();
  fs.writeFileSync(path.join(r.dir, 'chr_hair_spiky_a.glb'), makeGlb());
  r.manifest.files.push({ ...r.manifest.files[0], path: 'assets/models/chr/textured/chr_hair_gone_a.glb' });
  r.manifest.files.push({ ...r.manifest.files[1] });
  r.write();
  const res = lintModels({ root: r.root });
  assert.ok(has(res, /chr_hair_spiky_a\.glb: no record/));
  assert.ok(has(res, /chr_hair_gone_a\.glb: record without file/));
  assert.ok(has(res, /chr_hair_bob_a\.glb: duplicate manifest record/));
});

test('sha256 mismatch', () => {
  const r = makeRoot();
  fs.appendFileSync(path.join(r.dir, 'chr_body_kid_a.glb'), Buffer.alloc(4));
  const res = lintModels({ root: r.root });
  assert.ok(has(res, /chr_body_kid_a\.glb: (sha256|unreadable)/));
});

for (const lic of ['CC-BY-4.0', 'Public-Domain', 'CC-BY-SA-4.0']) {
  test(`licence ${lic} is refused (file and pack)`, () => {
    const r = makeRoot();
    r.manifest.files[0].license = lic;
    r.manifest.packs['test-pack'].license = lic;
    r.write();
    const res = lintModels({ root: r.root });
    assert.ok(has(res, /schema/));
    assert.ok(has(res, new RegExp(`licence ${lic} not in`)));
  });
}

test('release_adopted only on a first-party (MIT, no pack source) clip set (F138 hybrid 2026-12-03)', () => {
  const r = makeRoot();
  const body = r.manifest.files.find((f) => f.kind !== 'character_clips');
  body.review = { ...body.review, release_adopted: true };
  r.write();
  assert.ok(has(lintModels({ root: r.root }), new RegExp(`${body.path.split('/').pop().replace('.', '\.')}: review\.release_adopted`)));
  const ok = makeRoot();
  const clips = ok.manifest.files.find((f) => f.kind === 'character_clips');
  if (clips) {
    clips.license = 'MIT';
    clips.sources = [];
    clips.review = { ...clips.review, release_adopted: true };
    ok.write();
    assert.ok(!has(lintModels({ root: ok.root }), /release_adopted/));
  }
});

test('pack licence text missing', () => {
  const r = makeRoot();
  fs.unlinkSync(path.join(r.root, 'assets', 'models', 'licenses', 'test-pack.txt'));
  assert.ok(has(lintModels({ root: r.root }), /licence text .* missing/));
});

test('source files of a pack are refused anywhere under assets/', () => {
  const r = makeRoot();
  fs.writeFileSync(path.join(r.root, 'assets', 'models', 'raw.blend'), 'x');
  fs.writeFileSync(path.join(r.dir, 'x.fbx'), 'x');
  const res = lintModels({ root: r.root });
  assert.ok(has(res, /raw\.blend: source\/pack file/));
  assert.ok(has(res, /x\.fbx: source\/pack file/));
});

test('LICENSES.md row missing or with another licence', () => {
  const r = makeRoot({ licenses: '| Path (glob) | Source | Author | License | Date |\n|---|---|---|---|---|\n| `assets/models/**` | x | y | MIT | 2026-11-29 |\n' });
  const res = lintModels({ root: r.root });
  assert.ok(has(res, /chr_body_kid_a\.glb: assets\/LICENSES\.md:3 says MIT, manifest says CC0-1\.0/));
});

test('budgets: triangles per LOD, joints, influences, materials, embedded image, texture size', () => {
  const r = makeRoot();
  r.put('chr_acc_cap_star_a.glb', makeGlb({ meshes: r.lods(9000, 3100, 1100, 'cap') }), { slot: 'acc_head' });
  r.put('chr_acc_flag_small_a.glb', makeGlb({ joints: 61, meshes: [{ name: 'flag_LOD0', tris: 4, influences: 4 }] }), { slot: 'acc_hand' });
  r.put('chr_acc_glasses_round_a.glb', makeGlb({ extraJointSet: true, meshes: [{ name: 'glasses_LOD0', tris: 4, materials: ['a', 'b', 'c', 'd'] }] }), { slot: 'acc_face' });
  r.put('chr_acc_backpack_owl_a.glb', makeGlb({ images: 1 }), { slot: 'acc_back' });
  const big = makePng(600, 600);
  fs.writeFileSync(path.join(r.dir, 'chr_kit_a_albedo.png'), big);
  r.manifest.files.find((f) => f.path.endsWith('.png')).sha256 = sha(big);
  r.write();
  const res = lintModels({ root: r.root });
  for (const re of [/cap_star_a\.glb: LOD0 9000 triangles > 8000/, /cap_star_a\.glb: LOD1 3100 triangles > 3000/,
    /cap_star_a\.glb: LOD2 1100 triangles > 1000/, /flag_small_a\.glb: 61 joints > 60/,
    /glasses_round_a\.glb: 5 bone influences per vertex > 4/, /glasses_round_a\.glb: 4 materials > 3/,
    /backpack_owl_a\.glb: 1 embedded image/, /albedo\.png: texture 600×600 is not a power of two/,
    /albedo\.png: texture 600×600 > 512²/, /avatar: heaviest avatar LOD0 \d+ triangles > 8000/, /avatar: \d+ distinct materials > 3/]) {
    assert.ok(has(res, re), `${re} in ${res.violations.join('\n')}`);
  }
});

test('thresholds come from CONFIG_DEFAULTS (R33): a lower budget changes the result without code change', () => {
  const r = makeRoot();
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'ew-cfg-'));
  const cfg = fs.readFileSync(path.join(REPO, 'docs', '00-overview', 'CONFIG_DEFAULTS.md'), 'utf8')
    .replace(/(\| `character_asset_budget` \| LOD0\/1\/2: )8k/, '$14k');
  fs.writeFileSync(path.join(tmp, 'CONFIG_DEFAULTS.md'), cfg);
  const res = lintModels({ root: r.root, configDefaults: path.join(tmp, 'CONFIG_DEFAULTS.md') });
  assert.ok(has(res, /avatar: heaviest avatar LOD0 4900 triangles > 4000/));
});

test('budget reader follows the owner documents', () => {
  const b = readBudgets(path.join(REPO, 'docs', '00-overview', 'CONFIG_DEFAULTS.md'), path.join(REPO, 'docs', '08-game-client', 'PERFORMANCE_BUDGET.md'));
  assert.deepEqual(b.character, { tris: [8000, 3000, 1000], atlas: 512, bones: 60, materials: 3, influences: 4 });
  assert.deepEqual(b.env.prop_small.tris, [500, 500, 500]);
  assert.deepEqual(b.env.building.tris, [10000, 4000, 1000]);
  assert.deepEqual(b.env.vegetation.tris, [2000, 2000, 2000]);
  assert.deepEqual(b.env.terrain.tris, [40000, 40000, 40000]);
  assert.equal(b.env.lod_required_above, 1000);
  assert.equal(b.env.zone_package_mb, 40);
});

test('glob semantics match lint_art.gd', () => {
  assert.ok(globMatches('assets/models/*/textured/**', 'assets/models/chr/textured/a.glb'));
  assert.ok(!globMatches('assets/models/*/textured/**', 'assets/models/chr/a.res'));
  assert.ok(globMatches('assets/models/**', 'assets/models/chr/a.res'));
});

test('CLI exit codes: 0 clean, 1 violations', () => {
  const ok = makeRoot();
  const cli = path.join(here, '..', 'lint_models.mjs');
  assert.equal(spawnSync(process.execPath, [cli, `--root=${ok.root}`]).status, 0);
  fs.writeFileSync(path.join(ok.dir, 'stray.glb'), makeGlb());
  assert.equal(spawnSync(process.execPath, [cli, `--root=${ok.root}`]).status, 1);
});

// ---------------------------------------------------------------- F140 T005: environment models (F140-AC-08…AC-11)

test('environment: a valid kit passes; collision nodes are not render triangles; terrain per zone is reported', () => {
  const r = makeEnvRoot();
  const res = lintModels({ root: r.root });
  assert.deepEqual(res.violations, []);
  assert.deepEqual(res.report.stats['assets/models/prop/textured/prop_playground_slide_a.glb'].tris, [2000, 800, 0]);
  assert.equal(res.report.zones.social_zone.terrain, 900);
});

test('environment: triangle budget per budget_class (PERFORMANCE_BUDGET §8)', () => {
  const r = makeEnvRoot();
  const { box, mat } = r;
  r.putEnv('prop_playground_cup_a.glb', makeGlb({ joints: 0, meshes: [{ name: 'cup', tris: 600, materials: mat, box: box(-0.1, 0, -0.1, 0.1, 0.2, 0.1) }] }), { budget_class: 'prop_small' });
  r.putEnv('veg_tree_big_a.glb', makeGlb({ joints: 0, meshes: [{ name: 't_LOD0', tris: 2100, materials: mat, box: box(-1, 0, -1, 1, 3, 1) },
    { name: 't_LOD1', tris: 700, materials: mat, box: box(-1, 0, -1, 1, 3, 1) }] }), { budget_class: 'vegetation', kind: 'veg' });
  r.putEnv('prop_playground_dome_a.glb', makeGlb({ joints: 0, meshes: [{ name: 'd_LOD0', tris: 2900, materials: mat, box: box(-1, 0, -1, 1, 1.3, 1) },
    { name: 'd_LOD1', tris: 1200, materials: mat, box: box(-1, 0, -1, 1, 1.3, 1) }] }));
  const res = lintModels({ root: r.root });
  for (const re of [/cup_a\.glb: LOD0 600 triangles > 500 \(prop_small\)/, /tree_big_a\.glb: LOD0 2100 triangles > 2000 \(vegetation\)/,
    /dome_a\.glb: LOD1 1200 triangles > 1000 \(prop_large\)/]) assert.ok(has(res, re), `${re} in ${res.violations.join('\n')}`);
  assert.ok(!has(res, /dome_a\.glb: LOD0/));
});

test('environment: a heavy model needs _LOD1 (F140-AC-11)', () => {
  const r = makeEnvRoot();
  r.putEnv('prop_playground_arch_a.glb', makeGlb({ joints: 0, meshes: [{ name: 'arch', tris: 1500, materials: r.mat, box: r.box(-2, 0, -0.3, 2, 2.8, 0.3) }] }));
  assert.ok(has(lintModels({ root: r.root }), /arch_a.glb: LOD0 1500 triangles > 1000 without a _LOD1 mesh/));
});

test('environment: pivot at the bottom centre, Y-up (F140-AC-11)', () => {
  const r = makeEnvRoot();
  r.putEnv('prop_playground_float_a.glb', makeGlb({ joints: 0, meshes: [{ name: 'f', tris: 10, materials: r.mat, box: r.box(-0.5, 0.2, -0.5, 0.5, 1, 0.5) }] }), { budget_class: 'prop_small' });
  r.putEnv('prop_playground_side_a.glb', makeGlb({ joints: 0, meshes: [{ name: 's', tris: 10, materials: r.mat, box: r.box(0, 0, 0, 1, 1, 1) }] }), { budget_class: 'prop_small' });
  const res = lintModels({ root: r.root });
  assert.ok(has(res, /float_a.glb: pivot: lowest point at y=0.200 m/));
  assert.ok(has(res, /side_a.glb: pivot: footprint centre at x=0.50 z=0.50 m/));
});

test('environment: modular piece length and start pivot within ± 1 mm (F140-AC-08)', () => {
  const r = makeEnvRoot();
  r.putEnv('env_playground_fence_long_a.glb', makeGlb({ joints: 0, meshes: [{ name: 'f', tris: 10, materials: r.mat, box: r.box(0, 0, -0.05, 2.003, 0.8, 0.05) }] }),
    { budget_class: 'prop_small', module_length_m: 2 });
  r.putEnv('env_playground_path_centred_a.glb', makeGlb({ joints: 0, meshes: [{ name: 'p', tris: 10, materials: r.mat, box: r.box(-1, 0, -0.8, 1, 0.05, 0.8) }] }),
    { budget_class: 'terrain', module_length_m: 2 });
  const res = lintModels({ root: r.root });
  assert.ok(has(res, /fence_long_a.glb: module: x from 0.0000 to 2.0030 m/));
  assert.ok(has(res, /path_centred_a.glb: module: x from -1.0000/));
});

test('environment: one atlas material, no embedded image, no joints, collision flag matches the nodes', () => {
  const r = makeEnvRoot();
  r.putEnv('prop_playground_two_a.glb', makeGlb({ joints: 2, images: 1, meshes: [{ name: 'x', tris: 10, materials: ['env_playground_a', 'pack_wood'], box: r.box(-0.5, 0, -0.5, 0.5, 1, 0.5) }] }),
    { budget_class: 'prop_small', collision: true });
  const res = lintModels({ root: r.root });
  for (const re of [/two_a.glb: 2 materials > 1/, /two_a.glb: 1 embedded image/, /two_a.glb: 2 joints/, /two_a.glb: collision: true but no -colonly node/]) {
    assert.ok(has(res, re), `${re} in ${res.violations.join('\n')}`);
  }
});

test('environment: terrain total and package size per zone (PERFORMANCE_BUDGET §8, build_size; R33)', () => {
  const r = makeEnvRoot();
  for (let i = 0; i < 3; i++) {
    r.putEnv(`env_playground_ground_${'bcd'[i]}.glb`, makeGlb({ joints: 0, meshes: [{ name: 'g_LOD0', tris: 14000, materials: r.mat, box: r.box(-7, 0, -10, 7, 0.03, 10) },
      { name: 'g_LOD1', tris: 900, materials: r.mat, box: r.box(-7, 0, -10, 7, 0.03, 10) }] }), { budget_class: 'terrain' });
  }
  assert.ok(has(lintModels({ root: r.root }), /zone social_zone: terrain 42900 triangles > 40000/));
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'ew-cfg-'));
  const cfg = fs.readFileSync(path.join(REPO, 'docs', '00-overview', 'CONFIG_DEFAULTS.md'), 'utf8').replace('gói vùng ≤ 40 MB', 'gói vùng ≤ 0,01 MB');
  fs.writeFileSync(path.join(tmp, 'CONFIG_DEFAULTS.md'), cfg);
  assert.ok(has(lintModels({ root: r.root, configDefaults: path.join(tmp, 'CONFIG_DEFAULTS.md') }), /zone social_zone: imported models [\d.]+ MB > 0\.01 MB zone package/));
});

test('the repository passes', () => {
  const res = lintModels({});
  assert.deepEqual(res.violations, []);
});
