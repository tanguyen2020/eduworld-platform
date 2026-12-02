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


## F138-AC-24 (F096, ADR-0107): the licences page has a "Đồ họa" part generated from
## `assets/models/model_manifest.json` — every imported graphics pack (title, author, licence, page) and the
## first-party files of the kit (MIT) — nothing typed by hand; the manifest ships with every export preset.
func test_graphics_part_lists_every_pack_of_the_model_manifest() -> void:
	var text: String = PANEL.graphics_credits()
	assert_str(text).is_not_empty()
	var manifest: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(PANEL.MODEL_MANIFEST))
	var packs: Dictionary = manifest["packs"] as Dictionary
	assert_int(packs.size()).is_greater_equal(1)
	for id: String in packs:
		var pack: Dictionary = packs[id] as Dictionary
		assert_str(text).contains(String(pack["author"]))
		assert_str(text).contains(String(pack["license"]))
		assert_str(text).contains(String(pack["page_url"]))
	assert_str(text).contains("Kenney")
	assert_str(text).contains("CC0-1.0")
	assert_str(text).contains("MIT")
	assert_str(PANEL.license_text()).contains(text)


func test_model_manifest_ships_and_textured_kit_is_no_longer_excluded() -> void:
	var presets: String = FileAccess.get_file_as_string("res://export_presets.cfg")
	var filters: int = 0
	for line: String in presets.split("\n"):
		if line.begins_with("include_filter="):
			filters += 1
			assert_str(line).contains("assets/models/model_manifest.json")
		if line.begins_with("exclude_filter="):
			assert_str(line).not_contains("assets/models/chr/textured")
			assert_str(line).not_contains("assets/models/model_manifest.json")
	assert_int(filters).is_greater_equal(3)
