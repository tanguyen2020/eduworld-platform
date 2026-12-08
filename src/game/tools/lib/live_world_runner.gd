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
## `--opt.<key>=<value>` arguments of a step (e.g. --opt.video=<activity id>).
var opts: Dictionary = {}


## Wraps the real HTTP pool and keeps "METHOD /path" of every request (path without the base URL and query).
class Recorder:
	extends HttpTransport
	var inner: HttpTransport = null
	var base_url: String = ""
	var sent: PackedStringArray = []
	## F149: "METHOD /path trace=<trace id of the traceparent sent>", same order as `sent` (evidence of live runs).
	var traces: PackedStringArray = []

	func send(method: HTTPClient.Method, url: String, headers: PackedStringArray, body: String) -> HttpTransport.Response:
		var names: PackedStringArray = ["GET", "HEAD", "POST", "PUT", "DELETE", "OPTIONS", "TRACE", "CONNECT", "PATCH"]
		var line: String = "%s %s" % [names[int(method)], url.trim_prefix(base_url).split("?")[0]]
		sent.append(line)
		var trace: String = ""
		for h: String in headers:
			if h.begins_with("traceparent: "):
				trace = TraceContext.trace_id_of(h.trim_prefix("traceparent: "))
		traces.append("%s trace=%s" % [line, trace])
		return await inner.send(method, url, headers, body)

	## The trace lines of the requests sent from index `from` with `method` whose URL contains `fragment`.
	func traces_of(method: String, fragment: String, from: int = 0) -> PackedStringArray:
		var out: PackedStringArray = []
		for i: int in range(from, traces.size()):
			if traces[i].begins_with(method + " ") and traces[i].contains(fragment):
				out.append(traces[i])
		return out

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
		elif a.begins_with("--opt.") and a.contains("="):
			opts[a.trim_prefix("--opt.").get_slice("=", 0)] = a.get_slice("=", 1)
	if user.is_empty() or out_dir.is_empty():
		printerr("live_world: --user and --out are required")
		return 2
	DirAccess.make_dir_recursive_absolute(out_dir)
	# `--opt.window=844x390`: a phone window (OrientationGuard then turns compact mode on, F125); default 1280×720.
	var window: Vector2i = Vector2i(1280, 720)
	var wanted: PackedStringArray = String(opts.get("window", "")).split("x")
	if wanted.size() == 2 and wanted[0].is_valid_int() and wanted[1].is_valid_int():
		window = Vector2i(wanted[0].to_int(), wanted[1].to_int())
	DisplayServer.window_set_size(window)
	get_tree().root.size = window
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
	var w: Vector2i = DisplayServer.window_get_size()
	var file: String = out_dir.path_join("%s-%s-%s-%dx%d-%s.jpg" % [name, tag, user.replace(".", ""), w.x, w.y, TranslationServer.get_locale().substr(0, 2)])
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
				# `--opt.choice=<words>`: the choice whose text contains them (else the first one).
				var pick: int = 0
				var wanted: String = String(opts.get("choice", ""))
				for c: int in choices.size():
					if not wanted.is_empty() and DialogueRunner.text_of(choices[c]).contains(wanted):
						pick = c
				await bubble.call("_on_choice", pick)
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
			var host_node: Node = (world().get("panels") as Dictionary).get(opened) as Node
			check("f071", "npc_activity_state", host_node != null, "%s state %s" % [opened, str(host_node.get("state")) if host_node != null else "-"])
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


## The third-person camera keeps its distance behind the player (SpringArm3D not pulled into the avatar). `full`: the
## real arm length must be the chosen one (F148-AC-12: nothing on `camera_block` between the player and the camera).
func _camera_check(step: String, full: bool = false) -> void:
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
	var ok: bool = arm != null and (absf(hit - arm.spring_length) <= 0.01 if full else hit >= 1.5)
	check(step, "camera_behind_player", ok, "spawn %s, player %s, spring %.2f/%.2f, camera→head %.2f m, blocker %s" % [
			AppState.spawn_point_id, p.global_position, hit, arm.spring_length if arm != null else -1.0,
			cam.global_position.distance_to(head) if cam != null else -1.0, blocker])



## F148 quickstart §2 step 7 (F148-AC-12): at the Hub spawn and at the Hub south edge (lake opening, back to the
## invisible boundary wall) the SpringArm keeps the chosen length — before F148 it shrank to ≈ 0,36 m there.
func step_f148() -> void:
	var z: ZoneRoot = zone()
	if not check("f148", "in_hub", z != null and z.area_id == "main_hub" and z.player != null, z.area_id if z != null else "no zone"):
		return
	z.return_home()
	await frames(SETTLE_FRAMES)
	_camera_check("f148", true)
	await shot("f148-01-spawn")
	var left: float = await walk_to(Vector3(0.0, 0.0, 26.8), 0.4, 30.0)
	z.player.call("face", 0.0)
	await frames(SETTLE_FRAMES)
	check("f148", "at_south_edge", left <= 0.6 and z.player.global_position.z < 27.5, "player %s, %.2f m left" % [z.player.global_position, left])
	_camera_check("f148", true)
	await shot("f148-02-south_edge")
	z.return_home()
	await frames(SETTLE_FRAMES)


# ---------- F063 activity player, F065 video not ready, F071 #2/#3 (batch 3) ----------

const F063_FORMULA: String = "[DEV] Công thức, gợi ý và phản hồi (luyện tập)"
const F063_FORMULA_LATEST: String = "[DEV] Công thức, gợi ý và phản hồi (bản mới nhất)"
const F063_INLINE: String = "[DEV] Công thức trong câu chữ (bản mới nhất)"
const F063_ALL_TYPES: String = "[DEV] Bài tập đủ dạng câu (luyện tập)"
const F063_MANUAL: String = "[DEV] Bài chờ nhà trường công bố kết quả"
const HOST_STATE: Script = preload("res://scenes/learning/activity_host.gd")


func _host() -> Control:
	var w: Node = world()
	return (w.get("panels") as Dictionary).get(&"activity_host") as Control if w != null else null


func _host_state() -> String:
	var h: Control = _host()
	return "none" if h == null else String(HOST_STATE.State.keys()[int(h.get("state"))])


## The intent the client builds for an assignment of the "Nhà trường giao" list (AssignmentService.start), by title.
## The flag `learning.school_assignments_in_game` hides the list in the HUD on this stack, so the run lists the
## assignments through the same service without the gate (store = null) — the player is the same.
func _assignment_intent(title: String) -> Dictionary:
	var svc: AssignmentService = AssignmentService.new(ApiClient)
	if not await svc.refresh():
		print("live_world: my-assignments failed %s" % svc.last_error_code)
		return {}
	var intent: Dictionary = {}
	svc.intent_sink = func(_screen: StringName, args: Dictionary) -> void: intent.merge(args)
	for a: MyAssignmentModel in svc.assignments:
		if a.title == title:
			print("live_world: assignment \"%s\" %s status %s left %d" % [a.title, a.assignment_id, a.status, a.attempts_left])
			svc.start(a)
			break
	return intent


