extends GdUnitTestSuite
## Live run 2026-12-06 (F063 #2, STUDENT_GAME_UX_LEARNING §4.3): the seed's tallest `balance_scale` question (two-line
## stem, 3 × 7 g on the left plate, five tray weights, a hint) in the activity player. The status line of the balance
## ("Đĩa trái đang nặng hơn" → "Hai đĩa nặng bằng nhau") stands above the drawing and shows without scrolling at
## 1280×720 and on phones held sideways (844×390, 740×360, the smallest 640×360), before and after the student balances
## it; at 1280×720 the whole balance fits the board (plate weights shrink towards the band touch target, never below).
## On a phone the question card stands left of the balance (side layout, card column ≥
## `component.question_card.side_min_width`) and the whole interactive — status, drawing, both plates, every weight,
## the tray, "Còn N lượt" — and the card are on the visible board. Review 2026-12-08: a board too narrow for that
## (640×360 at the bigger sizes of grades 1–5) puts the balance under a full-width card (at most two lines, no
## instruction line) with the tray as a compact grid right of the drawing — the whole balance still on the visible board
## without scrolling; tray weights keep the touch target, plate weights drawn smaller take no taps. Every grade band.
## FakeHttp + the F063 contract fixtures (TEST-ONLY).

const HOST_SCENE: String = "res://scenes/learning/ActivityHost.tscn"
const WINDOWS: PackedStringArray = ["1280x720", "844x390", "740x360", "640x360"]
const SETTLE_FRAMES: int = 10
## Tray slots of 10 + 8 + 2 + 1 = 21 = 3 × 7.
const LEVEL_SLOTS: Array[int] = [0, 1, 3, 4]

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


func after_test() -> void:
	_free_view()
	QualityManager.suspend_reasons.clear()
	AppState.set_compact(false)
	AppState.set_grade_band(_band)
	h.dispose()


func _free_view() -> void:
	if vp != null and is_instance_valid(vp):
		vp.free()
	vp = null


func _open(band: String, window: String) -> Control:
	_free_view()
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
	h.http.reply(LearningFixtures.ROUTE_START, 201, LearningFixtures.balance_live_attempt())
	await host.call("open", {"activity_id": LearningFixtures.ACTIVITY_ID, "mode": "practice"})
	await _settle()
	return host


func _settle() -> void:
	for i: int in SETTLE_FRAMES:
		await await_idle_frame()


func _renderer(host: Control) -> QuizActivityRenderer:
	return host.get("renderer") as QuizActivityRenderer


func _widget(host: Control) -> BalanceScaleWidget:
	return _renderer(host).question.get("balance") as BalanceScaleWidget


## Problems with the status line of the balance on the visible board.
func _status_problems(host: Control, where: String, want_key: String) -> PackedStringArray:
	var out: PackedStringArray = []
	var status: Label = _widget(host).get_node("%Status") as Label
	if status.text != want_key:
		out.append("%s: status %s, want %s" % [where, status.text, want_key])
	if not status.is_visible_in_tree():
		out.append("%s: status hidden" % where)
	var box: Rect2 = _renderer(host).scroll.get_global_rect().grow(BandLayoutProbe.TOLERANCE_PX)
	if not box.encloses(status.get_global_rect()):
		out.append("%s: status %s outside the visible board %s" % [where, status.get_global_rect(), box])
	return out


