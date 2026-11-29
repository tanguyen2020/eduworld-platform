# SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0102, ADR-0107).
"""Shared helpers of the EduWorld Blender asset pipeline (F138, F140; WORLD_RENDERING §8.5).

Run only through `blender --background --factory-startup --disable-autoexec --python <script> -- …` so no script
embedded in a downloaded file can run. Downloaded packs are untrusted data: `safe_import` opens model files only
(.glb/.gltf/.fbx/.obj) and refuses `.blend`. Colours come from the design tokens (R32), never from literals in the
recipes. Everything here is deterministic so a rebuild from the same sources gives byte-identical files.
"""
from __future__ import annotations

import hashlib
import json
import os
import struct
import sys
import zlib

import bpy

MODEL_EXTENSIONS = (".glb", ".gltf", ".fbx", ".obj")
TOKEN_FILES = (
    "design/game-tokens/primitive.json",
    "design/game-tokens/semantic.json",
    "design/game-tokens/art3d.json",
    "design/shared-tokens/domain.json",
    "design/shared-tokens/brand.json",
)


def script_args() -> list[str]:
    """Arguments after `--` on the Blender command line."""
    return sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []


def parse_flags(argv: list[str]) -> dict[str, str]:
    """`--key=value` / `--flag` pairs."""
    out: dict[str, str] = {}
    for arg in argv:
        if arg.startswith("--"):
            key, _, value = arg[2:].partition("=")
            out[key] = value if value else "1"
    return out


def repo_root() -> str:
    here = os.path.dirname(os.path.abspath(__file__))
    return os.path.abspath(os.path.join(here, "..", "..", "..", "..", ".."))


def rel(path: str) -> str:
    return os.path.relpath(path, repo_root()).replace("\\", "/")


def sha256_file(path: str) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


# ---------------------------------------------------------------- design tokens

class Tokens:
    """Resolves `{a.b.c}` references across the design token files (DTCG `$value`)."""

    def __init__(self, root: str | None = None) -> None:
        self.tree: dict = {}
        base = root or repo_root()
        for name in TOKEN_FILES:
            path = os.path.join(base, name)
            if os.path.exists(path):
                with open(path, encoding="utf-8") as f:
                    _merge(self.tree, json.load(f))

    def raw(self, path: str):
        node = self.tree
        for part in path.split("."):
            if not isinstance(node, dict) or part not in node:
                raise KeyError(f"design token not found: {path}")
            node = node[part]
        value = node.get("$value") if isinstance(node, dict) else node
        if isinstance(value, str) and value.startswith("{") and value.endswith("}"):
            return self.raw(value[1:-1])
        return value

    def hex(self, path: str) -> str:
        value = self.raw(path)
        if not isinstance(value, str) or not value.startswith("#"):
            raise ValueError(f"token {path} is not a colour: {value!r}")
        return value

    def rgb8(self, path: str) -> tuple[int, int, int]:
        h = self.hex(path).lstrip("#")
        return int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16)

    def art(self, name: str) -> tuple[int, int, int]:
        """Art palette slot (`art.palette.<name>`) or avatar code (`avatar.skin_tone.tone_04`)."""
        if "." in name:
            return self.rgb8(name)
        return self.rgb8(f"art.palette.{name}")


def _merge(dst: dict, src: dict) -> None:
    for k, v in src.items():
        if isinstance(v, dict) and isinstance(dst.get(k), dict):
            _merge(dst[k], v)
        else:
            dst[k] = v


def srgb_to_linear(c8: tuple[int, int, int], alpha: float = 1.0) -> tuple[float, float, float, float]:
    def ch(v: int) -> float:
        x = v / 255.0
        return x / 12.92 if x <= 0.04045 else ((x + 0.055) / 1.055) ** 2.4
    return ch(c8[0]), ch(c8[1]), ch(c8[2]), alpha


# ---------------------------------------------------------------- PNG (deterministic, no metadata)

def write_png_rgba(path: str, width: int, height: int, rgba: bytes) -> None:
    """8-bit RGBA PNG, rows top to bottom, zlib level 9, no ancillary chunks (byte-identical rebuilds)."""
    assert len(rgba) == width * height * 4
    raw = bytearray()
    stride = width * 4
    for y in range(height):
        raw.append(0)
        raw.extend(rgba[y * stride:(y + 1) * stride])

    def chunk(kind: bytes, data: bytes) -> bytes:
        return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data) & 0xFFFFFFFF)

    png = b"\x89PNG\r\n\x1a\n"
    png += chunk(b"IHDR", struct.pack(">IIBBBBB", width, height, 8, 6, 0, 0, 0))
    png += chunk(b"IDAT", zlib.compress(bytes(raw), 9))
    png += chunk(b"IEND", b"")
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "wb") as f:
        f.write(png)


