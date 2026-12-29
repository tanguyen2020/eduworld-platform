extends GdUnitTestSuite
## Live run 2026-12-08 (F063 T036, STUDENT_GAME_UX_LEARNING §3.3a, §4.7, §4.8): the seed's inline-formula single choice
## ("Mẹ có 12 quả cam. Mẹ biếu bà ¼ số cam đó." / "Hỏi mẹ đã biếu bà bao nhiêu quả cam?", tiles "3 quả, vì 12 : 4 = 3")
## on phones held sideways (844×390, 740×360, the smallest 640×360) and on 1280×720, every grade band:
## - the two-sentence stem and every one of the ≤ 4 tiles are whole on the visible board — no scrolling, no "Xem thêm",
##   no tile above two lines, no stem paragraph broken onto a line of its own last word;
## - a stem genuinely too long for a phone scrolls in its own card while the tiles stay whole (never the answers);
## - once graded, Mây's verdict and explanation never hide the tile the student chose nor the right one;
## - a revealed hint spans the row beside Mây, never narrower than `component.speech_bubble.min_width`.
## FakeHttp + the F063 contract fixtures + the seed's real MathJax SVGs (TEST-ONLY).

const HOST_SCENE: String = "res://scenes/learning/ActivityHost.tscn"
const HOST_STATE := preload("res://scenes/learning/activity_host.gd")
const WINDOWS: PackedStringArray = ["1280x720", "844x390", "740x360", "640x360"]
const PHONES: PackedStringArray = ["844x390", "740x360", "640x360"]
const SETTLE_FRAMES: int = 30

var h: AuthHarness = null
var services: ServiceLocator = null
var vp: SubViewport = null
var _band: String = ""


func before_test() -> void:
	_band = AppState.grade_band
	AppState.start_ui(get_tree().root)


## A fresh signed-in harness and services for each mounted view: a freed host never shares a transport or a service
## with the next one (its pending coroutines would wake on the next view's replies).
func _fresh_services() -> void:
	if h != null:
		h.dispose()
	h = AuthHarness.create()
	await h.sign_in()
	services = ServiceLocator.new(h.api, AppState, h.clock)
	LearningFixtures.serve_mathjax(h.http, services.math_svg.cdn_base_url)


func after_test() -> void:
	await _free_view()
	QualityManager.suspend_reasons.clear()
	AppState.set_compact(false)
	AppState.set_grade_band(_band)
	if h != null:
		h.dispose()
	h = null


func _free_view() -> void:
	if vp != null and is_instance_valid(vp):
		# Formula tiles may still be drawing (MathSvgCache coroutines): freed at the end of a frame.
		vp.queue_free()
		for i: int in 3:
			await await_idle_frame()
	vp = null


func _open(band: String, window: String, attempt: Dictionary) -> Control:
	await _free_view()
	await _fresh_services()
	AppState.set_grade_band(band)
	AppState.set_compact(BandLayoutProbe.compact_of(window))
	vp = SubViewport.new()
	vp.size = BandLayoutProbe.logical_size(window)
	vp.render_target_update_mode = SubViewport.UPDATE_DISABLED
	add_child(vp)
	var host: Control = (load(HOST_SCENE) as PackedScene).instantiate() as Control
	host.theme = AppState.theme_service.current_theme
	host.set("services", services)
	host.set("client_version", "1.2.3")
	host.set("grade_band", band)
	vp.add_child(host)
	h.http.clear(LearningFixtures.ROUTE_START)
	h.http.reply(LearningFixtures.ROUTE_START, 201, attempt)
	await host.call("open", {"activity_id": LearningFixtures.ACTIVITY_ID, "mode": "practice"})
	await _settle()
	return host


func _settle() -> void:
	for i: int in SETTLE_FRAMES:
		await await_idle_frame()


func _renderer(host: Control) -> QuizActivityRenderer:
	return host.get("renderer") as QuizActivityRenderer


func _state(host: Control) -> String:
	return String(HOST_STATE.State.keys()[int(host.get("state"))])


