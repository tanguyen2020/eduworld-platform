extends Node
## Worker of tools/capture_anim.gd: the local player, a remote player and every NPC of every zone, each filmed over time.
## Every sequence prints `ANIM <name> <json>`: degrees each bone turned, metres the hips moved, faces shown.

const ZONES_DIR: String = "res://scenes/world/zones"
const AREAS: PackedStringArray = ["main_hub", "learning_zone_math", "learning_zone_vietnamese", "learning_zone_english",
	"learning_zone_science", "learning_zone_history", "practice_zone", "social_zone", "exam_zone", "arena",
	"quest_zone_discovery_ocean", "challenge_mountain"]
## Wider than tall: a portrait window shows the rotate prompt, which pauses the world.
const CELL: Vector2i = Vector2i(480, 400)
const COLUMNS: int = 4
const CELLS: int = 8
const SAMPLE_AVATAR: Dictionary = {
	"body_type": "kid_a", "skin_tone": "tone_03", "hair": {"item_id": "hair_bob_01", "color": "hair_col_02"},
	"outfit": {"item_id": "outfit_casual_01"}, "accessories": [],
}
## Open plaza of the hub where the player sequences are filmed.
const STAGE: Vector3 = Vector3(0, 0, 14.5)

var _out: String = ""
var _tag: String = ""
var _keep_frames: bool = false
var _camera: Camera3D = null
var _zone: Node3D = null


func _arg(args: PackedStringArray, key: String, fallback: String) -> String:
	for a: String in args:
		if a.begins_with("--%s=" % key):
			return a.trim_prefix("--%s=" % key)
	return fallback


func run(args: PackedStringArray) -> int:
	_out = _arg(args, "out", ProjectSettings.globalize_path("user://capture_anim"))
	_tag = _arg(args, "tag", "after")
	_keep_frames = _arg(args, "frames", "off") == "on"
	var only: PackedStringArray = _arg(args, "only", "player,remote,npc").split(",", false)
	var areas: PackedStringArray = _arg(args, "areas", ",".join(AREAS)).split(",", false)
	TexturedKit.enabled = _arg(args, "kit", "code") != "code"
	DirAccess.make_dir_recursive_absolute(_out)
	get_tree().root.size = CELL
	# Out of the way of whoever uses the machine: a resized or hidden window would stop the characters being filmed.
	DisplayServer.window_set_flag(DisplayServer.WINDOW_FLAG_BORDERLESS, true)
	DisplayServer.window_set_flag(DisplayServer.WINDOW_FLAG_RESIZE_DISABLED, true)
	DisplayServer.window_set_size(CELL)
	DisplayServer.window_set_position(Vector2i(-2 * CELL.x, 0))
	QualityManager.apply_preset(_arg(args, "preset", "medium"), false)
	if "player" in only or "remote" in only:
		await _open("main_hub")
		if "player" in only:
			await _film_player()
		if "remote" in only:
			await _film_remote()
		await _close()
	if "npc" in only:
		for area: String in areas:
			await _open(area)
			await _film_npcs()
			await _close()
	return 0


func _open(area: String) -> void:
	_zone = (load("%s/%s/Zone.tscn" % [ZONES_DIR, area]) as PackedScene).instantiate() as Node3D
	get_tree().root.add_child(_zone)
	await _wait(12)
	var player: PlayerController = _zone.get("player") as PlayerController
	if player != null:
		(player.avatar as AvatarBuilder).apply(AvatarConfigModel.from_dict(SAMPLE_AVATAR))
	_camera = Camera3D.new()
	_camera.fov = 34.0
	_zone.add_child(_camera)
	_camera.make_current()


func _close() -> void:
	_zone.queue_free()
	await _wait(3)


func _wait(frames: int) -> void:
	for i: int in frames:
		await get_tree().process_frame


## Films `CELLS` moments `every` frames apart; `aim` is the point looked at, from `offset`, following `target`.
func _film(shot: String, rig: AvatarBuilder, target: Node3D, offset: Vector3, every: int, height: float = 0.68) -> void:
	var sheet: Image = Image.create_empty(CELL.x * COLUMNS, CELL.y * (CELLS / COLUMNS), false, Image.FORMAT_RGB8)
	var first: Array[Quaternion] = []
	var turned: Array[float] = []
	var hips_from: Vector3 = Vector3.ZERO
	var hips_moved: float = 0.0
	var faces: Dictionary = {}
	var paused: int = 0
	for f: int in (CELLS - 1) * every + 1:
		_camera.global_position = target.global_position + Vector3(0, height, 0) + offset
		_camera.look_at(target.global_position + Vector3(0, height, 0), Vector3.UP)
		faces["blink" if rig.blinking else rig.expression] = true
		for b: int in rig.skeleton.get_bone_count():
			var q: Quaternion = rig.skeleton.get_bone_pose_rotation(b)
			if f == 0:
				first.append(q)
				turned.append(0.0)
			turned[b] = maxf(turned[b], rad_to_deg(first[b].angle_to(q)))
		var hips: Vector3 = rig.skeleton.get_bone_global_pose(KidSkeleton.HIPS).origin
		if f == 0:
			hips_from = hips
		hips_moved = maxf(hips_moved, hips.distance_to(hips_from))
		if f % every == 0 or _keep_frames:
			await RenderingServer.frame_post_draw
			var image: Image = get_tree().root.get_texture().get_image()
			image.convert(Image.FORMAT_RGB8)
			if _keep_frames:
				image.save_jpg(_out.path_join("%s-%s-%04d.jpg" % [shot, _tag, f]), 0.9)
			if f % every == 0:
				var n: int = f / every
				sheet.blit_rect(image, Rect2i(Vector2i.ZERO, CELL), Vector2i((n % COLUMNS) * CELL.x, (n / COLUMNS) * CELL.y))
		paused += int(get_tree().paused or not rig.can_process())
		await get_tree().process_frame
	var bones: Dictionary = {}
	for b: int in turned.size():
		bones[rig.skeleton.get_bone_name(b)] = snappedf(turned[b], 0.1)
	bones["hips_moved_m"] = snappedf(hips_moved, 0.001)
	bones["faces"] = faces.keys()
	bones["paused_frames"] = paused  # not 0: the sequence says nothing about the character
	print("ANIM %s %s %s" % [shot, _tag, JSON.stringify(bones)])
	sheet.save_jpg(_out.path_join("%s-%s.jpg" % [shot, _tag]), 0.9)


