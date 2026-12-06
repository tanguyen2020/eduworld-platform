extends Node
## TEST-ONLY (AGENTS R17) worker of tools/live_world.gd: drives the REAL game client on the backend compose and checks
## what the quickstarts ask of "client Godot nối stack". Nothing here ships (tools/* is excluded from every export).
## Checks print `LIVE_CHECK ok|FAIL <step>.<name> <detail>`; requests the client sent are recorded (method + path,
## no header, no body) through a transport wrapper so a step can prove a route was (not) called.

const ENV_SESSION_DIR: String = "EDUWORLD_IT_SESSION_DIR"
const ENV_PASSWORD: String = "EDUWORLD_IT_STUDENT_PASSWORD"
const BOOT_SCENE: String = "res://scenes/bootstrap/Boot.tscn"
const SIGN_IN_TIMEOUT_SEC: float = 120.0
const SETTLE_FRAMES: int = 30
const JPG_QUALITY: float = 0.88
const S: Script = preload("res://scripts/core/game_state_machine.gd")

var user: String = ""
var out_dir: String = ""
var steps: PackedStringArray = []
var tag: String = "live"
var failures: int = 0
var checks: int = 0
var recorder: Recorder = null
var storage: SecureStorage = null
var _handled: Dictionary = {}


## Wraps the real HTTP pool and keeps "METHOD /path" of every request (path without the base URL and query).
class Recorder:
	extends HttpTransport
	var inner: HttpTransport = null
	var base_url: String = ""
	var sent: PackedStringArray = []

	func send(method: HTTPClient.Method, url: String, headers: PackedStringArray, body: String) -> HttpTransport.Response:
		var names: PackedStringArray = ["GET", "HEAD", "POST", "PUT", "DELETE", "OPTIONS", "TRACE", "CONNECT", "PATCH"]
		sent.append("%s %s" % [names[int(method)], url.trim_prefix(base_url).split("?")[0]])
		return await inner.send(method, url, headers, body)

	func count(prefix: String) -> int:
		var n: int = 0
		for line: String in sent:
			if line.begins_with(prefix):
				n += 1
		return n


## A SecureStorage that persists in RAM only for this run but reports itself as persistent, so AuthService behaves as on
## a personal device (resume, close keeps the session) — the record is written back to EDUWORLD_IT_SESSION_DIR.
class RunStorage:
	extends SecureStorage
	var data: Dictionary = {}

	func adapter_name() -> String:
		return "live_run"

	func is_memory_only() -> bool:
		return false

	func save(key: String, bytes: PackedByteArray) -> Error:
		data[key] = bytes.duplicate()
		last_error_code = CODE_OK
		return OK

	func load(key: String) -> PackedByteArray:
		if not data.has(key):
			last_error_code = CODE_NOT_FOUND
			return PackedByteArray()
		last_error_code = CODE_OK
		return (data[key] as PackedByteArray).duplicate()

	func erase(key: String) -> Error:
		data.erase(key)
		return OK


func run(args: PackedStringArray) -> int:
	process_mode = Node.PROCESS_MODE_ALWAYS
	for a: String in args:
		if a.begins_with("--user="):
			user = a.trim_prefix("--user=")
		elif a.begins_with("--out="):
			out_dir = a.trim_prefix("--out=")
		elif a.begins_with("--steps="):
			steps = a.trim_prefix("--steps=").split(",", false)
		elif a.begins_with("--tag="):
			tag = a.trim_prefix("--tag=")
	if user.is_empty() or out_dir.is_empty():
		printerr("live_world: --user and --out are required")
		return 2
	DirAccess.make_dir_recursive_absolute(out_dir)
	DisplayServer.window_set_size(Vector2i(1280, 720))
	get_tree().root.size = Vector2i(1280, 720)
	for i: int in 3:
		await get_tree().process_frame
	if not await _sign_in():
		_save_session()
		return 2
	for step: String in steps:
		print("live_world: step %s" % step)
		if has_method("step_" + step):
			await call("step_" + step)
		else:
			check(step, "exists", false, "no such step")
	await _sign_out()
	print("live_world: %d checks, %d failed; %d requests" % [checks, failures, recorder.sent.size()])
	return 0 if failures == 0 else 1


# ---------- helpers ----------

func check(step: String, what: String, ok: bool, detail: Variant = "") -> bool:
	checks += 1
	if not ok:
		failures += 1
	print("LIVE_CHECK %s %s.%s %s" % ["ok" if ok else "FAIL", step, what, str(detail)])
	return ok


func frames(n: int) -> void:
	for i: int in n:
		await get_tree().process_frame


func until(condition: Callable, seconds: float) -> bool:
	var end: int = Time.get_ticks_msec() + int(seconds * 1000.0)
	while Time.get_ticks_msec() < end:
		if bool(condition.call()):
			return true
		await get_tree().process_frame
	return bool(condition.call())


func shot(name: String) -> void:
	await frames(SETTLE_FRAMES)
	await RenderingServer.frame_post_draw
	var image: Image = get_tree().root.get_texture().get_image()
	var file: String = out_dir.path_join("%s-%s-%s-1280x720-%s.jpg" % [name, tag, user.replace(".", ""), TranslationServer.get_locale().substr(0, 2)])
	image.save_jpg(file, JPG_QUALITY)
	print("live_world: shot %s" % file)


func world() -> Node:
	var scene: Node = get_tree().current_scene
	return scene if scene != null and scene.get("zone") != null else null


func zone() -> ZoneRoot:
	var w: Node = world()
	return w.get("zone") as ZoneRoot if w != null else null


func hud() -> CanvasLayer:
	var w: Node = world()
	return w.find_child("MainHud", true, false) as CanvasLayer if w != null else null


func open_screen(screen_id: StringName, args: Dictionary = {}) -> Control:
	EventBus.ui_requested.emit(screen_id, args)
	await frames(10)
	var w: Node = world()
	return (w.get("panels") as Dictionary).get(screen_id) as Control if w != null else null


