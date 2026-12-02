// SPDX-License-Identifier: MIT — EduWorld first-party.
// F140 T023–T026: the generated Playground scene (tools/gen_playground.mjs) matches playground_layout.json and the kit.
import assert from 'node:assert/strict';
import fs from 'node:fs';
import test from 'node:test';
import { build, SCENE_PATH, LAYOUT_PATH, yawTransform, compose, scatterRegion } from '../../gen_playground.mjs';

const layout = JSON.parse(fs.readFileSync(LAYOUT_PATH, 'utf8'));

test('the committed Playground.tscn is the generator output (run node src/game/tools/gen_playground.mjs)', () => {
  assert.equal(fs.readFileSync(SCENE_PATH, 'utf8').replace(/\r\n/g, '\n'), build());
});

test('every seat, unique item and repeated piece of the layout is in the scene', () => {
  const text = build();
  for (const s of layout.seats) assert.match(text, new RegExp(`interactable_id = "${s.seat_id.replace(/\./g, '\.')}"\nkind = "seat"`));
  assert.equal((text.match(/kind = "seat"/g) || []).length, layout.seats.length);
  const straight = text.match(/\[node name="FenceStraightALOD0"[^\n]*\][\s\S]*?transforms = Array\[Transform3D\]\(\[([^\n]*)\]\)/);
  assert.equal((straight[1].match(/Transform3D\(/g) || []).length, 32);
  assert.match(text, /groups=\["decor"\]/);
  assert.doesNotMatch(text, /DELETE|[Ll]esson|câu hỏi/); // R2: no learning content
});

test('transform helpers: yaw is a rotation about +Y (Godot columns), compose applies the right one first', () => {
  const t = yawTransform(90, [1, 2, 3]);
  assert.deepEqual(t.map((v) => Math.round(v * 1e6) / 1e6), [0, 0, -1, 0, 1, 0, 1, 0, 0, 1, 2, 3]);
  const c = compose(yawTransform(90, [0, 0, 0]), yawTransform(0, [1, 0, 0]));
  assert.deepEqual(c.slice(9).map((v) => Math.round(v * 1e6) / 1e6), [0, 0, -1]);
});

test('scatter is deterministic and keeps the minimum spacing', () => {
  for (const region of layout.scatter) {
    const a = scatterRegion(region);
    assert.deepEqual(a, scatterRegion(region));
    for (let i = 0; i < a.length; i++) for (let j = i + 1; j < a.length; j++) {
      assert.ok(Math.hypot(a[i].p[0] - a[j].p[0], a[i].p[1] - a[j].p[1]) >= region.min_spacing - 1e-9);
    }
  }
});
