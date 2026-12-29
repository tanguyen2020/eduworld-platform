extends GdUnitTestSuite
## Owner 2026-12-29 "nhân vật phải có animation và model 3D" (CHARACTER_SYSTEM §4.3, S06 §13): the boss of the arena is a
## 3D model on the `kid_base` rig that moves by itself and reacts — to a right answer, a wrong one, a new phase and its
## defeat; with "Giảm chuyển động" only its colour changes; the cards of the choice window keep the still picture.

var _reduce: bool = false


func before_test() -> void:
	_reduce = Settings.reduce_motion
	Settings.reduce_motion = false


func after_test() -> void:
	Settings.reduce_motion = _reduce


func _boss(model: bool = true) -> BossFigure:
	var f: BossFigure = auto_free(BossFigure.new()) as BossFigure
	f.use_model = model
	f.size = Vector2(300, 300)
	add_child(f)
	return f


func test_boss_is_a_skinned_model_that_breathes_and_blinks() -> void:
	var f: BossFigure = _boss()
	assert_bool(AvatarBuilder.is_skinned(f.rig.body_mesh.mesh)).is_true()
	assert_str(String(f.anim_driver.state)).is_equal("idle")
	var tree: AnimationTree = f.stage.get_node("Viewport/AnimationTree") as AnimationTree
	await await_idle_frame()
	tree.advance(0.0)
	tree.advance(0.3)
	var head: Quaternion = f.rig.skeleton.get_bone_pose_rotation(KidSkeleton.HEAD)
	tree.advance(1.2)
	assert_float(rad_to_deg(f.rig.skeleton.get_bone_pose_rotation(KidSkeleton.HEAD).angle_to(head))).is_greater(0.5)
	f.rig.advance_blink(CharacterDefaults.BLINK_EVERY)
	assert_bool(f.rig.blinking).is_true()


func test_boss_reacts_to_answers_phases_and_defeat() -> void:
	var f: BossFigure = _boss()
	f.hit()
	assert_str(String(f.anim_driver.state)).is_equal("land")
	f.strike_back()
	assert_str(String(f.anim_driver.state)).is_equal("emote")
	assert_float(f.transform_phase(1)).is_less_equal(2.0)
	assert_str(String(f.anim_driver.state)).is_equal("cheer")
	f.set_phase(1)
	assert_that(f.rig.skin_color()).is_equal(BossFigure.PHASE_COLORS[1])
	f.set_defeated(true)
	assert_str(String(f.anim_driver.state)).is_equal("sad_gentle")
	assert_that(f.rig.skin_color()).is_equal(UiTokens.COLOR_CONTENT_STATUS_DRAFT)


func test_reduced_motion_keeps_only_the_colours() -> void:
	Settings.reduce_motion = true
	var f: BossFigure = _boss()
	f.hit()
	f.strike_back()
	assert_float(f.transform_phase(2)).is_equal(0.0)
	assert_str(String(f.anim_driver.state)).is_equal("idle")
	assert_that(f.rig.skin_color()).is_equal(BossFigure.PHASE_COLORS[2])


func test_card_picture_has_no_viewport() -> void:
	var f: BossFigure = _boss(false)
	assert_object(f.stage).is_null()
	assert_array(f.find_children("*", "SubViewport", true, false)).is_empty()
	f.hit()
	f.set_defeated(true)
