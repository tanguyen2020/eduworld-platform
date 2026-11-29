extends GdUnitTestSuite
## F137-AC-01, AC-23 (TC-UI-015, TC-UI-016): AudioCatalog reads `resources/audio/audio_catalog.json` — id → file, kind,
## bus, bundle, loop, priority, visual cue; an unknown id is an empty entry with one WARN (no error, no crash); every
## event of the real catalog has a visual cue; every file of the real catalog is in the build and imported.


func test_real_catalog_maps_ids_to_files_buses_and_bundles() -> void:
	var c: AudioCatalog = AudioCatalog.load_file()
	assert_int(c.entries.size()).is_greater_equal(50)
	assert_str(c.kind_of("hub")).is_equal("music")
	assert_str(String(c.bus_of("hub"))).is_equal("Music")
	assert_str(c.bundle_of("hub")).is_equal("core")
	assert_bool(c.loops("hub")).is_true()
	assert_str(c.bundle_of("zone.learning_zone.math")).is_equal("zone.learning_zone.math")
	assert_str(String(c.bus_of("ui_tap"))).is_equal("SFX")
	assert_str(c.file_of("level_up")).ends_with(".ogg")
	assert_str(c.file_of("level_up", true)).is_not_equal(c.file_of("level_up"))
	assert_int(c.priority_of("correct")).is_greater(c.priority_of("ui_tap"))


func test_every_file_of_the_catalog_is_in_the_build_and_imported() -> void:
	var c: AudioCatalog = AudioCatalog.load_file()
	var missing: PackedStringArray = []
	for id: String in c.entries.keys():
		for reduced: bool in [false, true]:
			var path: String = c.file_of(id, reduced)
			if not ResourceLoader.exists(path) or not FileAccess.file_exists(path + ".import"):
				missing.append(path)
	assert_array(missing).override_failure_message("not imported: %s" % ", ".join(missing)).is_empty()


func test_unknown_id_is_empty_with_one_warning_and_no_error() -> void:
	Log.clear()
	var c: AudioCatalog = AudioCatalog.load_file()
	assert_dict(c.entry("zone.not_a_zone")).is_empty()
	assert_dict(c.entry("zone.not_a_zone")).is_empty()
	assert_bool(c.available("zone.not_a_zone")).is_false()
	var warns: int = 0
	for e: Dictionary in Log.entries():
		if String(e.get("event", "")) == "audio_missing":
			warns += 1
	assert_int(warns).is_equal(1)


func test_every_event_has_a_visual_cue() -> void:
	var c: AudioCatalog = AudioCatalog.load_file()
	var without: PackedStringArray = []
	for id: String in c.events():
		if c.visual_cue(id).is_empty():
			without.append(id)
	assert_int(c.events().size()).is_greater_equal(25)
	assert_array(without).override_failure_message("events without a visual cue: %s" % ", ".join(without)).is_empty()


func test_fixture_entries_without_id_kind_or_file_are_skipped() -> void:
	var c: AudioCatalog = AudioCatalog.from_dict({"entries": [{"id": "x", "kind": "music", "file": "res://x.ogg"},
		{"id": "", "kind": "music", "file": "res://y.ogg"}, {"id": "z", "kind": "jingle", "file": "res://z.ogg"},
		{"id": "w", "kind": "ui"}, "not a dict"]})
	assert_array(c.entries.keys()).contains_exactly(["x"])
