extends GdUnitTestSuite
## F071 edge case (spec: give_quest → 404 when the quest is not given to the tenant, the client shows the fallback line;
## live run 2026-12-06): the bubble shows only the fallback line and "Tiếp"/"Đóng" — the choices are gone, so the
## student cannot press "Mình giúp được!" again — and "Tiếp" closes the bubble.

const BUBBLE: String = "res://scenes/npc/DialogueBubble.tscn"


func test_failed_action_leaves_only_the_fallback_line() -> void:
	var runner: GdUnitSceneRunner = scene_runner(BUBBLE)
	await runner.simulate_frames(1)
	var bubble: Control = runner.scene() as Control
	var actions: DialogueActions = bubble.get("actions") as DialogueActions
	actions.quest_api = func(_action: Dictionary) -> ApiResult:
		var r: ApiResult = ApiResult.new()
		r.ok = false
		r.status = 404
		r.code = "NOT_FOUND"
		return r
	var dialogue: DialogueRunner = bubble.get("runner") as DialogueRunner
	dialogue.grade_level = 3
	assert_bool(dialogue.load_graph(WorldFixtures.dialogue())).is_true()
	bubble.show()
	await dialogue.start()
	await runner.simulate_frames(2)
	var choices: Control = bubble.find_child("Choices", true, false) as Control
	assert_int(choices.get_child_count()).is_equal(2)
	await bubble.call("_on_choice", 0)
	await runner.simulate_frames(2)
	assert_str((bubble.find_child("Body", true, false) as Label).text).is_equal(tr(DialogueActions.NOTICE_UNAVAILABLE))
	assert_int(choices.get_child_count()).is_equal(0)
	assert_bool((bubble.find_child("Next", true, false) as Button).visible).is_true()
	await bubble.call("_on_next")
	assert_bool(bubble.visible).is_false()
