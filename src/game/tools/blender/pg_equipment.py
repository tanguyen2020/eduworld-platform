# SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0102, ADR-0107).
"""First-party models of the F140 playground (F140-AC-02, AC-07, AC-09): play equipment, seats, gate arch, fence and
path modules, ground and soft pads — the elements the CC0 packs do not have in a matching style.

Each builder takes a `pg_shapes.Kit` (atlas + quality) and returns a dict:
`collision` — simplified shapes `("box", (sx, sy, sz), (cx, cy, z0))` / `("cyl", r, h, (cx, cy, z0))`,
`seats` — local seat points `(x, y, z, yaw_deg)` (yaw 0 = facing the model front, +Y in Blender = −Z in Godot).
Blender axes, metres, front +Y. Rounded, bevelled shapes only (ADR-0103); safe for grades 1–9: equipment ≤ 2.5 m, no
sharp points, no text, logos or flags (R2, F140-AC-07). Colours are atlas cells named in playground_recipe.json (R32).
"""
from __future__ import annotations

import math

from mathutils import Matrix, Vector

import pg_shapes as ps


def _catmull(points: list, samples: int) -> list:
    """Smooth path through `points` (Catmull-Rom), `samples` points per segment."""
    pts = [Vector(p) for p in points]
    ext = [pts[0] * 2 - pts[1]] + pts + [pts[-1] * 2 - pts[-2]]
    out = []
    for i in range(1, len(ext) - 2):
        p0, p1, p2, p3 = ext[i - 1], ext[i], ext[i + 1], ext[i + 2]
        for s in range(samples):
            t = s / samples
            t2, t3 = t * t, t * t * t
            out.append(0.5 * ((2 * p1) + (-p0 + p2) * t + (2 * p0 - 5 * p1 + 4 * p2 - p3) * t2 + (-p0 + 3 * p1 - 3 * p2 + p3) * t3))
    out.append(pts[-1])
    return [tuple(p) for p in out]


def _sweep(k: ps.Kit, cell: str, profile: list, path: list, grad: str = "y"):
    """Closed `profile` [(x, z)] swept along `path` [(x, y, z)] lying in a plane with constant x (side axis = +X)."""
    import bmesh
    bm = bmesh.new()
    rings = []
    side = Vector((1, 0, 0))
    n = len(path)
    for i, p in enumerate(path):
        a = Vector(path[max(i - 1, 0)])
        b = Vector(path[min(i + 1, n - 1)])
        t = (b - a).normalized()
        up = side.cross(t).normalized()
        rings.append([bm.verts.new(Vector(p) + side * px + up * pz) for px, pz in profile])
    m = len(profile)
    for i in range(n - 1):
        for j in range(m):
            bm.faces.new((rings[i][j], rings[i][(j + 1) % m], rings[i + 1][(j + 1) % m], rings[i + 1][j]))
    bm.faces.new(list(reversed(rings[0])))
    bm.faces.new(rings[-1])
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    ob = k._obj("sweep", bm)
    return k.finish(ob, cell, grad, smooth_angle=55)


# ---------------------------------------------------------------------- play equipment