## Problems with the whole interactive of the balance on the visible board: the question card, the status line, the
## drawing, every weight on both plates, every tray weight and "Còn N lượt" inside the scroll box (no scrolling, no
## "Xem thêm" needed to see or tap them). Every weight that takes taps is at least the band touch target and every tray
## weight takes taps; a plate weight drawn smaller (layout under the card) takes none and still draws its number at the
## band's smallest font.
func _interactive_problems(host: Control, where: String, band: String) -> PackedStringArray:
	var out: PackedStringArray = []
	var w: BalanceScaleWidget = _widget(host)
	var view: BalanceScaleView = w.get_node("%Scale") as BalanceScaleView
	var box: Rect2 = _renderer(host).scroll.get_global_rect().grow(BandLayoutProbe.TOLERANCE_PX)
	var parts: Dictionary = {"status": w.get_node("%Status"), "drawing": view, "moves": w.get_node("%Moves"),
		"question card": _renderer(host).question.card}
	for c: Control in view.left_tiles:
		parts["left %s" % c.get_index()] = c
	for c: Control in view.right_tiles:
		parts["plate %s" % c.name] = c
	for b: WeightBlock in w.tray_buttons:
		parts["tray %s" % b.name] = b
	var target: float = CompactPolicy.button_target(band, AppState.compact)
	var readable: float = WeightBlock.side_for_number(CompactPolicy.font_floor(band, AppState.compact),
			float(UiTokens.DENSITY_DEPTH_REST[band]))
	for key: String in parts:
		var c: Control = parts[key] as Control
		if not c.is_visible_in_tree():
			out.append("%s: %s hidden" % [where, key])
		elif not box.encloses(c.get_global_rect()):
			out.append("%s: %s %s outside the visible board %s" % [where, key, c.get_global_rect(), box])
		if not c is WeightBlock:
			continue
		var side: float = minf(c.size.x, c.size.y)
		var taps: bool = BandLayoutProbe._takes_input(c)
		if key.begins_with("tray") and not taps:
			out.append("%s: %s takes no taps" % [where, key])
		if taps and side + 0.5 < target:
			out.append("%s: %s %.0f below the touch target %.0f" % [where, key, side, target])
		if not taps and side + 0.5 < minf(readable, target):
			out.append("%s: %s %.0f below the readable weight %.0f" % [where, key, side, readable])
	if _renderer(host).hidden_below() > 1.0:
		out.append("%s: %.0f px below the board" % [where, _renderer(host).hidden_below()])
	if _renderer(host).more_below != null and _renderer(host).more_below.is_visible_in_tree():
		out.append("%s: \"Xem thêm\" shown" % where)
	return out


## Problems of the layout under the card (smallest phone): the instruction line hidden, the question card full width
## above the balance with its stem on at most two lines, the tray right of the drawing.
func _under_problems(host: Control, where: String) -> PackedStringArray:
	var out: PackedStringArray = []
	var q: QuestionRendererBase = _renderer(host).question
	var w: BalanceScaleWidget = _widget(host)
	if (q.get_node("%Prompt") as Control).visible:
		out.append("%s: instruction line shown under the card" % where)
	var lines: int = 0
	for node: Node in q.card.find_children("*", "Label", true, false):
		if (node as Label).is_visible_in_tree():
			lines += (node as Label).get_line_count()
	if lines > 2:
		out.append("%s: stem on %d lines (at most 2)" % [where, lines])
	var card: Rect2 = q.card.get_global_rect()
	if card.end.y > w.get_global_rect().position.y + BandLayoutProbe.TOLERANCE_PX:
		out.append("%s: card %s not above the balance %s" % [where, card, w.get_global_rect()])
	var drawing: Rect2 = (w.get_node("%Scale") as Control).get_global_rect()
	var tray: Rect2 = (w.get_node("%Tray") as Control).get_global_rect()
	if tray.position.x + BandLayoutProbe.TOLERANCE_PX < drawing.end.x:
		out.append("%s: tray %s not right of the drawing %s" % [where, tray, drawing])
	return out


