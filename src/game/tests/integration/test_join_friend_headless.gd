extends GdUnitTestSuite
## T044 live part, "Tham gia bạn" (F111-AC-01, AC-03; quickstart #1; TC-SOC-006): against the backend compose, two
## friends of one school with real realtime connections — B enters `learning_zone.math` (`hub.instance.join`), A is in
## `main_hub`; A's friends list shows B online in that area (presence of the server), A presses "Tham gia bạn": the zone
## change is the TEST stand-in of SceneRouter (the world scene is not loaded headless) and the join of the new area
## carries `follow_user_id` = B; A lands in B's instance (same `room_id`), sees B, and the "Em đã đến chỗ …" notice
## names B by nickname. Skipped unless EDUWORLD_IT_API_BASE_URL is set (LiveBackend; with EDUWORLD_IT_SESSION_DIR the
## stored sessions are resumed). EDUWORLD_IT_JOIN_A / _B (optional) pick two friends (defaults `hs.an.3a`, `hs.binh.3a`).
## A seeded student who never opened the game has no nickname yet, and the room host refuses the join (`CONFLICT`
## "profile incomplete", retryable) — the client would show character creation first: the test picks the first
## server suggestion like a student does (`suggestNicknames` → `updateGameProfile`) and retries the join while the
## nickname reaches module competition (event projection).

const SKIP_REASON: String = "needs the backend compose and EW_REALTIME_PUBLIC_URL (EDUWORLD_IT_API_BASE_URL)"
const WAIT_SEC: float = 20.0
const HUB: String = "main_hub"
const MATH: String = "learning_zone.math"


class Player:
	extends RefCounted
	var live: LiveBackend = null
	var realtime: GameRealtimeClient = null
	var hub: HubSync = null
	var social: SocialService = null
	var presence: PresenceService = null
	var student_id: String = ""


static func _user(suffix: String, fallback: String) -> String:
	var v: String = OS.get_environment("EDUWORLD_IT_JOIN_" + suffix)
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
	p.hub = HubSync.new(p.realtime)
	p.social = SocialService.new(p.live.api)
	p.presence = PresenceService.new(p.realtime, p.live.api.clock)
	p.presence.friend_presence_received.connect(func(id: String, status: String, activity: String, area: String) -> void:
		p.social.store.apply_presence(id, status, activity, area))
	await _ensure_nickname(p)
	p.realtime.start(p.live.auth.sessions.game_session_id)
	return p


## First-run onboarding stand-in: a student without a nickname picks the first server suggestion (F070).
func _ensure_nickname(p: Player) -> void:
	var profile: ProfileService = ProfileService.new(p.live.api)
	var got: ApiResult = await profile.fetch_profile()
	if not got.ok or (profile.profile != null and not profile.profile.nickname.is_empty()):
		return
	var listed: ApiResult = await profile.suggest_nicknames()
	assert_bool(listed.ok and not profile.suggestions.is_empty()).override_failure_message("suggestNicknames").is_true()
	if profile.suggestions.is_empty():
		return
	var chosen: ApiResult = await profile.choose_nickname(profile.suggestions[0].option_id)
	print("join-live: first-run nickname for a student without one → %d %s" % [chosen.status, chosen.code])


## SceneRouter's order: `enterWorldArea` (module game writes the presence area friends see, F071) then
## `hub.instance.join`, joined again while the room host still answers CONFLICT (nickname not projected yet, 2 s).
func _join_until_assigned(p: Player, area_id: String) -> bool:
	var entered: ApiResult = await p.live.api.send(ApiRequest.make_post("/game/world/areas/%s:enter" % area_id.uri_encode(),
			{"game_session_id": p.live.auth.sessions.game_session_id}))
	print("join-live: enterWorldArea %s → %d %s" % [area_id, entered.status, entered.code])
	var end: int = Time.get_ticks_msec() + int(WAIT_SEC * 1000.0)
	p.hub.enter_area(area_id)
	while Time.get_ticks_msec() < end:
		if await _until(func() -> bool: return p.hub.room.is_joined() and p.hub.room.area_id == area_id, 2.5):
			return true
		p.hub.enter_area(area_id)
	return p.hub.room.is_joined()


