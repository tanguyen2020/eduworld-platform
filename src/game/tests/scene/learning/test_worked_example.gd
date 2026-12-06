extends GdUnitTestSuite
## F063-AC-17, F149-AC-08/09/10/12 (T014): when the option feedback has a `worked_example_ref`, the strip shows
## "Xem ví dụ giải từng bước"; pressing it loads the lesson with `getLesson` (one request, nothing else) and opens the
## example named by `worked_example_block_id` step by step: the problem and "Bước 1/3", "Tiếp" adds the next step
## under the ones already seen, after the last step "Tiếp" goes away and "Em thử nghĩ:" shows the self-explain prompt;
## formulas are the SVG of `math_ref` (MathSvgCache, FakeHttp). A lesson without examples shows its title + summary;
## a refused `getLesson` shows the friendly "not available" text with "Đóng", without retrying. FakeHttp and the
## contract fixtures are TEST FAKE data (AGENTS R17).

const HOST_SCENE: String = "res://scenes/learning/ActivityHost.tscn"
const OVERLAY_SCENE: String = "res://scenes/learning/WorkedExampleOverlay.tscn"

var h: AuthHarness = null


func before_test() -> void:
	h = AuthHarness.create()
	await h.sign_in()


func after_test() -> void:
	QualityManager.suspend_reasons.clear()
	h.dispose()


func _host_after_wrong_answer() -> Control:
	var host: Control = auto_free((load(HOST_SCENE) as PackedScene).instantiate()) as Control
	host.set("services", ServiceLocator.new(h.api, AppState, h.clock))
	host.set("client_version", "1.2.3")
	add_child(host)
	h.http.reply(LearningFixtures.ROUTE_START, 201, LearningFixtures.fresh_attempt())
	await host.call("open", {"activity_id": LearningFixtures.ACTIVITY_ID})
	h.http.reply(LearningFixtures.ROUTE_RESPOND, 200, LearningFixtures.response_result())
	# F098: the tap itself sends a single-choice answer in practice (no "Kiểm tra" press).
	(host.get("renderer") as QuizActivityRenderer).select_index(0)
	var button: Button = _button(host)
	for i: int in 60:
		await await_idle_frame()
		if button.visible:
			break
	return host


func _button(host: Control) -> Button:
	return (host.get_node("%FeedbackStrip") as Control).get_node("%WorkedExample") as Button


func _overlay(host: Control) -> Control:
	return host.get_node("%WorkedExample") as Control


func _press_and_wait(host: Control) -> Control:
	_button(host).pressed.emit()
	var overlay: Control = _overlay(host)
	for i: int in 60:
		await await_idle_frame()
		if overlay.visible:
			break
	for i: int in 10:
		await await_idle_frame()
	return overlay


func _standalone(size: Vector2 = Vector2(1152, 648)) -> Control:
	var overlay: Control = auto_free((load(OVERLAY_SCENE) as PackedScene).instantiate()) as Control
	add_child(overlay)
	overlay.set_anchors_preset(Control.PRESET_TOP_LEFT)
	overlay.position = Vector2.ZERO
	overlay.size = size
	return overlay


func _ctx() -> RendererContext:
	var ctx: RendererContext = RendererContext.new()
	ctx.math = MathSvgCache.new(h.http, "https://cdn.example.invalid")
	return ctx


func _texts(node: Node) -> String:
	var out: PackedStringArray = []
	for label: Node in node.find_children("*", "Label", true, false):
		if (label as Label).is_visible_in_tree():
			out.append(node.tr((label as Label).text))
	return " | ".join(out)


func _step(n: int) -> String:
	return tr("ui.worked_example.step").format({"n": n, "total": 3})