def slide(k: ps.Kit) -> dict:
    """Tower (deck 1.0 m, mushroom roof, top ≤ 2.5 m) with a back ladder and a wavy chute to the front."""
    ty = -1.05
    deck_z = 1.0
    k.rbox("deck", (1.24, 1.24, 0.12), (0, ty, deck_z - 0.12), radius=0.05, vertical_radius=0.12)
    for sx in (-0.54, 0.54):
        for sy in (-0.54, 0.54):
            k.cyl("blue", 0.07, 2.02, (sx, ty + sy, 0), sides=10, bevel=0.03, bevel_segments=1)
    roof = [(0.0, 2.02), (0.86, 2.02), (0.92, 2.07), (0.84, 2.13), (0.6, 2.24), (0.32, 2.33), (0.0, 2.36)]
    k.lathe("red", roof, (0, ty, 0), sides=16)
    for i in range(6):
        a = i * math.tau / 6 + math.pi / 6
        k.ball("white", 0.09, (math.cos(a) * 0.55, ty + math.sin(a) * 0.55, 2.23), scale=(1, 1, 0.45))
    k.ball("yellow", 0.1, (0, ty, 2.36), scale=(1, 1, 0.85))
    # side and back walls with portholes (no gap a child could fall through)
    for sx in (-0.6, 0.6):
        k.rbox("green", (0.05, 1.02, 0.5), (sx, ty, deck_z), radius=0.02)
        k.ring("yellow", 0.15, 0.03, (sx * 1.04, ty, deck_z + 0.26), rot=ps.rot_y(90), sides=16)
    k.rbox("green", (1.02, 0.05, 0.5), (0, ty - 0.6, deck_z), radius=0.02)
    for sx in (-0.6, 0.6):
        k.tube("blue", [(sx, ty - 0.54, deck_z + 0.52), (sx, ty + 0.54, deck_z + 0.52)], 0.035, smooth=False)
    # ladder on the back: two rails, four rungs
    for sx in (-0.3, 0.3):
        k.tube("blue", [(sx, ty - 1.45, 0.0), (sx, ty - 0.6, deck_z + 0.62)], 0.04, smooth=False)
    for i in range(4):
        f = (i + 1) / 5
        y = ty - 1.45 + (0.85) * f
        z = (deck_z + 0.62) * f - 0.12
        k.tube("red", [(-0.3, y, z), (0.3, y, z)], 0.032, smooth=False, sides=8)
    # chute: U profile along a gentle wave from the deck to the ground
    path = _catmull([(0, ty + 0.62, deck_z + 0.02), (0, 0.25, 0.92), (0, 1.0, 0.55), (0, 1.75, 0.27),
                     (0, 2.35, 0.2)], 4 if k.q == 0 else 2)
    w, h, th = 0.34, 0.2, 0.05
    profile = [(-w, h), (-w, 0.03), (-w + 0.04, 0.0), (w - 0.04, 0.0), (w, 0.03), (w, h), (w - 0.015, h + 0.02),
               (w - th, h), (w - th, th + 0.03), (w - th - 0.03, th), (-w + th + 0.03, th), (-w + th, th + 0.03),
               (-w + th, h), (-w + 0.015, h + 0.02)]
    _sweep(k, "orange", profile, path)
    k.cyl("blue", 0.05, 0.22, (0, 2.2, 0), sides=10, bevel=0.02)
    return {
        "collision": [("box", (1.3, 1.3, 2.1), (0, ty, 0)), ("box", (0.75, 0.95, 1.3), (0, ty - 1.05, 0)),
                      ("box", (0.75, 2.6, 0.9), (0, 1.1, 0))],
        "seats": [],
    }


def swing(k: ps.Kit) -> dict:
    """A-frame swing set, beam 2.15 m, two rubber seats on chains (seat points at 0.47 m)."""
    beam_z = 2.15
    for sx in (-1.5, 1.5):
        for sy in (-0.72, 0.72):
            k.tube("green", [(sx * 1.03, sy, 0.0), (sx, 0.0, beam_z)], 0.065, smooth=False, sides=12)
            k.ball("green", 0.1, (sx * 1.03, sy, 0.02), scale=(1, 1, 0.4))
        k.tube("green", [(sx * 1.015, -0.42, 0.85), (sx * 1.015, 0.42, 0.85)], 0.045, smooth=False, sides=10)
    k.tube("blue", [(-1.62, 0, beam_z), (1.62, 0, beam_z)], 0.08, smooth=False, sides=14)
    for sx in (-1.68, 1.68):
        k.ball("yellow", 0.12, (sx, 0, beam_z - 0.12))
    seats = []
    for sx, cell in ((-0.66, "red"), (0.66, "sky")):
        for dx in (-0.22, 0.22):
            k.tube("metal", [(sx + dx, 0, beam_z - 0.06), (sx + dx, 0, 0.5)], 0.016, smooth=False, sides=6)
            k.ring("metal", 0.035, 0.012, (sx + dx, 0, beam_z - 0.05), rot=ps.rot_x(90), sides=8, tube_sides=6)
        k.rbox(cell, (0.52, 0.24, 0.06), (sx, 0, 0.44), radius=0.025, vertical_radius=0.08)
        seats.append((sx, 0.0, 0.5, 0.0))
    return {
        "collision": [("box", (0.24, 1.6, 2.25), (-1.53, 0, 0)), ("box", (0.24, 1.6, 2.25), (1.53, 0, 0)),
                      ("box", (0.56, 0.3, 0.55), (-0.66, 0, 0)), ("box", (0.56, 0.3, 0.55), (0.66, 0, 0))],
        "seats": seats,
    }


def seesaw(k: ps.Kit) -> dict:
    """Plank 3 m on a rounded pivot, two seats with handles, rubber bumpers."""
    k.lathe("violet", [(0.0, 0.0), (0.3, 0.0), (0.32, 0.03), (0.22, 0.2), (0.14, 0.36), (0.0, 0.4)], (0, 0, 0), sides=14)
    k.cyl("metal", 0.06, 0.36, (0, -0.18, 0.37), sides=10, bevel=0.02, rot=ps.rot_x(-90))
    k.rbox("yellow", (3.0, 0.28, 0.07), (0, 0, 0.4), radius=0.03, vertical_radius=0.13)
    seats = []
    for sx, cell in ((-1.25, "red"), (1.25, "blue")):
        k.rbox(cell, (0.42, 0.34, 0.07), (sx, 0, 0.47), radius=0.03, vertical_radius=0.1)
        hx = sx * 0.74
        k.tube("green", [(hx, -0.12, 0.47), (hx, -0.12, 0.78), (hx, 0.12, 0.78), (hx, 0.12, 0.47)], 0.03, sides=8,
               resolution=3)
        k.cyl("dark", 0.09, 0.2, (sx * 1.08, 0, 0), sides=10, bevel=0.04)
        seats.append((sx, 0.0, 0.55, 90.0 if sx > 0 else -90.0))
    return {"collision": [("box", (3.05, 0.4, 0.8), (0, 0, 0))], "seats": seats}


