extends SceneTree
## Review capture of a zone (F093 T004, F094; DESIGN_SYSTEM §9, WORLD_DESIGN §4, §11): renders the zone of `--area` from
## fixed camera shots (the shared subject-zone layout of tools/art/zone_kit.gd, or the shots of `AREA_SHOTS` for a zone
## with its own layout) to JPEG/PNG, before and after the art pass, on the renderer of the run. Needs a renderer (not --headless):
##   godot --path src/game --rendering-method mobile -s res://tools/capture_zone.gd -- --area=learning_zone.math \
##         --out=<dir> [--tag=after] [--preset=medium] [--shots=a,b] [--format=jpg] [--gate=release]
## Display only: the zone runs non-interactive data (a sample avatar on the local player), no network, no server state.

const ZONES_DIR: String = "res://scenes/world/zones"
const SETTLE_FRAMES: int = 12
## Camera shots of the subject-zone layout: name → [position, look-at target, vertical FOV].
const SHOTS: Dictionary = {
	"overview": [Vector3(0, 22, 30), Vector3(0, 0, -8), 55.0],
	"player": [Vector3(0, 3.4, 15.5), Vector3(0, 1.4, 2), 60.0],
	"east": [Vector3(4, 4.5, 2), Vector3(14, 1.0, -7), 60.0],
	"west": [Vector3(-4, 4.5, 2), Vector3(-14, 1.0, -7), 60.0],
	"north": [Vector3(5, 4, -3), Vector3(0, 3.0, -26), 60.0],
}
## Shots of the zones with their own anchor layout (F094): replace the subject-zone shot of the same name.
const AREA_SHOTS: Dictionary = {
	"practice_zone": {
		"east": [Vector3(1, 4.5, 6), Vector3(8, 1.0, -1), 60.0],
		"west": [Vector3(-3, 4.5, 1), Vector3(-12, 1.0, -7), 60.0],
	},
	"social_zone": {
		"east": [Vector3(2, 4.5, 4), Vector3(10, 1.0, -5), 60.0],
		"west": [Vector3(-3, 4.5, 2), Vector3(-13, 0.5, -8), 60.0],
		# F140 T028: the Friendship Playground (overview, from the gate, at a child's eye height) and the fixed parity shot.
		"pg_overview": [Vector3(3, 15, 27), Vector3(15, 0, 9), 55.0],
		"pg_gate": [Vector3(2.5, 2.6, 8.2), Vector3(14, 1.0, 7), 62.0],
		"pg_child_eye": [Vector3(10.2, 1.15, 14.5), Vector3(18, 1.1, 5), 62.0],
		"pg_parity": [Vector3(4, 9, 22), Vector3(15, 0.5, 8), 55.0],
	},
	"quest_zone.discovery_ocean": {
		"east": [Vector3(4, 4.5, 0), Vector3(16, 1.0, -9), 60.0],
		"west": [Vector3(-4, 4.5, 0), Vector3(-16, 1.0, -9), 60.0],
		"north": [Vector3(5, 4, -6), Vector3(0, 3.0, -28), 60.0],
	},
	"challenge_mountain": {
		"east": [Vector3(3, 4.5, -1), Vector3(12, 1.0, -11), 60.0],
		"west": [Vector3(-3, 4.5, -1), Vector3(-11, 1.0, -10), 60.0],
		"north": [Vector3(6, 4, -8), Vector3(0, 4.0, -30), 60.0],
	},
	"exam_zone": {
		"east": [Vector3(-1, 4, 7), Vector3(6, 1.5, -1), 60.0],
		"west": [Vector3(-3, 4.5, 1), Vector3(-11, 1.0, -7), 60.0],
	},
	"arena": {
		"east": [Vector3(1, 4, 8), Vector3(10, 1.5, 0), 60.0],
		"west": [Vector3(-1, 4, 8), Vector3(-9, 1.5, -2), 60.0],
	},
	# F138 T039 (`--shots=npc_*`): close-ups of the three NPC looks (farmer, postie in the hub; scholar in Math).
	"main_hub": {
		"npc_postie": [Vector3(8.2, 1.5, 10.4), Vector3(9, 0.85, 7), 48.0],
		"npc_cloudy": [Vector3(0.8, 1.5, 8.4), Vector3(0, 0.85, 5), 48.0],
	},
	"learning_zone.math": {
		"npc_scholar": [Vector3(0.8, 1.5, 5.4), Vector3(0, 0.85, 2), 48.0],
	},
}
## F140 T028 (`--kids=N`, social_zone): TEST-ONLY children playing in the playground — sitting on seats
## (seat id) or standing/walking/playing an emote at a spot (x, z, yaw°, state) — catalog looks, RemotePlayer scene.
const KID_SEATS: PackedStringArray = ["playground.swing.0", "playground.swing.1", "playground.bench_south_1.0",
	"playground.picnic.1", "playground.spring_bee.0", "playground.seesaw.0"]
