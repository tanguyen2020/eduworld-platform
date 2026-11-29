// SPDX-License-Identifier: MIT — EduWorld first-party.
// F140 T006 (F140-AC-08, TC-UI-020): the committed fence/path modules join on the module grid within ± 1 mm. Reads the
// .glb files as data (glTF axes: X east, Y up, −Z north); the module length comes from playground_recipe.json.
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import { accessorValues, glbBounds, readGlb } from '../glb.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const MODELS = process.env.EW_MODELS_ROOT || path.resolve(here, '..', '..', '..', 'assets', 'models');
const recipe = JSON.parse(fs.readFileSync(path.join(here, '..', 'playground_recipe.json'), 'utf8'));
const L = recipe.module_length_m;
const TOL = 0.001;
const file = (name) => path.join(MODELS, name.split('_')[0], 'textured', `${name}.glb`);
const present = fs.existsSync(file('env_playground_fence_straight_a'));
const t = present ? test : test.skip;

/** Render vertices (LOD0 / unsuffixed meshes, no collision) in glTF coordinates; nodes carry identity transforms. */
function vertices(name) {
  const glb = readGlb(file(name));
  const out = [];
  for (const node of glb.json.nodes) {
    if (node.mesh === undefined || /-(col|colonly)$/.test(node.name) || /_LOD[1-9]$/.test(node.name)) continue;
    assert.ok(!node.translation && !node.rotation && !node.scale, `${name}: node ${node.name} must have an identity transform`);
    for (const prim of glb.json.meshes[node.mesh].primitives) out.push(...accessorValues(glb, prim.attributes.POSITION));
  }
  return out;
}

/** Cross-section of the vertices lying on a port plane: axis 0 (x = value) or 2 (z = value) → extent on the other axis. */
function port(vs, axis, value) {
  const other = axis === 0 ? 2 : 0;
  const on = vs.filter((v) => Math.abs(v[axis] - value) <= TOL);
  assert.ok(on.length > 0, `no vertex on the port plane ${'xyz'[axis]} = ${value}`);
  return [Math.min(...on.map((v) => v[other])), Math.max(...on.map((v) => v[other]))];
}

const near = (a, b, msg) => assert.ok(Math.abs(a - b) <= TOL, `${msg}: ${a.toFixed(4)} vs ${b} (± 1 mm)`);

t('every module variant exists: fence straight / corner / post / gate, path straight / curve / tee (F140-AC-08)', () => {
  for (const n of ['env_playground_fence_straight_a', 'env_playground_fence_corner_a', 'env_playground_fence_post_a',
    'env_playground_gate_a', 'env_playground_path_straight_a', 'env_playground_path_curve_a', 'env_playground_path_tee_a']) {
    assert.ok(fs.existsSync(file(n)), n);
    assert.ok(recipe.models[n], `${n} in the recipe`);
  }
});

t('straight pieces span exactly 0 → module length along +X, pivot at the segment start', () => {
  for (const [n, len] of [['env_playground_fence_straight_a', L], ['env_playground_path_straight_a', L], ['env_playground_gate_a', 2 * L]]) {
    const { min, max } = glbBounds(readGlb(file(n))).render;
    near(min[0], 0, `${n} start`);
    near(max[0], len, `${n} end`);
    near(min[1], 0, `${n} floor`);
    assert.equal(recipe.models[n].module * L, len);
  }
});

t('path tiles share one cross-section (1.6 m wide, centred) at every port, on the 2 m grid', () => {
  const straight = vertices('env_playground_path_straight_a');
  const [z0, z1] = port(straight, 0, 0);
  near(z1 - z0, 1.6, 'straight width');
  near(z0 + z1, 0, 'straight centred');
  assert.deepEqual(port(straight, 0, L).map((x) => x.toFixed(3)), [z0, z1].map((x) => x.toFixed(3)));
  const curve = vertices('env_playground_path_curve_a');
  assert.deepEqual(port(curve, 0, 0).map((x) => x.toFixed(3)), [z0, z1].map((x) => x.toFixed(3)), 'curve enters like a straight');
  const north = port(curve, 2, -L / 2);
  near(north[0] + north[1], L, 'curve leaves at the middle of the north edge');
  near(north[1] - north[0], 1.6, 'curve exit width');
  const tee = vertices('env_playground_path_tee_a');
  for (const x of [0, L]) assert.deepEqual(port(tee, 0, x).map((v) => v.toFixed(3)), [z0, z1].map((v) => v.toFixed(3)), `tee port x=${x}`);
  const branch = port(tee, 2, -L / 2);
  near(branch[0] + branch[1], L, 'tee branch centred on the north edge');
  near(branch[1] - branch[0], 1.6, 'tee branch width');
  for (const n of ['env_playground_path_curve_a', 'env_playground_path_tee_a']) {
    const { min, max } = glbBounds(readGlb(file(n))).render;
    assert.ok(min[0] >= -TOL && max[0] <= L + TOL && min[2] >= -L / 2 - TOL && max[2] <= L / 2 + TOL, `${n} stays inside its 2 × 2 m tile`);
  }
});

t('fence pieces: rails end on the module ends; posts and corners are centred, low enough not to block the camera (F140-AC-04)', () => {
  const fence = vertices('env_playground_fence_straight_a');
  port(fence, 0, 0);
  port(fence, 0, L);
  for (const n of ['env_playground_fence_straight_a', 'env_playground_fence_post_a', 'env_playground_fence_corner_a']) {
    const { min, max } = glbBounds(readGlb(file(n))).render;
    assert.ok(max[1] <= 1.0, `${n} height ${max[1].toFixed(2)} m ≤ 1.0 m (below a child's eye line, CHARACTER_SYSTEM §3)`);
    if (n !== 'env_playground_fence_straight_a') near((min[0] + max[0]) / 2, 0, `${n} centred`);
  }
});