func _tiles(host: Control) -> Dictionary:
	return _renderer(host).question.get("buttons") as Dictionary


## Text lines of the stem paragraphs (labels and rich text labels of the question card), in reading order.
func _stem_lines(host: Control) -> Array[int]:
	var out: Array[int] = []
	var card: Control = _renderer(host).question.card
	for node: Node in card.find_children("*", "Control", true, false):
		if not (node as Control).is_visible_in_tree():
			continue
		if node is RichTextLabel:
			out.append((node as RichTextLabel).get_line_count())
		elif node is Label and not (node as Label).text.is_empty():
			out.append((node as Label).get_line_count())
	return out


## The player stays inside the window ("Thoát", the board, the main button): a part wider than the window would push
## it out (live run 2026-12-08). On a failure the deepest parts asking for more than the window are named.
func _window_problems(host: Control, where: String) -> PackedStringArray:
	var out: PackedStringArray = []
	var window_rect: Rect2 = Rect2(Vector2.ZERO, Vector2(vp.size)).grow(BandLayoutProbe.TOLERANCE_PX)
	var parts: Dictionary = {"frame": host.get_node("%Frame"), "exit": host.get_node("%Exit"),
		"main button": host.get_node("%Primary"), "board": _renderer(host).scroll}
	for key: String in parts:
		var c: Control = parts[key] as Control
		if c.is_visible_in_tree() and not window_rect.encloses(c.get_global_rect()):
			out.append("%s: %s %s outside the window %s" % [where, key, c.get_global_rect(), Vector2(vp.size)])
	if not out.is_empty():
		var frame: Control = host.get_node("%Frame") as Control
		for node: Node in frame.find_children("*", "Control", true, false):
			var c: Control = node as Control
			if not c.is_visible_in_tree() or c.get_combined_minimum_size().x <= float(vp.size.x) * 0.8:
				continue
			var wider_child: bool = false
			for child: Node in c.get_children():
				if child is Control and (child as Control).visible \
						and (child as Control).get_combined_minimum_size().x > float(vp.size.x) * 0.8:
					wider_child = true
			if not wider_child:
				out.append("%s: %s asks %.0f px wide" % [where, frame.get_path_to(c), c.get_combined_minimum_size().x])
	return out


## Problems with the answer tiles: off the visible board, scrolling or "Xem thêm" needed, words of a tile clipped or
## on more than two lines.
func _tile_problems(host: Control, where: String, count: int) -> PackedStringArray:
	var out: PackedStringArray = []
	var r: QuizActivityRenderer = _renderer(host)
	var box: Rect2 = r.scroll.get_global_rect().grow(BandLayoutProbe.TOLERANCE_PX)
	out.append_array(_window_problems(host, where))
	var tiles: Dictionary = _tiles(host)
	if tiles.size() != count:
		out.append("%s: %d tiles" % [where, tiles.size()])
	if r.hidden_below() > 1.0:
		out.append("%s: %.0f px below the board" % [where, r.hidden_below()])
	if r.more_below != null and r.more_below.is_visible_in_tree():
		out.append("%s: \"Xem thêm\" shown" % where)
	for id: Variant in tiles:
		var b: Button = tiles[id] as Button
		if not box.encloses(b.get_global_rect()):
			out.append("%s tile %s %s outside the visible board %s" % [where, id, b.get_global_rect(), box])
		var label: MathTileLabel = b.get_node_or_null("MathText") as MathTileLabel
		if label == null:
			continue
		if label.get_line_count() > MathTileLabel.MAX_LINES:
			out.append("%s tile %s: words on %d lines" % [where, id, label.get_line_count()])
		if label.get_content_height() > label.size.y + BandLayoutProbe.TOLERANCE_PX:
			out.append("%s tile %s: words clipped" % [where, id])
	return out


