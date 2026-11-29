extends GdUnitTestSuite
## F137-AC-21, AC-26 (TC-UI-016, TC-UI-015): a graded answer of the server plays `correct` / `try_again` (with the ✓/✗ +
## words of the feedback card), `streak` once for a run of 3 right answers, `saved` for an answer without a verdict;
## the activity player and the mini-games send the server verdict only (R5); when the catalog has no file for a
## learning sound, MiniGameFeedbackSfx still gives one (F073).

var d: Node = null


func before_test() -> void:
	d = AudioHarness.director(self)


func after_test() -> void:
	d.free()


func _wait() -> void:
	await get_tree().create_timer(0.15).timeout


func test_correct_and_try_again_with_one_streak_per_run() -> void:
	var events: Array[StringName] = []
	# The 80 ms repeat guard is checked in test_sfx_pool.gd; here every answer counts (no wall-clock timing).
	(d.get("pool") as AudioSfxPool).repeat_guard_ms = 0
	d.connect("sound_played", func(e: StringName) -> void: events.append(e))
	for verdict: bool in [true, true, true, true, false, true]:
		d.call("play_feedback", true, verdict)
		await _wait()
	d.call("play_feedback", false, false)
	assert_array(events).contains_exactly([&"correct", &"correct", &"correct", &"streak", &"correct", &"try_again",
		&"correct", &"saved"])


func test_missing_catalog_file_falls_back_to_minigame_feedback_sfx() -> void:
	var c: AudioCatalog = AudioHarness.catalog()
	c.exists = func(path: String) -> bool: return not (path.contains("/correct") or path.contains("/try_again"))
	d.call("setup", c, 8)
	d.set("loader", func(path: String) -> AudioStream: return AudioHarness.stream(path))
	assert_bool(bool(d.call("play", &"correct"))).is_true()
	var used: AudioStream = null
	for n: Node in d.get_children():
		if String(n.name).begins_with("Sfx") and (n as AudioStreamPlayer).stream != null:
			used = (n as AudioStreamPlayer).stream
	assert_object(used).is_same(MiniGameFeedbackSfx.stream(MiniGameFeedbackSfx.KIND_CORRECT))


func test_the_activity_player_and_minigames_send_the_server_verdict() -> void:
	var host: String = FileAccess.get_file_as_string("res://scenes/learning/activity_host.gd")
	assert_str(host).contains("AudioDirector.play_feedback(result.has_verdict, result.is_correct)")
	var base: String = FileAccess.get_file_as_string("res://scripts/learning/minigame_base.gd")
	assert_str(base).contains("AudioDirector.play_minigame(kind)")
	# Learning feedback sounds are light (calm, short) files of the catalog.
	var c: AudioCatalog = AudioCatalog.load_file()
	for id: String in ["correct", "try_again", "saved"]:
		assert_float((load(c.file_of(id)) as AudioStream).get_length()).override_failure_message(id).is_less_equal(1.0)
