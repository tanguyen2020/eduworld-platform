# SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0102, ADR-0107).
"""First-party accessory shapes of the F138 kit (no pack has them in the chibi style): star cap, owl backpack, small
flag. Built with bmesh in EduWorld space (metres, character faces +Y in Blender = −Z glTF), placed from the built
head box / hand position, coloured through named parts → atlas swatches `<acc>.<part>` (colours = design tokens of
chr_recipe.json). Edge creases keep the silhouette when LOD0 is subdivided ("Stylized 3D Cartoon": round, soft).
"""
from __future__ import annotations

import math

import bmesh
import bpy
from mathutils import Matrix, Vector


class Shape:
    def __init__(self, parts: list[str]) -> None:
        self.parts = parts
        self.bm = bmesh.new()
        self.part = self.bm.faces.layers.int.new("part")
        self.crease = self.bm.edges.layers.float.new("crease_edge")

    def _tag(self, faces, part: str, crease: float) -> None:
        idx = self.parts.index(part)
        for f in faces:
            f[self.part] = idx
            for e in f.edges:
                e[self.crease] = max(e[self.crease], crease)

    def _new(self, before: set):
        return [f for f in self.bm.faces if f not in before]

    def sphere(self, part: str, center: Vector, scale: Vector, keep_above: float | None = None, segs=(20, 10),
               crease: float = 0.0) -> None:
        before = set(self.bm.faces)
        verts = self._uv_sphere(segs[0], segs[1])
        if keep_above is not None:
            dead = [v for v in verts if v.co.z < keep_above - 1e-6]
            bmesh.ops.delete(self.bm, geom=dead, context="VERTS")
            verts = [v for v in verts if v.is_valid]
            edge = [e for e in self.bm.edges if e.is_boundary and all(v in verts for v in e.verts)]
            if edge:
                bmesh.ops.holes_fill(self.bm, edges=edge, sides=0)
        for v in verts:
            if v.is_valid:
                v.co = Vector((v.co.x * scale.x, v.co.y * scale.y, v.co.z * scale.z)) + center
        self._tag(self._new(before), part, crease)

    def _uv_sphere(self, u: int, v: int) -> list:
        """Unit UV sphere built element by element (bmesh.ops.create_uvsphere orders its output differently from run
        to run, which breaks byte-identical rebuilds)."""
        top = self.bm.verts.new((0.0, 0.0, 1.0))
        rings = []
        for i in range(1, v):
            phi = math.pi * i / v
            rings.append([self.bm.verts.new((math.sin(phi) * math.cos(2 * math.pi * j / u),
                                             math.sin(phi) * math.sin(2 * math.pi * j / u), math.cos(phi)))
                          for j in range(u)])
        bottom = self.bm.verts.new((0.0, 0.0, -1.0))
        for j in range(u):
            k = (j + 1) % u
            self.bm.faces.new((top, rings[0][j], rings[0][k]))
            for r in range(len(rings) - 1):
                self.bm.faces.new((rings[r][j], rings[r + 1][j], rings[r + 1][k], rings[r][k]))
            self.bm.faces.new((rings[-1][j], bottom, rings[-1][k]))
        return [top] + [x for ring in rings for x in ring] + [bottom]

    def cylinder(self, part: str, center: Vector, radius: float, depth: float, axis: str = "Z", segs: int = 16,
                 scale: Vector | None = None, crease: float = 0.6) -> None:
        before = set(self.bm.faces)
        geom = bmesh.ops.create_cone(self.bm, cap_ends=True, cap_tris=False, segments=segs, radius1=radius,
                                     radius2=radius, depth=depth)
        rot = {"Z": Matrix.Identity(3), "Y": Matrix.Rotation(math.pi / 2, 3, "X"),
               "X": Matrix.Rotation(math.pi / 2, 3, "Y")}[axis]
        for v in geom["verts"]:
            co = rot @ v.co
            if scale is not None:
                co = Vector((co.x * scale.x, co.y * scale.y, co.z * scale.z))
            v.co = co + center
        self._tag(self._new(before), part, crease)

    def box(self, part: str, center: Vector, size: Vector, crease: float = 0.55) -> None:
        before = set(self.bm.faces)
        geom = bmesh.ops.create_cube(self.bm, size=1.0)
        for v in geom["verts"]:
            v.co = Vector((v.co.x * size.x, v.co.y * size.y, v.co.z * size.z)) + center
        self._tag(self._new(before), part, crease)

    def prism(self, part: str, center: Vector, pts: list[tuple[float, float]], depth: float, plane: str = "XZ",
              crease: float = 1.0) -> None:
        """Polygon (2D points in `plane`) extruded by `depth` along the plane normal (−Y for XZ, +X for YZ)."""
        before = set(self.bm.faces)
        if plane == "XZ":
            verts = [self.bm.verts.new(center + Vector((a, 0.0, b))) for a, b in pts]
            n = Vector((0, -1, 0))
        else:
            verts = [self.bm.verts.new(center + Vector((0.0, a, b))) for a, b in pts]
            n = Vector((1, 0, 0))
        face = self.bm.faces.new(verts)
        ext = bmesh.ops.extrude_face_region(self.bm, geom=[face])
        moved = [g for g in ext["geom"] if isinstance(g, bmesh.types.BMVert)]
        bmesh.ops.translate(self.bm, verts=moved, vec=n * depth)
        bmesh.ops.recalc_face_normals(self.bm, faces=self._new(before))
        self._tag(self._new(before), part, crease)

    def star(self, part: str, center: Vector, r_out: float, r_in: float, depth: float, normal: str = "Y",
             sign: float = 1.0) -> None:
        """Extruded 5-point star facing ±`normal`."""
        before = set(self.bm.faces)
        pts = []
        for i in range(10):
            a = math.pi / 2 + i * math.pi / 5
            r = r_out if i % 2 == 0 else r_in
            pts.append((r * math.cos(a), r * math.sin(a)))
        verts = []
        for (a, b) in pts:
            if normal == "Y":
                co = Vector((a, 0.0, b))
            else:  # "X"
                co = Vector((0.0, a, b))
            verts.append(self.bm.verts.new(co + center))
        face = self.bm.faces.new(verts)
        n = Vector((0, sign, 0)) if normal == "Y" else Vector((sign, 0, 0))
        ext = bmesh.ops.extrude_face_region(self.bm, geom=[face])
        moved = [g for g in ext["geom"] if isinstance(g, bmesh.types.BMVert)]
        bmesh.ops.translate(self.bm, verts=moved, vec=n * depth)
        bmesh.ops.recalc_face_normals(self.bm, faces=self._new(before))
        self._tag(self._new(before), part, 1.0)

    def to_object(self, name: str):
        bmesh.ops.recalc_face_normals(self.bm, faces=list(self.bm.faces))
        # extrude/fill ops order new faces differently from run to run: sort for byte-identical rebuilds
        self.bm.faces.ensure_lookup_table()
        self.bm.faces.index_update()
        self.bm.verts.index_update()
        ranked = sorted(self.bm.faces, key=lambda f: (f[self.part], tuple(round(c, 5) for c in f.calc_center_median()),
                                                       tuple(sorted(v.index for v in f.verts))))
        rank = {f.index: i for i, f in enumerate(ranked)}
        self.bm.faces.sort(key=lambda f: rank[f.index])
        self.bm.edges.ensure_lookup_table()
        self.bm.edges.index_update()
        erank = {e.index: i for i, e in enumerate(sorted(self.bm.edges, key=lambda e: tuple(sorted(v.index for v in e.verts))))}
        self.bm.edges.sort(key=lambda e: erank[e.index])
        self.bm.faces.index_update()
        me = bpy.data.meshes.new(name)
        self.bm.to_mesh(me)
        self.bm.free()
        for p in me.polygons:
            p.use_smooth = True
        obj = bpy.data.objects.new(name, me)
        bpy.context.scene.collection.objects.link(obj)
        obj["parts"] = self.parts
        cls = me.attributes.new("cls", "INT", "FACE")
        for p in me.polygons:
            cls.data[p.index].value = 0
        return obj


