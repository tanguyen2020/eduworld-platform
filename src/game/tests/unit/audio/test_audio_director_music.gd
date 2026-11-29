extends GdUnitTestSuite
## F137-AC-02, AC-03 (menu after the first tap), AC-04 (TC-UI-015): music by context on two crossfading players of the
## `Music` bus — a zone plays its `music_id` (a zone without a track plays `hub`), the same id never restarts, a
## mini-game / activity / boss layer plays over it and gives the zone music back, an unknown id keeps the music.

var d: Node = null


func before_test() -> void:
	d = AudioHarness.director(self)


func after_test() -> void:
	d.free()


func _music_players() -> Array[AudioStreamPlayer]:
	var out: Array[AudioStreamPlayer] = []
	for n: String in ["Music0", "Music1"]:
		out.append(d.get_node(n) as AudioStreamPlayer)
	return out


func test_zone_music_then_crossfade_to_another_zone() -> void:
	d.call("enter_zone", "main_hub", "hub", "amb.main_hub")
	assert_str(String(d.get("music_id"))).is_equal("hub")
	assert_str(String(d.get("ambience_id"))).is_equal("amb.main_hub")
	var first: AudioStreamPlayer = null
	for p: AudioStreamPlayer in _music_players():
		if p.stream != null:
			first = p
	assert_object(first).is_not_null()
	assert_bool(String(first.bus) in ["Music", "Master"]).is_true()
	d.call("enter_zone", "learning_zone.math", "zone.learning_zone.math", "amb.learning_zone.math")
	assert_str(String(d.get("music_id"))).is_equal("zone.learning_zone.math")
	# The other player took the new track (two players take turns).
	var with_stream: int = 0
	for p: AudioStreamPlayer in _music_players():
		if p.stream != null:
			with_stream += 1
	assert_int(with_stream).is_equal(1)
	assert_object(first.stream).is_null()


func test_same_id_never_restarts() -> void:
	d.call("enter_zone", "main_hub", "hub", "")
	var changes: Array[String] = []
	d.connect("music_changed", func(id: String) -> void: changes.append(id))
	d.call("enter_zone", "main_hub", "hub", "")
	d.call("set_context", "hub")
	assert_array(changes).is_empty()


func test_zone_without_track_or_unknown_id_plays_hub() -> void:
	d.call("enter_zone", "challenge_mountain", "", "")
	assert_str(String(d.get("music_id"))).is_equal("hub")
	d.call("enter_zone", "social_zone", "zone.nope", "amb.nope")
	assert_str(String(d.get("music_id"))).is_equal("hub")
	assert_str(String(d.get("ambience_id"))).is_empty()


func test_minigame_music_plays_then_gives_the_zone_music_back() -> void:
	d.call("enter_zone", "learning_zone.math", "zone.learning_zone.math", "")
	assert_bool(bool(d.call("push_music", &"minigame", "mg_music"))).is_true()
	assert_str(String(d.get("music_id"))).is_equal("mg_music")
	d.call("pop_music", &"minigame")
	assert_str(String(d.get("music_id"))).is_equal("zone.learning_zone.math")
	# An id the catalog does not have keeps the current music (F137-AC-04).
	assert_bool(bool(d.call("push_music", &"minigame", "not_in_catalog"))).is_false()
	assert_str(String(d.get("music_id"))).is_equal("zone.learning_zone.math")


func test_boss_and_battle_blocking_play_their_music_over_the_zone() -> void:
	d.call("enter_zone", "main_hub", "hub", "")
	d.call("set_blocking_activity", &"boss")
	assert_str(String(d.get("music_id"))).is_equal("boss")
	d.call("set_blocking_activity", &"")
	assert_str(String(d.get("music_id"))).is_equal("hub")


func test_menu_waits_for_the_first_tap_on_the_web() -> void:
	d.set("require_interaction", true)
	d.call("set_context", "menu")
	assert_str(String(d.get("music_id"))).is_empty()
	d.call("note_interaction")
	assert_str(String(d.get("music_id"))).is_equal("menu")


func test_crossfade_uses_the_configured_seconds() -> void:
	assert_float(float(ProjectSettings.get_setting("eduworld/audio/music_crossfade", 0.0))).is_equal(1.5)
	var real: Node = (load(AudioHarness.DIRECTOR) as GDScript).new() as Node
	real.set("follow_settings", false)
	add_child(real)
	assert_float(float(real.get("crossfade_seconds"))).is_equal(1.5)
	real.free()
