extends GdUnitTestSuite
## F062-AC-07..F062-AC-12 UI part (FR-LMS-006, STUDENT_GAME_UX_CORE S05, TC-LMS-002, TC-I18N-007, TC-ACT-004;
## T015, T016): the "Nhà trường giao" tab refreshes on open, shows title (verbatim), due date in the UI locale and
## status (icon + text) for each assignment in a virtualised list (≤ 12 row nodes); "Bắt đầu" emits `activity_host` /
## `exam_lobby` with the right arguments; a kind without a screen shows `ui.activity_player.update_required` and queues
## `client_unsupported_assignment_kind`; no other student's data, no score, no teacher comment; errors show "Thử lại"
## and keep the previous list.

const JOURNAL: String = "res://scenes/quest/QuestJournal.tscn"
const ROUTE: String = "GET /learning/my-assignments"

var h: AuthHarness = null
var _services: ServiceLocator = null
var _locale: String = ""
var _intents: Array[Array] = []


## F141: the flags before the test (school work is shown in the game for these F062/F064/F123 tests).
var _f141_flags: Dictionary = {}


func before_test() -> void:
	_f141_flags = AppState.feature_flags
	_locale = String(Settings.locale)
	Settings.set_locale("vi-VN", false)
	_services = AppState.services
	h = AuthHarness.create()
	await h.sign_in()
	AppState.services = ServiceLocator.new(h.api, AppState, h.clock)
	_intents.clear()
	EventBus.ui_requested.connect(_on_ui_requested)
	AssignmentFixtures.show_in_game()


func after_test() -> void:
	EventBus.ui_requested.disconnect(_on_ui_requested)
	h.dispose()
	AppState.services = _services
	Settings.set_locale(_locale, false)
	AppState.feature_flags = _f141_flags


func _on_ui_requested(screen_id: StringName, args: Dictionary) -> void:
	_intents.append([screen_id, args])


func _open(body: Dictionary) -> Array:
	h.http.reply(ROUTE, 200, body)
	var runner: GdUnitSceneRunner = scene_runner(JOURNAL)
	await runner.simulate_frames(1)
	var journal: Control = runner.scene() as Control
	journal.call("open", {"tab": "assigned"})
	await runner.simulate_frames(6)
	return [runner, journal]


func _rows(journal: Control) -> Array[Control]:
	var out: Array[Control] = []
	for row: Control in journal.get("rows") as Array[Control]:
		if row.visible:
			out.append(row)
	return out


func _row_for(journal: Control, title: String) -> Control:
	for row: Control in _rows(journal):
		if (row.find_child("Title", true, false) as Label).text == title:
			return row
	return null


func _press_start(row: Control) -> void:
	(row.find_child("Start", true, false) as Button).pressed.emit()


func test_opening_refreshes_and_rows_show_title_due_and_status() -> void:
	var r: Array = await _open(AssignmentFixtures.all_statuses())
	var runner: GdUnitSceneRunner = r[0] as GdUnitSceneRunner
	var journal: Control = r[1] as Control
	assert_int(h.http.count(ROUTE)).is_equal(1)
	var rows: Array[Control] = _rows(journal)
	assert_int(rows.size()).is_equal(MyAssignmentModel.STATUSES.size())
	var seen_status: Array[String] = []
	for row: Control in rows:
		var model: MyAssignmentModel = row.get("assignment") as MyAssignmentModel
		var title: Label = row.find_child("Title", true, false) as Label
		assert_str(title.text).is_equal(model.title)
		assert_int(title.auto_translate_mode).is_equal(Node.AUTO_TRANSLATE_MODE_DISABLED)
		assert_object((row.find_child("StatusIcon", true, false) as TextureRect).texture).is_not_null()
		var status: String = (row.find_child("Status", true, false) as Label).text
		assert_bool(status.is_empty() or status.begins_with("ui.")).is_false()
		seen_status.append(status)
		assert_str((row.find_child("Due", true, false) as Label).text).is_equal(_due_of(model))
	assert_int(seen_status.size()).is_equal(6)
	assert_bool((journal.find_child("StateLabel", true, false) as Label).visible).is_false()
	# Locale change: UI strings follow, titles stay verbatim.
	var due_vi: String = (rows[0].find_child("Due", true, false) as Label).text
	Settings.set_locale("en-US", false)
	await runner.simulate_frames(1)
	assert_str((rows[0].find_child("Due", true, false) as Label).text).is_not_equal(due_vi)
	assert_str((rows[0].find_child("Title", true, false) as Label).text).is_equal("Bài 1")


