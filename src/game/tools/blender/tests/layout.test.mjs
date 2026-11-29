// SPDX-License-Identifier: MIT — EduWorld first-party.
// F140 T012 (F140-AC-02, AC-03, AC-05, AC-06, AC-07; TC-WLD-007 pre-check in Node): the Sân Chơi Bạn Bè layout
// (playground_layout.json) against the committed models' simplified collision (-colonly nodes read from the .glb):
// clearance ≥ playground_min_clearance between fence, equipment, seats and trees (or attached/clustered), gate ≥ 2 ×,
// every walkable cell reachable from the gate (no dead pocket), hub_instance_capacity people of radius 0.4 m fit
// inside, F071 anchors kept clear (interact_radius_default), every area of F140-AC-02 present, equipment ≤ 2.5 m,
// seat points exist in the models, the fence ring closes on the module grid. Parameters come from CONFIG_DEFAULTS (R33).
// The Godot scene test (navmesh, bot, T019) is the integration job's; this is the data-level gate for the layout.
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import { collisionShapes, glbBounds, readGlb } from '../glb.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const REPO = path.resolve(here, '..', '..', '..', '..', '..');
const MODELS = process.env.EW_MODELS_ROOT || path.resolve(here, '..', '..', '..', 'assets', 'models');
const layout = JSON.parse(fs.readFileSync(path.join(here, '..', 'playground_layout.json'), 'utf8'));
const cfgMd = fs.readFileSync(path.join(REPO, 'docs', '00-overview', 'CONFIG_DEFAULTS.md'), 'utf8');

/** First number of the value cell of a CONFIG_DEFAULTS row (Vietnamese decimal comma). */
export function configNumber(md, name) {
  const line = md.split('\n').find((l) => l.startsWith(`| \`${name}\` |`));
  if (!line) throw new Error(`CONFIG_DEFAULTS has no row ${name}`);
  return Number(line.split('|')[2].trim().match(/^[\d.,]+/)[0].replace(',', '.'));
}

const CLEAR = configNumber(cfgMd, 'playground_min_clearance');
const INTERACT = configNumber(cfgMd, 'interact_radius_default');
const CAPACITY = configNumber(cfgMd, 'hub_instance_capacity');
const MAX_EQUIPMENT_H = 2.5; // F140-AC-07
const EQUIPMENT = new Set(['slide', 'swing', 'seesaw', 'climb', 'sandbox', 'carousel', 'spring']);
const REQUIRED_AREAS = ['slide', 'swing', 'seesaw', 'climb', 'sandbox', 'carousel', 'seating', 'picnic', 'garden',
  'shade_trees', 'lamps', 'sign'];

const modelFile = (m) => path.join(MODELS, m.split('_')[0], 'textured', `${m}.glb`);
const present = fs.existsSync(modelFile('env_playground_gate_a'));
const t = present ? test : test.skip;
const cache = new Map();
function model(m) {
  if (!cache.has(m)) {
    const glb = readGlb(modelFile(m));
    cache.set(m, { glb, bounds: glbBounds(glb), shapes: collisionShapes(glb).map((s) => hull(s.map((p) => [p[0], p[2]]))) });
  }
  return cache.get(m);
}

// ---------------------------------------------------------------- 2D geometry (x, z)

function hull(pts) {
  const p = [...new Map(pts.map((q) => [`${q[0].toFixed(4)},${q[1].toFixed(4)}`, q])).values()].sort((a, b) => a[0] - b[0] || a[1] - b[1]);
  if (p.length < 3) return p;
  const cross = (o, a, b) => (a[0] - o[0]) * (b[1] - o[1]) - (a[1] - o[1]) * (b[0] - o[0]);
  const lo = [];
  for (const q of p) { while (lo.length >= 2 && cross(lo[lo.length - 2], lo[lo.length - 1], q) <= 0) lo.pop(); lo.push(q); }
  const up = [];
  for (const q of [...p].reverse()) { while (up.length >= 2 && cross(up[up.length - 2], up[up.length - 1], q) <= 0) up.pop(); up.push(q); }
  return lo.slice(0, -1).concat(up.slice(0, -1));
}

const place = (poly, at, yaw) => {
  const a = (yaw * Math.PI) / 180;
  const c = Math.cos(a);
  const s = Math.sin(a);
  return poly.map(([x, z]) => [x * c + z * s + at[0], -x * s + z * c + at[2]]);
};

function segDist(p, a, b) {
  const dx = b[0] - a[0];
  const dz = b[1] - a[1];
  const l2 = dx * dx + dz * dz || 1e-12;
  const u = Math.max(0, Math.min(1, ((p[0] - a[0]) * dx + (p[1] - a[1]) * dz) / l2));
  return Math.hypot(p[0] - a[0] - u * dx, p[1] - a[1] - u * dz);
}

