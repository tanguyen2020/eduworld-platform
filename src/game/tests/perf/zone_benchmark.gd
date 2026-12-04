extends Node
## TEST-ONLY benchmark scene of a subject zone (F093-AC-03, TC-PERF-018; PERFORMANCE_BUDGET §7 row "Vùng môn học /
## khám phá", CONFIG_DEFAULTS `scene_budget_zone`, `perf_budget_tolerance_ci`). Same method as the Main Hub benchmark
## (main_hub_benchmark.gd: static stats headless, the engine's per-frame primitives / draw calls with a renderer):
##   godot --path src/game --rendering-method mobile --resolution 1280x720 res://tests/perf/ZoneBenchmark.tscn \
##         -- --area=learning_zone.math --seconds=12
## and `--rendering-method gl_compatibility` for the Web renderer. Prints one JSON line and quits.
## F138 (TC-PERF-027, F138-AC-25/27): `--avatars=40` fills the area with 40 TEST-ONLY remote players in their heaviest
## looks (every accessory slot; all hair, outfits, skin tones, hair colours, body types), walking in place on a
## spiral 1.5–29 m around the player, drawn by the RemotePlayerSync LOD rule of `--preset` (default medium:
## `full_characters` closest in full — textured LOD0/1/2 by distance —, the rest impostors); the report adds the
## textured avatar count and the unique materials of their meshes; `--kit=code` draws the crowd with the F068 code avatars. Hub budget: `scene_budget_hub` (≤ 150k / 100).

const HubBench := preload("res://tests/perf/main_hub_benchmark.gd")
## `scene_budget_zone` (Mobile/Web, preset medium): visible primitives, draw calls, dynamic bodies; +5 % CI tolerance.
const BUDGET_TRIANGLES: int = 120000
const BUDGET_DRAW_CALLS: int = 90
const BUDGET_DYNAMIC_BODIES: int = 50
const TOLERANCE: float = 1.05
const ZONES_DIR: String = "res://scenes/world/zones"
const DEFAULT_SECONDS: float = 12.0
## F138: TEST-ONLY crowd of the 40-avatar benchmark.
const REMOTE_PLAYER: String = "res://scenes/character/RemotePlayer.tscn"
const AVATAR_CENTER: Vector3 = Vector3(0, 0, 10)
const HAIRS: PackedStringArray = ["hair_bob_01", "hair_braids_01", "hair_curly_01", "hair_ponytail_01", "hair_short_01",
	"hair_spiky_01"]
const OUTFITS: PackedStringArray = ["outfit_casual_01", "outfit_explorer_01", "outfit_rain_01", "outfit_school_01",
	"outfit_sport_01", "outfit_star_01"]
const BODIES: PackedStringArray = ["kid_a", "kid_b", "kid_c", "kid_d"]
const HEAVIEST_ACCESSORIES: Array = [{"slot": "head", "item_id": "acc_cap_star"},
	{"slot": "face", "item_id": "acc_glasses_round"}, {"slot": "back", "item_id": "acc_backpack_owl"},
	{"slot": "hand", "item_id": "acc_flag_small"}]

@export var area: String = "learning_zone.math"

var zone: Node3D = null
var seconds: float = DEFAULT_SECONDS
var load_ms: int = 0
var avatars: int = 0
var preset: String = QualityPolicy.MEDIUM
var crowd: Array[RemotePlayer] = []
var _frames: PackedFloat32Array = PackedFloat32Array()
var _primitives: Array[int] = []
var _draw_calls: Array[int] = []
var _elapsed: float = 0.0


static func zone_path(area_id: String) -> String:
	return "%s/%s/Zone.tscn" % [ZONES_DIR, area_id.replace(".", "_")]