func close_screen(screen_id: StringName) -> void:
	var w: Node = world()
	if w != null:
		w.call("_close_panel", screen_id)
	await frames(10)


## Coroutine: walks the player like a student (stick input relative to the camera) towards `target`; the distance left.
func walk_to(target: Vector3, radius: float, seconds: float) -> float:
	var p: CharacterBody3D = zone().player
	var rig: Node = p.get("camera_rig") as Node
	var end: int = Time.get_ticks_msec() + int(seconds * 1000.0)
	var d: Vector3 = target - p.global_position
	d.y = 0.0
	while d.length() > radius and Time.get_ticks_msec() < end:
		var yaw: float = float(rig.call("yaw")) if rig != null else 0.0
		var forward: Vector3 = Vector3(0.0, 0.0, -1.0).rotated(Vector3.UP, yaw)
		var right: Vector3 = Vector3(1.0, 0.0, 0.0).rotated(Vector3.UP, yaw)
		var dir: Vector3 = d.normalized()
		p.call("set_move_input", Vector2(dir.dot(right), dir.dot(forward)).normalized())
		await get_tree().physics_frame
		d = target - p.global_position
		d.y = 0.0
	p.call("set_move_input", Vector2.ZERO)
	await frames(3)
	return d.length()


## Coroutine: SceneRouter.request_area like a wind gate / the World Map; true when the zone swapped to `area_id`.
func travel(area_id: String, portal_id: String = "") -> bool:
	var started: int = Time.get_ticks_msec()
	var err: Error = await SceneRouter.request_area(area_id, portal_id)
	if err != OK:
		return false
	var swapped: bool = await until(func() -> bool: return zone() != null and zone().area_id == area_id and zone().player != null, 30.0)
	print("live_world: travel %s → %s in %d ms" % [portal_id, area_id, Time.get_ticks_msec() - started])
	return swapped


# ---------- sign-in / sign-out ----------

func _session_path() -> String:
	var dir: String = OS.get_environment(ENV_SESSION_DIR)
	return "" if dir.is_empty() else dir.path_join("%s.json" % user)


func _sign_in() -> bool:
	var auth: Node = AuthService
	if not await until(func() -> bool: return auth.get("api") != null, 10.0):
		printerr("live_world: AuthService did not set up")
		return false
	recorder = Recorder.new()
	recorder.inner = ApiClient.transport
	recorder.base_url = ApiClient.base_url
	ApiClient.transport = recorder
	storage = RunStorage.new()
	var record: Dictionary = {}
	var path: String = _session_path()
	if not path.is_empty() and FileAccess.file_exists(path):
		var parsed: Variant = JSON.parse_string(FileAccess.get_file_as_string(path))
		record = parsed as Dictionary if parsed is Dictionary else {}
	var store: SessionStore = SessionStore.new(storage)
	if not String(record.get("refresh_token", "")).is_empty():
		if String(record.get("device_id", "")) != ApiClient.device_id:
			printerr("live_world: run with --device-id=%s (the device of the stored session)" % String(record.get("device_id", "")))
			return false
		store.save(String(record["refresh_token"]), String(record.get("tenant_id", "")))
	auth.set("session_store", store)
	auth.connect("state_changed", _on_state)
	get_tree().change_scene_to_file(BOOT_SCENE)
	var done: bool = await until(func() -> bool:
		return int(auth.get("state")) in [S.State.IN_WORLD, S.State.CHARACTER_CREATION] and world_or_creation(), SIGN_IN_TIMEOUT_SEC)
	if not done:
		printerr("live_world: not in the world (state %s)" % S.State.keys()[int(auth.get("state"))])
		return false
	_save_session()
	print("live_world: %s in state %s, tenant %s" % [user, S.State.keys()[int(auth.get("state"))], String(AppState.player.get("tenant_id", ""))])
	if int(auth.get("state")) == S.State.IN_WORLD:
		await until(func() -> bool: return zone() != null and zone().player != null, 30.0)
		var w: Node = world()
		var bench: Control = w.get("_benchmark") as Control
		await until(func() -> bool: return bench == null or not bench.visible, 90.0)
	await frames(SETTLE_FRAMES)
	return true


func world_or_creation() -> bool:
	var scene: Node = get_tree().current_scene
	return scene != null and (scene.get("zone") != null or scene.scene_file_path.ends_with("CharacterCreation.tscn"))


func _on_state(next: int) -> void:
	var auth: Node = AuthService
	match next:
		S.State.RESUME_CONFIRM:
			print("live_world: resume with the stored session (no password)")
			auth.call_deferred("continue_resume")
		S.State.TAKEOVER_CONFIRM:
			print("live_world: take over the session of another device")
			auth.call_deferred("confirm_takeover")
		S.State.LOGIN:
			if _handled.has("login"):
				return
			_handled["login"] = true
			var password: String = OS.get_environment(ENV_PASSWORD)
			if password.is_empty():
				printerr("live_world: the stored session is not valid and no password is set")
				return
			print("live_world: password login of %s at %s" % [user, Time.get_datetime_string_from_system(true)])
			auth.call_deferred("login", user, password)
		S.State.CURFEW, S.State.ACCOUNT_BLOCKED, S.State.NOT_STUDENT, S.State.NOT_PROVISIONED, S.State.FORCE_UPDATE:
			printerr("live_world: stopped in state %s" % S.State.keys()[next])


