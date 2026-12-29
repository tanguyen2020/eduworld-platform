# SPDX-License-Identifier: MIT — EduWorld first-party clips (ADR-0102, ADR-0107).
"""Clips of `anim_kid_a.glb` (F138; CHARACTER_SYSTEM §4.1, §4.2) on the `kid_base` rig — the animation set of the
owner decision 2026-11-29 ("new animation set, as close as possible to Chibi anime cartoon 3D").

Every clip is authored here (no pack clip is retargeted any more): poses are key curves (monotone cubic, so no
unwanted overshoot; overshoot/settle keys are written on purpose for anticipation and follow-through), sampled every
frame (30 fps), then post-processed:

- ground solver: forward kinematics of the 8 bones (rest = the kit rest pose, arms relaxed down) finds the lowest
  sole point and moves `root` up/down so the planted foot touches the ground exactly (no floating, no sinking) — for
  every grounded frame of every clip, including dance, bows and squash & stretch;
- locomotion: `walk` and `run` are solved for no foot sliding at the in-game speeds `walk_speed` / `run_speed` read
  from CONFIG_DEFAULTS (R33): the planted (rigid, knee-less) leg pivots over heel then toe with dθ/dt = −v / D(θ),
  D = depth of the lowest sole point under the hip; swing legs follow a C¹ Hermite curve; the pelvis rolls to lift
  the swing foot. Each locomotion clip stores `ground_speed` (m/s at time scale 1) in its glTF extras;
- squash & stretch keeps the volume (x·y·z = 1), loops end on their first frame, every clip keys the same tracks
  (rotation of the 8 bones, location + scale of `root`, scale of `chest`) so the AnimationTree blends cleanly.

Angles are degrees, Euler YXZ of Godot in the bone's local axes (bones point up, roll 0, rest rotation identity):
+X swings a limb forward (and tips the head/chest back), +Z raises the right arm sideways (−Z the left one), +Y turns
left. A clip may carry `face` extras ("t expression|t expression…"): the expression timeline the client applies with
`AvatarBuilder.set_expression()` (blink in idle, happy in cheers, trying while thinking).
"""
from __future__ import annotations

import math
import os
import re

import bpy
from mathutils import Matrix, Quaternion, Vector

FPS = 30
BONES = ["root", "hips", "chest", "head", "arm_l", "arm_r", "leg_l", "leg_r"]
PARENT = {"root": None, "hips": "root", "chest": "hips", "head": "chest", "arm_l": "chest", "arm_r": "chest",
          "leg_l": "hips", "leg_r": "hips"}
# bone axes (X, Y = along the bone = up, Z = back) → Blender world axes (X = character's right, Y = front, Z = up)
B = Matrix(((1.0, 0.0, 0.0), (0.0, 0.0, -1.0), (0.0, 1.0, 0.0)))
BT = B.transposed()


# ---------------------------------------------------------------------- curves

def _pchip_slopes(ts, ys):
    n = len(ts)
    h = [ts[i + 1] - ts[i] for i in range(n - 1)]
    d = [(ys[i + 1] - ys[i]) / h[i] if h[i] > 0 else 0.0 for i in range(n - 1)]
    m = [0.0] * n
    for i in range(1, n - 1):
        if d[i - 1] * d[i] > 0:
            w1, w2 = 2 * h[i] + h[i - 1], h[i] + 2 * h[i - 1]
            m[i] = (w1 + w2) / (w1 / d[i - 1] + w2 / d[i])
    return m


def curve(keys, t: float):
    """Monotone cubic through keys [(time, value | tuple)], eased in and out at the ends, held outside the range."""
    ts = [k[0] for k in keys]
    vals = [k[1] for k in keys]
    if t <= ts[0]:
        return vals[0]
    if t >= ts[-1]:
        return vals[-1]
    i = max(j for j in range(len(ts) - 1) if ts[j] <= t)
    scalar = not isinstance(vals[0], (tuple, list))
    comps = [[v] if scalar else list(v) for v in vals]
    out = []
    for c in range(len(comps[0])):
        ys = [v[c] for v in comps]
        m = _pchip_slopes(ts, ys)
        h = ts[i + 1] - ts[i]
        s = (t - ts[i]) / h
        h00, h10, h01, h11 = 2 * s**3 - 3 * s**2 + 1, s**3 - 2 * s**2 + s, -2 * s**3 + 3 * s**2, s**3 - s**2
        out.append(h00 * ys[i] + h10 * h * m[i] + h01 * ys[i + 1] + h11 * h * m[i + 1])
    return out[0] if scalar else tuple(out)


def wave(t: float, period: float, phase: float = 0.0) -> float:
    return math.sin(2 * math.pi * (t / period + phase))