## Coroutine: opens the player like the list does and waits until it presents a question (or stops).
func _open_player(intent: Dictionary) -> Control:
	var h: Control = await open_screen(&"activity_host", intent)
	await until(func() -> bool: return h != null and _host_state() != "LOADING" and _host_state() != "IDLE", 30.0)
	await frames(20)
	return h


func _question() -> QuestionRendererBase:
	var h: Control = _host()
	var r: Node = h.get("renderer") as Node if h != null else null
	return r.get("question") as QuestionRendererBase if r != null and "question" in r else null


## The index of the option whose plain text is `text` (-1 when absent).
func _option_index(q: QuestionRendererBase, text: String) -> int:
	var options: Array = q.item.render_payload.get("options", []) as Array
	for i: int in options.size():
		var o: Dictionary = options[i] as Dictionary
		if RichText.plain_text(o.get("content", {}) as Dictionary, null).strip_edges() == text:
			return i
	return -1


## Coroutine: answers the shown question like a student (a tap on a tile; inputs filled through the question's answer
## model for typed/drag types) and confirms ("Kiểm tra", or the second tap of g1_3); true when the server graded it.
func _answer(choice: int = 0) -> bool:
	var h: Control = _host()
	var q: QuestionRendererBase = _question()
	if q == null:
		return false
	var a: AnswerModel = q.answer
	match q.item.type:
		"single_choice", "true_false":
			q.select_index(choice)
			await frames(5)
			if _host_state() == "PRESENTING":
				q.select_index(choice) # g1_3 confirms with a second tap on the same tile (F098)
				await frames(5)
		"multiple_choice":
			(a as MultipleChoiceAnswer).select_index(choice)
		"fill_in_blank":
			for id: String in (a as FillInBlankAnswer).blank_ids():
				(a as FillInBlankAnswer).set_blank(id, "18")
		"short_answer":
			(a as ShortAnswerAnswer).set_text("muoi")
		"numeric":
			(a as NumericAnswer).set_text("20")
		"matching":
			var m: MatchingAnswer = a as MatchingAnswer
			for i: int in mini(m.left.size(), m.right.size()):
				m.pair(m.left[i], m.right[i])
		"ordering":
			(a as OrderingAnswer).move_to(0, 0)
		"drag_drop":
			var d: DragDropAnswer = a as DragDropAnswer
			for id: String in d.draggables:
				for z: String in d.zones:
					if d.place(id, z):
						break
	await frames(5)
	if _host_state() == "PRESENTING":
		await h.call("press_primary")
	return await until(func() -> bool: return _host_state() in ["FEEDBACK", "RESULTS_LATER", "RESULT", "ERROR"], 20.0)


func _math_counts() -> Vector2i:
	var h: Control = _host()
	var total: int = 0
	var loaded: int = 0
	for n: Node in h.find_children("*", "MathInline", true, false):
		if (n as Control).is_visible_in_tree():
			total += 1
			loaded += 1 if bool(n.get("loaded")) else 0
	return Vector2i(loaded, total)


## F063 quickstart §2 #10, #3, #4, #5, #2, #9 on the seeded DEV content (quickstart §6) of hs.an.3a. #3/#4/#5 run on
## the follow_latest formula quiz: the pinned "(luyện tập)" one keeps quiz v1, whose question 1 has no
## `worked_example_ref` (version pinning, CONTENT_MODEL §5.2), so it never shows "Xem ví dụ mẫu".
func step_f063() -> void:
	var formula: Dictionary = await _assignment_intent(F063_FORMULA)
	var latest: Dictionary = await _assignment_intent(F063_FORMULA_LATEST)
	var all_types: Dictionary = await _assignment_intent(F063_ALL_TYPES)
	var manual: Dictionary = await _assignment_intent(F063_MANUAL)
	check("f063", "seeded_assignments_listed", not formula.is_empty() and not latest.is_empty() and not all_types.is_empty() and not manual.is_empty(),
			"formula %s, formula latest %s, all types %s, manual %s" % [not formula.is_empty(), not latest.is_empty(), not all_types.is_empty(),
			not manual.is_empty()])
	if formula.is_empty() or latest.is_empty():
		return
	# #10 — `en` while the activity has only `vi`: the `vi` version + "no English version yet".
	Settings.set_locale("en-US", false)
	await frames(10)
	var h: Control = await _open_player(formula)
	var label: Label = h.get("_no_translation") as Label
	var title: Label = h.get("_title") as Label
	check("f063", "10_en_shows_vi_with_label", label.visible and title.text.contains("[DEV]"),
			"state %s, title \"%s\", label visible=%s \"%s\"" % [_host_state(), title.text, label.visible, label.text])
	await shot("f063-10-en_no_translation")
	await close_screen(&"activity_host")
	Settings.set_locale("vi-VN", false)
	await frames(10)
	# #3 — formulas (SVG) in the stem and as options; #4 — hints; #5 — option feedback and the worked example button.
	h = await _open_player(latest)
	var q: QuestionRendererBase = _question()
	var guard: int = 0
	# The attempt resumes at the first unanswered item; walk to an unanswered one with a formula option "54" (item 1).
	var m: Vector2i = _math_counts()
	check("f063", "03_formula_svg", m.y > 0 and m.x == m.y, "%d/%d formulas rasterised (MathInline.loaded), item %s %s" % [m.x, m.y, q.item.position if q != null else -1, q.item.type if q != null else "-"])
	await shot("f063-03-formula_stem")
	var hints: Control = h.get("_hints") as Control
	var levels: PackedStringArray = []
	for i: int in 3:
		hints.call("request")
		await until(func() -> bool: return not (hints.get("_button") as Button).disabled or bool(hints.get("exhausted")), 10.0)
		await frames(10)
		levels.append("%s/%s disabled=%s" % [hints.get("level"), hints.get("total"), hints.call("is_button_disabled")])
		if i == 1:
			await shot("f063-04-hint_level2")
	check("f063", "04_hint_two_levels_then_greyed", int(hints.get("level")) == 2 and bool(hints.call("is_button_disabled")),
			"; ".join(levels) + "; hints:next sent %d" % recorder.count("POST /learning/activity-attempts/"))
	await shot("f063-04-hint_exhausted")
	var wrong: int = _option_index(q, "54") if q != null else -1
	var graded: bool = await _answer(wrong if wrong >= 0 else 0)
	var strip: Control = h.get("_feedback") as Control
	var fb_text: String = (strip.get("_feedback") as RichTextLabel).get_parsed_text() if strip != null else ""
	var ref: String = String(strip.get("worked_example_ref")) if strip != null else ""
	check("f063", "05_option_feedback", graded and strip.visible and fb_text.contains("54"),
			"chose index %d, verdict %s, feedback \"%s\"" % [wrong, strip.call("verdict_kind"), fb_text])
	check("f063", "05_worked_example_button", not ref.is_empty() and (strip.get("_worked") as Button).visible,
			"worked_example_ref \"%s\" (chờ bản sửa worked_example_ref when empty)" % ref)
	await shot("f063-05-option_feedback")
	# Finish the formula quiz (formula options in items 2 and 4 — screenshots of each).
	while _host_state() == "FEEDBACK" and guard < 8:
		guard += 1
		await h.call("press_primary")
		await until(func() -> bool: return _host_state() in ["PRESENTING", "RESULT", "RESULTS_LATER", "ERROR"], 20.0)
		await frames(20)
		if _host_state() != "PRESENTING":
			break
		q = _question()
		await shot("f063-03-item%d_%s" % [q.item.position, q.item.type])
		await _answer(0)
	await until(func() -> bool: return _host_state() in ["RESULT", "RESULTS_LATER", "ERROR"], 30.0)
	await frames(30)
	check("f063", "formula_quiz_submitted", _host_state() == "RESULT", _host_state())
	await shot("f063-08-formula_result")
	await close_screen(&"activity_host")
	# #2 — every other question type of the seed (fill_in_blank, short_answer, numeric, matching, ordering, drag_drop).
	if not all_types.is_empty():
		h = await _open_player(all_types)
		var types: PackedStringArray = []
		guard = 0
		while _host_state() == "PRESENTING" and guard < 10:
			guard += 1
			q = _question()
			var t: String = q.item.type if q != null else "?"
			await shot("f063-02-%s" % t)
			var ok: bool = await _answer(0)
			var s: Control = h.get("_feedback") as Control
			types.append("%s:%s" % [t, (s.call("verdict_kind") if ok else "not graded (%s)" % _host_state())])
			await shot("f063-02-%s_graded" % t)
			if _host_state() != "FEEDBACK":
				break
			await h.call("press_primary")
			await until(func() -> bool: return _host_state() in ["PRESENTING", "RESULT", "RESULTS_LATER", "ERROR"], 20.0)
			await frames(20)
		await until(func() -> bool: return _host_state() in ["RESULT", "RESULTS_LATER", "ERROR"], 30.0)
		check("f063", "02_all_types_server_graded", _host_state() == "RESULT" and types.size() >= 6 and not ", ".join(types).contains("not graded"), ", ".join(types) + " → " + _host_state())
		await shot("f063-02-result")
		await close_screen(&"activity_host")
	# #9 — result_release = manual: "Kết quả sẽ có khi nhà trường công bố" right after submit.
	if not manual.is_empty():
		h = await _open_player(manual)
		var hidden_hint: bool = not (h.get("_hints") as Control).visible
		guard = 0
		while _host_state() in ["PRESENTING", "FEEDBACK"] and guard < 12:
			guard += 1
			if _host_state() == "PRESENTING":
				await _answer(0)
			else:
				await h.call("press_primary")
			await until(func() -> bool: return _host_state() in ["PRESENTING", "FEEDBACK", "RESULT", "RESULTS_LATER", "ERROR"], 20.0)
			await frames(10)
		await until(func() -> bool: return _host_state() in ["RESULT", "RESULTS_LATER", "ERROR"], 30.0)
		await frames(20)
		var view: Control = h.get("result_view") as Control
		var later: Label = view.find_child("Later", true, false) as Label if view != null else null
		check("f063", "09_manual_results_later", _host_state() == "RESULTS_LATER" and later != null and later.is_visible_in_tree(),
				"%s, \"%s\", no hint button %s" % [_host_state(), later.text if later != null else "-", hidden_hint])
		await shot("f063-09-results_later")
		await close_screen(&"activity_host")


