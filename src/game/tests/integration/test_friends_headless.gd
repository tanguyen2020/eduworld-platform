extends GdUnitTestSuite
## T035 live part, friends (F110-AC-19, AC-20, AC-21, AC-22, AC-23, AC-25, AC-26; quickstart #14, #15, #16, #17 part,
## #18; TC-SOC-001): against the backend compose, with real realtime connections —
## - A sees friend B in `listFriends` online (presence of the server), nickname + avatar only, no real name / school /
##   grade in the payload (R16), never grouped by class;
## - A creates a friend code; C (same school, not a friend) types it in lower case → normalized, `redeemFriendCode`
##   creates C's request; A sees it under incoming and rejects it; C's outgoing request never reads "rejected";
## - A asks D (another tenant) → `403 SOCIAL_SCOPE_VIOLATION` (or `404`), nothing about D is returned;
## - A mutes B → B in `listMutes`, unmute → gone (the block path runs in the F119 chat test);
## - A hides the status (`presence.status.set hidden`) → B's `presence.friend.updated` shows A offline; shown again.
## Skipped unless EDUWORLD_IT_API_BASE_URL is set (LiveBackend; with EDUWORLD_IT_SESSION_DIR the stored sessions are
## resumed). EDUWORLD_IT_FRIENDS_A / _B / _C / _D (optional) pick the students (defaults as the quickstart: `hs.an.3a`,
## `hs.binh.3a`, `hs.chi.3b`, `hs.dung.7a`); A and B must be friends, C not a friend of A.

const SKIP_REASON: String = "needs the backend compose and EW_REALTIME_PUBLIC_URL (EDUWORLD_IT_API_BASE_URL)"
const WAIT_SEC: float = 20.0
## Words a payload of another player must never carry (R16).
const PRIVATE_KEYS: PackedStringArray = ["full_name", "first_name", "last_name", "real_name", "school_id", "school_name",
		"grade_level", "class_name", "class_id", "username", "email"]


class Player:
	extends RefCounted
	var live: LiveBackend = null
	var realtime: GameRealtimeClient = null
	var social: SocialService = null
	var presence: PresenceService = null
	var student_id: String = ""


static func _user(suffix: String, fallback: String) -> String:
	var v: String = OS.get_environment("EDUWORLD_IT_FRIENDS_" + suffix)
	return v if not v.is_empty() else fallback


func _until(condition: Callable, seconds: float) -> bool:
	var end: int = Time.get_ticks_msec() + int(seconds * 1000.0)
	while Time.get_ticks_msec() < end:
		if bool(condition.call()):
			return true
		await get_tree().process_frame
	return bool(condition.call())


func _join(username: String) -> Player:
	var p: Player = Player.new()
	p.live = await LiveBackend.sign_in(self, username)
	p.student_id = DataRead.str_of(DataRead.dict_of(AppState.player, "student"), "student_id")
	p.realtime = GameRealtimeClient.new()
	add_child(p.realtime)
	p.realtime.configure(p.live.api, p.live.api.clock)
	p.social = SocialService.new(p.live.api)
	p.presence = PresenceService.new(p.realtime, p.live.api.clock)
	p.presence.friend_presence_received.connect(func(id: String, status: String, activity: String, area: String) -> void:
		p.social.store.apply_presence(id, status, activity, area))
	p.realtime.start(p.live.auth.sessions.game_session_id)
	return p


func _dispose(p: Player) -> void:
	if p == null:
		return
	p.realtime.unregister_handler(PresenceService.PREFIX, p.presence.handle_message)
	p.realtime.stop()
	p.realtime.queue_free()
	await p.live.sign_out()


## Every key of `data` (nested), lower case.
static func _keys(data: Variant, out: Array[String]) -> Array[String]:
	if data is Dictionary:
		for k: Variant in (data as Dictionary).keys():
			out.append(String(k).to_lower())
			_keys((data as Dictionary)[k], out)
	elif data is Array:
		for e: Variant in data as Array:
			_keys(e, out)
	return out


