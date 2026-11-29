# SPDX-License-Identifier: MIT — EduWorld first-party clips (ADR-0102, ADR-0107); retargeted clips derive from the
# Kenney "Mini Characters" pack (CC0-1.0).
"""Clips of `anim_kid_a.glb` (F138; CHARACTER_SYSTEM §4.1, §4.2) on the `kid_base` rig.

- The ten clips of F068 rebuilt from the same recipe as `tools/art/character_anim.gd` (angles in degrees, Godot Euler
  YXZ in the bone's local axes: +X swings a limb forward, +Z raises the right arm / −Z the left arm, −X leans the
  chest or head forward; root squash & stretch keeps the volume). Bones of `kid_base` point up with roll 0, so the
  Blender bone axes (X, along-bone Y, Z) are the glTF/Godot axes (X, Y, Z) and the Godot quaternion
  `from_euler(YXZ) = qy·qx·qz` is used as is.
- Pack clips retargeted from the Kenney rig (world rotation deltas against the rest pose, the 180° turn and the
  arms-down rest of the kit removed): `fall`, `sit`, `interact`, `pick_up`, `nod`, `shake_head`; `land` is authored.

Every clip keys the same tracks (rotation of the 8 bones, location + scale of `root`, scale of `chest`) so the
AnimationTree blends without falling back to rest values; looping clips get a Cycles modifier (seamless tangents).
"""
from __future__ import annotations

import math
import os

import bpy
from mathutils import Matrix, Quaternion, Vector

FPS = 30
LOCOMOTION = ["idle", "walk", "run", "jump"]
EMOTES = ["wave", "celebrate", "clap", "dance", "thank", "apologize"]
SPECS = {
    "idle": [2.4, True], "walk": [0.8, True], "run": [0.5, True], "jump": [0.7, False],
    "wave": [1.8, False], "celebrate": [1.8, False], "clap": [1.5, False], "dance": [1.6, False],
    "thank": [1.4, False], "apologize": [1.8, False], "land": [0.3, False],
}
# pack action → kit clip, loop
RETARGET = {"fall": ("fall", True), "sit": ("sit", True), "interact-right": ("interact", False),
            "pick-up": ("pick_up", False), "emote-yes": ("nod", False), "emote-no": ("shake_head", False)}
BONES = ["root", "hips", "chest", "head", "arm_l", "arm_r", "leg_l", "leg_r"]
ROOT, HIPS, CHEST, HEAD, ARM_L, ARM_R, LEG_L, LEG_R = range(8)
KENNEY = {"root": "root", "torso": "chest", "head": "head", "arm-left": "arm_l", "arm-right": "arm_r",
          "leg-left": "leg_l", "leg-right": "leg_r"}


def squash(amount: float) -> Vector:
    y = 1.0 + amount
    xz = 1.0 / math.sqrt(max(y, 0.1))
    return Vector((xz, y, xz))


def quat_yxz(e: tuple[float, float, float]) -> Quaternion:
    x, y, z = (math.radians(a) for a in e)
    return Quaternion((0, 1, 0), y) @ Quaternion((1, 0, 0), x) @ Quaternion((0, 0, 1), z)


def _swing(l, a, b):
    return [[0.0, a], [l * 0.5, b], [l, a]]


