# SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0102, ADR-0107); the base hair caps derive from the Kenney
# "Mini Characters" pack (CC0-1.0).
"""Hair silhouettes of the F138 kit (owner decision 2026-11-29: "curly must read as curly, styles must not look
alike"). Each catalog style starts from a pack hair cap (rounded by chr_refine with the head frame, so it hugs the
rounded head) and gets recipe-driven edits in final space (metres, character faces +Y):

- `drop`: delete pack islands (e.g. the top bun of the ponytail source, the side lumps of the braids source);
- `flare`: push the lower hair outwards (bob: a bell that ends at the jaw);
- `lift`: stretch the hair above a height away from the head centre (spiky: taller spikes);
- `curls`: clusters of round curls on the hair/head surface (Fibonacci directions above a hairline, deterministic);
- `chain`: a row of ellipsoids along control points (ponytail tail, braids, ahoge), `tie`: a ring (hair clip colour).

Control points are in head units: (x, y, z) × the head half extents from the head centre (+y = front, +z = up).
Everything is deterministic (no random numbers): rebuilding gives byte-identical files.
"""
from __future__ import annotations

import math
import os

import bmesh
from mathutils import Matrix, Vector
from mathutils.bvhtree import BVHTree

import chr_refine as cr

HAIR, HAIR2, CLIP = 2, 3, 4  # indices in build_characters.CLASSES


BASE_OPS = {"drop", "flare", "lift"}
# segments (around, along) of the added ellipsoids per LOD
LOD_SEGS = [(10, 6), (6, 4), (3, 3)]
CURL_SEGS = [(7, 4), (4, 3), (4, 3)]


def edit_base(build, spec: dict, part) -> None:
    """Shape edits of the dense pack hair cap (drop / flare / lift)."""
    ops = [op for op in spec.get("shape", []) if op["op"] in BASE_OPS]
    if not ops:
        return
    c, h = build.head_frame()
    bm = bmesh.new()
    bm.from_mesh(part.data)
    for op in ops:
        {"drop": _drop, "flare": _flare, "lift": _lift}[op["op"]](bm, c, h, op)
    bm.to_mesh(part.data)
    bm.free()


def add_parts(build, spec: dict, lod, lod_index: int) -> None:
    """Script-built hair parts (curls, chains, ties) at the resolution of one LOD; skipped at LOD2 when the recipe
    op says `min_lod_skip`."""
    ops = [op for op in spec.get("shape", []) if op["op"] not in BASE_OPS]
    if not ops:
        return
    import bpy  # noqa: PLC0415
    c, h = build.head_frame()
    bm = bmesh.new()
    bm.from_mesh(lod.data)
    cls = bm.faces.layers.int.get("cls") or bm.faces.layers.int.new("cls")
    head = build.head_obj() if any(op["op"] in ("curls", "spikes") for op in ops) else None
    segs = LOD_SEGS[lod_index]
    for op in ops:
        if lod_index >= op.get("max_lod", 9) + 1:
            continue
        kind = op["op"]
        if kind == "curls":
            _curls(bm, cls, c, h, op, head, CURL_SEGS[lod_index], lod_index)
        elif kind == "chain":
            _chain(bm, cls, c, h, op, segs)
        elif kind == "spikes":
            _spikes(bm, cls, c, h, op, head, segs)
        elif kind == "tie":
            _tie(bm, cls, c, h, op, segs)
        else:
            raise ValueError(f"unknown hair op {kind}")
    bm.to_mesh(lod.data)
    bm.free()
    if head is not None:
        me = head.data
        bpy.data.objects.remove(head)
        bpy.data.meshes.remove(me)


def crown_height(build, part) -> float:
    """Highest hair point over the top of the head (inside the cap footprint), metres above the head centre."""
    c, h = build.head_frame()
    zs = [v.co.z - c.z for v in part.data.vertices
          if abs(v.co.x - c.x) < h.x * 0.75 and abs(v.co.y - c.y) < h.y * 0.75]
    return max(zs) if zs else 0.0


def _hu(c: Vector, h: Vector, p) -> Vector:
    return Vector((c.x + p[0] * h.x, c.y + p[1] * h.y, c.z + p[2] * h.z))


def _drop(bm, c, h, op) -> None:
    """Deletes islands whose centre (head units) is above `above_z` or beyond `beyond_abs_x`."""
    dead = []
    for isl in cr.islands(bm):
        lo, hi = cr.bbox(isl)
        m = (lo + hi) * 0.5
        u = Vector(((m.x - c.x) / h.x, (m.y - c.y) / h.y, (m.z - c.z) / h.z))
        if os.environ.get("EW_DEBUG_REFINE"):
            print(f"HAIR_ISLAND n={len(isl)} centre_hu=({u.x:.2f},{u.y:.2f},{u.z:.2f}) lo={tuple(round((lo[i]-c[i])/h[i],2) for i in range(3))} hi={tuple(round((hi[i]-c[i])/h[i],2) for i in range(3))}")
        if ("above_z" in op and u.z > op["above_z"]) or ("beyond_abs_x" in op and abs(u.x) > op["beyond_abs_x"]) \
                or ("behind_y" in op and u.y < op["behind_y"] and u.z < op.get("below_z", 9.0)):
            dead += isl
    if dead:
        bmesh.ops.delete(bm, geom=dead, context="VERTS")


