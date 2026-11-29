extends GdUnitTestSuite
## F137-AC-05 (TC-PERF-026): music and ambience load when a zone is entered and are released when it is left (the
## `core` bundle stays); a file of a zone pack not on the device yet, or one that does not decode, gives silence for that
## source and the game goes on (the hub track instead of a missing zone track) with a count by kind — no file name.

var d: Node = null


func before_test() -> void:
	d = AudioHarness.director(self)
	AppState.pending_telemetry.clear()


func after_test() -> void:
	d.free()
	AppState.pending_telemetry.clear()


func test_zone_tracks_are_released_when_the_zone_is_left() -> void:
	d.call("enter_zone", "learning_zone.math", "zone.learning_zone.math", "amb.learning_zone.math")
	var loaded: PackedStringArray = d.call("loaded_paths") as PackedStringArray
	assert_bool(loaded.has("res://tests/fixtures/audio/zone.learning_zone.math.ogg")).is_true()
	assert_bool(loaded.has("res://tests/fixtures/audio/amb.learning_zone.math.ogg")).is_true()
	d.call("enter_zone", "main_hub", "hub", "amb.main_hub")
	loaded = d.call("loaded_paths") as PackedStringArray
	assert_bool(loaded.has("res://tests/fixtures/audio/zone.learning_zone.math.ogg")).is_false()
	assert_bool(loaded.has("res://tests/fixtures/audio/amb.learning_zone.math.ogg")).is_false()
	assert_bool(loaded.has("res://tests/fixtures/audio/hub.ogg")).is_true()


func test_zone_pack_not_downloaded_plays_hub_and_counts_without_file_names() -> void:
	d.call("enter_zone", "quest_zone.discovery_ocean", "zone.quest_zone.discovery_ocean", "")
	assert_str(String(d.get("music_id"))).is_equal("hub")
	assert_int(int((d.get("missing_counts") as Dictionary).get("music", 0))).is_equal(1)
	var text: String = JSON.stringify(AppState.pending_telemetry)
	assert_str(text).contains("audio_missing_music")
	assert_str(text).not_contains(".ogg")
	assert_str(text).not_contains("ocean")


func test_a_track_that_does_not_decode_is_silent_and_counted() -> void:
	d.call("enter_zone", "x", "zone.broken", "")
	assert_str(String(d.get("music_id"))).is_equal("hub")
	assert_int(int((d.get("decode_failed_counts") as Dictionary).get("music", 0))).is_equal(1)


func test_real_music_streams_are_ogg_vorbis_and_loop() -> void:
	var c: AudioCatalog = AudioCatalog.load_file()
	for id: String in ["hub", "menu", "amb.main_hub"]:
		var stream: AudioStream = load(c.file_of(id)) as AudioStream
		assert_object(stream).is_instanceof(AudioStreamOggVorbis)
	var real: Node = (load(AudioHarness.DIRECTOR) as GDScript).new() as Node
	real.set("follow_settings", false)
	add_child(real)
	real.set("follow_settings", false)
	real.set("require_interaction", false)
	real.call("enter_zone", "main_hub", "hub", "amb.main_hub")
	# The tracks load on a worker thread (F137-AC-30) and start when ready.
	for i: int in 200:
		if not bool(real.call("loading")) and String(real.get("ambience_id")) == "amb.main_hub":
			break
		await await_idle_frame()
	assert_str(String(real.get("music_id"))).is_equal("hub")
	var looped: int = 0
	for n: String in ["Music0", "Music1", "Ambience0", "Ambience1"]:
		var p: AudioStreamPlayer = real.get_node(n) as AudioStreamPlayer
		if p.stream is AudioStreamOggVorbis and (p.stream as AudioStreamOggVorbis).loop:
			looped += 1
	assert_int(looped).is_equal(2)
	real.free()
