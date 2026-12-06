#!/usr/bin/env node
// SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0107).
// F140 T023–T026 — the Friendship Playground scene of `social_zone` (WORLD_DESIGN §4.1, WORLD_RENDERING §7, §8.5),
// generated from the layout recipe `tools/blender/playground_layout.json` and the committed `.glb` kit
// (`assets/models/{prop,env,veg}/textured/`), so the scene, the Blender previews and the layout tests share one source:
// - unique pieces (equipment, benches, lamps, planters, sign, garden rocks, ground, soft pads, paths, stones) are
//   instances of their `.glb` (the importer turns `-colonly` into collision, `seat_<i>` empties stay);
// - repeated pieces are MultiMeshes built at load by `PlaygroundMultiMesh` from the `.glb` mesh: fence modules, trees
//   and bushes (one MultiMesh per model and LOD, `env_lod_distances`), flowers/ferns/mushrooms of the scatter
//   regions (shuffled, `decor` group: ZoneArtQuality draws `decor_density` of them), with the simplified collision of
//   fences and trunks as convex shapes read from the `-colonly` nodes (flowers and small rocks: none);
// - every layout seat becomes a local `seat` Interactable at the `seat_<i>` empty of its item;
// - PlaygroundRoot picks the LOD visibility ranges, the materials (outline / flat) and the release gate.
// Data only: no learning content, no text (R2); colours come from the atlas + generated material presets (R32).
//
//   node src/game/tools/gen_playground.mjs           write scenes/world/zones/social_zone/Playground.tscn
//   node src/game/tools/gen_playground.mjs --check   exit 1 when the committed scene differs
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { readGlb, collisionShapes } from './blender/glb.mjs';

const GAME = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
export const LAYOUT_PATH = path.join(GAME, 'tools', 'blender', 'playground_layout.json');
export const SCENE_PATH = path.join(GAME, 'scenes', 'world', 'zones', 'social_zone', 'Playground.tscn');
const KIT_DIRS = { prop: 'assets/models/prop/textured', env: 'assets/models/env/textured', veg: 'assets/models/veg/textured' };
/** Repeated models drawn as MultiMesh (WORLD_RENDERING §8.5, PERFORMANCE_BUDGET §13): fence modules, trees and bushes,
 * the benches and lamps along the fence, the path tiles and stepping stones. */
const MULTIMESH_PREFIXES = ['env_playground_fence_', 'veg_', 'prop_playground_bench_', 'prop_playground_lamp_',
  'env_playground_path_straight_', 'env_playground_stepping_stone_'];
/** Pieces drawn with the flat preset (no outline pass) and casting no sun shadow (`scene_budget_zone`): what lies on the
 * ground and the small props whose silhouette the outline does not help. */
const FLAT_PREFIXES = ['env_playground_ground_', 'env_playground_softpad_', 'env_playground_path_', 'env_playground_stepping_',
  'prop_playground_bin_', 'prop_playground_planter_', 'prop_playground_sign_', 'env_playground_rock_', 'env_playground_stump_',
  'prop_playground_spring_', 'env_playground_fence_', 'veg_bush_'];
/** Repeated pieces that keep the outline but cast no sun shadow (thin pickets: the shadow costs a pass of every module). */
const NO_SHADOW_PREFIXES = ['env_playground_fence_'];
const flatModel = (m) => FLAT_PREFIXES.some((p) => m.startsWith(p));
const noShadow = (m) => flatModel(m) || NO_SHADOW_PREFIXES.some((p) => m.startsWith(p));
/** Radius of the seat trigger (m): the student stands next to the seat to get the "Ngồi" prompt. */
const SEAT_REACH = 0.9;

export const modelDir = (model) => KIT_DIRS[model.split('_')[0]];
export const modelPath = (model) => `${modelDir(model)}/${model}.glb`;
const resPath = (model) => `res://${modelPath(model)}`;

const num = (x) => {
  const r = Math.round(x * 10000) / 10000;
  return Object.is(r, -0) ? '0' : String(r);
};

/** Transform of a yaw (degrees about +Y, Godot rotation_degrees.y) and a position, kept as columns x, y, z then the origin. */
export function yawTransform(yawDeg, pos, scale = 1) {
  const a = (yawDeg * Math.PI) / 180;
  const c = Math.cos(a) * scale;
  const s = Math.sin(a) * scale;
  return [c, 0, -s, 0, scale, 0, s, 0, c, pos[0], pos[1], pos[2]];
}

