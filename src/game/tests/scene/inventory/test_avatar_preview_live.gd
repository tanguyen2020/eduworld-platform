extends GdUnitTestSuite
## Owner 2026-12-29 "nhân vật phải có animation và model 3D" (CHARACTER_SYSTEM §4.3, STUDENT_GAME_UX "Xem trước 3D"):
## the character of the wardrobe / shop preview is alive — it was one still picture per change — at 30 renders a second
## at most, none while the preview is hidden, and one per change with "Giảm chuyển động".

const PREVIEW: String = "res://scenes/character/AvatarPreview3D.tscn"

var _reduce: bool = false


func before_test() -> void:
	_reduce = Settings.reduce_motion
	Settings.reduce_motion = false


func after_test() -> void:
	Settings.reduce_motion = _reduce


func _preview() -> AvatarPreview3D:
	var p: AvatarPreview3D = auto_free((load(PREVIEW) as PackedScene).instantiate()) as AvatarPreview3D
	p.size = Vector2(300, 400)
	add_child(p)
	p.set_process(false)
	p.show_config(AvatarConfigModel.from_dict({"body_type": "kid_a", "skin_tone": "tone_03",
		"hair": {"item_id": "hair_bob_01", "color": "hair_col_02"}, "outfit": {"item_id": "outfit_casual_01"}}))
	return p


func _renders_in_a_second(p: AvatarPreview3D, fps: int) -> int:
	var before: int = p.render_requests
	for i: int in fps:
		p.advance(1.0 / float(fps))
	return p.render_requests - before


func test_visible_preview_renders_at_thirty_frames() -> void:
	var p: AvatarPreview3D = _preview()
	assert_int(_renders_in_a_second(p, 60)).is_between(28, 30)
	assert_int(_renders_in_a_second(p, 20)).is_between(19, 20)
	assert_bool(p.is_continuous()).is_false()


func test_hidden_or_reduced_motion_preview_does_not_render() -> void:
	var p: AvatarPreview3D = _preview()
	p.hide()
	assert_int(_renders_in_a_second(p, 60)).is_equal(0)
	p.show()
	Settings.reduce_motion = true
	assert_int(_renders_in_a_second(p, 60)).is_equal(0)
	var before: int = p.render_requests
	p.turn(AvatarPreview3D.TURN_STEP)
	assert_int(p.render_requests).is_equal(before + 1)


func test_narrow_preview_keeps_both_arms_in_the_picture() -> void:
	var p: AvatarPreview3D = _preview()
	p.size = Vector2(200, 800)
	var cam: Camera3D = p.get_node("Viewport/Camera3D") as Camera3D
	var half_width: float = tan(deg_to_rad(cam.fov) * 0.5) * cam.position.z * 200.0 / 800.0
	assert_float(half_width * 2.0).is_greater_equal(AvatarPreview3D.MIN_WIDTH - 0.01)
	assert_int(p.stretch_shrink).is_equal(2)


func test_previewed_character_moves() -> void:
	var p: AvatarPreview3D = _preview()
	var rig: AvatarBuilder = p.get_node("Viewport/AvatarRig") as AvatarBuilder
	var tree: AnimationTree = p.get_node("Viewport/AnimationTree") as AnimationTree
	await await_idle_frame()
	tree.advance(0.0)
	tree.advance(0.3)
	var head: Quaternion = rig.skeleton.get_bone_pose_rotation(KidSkeleton.HEAD)
	tree.advance(1.2)
	assert_float(rad_to_deg(rig.skeleton.get_bone_pose_rotation(KidSkeleton.HEAD).angle_to(head))).is_greater(0.5)