def _fit_dome(s: Shape, before: set, center: Vector, hair_points: list, spec: dict) -> None:
    """Pushes every dome vertex out to clear the hair of every style of the kit in its direction (largest hair
    radius inside a cone of `fit_cone_deg` around it, + `crown_margin_m`), so the cap never cuts into hair."""
    cos_cone = math.cos(math.radians(spec["fit_cone_deg"]))
    dirs = [((p - center).normalized(), (p - center).length) for p in hair_points if (p - center).length > 1e-6]
    for v in s.bm.verts:
        if v in before or not v.is_valid:
            continue
        d = v.co - center
        r0 = d.length
        if r0 < 1e-6:
            continue
        u = d / r0
        need = max((r for w, r in dirs if w.dot(u) > cos_cone), default=0.0) + spec["crown_margin_m"]
        if need > r0:
            v.co = center + u * need


def build(acc: str, build, spec: dict):
    lo, hi = build.head_box
    head_c = (lo + hi) * 0.5
    hx = (hi.x - lo.x) * 0.5
    hy = (hi.y - lo.y) * 0.5
    pos = build.rig_positions()
    if acc == "acc_cap_star":
        # a baseball cap whose dome encloses the crown of every hair style of the kit (build.hair_tops, measured
        # on the built hair LOD0) so no hair pokes through; the brim is a rounded slab at the forehead
        s = Shape(["cap", "brim", "star"])
        c, h = build.head_frame()
        crown = max(build.hair_tops.values()) if build.hair_tops else (hi.z - c.z)
        rz = crown + spec["crown_margin_m"]
        rx = h.x + spec["side_room_m"]
        ry = h.y + spec["side_room_m"]
        cut = spec["cut_hu"]  # dome kept above this fraction of its height
        dome_c = Vector((c.x, c.y - spec["back_shift_m"], c.z))
        before = set(s.bm.verts)
        s.sphere("cap", dome_c, Vector((rx, ry, rz)), keep_above=cut, segs=(20, 12))
        _fit_dome(s, before, dome_c, build.hair_points, spec)
        rim = [v for v in s.bm.verts if v not in before and v.is_valid]
        rim_z = min(v.co.z for v in rim)
        front_y = max(v.co.y for v in rim if v.co.z < rim_z + 0.01)
        front = Vector((c.x, front_y - 0.02, rim_z + 0.012))
        before = set(s.bm.verts)
        s.cylinder("brim", front + Vector((0, spec["brim_len_m"] * 0.45, 0)), 1.0, 1.0, "Z", 20,
                   Vector((h.x * spec["brim_width"], spec["brim_len_m"], 0.016)), crease=0.6)
        tilt = Matrix.Rotation(math.radians(-spec["brim_tilt_deg"]), 3, "X")
        for v in s.bm.verts:
            if v not in before:
                v.co = front + tilt @ (v.co - front)
        top = max(v.co.z for v in rim)
        sp_z = dome_c.z + (top - dome_c.z) * 0.62
        sp_y = max(v.co.y for v in rim if abs(v.co.z - sp_z) < 0.03 and abs(v.co.x - c.x) < 0.05)
        s.star("star", Vector((c.x, sp_y - 0.004, sp_z)), hx * 0.2, hx * 0.085, 0.02)
        return s.to_object("cap")
    if acc == "acc_backpack_owl":
        s = Shape(["bag", "flap", "eye", "pupil", "beak"])
        chest = pos["chest"]
        back = chest.y - 0.17
        c = Vector((0.0, back - 0.06, chest.z + 0.06))
        s.box("bag", c, Vector((0.3, 0.13, 0.3)), crease=0.5)
        s.box("flap", Vector((0.0, back - 0.13, chest.z + 0.17)), Vector((0.31, 0.03, 0.11)), crease=0.6)
        for sx in (-1, 1):
            s.cylinder("eye", Vector((sx * 0.065, back - 0.13, chest.z + 0.06)), 0.052, 0.024, "Y", 20, crease=0.9)
            s.cylinder("pupil", Vector((sx * 0.065, back - 0.145, chest.z + 0.06)), 0.024, 0.012, "Y", 16, crease=0.9)
        s.prism("beak", Vector((0.0, back - 0.128, chest.z + 0.01)), [(-0.026, 0.0), (0.0, -0.04), (0.026, 0.0)], 0.03)
        return s.to_object("backpack")
    if acc == "acc_flag_small":
        # a plain triangular pennant (as the F068 recipe): no national or political symbol (CHILD_SAFETY)
        s = Shape(["stick", "cloth", "knob"])
        hand = build.hand_r if build.hand_r is not None else pos["arm_r"] + Vector((0.05, 0, -0.25))
        base = Vector((hand.x, hand.y + 0.02, hand.z - 0.04))
        s.cylinder("stick", base + Vector((0, 0, 0.24)), 0.014, 0.5, "Z", 10, crease=0.3)
        s.sphere("knob", base + Vector((0, 0, 0.5)), Vector((0.025, 0.025, 0.025)), segs=(10, 6))
        s.prism("cloth", base + Vector((0.0, 0.007, 0.3)), [(0.0, 0.14), (0.24, 0.07), (0.0, 0.0)], 0.014)
        return s.to_object("flag")
    raise ValueError(f"unknown accessory {acc}")
