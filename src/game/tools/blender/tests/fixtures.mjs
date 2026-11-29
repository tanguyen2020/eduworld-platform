// SPDX-License-Identifier: MIT — EduWorld first-party.
// TEST DOUBLE (AGENTS R17): synthetic .glb / .png files and a throw-away game root for lint_models tests. Nothing here
// comes from a downloaded pack.
import crypto from 'node:crypto';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import zlib from 'node:zlib';

const pad4 = (b, fill = 0) => (b.length % 4 ? Buffer.concat([b, Buffer.alloc(4 - (b.length % 4), fill)]) : b);

/**
 * meshes: [{ name, tris, influences = 1, materials = ['chr_cloth'], box = [[x0,y0,z0],[x1,y1,z1]] }] (box: the vertices
 * span exactly that box, glTF axes); joints: number of skin joints; images: count.
 */
export function makeGlb({ meshes = [{ name: 'part_LOD0', tris: 10 }], joints = 8, images = 0, extraJointSet = false } = {}) {
  const json = { asset: { version: '2.0', generator: 'TEST DOUBLE' }, scenes: [{ nodes: [] }], scene: 0, nodes: [], meshes: [],
    accessors: [], bufferViews: [], buffers: [{ byteLength: 0 }], materials: [] };
  const chunks = [];
  let offset = 0;
  const view = (buf) => {
    const b = pad4(buf);
    json.bufferViews.push({ buffer: 0, byteOffset: offset, byteLength: buf.length });
    chunks.push(b);
    offset += b.length;
    return json.bufferViews.length - 1;
  };
  const matIndex = new Map();
  const mat = (name) => {
    if (!matIndex.has(name)) { json.materials.push({ name }); matIndex.set(name, json.materials.length - 1); }
    return matIndex.get(name);
  };
  const jointNodes = [];
  for (let j = 0; j < joints; j++) { json.nodes.push({ name: `joint_${j}` }); jointNodes.push(json.nodes.length - 1); }
  if (joints) json.skins = [{ joints: jointNodes }];
  for (const m of meshes) {
    const prims = [];
    for (const mname of m.materials || ['chr_cloth']) {
      const verts = m.tris * 3;
      const pos = Buffer.alloc(verts * 12);
      if (m.box) {
        const [a, b] = m.box;
        for (let i = 0; i < verts; i++) { const k = i % 3; pos.writeFloatLE(k === 1 ? b[0] : a[0], i * 12); pos.writeFloatLE(k === 2 ? b[1] : a[1], i * 12 + 4); pos.writeFloatLE(k === 0 ? b[2] : a[2], i * 12 + 8); }
        json.accessors.push({ bufferView: view(pos), componentType: 5126, count: verts, type: 'VEC3', min: a, max: b });
      } else {
        for (let i = 0; i < verts; i++) { pos.writeFloatLE(i % 3 === 1 ? 1 : 0, i * 12); pos.writeFloatLE(i % 3 === 2 ? 1 : 0, i * 12 + 4); pos.writeFloatLE(i * 0.001, i * 12 + 8); }
        json.accessors.push({ bufferView: view(pos), componentType: 5126, count: verts, type: 'VEC3', min: [0, 0, 0], max: [1, 1, verts * 0.001] });
      }
      const attributes = { POSITION: json.accessors.length - 1 };
      if (joints) {
        const k = m.influences ?? 1;
        const w = Buffer.alloc(verts * 16);
        const jb = Buffer.alloc(verts * 4);
        for (let i = 0; i < verts; i++) for (let c = 0; c < 4; c++) { w.writeFloatLE(c < k ? 1 / k : 0, i * 16 + c * 4); jb.writeUInt8(c, i * 4 + c); }
        json.accessors.push({ bufferView: view(jb), componentType: 5121, count: verts, type: 'VEC4' });
        attributes.JOINTS_0 = json.accessors.length - 1;
        json.accessors.push({ bufferView: view(w), componentType: 5126, count: verts, type: 'VEC4' });
        attributes.WEIGHTS_0 = json.accessors.length - 1;
        if (extraJointSet) { attributes.JOINTS_1 = attributes.JOINTS_0; attributes.WEIGHTS_1 = attributes.WEIGHTS_0; }
      }
      prims.push({ attributes, material: mat(mname) });
    }
    json.meshes.push({ name: m.name, primitives: prims });
    json.nodes.push({ name: m.name, mesh: json.meshes.length - 1, ...(joints ? { skin: 0 } : {}) });
    json.scenes[0].nodes.push(json.nodes.length - 1);
  }
  if (images) {
    json.images = [];
    for (let i = 0; i < images; i++) json.images.push({ bufferView: view(makePng(4, 4)), mimeType: 'image/png' });
  }
  const bin = Buffer.concat(chunks);
  json.buffers[0].byteLength = bin.length;
  const jbuf = pad4(Buffer.from(JSON.stringify(json)), 0x20);
  const header = Buffer.alloc(12);
  const total = 12 + 8 + jbuf.length + 8 + bin.length;
  header.writeUInt32LE(0x46546c67, 0); header.writeUInt32LE(2, 4); header.writeUInt32LE(total, 8);
  const jh = Buffer.alloc(8); jh.writeUInt32LE(jbuf.length, 0); jh.writeUInt32LE(0x4e4f534a, 4);
  const bh = Buffer.alloc(8); bh.writeUInt32LE(bin.length, 0); bh.writeUInt32LE(0x004e4942, 4);
  return Buffer.concat([header, jh, jbuf, bh, bin]);
}