const KID_SPOTS: Array = [[11.5, 8.2, -60.0, "walk"], [14.2, 6.6, 160.0, "idle"], [16.6, 11.0, 210.0, "wave"],
	[13.0, 12.2, 30.0, "clap"], [18.9, 6.2, 120.0, "run"], [12.4, 15.2, 0.0, "celebrate"]]
const KID_LOOKS: Array = [["hair_ponytail_01", "hair_col_02", "outfit_casual_01", "tone_02", "kid_a"],
	["hair_short_01", "hair_col_01", "outfit_sport_01", "tone_04", "kid_b"],
	["hair_curly_01", "hair_col_06", "outfit_star_01", "tone_06", "kid_c"],
	["hair_bob_01", "hair_col_03", "outfit_school_01", "tone_01", "kid_d"],
	["hair_spiky_01", "hair_col_04", "outfit_explorer_01", "tone_03", "kid_a"],
	["hair_braids_01", "hair_col_05", "outfit_rain_01", "tone_05", "kid_b"]]

## Sample look of the local player (catalog codes of the F070 fixture; display only).
const SAMPLE_AVATAR: Dictionary = {
	"body_type": "kid_a", "skin_tone": "tone_03", "hair": {"item_id": "hair_bob_01", "color": "hair_col_02"},
	"outfit": {"item_id": "outfit_school_01"}, "accessories": [{"slot": "back", "item_id": "acc_backpack_owl"}],
}


func _initialize() -> void:
	_run.call_deferred()


func _arg(name: String, fallback: String) -> String:
	for arg: String in OS.get_cmdline_user_args():
		if arg.begins_with("--%s=" % name):
			return arg.trim_prefix("--%s=" % name)
	return fallback


func _run() -> void:
	if DisplayServer.get_name() == "headless":
		printerr("capture_zone: needs a renderer (run without --headless)")
		quit(2)
		return
	var area: String = _arg("area", "learning_zone.math")
	var scene_path: String = "%s/%s/Zone.tscn" % [ZONES_DIR, area.replace(".", "_")]
	if RegEx.create_from_string("^[a-z0-9_.]{1,64}$").search(area) == null or not ResourceLoader.exists(scene_path):
		printerr("capture_zone: unknown area %s" % area)
		quit(2)
		return
	var out_dir: String = _arg("out", ProjectSettings.globalize_path("user://capture_zone"))
	var tag: String = _arg("tag", "after")
	var preset: String = _arg("preset", "medium")
	var format: String = _arg("format", "jpg")
	var only: PackedStringArray = _arg("shots", "").split(",", false)
	# F138 hybrid: --kit=code draws the avatars with the F068 code meshes (the release look).
	TexturedKit.enabled = _arg("kit", "textured") != "code"
	# F140: --playground=off shows the F094 fallback corner instead of the imported playground (before/after shots).
	if _arg("playground", "on") == "off":
		TexturedKit.unavailable.append("prop_playground_slide_a")
	# F140/F138 release adoption: --gate=release evaluates the manifest gate as an export build (owner-approved files
	# only: the playground kit, the F068 avatars with the release-adopted clips).
	TexturedKit.release_gate = _arg("gate", "debug") == "release"
	DirAccess.make_dir_recursive_absolute(out_dir)
	var size: PackedStringArray = _arg("size", "1280x720").split("x")
	root.size = Vector2i(size[0].to_int(), size[1].to_int()) if size.size() == 2 else Vector2i(1280, 720)
	DisplayServer.window_set_size(root.size)
	var quality: Node = root.get_node("QualityManager")
	quality.call("apply_preset", preset, false)
	var zone: Node3D = (load(scene_path) as PackedScene).instantiate() as Node3D
	root.add_child(zone)
	for i: int in SETTLE_FRAMES:
		await process_frame
	_dress_player(zone)
	_spawn_kids(zone, clampi(_arg("kids", "0").to_int(), 0, 12))
	# As RemotePlayerSync does for players who join later: the preset's character shadows (ShadowBody) for the kids too.
	(load("res://scripts/world/zone_art_quality.gd") as GDScript).call("apply_character_shadows", zone, preset)
	var camera: Camera3D = Camera3D.new()
	camera.name = "CaptureCamera"
	zone.add_child(camera)
	camera.make_current()
	var slug: String = area.replace("learning_zone.", "").replace(".", "_")
	var count: int = 0
	var shot_names: Array = SHOTS.keys()
	for extra: String in (AREA_SHOTS.get(area, {}) as Dictionary):
		if not extra in shot_names:
			shot_names.append(extra)
	for shot: String in shot_names:
		if (only.is_empty() and (shot.begins_with("pg_") or shot.begins_with("npc_"))) or (not only.is_empty() and not shot in only):
			continue
		var spec: Array = ((AREA_SHOTS.get(area, {}) as Dictionary).get(shot, SHOTS.get(shot))) as Array
		camera.fov = float(spec[2])
		camera.global_position = spec[0] as Vector3
		camera.look_at(spec[1] as Vector3, Vector3.UP)
		for i: int in SETTLE_FRAMES:
			await process_frame
		await RenderingServer.frame_post_draw
		var image: Image = root.get_texture().get_image()
		var path: String = out_dir.path_join("%s_%s_%s%s.%s" % [slug, tag, shot,
				"" if root.size == Vector2i(1280, 720) else "-%dx%d" % [root.size.x, root.size.y], format])
		if format == "png":
			image.save_png(path)
		else:
			image.save_jpg(path, 0.88)
		count += 1
	print("capture_zone: %d images (%s %s, preset %s, %s) in %s" % [
		count, area, tag, preset, RenderingServer.get_current_rendering_method(), out_dir])
	quit(0)


