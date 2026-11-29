extends GdUnitTestSuite
## F137-AC-27, AC-28 (TC-UI-015): a zone with `ambience_id` loops its ambience and crossfades it on a zone change,
## silent in an exam, lower under a voice; footsteps are only those of the student's own character, at the walk / run
## cadence, on by default at Medium/High and off at Low, and the "Tiếng bước chân" switch applies at once.

var _footsteps: int = -1
var _quality: String = ""


func before_test() -> void:
	_footsteps = Settings.footsteps
	_quality = QualityManager.preset


func after_test() -> void:
	Settings.footsteps = _footsteps
	QualityManager.preset = _quality


func test_ambience_loops_crossfades_and_follows_the_rules() -> void:
	var d: Node = AudioHarness.director(self)
	d.call("enter_zone", "main_hub", "hub", "amb.main_hub")
	assert_str(String(d.get("ambience_id"))).is_equal("amb.main_hub")
	d.call("enter_zone", "learning_zone.math", "zone.learning_zone.math", "amb.learning_zone.math")
	assert_str(String(d.get("ambience_id"))).is_equal("amb.learning_zone.math")
	var playing: int = 0
	for n: String in ["Ambience0", "Ambience1"]:
		if (d.get_node(n) as AudioStreamPlayer).stream != null:
			playing += 1
	assert_int(playing).is_equal(1)
	d.call("set_blocking_activity", &"exam")
	assert_bool(bool(d.call("music_ducked"))).is_true()
	d.call("set_blocking_activity", &"")
	d.call("voice_started", self)
	assert_float((d.get("duck") as AudioDuckStack).level_db()).is_equal(-12.0)
	d.call("voice_finished", self)
	d.free()


func test_footsteps_follow_cadence_preset_and_switch() -> void:
	var steps: FootstepEmitter = FootstepEmitter.new()
	add_child(steps)
	Settings.footsteps = -1
	QualityManager.preset = QualityPolicy.MEDIUM
	assert_bool(FootstepEmitter.enabled()).is_true()
	QualityManager.preset = QualityPolicy.LOW
	assert_bool(FootstepEmitter.enabled()).is_false()
	QualityManager.preset = QualityPolicy.MEDIUM
	# Standing or in the air: no step; walking: one step per WALK_INTERVAL; running faster.
	assert_str(String(steps.tick(1.0, 0.0, true))).is_empty()
	assert_str(String(steps.tick(1.0, 2.0, false))).is_empty()
	var start: int = steps.due
	for i: int in 20:
		steps.tick(0.1, 2.5, true)
	var walk: int = steps.due - start
	start = steps.due
	for i: int in 20:
		steps.tick(0.1, 5.0, true)
	var run: int = steps.due - start
	assert_int(walk).is_equal(4)
	assert_int(run).is_greater(walk)
	assert_int(steps.steps).is_greater(0)
	Settings.footsteps = 0
	assert_bool(FootstepEmitter.enabled()).is_false()
	start = steps.due
	steps.tick(1.0, 2.5, true)
	assert_int(steps.due).is_equal(start)
	steps.free()


func test_only_the_local_player_has_footsteps() -> void:
	assert_str(FileAccess.get_file_as_string("res://scripts/player/player_controller.gd")).contains("FootstepEmitter.new()")
	for path: String in ["res://scripts/multiplayer", "res://scenes/npc"]:
		if DirAccess.dir_exists_absolute(path):
			for f: String in DirAccess.get_files_at(path):
				if f.ends_with(".gd"):
					assert_str(FileAccess.get_file_as_string(path.path_join(f))).not_contains("FootstepEmitter")
