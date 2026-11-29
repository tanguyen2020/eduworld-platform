# SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0102, ADR-0107).
"""F140 — Sân Chơi Bạn Bè (Friendship Playground) model kit (WORLD_DESIGN §4.1, WORLD_RENDERING §8.5).

    blender --background --factory-startup --disable-autoexec --python-exit-code 1 \
        --python src/game/tools/blender/build_playground.py -- --src=<dir with one extracted pack per pack id> \
        [--report=<json>] [--only=<model,…>] [--check]

`--src` holds the extracted CC0 packs named by their manifest id (`<src>/kenney-nature-kit/…`); they are untrusted data:
only the `.glb` model files listed in playground_recipe.json are opened (`eduworld_blender.safe_import`), never a
`.blend` or a script of a pack. Writes into `src/game/assets/models/{prop,env,veg}/textured/`:

- `env_playground_a_albedo.png` — the zone atlas (flat and gradient cells drawn from the design tokens, R32);
- one `.glb` per element (§8.1: 1 unit = 1 m, Y-up, front −Z, pivot bottom centre or — modules — segment start,
  `_LOD0/_LOD1` when the recipe asks, collision `-colonly` boxes/cylinders, seat points `seat_<i>` as empty nodes,
  one material `env_playground_a` mapped to the atlas by name in Godot, no embedded image);
- the build report (sha256, stats, sources) merged into model_manifest.json by `manifest.mjs merge`.

Pack models are recoloured: every face's source colour (material name, or the pack colormap sampled at the face) is
mapped to an atlas cell by the recipe; smoothing = weld + Catmull-Clark subdivision (+ decimate to the budget) for the
soft, rounded "Stylized 3D Cartoon" look of ADR-0103. Equipment, fence/path modules, ground and pads are first-party
(pg_equipment.py). `--check` rebuilds into a temporary folder and fails when a committed file differs (byte-identical
rebuilds).
"""
from __future__ import annotations

import json
import math
import os
import sys

import bmesh
import bpy
from mathutils import Matrix, Vector

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
sys.path.insert(0, os.path.join(HERE, "lib"))

import eduworld_blender as eb  # noqa: E402
import pg_equipment as pe  # noqa: E402
import pg_shapes as ps  # noqa: E402

ASSETS = os.path.join(eb.repo_root(), "src", "game", "assets", "models")
GENERATOR = {"script": "src/game/tools/blender/build_playground.py",
             "recipe": "src/game/tools/blender/playground_recipe.json"}


# ---------------------------------------------------------------------- atlas

class Atlas:
    """Zone atlas: a grid of cells; a cell is one token colour (flat) or a vertical gradient between two colours.
    `uv(cell, t)` → Blender UV (origin bottom-left) at the cell's centre column, height t (inset from the borders so
    mipmaps do not bleed between cells)."""

    def __init__(self, spec: dict, tokens: eb.Tokens) -> None:
        self.size = int(spec["size"])
        self.cell = int(spec["cell"])
        self.cols = self.size // self.cell
        self.tokens = tokens
        self.index: dict[str, int] = {}
        self.colors: dict[str, tuple] = {}
        for i, (name, value) in enumerate(spec["cells"].items()):
            if i >= self.cols * self.cols:
                raise ValueError("atlas full")
            self.index[name] = i
            if isinstance(value, list):
                self.colors[name] = (self.color(value[0]), self.color(value[1]))
            else:
                c = self.color(value)
                self.colors[name] = (c, c)

    def color(self, spec) -> tuple[int, int, int]:
        """Token name (`art.palette.<name>` or a dotted token path) or {"mix": [a, b, t]} of two tokens."""
        if isinstance(spec, dict):
            a, b, t = spec["mix"]
            ca, cb = self.color(a), self.color(b)
            return tuple(int(round(ca[i] * (1 - t) + cb[i] * t)) for i in range(3))
        return self.tokens.art(spec)

    def uv(self, cell: str, t: float) -> tuple[float, float]:
        if cell not in self.index:
            raise KeyError(f"atlas has no cell '{cell}'")
        i = self.index[cell]
        col, row = i % self.cols, i // self.cols
        c = self.cell / self.size
        t = min(max(t, 0.0), 1.0)
        return (col + 0.5) * c, 1.0 - (row + 1) * c + c * (0.12 + 0.76 * t)

    def pixels(self) -> bytes:
        buf = bytearray(self.size * self.size * 4)
        for name, i in self.index.items():
            (r0, g0, b0), (r1, g1, b1) = self.colors[name]
            col, row = i % self.cols, i // self.cols
            for py in range(self.cell):
                # image rows top → bottom; t = 1 at the top of the cell
                t = min(max(((self.cell - 1 - py) / (self.cell - 1) - 0.12) / 0.76, 0.0), 1.0)
                t = t * t * (3 - 2 * t)
                px = (int(round(r0 + (r1 - r0) * t)), int(round(g0 + (g1 - g0) * t)), int(round(b0 + (b1 - b0) * t)), 255)
                base = ((row * self.cell + py) * self.size + col * self.cell) * 4
                for x in range(self.cell):
                    buf[base + x * 4:base + x * 4 + 4] = bytes(px)
        return bytes(buf)


