extends GdUnitTestSuite
## F073 phone fix (STUDENT_GAME_UX_LEARNING §3.3, §4.3; MINIGAME_ENGINE §4.1): a mini-game question on a phone held
## sideways (844×390 → logical 1168×540, 740×360 → 1110×540, compact Theme) shows at least two FULL rows of matching
## cards inside its scroll box — the question card and the instruction are compact — and, when more rows are below,
## a "more below" cue; the HUD row keeps its items apart (separation of the `HudBox` Theme type, no overlap, nothing
## trimmed). Checked for the standalone MiniGameHost and for a mini-game inside ActivityHost, every grade band, with
## touch targets and fonts left to BandLayoutProbe. FakeHttp + the F073 fixtures (TEST-ONLY).

const HOST_SCENE: String = "res://scenes/minigames/MiniGameHost.tscn"
const ACTIVITY_HOST_SCENE: String = "res://scenes/learning/ActivityHost.tscn"
const WINDOWS: PackedStringArray = ["1280x720", "844x390", "740x360"]
const PHONES: PackedStringArray = ["844x390", "740x360"]
const SETTLE_FRAMES: int = 8
const MIN_ROWS: int = 2
## `density.<band>.spacing.base`: the least room between two HUD items.
const SPACING: Dictionary = {
	"g1_3": UiTokens.DENSITY_G1_3_SPACING_BASE, "g4_5": UiTokens.DENSITY_G4_5_SPACING_BASE,
	"g6_7": UiTokens.DENSITY_G6_7_SPACING_BASE, "g8_9": UiTokens.DENSITY_G8_9_SPACING_BASE,
}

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


## Mounts the mini-game in a SubViewport of the logical size of `window` (compact Theme on a phone). `embedded`: a
## `minigame` activity attempt inside ActivityHost. Returns the screen root.
func _open(band: String, window: String, embedded: bool = false, data: Dictionary = {}) -> Control:
	_free_view()
	AppState.set_grade_band(band)
	AppState.set_compact(BandLayoutProbe.compact_of(window))
	vp = SubViewport.new()
	vp.size = BandLayoutProbe.SIZES[window] as Vector2i
	vp.render_target_update_mode = SubViewport.UPDATE_DISABLED
	add_child(vp)
	var root: Control = null
	var body: Dictionary = data if not data.is_empty() else MiniGameFixtures.session("matching")
	if embedded:
		root = (load(ACTIVITY_HOST_SCENE) as PackedScene).instantiate() as Control
		root.theme = AppState.theme_service.current_theme
		root.set("services", services)
		root.set("client_version", "1.2.3")
		root.set("grade_band", band)
		vp.add_child(root)
		h.http.clear(LearningFixtures.ROUTE_START)
		h.http.reply(LearningFixtures.ROUTE_START, 201, body["attempt"] as Dictionary)
		await root.call("open", {"activity_id": LearningFixtures.ACTIVITY_ID, "mode": "assignment"})
	else:
		root = (load(HOST_SCENE) as PackedScene).instantiate() as Control
		root.theme = AppState.theme_service.current_theme
		root.set("services", services)
		root.set("grade_band", band)
		vp.add_child(root)
		h.http.clear(MiniGameFixtures.ROUTE_START)
		h.http.reply(MiniGameFixtures.ROUTE_START, 201, body)
		await root.call("open", {"minigame_config_id": MiniGameFixtures.CONFIG_ID})
	(_host(root)).tick_clock()
	for i: int in SETTLE_FRAMES:
		await await_idle_frame()
	return root


func _host(root: Control) -> MiniGameHost:
	if root is MiniGameHost:
		return root as MiniGameHost
	return (root.get("renderer") as MinigameActivityRenderer).host


func _scene(root: Control) -> MiniGameQuestionScene:
	return _host(root).scene as MiniGameQuestionScene


## Left cards of the matching question (one per card row).
func _rows(root: Control) -> Array[Button]:
	var out: Array[Button] = []
	var q: QuestionRendererBase = _scene(root).question
	for b: Variant in (q.get("left_buttons") as Dictionary).values():
		out.append(b as Button)
	return out


## Card rows whose whole box is inside the scroll box of the stage.
func _full_rows(root: Control) -> int:
	var scroll: ScrollContainer = _scene(root).find_child("Scroll", true, false) as ScrollContainer
	var box: Rect2 = scroll.get_global_rect().grow(BandLayoutProbe.TOLERANCE_PX)
	var n: int = 0
	for b: Button in _rows(root):
		if box.encloses(b.get_global_rect()):
			n += 1
	return n


func _more_cue(root: Control) -> Control:
	return _scene(root).find_child("MoreBelow", true, false) as Control