static func _due_of(model: MyAssignmentModel) -> String:
	var script: GDScript = load("res://scenes/quest/assignment_row.gd") as GDScript
	return String(script.call("due_text", model))


func test_long_lists_are_virtualised() -> void:
	var r: Array = await _open(AssignmentFixtures.many(100))
	var runner: GdUnitSceneRunner = r[0] as GdUnitSceneRunner
	var journal: Control = r[1] as Control
	assert_int((journal.get("rows") as Array).size()).is_less_equal(12)
	assert_int(AppState.assignments.size()).is_equal(100)
	var scroll: ScrollContainer = journal.find_child("List", true, false) as ScrollContainer
	scroll.scroll_vertical = int((journal.find_child("Content", true, false) as Control).custom_minimum_size.y)
	await runner.simulate_frames(3)
	assert_object(_row_for(journal, "Bài 100")).is_not_null()
	assert_int((journal.get("rows") as Array).size()).is_less_equal(12)


func test_start_activity_and_assessment_emit_the_right_intents() -> void:
	var r: Array = await _open(AssignmentFixtures.two())
	var journal: Control = r[1] as Control
	var data: Array = AssignmentFixtures.two()["data"] as Array
	var activity: Dictionary = data[0] as Dictionary
	var exam: Dictionary = data[1] as Dictionary
	_press_start(_row_for(journal, String(activity["title"])))
	_press_start(_row_for(journal, String(exam["title"])))
	assert_int(_intents.size()).is_equal(2)
	assert_str(String(_intents[0][0])).is_equal("activity_host")
	assert_dict(_intents[0][1] as Dictionary).is_equal({
		"activity_id": activity["content_ref"], "mode": "assignment", "context_type": "assignment",
		"context_id": activity["assignment_id"],
	})
	assert_str(String(_intents[1][0])).is_equal("exam_lobby")
	assert_dict(_intents[1][1] as Dictionary).is_equal({
		"exam_session_id": exam["exam_session_id"], "assignment_id": exam["assignment_id"],
	})


func test_question_set_opens_the_activity_host_with_the_set_id() -> void:
	# OQ F062-2 (T037): `question_set` is no longer "update required" — ActivityHost (F063) starts an ad-hoc attempt.
	var body: Dictionary = AssignmentFixtures.question_set()
	var item: Dictionary = (body["data"] as Array)[0] as Dictionary
	var r: Array = await _open(body)
	var journal: Control = r[1] as Control
	_press_start(_row_for(journal, String(item["title"])))
	assert_int(_intents.size()).is_equal(1)
	assert_str(String(_intents[0][0])).is_equal("activity_host")
	assert_dict(_intents[0][1] as Dictionary).is_equal({
		"question_set_id": item["content_ref"], "mode": "assignment", "context_type": "assignment",
		"context_id": item["assignment_id"],
	})
	assert_bool((journal.find_child("Notice", true, false) as Control).visible).is_false()
	assert_int(AppState.services.telemetry.queue.size()).is_equal(0)
	# The intent is exactly what LearningService turns into `startAdHocAttempt` (source.kind = question_set).
	var request: ApiRequest = LearningService.start_request(_intents[0][1] as Dictionary)
	assert_str(request.path).is_equal(LearningService.PATH_ATTEMPTS)
	assert_dict(request.body as Dictionary).is_equal({
		"mode": "assignment", "context_type": "assignment", "context_id": item["assignment_id"],
		"source": {"kind": "question_set", "question_set_id": item["content_ref"]},
	})


func test_row_shows_the_subject_name_only_when_the_server_sends_it() -> void:
	# OQ F062-1 (T036): the subject comes from `MyAssignment.subject_name` (no catalogue lookup in the client).
	var r: Array = await _open(AssignmentFixtures.subjects())
	var runner: GdUnitSceneRunner = r[0] as GdUnitSceneRunner
	var journal: Control = r[1] as Control
	var named: Label = _row_for(journal, "Bài 1").find_child("Subject", true, false) as Label
	var unnamed: Label = _row_for(journal, "Bài 2").find_child("Subject", true, false) as Label
	var vi_only: Label = _row_for(journal, "Bài 3").find_child("Subject", true, false) as Label
	assert_bool(named.visible).is_true()
	assert_str(named.text).is_equal("Toán")
	assert_int(named.auto_translate_mode).is_equal(Node.AUTO_TRANSLATE_MODE_DISABLED)
	assert_bool(unnamed.visible).is_false()
	assert_str(unnamed.text).is_empty()
	assert_str(vi_only.text).is_equal("Tiếng Việt")
	# Locale change picks the other language; a name without that language falls back to the one sent.
	Settings.set_locale("en-US", false)
	await runner.simulate_frames(1)
	assert_str(named.text).is_equal("Mathematics")
	assert_str(vi_only.text).is_equal("Tiếng Việt")
	assert_bool(unnamed.visible).is_false()


