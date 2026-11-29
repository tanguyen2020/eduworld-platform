extends GdUnitTestSuite
## F137-AC-08 (TC-UI-015; LEARNING_EXPERIENCE §9.1): during an exam (`AppState.blocking_activity = exam`) or an open
## activity / challenge with `time_limit_seconds`, music and ambience are off, no right/wrong, ticking, time-up or chime
## sound plays — only the minimum UI (tap, answer saved); a stinger playing when the exam starts is cut; after the exam
## the music comes back. The real exam runner, activity player and challenge store send these states.

var d: Node = null


func before_test() -> void:
	d = AudioHarness.director(self)
	d.call("enter_zone", "exam_zone", "learning", "amb.main_hub")


func after_test() -> void:
	d.free()


func test_exam_silences_music_and_learning_sounds() -> void:
	d.call("set_blocking_activity", &"exam")
	assert_bool(bool(d.call("music_ducked"))).is_true()
	assert_bool(bool(d.call("quiet"))).is_true()
	for event: StringName in [&"correct", &"try_again", &"streak", &"ui_notify", &"level_up", &"reward"]:
		assert_bool(bool(d.call("play", event))).override_failure_message(String(event)).is_false()
	assert_bool(bool(d.call("play", &"ui_tap"))).is_true()
	assert_bool(bool(d.call("play", &"saved"))).is_true()
	assert_bool(bool(d.call("play_feedback", true, true))).is_false()
	await get_tree().create_timer(0.3).timeout
	for n: String in ["Music0", "Music1", "Ambience0", "Ambience1"]:
		var p: AudioStreamPlayer = d.get_node(n) as AudioStreamPlayer
		if p.stream != null:
			assert_bool(p.stream_paused).override_failure_message(n).is_true()
	d.call("set_blocking_activity", &"")
	assert_bool(bool(d.call("music_ducked"))).is_false()
	assert_bool(bool(d.call("play", &"correct"))).is_true()


func test_timed_activity_is_silent_like_an_exam() -> void:
	d.call("set_timed", &"activity_host", true)
	assert_bool(bool(d.call("music_ducked"))).is_true()
	assert_bool(bool(d.call("play", &"try_again"))).is_false()
	d.call("set_timed", &"activity_host", false)
	assert_bool(bool(d.call("music_ducked"))).is_false()


func test_real_screens_send_the_timed_and_exam_states() -> void:
	assert_str(FileAccess.get_file_as_string("res://scenes/exam/exam_runner.gd")).contains("BLOCKING_ACTIVITY: StringName = &\"exam\"")
	assert_str(FileAccess.get_file_as_string("res://scenes/learning/activity_host.gd")) \
			.contains("AudioDirector.set_timed(AUDIO_KEY, attempt.render != null and attempt.render.time_limit_seconds > 0)")
	assert_str(FileAccess.get_file_as_string("res://scripts/challenge/challenge_store.gd")).contains("\"set_timed\"")
	# The autoload follows AppState: an exam silences it.
	AppState.begin_blocking(&"exam")
	assert_bool(AudioDirector.quiet()).is_true()
	AppState.end_blocking(&"exam")
	assert_bool(AudioDirector.quiet()).is_false()