## F063 quickstart §2 #9 again after the client fixes of 2026-12-06 (batch 3): the manual-release assignment shows no
## "Gợi ý" (feedback after submit) and, once submitted (or reopened submitted), "Kết quả sẽ có khi nhà trường công bố"
## even though the attempt has no `result_release` and the review is withheld (200, no score, no item).
func step_f063_manual() -> void:
	var manual: Dictionary = await _assignment_intent(F063_MANUAL)
	check("f063", "09_manual_listed", not manual.is_empty(), manual.get("assignment_id", "-"))
	if manual.is_empty():
		return
	var h: Control = await _open_player(manual)
	var attempt: AttemptModel = (h.get("service") as LearningService).attempt if h.get("service") != null else null
	var hint_shown: bool = (h.get("_hints") as Control).visible
	check("f063", "09_no_hint_button", not hint_shown or _host_state() in ["RESULT", "RESULTS_LATER"],
			"state %s, feedback_timing \"%s\", result_release \"%s\", hint visible %s" % [_host_state(),
			attempt.feedback_timing if attempt != null else "-", attempt.result_release if attempt != null else "-", hint_shown])
	var guard: int = 0
	while _host_state() in ["PRESENTING", "FEEDBACK"] and guard < 12:
		guard += 1
		if _host_state() == "PRESENTING":
			await _answer(0)
		else:
			await h.call("press_primary")
		await until(func() -> bool: return _host_state() in ["PRESENTING", "FEEDBACK", "RESULT", "RESULTS_LATER", "ERROR"], 20.0)
		await frames(10)
	await until(func() -> bool: return _host_state() in ["RESULT", "RESULTS_LATER", "ERROR"], 30.0)
	await frames(20)
	var view: Control = h.get("result_view") as Control
	var later: Label = view.find_child("Later", true, false) as Label if view != null else null
	check("f063", "09_manual_results_later", _host_state() == "RESULTS_LATER" and later != null and later.is_visible_in_tree(),
			"%s, \"%s\"; review calls %d" % [_host_state(), tr(later.text) if later != null else "-", Array(recorder.sent).filter(func(l: String) -> bool: return l.ends_with("/review")).size()])
	await shot("f063-09-results_later-after_fix")
	await close_screen(&"activity_host")


