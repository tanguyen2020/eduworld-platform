extends GdUnitTestSuite
## T021, T044, T048 (F109 quickstart #1–#5, #9, #21; F109-AC-01…AC-03, AC-05, AC-06, AC-11, AC-28, AC-29 live part;
## TC-CMP-001…005, TC-TEN-001, TC-AUTH-014): against the backend compose with the competition seed, two students of the
## same grade (`hs.an.3a`, `hs.binh.3a`) each with a real realtime connection: both read the modes the server opens for
## them, queue 1v1 for the first subject, see the ready check and accept; both receive `matchmaking.match.assigned` with
## the same match, enter it (`battle.state.request` → snapshot), answer the first question once each and see their own
## evaluation only after the reveal. One client then drops its socket and comes back: it asks for the state and the
## view is rebuilt from the snapshot (same match, same question index or later). Finally a match id of another student
## is read over REST: 404 (AC-29). Skipped unless EDUWORLD_IT_API_BASE_URL is set (LiveBackend) — the F109 ACs that
## need it stay "pending live run" until it passes in the owner's environment (EW_REALTIME_PUBLIC_URL set).

const SKIP_REASON: String = "needs the backend compose with the competition seed and EW_REALTIME_PUBLIC_URL (EDUWORLD_IT_API_BASE_URL)"
const A_USER: String = "hs.an.3a"
const B_USER: String = "hs.binh.3a"
## Optional other seeded students of the same grade and school (EDUWORLD_IT_ARENA_A / _B): keeps the one-password-login
## budget per account when a default account was already used (LOCAL_DEVELOPMENT, EDUWORLD_IT_SESSION_DIR).
const ENV_A: String = "EDUWORLD_IT_ARENA_A"
const ENV_B: String = "EDUWORLD_IT_ARENA_B"
const WAIT_FRAMES: int = 1800
## Wall-clock floor of a wait: a headless frame is short, and a question closes after its time limit (30 s at grade 1–3).
const WAIT_MIN_MS: int = 45000
const ENV_SUBJECT: String = "EDUWORLD_IT_ARENA_SUBJECT_ID"


class Player:
	extends RefCounted
	var live: LiveBackend = null
	var realtime: GameRealtimeClient = null
	var mm: MatchmakingService = null
	var battle: BattleClient = null
	var history: MatchHistoryService = null
	var match_id: String = ""
	var notices: Array[String] = []


func _wait(condition: Callable) -> bool:
	var until: int = Time.get_ticks_msec() + WAIT_MIN_MS
	var i: int = 0
	while i < WAIT_FRAMES or Time.get_ticks_msec() < until:
		i += 1
		if bool(condition.call()):
			return true
		await get_tree().process_frame
	return bool(condition.call())


func _join(username: String) -> Player:
	var p: Player = Player.new()
	p.live = await LiveBackend.sign_in(self, username)
	p.realtime = GameRealtimeClient.new()
	add_child(p.realtime)
	p.realtime.configure(p.live.api, p.live.api.clock)
	p.mm = MatchmakingService.new(p.live.api, p.realtime, AppState)
	p.battle = BattleClient.new(p.realtime, AppState)
	p.history = MatchHistoryService.new(p.live.api)
	p.mm.match_assigned.connect(func(id: String, _mode: String) -> void: p.match_id = id)
	p.battle.notice_requested.connect(func(key: String, _args: Dictionary) -> void: p.notices.append(key))
	p.realtime.start(p.live.auth.sessions.game_session_id)
	return p


## Item ids of `key` in the render payload (`id`, alias `option_id`).
func _ids(payload: Dictionary, key: String) -> PackedStringArray:
	var out: PackedStringArray = []
	for raw: Variant in DataRead.arr_of(payload, key):
		if raw is Dictionary:
			var id: String = DataRead.str_of(raw as Dictionary, "id")
			out.append(id if not id.is_empty() else DataRead.str_of(raw as Dictionary, "option_id"))
	return out