# ---------------------------------------------------------------- scene / import / export

def reset_scene(fps: int = 30) -> None:
    bpy.ops.wm.read_factory_settings(use_empty=True)
    scene = bpy.context.scene
    scene.render.fps = fps
    scene.render.fps_base = 1.0


def safe_import(path: str) -> list:
    """Imports a model file of a downloaded pack and returns the new objects. Never opens `.blend` (it can embed
    Python); refuses anything that is not a model file (ADR-0107 §4)."""
    ext = os.path.splitext(path)[1].lower()
    if ext not in MODEL_EXTENSIONS:
        raise ValueError(f"refusing to open {path}: only {MODEL_EXTENSIONS} files of a pack are read (ADR-0107)")
    before = set(bpy.data.objects)
    if ext in (".glb", ".gltf"):
        bpy.ops.import_scene.gltf(filepath=path)
    elif ext == ".fbx":
        bpy.ops.import_scene.fbx(filepath=path)
    else:
        bpy.ops.wm.obj_import(filepath=path)
    return [o for o in bpy.data.objects if o not in before]


def select_only(objects: list) -> None:
    bpy.ops.object.select_all(action="DESELECT")
    for o in objects:
        o.select_set(True)
    if objects:
        bpy.context.view_layer.objects.active = objects[0]


def export_glb(path: str, objects: list, animations: bool = False) -> None:
    """glTF 2.0 binary, Y-up, no embedded images (materials are remapped by name in Godot), skins kept."""
    os.makedirs(os.path.dirname(path), exist_ok=True)
    select_only(objects)
    kwargs = dict(
        filepath=path,
        export_format="GLB",
        use_selection=True,
        export_yup=True,
        export_apply=False,
        export_texcoords=True,
        export_normals=True,
        export_tangents=False,
        export_materials="EXPORT",
        export_image_format="NONE",
        export_vertex_color="NONE",
        export_skins=True,
        export_all_influences=False,
        export_morph=False,
        export_lights=False,
        export_cameras=False,
        export_extras=True,
        export_animations=animations,
        export_def_bones=False,
    )
    if animations:
        kwargs.update(
            export_animation_mode="ACTIONS",
            export_force_sampling=True,
            export_frame_step=1,
            export_optimize_animation_size=False,
            export_anim_single_armature=True,
            export_reset_pose_bones=True,
            export_bake_animation=False,
        )
    bpy.ops.export_scene.gltf(**kwargs)


def canonical_mesh(me, strict: bool = False) -> None:
    """Stable element order (vertices by position, then edges and faces by their vertices): Decimate and some bmesh ops
    order their output differently from run to run, which would break byte-identical rebuilds (F138-AC-01, F140).
    `strict` (F140) also breaks ties between coincident vertices by their neighbours' positions instead of the input
    index (the F138 kit keeps the original order so its committed files rebuild unchanged)."""
    import bmesh
    bm = bmesh.new()
    bm.from_mesh(me)
    key = lambda co: tuple(round(c, 5) for c in co)  # noqa: E731
    for seq in (bm.verts, bm.edges, bm.faces):
        seq.ensure_lookup_table()
        seq.index_update()
    if strict:
        nb = {v.index: tuple(sorted(key(e.other_vert(v).co) for e in v.link_edges)) for v in bm.verts}
        vr = {v.index: i for i, v in enumerate(sorted(bm.verts, key=lambda v: (key(v.co), nb[v.index], v.index)))}
    else:
        vr = {v.index: i for i, v in enumerate(sorted(bm.verts, key=lambda v: (key(v.co), v.index)))}
    bm.verts.sort(key=lambda v: vr[v.index])
    bm.verts.index_update()
    er = {e.index: i for i, e in enumerate(sorted(bm.edges, key=lambda e: tuple(sorted(v.index for v in e.verts))))}
    bm.edges.sort(key=lambda e: er[e.index])
    fr = {f.index: i for i, f in enumerate(sorted(bm.faces, key=lambda f: (f.material_index, tuple(sorted(v.index for v in f.verts)))))}
    bm.faces.sort(key=lambda f: fr[f.index])
    bm.to_mesh(me)
    bm.free()


def triangle_count(obj) -> int:
    me = obj.data
    me.calc_loop_triangles()
    return len(me.loop_triangles)
