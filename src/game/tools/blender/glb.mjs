// SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0107).
// Minimal glTF 2.0 binary (.glb) and PNG readers for lint_models.mjs (F138, F140; WORLD_RENDERING §8.5). No dependency,
// no code from the asset is ever run: the files are parsed as data only.
import fs from 'node:fs';

const COMPONENTS = { SCALAR: 1, VEC2: 2, VEC3: 3, VEC4: 4, MAT4: 16 };
const READERS = {
  5120: ['getInt8', 1], 5121: ['getUint8', 1], 5122: ['getInt16', 2], 5123: ['getUint16', 2], 5125: ['getUint32', 4],
  5126: ['getFloat32', 4],
};
const NORMALIZE = { 5121: 255, 5123: 65535, 5120: 127, 5122: 32767 };

export function parseGlb(buf) {
  if (buf.length < 20 || buf.readUInt32LE(0) !== 0x46546c67) throw new Error('not a glTF binary (magic)');
  if (buf.readUInt32LE(4) !== 2) throw new Error('glTF version is not 2');
  const total = buf.readUInt32LE(8);
  if (total !== buf.length) throw new Error(`length header ${total} != file size ${buf.length}`);
  let off = 12;
  let json = null;
  let bin = null;
  while (off + 8 <= buf.length) {
    const len = buf.readUInt32LE(off);
    const type = buf.readUInt32LE(off + 4);
    const data = buf.subarray(off + 8, off + 8 + len);
    if (type === 0x4e4f534a) json = JSON.parse(data.toString('utf8'));
    else if (type === 0x004e4942) bin = data;
    off += 8 + len;
  }
  if (!json) throw new Error('no JSON chunk');
  return { json, bin };
}

export function readGlb(file) {
  return parseGlb(fs.readFileSync(file));
}

/** Values of an accessor as an array of arrays (one per element); normalised integers → floats. */
export function accessorValues(glb, index) {
  const { json, bin } = glb;
  const acc = json.accessors[index];
  const n = COMPONENTS[acc.type];
  const [fn, size] = READERS[acc.componentType];
  const view = json.bufferViews[acc.bufferView];
  const stride = view.byteStride || n * size;
  const base = (view.byteOffset || 0) + (acc.byteOffset || 0);
  const dv = new DataView(bin.buffer, bin.byteOffset, bin.byteLength);
  const out = [];
  for (let i = 0; i < acc.count; i++) {
    const row = [];
    for (let c = 0; c < n; c++) {
      let v = dv[fn](base + i * stride + c * size, true);
      if (acc.normalized && NORMALIZE[acc.componentType]) v /= NORMALIZE[acc.componentType];
      row.push(v);
    }
    out.push(row);
  }
  return out;
}

const LOD_RE = /_LOD(\d)$/;
/** Godot import hints (WORLD_RENDERING §8.1): collision/navmesh nodes are never drawn, so they are not render triangles. */
export const COLLISION_RE = /-(col|colonly|convcol|convcolonly|navmesh)$/;

/** Mesh statistics of a glb: triangles per LOD, joints, max influences per vertex, materials, images, animations. */
export function glbStats(glb) {
  const { json } = glb;
  const tris = [0, 0, 0];
  const meshNodes = [];
  const collisionNodes = [];
  let collisionTris = 0;
  for (const node of json.nodes || []) {
    if (node.mesh === undefined) continue;
    const mesh = json.meshes[node.mesh];
    const name = node.name || mesh.name || '';
    const m = name.match(LOD_RE);
    let t = 0;
    for (const prim of mesh.primitives) {
      if ((prim.mode ?? 4) !== 4) continue;
      const count = prim.indices !== undefined ? json.accessors[prim.indices].count : json.accessors[prim.attributes.POSITION].count;
      t += count / 3;
    }
    if (COLLISION_RE.test(name)) { collisionNodes.push(name); collisionTris += t; continue; }
    if (m) tris[Number(m[1])] += t;
    else for (let i = 0; i < 3; i++) tris[i] += t;
    meshNodes.push({ name, mesh, node });
  }
  let influences = 0;
  let extraJointSets = false;
  for (const { mesh } of meshNodes) {
    for (const prim of mesh.primitives) {
      if (prim.attributes.JOINTS_1 !== undefined || prim.attributes.WEIGHTS_1 !== undefined) extraJointSets = true;
      if (prim.attributes.WEIGHTS_0 === undefined) continue;
      for (const w of accessorValues(glb, prim.attributes.WEIGHTS_0)) {
        influences = Math.max(influences, w.filter((x) => x > 1e-4).length);
      }
    }
  }
  const joints = Math.max(0, ...(json.skins || []).map((s) => s.joints.length));
  const materials = new Set();
  for (const { mesh } of meshNodes) for (const prim of mesh.primitives) {
    if (prim.material !== undefined) materials.add(json.materials[prim.material].name || `#${prim.material}`);
  }
  return {
    tris, joints, influences: extraJointSets ? Math.max(influences, 5) : influences,
    materials: [...materials].sort(), images: (json.images || []).length,
    animations: (json.animations || []).map((a) => a.name), meshNodes: meshNodes.map((m) => m.name),
    collisionNodes, collisionTris,
  };
}

const IDENTITY = [1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1];