## F149 quickstart §2 #2, #4, #5 (T023, F149-AC-16; F063 #5) on the seeded "worked-mul7" lesson of hs.an.3a: getLesson
## returns the step-by-step example (also the readiness check of the stack), a wrong "54" on question 1 of the formula
## quiz carries `worked_example_block_id`, the button opens the overlay (problem, "Bước 1/3", "Tiếp" ×2 with the
## formula SVG, "Em thử nghĩ:"), the overlay sends nothing but getLesson + CDN GETs, "Đóng" goes back to the question.
## When the attempt resumes past question 1 the attempt is finished first (synthetic DEV data) and the next one opened.
## --opt.lesson=<worked-mul7 lesson id>, --opt.title=<assignment title>.
func step_f149() -> void:
	var svc: LearningService = AppState.get_services().learning
	var lesson_id: String = String(opts.get("lesson", "01a24a09-f0dc-76c1-9922-03d68dbcd777"))
	var res: ApiResult = await svc.call("_send", ApiRequest.make_get(LearningService.PATH_LESSON % lesson_id))
	var lesson: Dictionary = res.body() if res.ok else {}
	var examples: Array[WorkedExample] = WorkedExample.list_from(lesson)
	var first: WorkedExample = examples[0] if not examples.is_empty() else null
	check("f149", "02_get_lesson_worked_examples", first != null and first.id == "we_mul7_add" and first.steps.size() == 3,
			"status %d trace %s; lesson v%s, %d examples, id %s, steps %d, prompt %s, media %d" % [res.status, res.trace_id,
			lesson.get("version"), examples.size(), first.id if first != null else "-", first.steps.size() if first != null else 0,
			first.has_self_explain() if first != null else false, first.media.size() if first != null else 0])
	if first == null:
		return
	var scan: String = JSON.stringify(lesson.get("worked_examples"))
	var leaked: PackedStringArray = []
	for key: String in ["latex", "answer_key", "correct_option_id", "explanation", "hints", "feedback", "objective_ids"]:
		if scan.contains("\"%s\"" % key):
			leaked.append(key)
	var maths: PackedStringArray = []
	for i: int in first.steps.size():
		for b: Variant in RichText.blocks_of(first.step_content(i)):
			if String((b as Dictionary).get("type", "")) == "math":
				maths.append("step %d %s \"%s\"" % [i + 1, (b as Dictionary).get("math_ref"), (b as Dictionary).get("speech_text")])
	check("f149", "02_safe_and_math_ref", leaked.is_empty() and not maths.is_empty(), "forbidden keys %s; %s" % [str(leaked), "; ".join(maths)])
	var title: String = String(opts.get("title", "[DEV] Công thức, gợi ý và phản hồi (bản mới nhất)"))
	var intent: Dictionary = await _assignment_intent(title)
	if intent.is_empty():
		check("f149", "04_assignment_listed", false, title)
		return
	var h: Control = await _open_player(intent)
	var q: QuestionRendererBase = _question()
	if q == null or q.item.position != 1:
		print("live_world: f149 attempt at item %s state %s — finishing it" % [q.item.position if q != null else -1, _host_state()])
		var guard: int = 0
		while guard < 16 and _host_state() in ["PRESENTING", "FEEDBACK"]:
			guard += 1
			if _host_state() == "PRESENTING":
				await _answer(0)
			else:
				await h.call("press_primary")
				await until(func() -> bool: return _host_state() in ["PRESENTING", "RESULT", "RESULTS_LATER", "ERROR"], 20.0)
			await frames(10)
		print("live_world: f149 finished the attempt, state %s" % _host_state())
		await close_screen(&"activity_host")
		intent = await _assignment_intent(title)
		h = await _open_player(intent)
		q = _question()
	check("f149", "04_on_question_1", q != null and q.item.position == 1, "state %s, item %s" % [_host_state(),
			q.item.position if q != null else -1])
	if q == null or q.item.position != 1:
		await close_screen(&"activity_host")
		return
	var from: int = recorder.sent.size()
	var wrong: int = _option_index(q, "54")
	var graded: bool = await _answer(wrong if wrong >= 0 else 0)
	var strip: Control = h.get("_feedback") as Control
	var block: String = String(strip.get("worked_example_block_id"))
	var ref: String = String(strip.get("worked_example_ref"))
	check("f149", "04_feedback_block_id", graded and block == "we_mul7_add" and ref == lesson_id, "chose index %d; ref %s block %s; %s" % [
			wrong, ref, block, ", ".join(recorder.traces_of("POST", "/learning/activity-attempts/", from))])
	await shot("f149-04-wrong_answer")
	var button: Button = strip.get("_worked") as Button
	if button == null or not button.is_visible_in_tree():
		check("f149", "05_button", false, "button hidden")
		return
	from = recorder.sent.size()
	button.pressed.emit()
	var worked: Control = h.get("_worked") as Control
	await until(func() -> bool: return worked.visible, 15.0)
	await frames(40)
	check("f149", "05_overlay_step1", worked.visible and String(worked.get("example_id")) == "we_mul7_add" \
			and int(worked.call("shown_step_count")) == 1 and (worked.get_node("%Next") as Control).is_visible_in_tree(),
			"title \"%s\", example %s, steps %d; %s" % [worked.call("title_text"), worked.get("example_id"),
			worked.call("shown_step_count"), _visible_texts(worked)])
	await shot("f149-05-step1")
	worked.call("next_step")
	await frames(30)
	await shot("f149-05-step2")
	worked.call("next_step")
	await frames(40)
	var formulas: Array[Node] = worked.find_children("*", "MathInline", true, false)
	var loaded: int = formulas.filter(func(n: Node) -> bool: return bool(n.get("loaded"))).size()
	var cdn: PackedStringArray = []
	var cache: MathSvgCache = AppState.get_services().math_svg
	for n: Node in formulas:
		var a: MathAssetRefModel = n.get("asset") as MathAssetRefModel
		if a != null:
			var r: HttpTransport.Response = await cache.transport.send(HTTPClient.METHOD_GET, a.url(cache.cdn_base_url),
					PackedStringArray(["Accept: image/svg+xml"]), "")
			cdn.append("%s → %d" % [a.url(cache.cdn_base_url), r.status])
	check("f149", "05_three_steps_formula_think", int(worked.call("shown_step_count")) == 3 \
			and not (worked.get_node("%Next") as Control).visible and (worked.get_node("%Think") as Control).is_visible_in_tree() \
			and formulas.size() > 0 and loaded == formulas.size(), "steps %d, formulas %d/%d loaded (CDN %s); %s" % [
			worked.call("shown_step_count"), loaded, formulas.size(), ", ".join(cdn), _visible_texts(worked)])
	await shot("f149-05-last_step")
	# Only getLesson and CDN GETs (formula SVG, signed media) — no attempt, no evidence (F149-AC-09). Client telemetry
	# (`/game/telemetry`, e.g. MathSvgCache reporting an SVG it could not download) is not learning data.
	var other: PackedStringArray = []
	var lessons: int = 0
	for line: String in recorder.sent.slice(from):
		if line.begins_with("GET ") and line.contains("/learning/lessons/"):
			lessons += 1
		elif not (line.begins_with("GET ") and not line.contains("/api/")) and not line.contains("/game/telemetry"):
			other.append(line)
	check("f149", "05_only_get_lesson", other.is_empty() and lessons == 1,
			"getLesson %d, other API requests %s; %s" % [lessons, str(other), ", ".join(recorder.traces_of("GET", "/learning/lessons/", from))])
	(worked.get_node("%Close") as Button).pressed.emit()
	await frames(20)
	check("f149", "05_close_back_to_question", not worked.visible and _host_state() == "FEEDBACK", "state %s" % _host_state())
	await shot("f149-05-closed")
	await close_screen(&"activity_host")


func _visible_texts(node: Node) -> String:
	var texts: PackedStringArray = []
	for n: Node in node.find_children("*", "Label", true, false):
		var t: String = (n as Label).text.strip_edges()
		if (n as CanvasItem).is_visible_in_tree() and not t.is_empty():
			texts.append(tr(t))
	return " | ".join(texts)