def squash(amount: float) -> Vector:
    """Root/chest scale in bone axes (Y = up) keeping the volume: y = 1 + a, x = z = 1/√y."""
    y = 1.0 + amount
    xz = 1.0 / math.sqrt(max(y, 0.1))
    return Vector((xz, y, xz))


def q(e) -> Quaternion:
    """Godot Euler YXZ (degrees, bone axes) → quaternion qy·qx·qz."""
    x, y, z = (math.radians(a) for a in e)
    return Quaternion((0, 1, 0), y) @ Quaternion((1, 0, 0), x) @ Quaternion((0, 0, 1), z)


# ---------------------------------------------------------------------- pose + kinematics

class Pose:
    def __init__(self) -> None:
        self.rot = {b: Quaternion() for b in BONES}
        self.lift = 0.0          # authored height above the ground solution (hops), metres
        self.offset = Vector()   # root offset in bone axes (x, up, back) when not grounded (air, seat)
        self.root_sq = 0.0
        self.chest_sq = 0.0
        self.grounded = True
        self.support = None      # locomotion: planted leg ("leg_l" / "leg_r") or "air" (flight)

    def e(self, bone: str, x=0.0, y=0.0, z=0.0) -> "Pose":
        self.rot[bone] = q((x, y, z)) @ self.rot[bone]
        return self


class Kin:
    """Forward kinematics of kid_base in Blender world space (rest = kit rest pose)."""

    def __init__(self, rig_pos: dict[str, Vector], feet: dict) -> None:
        self.head = rig_pos
        self.soles = {}
        for leg in ("leg_l", "leg_r"):
            p = rig_pos[leg]
            if feet.get("points"):  # the real rounded sole of the kit shoe (left; mirrored for the right foot)
                sx = 1.0 if (p.x < 0) == (rig_pos["leg_l"].x < 0) else -1.0
                self.soles[leg] = [Vector((p.x + sx * x, p.y + y, z)) for x, y, z in feet["points"]]
            else:
                self.soles[leg] = [Vector((p.x + dx, p.y + dy, 0.0))
                                   for dx in (-feet["half_w"], feet["half_w"]) for dy in (feet["toe"], -feet["heel"])]

    def world(self, pose: Pose, root_loc: Vector) -> dict[str, Matrix]:
        out = {}
        for b in BONES:
            r = (B @ pose.rot[b].to_matrix() @ BT).to_4x4()
            if b == "root":
                s = squash(pose.root_sq)
                out[b] = Matrix.Translation(B @ root_loc) @ r @ Matrix.Diagonal((s.x, s.z, s.y, 1.0))
            else:
                p = PARENT[b]
                out[b] = out[p] @ Matrix.Translation(self.head[b] - self.head[p]) @ r
        return out

    def sole_points(self, pose: Pose, root_loc: Vector) -> dict[str, list[Vector]]:
        w = self.world(pose, root_loc)
        return {leg: [w[leg] @ (pt - self.head[leg]) for pt in pts] for leg, pts in self.soles.items()}

    def ground(self, pose: Pose, leg: str | None = None) -> float:
        """Root height so the lowest sole point (of `leg`, or of both feet) touches the ground."""
        pts = self.sole_points(pose, Vector())
        return -min(p.z for name, ps in pts.items() if leg in (None, name) for p in ps)


def leg_depth(theta: float, feet: dict) -> float:
    """Depth of the lowest sole point under the hip joint for a leg pitched by theta (rad, + = forward)."""
    h = feet["hip"]
    if feet.get("points"):
        c, s = math.cos(theta), math.sin(theta)
        return max(-(y * s + (z - h) * c) for _x, y, z in feet["points"])
    if theta >= 0:
        return h * math.cos(theta) + feet["heel"] * math.sin(theta)
    return h * math.cos(theta) + feet["toe"] * math.sin(-theta)