def keys(clip: str, l: float) -> dict:
    """Port of character_anim.gd `_keys` (same numbers) + `land`."""
    c: dict = {}
    V = lambda x=0.0, y=0.0, z=0.0: (x, y, z)  # noqa: E731
    r = lambda b: f"rot_{b}"  # noqa: E731
    if clip == "idle":
        c["chest_breath"] = _swing(l, 0.0, 0.035)
        c["root_squash"] = _swing(l, 0.0, -0.012)
        c[r(HEAD)] = _swing(l, V(), V(-2, 0, 3))
        c[r(ARM_L)] = _swing(l, V(0, 0, -6), V(0, 0, -10))
        c[r(ARM_R)] = _swing(l, V(0, 0, 6), V(0, 0, 10))
    elif clip == "walk":
        c[r(LEG_L)] = _swing(l, V(28), V(-28))
        c[r(LEG_R)] = _swing(l, V(-28), V(28))
        c[r(ARM_L)] = _swing(l, V(-24, 0, -7), V(24, 0, -7))
        c[r(ARM_R)] = _swing(l, V(24, 0, 7), V(-24, 0, 7))
        c[r(CHEST)] = _swing(l, V(-3, 5, 0), V(-3, -5, 0))
        c[r(HIPS)] = _swing(l, V(0, -3, 0), V(0, 3, 0))
        c[r(HEAD)] = [[0.0, V(0, -2, 1)], [l * 0.5, V(0, 2, -1)], [l, V(0, -2, 1)]]
        c["root_pos"] = [[0.0, 0.0], [l * 0.25, 0.035], [l * 0.5, 0.0], [l * 0.75, 0.035], [l, 0.0]]
        c["root_squash"] = [[0.0, -0.03], [l * 0.25, 0.02], [l * 0.5, -0.03], [l * 0.75, 0.02], [l, -0.03]]
    elif clip == "run":
        c[r(LEG_L)] = _swing(l, V(48), V(-42))
        c[r(LEG_R)] = _swing(l, V(-42), V(48))
        c[r(ARM_L)] = _swing(l, V(-55, 0, -14), V(55, 0, -14))
        c[r(ARM_R)] = _swing(l, V(55, 0, 14), V(-55, 0, 14))
        c[r(CHEST)] = _swing(l, V(-12, 7, 0), V(-12, -7, 0))
        c[r(HEAD)] = _swing(l, V(7, -3, 0), V(7, 3, 0))
        c["root_pos"] = [[0.0, 0.0], [l * 0.25, 0.09], [l * 0.5, 0.0], [l * 0.75, 0.09], [l, 0.0]]
        c["root_squash"] = [[0.0, -0.1], [l * 0.25, 0.07], [l * 0.5, -0.1], [l * 0.75, 0.07], [l, -0.1]]
    elif clip == "jump":
        c["root_squash"] = [[0.0, 0.12], [l * 0.3, 0.0], [l * 0.6, -0.03], [l, 0.0]]
        c[r(LEG_L)] = [[0.0, V(10)], [l * 0.3, V(38)], [l, V(30)]]
        c[r(LEG_R)] = [[0.0, V(-12)], [l * 0.3, V(18)], [l, V(12)]]
        c[r(ARM_L)] = [[0.0, V(0, 0, -40)], [l * 0.3, V(10, 0, -110)], [l, V(0, 0, -85)]]
        c[r(ARM_R)] = [[0.0, V(0, 0, 40)], [l * 0.3, V(10, 0, 110)], [l, V(0, 0, 85)]]
        c[r(CHEST)] = [[0.0, V(5)], [l * 0.4, V(-5)], [l, V(-3)]]
        c[r(HEAD)] = [[0.0, V(8)], [l, V(2)]]
    elif clip == "land":  # authored for the Land state: squash on contact, knees and arms settle
        c["root_squash"] = [[0.0, 0.03], [0.07, -0.13], [0.18, 0.03], [l, 0.0]]
        c["root_pos"] = [[0.0, 0.0], [0.07, -0.05], [0.18, 0.0], [l, 0.0]]
        c[r(LEG_L)] = [[0.0, V(20)], [0.07, V(14, 0, -6)], [l, V()]]
        c[r(LEG_R)] = [[0.0, V(10)], [0.07, V(14, 0, 6)], [l, V()]]
        c[r(ARM_L)] = [[0.0, V(0, 0, -70)], [0.1, V(0, 0, -35)], [l, V(0, 0, -6)]]
        c[r(ARM_R)] = [[0.0, V(0, 0, 70)], [0.1, V(0, 0, 35)], [l, V(0, 0, 6)]]
        c[r(CHEST)] = [[0.0, V()], [0.08, V(-8)], [l, V()]]
        c[r(HEAD)] = [[0.0, V()], [0.1, V(6)], [l, V()]]
    elif clip == "wave":
        arm = [[0.0, V(0, 0, 8)], [0.25, V(0, -10, 132)]]
        for i in range(5):
            arm.append([0.45 + i * 0.22, V(0, -10, 105 if i % 2 == 0 else 132)])
        arm.append([l, V(0, 0, 8)])
        c[r(ARM_R)] = arm
        c[r(ARM_L)] = [[0.0, V(0, 0, -6)], [0.3, V(0, 0, -12)], [l, V(0, 0, -6)]]
        c[r(HEAD)] = [[0.0, V()], [0.3, V(0, -6, -9)], [l - 0.2, V(0, -6, -9)], [l, V()]]
        c[r(CHEST)] = [[0.0, V()], [0.3, V(0, -8, -3)], [l - 0.2, V(0, -8, -3)], [l, V()]]
        c["root_squash"] = [[0.0, 0.0], [0.12, -0.04], [0.3, 0.03], [0.5, 0.0], [l, 0.0]]
    elif clip == "celebrate":
        c[r(ARM_L)] = [[0.0, V(0, 0, -8)], [0.2, V(0, 0, -130)], [0.6, V(0, 0, -115)], [1.1, V(0, 0, -130)],
                       [1.5, V(0, 0, -120)], [l, V(0, 0, -8)]]
        c[r(ARM_R)] = [[0.0, V(0, 0, 8)], [0.2, V(0, 0, 130)], [0.6, V(0, 0, 115)], [1.1, V(0, 0, 130)],
                       [1.5, V(0, 0, 120)], [l, V(0, 0, 8)]]
        c["root_pos"] = [[0.0, 0.0], [0.15, 0.0], [0.4, 0.22], [0.65, 0.0], [0.9, 0.22], [1.15, 0.0], [l, 0.0]]
        c["root_squash"] = [[0.0, 0.0], [0.15, -0.14], [0.4, 0.1], [0.65, -0.14], [0.9, 0.1], [1.15, -0.12],
                            [1.35, 0.0], [l, 0.0]]
        c[r(LEG_L)] = [[0.0, V()], [0.4, V(25, 0, -6)], [0.65, V()], [0.9, V(25, 0, -6)], [1.15, V()], [l, V()]]
        c[r(LEG_R)] = [[0.0, V()], [0.4, V(25, 0, 6)], [0.65, V()], [0.9, V(25, 0, 6)], [1.15, V()], [l, V()]]
        c[r(HEAD)] = [[0.0, V()], [0.4, V(10)], [1.2, V(10)], [l, V()]]
    elif clip == "clap":
        left = [[0.0, V(0, 0, -6)], [0.2, V(65, 0, 4)]]
        right = [[0.0, V(0, 0, 6)], [0.2, V(65, 0, -4)]]
        for i in range(8):
            closed = i % 2 == 0
            left.append([0.32 + i * 0.12, V(65, 0, 24 if closed else 4)])
            right.append([0.32 + i * 0.12, V(65, 0, -24 if closed else -4)])
        left.append([l, V(0, 0, -6)])
        right.append([l, V(0, 0, 6)])
        c[r(ARM_L)], c[r(ARM_R)] = left, right
        c["root_squash"] = [[0.0, 0.0], [0.32, -0.03], [0.56, 0.0], [0.8, -0.03], [1.04, 0.0], [l, 0.0]]
        c[r(HEAD)] = [[0.0, V()], [0.4, V(-6, 0, 4)], [0.9, V(-6, 0, -4)], [l, V()]]
    elif clip == "dance":
        hips, chest, arm_l, arm_r, pos, sq = [], [], [], [], [], []
        for i in range(5):
            t = l * i / 4.0
            s = 1.0 if i % 2 == 0 else -1.0
            hips.append([t, V(0, 0, 10 * s) if i < 4 else V()])
            chest.append([t, V(0, 0, -8 * s) if i < 4 else V()])
            arm_l.append([t, V(0, 0, -115 if s > 0 else -30) if i < 4 else V(0, 0, -6)])
            arm_r.append([t, V(0, 0, 30 if s > 0 else 110) if i < 4 else V(0, 0, 6)])
            pos.append([t, 0.0])
            sq.append([t, -0.06 if i < 4 else 0.0])
            if i < 4:
                pos.append([t + l / 8.0, 0.06])
                sq.append([t + l / 8.0, 0.05])
        c[r(HIPS)], c[r(CHEST)], c[r(ARM_L)], c[r(ARM_R)] = hips, chest, arm_l, arm_r
        c["root_pos"], c["root_squash"] = sorted(pos), sorted(sq)
    elif clip == "thank":
        c[r(CHEST)] = [[0.0, V()], [0.45, V(-28)], [0.9, V(-28)], [l, V()]]
        c[r(HEAD)] = [[0.0, V()], [0.45, V(-10)], [0.9, V(-10)], [l, V()]]
        c[r(ARM_L)] = [[0.0, V(0, 0, -6)], [0.45, V(18, 0, 10)], [0.9, V(18, 0, 10)], [l, V(0, 0, -6)]]
        c[r(ARM_R)] = [[0.0, V(0, 0, 6)], [0.45, V(18, 0, -10)], [0.9, V(18, 0, -10)], [l, V(0, 0, 6)]]
    elif clip == "apologize":
        c[r(CHEST)] = [[0.0, V()], [0.5, V(-36)], [1.3, V(-36)], [l, V()]]
        c[r(HEAD)] = [[0.0, V()], [0.5, V(-20)], [1.3, V(-20)], [l, V()]]
        c[r(ARM_L)] = [[0.0, V(0, 0, -6)], [0.5, V(22, 0, 14)], [1.3, V(22, 0, 14)], [l, V(0, 0, -6)]]
        c[r(ARM_R)] = [[0.0, V(0, 0, 6)], [0.5, V(22, 0, -14)], [1.3, V(22, 0, -14)], [l, V(0, 0, 6)]]
        c["root_squash"] = [[0.0, 0.0], [0.5, -0.04], [1.3, -0.04], [l, 0.0]]
    return c


