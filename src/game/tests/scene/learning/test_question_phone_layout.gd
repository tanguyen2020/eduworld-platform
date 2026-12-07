extends GdUnitTestSuite
## Phone layout of the question renderers in the activity player (STUDENT_GAME_UX_LEARNING §3.3a, the approach of the
## F073 mini-game fix): on a phone held sideways (844×390 → logical 1168×540, 740×360 → 1110×540, the smallest
## 640×360 → 960×540, compact Theme) a
## matching or ordering question is compact (`QuestionCardCompact`, `AnswerBoxCompact`) and shows at least two FULL
## card rows, with "Xem thêm" while more rows are below (gone once scrolled to the end); every choice of a
## multiple-choice question is fully visible. Every grade band, 1280×720 too; touch targets, fonts and trimmed text
## left to BandLayoutProbe. FakeHttp + the F063 contract fixtures (TEST-ONLY).

const HOST_SCENE: String = "res://scenes/learning/ActivityHost.tscn"
const WINDOWS: PackedStringArray = ["1280x720", "844x390", "740x360", "640x360"]
const SETTLE_FRAMES: int = 8
const MIN_ROWS: int = 2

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


## Mounts ActivityHost with one question of `type` in a SubViewport of the logical size of `window` (compact Theme on
## a phone). Returns the host.
func _open(type: String, band: String, window: String, attempt: Dictionary = {}) -> Control:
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
	h.http.reply(LearningFixtures.ROUTE_START, 201,
			attempt if not attempt.is_empty() else LearningFixtures.attempt_with_types([type]))
	await host.call("open", {"activity_id": LearningFixtures.ACTIVITY_ID, "mode": "practice"})
	for i: int in SETTLE_FRAMES:
		await await_idle_frame()
	return host


func _renderer(host: Control) -> QuizActivityRenderer:
	return host.get("renderer") as QuizActivityRenderer


## One control per card row: the left cards of a matching question, the cards of an ordering question, every choice
## tile of a multiple-choice question.
func _rows(host: Control, type: String) -> Array[Control]:
	var q: QuestionRendererBase = _renderer(host).question
	var out: Array[Control] = []
	var source: Dictionary = q.get({"matching": "left_buttons", "ordering": "rows", "multiple_choice": "buttons"}[type])
	for c: Variant in source.values():
		out.append(c as Control)
	return out


## Rows whose whole box is inside the scroll box of the question.
func _full_rows(host: Control, type: String) -> int:
	var scroll: ScrollContainer = _renderer(host).scroll
	var box: Rect2 = scroll.get_global_rect().grow(BandLayoutProbe.TOLERANCE_PX)
	var n: int = 0
	for c: Control in _rows(host, type):
		if box.encloses(c.get_global_rect()):
			n += 1
	return n


func _failures(type: String) -> PackedStringArray:
	var failures: PackedStringArray = []
	for band: String in UiTokens.DENSITY_BANDS:
		for window: String in WINDOWS:
			var host: Control = await _open(type, band, window)
			var where: String = "%s %s %s" % [type, band, window]
			var compact: bool = BandLayoutProbe.compact_of(window)
			var q: QuestionRendererBase = _renderer(host).question
			if compact and not q.compact:
				failures.append("%s: question not compact on a phone" % where)
			if compact and q.card.theme_type_variation != &"QuestionCardCompact":
				failures.append("%s: question card %s" % [where, q.card.theme_type_variation])
			var rows: int = _rows(host, type).size()
			var full: int = _full_rows(host, type)
			# Every choice of a choice question; at least two card rows of a matching / ordering question.
			var need: int = rows if type == "multiple_choice" else mini(MIN_ROWS, rows)
			if full < need:
				failures.append("%s: %d of %d rows fully visible (< %d)" % [where, full, rows, need])
			var cue: Button = _renderer(host).more_below
			if cue == null:
				failures.append("%s: no 'Xem thêm'" % where)
			elif cue.is_visible_in_tree() != (_renderer(host).hidden_below() > 1.0):
				failures.append("%s: 'Xem thêm' %s with %.0f px below" % [where,
						"shown" if cue.is_visible_in_tree() else "hidden", _renderer(host).hidden_below()])
			failures.append_array(BandLayoutProbe.check(host, vp, band, where, compact,
					BandLayoutProbe.css_scale_of(window) if compact else 0.0))
			print("question-layout %s: %d/%d rows, more %s" % [where, full, rows,
					cue != null and cue.is_visible_in_tree()])
	return failures


func test_matching_shows_two_full_card_rows_on_every_window() -> void:
	var failures: PackedStringArray = await _failures("matching")
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


func test_ordering_shows_two_full_card_rows_on_every_window() -> void:
	var failures: PackedStringArray = await _failures("ordering")
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


func test_multiple_choice_shows_every_choice_on_every_window() -> void:
	var failures: PackedStringArray = await _failures("multiple_choice")
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


## "Xem thêm" scrolls one page down at a time and goes away once the last card is in view.
func test_more_below_scrolls_to_the_last_card() -> void:
	var host: Control = await _open("ordering", "g1_3", "740x360")
	var renderer: QuizActivityRenderer = _renderer(host)
	assert_bool(renderer.more_below.is_visible_in_tree()).is_true()
	var rows: int = _rows(host, "ordering").size()
	for press: int in rows:
		if not renderer.more_below.is_visible_in_tree():
			break
		renderer.more_below.pressed.emit()
		for i: int in SETTLE_FRAMES:
			await await_idle_frame()
	assert_bool(renderer.more_below.is_visible_in_tree()).is_false()
	var last: Control = _rows(host, "ordering")[rows - 1]
	assert_bool(renderer.scroll.get_global_rect().grow(BandLayoutProbe.TOLERANCE_PX).encloses(last.get_global_rect())) \
			.is_true()


## A question too tall for the board of a larger window turns compact before it scrolls.
func test_a_question_taller_than_the_board_turns_compact() -> void:
	var host: Control = await _open("ordering", "g1_3", "1280x720")
	var q: QuestionRendererBase = _renderer(host).question
	assert_bool(AppState.compact).is_false()
	assert_bool(q.compact).is_true()
	assert_str(String(q.card.theme_type_variation)).is_equal("QuestionCardCompact")
	assert_str(String((q.get_node("%Answers") as Control).theme_type_variation)).is_equal("AnswerBoxCompact")


## Five or six choices on the compact phone canvas: two rows of three, not one column of six.
func test_compact_choice_grid_uses_two_rows_of_three() -> void:
	AppState.set_compact(true)
	assert_int(UiBuild.answer_columns(4, false)).is_equal(4)
	assert_int(UiBuild.answer_columns(5, false)).is_equal(3)
	assert_int(UiBuild.answer_columns(6, false)).is_equal(3)
	assert_int(UiBuild.answer_columns(6, true)).is_equal(1)
	AppState.set_compact(false)
	assert_int(UiBuild.answer_columns(4, false)).is_equal(2)
	assert_int(UiBuild.answer_columns(6, false)).is_equal(1)