class Gait:
    """No-slip leg pitch of a knee-less leg. Stance: from +θa (heel strike) to −θb (toe-off) with dθ/dt = −v/D(θ)
    in duty·T seconds (θa = θb · front_ratio). Swing: Hermite from −θb to +θa that leaves the ground with a quick
    forward flick (the long chibi toe must not drag) and settles before the heel strike."""

    def __init__(self, speed: float, period: float, duty: float, feet: dict, front_ratio: float = 1.0,
                 flick: float = 1.5) -> None:
        self.v, self.T, self.duty, self.feet = speed, period, duty, feet
        self.front_ratio, self.flick = front_ratio, flick
        target = speed * duty * period
        lo, hi = 0.01, 1.2
        for _ in range(60):  # back angle θb whose stance sweep ∫D dθ over [−θb, θa(θb)] is v·duty·T
            mid = (lo + hi) / 2
            if self._sweep(mid) < target:
                lo = mid
            else:
                hi = mid
        self.theta_b = (lo + hi) / 2
        self.theta_a = self._front(self.theta_b)
        self.table = [(0.0, self.theta_a)]
        n = 600
        tau = 0.0
        step = (self.theta_a + self.theta_b) / n
        for i in range(n):
            a = self.theta_a - (i + 0.5) * step
            tau += leg_depth(a, feet) / speed * step
            self.table.append((tau, self.theta_a - (i + 1) * step))
        self.ts = tau

    def _front(self, theta_b: float) -> float:
        return theta_b * self.front_ratio

    def _sweep(self, theta_b: float, n: int = 300) -> float:
        a = self._front(theta_b)
        step = (a + theta_b) / n
        return sum(leg_depth(a - (i + 0.5) * step, self.feet) * step for i in range(n))

    def stance(self, tau: float) -> float:
        tb = self.table
        for i in range(len(tb) - 1):
            if tb[i + 1][0] >= tau:
                f = (tau - tb[i][0]) / max(tb[i + 1][0] - tb[i][0], 1e-9)
                return tb[i][1] + (tb[i + 1][1] - tb[i][1]) * f
        return tb[-1][1]

    def pitch(self, phase: float) -> float:
        """Leg pitch (rad) at cycle phase 0..1 (0 = heel strike)."""
        tau = (phase % 1.0) * self.T
        if tau <= self.ts:
            return self.stance(tau)
        s = (tau - self.ts) / (self.T - self.ts)
        span = self.theta_a + self.theta_b
        m0 = self.flick * span
        return -self.theta_b + (s**3 - 2 * s**2 + s) * m0 + (-2 * s**3 + 3 * s**2) * span

    def support(self, phase: float) -> bool:
        return (phase % 1.0) * self.T <= self.ts

    def swing_amount(self, phase: float) -> float:
        """0 in stance, a bell 0 → 1 → 0 over the swing."""
        tau = (phase % 1.0) * self.T
        if tau <= self.ts:
            return 0.0
        return math.sin(math.pi * (tau - self.ts) / (self.T - self.ts))


def config_speeds() -> tuple[float, float]:
    """`walk_speed` / `run_speed` from docs/00-overview/CONFIG_DEFAULTS.md (owner document, R33)."""
    import eduworld_blender as eb  # noqa: PLC0415
    path = os.path.join(eb.repo_root(), "docs", "00-overview", "CONFIG_DEFAULTS.md")
    with open(path, encoding="utf-8") as f:
        for line in f:
            if line.startswith("| `walk_speed` / `run_speed` |"):
                nums = [float(x.replace(",", ".")) for x in re.findall(r"\d+(?:,\d+)?", line.split("|")[2])]
                return nums[0], nums[1]
    raise KeyError("CONFIG_DEFAULTS has no walk_speed / run_speed row")


# ---------------------------------------------------------------------- clips

