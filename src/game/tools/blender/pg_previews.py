# SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0102, ADR-0107).
"""Preview images of the F140 playground for owner review (ADR-0107 §7; F140-AC-14), called by
`render_previews.py -- --target=playground [--only=…]`.

Cycles (EEVEE Next of Blender 4.5 loses the sun shadows of this scene in background renders — research R4): atlas colour
on a diffuse surface + the ink outline of the F138 previews (inverted hull, culled with Backfacing), sun/sky/fog/ambient from the zone's environment tokens (`social_zone` uses `env.hub.*`, `light.*` —
WORLD_RENDERING §7) and the sun direction of `social_zone/Zone.tscn`. The scene is assembled from
playground_layout.json and the committed `.glb` (LOD0), with F138 kids (1.1–1.4 m) for scale. Writes JPEG/MP4 into
specs/140-playground-3d/screenshots/: overview (high iso), entrance, child-eye level, golden hour, top-down map with the
clearance overlay, contact sheets per module family, a short flythrough.
"""
from __future__ import annotations

import json
import math
import os
import random

import bmesh
import bpy
from mathutils import Euler, Matrix, Vector

import eduworld_blender as eb

HERE = os.path.dirname(os.path.abspath(__file__))
MODELS = os.path.join(eb.repo_root(), "src", "game", "assets", "models")
OUT = os.path.join(eb.repo_root(), "specs", "140-playground-3d", "screenshots")
CHR_KIT = os.path.join(MODELS, "chr", "textured")
SUN_GODOT = Vector((0.4330127, 0.5, 0.75))  # +Z basis of the Sun in social_zone/Zone.tscn (light travels along −Z)
# preview light calibration (Blender irradiance): lit ground ≈ 1.0 × albedo, cast shadow ≈ 0.55 × albedo (cool tint)
SUN_SCALE = 2.7
FILL_SKY = 5.2
FILL_BOUNCE = 1.0


def g2b(x: float, y: float, z: float) -> Vector:
    """Godot (x east, y up, z south) → Blender (x, −z, y)."""
    return Vector((x, -z, y))


