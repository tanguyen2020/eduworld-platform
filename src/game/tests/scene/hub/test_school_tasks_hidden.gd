extends GdUnitTestSuite
## F141-AC-03, F141-AC-04, F141-AC-05, F141-AC-06, F141-AC-07, F141-AC-08 (T017, scene part; SCHOOL_LMS §4.6,
## STUDENT_GAME_UX_CORE S03/S05, TC-LMS-002): with `feature_flags["learning.school_assignments_in_game"]` off (or absent)
## the HUD has no "Nhà trường giao" button and its row closes up (no empty slot), "Việc tiếp theo" opens the World Map,
## Mây's guide has 2 steps, the inbox lists no school-work notification, the quest journal has no "Nhà trường giao" tab
## and opens "Đang làm" (also when asked for the `assigned` tab), the board of Quảng trường Tia Sáng is hidden and not
## usable, and the client never calls `listMyAssignments`. Flag on → everything as F062/F064/F096. FakeHttp + contract
## fixtures (TEST-ONLY).

const HUD: String = "res://scenes/ui/hud/MainHud.tscn"
const JOURNAL: String = "res://scenes/quest/QuestJournal.tscn"
const INBOX: String = "res://scenes/ui/notifications/NotificationInbox.tscn"
const ZONE: String = "res://scenes/world/zones/main_hub/Zone.tscn"
const ROUTE: String = "GET /learning/my-assignments"
const FLAG: String = "learning.school_assignments_in_game"

var h: AuthHarness = null
var _services: ServiceLocator = null
var _locale: String = ""
var _flags: Dictionary = {}


func before_test() -> void:
	_locale = String(Settings.locale)
	Settings.set_locale("vi-VN", false)
	_services = AppState.services
	_flags = AppState.feature_flags
	AppState.start_ui(get_tree().root)
	h = AuthHarness.create()
	await h.sign_in()
	AppState.services = ServiceLocator.new(h.api, AppState, h.clock)
	h.http.reply(ROUTE, 200, AssignmentFixtures.two())
	NotificationFixtures.script(h.http)


func after_test() -> void:
	h.dispose()
	AppState.services = _services
	AppState.feature_flags = _flags
	AppState.spawn_point_id = ""
	var none: Array[MyAssignmentModel] = []
	AppState.set_assignments(none)
	Settings.set_locale(_locale, false)


func _set_flag(on: Variant) -> void:
	AppState.feature_flags = {} if on == null else {FLAG: on, "social.friends_enabled": true}


func _two() -> Array[MyAssignmentModel]:
	return MyAssignmentModel.list_from(AssignmentFixtures.two()["data"] as Array)


func _hud() -> Array:
	var runner: GdUnitSceneRunner = scene_runner(HUD)
	await runner.simulate_frames(3)
	return [runner, runner.scene()]


# ---------- HUD (F141-AC-03, F141-AC-05) ----------

