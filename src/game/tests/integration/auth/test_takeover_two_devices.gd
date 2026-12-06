extends GdUnitTestSuite
## T035 (TC-AUTH-015, TC-AUTH-016, SC-004): two clients with different `device_id` and the same student against the
## backend compose — B gets `409` → takeover without the password → A is told it was replaced within one heartbeat.
## Skipped unless EDUWORLD_IT_API_BASE_URL is set (see LiveBackend).

const SKIP_REASON: String = "needs the backend compose (EDUWORLD_IT_API_BASE_URL)"
## Cap of the wait for A's REPLACED_NOTICE (heartbeat 2 s; the former fixed wait).
const REPLACED_WITHIN_MS: int = 5000


func test_takeover_between_two_devices(do_skip: bool = LiveBackend.skip(), skip_reason: String = SKIP_REASON) -> void:
	var a: LiveBackend = LiveBackend.create(self, Uuid.v4())
	var b: LiveBackend = LiveBackend.create(self, Uuid.v4())
	a.auth.sessions.heartbeat_interval_sec = 2.0
	await a.auth.login("hs.an.3a", LiveBackend.student_password())
	assert_int(a.last_state()).is_equal(GameStateMachine.State.IN_WORLD)
	await b.auth.login("hs.an.3a", LiveBackend.student_password())
	assert_int(b.last_state()).is_equal(GameStateMachine.State.TAKEOVER_CONFIRM)
	assert_bool(b.auth.holds_password()).is_false()
	await b.auth.confirm_takeover()
	assert_int(b.last_state()).is_equal(GameStateMachine.State.IN_WORLD)
	# A learns it was replaced on its next heartbeat (2 s): wait for that state on the wall clock, capped where the former
	# fixed wait ended, instead of a frame-delta timer.
	await AwaitUntil.wall(func() -> bool: return a.last_state() == GameStateMachine.State.REPLACED_NOTICE, REPLACED_WITHIN_MS)
	assert_int(a.last_state()).is_equal(GameStateMachine.State.REPLACED_NOTICE)
	await b.auth.logout()
	a.dispose()
	b.dispose()