func _layout_failures(embedded: bool) -> PackedStringArray:
	var failures: PackedStringArray = []
	for band: String in UiTokens.DENSITY_BANDS:
		for window: String in WINDOWS:
			var root: Control = await _open(band, window, embedded)
			var where: String = "%s %s %s" % ["embedded" if embedded else "minigame", band, window]
			var rows: int = _rows(root).size()
			var full: int = _full_rows(root)
			if full < mini(MIN_ROWS, rows):
				failures.append("%s: %d of %d card rows fully visible (< %d)" % [where, full, rows, MIN_ROWS])
			var cue: Control = _more_cue(root)
			if cue == null:
				failures.append("%s: no 'more below' cue" % where)
			elif cue.is_visible_in_tree() != (full < rows):
				failures.append("%s: 'more below' cue %s with %d of %d rows visible" % [where,
						"shown" if cue.is_visible_in_tree() else "hidden", full, rows])
			var compact: bool = BandLayoutProbe.compact_of(window)
			failures.append_array(BandLayoutProbe.check(root, vp, band, where, compact,
					BandLayoutProbe.css_scale_of(window) if compact else 0.0))
			print("minigame-layout %s: %d/%d rows, cue %s" % [where, full, rows,
					cue != null and cue.is_visible_in_tree()])
	return failures


# ---------- two full card rows on a phone ----------

func test_minigame_shows_two_full_card_rows_on_every_window() -> void:
	var failures: PackedStringArray = await _layout_failures(false)
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


func test_embedded_minigame_shows_two_full_card_rows_on_every_window() -> void:
	var failures: PackedStringArray = await _layout_failures(true)
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()


## A question with more rows than the phone shows: the cue tells the student there is more below; scrolled to the
## end, it goes away.
func test_more_below_cue_follows_the_scroll() -> void:
	var data: Dictionary = MiniGameFixtures.session("matching")
	var payload: Dictionary = ((data["attempt"] as Dictionary)["items"] as Array)[0]["render_payload"] as Dictionary
	for side: String in ["left", "right"]:
		var list: Array = payload[side] as Array
		for i: int in range(list.size(), 6):
			var e: Dictionary = (list[0] as Dictionary).duplicate(true)
			e["id"] = "%s_%d" % [side.left(1), i + 1]
			list.append(e)
	var root: Control = await _open("g1_3", "740x360", false, data)
	var cue: Control = _more_cue(root)
	assert_object(cue).is_not_null()
	assert_bool(cue.is_visible_in_tree()).is_true()
	assert_int(_full_rows(root)).is_greater_equal(MIN_ROWS)
	var scroll: ScrollContainer = _scene(root).find_child("Scroll", true, false) as ScrollContainer
	scroll.scroll_vertical = int(scroll.get_v_scroll_bar().max_value)
	for i: int in SETTLE_FRAMES:
		await await_idle_frame()
	assert_bool(cue.is_visible_in_tree()).is_false()


# ---------- HUD row ----------

func _hud_failures(root: Control, where: String) -> PackedStringArray:
	var out: PackedStringArray = []
	var row: HBoxContainer = _host(root).find_child("HudRow", true, false) as HBoxContainer
	if row.theme_type_variation != &"HudBox":
		out.append("%s: HUD row Theme type %s" % [where, row.theme_type_variation])
	var gap: int = row.get_theme_constant(&"separation")
	var band: String = AppState.grade_band
	if gap < int(SPACING[band]):
		out.append("%s: HUD gap %d px < band spacing %d" % [where, gap, int(SPACING[band])])
	var shown: Array[Control] = []
	for child: Node in row.get_children():
		var c: Control = child as Control
		if c != null and c.is_visible_in_tree() and c.size.x > 0.0:
			shown.append(c)
	for i: int in range(1, shown.size()):
		var space: float = shown[i].get_global_rect().position.x - shown[i - 1].get_global_rect().end.x
		if space + 0.5 < float(gap):
			out.append("%s: %s and %s %.0f px apart (< %d)" % [where, shown[i - 1].name, shown[i].name, space, gap])
	for c: Control in shown:
		if c is Label:
			var l: Label = c as Label
			var trimmed: String = BandLayoutProbe._trimmed(l)
			if not trimmed.is_empty():
				out.append("%s: %s trimmed \"%s\"" % [where, l.name, trimmed])
			if l.get_combined_minimum_size().x > l.size.x + BandLayoutProbe.TOLERANCE_PX:
				out.append("%s: %s wider than its box" % [where, l.name])
	if row.get_combined_minimum_size().x > row.size.x + BandLayoutProbe.TOLERANCE_PX:
		out.append("%s: HUD row needs %.0f px, has %.0f" % [where, row.get_combined_minimum_size().x, row.size.x])
	return out


func test_hud_items_have_room_and_never_overlap_on_phones() -> void:
	var failures: PackedStringArray = []
	for band: String in UiTokens.DENSITY_BANDS:
		for window: String in WINDOWS:
			var root: Control = await _open(band, window)
			failures.append_array(_hud_failures(root, "minigame %s %s" % [band, window]))
			failures.append_array(BandLayoutProbe.overlapping_controls(root, vp))
	assert_array(failures).override_failure_message("\n".join(failures)).is_empty()