class Playground:
    def __init__(self, rp, out: str = OUT) -> None:
        self.rp = rp  # render_previews module (F138 character previews: avatar, clip, material)
        self.out = out
        os.makedirs(out, exist_ok=True)
        self.tok = eb.Tokens()
        with open(os.path.join(HERE, "playground_layout.json"), encoding="utf-8") as f:
            self.layout = json.load(f)
        with open(os.path.join(HERE, "playground_recipe.json"), encoding="utf-8") as f:
            self.recipe = json.load(f)
        self.chr = rp.Previews(CHR_KIT, out)

    # ------------------------------------------------------------------ scene

    def scene(self, w: int, h: int, mood: str = "day", context: bool = True, samples: int = 48) -> None:
        eb.reset_scene()
        self.lib: dict = {}
        sc = bpy.context.scene
        # Cycles: EEVEE Next (4.5) drops the sun shadows of this scene in background renders (virtual shadow pages)
        sc.render.engine = "CYCLES"
        sc.cycles.device = "CPU"
        sc.cycles.samples = samples
        sc.cycles.use_denoising = True
        sc.cycles.max_bounces = 3
        sc.cycles.diffuse_bounces = 2
        sc.cycles.glossy_bounces = 0
        sc.cycles.transparent_max_bounces = 4
        sc.cycles.seed = 140
        sc.render.threads_mode = "FIXED"
        sc.render.threads = 6  # leave cores free on the work machine
        sc.render.resolution_x, sc.render.resolution_y = w, h
        sc.render.resolution_percentage = self.pct
        sc.eevee.taa_render_samples = samples
        sc.eevee.use_shadows = True
        sc.eevee.shadow_ray_count = 2
        sc.eevee.shadow_step_count = 8
        sc.view_settings.view_transform = "Standard"
        sc.view_settings.look = "None"
        sc.view_settings.exposure = 0.15
        self.mood = mood
        sky_top = self.tok.rgb8("env.hub.sky_top")
        horizon = self.tok.rgb8("env.hub.sky_horizon")
        fog = self.tok.rgb8("env.hub.fog_color")
        sun_col = self.tok.rgb8("light.sun_color")
        if mood == "golden":
            sky_top = _mix(self.tok.rgb8("env.hub.sky_top"), self.tok.rgb8("palette.zone.fog-rose"), 0.45)
            horizon = self.tok.rgb8("palette.zone.fog-warm")
            fog = self.tok.rgb8("palette.zone.fog-rose")
            sun_col = _mix(self.tok.rgb8("light.sun_color"), self.tok.art("leaf_autumn"), 0.45)
        self.fog_rgb = fog
        # world = flat ambient only (light.ambient_*); the visible sky is a dome that lights nothing and casts no shadow
        world = bpy.data.worlds.new("sky")
        sc.world = world
        world.use_nodes = True
        bg = world.node_tree.nodes["Background"]
        bg.inputs["Color"].default_value = eb.srgb_to_linear(_mix(horizon, sky_top, 0.5))
        # ambient comes from two shadowless fill suns (calibrated, tinted by tokens), not from the world
        bg.inputs["Strength"].default_value = 0.0
        self._sky_dome(horizon, sky_top)
        world.mist_settings.start = 18.0 if mood != "map" else 500.0
        world.mist_settings.depth = 70.0
        world.mist_settings.falloff = "QUADRATIC"
        # sun: direction of the zone scene; golden hour = low western sun
        sun = bpy.data.lights.new("sun", "SUN")
        sun.color = eb.srgb_to_linear(sun_col)[:3]
        sun.energy = SUN_SCALE * float(self.tok.raw("light.sun_energy"))
        sun.angle = math.radians(0.6)  # crisp cartoon shadows
        # EEVEE fallback settings (EEVEE Next drops sun shadows with fine texels / wide suns); ignored by Cycles
        sun.shadow_maximum_resolution = 0.15
        sun.use_shadow_jitter = False
        sc.eevee.shadow_resolution_scale = 1.0
        sc.eevee.shadow_pool_size = "1024"
        so = bpy.data.objects.new("sun", sun)
        d = -SUN_GODOT
        direction = Vector((d.x, -d.z, d.y))
        if mood == "golden":
            direction = Vector((0.9, 0.25, -0.2)).normalized()
        so.rotation_euler = direction.to_track_quat("-Z", "Y").to_euler()
        sc.collection.objects.link(so)
        # ambient (light.ambient_color × light.ambient_energy): a sky fill from above and a bounce fill opposite the sun
        amb = float(self.tok.raw("light.ambient_energy"))
        for name, energy, vec in (("fill_sky", FILL_SKY, Vector((0.05, 0.05, -1.0))),
                                  ("fill_bounce", FILL_BOUNCE, Vector((-direction.x, -direction.y, -0.35)))):
            fill = bpy.data.lights.new(name, "SUN")
            tint = _mix(self.tok.rgb8("toon.shadow_tint"), (255, 255, 255), 0.6) if name == "fill_sky" else self.tok.rgb8("light.ambient_color")
            fill.color = eb.srgb_to_linear(tint)[:3]
            fill.energy = energy * amb
            fill.use_shadow = False
            fo = bpy.data.objects.new(name, fill)
            fo.rotation_euler = vec.normalized().to_track_quat("-Z", "Y").to_euler()
            sc.collection.objects.link(fo)
        self.atlas_img = bpy.data.images.load(os.path.join(MODELS, "env", "textured", "env_playground_a_albedo.png"))
        self.atlas_img.alpha_mode = "CHANNEL_PACKED"
        self.mat_env = self._toon("env", self.atlas_img)
        self.mat_ink = self._ink()
        if context:
            self.context()
        self._compositor()

    def _sky_dome(self, horizon, top) -> None:
        bm = bmesh.new()
        bmesh.ops.create_uvsphere(bm, u_segments=48, v_segments=24, radius=110.0)
        bmesh.ops.reverse_faces(bm, faces=bm.faces)
        me = bpy.data.meshes.new("sky_dome")
        bm.to_mesh(me)
        bm.free()
        m = bpy.data.materials.new("sky_dome")
        m.use_nodes = True
        nt = m.node_tree
        nt.nodes.clear()
        tc = nt.nodes.new("ShaderNodeTexCoord")
        sep = nt.nodes.new("ShaderNodeSeparateXYZ")
        rng = nt.nodes.new("ShaderNodeMapRange")
        rng.inputs["From Min"].default_value = -10.0
        rng.inputs["From Max"].default_value = 70.0
        mix = nt.nodes.new("ShaderNodeMix")
        mix.data_type = "RGBA"
        mix.inputs["A"].default_value = eb.srgb_to_linear(horizon)
        mix.inputs["B"].default_value = eb.srgb_to_linear(top)
        em = nt.nodes.new("ShaderNodeEmission")
        out = nt.nodes.new("ShaderNodeOutputMaterial")
        nt.links.new(tc.outputs["Object"], sep.inputs[0])
        nt.links.new(sep.outputs["Z"], rng.inputs["Value"])
        nt.links.new(rng.outputs["Result"], mix.inputs["Factor"])
        nt.links.new(mix.outputs["Result"], em.inputs[0])
        nt.links.new(em.outputs[0], out.inputs[0])
        me.materials.append(m)
        ob = bpy.data.objects.new("sky_dome", me)
        ob.visible_shadow = False
        ob.visible_diffuse = False
        ob.visible_glossy = False
        ob.visible_transmission = False
        ob.visible_volume_scatter = False
        bpy.context.scene.collection.objects.link(ob)
        self.sky = ob

    def _toon(self, name: str, image):
        """Soft cartoon material: atlas colour on a diffuse surface (reliable cast shadows);
        the cool shadow tint comes from the sky fill (toon.shadow_tint), the ink outline from the inverted hull."""
        m = bpy.data.materials.new(name)
        m.use_nodes = True
        nt = m.node_tree
        nt.nodes.clear()
        out = nt.nodes.new("ShaderNodeOutputMaterial")
        tex = nt.nodes.new("ShaderNodeTexImage")
        tex.image = image
        tex.interpolation = "Linear"
        diff = nt.nodes.new("ShaderNodeBsdfDiffuse")
        nt.links.new(tex.outputs["Color"], diff.inputs["Color"])
        nt.links.new(diff.outputs[0], out.inputs[0])
        return m

    def _ink(self):
        m = bpy.data.materials.new("ink")
        m.use_nodes = True
        nt = m.node_tree
        nt.nodes.clear()
        out = nt.nodes.new("ShaderNodeOutputMaterial")
        em = nt.nodes.new("ShaderNodeEmission")
        em.inputs[0].default_value = eb.srgb_to_linear(self.tok.rgb8("outline.color"))
        _cull(nt, em, out)
        return m

    def _flat(self, name: str, rgb, alpha: float = 1.0):
        m = bpy.data.materials.new(name)
        m.use_nodes = True
        nt = m.node_tree
        nt.nodes.clear()
        out = nt.nodes.new("ShaderNodeOutputMaterial")
        em = nt.nodes.new("ShaderNodeEmission")
        em.inputs[0].default_value = eb.srgb_to_linear(rgb)
        if alpha < 1.0:
            tr = nt.nodes.new("ShaderNodeBsdfTransparent")
            mx = nt.nodes.new("ShaderNodeMixShader")
            mx.inputs[0].default_value = alpha
            nt.links.new(tr.outputs[0], mx.inputs[1])
            nt.links.new(em.outputs[0], mx.inputs[2])
            nt.links.new(mx.outputs[0], out.inputs[0])
            m.surface_render_method = "BLENDED"
        else:
            nt.links.new(em.outputs[0], out.inputs[0])
        return m

    def _compositor(self) -> None:
        """Depth fog with the zone fog colour (mist pass), like the in-game Environment fog."""
        sc = bpy.context.scene
        bpy.context.view_layer.use_pass_mist = True
        sc.use_nodes = True
        nt = sc.node_tree
        nt.nodes.clear()
        rl = nt.nodes.new("CompositorNodeRLayers")
        mix = nt.nodes.new("CompositorNodeMixRGB")
        mix.blend_type = "MIX"
        mul = nt.nodes.new("CompositorNodeMath")
        mul.operation = "MULTIPLY"
        mul.inputs[1].default_value = 0.55
        comp = nt.nodes.new("CompositorNodeComposite")
        nt.links.new(rl.outputs["Mist"], mul.inputs[0])
        nt.links.new(mul.outputs[0], mix.inputs[0])
        nt.links.new(rl.outputs["Image"], mix.inputs[1])
        mix.inputs[2].default_value = eb.srgb_to_linear(self.fog_rgb)
        nt.links.new(mix.outputs[0], comp.inputs[0])

    # ------------------------------------------------------------------ objects

    def model(self, name: str, lod: int = 0):
        """Mesh data of one committed model (LOD `lod`, or the plain mesh), imported once; collision/seat nodes
        dropped. Returns (mesh, seat empties' local transforms)."""
        key = (name, lod)
        if key in self.lib:
            return self.lib[key]
        path = os.path.join(MODELS, name.split("_")[0], "textured", name + ".glb")
        objs = eb.safe_import(path)
        mesh, seats = None, []
        names = [o.name for o in objs]
        for nm in names:
            o = bpy.data.objects[nm]
            base = o.name.split(".")[0]
            if o.type == "MESH" and (base == name or base == f"{name}_LOD{lod}"):
                mesh = o.data
            elif o.type == "EMPTY" and base.startswith("seat_"):
                seats.append((int(base[5:]), o.matrix_world.copy()))
        for nm in names:
            bpy.data.objects.remove(bpy.data.objects[nm])
        if mesh is None:  # fewer LODs than asked
            return self.model(name, lod - 1)
        mesh.materials.clear()
        mesh.materials.append(self.mat_env)
        mesh.materials.append(self.mat_ink)
        for p in mesh.polygons:
            p.material_index = 0
        seats.sort()
        self.lib[key] = (mesh, [m for _, m in seats])
        return self.lib[key]

    def place(self, name: str, at, yaw: float = 0.0, outline: float = 0.014, lod: int = 0, origin=None):
        mesh, _ = self.model(name, lod)
        ob = bpy.data.objects.new(name, mesh)
        o = origin if origin is not None else (0, 0, 0)
        ob.location = g2b(at[0] + o[0], at[1] + o[1], at[2] + o[2])
        ob.rotation_euler = (0.0, 0.0, math.radians(yaw))
        bpy.context.scene.collection.objects.link(ob)
        if outline:
            sol = ob.modifiers.new("ink", "SOLIDIFY")
            sol.thickness = -outline
            sol.use_flip_normals = True
            sol.material_offset = 1
            sol.use_rim = False
        return ob

    def seat_world(self, item: dict, index: int) -> Matrix:
        _, seats = self.model(item["model"])
        base = Matrix.Translation(g2b(*item["at"])) @ Matrix.Rotation(math.radians(item["yaw"]), 4, "Z")
        return base @ seats[index]

    def _shapes(self, name: str):
        """(collision part polygons, render footprint) of a committed model in layout axes (x east, z south), cached."""
        if not hasattr(self, "_shape_cache"):
            self._shape_cache = {}
        if name in self._shape_cache:
            return self._shape_cache[name]
        path = os.path.join(MODELS, name.split("_")[0], "textured", name + ".glb")
        objs = eb.safe_import(path)
        names = [o.name for o in objs]
        parts, render = [], []
        for nm in names:
            o = bpy.data.objects[nm]
            if o.type != "MESH":
                continue
            pts = [(o.matrix_world @ v.co) for v in o.data.vertices]
            if o.name.split(".")[0].endswith("-colonly"):
                bm = bmesh.new()
                bm.from_mesh(o.data)
                bm.transform(o.matrix_world)
                bmesh.ops.remove_doubles(bm, verts=bm.verts, dist=1e-4)
                seen = set()
                for v in bm.verts:
                    if v.index in seen:
                        continue
                    stack, comp = [v], []
                    seen.add(v.index)
                    while stack:
                        a = stack.pop()
                        comp.append((a.co.x, -a.co.y))
                        for e in a.link_edges:
                            b = e.other_vert(a)
                            if b.index not in seen:
                                seen.add(b.index)
                                stack.append(b)
                    parts.append(_hull(comp))
                bm.free()
            elif not o.name.split(".")[0][-5:-1] == "_LOD" or o.name.split(".")[0].endswith("_LOD0"):
                render += [(p.x, -p.y) for p in pts]
        for nm in names:
            bpy.data.objects.remove(bpy.data.objects[nm])
        self._shape_cache[name] = (parts, _hull(render))
        return self._shape_cache[name]

    def collision_polys(self, name: str) -> list:
        return self._shapes(name)[0]

    def render_poly(self, name: str) -> list:
        return self._shapes(name)[1]

    # ------------------------------------------------------------------ layout

    def context(self) -> None:
        """Zone surroundings for depth (not exported): lawn, the main lane and plaza of social_zone, low far hills."""
        org = self.layout["origin"]
        grass = self._flat_toon("zone_grass", "grass")
        bm = bmesh.new()
        bmesh.ops.create_circle(bm, cap_ends=True, segments=64, radius=70.0)
        me = bpy.data.meshes.new("zone_ground")
        bm.to_mesh(me)
        bm.free()
        me.materials.append(grass)
        ob = bpy.data.objects.new("zone_ground", me)
        ob.location = (0, 0, -0.005)
        bpy.context.scene.collection.objects.link(ob)
        paving = self._flat_toon("zone_paving", "paving")
        lane = bpy.data.meshes.new("lane")
        bm = bmesh.new()
        x0 = -org[0]
        for (cx, cz, w, d) in ((x0, -org[2] + 0.5, 4.0, 47.0), (x0 - 1.0, -4.0 - org[2], 26.0, 3.0)):
            g = bmesh.ops.create_grid(bm, x_segments=1, y_segments=1, size=0.5)
            bmesh.ops.scale(bm, vec=Vector((w, d, 1)), verts=g["verts"])
            bmesh.ops.translate(bm, vec=g2b(cx, 0.006, cz), verts=g["verts"])
        g = bmesh.ops.create_circle(bm, cap_ends=True, segments=48, radius=6.5)
        bmesh.ops.translate(bm, vec=g2b(x0, 0.008, 4.0 - org[2]), verts=g["verts"])
        bm.to_mesh(lane)
        bm.free()
        lane.materials.append(paving)
        lo = bpy.data.objects.new("lane", lane)
        bpy.context.scene.collection.objects.link(lo)
        hill = self._flat_toon("hill", "grass")
        for i, (x, z, r, h) in enumerate(((-40, -45, 22, 9), (-5, -60, 30, 13), (35, -50, 24, 10), (55, 5, 26, 11),
                                          (45, 45, 24, 9), (-50, 20, 26, 10), (5, 62, 28, 9))):
            bm = bmesh.new()
            bmesh.ops.create_uvsphere(bm, u_segments=24, v_segments=12, radius=1.0)
            bmesh.ops.scale(bm, vec=Vector((r, r, h)), verts=bm.verts)
            me = bpy.data.meshes.new(f"hill{i}")
            bm.to_mesh(me)
            bm.free()
            me.materials.append(hill)
            for p in me.polygons:
                p.use_smooth = True
            ho = bpy.data.objects.new(f"hill{i}", me)
            ho.location = g2b(x, -h * 0.35, z)
            bpy.context.scene.collection.objects.link(ho)
        rnd = random.Random(1400)
        species = ["veg_tree_oak_a", "veg_tree_round_a", "veg_pine_round_a", "veg_pine_cone_a", "veg_tree_blossom_a"]
        placed = 0
        while placed < 34:
            a = rnd.uniform(0, math.tau)
            r = rnd.uniform(17, 34)
            x, z = math.cos(a) * r, math.sin(a) * r
            if abs(x + org[0]) < 5 and z < 16:  # keep the lane free
                continue
            self.place(species[placed % len(species)], (x, 0, z), rnd.uniform(0, 360), outline=0.03, lod=1)
            placed += 1

    def _flat_toon(self, name: str, cell: str):
        """Toon material sampling one atlas cell (context ground, hills)."""
        m = self._toon(name, self.atlas_img)
        tex = next(n for n in m.node_tree.nodes if n.type == "TEX_IMAGE")
        uv = self._atlas_uv(cell, 0.6)
        comb = m.node_tree.nodes.new("ShaderNodeCombineXYZ")
        comb.inputs[0].default_value, comb.inputs[1].default_value = uv
        m.node_tree.links.new(comb.outputs[0], tex.inputs["Vector"])
        return m

    def _atlas_uv(self, cell: str, t: float):
        a = self.recipe["atlas"]
        i = list(a["cells"]).index(cell)
        cols = a["size"] // a["cell"]
        c = a["cell"] / a["size"]
        col, row = i % cols, i // cols
        return (col + 0.5) * c, 1.0 - (row + 1) * c + c * (0.12 + 0.76 * t)

    def build(self, scatter: str = "medium", kids: bool = True) -> None:
        L = self.layout
        for gi in L["ground"]:
            self.place(gi["model"], gi["at"], gi["yaw"], outline=0.0)
        for f in L["fence"]:
            self.place(f["model"], f["at"], f["yaw"], outline=0.012)
        for it in L["items"]:
            outline = 0.03 if it["model"].startswith("veg_tree") or it["model"].startswith("veg_pine") else 0.014
            self.place(it["model"], it["at"], it["yaw"], outline=outline)
        if scatter:
            self.scatter(scatter)
        if kids and self.with_kids:
            self.kids()

    def scatter(self, preset: str) -> None:
        """Deterministic scatter (seeded dart throwing): density per m² of the preset, min spacing, away from
        obstacles and path/pad tiles — what the integration draws with MultiMeshInstance3D."""
        blocked = self.footprints(halo=0.25, ground=True)
        for s in self.layout["scatter"]:
            rnd = random.Random(s["seed"])
            (x0, x1), (z0, z1) = s["region"]["x"], s["region"]["z"]
            n = int(round(s["density"][preset] * (x1 - x0) * (z1 - z0)))
            pts = []
            tries = 0
            while len(pts) < n and tries < n * 40:
                tries += 1
                p = (rnd.uniform(x0, x1), rnd.uniform(z0, z1))
                if any(math.hypot(p[0] - q[0], p[1] - q[1]) < s["min_spacing"] for q in pts):
                    continue
                if any(_inside(p, poly) for poly in blocked):
                    continue
                pts.append(p)
                self.place(s["models"][rnd.randrange(len(s["models"]))], (p[0], 0, p[1]), rnd.uniform(0, 360), outline=0.006)

    def footprints(self, halo: float = 0.0, ground: bool = False) -> list:
        """2D footprints (layout x, z) of every collision shape (+ halo), and of path/pad tiles when `ground`."""
        polys = []
        for it in self.layout["fence"] + self.layout["items"]:
            for poly in self.collision_polys(it["model"]):
                polys.append(_offset(_xform(poly, it["at"], it["yaw"]), halo))
        if ground:
            for gi in self.layout["ground"]:
                if "path" in gi["model"] or "softpad" in gi["model"] or "stepping" in gi["model"]:
                    polys.append(_offset(_xform(self.render_poly(gi["model"]), gi["at"], gi["yaw"]), halo))
        return polys

    # ------------------------------------------------------------------ kids (F138 kit, scale 1.1–1.4 m)

    def kids(self) -> None:
        c = self.chr
        c.atlas = self.rp._atlas(CHR_KIT)
        items = {i["id"]: i for i in self.layout["items"]}
        looks = [("school", "bob", "tone_02", "hair_col_01", "happy"), ("sport", "spiky", "tone_05", "hair_col_06", "happy"),
                 ("casual", "braids", "tone_04", "hair_col_02", "neutral"), ("star", "ponytail", "tone_01", "hair_col_04", "happy"),
                 ("explorer", "curly", "tone_06", "hair_col_03", "happy"), ("rain", "short", "tone_03", "hair_col_05", "neutral"),
                 ("sport", "bob", "tone_03", "hair_col_07", "happy"), ("casual", "spiky", "tone_02", "hair_col_08", "neutral")]
        k = 0

        def kid(pose: str, at_b: Vector, yaw_deg: float, body: str = "kid_a"):
            nonlocal k
            o, h, tone, col, ex = looks[k % len(looks)]
            k += 1
            rig = c.avatar(at_b, o, h, tone, col, ex, body=body, yaw=yaw_deg)
            f0, f1 = c.clip(rig, pose)
            return rig, f0

        sit_drop = 0.42  # hips of the F138 rig sit this far below the standing pivot (clip `sit`)
        for item_id, idx in (("swing", 0), ("bench_south_1", 1), ("picnic", 2), ("spring_bee", 0)):
            if item_id not in items:
                continue
            m = self.seat_world(items[item_id], idx)
            loc = m.to_translation() - Vector((0, 0, sit_drop))
            kid("sit", loc, math.degrees(m.to_euler().z))
        for x, z, yaw, pose in ((-5.4, -2.0, -90, "wave"), (-1.6, -2.6, 200, "idle"), (2.2, 0.9, 140, "walk"),
                                (-2.4, 2.4, 30, "clap"), (5.2, 4.9, 160, "idle"), (-9.6, -0.6, -80, "walk")):
            kid(pose, g2b(x, 0, z), yaw, "kid_b" if k % 3 == 0 else "kid_a")
        bpy.context.scene.frame_set(12)
        cycles_kid_materials()

    # ------------------------------------------------------------------ cameras and output

    def camera(self, eye_g, target_g, lens: float = 32, ortho: float | None = None) -> None:
        cam = bpy.data.cameras.new("cam")
        cam.lens = lens
        cam.clip_end = 160
        if ortho:
            cam.type = "ORTHO"
            cam.ortho_scale = ortho
        co = bpy.data.objects.new("cam", cam)
        bpy.context.scene.collection.objects.link(co)
        co.location = g2b(*eye_g)
        co.rotation_euler = (g2b(*target_g) - co.location).to_track_quat("-Z", "Y").to_euler()
        bpy.context.scene.camera = co
        self.cam = co

    def render(self, name: str) -> str:
        sc = bpy.context.scene
        sc.render.image_settings.file_format = "JPEG"
        sc.render.image_settings.quality = 88
        path = os.path.join(self.out, name)
        sc.render.filepath = path
        bpy.ops.render.render(write_still=True)
        print("RENDERED", path)
        return path

    # ------------------------------------------------------------------ shots

    def overview(self) -> None:
        self.scene(1920, 1080)
        self.build()
        self.camera((-15.5, 14.0, 17.5), (0.8, 0.0, 0.8), lens=30)
        self.render("pg_overview_iso.jpg")

    def entrance(self) -> None:
        self.scene(1920, 1080)
        self.build()
        self.camera((-15.0, 2.1, -1.0), (0.0, 0.9, -2.2), lens=26)
        self.render("pg_entrance.jpg")

    def child_eye(self) -> None:
        self.scene(1920, 1080)
        self.build()
        self.camera((-4.8, 1.2, 7.6), (2.5, 1.0, -4.0), lens=22)
        self.render("pg_child_eye.jpg")

    def golden(self) -> None:
        self.scene(1920, 1080, mood="golden")
        self.build()
        self.camera((-17.5, 7.5, 4.5), (2.0, 0.4, 0.5), lens=28)
        self.render("pg_golden_hour.jpg")

    def topdown(self) -> None:
        """Ortho top-down map: models, collision footprints (dark), clearance halos (half the minimum clearance around
        every obstacle: halos that do not overlap ⇒ gap ≥ playground_min_clearance), seats, F071 anchors, gate axis."""
        self.scene(1500, 1800, mood="map", context=True, samples=16)
        bpy.data.objects["sun"].data.use_shadow = False
        self.build(scatter="medium", kids=False)
        cfg = open(os.path.join(eb.repo_root(), "docs", "00-overview", "CONFIG_DEFAULTS.md"), encoding="utf-8").read()
        line = next(l for l in cfg.split("\n") if l.startswith("| `playground_min_clearance` |"))
        clear = float(line.split("|")[2].strip().split(" ")[0].replace(",", "."))
        halo = self._flat("halo", self.tok.art("leaf_autumn"), alpha=0.32)
        foot = self._flat("foot", self.tok.rgb8("outline.color"), alpha=0.7)
        seat = self._flat("seat", self.tok.art("water"))
        anchor = self._flat("anchor", self.tok.art("wall_yellow"))
        z = 3.2
        for it in self.layout["fence"] + self.layout["items"]:
            for poly in self.collision_polys(it["model"]):
                p = _xform(poly, it["at"], it["yaw"])
                self._poly(_offset(p, clear / 2), halo, z)
                self._poly(p, foot, z + 0.01)
            if it.get("keepout"):
                w, d = it["keepout"]
                self._poly(_offset(_xform([(-w / 2, -d / 2), (w / 2, -d / 2), (w / 2, d / 2), (-w / 2, d / 2)], it["at"], it["yaw"]),
                                   clear / 2), halo, z)
        items = {i["id"]: i for i in self.layout["items"]}
        for s in self.layout["seats"]:
            m = self.seat_world(items[s["item"]], s["index"])
            pt = m.to_translation()
            self._poly([(pt.x + 0.16 * math.cos(a), -pt.y + 0.16 * math.sin(a)) for a in [i * math.tau / 12 for i in range(12)]], seat, z + 0.02)
        org = self.layout["origin"]
        for a in self.layout["anchors"]:
            x, zz = a["pos"][0] - org[0], a["pos"][2] - org[2]
            self._poly([(x + 0.45 * math.cos(t), zz + 0.45 * math.sin(t)) for t in [i * math.tau / 16 for i in range(16)]], anchor, z + 0.02)
        gi, go = self.layout["gate"]["inside_point"], self.layout["gate"]["outside_point"]
        self._poly([(go[0], go[2] - 0.08), (gi[0], gi[2] - 0.08), (gi[0], gi[2] + 0.08), (go[0], go[2] + 0.08)], anchor, z + 0.02)
        for i, (mat, text) in enumerate(((halo, f"vùng {clear / 2:.2f} m quanh vật cản (hai vùng không chồng nhau nên cách ≥ {clear:.1f} m)"),
                                         (foot, "va chạm đơn giản hóa (-colonly)"), (seat, "điểm ngồi seat"),
                                         (anchor, "spawn / cổng gió / điểm neo F071 · trục cổng vào"))):
            y0 = 12.8 + i * 0.75
            self._poly([(-16.2, y0 - 0.22), (-15.7, y0 - 0.22), (-15.7, y0 + 0.22), (-16.2, y0 + 0.22)], mat, z + 0.03)
            self._label(text, g2b(-15.4, z + 0.03, y0 + 0.2))
        self.camera((-3.0, 60.0, -0.5), (-3.0, 0.0, -0.5001), ortho=33.0)
        self.cam.rotation_euler = Euler((0, 0, 0))
        self.render("pg_topdown_clearance.jpg")

    def _poly(self, pts, mat, y: float) -> None:
        bm = bmesh.new()
        vs = [bm.verts.new(g2b(x, y, z)) for x, z in pts]
        if len(vs) >= 3:
            bm.faces.new(vs if _area(pts) < 0 else list(reversed(vs)))
        me = bpy.data.meshes.new("poly")
        bm.to_mesh(me)
        bm.free()
        me.materials.append(mat)
        ob = bpy.data.objects.new("poly", me)
        bpy.context.scene.collection.objects.link(ob)

    def sheet(self, name: str, models: list, cols: int, cell: float = 3.2, lens: float = 50, height: float = 1.0) -> None:
        """Contact sheet: every model on the same floor, same light and camera angle; label under each."""
        self.scene(1920, 1080, context=False, samples=32)
        floor = self._flat_toon("floor", "paving_b")
        bm = bmesh.new()
        bmesh.ops.create_grid(bm, x_segments=1, y_segments=1, size=200)
        me = bpy.data.meshes.new("floor")
        bm.to_mesh(me)
        bm.free()
        me.materials.append(floor)
        bpy.context.scene.collection.objects.link(bpy.data.objects.new("floor", me))
        rows = math.ceil(len(models) / cols)
        for i, m in enumerate(models):
            r, c = divmod(i, cols)
            x = (c - (cols - 1) / 2) * cell
            z = (r - (rows - 1) / 2) * cell * 1.05
            spec = self.recipe["models"].get(m, {})
            flat = "module" in spec or spec.get("budget_class") == "terrain"
            self.place(m, (x, 0, z), 0 if flat else 155, outline=0.012)  # fronts (−Z) turned to the camera
            self._label(m.replace("prop_playground_", "").replace("env_playground_", "").replace("veg_", ""),
                        g2b(x, 0.02, z + cell * 0.4))
        w = cols * cell
        d = rows * cell * 1.05
        el = math.radians(38)
        tan_h = 18.0 / 35.0
        dist = 1.08 * max(w / 2 / tan_h, (d * math.sin(el) + height * math.cos(el)) / 2 / (tan_h * 9 / 16))
        self.camera((0, dist * math.sin(el) + height * 0.4, dist * math.cos(el) + 0.2 * cell), (0, height * 0.4, 0.2 * cell), lens=35)
        self.render(name)

    def _label(self, text: str, at: Vector) -> None:
        cu = bpy.data.curves.new("lbl", "FONT")
        cu.body = text
        cu.font = _font()  # Be Vietnam Pro (repo design/fonts, OFL-1.1): Vietnamese diacritics
        cu.size = 0.3
        cu.align_x = "CENTER" if not text.startswith(("vùng", "va chạm", "điểm", "spawn")) else "LEFT"
        ob = bpy.data.objects.new("lbl", cu)
        ob.location = at
        ob.rotation_euler = Euler((0, 0, 0))
        cu.materials.append(self._flat("lbl", self.tok.rgb8("outline.color")))
        bpy.context.scene.collection.objects.link(ob)
        return ob

    def sheets(self) -> None:
        R = self.recipe["models"]
        equipment = ["prop_playground_slide_a", "prop_playground_swing_a", "prop_playground_seesaw_a", "prop_playground_dome_a",
                     "prop_playground_carousel_a", "prop_playground_sandbox_a", "prop_playground_spring_bee_a",
                     "prop_playground_spring_ladybug_a"]
        self.sheet("pg_sheet_equipment.jpg", equipment, 4, cell=5.2, height=1.4)
        props = ["prop_playground_bench_a", "prop_playground_picnic_a", "prop_playground_sign_a", "prop_playground_bin_a",
                 "prop_playground_lamp_a", "prop_playground_planter_a", "env_playground_stump_a", "env_playground_rock_round_a",
                 "env_playground_rock_big_a", "env_playground_stepping_stone_a"]
        self.sheet("pg_sheet_props.jpg", props, 5, cell=3.4, height=1.0)
        veg = [m for m in R if m.startswith("veg_")]
        self.sheet("pg_sheet_vegetation.jpg", veg, 6, cell=3.0, height=1.6)
        modules = ["env_playground_fence_straight_a", "env_playground_fence_post_a", "env_playground_fence_corner_a",
                   "env_playground_gate_a", "env_playground_path_straight_a", "env_playground_path_curve_a",
                   "env_playground_path_tee_a", "env_playground_softpad_round_a", "env_playground_softpad_round_b",
                   "env_playground_softpad_rect_a", "env_playground_softpad_rect_b"]
        self.sheet("pg_sheet_modules.jpg", modules, 4, cell=6.0, height=0.8)

    def lods(self) -> None:
        """LOD0 / LOD1 (/ LOD2) side by side for the heavier models."""
        self.scene(1920, 900, context=False, samples=32)
        floor = self._flat_toon("floor", "paving_b")
        bm = bmesh.new()
        bmesh.ops.create_grid(bm, x_segments=1, y_segments=1, size=200)
        me = bpy.data.meshes.new("floor")
        bm.to_mesh(me)
        bm.free()
        me.materials.append(floor)
        bpy.context.scene.collection.objects.link(bpy.data.objects.new("floor", me))
        rows = [("prop_playground_slide_a", 2, -10.5, 3.8), ("veg_tree_oak_a", 3, 0.0, 2.9), ("prop_playground_dome_a", 2, 10.0, 3.0)]
        for m, n, cx, step in rows:
            for lod in range(n):
                x = cx + (lod - (n - 1) / 2) * step
                self.place(m, (x, 0, 0), 160 if "slide" in m else -25, lod=lod)
                self._label(f"LOD{lod}", g2b(x, 0.02, 2.0))
        self.camera((0, 12.0, 31.0), (0, 1.0, 0), lens=35)
        self.render("pg_lods.jpg")

    def flythrough(self) -> None:
        """6 s, 960×540 (Cycles, 12 samples + denoise): from the plaza through the gate, a slow arc around the playground, ending high."""
        self.scene(960, 540, samples=12)
        self.build()
        sc = bpy.context.scene
        sc.frame_start, sc.frame_end = 1, 180
        self.camera((-18.0, 2.0, -2.0), (0, 1, -2), lens=26)
        cam = self.cam
        target = bpy.data.objects.new("target", None)
        bpy.context.scene.collection.objects.link(target)
        tc = cam.constraints.new("TRACK_TO")
        tc.target = target
        tc.track_axis = "TRACK_NEGATIVE_Z"
        tc.up_axis = "UP_Y"
        keys = [(1, (-18.0, 2.0, -2.0), (-4.0, 1.0, -2.0)), (45, (-9.5, 1.8, -2.0), (0.0, 1.0, -2.0)),
                (90, (-4.0, 4.5, 9.5), (1.0, 0.8, -1.0)), (135, (9.5, 6.5, 11.0), (0.0, 0.5, -2.0)),
                (180, (13.0, 15.0, -12.0), (-0.5, 0.0, 0.5))]
        for f, eye, tgt in keys:
            cam.location = g2b(*eye)
            cam.keyframe_insert("location", frame=f)
            target.location = g2b(*tgt)
            target.keyframe_insert("location", frame=f)
        sc.render.image_settings.file_format = "FFMPEG"
        sc.render.ffmpeg.format = "MPEG4"
        sc.render.ffmpeg.codec = "H264"
        sc.render.ffmpeg.constant_rate_factor = "MEDIUM"
        sc.render.ffmpeg.ffmpeg_preset = "GOOD"
        path = os.path.join(self.out, "pg_flythrough.mp4")
        sc.render.filepath = path
        bpy.ops.render.render(animation=True)
        print("RENDERED", path)


