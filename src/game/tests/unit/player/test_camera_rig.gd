extends GdUnitTestSuite
## F096-AC-7 (FR-GAME-003, F062-AC-02, STUDENT_GAME_UX §4): at the spawn point the third-person camera is above and behind
## the player — the SpringArm3D starts inside the rig's pitch range. Before F096 it pointed 20° down into the ground, so
## the first entry to the Hub showed the camera at ground level inside the marker of the welcome sign.
## F148 (CHARACTER_SYSTEM §3): the SpringArm3D masks the physics layer `camera_block` only and sweeps a sphere of radius
## `camera_collision_margin` (F148-AC-01, AC-06); the local player's body is not on `camera_block` (AC-08); the avatar
## meshes turn shadow-only while the camera sphere touches the avatar bounds and come back when it leaves (AC-07); zoom
## and pitch stay in `camera_distance` 4–8 m (default 6) and −10°…−55° read from CharacterDefaults (AC-09, AC-10).

const PLAYER: String = "res://scenes/character/Player.tscn"
const CAMERA_BLOCK_BIT: int = 2
const SAMPLE_AVATAR: Dictionary = {
	"body_type": "kid_a", "skin_tone": "tone_03", "hair": {"item_id": "hair_bob_01", "color": "hair_col_02"},
	"outfit": {"item_id": "outfit_school_01"}, "accessories": [{"slot": "back", "item_id": "acc_backpack_owl"}],
	"emote_slots": ["emote_wave", "emote_clap"],
}


func _player_in_tree() -> PlayerController:
	var world: Node3D = auto_free(Node3D.new()) as Node3D
	add_child(world)
	var player: PlayerController = (load(PLAYER) as PackedScene).instantiate() as PlayerController
	world.add_child(player)
	player.global_position = Vector3(0.0, 0.0, 9.0)
	# The SpringArm3D puts the camera behind the player on a physics tick.
	await AwaitUntil.physics_ticks(2)
	return player


## The avatar's drawn geometry (BlobShadow and ShadowBody are not part of it).
static func _meshes(avatar: Node3D) -> Array[GeometryInstance3D]:
	var out: Array[GeometryInstance3D] = []
	for node: Node in avatar.find_children("*", "GeometryInstance3D", true, false):
		if node is BlobShadow or node.name == AvatarBuilder.SHADOW_BODY_NAME or node.is_queued_for_deletion():
			continue
		out.append(node as GeometryInstance3D)
	return out


## Hidden from the camera: shadow-only, or (a mesh that casts no shadow) out of every render layer.
static func _hidden(g: GeometryInstance3D) -> bool:
	return g.cast_shadow == GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY \
			or (g.layers == 0 and g.cast_shadow == GeometryInstance3D.SHADOW_CASTING_SETTING_OFF)


func test_initial_pitch_is_inside_the_rig_range() -> void:
	var player: Node3D = auto_free((load(PLAYER) as PackedScene).instantiate()) as Node3D
	var rig: CameraRig = player.get("camera_rig") as CameraRig
	var pitch_deg: float = rad_to_deg(rig.pitch())
	assert_float(pitch_deg).is_between(CharacterDefaults.CAMERA_PITCH_MIN_DEG, CharacterDefaults.CAMERA_PITCH_MAX_DEG)
	# F096-AC-07: the first view of the world is 20° down.
	assert_float(pitch_deg).is_equal_approx(-20.0, 0.01)


func test_camera_is_above_and_behind_the_player_at_spawn() -> void:
	var player: PlayerController = await _player_in_tree()
	var camera: Camera3D = player.find_child("Camera3D", true, false) as Camera3D
	var rig: CameraRig = player.get("camera_rig") as CameraRig
	assert_float(camera.global_position.y).override_failure_message("camera above the head").is_greater(rig.global_position.y)
	# Behind: on the +Z side of a player facing -Z (yaw 0), looking down at the player.
	assert_float(camera.global_position.z).is_greater(player.global_position.z)
	assert_float(-camera.global_basis.z.y).override_failure_message("looks down at the player").is_less(0.0)