func test_worked_example_button_opens_the_example_step_by_step() -> void:
	var host: Control = await _host_after_wrong_answer()
	var button: Button = _button(host)
	assert_bool(button.visible).is_true()
	assert_str(button.text).is_equal("ui.feedback.worked_example")
	h.http.reply(LearningFixtures.ROUTE_LESSON, 200, LearningFixtures.lesson_with_examples())
	var cdn: String = (host.get("services") as ServiceLocator).math_svg.cdn_base_url
	h.http.reply_bytes("GET %s/math/*" % cdn, 200, LearningFixtures.math_svg())
	var before: int = h.http.requests.size()
	var overlay: Control = await _press_and_wait(host)
	assert_bool(overlay.visible).is_true()
	assert_str(h.http.last(LearningFixtures.ROUTE_LESSON).path).is_equal("/learning/lessons/%s" % LearningFixtures.LESSON_ID)
	assert_str(String(overlay.call("title_text"))).is_equal("Đếm cam trong các túi")
	assert_str(String(overlay.get("example_id"))).is_equal("we_mul_bags")
	assert_int(int(overlay.call("shown_step_count"))).is_equal(1)
	assert_str(_texts(overlay)).contains("3 túi, mỗi túi 6 quả cam")
	assert_str(_texts(overlay)).contains(_step(1))
	var next: Button = overlay.get_node("%Next") as Button
	var close: Button = overlay.get_node("%Close") as Button
	assert_bool(next.is_visible_in_tree()).is_true()
	assert_bool(close.is_visible_in_tree()).is_true()
	assert_bool((overlay.get_node("%Think") as Control).visible).is_false()
	next.pressed.emit()
	next.pressed.emit()
	for i: int in 20:
		await await_idle_frame()
	assert_int(int(overlay.call("shown_step_count"))).is_equal(3)
	var texts: String = _texts(overlay)
	assert_str(texts).contains(_step(1))
	assert_str(texts).contains(_step(2))
	assert_str(texts).contains(_step(3))
	assert_str(texts).contains("Vậy có tất cả 18 quả cam.")
	assert_bool(next.is_visible_in_tree()).is_false()
	assert_bool((overlay.get_node("%Think") as Control).is_visible_in_tree()).is_true()
	assert_str(texts).contains("Vì sao ta nhân mà không cộng 3 với 6?")
	assert_bool(close.is_visible_in_tree()).is_true()
	# F149-AC-10: the formula of step 2 is the SVG of its math_ref, drawn by MathSvgCache.
	var formulas: Array[Node] = overlay.find_children("*", "MathInline", true, false)
	assert_int(formulas.size()).is_equal(1)
	assert_bool(bool(formulas[0].get("loaded"))).is_true()
	# F149-AC-09: nothing but getLesson, the formula SVG and the signed voice clips (GETs) was requested; no input.
	assert_int(h.http.count(LearningFixtures.ROUTE_LESSON)).is_equal(1)
	for r: FakeHttp.Recorded in h.http.requests.slice(before):
		var allowed: bool = r.method == "GET" and (r.url.contains("/learning/lessons/") \
				or r.url.begins_with(cdn + "/math/") or r.url.begins_with("https://cdn.example.invalid/media/"))
		assert_bool(allowed).override_failure_message(r.url).is_true()
	assert_int(overlay.find_children("*", "LineEdit", true, false).size()).is_equal(0)
	assert_int(overlay.find_children("*", "TextEdit", true, false).size()).is_equal(0)
	var closed: Array[bool] = [false]
	overlay.connect("closed", func() -> void: closed[0] = true)
	close.pressed.emit()
	assert_bool(overlay.visible).is_false()
	assert_bool(closed[0]).is_true()
	host.call("close")


func test_reopening_starts_again_from_step_one() -> void:
	var overlay: Control = _standalone()
	overlay.call("open_lesson", LearningFixtures.lesson_with_examples(), _ctx(), "we_mul_bags")
	overlay.call("next_step")
	overlay.call("next_step")
	overlay.call("next_step")
	assert_int(int(overlay.call("shown_step_count"))).is_equal(3)
	overlay.call("close")
	overlay.call("open_lesson", LearningFixtures.lesson_with_examples(), _ctx(), "we_mul_bags")
	assert_int(int(overlay.call("shown_step_count"))).is_equal(1)
	assert_bool((overlay.get_node("%Next") as Control).visible).is_true()


func test_block_id_picks_the_example_else_the_first() -> void:
	var lesson: Dictionary = LearningFixtures.lesson_with_examples()
	var other: Dictionary = ((lesson["worked_examples"] as Array)[0] as Dictionary).duplicate(true)
	other["id"] = "we_other"
	other["title"] = {"vi": "Ví dụ khác"}
	(lesson["worked_examples"] as Array).push_front(other)
	var overlay: Control = _standalone()
	overlay.call("open_lesson", lesson, _ctx(), "we_mul_bags")
	assert_str(String(overlay.get("example_id"))).is_equal("we_mul_bags")
	overlay.call("open_lesson", lesson, _ctx(), "we_missing")
	assert_str(String(overlay.get("example_id"))).is_equal("we_other")
	assert_str(String(overlay.call("title_text"))).is_equal("Ví dụ khác")


