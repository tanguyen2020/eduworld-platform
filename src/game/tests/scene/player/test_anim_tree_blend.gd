extends GdUnitTestSuite
## F138-AC-20, F138-AC-21 (TC-UI-018; CHARACTER_SYSTEM §4, §4.1, §4.2): with the textured kit, the AnimationTree of
## the avatar plays the 22 clips of `anim_kid_a.glb` for every state of §4 — Idle / Walk / Run / Jump / Fall / Land /
## Sit / Interact (+ pick up, open, touch board), the emotes and the new Cheer / Think / SadGentle / Nod / ShakeHead —
## cross-fading with `chr_anim_blend_time` (0.15 s; jump → fall → land 0.1 s); walk / run play at time scale = real
## speed / `extras.ground_speed` so the feet do not slide; the face follows the state and the clip's `extras.face`
## timeline; without the textured clips the F068 code clips stay (fallback).

const PLAYER: String = "res://scenes/character/Player.tscn"
const ALL_CLIPS: PackedStringArray = ["idle", "walk", "run", "jump", "fall", "land", "sit", "wave", "celebrate", "cheer",
	"clap", "dance", "thank", "apologize", "nod", "shake_head", "think", "sad_gentle", "interact", "pick_up", "open",
	"touch_board"]


func before_test() -> void:
	TexturedKit.enabled = true
	TexturedKit.unavailable = PackedStringArray()


func after_test() -> void:
	TexturedKit.unavailable = PackedStringArray()


func _player() -> PlayerController:
	var runner: GdUnitSceneRunner = scene_runner(PLAYER)
	await runner.simulate_frames(1)
	return runner.scene() as PlayerController


func _library(p: PlayerController) -> AnimationLibrary:
	return ((p.avatar as AvatarBuilder).get_node("AnimationPlayer") as AnimationPlayer).get_animation_library(AnimDriver.LIBRARY)


func test_clip_set_is_imported_with_loop_and_extras() -> void:
	var clips: Dictionary = TexturedKit.clips()
	for clip: String in ALL_CLIPS:
		assert_bool(clips.has(StringName(clip))).override_failure_message(clip).is_true()
		var anim: Animation = clips[StringName(clip)] as Animation
		var loops: bool = clip in ["idle", "walk", "run", "fall", "sit"]
		assert_int(anim.loop_mode).override_failure_message(clip).is_equal(Animation.LOOP_LINEAR if loops else Animation.LOOP_NONE)
		assert_bool(TexturedKit.face_timeline(anim).is_empty()).override_failure_message(clip).is_false()
		# Same track set on every clip (rotation of the 8 bones, root position + scale, chest scale), bound to the
		# AvatarRig skeleton (blend never falls back to the rest pose).
		assert_int(anim.get_track_count()).override_failure_message(clip).is_equal(11)
		for t: int in anim.get_track_count():
			assert_str(String(anim.track_get_path(t))).starts_with(KidSkeleton.SKELETON_PATH + ":")
	assert_array(TexturedKit.face_timeline(clips[&"sad_gentle"] as Animation)).is_equal([[0.0, "blink"], [0.45, "neutral"],
		[1.3, "happy"]])


func test_every_state_has_its_textured_clip() -> void:
	var p: PlayerController = await _player()
	var driver: AnimDriver = p.anim_driver
	assert_bool(driver.kit_clips).is_true()
	var machine: AnimationNodeStateMachine = (p.get_node("AnimationTree") as AnimationTree).tree_root as AnimationNodeStateMachine
	var library: AnimationLibrary = _library(p)
	for s: StringName in AnimDriver.STATES + AnimDriver.EXTRA_STATES + AnimDriver.ACTIONS:
		assert_bool(machine.has_node(s)).override_failure_message(String(s)).is_true()
		assert_bool(library.has_animation(s)).override_failure_message(String(s)).is_true()
		assert_int(library.get_animation(s).get_track_count()).is_equal(11)


func test_crossfade_uses_chr_anim_blend_time() -> void:
	var machine: AnimationNodeStateMachine = AnimDriver.build_state_machine()
	var air: Array = [[&"jump", &"fall"], [&"fall", &"land"], [&"jump", &"land"]]
	for i: int in machine.get_transition_count():
		var from: StringName = machine.get_transition_from(i)
		var to: StringName = machine.get_transition_to(i)
		if from == &"Start":
			continue
		var expected: float = CharacterDefaults.ANIM_BLEND_AIR if [from, to] in air else CharacterDefaults.ANIM_BLEND_TIME
		assert_float(machine.get_transition(i).xfade_time).override_failure_message("%s→%s" % [from, to]).is_equal_approx(expected, 0.0001)


func test_jump_fall_land_sequence_and_faces() -> void:
	var p: PlayerController = await _player()
	var driver: AnimDriver = p.anim_driver
	var rig: AvatarBuilder = p.avatar as AvatarBuilder
	assert_str(String(driver.update(Vector3(0.0, 4.0, 0.0), false))).is_equal("jump")
	assert_str(rig.expression).is_equal("surprised")
	for i: int in AnimDriver.FALL_AFTER_FRAMES:
		driver.update(Vector3(0.0, -2.0, 0.0), false)
	assert_str(String(driver.state)).is_equal("fall")
	assert_str(rig.expression).is_equal("surprised")
	assert_str(String(driver.update(Vector3.ZERO, true))).is_equal("land")
	assert_str(rig.expression).is_equal("trying")
	# The land face turns neutral at 0.25 s (extras.face), then the clip ends in Idle.
	driver.advance_action(0.3)
	assert_str(rig.expression).is_equal("neutral")
	driver.advance_action(0.2)
	assert_str(String(driver.state)).is_equal("idle")
	# Moving cuts the landing short.
	driver.update(Vector3(0.0, -2.0, 0.0), false)
	driver.update(Vector3.ZERO, true)
	assert_str(String(driver.update(Vector3(0.0, 0.0, -3.0), true))).is_equal("walk")


