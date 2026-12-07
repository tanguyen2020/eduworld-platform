extends GdUnitTestSuite
## Phone row of long choices (STUDENT_GAME_UX_LEARNING §3.3a, live run 2026-12-06): "Phép nhân nào có kết quả bằng
## 24?" with answers that are one formula and tiles of words around a formula ("Lấy 6 bốn lần: 6 × 4"). On a phone
## held sideways (844×390, 740×360 and the smallest, 640×360) the four choices stay in one row so all show without
## scrolling: one long tile takes the width its words need (one line on 844×390 / 740×360) and is the widest; four long
## tiles share the row with levelled widths and wrap their words. Every tile is fully on the visible board, no tile
## clips its words or formula, no word or formula is cut across lines (the tile is at least as wide as its widest word
## or formula). 1280×720 keeps its 2×2 grid. Every grade band. FakeHttp + the F063 contract fixtures + the real
## MathJax fixture SVGs (TEST-ONLY).

const HOST_SCENE: String = "res://scenes/learning/ActivityHost.tscn"
const WINDOWS: PackedStringArray = ["1280x720", "844x390", "740x360", "640x360"]
const SETTLE_FRAMES: int = 30

var h: AuthHarness = null
var services: ServiceLocator = null
var vp: SubViewport = null
var _band: String = ""


func before_test() -> void:
	_band = AppState.grade_band
	AppState.start_ui(get_tree().root)
	h = AuthHarness.create()
	await h.sign_in()
	services = ServiceLocator.new(h.api, AppState, h.clock)
	LearningFixtures.serve_mathjax(h.http, services.math_svg.cdn_base_url)


func after_test() -> void:
	await _free_view()
	QualityManager.suspend_reasons.clear()
	AppState.set_compact(false)
	AppState.set_grade_band(_band)
	h.dispose()


func _free_view() -> void:
	if vp != null and is_instance_valid(vp):
		# Formula tiles may still be drawing (MathSvgCache coroutines): freed at the end of a frame.
		vp.queue_free()
		for i: int in 3:
			await await_idle_frame()
	vp = null


func _open(band: String, window: String, long_count: int) -> Control:
	await _free_view()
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
	h.http.reply(LearningFixtures.ROUTE_START, 201, LearningFixtures.formula_options_attempt(long_count))
	await host.call("open", {"activity_id": LearningFixtures.ACTIVITY_ID, "mode": "practice"})
	for i: int in SETTLE_FRAMES:
		await await_idle_frame()
	return host


func _renderer(host: Control) -> QuizActivityRenderer:
	return host.get("renderer") as QuizActivityRenderer


## Problems with the choice tiles: off the visible board, words or formula of a tile outside its box (clipped), a
## tile of words around a formula wrapped although `one_line` is asked, a word or formula wider than its tile. A
## question taller than the board (long answers wrapped with the largest fonts on a small phone) has given up its
## instruction line, shows "Xem thêm", and every tile of the first row starts on the visible board (its first
## band-height strip); a second row (two columns on the smallest phone) may wait under "Xem thêm".
func _tile_problems(host: Control, where: String, band: String, one_line: bool) -> PackedStringArray:
	var out: PackedStringArray = []
	var r: QuizActivityRenderer = _renderer(host)
	var q: QuestionRendererBase = r.question
	var box: Rect2 = r.scroll.get_global_rect().grow(BandLayoutProbe.TOLERANCE_PX)
	var tiles: Dictionary = q.get("buttons") as Dictionary
	if tiles.size() != 4:
		out.append("%s: %d tiles" % [where, tiles.size()])
	var taller: bool = r.hidden_below() > 1.0
	if taller and (q.get_node("%Prompt") as Control).visible:
		out.append("%s: taller than the board (%.0f px below) with the instruction line kept" % [where,
				r.hidden_below()])
	if taller and not (r.more_below != null and r.more_below.is_visible_in_tree()):
		out.append("%s: %.0f px below the board without \"Xem thêm\"" % [where, r.hidden_below()])
	var strip: float = float(UiTokens.DENSITY_ANSWER_MIN_HEIGHT[band])
	var first_row: float = INF
	for id: Variant in tiles:
		first_row = minf(first_row, (tiles[id] as Button).global_position.y)
	for id: Variant in tiles:
		var b: Button = tiles[id] as Button
		var name: String = "%s tile %s" % [where, id]
		var seen: Rect2 = b.get_global_rect()
		var first: bool = absf(seen.position.y - first_row) <= BandLayoutProbe.TOLERANCE_PX
		if taller:
			seen.size.y = minf(seen.size.y, strip)
		# Taller than the board: the first row starts on it, the next row may wait under "Xem thêm".
		if (first or not taller) and not box.encloses(seen):
			out.append("%s %s outside the visible board %s" % [name, seen, box])
		var label: MathTileLabel = b.get_node_or_null("MathText") as MathTileLabel
		if label == null:
			out.append("%s: no formula label" % name)
			continue
		if label.get_total_character_count() == 0 and label.get_content_height() <= 0:
			out.append("%s: formula label empty" % name)
		if not b.get_global_rect().grow(BandLayoutProbe.TOLERANCE_PX).encloses(label.get_global_rect()):
			out.append("%s: words %s outside the tile %s" % [name, label.get_global_rect(), b.get_global_rect()])
		if label.get_content_height() > label.size.y + BandLayoutProbe.TOLERANCE_PX:
			out.append("%s: words %.0f px tall in a %.0f px box (clipped)" % [name, label.get_content_height(),
					label.size.y])
		if label.get_content_width() > label.size.x + BandLayoutProbe.TOLERANCE_PX:
			out.append("%s: words %.0f px wide in a %.0f px box (clipped)" % [name, label.get_content_width(),
					label.size.x])
		if one_line and not label.is_formula_only() and label.get_line_count() > 1:
			out.append("%s: words on %d lines" % [name, label.get_line_count()])
		if not label.is_formula_only() and label.widest_width > label.size.x + BandLayoutProbe.TOLERANCE_PX:
			out.append("%s: widest word %.0f px in a %.0f px box (word cut across lines)" % [name,
					label.widest_width, label.size.x])
		if label.widest_width < 0.0:
			out.append("%s: words never measured" % name)
	return out