def value_noise(seed: int, scale: float):
    """Smooth deterministic 2D value noise in 0…1 (two octaves)."""
    def h(ix: int, iy: int) -> float:
        n = (ix * 374761393 + iy * 668265263 + seed * 1442695041) & 0xFFFFFFFF
        n = ((n ^ (n >> 13)) * 1274126177) & 0xFFFFFFFF
        return ((n ^ (n >> 16)) & 0xFFFF) / 65535.0

    def octave(x: float, y: float) -> float:
        ix, iy = math.floor(x), math.floor(y)
        fx, fy = x - ix, y - iy
        sx, sy = fx * fx * (3 - 2 * fx), fy * fy * (3 - 2 * fy)
        a = h(ix, iy) + (h(ix + 1, iy) - h(ix, iy)) * sx
        b = h(ix, iy + 1) + (h(ix + 1, iy + 1) - h(ix, iy + 1)) * sx
        return a + (b - a) * sy

    return lambda x, y: min(max(0.65 * octave(x / scale, y / scale) + 0.35 * octave(x / scale * 2.3 + 7.1, y / scale * 2.3 - 3.7), 0.0), 1.0)


# ---------------------------------------------------------------------- build

class Build:
    def __init__(self, src: str, report: str, out_root: str = ASSETS) -> None:
        with open(os.path.join(HERE, "playground_recipe.json"), encoding="utf-8") as f:
            self.r = json.load(f)
        self.src = src
        self.out_root = out_root
        self.report_path = report
        self.tokens = eb.Tokens()
        self.atlas = Atlas(self.r["atlas"], self.tokens)
        self.report: dict = {"files": {}, "sources": {}}
        self.module = float(self.r["module_length_m"])

    # ------------------------------------------------------------------ output

    def out_path(self, name: str, ext: str = ".glb") -> str:
        cat = name.split("_")[0]
        return os.path.join(self.out_root, cat, "textured", name + ext)

    def record(self, path: str, spec: dict, sources: list[str], stats: dict) -> None:
        rel = f"assets/models/{os.path.relpath(path, self.out_root).replace(os.sep, '/')}"
        entry = {"kind": spec["kind"], "budget_class": spec["budget_class"], "zone": self.r["zone"],
                 "sources": sources, "sha256": eb.sha256_file(path), "stats": stats}
        if "module" in spec:
            entry["module_length_m"] = spec["module"] * self.module
        if spec["kind"] != "texture":
            entry["collision"] = bool(stats.get("collision_shapes"))
        self.report["files"][rel] = entry
        print(f"BUILT {os.path.basename(path)} {spec['budget_class']} {stats}")

    def build_atlas(self) -> None:
        path = self.out_path(self.r["atlas"]["file"][:-4], ".png")
        eb.write_png_rgba(path, self.atlas.size, self.atlas.size, self.atlas.pixels())
        self.record(path, {"kind": "texture", "budget_class": "zone_texture"}, [],
                    {"size": [self.atlas.size, self.atlas.size], "cells": len(self.atlas.index)})

    # ------------------------------------------------------------------ first-party models

    def build_first_party(self, name: str, spec: dict) -> None:
        fn = getattr(pe, spec["build"])
        args = [self.module * spec["module"]] if "module" in spec else []
        kwargs = dict(spec.get("args", {}))
        if spec["build"] == "ground":
            kwargs["noise"] = value_noise(int(spec.get("seed", 140)), float(spec.get("noise_scale", 3.0)))
        eb.reset_scene()
        lods = int(spec.get("lods", 1))
        objs, info = [], None
        for q in range(lods):
            k = ps.Kit(self.atlas, q)
            res = fn(k, *args, **kwargs)
            info = info or res
            ob = self.join(k.parts, f"{name}_LOD{q}" if lods > 1 else name)
            limit = spec.get("max_tris", [None, None])[q]
            if limit and eb.triangle_count(ob) > limit:
                _decimate(ob, limit)
            objs.append(ob)
        self.finalize(name, spec, objs, info, [])

    # ------------------------------------------------------------------ pack models

    def build_from_pack(self, name: str, spec: dict) -> None:
        src = spec["from"]
        pack = self.r["packs"][src["pack"]]
        rel_file = f"{pack['models_dir']}/{src['file']}"
        path = os.path.join(self.src, src["pack"], *rel_file.split("/"))
        key = f"{src['pack']}:{src['file']}"
        self.report["sources"][key] = {"pack": src["pack"], "file": rel_file, "source_sha256": eb.sha256_file(path)}
        eb.reset_scene()
        base = self.import_recoloured(path, spec)
        objs = []
        lod_specs = spec["lod"]
        for i, ls in enumerate(lod_specs):
            ob = base.copy()
            ob.data = base.data.copy()
            bpy.context.scene.collection.objects.link(ob)
            ob.name = f"{name}_LOD{i}" if len(lod_specs) > 1 else name
            ob.data.name = ob.name
            self.shape_pack_lod(ob, ls)
            objs.append(ob)
        bpy.data.objects.remove(base)
        info = {"collision": _collision_spec(spec.get("collision", [])), "seats": [tuple(x) for x in spec.get("seats", [])]}
        self.finalize(name, spec, objs, info, [key])

    def import_recoloured(self, path: str, spec: dict):
        """Imports one pack model as a single welded mesh whose material slots are the source colour keys."""
        objs = eb.safe_import(path)
        bpy.context.view_layer.update()
        meshes = [o for o in objs if o.type == "MESH"]
        keyed = []
        for o in meshes:
            me = o.data
            me.transform(o.matrix_world)
            slot_keys = [_material_key(s.material) for s in o.material_slots]
            face_keys = []
            uvl = me.uv_layers.active
            for poly in me.polygons:
                k = slot_keys[poly.material_index] if slot_keys else "*"
                if isinstance(k, tuple):  # colormap texture: sample at the face's UV centroid
                    img = k[1]
                    u = sum(uvl.data[li].uv.x for li in poly.loop_indices) / poly.loop_total
                    v = sum(uvl.data[li].uv.y for li in poly.loop_indices) / poly.loop_total
                    k = _sample(img, u, v)
                face_keys.append(k)
            keyed.append((o, face_keys))
        recolor = spec["recolor"]
        keys = sorted({k for _, fk in keyed for k in fk})
        target = {k: _lookup(recolor, k) for k in keys}
        unknown = [k for k, c in target.items() if c is None]
        if unknown:
            raise KeyError(f"{os.path.basename(path)}: no recolor entry for source colours {unknown}")
        cells = sorted({c for c in target.values() if c != "drop"})
        bm = bmesh.new()
        layer = bm.faces.layers.int.new("cell")
        for o, fk in keyed:
            tmp = bmesh.new()
            tmp.from_mesh(o.data)
            tl = tmp.faces.layers.int.new("cell")
            for f, k in zip(tmp.faces, fk):
                f[tl] = -1 if target[k] == "drop" else cells.index(target[k])
            me = bpy.data.meshes.new("tmp")
            tmp.to_mesh(me)
            tmp.free()
            bm.from_mesh(me)
            bpy.data.meshes.remove(me)
        layer = bm.faces.layers.int.get("cell")
        bmesh.ops.delete(bm, geom=[f for f in bm.faces if f[layer] < 0], context="FACES")
        bmesh.ops.remove_doubles(bm, verts=bm.verts, dist=float(spec.get("weld", 0.0005)))
        me = bpy.data.meshes.new("src")
        bm.to_mesh(me)
        bm.free()
        for o in objs:
            if o.name in bpy.data.objects:
                bpy.data.objects.remove(o)
        ob = bpy.data.objects.new("src", me)
        bpy.context.scene.collection.objects.link(ob)
        # material slot per cell (subdivision and decimation keep material indices)
        for c in cells:
            ob.data.materials.append(bpy.data.materials.get(f"cell:{c}") or bpy.data.materials.new(f"cell:{c}"))
        attr = me.attributes["cell"]
        for poly, a in zip(me.polygons, attr.data):
            poly.material_index = a.value
        me.attributes.remove(attr)
        # orientation (front +Y), scale to the recipe height, bottom centre at the origin
        m = Matrix.Rotation(math.radians(spec.get("yaw", 0.0)), 4, "Z")
        me.transform(m)
        zs = [v.co.z for v in me.vertices]
        s = float(spec["height"]) / (max(zs) - min(zs))
        me.transform(Matrix.Scale(s, 4))
        if "squash" in spec:
            me.transform(Matrix.Diagonal((spec["squash"][0], spec["squash"][1], spec["squash"][2], 1.0)))
        _recentre(me)
        return ob

    def shape_pack_lod(self, ob, ls: dict) -> None:
        if ls.get("subdiv"):
            mod = ob.modifiers.new("sub", "SUBSURF")
            mod.levels = mod.render_levels = int(ls["subdiv"])
            mod.quality = 3
            _apply(ob, mod)
        me = ob.data
        tris = sum(len(p.vertices) - 2 for p in me.polygons)
        if ls.get("max_tris") and tris > ls["max_tris"]:
            mod = ob.modifiers.new("dec", "DECIMATE")
            mod.decimate_type = "COLLAPSE"
            mod.ratio = ls["max_tris"] / tris * 0.98
            mod.use_collapse_triangulate = True
            _apply(ob, mod)
        eb.canonical_mesh(ob.data, strict=True)
        # UVs: gradient per cell over the cell's own height
        me = ob.data
        uv = me.uv_layers[0] if me.uv_layers else me.uv_layers.new(name="UVMap")
        while len(me.uv_layers) > 1:
            me.uv_layers.remove(me.uv_layers[1])
        ranges = {}
        for poly in me.polygons:
            for vi in poly.vertices:
                z = me.vertices[vi].co.z
                lo, hi = ranges.get(poly.material_index, (z, z))
                ranges[poly.material_index] = (min(lo, z), max(hi, z))
        names = [m.name.split(":", 1)[1] for m in me.materials]
        for poly in me.polygons:
            lo, hi = ranges[poly.material_index]
            for li in poly.loop_indices:
                z = me.vertices[me.loops[li].vertex_index].co.z
                uv.data[li].uv = self.atlas.uv(names[poly.material_index], (z - lo) / ((hi - lo) or 1.0))
        ps.smooth_by_angle(me, float(ls.get("smooth", 60.0)))

    # ------------------------------------------------------------------ common tail

    def join(self, parts: list, name: str):
        eb.select_only(parts)
        bpy.ops.object.join()
        ob = bpy.context.view_layer.objects.active
        ob.name = name
        ob.data.name = name
        return ob

    def finalize(self, name: str, spec: dict, objs: list, info: dict, sources: list[str]) -> None:
        mat = bpy.data.materials.get(self.r["material"]) or bpy.data.materials.new(self.r["material"])
        for ob in objs:
            me = ob.data
            for poly in me.polygons:
                poly.material_index = 0
            me.materials.clear()
            me.materials.append(mat)
            eb.canonical_mesh(me, strict=True)
        # pivot: bottom centre (render LOD0 footprint) unless a module (segment start, checked by the lint)
        lod0 = objs[0].data
        xs = [v.co.x for v in lod0.vertices]
        ys = [v.co.y for v in lod0.vertices]
        zs = [v.co.z for v in lod0.vertices]
        if "module" in spec:
            off = Vector((0.0, 0.0, -min(zs)))
        else:
            off = Vector((-(min(xs) + max(xs)) / 2, -(min(ys) + max(ys)) / 2, -min(zs)))
        for ob in objs:
            ob.data.transform(Matrix.Translation(off))
        extra = []
        shapes = info["collision"] if spec.get("collision", True) is not False else []
        if shapes:
            extra.append(_collision_object(f"{name}-colonly", shapes, off))
        for i, (x, y, z, yaw) in enumerate(info.get("seats", [])):
            e = bpy.data.objects.new(f"seat_{i}", None)
            e.location = Vector((x, y, z)) + off
            e.rotation_euler = (0.0, 0.0, math.radians(yaw))
            bpy.context.scene.collection.objects.link(e)
            extra.append(e)
        path = self.out_path(name)
        eb.export_glb(path, objs + extra)
        dims = [round(max(xs) - min(xs), 3), round(max(zs) - min(zs), 3), round(max(ys) - min(ys), 3)]
        stats = {"tris": [eb.triangle_count(o) for o in objs], "size_xyz_m": dims,
                 "collision_shapes": len(shapes), "seats": len(info.get("seats", [])), "bytes": os.path.getsize(path)}
        self.record(path, spec, sources, stats)

    # ------------------------------------------------------------------ run

    def run(self, only: set[str] | None) -> int:
        self.build_atlas()
        for name, spec in self.r["models"].items():
            if only and name not in only:
                continue
            if "from" in spec:
                self.build_from_pack(name, spec)
            else:
                self.build_first_party(name, spec)
        self.report["generator"] = {**GENERATOR, "blender": bpy.app.version_string}
        os.makedirs(os.path.dirname(self.report_path), exist_ok=True)
        with open(self.report_path, "w", encoding="utf-8", newline="\n") as f:
            json.dump(self.report, f, indent=2, sort_keys=True)
            f.write("\n")
        return 0


