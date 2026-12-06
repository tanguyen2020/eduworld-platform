extends GdUnitTestSuite
## T026 (F064-AC-20/21/22, TC-LMS-002; F064-AC-20 is now the server `assignment_new` notification of F123) — against the
## backend compose: `hs.an.3a` is in the Hub with a real realtime connection; the first refresh of "Nhà trường giao" in
## the session gives at most one grouped toast (the count of `not_started` work) and an unchanged second refresh gives
## none. Then the school admin `ad.truong.a` (portal login, TEST-ONLY LiveStaff) assigns new work to `hs.an.3a` only
## (target `students`, the activity of a seeded assignment) and publishes it: the client gets `notification.item.created`
## `assignment_new` — one toast and the bell badge + 1 — whose params name the work only (no other student, no score,
## F064-AC-22) and whose action opens the "Nhà trường giao" tab; back in the Hub, the refresh lists the work as
## `not_started` without a second local toast. The assignment is cancelled at the end so the run can be repeated.
## Skipped unless EDUWORLD_IT_API_BASE_URL is set (LiveBackend). With EDUWORLD_IT_SESSION_DIR the student resumes a stored
## session (`LiveBackend.sign_in`); the staff account logs in with its password once per run (EDUWORLD_IT_STAFF_PASSWORD).

const SKIP_REASON: String = "needs the backend compose with the F041 seed (EDUWORLD_IT_API_BASE_URL)"
const LiveStaff := preload("res://tests/integration/auth/live_staff.gd")
const STUDENT: String = "hs.an.3a"
const STAFF: String = "ad.truong.a"
const SCHOOL_CODE: String = "DEMOA1"
## Milliseconds waited for the socket and the notification (F123 SC-001: ≤ 2 s p95; the notification is made by a
## worker consumer after the outbox relay — generous for a dev machine). Time-based: a headless run has no frame cap.
const WAIT_MS: int = 30000


func _wait(condition: Callable) -> bool:
	var until: int = Time.get_ticks_msec() + WAIT_MS
	while Time.get_ticks_msec() < until:
		if bool(condition.call()):
			return true
		await get_tree().create_timer(0.1).timeout
	return bool(condition.call())