def dome(k: ps.Kit) -> dict:
    """Climbing dome Ø 2.5 m, 1.3 m high: rainbow meridian bars and two rings."""
    R = 1.25
    cells = ["red", "orange", "yellow", "green", "sky", "violet"]
    n = 6
    steps = 8 if k.q == 0 else 5
    for i in range(n):
        a = i * math.pi / n
        pts = []
        for s in range(steps + 1):
            th = math.pi * s / steps
            x = R * math.cos(th)
            pts.append((x * math.cos(a), x * math.sin(a), R * math.sin(th) * 1.04))
        k.tube(cells[i], pts, 0.042, sides=8, resolution=1)
    for z, cell in ((0.5, "white"), (0.95, "white")):
        r = math.sqrt(max(R * R - (z / 1.04) ** 2, 0.01))
        k.ring(cell, r, 0.035, (0, 0, z), sides=20, tube_sides=6)
    k.ring("blue", R, 0.055, (0, 0, 0.055), sides=24, tube_sides=8)
    k.ball("yellow", 0.12, (0, 0, R * 1.04 + 0.04))
    return {"collision": [("cyl", R + 0.05, 1.35, (0, 0, 0))], "seats": []}


def carousel(k: ps.Kit) -> dict:
    """Slow merry-go-round Ø 2 m: wedge-painted disc, centre post with a wheel and four handle arches."""
    R = 1.0
    k.lathe("dark", [(0.0, 0.0), (0.45, 0.0), (0.47, 0.03), (0.47, 0.14), (0.0, 0.14)], (0, 0, 0), sides=16)
    n = 8
    cells = ["red", "yellow", "sky", "green"]
    seg = 3 if k.q == 0 else 2
    for i in range(n):
        a0 = i * math.tau / n
        pts = [(0.0, 0.0)] + [(R * math.cos(a0 + j * math.tau / n / seg), R * math.sin(a0 + j * math.tau / n / seg))
                              for j in range(seg + 1)]
        k.slab(cells[i % 4], pts, 0.12, at=(0, 0, 0.14), bevel=0.03)
    k.ring("white", R, 0.04, (0, 0, 0.27), sides=24, tube_sides=6)
    k.cyl("blue", 0.07, 1.05, (0, 0, 0.26), sides=12, bevel=0.03)
    k.ring("yellow", 0.3, 0.03, (0, 0, 0.98), sides=20)
    for i in range(4):
        a = i * math.tau / 4 + math.tau / 8
        c, s = math.cos(a), math.sin(a)
        k.tube("orange", [(c * 0.08, s * 0.08, 1.0), (c * 0.55, s * 0.55, 0.92), (c * 0.86, s * 0.86, 0.62),
                          (c * 0.88, s * 0.88, 0.26)], 0.03, sides=8, resolution=3)
    k.lathe("red", [(0.0, 1.28), (0.24, 1.28), (0.27, 1.31), (0.2, 1.38), (0.0, 1.43)], (0, 0, 0), sides=16)
    k.cyl("blue", 0.03, 0.06, (0, 0, 1.24), sides=8, bevel=0.01)
    k.ball("yellow", 0.07, (0, 0, 1.47))
    return {"collision": [("cyl", R + 0.04, 1.2, (0, 0, 0))], "seats": []}