# ---------------------------------------------------------------------- helpers

def _material_key(mat):
    """Source colour key of a pack material: its name, or ('tex', image) when the colour comes from a colormap."""
    if mat is None:
        return "*"
    if mat.use_nodes:
        for n in mat.node_tree.nodes:
            if n.type == "TEX_IMAGE" and n.image is not None:
                return ("tex", n.image)
    return mat.name.split(".")[0]


def _lookup(recolor: dict, key: str):
    """Atlas cell of a source colour key: exact key, then its colour class `hue:<class>` (colormap colours), then
    `*`; "drop" deletes those faces (e.g. a pack's ground plate)."""
    if key in recolor:
        return recolor[key]
    if key.startswith("#"):
        cls = f"hue:{colour_class(key)}"
        if cls in recolor:
            return recolor[cls]
    return recolor.get("*")


def colour_class(hex_colour: str) -> str:
    """light / grey / red / orange / yellow / green / blue / violet of an sRGB colour (HSV bins)."""
    r, g, b = (int(hex_colour[i:i + 2], 16) / 255 for i in (1, 3, 5))
    mx, mn = max(r, g, b), min(r, g, b)
    sat = 0.0 if mx == 0 else (mx - mn) / mx
    if sat < 0.25:
        return "light" if mx > 0.85 and sat < 0.12 else "grey"
    if mx == r:
        h = (60 * (g - b) / (mx - mn)) % 360
    elif mx == g:
        h = 60 * (b - r) / (mx - mn) + 120
    else:
        h = 60 * (r - g) / (mx - mn) + 240
    for limit, name in ((15, "red"), (40, "orange"), (65, "yellow"), (170, "green"), (260, "blue"), (345, "violet")):
        if h < limit:
            return name
    return "red"