def _flare(bm, c, h, op) -> None:
    """Horizontal push away from the head axis, 0 at `z_top`, `amount` × head half width at `z_bottom` and below."""
    zt, zb, amt = op["z_top"], op["z_bottom"], op["amount"]
    for v in bm.verts:
        z = (v.co.z - c.z) / h.z
        if z >= zt:
            continue
        t = min(1.0, (zt - z) / max(zt - zb, 1e-6))
        t = t * t * (3 - 2 * t)
        d = Vector((v.co.x - c.x, (v.co.y - c.y) * op.get("front_k", 1.0), 0.0))
        if d.length < 1e-6:
            continue
        if (v.co.y - c.y) / h.y > op.get("skip_front_y", 9.0):
            continue  # the fringe stays straight
        v.co += d.normalized() * (amt * h.x * t)


def _lift(bm, c, h, op) -> None:
    """Stretches hair above `above_z` (head units) away from the head centre: d' = d · (1 + factor·(z − above_z))."""
    for v in bm.verts:
        z = (v.co.z - c.z) / h.z
        if z <= op["above_z"]:
            continue
        d = v.co - c
        v.co = c + d * (1.0 + op["factor"] * (z - op["above_z"]))


def _ellipsoid(bm, cls, center: Vector, radii: Vector, rot: Matrix, value: int, segs=(10, 6)) -> None:
    u, w = segs
    top = bm.verts.new(center + rot @ Vector((0, 0, radii.z)))
    rings = []
    for i in range(1, w):
        phi = math.pi * i / w
        ring = []
        for j in range(u):
            th = 2 * math.pi * j / u
            local = Vector((math.sin(phi) * math.cos(th) * radii.x, math.sin(phi) * math.sin(th) * radii.y,
                            math.cos(phi) * radii.z))
            ring.append(bm.verts.new(center + rot @ local))
        rings.append(ring)
    bottom = bm.verts.new(center + rot @ Vector((0, 0, -radii.z)))
    faces = []
    for j in range(u):
        k = (j + 1) % u
        faces.append(bm.faces.new((top, rings[0][j], rings[0][k])))
        for r in range(len(rings) - 1):
            faces.append(bm.faces.new((rings[r][j], rings[r + 1][j], rings[r + 1][k], rings[r][k])))
        faces.append(bm.faces.new((rings[-1][j], bottom, rings[-1][k])))
    for f in faces:
        f[cls] = value
        f.smooth = True


def _align(z_axis: Vector) -> Matrix:
    """Rotation taking local +Z to `z_axis`."""
    return z_axis.normalized().to_track_quat("Z", "Y").to_matrix()


def _curls(bm, cls, c, h, op, head, segs, lod_index: int) -> None:
    """Round curls on the outer surface (hair cap or head), directions on a Fibonacci sphere above a hairline that
    runs from `hairline_back` (behind) to `hairline_front` (forehead), head units."""
    me = bmesh.new()
    me.from_mesh(head.data)
    bmesh.ops.transform(me, matrix=Matrix.Identity(4), verts=me.verts)
    tree_head = BVHTree.FromBMesh(me)
    tree_hair = BVHTree.FromBMesh(bm)
    me.free()
    n = int(op["count"])
    golden = math.pi * (3.0 - math.sqrt(5.0))
    r0, r1 = op["radius"]
    placed = 0
    for i in range(n):
        z = 1.0 - (i + 0.5) / n * 2.0
        rad = math.sqrt(max(0.0, 1.0 - z * z))
        a = golden * i
        d = Vector((math.cos(a) * rad, math.sin(a) * rad, z))
        front = d.y  # −1 back … +1 front
        t = (front + 1.0) * 0.5
        hairline = op["hairline_back"] * (1 - t) + op["hairline_front"] * t
        if abs(d.x) > 0.8 and z < op.get("hairline_side", hairline):
            continue
        if z < hairline:
            continue
        dw = Vector((d.x * h.x, d.y * h.y, d.z * h.z)).normalized()
        origin = c + dw * 1.0
        hits = [tree.ray_cast(origin, -dw) for tree in (tree_hair, tree_head)]
        best = None
        for loc, nor, _i, dist in hits:
            if loc is not None and (best is None or dist < best[3]):
                best = (loc, nor, _i, dist)
        if best is None:
            continue
        loc, nor = best[0], best[1]
        # deterministic size variation (golden-ratio sequence), smaller curls at the crown so caps fit
        f = (i * 0.618034) % 1.0
        r = r0 + (r1 - r0) * f
        if z > op.get("crown_z", 0.8):
            r *= op.get("crown_scale", 0.8)
        centre = loc + nor * (r * op.get("lift", 0.35))
        rot = _align(nor)
        _ellipsoid(bm, cls, centre, Vector((r, r, r * op.get("flat", 0.8))), rot, HAIR, segs)
        placed += 1
    for p in op.get("extra", []):  # fringe curls at the forehead
        centre = _hu(c, h, p[:3])
        r = p[3]
        _ellipsoid(bm, cls, centre, Vector((r, r, r * 0.85)), Matrix.Identity(3), HAIR, segs)


