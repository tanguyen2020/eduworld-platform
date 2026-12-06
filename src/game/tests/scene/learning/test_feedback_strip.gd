extends GdUnitTestSuite
## F063-AC-14 (TC-LRN-012; T022): after grading, the feedback strip shows ✓/✗ with text (never colour alone) in the
## Theme feedback panel, the feedback of the chosen option and the explanation; when FeedbackTiming hides the verdict
## (`is_correct`, `feedback`, `explanation` null) it says only that the answer is saved — no right/wrong.

const STRIP_SCENE: String = "res://scenes/learning/FeedbackStrip.tscn"

var strip: VBoxContainer = null


func before_test() -> void:
	strip = auto_free((load(STRIP_SCENE) as PackedScene).instantiate()) as VBoxContainer
	add_child(strip)


func _show(data: Dictionary) -> void:
	await strip.call("show_result", ResponseResultModel.from_dict(data), null)


func _node(name: String) -> Control:
	return strip.get_node("%" + name) as Control


func test_wrong_answer_shows_cross_text_option_feedback_and_explanation() -> void:
	await _show(LearningFixtures.response_result())
	assert_bool(strip.visible).is_true()
	var panel: PanelContainer = _node("VerdictPanel") as PanelContainer
	assert_bool(panel.visible).is_true()
	assert_str(String(panel.theme_type_variation)).is_equal("FeedbackIncorrectPanel")
	assert_object((_node("Icon") as TextureRect).texture).is_equal(preload("res://resources/ui/icons/verdict_try.svg"))
	assert_str(String(strip.call("verdict_text"))).is_equal(tr("ui.feedback.incorrect"))
	assert_str(String(strip.call("verdict_icon"))).is_equal("incorrect")
	var feedback: RichTextLabel = _node("FeedbackText") as RichTextLabel
	assert_bool(feedback.visible).is_true()
	assert_str(feedback.get_parsed_text()).contains("Em đã cộng 3 + 6")
	var explanation: RichTextLabel = _node("Explanation") as RichTextLabel
	assert_str(explanation.get_parsed_text()).contains("6 × 3 = 18")
	assert_bool(_node("Saved").visible).is_false()


func test_right_answer_shows_check_and_text() -> void:
	await _show(LearningFixtures.response_result_correct())
	assert_str(String((_node("VerdictPanel") as PanelContainer).theme_type_variation)).is_equal("FeedbackCorrectPanel")
	assert_str(String(strip.call("verdict_text"))).is_equal(tr("ui.feedback.correct"))
	assert_str(String(strip.call("verdict_icon"))).is_equal("correct")
	assert_bool(_node("FeedbackText").visible).is_false()


func test_hidden_grading_never_shows_right_or_wrong() -> void:
	await _show(LearningFixtures.response_result_hidden())
	assert_bool(strip.visible).is_true()
	assert_bool(_node("VerdictPanel").visible).is_false()
	assert_str(String(strip.call("verdict_text"))).is_empty()
	assert_bool(_node("FeedbackText").visible).is_false()
	assert_bool(_node("Explanation").visible).is_false()
	assert_bool(_node("Saved").visible).is_true()
	assert_bool(_node("WorkedExample").visible).is_false()


func test_feedback_panels_come_from_the_generated_theme() -> void:
	var theme: Theme = load(UiTokens.THEME_PATHS["g4_5"]) as Theme
	for variation: String in ["FeedbackCorrectPanel", "FeedbackIncorrectPanel", "FeedbackLabel"]:
		assert_bool(theme.get_type_variation_base(variation) != &"").override_failure_message(variation).is_true()
	# F097: soft panels with a border in the verdict colour; a wrong answer is warm orange, never a punishing red.
	var correct: StyleBoxFlat = theme.get_stylebox("panel", "FeedbackCorrectPanel") as StyleBoxFlat
	assert_object(correct).is_not_null()
	assert_bool(correct.bg_color.is_equal_approx(UiTokens.COMPONENT_FEEDBACK_CORRECT_BG)).is_true()
	assert_bool(correct.border_color.is_equal_approx(UiTokens.COMPONENT_FEEDBACK_CORRECT_BORDER)).is_true()
	var wrong: StyleBoxFlat = theme.get_stylebox("panel", "FeedbackIncorrectPanel") as StyleBoxFlat
	assert_bool(wrong.bg_color.is_equal_approx(UiTokens.COMPONENT_FEEDBACK_TRY_BG)).is_true()
	assert_bool(wrong.bg_color.is_equal_approx(UiTokens.COLOR_FEEDBACK_INCORRECT)).is_false()
	assert_bool(theme.get_color("font_color", "FeedbackLabel").is_equal_approx(UiTokens.COMPONENT_FEEDBACK_TEXT)).is_true()


func test_clear_hides_the_strip() -> void:
	await _show(LearningFixtures.response_result())
	strip.call("clear")
	assert_bool(strip.visible).is_false()


## F063-AC-18: the formulas of the explanation come as `explanation_math_assets` (svg_url + speech_text, no LaTeX).
func _formula() -> Dictionary:
	return {"math_id": LearningFixtures.MATH_SHA, "sha256": LearningFixtures.MATH_SHA, "speech_text": "sáu nhân ba bằng mười tám",
		"svg_url": "https://cdn.example.invalid/math/%s.svg" % LearningFixtures.MATH_SHA, "display": "block"}


