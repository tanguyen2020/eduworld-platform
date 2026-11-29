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

/** Mesh statistics of a glb: triangles per LOD, joints, max influences per vertex, materials, images, animations. */
export function glbStats(glb) {
  const { json } = glb;
  const tris = [0, 0, 0];
  const meshNodes = [];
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
  };
}

export function pngSize(buf) {
  const sig = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]);
  if (buf.length < 24 || !buf.subarray(0, 8).equals(sig) || buf.toString('ascii', 12, 16) !== 'IHDR') {
    throw new Error('not a PNG');
  }
  return { width: buf.readUInt32BE(16), height: buf.readUInt32BE(20) };
}