## The real two-sentence stem with ≤ 4 tiles: on a phone the stem reads whole (except four tiles at 640×360, where it
## scrolls in its own card) (each sentence at most two lines, the
## first never leaves its last word alone on a line) and every tile is whole on the board — no scrolling, no "Xem thêm".
func test_inline_fraction_stem_and_tiles_fit_the_phone() -> void:
	var failures: PackedStringArray = []
	for count: int in [3, 4]:
		for band: String in UiTokens.DENSITY_BANDS:
			for window: String in WINDOWS:
				var host: Control = await _open(band, window, LearningFixtures.inline_fraction_attempt(count))
				var where: String = "%s %s %d tiles" % [band, window, count]
				var q: QuestionRendererBase = _renderer(host).question
				failures.append_array(_tile_problems(host, where, count))
				var lines: Array[int] = _stem_lines(host)
				var phone: bool = BandLayoutProbe.compact_of(window)
				if phone:
					# The smallest phone with four kid-size tiles has no room for the whole stem: the brief fallback is the stem
					# scrolling in its own card (never the answers), at least one touch target tall.
					var may_scroll: bool = window == "640x360" and count == 4
					if _capped(q) and not may_scroll:
						failures.append("%s: the two-sentence stem scrolls" % where)
					elif _capped(q) and _stem_scroll(q) != null and _stem_scroll(q).size.y + 0.5 < UiBuild.target():
						failures.append("%s: stem box %.0f px < touch target" % [where, _stem_scroll(q).size.y])
					if not lines.is_empty() and lines[0] > 1:
						failures.append("%s: first sentence on %d lines (stem %s)" % [where, lines[0], str(lines)])
					for n: int in lines:
						if n > 2:
							failures.append("%s: a stem paragraph on %d lines" % [where, n])
					var board: Rect2 = _renderer(host).scroll.get_global_rect().grow(BandLayoutProbe.TOLERANCE_PX)
					if not board.encloses(q.card.get_global_rect()):
						failures.append("%s: stem card %s outside the board %s" % [where, q.card.get_global_rect(), board])
					failures.append_array(BandLayoutProbe.check(host, vp, band, where, true,
							BandLayoutProbe.css_scale_of(window)))
				print("inline-fit %s: stem lines %s, capped %s, columns %d, below %.0f" % [where, str(lines),
						_capped(q), (q.get_node("%Answers") as GridContainer).columns, _renderer(host).hidden_below()])
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


## A stem genuinely too long for a phone: its card scrolls on its own while every tile stays whole on the board (the
## board itself does not scroll, no "Xem thêm").
func test_long_stem_scrolls_in_its_card_not_the_answers() -> void:
	var failures: PackedStringArray = []
	for band: String in UiTokens.DENSITY_BANDS:
		for window: String in PHONES:
			var host: Control = await _open(band, window, LearningFixtures.inline_fraction_attempt(4, 6))
			var where: String = "%s %s long stem" % [band, window]
			var q: QuestionRendererBase = _renderer(host).question
			failures.append_array(_tile_problems(host, where, 4))
			if not _capped(q) or _stem_scroll(q) == null:
				failures.append("%s: the stem does not scroll in its card" % where)
			else:
				var bar: VScrollBar = _stem_scroll(q).get_v_scroll_bar()
				if bar.max_value <= bar.page + 1.0:
					failures.append("%s: stem scroll has nothing to scroll (%.0f / %.0f)" % [where, bar.max_value, bar.page])
				var board: Rect2 = _renderer(host).scroll.get_global_rect().grow(BandLayoutProbe.TOLERANCE_PX)
				if not board.encloses(_stem_scroll(q).get_global_rect()):
					failures.append("%s: stem box %s outside the board %s" % [where, _stem_scroll(q).get_global_rect(), board])
				if _stem_scroll(q).size.y + 0.5 < UiBuild.target():
					failures.append("%s: stem box %.0f px < touch target" % [where, _stem_scroll(q).size.y])
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


## Taps tile `index` and waits for the server's verdict (tap-to-answer, a second tap where the band confirms).
func _answer(host: Control, index: int) -> void:
	_renderer(host).select_index(index)
	for i: int in 10:
		await await_idle_frame()
	if _state(host) == "PRESENTING":
		await host.call("press_primary")
	for i: int in 120:
		if _state(host) == "FEEDBACK":
			break
		await await_idle_frame()
	await _settle()