func _save_session() -> void:
	var path: String = _session_path()
	if path.is_empty() or storage == null:
		return
	var record: Dictionary = SessionStore.new(storage).load_record()
	if record.is_empty():
		return
	var data: Dictionary = {}
	if FileAccess.file_exists(path):
		var parsed: Variant = JSON.parse_string(FileAccess.get_file_as_string(path))
		data = parsed as Dictionary if parsed is Dictionary else {}
	data["device_id"] = ApiClient.device_id
	data["refresh_token"] = String(record["refresh_token"])
	data["tenant_id"] = String(record["tenant_id"])
	var f: FileAccess = FileAccess.open(path, FileAccess.WRITE)
	if f != null:
		f.store_string(JSON.stringify(data))
		f.close()


## Like closing the game on a personal device: `endGameSession` only, the stored session kept and written back.
func _sign_out() -> void:
	_save_session()
	var sessions: Object = AuthService.get("sessions")
	if sessions != null and bool(AuthService.get("signed_in")):
		await sessions.call("end")
	_save_session()


# ---------- steps ----------

## Bootstrap and Quảng trường Tia Sáng after sign-in.
func step_hub() -> void:
	var z: ZoneRoot = zone()
	check("hub", "in_world", z != null and z.player != null, z.area_id if z != null else "no zone")
	check("hub", "flags", true, JSON.stringify(AppState.feature_flags))
	check("hub", "player", true, JSON.stringify({"grade_band": AppState.grade_band,
			"is_common_tenant": AppState.player.get("is_common_tenant"),
			"school_virtual": (AppState.player.get("school", {}) as Dictionary).get("is_virtual") if AppState.player.get("school") is Dictionary else null}))
	await shot("live_hub")


## F141 quickstart §2 step 2 (F141-AC-03…AC-07) on the stack, flag `learning.school_assignments_in_game` off: no HUD
## "Nhà trường giao", "Việc tiếp theo" = explore, Mây's guide 2 steps, journal without the school tab (opens "Đang
## làm" even when asked for `assigned`), the hub board hidden, no `listMyAssignments` request.
func step_f141_hidden() -> void:
	const FLAG: String = "learning.school_assignments_in_game"
	var flag: Variant = AppState.feature_flags.get(FLAG)
	check("f141", "flag_off_in_bootstrap", flag == false, "%s = %s" % [FLAG, str(flag)])
	var h: CanvasLayer = hud()
	var chip: Button = h.find_child("AssignmentsChip", true, false) as Button
	check("f141", "hud_no_school_button", chip != null and not chip.visible, "AssignmentsChip visible=%s" % (str(chip.visible) if chip != null else "missing"))
	var card: Button = h.find_child("NextStepButton", true, false) as Button
	check("f141", "next_step_explore", card != null and card.text == tr("ui.next_step.explore"), card.text if card != null else "missing")
	var board: Node3D = zone().get_node_or_null("Interactables/SchoolAssignmentsBoard") as Node3D
	check("f141", "hub_board_hidden", board != null and not board.visible, "board %s" % ("missing" if board == null else "visible=" + str(board.visible)))
	await shot("f141-02-hub_flag_off")
	h.call("start_onboarding")
	await frames(5)
	var hint: OnboardingHint = h.call("onboarding") as OnboardingHint
	check("f141", "guide_two_steps", hint != null and hint.guide.count() == 2, hint.guide.count() if hint != null else "no hint")
	await shot("f141-02-guide_step1")
	if hint != null:
		hint.skip()
	await frames(5)
	var journal: Control = await open_screen(&"quest_journal", {"tab": "assigned"})
	await frames(20)
	var tab_assigned: Control = journal.find_child("TabAssigned", true, false) as Control if journal != null else null
	check("f141", "journal_opens_active", journal != null and String(journal.get("tab")) == "active", journal.get("tab") if journal != null else "no journal")
	check("f141", "journal_no_school_tab", tab_assigned != null and not tab_assigned.visible, "TabAssigned visible=%s" % (str(tab_assigned.visible) if tab_assigned != null else "missing"))
	await shot("f141-02-journal_flag_off")
	await close_screen(&"quest_journal")
	var inbox: Control = await open_screen(&"notification_inbox")
	await frames(30)
	if inbox != null and inbox.has_method("row_texts"):
		check("f141", "inbox_rows", true, inbox.call("row_texts"))
	await shot("f141-02-inbox_flag_off")
	await close_screen(&"notification_inbox")
	check("f141", "no_list_my_assignments", recorder.count("GET /learning/my-assignments") == 0,
			"%d calls; %d requests in the run" % [recorder.count("GET /learning/my-assignments"), recorder.sent.size()])


func _interactable(z: ZoneRoot, id: String) -> Interactable:
	for n: Node in z.find_children("*", "Interactable", true, false):
		if (n as Interactable).interactable_id == id:
			return n as Interactable
	return null


func _portal_to(z: ZoneRoot, area_id: String) -> AreaPortal:
	for n: Node in z.find_children("*", "AreaPortal", true, false):
		if (n as AreaPortal).target_area_id == area_id:
			return n as AreaPortal
	return null


## Coroutine: interacts with the wind gate of the current zone towards `area_id`; ms until the new zone has its player
## (-1 when it never swapped).
func _through_gate(area_id: String) -> int:
	var portal: AreaPortal = _portal_to(zone(), area_id)
	if portal == null:
		return -1
	var started: int = Time.get_ticks_msec()
	portal.interact()
	var ok: bool = await until(func() -> bool: return zone() != null and zone().area_id == area_id and zone().player != null \
			and not SceneRouter.is_changing_area(), 30.0)
	await frames(5)
	return Time.get_ticks_msec() - started if ok else -1


## The playing music player of AudioDirector and its position (s).
func _music_position() -> float:
	var players: Array = AudioDirector.get("_music_players") as Array
	var active: int = int(AudioDirector.get("_music_active"))
	var p: AudioStreamPlayer = players[active] as AudioStreamPlayer if active < players.size() else null
	return p.get_playback_position() if p != null and p.playing else -1.0


