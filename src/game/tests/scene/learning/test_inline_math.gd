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
	for file: String in DirAccess.get_files_at(CACHE_DIR):
		DirAccess.remove_absolute(CACHE_DIR.path_join(file))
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
		elif MathTileLabel.plain_text(b) == "ba phần tư":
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
	# A tile whose answer is the formula alone shows the formula only: no speech text next to it, no tiny icon.
	var only: MathTileLabel = alone.get_node_or_null("MathText") as MathTileLabel
	assert_object(only).is_not_null()
	assert_bool(only.is_formula_only()).is_true()
	assert_object(alone.icon).is_null()
	assert_str(alone.text).is_empty()
	assert_str(only.get_parsed_text()).not_contains("ba phần tư")
	assert_str(alone.accessibility_name).is_equal("ba phần tư")


## Live run 2026-12-06 (F063 #3): "Phép nhân nào có kết quả bằng 24?" with real MathJax SVGs — an answer sent as a
## formula block (4 × 6, as the seed does) or written alone (5 × 5) is drawn at least as tall as the band's answer
## words, without its speech text ("4 nhân 6") beside it; that text stays the tile's accessible name and read-aloud
## text. A formula among words keeps the word size. Every grade band, tiles built inside and outside the tree.
func test_formula_only_tiles_draw_the_formula_big_without_speech_text() -> void:
	for built_first: bool in [false, true]:
		for band: String in UiTokens.DENSITY_BANDS:
			await _check_formula_tiles(band, built_first)


func _check_formula_tiles(band: String, built_first: bool) -> void:
	var tiles: Dictionary = await _formula_tiles(band, built_first)
	var q: QuestionRendererBase = tiles["question"] as QuestionRendererBase
	var where: String = "%s %s" % [band, "built outside the tree" if built_first else "built in the tree"]
	# Built outside the tree, a formula tile already has no words and no icon of its own.
	assert_array(tiles["untouched"] as Array).override_failure_message("%s: tile text/icon kept on %s" % [
			where, tiles["untouched"]]).is_empty()
	for speech: String in ["4 nhân 6", "5 nhân 5"]:
		var tile: Button = tiles.get(speech) as Button
		assert_object(tile).override_failure_message("%s: no tile %s" % [where, speech]).is_not_null()
		var over: MathTileLabel = tile.get_node_or_null("MathText") as MathTileLabel
		assert_object(over).override_failure_message("%s: %s has no formula label" % [where, speech]).is_not_null()
		assert_str(tile.text).is_empty()
		assert_object(tile.icon).is_null()
		assert_str(tile.accessibility_name).is_equal(speech)
		assert_str(MathTileLabel.plain_text(tile)).is_equal(speech)
		assert_str(over.get_parsed_text()).not_contains("nhân")
		# The formula is sized from the tile's own Theme font (read in the tree), never the 16 px default.
		var words_px: int = tile.get_theme_font_size("font_size")
		assert_int(over.formula_px).override_failure_message("%s %s: formula drawn for %d px, tile font %d px" % [
				where, speech, over.formula_px, words_px]).is_greater_equal(words_px)
		var drawn: Vector2 = await _drawn(over, speech)
		assert_float(drawn.y).override_failure_message("%s %s: formula %.1f px tall < answer font %d px" % [
				where, speech, drawn.y, words_px]).is_greater_equal(float(words_px))
		# The tile is tall enough for the bigger formula (the band height itself comes from the board, F099 — see
		# test_balanced_layout.gd).
		assert_float(tile.custom_minimum_size.y + 0.5).override_failure_message("%s %s: tile %.1f < formula line %.1f" % [
				where, speech, tile.custom_minimum_size.y, over.get_content_height()]).is_greater_equal(
				over.get_content_height())
	var mixed: Button = tiles.get("Lấy 6 bốn lần: 6 nhân 4") as Button
	assert_object(mixed).override_failure_message("%s: no mixed tile" % where).is_not_null()
	var words: MathTileLabel = mixed.get_node("MathText") as MathTileLabel
	assert_bool(words.is_formula_only()).is_false()
	assert_int(words.formula_px).is_equal(mixed.get_theme_font_size("font_size"))
	assert_str(words.get_parsed_text()).starts_with("Lấy 6 bốn lần:")
	assert_str(words.get_parsed_text()).not_contains("nhân")
	q.free()


