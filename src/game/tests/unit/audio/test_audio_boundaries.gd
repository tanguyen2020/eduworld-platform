extends GdUnitTestSuite
## F137-AC-06, AC-32 (architecture): scenes only declare sound data and send intents — no AudioStreamPlayer in a `.tscn`
## or `.gd` outside the allowlist `tools/audio/player_allowlist.txt` (AudioDirector, FootstepEmitter, the media/voice
## players that existed before F137), no scene calls `play()` on a sound of its own; every zone scene declares catalog
## ids; the logic is in pure classes testable without an audio server; the audio telemetry carries kinds, never file
## names.

const ALLOWLIST: String = "res://tools/audio/player_allowlist.txt"
const ROOTS: PackedStringArray = ["res://scripts", "res://scenes"]


func _allowlist() -> PackedStringArray:
	var out: PackedStringArray = []
	for line: String in FileAccess.get_file_as_string(ALLOWLIST).split("\n"):
		var l: String = line.strip_edges()
		if not l.is_empty() and not l.begins_with("#"):
			out.append(l)
	return out


func _files(dir: String, out: PackedStringArray) -> void:
	for f: String in DirAccess.get_files_at(dir):
		if f.ends_with(".gd") or f.ends_with(".tscn"):
			out.append(dir.path_join(f))
	for sub: String in DirAccess.get_directories_at(dir):
		_files(dir.path_join(sub), out)


func test_no_audio_player_outside_the_allowlist() -> void:
	var allowed: PackedStringArray = _allowlist()
	assert_bool(allowed.has("res://scripts/core/audio_director.gd")).is_true()
	assert_bool(allowed.has("res://scripts/player/footstep_emitter.gd")).is_true()
	var files: PackedStringArray = []
	for root: String in ROOTS:
		_files(root, files)
	var bad: PackedStringArray = []
	for f: String in files:
		if allowed.has(f):
			continue
		var text: String = FileAccess.get_file_as_string(f)
		if text.contains("AudioStreamPlayer") or text.contains("AudioStreamPlayer3D") or text.contains("AudioStreamPlayer2D"):
			bad.append(f)
	assert_array(bad).override_failure_message("AudioStreamPlayer outside the allowlist: %s" % ", ".join(bad)).is_empty()


func test_zone_scenes_declare_catalog_ids() -> void:
	var c: AudioCatalog = AudioCatalog.load_file()
	var dir: String = "res://scenes/world/zones"
	var problems: PackedStringArray = []
	var zones: int = 0
	for sub: String in DirAccess.get_directories_at(dir):
		var text: String = FileAccess.get_file_as_string(dir.path_join(sub).path_join("Zone.tscn"))
		zones += 1
		var music: RegExMatch = RegEx.create_from_string("(?m)^music_id = \"([^\"]*)\"").search(text)
		var amb: RegExMatch = RegEx.create_from_string("(?m)^ambience_id = \"([^\"]*)\"").search(text)
		if music == null or c.kind_of(music.get_string(1)) != "music":
			problems.append(sub + " music_id")
		if amb == null or c.kind_of(amb.get_string(1)) != "ambience":
			problems.append(sub + " ambience_id")
	assert_int(zones).is_equal(12)
	assert_array(problems).is_empty()


func test_choice_logic_is_pure() -> void:
	for path: String in ["res://scripts/core/audio_catalog.gd", "res://scripts/core/audio_duck_stack.gd",
			"res://scripts/core/audio_context_resolver.gd", "res://scripts/core/audio_sfx_pool.gd"]:
		var text: String = FileAccess.get_file_as_string(path)
		assert_str(text).contains("extends RefCounted")
		assert_str(text).not_contains("AudioStreamPlayer")
		assert_str(text).not_contains("AudioServer")


func test_audio_telemetry_carries_kinds_only() -> void:
	var text: String = FileAccess.get_file_as_string("res://scripts/core/audio_director.gd")
	var m: RegExMatch = RegEx.create_from_string("queue_telemetry\", \"([^\"]*)\" % \\[event, kind\\]").search(text)
	assert_object(m).is_not_null()
	assert_str(m.get_string(1)).is_equal("%s_%s")