class Clips:
    def __init__(self, cfg: dict, feet: dict, speeds: tuple[float, float]) -> None:
        self.cfg = cfg
        w, r = cfg["walk"], cfg["run"]
        self.walk_gait = Gait(speeds[0], w["period_s"], w["duty"], feet, w["front_ratio"], w["flick"])
        self.run_gait = Gait(speeds[1], r["period_s"], r["duty"], feet, r["front_ratio"], r["flick"])

    def idle(self, t, L):
        p = Pose()
        b = wave(t, L, -0.25) * 0.5 + 0.5  # 0 → 1 → 0, inhale at mid-clip
        sway = wave(t, L)
        p.chest_sq = 0.03 * b
        p.root_sq = -0.008 * b
        p.e("hips", 0, 0, 1.5 * sway).e("chest", -1.0 * b, 0, -1.2 * sway)
        p.e("head", 1.5 * b - 1.0, 2.0 * wave(t, L, 0.1), 2.5 * sway)
        p.e("arm_l", 2.0 * wave(t, L, 0.05), 0, -(2.0 + 2.5 * b)).e("arm_r", 2.0 * wave(t, L, 0.55), 0, 2.0 + 2.5 * b)
        p.e("leg_l", 0, 0, -1.5 * sway).e("leg_r", 0, 0, -1.5 * sway)
        return p

    def _locomotion(self, t, gait: Gait, k: dict):
        p = Pose()
        ph = t / gait.T
        th_l, th_r = gait.pitch(ph), gait.pitch(ph + 0.5)
        sw_l, sw_r = gait.swing_amount(ph), gait.swing_amount(ph + 0.5)
        roll = k["pelvis_roll"] * (sw_r - sw_l)  # +Z roll lifts the right hip: the swinging side goes up
        c2 = math.cos(4 * math.pi * ph)
        s1 = math.sin(2 * math.pi * ph)
        p.e("hips", k["hips_pitch"], k["hips_yaw"] * s1, roll)
        for leg, th in (("leg_l", th_l), ("leg_r", th_r)):
            p.rot[leg] = Quaternion((0, 0, 1), -math.radians(roll)) @ Quaternion((1, 0, 0), th)
        lean = k["lean"]
        p.e("chest", -lean + k["chest_bob"] * c2, -k["chest_yaw"] * s1, -roll * 0.6)
        p.e("head", lean * 0.6 - k["chest_bob"] * 0.6 * c2, k["chest_yaw"] * 0.6 * s1, roll * 0.3)
        a = k["arm_swing"] * math.sin(2 * math.pi * ph + math.radians(k["arm_lag_deg"]))
        p.e("arm_l", -a, 0, -k["arm_out"]).e("arm_r", a, 0, k["arm_out"])
        p.root_sq = k["squash"] * math.cos(4 * math.pi * (ph - k["squash_phase"]))
        bump = 0.0  # flight: both feet up between the two stances
        for start in (0.0, 0.5):
            span = 0.5 - gait.duty
            x = (ph - start - gait.duty) % 1.0
            if span > 0 and x < span:
                s = x / span
                bump = max(bump, k["flight_lift"] * 4 * s * (1 - s))
        p.lift = bump
        p.support = "leg_l" if gait.support(ph) else "leg_r" if gait.support(ph + 0.5) else "air"
        return p

    def walk(self, t, L):
        return self._locomotion(t, self.walk_gait, self.cfg["walk"])

    def run(self, t, L):
        return self._locomotion(t, self.run_gait, self.cfg["run"])

    def jump(self, t, L):
        # anticipation crouch → push-off stretch → rising with tucked legs and arms up (ends in the `fall` air pose)
        p = Pose()
        p.root_sq = curve([(0, 0.0), (0.12, -0.14), (0.2, 0.14), (0.32, 0.05), (L, 0.04)], t)
        p.e("chest", curve([(0, 0.0), (0.12, -12.0), (0.2, 6.0), (L, 4.0)], t))
        p.e("head", curve([(0, 0.0), (0.12, 8.0), (0.2, -6.0), (L, 6.0)], t))
        arm = curve([(0, (0.0, 2.0)), (0.12, (-35.0, 10.0)), (0.22, (20.0, 105.0)), (L, (10.0, 92.0))], t)
        p.e("arm_l", arm[0], 0, -arm[1]).e("arm_r", arm[0], 0, arm[1])
        p.e("leg_l", curve([(0, 0.0), (0.12, 6.0), (0.22, -8.0), (L, 30.0)], t), 0, curve([(0.22, 0.0), (L, -3.0)], t))
        p.e("leg_r", curve([(0, 0.0), (0.12, 6.0), (0.22, -12.0), (L, 10.0)], t), 0, curve([(0.22, 0.0), (L, 3.0)], t))
        p.grounded = t <= 0.2
        if not p.grounded:
            p.offset = Vector((0, curve([(0.2, 0.02), (L, 0.06)], t), 0))
        return p

    def fall(self, t, L):
        p = Pose()
        p.grounded = False
        p.offset = Vector((0, 0.06, 0))
        p.root_sq = 0.04 + 0.015 * wave(t, L)
        p.e("chest", 4 + 2 * wave(t, L)).e("head", 6 + 3 * wave(t, L, 0.1), 0, 2 * wave(t, L / 2))
        p.e("arm_l", 10 + 8 * wave(t, L, 0.25), 0, -(95 + 14 * wave(t, L / 2)))
        p.e("arm_r", 10 + 8 * wave(t, L, 0.75), 0, 95 + 14 * wave(t, L / 2, 0.5))
        p.e("leg_l", 30 + 8 * wave(t, L), 0, -3).e("leg_r", 10 - 8 * wave(t, L), 0, 3)
        return p

    def land(self, t, L):
        p = Pose()
        p.root_sq = curve([(0, 0.04), (0.06, -0.18), (0.16, 0.06), (0.26, -0.02), (L, 0.0)], t)
        p.e("chest", curve([(0, 4.0), (0.07, -14.0), (0.2, 3.0), (L, 0.0)], t))
        p.e("head", curve([(0, 6.0), (0.08, 10.0), (0.22, -3.0), (L, 0.0)], t))
        arm = curve([(0, (10.0, 95.0)), (0.08, (-15.0, 45.0)), (0.22, (5.0, 6.0)), (L, (0.0, 2.0))], t)
        p.e("arm_l", arm[0], 0, -arm[1]).e("arm_r", arm[0], 0, arm[1])
        p.e("leg_l", curve([(0, 20.0), (0.06, 6.0), (0.14, 0.0), (L, 0.0)], t), 0, curve([(0, 0.0), (0.06, -4.0), (L, 0.0)], t))
        p.e("leg_r", curve([(0, 8.0), (0.06, -4.0), (0.14, 0.0), (L, 0.0)], t), 0, curve([(0, 0.0), (0.06, 4.0), (L, 0.0)], t))
        return p

    def sit(self, t, L):
        # seated on a bench (the scene places the hips on the seat): legs forward, hands on the knees, breathing
        p = Pose()
        p.grounded = False
        b = wave(t, L, -0.25) * 0.5 + 0.5
        p.offset = Vector((0, -self.cfg["sit"]["drop_m"], 0))
        p.chest_sq = 0.025 * b
        p.e("leg_l", 82, 0, -4).e("leg_r", 82, 0, 4)
        p.e("chest", -6 - 1.5 * b).e("head", 4 + 2 * b, 3 * wave(t, L, 0.2), 2 * wave(t, L))
        p.e("arm_l", 40 + 2 * b, 0, 6).e("arm_r", 40 + 2 * b, 0, -6)
        return p

    def wave_(self, t, L):
        p = Pose()
        up = curve([(0, 0.0), (0.18, -0.12), (0.4, 1.0), (L - 0.35, 1.0), (L - 0.12, -0.06), (L, 0.0)], t)
        wig = math.sin((t - 0.4) * 2 * math.pi * 2.5) if 0.4 < t < L - 0.35 else 0.0
        # the arm goes out to the side (about level, swinging up and down): the short chibi arm raised any higher ends
        # behind the big head and the hair; the body and the head lean away from it
        p.e("arm_r", 6 * up, 0, 4 + 80 * up + 18 * wig * up)
        p.e("arm_l", 0, 0, -(2 + 4 * up))
        p.e("chest", 0, 6 * up, 4 * up).e("head", 2 * up, -4 * up, 6 * up + 2 * wig * up)
        p.root_sq = curve([(0, 0.0), (0.18, -0.05), (0.4, 0.03), (0.6, 0.0), (L, 0.0)], t)
        p.e("hips", 0, 0, 2 * up)
        return p

    @staticmethod
    def _hops(t, times, height):
        lift, sq = 0.0, 0.0
        for t0, t1 in times:
            if t0 - 0.12 <= t < t0:  # anticipation squash
                sq = min(sq, -0.14 * math.sin(math.pi * 0.5 * (t - (t0 - 0.12)) / 0.12))
            if t0 <= t <= t1:
                s = (t - t0) / (t1 - t0)
                lift = max(lift, height * 4 * s * (1 - s))
                sq = 0.1 * math.sin(math.pi * s) if s < 0.5 else 0.05 * math.sin(math.pi * s)
            if t1 < t <= t1 + 0.12:  # landing squash
                sq = min(sq, -0.12 * math.sin(math.pi * (t - t1) / 0.12))
        return lift, sq

    def celebrate(self, t, L):
        p = Pose()
        hops = [(0.3, 0.62), (0.86, 1.18)]
        p.lift, p.root_sq = self._hops(t, hops, 0.16)
        up = curve([(0, 0.0), (0.18, -0.1), (0.34, 1.0), (1.4, 1.0), (L - 0.1, 0.0), (L, 0.0)], t)
        pump = 0.08 * math.sin(t * 2 * math.pi * 1.8)
        p.e("arm_l", 8 * up, 0, -(2 + 102 * up * (1 + pump))).e("arm_r", 8 * up, 0, 2 + 102 * up * (1 - pump))
        tuck = sum(math.sin(math.pi * (t - a) / (b - a)) for a, b in hops if a <= t <= b)
        p.e("leg_l", 28 * tuck, 0, -6 * tuck).e("leg_r", 14 * tuck, 0, 6 * tuck)
        p.e("head", 10 * up).e("chest", 4 * up)
        return p

    def cheer(self, t, L):
        # "Yay!": one fist pump with a small hop (correct answer)
        p = Pose()
        p.lift, p.root_sq = self._hops(t, [(0.32, 0.56)], 0.08)
        r = curve([(0, (0.0, 0.0)), (0.2, (-20.0, 20.0)), (0.36, (15.0, 112.0)), (0.5, (10.0, 95.0)),
                   (0.62, (12.0, 112.0)), (0.9, (8.0, 104.0)), (L, (0.0, 0.0))], t)
        p.e("arm_r", r[0], 0, 2 + r[1])
        al = curve([(0, (0.0, 0.0)), (0.3, (20.0, 25.0)), (0.9, (18.0, 20.0)), (L, (0.0, 0.0))], t)
        p.e("arm_l", al[0], 0, -(2 + al[1]))
        p.e("chest", curve([(0, 0.0), (0.2, -6.0), (0.36, 6.0), (0.9, 4.0), (L, 0.0)], t),
            curve([(0, 0.0), (0.36, -10.0), (0.9, -8.0), (L, 0.0)], t))
        p.e("head", curve([(0, 0.0), (0.36, 10.0), (0.9, 8.0), (L, 0.0)], t), 0, curve([(0, 0.0), (0.4, -6.0), (L, 0.0)], t))
        return p

    def clap(self, t, L):
        p = Pose()
        reach = curve([(0, 0.0), (0.22, 1.0), (L - 0.22, 1.0), (L, 0.0)], t)
        c = 0.0
        if 0.25 < t < 0.25 + 6 * 0.16:
            c = 0.5 - 0.5 * math.cos((t - 0.25) / 0.16 * 2 * math.pi)  # 0 open → 1 hands together
        p.e("arm_l", 62 * reach, 0, (8 + 30 * c) * reach - 2 * (1 - reach))
        p.e("arm_r", 62 * reach, 0, -(8 + 30 * c) * reach + 2 * (1 - reach))
        p.root_sq = -0.025 * c * reach
        p.e("head", 4 * reach, 3 * math.sin(t * 6) * reach, 4 * math.sin(t * 5) * reach).e("chest", -2 * c * reach)
        return p

    def dance(self, t, L):
        # side-to-side two-step on a 0.5 s beat: hip roll, arms up in turn, a bounce on every beat
        p = Pose()
        beat = 0.5
        s = math.sin(math.pi * t / beat)
        env = curve([(0, 0.0), (0.2, 1.0), (L - 0.2, 1.0), (L, 0.0)], t)
        bounce = abs(math.sin(math.pi * t / beat))
        p.root_sq = (-0.05 + 0.07 * bounce) * env
        p.lift = 0.02 * bounce * env
        p.e("hips", 0, 6 * s * env, 8 * s * env).e("chest", 0, -8 * s * env, -10 * s * env)
        p.e("head", 4 * env, 6 * s * env, 8 * s * env)
        up_l, up_r = max(0.0, s) * env, max(0.0, -s) * env
        p.e("arm_l", 15 * up_l, 0, -(4 + 100 * up_l)).e("arm_r", 15 * up_r, 0, 4 + 100 * up_r)
        p.e("leg_l", 10 * up_r, 0, -8 * s * env).e("leg_r", 10 * up_l, 0, -8 * s * env)
        return p

    def thank(self, t, L):
        p = Pose()
        bow = curve([(0, 0.0), (0.12, -0.08), (0.5, 1.0), (0.9, 1.0), (L - 0.15, -0.06), (L, 0.0)], t)
        p.e("chest", -26 * bow).e("hips", -6 * bow).e("head", -12 * bow)
        p.e("arm_l", 30 * bow, 0, 14 * bow - 2 * (1 - bow)).e("arm_r", 30 * bow, 0, -14 * bow + 2 * (1 - bow))
        return p

    def apologize(self, t, L):
        p = Pose()
        bow = curve([(0, 0.0), (0.15, -0.06), (0.6, 1.0), (1.3, 1.0), (L - 0.12, -0.05), (L, 0.0)], t)
        p.e("chest", -34 * bow).e("hips", -8 * bow).e("head", -16 * bow)
        p.e("arm_l", 26 * bow, 0, 18 * bow - 2 * (1 - bow)).e("arm_r", 26 * bow, 0, -18 * bow + 2 * (1 - bow))
        p.root_sq = -0.03 * bow
        return p

    def nod(self, t, L):
        p = Pose()
        n = curve([(0, 0.0), (0.15, -16.0), (0.3, 4.0), (0.45, -14.0), (0.62, 3.0), (L, 0.0)], t)
        p.e("head", n).e("chest", n * 0.2)
        return p

    def shake_head(self, t, L):
        p = Pose()
        y = curve([(0, 0.0), (0.14, 20.0), (0.32, -20.0), (0.5, 16.0), (0.68, -12.0), (0.84, 3.0), (L, 0.0)], t)
        p.e("head", -3 * min(1.0, t / 0.1) * min(1.0, (L - t) / 0.1), y).e("chest", 0, y * 0.15)
        return p

    def think(self, t, L):
        # right hand to the chin, head tilted, a slow sway; left arm relaxed
        p = Pose()
        h = curve([(0, 0.0), (0.4, 1.05), (0.55, 1.0), (L - 0.4, 1.0), (L, 0.0)], t)
        tap = 0.5 + 0.5 * math.sin((t - 0.6) * 2 * math.pi * 1.2) if 0.6 < t < L - 0.4 else 0.5
        p.e("arm_r", 118 * h + 4 * tap * h, 0, -26 * h + 2 * (1 - h))
        p.e("arm_l", 18 * h, 0, 14 * h - 2 * (1 - h))
        p.e("head", 6 * h, 8 * h, 12 * h + 3 * math.sin(t * 2.2) * h).e("chest", -3 * h, 4 * h, 2 * h)
        p.e("hips", 0, 0, -2 * h)
        return p

    def sad_gentle(self, t, L):
        # "Oh…": shoulders drop, head down, then a small nod back up — encouraging, never dramatic (wrong answer)
        p = Pose()
        d = curve([(0, 0.0), (0.4, 1.0), (1.0, 1.0), (1.4, 0.15), (L, 0.0)], t)
        nod = curve([(1.0, 0.0), (1.2, -6.0), (1.4, 3.0), (1.6, 0.0)], t) if t > 1.0 else 0.0
        p.e("head", -14 * d + nod, 0, 6 * d).e("chest", -8 * d)
        p.e("arm_l", 6 * d, 0, -(2 - 2 * d)).e("arm_r", 6 * d, 0, 2 - 2 * d)
        p.chest_sq = -0.03 * d
        p.root_sq = -0.03 * d
        return p

    def interact(self, t, L):
        p = Pose()
        r = curve([(0, 0.0), (0.15, -0.12), (0.35, 1.0), (0.48, 1.06), (0.6, 1.0), (L, 0.0)], t)
        p.e("arm_r", 78 * r, 0, 2 - 10 * r).e("chest", -6 * r, -10 * r).e("head", -4 * r, -6 * r)
        p.e("arm_l", -6 * r, 0, -2)
        return p

    def pick_up(self, t, L):
        p = Pose()
        b = curve([(0, 0.0), (0.12, -0.08), (0.42, 1.0), (0.55, 1.0), (0.85, 0.12), (L, 0.0)], t)
        hold = curve([(0.5, 0.0), (0.8, 1.0), (L, 0.7)], t) if t > 0.5 else 0.0
        p.e("chest", -32 * b).e("hips", -14 * b).e("head", -6 * b + 6 * hold)
        arm = 52 * b + 48 * hold
        p.e("arm_l", arm, 0, 8 * b + 10 * hold).e("arm_r", arm, 0, -8 * b - 10 * hold)
        p.root_sq = -0.08 * b
        return p

    def open_(self, t, L):
        # reach forward with both hands, pull back (a lid, a door) with a small lean back, settle
        p = Pose()
        reach = curve([(0, 0.0), (0.12, -0.1), (0.35, 1.0), (0.5, 1.0), (0.75, 0.55), (L, 0.0)], t)
        pull = curve([(0.4, 0.0), (0.65, 1.0), (0.8, 0.8), (L, 0.0)], t) if t > 0.4 else 0.0
        p.e("arm_l", 70 * reach + 10 * pull, 0, 10 * reach).e("arm_r", 70 * reach + 10 * pull, 0, -10 * reach)
        p.e("chest", -10 * reach + 10 * pull).e("head", -4 * reach + 6 * pull)
        p.root_sq = -0.03 * reach + 0.02 * pull
        return p

    def touch_board(self, t, L):
        # reach up and forward, tap the board, rise on the toes (stretch), back down
        p = Pose()
        r = curve([(0, 0.0), (0.15, -0.1), (0.4, 1.0), (0.62, 1.0), (L, 0.0)], t)
        tap = 0.5 - 0.5 * math.cos((t - 0.4) / 0.22 * 2 * math.pi) if 0.4 < t < 0.62 else 0.0
        p.e("arm_r", 95 * r - 8 * tap, 0, 40 * r)
        p.e("arm_l", 10 * r, 0, -(2 + 6 * r))
        p.e("chest", 6 * r, -8 * r).e("head", 10 * r, -6 * r)
        p.root_sq = 0.05 * r
        return p

    def pose(self, name: str, t: float, L: float) -> Pose:
        fn = {"wave": self.wave_, "open": self.open_}.get(name) or getattr(self, name)
        return fn(t, L)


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


