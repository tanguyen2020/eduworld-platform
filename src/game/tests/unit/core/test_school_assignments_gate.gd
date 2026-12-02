extends GdUnitTestSuite
## F141-AC-03 … F141-AC-08 (T017, model + service part; SCHOOL_LMS §4.6, FR-LMS-014): the bootstrap flag
## `feature_flags["learning.school_assignments_in_game"]` decides whether the game shows "Nhà trường giao" — only an
## explicit `true` shows it (absent, `false` or not a bool → hidden, server decides, AGENTS R1/R5):
## - SchoolAssignmentsGate reads the flag (pure);
## - NextStepHint never suggests school work while hidden (always the World Map), OnboardingGuide drops the step
##   "Bài nhà trường giao ở đây" (2 steps left);
## - NotificationService: no toast for `assignment_new` / `assignment_results_released` / the local `assignments_pending`,
##   no inbox row, and the bell does not count them (the items stay on the server untouched, F141-AC-09);
## - AssignmentService never calls `listMyAssignments` while hidden;
## - flag `true` → everything as F062/F064/F096 (F141-AC-08).

const FLAG: String = "learning.school_assignments_in_game"
const ROUTE_ASSIGNMENTS: String = "GET /learning/my-assignments"


class SettingsStub:
	extends RefCounted
	var notification_popups: bool = true


var _flags: Dictionary = {}
var _services: ServiceLocator = null


func before_test() -> void:
	_flags = AppState.feature_flags
	_services = AppState.services


func after_test() -> void:
	AppState.feature_flags = _flags
	AppState.services = _services
	var none: Array[MyAssignmentModel] = []
	AppState.set_assignments(none)


# ---------- SchoolAssignmentsGate ----------

func test_only_an_explicit_true_shows_school_assignments() -> void:
	assert_str(SchoolAssignmentsGate.FLAG).is_equal(FLAG)
	assert_bool(SchoolAssignmentsGate.enabled({})).is_false()
	assert_bool(SchoolAssignmentsGate.enabled({FLAG: false})).is_false()
	assert_bool(SchoolAssignmentsGate.enabled({FLAG: "true"})).is_false()
	assert_bool(SchoolAssignmentsGate.enabled({FLAG: 1})).is_false()
	assert_bool(SchoolAssignmentsGate.enabled({"social.friends_enabled": true})).is_false()
	assert_bool(SchoolAssignmentsGate.enabled({FLAG: true})).is_true()


func test_the_contract_bootstrap_carries_the_flag_off() -> void:
	# T024: the client contract fixture (gen_fixtures from PlayerBootstrap.feature_flags) has the key, value false.
	var b: Dictionary = AuthHarness.bootstrap()
	var flags: Dictionary = b.get("feature_flags") as Dictionary
	assert_bool(flags.has(FLAG)).is_true()
	assert_bool(flags[FLAG] is bool).is_true()
	assert_bool(SchoolAssignmentsGate.enabled(flags)).is_false()


# ---------- NextStepHint / OnboardingGuide (F141-AC-05) ----------

func test_next_step_never_suggests_school_work_while_hidden() -> void:
	for count: int in [0, 1, 3, 40]:
		var hint: Dictionary = NextStepHint.for_assignments(count, false)
		assert_str(String(hint["kind"])).is_equal(NextStepHint.KIND_EXPLORE)
		assert_str(String(hint["label_key"])).is_equal("ui.next_step.explore")
		assert_str(String(hint["screen_id"])).is_equal("world_map")
	assert_str(String(NextStepHint.for_assignments(2, true)["kind"])).is_equal(NextStepHint.KIND_ASSIGNED)
	assert_str(String(NextStepHint.for_assignments(0, true)["kind"])).is_equal(NextStepHint.KIND_EXPLORE)


func test_onboarding_drops_the_school_work_step_while_hidden() -> void:
	var guide: OnboardingGuide = OnboardingGuide.new()
	guide.include_assignments = false
	guide.restart()
	assert_int(guide.count()).is_equal(2)
	var keys: PackedStringArray = []
	while true:
		keys.append(String(guide.current()["key"]))
		assert_str(String(guide.current()["target"])).is_not_equal("AssignmentsChip")
		if not guide.next():
			break
	assert_array(Array(keys)).is_equal(["ui.onboarding.step_welcome", "ui.onboarding.step_explore"])
	var shown: OnboardingGuide = OnboardingGuide.new()
	shown.include_assignments = true
	assert_int(shown.count()).is_equal(3)
	shown.next()
	assert_str(String(shown.current()["key"])).is_equal("ui.onboarding.step_assignments")


# ---------- NotificationService (F141-AC-04) ----------