# ---------------------------------------------------------------------- 2D helpers (layout x, z)

def _cull(nt, shader, out) -> None:
    """Backface culling + no shadow for an inverted-hull outline in Cycles."""
    geo = nt.nodes.new("ShaderNodeNewGeometry")
    lp = nt.nodes.new("ShaderNodeLightPath")
    tr = nt.nodes.new("ShaderNodeBsdfTransparent")
    add = nt.nodes.new("ShaderNodeMath")
    add.operation = "MAXIMUM"
    nt.links.new(geo.outputs["Backfacing"], add.inputs[0])
    nt.links.new(lp.outputs["Is Shadow Ray"], add.inputs[1])
    mix = nt.nodes.new("ShaderNodeMixShader")
    nt.links.new(add.outputs[0], mix.inputs[0])
    nt.links.new(shader.outputs[0], mix.inputs[1])
    nt.links.new(tr.outputs[0], mix.inputs[2])
    nt.links.new(mix.outputs[0], out.inputs[0])


def cycles_kid_materials() -> None:
    """F138 preview materials (cel bands through Shader to RGB, EEVEE only) → atlas × tint on a diffuse surface; their
    ink outline gets Cycles culling."""
    for m in bpy.data.materials:
        if not m.use_nodes:
            continue
        nt = m.node_tree
        out = next((n for n in nt.nodes if n.type == "OUTPUT_MATERIAL"), None)
        s2r = next((n for n in nt.nodes if n.type == "SHADERTORGB"), None)
        if out is None:
            continue
        if s2r is not None:
            muls = [n for n in nt.nodes if n.type == "MIX" and n.blend_type == "MULTIPLY"]
            base = next(n for n in muls if n.inputs["A"].links and n.inputs["A"].links[0].from_node.type == "TEX_IMAGE")
            diff = nt.nodes.new("ShaderNodeBsdfDiffuse")
            nt.links.new(base.outputs["Result"], diff.inputs["Color"])
            nt.links.new(diff.outputs[0], out.inputs[0])
        elif m.use_backface_culling and out.inputs[0].links and out.inputs[0].links[0].from_node.type == "EMISSION":
            _cull(nt, out.inputs[0].links[0].from_node, out)


