extends GdUnitTestSuite
## T035 live part, co-op quest (F110-AC-12…AC-17; quickstart #10–#12; TC-PTY-007, TC-PTY-010). TEST-ONLY (AGENTS R17):
## against the backend compose with the game seed (a grade-3 party quest with a `collective_count` learning step and
## an `interdependent` step with two roles whose clue cards are learning materials), two friends of one school, each
## with a real realtime connection: A makes a party with B, picks the co-op quest every member is eligible for, both get
## ready and A starts. Each does their OWN quest attempts (`startQuestActivity` → the attempt the server created, never
## a practice attempt) until the party reaches the collective target — the shared progress never carries the other
## member's id or numbers. Then the server gives each one role (`quest.roles.assigned`) and each client holds exactly
## the clue card the server returned for its role (nothing on disk); A (leader) swaps the roles, B (not leader) trying
## the same gets the friendly `PARTY_NOT_LEADER`; A shares its card while its first response is lost (the client
## retries with the same Idempotency-Key) and B receives `quest.clue.shared` exactly once and shows the card; B shares
## too; each answers the final question in their own attempt (B cannot read A's attempt) and both quests complete. No
## answer key in any question or card (R6). Cleanup: disband, end both game sessions.
## Skipped unless EDUWORLD_IT_API_BASE_URL is set (LiveBackend; with EDUWORLD_IT_SESSION_DIR the stored sessions are
## resumed). EDUWORLD_IT_COOP_A / _B pick two friends (defaults `hs.chi.3b`, `hs.binh.3a`); EDUWORLD_IT_COOP_QUEST the
## quest code (default the DEV seed `math.g3.dev_lantern_coop`). With a renderer (no --headless) and
## EDUWORLD_IT_SCREENSHOT_DIR (outside the repository) the step screen of both clients is saved as PNG.

const BossParty := preload("res://tests/integration/test_boss_party_headless.gd")
const SKIP_REASON: String = "needs the backend compose with the game seed (co-op quest + clue cards) and EW_REALTIME_PUBLIC_URL (EDUWORLD_IT_API_BASE_URL)"
const ENV_A: String = "EDUWORLD_IT_COOP_A"
const ENV_B: String = "EDUWORLD_IT_COOP_B"
const ENV_QUEST: String = "EDUWORLD_IT_COOP_QUEST"
const ENV_SHOTS: String = "EDUWORLD_IT_SCREENSHOT_DIR"
const DEFAULT_QUEST: String = "math.g3.dev_lantern_coop"
const WAIT_SEC: float = 20.0
## answer_rate (CONFIG_DEFAULTS: at least 1 s between two answers of a student).
const ANSWER_GAP_SEC: float = 1.1
## Quest attempts of the collective step, both members together (the DEV quest needs 20 right answers).
const MAX_ATTEMPTS: int = 16
## A duplicate `quest.clue.shared` would arrive within this window.
const DUPLICATE_WINDOW_SEC: float = 3.0
const KEY_FIELDS: Array[String] = ["answer_key", "correct_option_id", "correct_option_ids", "feedback", "scoring_rule"]
const PROGRESS_KEYS: Array[String] = ["step_id", "collective_progress", "my_contribution_met", "shared_completed"]
const SHOT_SIZES: Array[Vector2i] = [Vector2i(1280, 720), Vector2i(844, 390)]


## What a client keeps of the signed-in student (AppState is one per process; each client has its own here).
class FakeState:
	extends Node
	var player: Dictionary = {}
	var game_session_id: String = ""
	var current_zone: String = ""


## TEST-ONLY transport: the first request whose URL contains `match_text` reaches the server but its response is lost
## (as on a dropped connection); RestApiClient then retries it with the same Idempotency-Key.
class LoseFirstResponse:
	extends HttpTransport
	var inner: HttpTransport = null
	var match_text: String = ""
	var lost: int = 0

	func send(method: HTTPClient.Method, url: String, headers: PackedStringArray, body: String) -> HttpTransport.Response:
		var res: HttpTransport.Response = await inner.send(method, url, headers, body)
		if lost == 0 and url.contains(match_text):
			lost += 1
			return HttpTransport.Response.new()
		return res


