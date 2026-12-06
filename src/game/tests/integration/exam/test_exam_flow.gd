extends GdUnitTestSuite
## T011 (F064-AC-01/02/05/07/09/10/17/18, TC-EXM-002, TC-EXM-003, TC-TEN-001, TC-AUTH-014): against the backend compose
## — `hs.an.3a` opens the graded exam assigned to khối 3 (rules from `getExamSession`), starts it, answers every item with
## a well-formed response of its type (never knowing the key) and submits; its result waits for the window to close
## (`EXAM_RESULTS_NOT_RELEASED`); the practice exam with immediate results shows them after the submit; `hs.chi.3b`
## (left out of the exams) gets `EXAM_NOT_ASSIGNED` (no runner, no attempt); `hs.dung.7a` (other tenant) gets `404` for
## the session and the result of th-demo-a. Skipped unless EDUWORLD_IT_API_BASE_URL is set (LiveBackend). Needs the DEV
## exams of `make seed-content` (seed/assignments/demoa1_g3.dev.json, 5 attempts each). With EDUWORLD_IT_SESSION_DIR
## the three accounts resume a stored session (`LiveBackend.sign_in`).

const SKIP_REASON: String = "needs the backend compose with an open exam for 3A (F041/F042, EDUWORLD_IT_API_BASE_URL)"
const ActivityFlow := preload("res://tests/integration/learning/test_activity_flow.gd")


func test_student_takes_an_assigned_exam_and_others_cannot(
		do_skip: bool = LiveBackend.skip(), skip_reason: String = SKIP_REASON) -> void:
	var live: LiveBackend = await LiveBackend.sign_in(self, "hs.an.3a")
	assert_bool(live.auth.signed_in).is_true()
	var exams: ExamService = ExamService.new(live.api)
	var graded: ExamSessionModel = null
	var practice: ExamSessionModel = null
	for s: ExamSessionModel in await exams.list_sessions():
		print("exam-live: listed %s status=%s release=%s used=%d/%d \"%s\"" % [
				s.exam_session_id, s.status, s.result_release, s.attempts_used, s.max_attempts, s.title])
		if s.status != "open" or s.attempts_used >= s.max_attempts:
			continue
		if s.result_release == "immediate" and practice == null:
			practice = s
		elif s.result_release != "immediate" and graded == null:
			graded = s
	assert_object(graded).override_failure_message("no open graded exam for 3A in the seed").is_not_null()
	# F064-AC-01: the rules screen reads getExamSession.
	var session: ExamSessionModel = await exams.load_session(graded.exam_session_id)
	assert_object(session).is_not_null()
	assert_int(session.duration_for_student()).is_greater(0)
	assert_int(session.question_count).is_greater(0)
	var attempt_id: String = await _take(exams, session.exam_session_id)
	# F064-AC-17: results of an after_close exam wait for the window to close.
	assert_object(await exams.result(attempt_id)).is_null()
	assert_str(exams.last_error_code).is_equal(ExamService.CODE_RESULTS_NOT_RELEASED)
	# F064-AC-18: a practice exam with immediate results shows them right after the submit.
	if practice != null:
		var practice_attempt: String = await _take(ExamService.new(live.api), practice.exam_session_id)
		var shown: ExamResultModel = await _released_result(ExamService.new(live.api), practice_attempt)
		assert_object(shown).override_failure_message("practice result not shown").is_not_null()
		print("exam-live: practice result %s score=%s sections=%d objectives=%d" % [
				practice_attempt, str(shown.score_scaled) if shown.has_scaled else "-", shown.sections.size(), shown.objectives.size()])
	await live.sign_out()
	# F064-AC-09: hs.chi.3b (left out of the exam) cannot start it.
	var other_class: LiveBackend = await LiveBackend.sign_in(self, "hs.chi.3b")
	assert_bool(other_class.auth.signed_in).is_true()
	var refused: ExamService = ExamService.new(other_class.api)
	assert_object(await refused.start(session.exam_session_id)).is_null()
	assert_str(refused.last_error_code).is_equal("EXAM_NOT_ASSIGNED")
	assert_object(refused.attempt).is_null()
	print("exam-live: hs.chi.3b starts %s -> %s" % [session.exam_session_id, refused.last_error_code])
	await other_class.sign_out()
	# F064-AC-10, TC-TEN-001: hs.dung.7a (pgd-demo) gets 404 for the session and the result of th-demo-a.
	var other: LiveBackend = await LiveBackend.sign_in(self, "hs.dung.7a")
	assert_bool(other.auth.signed_in).is_true()
	var intruder: ExamService = ExamService.new(other.api)
	assert_object(await intruder.load_session(session.exam_session_id)).is_null()
	assert_str(intruder.last_error_code).is_equal("NOT_FOUND")
	print("exam-live: hs.dung.7a reads session %s -> %s" % [session.exam_session_id, intruder.last_error_code])
	assert_object(await intruder.result(attempt_id)).is_null()
	assert_bool(intruder.last_error_code in ["NOT_FOUND", "ATTEMPT_NOT_FOUND"]) \
			.override_failure_message(intruder.last_error_code).is_true()
	assert_object(intruder.session).is_null()
	print("exam-live: hs.dung.7a reads result %s -> %s" % [attempt_id, intruder.last_error_code])
	await other.sign_out()


## Starts an exam, answers every item with a well-formed response of its type (never knowing the key) and submits it;
## returns the attempt id. F064-AC-02/05/07.
func _take(exams: ExamService, exam_session_id: String) -> String:
	var attempt: AttemptModel = await exams.start(exam_session_id)
	assert_object(attempt).override_failure_message("start %s" % exams.last_error_code).is_not_null()
	if attempt == null:
		return ""
	assert_int(exams.remaining_ms()).is_greater(0)
	for item: QuestionRenderModel in attempt.items:
		assert_bool(await exams.save_answer(item.position, ActivityFlow.any_answer(item))) \
				.override_failure_message("%s %s" % [item.type, exams.last_error_code]).is_true()
	assert_bool(await exams.submit()).override_failure_message("submit %s" % exams.last_error_code).is_true()
	print("exam-live: took %s attempt=%s items=%d remaining_ms=%d" % [
			exam_session_id, attempt.attempt_id, attempt.items.size(), exams.remaining_ms()])
	return attempt.attempt_id


## The result of an attempt once graded (the grading consumer runs after the submit): a few tries, one second apart.
func _released_result(exams: ExamService, attempt_id: String) -> ExamResultModel:
	for i: int in 10:
		var shown: ExamResultModel = await exams.result(attempt_id)
		if shown != null:
			return shown
		print("exam-live: result %s -> %s" % [attempt_id, exams.last_error_code])
		await get_tree().create_timer(1.0).timeout
	return null