func test_hud_hides_the_school_button_and_closes_up_the_row() -> void:
	AppState.set_assignments(_two())
	for state: Variant in [false, null]:
		_set_flag(state)
		var r: Array = await _hud()
		var runner: GdUnitSceneRunner = r[0] as GdUnitSceneRunner
		var hud: CanvasLayer = r[1] as CanvasLayer
		var chip: Button = hud.find_child("AssignmentsChip", true, false) as Button
		var journal_button: Button = hud.find_child("JournalButton", true, false) as Button
		assert_bool(chip.visible).override_failure_message(str(state)).is_false()
		# The row closes up: the buttons right of the Spacer sit side by side with no empty cell where the chip was.
		var bar: Container = hud.find_child("TopBar", true, false) as Container
		var gap: float = float(bar.get_theme_constant(&"h_separation"))
		var prev_end: float = (bar.find_child("Spacer", false, false) as Control).get_global_rect().end.x
		var row_y: float = journal_button.get_global_rect().position.y
		for child: Node in bar.get_children():
			var c: Control = child as Control
			if c == null or not c.visible or c.name in ["PlayerBadge", "Spacer"]:
				continue
			if not is_equal_approx(c.get_global_rect().position.y, row_y):
				break
			assert_float(c.get_global_rect().position.x - prev_end).override_failure_message(String(c.name)) \
					.is_less_equal(gap + 1.0)
			prev_end = c.get_global_rect().end.x
		# Touch target and text floor of the remaining buttons are unchanged (band density).
		assert_float(journal_button.get_combined_minimum_size().y).is_greater_equal(UiBuild.target_for(AppState.grade_band))
		var card: Button = hud.find_child("NextStepButton", true, false) as Button
		assert_str(card.text).is_equal(tr("ui.next_step.explore"))
		var asked: Array = []
		hud.connect("next_step_pressed", func(id: StringName, args: Dictionary) -> void: asked.append([id, args]))
		card.pressed.emit()
		assert_str(String((asked[0] as Array)[0])).is_equal("world_map")
		# Mây's guide: 2 steps, never the school button.
		hud.call("start_onboarding")
		await runner.simulate_frames(2)
		var hint: OnboardingHint = hud.call("onboarding") as OnboardingHint
		assert_int(hint.guide.count()).is_equal(2)
		hint.skip()
		runner = null


func test_hud_shows_the_school_button_when_on() -> void:
	_set_flag(true)
	AppState.set_assignments(_two())
	var r: Array = await _hud()
	var hud: CanvasLayer = r[1] as CanvasLayer
	var chip: Button = hud.find_child("AssignmentsChip", true, false) as Button
	assert_bool(chip.visible).is_true()
	assert_str(chip.text).is_equal(tr("ui.hub.assignments_count").format({"count": 2}))
	var card: Button = hud.find_child("NextStepButton", true, false) as Button
	assert_str(card.text).is_equal(tr("ui.next_step.assignments").format({"count": 2}))
	var hint: OnboardingHint = hud.call("onboarding") as OnboardingHint
	hud.call("start_onboarding")
	assert_int(hint.guide.count()).is_equal(3)
	hint.skip()


# ---------- Quest journal (F141-AC-06, F141-AC-07) ----------

func test_journal_has_no_school_tab_and_opens_active_while_hidden() -> void:
	_set_flag(false)
	var runner: GdUnitSceneRunner = scene_runner(JOURNAL)
	await runner.simulate_frames(1)
	var journal: Control = runner.scene() as Control
	for args: Dictionary in [{}, {"tab": "assigned"}, {"tab": "active"}]:
		journal.call("open", args)
		await runner.simulate_frames(4)
		assert_str(String(journal.get("tab"))).override_failure_message(str(args)).is_equal("active")
		assert_bool((journal.find_child("TabAssigned", true, false) as Control).visible).is_false()
		assert_bool((journal.find_child("TabActive", true, false) as Button).button_pressed).is_true()
	journal.call("refresh")
	await runner.simulate_frames(3)
	assert_int(h.http.count(ROUTE)).is_equal(0)


func test_journal_opens_school_tab_when_on() -> void:
	_set_flag(true)
	var runner: GdUnitSceneRunner = scene_runner(JOURNAL)
	await runner.simulate_frames(1)
	var journal: Control = runner.scene() as Control
	journal.call("open", {})
	await runner.simulate_frames(6)
	assert_str(String(journal.get("tab"))).is_equal("assigned")
	assert_bool((journal.find_child("TabAssigned", true, false) as Control).visible).is_true()
	assert_int(h.http.count(ROUTE)).is_equal(1)
	assert_int(AppState.assignments.size()).is_equal(2)


# ---------- Inbox (F141-AC-04) ----------

