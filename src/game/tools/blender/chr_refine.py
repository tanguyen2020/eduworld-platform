# SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0102, ADR-0107).
"""Soft, rounded shapes for the F138 kit (owner decision 2026-11-29: refine the Kenney base towards "Chibi anime
cartoon 3D"). Runs on a pack mesh in the pack's own T-pose space (before the arms are lowered), so every box of the
pack is still axis-aligned:

1. weld the split vertices, Catmull-Clark subdivide (dense, soft) — face attributes and vertex groups follow;
2. "round warp": each part is pulled towards a superellipsoid of its frame (centre, half extents) by a scale that
   depends only on the direction from the centre, so layers on the same ray (hair over scalp, sleeve over arm,
   jacket over shirt) keep their order and never cross; limbs round only their cross-section, feet keep a flat sole;
3. hidden faces (inside another island moved by the same bone, e.g. an arm inside its sleeve) are deleted so the
   triangle budget goes to what is seen.

The dense result is decimated per LOD by build_characters.Build.lods (targets in chr_recipe.json `lod_tris`).
Deterministic: no random numbers, element order canonicalised after every topology change.
"""
from __future__ import annotations

import bmesh
import bpy
from mathutils import Vector
from mathutils.bvhtree import BVHTree


def weld(me, dist: float) -> None:
    bm = bmesh.new()
    bm.from_mesh(me)
    bmesh.ops.remove_doubles(bm, verts=bm.verts, dist=dist)
    bm.to_mesh(me)
    bm.free()


def subdivide(obj, levels: int) -> None:
    if levels <= 0:
        return
    mod = obj.modifiers.new("refine_subd", "SUBSURF")
    mod.levels = mod.render_levels = levels
    mod.uv_smooth = "NONE"
    mod.boundary_smooth = "ALL"
    mod.use_creases = True
    bpy.ops.object.select_all(action="DESELECT")
    obj.select_set(True)
    bpy.context.view_layer.objects.active = obj
    bpy.ops.object.modifier_apply(modifier=mod.name)


def islands(bm) -> list[list]:
    """Connected vertex sets of a welded bmesh, in a stable order (by lowest vertex index)."""
    bm.verts.ensure_lookup_table()
    seen: set[int] = set()
    out = []
    for v in bm.verts:
        if v.index in seen:
            continue
        stack, cur = [v], []
        seen.add(v.index)
        while stack:
            x = stack.pop()
            cur.append(x)
            for e in x.link_edges:
                o = e.other_vert(x)
                if o.index not in seen:
                    seen.add(o.index)
                    stack.append(o)
        out.append(sorted(cur, key=lambda q: q.index))
    return out


def bbox(verts) -> tuple[Vector, Vector]:
    lo = Vector((min(v.co.x for v in verts), min(v.co.y for v in verts), min(v.co.z for v in verts)))
    hi = Vector((max(v.co.x for v in verts), max(v.co.y for v in verts), max(v.co.z for v in verts)))
    return lo, hi


def warp_point(p: Vector, center: Vector, half: Vector, exp: float, k: float, axes: str = "xyz") -> Vector:
    """Superellipsoid round warp (see module doc). `axes` = the axes that are rounded (others keep their value)."""
    d = p - center
    q = [d[i] / max(half[i], 1e-6) if "xyz"[i] in axes else 0.0 for i in range(3)]
    ninf = max(abs(c) for c in q)
    if ninf < 1e-9:
        return p.copy()
    npow = sum(abs(c) ** exp for c in q) ** (1.0 / exp)
    s = 1.0 + (ninf / npow - 1.0) * k
    out = p.copy()
    for i in range(3):
        if "xyz"[i] in axes:
            out[i] = center[i] + d[i] * s
    return out


def dominant_group(obj, verts) -> str:
    names = {g.index: g.name for g in obj.vertex_groups}
    tally: dict[str, float] = {}
    me = obj.data
    for v in verts:
        for g in me.vertices[v.index].groups:
            tally[names[g.group]] = tally.get(names[g.group], 0.0) + g.weight
    return max(sorted(tally), key=lambda n: tally[n]) if tally else "root"


