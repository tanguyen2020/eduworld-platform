extends GdUnitTestSuite
## F137-AC-17 (F096): the licences page of Cài đặt → Thông tin has a "Âm thanh" part generated from
## `assets/audio/audio_manifest.json` — every source of the manifest (title, author, licence) and nothing typed by hand;
## the manifest and the catalog ship with every export preset.

const PANEL: GDScript = preload("res://scenes/ui/settings/settings_panel.gd")


func test_audio_part_lists_every_source_of_the_manifest() -> void:
	var text: String = PANEL.audio_credits()
	assert_str(text).is_not_empty()
	var manifest: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(PANEL.AUDIO_MANIFEST))
	var sources: Dictionary = {}
	for f: Variant in manifest["files"]:
		var rec: Dictionary = f as Dictionary
		sources[String(rec["author"])] = true
		assert_str(text).contains(String(rec["author"]))
		assert_str(text).contains(String(rec["license"]))
	assert_int(sources.size()).is_greater_equal(10)
	assert_str(PANEL.license_text()).contains(text)


func test_manifest_and_catalog_ship_with_every_preset() -> void:
	var presets: String = FileAccess.get_file_as_string("res://export_presets.cfg")
	var filters: int = 0
	for line: String in presets.split("\n"):
		if line.begins_with("include_filter="):
			filters += 1
			assert_str(line).contains("resources/audio/audio_catalog.json")
			assert_str(line).contains("assets/audio/audio_manifest.json")
	assert_int(filters).is_greater_equal(3)