def sandbox(k: ps.Kit) -> dict:
    """2.4 m square sandbox: rounded log frame with corner seats, sand, bucket, spade and a little castle."""
    L = 2.4
    for i, (cx, cy, sx, sy) in enumerate(((0, L / 2 - 0.13, L, 0.26), (0, -L / 2 + 0.13, L, 0.26),
                                          (L / 2 - 0.13, 0, 0.26, L - 0.52), (-L / 2 + 0.13, 0, 0.26, L - 0.52))):
        k.rbox("wood" if i % 2 == 0 else "wood_light", (sx, sy, 0.3), (cx, cy, 0), radius=0.08)
    for cx, cy in ((1, 1), (-1, 1), (1, -1), (-1, -1)):
        tri = [(cx * (L / 2 - 0.05), cy * (L / 2 - 0.05)), (cx * (L / 2 - 0.62), cy * (L / 2 - 0.05)),
               (cx * (L / 2 - 0.05), cy * (L / 2 - 0.62))]
        if cx * cy < 0:
            tri.reverse()
        k.slab("yellow", tri, 0.05, at=(0, 0, 0.3), bevel=0.02)
    k.slab("sand", ps.rounded_rect(L - 0.5, L - 0.5, 0.12), 0.2, bevel=0.06)
    for x, y, r, h in ((-0.45, -0.3, 0.32, 0.12), (0.35, 0.45, 0.25, 0.09)):
        k.ball("sand", r, (x, y, 0.2), scale=(1, 1, h / r))
    # bucket and spade (the spade and the tower roofs only on LOD0: LOD1 stays under budget without decimation)
    k.lathe("red", [(0.0, 0.0), (0.1, 0.0), (0.13, 0.17), (0.145, 0.18), (0.14, 0.19), (0.12, 0.185), (0.11, 0.03),
                    (0.0, 0.03)], (0.5, -0.35, 0.2), sides=14)
    k.tube("yellow", [(0.37, -0.35, 0.36), (0.5, -0.35, 0.48), (0.63, -0.35, 0.36)], 0.012, sides=6, resolution=4)
    if k.q == 0:
        k.shape("sky", [(-0.07, 0.0), (0.07, 0.0), (0.06, 0.16), (0.0, 0.2), (-0.06, 0.16)], 0.03, (-0.25, 0.45, 0.23),
                rot=ps.rot_z(35) @ ps.rot_x(-20), bevel=0.01)
        k.tube("sky", [(-0.25, 0.45, 0.25), (-0.45, 0.6, 0.45)], 0.018, smooth=False, sides=6)
    # little castle
    k.cyl("sand", 0.17, 0.2, (-0.45, -0.3, 0.3), sides=12, bevel=0.03)
    for dx, dy in ((0.12, 0.0), (-0.07, 0.1), (-0.07, -0.1)):
        k.cyl("sand", 0.06, 0.14, (-0.45 + dx, -0.3 + dy, 0.48), sides=8, bevel=0.02)
        if k.q == 0:
            k.cyl("sand", 0.07, 0.07, (-0.45 + dx, -0.3 + dy, 0.62), sides=8, bevel=0.0, radius_top=0.0)
    return {"collision": [("box", (L, L, 0.35), (0, 0, 0))], "seats": []}


def _spring(k: ps.Kit, base_cell: str, spring_cell: str) -> None:
    k.lathe(base_cell, [(0.0, 0.0), (0.26, 0.0), (0.28, 0.02), (0.24, 0.06), (0.0, 0.07)], (0, 0, 0), sides=16)
    turns, steps = 4, (10 if k.q == 0 else 6)
    pts = []
    for i in range(turns * steps + 1):
        a = i * math.tau / steps
        pts.append((0.11 * math.cos(a), 0.11 * math.sin(a), 0.08 + 0.36 * i / (turns * steps)))
    k.tube(spring_cell, pts, 0.026, sides=6, smooth=False)


def spring_bee(k: ps.Kit) -> dict:
    """Spring rider shaped like a round bee (a friend of Buzzy, Chú Ong Kết Nối): stripes, wings, handle bar."""
    _spring(k, "dark", "red")
    z = 0.64
    k.ball("yellow", 0.24, (0, -0.02, z), scale=(0.95, 1.35, 0.85))
    for y in (-0.12, 0.06):
        k.ring("dark", 0.2 if y < 0 else 0.215, 0.028, (0, y, z), rot=ps.rot_x(90), sides=20, tube_sides=6)
    k.ball("dark", 0.06, (0, -0.36, z), scale=(1, 1, 1))
    k.ball("yellow", 0.17, (0, 0.33, z + 0.12))
    for sx in (-1, 1):
        k.ball("white", 0.045, (sx * 0.07, 0.47, z + 0.16))
        k.ball("dark", 0.026, (sx * 0.07, 0.505, z + 0.165))
        k.ball("pink", 0.03, (sx * 0.11, 0.46, z + 0.07), scale=(1, 0.5, 0.7))
        k.tube("dark", [(sx * 0.06, 0.38, z + 0.27), (sx * 0.12, 0.42, z + 0.4)], 0.012, smooth=False, sides=6)
        k.ball("red", 0.035, (sx * 0.12, 0.42, z + 0.41))
        k.ball("sky", 0.16, (sx * 0.2, -0.08, z + 0.22), scale=(0.9, 0.55, 0.22))
    k.tube("blue", [(-0.16, 0.25, z + 0.18), (0.16, 0.25, z + 0.18)], 0.02, smooth=False, sides=6)
    k.tube("blue", [(0.0, 0.22, z + 0.05), (0.0, 0.25, z + 0.18)], 0.02, smooth=False, sides=6)
    return {"collision": [("cyl", 0.3, 0.95, (0, 0, 0))], "seats": [(0.0, -0.05, z + 0.12, 0.0)]}