def segment_of(bone: str, lo: Vector, hi: Vector, cfg: dict) -> str:
    """Body part of a pack island: torso, arm, hand, leg, foot, head (pack bone names, T-pose)."""
    c = (lo + hi) * 0.5
    if bone.startswith("arm"):
        return "hand" if abs(c.x) > cfg["hand_split_x"] else "arm"
    if bone.startswith("leg"):
        return "foot" if c.z < cfg["foot_split_z"] else "leg"
    if bone == "head":
        return "head"
    return "torso"


def round_mesh(obj, kind: str, cfg: dict) -> dict:
    """Weld → subdivide → round warp → cull hidden faces, in pack space. `kind` = body | head. Returns stats."""
    me = obj.data
    weld(me, cfg["weld_m"])
    subdivide(obj, int(cfg["subdivision"]))
    me = obj.data
    bm = bmesh.new()
    bm.from_mesh(me)
    isl = islands(bm)
    groups: dict[str, list[int]] = {}
    seg_of_island: list[str] = []
    bone_of_island: list[str] = []
    boxes = []
    for i, verts in enumerate(isl):
        lo, hi = bbox(verts)
        bone = dominant_group(obj, verts)
        if kind == "head":
            size, mid = hi - lo, (lo + hi) * 0.5
            hf = cfg["head_frame"]
            qz = (mid.z - hf["center"][2]) / hf["half"][2]
            seg = "ear" if (size.length < cfg["ear_max_size"] and abs(mid.x) > cfg["ear_min_abs_x"]
                            and abs(qz) < cfg["ear_max_abs_qz"]) else "head"
        else:
            seg = segment_of(bone, lo, hi, cfg)
        side = "l" if (lo + hi).x > 0 else "r"
        key = seg if seg in ("torso", "head") else f"{seg}_{side}"
        if seg == "ear":
            key = f"ear_{i}"
        groups.setdefault(key, []).append(i)
        seg_of_island.append(seg)
        bone_of_island.append(bone)
        boxes.append((lo, hi))
    if kind == "body" and "torso" in groups:
        _clamp_bands(isl, boxes, groups["torso"], cfg)
    frames = {}
    for key, members in groups.items():
        seg = seg_of_island[members[0]]
        p = cfg["parts"]["head" if seg == "ear" else seg]
        if seg in ("head", "ear"):
            hf = cfg["head_frame"]
            center, half = Vector(hf["center"]), Vector(hf["half"])
        else:
            lo = Vector((min(boxes[m][0].x for m in members), min(boxes[m][0].y for m in members),
                         min(boxes[m][0].z for m in members)))
            hi = Vector((max(boxes[m][1].x for m in members), max(boxes[m][1].y for m in members),
                         max(boxes[m][1].z for m in members)))
            center, half = (lo + hi) * 0.5, (hi - lo) * 0.5
            if p.get("flat_bottom"):
                center.z, half.z = lo.z, hi.z - lo.z
        frames[key] = (center, half, p)
    island_key = {}
    for key, members in groups.items():
        for m in members:
            island_key[m] = key
    for i, verts in enumerate(isl):
        center, half, p = frames[island_key[i]]
        for v in verts:
            v.co = warp_point(v.co, center, half, p["exp"], p["k"], p.get("axes", "xyz"))
        if seg_of_island[i] == "ear":  # ears: also own round warp on top of the head warp (soft round ears)
            lo, hi = bbox(verts)
            c, h = (lo + hi) * 0.5, (hi - lo) * 0.5
            for v in verts:
                v.co = warp_point(v.co, c, h, 2.0, cfg["parts"]["ear"]["k_own"])
            sc = cfg["parts"]["ear"].get("scale", 1.0)
            anchor = Vector((lo.x if c.x > 0 else hi.x, c.y, c.z))  # smaller ears, still touching the head
            for v in verts:
                v.co = anchor + (v.co - anchor) * sc
    culled = cull_hidden(bm, isl, bone_of_island, cfg["cull_margin_m"])
    bm.to_mesh(me)
    bm.free()
    return {"islands": len(isl), "culled_faces": culled}