## F063 quickstart §2 #5 after the worked_example_ref fix (ab489467): on the assignment `--opt.title` (default the
## re-seeded "(bản mới nhất)" formula quiz) pick "54" on question 1 → the option feedback AND "Xem ví dụ mẫu"; pressing it
## opens the worked example lesson (`getLesson`).
func step_f063_worked() -> void:
	var title: String = String(opts.get("title", "[DEV] Công thức, gợi ý và phản hồi (bản mới nhất)"))
	var intent: Dictionary = await _assignment_intent(title)
	check("f063", "05_assignment_listed", not intent.is_empty(), title)
	if intent.is_empty():
		return
	var h: Control = await _open_player(intent)
	var q: QuestionRendererBase = _question()
	check("f063", "05_on_question_1", q != null and q.item.position == 1, "state %s, item %s" % [_host_state(),
			q.item.position if q != null else -1])
	if q == null:
		return
	var wrong: int = _option_index(q, "54")
	var graded: bool = await _answer(wrong if wrong >= 0 else 0)
	var strip: Control = h.get("_feedback") as Control
	var fb_text: String = (strip.get("_feedback") as RichTextLabel).get_parsed_text() if strip != null else ""
	var ref: String = String(strip.get("worked_example_ref")) if strip != null else ""
	var button: Button = strip.get("_worked") as Button if strip != null else null
	check("f063", "05_option_feedback", graded and strip.visible and fb_text.contains("54"),
			"chose index %d, feedback \"%s\"" % [wrong, fb_text])
	check("f063", "05_worked_example_button", not ref.is_empty() and button != null and button.is_visible_in_tree(),
			"worked_example_ref \"%s\", button \"%s\"" % [ref, tr(button.text) if button != null else "-"])
	await shot("f063-05-worked_example_button")
	if button != null and button.is_visible_in_tree():
		button.pressed.emit()
		var worked: Control = h.get("_worked") as Control
		await until(func() -> bool: return worked.visible, 15.0)
		await frames(20)
		check("f063", "05_worked_example_opens", worked.visible, "lesson %s, GET lesson %d" % [ref,
				Array(recorder.sent).filter(func(l: String) -> bool: return l.contains("/lessons/")).size()])
		await shot("f063-05-worked_example_open")
	await close_screen(&"activity_host")


## Diagnostic (F071 #13): the graph `getNpcDialogue` serves for the student — version, start node, each node's choices
## and actions — to tell a seed/version problem from a client one.
func step_f071_dialogue() -> void:
	var d: ApiResult = await AppState.get_services().world.fetch_dialogue(String(opts.get("npc", "npc.mr_numbers")))
	var body: Dictionary = d.body()
	var nodes: Array = []
	var raw: Variant = body.get("nodes", [])
	if raw is Array:
		for n: Variant in (raw as Array):
			if n is Dictionary:
				var nd: Dictionary = n as Dictionary
				var choices: Array = (nd.get("choices", []) as Array).map(func(c: Variant) -> String:
					return "%s→%s%s" % [DialogueRunner.text_of(c as Dictionary), (c as Dictionary).get("next", ""),
							"" if not (c as Dictionary).has("action") else " " + JSON.stringify((c as Dictionary).get("action"))]) if nd.get("choices") is Array else []
				nodes.append("%s: %s" % [nd.get("node_id", nd.get("id", "?")), str(choices)])
	check("f071", "13_dialogue_graph", d.ok, "version %s, grades %s, start %s, trace %s; %s" % [body.get("version", body.get("dialogue_version", "-")),
			body.get("grade_levels"), body.get("start_node_id"), d.trace_id, " | ".join(PackedStringArray(nodes.map(func(x: Variant) -> String: return String(x))))])


## Quest Tracker on a phone (batch 3, run with --resolution 844x390 / 740x360): the first active quest of the server is
## tracked; the tracker must stay clear of the player (QuestTracker `player_zone`) and of the left column.
func step_tracker_phone() -> void:
	var quest: QuestService = AppState.get_services().quest
	if quest.quests.is_empty():
		await quest.refresh()
	var active: QuestModel = null
	for q: QuestModel in quest.quests:
		if q.is_active():
			active = q
			break
	check("tracker", "active_quest", active != null, active.display_name() if active != null else "none")
	if active == null:
		return
	quest.track(active.quest_id)
	await frames(30)
	var tracker: Control = hud().get_node_or_null(^"QuestTracker") as Control
	var rect: Rect2 = tracker.get_global_rect() if tracker != null else Rect2()
	var screen: Vector2 = tracker.get_viewport_rect().size if tracker != null else Vector2.ZERO
	var zone_rect: Rect2 = (load("res://scripts/quest/quest_tracker.gd") as GDScript).call("player_zone", screen) as Rect2
	var left: Control = hud().find_child("NextStep", true, false) as Control
	check("tracker", "clear_of_player", tracker != null and tracker.visible and not rect.intersects(zone_rect)
			and not rect.intersects(left.get_global_rect()), "compact %s, canvas %s, tracker %s, player %s" % [AppState.compact,
			screen, rect, zone_rect])
	await shot("tracker-phone")


## F065 quickstart §2 #2: the System Admin gave th-demo-a a published platform video WITHOUT its media; opening it in
## the player shows `ui.video.not_ready` (start → 422 VIDEO_NOT_READY), no attempt. `--opt.video=<activity id>`.
func step_f065_not_ready() -> void:
	var id: String = String(opts.get("video", ""))
	var h: Control = await _open_player({"activity_id": id, "mode": "practice", "context_type": "free_play", "activity_type": "video_lesson"})
	var label: Label = h.get("_state_label") as Label
	var service: LearningService = h.get("service") as LearningService
	check("f065", "02_video_not_ready", _host_state() == "ERROR" and service.last_error_code == "VIDEO_NOT_READY" and label.text == tr("ui.video.not_ready"),
			"%s, code %s, \"%s\" (expected \"%s\"), retry visible %s" % [_host_state(), service.last_error_code, label.text, tr("ui.video.not_ready"), (h.get("_retry") as Button).visible])
	await shot("f065-02-video_not_ready")
	await close_screen(&"activity_host")


## F071 quickstart §2 #2: with History turned off in the school settings `listWorldAreas` has no learning_zone.history
## (and no gate to it); `--opt.history=off|on` says what the school setting is during this run.
func step_f071_subject() -> void:
	var expect_off: bool = String(opts.get("history", "off")) == "off"
	var w: WorldService = AppState.get_services().world
	var r: ApiResult = await w.fetch_areas()
	var ids: PackedStringArray = []
	var gates: int = 0
	for a: WorldAreaModel in w.areas:
		ids.append(a.area_id)
	var hub: WorldAreaModel = w.area("main_hub")
	for target: Variant in (hub.portals.values() if hub != null else []):
		if String(target) == "learning_zone.history":
			gates += 1
	var has: bool = ids.has("learning_zone.history")
	check("f071", "02_history_%s" % ("hidden" if expect_off else "back"), r.ok and has != expect_off,
			"%d areas, history %s, gates to it %d, trace %s" % [ids.size(), "present" if has else "absent", gates, r.trace_id])
	var map: Control = await open_screen(&"world_map")
	await until(func() -> bool: return map != null and map.get("model") != null, 15.0)
	await frames(20)
	await shot("f071-02-world_map_history_%s" % ("off" if expect_off else "on"))
	await close_screen(&"world_map")


