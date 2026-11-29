# SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0102, ADR-0107).
"""Character atlas `chr_kit_a_albedo.png` of F138 (CHARACTER_SYSTEM §4.2): 512×512 RGBA drawn by code from the design
tokens. RGB = colour; A = tint mask (255: the client multiplies the texel by the avatar's skin tone / hair colour,
0: the texel keeps its colour — eyes, highlights, cheeks, mouth, clothes). Layout in 128 px blocks (bx, by):

  faces  (0,0) neutral · (1,0) blink · (2,0) happy · (3,0) surprised · (0,1) trying
  prints (1,1)…(2,2) chest prints of the outfits (background = the outfit top colour)
  swatch blocks (0,3)…(3,3): 16 px flat cells, one per palette key of the recipe

Faces follow the "Stylized Anime 3D" face of CHARACTER_SYSTEM §4.1: big eyes with white, two-tone iris, two
highlights, a bold upper lash line, short brows, blush, a small mouth. Pure numpy, deterministic.
"""
from __future__ import annotations

import math

import numpy as np

SIZE = 512
BLOCK = 128
CELL = 16
SS = 4  # supersampling of the drawn blocks
FACE_BLOCKS = {"neutral": (0, 0), "blink": (1, 0), "happy": (2, 0), "surprised": (3, 0), "trying": (0, 1)}
PRINT_BLOCKS = [(1, 1), (2, 1), (3, 1), (0, 2), (1, 2), (2, 2), (3, 2)]
SWATCH_BLOCKS = [(0, 3), (1, 3), (2, 3), (3, 3)]