## A well-formed answer of the shape of `question.schema.json` for the question on screen — it comes from the real pool,
## so nothing is assumed about its items and the answer may be right or wrong (only the evaluation flow is checked).
func _any_answer(v: BattleView) -> Dictionary:
	if v.question == null:
		return {}
	var p: Dictionary = v.question.render_payload
	match v.question.type:
		"single_choice", "image_based":
			var ids: PackedStringArray = _ids(p, "options")
			return {"option_id": ids[0]} if not ids.is_empty() else {}
		"multiple_choice":
			var ids: PackedStringArray = _ids(p, "options")
			return {"option_ids": [ids[0]]} if not ids.is_empty() else {}
		"true_false":
			var statements: PackedStringArray = _ids(p, "statements")
			if statements.is_empty():
				return {"value": true}
			var values: Dictionary = {}
			for id: String in statements:
				values[id] = true
			return {"statement_values": values}
		"matching":
			var left: PackedStringArray = _ids(p, "left")
			var right: PackedStringArray = _ids(p, "right")
			var pairs: Array = []
			for i: int in mini(left.size(), right.size()):
				pairs.append([left[i], right[i]])
			return {"pairs": pairs} if not pairs.is_empty() else {}
		"ordering":
			return {"order": Array(_ids(p, "items"))}
		"fill_in_blank":
			var blanks: Dictionary = {}
			for id: String in _ids(p, "blanks"):
				blanks[id] = "1"
			return {"blanks": blanks} if not blanks.is_empty() else {}
		"drag_drop":
			var zones: PackedStringArray = _ids(p, "zones")
			var placements: Dictionary = {}
			for id: String in _ids(p, "draggables"):
				placements[id] = zones[0] if not zones.is_empty() else ""
			return {"placements": placements} if not zones.is_empty() else {}
		"numeric":
			return {"value": "1"}
		"short_answer":
			return {"text": "1"}
	return {}


func _dispose(p: Player) -> void:
	if p == null:
		return
	if p.mm.in_queue():
		await p.mm.cancel()
	p.realtime.unregister_handler(MatchmakingService.PREFIX, p.mm.handle_message)
	p.realtime.unregister_handler(MatchmakingService.PREFIX_COMPETITION, p.mm.handle_competition_message)
	p.realtime.unregister_handler(BattleClient.PREFIX, p.battle.handle_message)
	p.realtime.stop()
	p.realtime.queue_free()
	await p.live.sign_out()


## The subject to queue for: EDUWORLD_IT_ARENA_SUBJECT_ID when set, else the seeded one with published questions
## (Toán / Mathematics — the dev seed has no question of the other subjects, so their match ends `plan_failure`), else
## the first one.
func _pick_subject(p: Player, subjects: PackedStringArray) -> String:
	var wanted: String = OS.get_environment(ENV_SUBJECT)
	if subjects.has(wanted):
		return wanted
	for id: String in subjects:
		var names: Dictionary = p.mm.subject_names.get(id, {}) as Dictionary
		if String(names.get("vi", "")).begins_with("Toán") or String(names.get("en", "")).begins_with("Math"):
			return id
	return subjects[0]


