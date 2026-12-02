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