class Atlas:
    def __init__(self) -> None:
        self.rgba = np.zeros((SIZE, SIZE, 4), dtype=np.float32)
        self.cells: dict[str, tuple[int, int]] = {}  # key → top-left pixel
        self.prints: dict[str, tuple[int, int]] = {}  # outfit → block

    # ---------------------------------------------------------------- UV helpers (Blender UV: origin bottom-left)

    @staticmethod
    def uv_of_pixel(px: float, py: float) -> tuple[float, float]:
        return px / SIZE, 1.0 - py / SIZE

    def cell_uv(self, key: str) -> tuple[float, float]:
        x, y = self.cells[key]
        return self.uv_of_pixel(x + CELL / 2, y + CELL / 2)

    def block_uv(self, block: tuple[int, int], u: float, v: float, margin: float = 0.06) -> tuple[float, float]:
        """UV of normalised coords (u right, v up, 0..1) inside a 128 px block."""
        bx, by = block
        m = margin
        px = bx * BLOCK + (m + u * (1 - 2 * m)) * BLOCK
        py = by * BLOCK + (1 - (m + v * (1 - 2 * m))) * BLOCK
        return self.uv_of_pixel(px, py)

    # ---------------------------------------------------------------- swatches

    def add_swatch(self, key: str, rgb: tuple[int, int, int], tint: bool) -> None:
        if key in self.cells:
            return
        index = len(self.cells)
        per_block = (BLOCK // CELL) ** 2
        block = SWATCH_BLOCKS[index // per_block]
        local = index % per_block
        x = block[0] * BLOCK + (local % (BLOCK // CELL)) * CELL
        y = block[1] * BLOCK + (local // (BLOCK // CELL)) * CELL
        self.cells[key] = (x, y)
        self.rgba[y:y + CELL, x:x + CELL, :3] = np.array(rgb, dtype=np.float32) / 255.0
        self.rgba[y:y + CELL, x:x + CELL, 3] = 1.0 if tint else 0.0

    # ---------------------------------------------------------------- drawing canvas (supersampled block)

    @staticmethod
    def canvas(bg: tuple[int, int, int], tint: bool) -> np.ndarray:
        c = np.zeros((BLOCK * SS, BLOCK * SS, 4), dtype=np.float32)
        c[..., :3] = np.array(bg, dtype=np.float32) / 255.0
        c[..., 3] = 1.0 if tint else 0.0
        return c

    def put(self, block: tuple[int, int], canvas: np.ndarray) -> None:
        small = canvas.reshape(BLOCK, SS, BLOCK, SS, 4).mean(axis=(1, 3))
        bx, by = block
        self.rgba[by * BLOCK:(by + 1) * BLOCK, bx * BLOCK:(bx + 1) * BLOCK] = small

    def to_bytes(self) -> bytes:
        return (np.clip(self.rgba, 0, 1) * 255.0 + 0.5).astype(np.uint8).tobytes()


# ---------------------------------------------------------------- shape masks on a supersampled canvas
# Canvas coordinates: u right, v up, both 0..1.

def _grid(n: int) -> tuple[np.ndarray, np.ndarray]:
    t = (np.arange(n, dtype=np.float32) + 0.5) / n
    u, v = np.meshgrid(t, 1.0 - t)
    return u, v


def paint(canvas: np.ndarray, mask: np.ndarray, rgb: tuple[int, int, int], alpha_mask: float = 0.0) -> None:
    col = np.array(rgb, dtype=np.float32) / 255.0
    canvas[mask, :3] = col
    canvas[mask, 3] = alpha_mask


def ellipse(n: int, cu: float, cv: float, ru: float, rv: float, rot: float = 0.0) -> np.ndarray:
    u, v = _grid(n)
    du, dv = u - cu, v - cv
    c, s = math.cos(rot), math.sin(rot)
    x = du * c + dv * s
    y = -du * s + dv * c
    return (x / ru) ** 2 + (y / rv) ** 2 <= 1.0


def stroke(n: int, points: list[tuple[float, float]], width: float) -> np.ndarray:
    """Round-capped polyline of half-width `width`."""
    u, v = _grid(n)
    mask = np.zeros(u.shape, dtype=bool)
    for (u0, v0), (u1, v1) in zip(points[:-1], points[1:]):
        du, dv = u1 - u0, v1 - v0
        ll = du * du + dv * dv or 1e-9
        t = np.clip(((u - u0) * du + (v - v0) * dv) / ll, 0.0, 1.0)
        d2 = (u - (u0 + t * du)) ** 2 + (v - (v0 + t * dv)) ** 2
        mask |= d2 <= width * width
    return mask


def arc(cu: float, cv: float, ru: float, rv: float, a0: float, a1: float, steps: int = 24) -> list[tuple[float, float]]:
    return [(cu + ru * math.cos(a0 + (a1 - a0) * i / steps), cv + rv * math.sin(a0 + (a1 - a0) * i / steps))
            for i in range(steps + 1)]


def polygon(n: int, pts: list[tuple[float, float]]) -> np.ndarray:
    u, v = _grid(n)
    inside = np.zeros(u.shape, dtype=bool)
    j = len(pts) - 1
    for i in range(len(pts)):
        ui, vi = pts[i]
        uj, vj = pts[j]
        cond = ((vi > v) != (vj > v)) & (u < (uj - ui) * (v - vi) / ((vj - vi) or 1e-9) + ui)
        inside ^= cond
        j = i
    return inside


def star_points(cu: float, cv: float, r_out: float, r_in: float) -> list[tuple[float, float]]:
    pts = []
    for i in range(10):
        a = math.pi / 2 + i * math.pi / 5
        r = r_out if i % 2 == 0 else r_in
        pts.append((cu + r * math.cos(a), cv + r * math.sin(a)))
    return pts


# ---------------------------------------------------------------- faces

def draw_face(atlas: Atlas, expression: str, col: dict[str, tuple[int, int, int]], geo: dict) -> None:
    """One expression on the tinted skin swatch colour (× skin tone = the head skin, so the patch blends in)."""
    n = BLOCK * SS
    c = Atlas.canvas(col["skin"], tint=True)
    ex, ey = geo["eye_dx"], geo["eye_v"]
    rw, rh = geo["eye_rw"], geo["eye_rh"]
    lash = geo["lash"]
    # blush first (under everything)
    for sx in (-1, 1):
        paint(c, ellipse(n, 0.5 + sx * geo["cheek_dx"], geo["cheek_v"], geo["cheek_rw"], geo["cheek_rh"]), col["cheek"])
    for sx in (-1, 1):
        cu = 0.5 + sx * ex
        if expression in ("neutral", "surprised"):
            k = 1.18 if expression == "surprised" else 1.0
            paint(c, ellipse(n, cu, ey, rw * k, rh * k), col["eye_white"])
            paint(c, ellipse(n, cu, ey - rh * 0.08, rw * 0.78 * k, rh * 0.82 * k), col["eye_iris_dark"])
            paint(c, ellipse(n, cu, ey - rh * 0.22, rw * 0.62 * k, rh * 0.5 * k), col["eye_iris"])
            paint(c, ellipse(n, cu, ey - rh * 0.05, rw * 0.34 * k, rh * 0.38 * k), col["eye"])
            paint(c, ellipse(n, cu - sx * rw * 0.28, ey + rh * 0.28, rw * 0.26 * k, rh * 0.22 * k), col["eye_light"])
            paint(c, ellipse(n, cu + sx * rw * 0.26, ey - rh * 0.34, rw * 0.13 * k, rh * 0.11 * k), col["eye_light"])
            # bold upper lash line + a small flick at the outer corner
            paint(c, stroke(n, arc(cu, ey, rw * 1.02 * k, rh * 1.02 * k, math.radians(15), math.radians(165)), lash),
                  col["eye"])
            paint(c, stroke(n, [(cu + sx * rw * 0.95 * k, ey + rh * 0.35 * k),
                                (cu + sx * rw * 1.25 * k, ey + rh * 0.55 * k)], lash * 0.8), col["eye"])
        elif expression in ("blink", "happy"):
            # closed eye: a soft arc (blink: down-curve, happy: ^ ^)
            a0, a1 = (math.radians(200), math.radians(340)) if expression == "blink" else (math.radians(20), math.radians(160))
            vv = ey - rh * 0.15 if expression == "blink" else ey - rh * 0.2
            paint(c, stroke(n, arc(cu, vv, rw * 0.95, rh * 0.6, a0, a1), lash * 1.05), col["eye"])
        elif expression == "trying":
            # > < squeezed eyes
            d = sx
            paint(c, stroke(n, [(cu - d * rw * 0.8, ey + rh * 0.55), (cu + d * rw * 0.75, ey),
                                (cu - d * rw * 0.8, ey - rh * 0.55)], lash * 1.05), col["eye"])
        # short brows
        bv = ey + rh * (1.5 if expression == "surprised" else 1.3)
        tilt = 0.05 if expression == "trying" else 0.0
        brow = arc(cu, bv - rh * 0.25, rw * 0.5, rh * 0.25, math.radians(35), math.radians(145), 12)
        brow = [(u, v + (u - cu) * sx * tilt * 4) for (u, v) in brow]
        paint(c, stroke(n, brow, lash * 0.55), col["brow"])
    mv = geo["mouth_v"]
    if expression in ("neutral", "blink"):
        paint(c, stroke(n, arc(0.5, mv + 0.03, 0.06, 0.04, math.radians(200), math.radians(340)), lash * 0.7), col["mouth"])
    elif expression == "happy":
        m = polygon(n, arc(0.5, mv + 0.035, 0.085, 0.085, math.radians(180), math.radians(360)))
        paint(c, m, col["mouth"])
        paint(c, ellipse(n, 0.5, mv - 0.02, 0.045, 0.02), col["tongue"])
    elif expression == "surprised":
        paint(c, ellipse(n, 0.5, mv, 0.04, 0.05), col["mouth"])
    elif expression == "trying":
        paint(c, stroke(n, [(0.44, mv), (0.47, mv + 0.015), (0.5, mv), (0.53, mv + 0.015), (0.56, mv)], lash * 0.6),
              col["mouth"])
        # sweat drop on the character's right temple (viewer's left)
        drop = polygon(n, [(0.14, 0.86)] + arc(0.14, 0.76, 0.045, 0.06, math.radians(200), math.radians(-20 + 360))[::-1])
        drop |= ellipse(n, 0.14, 0.76, 0.045, 0.05)
        paint(c, drop, col["sweat"])
        paint(c, ellipse(n, 0.128, 0.77, 0.012, 0.018), col["eye_light"])
    atlas.put(FACE_BLOCKS[expression], c)


# ---------------------------------------------------------------- chest prints

def draw_print(atlas: Atlas, block: tuple[int, int], kind: str, col: dict[str, tuple[int, int, int]]) -> None:
    n = BLOCK * SS
    c = Atlas.canvas(col["top"], tint=False)
    if kind == "star":
        paint(c, polygon(n, star_points(0.5, 0.56, 0.24, 0.1)), col["emblem"])
    elif kind == "stripe":
        u, v = _grid(n)
        paint(c, (v > 0.46) & (v < 0.62), col["emblem"])
        paint(c, (v > 0.4) & (v < 0.44), col["emblem2"])
    elif kind == "buttons":
        paint(c, stroke(n, [(0.5, 0.05), (0.5, 0.98)], 0.012), col["emblem2"])
        for vv in (0.25, 0.5, 0.75):
            for du in (-0.08, 0.08):
                paint(c, ellipse(n, 0.5 + du, vv, 0.035, 0.035), col["emblem"])
    elif kind == "pockets":
        for cu in (0.3, 0.7):
            paint(c, polygon(n, [(cu - 0.13, 0.62), (cu + 0.13, 0.62), (cu + 0.13, 0.32), (cu - 0.13, 0.32)]), col["emblem"])
            paint(c, polygon(n, [(cu - 0.14, 0.66), (cu + 0.14, 0.66), (cu + 0.14, 0.56), (cu - 0.14, 0.56)]), col["emblem2"])
    elif kind == "badge":
        paint(c, stroke(n, [(0.62, 0.62), (0.62, 0.38), (0.84, 0.38), (0.84, 0.62)], 0.012), col["emblem2"])
        paint(c, ellipse(n, 0.32, 0.56, 0.07, 0.07), col["emblem"])
    elif kind == "heart":
        h = ellipse(n, 0.44, 0.58, 0.08, 0.08) | ellipse(n, 0.56, 0.58, 0.08, 0.08)
        h |= polygon(n, [(0.37, 0.56), (0.63, 0.56), (0.5, 0.38)])
        paint(c, h, col["emblem"])
    atlas.put(block, c)
