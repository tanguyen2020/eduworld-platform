extends GdUnitTestSuite
## T038 live part (F112 quickstart §2 #1, #2, #5, #6, #11 part; F112-AC-01, AC-02, AC-03, AC-07, AC-09, AC-10, AC-14):
## against the backend compose, two friends of one school with real realtime connections in `main_hub`:
## - the HUD chat lists Khu vực, Cả trường, Bạn bè (and the clubs of the student) — never a class / grade tab; A's text
##   on the area channel reaches B (server pipeline + JetStream ack before fan-out, R15/R25);
## - A walks into `learning_zone.math`: the area tab switches to the channel of the new instance and the old one leaves
##   the RAM;
## - A opens the DM with B (`openDirectChannel` `201`, then `200` with the same channel), B gets A's message;
## - B blocks A: A's DM reads frozen ("Cuộc trò chuyện này đang tạm đóng", never who blocked), the old messages stay;
##   the block is lifted and the two made friends again at the end (a block ends a friendship) so the run repeats.
## Skipped unless EDUWORLD_IT_API_BASE_URL is set (LiveBackend; with EDUWORLD_IT_SESSION_DIR the stored sessions are
## resumed). EDUWORLD_IT_CHATHUB_A / _B (optional) pick two friends (defaults `hs.an.3a`, `hs.binh.3a`).

const SKIP_REASON: String = "needs the backend compose and EW_REALTIME_PUBLIC_URL (EDUWORLD_IT_API_BASE_URL)"
const WAIT_SEC: float = 20.0
const HUB: String = "main_hub"
const MATH: String = "learning_zone.math"


class Player:
	extends RefCounted
	var live: LiveBackend = null
	var realtime: GameRealtimeClient = null
	var hub: HubSync = null
	var chat: ChatService = null
	var social: SocialService = null
	var clubs: ClubService = null
	var chat_hub: ChatHubService = null
	var student_id: String = ""


static func _user(suffix: String, fallback: String) -> String:
	var v: String = OS.get_environment("EDUWORLD_IT_CHATHUB_" + suffix)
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
	p.chat = ChatService.new(p.live.api, p.realtime)
	p.chat.store.self_id = p.student_id
	p.social = SocialService.new(p.live.api)
	p.clubs = ClubService.new(p.live.api)
	p.chat_hub = ChatHubService.new(p.chat, p.clubs, p.social, p.hub, null)
	p.realtime.start(p.live.auth.sessions.game_session_id)
	return p


func _dispose(p: Player) -> void:
	if p == null:
		return
	p.chat_hub.leave_all()
	p.hub.leave_area()
	p.hub.dispose()
	p.realtime.unregister_handler(ChatService.PREFIX, p.chat.handle_message)
	p.realtime.stop()
	p.realtime.queue_free()
	await p.live.sign_out()


func _has_text(p: Player, channel: String, text: String) -> bool:
	for m: ChatMessageModel in p.chat.store.visible(channel):
		if m.body == text:
			return true
	return false


## Joins `channel` on both clients (retried while it is being created) and waits until both are in.
func _open_both(a: Player, b: Player, channel: String, kind: String) -> bool:
	await a.chat.open_channel(channel, kind)
	await b.chat.open_channel(channel, kind)
	var both: Callable = func() -> bool:
		a.chat.tick()
		b.chat.tick()
		return a.chat.is_joined(channel) and b.chat.is_joined(channel)
	return await _until(both, WAIT_SEC)