func test_friends_list_code_scope_mute_and_hidden_status(
		do_skip: bool = LiveBackend.skip(), skip_reason: String = SKIP_REASON) -> void:
	var a: Player = await _join(_user("A", "hs.an.3a"))
	var b: Player = await _join(_user("B", "hs.binh.3a"))
	var c: Player = await _join(_user("C", "hs.chi.3b"))
	var d: Player = await _join(_user("D", "hs.dung.7a"))
	var online: Callable = func() -> bool:
		return a.realtime.is_online() and b.realtime.is_online() and c.realtime.is_online() and d.realtime.is_online()
	assert_bool(await _until(online, WAIT_SEC)).override_failure_message("sockets offline (EW_REALTIME_PUBLIC_URL?)").is_true()

	# F110-AC-19, AC-20 (quickstart #14): B is in A's list, online, nickname only.
	var listed: ApiResult = await a.social.load_friends()
	assert_bool(listed.ok).is_true()
	var fb: FriendModel = a.social.store.friend(b.student_id)
	assert_object(fb).override_failure_message("B is not a friend of A (run the F119 chat test first)").is_not_null()
	if fb != null:
		assert_str(fb.nickname).is_not_empty()
		var b_online: Callable = func() -> bool:
			var f: FriendModel = a.social.store.friend(b.student_id)
			return f != null and f.presence != FriendModel.OFFLINE
		if not bool(b_online.call()):
			await a.social.load_friends()
		print("friends-live: B presence on A's list = %s" % a.social.store.friend(b.student_id).presence)
		assert_bool(await _until(b_online, WAIT_SEC)).override_failure_message("B online on A's list").is_true()
	var raw: ApiResult = await a.live.api.send(ApiRequest.make_get(SocialService.PATH_FRIENDS))
	for k: String in _keys(raw.body(), [] as Array[String]):
		assert_bool(k in PRIVATE_KEYS).override_failure_message("listFriends carries %s" % k).is_false()

	# F110-AC-23, AC-21 (quickstart #15): code typed in lower case by C → C's request; A rejects; C never reads rejected.
	await a.social.load_requests()
	for r: FriendRequestModel in a.social.store.incoming:
		if r.other != null and r.other.user_id == c.student_id:
			await a.social.reject(r)
	assert_bool((await a.social.create_code()).ok).override_failure_message("createFriendCode").is_true()
	var code: String = a.social.store.code.code if a.social.store.code != null else ""
	assert_bool(FriendCodeModel.is_valid(code)).is_true()
	var redeemed: ApiResult = await c.social.redeem_code(code.to_lower())
	assert_bool(redeemed.ok).override_failure_message("redeemFriendCode %d %s" % [redeemed.status, redeemed.code]).is_true()
	await a.social.load_requests()
	var incoming: FriendRequestModel = null
	for r: FriendRequestModel in a.social.store.incoming:
		if r.other != null and r.other.user_id == c.student_id:
			incoming = r
	assert_object(incoming).override_failure_message("A sees C's request").is_not_null()
	if incoming != null:
		assert_bool((await a.social.reject(incoming)).ok).override_failure_message("rejectFriendRequest").is_true()
	await c.social.load_requests()
	var c_raw: ApiResult = await c.live.api.send(ApiRequest.make_get(SocialService.PATH_REQUESTS, {"direction": "outgoing"}))
	assert_bool(JSON.stringify(c_raw.body()).to_lower().contains("rejected")).override_failure_message(
			"C's outgoing request reads rejected").is_false()

	# F110-AC-22 (quickstart #16): another tenant → scope error, nothing about D.
	var scope: ApiResult = await a.social.send_friend_request(d.student_id)
	print("friends-live: request to another tenant → %d %s" % [scope.status, scope.code])
	assert_bool(scope.ok).is_false()
	assert_bool(scope.status in [403, 404]).is_true()
	for k: String in _keys(scope.body(), [] as Array[String]):
		assert_bool(k in ["nickname", "avatar_config"] or k in PRIVATE_KEYS).is_false()

	# F110-AC-25 (quickstart #17 part): mute B → in listMutes; unmute → gone.
	assert_bool((await a.social.mute_user(b.student_id)).ok).override_failure_message("muteUser").is_true()
	await a.social.load_relations()
	var muted: Callable = func() -> bool:
		for r: RelationModel in a.social.store.mutes:
			if r.user_id == b.student_id:
				return true
		return false
	assert_bool(bool(muted.call())).override_failure_message("B in listMutes").is_true()
	assert_bool((await a.social.unmute_user(b.student_id)).ok).override_failure_message("unmuteUser").is_true()
	await a.social.load_relations()
	assert_bool(bool(muted.call())).is_false()

	# F110-AC-26 (quickstart #18): A hides the status → B sees A offline; shown again → back online.
	await b.social.load_friends()
	assert_bool(await a.presence.set_hidden(true)).override_failure_message("presence.status.set hidden").is_true()
	var a_offline: Callable = func() -> bool:
		var f: FriendModel = b.social.store.friend(a.student_id)
		return f != null and f.presence == FriendModel.OFFLINE
	assert_bool(await _until(a_offline, WAIT_SEC)).override_failure_message("B sees A offline").is_true()
	assert_bool(await a.presence.set_hidden(false)).is_true()
	var a_back: Callable = func() -> bool:
		var f: FriendModel = b.social.store.friend(a.student_id)
		return f != null and f.presence != FriendModel.OFFLINE
	assert_bool(await _until(a_back, WAIT_SEC)).override_failure_message("B sees A again").is_true()

	await _dispose(d)
	await _dispose(c)
	await _dispose(b)
	await _dispose(a)
