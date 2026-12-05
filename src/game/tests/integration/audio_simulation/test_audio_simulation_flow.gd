extends GdUnitTestSuite
## T040 (TC-AUD-001, TC-SIM-001) + quickstart T051 (scenarios 2, 3, 6, 9, 10, 15): against the backend compose — the
## seeded student (EDUWORLD_IT_STUDENT_USERNAME, default `hs.binh.3a`) starts the seeded listening lesson (no play used
## yet, F066-AC-02), uses its plays (`play_started`) until `AUDIO_PLAY_LIMIT_REACHED` (F066-AC-04), answers and
## submits: the same Idempotency-Key replays the result, another key is `409 ATTEMPT_ALREADY_SUBMITTED` (F066-AC-06);
## then starts the seeded lever simulation (payload: template, seed, goals without their check — F066-AC-10), sends a
## balanced run (verified, goal met — F066-AC-11) and submits (F066-AC-16). One login (with EDUWORLD_IT_SESSION_DIR the stored session is resumed: no password). Skipped unless EDUWORLD_IT_API_BASE_URL is set
## (LiveBackend) and the seed ids are given (EDUWORLD_IT_AUDIO_ACTIVITY_ID, EDUWORLD_IT_SIMULATION_ACTIVITY_ID).

const SKIP_REASON: String = "needs the backend compose with a seeded audio lesson and lever simulation (EDUWORLD_IT_API_BASE_URL, EDUWORLD_IT_AUDIO_ACTIVITY_ID, EDUWORLD_IT_SIMULATION_ACTIVITY_ID)"
const ENV_AUDIO: String = "EDUWORLD_IT_AUDIO_ACTIVITY_ID"
const ENV_SIM: String = "EDUWORLD_IT_SIMULATION_ACTIVITY_ID"
const ANSWER_GAP_SEC: float = 1.1
const ActivityFlow := preload("res://tests/integration/learning/test_activity_flow.gd")


static func _skip() -> bool:
	return LiveBackend.skip() or OS.get_environment(ENV_AUDIO).is_empty() or OS.get_environment(ENV_SIM).is_empty()


func test_student_listens_and_balances_the_lever(do_skip: bool = _skip(), skip_reason: String = SKIP_REASON) -> void:
	var live: LiveBackend = await LiveBackend.sign_in(self, LiveBackend.student_username())
	var service: LearningService = LearningService.new(live.api)
	var audio: AttemptModel = await service.start({"activity_id": OS.get_environment(ENV_AUDIO), "mode": "practice"})
	assert_str(audio.activity_type).is_equal("audio_lesson")
	assert_int(int(audio.render.render_payload.get("plays_used", 0))).is_equal(0)
	var reporter: VideoProgressReporter = VideoProgressReporter.new()
	var max_plays: int = int((audio.render.render_payload.get("interaction", {}) as Dictionary).get("max_plays", 1))
	for i: int in max_plays + 1:
		var r: Dictionary = reporter.paused(0)
		r["play_started"] = true
		var st: Dictionary = await service.report_progress(r)
		if i < max_plays:
			assert_int(int(st.get("plays_used", 0))).is_equal(i + 1)
		else:
			assert_str(service.last_error_code).is_equal(LearningService.CODE_PLAY_LIMIT)
	for item: QuestionRenderModel in audio.items:
		await _pace()
		assert_object(await service.respond(item.position, ActivityFlow.any_answer(item), 1000)).is_not_null()
	var path: String = "%s/%s:submit" % [LearningService.PATH_ATTEMPTS, audio.attempt_id]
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
	var sim: AttemptModel = await service.start({"activity_id": OS.get_environment(ENV_SIM), "mode": "practice"})
	assert_str(sim.activity_type).is_equal("simulation")
	var p: Dictionary = sim.render.render_payload
	assert_str(String(p.get("template_code", ""))).is_not_empty()
	assert_bool(p.has("seed")).is_true()
	assert_array(p.get("goals", []) as Array).is_not_empty()
	for goal: Variant in p.get("goals", []) as Array:
		assert_bool((goal as Dictionary).has("check")).is_false()
	var actions: SimulationActionLog = SimulationActionLog.new(PackedStringArray(["place_mass", "remove_mass", "release"]))
	actions.start()
	actions.record("place_mass", {"mass_index": 0, "side": "left", "slot": 2})
	actions.record("place_mass", {"mass_index": 1, "side": "right", "slot": 4})
	actions.record("release")
	var result: Dictionary = await service.submit_simulation_run(actions.run_input(String(p["template_code"]), int(p["template_version"]),
			int(p["seed"]), p["parameters"] as Dictionary))
	assert_bool(bool(result.get("goal_met", false))).is_true()
	for item: QuestionRenderModel in sim.items:
		await _pace()
		await service.respond(item.position, ActivityFlow.any_answer(item), 1000, {"kind": "simulation_question"})
	assert_object(await service.submit()).is_not_null()
	await live.sign_out()


static func _submit(path: String, key: String) -> ApiRequest:
	var req: ApiRequest = ApiRequest.make_post(path)
	req.idempotency_key = key
	return req


## answer_rate (CONFIG_DEFAULTS: at least 1 s between two answers) — back-to-back answers are 429 RATE_LIMITED.
func _pace() -> void:
	await get_tree().create_timer(ANSWER_GAP_SEC).timeout