## Phones (844×390, 740×360, 640×360) and 1280×720: the whole balance — status, drawing, both plates, every weight, the
## tray, the moves left — is on the visible board before and after balancing, every grade band, without scrolling; on a
## phone the question card stands left of it (side layout) in a column at least `component.question_card.side_min_width`
## wide, on 1280×720 above it. Only the smallest phone (640×360) may put the balance under the card instead — when the
## card column would be narrower — with the card on at most two lines and the tray right of the drawing.
func test_whole_balance_visible_on_every_window() -> void:
	var failures: PackedStringArray = []
	for band: String in UiTokens.DENSITY_BANDS:
		for window: String in WINDOWS:
			var host: Control = await _open(band, window)
			var where: String = "%s %s" % [band, window]
			var w: BalanceScaleWidget = _widget(host)
			if w == null:
				failures.append("%s: no balance" % where)
				continue
			w.animate = false
			var phone: bool = BandLayoutProbe.compact_of(window)
			var lead: Control = _renderer(host).question.get_node("%Lead") as Control
			var under: bool = w.layout == BalanceScaleWidget.Layout.UNDER
			if w.side_mode != phone and not (window == BandLayoutProbe.SMALL_PHONE and under):
				failures.append("%s: layout %s" % [where, w.layout])
			if w.side_mode and lead.size.x + 0.5 < float(UiTokens.COMPONENT_QUESTION_CARD_SIDE_MIN_WIDTH):
				failures.append("%s: question card column %.0f px < %d" % [where, lead.size.x,
						UiTokens.COMPONENT_QUESTION_CARD_SIDE_MIN_WIDTH])
			failures.append_array(_interactive_problems(host, where + " fresh", band))
			if under:
				failures.append_array(_under_problems(host, where + " fresh"))
			for slot: int in LEVEL_SLOTS:
				w.tray_buttons[slot].pressed.emit()
			await _settle()
			failures.append_array(_interactive_problems(host, where + " balanced", band))
			if under:
				failures.append_array(_under_problems(host, where + " balanced"))
			if phone:
				failures.append_array(BandLayoutProbe.check(host, vp, band, where, true,
						BandLayoutProbe.css_scale_of(window)))
			var view: BalanceScaleView = w.get_node("%Scale") as BalanceScaleView
			print("balance-whole %s: layout %s, plate weight %.0f, tray weight %.0f, drawing %s/%.0f, widget %s, lead %s, board %s, below %.0f" % [
					where, w.layout, view.tile_max, w.tray_buttons[0].size.x, view.size, view.fit_width, w.size,
					lead.size, _renderer(host).scroll.size, _renderer(host).hidden_below()])
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


func test_balance_status_shows_without_scrolling() -> void:
	var failures: PackedStringArray = []
	for band: String in UiTokens.DENSITY_BANDS:
		for window: String in WINDOWS:
			var host: Control = await _open(band, window)
			var where: String = "%s %s" % [band, window]
			var w: BalanceScaleWidget = _widget(host)
			if w == null:
				failures.append("%s: no balance" % where)
				continue
			w.animate = false
			failures.append_array(_status_problems(host, where + " fresh", "ui.balance_scale.left_heavier"))
			for slot: int in LEVEL_SLOTS:
				w.tray_buttons[slot].pressed.emit()
			await _settle()
			failures.append_array(_status_problems(host, where + " balanced", "ui.balance_scale.level"))
			var view: BalanceScaleView = w.get_node("%Scale") as BalanceScaleView
			# A plate weight never goes below the smallest weight of its layout (the touch target; under the card on the
			# smallest phone the readable size, display only — test_whole_balance_visible_on_every_window).
			if view.tile_max + 0.5 < view.tile_min:
				failures.append("%s: plate weight %.0f below the touch target %.0f" % [where, view.tile_max, view.tile_min])
			if window == "1280x720" and _renderer(host).hidden_below() > 1.0:
				failures.append("%s: %.0f px of the balance below the board" % [where, _renderer(host).hidden_below()])
			print("balance-layout %s: weight %.0f, below %.0f, compact %s" % [where, view.tile_max,
					_renderer(host).hidden_below(), _renderer(host).question.compact])
	assert_array(failures).is_empty()