class Player:
	extends RefCounted
	var live: LiveBackend = null
	var state: FakeState = null
	var realtime: GameRealtimeClient = null
	var party: PartyService = null
	var quest: QuestService = null
	var coop: CoopQuestService = null
	var learning: LearningService = null
	var student_id: String = ""
	var nickname: String = ""
	var intents: Array[Dictionary] = []
	## `{type, payload, at}` of every `quest.*` message received.
	var messages: Array[Dictionary] = []
	var notices: Array[String] = []
	var extra_roles: Array[String] = []
	var correct: int = 0


static func _env(name: String, fallback: String) -> String:
	var v: String = OS.get_environment(name)
	return v if not v.is_empty() else fallback


func _until(condition: Callable, seconds: float) -> bool:
	var end: int = Time.get_ticks_msec() + int(seconds * 1000.0)
	while Time.get_ticks_msec() < end:
		if bool(condition.call()):
			return true
		await get_tree().process_frame
	return bool(condition.call())


func _wait(seconds: float) -> void:
	await get_tree().create_timer(seconds).timeout


func _join(username: String) -> Player:
	var p: Player = Player.new()
	p.live = await LiveBackend.sign_in(self, username)
	p.state = FakeState.new()
	add_child(p.state)
	p.state.player = (AppState.player as Dictionary).duplicate(true)
	p.state.game_session_id = p.live.auth.sessions.game_session_id
	p.student_id = CompetitionPlayer.self_id(p.state)
	p.nickname = CompetitionPlayer.nickname(p.state)
	p.realtime = GameRealtimeClient.new()
	add_child(p.realtime)
	p.realtime.configure(p.live.api, p.live.api.clock)
	p.party = PartyService.new(p.live.api, p.realtime)
	p.party.store.self_id = p.student_id
	p.quest = QuestService.new(p.live.api, p.state, p.realtime)
	p.quest.intent_sink = func(_screen: StringName, args: Dictionary) -> void: p.intents.append(args)
	p.coop = CoopQuestService.new(p.live.api, p.realtime, p.quest, p.state)
	p.coop.party_store = p.party.store
	p.coop.notice_requested.connect(func(key: String, _args: Dictionary) -> void: p.notices.append(key))
	p.coop.extra_role_taken.connect(func(_q: String, _s: String, role: String) -> void: p.extra_roles.append(role))
	p.learning = LearningService.new(p.live.api, null, p.live.api.clock)
	p.realtime.message_received.connect(func(type: String, payload: Dictionary) -> void:
		if type.begins_with("quest."):
			p.messages.append({"type": type, "payload": payload, "at": Time.get_ticks_msec()}))
	p.realtime.start(p.live.auth.sessions.game_session_id)
	return p


func _dispose(p: Player) -> void:
	if p == null:
		return
	p.realtime.unregister_handler(PartyService.PREFIX, p.party.handle_message)
	p.realtime.unregister_handler(CoopQuestService.PREFIX, p.coop.handle_message)
	p.realtime.stop()
	p.realtime.queue_free()
	p.state.queue_free()
	await p.live.sign_out()


func _leave_any(p: Player) -> void:
	await p.party.load_my_party()
	if p.party.store.has_party() and p.party.store.is_leader():
		await p.party.disband()
	elif p.party.store.has_party():
		await p.party.leave()


func _cleanup(a: Player, b: Player) -> void:
	await a.party.load_my_party()
	if a.party.store.has_party() and a.party.store.is_leader():
		await a.party.disband()
	await _dispose(b)
	await _dispose(a)


func _no_key(what: String, data: Variant) -> void:
	var shown: String = JSON.stringify(data)
	for k: String in KEY_FIELDS:
		assert_bool(shown.contains("\"%s\"" % k)).override_failure_message("%s carries %s (R6)" % [what, k]).is_false()


## The card of `role` is on `p` with its render (own role, or shared).
func _readable(p: Player, quest_id: String, step_id: String, role: String) -> bool:
	var c: ClueCardModel = p.coop.store.clue(quest_id, step_id, role)
	return c != null and not c.content.is_empty()