def bake(rig, kin: Kin, clips: Clips, name: str, spec: dict) -> dict:
    """Samples a clip every frame, grounds it, keys every track (linear) and returns its stats."""
    L, loop = float(spec["length"]), bool(spec["loop"])
    n = max(1, int(round(L * FPS)))
    act = bpy.data.actions.new(name)
    act["loop"] = 1 if loop else 0
    if spec.get("face"):
        act["face"] = spec["face"]
    if spec.get("ground_speed"):
        act["ground_speed"] = float(spec["ground_speed"])
    act.use_fake_user = True
    rig.animation_data_create()
    rig.animation_data.action = act
    for pb in rig.pose.bones:
        pb.rotation_mode = "QUATERNION"
        pb.matrix_basis = Matrix.Identity(4)
    prev: dict[str, Quaternion] = {}
    lows, poses = [], []
    frames = [clips.pose(name, 0.0 if (loop and f == n) else f * L / n, L) for f in range(n + 1)]
    roots = _roots(kin, frames, loop)
    for f in range(n + 1):
        p = frames[f]
        loc = Vector((0.0, roots[f], 0.0)) if p.grounded else p.offset.copy()
        poses.append((p, loc))
        for b in BONES:
            qb = p.rot[b].normalized()
            if b in prev and prev[b].dot(qb) < 0:
                qb = -qb
            prev[b] = qb
            pb = rig.pose.bones[b]
            pb.rotation_quaternion = qb
            pb.keyframe_insert("rotation_quaternion", frame=f, group=b)
        rb = rig.pose.bones["root"]
        rb.location = loc
        rb.keyframe_insert("location", frame=f, group="root")
        rb.scale = squash(p.root_sq)
        rb.keyframe_insert("scale", frame=f, group="root")
        cb = rig.pose.bones["chest"]
        cb.scale = squash(p.chest_sq)
        cb.keyframe_insert("scale", frame=f, group="chest")
        if p.grounded and p.lift < 1e-6:
            pts = kin.sole_points(p, loc)
            lows.append(min(pt.z for ps in pts.values() for pt in ps))
    for fc in _fcurves(act):
        for kp in fc.keyframe_points:
            kp.interpolation = "LINEAR"
        fc.update()
    act.frame_range = (0.0, float(n))
    act.use_frame_range = True
    rig.animation_data.action = None
    out = {"length": round(n / FPS, 4), "loop": loop, "sources": []}
    if lows:
        out["ground_error_m"] = round(max(abs(x) for x in lows), 5)
    if spec.get("ground_speed"):
        out["ground_speed"] = float(spec["ground_speed"])
        out["max_slip_mps"] = round(_slip(kin, poses, float(spec["ground_speed"]), L / n), 4)
    return out