_PIX: dict = {}


def _sample(img, u: float, v: float) -> str:
    if img.name not in _PIX:
        _PIX[img.name] = (img.size[0], img.size[1], list(img.pixels[:]))
    w, h, px = _PIX[img.name]
    x = min(max(int(u % 1.0 * w), 0), w - 1)
    y = min(max(int(v % 1.0 * h), 0), h - 1)
    i = (y * w + x) * 4
    return "#%02x%02x%02x" % tuple(int(round(min(max(px[i + c], 0.0), 1.0) * 255)) for c in range(3))


def _collision_spec(items: list) -> list:
    out = []
    for c in items:
        if "cyl" in c:
            r, h = c["cyl"][:2]
            at = c.get("at", [0, 0, 0])
            out.append(("cyl", r, h, tuple(at)))
        else:
            out.append(("box", tuple(c["box"]), tuple(c.get("at", [0, 0, 0]))))
    return out


def _collision_object(name: str, shapes: list, off: Vector):
    """One mesh of simple closed boxes / 8-sided cylinders (Godot `-colonly` → static collision shape)."""
    bm = bmesh.new()
    for s in shapes:
        if s[0] == "box":
            (sx, sy, sz), (cx, cy, z0) = s[1], s[2]
            g = bmesh.ops.create_cube(bm, size=1.0)
            bmesh.ops.scale(bm, vec=Vector((sx, sy, sz)), verts=g["verts"])
            bmesh.ops.translate(bm, vec=Vector((cx, cy, z0 + sz / 2)), verts=g["verts"])
        else:
            r, h, (cx, cy, z0) = s[1], s[2], s[3]
            g = bmesh.ops.create_cone(bm, cap_ends=True, cap_tris=False, segments=8, radius1=r, radius2=r, depth=h)
            bmesh.ops.translate(bm, vec=Vector((cx, cy, z0 + h / 2)), verts=g["verts"])
    bmesh.ops.translate(bm, vec=off, verts=bm.verts)
    me = bpy.data.meshes.new(name)
    bm.to_mesh(me)
    bm.free()
    eb.canonical_mesh(me, strict=True)
    ob = bpy.data.objects.new(name, me)
    bpy.context.scene.collection.objects.link(ob)
    return ob