## F071 quickstart §2 #3: getWorldManifest (version, ETag, bundle sha256) and the name the world map shows for
## learning_zone.math; the values are kept in <out>/f071_manifest.json so the run after the v2 publish compares them.
func step_f071_manifest() -> void:
	var w: WorldService = AppState.get_services().world
	var m: ApiResult = await w.fetch_manifest()
	var body: Dictionary = m.body()
	var sha: int = 0
	for b: Variant in body.get("bundles", []) as Array:
		if b is Dictionary and String((b as Dictionary).get("sha256", "")).length() == 64:
			sha += 1
	await w.fetch_areas()
	var math: WorldAreaModel = w.area("learning_zone.math")
	var name_vi: String = String(math.name.get("vi", "")) if math != null else ""
	var map: Control = await open_screen(&"world_map")
	await until(func() -> bool: return map != null and map.get("model") != null, 15.0)
	await frames(20)
	var shown: PackedStringArray = []
	for l: Node in map.find_children("*", "", true, false):
		var text: String = String(l.get("text")) if (l is Label or l is Button) else ""
		if (l as Control).is_visible_in_tree() and text.contains("Vương quốc Số"):
			shown.append(text)
	var now: Dictionary = {"manifest_version": int(body.get("manifest_version", 0)), "etag": String(m.headers.get("etag", "")),
			"name_vi": name_vi, "map_labels": shown, "trace": m.trace_id}
	var path: String = out_dir.path_join("f071_manifest.json")
	var before: Dictionary = {}
	if FileAccess.file_exists(path):
		before = JSON.parse_string(FileAccess.get_file_as_string(path)) as Dictionary
	check("f071", "03_manifest_sha256", m.ok and sha > 0, "manifest_version %d, %d bundles with sha256, trace %s" % [now["manifest_version"], sha, m.trace_id])
	check("f071", "03_manifest_etag_header", not String(now["etag"]).is_empty(), "ETag \"%s\" (response headers %s)" % [now["etag"], str(m.headers.keys())])
	if before.is_empty() or String(opts.get("manifest", "before")) == "before":
		check("f071", "03_name_before", not name_vi.is_empty(), "\"%s\", map labels %s" % [name_vi, str(shown)])
		await shot("f071-03-world_map_v1")
	else:
		check("f071", "03_version_up", int(now["manifest_version"]) > int(before["manifest_version"]),
				"%d → %d, ETag %s → %s" % [before["manifest_version"], now["manifest_version"], before["etag"], now["etag"]])
		var expect: String = String(opts.get("name", ""))
		check("f071", "03_new_name_on_next_screen", name_vi == expect and shown.size() > 0 and String(shown[0]).contains(expect),
				"\"%s\" → \"%s\" (expected \"%s\"), map labels %s" % [before["name_vi"], name_vi, expect, str(shown)])
		await shot("f071-03-world_map_v2")
	await close_screen(&"world_map")
	var f: FileAccess = FileAccess.open(path, FileAccess.WRITE)
	f.store_string(JSON.stringify(now))
	f.close()


## Diagnostic of F063 #3: the URL and HTTP status of the formula SVGs of the first formula question (no token sent:
## math SVGs are public CDN content, ADR-0055).
func step_f063_math() -> void:
	var formula: Dictionary = await _assignment_intent(F063_FORMULA)
	var h: Control = await _open_player(formula)
	await frames(60)
	var cache: MathSvgCache = AppState.get_services().math_svg
	for n: Node in h.find_children("*", "MathInline", true, false):
		var a: MathAssetRefModel = n.get("asset") as MathAssetRefModel
		if a == null:
			continue
		var url: String = a.url(cache.cdn_base_url)
		var r: HttpTransport.Response = await cache.transport.send(HTTPClient.METHOD_GET, url, PackedStringArray(["Accept: image/svg+xml"]), "")
		var sha: String = MathSvgCache.sha256_hex(r.body) if r.body.size() > 0 else ""
		check("f063", "03_math_asset", r.status == 200 and sha == a.sha256, "loaded=%s url %s → result %d status %d, %d bytes, sha match %s (math_ref \"%s\", svg_url \"%s\", cdn \"%s\")" % [
				n.get("loaded"), url, r.result, r.status, r.body.size(), sha == a.sha256, a.math_ref, a.svg_url, cache.cdn_base_url])
	await close_screen(&"activity_host")



## F071 #13 / F073 diagnostic (batch 3): what `startMiniGame` returns for `--opt.config=<id>` (items, deadline, keys).
func step_f073_start() -> void:
	var svc: LearningService = AppState.get_services().learning
	var req: ApiRequest = ApiRequest.make_post(LearningService.PATH_MINIGAME_START % String(opts.get("config",
			"01936b2e-7c4a-7d10-9a3e-5b1c2d3e5a01")), {"context_type": "free_play"})
	req.idempotency_key = Uuid.v7()
	var res: ApiResult = await svc.call("_send", req)
	var b: Dictionary = res.body()
	var a: Dictionary = b.get("attempt", {}) as Dictionary if b.get("attempt") is Dictionary else {}
	var render: Variant = a.get("render", a.get("render_payload"))
	var s: MiniGameSessionModel = MiniGameSessionModel.from_dict(b, Time.get_unix_time_from_system()) if res.ok else null
	check("f073", "start", res.ok, "status %d trace %s; %s %s; keys %s; attempt keys %s; status %s; deadline %s server %s; render %s; parsed items %d" % [
			res.status, res.trace_id, b.get("code"), b.get("detail"), str(b.keys()), str(a.keys()), a.get("status"), b.get("deadline_at"), b.get("server_time"),
			JSON.stringify(render).left(600), s.items().size() if s != null else -1])


## F063 #5 recheck (lesson v2 with a summary, 2026-12-06 07:28 UTC): the attempt of the assignment is resumed past
## question 1, so the worked example of `--opt.lesson` (the `worked_example_ref` recorded on the first run) is opened
## through the host's own handler (`_on_worked_example_requested` → `getLesson` → overlay title + summary). Since F149
## the overlay opens at "Bước 1/3" and "49 + 7 = 56" is in step 3: "Tiếp" (`next_step`) until the 3 steps are shown.
func step_f063_worked_summary() -> void:
	var intent: Dictionary = await _assignment_intent(String(opts.get("title", F063_FORMULA_LATEST)))
	if intent.is_empty():
		check("f063", "05_assignment_listed", false, "-")
		return
	var h: Control = await _open_player(intent)
	var ref: String = String(opts.get("lesson", "01a24a09-f0dc-76c1-9922-03d68dbcd777"))
	await h.call("_on_worked_example_requested", ref)
	var worked: Control = h.get("_worked") as Control
	await until(func() -> bool: return worked.visible, 15.0)
	await frames(20)
	var guard: int = 0
	while worked.visible and int(worked.call("shown_step_count")) < 3 and guard < 3:
		guard += 1
		worked.call("next_step")
		await frames(15)
	var texts: PackedStringArray = []
	for n: Node in worked.find_children("*", "Label", true, false) + worked.find_children("*", "RichTextLabel", true, false):
		var t: String = (n as Label).text if n is Label else (n as RichTextLabel).get_parsed_text()
		if (n as CanvasItem).is_visible_in_tree() and not t.strip_edges().is_empty():
			texts.append(t.strip_edges())
	check("f063", "05_worked_example_summary", worked.visible and " | ".join(texts).contains("49 + 7 = 56"),
			"lesson %s, %d steps shown: %s" % [ref, int(worked.call("shown_step_count")), " | ".join(texts)])
	await shot("f063-05-worked_example_summary")
	await close_screen(&"activity_host")


