extends GdUnitTestSuite
## T030 (TC-VID-001/003/004) + quickstart T041 (scenarios 3, 6–11): against the backend compose — the seeded student
## (EDUWORLD_IT_STUDENT_USERNAME, default `hs.binh.3a`) starts the seeded video lesson, sends plausible heartbeats; at
## the first accepted heartbeat a position past the watched edge is refused (`VIDEO_SEEK_NOT_ALLOWED`, F065-AC-06) and a
## new start resumes the same attempt at the saved position (F065-AC-12); after watching to the end a submit without
## the required cue at 01:30 is refused (`CUE_ANSWER_REQUIRED`, F065-AC-10); the cue is answered (`cue_answer`,
## F065-AC-08) and the attempt submitted: the same Idempotency-Key replays the result, another key is
## `409 ATTEMPT_ALREADY_SUBMITTED` (F065-AC-11). One login. Skipped unless EDUWORLD_IT_API_BASE_URL is set
## (LiveBackend). The seed needs a published `video_lesson` with a ready Theora variant (F027) — set
## EDUWORLD_IT_VIDEO_ACTIVITY_ID to its id.

const SKIP_REASON: String = "needs the backend compose with a seeded video lesson (EDUWORLD_IT_API_BASE_URL, EDUWORLD_IT_VIDEO_ACTIVITY_ID)"
const ENV_ACTIVITY: String = "EDUWORLD_IT_VIDEO_ACTIVITY_ID"
const CODE_CUE_REQUIRED: String = "CUE_ANSWER_REQUIRED"
const ActivityFlow := preload("res://tests/integration/learning/test_activity_flow.gd")


static func _skip() -> bool:
	return LiveBackend.skip() or OS.get_environment(ENV_ACTIVITY).is_empty()


func test_student_watches_answers_the_cue_and_completes(do_skip: bool = _skip(), skip_reason: String = SKIP_REASON) -> void:
	var live: LiveBackend = LiveBackend.create(self, Uuid.v4())
	await live.auth.login(LiveBackend.student_username(), LiveBackend.student_password())
	var service: LearningService = LearningService.new(live.api)
	var args: Dictionary = {"activity_id": OS.get_environment(ENV_ACTIVITY), "mode": "practice"}
	var attempt: AttemptModel = await service.start(args)
	assert_object(attempt).is_not_null()
	assert_str(attempt.activity_type).is_equal("video_lesson")
	var reporter: VideoProgressReporter = VideoProgressReporter.new()
	reporter.started(0)
	var duration: int = int(attempt.render.render_payload.get("duration_ms", 0))
	assert_int(duration).is_greater(0)
	var checked_resume: bool = false
	var pos: int = 0
	while pos < duration:
		await get_tree().create_timer(1.0).timeout
		pos = mini(pos + 1000, duration)
		var report: Dictionary = reporter.advanced(pos, 1.0)
		if report.is_empty():
			continue
		assert_dict(await service.report_progress(report)).is_not_empty()
		if checked_resume:
			continue
		checked_resume = true
		# F065-AC-06 (quickstart 6): a position past the accepted watched edge is refused and nothing changes.
		var jump: Dictionary = {"client_seq": reporter.last_seq + 1, "position_ms": duration,
				"watched_ranges": reporter.ranges.to_payload(), "playback_rate": 1.0}
		assert_dict(await service.report_progress(jump)).is_empty()
		assert_str(service.last_error_code).is_equal(LearningService.CODE_SEEK_NOT_ALLOWED)
		# F065-AC-12 (quickstart 8): starting again resumes the same attempt at the saved position.
		var resumed: AttemptModel = await service.start(args)
		assert_object(resumed).is_not_null()
		assert_str(resumed.attempt_id).is_equal(attempt.attempt_id)
		assert_int(resumed.resume_position_ms).is_equal(pos)
	assert_bool(checked_resume).is_true()
	await service.report_progress(reporter.paused(duration))
	# F065-AC-10 (quickstart 9): the required cue is not answered yet.
	assert_object(await service.submit()).is_null()
	assert_str(service.last_error_code).is_equal(CODE_CUE_REQUIRED)
	for cue: Variant in attempt.render.render_payload.get("cues", []) as Array:
		var item: QuestionRenderModel = attempt.item_at(int((cue as Dictionary)["position"]))
		var result: ResponseResultModel = await service.respond(item.position, ActivityFlow.any_answer(item), 1000,
				{"kind": "cue_answer", "cue_id": String((cue as Dictionary)["cue_id"])})
		assert_object(result).is_not_null()
	# F065-AC-11 (quickstart 10, 11): submit; the same key replays the result, another key is 409.
	var path: String = "%s/%s:submit" % [LearningService.PATH_ATTEMPTS, attempt.attempt_id]
	var key: String = Uuid.v7()
	var first: ApiResult = await live.api.send(_submit(path, key))
	assert_bool(first.ok).is_true()
	assert_bool(String(first.body().get("status", "")) in ["submitted", "graded"]).is_true()
	var replay: ApiResult = await live.api.send(_submit(path, key))
	assert_bool(replay.ok).is_true()
	assert_str(String(replay.body().get("status", ""))).is_equal(String(first.body().get("status", "")))
	var other: ApiResult = await live.api.send(_submit(path, Uuid.v7()))
	assert_int(other.status).is_equal(409)
	assert_str(other.code).is_equal(LearningService.CODE_ALREADY_SUBMITTED)
	await live.auth.logout()
	live.dispose()


static func _submit(path: String, key: String) -> ApiRequest:
	var req: ApiRequest = ApiRequest.make_post(path)
	req.idempotency_key = key
	return req