func _service(shown: bool) -> Array:
	var svc: NotificationService = NotificationService.new(null, null, SettingsStub.new())
	svc.school_assignments_check = func() -> bool: return shown
	var toasts: Array[NotificationModel] = []
	svc.toast_requested.connect(func(item: NotificationModel) -> void: toasts.append(item))
	return [svc, toasts]


static func _assignment_new() -> Dictionary:
	return NotificationFixtures.created("assignment_new")


func test_school_work_notifications_never_toast_while_hidden() -> void:
	var r: Array = _service(false)
	var svc: NotificationService = r[0] as NotificationService
	var toasts: Array[NotificationModel] = r[1] as Array[NotificationModel]
	svc.handle_message(NotificationService.MSG_CREATED, _assignment_new())
	var released: Dictionary = NotificationFixtures.created("assignment_new")
	released["kind"] = "assignment_results_released"
	released["message_code"] = "assignment.results_released"
	svc.handle_message(NotificationService.MSG_CREATED, released)
	assert_array(toasts).is_empty()
	# The bell does not count them, the inbox does not list them.
	assert_int(svc.badge).is_equal(0)
	assert_array(svc.visible_items()).is_empty()
	# A friend request still pops and counts.
	svc.handle_message(NotificationService.MSG_CREATED, NotificationFixtures.created("friend_request"))
	assert_int(toasts.size()).is_equal(1)
	assert_int(svc.badge).is_equal(1)
	assert_int(svc.visible_items().size()).is_equal(1)
	# The grouped "Em có N bài nhà trường giao chưa làm" toast of the first refresh never shows.
	var list: Array[MyAssignmentModel] = MyAssignmentModel.list_from(AssignmentFixtures.two()["data"] as Array)
	svc.on_assignments_refreshed(list)
	assert_int(toasts.size()).is_equal(1)


func test_the_unread_page_hides_school_work_from_the_bell() -> void:
	var r: Array = _service(false)
	var svc: NotificationService = r[0] as NotificationService
	var h: AuthHarness = AuthHarness.create()
	svc.api = h.api
	h.http.reply(NotificationFixtures.ROUTE_LIST, 200, NotificationFixtures.sample_page())
	await svc.load_unread()
	# sample_page: 2 unread (a friend request + an assignment_new) → the bell shows 1, the inbox 3 rows.
	assert_int(svc.unread_count).is_equal(2)
	assert_int(svc.badge).is_equal(1)
	for m: NotificationModel in svc.visible_items():
		assert_bool(m.kind in ["assignment_new", "assignment_results_released"]).is_false()
	assert_int(svc.visible_items().size()).is_equal(3)
	h.dispose()


func test_flag_on_keeps_the_f123_behaviour() -> void:
	var r: Array = _service(true)
	var svc: NotificationService = r[0] as NotificationService
	var toasts: Array[NotificationModel] = r[1] as Array[NotificationModel]
	svc.handle_message(NotificationService.MSG_CREATED, _assignment_new())
	assert_int(toasts.size()).is_equal(1)
	assert_int(svc.badge).is_equal(1)
	assert_int(svc.visible_items().size()).is_equal(1)
	var list: Array[MyAssignmentModel] = MyAssignmentModel.list_from(AssignmentFixtures.two()["data"] as Array)
	svc.on_assignments_refreshed(list)
	assert_int(toasts.size()).is_greater_equal(1)


# ---------- AssignmentService (F141-AC-07) + ServiceLocator wiring ----------

func test_no_list_my_assignments_call_while_hidden() -> void:
	var h: AuthHarness = AuthHarness.create()
	await h.sign_in()
	var services: ServiceLocator = ServiceLocator.new(h.api, AppState, h.clock)
	h.http.reply(ROUTE_ASSIGNMENTS, 200, AssignmentFixtures.two())
	AppState.feature_flags = {FLAG: false}
	assert_bool(await services.assignments.refresh()).is_false()
	assert_int(h.http.count(ROUTE_ASSIGNMENTS)).is_equal(0)
	assert_bool(services.notifications.school_assignments_check.call()).is_false()
	AppState.feature_flags = {}
	assert_bool(await services.assignments.refresh()).is_false()
	assert_int(h.http.count(ROUTE_ASSIGNMENTS)).is_equal(0)
	# F141-AC-08: on → the list loads at once (assignments given while it was off included).
	AppState.feature_flags = {FLAG: true}
	assert_bool(services.notifications.school_assignments_check.call()).is_true()
	assert_bool(await services.assignments.refresh()).is_true()
	assert_int(h.http.count(ROUTE_ASSIGNMENTS)).is_equal(1)
	assert_int(AppState.assignments.size()).is_equal(2)
	h.dispose()