func _film_player() -> void:
	var p: PlayerController = _zone.get("player") as PlayerController
	var rig: AvatarBuilder = p.avatar as AvatarBuilder
	var front: Vector3 = Vector3(0.9, 0.35, 2.6)
	var side: Vector3 = Vector3(2.6, 0.3, 0.9)
	p.global_position = STAGE
	p.face(PI)
	await _wait(20)
	await _film("player_idle", rig, p, front, 20)
	# The controller moves relative to its camera (yaw PI: "forward" walks towards +Z, towards the lens).
	p.camera_rig.set_yaw(PI)
	for gait: Array in [["player_walk", 0.5], ["player_run", 1.0]]:
		p.global_position = STAGE - Vector3(0, 0, 6)
		p.set_move_input(Vector2(0, float(gait[1])))
		await _wait(30)
		await _film(gait[0] as String, rig, p, side, 3)
		p.set_move_input(Vector2.ZERO)
		await _wait(20)
	p.global_position = STAGE
	await _wait(20)
	p.request_jump()
	await _film("player_jump", rig, p, side + Vector3(0, 0.1, 0.6), 10)
	p.face(PI)
	for emote: String in ["wave", "dance", "celebrate", "clap", "thank"]:
		var visual: ItemVisual = ItemVisual.load_item("emote_" + emote)
		p.anim_driver.play_emote("emote_" + emote, visual.emote_clip if visual != null else null)
		await _film("player_" + emote, rig, p, front, 14)
		await _wait(60)


## A remote player crossing the plaza at 4 m/s: a speed between walk (3) and run (5.5), as a joystick gives.
func _film_remote() -> void:
	var rp: RemotePlayer = (load("res://scenes/character/RemotePlayer.tscn") as PackedScene).instantiate() as RemotePlayer
	_zone.add_child(rp)
	rp.setup(1, PublicPlayerModel.from_dict({"user_id": "7d1e2f3a-4b5c-4d6e-9f0a-000000000001", "nickname": "Bạn 1",
		"level": 2, "avatar_config": SAMPLE_AVATAR.merged({"schema_version": 1, "emote_slots": []})}), null)
	(_zone.get("player") as Node3D).global_position = STAGE + Vector3(8, 0, 0)
	var walker: Callable = func() -> void:
		rp.apply_state({"p": rp.position + Vector3(0, 0, 4.0 / 60.0), "yaw": PI, "anim": "run"}, 1.0 / 60.0)
	rp.position = STAGE - Vector3(0, 0, 7)
	get_tree().process_frame.connect(walker)
	await _wait(30)
	await _film("remote_run_4mps", rp.avatar, rp, Vector3(2.6, 0.3, 0.9), 3)
	get_tree().process_frame.disconnect(walker)
	rp.queue_free()


func _film_npcs() -> void:
	var p: PlayerController = _zone.get("player") as PlayerController
	for node: Node in _zone.find_children("*", "Area3D", true, false):
		var npc: NpcAnchor = node as NpcAnchor
		if npc == null:
			continue
		var shot: String = "%s_%s" % [_zone.scene_file_path.get_base_dir().get_file(), npc.npc_id.trim_prefix("npc.")]
		# In front of the NPC (it is authored facing +Z of its anchor) and a little to its side.
		var front: Vector3 = npc.global_basis * Vector3(0.6, 0.4, 2.7)
		p.global_position = npc.global_position + npc.global_basis * Vector3(0, 0, 12)
		await _wait(30)
		await _film("npc_%s_alone" % shot, npc.rig, npc, front, 40)
		p.global_position = npc.global_position + npc.global_basis * Vector3(-1.6, 0, 1.0)
		p.velocity = Vector3.ZERO
		# Over the shoulder of the student: the NPC turns to it.
		front = npc.global_basis * Vector3(-1.15, 0.4, 2.45)
		await _film("npc_%s_approached" % shot, npc.rig, npc, front, 15)
		await _wait(60)
		npc.interact()
		npc.say(40)  # the DialogueBubble of the hub does this; the bare zone has none
		await _film("npc_%s_talk" % shot, npc.rig, npc, front, 15)