## F148-AC-01, AC-06, AC-08.
func test_spring_arm_masks_camera_block_only_with_a_sphere() -> void:
	var player: PlayerController = await _player_in_tree()
	var rig: CameraRig = player.camera_rig
	assert_int(rig.spring_arm.collision_mask).is_equal(CAMERA_BLOCK_BIT)
	assert_object(rig.spring_arm.shape).is_instanceof(SphereShape3D)
	assert_float((rig.spring_arm.shape as SphereShape3D).radius).is_equal_approx(CharacterDefaults.CAMERA_COLLISION_MARGIN, 0.0001)
	assert_float(rig.spring_arm.margin).override_failure_message("no double margin").is_equal(0.0)
	assert_int(player.collision_layer & CAMERA_BLOCK_BIT).override_failure_message("player body off camera_block").is_equal(0)


func test_camera_touches_avatar_inside_outside_and_on_the_grown_edge() -> void:
	var box: AABB = AABB(Vector3(-0.5, 0.0, -0.5), Vector3(1.0, 2.0, 1.0))
	var m: float = 0.2
	assert_bool(CameraRig.camera_touches_avatar(Vector3(0.0, 1.0, 0.0), box, m)).is_true()
	assert_bool(CameraRig.camera_touches_avatar(Vector3(0.0, 1.0, 0.7), box, m)).override_failure_message("exactly margin").is_true()
	assert_bool(CameraRig.camera_touches_avatar(Vector3(0.0, 1.0, 0.71), box, m)).is_false()
	assert_bool(CameraRig.camera_touches_avatar(Vector3(0.0, 2.19, 0.0), box, m)).is_true()
	# Past a corner the distance is to the corner (a sphere, not a grown box).
	assert_bool(CameraRig.camera_touches_avatar(Vector3(0.65, 2.15, 0.65), box, m)).is_false()
	assert_bool(CameraRig.camera_touches_avatar(Vector3(0.0, 3.4, 5.6), box, m)).is_false()


## F148-AC-07: one signal per change, the meshes shadow-only (or off every layer when they cast no shadow) and back
## exactly as they were.
func test_hide_and_show_change_once_and_restore_the_meshes() -> void:
	var player: PlayerController = await _player_in_tree()
	var rig: CameraRig = player.camera_rig
	# Driven by hand here: no per-frame touch test.
	rig.set_physics_process(false)
	var meshes: Array[GeometryInstance3D] = _meshes(player.avatar)
	assert_array(meshes).is_not_empty()
	var before: Array = []
	for g: GeometryInstance3D in meshes:
		before.append([g.cast_shadow, g.layers])
	var blob: BlobShadow = player.avatar.find_child("BlobShadow", true, false) as BlobShadow
	var blob_visible: bool = blob.visible
	var changes: Array[bool] = []
	rig.avatar_visibility_changed.connect(func(hidden: bool) -> void: changes.append(hidden))
	rig.set_avatar_hidden(true)
	rig.set_avatar_hidden(true)
	assert_array(changes).is_equal([true])
	assert_bool(rig.avatar_hidden).is_true()
	for g: GeometryInstance3D in meshes:
		assert_bool(_hidden(g)).override_failure_message("%s hidden" % g.name).is_true()
	assert_bool(blob.visible).override_failure_message("blob shadow kept").is_equal(blob_visible)
	rig.set_avatar_hidden(false)
	rig.set_avatar_hidden(false)
	assert_array(changes).is_equal([true, false])
	for i: int in meshes.size():
		assert_int(meshes[i].cast_shadow).is_equal(int(before[i][0]))
		assert_int(meshes[i].layers).is_equal(int(before[i][1]))


