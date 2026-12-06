extends GdUnitTestSuite
## F138 (R33): the character controller and the animation driver read their tuning from one client source,
## `CharacterDefaults`, whose values are the code-scoped CONFIG_DEFAULTS entries `walk_speed` / `run_speed`
## (CHARACTER_SYSTEM §2: 3.0 / 5.5 m/s), `chr_anim_blend_time` (0.15 s, jump → fall → land 0.1 s), `avatar_blink`
## (every 3.4 s for 0.12 s) and `chr_lod_distances` (8 / 18 / 30 m) — never literals in PlayerController / AnimDriver /
## AvatarBuilder. The textured clips are solved without foot sliding at the same speeds
## (`extras.ground_speed` of `anim_kid_a.glb`).

const CONFIG_DEFAULTS: String = "../../docs/00-overview/CONFIG_DEFAULTS.md"


func _row(key: String) -> String:
	var path: String = ProjectSettings.globalize_path("res://").path_join(CONFIG_DEFAULTS).simplify_path()
	var text: String = FileAccess.get_file_as_string(path)
	assert_str(text).override_failure_message("CONFIG_DEFAULTS.md not found at " + path).is_not_empty()
	for line: String in text.split("\n"):
		if line.begins_with("| `%s`" % key):
			return line
	return ""


func _numbers(cell: String) -> PackedFloat64Array:
	var out: PackedFloat64Array = []
	for m: RegExMatch in RegEx.create_from_string("[0-9]+(?:,[0-9]+)?").search_all(cell):
		out.append(m.get_string().replace(",", ".").to_float())
	return out


func test_values_match_config_defaults() -> void:
	var speeds: PackedFloat64Array = _numbers(_row("walk_speed").split("|")[2])
	assert_float(CharacterDefaults.WALK_SPEED).is_equal_approx(speeds[0], 0.0001)
	assert_float(CharacterDefaults.RUN_SPEED).is_equal_approx(speeds[1], 0.0001)
	var blend: PackedFloat64Array = _numbers(_row("chr_anim_blend_time").split("|")[2])
	assert_float(CharacterDefaults.ANIM_BLEND_TIME).is_equal_approx(blend[0], 0.0001)
	assert_float(CharacterDefaults.ANIM_BLEND_AIR).is_equal_approx(blend[1], 0.0001)
	var blink: PackedFloat64Array = _numbers(_row("avatar_blink").split("|")[2])
	assert_float(CharacterDefaults.BLINK_EVERY).is_equal_approx(blink[0], 0.0001)
	assert_float(CharacterDefaults.BLINK_TIME).is_equal_approx(blink[1], 0.0001)
	var lods: PackedFloat64Array = _numbers(_row("chr_lod_distances").split("|")[2])
	assert_int(CharacterDefaults.LOD_DISTANCES.size()).is_equal(3)
	for i: int in 3:
		assert_float(CharacterDefaults.LOD_DISTANCES[i]).is_equal_approx(lods[i], 0.0001)


func test_controller_and_avatar_use_the_single_source() -> void:
	var p: PlayerController = auto_free(PlayerController.new()) as PlayerController
	assert_float(p.walk_speed).is_equal(CharacterDefaults.WALK_SPEED)
	assert_float(p.run_speed).is_equal(CharacterDefaults.RUN_SPEED)
	assert_float(AvatarBuilder.BLINK_EVERY).is_equal(CharacterDefaults.BLINK_EVERY)
	assert_float(AvatarBuilder.BLINK_TIME).is_equal(CharacterDefaults.BLINK_TIME)
	# No literal speed left in the controller source (R33).
	var source: String = FileAccess.get_file_as_string("res://scripts/player/player_controller.gd")
	assert_bool(RegEx.create_from_string("var (walk|run)_speed: float = [0-9]").search(source) == null).is_true()


