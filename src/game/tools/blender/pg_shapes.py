# SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0102, ADR-0107).
"""Rounded shape kit of the F140 playground (WORLD_RENDERING §8.5, ADR-0103 "Stylized 3D Cartoon").

Every helper builds one *part*: a Blender mesh object whose UVs already point into one cell of the zone atlas
(`Atlas.uv(cell, t)` — `t` 0…1 runs bottom → top of the part for gradient cells). Parts are joined into a model by
`build_playground.py`. Coordinates are Blender's (Z up, model front = +Y = −Z in glTF), metres. Shapes are bevelled,
smooth-shaded tubes, capsules, lathes and rounded slabs — no raw primitive blocks. Quality `q`: 0 = LOD0 (round),
1 = LOD1 (fewer segments). Deterministic: no random numbers, no scene state leaks between models.
"""
from __future__ import annotations

import math

import bmesh
import bpy
from mathutils import Matrix, Vector


class Kit:
    """Collects the parts of one model."""

    def __init__(self, atlas, q: int = 0) -> None:
        self.atlas = atlas
        self.q = q
        self.parts: list = []

    # ------------------------------------------------------------------ segment counts by quality

    def sides(self, n: int) -> int:
        return max(6, n if self.q == 0 else n // 2 + (n // 2) % 2)

    def segs(self, n: int) -> int:
        return max(1, n if self.q == 0 else n // 2)

    # ------------------------------------------------------------------ part plumbing

    def _obj(self, name: str, bm: bmesh.types.BMesh):
        me = bpy.data.meshes.new(name)
        bm.to_mesh(me)
        bm.free()
        ob = bpy.data.objects.new(name, me)
        bpy.context.scene.collection.objects.link(ob)
        return ob

    def finish(self, ob, cell: str, grad_axis: str = "z", smooth_angle: float = 50.0, flat: bool = False):
        """Assigns atlas UVs (gradient along `grad_axis` over the part's own extent), smooth shading, registers."""
        me = ob.data
        me.transform(ob.matrix_world)
        ob.matrix_world = Matrix.Identity(4)
        axis = "xyz".index(grad_axis)
        vals = [v.co[axis] for v in me.vertices]
        lo, hi = (min(vals), max(vals)) if vals else (0.0, 1.0)
        span = (hi - lo) or 1.0
        uv = me.uv_layers.new(name="UVMap") if not me.uv_layers else me.uv_layers[0]
        for poly in me.polygons:
            for li in poly.loop_indices:
                t = (me.vertices[me.loops[li].vertex_index].co[axis] - lo) / span
                uv.data[li].uv = self.atlas.uv(cell, t)
        smooth_by_angle(me, 0.0 if flat else smooth_angle)
        self.parts.append(ob)
        return ob

    # ------------------------------------------------------------------ primitives

    def rbox(self, cell: str, size, at, radius: float = 0.04, segments: int = 2, grad: str = "z", rot_z: float = 0.0,
             vertical_radius: float | None = None):
        """Rounded box: `size` (x, y, z), `at` = centre of the bottom face. `vertical_radius` rounds the four
        vertical edges more (slabs, pads) before the small all-round bevel."""
        bm = bmesh.new()
        bmesh.ops.create_cube(bm, size=1.0)
        bmesh.ops.scale(bm, vec=Vector(size), verts=bm.verts)
        bmesh.ops.translate(bm, vec=Vector((0, 0, size[2] / 2)), verts=bm.verts)
        if vertical_radius:
            vert_edges = [e for e in bm.edges if abs(e.verts[0].co.z - e.verts[1].co.z) > 1e-6]
            r = min(vertical_radius, min(size[0], size[1]) / 2 - 1e-3)
            bmesh.ops.bevel(bm, geom=vert_edges, offset=r, segments=self.segs(6), profile=0.5, affect="EDGES",
                            clamp_overlap=True)
        r = min(radius, min(size) / 2 - 1e-3)
        if r > 0:
            bmesh.ops.bevel(bm, geom=[e for e in bm.edges if _sharp(e)], offset=r, segments=self.segs(segments),
                            profile=0.5, affect="EDGES", clamp_overlap=True)
        ob = self._obj("rbox", bm)
        ob.matrix_world = Matrix.Translation(Vector(at)) @ Matrix.Rotation(rot_z, 4, "Z")
        return self.finish(ob, cell, grad)

    def cyl(self, cell: str, radius: float, height: float, at, sides: int = 12, bevel: float = 0.03,
            radius_top: float | None = None, grad: str = "z", rot=None, bevel_segments: int = 2):
        """Upright rounded cylinder (cone when `radius_top` differs), base centre at `at`."""
        bm = bmesh.new()
        bmesh.ops.create_cone(bm, cap_ends=True, cap_tris=False, segments=self.sides(sides), radius1=radius,
                              radius2=radius if radius_top is None else radius_top, depth=height)
        bmesh.ops.translate(bm, vec=Vector((0, 0, height / 2)), verts=bm.verts)
        r = min(bevel, height / 2 - 1e-3, radius * 0.5)
        if r > 0:
            caps = [e for e in bm.edges if _sharp(e, 0.6)]
            bmesh.ops.bevel(bm, geom=caps, offset=r, segments=self.segs(bevel_segments), profile=0.5, affect="EDGES",
                            clamp_overlap=True)
        ob = self._obj("cyl", bm)
        ob.matrix_world = Matrix.Translation(Vector(at)) @ (rot or Matrix.Identity(4))
        return self.finish(ob, cell, grad)

    def ball(self, cell: str, radius: float, at, scale=(1, 1, 1), grad: str = "z"):
        """Sphere/ellipsoid; resolution follows the size on screen: UV sphere for big balls, icosphere for small."""
        bm = bmesh.new()
        size = radius * max(scale)
        if size >= 0.16:
            seg = 16 if self.q == 0 else 10
            bmesh.ops.create_uvsphere(bm, u_segments=seg, v_segments=seg // 2, radius=radius)
        else:
            bmesh.ops.create_icosphere(bm, subdivisions=(2 if size >= 0.07 else 1) if self.q == 0 else 1, radius=radius)
        bmesh.ops.scale(bm, vec=Vector(scale), verts=bm.verts)
        ob = self._obj("ball", bm)
        ob.matrix_world = Matrix.Translation(Vector(at))
        return self.finish(ob, cell, grad, smooth_angle=180)

    def lathe(self, cell: str, profile: list, at, sides: int = 16, grad: str = "z"):
        """Surface of revolution of `profile` [(radius, z), …] (bottom → top) around Z."""
        bm = bmesh.new()
        prev = None
        verts = []
        for r, z in profile:
            v = bm.verts.new((max(r, 0.0), 0.0, z))
            if prev is not None:
                bm.edges.new((prev, v))
            prev = v
            verts.append(v)
        geom = list(bm.verts) + list(bm.edges)
        bmesh.ops.spin(bm, geom=geom, cent=(0, 0, 0), axis=(0, 0, 1), angle=math.tau, steps=self.sides(sides),
                       use_merge=True, use_duplicate=False)
        bmesh.ops.remove_doubles(bm, verts=bm.verts, dist=1e-5)
        bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
        ob = self._obj("lathe", bm)
        ob.matrix_world = Matrix.Translation(Vector(at))
        return self.finish(ob, cell, grad, smooth_angle=60)

    def tube(self, cell: str, points: list, radius: float, sides: int = 8, cyclic: bool = False, smooth: bool = True,
             caps: bool = True, grad: str = "z", resolution: int = 3, xform=None):
        """Round bar along `points` (Bezier with automatic handles when `smooth`, else a polyline)."""
        cu = bpy.data.curves.new("tube", "CURVE")
        cu.dimensions = "3D"
        cu.bevel_mode = "ROUND"
        cu.bevel_depth = radius
        cu.bevel_resolution = max(0, (self.sides(sides) - 4) // 2)
        cu.use_fill_caps = caps and not cyclic
        cu.resolution_u = self.segs(resolution)
        if smooth:
            sp = cu.splines.new("BEZIER")
            sp.bezier_points.add(len(points) - 1)
            for bp, p in zip(sp.bezier_points, points):
                bp.co = Vector(p)
                bp.handle_left_type = bp.handle_right_type = "AUTO"
        else:
            sp = cu.splines.new("POLY")
            sp.points.add(len(points) - 1)
            for pt, p in zip(sp.points, points):
                pt.co = (*p, 1.0)
        sp.use_cyclic_u = cyclic
        ob = _curve_mesh(cu)
        if xform is not None:
            ob.matrix_world = xform
        return self.finish(ob, cell, grad, smooth_angle=70)

    def ring(self, cell: str, radius: float, thickness: float, at, sides: int = 16, tube_sides: int = 8,
             rot=None, grad: str = "z"):
        """Torus lying flat (normal +Z) unless `rot`."""
        pts = [(radius * math.cos(a), radius * math.sin(a), 0.0)
               for a in (i * math.tau / self.sides(sides) for i in range(self.sides(sides)))]
        return self.tube(cell, pts, thickness, sides=tube_sides, cyclic=True, grad=grad, resolution=1,
                         xform=Matrix.Translation(Vector(at)) @ (rot or Matrix.Identity(4)))

    def shape(self, cell: str, outline: list, depth: float, at, bevel: float = 0.02, rot=None, grad: str = "z",
              smooth_curve: bool = True, resolution: int = 3, bevel_res: int = 2):
        """Flat outline (2D points in X/Y, closed) extruded `depth` along Z with a round bevel — hearts, stars,
        pictograms, sign boards. `rot` turns it upright."""
        cu = bpy.data.curves.new("shape", "CURVE")
        cu.dimensions = "2D"
        cu.fill_mode = "BOTH"
        cu.extrude = max(depth / 2 - bevel, 0.0)
        cu.bevel_depth = bevel
        cu.bevel_resolution = self.segs(bevel_res) if bevel_res else 0
        cu.resolution_u = self.segs(resolution)
        if smooth_curve:
            sp = cu.splines.new("BEZIER")
            sp.bezier_points.add(len(outline) - 1)
            for bp, p in zip(sp.bezier_points, outline):
                bp.co = Vector((p[0], p[1], 0.0))
                bp.handle_left_type = bp.handle_right_type = "AUTO"
        else:
            sp = cu.splines.new("POLY")
            sp.points.add(len(outline) - 1)
            for pt, p in zip(sp.points, outline):
                pt.co = (p[0], p[1], 0.0, 1.0)
        sp.use_cyclic_u = True
        ob = _curve_mesh(cu)
        ob.matrix_world = Matrix.Translation(Vector(at)) @ (rot or Matrix.Identity(4))
        return self.finish(ob, cell, grad, smooth_angle=40)

    def slab(self, cell: str, outline: list, height: float, at=(0, 0, 0), bevel: float = 0.02, grad: str = "z",
             top_cell: str | None = None):
        """Flat outline (closed polygon in X/Y, counter-clockwise) extruded up `height` with a rounded top edge.
        Used for pads, path tiles, sand. `top_cell` paints the top face with another cell."""
        bm = bmesh.new()
        vs = [bm.verts.new((x, y, 0.0)) for x, y in outline]
        face = bm.faces.new(vs)
        ext = bmesh.ops.extrude_face_region(bm, geom=[face])
        top = [g for g in ext["geom"] if isinstance(g, bmesh.types.BMVert)]
        bmesh.ops.translate(bm, vec=Vector((0, 0, height)), verts=top)
        bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
        top_edges = [e for e in bm.edges if all(abs(v.co.z - height) < 1e-6 for v in e.verts) and _sharp(e)]
        if bevel > 0:
            bmesh.ops.bevel(bm, geom=top_edges, offset=min(bevel, height * 0.8), segments=self.segs(2), profile=0.5,
                            affect="EDGES", clamp_overlap=True)
        bottom = [f for f in bm.faces if f.normal.z < -0.99]
        bmesh.ops.delete(bm, geom=bottom, context="FACES_ONLY")
        ob = self._obj("slab", bm)
        ob.matrix_world = Matrix.Translation(Vector(at))
        self.finish(ob, cell, grad, smooth_angle=35)
        if top_cell:
            me = ob.data
            uv = me.uv_layers[0]
            for poly in me.polygons:
                if poly.normal.z > 0.98:
                    for li in poly.loop_indices:
                        uv.data[li].uv = self.atlas.uv(top_cell, 0.5)
        return ob


# ---------------------------------------------------------------------- helpers

def _sharp(edge, cos_limit: float = 0.9) -> bool:
    """Edge between two faces meeting at a hard angle (bevel candidates)."""
    if len(edge.link_faces) != 2:
        return False
    return edge.link_faces[0].normal.dot(edge.link_faces[1].normal) < cos_limit


def _curve_mesh(cu):
    ob = bpy.data.objects.new(cu.name, cu)
    bpy.context.scene.collection.objects.link(ob)
    deps = bpy.context.evaluated_depsgraph_get()
    me = bpy.data.meshes.new_from_object(ob.evaluated_get(deps))
    bpy.data.objects.remove(ob)
    bpy.data.curves.remove(cu)
    out = bpy.data.objects.new("curve_mesh", me)
    bpy.context.scene.collection.objects.link(out)
    bm = bmesh.new()
    bm.from_mesh(me)
    bmesh.ops.remove_doubles(bm, verts=bm.verts, dist=1e-5)
    bm.to_mesh(me)
    bm.free()
    return out


def smooth_by_angle(me, angle_deg: float) -> None:
    """Smooth shading with hard edges above `angle_deg` (0 = flat). Deterministic: written as sharp edges."""
    bm = bmesh.new()
    bm.from_mesh(me)
    bm.normal_update()
    cos_a = math.cos(math.radians(angle_deg)) if angle_deg > 0 else 2.0
    for f in bm.faces:
        f.smooth = angle_deg > 0
    for e in bm.edges:
        if len(e.link_faces) == 2:
            e.smooth = e.link_faces[0].normal.dot(e.link_faces[1].normal) >= cos_a
        else:
            e.smooth = True
    bm.to_mesh(me)
    bm.free()


def rot_x(deg: float) -> Matrix:
    return Matrix.Rotation(math.radians(deg), 4, "X")


def rot_y(deg: float) -> Matrix:
    return Matrix.Rotation(math.radians(deg), 4, "Y")


def rot_z(deg: float) -> Matrix:
    return Matrix.Rotation(math.radians(deg), 4, "Z")


def circle(n: int, r: float, cx: float = 0.0, cy: float = 0.0, start: float = 0.0) -> list:
    return [(cx + r * math.cos(start + i * math.tau / n), cy + r * math.sin(start + i * math.tau / n)) for i in range(n)]


def rounded_rect(w: float, d: float, r: float, n: int = 6) -> list:
    """Counter-clockwise outline of a w × d rectangle centred on the origin with corner radius r."""
    r = min(r, w / 2 - 1e-3, d / 2 - 1e-3)
    pts = []
    for cx, cy, a0 in ((w / 2 - r, d / 2 - r, 0), (-w / 2 + r, d / 2 - r, 90), (-w / 2 + r, -d / 2 + r, 180),
                       (w / 2 - r, -d / 2 + r, 270)):
        for i in range(n + 1):
            a = math.radians(a0 + 90 * i / n)
            pts.append((cx + r * math.cos(a), cy + r * math.sin(a)))
    return pts


def heart(size: float) -> list:
    """Heart outline (Bezier control points), point down, centred."""
    s = size / 2
    return [(0, -s), (s * 0.95, s * 0.05), (s * 0.55, s * 0.8), (0, s * 0.42), (-s * 0.55, s * 0.8),
            (-s * 0.95, s * 0.05)]


def star(size: float, points: int = 5, inner: float = 0.5) -> list:
    out = []
    for i in range(points * 2):
        r = size / 2 if i % 2 == 0 else size / 2 * inner
        a = math.pi / 2 + i * math.pi / points
        out.append((r * math.cos(a), r * math.sin(a)))
    return out


def flower(size: float, petals: int = 6) -> list:
    out = []
    for i in range(petals * 2):
        r = size / 2 if i % 2 == 0 else size / 2 * 0.62
        a = i * math.pi / petals
        out.append((r * math.cos(a), r * math.sin(a)))
    return out
