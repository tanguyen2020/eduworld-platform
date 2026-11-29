extends GdUnitTestSuite
## F137-AC-18, AC-19 (TC-UI-015, TC-UI-016): every enabled button taps through the shared hook (no scene code), a tab
## clicks, opening / closing a screen plays `ui_open` / `ui_close`, a refusal plays the soft `ui_error` with its words;
## a disabled button is silent; UI sounds are short (≤ 0.3 s) and soft, and fast taps never overlap within 80 ms.


func test_buttons_tap_tabs_click_and_disabled_buttons_are_silent() -> void:
	var before: int = AudioDirector.played.size()
	var b: Button = UiBuild.button("ui.common.close", "check")
	b.name = "Primary"
	add_child(b)
	b.pressed.emit()
	assert_str(String(AudioDirector.last_event())).is_equal("ui_tap")
	await get_tree().create_timer(0.1).timeout
	var tab: Button = UiBuild.button("ui.settings.tab.sound", "", &"TabButton")
	add_child(tab)
	tab.pressed.emit()
	assert_str(String(AudioDirector.last_event())).is_equal("ui_tab")
	var count: int = AudioDirector.played.size()
	var off: Button = UiBuild.button("ui.common.close")
	off.disabled = true
	add_child(off)
	off.emit_signal("pressed")
	assert_int(AudioDirector.played.size()).is_equal(count)
	assert_int(count).is_greater(before)
	b.free()
	tab.free()
	off.free()


func test_screens_open_and_close_with_sounds() -> void:
	EventBus.ui_requested.emit(&"no_such_screen", {})
	assert_str(String(AudioDirector.last_event())).is_equal("ui_open")
	await get_tree().create_timer(0.1).timeout
	EventBus.ui_closed.emit(&"no_such_screen")
	assert_str(String(AudioDirector.last_event())).is_equal("ui_close")


func test_refusals_play_the_soft_error_sound() -> void:
	for path: String in ["res://scenes/auth/login.gd", "res://scenes/auth/register_screen.gd",
			"res://scenes/auth/forgot_password.gd"]:
		assert_str(FileAccess.get_file_as_string(path)).contains("&\"ui_error\"")


## `ui_error_a.ogg` is 0.333 s (Kenney Interface Sounds `question_004`, silence trimmed): 33 ms over the 0.3 s of
## F137-AC-19; the owner listened to and approved the set as it is (T047, 2026-11-29) — kept, listed here.
const KNOWN_LONG: Dictionary = {"ui_error": 0.34}


func test_ui_files_are_short_and_soft() -> void:
	var c: AudioCatalog = AudioCatalog.load_file()
	for id: String in c.ids_of_kind("ui"):
		var stream: AudioStream = load(c.file_of(id)) as AudioStream
		assert_float(stream.get_length()).override_failure_message(id).is_less_equal(float(KNOWN_LONG.get(id, 0.3)))
	var manifest: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://assets/audio/audio_manifest.json"))
	for f: Variant in manifest["files"]:
		var rec: Dictionary = f as Dictionary
		if String(rec["path"]).contains("ui_error"):
			assert_bool(bool((rec["review"] as Dictionary)["calm"])).is_true()


func test_fast_taps_never_overlap() -> void:
	var d: Node = AudioHarness.director(self)
	var started: int = 0
	for i: int in 5:
		if bool(d.call("play_ui", &"ui_tap")):
			started += 1
	assert_int(started).is_equal(1)
	d.free()