func test_explanation_formula_is_drawn_from_the_cdn_svg() -> void:
	var http: FakeHttp = FakeHttp.new()
	http.reply_bytes(LearningFixtures.ROUTE_MATH, 200, LearningFixtures.math_svg())
	var cache: MathSvgCache = MathSvgCache.new(http, "https://cdn.example.invalid")
	cache.cache_dir = "user://test_feedback_strip_math"
	var failed: Array[bool] = []
	strip.connect("math_failed", func() -> void: failed.append(true))
	var data: Dictionary = LearningFixtures.response_result()
	data["explanation"] = "Có 3 túi, mỗi túi 6 quả nên lấy"
	data["explanation_math_assets"] = [_formula()]
	await strip.call("show_result", ResponseResultModel.from_dict(data), cache)
	var explanation: RichTextLabel = _node("Explanation") as RichTextLabel
	assert_bool(explanation.visible).is_true()
	assert_str(explanation.get_parsed_text()).contains("Có 3 túi, mỗi túi 6 quả nên lấy")
	# Drawn as an image: the speech text fallback is not printed.
	assert_str(explanation.get_parsed_text()).not_contains("sáu nhân ba")
	assert_int(http.count(LearningFixtures.ROUTE_MATH)).is_equal(1)
	assert_array(failed).is_empty()
	var dir: DirAccess = DirAccess.open(cache.cache_dir)
	if dir != null:
		for f: String in dir.get_files():
			DirAccess.remove_absolute(cache.cache_dir.path_join(f))
		DirAccess.remove_absolute(cache.cache_dir)


func test_explanation_that_is_only_a_formula_is_shown() -> void:
	var failed: Array[bool] = []
	strip.connect("math_failed", func() -> void: failed.append(true))
	var data: Dictionary = LearningFixtures.response_result_correct()
	data.erase("explanation")
	data["explanation_math_assets"] = [_formula()]
	await _show(data)
	var explanation: RichTextLabel = _node("Explanation") as RichTextLabel
	assert_bool(explanation.visible).is_true()
	# No cache here: the formula falls back to its speech text, never an empty strip.
	assert_str(explanation.get_parsed_text().strip_edges()).is_equal("sáu nhân ba bằng mười tám")
	assert_array(failed).has_size(1)
	assert_bool(_node("Saved").visible).is_false()


## F063-AC-18: the formulas of the chosen option's feedback come as `feedback.math_assets` (svg_url + speech_text, no
## LaTeX) and are drawn after its text.
func _inline_formula() -> Dictionary:
	var f: Dictionary = _formula()
	f["display"] = "inline"
	return f


func test_option_feedback_formula_is_drawn_from_the_cdn_svg() -> void:
	var http: FakeHttp = FakeHttp.new()
	http.reply_bytes(LearningFixtures.ROUTE_MATH, 200, LearningFixtures.math_svg())
	var cache: MathSvgCache = MathSvgCache.new(http, "https://cdn.example.invalid")
	cache.cache_dir = "user://test_feedback_strip_option_math"
	var failed: Array[bool] = []
	strip.connect("math_failed", func() -> void: failed.append(true))
	var data: Dictionary = LearningFixtures.response_result_correct()
	data["feedback"] = {"option_id": "o_b", "text": "Đúng rồi: là ba phần tư.", "math_assets": [_inline_formula()]}
	await strip.call("show_result", ResponseResultModel.from_dict(data), cache)
	var feedback: RichTextLabel = _node("FeedbackText") as RichTextLabel
	assert_bool(feedback.visible).is_true()
	assert_str(feedback.get_parsed_text()).contains("Đúng rồi: là ba phần tư.")
	# Drawn as an image: the speech text fallback is not printed.
	assert_str(feedback.get_parsed_text()).not_contains("sáu nhân ba")
	assert_int(http.count(LearningFixtures.ROUTE_MATH)).is_equal(1)
	assert_array(failed).is_empty()
	var dir: DirAccess = DirAccess.open(cache.cache_dir)
	if dir != null:
		for f: String in dir.get_files():
			DirAccess.remove_absolute(cache.cache_dir.path_join(f))
		DirAccess.remove_absolute(cache.cache_dir)


func test_option_feedback_that_is_only_a_formula_is_shown() -> void:
	var failed: Array[bool] = []
	strip.connect("math_failed", func() -> void: failed.append(true))
	var data: Dictionary = LearningFixtures.response_result_correct()
	data["feedback"] = {"option_id": "o_b", "text": "", "math_assets": [_inline_formula()]}
	await _show(data)
	var feedback: RichTextLabel = _node("FeedbackText") as RichTextLabel
	assert_bool(feedback.visible).is_true()
	# No cache here: the formula falls back to its speech text, never an empty feedback.
	assert_str(feedback.get_parsed_text().strip_edges()).is_equal("sáu nhân ba bằng mười tám")
	assert_array(failed).has_size(1)
	assert_bool(_node("Saved").visible).is_false()