/** a ∘ b of two transforms in the column layout above. */
export function compose(a, b) {
  const col = (t, i) => [t[i * 3], t[i * 3 + 1], t[i * 3 + 2]];
  const apply = (t, v) => [0, 1, 2].map((r) => t[r] * v[0] + t[3 + r] * v[1] + t[6 + r] * v[2]);
  const cols = [0, 1, 2].map((i) => apply(a, col(b, i)));
  const o = apply(a, [b[9], b[10], b[11]]).map((v, i) => v + a[9 + i]);
  return [...cols.flat(), ...o];
}

/** Text form of a transform: Godot writes the basis row by row (rows[0], rows[1], rows[2]), then the origin. */
const tf = (t) => `Transform3D(${[t[0], t[3], t[6], t[1], t[4], t[7], t[2], t[5], t[8], t[9], t[10], t[11]].map(num).join(', ')})`;

/** glTF node matrix (TRS or matrix) in the column layout. */
function nodeTransform(n) {
  if (n.matrix) {
    const m = n.matrix;
    return [m[0], m[1], m[2], m[4], m[5], m[6], m[8], m[9], m[10], m[12], m[13], m[14]];
  }
  const [x, y, z, w] = n.rotation || [0, 0, 0, 1];
  const [sx, sy, sz] = n.scale || [1, 1, 1];
  const t = n.translation || [0, 0, 0];
  return [
    (1 - 2 * (y * y + z * z)) * sx, 2 * (x * y + z * w) * sx, 2 * (x * z - y * w) * sx,
    2 * (x * y - z * w) * sy, (1 - 2 * (x * x + z * z)) * sy, 2 * (y * z + x * w) * sy,
    2 * (x * z + y * w) * sz, 2 * (y * z - x * w) * sz, (1 - 2 * (x * x + y * y)) * sz,
    t[0], t[1], t[2],
  ];
}

/** Mesh node names by LOD, seat empties and collision components of one `.glb`. */
export function modelInfo(game, model) {
  const glb = readGlb(path.join(game, modelPath(model)));
  const lods = [];
  let plain = null;
  const seats = [];
  for (const n of glb.json.nodes || []) {
    const name = n.name || '';
    const lod = /_LOD(\d)$/.exec(name);
    if (n.mesh !== undefined && lod) lods[Number(lod[1])] = name;
    else if (n.mesh !== undefined && !/-col/.test(name)) plain = name;
    const seat = /^seat_(\d+)$/.exec(name);
    if (seat) seats[Number(seat[1])] = nodeTransform(n);
  }
  return { lods: lods.length ? lods : [plain], seats, shapes: collisionShapes(glb) };
}