export function makePng(w, h) {
  const crc = (buf) => { let c = ~0; for (const b of buf) { c ^= b; for (let k = 0; k < 8; k++) c = (c >>> 1) ^ (0xedb88320 & -(c & 1)); } return ~c >>> 0; };
  const chunk = (type, data) => { const len = Buffer.alloc(4); len.writeUInt32BE(data.length); const td = Buffer.concat([Buffer.from(type), data]); const c = Buffer.alloc(4); c.writeUInt32BE(crc(td)); return Buffer.concat([len, td, c]); };
  const ihdr = Buffer.alloc(13); ihdr.writeUInt32BE(w, 0); ihdr.writeUInt32BE(h, 4); ihdr[8] = 8; ihdr[9] = 6;
  const raw = Buffer.alloc((w * 4 + 1) * h);
  return Buffer.concat([Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]), chunk('IHDR', ihdr), chunk('IDAT', zlib.deflateSync(raw)), chunk('IEND', Buffer.alloc(0))]);
}

export const sha = (b) => crypto.createHash('sha256').update(b).digest('hex');

const LICENSES = `| Path (glob) | Source | Author | License | Date |
|---|---|---|---|---|
| \`assets/models/chr/textured/chr_kit_a_albedo.png\` | first-party | EduWorld | MIT | 2026-11-29 |
| \`assets/models/*/textured/**\` | manifest | Kenney | CC0-1.0 | 2026-11-29 |
| \`assets/models/**\` | first-party | EduWorld | MIT | 2026-11-29 |
`;

/** A valid throw-away game root: one body, hair, outfit, atlas; returns {root, manifest, write(), files}. */
export function makeRoot({ licenses = LICENSES } = {}) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'ew-models-'));
  const dir = path.join(root, 'assets', 'models', 'chr', 'textured');
  fs.mkdirSync(dir, { recursive: true });
  fs.mkdirSync(path.join(root, 'assets', 'models', 'licenses'), { recursive: true });
  fs.writeFileSync(path.join(root, 'assets', 'models', 'licenses', 'test-pack.txt'), 'CC0 TEST DOUBLE\n');
  fs.writeFileSync(path.join(root, 'assets', 'LICENSES.md'), licenses);
  const manifest = {
    schema_version: 1,
    packs: { 'test-pack': { page_url: 'https://kenney.nl/assets/test-pack', author: 'TEST DOUBLE', license: 'CC0-1.0',
      license_evidence: 'License: Creative Commons CC0', license_file: 'assets/models/licenses/test-pack.txt',
      pack_sha256: 'a'.repeat(64), version: '1.0', retrieved: '2026-11-29' } },
    files: [],
  };
  const gen = { script: 'src/game/tools/blender/build_characters.py', recipe: 'src/game/tools/blender/chr_recipe.json', blender: '4.5.10 LTS' };
  const put = (name, buf, extra) => {
    fs.writeFileSync(path.join(dir, name), buf);
    const rec = { path: `assets/models/chr/textured/${name}`, kind: 'character_part', budget_class: 'character', license: 'CC0-1.0',
      derivative_license: 'MIT', author: 'TEST DOUBLE', sources: [{ pack: 'test-pack', file: 'x.glb', source_sha256: 'b'.repeat(64) }],
      sha256: sha(buf), generator: gen, review: { agent_checked: true, owner_approved: false }, ...extra };
    manifest.files.push(rec);
    return rec;
  };
  const lods = (n0, n1, n2, base = 'part') => [{ name: `${base}_LOD0`, tris: n0 }, { name: `${base}_LOD1`, tris: n1 }, { name: `${base}_LOD2`, tris: n2 }];
  put('chr_body_kid_a.glb', makeGlb({ meshes: lods(900, 150, 60, 'head') }), { slot: 'body' });
  put('chr_hair_bob_a.glb', makeGlb({ meshes: lods(1000, 180, 80, 'hair') }), { slot: 'hair' });
  put('chr_outfit_school_a.glb', makeGlb({ meshes: lods(3000, 500, 220, 'top') }), { slot: 'outfit' });
  const png = makePng(512, 512);
  fs.writeFileSync(path.join(dir, 'chr_kit_a_albedo.png'), png);
  manifest.files.push({ path: 'assets/models/chr/textured/chr_kit_a_albedo.png', kind: 'texture', budget_class: 'character_texture',
    license: 'MIT', author: 'TEST DOUBLE', sources: [], sha256: sha(png), generator: gen, review: { agent_checked: true, owner_approved: false } });
  const write = () => fs.writeFileSync(path.join(root, 'assets', 'models', 'model_manifest.json'), JSON.stringify(manifest, null, 2));
  write();
  return { root, dir, manifest, write, put, lods };
}