func test_new_step_scrolls_into_view() -> void:
	var overlay: Control = _standalone(Vector2(640, 300))
	overlay.call("open_lesson", LearningFixtures.lesson_with_examples(), _ctx(), "")
	for i: int in 5:
		await await_idle_frame()
	overlay.call("next_step")
	overlay.call("next_step")
	for i: int in 10:
		await await_idle_frame()
	var scroll: ScrollContainer = overlay.get_node("%Scroll") as ScrollContainer
	assert_int(scroll.scroll_vertical).is_greater(0)


func test_lesson_without_examples_shows_title_and_summary() -> void:
	var host: Control = await _host_after_wrong_answer()
	h.http.reply(LearningFixtures.ROUTE_LESSON, 200, LearningFixtures.lesson())
	var overlay: Control = await _press_and_wait(host)
	assert_bool(overlay.visible).is_true()
	assert_str(String(overlay.call("title_text"))).is_equal("Ví dụ: nhân 3 túi cam")
	assert_str(_texts(overlay)).contains("6 × 3 = 18")
	assert_int(int(overlay.call("shown_step_count"))).is_equal(0)
	assert_bool((overlay.get_node("%Next") as Control).visible).is_false()
	assert_bool((overlay.get_node("%Close") as Control).is_visible_in_tree()).is_true()
	overlay.call("close")
	host.call("close")


func test_refused_lesson_shows_not_available_without_retry() -> void:
	var host: Control = await _host_after_wrong_answer()
	h.http.reply(LearningFixtures.ROUTE_LESSON, 404, LearningFixtures.problem(404, "NOT_FOUND"))
	var overlay: Control = await _press_and_wait(host)
	assert_bool(overlay.visible).is_true()
	assert_bool(bool(overlay.call("is_unavailable"))).is_true()
	assert_str(_texts(overlay)).contains(tr("ui.worked_example.unavailable"))
	assert_bool((overlay.get_node("%Next") as Control).visible).is_false()
	for i: int in 30:
		await await_idle_frame()
	assert_int(h.http.count(LearningFixtures.ROUTE_LESSON)).is_equal(1)
	# The attempt is untouched: the question is still there behind the overlay.
	assert_object((host.get("service") as LearningService).attempt).is_not_null()
	(overlay.get_node("%Close") as Button).pressed.emit()
	assert_bool(overlay.visible).is_false()
	# The button works again after closing (one new request per press).
	h.http.reply(LearningFixtures.ROUTE_LESSON, 200, LearningFixtures.lesson_with_examples())
	overlay = await _press_and_wait(host)
	assert_bool(bool(overlay.call("is_unavailable"))).is_false()
	assert_int(h.http.count(LearningFixtures.ROUTE_LESSON)).is_equal(2)
	host.call("close")


func test_no_reference_hides_the_button() -> void:
	var strip: VBoxContainer = auto_free((load("res://scenes/learning/FeedbackStrip.tscn") as PackedScene).instantiate()) as VBoxContainer
	add_child(strip)
	var data: Dictionary = LearningFixtures.response_result()
	(data["feedback"] as Dictionary).erase("worked_example_ref")
	await strip.call("show_result", ResponseResultModel.from_dict(data), null)
	assert_bool((strip.get_node("%WorkedExample") as Button).visible).is_false()


func test_strip_sends_the_block_id_with_the_lesson() -> void:
	var strip: VBoxContainer = auto_free((load("res://scenes/learning/FeedbackStrip.tscn") as PackedScene).instantiate()) as VBoxContainer
	add_child(strip)
	await strip.call("show_result", ResponseResultModel.from_dict(LearningFixtures.response_result()), null)
	var got: Array[String] = []
	strip.connect("worked_example_requested", func(lesson_id: String, block_id: String) -> void:
		got.append(lesson_id)
		got.append(block_id))
	(strip.get_node("%WorkedExample") as Button).pressed.emit()
	assert_array(got).contains_exactly([LearningFixtures.LESSON_ID, "we_mul_bags"])