## The visible inline-text labels of the RichContentViews under `root` (stem paragraphs, option contents).
func _inline_labels(root: Node) -> Array[RichTextLabel]:
	var out: Array[RichTextLabel] = []
	for n: Node in root.find_children("*", "", true, false):
		if n is RichContentView:
			for l: RichTextLabel in (n as RichContentView).inline_labels:
				if is_instance_valid(l) and l.is_visible_in_tree():
					out.append(l)
	return out


## Whether a shown text has neither a placeholder, nor LaTeX, nor the speech text of `speech` in place of a drawn formula.
func _drawn(text: String, speech: PackedStringArray) -> bool:
	if text.contains("[[math") or text.contains("\\(") or text.contains("\\[") or text.contains("frac"):
		return false
	for s: String in speech:
		if text.contains(s):
			return false
	return true


## ADR-0111 live check (LOCAL_DEVELOPMENT §5.2) on the seeded quiz "inline-math" (question devseed-pl-i1, assignment
## "[DEV] Công thức trong câu chữ (bản mới nhất)", follow_latest) of hs.an.3a: formulas written inside the texts arrive
## as `[[math:…]]` / `[[math-block:…]]` placeholders with their table, never LaTeX, and are drawn at their place — in
## the stem sentence ("Mẹ biếu bà ¼ số cam đó."), in the answer tiles (MathTileLabel), in a hint, in the option feedback
## and in the explanation (with its formula on its own line). A shown text holding a formula's speech text means the SVG
## was not drawn. The attempt is finished so the next run starts a new one. `--opt.title=` another assignment.
func step_inline_math() -> void:
	var title: String = String(opts.get("title", F063_INLINE))
	var intent: Dictionary = await _assignment_intent(title)
	check("inline_math", "assignment_listed", not intent.is_empty(), title)
	if intent.is_empty():
		return
	var h: Control = await _open_player(intent)
	var q: QuestionRendererBase = _question()
	check("inline_math", "question_shown", _host_state() == "PRESENTING" and q != null and q.item.type == "single_choice",
			"state %s, item %s" % [_host_state(), q.item.type if q != null else "-"])
	if q == null or _host_state() != "PRESENTING":
		await close_screen(&"activity_host")
		return
	await frames(60)
	var payload: String = JSON.stringify(q.item.render_payload)
	check("inline_math", "01_placeholders_no_latex", payload.contains("[[math:") and payload.contains("\"math_assets\"")
			and not payload.contains("\\(") and not payload.contains("frac") and not payload.contains("\"latex\""),
			"render payload %s" % payload.left(400))
	# Stem: the formula drawn inside the sentence; the accessible text reads it at its place.
	var stem: RichTextLabel = null
	for l: RichTextLabel in _inline_labels(q):
		if l.get_parsed_text().contains("12 quả cam"):
			stem = l
	var stem_text: String = stem.get_parsed_text() if stem != null else ""
	check("inline_math", "02_stem_formula_mid_sentence", stem != null and stem_text.contains("Mẹ biếu bà")
			and stem_text.contains("số cam đó") and _drawn(stem_text, PackedStringArray(["một phần tư"]))
			and stem.tooltip_text.contains("biếu bà một phần tư số cam"),
			"shown \"%s\", read \"%s\"" % [stem_text, stem.tooltip_text if stem != null else "-"])
	# Answer tiles with words around a formula: MathTileLabel over the tile, accessible name with the speech text.
	var tiles: PackedStringArray = []
	var tiles_ok: bool = true
	for n: Node in q.find_children("*", "Button", true, false):
		var over: RichTextLabel = n.get_node_or_null("MathText") as RichTextLabel
		if over != null and over.is_visible_in_tree():
			var shown: String = over.get_parsed_text()
			tiles.append("\"%s\" (read \"%s\")" % [shown, MathTileLabel.plain_text(n as Button)])
			tiles_ok = tiles_ok and shown.contains("quả, vì") and _drawn(shown, PackedStringArray(["chia"]))
	check("inline_math", "03_tiles_formula_in_text", tiles.size() >= 2 and tiles_ok, ", ".join(tiles))
	await shot("inline_math-01-stem_tiles")
	# Hint level 1: "Muốn tìm ¼ của một số, …".
	var hints: Control = h.get("_hints") as Control
	hints.call("request")
	await until(func() -> bool: return int(hints.get("level")) >= 1 or bool(hints.get("exhausted")), 10.0)
	await frames(30)
	var hint: String = (hints.get_node("%HintText") as RichTextLabel).get_parsed_text()
	check("inline_math", "04_hint_formula_in_text", hint.contains("Muốn tìm") and hint.contains("của một số") and _drawn(hint, PackedStringArray(["một phần tư"])),
			"level %s: \"%s\"" % [hints.get("level"), hint])
	await shot("inline_math-02-hint")
	# Wrong option "6 quả, vì 12 : 2 = 6" (option 2, not shuffled): its feedback and the explanation, formulas in place.
	var graded: bool = await _answer(1)
	await frames(60)
	var strip: Control = h.get("_feedback") as Control
	var fb: String = (strip.get("_feedback") as RichTextLabel).get_parsed_text() if strip != null else ""
	var expl_label: RichTextLabel = strip.get("_explanation") as RichTextLabel if strip != null else null
	var expl: String = expl_label.get_parsed_text() if expl_label != null and expl_label.visible else ""
	check("inline_math", "05_feedback_formula_in_text", graded and fb.contains("Chưa đúng: 6 quả là") and fb.contains("Đề hỏi")
			and _drawn(fb, PackedStringArray(["một phần hai", "một phần tư"])), "verdict %s, feedback \"%s\"" % [strip.call("verdict_kind") if strip != null else "-", fb])
	check("inline_math", "06_explanation_block_formula", expl.contains("Chia 12 quả cam") and expl.contains("Vậy")
			and _drawn(expl, PackedStringArray(["12 chia 4 bằng 3", "một phần tư"])), "explanation \"%s\"" % expl)
	await shot("inline_math-03-feedback_explanation")
	if _host_state() == "FEEDBACK":
		await h.call("press_primary")
	await until(func() -> bool: return _host_state() in ["RESULT", "RESULTS_LATER", "ERROR"], 30.0)
	await frames(20)
	check("inline_math", "07_submitted", _host_state() == "RESULT", _host_state())
	await close_screen(&"activity_host")