func _step_status(p: Player, quest_id: String, step_id: String) -> String:
	var q: QuestModel = p.quest.quest(quest_id)
	return q.step_status(step_id) if q != null else ""


func _count(p: Player, type: String, role: String = "") -> int:
	var n: int = 0
	for m: Dictionary in p.messages:
		if String(m["type"]) == type and (role.is_empty() or DataRead.str_of(m["payload"] as Dictionary, "role") == role):
			n += 1
	return n


## One quest attempt of `p` on `step_id`, answered like a player (F110-AC-13, AC-17): `startQuestActivity` opens
## ActivityHost with the attempt the server created; the host loads THAT attempt; each item gets a player's answer;
## submit. Returns the attempt id ("" on failure).
func _play(p: Player, quest_id: String, step_id: String) -> String:
	p.intents.clear()
	var started: ApiResult = await p.coop.start_my_activity(quest_id, step_id)
	assert_bool(started.ok).override_failure_message("startQuestActivity %s %d %s" % [step_id, started.status, started.code]).is_true()
	if not started.ok or p.intents.is_empty():
		return ""
	var intent: Dictionary = p.intents[0]
	var attempt: AttemptModel = await p.learning.start(intent)
	assert_object(attempt).override_failure_message("open the quest attempt (%s)" % p.learning.last_error_code).is_not_null()
	if attempt == null:
		return ""
	assert_str(attempt.attempt_id).override_failure_message("ActivityHost replaced the quest attempt").is_equal(
			String(intent.get("attempt_id", "")))
	assert_str(attempt.mode).is_equal("quest")
	for item: QuestionRenderModel in attempt.items:
		_no_key("question of the quest attempt", item.render_payload)
		if attempt.saved.has(item.position):
			continue
		await _wait(ANSWER_GAP_SEC)
		var res: ResponseResultModel = await p.learning.respond(item.position, BossParty._player_answer(item),
				int(ANSWER_GAP_SEC * 1000.0))
		if res != null and res.is_correct:
			p.correct += 1
	var done: AttemptModel = await p.learning.submit()
	assert_object(done).override_failure_message("submit (%s)" % p.learning.last_error_code).is_not_null()
	return attempt.attempt_id


## Reads the quest of both clients again (the pushes may race the REST reads).
func _reload(a: Player, b: Player, quest_id: String) -> void:
	await a.quest.fetch_detail(quest_id)
	await b.quest.fetch_detail(quest_id)


