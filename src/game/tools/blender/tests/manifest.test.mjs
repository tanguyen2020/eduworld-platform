// SPDX-License-Identifier: MIT — EduWorld first-party.
// F140 T007: manifest.mjs merge keeps the records of another kit and takes environment fields from the build report.
// TEST DOUBLE data only.
import assert from 'node:assert/strict';
import test from 'node:test';
import { merge } from '../manifest.mjs';

const gen = (script) => ({ script, recipe: 'src/game/tools/blender/x.json', blender: '4.5.10 LTS' });
const chr = { path: 'assets/models/chr/textured/chr_body_kid_a.glb', kind: 'character_part', budget_class: 'character', slot: 'body',
  license: 'CC0-1.0', derivative_license: 'MIT', author: 'TEST DOUBLE', sources: [], sha256: 'a'.repeat(64),
  generator: gen('src/game/tools/blender/build_characters.py'), review: { agent_checked: true, owner_approved: false } };

test('merging a playground report keeps the character records and writes zone/module/collision/pack', () => {
  const manifest = { schema_version: 1, packs: { 'kenney-nature-kit': { author: 'Kenney (www.kenney.nl)' } }, files: [chr] };
  const report = {
    generator: gen('src/game/tools/blender/build_playground.py'),
    sources: { 'kenney-nature-kit:tree_oak.glb': { pack: 'kenney-nature-kit', file: 'Models/GLTF format/tree_oak.glb', source_sha256: 'b'.repeat(64) } },
    files: {
      'assets/models/veg/textured/veg_tree_oak_a.glb': { kind: 'veg', budget_class: 'vegetation', zone: 'social_zone', collision: true,
        sources: ['kenney-nature-kit:tree_oak.glb'], sha256: 'c'.repeat(64) },
      'assets/models/env/textured/env_playground_fence_straight_a.glb': { kind: 'env', budget_class: 'prop_small', zone: 'social_zone',
        module_length_m: 2, collision: true, sources: [], sha256: 'd'.repeat(64) },
    },
  };
  const out = merge(manifest, report);
  assert.deepEqual(out.files.map((f) => f.path), ['assets/models/chr/textured/chr_body_kid_a.glb',
    'assets/models/env/textured/env_playground_fence_straight_a.glb', 'assets/models/veg/textured/veg_tree_oak_a.glb']);
  const tree = out.files[2];
  assert.equal(tree.license, 'CC0-1.0');
  assert.equal(tree.derivative_license, 'MIT');
  assert.equal(tree.sources[0].pack, 'kenney-nature-kit');
  assert.equal(tree.zone, 'social_zone');
  assert.equal(tree.collision, true);
  const fence = out.files[1];
  assert.equal(fence.license, 'MIT');
  assert.equal(fence.module_length_m, 2);
  assert.equal(out.files[0], chr);
});

test('a rebuild of the same kit replaces its records (removed models disappear)', () => {
  const old = { ...chr, path: 'assets/models/env/textured/env_playground_gone_a.glb', generator: gen('src/game/tools/blender/build_playground.py') };
  const out = merge({ schema_version: 1, packs: {}, files: [chr, old] }, { generator: gen('src/game/tools/blender/build_playground.py'), sources: {}, files: {} });
  assert.deepEqual(out.files.map((f) => f.path), [chr.path]);
});
