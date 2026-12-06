extends GdUnitTestSuite
## F071 kịch bản 13 trên stack (2026-12-06): the bootstrap carries the grade in `student.grade_level` (PlayerBootstrap,
## ADR-0095), not at the top level — the bubble read 0 and Ông Số's grade-3 choice "Chơi trò ghép thẻ bảng nhân!"
## never showed to a grade-3 student.

const BUBBLE: String = "res://scenes/npc/DialogueBubble.tscn"

var _saved_player: Dictionary = {}


func before_test() -> void:
	_saved_player = AppState.player


func after_test() -> void:
	AppState.player = _saved_player


func test_grade_comes_from_the_student_of_the_bootstrap() -> void:
	var runner: GdUnitSceneRunner = scene_runner(BUBBLE)
	await runner.simulate_frames(1)
	var bubble: Control = runner.scene() as Control
	AppState.player = {"student": {"grade_level": 3.0}, "game_profile": {"level": 2.0}}
	bubble.call("apply_player_facts")
	var dialogue: DialogueRunner = bubble.get("runner") as DialogueRunner
	assert_int(dialogue.grade_level).is_equal(3)
	assert_int(dialogue.player_level).is_equal(2)


func test_no_student_means_no_grade_choice() -> void:
	var runner: GdUnitSceneRunner = scene_runner(BUBBLE)
	await runner.simulate_frames(1)
	var bubble: Control = runner.scene() as Control
	AppState.player = {"game_profile": {"level": 1}}
	bubble.call("apply_player_facts")
	assert_int((bubble.get("runner") as DialogueRunner).grade_level).is_equal(0)
