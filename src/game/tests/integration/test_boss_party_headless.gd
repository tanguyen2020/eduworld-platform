extends GdUnitTestSuite
## T035 live part, boss (F110-AC-02, AC-03, AC-04, AC-06, AC-10; quickstart #2–#4, #8; TC-CHL-004, TC-PTY-007): against
## the backend compose with the game seed (a grade-3 boss with a `party` phase), two friends of one school each with a
## real realtime connection: A makes a party with B, picks the boss every member is eligible for, both get ready and A
## starts; both receive `party.session.started` (`room_type = boss`) with the same encounter and enter it
## (`getBossEncounter` + `boss.encounter.ready`). Each gets their OWN question (never the other's, no answer key in it,
## R6); A answers like a player (after the rapid-guess time; graded by the server, R5) until one answer counts — only a
## counted correct answer moves the shared state, a wrong one is never shown to others (F110-AC-06) — and both see the
## encounter move to a newer state (energy / progress from the server) within a few seconds; then B leaves (`leaveBossEncounter` → back to the lobby) while A
## stays, and A leaves and disbands so the run can be repeated. Skipped unless EDUWORLD_IT_API_BASE_URL is set
## (LiveBackend; with EDUWORLD_IT_SESSION_DIR the stored sessions are resumed). EDUWORLD_IT_PARTY_A / _B (optional)
## pick two friends (defaults `hs.an.3a`, `hs.binh.3a`; e.g. `hs.chi.3b` + `hs.binh.3a` after the F119 run).

const ActivityFlow := preload("res://tests/integration/learning/test_activity_flow.gd")
const SKIP_REASON: String = "needs the backend compose with the game seed and EW_REALTIME_PUBLIC_URL (EDUWORLD_IT_API_BASE_URL)"
const ENV_A: String = "EDUWORLD_IT_PARTY_A"
const ENV_B: String = "EDUWORLD_IT_PARTY_B"
const WAIT_SEC: float = 20.0
## Longer than the largest rapid_guess_min_response_ms of g1_3 (4 s × 1.5, CONFIG_DEFAULTS): a faster answer is never counted.
const THINK_SEC: float = 6.5
const MAX_TRIES: int = 12
const KEY_FIELDS: Array[String] = ["answer_key", "correct_option_id", "correct_option_ids", "feedback", "scoring_rule"]


class Player:
	extends RefCounted
	var live: LiveBackend = null
	var realtime: GameRealtimeClient = null
	var party: PartyService = null
	var boss: BossClient = null
	var student_id: String = ""
	var exits: Array[String] = []


static func _user(env: String, fallback: String) -> String:
	var v: String = OS.get_environment(env)
	return v if not v.is_empty() else fallback


func _until(condition: Callable, seconds: float) -> bool:
	var end: int = Time.get_ticks_msec() + int(seconds * 1000.0)
	while Time.get_ticks_msec() < end:
		if bool(condition.call()):
			return true
		await get_tree().process_frame
	return bool(condition.call())


## TEST HELPER for the synthetic DEV quiz of `make seed-content` ("[DEV] 6 × 7 = ?", "… 9 cái bút … 6 hộp …"): the
## product of the first two numbers of the stem, picked among the options or typed — a player's answer computed from
## what is shown, never from a key (the client has none, R6). Other questions get any well-formed answer.
static func _player_answer(item: QuestionRenderModel) -> Dictionary:
	var text: String = ""
	for b: Variant in DataRead.arr_of(item.stem(), "blocks"):
		if b is Dictionary:
			text += " " + String((b as Dictionary).get("text", ""))
	var re: RegEx = RegEx.create_from_string("\\d+")
	var nums: Array[RegExMatch] = re.search_all(text)
	if nums.size() < 2:
		return ActivityFlow.any_answer(item)
	var product: String = str(int(nums[0].get_string()) * int(nums[1].get_string()))
	match item.type:
		"numeric":
			var n: NumericAnswer = NumericAnswer.new()
			n.setup(item.render_payload)
			n.set_text(product)
			return n.to_response()
		"single_choice":
			for o: Variant in DataRead.arr_of(item.render_payload, "options"):
				var od: Dictionary = o as Dictionary if o is Dictionary else {}
				var label: String = ""
				for b: Variant in DataRead.arr_of(DataRead.dict_of(od, "content"), "blocks"):
					if b is Dictionary:
						label += String((b as Dictionary).get("text", ""))
				if label.strip_edges() == product:
					var c: SingleChoiceAnswer = SingleChoiceAnswer.new()
					c.setup(item.render_payload)
					c.select(String(od.get("id", "")))
					return c.to_response()
	return ActivityFlow.any_answer(item)