# ---------------------------------------------------------------------- Blender plumbing

def anchor_mesh(rig):
    """glTF needs a skinned mesh for Godot to build a Skeleton3D: a 1 cm triangle on `root`."""
    me = bpy.data.meshes.new("anim_anchor")
    me.from_pydata([(0, 0, 0), (0.01, 0, 0), (0, 0, 0.01)], [], [(0, 1, 2)])
    obj = bpy.data.objects.new("anim_anchor", me)
    bpy.context.scene.collection.objects.link(obj)
    for b in BONES:
        g = obj.vertex_groups.new(name=b)
        if b == "root":
            g.add([0, 1, 2], 1.0, "REPLACE")
    return obj


def _fcurves(act):
    try:
        return list(act.fcurves)
    except AttributeError:  # layered actions only
        out = []
        for layer in act.layers:
            for strip in layer.strips:
                for slot in act.slots:
                    bag = strip.channelbag(slot)
                    if bag:
                        out += list(bag.fcurves)
        return out


def _new_action(rig, name: str, loop: bool):
    act = bpy.data.actions.new(name)
    act["loop"] = 1 if loop else 0
    act.use_fake_user = True
    rig.animation_data_create()
    rig.animation_data.action = act
    for pb in rig.pose.bones:
        pb.rotation_mode = "QUATERNION"
        pb.matrix_basis = Matrix.Identity(4)
    return act


