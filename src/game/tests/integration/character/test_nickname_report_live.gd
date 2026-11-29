extends GdUnitTestSuite
## F136 T042 (quickstart §2 step 12, live helper of step 13; F136-AC-17 against the real backend): a student reports the
## nickname of a schoolmate ("Tên không phù hợp", `context.reported_field = nickname`) → `201`; the server opens the
## case the Safety Team then acts on (step 13: `nickname_reset` by `safety_moderator`). Skipped unless
## EDUWORLD_IT_NICKNAME_REPORTER (the reporting student) and EDUWORLD_IT_NICKNAME_REPORT_TARGET_ID (the reported
## student's user id, same school) are set (and EDUWORLD_IT_API_BASE_URL, LiveBackend). `LiveBackend.sign_in` resumes
## the stored session of EDUWORLD_IT_SESSION_DIR when there is one (no password).

const SKIP_REASON: String = "needs the backend compose, EDUWORLD_IT_NICKNAME_REPORTER and EDUWORLD_IT_NICKNAME_REPORT_TARGET_ID"
const ENV_REPORTER: String = "EDUWORLD_IT_NICKNAME_REPORTER"
const ENV_TARGET: String = "EDUWORLD_IT_NICKNAME_REPORT_TARGET_ID"


static func _skip() -> bool:
	return LiveBackend.skip() or OS.get_environment(ENV_REPORTER).is_empty() or OS.get_environment(ENV_TARGET).is_empty()


func test_a_student_reports_a_schoolmate_nickname(do_skip: bool = _skip(), skip_reason: String = SKIP_REASON) -> void:
	var live: LiveBackend = await LiveBackend.sign_in(self, OS.get_environment(ENV_REPORTER))
	assert_bool(live.auth.signed_in).override_failure_message("not signed in").is_true()
	var reports: ReportService = ReportService.new(live.api)
	var result: ApiResult = await reports.report_nickname(OS.get_environment(ENV_TARGET))
	assert_int(result.status).override_failure_message("createReport %d %s" % [result.status, result.code]).is_equal(201)
	await live.sign_out()