## F071 quickstart §2 #12, #13 on the stack (DEV-WEB-MID stands in: this PC, Compatibility renderer — ADR-0101): wind
## gate Main Hub → Vương quốc Số within `area_transition_max` (< 5 s), the World Map (picture tiles for g1_3, locked
## areas with their conditions, %), Ông Số's dialogue and its actions, one tap on the map back to the hub.
func step_f071() -> void:
	var map: Control = await open_screen(&"world_map")
	await until(func() -> bool: return map != null and map.get("model") != null, 15.0)
	var model: WorldMapModel = map.get("model") as WorldMapModel if map != null else null
	var summary: Array = []
	if model != null:
		for e: Dictionary in model.entries:
			var reqs: Array = (e.get("requirements", []) as Array).map(func(r: Variant) -> String: return WorldMapModel.requirement_text(r as Dictionary))
			summary.append("%s:%s:%s%s" % [e.get("area_id"), "open" if bool(e.get("accessible", false)) else "locked",
					"" if float(e.get("pct", -1.0)) < 0.0 else "%d%%" % int(e.get("pct")), "" if reqs.is_empty() else " (" + "; ".join(PackedStringArray(reqs)) + ")"])
	check("f071", "world_map_picture_mode_g1_3", model != null and model.picture_mode == (AppState.grade_band == "g1_3"), "picture=%s band=%s" % [model.picture_mode if model != null else "-", AppState.grade_band])
	check("f071", "world_map_entries", model != null and model.entries.size() > 0, ", ".join(PackedStringArray(summary.map(func(x: Variant) -> String: return String(x)))))
	await shot("f071-12-world_map")
	await close_screen(&"world_map")
	var ms: int = await _through_gate("learning_zone.math")
	check("f071", "gate_hub_to_math_under_5s", ms >= 0 and ms < 5000, "%d ms (area_transition_max < 5 s)" % ms)
	await shot("f071-12-math_zone_after_gate")
	var npc: Interactable = _interactable(zone(), "npc.mr_numbers")
	check("f071", "npc_mr_numbers_present", npc != null)
	if npc != null:
		zone().player.global_position = npc.global_position + Vector3(0.0, 0.0, 1.5)
		await frames(10)
		var at: Vector3 = zone().player.global_position
		npc.interact()
		await frames(5)
		var bubble: Control = (world().get("panels") as Dictionary).get(&"npc_dialogue") as Control
		var shown: bool = await until(func() -> bool: return bubble != null and bubble.visible and not String((bubble.find_child("Body", true, false) as Label).text).is_empty(), 15.0)
		var body: Label = bubble.find_child("Body", true, false) as Label if bubble != null else null
		check("f071", "npc_dialogue_served", shown, body.text if body != null else "no bubble")
		await shot("f071-13-npc_dialogue")
		# Walk the dialogue like a student: take the first choice / "Tiếp" until an activity opens or it ends.
		var opened: StringName = &""
		for i: int in 8:
			if bubble == null or not bubble.visible:
				break
			var runner: DialogueRunner = bubble.get("runner") as DialogueRunner
			if runner.is_finished():
				var left: int = (bubble.find_child("Choices", true, false) as Control).get_child_count()
				check("f071", "npc_action_failed_shows_fallback_only", body.text == tr(DialogueActions.NOTICE_UNAVAILABLE) and left == 0,
						"\"%s\", %d choice buttons left" % [body.text, left])
				await shot("f071-13-npc_fallback")
				await bubble.call("_on_next")
				break
			var choices: Array[Dictionary] = runner.visible_choices()
			print("live_world: dialogue node '%s' choices %s" % [body.text, str(choices.map(func(c: Dictionary) -> String: return DialogueRunner.text_of(c)))])
			if not choices.is_empty():
				await bubble.call("_on_choice", 0)
			else:
				await bubble.call("_on_next")
			await frames(15)
			var open_now: StringName = world().get("open_screen") as StringName
			if open_now in [&"activity_host", &"minigame_host"]:
				opened = open_now
				break
		check("f071", "npc_action", true, "opened %s" % (String(opened) if not opened.is_empty() else "nothing (dialogue ended)"))
		if not opened.is_empty():
			await frames(60)
			await shot("f071-13-npc_activity_opened")
			await close_screen(opened)
			await frames(20)
			var back: float = zone().player.global_position.distance_to(at)
			var open_after: StringName = world().get("open_screen") as StringName
			check("f071", "back_next_to_npc_nothing_chained", back < 3.0 and open_after.is_empty(), "%.2f m from the NPC spot, open_screen '%s'" % [back, open_after])
	var map2: Control = await open_screen(&"world_map")
	await until(func() -> bool: return map2 != null and map2.get("model") != null, 15.0)
	await frames(10)
	var tile: Button = map2.find_child("Tile_main_hub", true, false) as Button if map2 != null else null
	if tile == null and map2 != null:
		map2.emit_signal("travel_requested", "main_hub")
	else:
		var started: int = Time.get_ticks_msec()
		tile.pressed.emit()
		await until(func() -> bool: return zone() != null and zone().area_id == "main_hub" and zone().player != null and not SceneRouter.is_changing_area(), 30.0)
		check("f071", "one_tap_map_travel_home", zone().area_id == "main_hub", "%d ms" % (Time.get_ticks_msec() - started))
	await until(func() -> bool: return zone() != null and zone().area_id == "main_hub", 30.0)
	await frames(20)