def spring_ladybug(k: ps.Kit) -> dict:
    """Spring rider shaped like a ladybug: red shell with dots, round head, handle bar."""
    _spring(k, "dark", "yellow")
    z = 0.6
    k.ball("red", 0.27, (0, -0.02, z), scale=(0.95, 1.25, 0.7))
    k.tube("dark", [(0, -0.36, z + 0.02), (0, -0.1, z + 0.19), (0, 0.2, z + 0.15)], 0.014, sides=6, resolution=4)
    for x, y in ((-0.13, -0.15), (0.13, -0.15), (-0.15, 0.06), (0.15, 0.06), (0, -0.28)):
        k.ball("dark", 0.045, (x, y, z + 0.16 - abs(y) * 0.2), scale=(1, 1, 0.45))
    k.ball("dark", 0.15, (0, 0.33, z + 0.04))
    for sx in (-1, 1):
        k.ball("white", 0.045, (sx * 0.07, 0.45, z + 0.09))
        k.ball("dark", 0.022, (sx * 0.07, 0.485, z + 0.095))
    k.tube("green", [(-0.16, 0.22, z + 0.2), (0.16, 0.22, z + 0.2)], 0.02, smooth=False, sides=6)
    k.tube("green", [(0.0, 0.2, z + 0.08), (0.0, 0.22, z + 0.2)], 0.02, smooth=False, sides=6)
    return {"collision": [("cyl", 0.3, 0.9, (0, 0, 0))], "seats": [(0.0, -0.05, z + 0.12, 0.0)]}


# ---------------------------------------------------------------------- seats, tables, small props

def bench(k: ps.Kit) -> dict:
    """Park bench 1.5 m: three seat slats, two back slats on rounded painted side frames (two seat points)."""
    for x in (-0.68, 0.68):
        side = [(-0.24, 0.0), (-0.18, 0.0), (-0.08, 0.38), (0.2, 0.38), (0.24, 0.0), (0.3, 0.0), (0.26, 0.42),
                (0.2, 0.46), (0.3, 0.88), (0.24, 0.9), (0.12, 0.46), (-0.16, 0.44)]
        k.shape("green", [(-y, z) for y, z in side], 0.06, (x, 0, 0), rot=ps.rot_y(90) @ ps.rot_z(90) @ Matrix.Identity(4),
                bevel=0.012, smooth_curve=False)
    for i, y in enumerate((-0.12, 0.02, 0.16)):
        k.rbox("wood" if i % 2 else "wood_light", (1.5, 0.12, 0.045), (0, y, 0.42), radius=0.02)
    for z in (0.6, 0.76):
        k.rbox("wood_light", (1.5, 0.045, 0.11), (0, -0.25 - (z - 0.6) * 0.25, z), radius=0.02)
    return {"collision": [("box", (1.5, 0.6, 0.9), (0, -0.02, 0))],
            "seats": [(-0.38, 0.02, 0.45, 0.0), (0.38, 0.02, 0.45, 0.0)]}


def picnic(k: ps.Kit) -> dict:
    """Picnic table 1.6 m with fixed benches on both sides and a striped parasol (four seat points)."""
    k.rbox("wood_light", (1.6, 0.82, 0.06), (0, 0, 0.7), radius=0.025, vertical_radius=0.08)
    for x in (-0.6, 0.6):
        for s in (-1, 1):
            k.tube("wood", [(x, s * 0.75, 0.0), (x, s * 0.12, 0.7)], 0.04, smooth=False, sides=8)
        k.rbox("wood", (0.07, 1.6, 0.06), (x, 0, 0.36), radius=0.02)
    for s in (-1, 1):
        k.rbox("wood", (1.6, 0.3, 0.05), (0, s * 0.62, 0.42), radius=0.02, vertical_radius=0.06)
    k.cyl("white", 0.03, 2.05, (0, 0, 0.0), sides=8, bevel=0.01)
    n = 8
    for i in range(n):
        a0, a1 = i * math.tau / n, (i + 1) * math.tau / n
        steps = 3 if k.q == 0 else 1
        outline = [(0.0, 0.0)] + [(math.cos(a0 + (a1 - a0) * j / steps), math.sin(a0 + (a1 - a0) * j / steps))
                                  for j in range(steps + 1)]
        import bmesh
        bm = bmesh.new()
        rim = [bm.verts.new((x * 1.05, y * 1.05, 1.95)) for x, y in outline[1:]]
        top = bm.verts.new((0, 0, 2.28))
        for j in range(len(rim) - 1):
            bm.faces.new((top, rim[j], rim[j + 1]))
        ob = k._obj("canopy", bm)
        mod = ob.modifiers.new("solid", "SOLIDIFY")
        mod.thickness = 0.03
        import bpy
        bpy.context.view_layer.objects.active = ob
        ob.select_set(True)
        bpy.ops.object.modifier_apply(modifier=mod.name)
        k.finish(ob, "red" if i % 2 == 0 else "white", smooth_angle=30)
    k.ball("yellow", 0.06, (0, 0, 2.3))
    return {"collision": [("box", (1.62, 1.6, 0.76), (0, 0, 0)), ("cyl", 0.05, 2.1, (0, 0, 0))],
            "seats": [(-0.4, -0.62, 0.45, 180.0), (0.4, -0.62, 0.45, 180.0), (-0.4, 0.62, 0.45, 0.0),
                      (0.4, 0.62, 0.45, 0.0)]}