func _join(username: String) -> Player:
	var p: Player = Player.new()
	p.live = await LiveBackend.sign_in(self, username)
	p.student_id = DataRead.str_of(DataRead.dict_of(AppState.player, "student"), "student_id")
	p.realtime = GameRealtimeClient.new()
	add_child(p.realtime)
	p.realtime.configure(p.live.api, p.live.api.clock)
	p.party = PartyService.new(p.live.api, p.realtime)
	p.party.store.self_id = p.student_id
	p.boss = BossClient.new(p.live.api, null, p.live.api.clock, p.realtime)
	p.boss.exit_requested.connect(func(target: String, _key: String) -> void: p.exits.append(target))
	p.realtime.start(p.live.auth.sessions.game_session_id)
	return p


func _dispose(p: Player) -> void:
	if p == null:
		return
	p.realtime.unregister_handler(PartyService.PREFIX, p.party.handle_message)
	p.realtime.unregister_handler(BossClient.PREFIX, p.boss.handle_message)
	p.realtime.stop()
	p.realtime.queue_free()
	await p.live.sign_out()


func _leave_any(p: Player) -> void:
	await p.party.load_my_party()
	if p.party.store.has_party() and p.party.store.is_leader():
		await p.party.disband()
	elif p.party.store.has_party():
		await p.party.leave()


