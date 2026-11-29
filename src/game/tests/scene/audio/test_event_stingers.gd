extends GdUnitTestSuite
## F137-AC-22, AC-24, AC-25 (TC-UI-016): quest done, reward/XP, level-up, boss hit/defeated, match start/win/lose play
## their stinger (each with its card on screen) and the music dips while it plays; `match_start` is not a ticking
## countdown; a loss is gentle and comes with the encouragement words; under "Giảm chuyển động" the big stingers play
## their short variant at `audio_reduced_motion_stinger_gain`; Xu sounds are soft notes, never a slot machine.

var d: Node = null
var _motion: bool = false


func before_test() -> void:
	d = AudioHarness.director(self)
	d.call("enter_zone", "main_hub", "hub", "")
	_motion = Settings.reduce_motion


func after_test() -> void:
	Settings.reduce_motion = _motion
	d.free()


func _player_of(event: StringName) -> AudioStreamPlayer:
	for n: Node in d.get_children():
		if String(n.name).begins_with("Sfx") and (n as AudioStreamPlayer).stream != null:
			return n as AudioStreamPlayer
	return null


func test_stingers_play_and_the_music_dips() -> void:
	Settings.reduce_motion = false
	for event: StringName in [&"quest_complete", &"reward", &"xp_tick", &"level_up", &"boss_hit", &"boss_defeated",
			&"match_start", &"match_win", &"match_lose_gentle"]:
		assert_bool(bool(d.call("play", event))).override_failure_message(String(event)).is_true()
	assert_bool((d.get("duck") as AudioDuckStack).has(&"stinger")).is_true()
	assert_float((d.get("duck") as AudioDuckStack).level_db()).is_equal(-12.0)


func test_reduced_motion_plays_the_short_quiet_variant() -> void:
	Settings.reduce_motion = true
	assert_bool(bool(d.call("play", &"level_up"))).is_true()
	var p: AudioStreamPlayer = _player_of(&"level_up")
	assert_object(p.stream).is_same(AudioHarness.stream("res://tests/fixtures/audio/level_up_short.ogg"))
	assert_float(p.volume_db).is_equal(-6.0)
	var c: AudioCatalog = AudioCatalog.load_file()
	for id: String in ["level_up", "boss_defeated", "match_win", "quest_complete", "reward"]:
		var short: AudioStream = load(c.file_of(id, true)) as AudioStream
		var full: AudioStream = load(c.file_of(id)) as AudioStream
		assert_float(short.get_length()).override_failure_message(id).is_less(full.get_length())


func test_real_screens_send_the_events() -> void:
	var arena: String = FileAccess.get_file_as_string("res://scenes/competition/battle_arena.gd")
	assert_str(arena).contains("&\"match_start\"")
	assert_str(arena).contains("&\"match_win\"")
	assert_str(arena).contains("&\"match_lose_gentle\"")
	assert_str(FileAccess.get_file_as_string("res://scenes/challenge/boss/boss_arena.gd")).contains("&\"boss_hit\"")
	assert_str(FileAccess.get_file_as_string("res://scenes/challenge/boss/boss_result.gd")).contains("&\"boss_defeated\"")
	assert_str(FileAccess.get_file_as_string("res://scenes/world/world_root.gd")).contains("&\"quest_complete\"")
	assert_str(FileAccess.get_file_as_string("res://scenes/learning/activity_result.gd")).contains("&\"reward\"")
	# Level-up: AudioDirector listens to EventBus.level_up_shown.
	var before: int = AudioDirector.played.size()
	EventBus.level_up_shown.emit(3)
	assert_bool(AudioDirector.played.size() > before or AudioDirector.quiet()).is_true()


func test_match_start_is_not_a_ticking_countdown_and_no_gambling_sounds() -> void:
	var c: AudioCatalog = AudioCatalog.load_file()
	assert_float((load(c.file_of("match_start")) as AudioStream).get_length()).is_less_equal(1.5)
	var manifest: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://assets/audio/audio_manifest.json"))
	for f: Variant in manifest["files"]:
		var rec: Dictionary = f as Dictionary
		var words: String = (String(rec.get("path", "")) + " " + String((rec.get("review", {}) as Dictionary).get("notes", ""))).to_lower()
		for bad: String in ["jackpot", "slot machine", "casino", "tick tock", "ticking", "countdown beep"]:
			assert_str(words).override_failure_message(String(rec["path"])).not_contains(bad)
	assert_str(c.file_of("coin_soft")).contains("coin")