def _roots(kin: Kin, frames: list, loop: bool) -> list[float]:
    """Root height per frame: grounded clips put the lowest sole point on the ground (+ authored hops);
    locomotion grounds the planted leg in stance and, in flight, follows a line between the neighbouring stance
    heights plus the flight arc; never lets a foot go under the ground."""
    n = len(frames)
    base = [kin.ground(p) if p.grounded else 0.0 for p in frames]
    if not any(p.support for p in frames):
        return [b + p.lift for b, p in zip(base, frames)]
    stance = {i: kin.ground(p, p.support) for i, p in enumerate(frames) if p.support in ("leg_l", "leg_r")}
    out = []
    m = n - 1 if loop else n  # the last frame of a loop repeats the first
    for i, p in enumerate(frames):
        if i in stance:
            r = stance[i]
        else:
            a = next(((i - k) % m for k in range(1, m + 1) if (i - k) % m in stance), None)
            b = next(((i + k) % m for k in range(1, m + 1) if (i + k) % m in stance), None)
            if a is None or b is None:
                r = base[i]
            else:
                da, db = (i - a) % m, (b - i) % m
                r = stance[a] + (stance[b] - stance[a]) * da / max(da + db, 1)
            r += p.lift
        out.append(max(r, base[i]))
    if loop:
        out[-1] = out[0]
    return out