func _widths(host: Control) -> PackedStringArray:
	var out: PackedStringArray = []
	for b: Variant in (_renderer(host).question.get("buttons") as Dictionary).values():
		out.append("%.0f" % (b as Button).size.x)
	return out


## One tile of words around a formula: on a phone the row of four stays and that tile is the widest, its words on one
## line where the row has room for that (not on the smallest phone with the largest bands); on 1280×720 the 2×2 grid.
func test_one_long_tile_keeps_the_phone_row() -> void:
	var failures: PackedStringArray = []
	for band: String in UiTokens.DENSITY_BANDS:
		for window: String in WINDOWS:
			var host: Control = await _open(band, window, 1)
			var where: String = "%s %s 1 long" % [band, window]
			var grid: GridContainer = _renderer(host).question.get_node("%Answers") as GridContainer
			var phone: bool = BandLayoutProbe.compact_of(window)
			# The smallest phone may fall back to two columns when even the narrowest tiles do not share one row.
			var small: bool = window == BandLayoutProbe.SMALL_PHONE
			if grid.columns != (4 if phone else 2) and not (small and grid.columns == 2):
				failures.append("%s: %d columns" % [where, grid.columns])
			failures.append_array(_tile_problems(host, where, band, not small))
			if phone:
				failures.append_array(BandLayoutProbe.check(host, vp, band, where, true,
						BandLayoutProbe.css_scale_of(window)))
			if phone and grid.columns == 4:
				var tiles: Array = (_renderer(host).question.get("buttons") as Dictionary).values()
				var last: Button = tiles[3] as Button
				for i: int in 3:
					if (tiles[i] as Button).size.x >= last.size.x:
						failures.append("%s: tile %d (%.0f) not narrower than the long tile (%.0f)" % [where, i,
								(tiles[i] as Button).size.x, last.size.x])
			print("choice-row %s: columns %d, widths %s, below %.0f" % [where, grid.columns, ", ".join(_widths(host)),
					_renderer(host).hidden_below()])
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


## Four tiles of words around a formula: on a phone they still share one row (levelled widths, words wrapped, never
## clipped or cut) — two columns only on the smallest phone when even the narrowest tiles do not share it; 1280×720
## keeps 2×2.
func test_four_long_tiles_stay_whole_on_a_phone() -> void:
	var failures: PackedStringArray = []
	for band: String in UiTokens.DENSITY_BANDS:
		for window: String in WINDOWS:
			var host: Control = await _open(band, window, 4)
			var where: String = "%s %s 4 long" % [band, window]
			var grid: GridContainer = _renderer(host).question.get_node("%Answers") as GridContainer
			var phone: bool = BandLayoutProbe.compact_of(window)
			var small: bool = window == BandLayoutProbe.SMALL_PHONE
			if grid.columns != (4 if phone else 2) and not (small and grid.columns == 2):
				failures.append("%s: %d columns" % [where, grid.columns])
			failures.append_array(_tile_problems(host, where, band, false))
			if phone:
				failures.append_array(BandLayoutProbe.check(host, vp, band, where, true,
						BandLayoutProbe.css_scale_of(window)))
			print("choice-row %s: columns %d, widths %s, below %.0f" % [where, grid.columns, ", ".join(_widths(host)),
					_renderer(host).hidden_below()])
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()