/** Column-major 4×4 of a glTF node (matrix or TRS). */
function nodeMatrix(node) {
  if (node.matrix) return node.matrix;
  const [x, y, z, w] = node.rotation || [0, 0, 0, 1];
  const [sx, sy, sz] = node.scale || [1, 1, 1];
  const [tx, ty, tz] = node.translation || [0, 0, 0];
  return [
    (1 - 2 * (y * y + z * z)) * sx, 2 * (x * y + z * w) * sx, 2 * (x * z - y * w) * sx, 0,
    2 * (x * y - z * w) * sy, (1 - 2 * (x * x + z * z)) * sy, 2 * (y * z + x * w) * sy, 0,
    2 * (x * z + y * w) * sz, 2 * (y * z - x * w) * sz, (1 - 2 * (x * x + y * y)) * sz, 0,
    tx, ty, tz, 1,
  ];
}

function mul(a, b) {
  const o = new Array(16).fill(0);
  for (let c = 0; c < 4; c++) for (let r = 0; r < 4; r++) for (let k = 0; k < 4; k++) o[c * 4 + r] += a[k * 4 + r] * b[c * 4 + k];
  return o;
}

const grow = (box, p) => { for (let i = 0; i < 3; i++) { box.min[i] = Math.min(box.min[i], p[i]); box.max[i] = Math.max(box.max[i], p[i]); } };
const emptyBox = () => ({ min: [Infinity, Infinity, Infinity], max: [-Infinity, -Infinity, -Infinity] });

/**
 * World-space bounding boxes (glTF axes: Y up, −Z forward, metres) read from the vertex positions:
 * `render` = drawn meshes of LOD0 (and meshes without LOD suffix), `lods[i]` per LOD, `collision` = one box per
 * collision node (`-col`, `-colonly`, …).
 */
export function glbBounds(glb) {
  const { json } = glb;
  const world = new Map();
  const visit = (i, parent) => {
    const m = mul(parent, nodeMatrix(json.nodes[i]));
    world.set(i, m);
    for (const c of json.nodes[i].children || []) visit(c, m);
  };
  for (const r of json.scenes?.[json.scene ?? 0]?.nodes || []) visit(r, IDENTITY);
  const render = emptyBox();
  const lods = [emptyBox(), emptyBox(), emptyBox()];
  const collision = [];
  (json.nodes || []).forEach((node, i) => {
    if (node.mesh === undefined || !world.has(i)) return;
    const name = node.name || json.meshes[node.mesh].name || '';
    const m = world.get(i);
    const box = emptyBox();
    for (const prim of json.meshes[node.mesh].primitives) {
      for (const [x, y, z] of accessorValues(glb, prim.attributes.POSITION)) {
        grow(box, [m[0] * x + m[4] * y + m[8] * z + m[12], m[1] * x + m[5] * y + m[9] * z + m[13], m[2] * x + m[6] * y + m[10] * z + m[14]]);
      }
    }
    if (COLLISION_RE.test(name)) { collision.push({ name, ...box }); return; }
    const lod = name.match(LOD_RE);
    if (!lod || lod[1] === '0') { grow(render, box.min); grow(render, box.max); }
    const li = lod ? Number(lod[1]) : -1;
    for (let k = 0; k < 3; k++) if (li === -1 || li === k) { grow(lods[k], box.min); grow(lods[k], box.max); }
  });
  return { render, lods, collision };
}

export function pngSize(buf) {
  const sig = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]);
  if (buf.length < 24 || !buf.subarray(0, 8).equals(sig) || buf.toString('ascii', 12, 16) !== 'IHDR') {
    throw new Error('not a PNG');
  }
  return { width: buf.readUInt32BE(16), height: buf.readUInt32BE(20) };
}

/**
 * Simplified collision shapes of a glb (F140): every connected piece of the `-col`/`-colonly` meshes (one box or
 * cylinder each), as its vertex list in glTF coordinates. Node transforms are applied.
 */
export function collisionShapes(glb) {
  const { json } = glb;
  const shapes = [];
  const world = new Map();
  const visit = (i, parent) => {
    const m = mul(parent, nodeMatrix(json.nodes[i]));
    world.set(i, m);
    for (const c of json.nodes[i].children || []) visit(c, m);
  };
  for (const r of json.scenes?.[json.scene ?? 0]?.nodes || []) visit(r, IDENTITY);
  (json.nodes || []).forEach((node, ni) => {
    if (node.mesh === undefined || !COLLISION_RE.test(node.name || '') || !world.has(ni)) return;
    const m = world.get(ni);
    for (const prim of json.meshes[node.mesh].primitives) {
      const pos = accessorValues(glb, prim.attributes.POSITION).map(([x, y, z]) => [
        m[0] * x + m[4] * y + m[8] * z + m[12], m[1] * x + m[5] * y + m[9] * z + m[13], m[2] * x + m[6] * y + m[10] * z + m[14]]);
      const idx = prim.indices !== undefined ? accessorValues(glb, prim.indices).map((r) => r[0]) : pos.map((_, i) => i);
      const parent = pos.map((_, i) => i);
      const find = (i) => { while (parent[i] !== i) { parent[i] = parent[parent[i]]; i = parent[i]; } return i; };
      const same = new Map(); // vertices split per face by the exporter: join equal positions first
      pos.forEach((p, i) => { const k = p.map((c) => c.toFixed(4)).join(","); if (same.has(k)) parent[find(i)] = find(same.get(k)); else same.set(k, i); });
      for (let t = 0; t + 2 < idx.length; t += 3) {
        const a = find(idx[t]);
        for (const b of [idx[t + 1], idx[t + 2]]) parent[find(b)] = a;
      }
      const groups = new Map();
      pos.forEach((p, i) => { const r = find(i); if (!groups.has(r)) groups.set(r, []); groups.get(r).push(p); });
      shapes.push(...groups.values());
    }
  });
  return shapes;
}