func _dispose(p: Player) -> void:
	if p == null:
		return
	p.hub.leave_area()
	p.hub.dispose()
	p.realtime.unregister_handler(PresenceService.PREFIX, p.presence.handle_message)
	p.realtime.stop()
	p.realtime.queue_free()
	await p.live.sign_out()


func test_join_a_friend_in_another_area_lands_in_the_friends_instance(
		do_skip: bool = LiveBackend.skip(), skip_reason: String = SKIP_REASON) -> void:
	var a: Player = await _join(_user("A", "hs.an.3a"))
	var b: Player = await _join(_user("B", "hs.binh.3a"))
	var online: Callable = func() -> bool: return a.realtime.is_online() and b.realtime.is_online()
	assert_bool(await _until(online, WAIT_SEC)).override_failure_message("sockets offline (EW_REALTIME_PUBLIC_URL?)").is_true()
	# A's list is loaded first (the friends screen of the running client): `listFriends` carries the status only
	# (PlayerCard), the area comes with `presence.friend.updated` when B changes area — a reload would drop it.
	await a.social.load_friends()
	assert_bool(await _join_until_assigned(b, MATH)).override_failure_message("hub.instance.assigned (B)").is_true()
	assert_bool(await _join_until_assigned(a, HUB)).override_failure_message("hub.instance.assigned (A)").is_true()
	assert_str(b.hub.room.area_id).is_equal(MATH)

	# A's list: B online in the math zone (from the server's presence).
	var in_math: Callable = func() -> bool:
		var f: FriendModel = a.social.store.friend(b.student_id)
		return f != null and f.presence != FriendModel.OFFLINE and f.area_id == MATH
	await _until(in_math, WAIT_SEC)
	var fb: FriendModel = a.social.store.friend(b.student_id)
	print("join-live: B on A's list presence=%s area=%s" % [fb.presence if fb != null else "-", fb.area_id if fb != null else "-"])
	assert_bool(bool(in_math.call())).override_failure_message("B online in %s on A's list (friends?)" % MATH).is_true()
	if not bool(in_math.call()):
		await _dispose(b)
		await _dispose(a)
		return

	# F111-AC-01, AC-03: "Tham gia bạn" → zone change with follow_user_id → B's instance, notice with B's nickname.
	var service: JoinFriendService = JoinFriendService.new(a.hub, a.social)
	service.current_area = func() -> String: return HUB
	service.self_state = func() -> Dictionary: return {"offline": not a.realtime.is_online()}
	service.area_requester = func(area_id: String, args: Dictionary) -> String:
		a.hub.enter_area(area_id, "", String(args.get("follow_user_id", "")))
		return ""
	a.hub.follow_failed.connect(func(code: String) -> void: print("join-live: follow refused %s" % code))
	var notices: Array[Dictionary] = []
	service.notice_requested.connect(func(key: String, args: Dictionary) -> void: notices.append({"key": key, "args": args}))
	assert_str(String(service.availability(b.student_id))).is_empty()
	assert_bool(await service.join(b.student_id)).is_true()
	var same: Callable = func() -> bool: return a.hub.room.room_id == b.hub.room.room_id and a.hub.room.area_id == MATH
	assert_bool(await _until(same, WAIT_SEC)).override_failure_message("A in B's instance (A %s/%s, B %s)" % [
			a.hub.room.area_id, a.hub.room.room_id, b.hub.room.room_id]).is_true()
	var sees: Callable = func() -> bool:
		for eid: Variant in a.hub.room.players.keys():
			if (a.hub.room.players[eid] as PublicPlayerModel).user_id == b.student_id:
				return true
		return false
	assert_bool(await _until(sees, WAIT_SEC)).override_failure_message("A sees B").is_true()
	assert_bool(await _until(func() -> bool: return not notices.is_empty(), 5.0)).is_true()
	if not notices.is_empty():
		assert_str(String(notices[0]["key"])).is_equal(JoinFriendService.KEY_JOINED)
		assert_str(String((notices[0]["args"] as Dictionary).get("nickname", ""))).is_equal(fb.nickname)
	await _dispose(b)
	await _dispose(a)