func test_walking_off_a_ledge_falls_after_a_few_frames() -> void:
	var p: PlayerController = await _player()
	var driver: AnimDriver = p.anim_driver
	driver.update(Vector3(0.0, 0.0, -3.0), true)
	# One airborne frame (a step down) keeps walking; a longer drop falls.
	assert_str(String(driver.update(Vector3(0.0, -0.5, -3.0), false))).is_equal("walk")
	for i: int in AnimDriver.FALL_AFTER_FRAMES:
		driver.update(Vector3(0.0, -1.0, -3.0), false)
	assert_str(String(driver.state)).is_equal("fall")


func test_walk_and_run_time_scale_follow_the_real_speed() -> void:
	var p: PlayerController = await _player()
	var driver: AnimDriver = p.anim_driver
	var tree: AnimationTree = p.get_node("AnimationTree") as AnimationTree
	driver.update(Vector3(0.0, 0.0, -CharacterDefaults.WALK_SPEED), true)
	assert_float(float(tree.get(AnimDriver.time_scale_param(&"walk")))).is_equal_approx(1.0, 0.001)
	driver.update(Vector3(0.0, 0.0, -CharacterDefaults.RUN_SPEED), true)
	assert_float(float(tree.get(AnimDriver.time_scale_param(&"run")))).is_equal_approx(1.0, 0.001)
	driver.update(Vector3(0.0, 0.0, -4.4), true)
	assert_float(float(tree.get(AnimDriver.time_scale_param(&"run")))).is_equal_approx(4.4 / CharacterDefaults.RUN_SPEED, 0.001)
	driver.update(Vector3(0.0, 0.0, -1.5), true)
	assert_float(float(tree.get(AnimDriver.time_scale_param(&"walk")))).is_equal_approx(1.5 / CharacterDefaults.WALK_SPEED, 0.001)


func test_actions_and_emotes_play_the_textured_clips() -> void:
	var p: PlayerController = await _player()
	var driver: AnimDriver = p.anim_driver
	var rig: AvatarBuilder = p.avatar as AvatarBuilder
	for action: StringName in AnimDriver.ACTIONS:
		assert_bool(driver.play_action(action)).override_failure_message(String(action)).is_true()
		assert_str(String(driver.state)).is_equal(String(action))
		var clip: Animation = _library(p).get_animation(action)
		assert_float(driver.action_time_left).is_equal_approx(clip.length, 0.001)
		var first: String = String((TexturedKit.face_timeline(clip)[0] as Array)[1])
		if first == KidSkeleton.BLINK:
			assert_str(rig.face_file()).override_failure_message(String(action)).is_equal("chr_face_blink_a")
		else:
			assert_str(rig.expression).override_failure_message(String(action)).is_equal(first)
		driver.advance_action(clip.length + 0.05)
		assert_str(String(driver.state)).is_equal("idle")
	assert_bool(driver.play_action(&"not_a_clip")).is_false()
	# Emotes of the catalog play the textured clip of the same name (ItemVisual.textured_clip).
	var wave: ItemVisual = ItemVisual.load_item("emote_wave")
	assert_str(String(wave.textured_clip)).is_equal("wave")
	assert_bool(driver.play_emote("emote_wave", wave.emote_clip)).is_true()
	var emote: Animation = _library(p).get_animation(AnimDriver.EMOTE)
	assert_float(emote.length).is_equal_approx((TexturedKit.clips()[&"wave"] as Animation).length, 0.001)
	assert_str(rig.expression).is_equal("happy")
	driver.advance_emote(emote.length + 0.1)
	assert_str(String(driver.state)).is_equal("idle")


func test_remote_states_accept_fall_land_and_sit() -> void:
	var p: PlayerController = await _player()
	var driver: AnimDriver = p.anim_driver
	for anim: String in ["fall", "sit", "walk", "run", "idle", "jump"]:
		assert_str(String(driver.set_locomotion(anim))).is_equal(anim)
	# Standing after the air lands first (CHARACTER_SYSTEM §4.3), as the local player does; the squash then ends in idle.
	assert_str(String(driver.set_locomotion("idle"))).is_equal("land")
	driver.advance_action(5.0)
	assert_str(String(driver.set_locomotion("teleport"))).is_equal("idle")


func test_without_the_textured_clips_the_code_clips_stay() -> void:
	TexturedKit.unavailable = PackedStringArray([TexturedKit.CLIPS])
	var p: PlayerController = await _player()
	var driver: AnimDriver = p.anim_driver
	assert_bool(driver.kit_clips).is_false()
	assert_bool(driver.rig_clips).is_true()
	var library: AnimationLibrary = _library(p)
	for s: StringName in AnimDriver.STATES:
		assert_str(library.get_animation(s).resource_path).is_equal(KidSkeleton.clip_path(String(s)))
	# New states borrow the closest code clip, so the machine still has every state.
	for s: StringName in AnimDriver.EXTRA_STATES + AnimDriver.ACTIONS:
		assert_bool(library.has_animation(s)).override_failure_message(String(s)).is_true()
	for i: int in AnimDriver.FALL_AFTER_FRAMES:
		driver.update(Vector3(0.0, -2.0, 0.0), false)
	assert_str(String(driver.state)).is_equal("fall")