def _recentre(me) -> None:
    xs = [v.co.x for v in me.vertices]
    ys = [v.co.y for v in me.vertices]
    zs = [v.co.z for v in me.vertices]
    me.transform(Matrix.Translation(Vector((-(min(xs) + max(xs)) / 2, -(min(ys) + max(ys)) / 2, -min(zs)))))


def _decimate(ob, limit: int) -> None:
    """Collapse decimation to `limit` triangles (distant LOD of a first-party model); deterministic order after."""
    eb.canonical_mesh(ob.data, strict=True)  # same input order every run
    tris = eb.triangle_count(ob)
    mod = ob.modifiers.new("dec", "DECIMATE")
    mod.decimate_type = "COLLAPSE"
    mod.ratio = limit / tris * 0.98
    mod.use_collapse_triangulate = True
    _apply(ob, mod)
    eb.canonical_mesh(ob.data, strict=True)


def _apply(obj, mod) -> None:
    eb.select_only([obj])
    bpy.ops.object.modifier_apply(modifier=mod.name)


def main() -> int:
    flags = eb.parse_flags(eb.script_args())
    if "src" not in flags:
        print("usage: … build_playground.py -- --src=<dir with extracted packs by id> [--report=json] [--only=a,b] [--check]")
        return 2
    report = flags.get("report", os.path.join(HERE, ".build", "playground_report.json"))
    only = set(flags["only"].split(",")) if "only" in flags else None
    if "check" not in flags:
        return Build(flags["src"], report).run(only)
    tmp = os.path.join(HERE, ".build", "check")  # overwritten on every check, never deleted by the script
    Build(flags["src"], os.path.join(tmp, "report.json"), out_root=os.path.join(tmp, "models")).run(only)
    bad = 0
    for root, _, files in os.walk(os.path.join(tmp, "models")):
        for fn in sorted(files):
            new = os.path.join(root, fn)
            old = os.path.join(ASSETS, os.path.relpath(new, os.path.join(tmp, "models")))
            if not os.path.exists(old) or eb.sha256_file(old) != eb.sha256_file(new):
                print(f"CHECK DIFFERS {eb.rel(old)}")
                bad += 1
    print(f"check: {bad} file(s) differ")
    return 1 if bad else 0


if __name__ == "__main__":
    code = main()
    sys.stdout.flush()
    if code:
        sys.exit(code)
