// SPDX-License-Identifier: MIT — EduWorld first-party.
// F138 T010/T017 (F138-AC-02…AC-05, AC-13…AC-16; TC-UI-018): the committed character kit read as data.
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import { accessorValues, glbStats, readGlb } from '../glb.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const KIT = process.env.EW_MODELS_KIT || path.resolve(here, '..', '..', '..', 'assets', 'models', 'chr', 'textured');
const BONES = ['root', 'hips', 'chest', 'head', 'arm_l', 'arm_r', 'leg_l', 'leg_r'];
const PARENT = { hips: 'root', chest: 'hips', head: 'chest', arm_l: 'chest', arm_r: 'chest', leg_l: 'hips', leg_r: 'hips' };
const HAIRS = ['bob', 'braids', 'curly', 'ponytail', 'short', 'spiky'];
const OUTFITS = ['casual', 'explorer', 'rain', 'school', 'sport', 'star'];
const ACCS = ['backpack_owl', 'cap_star', 'flag_small', 'glasses_round'];
const FACES = ['neutral', 'blink', 'happy', 'surprised', 'trying'];
const CLIPS = { idle: [2.4, 1], walk: [0.8, 1], run: [0.5, 1], jump: [0.7, 0], wave: [1.8, 0], celebrate: [1.8, 0],
  clap: [1.5, 0], dance: [1.6, 0], thank: [1.4, 0], apologize: [1.8, 0], land: [0.3, 0], fall: [null, 1], sit: [null, 1],
  interact: [null, 0], pick_up: [null, 0], nod: [null, 0], shake_head: [null, 0] };
const present = fs.existsSync(path.join(KIT, 'anim_kid_a.glb'));
const t = present ? test : test.skip;
const glb = (name) => readGlb(path.join(KIT, `${name}.glb`));
const PARTS = ['chr_body_kid_a', ...HAIRS.map((h) => `chr_hair_${h}_a`), ...OUTFITS.map((o) => `chr_outfit_${o}_a`),
  ...ACCS.map((a) => `chr_acc_${a}_a`), ...FACES.map((f) => `chr_face_${f}_a`)];

t('every catalog item, face and the clip file exist (F138-AC-02)', () => {
  for (const p of [...PARTS, 'anim_kid_a']) assert.ok(fs.existsSync(path.join(KIT, `${p}.glb`)), p);
  assert.ok(fs.existsSync(path.join(KIT, 'chr_kit_a_albedo.png')));
});

t('rig kid_base: 8 joints with the KidSkeleton names and parents, identity rest rotation (F138-AC-04)', () => {
  for (const p of [...PARTS, 'anim_kid_a']) {
    const { json } = glb(p);
    const joints = json.skins[0].joints.map((i) => json.nodes[i]);
    assert.deepEqual(joints.map((n) => n.name).sort(), [...BONES].sort(), p);
    for (const n of joints) {
      const r = n.rotation || [0, 0, 0, 1];
      assert.ok(Math.abs(r[0]) < 1e-4 && Math.abs(r[1]) < 1e-4 && Math.abs(r[2]) < 1e-4, `${p} ${n.name} rest rotation ${r}`);
      for (const c of n.children || []) {
        const child = json.nodes[c];
        if (BONES.includes(child.name)) assert.equal(PARENT[child.name], n.name, `${p} parent of ${child.name}`);
      }
    }
  }
});

t('≤ 2 bone influences, material names, no embedded image, LOD0/1/2 meshes (F138-AC-04, AC-05)', () => {
  for (const p of PARTS) {
    const st = glbStats(glb(p));
    assert.ok(st.influences <= 2, `${p} influences ${st.influences}`);
    for (const m of st.materials) assert.ok(['chr_skin', 'chr_hair', 'chr_cloth'].includes(m), `${p} material ${m}`);
    assert.equal(st.images, 0, p);
    for (let i = 0; i < 3; i++) assert.ok(st.tris[i] > 0 && st.meshNodes.some((n) => n.endsWith(`_LOD${i}`)), `${p} LOD${i}`);
    assert.ok(st.tris[0] >= st.tris[1] && st.tris[1] >= st.tris[2], `${p} LOD order ${st.tris}`);
  }
});

t('outfits carry top/bottom/shoes meshes (F138-AC-02)', () => {
  for (const o of OUTFITS) {
    const names = glbStats(glb(`chr_outfit_${o}_a`)).meshNodes;
    for (const part of ['top', 'bottom', 'shoes']) assert.ok(names.includes(`${part}_LOD0`), `${o} ${part}`);
  }
});