function inside(p, poly) {
  let c = false;
  for (let i = 0, j = poly.length - 1; i < poly.length; j = i++) {
    const [xi, zi] = poly[i];
    const [xj, zj] = poly[j];
    if ((zi > p[1]) !== (zj > p[1]) && p[0] < ((xj - xi) * (p[1] - zi)) / (zj - zi) + xi) c = !c;
  }
  return c;
}

export function pointPolyDist(p, poly) {
  if (inside(p, poly)) return 0;
  let d = Infinity;
  for (let i = 0; i < poly.length; i++) d = Math.min(d, segDist(p, poly[i], poly[(i + 1) % poly.length]));
  return d;
}

export function polyDist(a, b) {
  if (a.some((p) => inside(p, b)) || b.some((p) => inside(p, a))) return 0;
  let d = Infinity;
  for (const p of a) d = Math.min(d, pointPolyDist(p, b));
  for (const p of b) d = Math.min(d, pointPolyDist(p, a));
  return d;
}

const box = (w, d) => [[-w / 2, -d / 2], [w / 2, -d / 2], [w / 2, d / 2], [-w / 2, d / 2]];

// ---------------------------------------------------------------- obstacles of the layout

function obstacles() {
  const out = [];
  layout.fence.forEach((f, i) => {
    for (const s of model(f.model).shapes) out.push({ id: f.id || `fence#${i}`, group: 'fence', model: f.model, poly: place(s, f.at, f.yaw) });
  });
  for (const it of layout.items) {
    const group = it.group || it.id;
    for (const s of model(it.model).shapes) out.push({ id: it.id, group, attach: it.attach, outside: !!it.outside, poly: place(s, it.at, it.yaw) });
    if (it.keepout) out.push({ id: `${it.id}:keepout`, group, attach: it.attach, outside: !!it.outside, poly: place(box(...it.keepout), it.at, it.yaw) });
  }
  return out;
}

const OBST = present ? obstacles() : [];
const groups = () => {
  const g = new Map();
  for (const o of OBST) { if (!g.has(o.group)) g.set(o.group, []); g.get(o.group).push(o); }
  return g;
};

// ---------------------------------------------------------------- tests

t('every referenced model exists and has a manifest record (F140-AC-08, AC-10)', () => {
  const manifest = JSON.parse(fs.readFileSync(path.join(MODELS, 'model_manifest.json'), 'utf8'));
  const recs = new Set(manifest.files.map((f) => f.path));
  for (const m of new Set([...layout.fence, ...layout.ground, ...layout.items].map((x) => x.model).concat(layout.scatter.flatMap((s) => s.models)))) {
    assert.ok(fs.existsSync(modelFile(m)), `${m}.glb`);
    assert.ok(recs.has(`assets/models/${m.split('_')[0]}/textured/${m}.glb`), `${m} manifest record`);
  }
});

t('every area of F140-AC-02 is present', () => {
  const have = new Set(layout.items.map((i) => i.area));
  for (const a of REQUIRED_AREAS) assert.ok(have.has(a), `area ${a}`);
  assert.ok(layout.fence.some((f) => f.model === 'env_playground_gate_a'), 'entrance gate');
  assert.ok(layout.ground.some((g) => g.model === 'env_playground_ground_a'), 'lawn');
  assert.ok(layout.ground.some((g) => /softpad/.test(g.model)), 'coloured soft surface');
  for (const a of layout.areas) assert.ok(REQUIRED_AREAS.includes(a.id) || have.has(a.id), `listed area ${a.id} used`);
});

t('the fence ring closes on the module grid (every side covered by modules and the gate, ± 1 mm)', () => {
  const L = layout.module_length_m;
  const [x0, x1] = layout.bounds.x;
  const [z0, z1] = layout.bounds.z;
  const sides = { n: [], s: [], e: [], w: [] };
  for (const f of layout.fence) {
    const len = /gate/.test(f.model) ? 2 * L : /straight/.test(f.model) ? L : 0;
    if (!len) continue;
    const a = (f.yaw * Math.PI) / 180;
    const end = [f.at[0] + Math.cos(a) * len, f.at[2] - Math.sin(a) * len];
    const seg = [[f.at[0], f.at[2]], end];
    const on = (v, w) => Math.abs(v - w) < 1e-3;
    if (on(seg[0][1], z0) && on(seg[1][1], z0)) sides.n.push([Math.min(seg[0][0], end[0]), Math.max(seg[0][0], end[0])]);
    else if (on(seg[0][1], z1) && on(seg[1][1], z1)) sides.s.push([Math.min(seg[0][0], end[0]), Math.max(seg[0][0], end[0])]);
    else if (on(seg[0][0], x1) && on(seg[1][0], x1)) sides.e.push([Math.min(seg[0][1], end[1]), Math.max(seg[0][1], end[1])]);
    else if (on(seg[0][0], x0) && on(seg[1][0], x0)) sides.w.push([Math.min(seg[0][1], end[1]), Math.max(seg[0][1], end[1])]);
    else assert.fail(`fence piece at ${f.at} yaw ${f.yaw} is not on the boundary`);
  }
  for (const [k, span] of [['n', [x0, x1]], ['s', [x0, x1]], ['e', [z0, z1]], ['w', [z0, z1]]]) {
    const iv = sides[k].sort((a, b) => a[0] - b[0]);
    let cur = span[0];
    for (const [a, b] of iv) { assert.ok(Math.abs(a - cur) < 1e-3, `side ${k}: gap or overlap at ${cur}`); cur = b; }
    assert.ok(Math.abs(cur - span[1]) < 1e-3, `side ${k} ends at ${cur}, expected ${span[1]}`);
  }
});

