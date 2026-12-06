extends GdUnitTestSuite
## F063 (widget `balance_scale@1.0`, QUESTION_BANK §3.11, F063-AC-02/AC-03): the client state of the balance — the
## same moves as the server replay (`place`/`remove {w}`, each available weight at most once, at most `max_moves`
## moves) — and the `{state: {right_weights}, action_log}` response, without any answer key, target or verdict.

const CONFIG: Dictionary = {"left_weights": [5.0, 3.0], "available_weights": [1.0, 2.0, 4.0, 8.0], "max_moves": 6.0}


func _payload(config: Dictionary = CONFIG, version: String = "1.0") -> Dictionary:
	return {"stem": {"blocks": []}, "widget": "balance_scale", "widget_version": version, "config": config}


func _model(config: Dictionary = CONFIG) -> BalanceScaleModel:
	var m: BalanceScaleModel = BalanceScaleModel.new()
	assert_bool(m.configure(config)).is_true()
	return m


func _answer(payload: Dictionary = _payload()) -> InteractiveAnswer:
	var a: InteractiveAnswer = InteractiveAnswer.new()
	a.setup(payload)
	return a


func test_configure_reads_json_numbers_as_ints() -> void:
	var m: BalanceScaleModel = _model()
	assert_array(m.left_weights).is_equal([5, 3])
	assert_array(m.slots).is_equal([1, 2, 4, 8])
	assert_int(m.max_moves).is_equal(6)
	assert_int(m.moves_left()).is_equal(6)
	assert_int(m.left_total()).is_equal(8)
	assert_int(m.right_total()).is_equal(0)


func test_configure_refuses_a_config_outside_the_schema() -> void:
	var bad: Array[Dictionary] = [
		{}, {"left_weights": [], "available_weights": [1], "max_moves": 1},
		{"left_weights": [1], "available_weights": [0], "max_moves": 1},
		{"left_weights": [1], "available_weights": [1001], "max_moves": 1},
		{"left_weights": [1], "available_weights": [1], "max_moves": 0},
		{"left_weights": [1], "available_weights": [1], "max_moves": 51},
		{"left_weights": [1.5], "available_weights": [1], "max_moves": 1},
		{"left_weights": [1], "available_weights": ["2"], "max_moves": 1},
		{"left_weights": [1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1], "available_weights": [1], "max_moves": 1},
		{"left_weights": [1], "available_weights": [1], "max_moves": 1, "target": 1},
	]
	for config: Dictionary in bad:
		assert_bool(BalanceScaleModel.new().configure(config)).override_failure_message(str(config)).is_false()


func test_place_and_remove_follow_the_server_replay() -> void:
	var m: BalanceScaleModel = _model()
	assert_dict(m.place(3)).is_equal({"action": "place", "args": {"w": 8}})
	assert_dict(m.place(3)).is_empty()  # each available weight at most once
	assert_dict(m.place(0)).is_equal({"action": "place", "args": {"w": 1}})
	assert_array(m.right_weights()).is_equal([8, 1])
	assert_dict(m.remove(3)).is_equal({"action": "remove", "args": {"w": 8}})
	assert_dict(m.remove(3)).is_empty()  # not on the scale
	assert_array(m.right_weights()).is_equal([1])
	assert_int(m.moves_left()).is_equal(3)
	assert_dict(m.place(9)).is_empty()
	assert_dict(m.remove(-1)).is_empty()


func test_moves_stop_at_max_moves() -> void:
	var m: BalanceScaleModel = _model({"left_weights": [3], "available_weights": [1, 2], "max_moves": 2})
	assert_bool(m.place(0).is_empty()).is_false()
	assert_bool(m.place(1).is_empty()).is_false()
	assert_int(m.moves_left()).is_equal(0)
	assert_bool(m.can_move(0)).is_false()
	assert_dict(m.remove(0)).is_empty()
	assert_array(m.right_weights()).is_equal([1, 2])


func test_tilt_is_the_heavier_pan_only() -> void:
	var m: BalanceScaleModel = _model()
	assert_int(m.tilt()).is_equal(BalanceScaleModel.Tilt.LEFT_DOWN)
	m.place(3)
	assert_int(m.tilt()).is_equal(BalanceScaleModel.Tilt.LEVEL)
	m.place(0)
	assert_int(m.tilt()).is_equal(BalanceScaleModel.Tilt.RIGHT_DOWN)