## F137 quickstart §2 #2, #3, #12, #13, #14, #15, #20 on the stack (audio driver Dummy = a machine without output, #14).
func step_f137() -> void:
	var events: Array[String] = []
	var on_music: Callable = func(id: String) -> void: events.append("music:" + id)
	AudioDirector.music_changed.connect(on_music)
	var hub_music: String = String(AudioDirector.get("music_id"))
	check("f137", "hub_music_and_ambience", not hub_music.is_empty(), "music %s, ambience %s" % [hub_music, AudioDirector.get("ambience_id")])
	await frames(120)
	var pos_before: float = _music_position()
	var ms: int = await _through_gate("learning_zone.math")
	await frames(30)
	var zone_music: String = String(AudioDirector.get("music_id"))
	check("f137", "zone_music_after_gate", ms >= 0 and zone_music != hub_music and not zone_music.is_empty(),
			"%s → %s (crossfade %.1f s), ambience %s" % [hub_music, zone_music, AudioDirector.get("crossfade_seconds"), AudioDirector.get("ambience_id")])
	# #3: panels keep the zone music, UI sounds play.
	var played_before: int = (AudioDirector.get("played") as Array).size()
	for screen: StringName in [&"world_map", &"inventory", &"settings"]:
		await open_screen(screen)
		await frames(20)
		await close_screen(screen)
	var ui_sounds: Array = (AudioDirector.get("played") as Array).slice(played_before)
	check("f137", "panels_keep_zone_music", String(AudioDirector.get("music_id")) == zone_music, "music %s, sounds %s" % [AudioDirector.get("music_id"), str(ui_sounds)])
	# #2: back to the hub ("Về Quảng trường") crossfades to the hub music (another id → it starts again, F137-AC-02);
	# entering the hub again from the hub (same id) must not restart it.
	var h: CanvasLayer = hud()
	h.emit_signal("home_pressed")
	await until(func() -> bool: return zone() != null and zone().area_id == "main_hub" and zone().player != null and not SceneRouter.is_changing_area(), 30.0)
	await frames(240)
	var pos_back: float = _music_position()
	var again: bool = await travel("main_hub")
	await frames(60)
	var pos_again: float = _music_position()
	check("f137", "hub_music_back_and_same_zone_not_restarted", String(AudioDirector.get("music_id")) == hub_music and again and pos_again > pos_back,
			"music %s; before the gate %.1f s, back in the hub %.1f s, re-entered the hub %.1f s; changes %s" % [AudioDirector.get("music_id"), pos_before, pos_back, pos_again, str(events)])
	# #12: volume 0 → silent, 50 % → back (restored afterwards).
	var music_vol: float = float((Settings.get("volumes") as Dictionary).get("music", 1.0))
	Settings.set_volume("music", 0.0)
	await frames(3)
	var silent: bool = AudioDirector.bus_silent(&"Music")
	Settings.set_volume("music", 0.5)
	await frames(3)
	var half: bool = not AudioDirector.bus_silent(&"Music") and is_equal_approx(AudioDirector.bus_volume("music"), 0.5)
	Settings.set_volume("music", music_vol)
	check("f137", "music_volume_0_then_50", silent and half, "0 %% silent=%s, 50 %% audible=%s (restored %.2f)" % [silent, half, music_vol])
	# #13: focus out (browser tab / app in background) → music silenced; back → returns.
	AudioDirector.notification(Node.NOTIFICATION_APPLICATION_FOCUS_OUT)
	await frames(3)
	var bg: bool = AudioDirector.music_ducked()
	var bell: bool = AudioDirector.play(&"notification")
	AudioDirector.notification(Node.NOTIFICATION_APPLICATION_FOCUS_IN)
	await frames(3)
	check("f137", "background_silences_music_and_bells", bg and not bell and not AudioDirector.music_ducked(), "ducked in background=%s, bell played=%s, back=%s" % [bg, bell, not AudioDirector.music_ducked()])
	# #15: own footsteps while running; off → none (setting restored).
	var steps_on: int = await _footsteps_while_running()
	var saved: int = int(Settings.get("footsteps"))
	Settings.set_footsteps(false)
	var steps_off: int = await _footsteps_while_running()
	Settings.set("footsteps", saved)
	Settings.call("save")
	check("f137", "footsteps_on_then_off", (steps_on > 0 or not Settings.footsteps_enabled()) and steps_off == 0,
			"preset %s: on %d, switched off %d" % [QualityManager.preset, steps_on, steps_off])
	# #20: Cài đặt → Thông tin → Giấy phép lists the audio packs from the manifest.
	var settings: Control = await open_screen(&"settings")
	settings.call("show_licenses")
	await frames(15)
	var text: String = (settings.find_child("LicenseText", true, false) as Label).text
	check("f137", "license_page_audio", text.contains("Âm thanh") or text.to_lower().contains("audio"), text.substr(0, 160).replace("\n", " | "))
	await shot("f137-20-licenses")
	settings.call("show_main")
	await close_screen(&"settings")
	AudioDirector.music_changed.disconnect(on_music)
	check("f137", "no_audio_errors", (AudioDirector.get("decode_failed_counts") as Dictionary).is_empty(), "missing %s, decode failed %s" % [AudioDirector.get("missing_counts"), AudioDirector.get("decode_failed_counts")])


func _footsteps_while_running() -> int:
	var before: int = (AudioDirector.get("played") as Array).size()
	var p: CharacterBody3D = zone().player
	p.call("set_move_input", Vector2(0.0, 1.0))
	await frames(90)
	p.call("set_move_input", Vector2(0.0, -1.0))
	await frames(90)
	p.call("set_move_input", Vector2.ZERO)
	await frames(10)
	# The run ends near the south wall of the hub (z ≈ 27, the camera pulled into the head there): back to the spawn.
	zone().return_home()
	await frames(10)
	var n: int = 0
	for e: Variant in (AudioDirector.get("played") as Array).slice(before):
		if String(e).begins_with("footstep"):
			n += 1
	return n


