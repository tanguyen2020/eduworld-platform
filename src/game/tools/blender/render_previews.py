# SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0102, ADR-0107).
"""Preview images of the F138 character kit (and, with --target=playground, the F140 playground: pg_previews.py) for
owner review (ADR-0107 §7; F138-AC-17, F140-AC-14).

    blender --background --factory-startup --disable-autoexec --python-exit-code 1 \
        --python src/game/tools/blender/render_previews.py -- [--kit=<dir of the .glb>] [--out=<screenshots dir>] \
        [--only=lineup,skin,hair,acc,faces,lod,clips,video,before_after] [--suffix=-v2]
    … render_previews.py -- --target=playground [--only=sheets,lods,overview,entrance,child,golden,topdown,video]

EEVEE with a fixed camera, light and background (the same framing as the first preview set, so sets compare); the
preview material imitates the in-game cel shader: atlas colour × tint mask (skin tone / hair colour tokens), three
light bands, ink outline (inverted hull). Writes JPEG contact sheets (q88, PNG tiles stay in .build/) and MP4 videos
(turntable; clip reel with the clip name on screen and the face expression timeline of each clip) into
specs/138-textured-characters/screenshots/, file names ending with `--suffix`; `before_after` stacks the first
lineup (no suffix) over the new one.
"""
from __future__ import annotations

import json
import math
import os
import sys

import bpy
import numpy as np
from mathutils import Euler, Vector

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, "lib"))
import eduworld_blender as eb  # noqa: E402

KIT = os.path.join(eb.repo_root(), "src", "game", "assets", "models", "chr", "textured")
OUT = os.path.join(eb.repo_root(), "specs", "138-textured-characters", "screenshots")
HAIRS = ["bob", "braids", "curly", "ponytail", "short", "spiky"]
OUTFITS = ["school", "casual", "sport", "star", "rain", "explorer"]
ACCS = ["cap_star", "glasses_round", "backpack_owl", "flag_small"]
EXPRS = ["neutral", "blink", "happy", "surprised", "trying"]
TONES = [f"tone_0{i}" for i in range(1, 7)]
HAIR_COLS = [f"hair_col_0{i}" for i in range(1, 9)]
BODY_SCALE = {"kid_a": (1, 1, 1), "kid_b": (1.08, 1.08, 0.95), "kid_c": (0.94, 0.94, 1.06), "kid_d": (1.04, 1.04, 1.04)}
with open(os.path.join(HERE, "chr_recipe.json"), encoding="utf-8") as _f:
    ANIM = json.load(_f)["anim"]["clips"]
CLIPS = list(ANIM.keys())


def faces_of(clip: str) -> list[tuple[float, str]]:
    """Expression timeline of a clip (recipe `face`: 't name|t name')."""
    out = []
    for part in (ANIM.get(clip, {}).get("face") or "0 neutral").split("|"):
        t, name = part.split()
        out.append((float(t), name))
    return out