t(`clearance: fence, equipment, seats, trees ≥ playground_min_clearance (${CLEAR} m) apart, or attached/clustered (F140-AC-03)`, () => {
  const g = [...groups().entries()];
  const bad = [];
  const tol = layout.attach_tolerance_m;
  for (let i = 0; i < g.length; i++) {
    for (let j = i + 1; j < g.length; j++) {
      const [ga, la] = g[i];
      const [gb, lb] = g[j];
      let d = Infinity;
      for (const a of la) for (const b of lb) d = Math.min(d, polyDist(a.poly, b.poly));
      if (d >= CLEAR - 1e-6) continue;
      const attached = la.some((o) => o.attach === gb) || lb.some((o) => o.attach === ga);
      if (attached && d <= tol) continue;
      bad.push(`${ga} ↔ ${gb}: ${d.toFixed(2)} m`);
    }
  }
  assert.deepEqual(bad, []);
});

t('the gate opening is ≥ 2 × playground_min_clearance and its approach is clear (F140-AC-03, edge case "40 people at the gate")', () => {
  const pillars = OBST.filter((o) => o.id === 'gate');
  assert.equal(pillars.length, 2, 'two gate pillars');
  const w = polyDist(pillars[0].poly, pillars[1].poly);
  assert.ok(w >= 2 * CLEAR, `gate opening ${w.toFixed(2)} m ≥ ${2 * CLEAR}`);
  const a = [layout.gate.outside_point[0], layout.gate.outside_point[2]];
  const b = [layout.gate.inside_point[0], layout.gate.inside_point[2]];
  for (const o of OBST.filter((x) => x.id !== 'gate')) {
    const d = Math.min(...o.poly.map((p) => segDist(p, a, b)), ...[a, b].map((p) => pointPolyDist(p, o.poly)));
    assert.ok(d >= CLEAR - 1e-6, `${o.id} is ${d.toFixed(2)} m from the gate axis (< ${CLEAR})`);
  }
});

t('inside items stay within the fence; outside items do not', () => {
  const [x0, x1] = layout.bounds.x;
  const [z0, z1] = layout.bounds.z;
  for (const o of OBST.filter((x) => x.group !== 'fence')) {
    const inBounds = o.poly.every(([x, z]) => x > x0 && x < x1 && z > z0 && z < z1);
    const outBounds = o.poly.every(([x, z]) => x < x0 || x > x1 || z < z0 || z > z1);
    assert.ok(o.outside ? outBounds : inBounds, `${o.id} ${o.outside ? 'must be outside' : 'must be inside'} the fence`);
  }
});

t(`F071 anchors and spawn stay outside and ≥ interact_radius_default (${INTERACT} m) from every obstacle (F140-AC-01)`, () => {
  for (const a of layout.anchors) {
    const p = [a.pos[0] - layout.origin[0], a.pos[2] - layout.origin[2]];
    const d = Math.min(...OBST.map((o) => pointPolyDist(p, o.poly)));
    assert.ok(d >= INTERACT, `${a.id} is ${d.toFixed(2)} m from an obstacle`);
  }
});

/** Walkable grid inside the fence (0.1 m): free when the agent disc does not touch any obstacle. */
function grid() {
  const step = 0.1;
  const r = layout.agent_radius_m;
  const [x0, x1] = layout.bounds.x;
  const [z0, z1] = layout.bounds.z;
  const nx = Math.round((x1 - x0) / step);
  const nz = Math.round((z1 - z0) / step);
  const near = OBST.map((o) => ({ o, min: [Math.min(...o.poly.map((p) => p[0])) - r, Math.min(...o.poly.map((p) => p[1])) - r],
    max: [Math.max(...o.poly.map((p) => p[0])) + r, Math.max(...o.poly.map((p) => p[1])) + r] }));
  const free = new Uint8Array(nx * nz);
  for (let j = 0; j < nz; j++) {
    for (let i = 0; i < nx; i++) {
      const p = [x0 + (i + 0.5) * step, z0 + (j + 0.5) * step];
      free[j * nx + i] = near.every(({ o, min, max }) => p[0] < min[0] || p[0] > max[0] || p[1] < min[1] || p[1] > max[1] || pointPolyDist(p, o.poly) > r) ? 1 : 0;
    }
  }
  return { step, nx, nz, x0, z0, free };
}