## F138 quickstart §2 #7, #9, #11 on the stack: the avatar of the server profile in the hub, the clips (jump/fall/land,
## sit, emotes wave/clap) on the release kit, the wardrobe preview, the graphics licences from the manifest.
func step_f138() -> void:
	var p: CharacterBody3D = zone().player
	_camera_check("f138")
	var avatar: Node3D = p.get("avatar") as Node3D
	var services: ServiceLocator = AppState.get_services()
	var model: AvatarConfigModel = services.profile.avatar_config()
	var config: Dictionary = model.to_dict() if model != null else {}
	check("f138", "avatar_from_profile", avatar != null and not config.is_empty(), "%s %s" % [avatar.get_class() if avatar != null else "-", JSON.stringify(config).substr(0, 200)])
	var driver: AnimDriver = p.get("anim_driver") as AnimDriver
	var wheel: EmoteWheel = world().find_child("EmoteWheel", true, false) as EmoteWheel
	var seen: Dictionary = {}
	for emote: String in ["emote_wave", "emote_clap"]:
		if wheel != null and emote in wheel.shown_emotes():
			wheel.choose(emote)
		else:
			driver.play_emote(emote)
		await frames(20)
		seen[emote] = String(driver.state)
		await shot("f138-09-emote_" + emote)
		await frames(90)
	check("f138", "emotes_play", seen.values().all(func(s: Variant) -> bool: return String(s) != "idle"), str(seen) + (" wheel " + str(wheel.shown_emotes()) if wheel != null else ""))
	p.call("request_jump")
	var states: Array[String] = []
	for i: int in 90:
		await get_tree().physics_frame
		var s: String = String(driver.state)
		if states.is_empty() or states[states.size() - 1] != s:
			states.append(s)
	check("f138", "jump_fall_land", states.size() >= 2, " → ".join(PackedStringArray(states)))
	var studio: Control = await open_screen(&"wardrobe")
	await frames(40)
	await shot("f138-07-wardrobe_preview")
	await close_screen(&"wardrobe")
	var settings: Control = await open_screen(&"settings")
	settings.call("show_licenses")
	await frames(15)
	var text: String = (settings.find_child("LicenseText", true, false) as Label).text
	check("f138", "license_page_graphics", text.contains("Kenney"), "Kenney %s" % text.contains("Kenney"))
	settings.call("show_main")
	await close_screen(&"settings")


## F140 quickstart §2 #4–#6 on the stack: into Vườn Bạn Bè (real enterWorldArea), the playground built, sit on a bench,
## a picnic table and a swing with no server call, walk to the corner without getting stuck.
func step_f140() -> void:
	var ok: bool = await travel("social_zone")
	check("f140", "enter_social_zone", ok, zone().area_id if zone() != null else "-")
	if not ok:
		return
	await frames(60)
	var playground: Node = zone().find_child("Playground*", true, false)
	check("f140", "playground_present", playground != null, playground.name if playground != null else "missing")
	await shot("f140-04-social_zone_spawn")
	var p: CharacterBody3D = zone().player
	var start: Vector3 = p.global_position
	for id: String in ["playground.bench_east.0", "playground.picnic.0", "playground.swing.0"]:
		var seat: Interactable = _interactable(zone(), id)
		if seat == null:
			check("f140", "seat_" + id, false, "missing")
			continue
		p.global_position = seat.global_position + Vector3(0.0, 0.2, 1.0)
		await frames(10)
		var sent: int = recorder.sent.size()
		seat.interact()
		await frames(30)
		var driver: AnimDriver = p.get("anim_driver") as AnimDriver
		check("f140", "sit_" + id, bool(p.get("seated")) and recorder.sent.size() == sent,
				"seated=%s anim=%s requests during sit %d" % [p.get("seated"), driver.state if driver != null else "-", recorder.sent.size() - sent])
		await shot("f140-06-" + id.replace("playground.", "sit_").replace(".", "_"))
		p.call("stand_up")
	p.global_position = start
	await frames(10)
	var from: Vector3 = p.global_position
	p.call("set_move_input", Vector2(0.7, 0.7))
	await frames(240)
	p.call("set_move_input", Vector2.ZERO)
	await frames(10)
	check("f140", "walks_not_stuck", from.distance_to(p.global_position) > 3.0, "moved %.1f m to %s" % [from.distance_to(p.global_position), p.global_position])
	await shot("f140-05-walked_into_the_playground")
	hud().emit_signal("home_pressed")
	await until(func() -> bool: return zone() != null and zone().area_id == "main_hub" and zone().player != null and not SceneRouter.is_changing_area(), 30.0)
	await frames(20)


## F141 quickstart §2 step 9 (F141-AC-18, AC-19) for a student of the tenant `common`: chat tabs without "Cả trường"
## ("Cộng đồng" / "Community"), no school name on the badge/profile.
func step_f141_common() -> void:
	check("f141c", "common_tenant", AppState.player.get("is_common_tenant") == true, "is_common_tenant=%s" % AppState.player.get("is_common_tenant"))
	var chat: Control = await open_screen(&"chat")
	await frames(60)
	var titles: PackedStringArray = []
	for b: Node in chat.find_children("*", "Button", true, false):
		if (b as Button).is_visible_in_tree() and not (b as Button).text.is_empty():
			titles.append((b as Button).text)
	# TenantWording makes tr("ui.chat.hub.tab.world") itself read the community variant: compare the shown wording.
	check("f141c", "chat_no_whole_school_tab", not titles.has("Cả trường") and titles.has("Cộng đồng") and tr("ui.chat.hub.tab.world") == tr("ui.chat.hub.tab.community"), ", ".join(titles))
	await shot("f141-09-chat_common")
	await close_screen(&"chat")
	var badge: Control = hud().find_child("PlayerBadge", true, false) as Control
	var texts: PackedStringArray = []
	for l: Node in badge.find_children("*", "Label", true, false):
		texts.append((l as Label).text)
	check("f141c", "badge_no_school_name", not " ".join(texts).contains("EduWorld chung") and not " ".join(texts).contains("Trường"), " | ".join(texts))
	Settings.set_locale("en-US", false)
	await frames(10)
	var chat_en: Control = await open_screen(&"chat")
	await frames(40)
	var en: PackedStringArray = []
	for b: Node in chat_en.find_children("*", "Button", true, false):
		if (b as Button).is_visible_in_tree() and not (b as Button).text.is_empty():
			en.append((b as Button).text)
	check("f141c", "chat_en_community", en.has("Community") and not en.has("Whole school"), ", ".join(en))
	await shot("f141-09-chat_common")
	await close_screen(&"chat")
	Settings.set_locale("vi-VN", false)