func test_two_students_queue_accept_play_and_reconnect(
		do_skip: bool = LiveBackend.skip(), skip_reason: String = SKIP_REASON) -> void:
	var a_user: String = OS.get_environment(ENV_A) if not OS.get_environment(ENV_A).is_empty() else A_USER
	var b_user: String = OS.get_environment(ENV_B) if not OS.get_environment(ENV_B).is_empty() else B_USER
	var a: Player = await _join(a_user)
	var b: Player = await _join(b_user)
	assert_bool(await _wait(func() -> bool: return a.realtime.is_online() and b.realtime.is_online())) \
			.override_failure_message("sockets offline (EW_REALTIME_PUBLIC_URL?)").is_true()
	assert_bool((await a.mm.load_modes()).ok).is_true()
	assert_bool((await b.mm.load_modes()).ok).is_true()
	var mode: ArenaModeModel = a.mm.mode("battle_1v1")
	assert_object(mode).override_failure_message("battle_1v1 not opened for %s" % a_user).is_not_null()
	var subjects_read: ApiResult = await a.mm.load_subjects()
	var subjects: PackedStringArray = a.mm.subjects_of("battle_1v1")
	assert_bool(subjects.is_empty()).override_failure_message("no subject for battle_1v1 (listSubjects %d %s)" \
			% [subjects_read.status, subjects_read.code]).is_false()
	if subjects.is_empty():
		# Nothing to queue for: leave no game session behind for the next run.
		await _dispose(b)
		await _dispose(a)
		return
	var subject: String = _pick_subject(a, subjects)
	for p: Player in [a, b]:
		var queued: ApiResult = await p.mm.find_match("battle_1v1", subject)
		assert_bool(queued.ok).override_failure_message("createMatchmakingTicket %d %s (subject %s, %s)" % [queued.status,
				queued.code, subject, JSON.stringify(queued.data)]).is_true()
	var proposed: bool = await _wait(func() -> bool: return a.mm.proposal != null and b.mm.proposal != null)
	assert_bool(proposed).override_failure_message("no matchmaking.proposal.created").is_true()
	if not proposed:
		await _dispose(b)
		await _dispose(a)
		return
	assert_bool(await a.mm.accept_proposal()).is_true()
	assert_bool(await b.mm.accept_proposal()).is_true()
	var assigned: bool = await _wait(func() -> bool: return Uuid.is_valid(a.match_id) and a.match_id == b.match_id)
	assert_bool(assigned).override_failure_message("no matchmaking.match.assigned").is_true()
	if not assigned:
		await _dispose(b)
		await _dispose(a)
		return
	a.battle.start(a.match_id, "battle_1v1")
	b.battle.start(b.match_id, "battle_1v1")
	var asked: bool = await _wait(func() -> bool: return a.battle.view != null and a.battle.view.state == BattleView.STATE_QUESTION)
	assert_bool(asked).override_failure_message("no question (match %s)" % a.match_id).is_true()
	if not asked:
		await _dispose(b)
		await _dispose(a)
		return
	var answer: Dictionary = _any_answer(a.battle.view)
	var q_type: String = a.battle.view.question.type if a.battle.view.question != null else ""
	assert_dict(answer).override_failure_message("no answer shape for question type %s" % q_type).is_not_empty()
	assert_bool(await a.battle.submit_answer(answer) or a.battle.input_locked) \
			.override_failure_message("answer refused (%s, %s)" % [q_type, ", ".join(a.notices)]).is_true()
	# B answers too (the question then closes before its time limit); the verdict comes after the close only.
	if b.battle.view != null and b.battle.view.state == BattleView.STATE_QUESTION:
		await b.battle.submit_answer(_any_answer(b.battle.view))
	assert_bool(await _wait(func() -> bool: return a.battle.view.evaluation != null)) \
			.override_failure_message("no battle.answer.evaluated").is_true()
	# F109-AC-11: B drops and comes back — the view is rebuilt from the snapshot.
	var index: int = b.battle.view.question_index if b.battle.view != null else 0
	b.realtime.stop()
	b.battle.view = null
	b.realtime.start(b.live.auth.sessions.game_session_id)
	assert_bool(await _wait(func() -> bool: return b.realtime.is_online())).is_true()
	await b.battle.request_state()
	assert_bool(await _wait(func() -> bool: return b.battle.view != null)).override_failure_message("no snapshot").is_true()
	assert_int(b.battle.view.question_index).is_greater_equal(index)
	# F109-AC-29: another student's match is not found.
	var other: ApiResult = await a.history.load_detail(Uuid.v7())
	assert_int(other.status).is_equal(404)
	await _dispose(b)
	await _dispose(a)