func test_hud_chat_tabs_area_switch_dm_and_block(
		do_skip: bool = LiveBackend.skip(), skip_reason: String = SKIP_REASON) -> void:
	var a: Player = await _join(_user("A", "hs.an.3a"))
	var b: Player = await _join(_user("B", "hs.binh.3a"))
	var online: Callable = func() -> bool: return a.realtime.is_online() and b.realtime.is_online()
	assert_bool(await _until(online, WAIT_SEC)).override_failure_message("sockets offline (EW_REALTIME_PUBLIC_URL?)").is_true()
	await a.social.load_friends()
	await b.social.load_friends()
	assert_object(a.social.store.friend(b.student_id)).override_failure_message("A and B must be friends").is_not_null()
	await a.clubs.load_lists("g1_3")
	await b.clubs.load_lists("g1_3")

	# F112-AC-01, AC-02 (#1): both in main_hub; tabs area / world / friends (+ clubs), no class / grade tab.
	a.hub.enter_area(HUB)
	b.hub.enter_area(HUB)
	var joined: Callable = func() -> bool: return a.hub.room.is_joined() and b.hub.room.is_joined()
	assert_bool(await _until(joined, WAIT_SEC)).override_failure_message("hub.instance.assigned").is_true()
	assert_str(a.hub.room.room_id).is_equal(b.hub.room.room_id)
	await a.chat_hub.refresh()
	await b.chat_hub.refresh()
	var area_ready: Callable = func() -> bool:
		return not a.chat_hub.state.area_channel_id.is_empty() and a.chat_hub.state.area_channel_id == b.chat_hub.state.area_channel_id
	if not bool(area_ready.call()):
		await get_tree().create_timer(1.0).timeout
		await a.chat_hub.refresh()
		await b.chat_hub.refresh()
	print("chathub-live: A tabs %s, area %s" % [a.chat_hub.state.tab_ids(), a.chat_hub.state.area_channel_id])
	assert_bool(bool(area_ready.call())).override_failure_message("same area channel").is_true()
	var kinds: PackedStringArray = []
	for t: PersistentChannelTab in a.chat_hub.state.tabs:
		kinds.append(t.kind)
	assert_bool(PersistentChannelTab.KIND_AREA in kinds).is_true()
	assert_bool(PersistentChannelTab.KIND_WORLD in kinds).is_true()
	assert_bool(PersistentChannelTab.KIND_FRIENDS in kinds).is_true()
	for k: String in kinds:
		assert_bool(k in [PersistentChannelTab.KIND_AREA, PersistentChannelTab.KIND_WORLD, PersistentChannelTab.KIND_CLUB,
				PersistentChannelTab.KIND_FRIENDS, PersistentChannelTab.KIND_DM]).override_failure_message("tab %s" % k).is_true()
	var area: String = a.chat_hub.state.area_channel_id
	assert_bool(await _open_both(a, b, area, ChatChannelModel.TYPE_AREA)).override_failure_message("join area").is_true()
	var hello: String = "Chao khu vuc %d" % (Time.get_ticks_msec() % 100000)
	var sent: ChatMessageModel = a.chat.send_text(area, hello)
	assert_object(sent).is_not_null()
	assert_bool(await _until(func() -> bool: return _has_text(b, area, hello), WAIT_SEC)).override_failure_message(
			"B reads A's area message").is_true()

	# F112-AC-03 (#2): A walks into the math zone — the area tab follows the new instance, the old messages leave.
	a.hub.enter_area(MATH)
	var moved: Callable = func() -> bool: return a.hub.room.area_id == MATH and a.hub.room.is_joined()
	assert_bool(await _until(moved, WAIT_SEC)).is_true()
	var switched: Callable = func() -> bool:
		return not a.chat_hub.state.area_channel_id.is_empty() and a.chat_hub.state.area_channel_id != area
	if not await _until(switched, 5.0):
		await a.chat_hub.refresh()
	assert_bool(await _until(switched, WAIT_SEC)).override_failure_message("area tab follows the zone").is_true()
	assert_object(a.chat.store.channel(area)).override_failure_message("old area channel kept in RAM").is_null()
	# F120-AC-13: the area channel of the new instance may have no row yet (its history answers 404) — the tab stays and
	# the join creates it.
	var fresh: String = a.chat_hub.state.area_channel_id
	await a.chat.open_channel(fresh, ChatChannelModel.TYPE_AREA)
	assert_bool(await _until(func() -> bool:
		a.chat.tick()
		return a.chat.is_joined(fresh), WAIT_SEC)).override_failure_message("join the new area channel").is_true()
	a.hub.enter_area(HUB)

	# F112-AC-07, AC-10 (#5): "Nhắn tin" → openDirectChannel 201 then 200, the same channel; B gets the message.
	var first: Dictionary = await a.chat.open_direct(b.student_id)
	var again: Dictionary = await a.chat.open_direct(b.student_id)
	print("chathub-live: openDirectChannel %d then %d" % [int(first["status"]), int(again["status"])])
	assert_bool(bool(first["ok"]) and bool(again["ok"])).is_true()
	assert_bool(int(first["status"]) in [200, 201]).is_true()
	assert_int(int(again["status"])).is_equal(200)
	var dm: String = (first["channel"] as ChatChannelModel).channel_id
	assert_str((again["channel"] as ChatChannelModel).channel_id).is_equal(dm)
	assert_bool(await a.chat_hub.open_dm(b.student_id)).is_true()
	await b.chat.load_channels()
	assert_bool(await _open_both(a, b, dm, ChatChannelModel.TYPE_DIRECT)).override_failure_message("join DM").is_true()
	var note: String = "Chao ban %d" % (Time.get_ticks_msec() % 100000)
	a.chat.send_text(dm, note)
	assert_bool(await _until(func() -> bool: return _has_text(b, dm, note), WAIT_SEC)).override_failure_message(
			"B reads A's DM").is_true()

	# F112-AC-09 (#6): B blocks A → A's DM frozen with a neutral sentence; the old message stays readable.
	assert_bool((await b.social.block_user(a.student_id)).ok).is_true()
	var frozen: Callable = func() -> bool: return String(a.chat.lock_of(dm).get("key", "")) == "ui.chat.dm.frozen"
	if not await _until(frozen, 5.0):
		await a.chat.load_channels()
	assert_bool(await _until(frozen, WAIT_SEC)).override_failure_message("A's DM frozen (lock %s)" % [a.chat.lock_of(dm)]).is_true()
	assert_bool(_has_text(a, dm, note)).is_true()

	await _restore(a, b)
	await _dispose(b)
	await _dispose(a)


## The block ended the friendship (SOCIAL_SYSTEM §4): unblock and make A and B friends again.
func _restore(a: Player, b: Player) -> void:
	assert_bool((await b.social.unblock_user(a.student_id)).ok).override_failure_message("unblockUser").is_true()
	assert_bool((await a.social.send_friend_request(b.student_id)).ok).override_failure_message("sendFriendRequest").is_true()
	await b.social.load_requests()
	for r: FriendRequestModel in b.social.store.incoming:
		if r.other != null and r.other.user_id == a.student_id:
			assert_bool((await b.social.accept(r)).ok).override_failure_message("acceptFriendRequest").is_true()
	await a.social.load_friends()
	assert_object(a.social.store.friend(b.student_id)).override_failure_message("friends again").is_not_null()