## TEST-ONLY children of the playground shots (F140 T028): sitting on seats, walking, playing emotes.
func _spawn_kids(zone: Node3D, count: int) -> void:
	if count <= 0:
		return
	var seats: Dictionary = {}
	for node: Node in zone.find_children("*", "Area3D", true, false):
		if String(node.get("kind")) == "seat":
			seats[String(node.get("interactable_id"))] = node
	var scene: PackedScene = load("res://scenes/character/RemotePlayer.tscn") as PackedScene
	# Loaded at run time: a main-loop script compiles before the autoloads that the player scripts use.
	var seat_drop: float = float((load("res://scripts/player/player_controller.gd") as GDScript).get_script_constant_map()["SEAT_PIVOT_DROP"])
	for i: int in count:
		var look: Array = KID_LOOKS[i % KID_LOOKS.size()] as Array
		var rp: Node3D = scene.instantiate() as Node3D
		zone.add_child(rp)
		rp.call("setup", 700 + i, PublicPlayerModel.from_dict({"user_id": "7d1e2f3a-4b5c-4d6e-9f0a-%012d" % (700 + i),
			"nickname": "Bạn %d" % (i + 1), "level": 2 + i, "avatar_config": {"schema_version": 1, "body_type": look[4],
			"skin_tone": look[3], "hair": {"item_id": look[0], "color": look[1]}, "outfit": {"item_id": look[2]},
			"accessories": [], "emote_slots": []}}), null)
		var avatar: Node3D = rp.get("avatar") as Node3D
		var driver: Node = rp.get("anim_driver") as Node
		if i < KID_SEATS.size() and seats.has(KID_SEATS[i]):
			var seat: Node3D = seats[KID_SEATS[i]] as Node3D
			var ratio: float = 1.0 if bool(avatar.get("textured")) else TexturedKit.rig_ratio(KidSkeleton.BONE_REST)
			rp.global_position = seat.global_position - Vector3(0, seat_drop * ratio, 0)
			avatar.rotation.y = seat.global_rotation.y
			driver.call("set_locomotion", "sit")
			continue
		var spot: Array = KID_SPOTS[(i - KID_SEATS.size()) % KID_SPOTS.size()] as Array
		rp.global_position = Vector3(float(spot[0]), 0, float(spot[1]))
		avatar.rotation.y = deg_to_rad(float(spot[2]))
		var state: String = String(spot[3])
		if state in ["idle", "walk", "run"]:
			driver.call("set_locomotion", state)
		else:
			rp.call("play_emote", "emote_" + state)


func _dress_player(zone: Node3D) -> void:
	var player: Node = zone.get("player") as Node
	if player == null:
		return
	var rig: AvatarBuilder = player.get_node_or_null("AvatarRig") as AvatarBuilder
	if rig != null:
		rig.apply(AvatarConfigModel.from_dict(SAMPLE_AVATAR))
		rig.rotation.y = PI