def sign(k: ps.Kit) -> dict:
    """Pictogram sign (no text, R2): two friends holding hands with a heart, on a rounded board under a little roof."""
    k.cyl("wood", 0.06, 1.75, (0, -0.02, 0), sides=10, bevel=0.02)
    board = ps.rounded_rect(0.96, 0.68, 0.14, n=3)
    k.shape("green", board, 0.07, (0, 0.0, 1.32), rot=ps.rot_x(90), bevel=0.02, smooth_curve=False, bevel_res=1)
    k.shape("cream", ps.rounded_rect(0.84, 0.56, 0.1, n=3), 0.03, (0, 0.045, 1.32), rot=ps.rot_x(90), bevel=0.01,
            smooth_curve=False, bevel_res=0)
    for sx, cell in ((-0.2, "sky"), (0.2, "orange")):
        k.ball(cell, 0.075, (sx, 0.07, 1.47), scale=(1, 0.35, 1))
        k.shape(cell, [(-0.08, -0.17), (0.08, -0.17), (0.09, 0.0), (0.0, 0.05), (-0.09, 0.0)], 0.03,
                (sx, 0.065, 1.33), rot=ps.rot_x(90), bevel=0.01, bevel_res=1)
    k.tube("dark", [(-0.13, 0.08, 1.31), (0.0, 0.08, 1.27), (0.13, 0.08, 1.31)], 0.014, sides=6, resolution=3)
    k.shape("pink", ps.heart(0.16), 0.03, (0.0, 0.07, 1.48), rot=ps.rot_x(90), bevel=0.01, bevel_res=1)
    k.shape("red", [(-0.62, 0.0), (0.62, 0.0), (0.66, 0.04), (0.0, 0.22), (-0.66, 0.04)], 0.22, (0, 0, 1.67),
            rot=ps.rot_x(90), bevel=0.03, smooth_curve=False, bevel_res=1)
    k.ball("yellow", 0.05, (0, 0, 1.9))
    return {"collision": [("cyl", 0.12, 1.75, (0, 0, 0))], "seats": []}


def bin_(k: ps.Kit) -> dict:
    """Rounded litter bin with a lid and a leaf emblem."""
    k.lathe("green", [(0.0, 0.0), (0.2, 0.0), (0.24, 0.04), (0.25, 0.62), (0.23, 0.66), (0.0, 0.66)], (0, 0, 0),
            sides=16)
    k.lathe("dark", [(0.0, 0.66), (0.27, 0.66), (0.28, 0.69), (0.22, 0.75), (0.0, 0.78)], (0, 0, 0), sides=16)
    k.ball("yellow", 0.04, (0, 0, 0.8))
    k.shape("white", [(0.0, -0.09), (0.07, 0.0), (0.0, 0.1), (-0.07, 0.0)], 0.02, (0, 0.245, 0.36),
            rot=ps.rot_x(90), bevel=0.006)
    return {"collision": [("cyl", 0.27, 0.8, (0, 0, 0))], "seats": []}


# ---------------------------------------------------------------------- fence, gate, paths (modules along +X)

FENCE_H = 0.82
PICKET_CELLS = ["red", "orange", "yellow", "green", "sky", "violet", "pink"]


def _post(k: ps.Kit, x: float, w: float, h: float, cap: str) -> None:
    k.rbox("cream", (w, w, h), (x, 0, 0), radius=0.02, segments=1)
    k.lathe(cap, [(0.0, h - 0.01), (w * 0.62, h - 0.01), (w * 0.66, h + 0.04), (w * 0.5, h + 0.11), (0.0, h + 0.14)],
            (x, 0, 0), sides=8)


def fence_straight(k: ps.Kit, length: float) -> dict:
    """2 m picket fence piece: two rails flush to x = 0 … length (they end inside the posts placed at the joints,
    fence_post / fence_corner), six pastel pickets with rounded tips. Exact grid length for joins (± 1 mm)."""
    for z in (0.24, 0.56):
        k.rbox("wood", (length, 0.05, 0.08), (length / 2, -0.035, z), radius=0.015, segments=1)
    n = 6
    for i in range(n):
        x = 0.32 + i * (length - 0.5) / (n - 1)
        top = [(-0.06, 0.0), (0.06, 0.0), (0.06, FENCE_H - 0.16), (0.035, FENCE_H - 0.09), (0.0, FENCE_H - 0.07),
               (-0.035, FENCE_H - 0.09), (-0.06, FENCE_H - 0.16)]
        k.shape(PICKET_CELLS[i % len(PICKET_CELLS)], top, 0.035, (x, 0.0, 0.04), rot=ps.rot_x(90), bevel=0.01,
                smooth_curve=False, bevel_res=0)
    return {"collision": [("box", (length, 0.16, FENCE_H), (length / 2, 0, 0))], "seats": []}