class Previews:
    def __init__(self, kit: str, out: str, suffix: str = "") -> None:
        self.kit, self.out, self.suffix = kit, out, suffix
        self.tok = eb.Tokens()
        self.tmp = os.path.join(HERE, ".build", "tiles")
        os.makedirs(self.tmp, exist_ok=True)
        os.makedirs(out, exist_ok=True)
        self.face_objs: dict[str, list] = {}

    def still(self, name: str) -> None:
        """Renders the scene to a PNG tile and writes `<out>/<name><suffix>.jpg`."""
        png = os.path.join(self.tmp, f"{name}{self.suffix}.png")
        self.render(png)
        _jpeg(png, os.path.join(self.out, f"{name}{self.suffix}.jpg"))
    # ------------------------------------------------------------------ scene

    def scene(self, w: int, h: int) -> None:
        eb.reset_scene()
        self.atlas = _atlas(self.kit)
        sc = bpy.context.scene
        sc.render.engine = "BLENDER_EEVEE_NEXT"
        sc.render.resolution_x, sc.render.resolution_y = w, h
        sc.render.film_transparent = False
        sc.eevee.taa_render_samples = 16
        sc.view_settings.view_transform = "Standard"
        world = bpy.data.worlds.new("bg")
        sc.world = world
        world.use_nodes = True
        bg = world.node_tree.nodes["Background"]
        bg.inputs[0].default_value = eb.srgb_to_linear(self.tok.rgb8("env.hub.sky_horizon"))
        bg.inputs[1].default_value = 1.0
        floor = bpy.data.meshes.new("floor")
        floor.from_pydata([(-40, -40, 0), (40, -40, 0), (40, 40, 0), (-40, 40, 0)], [], [(0, 1, 2, 3)])
        fo = bpy.data.objects.new("floor", floor)
        sc.collection.objects.link(fo)
        fm = bpy.data.materials.new("floor")
        fm.use_nodes = True
        nt = fm.node_tree
        nt.nodes.clear()
        em = nt.nodes.new("ShaderNodeEmission")
        em.inputs[0].default_value = eb.srgb_to_linear(self.tok.art("path"))
        outn = nt.nodes.new("ShaderNodeOutputMaterial")
        nt.links.new(em.outputs[0], outn.inputs[0])
        floor.materials.append(fm)
        sun = bpy.data.lights.new("sun", "SUN")
        sun.energy = 3.0
        so = bpy.data.objects.new("sun", sun)
        so.rotation_euler = Euler((math.radians(50), 0, math.radians(-35)))
        sc.collection.objects.link(so)

    def camera(self, target: Vector, dist: float, height: float, yaw_deg: float = -20, ortho: float | None = None,
               lens: float = 50) -> None:
        cam = bpy.data.cameras.new("cam")
        cam.lens = lens
        if ortho:
            cam.type = "ORTHO"
            cam.ortho_scale = ortho
        co = bpy.data.objects.new("cam", cam)
        bpy.context.scene.collection.objects.link(co)
        yaw = math.radians(yaw_deg)
        co.location = target + Vector((math.sin(yaw) * dist, math.cos(yaw) * dist, height))
        direction = target - co.location
        co.rotation_euler = direction.to_track_quat("-Z", "Y").to_euler()
        bpy.context.scene.camera = co

    # ------------------------------------------------------------------ materials

    def material(self, name: str, tint: tuple[int, int, int] | None, outline: bool = False):
        m = bpy.data.materials.new(name)
        m.use_nodes = True
        nt = m.node_tree
        nt.nodes.clear()
        out = nt.nodes.new("ShaderNodeOutputMaterial")
        if outline:
            em = nt.nodes.new("ShaderNodeEmission")
            em.inputs[0].default_value = eb.srgb_to_linear(self.tok.rgb8("outline.color"))
            nt.links.new(em.outputs[0], out.inputs[0])
            m.use_backface_culling = True
            return m
        tex = nt.nodes.new("ShaderNodeTexImage")
        tex.image = self.atlas
        tex.interpolation = "Closest"
        mix = nt.nodes.new("ShaderNodeMix")
        mix.data_type = "RGBA"
        mix.inputs["A"].default_value = (1, 1, 1, 1)
        mix.inputs["B"].default_value = eb.srgb_to_linear(tint) if tint else (1, 1, 1, 1)
        nt.links.new(tex.outputs["Alpha"], mix.inputs["Factor"])
        mul = nt.nodes.new("ShaderNodeMix")
        mul.data_type = "RGBA"
        mul.blend_type = "MULTIPLY"
        mul.inputs["Factor"].default_value = 1.0
        nt.links.new(tex.outputs["Color"], mul.inputs["A"])
        nt.links.new(mix.outputs["Result"], mul.inputs["B"])
        diff = nt.nodes.new("ShaderNodeBsdfDiffuse")
        s2r = nt.nodes.new("ShaderNodeShaderToRGB")
        nt.links.new(diff.outputs[0], s2r.inputs[0])
        ramp = nt.nodes.new("ShaderNodeValToRGB")
        ramp.color_ramp.interpolation = "CONSTANT"
        els = ramp.color_ramp.elements
        els[0].position, els[0].color = 0.0, (0.62, 0.6, 0.7, 1)
        els[1].position, els[1].color = 0.12, (0.84, 0.83, 0.88, 1)
        e = els.new(0.4)
        e.color = (1, 1, 1, 1)
        nt.links.new(s2r.outputs[0], ramp.inputs[0])
        shade = nt.nodes.new("ShaderNodeMix")
        shade.data_type = "RGBA"
        shade.blend_type = "MULTIPLY"
        shade.inputs["Factor"].default_value = 1.0
        nt.links.new(mul.outputs["Result"], shade.inputs["A"])
        nt.links.new(ramp.outputs[0], shade.inputs["B"])
        em = nt.nodes.new("ShaderNodeEmission")
        nt.links.new(shade.outputs["Result"], em.inputs[0])
        nt.links.new(em.outputs[0], out.inputs[0])
        return m

    # ------------------------------------------------------------------ avatar

    def avatar(self, at: Vector, outfit="school", hair="bob", tone="tone_03", hair_col="hair_col_02",
               expr="neutral", accs=(), body="kid_a", lod=0, yaw=0.0, all_faces=False):
        faces = [f"chr_face_{e}_a" for e in EXPRS] if all_faces else [f"chr_face_{expr}_a"]
        parts = ["chr_body_kid_a", *faces, f"chr_hair_{hair}_a", f"chr_outfit_{outfit}_a"]
        parts += [f"chr_acc_{a}_a" for a in accs]
        skin = self.material("skin", self.tok.rgb8(f"avatar.skin_tone.{tone}"))
        hairm = self.material("hair", self.tok.rgb8(f"avatar.hair_color.{hair_col}"))
        cloth = self.material("cloth", None)
        ink = self.material("ink", None, outline=True)
        rig = None
        if all_faces:
            self.face_objs = {}
        for p in parts:
            objs = eb.safe_import(os.path.join(self.kit, p + ".glb"))
            arm = next(o for o in objs if o.type == "ARMATURE")
            if rig is None:
                rig = arm
            for o in objs:
                if o.type != "MESH":
                    continue
                if not o.name.split(".")[0].endswith(f"_LOD{lod}"):
                    bpy.data.objects.remove(o)
                    continue
                for mod in o.modifiers:
                    if mod.type == "ARMATURE":
                        mod.object = rig
                o.parent = rig
                for i, slot in enumerate(o.material_slots):
                    n = slot.material.name if slot.material else ""
                    slot.material = skin if n.startswith("chr_skin") else hairm if n.startswith("chr_hair") else cloth
                o.data.materials.append(ink)
                sol = o.modifiers.new("ink", "SOLIDIFY")
                sol.thickness = -0.012
                sol.use_flip_normals = True
                sol.material_offset = len(o.data.materials) - 1
                sol.use_rim = False
                if all_faces and p.startswith("chr_face_"):
                    self.face_objs.setdefault(p[len("chr_face_"):-2], []).append(o)
            if arm is not rig:
                bpy.data.objects.remove(arm)
        rig.location = at
        rig.rotation_mode = "XYZ"
        rig.rotation_euler = Euler((0, 0, math.radians(yaw)))
        rig.scale = BODY_SCALE[body]
        return rig

    def clip(self, rig, name: str) -> tuple[int, int]:
        if not bpy.data.actions.get(name):
            objs = eb.safe_import(os.path.join(self.kit, "anim_kid_a.glb"))
            for o in objs:
                data = o.data
                bpy.data.objects.remove(o)
        act = bpy.data.actions.get(name) or next(a for a in bpy.data.actions if a.name.startswith(name + "_") or
                                                   a.name.startswith(name + "."))
        ad = rig.animation_data or rig.animation_data_create()
        ad.action = act
        if hasattr(ad, "action_slot") and len(act.slots):
            ad.action_slot = act.slots[0]
        return int(act.frame_range[0]), int(act.frame_range[1])

    def label(self, text: str, at: Vector, size: float = 0.12) -> None:
        cu = bpy.data.curves.new("lbl", "FONT")
        cu.body = text
        cu.size = size
        cu.align_x = "CENTER"
        ob = bpy.data.objects.new("lbl", cu)
        ob.location = at
        ob.rotation_euler = Euler((math.radians(90), 0, math.radians(180)))
        m = bpy.data.materials.new("lbl")
        m.use_nodes = True
        em = m.node_tree.nodes.new("ShaderNodeEmission")
        em.inputs[0].default_value = eb.srgb_to_linear(self.tok.art("eye"))
        m.node_tree.links.new(em.outputs[0], m.node_tree.nodes["Material Output"].inputs[0])
        cu.materials.append(m)
        bpy.context.scene.collection.objects.link(ob)
        return ob

    def render(self, path: str) -> None:
        bpy.context.scene.render.filepath = path
        bpy.ops.render.render(write_still=True)
        print("RENDERED", eb.rel(path) if path.startswith(eb.repo_root()) else path)

    # ------------------------------------------------------------------ sheets

    def lineup(self) -> None:
        self.scene(1920, 900)
        tones = ["tone_02", "tone_05", "tone_03", "tone_06", "tone_01", "tone_04"]
        cols = ["hair_col_01", "hair_col_03", "hair_col_02", "hair_col_05", "hair_col_06", "hair_col_04"]
        for i, outfit in enumerate(OUTFITS):
            x = (2.5 - i) * 1.05
            rig = self.avatar(Vector((x, 0, 0)), outfit, HAIRS[i], tones[i], cols[i], "happy" if i % 2 else "neutral")
            self.clip(rig, "idle")
            self.label(f"{outfit} · {HAIRS[i]}", Vector((x, 0.6, 0.05)), 0.11)
        bpy.context.scene.frame_set(10)
        self.camera(Vector((0, 0, 0.7)), 8.6, 0.45, yaw_deg=-10, lens=45)
        self.still("chr_lineup_outfits")

    def skin_bodies(self) -> None:
        self.scene(1920, 900)
        bodies = ["kid_a", "kid_b", "kid_c", "kid_d", "kid_a", "kid_b"]
        for i, tone in enumerate(TONES):
            x = (2.5 - i) * 1.05
            rig = self.avatar(Vector((x, 0, 0)), OUTFITS[(i + 2) % 6], HAIRS[(i + 3) % 6], tone, HAIR_COLS[i],
                              body=bodies[i])
            self.clip(rig, "idle")
            self.label(f"{tone} · {bodies[i]}", Vector((x, 0.6, 0.05)), 0.11)
        bpy.context.scene.frame_set(1)
        self.camera(Vector((0, 0, 0.7)), 8.6, 0.45, yaw_deg=-10, lens=45)
        self.still("chr_skin_tones_body_types")

    def hair_grid(self) -> None:
        self.scene(1920, 1700)
        for r, hair in enumerate(HAIRS):
            for c, col in enumerate(HAIR_COLS):
                x, z = (3.5 - c) * 0.85, (2.5 - r) * 0.82
                rig = self.avatar(Vector((x, 0, z - 0.75)), "school", hair, "tone_03", col)
                self.clip(rig, "idle")
        bpy.context.scene.frame_set(1)
        for r, hair in enumerate(HAIRS):
            self.label(hair, Vector((3.95, 0.8, (2.5 - r) * 0.82 + 0.1)), 0.11)
        for c, col in enumerate(HAIR_COLS):
            self.label(col, Vector(((3.5 - c) * 0.85, 0.8, 2.75)), 0.09)
        self.camera(Vector((0, 0, 0.6)), 12, 0.0, yaw_deg=0, ortho=8.4)
        self.still("chr_hair_styles_colors")

    def accessories(self) -> None:
        self.scene(1920, 900)
        sets = [("cap_star",), ("glasses_round",), ("backpack_owl",), ("flag_small",), ("cap_star", "backpack_owl"),
                ("glasses_round", "flag_small")]
        for i, accs in enumerate(sets):
            x = (2.5 - i) * 1.05
            yaw = 180 if accs == ("backpack_owl",) else 0
            rig = self.avatar(Vector((x, 0, 0)), OUTFITS[i], HAIRS[(i + 1) % 6], TONES[i], HAIR_COLS[i], accs=accs, yaw=yaw)
            self.clip(rig, "idle")
            self.label(" + ".join(accs), Vector((x, 0.6, 0.05)), 0.09)
        bpy.context.scene.frame_set(1)
        self.camera(Vector((0, 0, 0.7)), 7.5, 0.45, yaw_deg=-15, lens=45)
        self.still("chr_accessories")

    def faces(self) -> None:
        self.scene(1920, 640)
        for i, e in enumerate(EXPRS):
            x = (2 - i) * 0.95
            rig = self.avatar(Vector((x, 0, 0)), "casual", HAIRS[i], TONES[i], HAIR_COLS[i], expr=e)
            self.clip(rig, "idle")
            self.label(e, Vector((x, 0.6, 0.45)), 0.1)
        bpy.context.scene.frame_set(1)
        self.camera(Vector((0, 0, 0.95)), 6, 0.2, yaw_deg=0, ortho=5.0)
        self.still("chr_expressions")

    def lods(self) -> None:
        self.scene(1600, 800)
        for i in range(3):
            x = (1 - i) * 1.1
            rig = self.avatar(Vector((x, 0, 0)), "sport", "spiky", "tone_04", "hair_col_06", lod=i,
                              accs=("cap_star",) if i == 2 else ())
            self.clip(rig, "idle")
            self.label(f"LOD{i}", Vector((x, 0.6, 0.05)), 0.12)
        bpy.context.scene.frame_set(1)
        self.camera(Vector((0, 0, 0.75)), 6, 0.6, yaw_deg=-25, lens=45)
        self.still("chr_lods")

    def show_face(self, expr: str) -> None:
        for e, objs in self.face_objs.items():
            for o in objs:
                o.hide_render = e != expr

    def face_at(self, clip: str, t: float) -> str:
        cur = "neutral"
        for t0, name in faces_of(clip):
            if t + 1e-6 >= t0:
                cur = name
        return cur

    def clips(self) -> None:
        """Rows = clips, columns = 6 evenly spaced frames (with the face timeline of the clip); tiles composed."""
        tw, th, ncol = 220, 260, 6
        sheet = np.zeros((th * len(CLIPS), tw * ncol, 4), dtype=np.float32)
        self.scene(tw, th)
        rig = self.avatar(Vector((0, 0, 0)), "star", "braids", "tone_02", "hair_col_03", all_faces=True)
        self.camera(Vector((0, 0, 0.66)), 2.7, 0.35, yaw_deg=-35, lens=50)
        lbl = self.label("x", Vector((0, 0, 1.38)), 0.1)
        cam = bpy.context.scene.camera
        lbl.rotation_euler = cam.rotation_euler
        for r, name in enumerate(CLIPS):
            lbl.data.body = name
            f0, f1 = self.clip(rig, name)
            for c in range(ncol):
                f = f0 + round((f1 - f0) * c / (ncol - 1))
                bpy.context.scene.frame_set(f)
                self.show_face(self.face_at(name, (f - f0) / 30.0))
                tile = os.path.join(self.tmp, f"clip_{name}_{c}.png")
                self.render(tile)
                sheet[r * th:(r + 1) * th, c * tw:(c + 1) * tw] = _load(tile)
        rgba = (np.clip(sheet, 0, 1) * 255 + 0.5).astype(np.uint8)
        rgba[..., 3] = 255
        png = os.path.join(self.tmp, f"chr_clips_contact_sheet{self.suffix}.png")
        eb.write_png_rgba(png, sheet.shape[1], sheet.shape[0], rgba.tobytes())
        _jpeg(png, os.path.join(self.out, f"chr_clips_contact_sheet{self.suffix}.jpg"))

    def videos(self) -> None:
        # turntable: idle, 360° in 4 s
        self.scene(720, 720)
        rig = self.avatar(Vector((0, 0, 0)), "explorer", "ponytail", "tone_04", "hair_col_02", accs=("backpack_owl",))
        self.clip(rig, "idle")
        sc = bpy.context.scene
        sc.frame_start, sc.frame_end = 1, 120
        rig.rotation_euler = Euler((0, 0, 0))
        rig.keyframe_insert("rotation_euler", frame=1)
        rig.rotation_euler = Euler((0, 0, math.radians(360)))
        rig.keyframe_insert("rotation_euler", frame=121)
        self.camera(Vector((0, 0, 0.65)), 4.2, 0.55, yaw_deg=0, lens=50)
        self._mp4(os.path.join(self.out, f"chr_turntable{self.suffix}.mp4"))
        # clip reel: every clip back to back (looping clips repeated to >= 1.2 s), its name on screen, face timeline
        self.scene(480, 480)
        rig = self.avatar(Vector((0, 0, 0)), "sport", "spiky", "tone_05", "hair_col_06", all_faces=True)
        self.camera(Vector((0, 0, 0.62)), 4.2, 0.5, yaw_deg=-30, lens=50)
        cam = bpy.context.scene.camera
        ad = rig.animation_data_create()
        track = ad.nla_tracks.new()
        frame = 1
        face_keys: list[tuple[int, str]] = []
        labels = []
        for name in CLIPS:
            f0, f1 = self.clip(rig, name)
            act = ad.action
            ad.action = None
            span = max(1, f1 - f0)
            loops = max(1, math.ceil(36 / span)) if ANIM[name]["loop"] else 1
            strip = track.strips.new(name, frame, act)
            strip.repeat = loops
            strip.blend_in = strip.blend_out = 0.0
            for k in range(loops):
                for t0, e in faces_of(name):
                    face_keys.append((frame + k * span + round(t0 * 30), e))
            end = int(strip.frame_end)
            lbl = self.label(name, Vector((0, 0, 1.42)), 0.11)
            lbl.rotation_euler = cam.rotation_euler
            labels.append((lbl, frame, end + 7))
            face_keys.append((end + 1, "neutral"))
            frame = end + 8
        for lbl, a, b in labels:
            for f, hide in ((1, True), (a, False), (b, True)):
                lbl.hide_render = hide
                lbl.keyframe_insert("hide_render", frame=f)
        for f, e in sorted(face_keys):
            for ex, objs in self.face_objs.items():
                for o in objs:
                    o.hide_render = ex != e
                    o.keyframe_insert("hide_render", frame=f)
        sc = bpy.context.scene
        sc.frame_start, sc.frame_end = 1, frame
        self._mp4(os.path.join(self.out, f"chr_clips_reel{self.suffix}.mp4"))

    def before_after(self) -> None:
        """First lineup (v1, no suffix) above the new one, each under a label strip."""
        a = _load(os.path.join(self.out, "chr_lineup_outfits.jpg"))
        b = _load(os.path.join(self.out, f"chr_lineup_outfits{self.suffix}.jpg"))
        w = a.shape[1]
        rows = [self._label_tile("v1 - before (first textured kit)", w, 90), a,
                self._label_tile("v2 - after: rounded shapes, relaxed arms, distinct hair, new clips", w, 90), b]
        sheet = np.concatenate(rows, axis=0)
        rgba = (np.clip(sheet, 0, 1) * 255 + 0.5).astype(np.uint8)
        rgba[..., 3] = 255
        png = os.path.join(self.tmp, f"chr_before_after{self.suffix}.png")
        eb.write_png_rgba(png, rgba.shape[1], rgba.shape[0], rgba.tobytes())
        _jpeg(png, os.path.join(self.out, f"chr_before_after{self.suffix}.jpg"))

    def _label_tile(self, text: str, w: int, h: int) -> np.ndarray:
        self.scene(w, h)
        for o in list(bpy.data.objects):
            if o.name.startswith("floor"):
                bpy.data.objects.remove(o)
        lbl = self.label(text, Vector((0, 0, 0)), 0.32)
        lbl.rotation_euler = Euler((math.radians(90), 0, 0))
        cam = bpy.data.cameras.new("cam")
        cam.type = "ORTHO"
        cam.ortho_scale = w / h * 1.0
        co = bpy.data.objects.new("cam", cam)
        bpy.context.scene.collection.objects.link(co)
        co.location = Vector((0, -5, 0.1))
        co.rotation_euler = Euler((math.radians(90), 0, 0))
        bpy.context.scene.camera = co
        tile = os.path.join(self.tmp, "label.png")
        self.render(tile)
        return _load(tile)

    def _mp4(self, path: str) -> None:
        sc = bpy.context.scene
        sc.render.image_settings.file_format = "FFMPEG"
        sc.render.ffmpeg.format = "MPEG4"
        sc.render.ffmpeg.codec = "H264"
        sc.render.ffmpeg.constant_rate_factor = "MEDIUM"
        sc.render.ffmpeg.ffmpeg_preset = "GOOD"
        sc.render.filepath = path
        bpy.ops.render.render(animation=True)
        print("RENDERED", path)


