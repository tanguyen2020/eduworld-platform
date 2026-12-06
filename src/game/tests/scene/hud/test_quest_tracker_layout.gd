extends GdUnitTestSuite
## F072 Quest Tracker on the real HUD (STUDENT_GAME_UX_CORE S05, F110 `_place`): found in the live run of 2026-12-06
## (tools/live_world.gd, `hs.an.3a`, daily quest "Đèn sáng mỗi ngày" tracked): the tracker collapsed to a one-character
## column at the right edge ("T/h/ắ/p …"), on top of the HUD buttons. With a tracked quest, in every grade band at
## 1280×720 and the phone sizes 844×390 / 740×360, the tracker is readable (title on one line, the step on at most two), stays inside the screen and covers no
## HUD button of the top bar or of the right column.

const HUD: String = "res://scenes/ui/hud/MainHud.tscn"
const TRACKER: PackedScene = preload("res://scenes/quest/QuestTracker.tscn")
const QUEST: String = "0193a5f4-6c1e-7b2a-9d1f-000000072099"

var _band: String = ""
var _locale: String = ""


func before_test() -> void:
	_band = AppState.grade_band
	_locale = String(Settings.locale)
	Settings.set_locale("vi-VN", false)
	AppState.start_ui(get_tree().root)


func after_test() -> void:
	AppState.set_grade_band(_band)
	Settings.set_locale(_locale, false)


func _service() -> QuestService:
	var s: QuestService = QuestService.new()
	s.quests.append(QuestModel.from_dict({"quest_id": QUEST, "status": "active",
		"name": {"vi": "Đèn sáng mỗi ngày", "en": "Daily lanterns"},
		"steps": [{"step_id": "lamps", "order": 1, "step_type": "collect", "title": {"vi": "Thắp 2 ngọn đèn", "en": "Light 2 lanterns"},
			"interactable_ids": ["quest.hub.lantern_1", "quest.hub.lantern_2"], "count": 2}],
		"progress": {"quest_progress_id": "p", "status": "active", "step_states": {"lamps": {"status": "active", "count": 0, "target": 2}}}}))
	return s


func test_tracked_quest_is_readable_and_covers_no_hud_button() -> void:
	var runner: GdUnitSceneRunner = scene_runner(HUD)
	await runner.simulate_frames(2)
	var hud: CanvasLayer = runner.scene() as CanvasLayer
	var service: QuestService = _service()
	var tracker: PanelContainer = TRACKER.instantiate() as PanelContainer
	tracker.name = "QuestTracker"
	tracker.set("service", service)
	hud.add_child(tracker)
	service.track(QUEST)
	var root_size: Vector2i = get_tree().root.size
	for size: Vector2i in [Vector2i(1280, 720), Vector2i(844, 390), Vector2i(740, 360)]:
		get_tree().root.size = size
		await _check_bands(runner, hud, tracker, "%dx%d" % [size.x, size.y])
	get_tree().root.size = root_size


func _check_bands(runner: GdUnitSceneRunner, hud: CanvasLayer, tracker: PanelContainer, size_name: String) -> void:
	for band_name: String in UiTokens.DENSITY_BANDS:
		var band: String = "%s %s" % [size_name, band_name]
		AppState.set_grade_band(band_name)
		await runner.simulate_frames(6)
		assert_bool(tracker.visible).override_failure_message(band).is_true()
		var rect: Rect2 = tracker.get_global_rect()
		var screen: Rect2 = tracker.get_viewport_rect()
		assert_bool(screen.encloses(rect)).override_failure_message("%s: tracker %s outside %s" % [band, rect, screen]).is_true()
		var title: Label = tracker.get_node("%Title") as Label
		var step: Label = tracker.get_node("%Step") as Label
		assert_str(step.text).contains("0/2")
		assert_int(title.get_visible_line_count()).override_failure_message("%s title lines" % band).is_less_equal(1)
		var needed: float = title.get_theme_font(&"font").get_string_size(title.text, HORIZONTAL_ALIGNMENT_LEFT, -1, title.get_theme_font_size(&"font_size")).x
		assert_float(title.size.x + 1.0).override_failure_message("%s: title needs %s px, has %s" % [band, needed, title.size.x]).is_greater_equal(needed)
		assert_int(step.get_line_count()).override_failure_message("%s: step wraps into %d lines at %s px" % [band, step.get_line_count(), rect.size.x]) \
				.is_less_equal(2)
		for bar: String in ["TopBar", "SideBar"]:
			for child: Node in (hud.find_child(bar, true, false) as Control).get_children():
				var c: Control = child as Control
				if c == null or not c.is_visible_in_tree() or c.name == "Spacer":
					continue
				assert_bool(rect.intersects(c.get_global_rect())) \
						.override_failure_message("%s: tracker %s covers %s %s" % [band, rect, c.name, c.get_global_rect()]).is_false()
