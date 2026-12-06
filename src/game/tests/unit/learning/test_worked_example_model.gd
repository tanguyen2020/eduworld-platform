extends GdUnitTestSuite
## F149-AC-08 (T013): `WorkedExample` parses the `Lesson.worked_examples[]` of the contract fixture (generated from the
## OpenAPI example by tools/gen_fixtures.mjs, TEST FAKE data) and picks the example named by
## `feedback.worked_example_block_id`: the matching `id`, else the first one, none when the lesson has no example.

const BLOCK_ID: String = "we_mul_bags"
const STEP_AUDIO: String = "0f630000-0000-4000-8000-0000000000c3"


func _examples() -> Array[WorkedExample]:
	return WorkedExample.list_from(LearningFixtures.lesson_with_examples())


func test_parses_the_fixture_example_in_order() -> void:
	var list: Array[WorkedExample] = _examples()
	assert_int(list.size()).is_equal(1)
	var ex: WorkedExample = list[0]
	assert_str(ex.id).is_equal(BLOCK_ID)
	assert_int(ex.steps.size()).is_equal(3)
	assert_str(String(((ex.problem["blocks"] as Array)[0] as Dictionary)["text"])).contains("3 túi")
	assert_str(ex.step_audio_ref(0)).is_equal(STEP_AUDIO)
	assert_str(ex.step_audio_ref(1)).is_empty()
	var math: Dictionary = ((ex.steps[1]["content"] as Dictionary)["blocks"] as Array)[1] as Dictionary
	assert_str(String(math["type"])).is_equal("math")
	assert_bool(math.has("latex")).is_false()
	assert_bool(ex.has_self_explain()).is_true()
	assert_str(ex.media_url(STEP_AUDIO)).contains("/0f630000c3/")
	assert_str(ex.media_url("0f630000-0000-4000-8000-0000000000ff")).is_empty()


func test_pick_matches_the_block_id() -> void:
	var second: Dictionary = (LearningFixtures.lesson_with_examples()["worked_examples"] as Array)[0].duplicate(true)
	second["id"] = "we_other"
	var lesson: Dictionary = LearningFixtures.lesson_with_examples()
	(lesson["worked_examples"] as Array).push_front(second)
	var list: Array[WorkedExample] = WorkedExample.list_from(lesson)
	assert_str(WorkedExample.pick(list, BLOCK_ID).id).is_equal(BLOCK_ID)


func test_pick_falls_back_to_the_first_example() -> void:
	var list: Array[WorkedExample] = _examples()
	assert_str(WorkedExample.pick(list, "we_missing").id).is_equal(BLOCK_ID)
	assert_str(WorkedExample.pick(list, "").id).is_equal(BLOCK_ID)


func test_no_examples_pick_null() -> void:
	assert_object(WorkedExample.pick(WorkedExample.list_from(LearningFixtures.lesson()), BLOCK_ID)).is_null()
	assert_object(WorkedExample.pick([], "")).is_null()


func test_invalid_entries_are_skipped() -> void:
	var lesson: Dictionary = {"worked_examples": [
		"x", {"id": "bad id", "problem": {"blocks": []}, "steps": [{"content": {"blocks": []}}]},
		{"id": "we_ok", "problem": {"blocks": []}, "steps": []},
		{"id": "we_ok2", "problem": {"blocks": []}, "steps": [{"content": {"blocks": []}}]},
	]}
	var list: Array[WorkedExample] = WorkedExample.list_from(lesson)
	assert_int(list.size()).is_equal(1)
	assert_str(list[0].id).is_equal("we_ok2")


func test_feedback_reads_the_block_id() -> void:
	var r: ResponseResultModel = ResponseResultModel.from_dict(LearningFixtures.response_result())
	assert_str(r.feedback.worked_example_block_id).is_equal(BLOCK_ID)
	var data: Dictionary = LearningFixtures.response_result()
	(data["feedback"] as Dictionary)["worked_example_block_id"] = "NOT VALID"
	assert_str(ResponseResultModel.from_dict(data).feedback.worked_example_block_id).is_empty()