func _ready() -> void:
	for arg: String in OS.get_cmdline_user_args():
		if arg.begins_with("--seconds="):
			seconds = arg.trim_prefix("--seconds=").to_float()
		elif arg.begins_with("--area=") and RegEx.create_from_string("^[a-z0-9_.]{1,64}$").search(arg.trim_prefix("--area=")) != null:
			area = arg.trim_prefix("--area=")
		elif arg.begins_with("--avatars="):
			avatars = clampi(arg.trim_prefix("--avatars=").to_int(), 0, 60)
		elif arg == "--playground=off":
			# F140: the zone with the F094 fallback instead of the imported playground (before/after numbers).
			TexturedKit.unavailable.append("prop_playground_slide_a")
		elif arg == "--kit=code":
			TexturedKit.enabled = false  # F138: the same crowd with the F068 code avatars (before/after)
		elif arg.begins_with("--preset=") and arg.trim_prefix("--preset=") in QualityPolicy.PRESET_NAMES:
			preset = arg.trim_prefix("--preset=")
	# Every run measures the preset asked for (default Trung bình), with or without the crowd.
	QualityManager.apply_preset(preset, false)
	var started: int = Time.get_ticks_msec()
	zone = (load(zone_path(area)) as PackedScene).instantiate() as Node3D
	add_child(zone)
	if avatars > 0:
		var player: Node3D = (zone as ZoneRoot).player if zone is ZoneRoot else null
		crowd = spawn_avatars(zone, avatars, player.global_position if player != null else AVATAR_CENTER, preset)
	load_ms = Time.get_ticks_msec() - started
	set_process(DisplayServer.get_name() != "headless" and get_tree().current_scene == self)


func _process(delta: float) -> void:
	_elapsed += delta
	_frames.append(delta * 1000.0)
	_primitives.append(RenderingServer.get_rendering_info(RenderingServer.RENDERING_INFO_TOTAL_PRIMITIVES_IN_FRAME))
	_draw_calls.append(RenderingServer.get_rendering_info(RenderingServer.RENDERING_INFO_TOTAL_DRAW_CALLS_IN_FRAME))
	var rig: CameraRig = (zone as ZoneRoot).player.get("camera_rig") as CameraRig if (zone as ZoneRoot).player != null else null
	if rig != null:
		rig.set_yaw(_elapsed / seconds * TAU)
	if _elapsed >= seconds:
		set_process(false)
		print(JSON.stringify(report()))
		get_tree().quit()


func report() -> Dictionary:
	var out: Dictionary = {
		"scene": area, "load_ms": load_ms, "frames": _frames.size(),
		"fps_p50": QualityPolicy.fps_p50(_frames), "fps_p10": QualityPolicy.fps_p10(_frames),
		"frame_ms_p95": QualityPolicy.percentile(_frames, 95.0),
		"max_primitives": _primitives.max() if not _primitives.is_empty() else 0,
		"max_draw_calls": _draw_calls.max() if not _draw_calls.is_empty() else 0,
		"p50_primitives": _median(_primitives), "p50_draw_calls": _median(_draw_calls),
		"static": HubBench.scene_stats(zone), "preset": QualityManager.preset,
		"renderer": RenderingServer.get_current_rendering_method(),
	}
	if not crowd.is_empty():
		var textured: int = 0
		var materials: Dictionary = {}
		for rp: RemotePlayer in crowd:
			textured += 1 if rp.avatar.textured else 0
			for mi: MeshInstance3D in rp.avatar.textured_lods() + rp.avatar.face_lods():
				if mi.mesh != null:
					for s: int in mi.mesh.get_surface_count():
						var m: Material = mi.get_active_material(s)
						materials[m.get_meta(&"outline_of", m)] = true  # F138-4: the no-outline copy of LOD1+ is the same preset
		out["avatars"] = crowd.size()
		out["avatars_textured"] = textured
		out["avatar_materials"] = materials.size()
	return out


## TEST-ONLY sample look `i` of the crowd: every accessory slot, cycling hair / outfit / body / skin / hair colour.
static func heavy_look(i: int) -> Dictionary:
	var skins: Array = Art3dTokens.AVATAR_SKIN_TONES.keys()
	var hair_colors: Array = Art3dTokens.AVATAR_HAIR_COLORS.keys()
	return {"schema_version": 1, "body_type": BODIES[i % BODIES.size()], "skin_tone": String(skins[i % skins.size()]),
		"hair": {"item_id": HAIRS[i % HAIRS.size()], "color": String(hair_colors[(i * 3) % hair_colors.size()])},
		"outfit": {"item_id": OUTFITS[(i / HAIRS.size() + i) % OUTFITS.size()]}, "accessories": HEAVIEST_ACCESSORIES.duplicate(true),
		"emote_slots": []}