def _font():
    path = os.path.join(eb.repo_root(), "design", "fonts", "BeVietnamPro", "BeVietnamPro-Medium.ttf")
    return bpy.data.fonts.get("BeVietnamPro-Medium") or bpy.data.fonts.load(path)


def _xform(poly, at, yaw):
    a = math.radians(yaw)
    c, s = math.cos(a), math.sin(a)
    return [(x * c + z * s + at[0], -x * s + z * c + at[2]) for x, z in poly]


def _hull(pts):
    p = sorted(set((round(x, 4), round(z, 4)) for x, z in pts))
    if len(p) < 3:
        return p

    def cross(o, a, b):
        return (a[0] - o[0]) * (b[1] - o[1]) - (a[1] - o[1]) * (b[0] - o[0])
    lo, up = [], []
    for q in p:
        while len(lo) >= 2 and cross(lo[-2], lo[-1], q) <= 0:
            lo.pop()
        lo.append(q)
    for q in reversed(p):
        while len(up) >= 2 and cross(up[-2], up[-1], q) <= 0:
            up.pop()
        up.append(q)
    return lo[:-1] + up[:-1]


def _offset(poly, r: float):
    if r <= 0:
        return poly
    pts = []
    for x, z in poly:
        for i in range(12):
            a = i * math.tau / 12
            pts.append((x + r * math.cos(a), z + r * math.sin(a)))
    return _hull(pts)


