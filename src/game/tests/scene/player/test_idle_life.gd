extends GdUnitTestSuite
## Owner 2026-12-29 "nhân vật phải có animation và model 3D" (CHARACTER_SYSTEM §4.3): a character standing still looks
## around now and then; a remote player's feet keep up with its real speed and it lands from a jump like the local
## player; the two new clips key the shared tracks, loop cleanly and keep the feet where they stand.

const PLAYER: String = "res://scenes/character/Player.tscn"
const REMOTE: String = "res://scenes/character/RemotePlayer.tscn"

var _reduce: bool = false


func before_test() -> void:
	_reduce = Settings.reduce_motion
	Settings.reduce_motion = false
	TexturedKit.enabled = false


func after_test() -> void:
	Settings.reduce_motion = _reduce
	TexturedKit.enabled = true


func _player() -> PlayerController:
	var runner: GdUnitSceneRunner = scene_runner(PLAYER)
	await runner.simulate_frames(1)
	var p: PlayerController = runner.scene() as PlayerController
	p.set_physics_process(false)
	p.anim_driver.set_process(false)
	# The bare scene has no floor: stand, whatever the first physics frames did.
	p.anim_driver.update(Vector3.ZERO, true)
	p.anim_driver.advance_action(5.0)
	return p


func test_standing_still_looks_around_then_idles_again() -> void:
	var p: PlayerController = await _player()
	var d: AnimDriver = p.anim_driver
	d.advance(CharacterDefaults.IDLE_FIDGET_MIN - 0.1)
	assert_str(String(d.state)).is_equal("idle")
	d.advance(CharacterDefaults.IDLE_FIDGET_MAX)
	assert_str(String(d.state)).is_equal("look_around")
	# Moving interrupts it at once.
	assert_str(String(d.update(Vector3(0, 0, -3.0), true))).is_equal("walk")
	d.update(Vector3.ZERO, true)
	d.advance(CharacterDefaults.IDLE_FIDGET_MAX)
	d.advance(6.0)
	assert_str(String(d.state)).is_equal("idle")


func test_no_fidget_with_reduced_motion() -> void:
	Settings.reduce_motion = true
	var p: PlayerController = await _player()
	p.anim_driver.advance(CharacterDefaults.IDLE_FIDGET_MAX * 3.0)
	assert_str(String(p.anim_driver.state)).is_equal("idle")


func test_new_clips_move_the_upper_body_and_keep_the_feet_planted() -> void:
	for clip: String in ["talk", "look_around"]:
		var anim: Animation = load(KidSkeleton.clip_path(clip)) as Animation
		assert_object(anim).override_failure_message(clip).is_not_null()
		assert_int(anim.get_track_count()).is_equal((load(KidSkeleton.clip_path("idle")) as Animation).get_track_count())
		var moved: float = 0.0
		for t: int in anim.get_track_count():
			var last: int = anim.track_get_key_count(t) - 1
			# First key = last key: no jump at the loop or on the way back to idle.
			if anim.track_get_type(t) == Animation.TYPE_ROTATION_3D:
				var a: Quaternion = anim.track_get_key_value(t, 0) as Quaternion
				assert_float(rad_to_deg(a.angle_to(anim.track_get_key_value(t, last) as Quaternion))).is_less(0.1)
				var bone: String = String(anim.track_get_path(t).get_concatenated_subnames())
				for k: int in last + 1:
					var turned: float = rad_to_deg(a.angle_to(anim.track_get_key_value(t, k) as Quaternion))
					if bone in ["root", "hips", "leg_l", "leg_r"]:
						assert_float(turned).override_failure_message("%s %s slides" % [clip, bone]).is_less(0.1)
					else:
						moved = maxf(moved, turned)
		assert_float(moved).override_failure_message(clip).is_greater(20.0)


func test_remote_player_steps_at_its_real_speed_and_lands() -> void:
	var rp: RemotePlayer = auto_free((load(REMOTE) as PackedScene).instantiate()) as RemotePlayer
	add_child(rp)
	rp.set_process(false)
	var d: AnimDriver = rp.anim_driver
	var ground: float = TexturedKit.ground_speed(d.kit[&"run"] as Animation)
	for i: int in 60:
		rp.apply_state({"p": rp.position + Vector3(0, 0, 4.0 / 60.0), "yaw": 0.0, "anim": "run"}, 1.0 / 60.0)
	assert_float(float(rp.animation_tree.get(AnimDriver.time_scale_param(&"run")))).is_equal_approx(4.0 / ground, 0.05)
	# A correction (teleport) is not a stride.
	rp.apply_state({"p": rp.position + Vector3(30, 0, 0), "yaw": 0.0, "anim": "run"}, 1.0 / 60.0)
	assert_float(float(rp.animation_tree.get(AnimDriver.time_scale_param(&"run")))).is_equal_approx(4.0 / ground, 0.05)
	rp.apply_state({"p": rp.position, "yaw": 0.0, "anim": "jump"}, 1.0 / 60.0)
	rp.apply_state({"p": rp.position, "yaw": 0.0, "anim": "idle"}, 1.0 / 60.0)
	assert_str(String(d.state)).is_equal("land")