func test_two_friends_share_clues_and_answer_the_final_question_of_a_coop_quest(timeout: int = 900000,
		do_skip: bool = LiveBackend.skip(), skip_reason: String = SKIP_REASON) -> void:
	var a: Player = await _join(_env(ENV_A, "hs.chi.3b"))
	var b: Player = await _join(_env(ENV_B, "hs.binh.3a"))
	var online: Callable = func() -> bool: return a.realtime.is_online() and b.realtime.is_online()
	assert_bool(await _until(online, WAIT_SEC)).override_failure_message("sockets offline (EW_REALTIME_PUBLIC_URL?)").is_true()
	await _leave_any(a)
	await _leave_any(b)
	assert_bool((await a.party.create_party()).ok).is_true()
	assert_bool((await a.party.invite(b.student_id)).ok).override_failure_message("invite (friends?)").is_true()
	assert_bool(await _until(func() -> bool: return not b.party.store.invitations.is_empty(), WAIT_SEC)).is_true()
	assert_bool((await b.party.accept(b.party.store.invitations[0])).ok).is_true()

	# The co-op quest every member is eligible for; both ready; A starts the party session.
	var code: String = _env(ENV_QUEST, DEFAULT_QUEST)
	assert_bool((await a.party.load_eligible()).ok).is_true()
	var pick: EligibleActivityModel = null
	var kinds: PackedStringArray = []
	for act: EligibleActivityModel in a.party.eligible:
		kinds.append("%s:%s:%s" % [act.activity_type, act.activity_ref, act.all_eligible])
		if act.activity_type == "quest" and act.activity_ref == code and act.all_eligible:
			pick = act
	print("coop-live: eligible %s" % [kinds])
	assert_object(pick).override_failure_message("co-op quest %s not eligible for both (%s)" % [code, kinds]).is_not_null()
	if pick == null:
		await _cleanup(a, b)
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

	# Each client reads its quests: the co-op quest is active for both, pinned to one version.
	await a.quest.refresh()
	await b.quest.refresh()
	var quest_id: String = ""
	for q: QuestModel in a.quest.quests:
		if q.code == code and q.is_active():
			quest_id = q.quest_id
	assert_str(quest_id).override_failure_message("co-op quest not active for A").is_not_empty()
	var qb: QuestModel = b.quest.quest(quest_id)
	assert_bool(qb != null and qb.is_active()).override_failure_message("co-op quest not active for B").is_true()
	if quest_id.is_empty() or qb == null:
		await _cleanup(a, b)
		return
	await _reload(a, b, quest_id)
	var learn_step: String = ""
	var inter_step: String = ""
	for s: Dictionary in a.quest.quest(quest_id).steps:
		var kind: String = String(s.get("step_type", ""))
		if kind == QuestModel.STEP_TYPE_INTERDEPENDENT and inter_step.is_empty():
			inter_step = String(s.get("step_id", ""))
		elif kind == "activity" and learn_step.is_empty():
			learn_step = String(s.get("step_id", ""))
	assert_str(inter_step).override_failure_message("no interdependent step in the delivery").is_not_empty()
	assert_str(learn_step).override_failure_message("no learning step in the delivery").is_not_empty()
	print("coop-live: quest %s steps learn=%s (A %s, B %s) interdependent=%s" % [quest_id, learn_step,
			_step_status(a, quest_id, learn_step), _step_status(b, quest_id, learn_step), inter_step])

	# F110-AC-12, AC-13 (TC-PTY-007, TC-PTY-010): each member plays their OWN attempts until the party reaches the
	# collective target; the shared progress reaches both clients without the other member's id or numbers.
	var done: Callable = func(p: Player) -> bool: return _step_status(p, quest_id, learn_step) == QuestModel.STEP_COMPLETED
	var turn: int = 0
	while not (done.call(a) and done.call(b)) and turn < MAX_ATTEMPTS:
		# Alternate; once one member is done (target reached and own minimum met) only the other one plays.
		var p: Player = b if bool(done.call(a)) else (a if bool(done.call(b)) else (a if turn % 2 == 0 else b))
		turn += 1
		var before: int = p.messages.size()
		if (await _play(p, quest_id, learn_step)).is_empty():
			break
		await _until(func() -> bool: return p.messages.size() > before, WAIT_SEC)
		await _reload(a, b, quest_id)
	print("coop-live: %d attempts, right answers A %d B %d, learn step A %s B %s" % [turn, a.correct, b.correct,
			_step_status(a, quest_id, learn_step), _step_status(b, quest_id, learn_step)])
	assert_bool(done.call(a) and done.call(b)).override_failure_message("collective step not completed for both").is_true()
	for pair: Array in [[a, b], [b, a]]:
		var me: Player = pair[0]
		var other: Player = pair[1]
		var seen: int = 0
		for m: Dictionary in me.messages:
			var payload: Dictionary = m["payload"] as Dictionary
			if String(m["type"]) != CoopQuestService.MSG_PROGRESS or not payload.get("party_progress") is Dictionary:
				continue
			seen += 1
			assert_bool(JSON.stringify(payload).contains(other.student_id)).override_failure_message(
					"progress carries the other member's id").is_false()
			for k: Variant in (payload["party_progress"] as Dictionary).keys():
				assert_bool(String(k) in PROGRESS_KEYS).override_failure_message("party_progress.%s" % k).is_true()
		if turn > 0:
			assert_int(seen).override_failure_message("no party_progress pushed").is_greater(0)
		var shared: PartyQuestProgressModel = me.coop.store.progress(quest_id, learn_step)
		assert_object(shared).is_not_null()
		if shared != null:
			assert_float(shared.collective_progress).is_equal_approx(1.0, 0.001)
			assert_bool(shared.my_contribution_met).is_true()

	# F110-AC-14: the interdependent step is active; each client gets its role(s) from the server.
	var roles_in: Callable = func() -> bool:
		return not a.coop.store.my_roles(quest_id, inter_step).is_empty() and not b.coop.store.my_roles(quest_id, inter_step).is_empty() \
				and a.coop.store.roles(quest_id, inter_step).size() >= 2 and b.coop.store.roles(quest_id, inter_step).size() >= 2
	assert_bool(await _until(roles_in, WAIT_SEC)).override_failure_message("quest.roles.assigned").is_true()
	var a_roles: PackedStringArray = a.coop.store.my_roles(quest_id, inter_step)
	var b_roles: PackedStringArray = b.coop.store.my_roles(quest_id, inter_step)
	if a_roles.is_empty() or b_roles.is_empty():
		await _cleanup(a, b)
		return
	for role: String in a_roles:
		assert_bool(role in b_roles).override_failure_message("role %s held by both" % role).is_false()
	for p: Player in [a, b]:
		for r: RoleAssignmentModel in p.coop.store.roles(quest_id, inter_step):
			assert_bool(r.is_me).is_equal(r.student_id == p.student_id)
			if not r.is_me:
				assert_str(r.nickname).override_failure_message("the other role (%s) has no nickname in quest.roles.assigned" % r.role).is_not_empty()
	print("coop-live: roles A %s B %s" % [a_roles, b_roles])

	# F110-AC-15: each client can read exactly the card the server rendered for its role; the other role comes by name
	# only (QuestStepClue without content, never shared yet) — the client never has the other card.
	var cards_of: Callable = func(p: Player, roles: PackedStringArray) -> bool:
		for role: String in roles:
			if not _readable(p, quest_id, inter_step, role):
				return false
		return true
	await a.coop.load_clues(quest_id, inter_step)
	await b.coop.load_clues(quest_id, inter_step)
	assert_bool(await _until(func() -> bool: return cards_of.call(a, a_roles) and cards_of.call(b, b_roles), WAIT_SEC)).is_true()
	var card_texts: PackedStringArray = []
	for pair: Array in [[a, a_roles, b_roles], [b, b_roles, a_roles]]:
		var me: Player = pair[0]
		var mine: PackedStringArray = pair[1]
		var theirs: PackedStringArray = pair[2]
		for c: ClueCardModel in me.coop.store.clues(quest_id, inter_step):
			assert_bool(c.shared).is_false()
			_no_key("clue card", c.content)
			if c.role in mine:
				assert_str(c.body_text()).override_failure_message("own card %s without render" % c.role).is_not_empty()
				card_texts.append(c.body_text())
		for role: String in theirs:
			assert_bool(_readable(me, quest_id, inter_step, role)).override_failure_message(
					"the card of another role (%s) is on this client" % role).is_false()

	# F110-AC-14: the leader swaps the roles (assignQuestStepRoles); both clients follow the server, no "extra role".
	var swap: Array[Dictionary] = []
	for role: String in a_roles:
		swap.append({"role": role, "student_id": b.student_id})
	for role: String in b_roles:
		swap.append({"role": role, "student_id": a.student_id})
	var assigned: ApiResult = await a.coop.assign_roles(quest_id, inter_step, swap)
	assert_bool(assigned.ok).override_failure_message("assignQuestStepRoles %d %s" % [assigned.status, assigned.code]).is_true()
	var swapped: Callable = func() -> bool:
		return a.coop.store.my_roles(quest_id, inter_step) == b_roles and b.coop.store.my_roles(quest_id, inter_step) == a_roles \
				and cards_of.call(a, b_roles) and cards_of.call(b, a_roles)
	assert_bool(await _until(swapped, WAIT_SEC)).override_failure_message("roles swapped on both").is_true()
	for role: String in a_roles:
		assert_bool(_readable(a, quest_id, inter_step, role)).override_failure_message("A kept its old card").is_false()
	assert_array(a.extra_roles + b.extra_roles).override_failure_message("a swap shown as an extra role").is_empty()
	a_roles = a.coop.store.my_roles(quest_id, inter_step)
	b_roles = b.coop.store.my_roles(quest_id, inter_step)

	# F110-AC-14: B is not the leader — the friendly PARTY_NOT_LEADER sentence, nothing changes.
	var refused: ApiResult = await b.coop.assign_roles(quest_id, inter_step, swap)
	assert_int(refused.status).is_equal(403)
	assert_str(refused.code).is_equal("PARTY_NOT_LEADER")
	assert_array(b.notices).contains(["ui.error.PARTY_NOT_LEADER"])
	assert_str(tr("ui.error.PARTY_NOT_LEADER")).is_not_equal("ui.error.PARTY_NOT_LEADER")
	assert_array(a.coop.store.my_roles(quest_id, inter_step)).is_equal(a_roles)

	# F110-AC-16: A shares its card; the first response is lost, the client retries with the same key; B receives
	# quest.clue.shared exactly once and its board shows the card ≤ 1 s after the message.
	var a_role: String = a_roles[0]
	var lose: LoseFirstResponse = LoseFirstResponse.new()
	lose.inner = a.live.transport.inner
	lose.match_text = ":share"
	a.live.transport.inner = lose
	var shared_res: ApiResult = await a.coop.share(quest_id, inter_step, a_role)
	a.live.transport.inner = lose.inner
	assert_bool(shared_res.ok).override_failure_message("shareQuestStepClue %d %s" % [shared_res.status, shared_res.code]).is_true()
	var keys: PackedStringArray = []
	for rec: Dictionary in a.live.transport.sent:
		if String(rec["path"]).ends_with(":share"):
			keys.append(String((rec["headers"] as Dictionary).get("idempotency-key", "")))
	assert_int(keys.size()).override_failure_message("the lost share was not retried (%d)" % keys.size()).is_equal(2)
	if keys.size() == 2:
		assert_str(keys[1]).override_failure_message("retry with a new key").is_equal(keys[0])
	assert_bool(await _until(func() -> bool: return _count(b, CoopQuestService.MSG_CLUE, a_role) > 0, WAIT_SEC)).override_failure_message(
			"quest.clue.shared on B").is_true()
	var received_at: int = Time.get_ticks_msec()
	for m: Dictionary in b.messages:
		if String(m["type"]) == CoopQuestService.MSG_CLUE:
			received_at = int(m["at"])
			break
	var on_board: Callable = func() -> bool:
		var c: ClueCardModel = b.coop.store.clue(quest_id, inter_step, a_role)
		return c != null and c.shared
	assert_bool(await _until(on_board, WAIT_SEC)).override_failure_message("A's card on B's board").is_true()
	var board_ms: int = Time.get_ticks_msec() - received_at
	print("coop-live: B shows A's card %d ms after quest.clue.shared" % board_ms)
	assert_int(board_ms).override_failure_message("card on B's board after %d ms" % board_ms).is_less_equal(1000)
	await _wait(DUPLICATE_WINDOW_SEC)
	assert_int(_count(b, CoopQuestService.MSG_CLUE, a_role)).override_failure_message("duplicate quest.clue.shared on B").is_equal(1)
	assert_int(_count(a, CoopQuestService.MSG_CLUE, a_role)).is_equal(1)
	var c_on_b: ClueCardModel = b.coop.store.clue(quest_id, inter_step, a_role)
	if c_on_b != null:
		assert_str(c_on_b.shared_by_nickname).is_equal(a.nickname)
		_no_key("shared clue card", c_on_b.content)

	# B shares its card too: both boards hold both cards.
	var b_role: String = b_roles[0]
	assert_bool((await b.coop.share(quest_id, inter_step, b_role)).ok).is_true()
	var full: Callable = func() -> bool:
		for p: Player in [a, b]:
			for role: String in [a_role, b_role]:
				var c: ClueCardModel = p.coop.store.clue(quest_id, inter_step, role)
				if c == null or not c.shared or c.content.is_empty():
					return false
		return true
	assert_bool(await _until(full, WAIT_SEC)).override_failure_message("both cards on both boards").is_true()
	await _shoot(a, "a", quest_id, inter_step)
	await _shoot(b, "b", quest_id, inter_step)

	# F110-AC-17 (TC-PTY-010): each answers the final question in their own attempt; B cannot read A's attempt.
	var a_final: String = await _play(a, quest_id, inter_step)
	var b_final: String = await _play(b, quest_id, inter_step)
	assert_str(a_final).is_not_equal(b_final)
	var other: LearningService = LearningService.new(b.live.api, null, b.live.api.clock)
	assert_object(await other.resume(a_final)).override_failure_message("B reads A's attempt").is_null()
	assert_bool(other.last_error_code in ["NOT_FOUND", "ATTEMPT_NOT_FOUND"]).override_failure_message(other.last_error_code).is_true()
	var completed: Callable = func() -> bool:
		var qa: QuestModel = a.quest.quest(quest_id)
		var qb2: QuestModel = b.quest.quest(quest_id)
		return qa != null and qb2 != null and qa.status == QuestModel.STATUS_COMPLETED and qb2.status == QuestModel.STATUS_COMPLETED
	if not await _until(completed, WAIT_SEC):
		await _reload(a, b, quest_id)
	print("coop-live: final step A %s B %s, quest A %s B %s" % [_step_status(a, quest_id, inter_step),
			_step_status(b, quest_id, inter_step), a.quest.quest(quest_id).status, b.quest.quest(quest_id).status])
	assert_bool(completed.call()).override_failure_message("quest not completed for both").is_true()

	# F110-AC-15: no clue card was written to disk.
	_assert_not_on_disk("user://", card_texts)
	await _cleanup(a, b)