func test_two_friends_fight_a_party_boss_and_one_leaves(
		do_skip: bool = LiveBackend.skip(), skip_reason: String = SKIP_REASON) -> void:
	var a: Player = await _join(_user(ENV_A, "hs.an.3a"))
	var b: Player = await _join(_user(ENV_B, "hs.binh.3a"))
	var online: Callable = func() -> bool: return a.realtime.is_online() and b.realtime.is_online()
	assert_bool(await _until(online, WAIT_SEC)).override_failure_message("sockets offline (EW_REALTIME_PUBLIC_URL?)").is_true()
	await _leave_any(a)
	await _leave_any(b)
	assert_bool((await a.party.create_party()).ok).is_true()
	assert_bool((await a.party.invite(b.student_id)).ok).override_failure_message("invite (friends?)").is_true()
	assert_bool(await _until(func() -> bool: return not b.party.store.invitations.is_empty(), WAIT_SEC)).is_true()
	assert_bool((await b.party.accept(b.party.store.invitations[0])).ok).is_true()

	# F110-AC-02: the boss every member is eligible for, both ready, start.
	assert_bool((await a.party.load_eligible()).ok).is_true()
	var pick: EligibleActivityModel = null
	var kinds: PackedStringArray = []
	for act: EligibleActivityModel in a.party.eligible:
		kinds.append("%s:%s" % [act.activity_type, act.all_eligible])
		if act.activity_type == "boss" and act.all_eligible and act.min_members <= 2:
			pick = act
	print("boss-live: eligible %s" % [kinds])
	assert_object(pick).override_failure_message("no party boss every member is eligible for (%s)" % [kinds]).is_not_null()
	if pick == null:
		await a.party.disband()
		await _dispose(b)
		await _dispose(a)
		return
	assert_bool(await a.party.select_activity(pick)).is_true()
	assert_bool(await _until(func() -> bool: return b.party.store.party.activity_id == pick.activity_ref, WAIT_SEC)).is_true()
	await b.party.set_ready(true)
	await a.party.set_ready(true)
	assert_bool(await _until(func() -> bool: return a.party.store.party.not_ready_count() == 0, WAIT_SEC)).is_true()
	var started: ApiResult = await a.party.start_session()
	assert_bool(started.ok).override_failure_message("start %d %s" % [started.status, started.code]).is_true()
	var both_started: Callable = func() -> bool: return not a.party.store.session.is_empty() and not b.party.store.session.is_empty()
	assert_bool(await _until(both_started, WAIT_SEC)).override_failure_message("party.session.started").is_true()
	assert_str(String(b.party.store.session.get("room_type", ""))).is_equal(PartyService.ROOM_BOSS)
	var encounter: String = String(a.party.store.session.get("room_id", ""))
	assert_str(String(b.party.store.session.get("room_id", ""))).is_equal(encounter)

	# F110-AC-03: both enter the encounter; phase / energy come from the server; each has their own question.
	assert_bool((await a.boss.enter(encounter)).ok).override_failure_message("A getBossEncounter").is_true()
	assert_bool((await b.boss.enter(encounter)).ok).override_failure_message("B getBossEncounter").is_true()
	var questions: Callable = func() -> bool: return a.boss.store.current_question() != null and b.boss.store.current_question() != null
	assert_bool(await _until(questions, WAIT_SEC)).override_failure_message("own questions (A %s, B %s)" % [
			a.boss.store.questions.size(), b.boss.store.questions.size()]).is_true()
	var qa: BossQuestionModel = a.boss.store.current_question()
	var qb: BossQuestionModel = b.boss.store.current_question()
	if qa == null or qb == null:
		await _cleanup(a, b)
		return
	print("boss-live: encounter %s phase %d/%d energy %.1f%%" % [encounter, a.boss.store.encounter.current_phase,
			a.boss.store.encounter.phase_count, a.boss.store.encounter.energy_remaining_pct])
	assert_str(qa.question_instance_id).is_not_equal(qb.question_instance_id)
	assert_object(b.boss.store.question(qa.question_instance_id)).override_failure_message("B holds A's question").is_null()

	# R6: the question carries no answer key, no per-option feedback, no scoring rule.
	var shown: String = JSON.stringify(qa.render.render_payload)
	for k: String in KEY_FIELDS:
		assert_bool(shown.contains("\"%s\"" % k)).override_failure_message("question payload carries %s" % k).is_false()

	# F110-AC-04, AC-06: A answers like a player until one answer counts; the server's state then reaches both screens
	# (newer state_version) within a few seconds. An answer that does not count changes nothing others can see.
	var a_version: int = a.boss.store.encounter.state_version
	var b_version: int = b.boss.store.encounter.state_version
	var evaluated: Array[Dictionary] = []
	a.boss.store.answer_evaluated.connect(func(r: Dictionary) -> void: evaluated.append(r))
	var counted: bool = false
	var t0: int = 0
	for _i: int in MAX_TRIES:
		var q: BossQuestionModel = a.boss.store.current_question()
		if q == null:
			break
		await get_tree().create_timer(THINK_SEC).timeout
		var before: int = evaluated.size()
		t0 = Time.get_ticks_msec()
		assert_bool(await a.boss.submit(_player_answer(q.render))).override_failure_message("A's answer taken").is_true()
		await _until(func() -> bool: return evaluated.size() > before, WAIT_SEC)
		if evaluated.size() > before and bool(evaluated[-1].get("counted", false)) and bool(evaluated[-1].get("is_correct", false)):
			counted = true
			break
	print("boss-live: A's answers %s" % [evaluated])
	assert_bool(counted).override_failure_message("no answer of A counted (%s)" % [evaluated]).is_true()
	var moved: Callable = func() -> bool:
		return a.boss.store.encounter.state_version > a_version and b.boss.store.encounter.state_version > b_version
	assert_bool(await _until(moved, WAIT_SEC)).override_failure_message("state after A's answer on both").is_true()
	print("boss-live: both saw the new state after %d ms (energy %.1f%% / %.1f%%)" % [Time.get_ticks_msec() - t0,
			a.boss.store.encounter.energy_remaining_pct, b.boss.store.encounter.energy_remaining_pct])

	# F110-AC-10: B leaves (back to the lobby); A goes on in the encounter.
	assert_bool((await b.boss.leave()).ok).override_failure_message("B leaveBossEncounter").is_true()
	assert_bool(await _until(func() -> bool: return BossClient.EXIT_LOBBY in b.exits, WAIT_SEC)).is_true()
	assert_bool((await a.boss.load_encounter(encounter)).ok).override_failure_message("A still in the encounter").is_true()
	assert_bool(a.exits.is_empty()).is_true()
	await _cleanup(a, b)


func _cleanup(a: Player, b: Player) -> void:
	if a.boss.store.encounter != null:
		await a.boss.leave()
	await a.party.load_my_party()
	if a.party.store.has_party() and a.party.store.is_leader():
		await a.party.disband()
	await _dispose(b)
	await _dispose(a)