## TEST-ONLY: `count` remote players around `center` (golden-angle spiral 1.5–29 m), LOD by the RemotePlayerSync rule
## of `quality` (closest `full_characters` in full, FAR beyond 30 m, the rest impostors).
static func spawn_avatars(parent: Node3D, count: int, center: Vector3, quality: String) -> Array[RemotePlayer]:
	var out: Array[RemotePlayer] = []
	var scene: PackedScene = load(REMOTE_PLAYER) as PackedScene
	for i: int in count:
		var rp: RemotePlayer = scene.instantiate() as RemotePlayer
		parent.add_child(rp)
		var who: PublicPlayerModel = PublicPlayerModel.from_dict({"user_id": "7d1e2f3a-4b5c-4d6e-9f0a-%012d" % i,
			"nickname": "Ban %02d" % i, "avatar_config": heavy_look(i), "level": 1 + i % 9})
		rp.setup(1000 + i, who, null)
		var radius: float = 1.5 + 27.5 * sqrt(float(i) / maxf(float(count - 1), 1.0))
		var angle: float = float(i) * 2.399963
		rp.position = center + Vector3(cos(angle) * radius, 0.0, sin(angle) * radius)
		rp.avatar.rotation.y = -angle
		rp.anim_driver.set_locomotion("walk" if i % 3 != 0 else "idle")
		out.append(rp)
	var batch: MultiMeshInstance3D = RemotePlayerSync.new_impostor_batch()
	parent.add_child(batch)
	RemotePlayerSync.assign_lods(out, center, QualityPolicy.full_characters(quality, false), batch,
			QualityPolicy.character_shadow_body(quality))
	return out


## Static cost of one remote player seen from `viewer`: triangles and passes (surfaces × material passes) of the LOD
## drawn at that distance (textured), every visible mesh (code avatar: the merged mesh + face, F138-4), or the impostor
## (no pass when it is an instance of the shared impostor MultiMesh).
static func avatar_cost(rp: RemotePlayer, viewer: Vector3) -> Dictionary:
	var triangles: int = 0
	var passes: int = 0
	var d: float = rp.global_position.distance_to(viewer)
	var meshes: Array[MeshInstance3D] = []
	if rp.lod == RemotePlayer.Lod.IMPOSTOR and rp.batched_impostor and not rp.avatar.textured:
		# F138-4: one instance of the shared impostor MultiMesh (its single draw call is counted once by the caller).
		return {"triangles": rp.impostor.mesh.get_faces().size() / 3 if rp.impostor.mesh != null else 0, "passes": 0, "distance": d}
	if rp.lod == RemotePlayer.Lod.IMPOSTOR or (rp.avatar.textured and d >= rp.impostor.visibility_range_begin
			and rp.impostor.visibility_range_begin > 0.0):
		meshes.append(rp.impostor)
	elif rp.avatar.textured:
		for mi: MeshInstance3D in rp.avatar.textured_lods() + rp.avatar.face_lods():
			if d >= mi.visibility_range_begin and (mi.visibility_range_end <= 0.0 or d < mi.visibility_range_end):
				meshes.append(mi)
	else:
		for node: Node in rp.avatar.find_children("*", "MeshInstance3D", true, false):
			if (node as MeshInstance3D).is_visible_in_tree():
				meshes.append(node as MeshInstance3D)
	var shadow_passes: int = 0
	for mi: MeshInstance3D in meshes:
		if mi.mesh == null:
			continue
		# Sun shadow pass: one draw per surface of every casting mesh (a ShadowBody replaces the avatar's own casters).
		if mi.cast_shadow != GeometryInstance3D.SHADOW_CASTING_SETTING_OFF:
			shadow_passes += mi.mesh.get_surface_count()
		# Main pass only below (as scene_stats): a shadow-only mesh draws nothing there.
		if mi.cast_shadow == GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY:
			continue
		triangles += mi.mesh.get_faces().size() / 3
		for s: int in mi.mesh.get_surface_count():
			passes += HubBench.material_passes(mi.material_override if mi.material_override != null else mi.get_active_material(s))
	return {"triangles": triangles, "passes": passes, "shadow_passes": shadow_passes, "distance": d}


static func _median(values: Array[int]) -> int:
	if values.is_empty():
		return 0
	var sorted: Array[int] = values.duplicate()
	sorted.sort()
	return sorted[sorted.size() / 2]