/**
 * A valid environment kit in a throw-away root (TEST DOUBLE): a zone atlas, a large prop with LOD0/LOD1 and collision, a
 * 2 m fence module (pivot at the segment start), a terrain piece. Returns the makeRoot handle plus `putEnv(name, buf,
 * extra)` that records under assets/models/<category>/textured/.
 */
export function makeEnvRoot() {
  const firstParty = '| `assets/models/*/textured/*_playground_*` | first-party | EduWorld | MIT | 2026-11-29 |\n';
  const r = makeRoot({ licenses: LICENSES.replace('| `assets/models/*/textured/**`', `${firstParty}| \`assets/models/*/textured/**\``) });
  const gen = { script: 'src/game/tools/blender/build_playground.py', recipe: 'src/game/tools/blender/playground_recipe.json', blender: '4.5.10 LTS' };
  const putEnv = (name, buf, extra = {}) => {
    const cat = name.split('_')[0];
    const dir = path.join(r.root, 'assets', 'models', cat, 'textured');
    fs.mkdirSync(dir, { recursive: true });
    fs.writeFileSync(path.join(dir, name), buf);
    const rec = { path: `assets/models/${cat}/textured/${name}`, kind: name.endsWith('.png') ? 'texture' : cat, budget_class: 'prop_large',
      license: 'MIT', author: 'TEST DOUBLE', sources: [], sha256: sha(buf), generator: gen, zone: 'social_zone',
      review: { agent_checked: true, owner_approved: false }, ...extra };
    r.manifest.files.push(rec);
    r.write();
    return rec;
  };
  const box = (x0, y0, z0, x1, y1, z1) => [[x0, y0, z0], [x1, y1, z1]];
  const mat = ['env_playground_a'];
  putEnv('env_playground_a_albedo.png', makePng(512, 512), { budget_class: 'zone_texture', kind: 'texture' });
  putEnv('prop_playground_slide_a.glb', makeGlb({ joints: 0, meshes: [
    { name: 'slide_LOD0', tris: 2000, materials: mat, box: box(-0.7, 0, -2, 0.7, 2.4, 2) },
    { name: 'slide_LOD1', tris: 800, materials: mat, box: box(-0.7, 0, -2, 0.7, 2.4, 2) },
    { name: 'tower-colonly', tris: 12, materials: mat, box: box(-0.7, 0, -2, 0.7, 2.2, -0.6) },
  ] }), { collision: true });
  putEnv('env_playground_fence_straight_a.glb', makeGlb({ joints: 0, meshes: [
    { name: 'fence_LOD0', tris: 300, materials: mat, box: box(0, 0, -0.06, 2, 0.8, 0.06) },
    { name: 'fence-colonly', tris: 12, materials: mat, box: box(0, 0, -0.06, 2, 0.8, 0.06) },
  ] }), { budget_class: 'prop_small', module_length_m: 2, collision: true });
  putEnv('env_playground_ground_a.glb', makeGlb({ joints: 0, meshes: [{ name: 'ground', tris: 900, materials: mat, box: box(-7, 0, -10, 7, 0.03, 10) }] }),
    { budget_class: 'terrain', collision: false });
  return { ...r, putEnv, box, mat };
}