def fence_post(k: ps.Kit) -> dict:
    """End post (beside the gate, at a fence end)."""
    _post(k, 0.0, 0.14, FENCE_H - 0.04, "yellow")
    return {"collision": [("box", (0.16, 0.16, FENCE_H), (0, 0, 0))], "seats": []}


def fence_corner(k: ps.Kit) -> dict:
    """Corner post: a little thicker, flower cap."""
    k.rbox("cream", (0.18, 0.18, FENCE_H - 0.06), (0, 0, 0), radius=0.025, segments=1)
    k.shape("pink", ps.flower(0.28, 5), 0.07, (0, 0, FENCE_H - 0.03), bevel=0.02, smooth_curve=False, bevel_res=1)
    k.ball("yellow", 0.055, (0, 0, FENCE_H + 0.03), scale=(1, 1, 0.7))
    return {"collision": [("box", (0.2, 0.2, FENCE_H), (0, 0, 0))], "seats": []}


def gate(k: ps.Kit, length: float) -> dict:
    """Entrance arch over two fence modules (length 4 m): two pillars, a three-band rainbow, a sun emblem.
    Clear opening between the pillars 3.2 m (≥ 2 × playground_min_clearance)."""
    pw = 0.4
    c0, c1 = 0.25, length - 0.25  # pillar centres: plinths (0.5 m) end exactly at 0 and length
    for x in (c0, c1):
        k.rbox("cream", (pw, pw, 2.1), (x, 0, 0), radius=0.06, segments=2)
        k.rbox("yellow", (pw + 0.08, pw + 0.08, 0.12), (x, 0, 2.1), radius=0.04, segments=1)
        k.rbox("cream", (pw + 0.1, pw + 0.1, 0.14), (x, 0, 0), radius=0.05, segments=1)
        k.ball("red", 0.2, (x, 0, 2.3), scale=(1, 1, 0.8))
    cx = length / 2
    span = (c1 - c0) / 2
    for i, (cell, r) in enumerate((("red", 0.0), ("yellow", 0.14), ("sky", 0.28))):
        pts = []
        steps = 12 if k.q == 0 else 6
        for s in range(steps + 1):
            a = math.pi * s / steps
            rx = span - r
            pts.append((cx - math.cos(a) * rx, 0.0, 2.22 + math.sin(a) * (0.75 - r * 0.6)))
        k.tube(cell, pts, 0.075, sides=10, resolution=1)
    k.shape("yellow", ps.star(0.62, 10, 0.72), 0.1, (cx, 0.0, 2.95), rot=ps.rot_x(90), bevel=0.03,
            smooth_curve=False, bevel_res=1)
    k.ball("orange", 0.17, (cx, 0.0, 2.95), scale=(1, 0.55, 1))
    for sx in (-1, 1):
        k.ball("dark", 0.025, (cx + sx * 0.06, 0.09, 2.98), scale=(1, 0.5, 1.2))
    k.tube("dark", [(cx - 0.06, 0.09, 2.9), (cx, 0.09, 2.87), (cx + 0.06, 0.09, 2.9)], 0.01, sides=6, resolution=3)
    return {"collision": [("box", (pw + 0.04, pw + 0.04, 2.4), (c0, 0, 0)),
                          ("box", (pw + 0.04, pw + 0.04, 2.4), (c1, 0, 0))], "seats": []}


PATH_W = 1.6
PATH_H = 0.04


def path_straight(k: ps.Kit, length: float) -> dict:
    """2 m path tile: two rounded pavers (x 0 … 1, 1 … 2), width 1.6 m, centred on y = 0."""
    for i in range(2):
        x0 = i * length / 2
        cell = "paving" if i == 0 else "paving_b"
        k.slab(cell, _rect(x0, -PATH_W / 2, x0 + length / 2, PATH_W / 2), PATH_H, bevel=0.03)
    return {"collision": [], "seats": []}


def path_curve(k: ps.Kit, length: float) -> dict:
    """Quarter-turn tile of the 2 m grid: enters at the west edge (x = 0, y = 0), leaves at the north edge
    (x = 1, y = 1; north = +Y in Blender = −Z in Godot). Centre-line radius 1 m around (0, 1)."""
    c = (0.0, length / 2)
    r0, r1 = 1.0 - PATH_W / 2, 1.0 + PATH_W / 2
    parts = 3
    steps = 4 if k.q == 0 else 2
    for p in range(parts):
        a0 = -math.pi / 2 + (math.pi / 2) * p / parts
        a1 = -math.pi / 2 + (math.pi / 2) * (p + 1) / parts
        outer = [(c[0] + r1 * math.cos(a0 + (a1 - a0) * s / steps), c[1] + r1 * math.sin(a0 + (a1 - a0) * s / steps))
                 for s in range(steps + 1)]
        inner = [(c[0] + r0 * math.cos(a1 - (a1 - a0) * s / steps), c[1] + r0 * math.sin(a1 - (a1 - a0) * s / steps))
                 for s in range(steps + 1)]
        k.slab("paving" if p % 2 == 0 else "paving_b", outer + inner, PATH_H, bevel=0.03)
    return {"collision": [], "seats": []}