def _load(path: str) -> np.ndarray:
    img = bpy.data.images.load(path)
    w, h = img.size
    px = np.array(img.pixels[:], dtype=np.float32).reshape(h, w, 4)[::-1]
    bpy.data.images.remove(img)
    return px


def _jpeg(png: str, jpg: str) -> None:
    """PNG tile → JPEG q88 in the screenshots folder (smaller repo); the PNG stays in .build/."""
    img = bpy.data.images.load(png)
    sc = bpy.context.scene
    st = sc.render.image_settings
    st.file_format, st.quality, st.color_mode = "JPEG", 88, "RGB"
    img.save_render(jpg, scene=sc)
    bpy.data.images.remove(img)
    st.file_format, st.color_mode = "PNG", "RGBA"
    print("WROTE", eb.rel(jpg) if jpg.startswith(eb.repo_root()) else jpg)


def main() -> int:
    flags = eb.parse_flags(eb.script_args())
    if flags.get("target", "characters") == "playground":  # F140: Sân Chơi Bạn Bè (pg_previews.py)
        sys.path.insert(0, HERE)
        import pg_previews
        return pg_previews.run(sys.modules[__name__], flags)
    p = Previews(flags.get("kit", KIT), flags.get("out", OUT), flags.get("suffix", ""))
    only = set(flags.get("only", "lineup,skin,hair,acc,faces,lod,clips,video,before_after").split(","))
    steps = [("lineup", p.lineup), ("skin", p.skin_bodies), ("hair", p.hair_grid), ("acc", p.accessories),
             ("faces", p.faces), ("lod", p.lods), ("clips", p.clips), ("video", p.videos),
             ("before_after", p.before_after)]
    for key, fn in steps:
        if key in only:
            fn()
    return 0


def _atlas(kit: str):
    img = bpy.data.images.get("chr_kit_a_albedo.png") or bpy.data.images.load(os.path.join(kit, "chr_kit_a_albedo.png"))
    img.alpha_mode = "CHANNEL_PACKED"
    return img


if __name__ == "__main__":
    sys.exit(main())