def _inside(p, poly) -> bool:
    c = False
    j = len(poly) - 1
    for i in range(len(poly)):
        (xi, zi), (xj, zj) = poly[i], poly[j]
        if (zi > p[1]) != (zj > p[1]) and p[0] < (xj - xi) * (p[1] - zi) / (zj - zi) + xi:
            c = not c
        j = i
    return c


def _area(pts) -> float:
    return sum(pts[i][0] * pts[(i + 1) % len(pts)][1] - pts[(i + 1) % len(pts)][0] * pts[i][1] for i in range(len(pts))) / 2


def _mix(a, b, t):
    return tuple(int(round(a[i] * (1 - t) + b[i] * t)) for i in range(3))


def run(rp, flags: dict) -> int:
    p = Playground(rp, flags.get("out", OUT))
    p.pct = int(flags.get("pct", "100"))  # quicker drafts while iterating
    p.with_kids = "nokids" not in flags
    only = set(flags.get("only", "sheets,lods,overview,entrance,child,golden,topdown,video").split(","))
    for key, fn in (("sheets", p.sheets), ("lods", p.lods), ("overview", p.overview), ("entrance", p.entrance),
                    ("child", p.child_eye), ("golden", p.golden), ("topdown", p.topdown), ("video", p.flythrough)):
        if key in only:
            fn()
    return 0