## Graded: Mây's verdict and explanation (a fraction in the line, a block formula) never cover the tile the student
## chose nor the right one — both whole on the visible board above the bubble; the bubble stays whole in the window.
## On a phone the explanation scrolls in its place when the bubble would leave the tiles too little room (never on 1280×720).
func test_feedback_keeps_the_chosen_and_right_tiles_in_view() -> void:
	var failures: PackedStringArray = []
	for band: String in UiTokens.DENSITY_BANDS:
		for window: String in WINDOWS:
			var host: Control = await _open(band, window, LearningFixtures.inline_fraction_attempt(3))
			h.http.clear(LearningFixtures.ROUTE_RESPOND)
			h.http.reply(LearningFixtures.ROUTE_RESPOND, 200, LearningFixtures.inline_fraction_result())
			var where: String = "%s %s graded" % [band, window]
			await _answer(host, 1)
			if _state(host) != "FEEDBACK":
				failures.append("%s: state %s" % [where, _state(host)])
				continue
			failures.append_array(_window_problems(host, where))
			var r: QuizActivityRenderer = _renderer(host)
			var box: Rect2 = r.scroll.get_global_rect().grow(BandLayoutProbe.TOLERANCE_PX)
			var tiles: Dictionary = _tiles(host)
			for id: String in ["o_b", "o_a"]:
				var b: Button = tiles[id] as Button
				var seen: Rect2 = QuestionRendererBase.verdict_rect(b)
				if not box.encloses(seen):
					failures.append("%s: tile %s with its verdict tag %s not in view %s" % [where, id, seen, box])
			failures.append_array(_graded_board_problems(host, where))
			if QuestionRendererBase.tile_verdict(tiles["o_b"] as Button) != AnswerBadge.Verdict.TRY:
				failures.append("%s: chosen tile not marked" % where)
			if QuestionRendererBase.tile_verdict(tiles["o_a"] as Button) != AnswerBadge.Verdict.ANSWER:
				failures.append("%s: right tile not marked" % where)
			var bubble: Control = (host.get_node("%FeedbackStrip") as Control).get_parent().get_parent() as Control
			var window_rect: Rect2 = Rect2(Vector2.ZERO, Vector2(vp.size)).grow(BandLayoutProbe.TOLERANCE_PX)
			if not window_rect.encloses(bubble.get_global_rect()):
				failures.append("%s: bubble %s outside the window" % [where, bubble.get_global_rect()])
			if bubble.get_global_rect().intersects(box.grow(-2.0 * BandLayoutProbe.TOLERANCE_PX)):
				failures.append("%s: bubble %s over the board %s" % [where, bubble.get_global_rect(), box])
			var strip: Node = host.get_node("%FeedbackStrip")
			var limited: bool = strip.has_method("explanation_capped") and bool(strip.call("explanation_capped"))
			if window == "1280x720" and limited:
				failures.append("%s: explanation limited on a large window" % where)
			print("inline-feedback %s: explanation limited %s, board %s, bubble %s" % [where, limited, box,
					bubble.get_global_rect()])
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