## Tiles of the "= 24" question in `band`, keyed by their read-aloud text (and "question" → the renderer).
## `built_first`: the tiles are built (`setup`) before the renderer enters the tree, as the activity player does.
func _formula_tiles(band: String, built_first: bool) -> Dictionary:
	var mj: FakeHttp = FakeHttp.new()
	LearningFixtures.serve_mathjax(mj)
	var ctx: RendererContext = _ctx()
	ctx.grade_band = band
	ctx.math = MathSvgCache.new(mj, "https://cdn.example.invalid")
	ctx.math.cache_dir = CACHE_DIR
	var item: Dictionary = LearningFixtures.item_of("single_choice").duplicate(true)
	var payload: Dictionary = item["render_payload"] as Dictionary
	payload["stem"] = {"blocks": [{"type": "paragraph", "text": "Phép nhân nào có kết quả bằng 24?"}]}
	payload["shuffle_options"] = false
	var block: Dictionary = LearningFixtures.mathjax_ref(LearningFixtures.MUL_4X6_SHA)
	block["type"] = "math"
	var contents: Array = [{"blocks": [block]},
		{"blocks": [{"type": "paragraph", "text": "[[math:%s]]" % LearningFixtures.MUL_5X5_SHA}],
			"math_assets": [LearningFixtures.mathjax_ref(LearningFixtures.MUL_5X5_SHA)]},
		{"blocks": [{"type": "paragraph", "text": "Lấy 6 bốn lần: [[math:%s]]" % LearningFixtures.MUL_6X4_SHA}],
			"math_assets": [LearningFixtures.mathjax_ref(LearningFixtures.MUL_6X4_SHA)]}]
	var options: Array = payload["options"] as Array
	for i: int in mini(options.size(), contents.size()):
		(options[i] as Dictionary)["content"] = contents[i]
	var q: QuestionRendererBase = QuestionRendererRegistry.instantiate("single_choice") as QuestionRendererBase
	q.theme = load("res://resources/ui/theme/eduworld_theme_%s.tres" % band) as Theme
	q.size = Vector2(1000, 600)
	var out: Dictionary = {"question": q, "untouched": []}
	if built_first:
		# The renderer builds its tiles before it enters the tree (Button outside the tree: no Theme yet — the live
		# run read a 16 px RichTextLabel default there and left the speech text on the tile).
		q.setup(QuestionRenderModel.from_dict(item), ctx)
		for b: Button in q.find_children("*", "Button", true, false):
			if b.get_node_or_null("MathText") != null and (not b.text.is_empty() or b.icon != null):
				(out["untouched"] as Array).append(MathTileLabel.plain_text(b))
		add_child(q)
	else:
		add_child(q)
		q.setup(QuestionRenderModel.from_dict(item), ctx)
	await _settle()
	for b: Button in q.find_children("*", "Button", true, false):
		out[MathTileLabel.plain_text(b)] = b
	return out


## Canvas size the formula of `over` (read aloud as `speech`) is drawn at.
func _drawn(over: MathTileLabel, speech: String) -> Vector2:
	var formula: MathAssetRefModel = null
	for m: Variant in over.lookup.values():
		if (m as MathAssetRefModel).speech_text == speech:
			formula = m as MathAssetRefModel
	var tex: Texture2D = await over.cache.texture(formula,
			MathSvgCache.scale_for(over.formula_px, MathInline.screen_scale()), over.drawn_color)
	return MathInline.drawn_size(tex)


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