t('chibi proportions: 1.1–1.4 m tall, head 1/3–1/2 of the height, feet at 0 (F138-AC-03)', () => {
  const range = (p, filter) => {
    const { json } = glb(p);
    let lo = Infinity; let hi = -Infinity;
    for (const n of json.nodes) {
      if (n.mesh === undefined || !n.name.endsWith('_LOD1') || (filter && !filter(n.name))) continue;
      for (const prim of json.meshes[n.mesh].primitives) {
        const a = json.accessors[prim.attributes.POSITION];
        lo = Math.min(lo, a.min[1]); hi = Math.max(hi, a.max[1]);
      }
    }
    return [lo, hi];
  };
  const head = range('chr_body_kid_a');
  for (const o of OUTFITS) {
    const body = range(`chr_outfit_${o}_a`);
    const height = head[1] - Math.min(body[0], 0);
    assert.ok(Math.abs(body[0]) < 0.02, `${o} feet at ${body[0]}`);
    assert.ok(height >= 1.1 && height <= 1.4, `${o} height ${height}`);
    const ratio = (head[1] - head[0]) / height;
    assert.ok(ratio >= 1 / 3 && ratio <= 0.5, `${o} head ratio ${ratio}`);
  }
});

t('clips: names, lengths, loops, tracks of every clip, seamless loops, volume-keeping squash (F138-AC-14…AC-16)', () => {
  const g = glb('anim_kid_a');
  const { json } = g;
  const byName = Object.fromEntries(json.animations.map((a) => [a.name, a]));
  assert.deepEqual(Object.keys(byName).sort(), Object.keys(CLIPS).sort());
  const nodeName = (i) => json.nodes[i].name;
  for (const [name, [len, loop]] of Object.entries(CLIPS)) {
    const a = byName[name];
    const times = a.samplers.map((s) => json.accessors[s.input].max[0]);
    const duration = Math.max(...times);
    if (len !== null) assert.ok(Math.abs(duration - len) < 0.04, `${name} length ${duration}`);
    assert.equal(Boolean(a.extras?.loop), Boolean(loop), `${name} loop flag`);
    const tracks = new Set(a.channels.map((c) => `${nodeName(c.target.node)}.${c.target.path}`));
    for (const b of BONES) assert.ok(tracks.has(`${b}.rotation`), `${name} ${b}.rotation`);
    for (const need of ['root.translation', 'root.scale', 'chest.scale']) assert.ok(tracks.has(need), `${name} ${need}`);
    for (const c of a.channels) {
      const values = accessorValues(g, a.samplers[c.sampler].output);
      if (loop) {
        const first = values[0]; const last = values[values.length - 1];
        const d = Math.max(...first.map((x, i) => Math.abs(x - last[i])));
        const sign = c.target.path === 'rotation' && first.reduce((s, x, i) => s + x * last[i], 0) < 0 ? 2 : d;
        assert.ok(Math.min(d, sign) < 0.02, `${name} ${nodeName(c.target.node)}.${c.target.path} loop seam ${d}`);
      }
      if (c.target.path === 'scale' && nodeName(c.target.node) === 'root') {
        for (const s of values) assert.ok(Math.abs(s[0] * s[1] * s[2] - 1) < 0.02, `${name} squash volume ${s}`);
      }
    }
  }
});

t('faces, hair and accessories are rigid on one bone (no lag behind the head or hand)', () => {
  const rigid = { chr_face_: 'head', chr_hair_: 'head', chr_body_: 'head', chr_acc_cap_star: 'head', chr_acc_glasses_round: 'head',
    chr_acc_backpack_owl: 'chest', chr_acc_flag_small: 'arm_r' };
  for (const p of PARTS) {
    const bone = Object.entries(rigid).find(([k]) => p.startsWith(k))?.[1];
    if (!bone) continue;
    const g = glb(p);
    const names = g.json.skins[0].joints.map((i) => g.json.nodes[i].name);
    for (const n of g.json.nodes) {
      if (n.mesh === undefined) continue;
      for (const prim of g.json.meshes[n.mesh].primitives) {
        const J = accessorValues(g, prim.attributes.JOINTS_0);
        const W = accessorValues(g, prim.attributes.WEIGHTS_0);
        J.forEach((row, i) => row.forEach((j, k) => {
          if (W[i][k] > 1e-4) assert.equal(names[j], bone, `${p} ${n.name} vertex ${i}`);
        }));
      }
    }
  }
});