def _clamp_bands(isl, boxes, members, cfg) -> None:
    """Thin torso bands (waistband, hem) wider than the torso read as a ledge or a 'tray' in front of the belly:
    scale them horizontally about the torso core so they stand out by at most `band_margin` (pack units)."""
    vol = lambda b: (b[1] - b[0]).x * (b[1] - b[0]).y * (b[1] - b[0]).z  # noqa: E731
    core = max(members, key=lambda m: (vol(boxes[m]), -m))
    clo, chi = boxes[core]
    cc, ch = (clo + chi) * 0.5, (chi - clo) * 0.5
    for m in members:
        lo, hi = boxes[m]
        if m == core or (hi - lo).z > cfg["band_max_h"]:
            continue
        h = (hi - lo) * 0.5
        sx = min(1.0, (ch.x + cfg["band_margin"]) / max(h.x, 1e-6))
        sy = min(1.0, (ch.y + cfg["band_margin"]) / max(h.y, 1e-6))
        c = (lo + hi) * 0.5
        for v in isl[m]:
            v.co.x = cc.x + (v.co.x - c.x) * sx + (c.x - cc.x)
            v.co.y = cc.y + (v.co.y - c.y) * sy + (c.y - cc.y) * sy
        boxes[m] = bbox(isl[m])


def cull_hidden(bm, isl, bone_of_island, margin: float) -> int:
    """Deletes faces whose three+ corners are inside another closed island moved by the same bone."""
    bm.verts.ensure_lookup_table()
    bm.faces.ensure_lookup_table()
    vert_island = {}
    for i, verts in enumerate(isl):
        for v in verts:
            vert_island[v.index] = i
    trees = {}
    for i, verts in enumerate(isl):
        vs = {v.index for v in verts}
        faces = [f for f in bm.faces if f.verts[0].index in vs]
        if len(faces) < 6 or any(e.is_boundary for f in faces for e in f.edges):
            continue  # open shells cannot enclose anything
        coords = [v.co.copy() for v in bm.verts]
        polys = [[v.index for v in f.verts] for f in faces]
        trees[i] = BVHTree.FromPolygons(coords, polys)
    dead = []
    for f in bm.faces:
        own = vert_island[f.verts[0].index]
        for j, tree in trees.items():
            if j == own or bone_of_island[j] != bone_of_island[own]:
                continue
            if all(_inside(tree, v.co, margin) for v in f.verts):
                dead.append(f)
                break
    if dead:
        bmesh.ops.delete(bm, geom=dead, context="FACES")
        bmesh.ops.delete(bm, geom=[v for v in bm.verts if not v.link_faces], context="VERTS")
    return len(dead)


def _inside(tree, co: Vector, margin: float) -> bool:
    hit = tree.find_nearest(co)
    if hit[0] is None:
        return False
    loc, normal = hit[0], hit[1]
    d = co - loc
    return d.dot(normal) < -margin


def tri_count(me) -> int:
    me.calc_loop_triangles()
    return len(me.loop_triangles)


def decimate_to(obj, target: int) -> None:
    """Collapse decimation to about `target` triangles (no-op when already below)."""
    n = tri_count(obj.data)
    if target <= 0 or n <= target:
        return
    mod = obj.modifiers.new("lod_dec", "DECIMATE")
    mod.decimate_type = "COLLAPSE"
    mod.ratio = max(0.01, target / float(n))
    mod.use_collapse_triangulate = True
    bpy.ops.object.select_all(action="DESELECT")
    obj.select_set(True)
    bpy.context.view_layer.objects.active = obj
    bpy.ops.object.modifier_apply(modifier=mod.name)


def unsubdivide(obj, iterations: int) -> None:
    """Reverses Catmull-Clark grid levels (keeps the dense positions: rounded shape, borders on grid lines)."""
    if iterations <= 0:
        return
    mod = obj.modifiers.new("lod_unsub", "DECIMATE")
    mod.decimate_type = "UNSUBDIV"
    mod.iterations = iterations
    bpy.ops.object.select_all(action="DESELECT")
    obj.select_set(True)
    bpy.context.view_layer.objects.active = obj
    bpy.ops.object.modifier_apply(modifier=mod.name)


def smooth_all(me) -> None:
    for p in me.polygons:
        p.use_smooth = True
    for name in ("sharp_edge", "sharp_face"):
        a = me.attributes.get(name)
        if a is not None:
            me.attributes.remove(a)


__all__ = ["round_mesh", "decimate_to", "unsubdivide", "smooth_all", "tri_count", "warp_point", "weld",
           "subdivide", "islands", "bbox"]
