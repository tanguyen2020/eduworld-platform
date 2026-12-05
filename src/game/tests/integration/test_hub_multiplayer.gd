extends GdUnitTestSuite
## T020 (F092-AC-10, AC-11, AC-19 live part; quickstart #4, #5, #11; TC-TEN-012): against the backend compose, two
## students of one school (A, B) and a student of another tenant (D, `hs.dung.7a`) each with a real realtime connection
## enter the Main Hub (`hub.instance.join`). A and B land in the same instance and see each other (the server lists /
## announces the other player, nickname + avatar only — R16); A walks and B receives A's moves through the snapshots;
## D is put in an instance of D's own tenant and never appears in the instance of A or B, while they stay there.
## Skipped unless EDUWORLD_IT_API_BASE_URL is set (LiveBackend; with EDUWORLD_IT_SESSION_DIR the stored sessions are
## resumed, no password). EDUWORLD_IT_HUB_A / _B / _D (optional) pick the students (defaults `hs.an.3a`, `hs.binh.3a`,
## `hs.dung.7a` as in the quickstart; e.g. `hs.chi.3b` for A keeps the login budget of `hs.an.3a`).

const SKIP_REASON: String = "needs the backend compose and EW_REALTIME_PUBLIC_URL (EDUWORLD_IT_API_BASE_URL)"
const ENV_A: String = "EDUWORLD_IT_HUB_A"
const ENV_B: String = "EDUWORLD_IT_HUB_B"
const ENV_D: String = "EDUWORLD_IT_HUB_D"
const DEFAULT_A: String = "hs.an.3a"
const DEFAULT_B: String = "hs.binh.3a"
const DEFAULT_D: String = "hs.dung.7a"
const AREA: String = "main_hub"
const WAIT_SEC: float = 20.0
## How long D is watched for after everyone joined (snapshots at the room tick rate).
const WATCH_SEC: float = 5.0


class Player:
	extends RefCounted
	var live: LiveBackend = null
	var realtime: GameRealtimeClient = null
	var hub: HubSync = null
	var student_id: String = ""
	var joined: Array[String] = []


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


func _join(username: String) -> Player:
	var p: Player = Player.new()
	p.live = await LiveBackend.sign_in(self, username)
	p.student_id = DataRead.str_of(DataRead.dict_of(AppState.player, "student"), "student_id")
	p.realtime = GameRealtimeClient.new()
	add_child(p.realtime)
	p.realtime.configure(p.live.api, p.live.api.clock)
	p.hub = HubSync.new(p.realtime)
	p.hub.remote_player_joined.connect(func(_eid: int, who: PublicPlayerModel, _s: SnapshotSample) -> void:
		p.joined.append(who.user_id))
	p.realtime.start(p.live.auth.sessions.game_session_id)
	return p


func _dispose(p: Player) -> void:
	if p == null:
		return
	p.hub.leave_area()
	p.hub.dispose()
	p.realtime.stop()
	p.realtime.queue_free()
	await p.live.sign_out()


## The user ids of the other players in `p`'s instance.
func _others(p: Player) -> PackedStringArray:
	var out: PackedStringArray = []
	for eid: Variant in p.hub.room.players.keys():
		out.append((p.hub.room.players[eid] as PublicPlayerModel).user_id)
	return out


func test_two_students_of_one_school_see_each_other_and_another_tenant_never(
		do_skip: bool = LiveBackend.skip(), skip_reason: String = SKIP_REASON) -> void:
	var a: Player = await _join(_user(ENV_A, DEFAULT_A))
	var b: Player = await _join(_user(ENV_B, DEFAULT_B))
	var d: Player = await _join(_user(ENV_D, DEFAULT_D))
	for p: Player in [a, b, d]:
		assert_bool(Uuid.is_valid(p.student_id)).is_true()
	var online: Callable = func() -> bool: return a.realtime.is_online() and b.realtime.is_online() and d.realtime.is_online()
	assert_bool(await _until(online, WAIT_SEC)).override_failure_message("sockets offline (EW_REALTIME_PUBLIC_URL?)").is_true()
	for p: Player in [a, b, d]:
		p.hub.enter_area(AREA)
	var joined: Callable = func() -> bool: return a.hub.room.is_joined() and b.hub.room.is_joined() and d.hub.room.is_joined()
	assert_bool(await _until(joined, WAIT_SEC)).override_failure_message("hub.instance.assigned").is_true()
	print("hub-mp: A room %s eid %d | B room %s eid %d | D room %s eid %d" % [a.hub.room.room_id, a.hub.room.self_eid,
			b.hub.room.room_id, b.hub.room.self_eid, d.hub.room.room_id, d.hub.room.self_eid])

	# F092-AC-10 (quickstart #4): same school → same instance, each sees the other.
	assert_str(b.hub.room.room_id).is_equal(a.hub.room.room_id)
	var see: Callable = func() -> bool: return b.student_id in _others(a) and a.student_id in _others(b)
	assert_bool(await _until(see, WAIT_SEC)).override_failure_message("A and B see each other (A sees %s, B sees %s)" % [_others(a), _others(b)]).is_true()
	# R16: the other player carries a nickname and an avatar, never a real name / school / grade.
	var seen: PublicPlayerModel = null
	for eid: Variant in b.hub.room.players.keys():
		if (b.hub.room.players[eid] as PublicPlayerModel).user_id == a.student_id:
			seen = b.hub.room.players[eid] as PublicPlayerModel
	assert_object(seen).is_not_null()
	if seen != null:
		assert_str(seen.nickname).is_not_empty()

	# F092-AC-11 (quickstart #5 part): A walks; B receives A's position through the snapshots.
	var a_eid: int = a.hub.room.self_eid
	var start: Vector3 = a.hub.room.spawn
	var sent: int = 0
	for i: int in 30:
		var pos: Vector3 = start + Vector3(0.1 * float(i + 1), 0.0, 0.0)
		if a.hub.update_local(pos, 90.0, "walk", Time.get_ticks_msec()):
			sent += 1
		await get_tree().create_timer(0.11).timeout
	assert_int(sent).is_greater(0)
	var moved: Callable = func() -> bool:
		var st: Dictionary = b.hub.remote_state(a_eid, b.realtime.server_now_ms())
		return not st.is_empty() and (st.get("p", start) as Vector3).distance_to(start) > 0.5
	assert_bool(await _until(moved, WAIT_SEC)).override_failure_message("B sees A move").is_true()

	# F092-AC-19 / TC-TEN-012 (quickstart #11): D is in another instance and never appears for A or B.
	assert_str(d.hub.room.room_id).is_not_equal(a.hub.room.room_id)
	var end: int = Time.get_ticks_msec() + int(WATCH_SEC * 1000.0)
	while Time.get_ticks_msec() < end:
		assert_bool(d.student_id in _others(a) or d.student_id in _others(b)).override_failure_message(
				"another tenant's student in the instance").is_false()
		await get_tree().process_frame
	assert_bool(d.student_id in a.joined or d.student_id in b.joined).is_false()
	assert_bool(a.student_id in _others(d) or b.student_id in _others(d)).is_false()

	await _dispose(d)
	await _dispose(b)
	await _dispose(a)