/** Deterministic PRNG (mulberry32). */
export function rng(seed) {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = a;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

/** Scatter of one region at the `high` density: dart throwing with min spacing, model/yaw/scale per point. */
export function scatterRegion(region) {
  const r = rng(region.seed);
  const [x0, x1] = region.region.x;
  const [z0, z1] = region.region.z;
  const want = Math.round((x1 - x0) * (z1 - z0) * region.density.high);
  const pts = [];
  for (let tries = 0; pts.length < want && tries < want * 60; tries++) {
    const p = [x0 + r() * (x1 - x0), z0 + r() * (z1 - z0)];
    if (pts.some((q) => Math.hypot(q.p[0] - p[0], q.p[1] - p[1]) < region.min_spacing)) continue;
    pts.push({ p, model: region.models[Math.floor(r() * region.models.length)], yaw: r() * 360, scale: 0.85 + r() * 0.3 });
  }
  return pts;
}

export function build(game = GAME) {
  const layout = JSON.parse(fs.readFileSync(path.join(game, 'tools', 'blender', 'playground_layout.json'), 'utf8'));
  const origin = layout.origin;
  const at = (p) => [p[0] + origin[0], p[1] + origin[1], p[2] + origin[2]];
  const infos = new Map();
  const info = (m) => { if (!infos.has(m)) infos.set(m, modelInfo(game, m)); return infos.get(m); };
  const ext = new Map();
  const extId = (type, p) => {
    const key = `${type}|${p}`;
    if (!ext.has(key)) ext.set(key, { type, path: p, id: `${ext.size + 3}_${path.basename(p).replace(/\.[a-z]+$/, '')}` });
    return ext.get(key).id;
  };
  const subs = [];
  const shapeIds = new Map();
  const shapeId = (model, i) => {
    const key = `${model}#${i}`;
    if (!shapeIds.has(key)) {
      const short = `${model.replace(/^(env_playground_|veg_)/, '')}_${i}`;
      const id = `ConvexPolygonShape3D_${short}`;
      const pts = [...new Set(info(model).shapes[i].map((p) => p.map(num).join(', ')))].join(', ');
      subs.push(`[sub_resource type="ConvexPolygonShape3D" id="${id}"]\nresource_name = "${short}"\npoints = PackedVector3Array(${pts})\n`);
      shapeIds.set(key, id);
    }
    return shapeIds.get(key);
  };
  const nodes = [];
  const node = (s) => nodes.push(s);
  const isMulti = (m) => MULTIMESH_PREFIXES.some((p) => m.startsWith(p)) && m !== 'env_playground_gate_a';
  const nodeName = (s) => s.split(/[._-]/).map((w) => w.charAt(0).toUpperCase() + w.slice(1)).join('');

  node('[node name="Playground" type="Node3D"]\nscript = ExtResource("1_root")\n');
  // F148 (WORLD_RENDERING §2 "Lớp vật lý"): the playground collision is visible geometry — layers world + camera_block.
  for (const group of ['Ground', 'Items', 'Fences', 'Trees', 'Decor', 'Collision', 'Seats']) {
    const body = group === 'Collision';
    node(`[node name="${group}" type="${body ? 'StaticBody3D' : 'Node3D'}" parent="."]\n${body ? 'collision_layer = 3\n' : ''}`);
  }
  // Unique pieces: ground and items that are not repeated models.
  const multi = new Map(); // model → [transform]
  const placeUnique = (parent, name, model, t) => {
    const groups = flatModel(model) ? ' groups=["playground_flat"]' : '';
    node(`[node name="${name}" parent="${parent}"${groups} instance=ExtResource("${extId('PackedScene', resPath(model))}")]\ntransform = ${tf(t)}\n`);
  };
  layout.ground.forEach((g, i) => {
    const t = yawTransform(g.yaw, at(g.at));
    if (isMulti(g.model)) (multi.get(g.model) || multi.set(g.model, []).get(g.model)).push(t);
    else placeUnique('Ground', `${nodeName(g.model.replace(/^env_playground_/, ''))}${i}`, g.model, t);
  });
  const itemTransforms = new Map();
  for (const it of layout.items) {
    const t = yawTransform(it.yaw, at(it.at));
    itemTransforms.set(it.id, t);
    if (isMulti(it.model)) (multi.get(it.model) || multi.set(it.model, []).get(it.model)).push(t);
    else placeUnique('Items', nodeName(it.id), it.model, t);
  }
  layout.fence.forEach((f) => {
    const t = yawTransform(f.yaw, at(f.at));
    if (isMulti(f.model)) (multi.get(f.model) || multi.set(f.model, []).get(f.model)).push(t);
    else placeUnique('Fences', nodeName(f.model.replace(/^env_playground_/, '')), f.model, t);
  });
  // Repeated models: one MultiMesh per model and LOD, collision of the -colonly components.
  let shapeCount = 0;
  for (const model of [...multi.keys()].sort()) {
    const list = multi.get(model);
    const mi = info(model);
    const parent = model.startsWith('veg_') ? 'Trees' : model.startsWith('prop_') ? 'Items'
      : model.startsWith('env_playground_fence_') ? 'Fences' : 'Ground';
    const flags = `${flatModel(model) ? 'flat = true\n' : ''}${noShadow(model) ? 'shadow = false\n' : ''}`;
    mi.lods.forEach((piece, lod) => {
      node(`[node name="${nodeName(model.replace(/^(env_playground_|veg_|prop_playground_)/, ''))}LOD${lod}" type="MultiMeshInstance3D" parent="${parent}"]\n` +
        `script = ExtResource("2_mm")\nmodel = ExtResource("${extId('PackedScene', resPath(model))}")\npiece = "${piece}"\nlod = ${lod}\n` +
        `lod_count = ${mi.lods.length}\n${flags}transforms = Array[Transform3D]([${list.map(tf).join(', ')}])\n`);
    });
    list.forEach((t) => {
      mi.shapes.forEach((_, i) => {
        node(`[node name="Shape${shapeCount++}" type="CollisionShape3D" parent="Collision"]\ntransform = ${tf(t)}\nshape = SubResource("${shapeId(model, i)}")\n`);
      });
    });
  }
  // Scatter decor: shuffled so a prefix of each MultiMesh is spatially uniform (decor density per preset).
  const decor = new Map();
  for (const region of layout.scatter) {
    for (const p of scatterRegion(region)) {
      (decor.get(p.model) || decor.set(p.model, []).get(p.model)).push(yawTransform(p.yaw, at([p.p[0], 0, p.p[1]]), p.scale));
    }
  }
  for (const model of [...decor.keys()].sort()) {
    const list = decor.get(model);
    const r = rng(model.length * 7919);
    for (let i = list.length - 1; i > 0; i--) {
      const j = Math.floor(r() * (i + 1));
      [list[i], list[j]] = [list[j], list[i]];
    }
    node(`[node name="${nodeName(model.replace(/^veg_/, ''))}" type="MultiMeshInstance3D" parent="Decor" groups=["decor"]]\n` +
      `script = ExtResource("2_mm")\nmodel = ExtResource("${extId('PackedScene', resPath(model))}")\npiece = "${info(model).lods[0]}"\n` +
      `decor = true\ntransforms = Array[Transform3D]([${list.map(tf).join(', ')}])\n`);
  }
  // Seats: local `seat` interactables at the seat empties of their items (F140-AC-06).
  const items = new Map(layout.items.map((it) => [it.id, it]));
  subs.push(`[sub_resource type="SphereShape3D" id="SphereShape3D_seat"]\nradius = ${num(SEAT_REACH)}\n`);
  for (const s of layout.seats) {
    const it = items.get(s.item);
    const local = info(it.model).seats[s.index];
    if (!local) throw new Error(`${s.seat_id}: ${it.model} has no seat_${s.index}`);
    const t = compose(itemTransforms.get(s.item), local);
    node(`[node name="${nodeName(s.seat_id)}" type="Area3D" parent="Seats"]\ntransform = ${tf(t)}\nscript = ExtResource("${extId('Script', 'res://scripts/world/interactable.gd')}")\n` +
      `interactable_id = "${s.seat_id}"\nkind = "seat"\nprompt_key = "ui.world.action.sit"\n`);
    node(`[node name="Reach" type="CollisionShape3D" parent="Seats/${nodeName(s.seat_id)}"]\nshape = SubResource("SphereShape3D_seat")\n`);
  }
  const head = [
    `[gd_scene load_steps=${ext.size + subs.length + 3} format=3]\n`,
    '; GENERATED by src/game/tools/gen_playground.mjs from tools/blender/playground_layout.json — DO NOT EDIT.',
    '; F140 Sân Chơi Bạn Bè (Friendship Playground) of social_zone: imported CC0/MIT kit (ADR-0107, model_manifest.json),',
    '; LOD/materials/release gate by PlaygroundRoot, repeated pieces by PlaygroundMultiMesh. No text, no learning content.\n',
    '[ext_resource type="Script" path="res://scripts/world/playground_root.gd" id="1_root"]',
    '[ext_resource type="Script" path="res://scripts/world/playground_multimesh.gd" id="2_mm"]',
    ...[...ext.values()].map((e) => `[ext_resource type="${e.type}" path="${e.path}" id="${e.id}"]`),
    '',
  ];
  return `${head.join('\n')}\n${subs.join('\n')}\n${nodes.join('\n')}`;
}

function main() {
  const text = build();
  if (process.argv.includes('--check')) {
    const current = fs.existsSync(SCENE_PATH) ? fs.readFileSync(SCENE_PATH, 'utf8').replace(/\r\n/g, '\n') : '';
    if (current !== text) {
      console.error(`gen_playground: ${path.relative(GAME, SCENE_PATH)} differs from playground_layout.json (run node src/game/tools/gen_playground.mjs)`);
      process.exit(1);
    }
    console.log('gen_playground: Playground.tscn matches the layout');
    return;
  }
  fs.writeFileSync(SCENE_PATH, text);
  console.log(`gen_playground: wrote ${path.relative(GAME, SCENE_PATH)} (${text.length} bytes)`);
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) main();