def _slip(kin: Kin, poses, v: float, dt: float) -> float:
    """Largest horizontal speed error of planted sole points against the ground moving back at v (m/s)."""
    worst = 0.0
    for i in range(len(poses) - 1):
        (p0, l0), (p1, l1) = poses[i], poses[i + 1]
        s0, s1 = kin.sole_points(p0, l0), kin.sole_points(p1, l1)
        for leg in s0:
            for a, b in zip(s0[leg], s1[leg]):
                if a.z < 0.002 and b.z < 0.002:
                    worst = max(worst, abs((b.y - a.y) / dt + v))
    return worst


def build_all(build, rig) -> dict:
    cfg = build.r["anim"]
    feet = dict(cfg["feet_fallback"])
    feet.update(build.feet or {})
    speeds = config_speeds()
    clips = Clips(cfg, feet, speeds)
    kin = Kin(build.rig_positions(), feet)
    out = {}
    for name, spec in cfg["clips"].items():
        s = dict(spec)
        if name == "walk":
            s["length"], s["ground_speed"] = clips.walk_gait.T, speeds[0]
        elif name == "run":
            s["length"], s["ground_speed"] = clips.run_gait.T, speeds[1]
        out[name] = bake(rig, kin, clips, name, s)
        print(f"CLIP {name} {out[name]}")
        # F138-AC-15 gates (the build fails rather than ship a floating/sinking or sliding clip)
        if out[name].get("ground_error_m", 0.0) > 0.001:
            raise ValueError(f"clip {name}: sole off the ground by {out[name]['ground_error_m']} m")
        if "max_slip_mps" in out[name] and out[name]["max_slip_mps"] > 0.1 * out[name]["ground_speed"]:
            raise ValueError(f"clip {name}: planted foot slides {out[name]['max_slip_mps']} m/s")
    out["walk"]["stance_deg"] = [round(math.degrees(clips.walk_gait.theta_a), 1), round(math.degrees(clips.walk_gait.theta_b), 1)]
    out["run"]["stance_deg"] = [round(math.degrees(clips.run_gait.theta_a), 1), round(math.degrees(clips.run_gait.theta_b), 1)]
    print(f"FEET {feet}")
    for pb in rig.pose.bones:
        pb.matrix_basis = Matrix.Identity(4)
    return out