## F071 quickstart §2 API rows through the client's own WorldService on the stack: #1 (areas, names vi/en, math open,
## discovery ocean locked), #3 part (manifest sha256/version), #4 (enter + startLevel pins the version), #5
## (challenge_mountain → 403 AREA_LOCKED + missing_requirements), #6 part (room id of main_hub printed for the cross
## school comparison), #8 (dialogue of the grade, unknown NPC → 404), #10 (discovery 200 → 409 → 422 from main_hub).
func step_f071_api() -> void:
	var world: WorldService = AppState.get_services().world
	var r: ApiResult = await world.fetch_areas()
	var ids: PackedStringArray = []
	for a: WorldAreaModel in world.areas:
		ids.append("%s%s" % [a.area_id, "" if a.accessible else "(locked)"])
	var math: WorldAreaModel = world.area("learning_zone.math")
	var ocean: WorldAreaModel = world.area("quest_zone.discovery_ocean")
	var names_ok: bool = math != null and not String(math.name.get("vi", "")).is_empty() and not String(math.name.get("en", "")).is_empty()
	check("f071api", "01_list_world_areas", r.ok and world.areas.size() > 0 and names_ok, "%d areas trace %s: %s" % [world.areas.size(), r.trace_id, ", ".join(ids)])
	check("f071api", "01_math_open_ocean_locked", math != null and math.accessible and (ocean == null or not ocean.accessible),
			"math=%s ocean=%s" % [math.accessible if math != null else "-", "absent" if ocean == null else str(ocean.accessible)])
	var m: ApiResult = await world.fetch_manifest()
	var body: Dictionary = m.body()
	check("f071api", "03_manifest", m.ok, "manifest_version %s, keys %s, trace %s" % [body.get("manifest_version"), str(body.keys()).substr(0, 160), m.trace_id])
	if AppState.grade_band != "g1_3" or true:
		var hub_enter: ApiResult = await world.enter_area("main_hub")
		check("f071api", "06_main_hub_room", hub_enter.ok, "room_id %s trace %s" % [hub_enter.body().get("room_id"), hub_enter.trace_id])
	var e: ApiResult = await world.enter_area("learning_zone.math")
	var eb: Dictionary = e.body()
	check("f071api", "04_enter_math", e.ok and eb.has("room_id") and eb.has("spawn_point_id"), "room %s spawn %s level %s trace %s" % [eb.get("room_id"), eb.get("spawn_point_id"), eb.get("level_id"), e.trace_id])
	await travel("learning_zone.math")
	var level_id: String = String(eb.get("level_id", ""))
	if not level_id.is_empty():
		var s: ApiResult = await world.start_level(level_id, int(body.get("manifest_version", 0)))
		check("f071api", "04_start_level_pins_version", s.ok, "status %d %s, session %s trace %s" % [s.status, s.code, str(s.body()).substr(0, 220), s.trace_id])
		if s.ok:
			var end: ApiResult = await world.end_level("abandoned")
			print("live_world: end level %d %s" % [end.status, end.code])
	else:
		check("f071api", "04_start_level_pins_version", false, "enter returned no level_id: %s" % str(eb).substr(0, 200))
	var locked: ApiResult = await world.enter_area("challenge_mountain")
	check("f071api", "05_challenge_mountain_locked", locked.status == 403 and locked.code == "AREA_LOCKED",
			"%d %s missing %s trace %s" % [locked.status, locked.code, str(locked.body().get("missing_requirements")), locked.trace_id])
	var d: ApiResult = await world.fetch_dialogue("npc.mr_numbers")
	check("f071api", "08_dialogue_of_the_grade", d.ok, "grades %s, start %s, trace %s" % [d.body().get("grade_levels"), d.body().get("start_node_id"), d.trace_id])
	var nf: ApiResult = await world.fetch_dialogue("npc.not_a_real_npc")
	check("f071api", "08_unknown_npc_404", nf.status == 404, "%d %s trace %s" % [nf.status, nf.code, nf.trace_id])
	# #10: discoveries of the math zone.
	await world.fetch_exploration()
	var before: float = float(world.exploration_of("learning_zone.math").get("completion_pct", 0.0))
	var spots: Array[String] = []
	for n: Node in zone().find_children("*", "Interactable", true, false):
		if (n as Interactable).kind in ["discovery", "collectible"]:
			spots.append((n as Interactable).interactable_id)
	var first: ApiResult = null
	var chosen: String = ""
	for id: String in spots:
		var it: Interactable = _interactable(zone(), id)
		var reached: float = await walk_to(it.global_position, 1.0, 25.0)
		print("live_world: walked to %s, %.1f m left" % [id, reached])
		await get_tree().create_timer(1.5).timeout # the hub sends the position (HubSync) before the report
		var res: ApiResult = await world.report_discovery("learning_zone.math", id)
		print("live_world: discovery %s → %d %s trace %s" % [id, res.status, res.code, res.trace_id])
		if res.ok:
			first = res
			chosen = id
			break
		if res.status == 409 and chosen.is_empty():
			chosen = id
		await get_tree().create_timer(1.2).timeout
	if first != null:
		check("f071api", "10_discovery_200_pct_up", float(first.body().get("area_completion_pct", 0.0)) > before,
				"%s pct %.1f → %s trace %s" % [chosen, before, first.body().get("area_completion_pct"), first.trace_id])
		await get_tree().create_timer(1.2).timeout
		var again: ApiResult = await world.report_discovery("learning_zone.math", chosen)
		check("f071api", "10_discovery_again_409", again.status == 409 and again.code == "DISCOVERY_ALREADY_FOUND", "%d %s trace %s" % [again.status, again.code, again.trace_id])
	else:
		check("f071api", "10_discovery_200_pct_up", false, "no discovery left to find in %s (all 409?) pct %.1f" % [str(spots), before])
	hud().emit_signal("home_pressed")
	await until(func() -> bool: return zone() != null and zone().area_id == "main_hub" and zone().player != null and not SceneRouter.is_changing_area(), 30.0)
	await get_tree().create_timer(1.2).timeout
	if not chosen.is_empty():
		var wrong: ApiResult = await world.report_discovery("learning_zone.math", chosen)
		check("f071api", "10_discovery_from_hub_409", wrong.status == 409 and wrong.code == "STEP_PRECONDITION_FAILED", "%d %s trace %s" % [wrong.status, wrong.code, wrong.trace_id])