func test_textured_walk_and_run_are_solved_at_the_controller_speeds() -> void:
	var clips: Dictionary = TexturedKit.clips()
	assert_bool(clips.has(&"walk") and clips.has(&"run")).is_true()
	assert_float(TexturedKit.ground_speed(clips[&"walk"] as Animation)).is_equal_approx(CharacterDefaults.WALK_SPEED, 0.001)
	assert_float(TexturedKit.ground_speed(clips[&"run"] as Animation)).is_equal_approx(CharacterDefaults.RUN_SPEED, 0.001)


## Numbers of a cell with their sign ("−" U+2212 or "-"), decimal comma.
func _signed_numbers(cell: String) -> PackedFloat64Array:
	var out: PackedFloat64Array = []
	for m: RegExMatch in RegEx.create_from_string("([−-]?)([0-9]+(?:,[0-9]+)?)").search_all(cell):
		var value: float = m.get_string(2).replace(",", ".").to_float()
		out.append(-value if not m.get_string(1).is_empty() else value)
	return out


## F148-AC-10 (R33): the camera values come from one client source whose numbers are CONFIG_DEFAULTS `camera_distance`
## (4–8 m, default 6), `camera_pitch` (−10 … −55°, CHARACTER_SYSTEM §3) and `camera_collision_margin` (0,2 m).
func test_camera_values_match_config_defaults() -> void:
	var distance: PackedFloat64Array = _signed_numbers(_row("camera_distance").split("|")[2])
	assert_int(distance.size()).override_failure_message("camera_distance: min, max, default first").is_greater_equal(3)
	assert_float(CharacterDefaults.CAMERA_DISTANCE_MIN).is_equal_approx(distance[0], 0.0001)
	assert_float(CharacterDefaults.CAMERA_DISTANCE_MAX).is_equal_approx(distance[1], 0.0001)
	assert_float(CharacterDefaults.CAMERA_DISTANCE_DEFAULT).is_equal_approx(distance[2], 0.0001)
	var pitch: PackedFloat64Array = _signed_numbers(_row("camera_pitch").split("|")[2])
	assert_int(pitch.size()).override_failure_message("camera_pitch: two bounds first").is_greater_equal(2)
	assert_float(CharacterDefaults.CAMERA_PITCH_MAX_DEG).is_equal_approx(maxf(pitch[0], pitch[1]), 0.0001)
	assert_float(CharacterDefaults.CAMERA_PITCH_MIN_DEG).is_equal_approx(minf(pitch[0], pitch[1]), 0.0001)
	var margin: PackedFloat64Array = _signed_numbers(_row("camera_collision_margin").split("|")[2])
	assert_float(CharacterDefaults.CAMERA_COLLISION_MARGIN).is_equal_approx(margin[0], 0.0001)


## F148-AC-10: CHARACTER_SYSTEM §3 (owner of the camera rules) has the same pitch range and distances.
func test_camera_values_match_character_system() -> void:
	var path: String = ProjectSettings.globalize_path("res://").path_join("../../docs/01-game-design/CHARACTER_SYSTEM.md").simplify_path()
	var text: String = FileAccess.get_file_as_string(path)
	var distance_row: String = ""
	var pitch_row: String = ""
	for line: String in text.split("\n"):
		if line.begins_with("| Khoảng cách |"):
			distance_row = line
		elif line.begins_with("| Góc pitch |"):
			pitch_row = line
	var distance: PackedFloat64Array = _signed_numbers(distance_row.split("|")[2])
	assert_float(distance[0]).is_equal_approx(CharacterDefaults.CAMERA_DISTANCE_MIN, 0.0001)
	assert_float(distance[1]).is_equal_approx(CharacterDefaults.CAMERA_DISTANCE_MAX, 0.0001)
	assert_float(distance[2]).is_equal_approx(CharacterDefaults.CAMERA_DISTANCE_DEFAULT, 0.0001)
	var pitch: PackedFloat64Array = _signed_numbers(pitch_row.split("|")[2])
	assert_float(pitch[0]).is_equal_approx(CharacterDefaults.CAMERA_PITCH_MAX_DEG, 0.0001)
	assert_float(pitch[1]).is_equal_approx(CharacterDefaults.CAMERA_PITCH_MIN_DEG, 0.0001)