def _finish(rig, act, loop: bool) -> None:
    for fc in _fcurves(act):
        for kp in fc.keyframe_points:
            kp.interpolation = "BEZIER"
            kp.handle_left_type = kp.handle_right_type = "AUTO_CLAMPED"
        if loop:
            fc.modifiers.new("CYCLES")
        fc.update()
    act.frame_range = (0.0, max(1.0, max((kp.co.x for fc in _fcurves(act) for kp in fc.keyframe_points), default=1)))
    act.use_frame_range = True
    rig.animation_data.action = None


def _key(rig, bone: str, path: str, value, frame: float) -> None:
    pb = rig.pose.bones[bone]
    setattr(pb, path, value)
    pb.keyframe_insert(path, frame=frame, group=bone)


def build_recipe_clip(rig, name: str) -> dict:
    length, loop = SPECS[name]
    c = keys(name, length)
    act = _new_action(rig, name, loop)
    for i, b in enumerate(BONES):
        for t, e in c.get(f"rot_{i}", [[0.0, (0.0, 0.0, 0.0)]]):
            _key(rig, b, "rotation_quaternion", quat_yxz(e), t * FPS)
    for t, y in c.get("root_pos", [[0.0, 0.0]]):
        _key(rig, "root", "location", Vector((0.0, y, 0.0)), t * FPS)
    for t, a in c.get("root_squash", [[0.0, 0.0]]):
        _key(rig, "root", "scale", squash(a), t * FPS)
    for t, a in c.get("chest_breath", [[0.0, 0.0]]):
        _key(rig, "chest", "scale", squash(a), t * FPS)
    _finish(rig, act, loop)
    return {"length": length, "loop": loop, "sources": []}


