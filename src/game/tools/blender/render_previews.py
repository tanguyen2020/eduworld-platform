# SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0102, ADR-0107).
"""Preview images of the F138 character kit for owner review (ADR-0107 §7; F138-AC-17).

    blender --background --factory-startup --disable-autoexec --python-exit-code 1 \
        --python src/game/tools/blender/render_previews.py -- [--kit=<dir of the .glb>] [--out=<screenshots dir>] \
        [--only=lineup,skin,hair,acc,faces,lod,clips,video]

EEVEE with a fixed camera, light and background; the preview material imitates the in-game cel shader: atlas colour
× tint mask (skin tone / hair colour tokens), three light bands, ink outline (inverted hull). Writes PNG contact
sheets and MP4 videos (turntable, clip reel) into specs/138-textured-characters/screenshots/.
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
CLIPS = ["idle", "walk", "run", "jump", "fall", "land", "sit", "interact", "pick_up", "wave", "celebrate", "clap",
         "dance", "thank", "apologize", "nod", "shake_head"]


class Previews:
    def __init__(self, kit: str, out: str) -> None:
        self.kit, self.out = kit, out
        self.tok = eb.Tokens()
        self.tmp = os.path.join(HERE, ".build", "tiles")
        os.makedirs(self.tmp, exist_ok=True)
        os.makedirs(out, exist_ok=True)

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
               expr="neutral", accs=(), body="kid_a", lod=0, yaw=0.0):
        parts = ["chr_body_kid_a", f"chr_face_{expr}_a", f"chr_hair_{hair}_a", f"chr_outfit_{outfit}_a"]
        parts += [f"chr_acc_{a}_a" for a in accs]
        skin = self.material("skin", self.tok.rgb8(f"avatar.skin_tone.{tone}"))
        hairm = self.material("hair", self.tok.rgb8(f"avatar.hair_color.{hair_col}"))
        cloth = self.material("cloth", None)
        ink = self.material("ink", None, outline=True)
        rig = None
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
        self.render(os.path.join(self.out, "chr_lineup_outfits.png"))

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
        self.render(os.path.join(self.out, "chr_skin_tones_body_types.png"))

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
        self.render(os.path.join(self.out, "chr_hair_styles_colors.png"))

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
        self.render(os.path.join(self.out, "chr_accessories.png"))

    def faces(self) -> None:
        self.scene(1920, 640)
        for i, e in enumerate(EXPRS):
            x = (2 - i) * 0.95
            rig = self.avatar(Vector((x, 0, 0)), "casual", HAIRS[i], TONES[i], HAIR_COLS[i], expr=e)
            self.clip(rig, "idle")
            self.label(e, Vector((x, 0.6, 0.45)), 0.1)
        bpy.context.scene.frame_set(1)
        self.camera(Vector((0, 0, 0.95)), 6, 0.2, yaw_deg=0, ortho=5.0)
        self.render(os.path.join(self.out, "chr_expressions.png"))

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
        self.render(os.path.join(self.out, "chr_lods.png"))

    def clips(self) -> None:
        """Rows = clips, columns = 6 evenly spaced frames; each tile rendered alone then composed."""
        tw, th, ncol = 220, 260, 6
        sheet = np.zeros((th * len(CLIPS), tw * ncol, 4), dtype=np.float32)
        self.scene(tw, th)
        rig = self.avatar(Vector((0, 0, 0)), "star", "braids", "tone_02", "hair_col_03")
        self.camera(Vector((0, 0, 0.66)), 2.7, 0.35, yaw_deg=-35, lens=50)
        self.label("x", Vector((0, 0, 1.38)), 0.1)
        lbl = bpy.data.objects["lbl"]
        cam = bpy.context.scene.camera
        lbl.rotation_euler = cam.rotation_euler
        for r, name in enumerate(CLIPS):
            lbl.data.body = name
            f0, f1 = self.clip(rig, name)
            for c in range(ncol):
                f = f0 + round((f1 - f0) * c / (ncol - 1))
                bpy.context.scene.frame_set(f)
                tile = os.path.join(self.tmp, f"clip_{name}_{c}.png")
                self.render(tile)
                img = bpy.data.images.load(tile)
                px = np.array(img.pixels[:], dtype=np.float32).reshape(th, tw, 4)[::-1]
                bpy.data.images.remove(img)
                sheet[r * th:(r + 1) * th, c * tw:(c + 1) * tw] = px
        rgba = (np.clip(sheet, 0, 1) * 255 + 0.5).astype(np.uint8)
        rgba[..., 3] = 255
        eb.write_png_rgba(os.path.join(self.out, "chr_clips_contact_sheet.png"), sheet.shape[1], sheet.shape[0],
                          rgba.tobytes())

    def videos(self) -> None:
        # turntable: idle, 360° in 4 s
        self.scene(720, 720)
        rig = self.avatar(Vector((0, 0, 0)), "explorer", "ponytail", "tone_04", "hair_col_02", accs=("backpack_owl",))
        f0, f1 = self.clip(rig, "idle")
        sc = bpy.context.scene
        sc.frame_start, sc.frame_end = 1, 120
        rig.rotation_euler = Euler((0, 0, 0))
        rig.keyframe_insert("rotation_euler", frame=1)
        rig.rotation_euler = Euler((0, 0, math.radians(360)))
        rig.keyframe_insert("rotation_euler", frame=121)
        self.camera(Vector((0, 0, 0.65)), 4.2, 0.55, yaw_deg=0, lens=50)
        self._mp4(os.path.join(self.out, "chr_turntable.mp4"))
        # clip reel: every clip back to back, two loops for looping clips
        self.scene(480, 480)
        rig = self.avatar(Vector((0, 0, 0)), "sport", "spiky", "tone_05", "hair_col_06")
        ad = rig.animation_data_create()
        track = ad.nla_tracks.new()
        frame = 1
        for name in CLIPS:
            f0, f1 = self.clip(rig, name)
            act = ad.action
            ad.action = None
            loops = 1
            strip = track.strips.new(name, frame, act)
            strip.repeat = loops
            strip.blend_in = strip.blend_out = 0.0
            frame = int(strip.frame_end) + 8
        sc = bpy.context.scene
        sc.frame_start, sc.frame_end = 1, frame
        self.camera(Vector((0, 0, 0.62)), 4.2, 0.5, yaw_deg=-30, lens=50)
        self._mp4(os.path.join(self.out, "chr_clips_reel.mp4"))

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


def main() -> int:
    flags = eb.parse_flags(eb.script_args())
    p = Previews(flags.get("kit", KIT), flags.get("out", OUT))
    only = set(flags.get("only", "lineup,skin,hair,acc,faces,lod,clips,video").split(","))
    steps = [("lineup", p.lineup), ("skin", p.skin_bodies), ("hair", p.hair_grid), ("acc", p.accessories),
             ("faces", p.faces), ("lod", p.lods), ("clips", p.clips), ("video", p.videos)]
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
