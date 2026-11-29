extends GdUnitTestSuite
## F137-AC-10, AC-11 (TC-UI-015, TC-UI-016): every source plays on the bus of its kind; the Settings volume applies to the
## bus at once; a bus at 0 % starts and decodes nothing new; the app in the background pauses music + ambience and plays
## nothing (not even the chime), and back in front the music fades in again.

var d: Node = null
var _volumes: Dictionary = {}


func before_test() -> void:
	d = AudioHarness.director(self)
	for key: String in ["music", "sfx", "voice"]:
		_volumes[key] = AudioDirector.bus_volume(key)
		# Audible buses whatever an earlier suite left (restored after the test).
		d.call("apply_volume", key, 1.0)


func after_test() -> void:
	for key: String in _volumes.keys():
		d.call("apply_volume", key, float(_volumes[key]))
	d.free()


func test_sounds_play_on_the_bus_of_their_kind() -> void:
	d.call("enter_zone", "main_hub", "hub", "amb.main_hub")
	assert_bool(bool(d.call("play", &"correct"))).is_true()
	var buses: Dictionary = {}
	for p: Node in d.get_children():
		if p is AudioStreamPlayer and (p as AudioStreamPlayer).stream != null:
			buses[String(p.name).left(5)] = String((p as AudioStreamPlayer).bus)
	var music_bus: String = String(buses.get("Music", ""))
	var amb_bus: String = String(buses.get("Ambie", ""))
	assert_bool(music_bus == "Music").override_failure_message("music on %s" % music_bus).is_true()
	assert_bool(amb_bus == "SFX").override_failure_message("ambience on %s" % amb_bus).is_true()
	assert_str(String(buses.get("Sfx0", buses.get("Sfx1", "SFX")))).is_equal("SFX")


func test_volume_applies_at_once_and_zero_starts_nothing() -> void:
	d.call("apply_volume", "sfx", 0.5)
	assert_float(AudioDirector.bus_volume("sfx")).is_equal_approx(0.5, 0.01)
	d.call("apply_volume", "sfx", 0.0)
	assert_bool(AudioServer.is_bus_mute(AudioServer.get_bus_index("SFX"))).is_true()
	assert_bool(bool(d.call("play", &"ui_tap"))).is_false()
	d.call("apply_volume", "music", 0.0)
	d.call("enter_zone", "main_hub", "hub", "")
	await await_idle_frame()
	assert_str(String(d.get("music_id"))).is_empty()
	d.call("apply_volume", "music", 0.8)
	await await_idle_frame()
	assert_str(String(d.get("music_id"))).is_equal("hub")


func test_background_pauses_and_plays_nothing_then_fades_back() -> void:
	d.call("enter_zone", "main_hub", "hub", "amb.main_hub")
	d.call("set_background", true)
	assert_bool(bool(d.call("music_ducked"))).is_true()
	assert_bool(bool(d.call("play_ui", &"ui_notify"))).is_false()
	assert_bool(bool(d.call("play", &"correct"))).is_false()
	await get_tree().create_timer(0.3).timeout
	for n: String in ["Music0", "Music1", "Ambience0", "Ambience1"]:
		var p: AudioStreamPlayer = d.get_node(n) as AudioStreamPlayer
		if p.stream != null:
			assert_bool(p.stream_paused).override_failure_message(n).is_true()
	d.call("set_background", false)
	assert_bool(bool(d.call("music_ducked"))).is_false()
	assert_bool(bool(d.call("play_ui", &"ui_notify"))).is_true()
	await get_tree().create_timer(0.3).timeout
	assert_float(float(d.call("duck_db"))).is_equal_approx(0.0, 0.5)
