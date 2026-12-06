extends GdUnitTestSuite
## ADR-0111: a formula written in the middle of a sentence is drawn at its place — in the stem (RichContentView), in
## an answer tile (MathTileLabel over the tile, tile text = the words with the formula's speech text), in the option
## feedback and explanation (FeedbackStrip) and in a hint (HintPanel). No placeholder or LaTeX is ever shown.

const CACHE_DIR: String = "user://test_inline_math"
const SHA: String = LearningFixtures.MATH_SHA

var http: FakeHttp = null
var cache: MathSvgCache = null


func before_test() -> void:
	http = FakeHttp.new()
	http.reply_bytes(LearningFixtures.ROUTE_MATH, 200, LearningFixtures.math_svg())
	cache = MathSvgCache.new(http, "https://cdn.example.invalid")
	cache.cache_dir = CACHE_DIR


func after_test() -> void:
	DirAccess.remove_absolute(CACHE_DIR.path_join("%s.svg" % SHA))
	DirAccess.remove_absolute(CACHE_DIR)


func _ctx() -> RendererContext:
	var ctx: RendererContext = RendererContext.new()
	ctx.content_language = "vi"
	ctx.grade_band = "g4_5"
	ctx.math = cache
	return ctx


func _settle() -> void:
	for i: int in 12:
		await await_idle_frame()


func _table() -> Array:
	return [{"math_id": SHA, "sha256": SHA, "speech_text": "ba phần tư",
		"svg_url": "https://cdn.example.invalid/math/%s.svg" % SHA}]


## single_choice with "Tính [[math]] của 8 quả cam." in the stem, a tile "Lấy [[math]] của 8" and a tile that is the
## formula alone.
func _question() -> QuestionRenderModel:
	var item: Dictionary = LearningFixtures.item_of("single_choice").duplicate(true)
	var payload: Dictionary = item["render_payload"] as Dictionary
	payload["stem"] = {"blocks": [{"type": "paragraph", "text": "Tính [[math:%s]] của 8 quả cam." % SHA}],
		"math_assets": _table()}
	var options: Array = payload["options"] as Array
	(options[0] as Dictionary)["content"] = {"blocks": [{"type": "paragraph", "text": "Lấy [[math:%s]] của 8" % SHA}],
		"math_assets": _table()}
	(options[1] as Dictionary)["content"] = {"blocks": [{"type": "paragraph", "text": "[[math:%s]]" % SHA}],
		"math_assets": _table()}
	payload["shuffle_options"] = false
	return QuestionRenderModel.from_dict(item)


func test_stem_formula_is_drawn_inside_the_sentence() -> void:
	var view: RichContentView = auto_free((load("res://scenes/learning/RichContentView.tscn") as PackedScene).instantiate()) as RichContentView
	add_child(view)
	var q: QuestionRenderModel = _question()
	view.show_content(q.stem(), _ctx(), q)
	await _settle()
	assert_int(view.inline_labels.size()).is_equal(1)
	var shown: String = view.inline_labels[0].get_parsed_text()
	assert_str(shown).starts_with("Tính ")
	assert_str(shown).ends_with(" của 8 quả cam.")
	assert_str(shown).not_contains("[[math")
	assert_str(shown).not_contains("ba phần tư")
	assert_str(view.inline_labels[0].tooltip_text).is_equal("Tính ba phần tư của 8 quả cam.")


func test_answer_tiles_keep_the_formula_at_its_place() -> void:
	var q: QuestionRendererBase = auto_free(QuestionRendererRegistry.instantiate("single_choice")) as QuestionRendererBase
	add_child(q)
	q.setup(_question(), _ctx())
	await _settle()
	var mixed: Button = null
	var alone: Button = null
	for b: Button in q.find_children("*", "Button", true, false):
		if MathTileLabel.plain_text(b) == "Lấy ba phần tư của 8":
			mixed = b
		elif b.text == "ba phần tư":
			alone = b
	assert_object(mixed).is_not_null()
	assert_object(alone).is_not_null()
	var over: MathTileLabel = mixed.get_node_or_null("MathText") as MathTileLabel
	assert_object(over).is_not_null()
	assert_str(over.get_parsed_text()).starts_with("Lấy ")
	assert_str(over.get_parsed_text()).ends_with(" của 8")
	assert_str(over.get_parsed_text()).not_contains("[[math")
	# The tile has no words of its own (no theme override hides them, R32); its accessible name reads the formula.
	assert_str(mixed.text).is_empty()
	assert_str(mixed.accessibility_name).is_equal("Lấy ba phần tư của 8")
	assert_float(over.drawn_color.a).is_greater(0.5)
	assert_float(mixed.custom_minimum_size.y).is_greater_equal(over.get_content_height())
	# A graded look (F098) brings its own word colour, read from the Theme type of the tile.
	var probe: Button = auto_free(Button.new()) as Button
	probe.theme_type_variation = &"AnswerTileCorrect"
	q.add_child(probe)
	mixed.theme_type_variation = &"AnswerTileCorrect"
	mixed.queue_redraw()
	await _settle()
	assert_bool(over.drawn_color.is_equal_approx(probe.get_theme_color("font_color"))).override_failure_message(
			"%s vs %s" % [over.drawn_color, probe.get_theme_color("font_color")]).is_true()
	assert_object(alone.get_node_or_null("MathText")).is_null()
	assert_object(alone.icon).is_not_null()


func test_feedback_and_explanation_draw_formulas_in_place() -> void:
	var strip: VBoxContainer = auto_free((load("res://scenes/learning/FeedbackStrip.tscn") as PackedScene).instantiate()) as VBoxContainer
	add_child(strip)
	var data: Dictionary = LearningFixtures.response_result()
	(data["feedback"] as Dictionary)["text"] = "Đúng: [[math:%s]] là ba phần tư." % SHA
	(data["feedback"] as Dictionary)["math_assets"] = _table()
	data["explanation"] = "Vì [[math:%s]] của 8 bằng 6.[[math-block:%s]]" % [SHA, SHA]
	data["explanation_math_assets"] = _table()
	await strip.call("show_result", ResponseResultModel.from_dict(data), cache)
	var feedback: String = (strip.get_node("%FeedbackText") as RichTextLabel).get_parsed_text()
	assert_str(feedback).starts_with("Đúng: ")
	assert_str(feedback).ends_with(" là ba phần tư.")
	var explanation: String = (strip.get_node("%Explanation") as RichTextLabel).get_parsed_text()
	assert_str(explanation).starts_with("Vì ")
	assert_str(explanation).contains(" của 8 bằng 6.")
	assert_str(explanation).not_contains("[[math")


func test_hint_draws_its_formula_in_place() -> void:
	var panel: VBoxContainer = auto_free((load("res://scenes/learning/HintPanel.tscn") as PackedScene).instantiate()) as VBoxContainer
	add_child(panel)
	panel.call("configure", true, 2, 0)
	await panel.call("show_hint", HintResultModel.from_dict(LearningFixtures.hint(1, 2)), cache)
	var shown: String = (panel.get_node("%HintText") as RichTextLabel).get_parsed_text()
	assert_str(shown).starts_with("Mỗi túi có 6 quả. Lấy ")
	assert_str(shown).ends_with(" số túi rồi nhân xem.")
	assert_str(shown).not_contains("[[math")
	assert_str(shown).not_contains("ba phần tư")
