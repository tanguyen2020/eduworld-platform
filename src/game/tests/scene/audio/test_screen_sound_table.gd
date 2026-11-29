extends GdUnitTestSuite
## F137-AC-03 (TC-UI-015, SC-001): the per-screen sound table of STUDENT_GAME_UX §8a (owner document) is implemented as
## data in AudioContextResolver.SCREEN_TABLE — every screen S01–S18 and the timed exam has the music / ambience of the
## owner table; the real screens set their context (S01 login and S02 avatar `menu`, S16 activity player `learning`,
## exam silence).

## Rows of the §8a table: screen code → [music cell, ambience cell] (read from the owner document when it is reachable
## from the project; the CI checkout has it two levels up).
func _doc_rows() -> Dictionary:
	var path: String = ProjectSettings.globalize_path("res://").path_join("../../docs/05-ux/STUDENT_GAME_UX.md").simplify_path()
	var text: String = FileAccess.get_file_as_string(path)
	var rows: Dictionary = {}
	var inside: bool = false
	for line: String in text.split("\n"):
		if line.begins_with("## 8a."):
			inside = true
		elif line.begins_with("## ") and inside:
			break
		if not inside or not line.begins_with("| S") and not line.begins_with("| Bài kiểm tra"):
			continue
		var cells: PackedStringArray = line.split("|")
		var code: String = "exam" if line.begins_with("| Bài kiểm tra") else cells[1].strip_edges().get_slice(" ", 0)
		rows[code] = [cells[2].strip_edges(), cells[3].strip_edges()]
	return rows


func test_table_matches_the_owner_document() -> void:
	var rows: Dictionary = _doc_rows()
	assert_int(rows.size()).override_failure_message("STUDENT_GAME_UX §8a not found").is_equal(19)
	var bad: PackedStringArray = []
	for code: String in rows.keys():
		var music_cell: String = String((rows[code] as Array)[0])
		var amb_cell: String = String((rows[code] as Array)[1])
		var row: Dictionary = AudioContextResolver.SCREEN_TABLE.get(code, {}) as Dictionary
		if row.is_empty():
			bad.append(code + " missing")
			continue
		var music: String = String(row["music"])
		var expected_music: String = AudioContextResolver.KEEP
		for id: String in ["menu", "hub", "boss", "arena", "learning"]:
			if music_cell.contains("`%s`" % id):
				expected_music = id
				break
		if music_cell.contains("hoặc nhạc vùng"):
			expected_music = AudioContextResolver.KEEP
		if music_cell.begins_with("**Tắt**") or music_cell.begins_with("Tắt khi"):
			expected_music = AudioContextResolver.OFF
		if music != expected_music:
			bad.append("%s music %s ≠ %s" % [code, music, expected_music])
		var expected_amb: String = AudioContextResolver.OFF if amb_cell == "—" or amb_cell.contains("Tắt") \
				else AudioContextResolver.KEEP
		if String(row["ambience"]) != expected_amb:
			bad.append("%s ambience %s ≠ %s" % [code, row["ambience"], expected_amb])
	assert_array(bad).is_empty()


func test_resolver_rules() -> void:
	var c: AudioCatalog = AudioCatalog.load_file()
	assert_str(AudioContextResolver.zone_music("", c)).is_equal("hub")
	assert_str(AudioContextResolver.zone_music("zone.learning_zone.math", c)).is_equal("zone.learning_zone.math")
	assert_str(AudioContextResolver.zone_music("amb.main_hub", c)).is_equal("hub")
	assert_str(AudioContextResolver.screen_music("S08", "zone.x")).is_equal("zone.x")
	assert_str(AudioContextResolver.screen_music("S17", "zone.x")).is_empty()
	assert_bool(AudioContextResolver.silences(&"exam", false)).is_true()
	assert_bool(AudioContextResolver.silences(&"challenge", true)).is_true()
	assert_bool(AudioContextResolver.silences(&"boss", false)).is_false()


func test_screens_set_their_context() -> void:
	for pair: Array in [["res://scenes/auth/login.gd", "MUSIC_MENU"],
			["res://scenes/character/character_creation_screen.gd", "MUSIC_MENU"],
			["res://scenes/learning/activity_host.gd", "MUSIC_LEARNING"]]:
		assert_str(FileAccess.get_file_as_string(String(pair[0]))).contains("AudioContextResolver.%s" % pair[1])