## F138 quickstart §2 #7 on the stack (first entry of a student without a profile → S02): the preview is the release
## character, every choice (preset, hair, skin, outfit, hair colour) redraws it at once with no request, a suggested
## nickname chip, confirm (the model's PUT avatar + PATCH nickname), then the hub shows the same appearance.
func step_f138_creation() -> void:
	var scene: Node = get_tree().current_scene
	if scene == null or not scene.scene_file_path.ends_with("CharacterCreation.tscn"):
		print("live_world: f138_creation skipped, the profile is already set up (%s)" % (scene.scene_file_path if scene != null else "-"))
		return
	var model: CharacterCreationModel = scene.get("model") as CharacterCreationModel
	await until(func() -> bool: return model.state == CharacterCreationModel.State.READY, 30.0)
	check("f138c", "s02_ready", model.state == CharacterCreationModel.State.READY, "steps %s" % str(model.steps))
	await shot("f138-07-s02_" + String(model.current_step()))
	var catalog: CharacterCatalogModel = model.inventory.catalog
	var sent: int = recorder.sent.size()
	if catalog.presets.size() > 1:
		model.select_preset(String(catalog.presets[1]["preset_code"]))
	var guard: int = 0
	while model.current_step() != CharacterCreationModel.STEP_NAME and model.current_step() != CharacterCreationModel.STEP_PREVIEW and guard < 6:
		guard += 1
		model.next()
		await frames(10)
		match model.current_step():
			CharacterCreationModel.STEP_CUSTOMIZE:
				model.cycle_hair(1)
				if catalog.skin_tones.size() > 2:
					model.set_skin_tone(String(catalog.skin_tones[2]["code"]))
				model.cycle_outfit(1)
			CharacterCreationModel.STEP_HAIR_COLOR:
				if catalog.hair_colors.size() > 1:
					model.set_hair_color(String(catalog.hair_colors[1]["code"]))
		await shot("f138-07-s02_" + String(model.current_step()))
	check("f138c", "choices_are_local", recorder.sent.size() == sent, "%d requests while choosing" % (recorder.sent.size() - sent))
	var draft: Dictionary = model.draft.to_dict()
	if model.current_step() == CharacterCreationModel.STEP_NAME:
		var profiles: ProfileService = model.profiles
		if not profiles.suggestions.is_empty():
			model.choose_nickname(profiles.suggestions[0].option_id)
		await frames(10)
		await shot("f138-07-s02_name")
		model.next()
		await frames(10)
	await shot("f138-07-s02_" + String(model.current_step()))
	var ok: bool = await model.confirm()
	check("f138c", "confirm", ok, "state %s error %s" % [model.state, model.error_code])
	var entered: bool = await until(func() -> bool: return zone() != null and zone().player != null, 30.0)
	await frames(SETTLE_FRAMES)
	var w: Node = world()
	if w != null:
		var bench: Control = w.get("_benchmark") as Control
		await until(func() -> bool: return bench == null or not bench.visible, 90.0)
	var now: AvatarConfigModel = AppState.get_services().profile.avatar_config()
	var same: bool = now != null and now.to_dict().get("hair") == draft.get("hair") and now.to_dict().get("skin_tone") == draft.get("skin_tone")
	check("f138c", "hub_shows_the_chosen_appearance", entered and same, JSON.stringify(now.to_dict() if now != null else {}).substr(0, 220))
	await shot("f138-07-hub_after_s02")


## The third-person camera keeps its distance behind the player (SpringArm3D not pulled into the avatar).
func _camera_check(step: String) -> void:
	var p: CharacterBody3D = zone().player
	var arm: SpringArm3D = p.find_child("SpringArm3D", true, false) as SpringArm3D
	var cam: Camera3D = get_viewport().get_camera_3d()
	var hit: float = arm.get_hit_length() if arm != null else -1.0
	var head: Vector3 = p.global_position + Vector3.UP * 1.2
	var blocker: String = "-"
	if arm != null and hit < arm.spring_length:
		var from: Vector3 = arm.global_position
		var to: Vector3 = from + arm.global_transform.basis.z * arm.spring_length
		var q: PhysicsRayQueryParameters3D = PhysicsRayQueryParameters3D.create(from, to, arm.collision_mask, [p.get_rid()])
		var r: Dictionary = p.get_world_3d().direct_space_state.intersect_ray(q)
		if not r.is_empty():
			blocker = "%s at %s" % [(r["collider"] as Node).get_path() if r["collider"] is Node else str(r["collider"]), r["position"]]
	check(step, "camera_behind_player", arm != null and hit >= 1.5, "spawn %s, player %s, spring %.2f/%.2f, camera→head %.2f m, blocker %s" % [
			AppState.spawn_point_id, p.global_position, hit, arm.spring_length if arm != null else -1.0,
			cam.global_position.distance_to(head) if cam != null else -1.0, blocker])