## Once graded (review 2026-12-08, v4): no text line of the question half shown at the board edge (the stem shows
## whole or not at all); the verdict tags ("Đáp án đúng", "Chưa đúng, không sao!") cover no other text; every tile clear of
## the board's scroll bar (never cut at the right). Review v4 (2026-12-10): on every window every answer tile stands
## whole in the visible board — none cut at the board's bottom edge behind "Xem thêm".
func _graded_board_problems(host: Control, where: String) -> PackedStringArray:
	var r: QuizActivityRenderer = _renderer(host)
	var q: QuestionRendererBase = r.question
	var out: PackedStringArray = BandLayoutProbe.partial_text_problems(q, r.scroll, where)
	var texts: Array[Control] = []
	for node: Node in q.find_children("*", "Control", true, false):
		var c: Control = node as Control
		if (c is Label or c is RichTextLabel) and c.is_visible_in_tree() and c.name != QuestionRendererBase.TAG_NAME:
			texts.append(c)
	var bar: VScrollBar = r.scroll.get_v_scroll_bar()
	var clear_x: float = r.scroll.get_global_rect().end.x - (bar.size.x if bar.visible else 0.0)
	var view: Rect2 = r.scroll.get_global_rect().grow(BandLayoutProbe.TOLERANCE_PX)
	var tiles: Dictionary = _tiles(host)
	for id: Variant in tiles:
		var b: Button = tiles[id] as Button
		if not view.encloses(b.get_global_rect()):
			out.append("%s: tile %s %s cut by the visible board %s" % [where, id, b.get_global_rect(), view])
		if b.get_global_rect().end.x > clear_x + BandLayoutProbe.TOLERANCE_PX:
			out.append("%s: tile %s %s cut at the right (board clear to x %.0f)" % [where, id, b.get_global_rect(), clear_x])
		var tag: Control = b.get_node_or_null(QuestionRendererBase.TAG_NAME) as Control
		if tag == null or not tag.is_visible_in_tree():
			continue
		for t: Control in texts:
			if b.is_ancestor_of(t):
				continue
			if tag.get_global_rect().grow(-BandLayoutProbe.TOLERANCE_PX).intersects(t.get_global_rect()):
				out.append("%s: tag of %s %s over the text %s %s" % [where, id, tag.get_global_rect(), t.name,
						t.get_global_rect()])
	return out


## A revealed hint on a phone: Mây's bubble spans the row beside him (up to the main button) and is never narrower than
## `component.speech_bubble.min_width` — it no longer hugs the "Gợi ý" button and wraps the hint into a tall column.
func test_hint_bubble_spans_the_row_on_a_phone() -> void:
	var failures: PackedStringArray = []
	var hint: Dictionary = LearningFixtures.hint(1, 2)
	hint["text"] = "Muốn tìm [[math:%s]] của một số, em chia số đó thành 4 phần bằng nhau." % LearningFixtures.FRAC_1_4_SHA
	hint["math_assets"] = [LearningFixtures.mathjax_ref(LearningFixtures.FRAC_1_4_SHA)]
	for band: String in UiTokens.DENSITY_BANDS:
		for window: String in PHONES:
			var host: Control = await _open(band, window, LearningFixtures.inline_fraction_attempt(3))
			h.http.clear(LearningFixtures.ROUTE_HINT)
			h.http.reply(LearningFixtures.ROUTE_HINT, 200, hint)
			var where: String = "%s %s hint" % [band, window]
			await host.call("_on_hint_requested")
			await _settle()
			var panel: Control = host.get_node("%HintPanel") as Control
			if not bool(panel.call("is_showing_hint")):
				failures.append("%s: hint not shown" % where)
				continue
			failures.append_array(_window_problems(host, where))
			var bubble: Control = panel.get_parent().get_parent() as Control
			var row: BoxContainer = bubble.get_parent() as BoxContainer
			var free: float = row.size.x
			var shown: int = 0
			for child: Node in row.get_children():
				var c: Control = child as Control
				if c == null or not c.visible:
					continue
				shown += 1
				if c != bubble:
					free -= c.size.x
			free -= float(row.get_theme_constant(&"separation")) * float(maxi(shown - 1, 0))
			if bubble.size.x + 0.5 < float(UiTokens.COMPONENT_SPEECH_BUBBLE_MIN_WIDTH):
				failures.append("%s: bubble %.0f px < %d" % [where, bubble.size.x, UiTokens.COMPONENT_SPEECH_BUBBLE_MIN_WIDTH])
			if bubble.size.x + BandLayoutProbe.TOLERANCE_PX < free:
				failures.append("%s: bubble %.0f px does not span the free row %.0f px" % [where, bubble.size.x, free])
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


## The stem of `q` scrolls in its own card (QuestionRendererBase.cap_stem).
static func _capped(q: QuestionRendererBase) -> bool:
	return q.has_method("stem_capped") and bool(q.call("stem_capped"))


static func _stem_scroll(q: QuestionRendererBase) -> ScrollContainer:
	return q.get("stem_scroll") as ScrollContainer