func test_kind_without_screen_shows_update_required_and_telemetry() -> void:
	var r: Array = await _open(AssignmentFixtures.unsupported_kinds())
	var journal: Control = r[1] as Control
	var telemetry: TelemetryService = AppState.services.telemetry
	for title: String in ["Bài 2", "Bài 3", "Bài 4"]:
		_press_start(_row_for(journal, title))
	assert_array(_intents).is_empty()
	var notice: Control = journal.find_child("Notice", true, false) as Control
	assert_bool(notice.visible).is_true()
	assert_str((notice.find_child("Body", true, false) as Label).text).is_equal(tr("ui.activity_player.update_required"))
	assert_int(telemetry.queue.size()).is_equal(3)
	for event: Dictionary in telemetry.queue:
		assert_str(String(event["type"])).is_equal("client_error")
		assert_str(String(event["error_code"])).is_equal("client_unsupported_assignment_kind")
	# An unknown status is shown as "not supported", never as a raw value.
	var status: String = (_row_for(journal, "Bài 4").find_child("Status", true, false) as Label).text
	assert_str(status).is_equal(tr("ui.quest.status.unsupported"))


func test_no_other_student_data_score_or_teacher_comment() -> void:
	var body: Dictionary = AssignmentFixtures.two()
	for item: Dictionary in body["data"] as Array:
		item["score"] = 9.5
		item["student_name"] = "Nguyen Van Khac"
		item["teacher_comment"] = "Nhan xet giao vien"
		item["classmates"] = [{"nickname": "BanKhac", "score": 10}]
	var r: Array = await _open(body)
	var journal: Control = r[1] as Control
	var texts: PackedStringArray = []
	for node: Node in journal.find_children("*", "Label", true, false):
		texts.append((node as Label).text)
	var all: String = "\n".join(texts)
	for forbidden: String in ["9.5", "9,5", "Nguyen Van Khac", "Nhan xet", "BanKhac"]:
		assert_str(all).override_failure_message(forbidden).not_contains(forbidden)
	var props: PackedStringArray = []
	for p: Dictionary in MyAssignmentModel.new().get_property_list():
		props.append(String(p["name"]))
	for field: String in ["score", "student_name", "teacher_comment", "classmates", "display_name"]:
		assert_bool(field in props).override_failure_message(field).is_false()


func test_error_shows_retry_and_keeps_the_previous_list() -> void:
	var r: Array = await _open(AssignmentFixtures.two())
	var runner: GdUnitSceneRunner = r[0] as GdUnitSceneRunner
	var journal: Control = r[1] as Control
	var retry: Button = journal.find_child("Retry", true, false) as Button
	assert_bool(retry.visible).is_false()
	h.http.reply(ROUTE, 503, AuthHarness.problem(503, "UNAVAILABLE"))
	journal.call("refresh")
	await runner.simulate_frames(12)
	assert_bool(retry.visible).is_true()
	assert_str((journal.find_child("StateLabel", true, false) as Label).text).is_equal(tr("ui.quest.load_failed"))
	assert_int(_rows(journal).size()).is_equal(2)
	h.http.reply(ROUTE, 200, AssignmentFixtures.two())
	retry.pressed.emit()
	await runner.simulate_frames(6)
	assert_bool(retry.visible).is_false()


func test_empty_list_shows_the_empty_state() -> void:
	var r: Array = await _open(AssignmentFixtures.empty())
	var journal: Control = r[1] as Control
	# F135-AC-28: the empty state is Mây with an invitation to explore (STUDENT_GAME_UX §7), not a bare line.
	var coach: Control = journal.find_child("EmptyCoach", true, false) as Control
	assert_bool(coach.visible).is_true()
	assert_str(tr((coach.find_child("EmptyLine", true, false) as Label).text)).is_equal(tr("ui.quest.empty_explore"))
	assert_bool((journal.find_child("StateLabel", true, false) as Label).visible).is_false()
	assert_int(_rows(journal).size()).is_equal(0)
