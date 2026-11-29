extends GdUnitTestSuite
## F137-AC-07, AC-09 (TC-UI-015): while a voice speaks (question voice-over, "Đọc to", NPC, Mây) music + ambience go
## down by `audio_voice_duck_db` within 0.3 s and come back after; a listening lesson / video silences them like the F066
## `duck_music`; overlapping reasons add up and the music only returns when the last one ends. The real VoiceOverPlayer
## reports its voice to AudioDirector.

var d: Node = null


func before_test() -> void:
	d = AudioHarness.director(self)
	d.call("enter_zone", "main_hub", "hub", "amb.main_hub")


func after_test() -> void:
	d.free()


func test_voice_lowers_music_and_ambience_within_0_3_s_then_restores() -> void:
	var voice: Object = RefCounted.new()
	d.call("voice_started", voice)
	await get_tree().create_timer(0.3).timeout
	assert_float(float(d.call("duck_db"))).is_equal_approx(-12.0, 0.5)
	for n: String in ["Music0", "Music1", "Ambience0", "Ambience1"]:
		var p: AudioStreamPlayer = d.get_node(n) as AudioStreamPlayer
		if p.stream != null:
			assert_float(p.volume_db).override_failure_message(n).is_less_equal(-11.0)
	d.call("voice_finished", voice)
	await get_tree().create_timer(0.3).timeout
	assert_float(float(d.call("duck_db"))).is_equal_approx(0.0, 0.5)


func test_reasons_stack_until_the_last_one_ends() -> void:
	var a: Object = RefCounted.new()
	d.call("voice_started", a)
	d.call("duck_music", &"listening", true)
	assert_bool(bool(d.call("music_ducked"))).is_true()
	d.call("voice_finished", a)
	assert_bool(bool(d.call("music_ducked"))).is_true()
	d.call("duck_music", &"listening", false)
	assert_bool(bool(d.call("music_ducked"))).is_false()


func test_voice_over_player_reports_its_voice() -> void:
	var text: String = FileAccess.get_file_as_string("res://scenes/learning/voice_over_player.gd")
	assert_str(text).contains("AudioDirector.voice_started(self)")
	assert_str(text).contains("AudioDirector.voice_finished(self)")
	var tts: String = FileAccess.get_file_as_string("res://scenes/ui/components/read_aloud.gd")
	assert_str(tts).contains("AudioDirector.voice_started(null)")
	assert_str(tts).contains("TTS_UTTERANCE_ENDED")
	var player: Node = (load("res://scenes/learning/VoiceOverPlayer.tscn") as PackedScene).instantiate()
	add_child(player)
	player.call("present", "Câu hỏi", AudioHarness.stream("res://tests/fixtures/audio/voice.ogg"), true)
	assert_bool(AudioDirector.duck.has(&"voice")).is_true()
	player.call("stop")
	assert_bool(AudioDirector.duck.has(&"voice")).is_false()
	player.free()