def path_tee(k: ps.Kit, length: float) -> dict:
    """T tile: through west ↔ east (x 0 … 2) with a branch to the north edge (y = +1), rounded inner corners."""
    h, f, n = PATH_W / 2, 0.18, 4
    outline = [(0.0, -h), (length, -h), (length, h)]
    cx, cy = 1 + h + f, h + f
    outline += [(cx + f * math.cos(-math.pi / 2 - (math.pi / 2) * s / n), cy + f * math.sin(-math.pi / 2 - (math.pi / 2) * s / n))
                for s in range(n + 1)]
    outline += [(1 + h, length / 2), (1 - h, length / 2)]
    cx = 1 - h - f
    outline += [(cx + f * math.cos(-(math.pi / 2) * s / n), cy + f * math.sin(-(math.pi / 2) * s / n)) for s in range(n + 1)]
    outline.append((0.0, h))
    k.slab("paving", _dedupe(outline), PATH_H, bevel=0.03)
    return {"collision": [], "seats": []}


def _rect(x0: float, y0: float, x1: float, y1: float) -> list:
    return [(x0, y0), (x1, y0), (x1, y1), (x0, y1)]


def _dedupe(pts: list) -> list:
    out = []
    for p in pts:
        if not out or (abs(out[-1][0] - p[0]) > 1e-6 or abs(out[-1][1] - p[1]) > 1e-6):
            out.append(p)
    if len(out) > 1 and abs(out[0][0] - out[-1][0]) < 1e-6 and abs(out[0][1] - out[-1][1]) < 1e-6:
        out.pop()
    return out


# ---------------------------------------------------------------------- ground and soft pads (terrain)

def softpad(k: ps.Kit, shape: str, size, cell: str) -> dict:
    """Coloured soft rubber pad (5 cm, rounded edge) under equipment."""
    if shape == "round":
        outline = ps.circle(32 if k.q == 0 else 16, size[0] / 2)
    else:
        outline = ps.rounded_rect(size[0], size[1], 0.6, n=6 if k.q == 0 else 3)
    k.slab(cell, outline, 0.05, bevel=0.025)
    return {"collision": [], "seats": []}


def ground(k: ps.Kit, size, noise) -> dict:
    """Playground lawn: a 3 cm rounded-rectangle pad on a regular grid (0.5 m; LOD1 2 m) whose gradient cell is
    driven by smooth value noise (mottled, painterly grass)."""
    import bmesh
    w, d = size
    step = 0.5 if k.q == 0 else 2.0
    nx, ny = int(round(w / step)), int(round(d / step))
    rad = 1.2
    bm = bmesh.new()
    grid = []
    for j in range(ny + 1):
        row = []
        for i in range(nx + 1):
            x, y = -w / 2 + i * w / nx, -d / 2 + j * d / ny
            cx = min(max(x, -w / 2 + rad), w / 2 - rad)
            cy = min(max(y, -d / 2 + rad), d / 2 - rad)
            dx, dy = x - cx, y - cy
            dist = math.hypot(dx, dy)
            if dist > rad:
                x, y = cx + dx / dist * rad, cy + dy / dist * rad
            row.append(bm.verts.new((x, y, 0.03)))
        grid.append(row)
    for j in range(ny):
        for i in range(nx):
            bm.faces.new((grid[j][i], grid[j][i + 1], grid[j + 1][i + 1], grid[j + 1][i]))
    border = [grid[0][i] for i in range(nx + 1)] + [grid[j][nx] for j in range(1, ny + 1)] + \
             [grid[ny][i] for i in range(nx - 1, -1, -1)] + [grid[j][0] for j in range(ny - 1, 0, -1)]
    low = [bm.verts.new((v.co.x * (1 + 0.02 / (w / 2)), v.co.y * (1 + 0.02 / (d / 2)), 0.0)) for v in border]
    m = len(border)
    for i in range(m):
        a, b = border[i], border[(i + 1) % m]
        la, lb = low[i], low[(i + 1) % m]
        if a is not b:
            try:
                bm.faces.new((a, la, lb, b))
            except ValueError:
                pass
    bmesh.ops.remove_doubles(bm, verts=bm.verts, dist=1e-6)
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    ob = k._obj("ground", bm)
    k.finish(ob, "lawn", smooth_angle=30)
    me = ob.data
    uv = me.uv_layers[0]
    for poly in me.polygons:
        for li in poly.loop_indices:
            co = me.vertices[me.loops[li].vertex_index].co
            uv.data[li].uv = k.atlas.uv("lawn", noise(co.x, co.y) if co.z > 0.02 else 0.0)
    return {"collision": [], "seats": []}
