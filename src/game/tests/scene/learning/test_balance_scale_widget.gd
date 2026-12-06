extends GdUnitTestSuite
## F063 (widget `balance_scale@1.0`, F063-AC-02/AC-03/AC-07, STUDENT_GAME_UX_LEARNING §4.3): the `interactive` scene
## draws the balance of the contract fixture (left plate 5 + 3, tray 1 · 2 · 4 · 8, 6 moves), a tap moves a weight
## onto the right plate and back, the beam follows the heavier plate, "Còn N lượt" counts down and stops the weights at
## 0, a locked item takes no tap, a saved answer comes back on the plate — and nothing but `{state, action_log}` leaves.

var _prepared: Array = []


func _ctx(band: String = "g1_3") -> RendererContext:
	var ctx: RendererContext = RendererContext.new()
	ctx.content_language = "vi"
	ctx.grade_band = band
	return ctx


func _scene(band: String = "g1_3", config: Dictionary = {}) -> QuestionRendererBase:
	var q: QuestionRendererBase = auto_free(QuestionRendererRegistry.instantiate("interactive")) as QuestionRendererBase
	q.size = Vector2(1100, 420)
	add_child(q)
	var item: Dictionary = LearningFixtures.item_of("interactive").duplicate(true)
	if not config.is_empty():
		(item["render_payload"] as Dictionary)["config"] = config
	q.setup(QuestionRenderModel.from_dict(item), _ctx(band))
	_prepared.clear()
	q.response_prepared.connect(func(position: int, response: Dictionary) -> void: _prepared.append([position, response]))
	return q


func _widget(q: QuestionRendererBase) -> BalanceScaleWidget:
	return q.get("balance") as BalanceScaleWidget


func _view(q: QuestionRendererBase) -> BalanceScaleView:
	return _widget(q).get_node("%Scale") as BalanceScaleView


func test_fixture_draws_the_left_plate_and_the_tray() -> void:
	var q: QuestionRendererBase = _scene()
	var w: BalanceScaleWidget = _widget(q)
	assert_object(w).is_not_null()
	assert_str((q.get_node("%Prompt") as Label).text).is_equal("ui.balance_scale.prompt")
	assert_int(_view(q).left_tiles.size()).is_equal(2)
	assert_int((_view(q).left_tiles[0] as WeightBlock).weight).is_equal(5)
	assert_int((_view(q).left_tiles[0] as WeightBlock).palette).is_equal(-1)
	assert_int((_view(q).left_tiles[0] as WeightBlock).mouse_filter).is_equal(Control.MOUSE_FILTER_IGNORE)
	var values: Array[int] = []
	for b: WeightBlock in w.tray_buttons:
		values.append(b.weight)
	assert_array(values).is_equal([1, 2, 4, 8])
	assert_bool(q.is_complete()).is_false()
	assert_str((w.get_node("%Status") as Label).text).is_equal("ui.balance_scale.left_heavier")
	assert_float(_view(q).tilt_deg).is_less(0.0)


func test_tap_puts_a_weight_on_the_plate_and_tap_again_takes_it_back() -> void:
	var q: QuestionRendererBase = _scene()
	var w: BalanceScaleWidget = _widget(q)
	w.tray_buttons[3].pressed.emit()
	assert_bool(w.tray_buttons[3].ghost).is_true()
	assert_array(w.plate_slots()).is_equal([3])
	assert_bool((w.plate_buttons[3] as WeightBlock).visible).is_true()
	assert_int(_view(q).right_tiles.size()).is_equal(1)
	assert_str((w.get_node("%Status") as Label).text).is_equal("ui.balance_scale.level")
	assert_bool(q.is_complete()).is_true()
	# Tap the weight on the plate: it goes back to the tray.
	(w.plate_buttons[3] as WeightBlock).pressed.emit()
	assert_bool(w.tray_buttons[3].ghost).is_false()
	assert_bool(w.plate_slots().is_empty()).is_true()
	assert_bool(q.is_complete()).is_false()


func test_moves_count_down_and_stop_the_weights() -> void:
	var q: QuestionRendererBase = _scene("g8_9", {"left_weights": [3], "available_weights": [1, 2], "max_moves": 2})
	var w: BalanceScaleWidget = _widget(q)
	var moves: Label = w.get_node("%Moves") as Label
	assert_str(moves.text).contains("2")
	w.tray_buttons[0].pressed.emit()
	w.tray_buttons[1].pressed.emit()
	assert_str(moves.text).is_equal(tr("ui.balance_scale.no_moves"))
	for b: WeightBlock in w.tray_buttons:
		assert_int(b.mouse_filter).is_equal(Control.MOUSE_FILTER_IGNORE)
	(w.plate_buttons[0] as WeightBlock).pressed.emit()
	assert_array((q.current_response()["state"] as Dictionary)["right_weights"] as Array).is_equal([1, 2])
	assert_int((q.current_response()["action_log"] as Array).size()).is_equal(2)


func test_locked_item_takes_no_tap() -> void:
	var q: QuestionRendererBase = _scene()
	q.set_locked(true)
	var w: BalanceScaleWidget = _widget(q)
	assert_int(w.tray_buttons[0].mouse_filter).is_equal(Control.MOUSE_FILTER_IGNORE)
	w.tray_buttons[0].pressed.emit()
	assert_bool(w.plate_slots().is_empty()).is_true()
	assert_bool(q.commit()).is_false()


func test_saved_answer_comes_back_on_the_plate() -> void:
	var q: QuestionRendererBase = _scene()
	q.restore({"state": {"right_weights": [8]}, "action_log": [{"t_ms": 5, "action": "place", "args": {"w": 8}}]})
	var w: BalanceScaleWidget = _widget(q)
	assert_array(w.plate_slots()).is_equal([3])
	assert_bool((w.plate_buttons[3] as WeightBlock).visible).is_true()
	assert_bool(w.tray_buttons[3].ghost).is_true()
	assert_str((w.get_node("%Moves") as Label).text).contains("5")


func test_commit_sends_only_state_and_log() -> void:
	var q: QuestionRendererBase = _scene()
	var w: BalanceScaleWidget = _widget(q)
	w.tray_buttons[1].pressed.emit()
	w.tray_buttons[2].pressed.emit()
	assert_bool(q.commit()).is_true()
	var response: Dictionary = _prepared[0][1] as Dictionary
	assert_array(response.keys()).contains_exactly_in_any_order(["state", "action_log"])
	assert_dict(response["state"] as Dictionary).is_equal({"right_weights": [2, 4]})
	var text: String = JSON.stringify(response)
	for word: String in ["score", "is_correct", "target", "answer_key"]:
		assert_str(text).not_contains('"%s"' % word)


func test_plate_weights_fit_the_plate() -> void:
	var q: QuestionRendererBase = _scene("g1_3",
			{"left_weights": [1, 2, 3, 4, 5, 6, 7, 8, 9, 10], "available_weights": [1, 2, 3, 4, 5, 6], "max_moves": 10})
	await await_idle_frame()
	await await_idle_frame()
	var view: BalanceScaleView = _view(q)
	assert_float(view.size.x).is_greater(0.0)
	for t: Control in view.left_tiles:
		assert_float(t.position.x).is_greater_equal(0.0)
		assert_float(t.position.y).is_greater_equal(0.0)
		assert_float(t.position.x + t.size.x).is_less_equal(view.size.x + 0.5)
		assert_float(t.size.x).is_greater_equal(float(UiTokens.DENSITY_BUTTON_MIN_HEIGHT["g1_3"]) - 0.5)