func test_new_work_assigned_while_in_the_hub_reaches_the_student(
		do_skip: bool = LiveBackend.skip(), skip_reason: String = SKIP_REASON) -> void:
	var live: LiveBackend = await LiveBackend.sign_in(self, STUDENT)
	assert_bool(live.auth.signed_in).is_true()
	var tenant_id: String = String(SessionStore.new(live.storage).load_record().get("tenant_id", ""))
	assert_bool(Uuid.is_valid(tenant_id)).override_failure_message("no tenant in the session").is_true()
	var realtime: GameRealtimeClient = GameRealtimeClient.new()
	add_child(realtime)
	realtime.configure(live.api, live.api.clock)
	var assignments: AssignmentService = AssignmentService.new(live.api)
	var notes: NotificationService = NotificationService.new(live.api, realtime)
	notes.bind(assignments)
	var toasts: Array[NotificationModel] = []
	notes.toast_requested.connect(func(item: NotificationModel) -> void: toasts.append(item))
	assert_bool((await notes.load_unread()).ok).is_true()
	realtime.start(live.auth.sessions.game_session_id)
	assert_bool(await _wait(func() -> bool: return realtime.is_online())).override_failure_message("socket offline") \
			.is_true()
	# F064-AC-21: entering the Hub — one grouped toast at most, then an unchanged refresh is silent.
	assert_bool(await assignments.refresh()).is_true()
	assert_int(toasts.size()).is_less_equal(1)
	if not toasts.is_empty():
		assert_str(toasts[0].message_code).is_equal(NotificationService.CODE_PENDING)
	print("notice-live: first refresh %d assignments, toasts=%d" % [assignments.count(), toasts.size()])
	toasts.clear()
	assert_bool(await assignments.refresh()).is_true()
	assert_array(toasts).is_empty()
	var before: int = notes.badge

	# ad.truong.a assigns new work to hs.an.3a while the student stays in the Hub.
	var staff: RefCounted = LiveStaff.new(self)
	staff.tenant_id = tenant_id
	assert_bool(await staff.sign_in(STAFF, "/catalog/schools?limit=1")).override_failure_message("staff login %d %s" % [staff.last_status, staff.last_code]) \
			.is_true()
	var schools: Variant = await staff.call_api(HTTPClient.METHOD_GET, "/catalog/schools?limit=100&q=" + SCHOOL_CODE)
	var school_id: String = ""
	for s: Variant in DataRead.arr_of(schools as Dictionary if schools is Dictionary else {}, "items"):
		if DataRead.str_of(s as Dictionary, "code") == SCHOOL_CODE:
			school_id = DataRead.str_of(s as Dictionary, "school_id")
	assert_bool(Uuid.is_valid(school_id)).override_failure_message("school %d %s" % [staff.last_status, staff.last_code]) \
			.is_true()
	var students: Variant = await staff.call_api(HTTPClient.METHOD_GET,
			"/tenant/schools/%s/grades/3/students?limit=100" % school_id)
	var student_id: String = ""
	for s: Variant in DataRead.arr_of(students as Dictionary if students is Dictionary else {}, "items"):
		if DataRead.str_of(s as Dictionary, "username") == STUDENT:
			student_id = DataRead.str_of(s as Dictionary, "student_id")
	assert_bool(Uuid.is_valid(student_id)).override_failure_message("student %d %s" % [staff.last_status, staff.last_code]) \
			.is_true()
	# The new work reuses the activity and subject of an open seeded activity assignment of the grade (LMS list).
	var listed_by_staff: Variant = await staff.call_api(HTTPClient.METHOD_GET,
			"/lms/assignments?school_id=%s&grade_level=3&limit=100" % school_id)
	var content_id: String = ""
	var subject_id: String = ""
	for a: Variant in DataRead.arr_of(listed_by_staff as Dictionary if listed_by_staff is Dictionary else {}, "data"):
		var ref: Dictionary = DataRead.dict_of(a as Dictionary, "content_ref")
		if DataRead.str_of(ref, "content_type") == "activity" and DataRead.str_of(a as Dictionary, "status") == "open":
			content_id = DataRead.str_of(ref, "content_id")
			subject_id = DataRead.str_of(a as Dictionary, "subject_id")
			break
	assert_bool(Uuid.is_valid(content_id) and Uuid.is_valid(subject_id)).override_failure_message(
			"no open seeded activity assignment %d %s" % [staff.last_status, staff.last_code]).is_true()
	var now: int = int(Time.get_unix_time_from_system())
	var title: String = "[E2E] T026 Bài mới %s" % Time.get_datetime_string_from_unix_time(now, true)
	var created: Variant = await staff.call_api(HTTPClient.METHOD_POST, "/lms/assignments", {
		"title": title, "school_id": school_id, "subject_id": subject_id, "mode": "practice",
		"content_ref": {"content_type": "activity", "content_id": content_id},
		"targets": [{"target_type": "students", "student_ids": [student_id]}],
		"open_at": Time.get_datetime_string_from_unix_time(now - 60) + "Z",
		"due_at": Time.get_datetime_string_from_unix_time(now + 86400) + "Z", "max_attempts": 1,
	})
	assert_int(staff.last_status).override_failure_message("createAssignment %d %s %s" % [staff.last_status, staff.last_code, staff.last_detail]) \
			.is_equal(201)
	var assignment_id: String = DataRead.str_of(created as Dictionary if created is Dictionary else {}, "assignment_id")
	print("notice-live: created %s trace=%s" % [assignment_id, staff.last_trace_id])
	await staff.call_api(HTTPClient.METHOD_POST, "/lms/assignments/%s:publish" % assignment_id, null, true,
			{"If-Match": staff.last_etag})
	assert_int(staff.last_status).override_failure_message("publishAssignment %d %s %s" % [staff.last_status, staff.last_code, staff.last_detail]) \
			.is_equal(200)
	print("notice-live: published %s trace=%s" % [assignment_id, staff.last_trace_id])

	# F064-AC-20 (F123): the server notification reaches the Hub — one toast, the badge + 1, the work's title only.
	var arrived: bool = await _wait(func() -> bool:
		return toasts.any(func(n: NotificationModel) -> bool: return n.kind == "assignment_new" and n.ref_id == assignment_id))
	if not arrived:
		await notes.load_unread()
		var listed_unread: bool = notes.items.any(func(n: NotificationModel) -> bool: return n.ref_id == assignment_id)
		print("notice-live: no realtime push; listNotifications has it: %s" % listed_unread)
		await notes.refresh_inbox()
		var kinds: Dictionary = {}
		for n: NotificationModel in notes.items:
			kinds[n.kind] = int(kinds.get(n.kind, 0)) + 1
		print("notice-live: inbox kinds %s (unread %d)" % [kinds, notes.unread_count])
	assert_bool(arrived).override_failure_message("no assignment_new notification").is_true()
	if arrived:
		var item: NotificationModel = toasts.filter(func(n: NotificationModel) -> bool: return n.ref_id == assignment_id)[0]
		print("notice-live: toast kind=%s code=%s params=%s action=%s" % [item.kind, item.message_code, item.params.keys(),
				item.action_kind])
		assert_str(item.action_kind).is_equal(NotificationService.ACTION_OPEN_ASSIGNMENT)
		assert_array(item.params.keys()).contains_exactly(["title"])
		assert_str(String(item.params["title"])).is_equal(title)
		assert_str(String(notes.target_screen(item))).is_equal("quest_journal")
		assert_int(notes.badge).is_equal(before + 1)
	# Back in the Hub: the work is listed `not_started`; no second local toast.
	toasts.clear()
	assert_bool(await assignments.refresh()).is_true()
	var listed: Array = assignments.assignments.filter(
			func(a: MyAssignmentModel) -> bool: return a.assignment_id == assignment_id)
	assert_int(listed.size()).is_equal(1)
	if not listed.is_empty():
		assert_str((listed[0] as MyAssignmentModel).status).is_equal("not_started")
	assert_array(toasts).is_empty()

	# Clean-up: the E2E assignment is cancelled (no submission yet) and its notification marked read.
	await staff.call_api(HTTPClient.METHOD_POST, "/lms/assignments/%s:cancel" % assignment_id,
			{"reason": "E2E T026 dọn dẹp"})
	assert_int(staff.last_status).override_failure_message("cancelAssignment %d %s" % [staff.last_status, staff.last_code]) \
			.is_equal(200)
	print("notice-live: cancelled %s trace=%s" % [assignment_id, staff.last_trace_id])
	var seen: Array[NotificationModel] = []
	for n: NotificationModel in notes.items:
		if n.ref_id == assignment_id:
			seen.append(n)
	notes.mark_seen(seen)
	realtime.unregister_handler(NotificationService.PREFIX, notes.handle_message)
	realtime.stop()
	realtime.queue_free()
	await live.sign_out()