def retarget(build, rig) -> dict:
    """Pack clips → kid_base (see module doc)."""
    import eduworld_blender as eb  # noqa: PLC0415
    src_name = build.r["head"]["source"]
    path = os.path.join(build.src, build.r["source_dir"], src_name + ".glb")
    objs = eb.safe_import(path)
    for a in list(bpy.data.actions):  # pack clips must never be exported under a kit name
        a.name = "pack_" + a.name
    karm = next(o for o in objs if o.type == "ARMATURE")
    arm_rest = build.arm_deltas(karm, "pack_" + build.r["rest_pose_action"])
    M = Matrix.Diagonal((-1.0, -1.0, 1.0)).to_4x4()
    Minv = M.inverted()
    a_inv = {KENNEY[k]: (M @ v @ Minv).to_quaternion().inverted() for k, v in arm_rest.items()}
    rest_w = {b.name: (karm.matrix_world @ b.matrix_local) for b in karm.data.bones}
    O = rig.data.bones["root"].matrix_local.to_quaternion()  # every kit bone has this rest orientation
    Oinv = O.inverted()
    s = build.s
    out = {}
    scene = bpy.context.scene
    for kname, (clip, loop) in RETARGET.items():
        kact = bpy.data.actions.get("pack_" + kname)
        if kact is None:
            raise KeyError(f"pack clip {kname} missing")
        for pb in karm.pose.bones:  # a bone the clip does not key must not keep the previous clip's pose
            pb.matrix_basis = Matrix.Identity(4)
        ad = karm.animation_data or karm.animation_data_create()
        ad.action = kact
        if hasattr(ad, "action_slot") and ad.action_slot is None and len(kact.slots):
            ad.action_slot = kact.slots[0]
        f0, f1 = int(round(kact.frame_range[0])), int(round(kact.frame_range[1]))
        frames = []
        for f in range(f0, f1 + 1):
            scene.frame_set(f)
            bpy.context.view_layer.update()
            d, loc = {}, {}
            for kb, ours in KENNEY.items():
                pb = karm.pose.bones[kb]
                w = karm.matrix_world @ pb.matrix
                delta = (w.to_quaternion() @ rest_w[kb].to_quaternion().inverted())
                d[ours] = (M @ delta.to_matrix().to_4x4() @ Minv).to_quaternion()
                loc[ours] = M @ (w.translation - rest_w[kb].translation) * s
            for arm in ("arm_l", "arm_r"):
                d[arm] = d[arm] @ a_inv[arm]
            d["hips"] = d["root"]
            frames.append((f - f0, d, loc))
        ad.action = None
        act = _new_action(rig, clip, loop)
        parent = {"root": None, "hips": "root", "chest": "hips", "head": "chest", "arm_l": "chest", "arm_r": "chest",
                  "leg_l": "hips", "leg_r": "hips"}
        for f, d, loc in frames:
            for b in BONES:
                p = parent[b]
                world = d[b]
                rel = (d[p].inverted() @ world) if p else world
                _key(rig, b, "rotation_quaternion", Oinv @ rel @ O, f)
            rl = loc["root"]
            _key(rig, "root", "location", Vector((rl.x, rl.z, -rl.y)), f)
            _key(rig, "root", "scale", Vector((1, 1, 1)), f)
            _key(rig, "chest", "scale", Vector((1, 1, 1)), f)
        _finish(rig, act, loop)
        out[clip] = {"length": (f1 - f0) / float(scene.render.fps), "loop": loop,
                     "sources": [src_name], "pack_clip": kname}
    for o in objs:
        data = o.data
        bpy.data.objects.remove(o)
        if isinstance(data, bpy.types.Mesh):
            bpy.data.meshes.remove(data)
        elif isinstance(data, bpy.types.Armature):
            bpy.data.armatures.remove(data)
    for name in [a.name for a in bpy.data.actions if a.name.startswith("pack_")]:
        bpy.data.actions.remove(bpy.data.actions[name])
    return out


def build_all(build, rig) -> dict:
    clips = retarget(build, rig)  # first: the pack's own action names must not collide with the kit's
    for name in LOCOMOTION + EMOTES + ["land"]:
        clips[name] = build_recipe_clip(rig, name)
    for pb in rig.pose.bones:
        pb.matrix_basis = Matrix.Identity(4)
    return clips