func _assert_not_on_disk(dir_path: String, texts: PackedStringArray) -> void:
	var dir: DirAccess = DirAccess.open(dir_path)
	if dir == null:
		return
	for f: String in dir.get_files():
		var path: String = dir_path.path_join(f)
		var file: FileAccess = FileAccess.open(path, FileAccess.READ)
		if file == null or file.get_length() > 4 * 1024 * 1024:
			continue
		var content: String = file.get_as_text()
		file.close()
		for t: String in texts:
			assert_bool(content.contains(t)).override_failure_message("a clue card in %s" % path).is_false()
	for d: String in dir.get_directories():
		_assert_not_on_disk(dir_path.path_join(d), texts)


## With a renderer and EDUWORLD_IT_SCREENSHOT_DIR: the real InterdependentStepPanel of `p` (its services, its server
## data) saved as PNG at each size of SHOT_SIZES, for the owner's review. No-op headless.
func _shoot(p: Player, who: String, quest_id: String, step_id: String) -> void:
	var out: String = OS.get_environment(ENV_SHOTS)
	if out.is_empty() or DisplayServer.get_name() == "headless":
		return
	DisplayServer.window_set_mode(DisplayServer.WINDOW_MODE_WINDOWED)
	var services: ServiceLocator = ServiceLocator.new()
	services.quest = p.quest
	services.coop_quest = p.coop
	services.party = p.party
	var panel: InterdependentStepPanel = (load("res://scenes/quest/InterdependentStepPanel.tscn") as PackedScene).instantiate() \
			as InterdependentStepPanel
	panel.services = services
	add_child(panel)
	for size: Vector2i in SHOT_SIZES:
		get_window().size = size
		AppState.set_compact(size.y < 500)
		await panel.open({"quest_id": quest_id, "step_id": step_id})
		for _i: int in 12:
			await get_tree().process_frame
		await RenderingServer.frame_post_draw
		var img: Image = get_tree().root.get_texture().get_image()
		var path: String = out.path_join("f110_coop_step-live-%s-%dx%d.png" % [who, size.x, size.y])
		assert_int(img.save_png(path)).override_failure_message("save %s" % path).is_equal(OK)
		print("coop-live: saved %s" % path)
	AppState.set_compact(false)
	panel.close()
	panel.queue_free()
