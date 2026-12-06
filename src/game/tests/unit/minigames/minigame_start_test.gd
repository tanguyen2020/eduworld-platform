extends GdUnitTestSuite
## F073 / F071 kịch bản 13 trên stack (2026-12-06): `startMiniGame` returns the attempt without its questions — the
## contract says the client reads them from `GET /learning/activity-attempts/{attempt_id}` (render payload, no answer
## key). Without that read the host had 0 items and submitted an empty play at once ("Kết thúc trò chơi, 0 điểm").

var h: AuthHarness = null
var service: LearningService = null


func before_test() -> void:
	h = AuthHarness.create()
	await h.sign_in()
	service = LearningService.new(h.api, null, h.clock)


func after_test() -> void:
	h.dispose()


func _session_without_items(type: String) -> Dictionary:
	var s: Dictionary = MiniGameFixtures.session(type)
	var a: Dictionary = (s["attempt"] as Dictionary).duplicate(true)
	a.erase("items")
	a.erase("render")
	s["attempt"] = a
	return s


func test_start_reads_the_questions_of_the_attempt() -> void:
	h.http.reply(MiniGameFixtures.ROUTE_START, 201, _session_without_items("matching"))
	h.http.reply(MiniGameFixtures.ROUTE_GET, 200, MiniGameFixtures.attempt("matching"))
	var s: MiniGameSessionModel = await service.start_minigame(MiniGameFixtures.CONFIG_ID)
	assert_object(s).is_not_null()
	var expected: int = MiniGameFixtures.model("matching").items().size()
	assert_int(expected).is_greater(0)
	assert_int(s.items().size()).is_equal(expected)
	assert_str(h.http.last(MiniGameFixtures.ROUTE_GET).path).is_equal(
			"/learning/activity-attempts/%s" % MiniGameFixtures.attempt_id("matching"))
	assert_str(service.attempt.attempt_id).is_equal(MiniGameFixtures.attempt_id("matching"))
	assert_str(s.minigame_type).is_equal("matching")


func test_start_with_questions_does_not_read_again() -> void:
	h.http.reply(MiniGameFixtures.ROUTE_START, 201, MiniGameFixtures.session("matching"))
	var s: MiniGameSessionModel = await service.start_minigame(MiniGameFixtures.CONFIG_ID)
	assert_int(s.items().size()).is_greater(0)
	assert_object(h.http.last(MiniGameFixtures.ROUTE_GET)).is_null()


func test_failed_read_of_the_questions_is_an_error_not_an_empty_play() -> void:
	h.http.reply(MiniGameFixtures.ROUTE_START, 201, _session_without_items("matching"))
	h.http.reply(MiniGameFixtures.ROUTE_GET, 503, {"code": "SERVICE_UNAVAILABLE"})
	assert_object(await service.start_minigame(MiniGameFixtures.CONFIG_ID)).is_null()