## F148-AC-07: an avatar rebuilt while hidden (outfit change) has its new meshes hidden too.
func test_rebuilt_avatar_while_hidden_stays_hidden() -> void:
	var player: PlayerController = await _player_in_tree()
	var rig: CameraRig = player.camera_rig
	rig.set_physics_process(false)
	rig.set_avatar_hidden(true)
	(player.avatar as AvatarBuilder).apply(AvatarConfigModel.from_dict(SAMPLE_AVATAR))
	await await_idle_frame()
	var meshes: Array[GeometryInstance3D] = _meshes(player.avatar)
	assert_array(meshes).is_not_empty()
	for g: GeometryInstance3D in meshes:
		assert_bool(_hidden(g)).override_failure_message("%s hidden after rebuild" % g.name).is_true()
	rig.set_avatar_hidden(false)
	for g: GeometryInstance3D in _meshes(player.avatar):
		assert_bool(g.layers != 0).override_failure_message("%s back on a layer" % g.name).is_true()


## F148-AC-07: the rig's bounds of the avatar hold the drawn body and the pivot of the camera rig.
func test_avatar_bounds_hold_the_body() -> void:
	var player: PlayerController = await _player_in_tree()
	var rig: CameraRig = player.camera_rig
	var bounds: AABB = rig.avatar_bounds_world()
	assert_bool(bounds.has_volume()).is_true()
	assert_bool(bounds.grow(0.01).has_point(player.global_position + Vector3(0.0, 1.0, 0.0))).is_true()
	assert_float(bounds.size.y).is_between(0.8, 2.5)
	# Grown to the pivot the camera orbits (above the chibi head): a camera pushed onto it touches the avatar.
	assert_bool(bounds.grow(0.001).has_point(rig.global_position)).is_true()
	var body_only: AABB = player.avatar.global_transform * (player.avatar as AvatarBuilder).visual_bounds()
	# The rig measures the body once; the idle breath since then moves it by a few centimetres at most (CHARACTER_SYSTEM §4.3).
	assert_bool(bounds.grow(0.03).encloses(body_only)).is_true()


## F148-AC-09: zoom stays in camera_distance (4–8 m), default 6; pitch stays in −10°…−55°.
func test_zoom_and_pitch_are_clamped_to_the_owner_values() -> void:
	var player: PlayerController = await _player_in_tree()
	var rig: CameraRig = player.camera_rig
	assert_float(rig.spring_arm.spring_length).is_equal(CharacterDefaults.CAMERA_DISTANCE_DEFAULT)
	assert_float(rig.spring_arm.spring_length).is_equal(6.0)
	for i: int in 30:
		rig.zoom(-1.0)
	assert_float(rig.spring_arm.spring_length).is_equal(4.0)
	for i: int in 30:
		rig.zoom(1.0)
	assert_float(rig.spring_arm.spring_length).is_equal(8.0)
	rig.zoom(-1.0)
	assert_float(rig.spring_arm.spring_length).is_between(4.0, 8.0)
	rig.orbit(Vector2(0.0, 100000.0), 0.01)
	assert_float(rad_to_deg(rig.pitch())).is_equal_approx(-55.0, 0.001)
	rig.orbit(Vector2(0.0, -100000.0), 0.01)
	assert_float(rad_to_deg(rig.pitch())).is_equal_approx(-10.0, 0.001)


## F148-AC-10 (R33): no number of its own in the rig script or the player scene.
func test_no_camera_number_outside_character_defaults() -> void:
	var source: String = FileAccess.get_file_as_string("res://scripts/player/camera_rig.gd")
	assert_bool(RegEx.create_from_string("@export var (pitch|distance)_(min|max)").search(source) == null).is_true()
	assert_bool(RegEx.create_from_string("(pitch|distance)\\w*: float = -?[0-9]").search(source) == null).is_true()
	var scene: String = FileAccess.get_file_as_string(PLAYER)
	assert_bool(RegEx.create_from_string("(?m)^(spring_length|margin) = ").search(scene) == null).is_true()
