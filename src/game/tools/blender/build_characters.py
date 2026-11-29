# SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0102, ADR-0107).
"""F138 — textured character kit (CHARACTER_SYSTEM §4.2, WORLD_RENDERING §8.5).

    blender --background --factory-startup --disable-autoexec \
        --python src/game/tools/blender/build_characters.py -- --src=<extracted pack dir> [--out=<dir>] [--check]

Reads only `.glb` model files of the Kenney "Mini Characters" pack (CC0, untrusted data: no `.blend`, no script of the
pack is opened), and writes into `src/game/assets/models/chr/textured/`:

- `chr_kit_a_albedo.png` — 512² atlas drawn from the design tokens (alpha = tint mask), see chr_atlas.py;
- `chr_body_kid_a.glb` (head + ears, skin), `chr_hair_<style>_a.glb`, `chr_outfit_<name>_a.glb` (meshes `top`,
  `bottom`, `shoes`, hands/legs skin inside), `chr_acc_<name>_a.glb`, `chr_face_<expression>_a.glb`;
- `anim_kid_a.glb` — every clip on the `kid_base` rig (chr_anim.py);
- `build_report.json` next to this script's output (stats + sha256) for the manifest.

Every mesh is skinned to `kid_base` (8 bones, names and parents of KidSkeleton, rest rotation identity in glTF: bones
point up with roll 0), faces +Y in Blender = −Z in glTF, feet at 0, 1 unit = 1 m, LOD `_LOD0` (subdivided, round),
`_LOD1` (source shape), `_LOD2` (decimated); materials `chr_skin`/`chr_hair`/`chr_cloth`; no embedded image.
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

import chr_anim  # noqa: E402
import chr_atlas as ca  # noqa: E402
import eduworld_blender as eb  # noqa: E402

BONES = ["root", "hips", "chest", "head", "arm_l", "arm_r", "leg_l", "leg_r"]
PARENTS = [-1, 0, 1, 2, 2, 2, 1, 1]
SKIN_CLASSES = {"skin", "features"}
HAIR_CLASSES = {"hair", "hair2"}
CLASSES = ["skin", "features", "hair", "hair2", "hair_clip", "top", "top2", "bottom", "bottom2", "shoe", "sole",
           "lens", "frame", "drop"]
OUTFIT_MESHES = {"top": {"top", "top2"}, "bottom": {"bottom", "bottom2"}, "shoes": {"shoe", "sole"}}
BONE_ORDER: list[str] = []
EXPRESSIONS = ["neutral", "blink", "happy", "surprised", "trying"]
ASSET_DIR = "assets/models/chr/textured"  # res:// path of the kit (manifest keys)
DEFAULT_OUT = os.path.join(eb.repo_root(), "src", "game", "assets", "models", "chr", "textured")


class Build:
    def __init__(self, src: str, out: str, report: str) -> None:
        self.report_path = report
        with open(os.path.join(HERE, "chr_recipe.json"), encoding="utf-8") as f:
            self.r = json.load(f)
        self.src = src
        self.out = out
        self.tokens = eb.Tokens()
        self.s = float(self.r["scale"])
        BONE_ORDER[:] = list(self.r["bone_map"].keys())
        self.atlas = ca.Atlas()
        self.report: dict = {"files": {}, "sources": {}}
        self.hand_r: Vector | None = None
        self.head_box: tuple[Vector, Vector] | None = None

    # ------------------------------------------------------------------ geometry helpers

    def final(self, v: Vector) -> Vector:
        """Source (Kenney, faces −Y) → EduWorld (faces +Y in Blender = −Z glTF), scaled to metres."""
        return Vector((-v.x * self.s, -v.y * self.s, v.z * self.s))

    def rig_positions(self) -> dict[str, Vector]:
        return {name: self.final(Vector(p)) for name, p in self.r["rig_source"].items()}

    def color(self, name: str) -> tuple[int, int, int]:
        return self.tokens.art(name)

    # ------------------------------------------------------------------ atlas

    def build_atlas(self) -> None:
        a = self.atlas
        for key, spec in self.r["palette"].items():
            a.add_swatch(key, self.color(spec["color"]), bool(spec["tint"]))
        for hair_id, spec in self.r["hair"].items():
            for cls, tok in spec.get("colors", {}).items():
                a.add_swatch(f"{hair_id}.{cls}", self.color(tok), False)
        for oid, spec in self.r["outfits"].items():
            for cls, tok in spec["colors"].items():
                a.add_swatch(f"{oid}.{cls}", self.color(tok), False)
        for acc, spec in self.r["accessories"].items():
            for part, tok in spec["colors"].items():
                a.add_swatch(f"{acc}.{part}", self.color(tok), False)
        fc = {k: self.color(v) for k, v in self.r["face"]["colors"].items()}
        fc["skin"] = self.color(self.r["palette"]["skin"]["color"])
        fc["eye_iris_dark"] = _mix(fc["eye_iris"], fc["eye"], 0.45)
        fc["brow"] = _mix(fc["eye"], fc["eye_iris"], 0.35)
        fc["tongue"] = _mix(fc["mouth"], fc["cheek"], 0.55)
        for expr in EXPRESSIONS:
            ca.draw_face(a, expr, fc, self.r["face"]["geometry"])
        for i, (oid, spec) in enumerate(self.r["outfits"].items()):
            block = ca.PRINT_BLOCKS[i]
            a.prints[oid] = block
            col = {k: self.color(v) for k, v in spec["colors"].items()}
            ca.draw_print(a, block, spec["print"], col)
        path = os.path.join(self.out, "chr_kit_a_albedo.png")
        eb.write_png_rgba(path, ca.SIZE, ca.SIZE, a.to_bytes())
        self.record(path, "texture", [])

    # ------------------------------------------------------------------ source loading

    def load(self, name: str) -> dict:
        """Imports one pack character, bakes the rest pose (arms of the pack's idle frame 0) into world-space meshes
        with per-face source data; returns {'body': obj, 'head': obj, 'kenney_arm': obj, 'arm_delta': {...}}."""
        eb.reset_scene()
        path = os.path.join(self.src, self.r["source_dir"], name + ".glb")
        self.report["sources"][name] = {"file": f"{self.r['source_dir']}/{name}.glb", "source_sha256": eb.sha256_file(path)}
        objs = eb.safe_import(path)
        arm = next(o for o in objs if o.type == "ARMATURE")
        deltas = self.arm_deltas(arm)
        out = {"kenney_arm": arm, "arm_delta": deltas}
        for o in objs:
            if o.type != "MESH":
                continue
            if o.name.startswith("body"):
                out["body"] = o
            elif o.name.startswith("head"):
                out["head"] = o
            else:
                bpy.data.objects.remove(o)
        for key in ("body", "head"):
            self.bake_rest(out[key], arm, deltas)
        return out

    def arm_deltas(self, arm, action: str | None = None) -> dict[str, Matrix]:
        act = bpy.data.actions.get(action or self.r["rest_pose_action"])
        ad = arm.animation_data or arm.animation_data_create()
        ad.action = act
        if act is not None and hasattr(ad, "action_slot") and ad.action_slot is None and len(act.slots):
            ad.action_slot = act.slots[0]
        bpy.context.scene.frame_set(0)
        bpy.context.view_layer.update()
        deltas = {}
        for bname in ("arm-left", "arm-right"):
            pb = arm.pose.bones[bname]
            rest = arm.matrix_world @ arm.data.bones[bname].matrix_local
            delta = (arm.matrix_world @ pb.matrix) @ rest.inverted()
            # a little lower than the pack's idle arms: chibi arms hang near the body (recipe rest_arm_extra_deg)
            pivot = rest.translation
            sign = 1.0 if bname == "arm-left" else -1.0
            extra = (Matrix.Translation(pivot) @ Matrix.Rotation(math.radians(sign * self.r["rest_arm_extra_deg"]), 4, "Y")
                     @ Matrix.Translation(-pivot))
            deltas[bname] = extra @ delta
        ad.action = None
        for pb in arm.pose.bones:
            pb.matrix_basis = Matrix.Identity(4)
        bpy.context.view_layer.update()
        return deltas

    def bake_rest(self, obj, arm, deltas) -> None:
        obj.data = obj.data.copy()
        me = obj.data
        mw = obj.matrix_world.copy()
        obj.parent = None
        obj.matrix_world = Matrix.Identity(4)
        for m in list(obj.modifiers):
            obj.modifiers.remove(m)
        me.transform(mw)
        names = {g.index: g.name for g in obj.vertex_groups}
        # source face data: swatch, centre, dominant bone (before any edit)
        uv = me.uv_layers.active.data
        for name, kind in (("src_swatch", "INT"), ("src_cx", "FLOAT"), ("src_cy", "FLOAT"), ("src_cz", "FLOAT"),
                           ("src_bone", "INT")):
            me.attributes.new(name, kind, "FACE")
        # references fetched after every attribute exists (adding one reallocates the others)
        sw, cx, cy, cz, bone = (me.attributes[n] for n in ("src_swatch", "src_cx", "src_cy", "src_cz", "src_bone"))
        uv = me.uv_layers.active.data
        order = list(self.r["bone_map"].keys())
        for p in me.polygons:
            u = sum(uv[i].uv[0] for i in p.loop_indices) / p.loop_total
            v = sum(uv[i].uv[1] for i in p.loop_indices) / p.loop_total
            sw.data[p.index].value = int(u * 16) * 10 + int((1 - v) * 4)
            c = p.center
            cx.data[p.index].value, cy.data[p.index].value, cz.data[p.index].value = c.x, c.y, c.z
            tally = {}
            for vi in p.vertices:
                for g in me.vertices[vi].groups:
                    tally[names[g.group]] = tally.get(names[g.group], 0.0) + g.weight
            best = max(tally, key=tally.get) if tally else "root"
            bone.data[p.index].value = order.index(best) if best in order else 0
        # rest pose: arms of the idle frame 0 (linear blend of the arm deltas), sleeves slimmed around the arm axis
        k = float(self.r["arm_slim"])
        axis = {b: (arm.matrix_world @ arm.data.bones[b].matrix_local).translation for b in ("arm-left", "arm-right")}
        for v in me.vertices:
            w = {names[g.group]: g.weight for g in v.groups}
            wl, wr = w.get("arm-left", 0.0), w.get("arm-right", 0.0)
            if wl + wr <= 0.0:
                continue
            a = axis["arm-left"] if wl >= wr else axis["arm-right"]
            f = 1.0 - (1.0 - k) * max(wl, wr)
            v.co.y = a.y + (v.co.y - a.y) * f
            v.co.z = a.z + (v.co.z - a.z) * f
            # chibi arms: shorter than the pack's (T-pose: the arm runs along ±X from the shoulder)
            g = 1.0 - (1.0 - float(self.r["arm_length"])) * max(wl, wr)
            if abs(v.co.x) > abs(a.x):
                v.co.x = a.x + (v.co.x - a.x) * g
            co = v.co.copy()
            v.co = co * (1.0 - wl - wr) + (deltas["arm-left"] @ co) * wl + (deltas["arm-right"] @ co) * wr

    # ------------------------------------------------------------------ classification

    def classify(self, obj, part: str, spec: dict) -> None:
        """Face class of a baked pack mesh (`part` = body | head)."""
        me = obj.data
        attr = me.attributes.get("cls") or me.attributes.new("cls", "INT", "FACE")
        sw = me.attributes["src_swatch"].data
        cx, cy, cz = me.attributes["src_cx"].data, me.attributes["src_cy"].data, me.attributes["src_cz"].data
        bone = me.attributes["src_bone"].data
        order = list(self.r["bone_map"].keys())
        skin_sw = _sw(spec["skin_swatch"])
        cmap = {_sw(k): v for k, v in spec.get("classes", {}).items()}
        fbox = self.r["feature_box"]
        feats = {_sw(k) for k in self.r["feature_swatches"]}
        glasses = self.r["glasses"]
        for p in me.polygons:
            i = p.index
            s, x, y, z = sw[i].value, cx[i].value, cy[i].value, cz[i].value
            b = order[bone[i].value]
            if part == "head":
                if s == skin_sw:
                    c = "skin"
                elif s in feats and y < fbox["max_y"] and z < fbox["max_z"] and abs(x) < fbox["max_abs_x"]:
                    c = "features"
                elif spec.get("glasses") and s == _sw(glasses["lens_swatch"]) and y < -0.12:
                    c = "lens"
                elif spec.get("glasses") and s == _sw(glasses["frame_swatch"]) and y < -0.12:
                    c = "frame"
                else:
                    c = cmap.get(s, "hair")
            else:
                if s == skin_sw:
                    c = "skin"
                elif b.startswith("arm") and abs(x) > self.r["hand_abs_x"]:
                    c = "skin"
                elif b.startswith("leg") and z < self.r["sole_z"]:
                    c = "sole"
                elif b.startswith("leg") and z < self.r["shoe_z"]:
                    c = "shoe"
                elif s in cmap:
                    c = cmap[s]
                    if isinstance(c, dict):  # per pack bone: {"torso": "top2", "*": "top"}
                        c = c.get(b, c.get(b.split("-")[0], c.get("*", "top")))
                else:
                    c = "bottom" if b.startswith("leg") else "top"
                # the same pack colour can be shirt on the torso and trousers on the legs
                if c in ("top", "top2") and b.startswith("leg"):
                    c = "bottom2"
                elif c in ("bottom", "bottom2") and b == "torso" and z > self.r["waist_source_z"][1]:
                    c = "top2"
                elif c == "skin" and b == "torso" and z < self.r["neck_skin_min_z"]:
                    c = "top"  # no bare midriff (CHILD_SAFETY: age-appropriate clothes)
            attr.data[i].value = CLASSES.index(c)
            if os.environ.get("EW_DEBUG_CLASSES"):
                print(f"CLS {part} {spec.get('source', 'x')} sw={s // 10},{s % 10} bone={b} z={z:.3f} x={x:.3f} y={y:.3f} -> {c}")

    # ------------------------------------------------------------------ mesh building

    def finalize_transform(self, obj) -> None:
        m = Matrix.Diagonal((-self.s, -self.s, self.s, 1.0))
        obj.data.transform(m)
        bm = bmesh.new()
        bm.from_mesh(obj.data)
        bmesh.ops.remove_doubles(bm, verts=bm.verts, dist=self.r["merge_distance"] * self.s)
        bm.to_mesh(obj.data)
        bm.free()

    def extract(self, obj, keep: set[str], name: str):
        """New object with only the faces whose class is in `keep`."""
        new = obj.copy()
        new.data = obj.data.copy()
        new.name = name
        new.data.name = name
        bpy.context.scene.collection.objects.link(new)
        bm = bmesh.new()
        bm.from_mesh(new.data)
        layer = bm.faces.layers.int.get("cls")
        dead = [f for f in bm.faces if CLASSES[f[layer]] not in keep]
        bmesh.ops.delete(bm, geom=dead, context="FACES")
        loose = [v for v in bm.verts if not v.link_faces]
        bmesh.ops.delete(bm, geom=loose, context="VERTS")
        bm.to_mesh(new.data)
        bm.free()
        return new

    def materials(self) -> dict[str, bpy.types.Material]:
        mats = {}
        for name in ("chr_skin", "chr_hair", "chr_cloth"):
            m = bpy.data.materials.get(name) or bpy.data.materials.new(name)
            m.use_nodes = False
            mats[name] = m
        return mats

    def paint(self, obj, palette_prefix: str, print_block: tuple[int, int] | None = None) -> None:
        """Material + UV of every face from its class (cell centre of the atlas swatch; chest print projected)."""
        me = obj.data
        mats = self.materials()
        me.materials.clear()
        order = ["chr_skin", "chr_hair", "chr_cloth"]
        for n in order:
            me.materials.append(mats[n])
        uv = me.uv_layers.active or me.uv_layers.new(name="UVMap")
        cls = me.attributes["cls"].data
        parts = list(obj["parts"]) if "parts" in obj else None
        part_attr = me.attributes["part"].data if parts is not None else None
        front = []
        for p in me.polygons:
            c = CLASSES[cls[p.index].value]
            if parts is not None:
                p.material_index = 2
                key = f"{palette_prefix}.{parts[part_attr[p.index].value]}"
                u, v = self.atlas.cell_uv(key)
                for li in p.loop_indices:
                    uv.data[li].uv = (u, v)
                continue
            if c in SKIN_CLASSES:
                p.material_index, key = 0, "skin"
            elif c in HAIR_CLASSES:
                p.material_index, key = 1, c
            else:
                p.material_index = 2
                key = c if c in ("lens", "frame") else f"{palette_prefix}.{c}"
            if print_block is not None and c == "top" and p.normal.y > 0.6 and self._torso_front(p):
                front.append(p)
                continue
            u, v = self.atlas.cell_uv(key)
            for li in p.loop_indices:
                uv.data[li].uv = (u, v)
        if front:
            verts = [me.vertices[vi].co for p in front for vi in p.vertices]
            x0, x1 = min(v.x for v in verts), max(v.x for v in verts)
            z0, z1 = min(v.z for v in verts), max(v.z for v in verts)
            for p in front:
                for li in p.loop_indices:
                    co = me.vertices[me.loops[li].vertex_index].co
                    uu = (x1 - co.x) / max(x1 - x0, 1e-6)
                    vv = (co.z - z0) / max(z1 - z0, 1e-6)
                    uv.data[li].uv = self.atlas.block_uv(print_block, uu, vv)

    def _torso_front(self, p) -> bool:
        z = p.center.z / self.s
        return 0.19 <= z <= 0.34 and abs(p.center.x / self.s) < 0.115

    def reweight(self, obj, rigid: str | None = None) -> None:
        """Pack vertex groups → kid_base groups (torso split into hips/chest across the waist band, ≤ 2 bones)."""
        me = obj.data
        old = {g.index: g.name for g in obj.vertex_groups}
        weights = []
        lo, hi = (z * self.s for z in self.r["waist_source_z"])
        for v in me.vertices:
            w: dict[str, float] = {}
            if rigid:
                w[rigid] = 1.0
            else:
                for g in v.groups:
                    src = old[g.group]
                    dst = self.r["bone_map"].get(src, "root")
                    if src == "torso":
                        t = min(max((v.co.z - lo) / (hi - lo), 0.0), 1.0)
                        w["chest"] = w.get("chest", 0.0) + g.weight * t
                        w["hips"] = w.get("hips", 0.0) + g.weight * (1.0 - t)
                    else:
                        w[dst] = w.get(dst, 0.0) + g.weight
            top = sorted(((k, x) for k, x in w.items() if x > 1e-4), key=lambda kv: (-kv[1], kv[0]))[:2]
            total = sum(x for _, x in top) or 1.0
            weights.append([(k, x / total) for k, x in top] or [("root", 1.0)])
        for g in list(obj.vertex_groups):
            obj.vertex_groups.remove(g)
        groups = {name: obj.vertex_groups.new(name=name) for name in BONES}
        for vi, ws in enumerate(weights):
            for k, x in ws:
                groups[k].add([vi], x, "REPLACE")

    def lods(self, obj, base_name: str) -> list:
        """`<base>_LOD0` (subdivided, smooth), `_LOD1` (pack shape), `_LOD2` (decimated)."""
        lod1 = obj
        lod1.name = lod1.data.name = f"{base_name}_LOD1"
        lod1.data.set_sharp_from_angle(angle=math.radians(40))
        lod0 = lod1.copy()
        lod0.data = lod1.data.copy()
        lod0.name = lod0.data.name = f"{base_name}_LOD0"
        bpy.context.scene.collection.objects.link(lod0)
        mod = lod0.modifiers.new("subd", "SUBSURF")
        mod.levels = mod.render_levels = int(self.r["subdivision"])
        mod.uv_smooth = "NONE"
        mod.boundary_smooth = "PRESERVE_CORNERS"
        _apply(lod0, mod)
        for p in lod0.data.polygons:
            p.use_smooth = True
        _clear_sharp(lod0.data)
        lod2 = lod1.copy()
        lod2.data = lod1.data.copy()
        lod2.name = lod2.data.name = f"{base_name}_LOD2"
        bpy.context.scene.collection.objects.link(lod2)
        dec = lod2.modifiers.new("dec", "DECIMATE")
        dec.ratio = float(self.r["lod2_ratio"])
        dec.use_collapse_triangulate = True
        _apply(lod2, dec)
        for lod in (lod0, lod1, lod2):
            _canonical(lod.data)
        return [lod0, lod1, lod2]

    def make_rig(self):
        data = bpy.data.armatures.new("kid_base")
        rig = bpy.data.objects.new("kid_base", data)
        bpy.context.scene.collection.objects.link(rig)
        eb.select_only([rig])
        bpy.ops.object.mode_set(mode="EDIT")
        pos = self.rig_positions()
        ebones = []
        for i, name in enumerate(BONES):
            e = data.edit_bones.new(name)
            e.head = pos[name]
            e.tail = pos[name] + Vector((0, 0, 0.1))
            e.roll = 0.0
            e.use_connect = False
            if PARENTS[i] >= 0:
                e.parent = ebones[PARENTS[i]]
            ebones.append(e)
        bpy.ops.object.mode_set(mode="OBJECT")
        return rig

    def bind(self, rig, objs: list) -> None:
        for o in objs:
            o.parent = rig
            mod = o.modifiers.new("kid_base", "ARMATURE")
            mod.object = rig

    def export(self, name: str, objs: list, kind: str, sources: list[str]) -> None:
        rig = self.make_rig()
        self.bind(rig, objs)
        path = os.path.join(self.out, name + ".glb")
        eb.export_glb(path, [rig] + objs)
        stats = {"tris": [sum(eb.triangle_count(o) for o in objs if o.name.endswith(f"_LOD{i}")) for i in range(3)]}
        self.unbind(rig, objs)
        self.record(path, kind, sources, stats)

    @staticmethod
    def unbind(rig, objs: list) -> None:
        for o in objs:
            o.parent = None
            for m in list(o.modifiers):
                o.modifiers.remove(m)
        data = rig.data
        bpy.data.objects.remove(rig)
        bpy.data.armatures.remove(data)

    def record(self, path: str, kind: str, sources: list[str], stats: dict | None = None) -> None:
        self.report["files"][f"{ASSET_DIR}/{os.path.basename(path)}"] = {"kind": kind, "sources": sources, "sha256": eb.sha256_file(path),
                                              "stats": stats or {}}
        print(f"BUILT {os.path.basename(path)} {kind} {stats or ''}")

    # ------------------------------------------------------------------ parts

    def build_head_and_faces(self) -> None:
        spec = self.r["head"]
        src = self.load(spec["source"])
        head = src["head"]
        self.classify(head, "head", spec)
        self.finalize_transform(head)
        part = self.extract(head, SKIN_CLASSES, "head")
        self.paint(part, "head")
        self.reweight(part, rigid="head")
        lods = self.lods(part, "head")
        lo = [v.co for v in lods[1].data.vertices]
        self.head_box = (Vector((min(v.x for v in lo), min(v.y for v in lo), min(v.z for v in lo))),
                         Vector((max(v.x for v in lo), max(v.y for v in lo), max(v.z for v in lo))))
        faces = {expr: [self.decal(l, expr) for l in lods] for expr in EXPRESSIONS}
        self.export("chr_body_kid_a", lods, "character_part", [spec["source"]])
        for expr in EXPRESSIONS:
            self.export(f"chr_face_{expr}_a", faces[expr], "character_face", [spec["source"]])

    def decal(self, head_lod, expr: str):
        """Front patch of the head: copy of the front-facing head faces, pushed out along the normals, UV projected
        into the expression block; drawn with chr_skin (tinted background = the head skin)."""
        reg = self.r["face"]["region"]
        z0, z1 = reg["z"][0] * self.s, reg["z"][1] * self.s
        xmax = reg["max_abs_x"] * self.s
        bm = bmesh.new()
        bm.from_mesh(head_lod.data)
        keep = {f for f in bm.faces if f.normal.y > reg["min_front_dot"] and z0 <= f.calc_center_median().z <= z1
                and abs(f.calc_center_median().x) <= xmax}
        bmesh.ops.delete(bm, geom=[f for f in bm.faces if f not in keep], context="FACES")
        bmesh.ops.delete(bm, geom=[v for v in bm.verts if not v.link_faces], context="VERTS")
        off = float(self.r["decal_offset_m"])
        for v in bm.verts:
            v.co += v.normal * off
        xs = [v.co.x for v in bm.verts]
        zs = [v.co.z for v in bm.verts]
        x0, x1, zz0, zz1 = min(xs), max(xs), min(zs), max(zs)
        uvl = bm.loops.layers.uv.active or bm.loops.layers.uv.new("UVMap")
        block = ca.FACE_BLOCKS[expr]
        for f in bm.faces:
            f.material_index = 0
            f.smooth = True
            for loop in f.loops:
                uu = (x1 - loop.vert.co.x) / max(x1 - x0, 1e-6)
                vv = (loop.vert.co.z - zz0) / max(zz1 - zz0, 1e-6)
                loop[uvl].uv = self.atlas.block_uv(block, uu, vv, margin=0.0)
        name = f"face_{expr}_{head_lod.name.split('_')[-1]}"
        me = bpy.data.meshes.new(name)
        bm.to_mesh(me)
        bm.free()
        me.materials.append(self.materials()["chr_skin"])
        obj = bpy.data.objects.new(name, me)
        bpy.context.scene.collection.objects.link(obj)
        # groups in kid_base order: the copied head mesh data already carries deform weights by group index
        groups = {b: obj.vertex_groups.new(name=b) for b in BONES}
        groups["head"].add(list(range(len(me.vertices))), 1.0, "REPLACE")
        return obj

    def build_hair(self, hair_id: str, spec: dict) -> None:
        src = self.load(spec["source"])
        head = src["head"]
        self.classify(head, "head", spec)
        self.finalize_transform(head)
        part = self.extract(head, HAIR_CLASSES | {"hair_clip"}, "hair")
        self.paint(part, hair_id)
        self.reweight(part, rigid="head")
        style = hair_id.removeprefix("hair_").removesuffix("_01")
        self.export(f"chr_hair_{style}_a", self.lods(part, "hair"), "character_part", [spec["source"]])

    def build_outfit(self, oid: str, spec: dict) -> None:
        src = self.load(spec["source"])
        body = src["body"]
        self.classify(body, "body", spec)
        self.finalize_transform(body)
        objs = []
        for mesh_name, classes in OUTFIT_MESHES.items():
            keep = set(classes) | ({"skin"} if mesh_name != "shoes" else set())
            part = self.extract(body, keep, mesh_name)
            if mesh_name == "bottom":
                # bare skin of the legs stays with the bottom, of the arms, hands and neck with the top
                _drop_faces(part, lambda bone, c: c == "skin" and not bone.startswith("leg"))
            if mesh_name == "top":
                _drop_faces(part, lambda bone, c: c == "skin" and bone.startswith("leg"))
            if not part.data.polygons:
                bpy.data.objects.remove(part)
                continue
            self.paint(part, oid, self.atlas.prints.get(oid) if mesh_name == "top" else None)
            self.reweight(part)
            objs += self.lods(part, mesh_name)
            if mesh_name == "top" and self.hand_r is None:
                hand = [p.center for p in part.data.polygons
                        if CLASSES[part.data.attributes["cls"].data[p.index].value] == "skin" and p.center.x > 0.1]
                if hand:
                    self.hand_r = sum(hand, Vector()) / len(hand)
        name = oid.removeprefix("outfit_").removesuffix("_01")
        self.export(f"chr_outfit_{name}_a", objs, "character_part", [spec["source"]])

    def build_glasses(self) -> None:
        spec = dict(self.r["glasses"])
        hair_spec = self.r["hair"]["hair_curly_01"]
        src = self.load(spec["source"])
        head = src["head"]
        self.classify(head, "head", {"skin_swatch": hair_spec["skin_swatch"], "glasses": True})
        self.finalize_transform(head)
        part = self.extract(head, {"frame"}, "glasses")  # open frames: the big anime eyes stay visible
        self.paint(part, "acc_glasses_round")
        self.reweight(part, rigid="head")
        self.export("chr_acc_glasses_round_a", self.lods(part, "glasses"), "character_part", [spec["source"]])

    def build_accessories(self) -> None:
        import chr_props  # first-party shapes (MIT)
        for acc, spec in self.r["accessories"].items():
            eb.reset_scene()
            obj = chr_props.build(acc, self, spec)
            self.paint(obj, acc)
            self.reweight(obj, rigid=spec["bone"])
            name = acc.removeprefix("acc_")
            self.export(f"chr_acc_{name}_a", self.lods(obj, name.split("_")[0]), "character_part", [])

    def build_clips(self) -> None:
        eb.reset_scene()
        rig = self.make_rig()
        anchor = chr_anim.anchor_mesh(rig)
        clips = chr_anim.build_all(self, rig)
        path = os.path.join(self.out, "anim_kid_a.glb")
        self.bind(rig, [anchor])
        eb.export_glb(path, [rig, anchor], animations=True)
        self.record(path, "character_clips", sorted({s for c in clips.values() for s in c.get("sources", [])}),
                    {"clips": {k: {"length": v["length"], "loop": v["loop"]} for k, v in clips.items()}})

    def run(self, check: bool) -> int:
        os.makedirs(self.out, exist_ok=True)
        self.build_atlas()
        self.build_head_and_faces()
        for hair_id, spec in self.r["hair"].items():
            self.build_hair(hair_id, spec)
        for oid, spec in self.r["outfits"].items():
            self.build_outfit(oid, spec)
        self.build_glasses()
        self.build_accessories()
        self.build_clips()
        self.report["generator"] = {"script": "src/game/tools/blender/build_characters.py",
                                    "recipe": "src/game/tools/blender/chr_recipe.json",
                                    "blender": bpy.app.version_string}
        os.makedirs(os.path.dirname(self.report_path), exist_ok=True)
        with open(self.report_path, "w", encoding="utf-8", newline="\n") as f:
            json.dump(self.report, f, indent=2, sort_keys=True)
            f.write("\n")
        return 0


# ---------------------------------------------------------------------- module helpers

def _sw(key: str) -> int:
    col, row = key.split(",")
    return int(col) * 10 + int(row)


def _mix(a, b, t):
    return tuple(int(round(a[i] * (1 - t) + b[i] * t)) for i in range(3))


def _canonical(me) -> None:
    """Stable element order (vertices by position, then edges and faces by their vertices): Decimate and some bmesh ops
    order their output differently from run to run, which would break byte-identical rebuilds (F138-AC-01)."""
    bm = bmesh.new()
    bm.from_mesh(me)
    key = lambda co: tuple(round(c, 5) for c in co)  # noqa: E731
    for seq in (bm.verts, bm.edges, bm.faces):
        seq.ensure_lookup_table()
        seq.index_update()
    vr = {v.index: i for i, v in enumerate(sorted(bm.verts, key=lambda v: (key(v.co), v.index)))}
    bm.verts.sort(key=lambda v: vr[v.index])
    bm.verts.index_update()
    er = {e.index: i for i, e in enumerate(sorted(bm.edges, key=lambda e: tuple(sorted(v.index for v in e.verts))))}
    bm.edges.sort(key=lambda e: er[e.index])
    fr = {f.index: i for i, f in enumerate(sorted(bm.faces, key=lambda f: (f.material_index, tuple(sorted(v.index for v in f.verts)))))}
    bm.faces.sort(key=lambda f: fr[f.index])
    bm.to_mesh(me)
    bm.free()


def _apply(obj, mod) -> None:
    eb.select_only([obj])
    bpy.ops.object.modifier_apply(modifier=mod.name)


def _clear_sharp(me) -> None:
    for name in ("sharp_edge", "sharp_face"):
        a = me.attributes.get(name)
        if a is not None:
            me.attributes.remove(a)


def _drop_faces(obj, pred) -> None:
    """Deletes the faces for which pred(source bone name, class) is true."""
    me = obj.data
    order = BONE_ORDER
    bm = bmesh.new()
    bm.from_mesh(me)
    layer = bm.faces.layers.int.get("cls")
    bone = bm.faces.layers.int.get("src_bone")
    dead = [f for f in bm.faces if pred(order[f[bone]], CLASSES[f[layer]])]
    bmesh.ops.delete(bm, geom=dead, context="FACES")
    bmesh.ops.delete(bm, geom=[v for v in bm.verts if not v.link_faces], context="VERTS")
    bm.to_mesh(me)
    bm.free()


def main() -> int:
    flags = eb.parse_flags(eb.script_args())
    if "src" not in flags:
        print("usage: … build_characters.py -- --src=<extracted Kenney Mini Characters dir> [--out=dir] [--check]")
        return 2
    report = flags.get("report", os.path.join(HERE, ".build", "build_report.json"))
    return Build(flags["src"], flags.get("out", DEFAULT_OUT), report).run("check" in flags)


if __name__ == "__main__":
    code = main()
    sys.stdout.flush()
    if code:
        sys.exit(code)
