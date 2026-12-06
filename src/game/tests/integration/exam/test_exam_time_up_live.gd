extends GdUnitTestSuite
## F064 quickstart #8 (F064-AC-12; EXAM_ENGINE §7.2) — against the backend compose: the school admin `ad.truong.a`
## (TEST-ONLY LiveStaff) creates a one-minute exam session (`createExamSession`, `duration_seconds = 60`, only
## `hs.an.3a`, one attempt, results `immediate`) on the blueprint version of a seeded DEV exam; `hs.an.3a` starts it,
## answers one question and lets the time run out: at the server deadline the client locks input and sends its one
## auto-submit (accepted, or `EXAM_TIME_OVER` once the server closed it); the attempt is then closed on the server — the
## result is readable and a new start is refused. Takes about two minutes. Skipped unless EDUWORLD_IT_API_BASE_URL is set
## (LiveBackend); the student resumes a stored session and the staff token is reused (EDUWORLD_IT_SESSION_DIR).

const SKIP_REASON: String = "needs the backend compose with the DEV exam seed (EDUWORLD_IT_API_BASE_URL)"
const ActivityFlow := preload("res://tests/integration/learning/test_activity_flow.gd")
const LiveStaff := preload("res://tests/integration/auth/live_staff.gd")
const STUDENT: String = "hs.an.3a"
const STAFF: String = "ad.truong.a"
const SCHOOL_CODE: String = "DEMOA1"
const DURATION_SEC: int = 60
## Seconds waited after the deadline for the result: exam_offline_sync_grace (30 s) + exam_autosubmit_interval (15 s)
## + grading (CONFIG_DEFAULTS), generous for a dev machine.
const AFTER_DEADLINE_SEC: int = 90


func _sleep(seconds: float) -> void:
	await get_tree().create_timer(seconds).timeout


func test_time_up_locks_and_the_server_closes_the_attempt(timeout: int = 400000,
		do_skip: bool = LiveBackend.skip(), skip_reason: String = SKIP_REASON) -> void:
	var live: LiveBackend = await LiveBackend.sign_in(self, STUDENT)
	assert_bool(live.auth.signed_in).is_true()
	var staff: RefCounted = LiveStaff.new(self)
	staff.tenant_id = String(SessionStore.new(live.storage).load_record().get("tenant_id", ""))
	assert_bool(await staff.sign_in(STAFF, "/catalog/schools?limit=1")).is_true()
	var schools: Variant = await staff.call_api(HTTPClient.METHOD_GET, "/catalog/schools?limit=100&q=" + SCHOOL_CODE)
	var school_id: String = ""
	for s: Variant in DataRead.arr_of(schools as Dictionary if schools is Dictionary else {}, "items"):
		if DataRead.str_of(s as Dictionary, "code") == SCHOOL_CODE:
			school_id = DataRead.str_of(s as Dictionary, "school_id")
	var students: Variant = await staff.call_api(HTTPClient.METHOD_GET,
			"/tenant/schools/%s/grades/3/students?limit=100" % school_id)
	var student_id: String = ""
	for s: Variant in DataRead.arr_of(students as Dictionary if students is Dictionary else {}, "items"):
		if DataRead.str_of(s as Dictionary, "username") == STUDENT:
			student_id = DataRead.str_of(s as Dictionary, "student_id")
	var listed: Variant = await staff.call_api(HTTPClient.METHOD_GET, "/exams/sessions?limit=100")
	var version_id: String = ""
	for s: Variant in DataRead.arr_of(listed as Dictionary if listed is Dictionary else {}, "data"):
		var id: String = DataRead.str_of(s as Dictionary, "assessment_blueprint_version_id")
		if Uuid.is_valid(id) and DataRead.str_of(s as Dictionary, "title").begins_with("[DEV]"):
			version_id = id
			break
	assert_bool(Uuid.is_valid(school_id) and Uuid.is_valid(student_id) and Uuid.is_valid(version_id)) \
			.override_failure_message("school/student/blueprint %d %s" % [staff.last_status, staff.last_code]).is_true()
	var now: int = int(Time.get_unix_time_from_system())
	var created: Variant = await staff.call_api(HTTPClient.METHOD_POST, "/exams/sessions", {
		"title": "[E2E] Hết giờ %s" % Time.get_datetime_string_from_unix_time(now, true),
		"assessment_blueprint_version_id": version_id, "school_id": school_id, "type": "practice_test",
		"targets": [{"target_type": "students", "student_ids": [student_id]}],
		"window_start": Time.get_datetime_string_from_unix_time(now - 60) + "Z",
		"window_end": Time.get_datetime_string_from_unix_time(now + 3600) + "Z",
		"duration_seconds": DURATION_SEC, "max_attempts": 1, "result_release": "immediate", "feedback_timing": "after_close",
	})
	assert_int(staff.last_status).override_failure_message("createExamSession %d %s %s" % [
			staff.last_status, staff.last_code, staff.last_detail]).is_equal(201)
	var session_id: String = DataRead.str_of(created as Dictionary if created is Dictionary else {}, "exam_session_id")
	print("timeup-live: session %s trace=%s" % [session_id, staff.last_trace_id])

	var exams: ExamService = ExamService.new(live.api)
	assert_object(await exams.load_session(session_id)).is_not_null()
	var attempt: AttemptModel = await exams.start(session_id)
	assert_object(attempt).override_failure_message("start %s" % exams.last_error_code).is_not_null()
	if attempt == null:
		await live.sign_out()
		return
	assert_bool(await exams.save_answer(attempt.items[0].position, ActivityFlow.any_answer(attempt.items[0]))).is_true()
	var expired: Array[bool] = []
	exams.time_expired.connect(func() -> void:
		expired.append(true)
		exams.auto_submit())
	print("timeup-live: attempt %s deadline=%s remaining_ms=%d" % [attempt.attempt_id, attempt.deadline_at,
			exams.remaining_ms()])
	for i: int in (DURATION_SEC + 30) * 2:
		exams.tick()
		if exams.submitted or not exams.last_error_code.is_empty() and exams.locked:
			break
		await _sleep(0.5)
	# F064-AC-12: input locked at the deadline, the one auto-submit sent (accepted or refused as time over).
	assert_bool(expired.is_empty()).is_false()
	assert_bool(exams.locked).is_true()
	assert_bool(await exams.save_answer(attempt.items[0].position, ActivityFlow.any_answer(attempt.items[0]))).is_false()
	print("timeup-live: time up locked=%s submitted=%s code=%s" % [exams.locked, exams.submitted, exams.last_error_code])

	# The server closes the attempt (auto-submit job or the client's submit): the result shows, no new attempt.
	await _sleep(float(AFTER_DEADLINE_SEC) / 3.0)
	var reader: ExamService = ExamService.new(live.api)
	var shown: ExamResultModel = null
	for i: int in 12:
		shown = await reader.result(attempt.attempt_id)
		if shown != null:
			break
		print("timeup-live: result -> %s" % reader.last_error_code)
		await _sleep(5.0)
	assert_object(shown).override_failure_message("result %s" % reader.last_error_code).is_not_null()
	var again: ExamService = ExamService.new(live.api)
	assert_object(await again.start(session_id)).is_null()
	assert_str(again.last_error_code).is_equal("EXAM_MAX_ATTEMPTS")
	print("timeup-live: result shown, restart -> %s trace=%s" % [again.last_error_code, again.last_trace_id])
	await live.sign_out()