func test_inbox_lists_no_school_work_while_hidden() -> void:
	_set_flag(false)
	var svc: NotificationService = AppState.services.notifications
	var runner: GdUnitSceneRunner = scene_runner(INBOX)
	await runner.simulate_frames(2)
	var inbox: Control = runner.scene() as Control
	inbox.call("open", {})
	await runner.simulate_frames(8)
	# sample_items: 5 notifications, 2 of them school work.
	assert_int(int(inbox.call("row_count"))).is_equal(3)
	for text: String in inbox.call("row_texts") as PackedStringArray:
		assert_str(text).not_contains("Phép nhân bảng 3")
	# The hidden ones are never marked read by opening the inbox (no change to notification data, F141-AC-09).
	for m: NotificationModel in svc.items:
		if m.kind == "assignment_new":
			assert_bool(m.read).is_false()
	inbox.call("close")


## Live run 2026-12-06 (batch 3): with the flag off the empty inbox still said "…hoặc nhà trường giao bài". The empty
## state follows the flag: off → only friends are named; on → the F123 sentence with school work.
func _empty_inbox_text(on: Variant) -> String:
	_set_flag(on)
	h.http.clear(NotificationFixtures.ROUTE_LIST)
	NotificationFixtures.script(h.http, true)
	var runner: GdUnitSceneRunner = scene_runner(INBOX)
	await runner.simulate_frames(2)
	var inbox: Control = runner.scene() as Control
	inbox.call("open", {})
	await runner.simulate_frames(8)
	var empty: Control = inbox.find_child("Empty", true, false) as Control
	assert_bool(empty.visible).is_true()
	var texts: PackedStringArray = []
	for l: Node in empty.find_children("*", "Label", true, false):
		texts.append(tr((l as Label).text))
	inbox.call("close")
	return " ".join(texts)


func test_empty_inbox_does_not_mention_school_work_while_hidden() -> void:
	for state: Variant in [false, null]:
		var text: String = await _empty_inbox_text(state)
		assert_str(text).override_failure_message("%s: %s" % [state, text]).is_equal(tr("ui.notification.inbox.empty.no_assignments"))
		assert_str(text).not_contains("nhà trường")


func test_empty_inbox_mentions_school_work_when_on() -> void:
	var text: String = await _empty_inbox_text(true)
	assert_str(text).is_equal(tr("ui.notification.inbox.empty"))
	assert_str(text).contains("nhà trường giao bài")


# ---------- Zone board (F141-AC-07) ----------

func test_hub_board_is_hidden_and_no_refresh_while_hidden() -> void:
	_set_flag(false)
	var runner: GdUnitSceneRunner = scene_runner(ZONE)
	await runner.simulate_frames(5)
	var zone: ZoneRoot = runner.scene() as ZoneRoot
	var board: Interactable = zone.get_node("Interactables/SchoolAssignmentsBoard") as Interactable
	assert_bool(board.visible).is_false()
	assert_bool(board.monitoring).is_false()
	assert_int(board.process_mode).is_equal(Node.PROCESS_MODE_DISABLED)
	assert_int(h.http.count(ROUTE)).is_equal(0)
	EventBus.ui_closed.emit(&"quest_journal")
	await runner.simulate_frames(5)
	assert_int(h.http.count(ROUTE)).is_equal(0)
	# The exam board ("Phòng thi") stays (spec Ngoài phạm vi).
	assert_bool((zone.get_node("Interactables/ExamBoard") as Node3D).visible).is_true()


func test_hub_board_shows_and_refreshes_when_on() -> void:
	_set_flag(true)
	var runner: GdUnitSceneRunner = scene_runner(ZONE)
	await runner.simulate_frames(5)
	var zone: ZoneRoot = runner.scene() as ZoneRoot
	var board: Interactable = zone.get_node("Interactables/SchoolAssignmentsBoard") as Interactable
	assert_bool(board.visible).is_true()
	assert_bool(board.monitoring).is_true()
	assert_int(h.http.count(ROUTE)).is_equal(1)