## F071 quickstart §2 #3 (ETag part, backend fix c8b5af0f): getWorldManifest answers with an ETag; the same request
## with If-None-Match = that ETag answers 304 without a body; a stale ETag answers 200 again.
func step_f071_etag() -> void:
	var w: WorldService = AppState.get_services().world
	var first: ApiResult = await w.call("_send", ApiRequest.make_get(WorldService.PATH_MANIFEST))
	var etag: String = String(first.headers.get("etag", ""))
	check("f071", "03_manifest_etag", first.status == 200 and not etag.is_empty(), "status %d, ETag %s, manifest_version %s, trace %s" % [
			first.status, etag, first.body().get("manifest_version"), first.trace_id])
	var again: ApiRequest = ApiRequest.make_get(WorldService.PATH_MANIFEST)
	again.headers["If-None-Match"] = etag
	var second: ApiResult = await w.call("_send", again)
	check("f071", "03_manifest_304", second.status == 304 and String(second.headers.get("etag", etag)) == etag,
			"status %d, ETag %s, trace %s" % [second.status, second.headers.get("etag", "-"), second.trace_id])
	var stale: ApiRequest = ApiRequest.make_get(WorldService.PATH_MANIFEST)
	stale.headers["If-None-Match"] = "\"stale-etag\""
	var third: ApiResult = await w.call("_send", stale)
	check("f071", "03_manifest_stale_etag_200", third.status == 200, "status %d, trace %s" % [third.status, third.trace_id])


## The interactive `balance_scale@1.0` item of "[DEV] Bài tập đủ dạng câu (bản mới nhất)" (item 7, left 3 × 7 g, tray
## 10/8/5/2/1 g): it renders, a student taps 10 + 8 + 2 + 1, "Kiểm tra" → the server replays the action log and grades
## it correct. Items before it are answered like step_f063 (#2); an attempt already past item 7, or one resumed at item 7
## with a saved answer (practice: the server caps the answers of an item, 409 ANSWER_LIMIT_REACHED), is submitted and a
## new attempt taken, so the taps always start from an empty right pan.
func step_balance() -> void:
	var title: String = String(opts.get("title", "[DEV] Bài tập đủ dạng câu (bản mới nhất)"))
	var intent: Dictionary = await _assignment_intent(title)
	if intent.is_empty():
		check("balance", "assignment_listed", false, title)
		return
	var h: Control = await _open_player(intent)
	var q: QuestionRendererBase = null
	var guard: int = 0
	for _pass: int in 3:
		guard = 0
		while guard < 16 and _host_state() in ["PRESENTING", "FEEDBACK"]:
			guard += 1
			q = _question()
			if _host_state() == "PRESENTING" and q != null and q.item.type == "interactive":
				break
			if _host_state() == "PRESENTING":
				await _answer(0)
			else:
				await h.call("press_primary")
				await until(func() -> bool: return _host_state() in ["PRESENTING", "RESULT", "RESULTS_LATER", "ERROR"], 20.0)
			await frames(10)
		q = _question()
		if _host_state() == "PRESENTING" and q != null and q.item.type == "interactive":
			var resumed: BalanceScaleWidget = (q as Node).get("balance") as BalanceScaleWidget
			if resumed == null or resumed.model.moves_used == 0:
				break
			print("live_world: balance item resumed with a saved answer (%s) — the attempt is submitted" % str(resumed.model.right_weights()))
			await h.call("_submit")
			await until(func() -> bool: return _host_state() in ["RESULT", "RESULTS_LATER", "ERROR"], 20.0)
		print("live_world: balance attempt ended in %s without a fresh interactive item — a new attempt" % _host_state())
		await close_screen(&"activity_host")
		intent = await _assignment_intent(title)
		h = await _open_player(intent)
	q = _question()
	var iq: Node = q as Node
	var widget: BalanceScaleWidget = iq.get("balance") as BalanceScaleWidget if iq != null else null
	check("balance", "renders", widget != null and widget.is_visible_in_tree(), "state %s, item %s %s, widget %s, config %s" % [
			_host_state(), q.item.position if q != null else -1, q.item.type if q != null else "-", widget != null,
			JSON.stringify(q.item.render_payload).left(400) if q != null else "-"])
	if widget == null:
		await close_screen(&"activity_host")
		return
	var m: BalanceScaleModel = widget.model
	check("balance", "config_left_3x7_tray", str(m.left_weights) == "[7, 7, 7]" and str(m.slots) == "[10, 8, 5, 2, 1]",
			"left %s, tray %s, max moves %d" % [str(m.left_weights), str(m.slots), m.moves_left()])
	await shot("balance-01-rendered")
	# A resumed attempt restores the saved moves (InteractiveAnswer replays the saved action log): only the weights
	# still missing go on and a weight outside 10 + 8 + 2 + 1 comes off — tapping a placed weight again removes it.
	var target: Array[int] = [10, 8, 2, 1]
	print("live_world: balance restored right %s, %d moves left" % [str(m.right_weights()), m.moves_left()])
	for slot: int in m.slots.size():
		if m.on_right[slot] != (m.slots[slot] in target):
			widget.tray_buttons[slot].pressed.emit()
			await frames(15)
	await shot("balance-02-level")
	var answer: InteractiveAnswer = q.answer as InteractiveAnswer
	var resp: Dictionary = answer.to_response()
	check("balance", "level_with_10_8_2_1", m.tilt() == BalanceScaleModel.Tilt.LEVEL and m.right_total() == 21,
			"right %d vs left %d, tilt %s; response %s" % [m.right_total(), m.left_total(), m.tilt(), JSON.stringify(resp).left(400)])
	var from: int = recorder.sent.size()
	await h.call("press_primary")
	await until(func() -> bool: return _host_state() in ["FEEDBACK", "RESULTS_LATER", "RESULT", "ERROR"], 20.0)
	await frames(20)
	var strip: Control = h.get("_feedback") as Control
	check("balance", "server_grades_correct", _host_state() in ["FEEDBACK", "RESULT"] and strip != null and strip.call("verdict_kind") == "correct",
			"state %s, verdict %s \"%s\"; %s" % [_host_state(), strip.call("verdict_kind") if strip != null else "-",
			strip.call("verdict_text") if strip != null else "-", ", ".join(recorder.traces_of("POST", "/learning/activity-attempts/", from))])
	await shot("balance-03-graded")
	await close_screen(&"activity_host")


## F149 quickstart §2 #3 for a student of another tenant: getLesson of the th-demo-a lesson answers 404.
func step_f149_other_tenant() -> void:
	var svc: LearningService = AppState.get_services().learning
	var lesson_id: String = String(opts.get("lesson", "01a24a09-f0dc-76c1-9922-03d68dbcd777"))
	var res: ApiResult = await svc.call("_send", ApiRequest.make_get(LearningService.PATH_LESSON % lesson_id))
	check("f149", "03_other_tenant_404", res.status == 404 and not JSON.stringify(res.body()).contains("we_mul7_add"),
			"tenant %s: status %d code %s trace %s" % [String(AppState.player.get("tenant_id", "")), res.status, res.body().get("code"), res.trace_id])