const G = present ? grid() : null;

t('every walkable cell inside the fence is reachable from the gate — no dead pocket (F140-AC-03, SC-002 data check)', () => {
  const { nx, nz, step, x0, z0, free } = G;
  const start = [layout.gate.inside_point[0], layout.gate.inside_point[2]];
  const si = Math.floor((start[0] - x0) / step);
  const sj = Math.floor((start[1] - z0) / step);
  assert.equal(free[sj * nx + si], 1, 'gate inside point is walkable');
  const seen = new Uint8Array(nx * nz);
  const q = [sj * nx + si];
  seen[q[0]] = 1;
  while (q.length) {
    const c = q.pop();
    const i = c % nx;
    const j = (c - i) / nx;
    for (const [di, dj] of [[1, 0], [-1, 0], [0, 1], [0, -1]]) {
      const a = i + di;
      const b = j + dj;
      if (a < 0 || b < 0 || a >= nx || b >= nz) continue;
      const n = b * nx + a;
      if (free[n] && !seen[n]) { seen[n] = 1; q.push(n); }
    }
  }
  let unreached = 0;
  let total = 0;
  for (let k = 0; k < free.length; k++) { if (free[k]) { total++; if (!seen[k]) unreached++; } }
  assert.equal(unreached, 0, `${unreached} of ${total} walkable cells cannot be reached from the gate`);
  assert.ok(total * step * step > 100, `walkable area ${(total * step * step).toFixed(0)} m²`);
});

t(`hub_instance_capacity (${CAPACITY}) people of radius ${0.4} m fit inside without overlapping (F140-AC-05)`, () => {
  const { nx, nz, step, free } = G;
  const placed = [];
  const minD = 2 * layout.agent_radius_m;
  for (let j = 0; j < nz; j += 2) {
    for (let i = 0; i < nx; i += 2) {
      if (!free[j * nx + i]) continue;
      const p = [i * step, j * step];
      if (placed.every((o) => Math.hypot(o[0] - p[0], o[1] - p[1]) >= minD)) placed.push(p);
    }
  }
  assert.ok(placed.length >= CAPACITY, `${placed.length} people fit, need ${CAPACITY}`);
});

t('play equipment is ≤ 2.5 m high and sits on the ground (F140-AC-07)', () => {
  for (const it of layout.items.filter((i) => EQUIPMENT.has(i.area))) {
    const { min, max } = model(it.model).bounds.render;
    assert.ok(max[1] - min[1] <= MAX_EQUIPMENT_H + 1e-6, `${it.id} is ${(max[1] - min[1]).toFixed(2)} m high`);
    assert.ok(Math.abs(min[1]) < 0.01, `${it.id} floats`);
  }
});

t('seat points: every listed seat exists in its model and every model seat is listed (F140-AC-06)', () => {
  const byItem = new Map(layout.items.map((i) => [i.id, i]));
  const listed = new Set();
  for (const s of layout.seats) {
    const it = byItem.get(s.item);
    assert.ok(it, `seat ${s.seat_id}: item ${s.item}`);
    const nodes = model(it.model).glb.json.nodes.map((n) => n.name);
    assert.ok(nodes.includes(`seat_${s.index}`), `${s.seat_id}: ${it.model} has seat_${s.index}`);
    listed.add(`${s.item}:${s.index}`);
    assert.match(s.seat_id, /^playground\.[a-z0-9_]+\.\d+$/);
  }
  for (const it of layout.items) {
    const seats = model(it.model).glb.json.nodes.filter((n) => /^seat_\d+$/.test(n.name || ''));
    for (const n of seats) assert.ok(listed.has(`${it.id}:${n.name.slice(5)}`), `${it.id} ${n.name} is not listed`);
    for (const n of seats) assert.ok((n.translation?.[1] ?? 0) <= 0.8, `${it.id} ${n.name} is a child-height seat`);
  }
});

t('scatter regions have per-preset densities and only decoration models (no collision)', () => {
  for (const s of layout.scatter) {
    assert.ok(s.density.low <= s.density.medium && s.density.medium <= s.density.high, s.id);
    for (const m of s.models) assert.equal(model(m).shapes.length, 0, `${m} scattered but has collision`);
  }
});