def _chain(bm, cls, c, h, op, segs) -> None:
    """Ellipsoids along `points` (head units) with `radii` (metres), elongated along the chain by `stretch`;
    `wobble` offsets every other bead sideways (plaits)."""
    pts = [_hu(c, h, p) for p in op["points"]]
    radii = op["radii"]
    value = {"hair": HAIR, "hair2": HAIR2, "hair_clip": CLIP}[op.get("cls", "hair")]
    for i, (p, r) in enumerate(zip(pts, radii)):
        a = pts[max(i - 1, 0)]
        b = pts[min(i + 1, len(pts) - 1)]
        axis = (b - a) if (b - a).length > 1e-6 else Vector((0, 0, 1))
        rot = _align(axis)
        side = Vector(op.get("wobble_axis", (1, 0, 0)))
        off = side * (op.get("wobble", 0.0) * (1 if i % 2 == 0 else -1))
        _ellipsoid(bm, cls, p + off, Vector((r, r * op.get("depth", 1.0), r * op.get("stretch", 1.2))), rot, value,
                   segs)


def _tie(bm, cls, c, h, op, segs) -> None:
    """A hair tie: a flattened ring-ish ellipsoid (hair clip colour) at `at` oriented along `axis`."""
    p = _hu(c, h, op["at"])
    r = op["radius"]
    _ellipsoid(bm, cls, p, Vector((r, r, r * op.get("flat", 0.45))), _align(Vector(op["axis"])), CLIP,
               (segs[0], max(3, segs[1] - 2)))


def _surface_points(bm, c, h, op, head):
    """(i, z, point, normal) on the outer hair/head surface for Fibonacci directions above the recipe hairline."""
    hb = bmesh.new()
    hb.from_mesh(head.data)
    tree_head = BVHTree.FromBMesh(hb)
    hb.free()
    tree_hair = BVHTree.FromBMesh(bm)
    n = int(op["count"])
    golden = math.pi * (3.0 - math.sqrt(5.0))
    out = []
    for i in range(n):
        z = 1.0 - (i + 0.5) / n * 2.0
        rad = math.sqrt(max(0.0, 1.0 - z * z))
        a = golden * i
        d = Vector((math.cos(a) * rad, math.sin(a) * rad, z))
        t = (d.y + 1.0) * 0.5
        hairline = op["hairline_back"] * (1 - t) + op["hairline_front"] * t
        if z < hairline or (abs(d.x) > 0.8 and z < op.get("hairline_side", hairline)):
            continue
        dw = Vector((d.x * h.x, d.y * h.y, d.z * h.z)).normalized()
        best = None
        for tree in (tree_hair, tree_head):
            loc, nor, _i, dist = tree.ray_cast(c + dw, -dw)
            if loc is not None and (best is None or dist < best[2]):
                best = (loc, nor, dist)
        if best is not None:
            out.append((i, z, best[0], best[1]))
    return out


def _spikes(bm, cls, c, h, op, head, segs) -> None:
    """Soft pointed tufts (cones with a rounded base ring) along the surface normal bent up/back (spiky style)."""
    sides = max(4, segs[0] - 2)
    l0, l1 = op["length"]
    for i, z, loc, nor in _surface_points(bm, c, h, op, head):
        f = (i * 0.618034) % 1.0
        length = l0 + (l1 - l0) * f
        if z > op.get("crown_z", 0.8):
            length *= op.get("crown_scale", 0.7)
        axis = (nor + Vector((0, op.get("back_bias", 0.0), op.get("up_bias", 0.0)))).normalized()
        r = op["radius"]
        base = loc - axis * (r * 0.4)
        rot = _align(axis)
        ring = [bm.verts.new(base + rot @ Vector((math.cos(2 * math.pi * k / sides) * r,
                                                  math.sin(2 * math.pi * k / sides) * r, 0.0)))
                for k in range(sides)]
        mid = [bm.verts.new(base + rot @ Vector((math.cos(2 * math.pi * k / sides) * r * 0.55,
                                                 math.sin(2 * math.pi * k / sides) * r * 0.55, length * 0.45)))
               for k in range(sides)]
        tip = bm.verts.new(base + axis * (length + r * 0.4))
        bottom = bm.verts.new(base - axis * (r * 0.2))
        faces = []
        for k in range(sides):
            k2 = (k + 1) % sides
            faces.append(bm.faces.new((ring[k], ring[k2], mid[k2], mid[k])))
            faces.append(bm.faces.new((mid[k], mid[k2], tip)))
            faces.append(bm.faces.new((ring[k2], ring[k], bottom)))
        for fc in faces:
            fc[cls] = HAIR
            fc.smooth = True