func test_duplicate_weights_are_separate_slots() -> void:
	var m: BalanceScaleModel = _model({"left_weights": [4], "available_weights": [2, 2, 3], "max_moves": 5})
	m.place(1)
	m.place(0)
	assert_array(m.right_weights()).is_equal([2, 2])
	m.remove(1)
	assert_bool(m.on_right[0]).is_true()
	assert_bool(m.on_right[1]).is_false()


func test_replay_rebuilds_the_slots_from_a_saved_log() -> void:
	var m: BalanceScaleModel = _model()
	var log: Array = [
		{"t_ms": 10.0, "action": "place", "args": {"w": 4.0}}, {"t_ms": 20.0, "action": "place", "args": {"w": 2.0}},
		{"t_ms": 30.0, "action": "remove", "args": {"w": 4.0}}, {"t_ms": 40.0, "action": "place", "args": {"w": 1.0}},
	]
	assert_bool(m.replay(log)).is_true()
	assert_array(m.right_weights()).is_equal([2, 1])
	assert_int(m.moves_left()).is_equal(2)
	var forged: BalanceScaleModel = _model()
	assert_bool(forged.replay([{"t_ms": 1, "action": "place", "args": {"w": 7}}])).is_false()
	assert_array(forged.right_weights()).is_empty()


func test_answer_is_not_complete_until_a_weight_is_on_the_right_pan() -> void:
	var a: InteractiveAnswer = _answer()
	assert_bool(a.is_supported()).is_true()
	assert_bool(a.is_complete()).is_false()
	assert_dict(a.to_response()).is_empty()
	assert_bool(a.place_weight(2, 100)).is_true()
	assert_bool(a.is_complete()).is_true()
	assert_bool(a.remove_weight(2, 200)).is_true()
	assert_bool(a.is_complete()).is_false()


func test_response_is_the_state_and_the_log_only() -> void:
	var a: InteractiveAnswer = _answer()
	a.place_weight(3, 1200)
	a.place_weight(0, 2500)
	a.remove_weight(0, 3100)
	var response: Dictionary = a.to_response()
	assert_array(response.keys()).contains_exactly_in_any_order(["state", "action_log"])
	assert_dict(response["state"] as Dictionary).is_equal({"right_weights": [8]})
	assert_array(response["action_log"] as Array).is_equal([
		{"t_ms": 1200, "action": "place", "args": {"w": 8}}, {"t_ms": 2500, "action": "place", "args": {"w": 1}},
		{"t_ms": 3100, "action": "remove", "args": {"w": 1}},
	])
	# The Go validator decodes right_weights as []int: integers on the wire, never "8.0"; no target, no verdict.
	var text: String = JSON.stringify(response)
	assert_str(text).contains('"right_weights":[8]').contains('"w":1}')
	for word: String in ["target", "is_correct", "score", "balanced", "left_weights"]:
		assert_str(text).not_contains('"%s"' % word)


func test_saved_response_with_its_log_is_restored() -> void:
	var a: InteractiveAnswer = _answer()
	a.restore({"state": {"right_weights": [4.0, 2.0]}, "action_log": [
		{"t_ms": 10.0, "action": "place", "args": {"w": 4.0}}, {"t_ms": 20.0, "action": "place", "args": {"w": 2.0}}]})
	assert_array(a.balance.right_weights()).is_equal([4, 2])
	assert_int(a.balance.moves_left()).is_equal(4)
	a.place_weight(0, 30)
	var response: Dictionary = a.to_response()
	assert_dict(response["state"] as Dictionary).is_equal({"right_weights": [4, 2, 1]})
	assert_int((response["action_log"] as Array).size()).is_equal(3)


func test_saved_state_without_a_log_keeps_the_weights_and_counts_them_as_moves() -> void:
	var a: InteractiveAnswer = _answer()
	a.restore({"state": {"right_weights": [8.0, 9.0]}})
	assert_array(a.balance.right_weights()).is_equal([8])
	assert_int(a.balance.moves_left()).is_equal(5)
	assert_bool(a.is_complete()).is_true()


func test_other_widget_versions_need_an_update() -> void:
	assert_bool(_answer(_payload(CONFIG, "2.0")).is_supported()).is_false()
	assert_bool(_answer(_payload({"left_weights": [1]})).is_supported()).is_false()
	var other: InteractiveAnswer = _answer({"widget": "fraction_bar", "widget_version": "1.0", "config": {}})
	assert_bool(other.is_supported()).is_false()
	assert_bool(other.place_weight(0, 1)).is_false()
