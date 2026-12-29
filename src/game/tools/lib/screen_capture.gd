extends Node
## Worker of tools/capture_screens.gd (F096): builds each student screen of the journey on the contract fixtures and
## fakes of res://tests/fakes (FakeHttp, FakeClock — TEST-ONLY data, AGENTS R17: no network, no server state) and
## saves the window to `<screen>-<tag>-<size>-<lang>-<band>.png`. Loaded at run time so the autoloads exist when it
## compiles. Nothing here ships (tools/* is excluded from every export preset).

const SETTLE_FRAMES: int = 10
const SettingsScript := preload("res://scripts/core/settings.gd")
const SETTINGS_PATH: String = "user://capture_screens_settings.cfg"
## F113: landscape windows only (STUDENT_GAME_UX §2) plus the phone held upright (390×844), which shows the rotate
## prompt instead of the game. An unknown size is an error (never a silent fallback).
const SIZES: Dictionary = {
	"1280x720": Vector2i(1280, 720), "1024x600": Vector2i(1024, 600), "844x390": Vector2i(844, 390),
	"740x360": Vector2i(740, 360),
	# The smallest phone (360×640) held sideways and upright (the upright window shows the rotate prompt).
	"640x360": Vector2i(640, 360), "360x640": Vector2i(360, 640),
	"390x844": Vector2i(390, 844),
}
## Screen name → builder method. Order follows the student journey (STUDENT_GAME_UX §11).
const SCREENS: PackedStringArray = [
	"splash", "update_required", "update_required_web", "update_required_teacher", "login", "login_busy", "login_busy_cancel", "login_error_busy", "resume", "curfew", "character",
	"hub", "hub_onboarding", "hub_onboarding_step2", "hub_offline", "journal", "activity", "activity_selected",
	"activity_feedback", "activity_incorrect", "activity_feedback_math", "activity_inline_math",
	"activity_inline_math_feedback", "activity_hint", "activity_multiple", "activity_true_false",
	"activity_fill_blank", "activity_numeric", "activity_matching", "activity_ordering", "activity_drag_drop",
	# Phone layout of the question renderers (STUDENT_GAME_UX_LEARNING §3.3a): matching and ordering after one press of
	# "Xem thêm" (the rest of the cards).
	"activity_matching_more", "activity_ordering_more",
	# F063: the balance_scale widget of an interactive item (fresh; two weights on the right plate).
	"activity_balance_scale", "activity_balance_scale_placed",
	# Live run 2026-12-06 fixes: the seed's tallest balance board (fresh, then balanced) and answers that are one formula
	# (formula blocks / a formula written alone) next to a tile with words around a formula (fresh, then chosen).
	"activity_balance_scale_live", "activity_balance_scale_level", "activity_formula_options",
	"activity_formula_options_selected",
	# Phone layout of long choices: four tiles of words around a formula (two columns on a phone).
	"activity_formula_options_long",
	# Live run 2026-12-08 (phone fit, lot 3): the graded balance; the seed's inline-formula single choice — fresh, a hint,
	# graded (chosen + right tile in view), and `409 ANSWER_LIMIT_REACHED`.
	"activity_balance_scale_graded", "activity_inline_fraction", "activity_inline_fraction_hint",
	"activity_inline_fraction_feedback", "activity_answer_limit",
	"result", "world_map", "settings", "about",
	# F114: the Settings window per tab, the logout confirmation over it.
	"settings_graphics", "settings_sound", "settings_access", "settings_info", "settings_logout",
	# F069: progression, economy, achievements, solo challenge.
	"hub_progress", "game_menu", "level_up", "level_up_multi", "journey", "inventory", "shop", "shop_confirm", "shop_need_more",
	"history", "achievements", "collection", "showcase", "challenge_board", "challenge_locked", "challenge_no_tries",
	"challenge_hud", "challenge_result_failed", "challenge_result_succeeded",
	# F098: tap-to-answer (grading, right, not yet right + right answer from the server, two-tap confirmation).
	"activity_tap_grading", "activity_tap_correct", "activity_tap_incorrect", "activity_tap_confirm",
	# F099: media players (video playing with a caption, video question, audio lesson, simulation).
	"activity_video", "activity_video_cue", "activity_audio", "activity_simulation",
	# F113: a window taller than wide (capture with --sizes=390x844): the rotate prompt covers the game.
	"rotate_prompt",
	# F123: in-game notifications — bell count + toasts on the HUD, the inbox (rows / empty), the Settings tab.
	"hub_notifications", "notifications", "notifications_empty", "settings_notifications",
	# F142 T041 (AC-26): the neutral "match result adjusted" notification on top of the inbox (Xem → match history).
	"notifications_adjusted",
	# F102: the Party screen (leader, member with a reconnecting leader, alone + invitation), the invite picker, the
	# activity choice, the leave confirmation, the 3-2-1 countdown and the HUD party strip + invitation popup.
	"party", "party_member", "party_alone", "party_invite", "party_activity", "party_confirm", "party_countdown",
	"hub_party",
	# F119: the party lobby with its chat open (phone overlay / PC column) and the chat dock of a team battle in each state.
	"party_chat", "chat_team", "chat_menu", "chat_report", "chat_thanks", "chat_picker", "chat_blocked", "chat_muted",
	"chat_closed", "chat_care", "chat_mini",
	# F109: the Competition Arena (modes, leaderboards per server visibility, history, tournaments + bracket, duel), the
	# HUD queue bar / ready check and the battle screen (question, answer recorded, reveal, team, reconnect, results).
	"arena", "arena_leaderboard_goal", "arena_leaderboard_top", "arena_leaderboard_ranked", "arena_history",
	"arena_history_detail", "arena_tournaments", "arena_tournament_bracket", "arena_duel", "arena_queue",
	"arena_queue_timeout", "arena_ready_check", "arena_battle_question", "arena_battle_recorded", "arena_battle_reveal",
	"arena_battle_team", "arena_battle_reconnect", "arena_result_win", "arena_result_loss", "arena_result_quiz_goal",
	"arena_result_quiz_rank", "arena_result_cancelled",
	# F109 server deltas (2026-11-27): a friend's duel prompt on the HUD, the loss-streak encouragement, a tournament problem with its own sentence (`409 TOURNAMENT_FULL`). F110: F110Screens.CAPTURES. F111: F111Screens.CAPTURES. F112: F112Screens.CAPTURES (HUD chat, search, Quản lý club). F136: F136Screens.CAPTURES (S02 name step, "Hồ sơ của em"). F135: F135Screens.CAPTURES (S01 "Tạo tài khoản", S01c–S01e).
	"arena_duel_incoming", "arena_result_encouragement", "arena_tournament_error",
	# F109 T049 (AC-16): the arena report sheet with its optional note (result: reason + sample note; history: empty).
	"arena_result_report", "arena_history_report",
	# F142 T041 (AC-27): the neutral "adjusted" flag of a voided match on the history card and in its detail.
	"arena_history_adjusted", "arena_history_adjusted_detail",
	# The report limit (429 RATE_LIMITED, SECURITY_ARCHITECTURE §14): the care box of the chat dock and the notice of
	# the arena report sheet (result, history) say "try again later, tell a trusted adult now".
	"chat_report_limited", "arena_result_report_limited", "arena_history_report_limited",
	# F138: textured characters in game — the Wardrobe studio preview, the hub with other students around, an emote
	# played from the open emote wheel.
	"wardrobe_studio", "hub_crowd", "hub_emote", "hub_emote_play",
	# F141: "Nhà trường giao" off (the default of every tenant: no HUD button, journal on "Đang làm", Mây's 2nd and last
	# step, the inbox without school work) and on; a student of the tenant `common` (chat tab "Cộng đồng", neutral
	# wording with school work on).
	"f141_hub_off", "f141_hub_on", "f141_journal_off", "f141_journal_on", "f141_onboarding_off",
	"f141_notifications_off", "f141_common_chat", "f141_common_journal_on",
	# F064 T029: the Exam Zone — rules (results after close), runner (question 1 answered, question 3 flagged), the
	# submit confirmation, the released result and "results pending".
	"exam_rules", "exam_runner", "exam_confirm", "exam_result", "exam_results_pending",
	# Live run 2026-12-06 (batch 3): a mini-game that does not exist for the student (`404`) — "not available", only
	# "Quay lại" (STUDENT_GAME_UX_LEARNING §3.5).
	"minigame_not_available",
	# F073 fix (live run 2026-12-06): one clock in the mini-game HUD — "Có tính giờ" + sand glass for g1_3, mm:ss for the
	# other bands; nothing on the stage. A matching play 3 min long, then 90 s later (sand half down).
	"minigame_timed", "minigame_timed_half",
	# F073 phone fix: the same timed matching game inside the activity player (quest step / assignment) — the header
	# holds the clock (sand glass for g1_3), Mây gives his row to the cards; and a question longer than the phone
	# ("Xem thêm" above "Xong").
	"minigame_timed_embedded", "minigame_long",
	# F148 (F148-AC-11): the third-person camera at the Hub south edge (lake opening, back to the invisible boundary wall)
	# and against the north wall of the south-west house zoomed in to 4 m.
	"hub_edge_south", "hub_edge_house",
	# WORLD_DESIGN §4.1 (hubhint 2026-12-10): the player next to "Phòng thi" and next to "Bảng tin sự kiện" — the HUD
	# name chip of the place beside the action button (on a phone the joystick shows as on a touch screen).
	"hub_near_exam", "hub_near_events",
	# F149 (F149-AC-15): the worked example overlay after a wrong answer — problem + step 1, the last step with the
	# self-explain prompt, and "not available yet" when getLesson is refused.
	"worked_example_step1", "worked_example_last", "worked_example_unavailable", "worked_example_formula",
]
## F138: TEST-ONLY looks of the students around the player in `hub_crowd` (catalog codes; display only).
const CROWD: Array = [
	["hair_ponytail_01", "hair_col_03", "outfit_sport_01", "tone_02", "kid_b", "back", "acc_backpack_owl"],
	["hair_curly_01", "hair_col_01", "outfit_star_01", "tone_05", "kid_c", "head", "acc_cap_star"],
	["hair_braids_01", "hair_col_07", "outfit_rain_01", "tone_03", "kid_a", "face", "acc_glasses_round"],
	["hair_spiky_01", "hair_col_05", "outfit_explorer_01", "tone_06", "kid_d", "hand", "acc_flag_small"],
	["hair_short_01", "hair_col_02", "outfit_casual_01", "tone_01", "kid_a", "", ""],
	["hair_bob_01", "hair_col_08", "outfit_school_01", "tone_04", "kid_b", "head", "acc_cap_star"],
]
## Place of each crowd member: [metres ahead of the player, metres to the side, animation].
const CROWD_PLACES: Array = [[1.4, -1.5, "idle"], [1.8, 1.3, "wave"], [2.8, -0.3, "walk"], [3.4, 2.0, "clap"],
	[4.2, -2.2, "run"], [5.0, 0.7, "dance"]]
## Sample look of the local player (catalog codes of the F070 fixture; display only).
const SAMPLE_AVATAR: Dictionary = {
	"body_type": "kid_a", "skin_tone": "tone_03", "hair": {"item_id": "hair_bob_01", "color": "hair_col_02"},
	"outfit": {"item_id": "outfit_school_01"}, "accessories": [{"slot": "back", "item_id": "acc_backpack_owl"}],
	"emote_slots": ["emote_wave", "emote_clap"],
}

var _harness: AuthHarness = null
var _settings: Node = null
var _band: String = "g1_3"


const JPG_QUALITY: float = 0.88
## The activity player script (its State enum: a tap that did not send the answer yet still PRESENTING).
const HOST_SCRIPT := preload("res://scenes/learning/activity_host.gd")

## Output format of the captures (`--format=png|jpg`).
var image_format: String = "png"
var _args: PackedStringArray = []


func _arg(name: String, fallback: String) -> String:
	for arg: String in _args:
		if arg.begins_with("--%s=" % name):
			return arg.trim_prefix("--%s=" % name)
	return fallback


## Coroutine: captures the screens selected by `args` (see tools/capture_screens.gd); returns the exit code.
func run(args: PackedStringArray) -> int:
	_args = args
	var out_dir: String = _arg("out", ProjectSettings.globalize_path("user://capture_screens"))
	var tag: String = _arg("tag", "after")
	_band = _arg("band", "g1_3")
	var only: PackedStringArray = _arg("screens", "").split(",", false)
	var sizes: PackedStringArray = _arg("sizes", "1280x720").split(",", false)
	var locales: PackedStringArray = _arg("locales", "vi-VN").split(",", false)
	# F138: --kit=code draws every avatar with the F068 code meshes (the release look, hybrid 2026-12-03);
	# --format=jpg writes JPEG (repo screenshots) instead of PNG.
	TexturedKit.enabled = _arg("kit", "textured") != "code"
	image_format = "jpg" if _arg("format", "png") == "jpg" else "png"
	DirAccess.make_dir_recursive_absolute(out_dir)
	DirAccess.remove_absolute(SETTINGS_PATH)
	_settings = SettingsScript.new() as Node
	_settings.call("load_from", SETTINGS_PATH)
	_settings.set("quality_preset", QualityPolicy.MEDIUM)
	QualityManager.settings = _settings
	QualityManager.apply_preset(QualityPolicy.MEDIUM, false)
	AuthService.autostart = false
	# F097: the density Theme of the band (as Boot does), so g6_7 captures show the g6_7 sizes.
	if AppState.theme_service == null:
		AppState.theme_service = ThemeService.new(_band)
	AppState.theme_service.attach(get_tree().root)
	var count: int = 0
	for screen: String in SCREENS + F110Screens.CAPTURES + F111Screens.CAPTURES + F112Screens.CAPTURES + F136Screens.CAPTURES \
			+ F135Screens.CAPTURES:
		if not only.is_empty() and not screen in only:
			continue
		for size_name: String in sizes:
			for locale: String in locales:
				if not SIZES.has(size_name):
					printerr("capture_screens: unknown size %s (known: %s)" % [size_name, ", ".join(SIZES.keys())])
					return 2
				var size: Vector2i = SIZES[size_name] as Vector2i
				DisplayServer.window_set_size(size)
				get_tree().root.size = size
				AppState.set_grade_band(_band)
				Settings.set_locale(locale, false)
				var node: Node = null
				if screen.begins_with("f135_"):
					_harness = AuthHarness.create()
					node = await F135Screens.build(screen.trim_prefix("f135_"), get_tree().root, _harness.auth, _harness.http)
				elif screen.begins_with("f136_"):
					await _sign_in(true)
					node = await F136Screens.build(screen.trim_prefix("f136_"), get_tree().root, AppState.get_services(),
							_harness.http)
				elif screen.begins_with("f112_"):
					node = await F112Screens.capture(await _world(), screen.trim_prefix("f112_"), _harness.http)
				elif screen.begins_with("f111_"):
					node = await F111Screens.capture(await _world(), screen.trim_prefix("f111_"), _harness.http)
				elif screen.begins_with("f110_"):
					node = await F110Screens.capture(await _world(), screen.trim_prefix("f110_"), _harness.http)
				elif screen.begins_with("arena"):
					# F109: every arena screen is one CompetitionScreens view.
					node = await _arena_world("arena" if screen == "arena" else screen.trim_prefix("arena_"))
				elif screen.begins_with("update_required"):
					node = _update_required(screen)
				else:
					node = await call("_screen_" + screen) as Node
				if node == null:
					printerr("capture_screens: %s could not be built" % screen)
					continue
				for i: int in SETTLE_FRAMES:
					await get_tree().process_frame
				await RenderingServer.frame_post_draw
				var image: Image = get_tree().root.get_texture().get_image()
				var moments: int = clampi(_arg("seq", "1").to_int(), 1, 16)
				if moments > 1:
					image = await _sequence(image, moments, maxi(1, _arg("every", "15").to_int()))
				var file: String = "%s-%s-%s-%s-%s.%s" % [screen, tag, size_name, locale.substr(0, 2), _band, image_format]
				if image_format == "jpg":
					image.save_jpg(out_dir.path_join(file), JPG_QUALITY)
				else:
					image.save_png(out_dir.path_join(file))
				count += 1
				node.queue_free()
				await _reset()
	print("capture_screens: %d images (%s, %s) in %s" % [count, tag, RenderingServer.get_current_rendering_method(),
			out_dir])
	_settings.free()
	DirAccess.remove_absolute(SETTINGS_PATH)
	return 0


## --seq=N --every=F: a contact sheet of N moments F frames apart (four a row), to see what moves on a screen.
func _sequence(first: Image, moments: int, every: int) -> Image:
	var cell: Vector2i = Vector2i(first.get_width() / 2, first.get_height() / 2)
	var sheet: Image = Image.create_empty(cell.x * mini(moments, 4), cell.y * ceili(moments / 4.0), false, Image.FORMAT_RGB8)
	var image: Image = first
	for i: int in moments:
		if i > 0:
			for f: int in every:
				await get_tree().process_frame
			await RenderingServer.frame_post_draw
			image = get_tree().root.get_texture().get_image()
		image.convert(Image.FORMAT_RGB8)
		image.resize(cell.x, cell.y, Image.INTERPOLATE_LANCZOS)
		sheet.blit_rect(image, Rect2i(Vector2i.ZERO, cell), Vector2i((i % 4) * cell.x, (i / 4) * cell.y))
	return sheet


func _reset() -> void:
	await get_tree().process_frame
	ProjectSettings.set_setting(InstantAnswerPolicy.SETTING, PackedStringArray())
	if _harness != null:
		_harness.dispose()
		_harness = null
	AppState.player = {}
	AppState.feature_flags = {}
	TenantWording.apply(false)
	AuthService.form.reset_for_new_user()
	await get_tree().process_frame


## A signed-in student on FakeHttp with the services wired to it (AppState.services).
func _sign_in(first_time: bool = false) -> void:
	_harness = AuthHarness.create()
	await _harness.sign_in()
	if first_time:
		ProfileFixtures.script_first_time(_harness.http)
	else:
		ProfileFixtures.script_ready(_harness.http)
	_harness.http.reply(WorldFixtures.ROUTE_AREAS, 200, WorldFixtures.areas())
	_harness.http.reply(WorldFixtures.ROUTE_EXPLORATION, 200, WorldFixtures.exploration())
	_harness.http.reply("GET /learning/my-assignments", 200, AssignmentFixtures.two())
	_harness.http.reply("GET /game/quests", 200, {"data": [], "page": {"has_more": false}})
	F069Fixtures.script_all(_harness.http, _band)
	# F123: two unread notifications (bell count) and the inbox sample.
	NotificationFixtures.script(_harness.http)
	# F102: no party by default (the HUD shows the "Nhóm" button); the party screens script their own party.
	PartyFixtures.script(_harness.http, "", true)
	AppState.services = ServiceLocator.new(_harness.api, AppState, _harness.clock)
	AppState.player = AuthHarness.bootstrap()
	AppState.set_grade_band(_band)
	# F119: the chat fixtures (party channel history, quick messages, stickers on the fixture CDN).
	ChatScreens.prepare(AppState.get_services(), _harness.http)


func _add(path: String) -> Node:
	var node: Node = (load(path) as PackedScene).instantiate()
	get_tree().root.add_child(node)
	return node


func _screen_splash() -> Node:
	return _add("res://scenes/bootstrap/Splash.tscn")


## F133 T023: "Cần cập nhật" — update_required (store page), _web (reload the page), _teacher (ask the teacher).
func _update_required(screen: String) -> Node:
	AuthService.min_client_version = "1.3.0"
	var node: Node = _add("res://scenes/bootstrap/UpdateRequired.tscn")
	node.call("show_action", {"update_required_web": UpdateService.Action.RELOAD_PAGE,
		"update_required_teacher": UpdateService.Action.ASK_TEACHER}.get(screen, UpdateService.Action.OPEN_STORE))
	return node


func _screen_login() -> Node:
	return _add("res://scenes/auth/Login.tscn")


func _screen_login_busy() -> Node:
	AuthService.form.begin_submit("hs.an.3a")
	return _add("res://scenes/auth/Login.tscn")


## S01 §8 "hủy được sau 10 s": the cancel button of a slow sign-in.
func _screen_login_busy_cancel() -> Node:
	# Pretends the sign-in started 11 s ago (the button appears after 10 s).
	AuthService.form.begin_submit("hs.an.3a")
	var node: Node = _add("res://scenes/auth/Login.tscn")
	await get_tree().process_frame
	node.set("busy_since_msec", int(node.get("busy_since_msec")) - 11000)
	return node


func _screen_login_error_busy() -> Node:
	AuthService.form.begin_submit("hs.an.3a")
	AuthService.form.end_submit("UNAVAILABLE")
	return _add("res://scenes/auth/Login.tscn")


func _screen_resume() -> Node:
	return _add("res://scenes/auth/ResumeSplash.tscn")


func _screen_curfew() -> Node:
	AuthService.reopen_text = "06:00"
	return _add("res://scenes/auth/CurfewNotice.tscn")


func _screen_character() -> Node:
	await _sign_in(true)
	var node: Node = _add("res://scenes/character/CharacterCreation.tscn")
	for i: int in 60:
		await get_tree().process_frame
		var model: CharacterCreationModel = node.get("model") as CharacterCreationModel
		if model != null and model.state != CharacterCreationModel.State.LOADING:
			break
	return node


func _world(onboarding: bool = false, prepare: Callable = Callable()) -> Node:
	await _sign_in()
	if prepare.is_valid():
		prepare.call()
	# Device flag of Mây's guide in RAM only (never saved by the capture).
	Settings.onboarding_hub_seen = not onboarding
	var world: Node = _add("res://scenes/world/WorldRoot.tscn")
	for i: int in 30:
		await get_tree().process_frame
	var profile: ProfileService = AppState.get_services().profile
	if profile.profile == null:
		await profile.fetch_profile()
	if profile.profile != null:
		profile.profile.avatar_config = AvatarConfigModel.from_dict(SAMPLE_AVATAR)
	var zone: ZoneRoot = world.get("zone") as ZoneRoot
	if zone != null and zone.player != null:
		var rig: AvatarBuilder = zone.player.get_node_or_null("AvatarRig") as AvatarBuilder
		if rig != null:
			rig.apply(AvatarConfigModel.from_dict(SAMPLE_AVATAR))
	# The equipped emotes of the sample look (the HUD emote button is enabled as for a student with emotes).
	var wheel: EmoteWheel = world.find_child("EmoteWheel", true, false) as EmoteWheel
	if wheel != null:
		wheel.set_emotes(AvatarConfigModel.from_dict(SAMPLE_AVATAR).emote_slots)
	return world


func _screen_hub() -> Node:
	return await _world()


func _screen_hub_onboarding() -> Node:
	return await _world(true)


func _screen_hub_onboarding_step2() -> Node:
	var world: Node = await _world(true)
	var hud: CanvasLayer = world.find_child("MainHud", true, false) as CanvasLayer
	(hud.call("onboarding") as OnboardingHint).next()
	return world


func _screen_hub_offline() -> Node:
	var world: Node = await _world()
	var hud: CanvasLayer = world.find_child("MainHud", true, false) as CanvasLayer
	hud.call("show_hub_notice", "ui.realtime.reconnecting")
	return world


func _open_panel(world: Node, screen_id: StringName, args: Dictionary = {}) -> void:
	EventBus.ui_requested.emit(screen_id, args)
	for i: int in 40:
		await get_tree().process_frame


## F148: the player at the Hub south edge (z = 26,8 in the lake opening), facing north towards the Spark Tree, the camera
## behind it over the boundary wall (before F148 the SpringArm hit the 2 m invisible wall: camera inside the head).
func _screen_hub_edge_south() -> Node:
	return await _edge_world(Vector3(0.0, 0.0, 26.8), 0.0, CharacterDefaults.CAMERA_DISTANCE_DEFAULT)


## F148: back to the north wall of the house HouseSouthWest, the camera turned to the house and zoomed in to 4 m: the
## camera stays on the player's side of the wall; the avatar hides (shadow kept) while the camera touches it.
func _screen_hub_edge_house() -> Node:
	return await _edge_world(Vector3(-12.5, 0.0, 19.3), 0.0, CharacterDefaults.CAMERA_DISTANCE_MIN)


func _edge_world(at: Vector3, yaw: float, distance: float) -> Node:
	var world: Node = await _world()
	var zone: ZoneRoot = world.get("zone") as ZoneRoot
	if zone == null or zone.player == null:
		return world
	zone.player.global_position = at
	zone.player.velocity = Vector3.ZERO
	zone.player.call("face", yaw)
	var rig: CameraRig = zone.player.get("camera_rig") as CameraRig
	if rig != null and rig.spring_arm != null:
		rig.spring_arm.spring_length = distance
	for i: int in 10:
		await get_tree().physics_frame
	var arm: SpringArm3D = rig.spring_arm if rig != null else null
	print("capture_screens: %s player %s spring %.2f / %.2f" % [_band, zone.player.global_position,
			arm.get_hit_length() if arm != null else -1.0, arm.spring_length if arm != null else -1.0])
	return world


## WORLD_DESIGN §4.1: the player in front of the exam board ("Phòng thi"), facing it.
func _screen_hub_near_exam() -> Node:
	return await _near_world(Vector3(-6.0, 0.0, 5.4))


## WORLD_DESIGN §4.1: the player in front of the event board ("Bảng tin sự kiện"), facing it.
func _screen_hub_near_events() -> Node:
	return await _near_world(Vector3(-8.0, 0.0, -3.6))


func _near_world(at: Vector3) -> Node:
	var world: Node = await _edge_world(at, 0.0, CharacterDefaults.CAMERA_DISTANCE_DEFAULT)
	for i: int in 20:
		await get_tree().physics_frame
	var hud: CanvasLayer = world.find_child("MainHud", true, false) as CanvasLayer
	if hud != null and CompactPolicy.is_compact(Vector2(get_tree().root.size)):
		(hud.find_child("Joystick", true, false) as Control).visible = true
	var chip: PlaceHintChip = hud.call("place_hint") as PlaceHintChip if hud != null else null
	print("capture_screens: place hint '%s' at %s" % [chip.shown_text() if chip != null else "", chip.get_global_rect()
			if chip != null else Rect2()])
	return world


## F138: the Wardrobe (CustomizationStudio) and its avatar preview.
func _screen_wardrobe_studio() -> Node:
	var world: Node = await _world()
	_harness.http.reply(ProfileFixtures.ROUTE_PRESETS, 200, ProfileFixtures.preset_list([1]))
	await _open_panel(world, &"wardrobe")
	return world


## F138: the hub with six other students (TEST-ONLY looks, RemotePlayer scene) in front of the player, walking, running
## or playing an emote — textured avatars at LOD0/LOD1 distances.
func _screen_hub_crowd() -> Node:
	var world: Node = await _world()
	var zone: ZoneRoot = world.get("zone") as ZoneRoot
	if zone == null or zone.player == null:
		return world
	var rig: CameraRig = zone.player.get("camera_rig") as CameraRig
	var yaw: float = rig.yaw() if rig != null else 0.0
	var forward: Vector3 = Vector3(0, 0, -1).rotated(Vector3.UP, yaw)
	var right: Vector3 = Vector3(1, 0, 0).rotated(Vector3.UP, yaw)
	var scene: PackedScene = load("res://scenes/character/RemotePlayer.tscn") as PackedScene
	for i: int in CROWD.size():
		var look: Array = CROWD[i] as Array
		var place: Array = CROWD_PLACES[i] as Array
		var config: Dictionary = {"schema_version": 1, "body_type": look[4], "skin_tone": look[3],
			"hair": {"item_id": look[0], "color": look[1]}, "outfit": {"item_id": look[2]}, "accessories": [],
			"emote_slots": []}
		if not String(look[5]).is_empty():
			config["accessories"] = [{"slot": look[5], "item_id": look[6]}]
		var rp: RemotePlayer = scene.instantiate() as RemotePlayer
		zone.add_child(rp)
		rp.setup(500 + i, PublicPlayerModel.from_dict({"user_id": "7d1e2f3a-4b5c-4d6e-9f0a-%012d" % (900 + i),
			"nickname": "Bạn %d" % (i + 1), "avatar_config": config, "level": 3 + i}), null)
		rp.global_position = zone.player.global_position + forward * float(place[0]) + right * float(place[1])
		rp.avatar.rotation.y = yaw + PI + (0.35 if i % 2 == 0 else -0.35)
		var anim: String = String(place[2])
		if anim in ["idle", "walk", "run"]:
			rp.anim_driver.set_locomotion(anim)
		else:
			rp.play_emote("emote_" + anim)
	for i: int in 24:
		await get_tree().process_frame
	return world


## F138: the emote wheel open on the HUD while the player plays "Vẫy tay" (textured `wave` clip, happy face).
func _screen_hub_emote() -> Node:
	var world: Node = await _world()
	var zone: ZoneRoot = world.get("zone") as ZoneRoot
	var wheel: EmoteWheel = world.find_child("EmoteWheel", true, false) as EmoteWheel
	if wheel != null:
		wheel.open()
	var driver: AnimDriver = zone.player.get("anim_driver") as AnimDriver if zone != null and zone.player != null else null
	if driver != null:
		var visual: ItemVisual = ItemVisual.load_item("emote_wave")
		driver.play_emote("emote_wave", visual.emote_clip if visual != null else null)
	for i: int in 30:
		await get_tree().process_frame
	return world


## F138: right after choosing "Vẫy tay" on the wheel: the wheel closed, the player mid-wave (textured clip, happy face).
func _screen_hub_emote_play() -> Node:
	var world: Node = await _screen_hub_emote()
	var wheel: EmoteWheel = world.find_child("EmoteWheel", true, false) as EmoteWheel
	if wheel != null:
		wheel.close()
	for i: int in 6:
		await get_tree().process_frame
	return world


func _screen_journal() -> Node:
	var world: Node = await _world()
	await _open_panel(world, &"quest_journal", {"tab": "assigned"})
	return world


func _screen_world_map() -> Node:
	var world: Node = await _world()
	await _open_panel(world, &"world_map")
	return world


func _screen_settings() -> Node:
	var world: Node = await _world()
	await _open_panel(world, &"settings")
	return world


## F114: the Settings window on one tab (older panels without tabs show their only page).
func _settings_tab(tab: String) -> Node:
	var world: Node = await _world()
	await _open_panel(world, &"settings")
	var panel: Node = world.find_child("SettingsPanel", true, false)
	if panel != null and panel.has_method("show_tab"):
		panel.call("show_tab", tab)
	return world


func _screen_settings_graphics() -> Node:
	return await _settings_tab("graphics")


func _screen_settings_sound() -> Node:
	return await _settings_tab("sound")


func _screen_settings_access() -> Node:
	return await _settings_tab("access")


func _screen_settings_info() -> Node:
	return await _settings_tab("info")


## F114: "Đăng xuất" pressed → the confirmation over the Settings window (nested scrim).
func _screen_settings_logout() -> Node:
	var world: Node = await _world()
	await _open_panel(world, &"settings")
	var logout: Button = world.find_child("Logout", true, false) as Button
	if logout != null:
		logout.pressed.emit()
	for i: int in 20:
		await get_tree().process_frame
	return world


## F123: two notifications arrive while the student plays — an invitation and new school work (toasts + bell count).
func _screen_hub_notifications() -> Node:
	var world: Node = await _world()
	var notes: NotificationService = AppState.get_services().notifications
	notes.handle_message(NotificationService.MSG_CREATED, NotificationFixtures.created("friend_request"))
	notes.handle_message(NotificationService.MSG_CREATED, NotificationFixtures.created("assignment_new"))
	return world


## F123: the inbox from the bell (rows newest first, "Mới" on the unread ones).
func _screen_notifications() -> Node:
	var world: Node = await _world()
	await _open_panel(world, &"notification_inbox")
	return world


## F142 T041 (F142-AC-26): a voided match notification (same neutral sentence for everyone) on top of the inbox.
func _screen_notifications_adjusted() -> Node:
	var world: Node = await _world()
	var items: Array = NotificationFixtures.sample_items()
	items.push_front(NotificationFixtures.item("match_result_adjusted", "match_result_adjusted", {}, false,
			"open_match_history", "2026-11-21T09:00:00Z"))
	_harness.http.clear(NotificationFixtures.ROUTE_LIST).reply(NotificationFixtures.ROUTE_LIST, 200,
			NotificationFixtures.page(items, 3))
	AppState.get_services().notifications.reset()
	await _open_panel(world, &"notification_inbox")
	return world


## F123: the inbox without any notification (Mây explains where they come from).
func _screen_notifications_empty() -> Node:
	var world: Node = await _world()
	NotificationFixtures.script(_harness.http, true)
	AppState.get_services().notifications.reset()
	await _open_panel(world, &"notification_inbox")
	return world


func _screen_settings_notifications() -> Node:
	return await _settings_tab("notifications")


# ---------- F102 party ----------

## The world with the sample party of the signed-in student (leader, or a member when `member`) loaded.
func _party_world(alone: bool = false, member: bool = false) -> Node:
	var world: Node = await _world()
	var party: PartyService = AppState.get_services().party
	party._refresh_self()
	PartyFixtures.script(_harness.http, party.store.self_id, alone)
	if member:
		var data: String = JSON.stringify(PartyFixtures.party()).replace(PartyFixtures.MEMBER, party.store.self_id)
		_harness.http.clear(PartyFixtures.ROUTE_MY_PARTY).reply(PartyFixtures.ROUTE_MY_PARTY, 200, JSON.parse_string(data))
	if alone:
		_harness.http.clear(PartyFixtures.ROUTE_INVITATIONS).reply(PartyFixtures.ROUTE_INVITATIONS, 200,
				PartyFixtures.invitations(party.now_ms()))
	await party.load_my_party()
	if not alone:
		await party.load_eligible()
	return world


func _party_lobby(world: Node) -> PartyLobby:
	await _open_panel(world, &"party")
	return world.find_child("PartyLobby", true, false) as PartyLobby


## Leader of "Nhóm Sao Băng": cards, the quest chosen, GauNau15 not ready yet (Start grey with the reason).
func _screen_party() -> Node:
	var world: Node = await _party_world()
	await _party_lobby(world)
	return world


## A member: the leader is reconnecting (banner, faded card) and GauNau15 is ready.
func _screen_party_member() -> Node:
	var world: Node = await _party_world(false, true)
	var party: PartyService = AppState.get_services().party
	await _party_lobby(world)
	party.handle_message("party.member.status_changed", {"party_id": PartyFixtures.PARTY_ID, "user_id": PartyFixtures.LEADER,
		"status": "disconnected"})
	party.handle_message("party.member.ready_changed", PartyFixtures.ws("member.ready_changed.ready"))
	return world


## Alone: Mây, "Tạo nhóm và mời bạn" and a pending invitation.
func _screen_party_alone() -> Node:
	var world: Node = await _party_world(true)
	await _party_lobby(world)
	return world


func _screen_party_invite() -> Node:
	var world: Node = await _party_world()
	var lobby: PartyLobby = await _party_lobby(world)
	lobby.picker().open(AppState.get_services().party)
	for i: int in 20:
		await get_tree().process_frame
	return world


func _screen_party_activity() -> Node:
	var world: Node = await _party_world()
	var lobby: PartyLobby = await _party_lobby(world)
	lobby.selector().open(AppState.get_services().party, _band)
	for i: int in 20:
		await get_tree().process_frame
	if not lobby.selector().uses_cards():
		lobby.selector().dropdown_button().pressed.emit()
	return world


func _screen_party_confirm() -> Node:
	var world: Node = await _party_world()
	var lobby: PartyLobby = await _party_lobby(world)
	lobby.leave_button().pressed.emit()
	return world


func _screen_party_countdown() -> Node:
	var world: Node = await _party_world()
	var lobby: PartyLobby = await _party_lobby(world)
	lobby.start_countdown()
	return world


## The HUD in a party (member strip) with an invitation popup from another party.
func _screen_hub_party() -> Node:
	var world: Node = await _party_world()
	var party: PartyService = AppState.get_services().party
	var hud: CanvasLayer = world.find_child("MainHud", true, false) as CanvasLayer
	var invitation: Dictionary = PartyFixtures.invitation_ws(party.now_ms())
	(invitation["inviter"] as Dictionary)["nickname"] = "SaoBang12"
	hud.call("show_invitation", InvitationModel.from_dict(invitation))
	return world


# ---------- F119 chat ----------

## The party lobby with the party chat: open in the activity column on a PC, opened from "Chat nhóm" on a phone.
func _screen_party_chat() -> Node:
	var world: Node = await _party_world()
	var lobby: PartyLobby = await _party_lobby(world)
	if lobby.chat_button().visible:
		lobby.chat_button().pressed.emit()
	for i: int in 20:
		await get_tree().process_frame
	return world


## The world with the chat dock of a team battle in one state (where the match / boss screens embed it).
func _chat_world(view: String) -> Node:
	var world: Node = await _world()
	var layer: CanvasLayer = CanvasLayer.new()
	layer.name = "ChatLayer"
	layer.layer = 20
	world.add_child(layer)
	var screen: Control = Control.new()
	screen.set_anchors_preset(Control.PRESET_FULL_RECT)
	screen.mouse_filter = Control.MOUSE_FILTER_IGNORE
	layer.add_child(screen)
	await ChatScreens.build(view, screen, AppState.get_services(), _harness.http)
	for i: int in 20:
		await get_tree().process_frame
	return world


func _screen_chat_team() -> Node:
	return await _chat_world("team")


func _screen_chat_menu() -> Node:
	return await _chat_world("menu")


func _screen_chat_report() -> Node:
	return await _chat_world("report")


func _screen_chat_thanks() -> Node:
	return await _chat_world("thanks")


func _screen_chat_picker() -> Node:
	return await _chat_world("picker")


func _screen_chat_blocked() -> Node:
	return await _chat_world("blocked")


func _screen_chat_muted() -> Node:
	return await _chat_world("muted")


func _screen_chat_closed() -> Node:
	return await _chat_world("closed")


func _screen_chat_care() -> Node:
	return await _chat_world("care")


func _screen_chat_mini() -> Node:
	return await _chat_world("mini")


func _screen_chat_report_limited() -> Node:
	return await _chat_world("report_limited")


# ---------- F109 arena ----------

## The world with one arena state (CompetitionScreens) on a layer above it: the arena window / HUD queue bar / ready
## check over the world, the battle screen covering it.
func _arena_world(view: String) -> Node:
	var world: Node = await _world()
	var layer: CanvasLayer = CanvasLayer.new()
	layer.name = "ArenaLayer"
	layer.layer = 20
	world.add_child(layer)
	var screen: Control = Control.new()
	screen.set_anchors_preset(Control.PRESET_FULL_RECT)
	screen.mouse_filter = Control.MOUSE_FILTER_IGNORE
	layer.add_child(screen)
	await CompetitionScreens.build(view, screen, AppState.get_services(), _harness.http)
	for i: int in 20:
		await get_tree().process_frame
	return world


func _screen_about() -> Node:
	var world: Node = await _world()
	await _open_panel(world, &"settings")
	var panel: Node = world.find_child("SettingsPanel", true, false)
	if panel != null:
		panel.call("show_licenses")
	return world


## given (optional): the attempt to open instead of the contract example; its formula SVGs are served at once.
func _activity_host(types: PackedStringArray = [], given: Dictionary = {}) -> Control:
	await _sign_in()
	if not given.is_empty():
		var cdn: String = (AppState.services as ServiceLocator).math_svg.cdn_base_url
		# The real MathJax SVGs at their own routes first (FakeHttp serves the first matching route).
		LearningFixtures.serve_mathjax(_harness.http)
		_harness.http.reply_bytes("GET %s/math/*" % cdn, 200, LearningFixtures.math_svg())
		_harness.http.reply_bytes(LearningFixtures.ROUTE_MATH, 200, LearningFixtures.math_svg())
	var host: Control = (load("res://scenes/learning/ActivityHost.tscn") as PackedScene).instantiate() as Control
	host.set("services", AppState.services)
	host.set("client_version", AuthHarness.VERSION)
	host.set("grade_band", _band)
	get_tree().root.add_child(host)
	var attempt: Dictionary = LearningFixtures.fresh_attempt() if types.is_empty() \
			else LearningFixtures.attempt_with_types(types)
	if not given.is_empty():
		attempt = given
	_harness.http.reply(LearningFixtures.ROUTE_START, 201, attempt)
	_harness.http.reply(LearningFixtures.ROUTE_HINT, 200, LearningFixtures.hint())
	_harness.http.reply(LearningFixtures.ROUTE_RESPOND, 200, LearningFixtures.response_result_correct())
	_harness.http.reply(LearningFixtures.ROUTE_REVIEW, 200, LearningFixtures.review())
	_harness.http.reply(LearningFixtures.ROUTE_SUBMIT, 200, LearningFixtures.submitted())
	host.call("open", {"activity_id": LearningFixtures.ACTIVITY_ID, "mode": "practice", "context_type": "free_play"})
	for i: int in 60:
		await get_tree().process_frame
	return host


func _screen_activity() -> Node:
	return await _activity_host()


func _screen_activity_feedback() -> Node:
	var host: Control = await _activity_host()
	var service: LearningService = host.get("service") as LearningService
	await _select(host, 1)
	if service != null:
		host.call("_apply_result", ResponseResultModel.from_dict(LearningFixtures.response_result_correct()))
	return host


func _screen_result() -> Node:
	var host: Control = await _activity_host()
	var service: LearningService = host.get("service") as LearningService
	service.last_rewards = [{"kind": "xp", "amount": 40}, {"kind": "badge"}]
	host.call("_show_results", false)
	for i: int in 60:
		await get_tree().process_frame
	# Let the celebration finish (≤ CelebrationBanner.ANIMATION_MAX_SEC) so the stars are drawn.
	await get_tree().create_timer(CelebrationBanner.ANIMATION_MAX_SEC + 0.2).timeout
	return host


## F097: the student picked the second answer (before "Kiểm tra").
func _screen_activity_selected() -> Node:
	var host: Control = await _activity_host()
	await _select(host, 1)
	return host


func _select(host: Control, index: int) -> void:
	var renderer: ActivityRendererBase = host.get("renderer") as ActivityRendererBase
	if renderer != null:
		renderer.select_index(index)
	await get_tree().process_frame


## F097: a wrong answer with the option feedback and the explanation (kind wording, no penalty).
func _screen_activity_incorrect() -> Node:
	var host: Control = await _activity_host()
	await _select(host, 0)
	host.call("_apply_result", ResponseResultModel.from_dict(LearningFixtures.response_result()))
	for i: int in 10:
		await get_tree().process_frame
	return host



## F063-AC-18: a wrong answer whose option feedback and explanation carry formulas (`feedback.math_assets`,
## `explanation_math_assets`: svg_url + speech_text, no LaTeX) drawn from the CDN SVG after their text.
func _screen_activity_feedback_math() -> Node:
	var host: Control = await _activity_host()
	await _select(host, 0)
	var cdn: String = (AppState.services as ServiceLocator).math_svg.cdn_base_url
	_harness.http.reply_bytes("GET %s/math/*" % cdn, 200, LearningFixtures.math_svg())
	var formula: Dictionary = {"math_id": LearningFixtures.MATH_SHA, "sha256": LearningFixtures.MATH_SHA,
		"svg_url": "%s/math/%s.svg" % [cdn, LearningFixtures.MATH_SHA], "speech_text": "ba phần tư"}
	var data: Dictionary = LearningFixtures.response_result()
	var inline: Dictionary = formula.duplicate()
	inline["display"] = "inline"
	(data["feedback"] as Dictionary)["text"] = "Em đếm lại nhé: phần đã tô màu là"
	(data["feedback"] as Dictionary)["math_assets"] = [inline]
	var block: Dictionary = formula.duplicate()
	block["display"] = "block"
	data["explanation_math_assets"] = [block]
	host.call("_apply_result", ResponseResultModel.from_dict(data))
	for i: int in 30:
		await get_tree().process_frame
	return host


## ADR-0111: formulas written in the middle of a sentence (`[[math:<sha256>]]` + a `math_assets` table, no LaTeX) are
## drawn at their place — in the stem and the answer tiles (the chosen tile in its "pressed" colour).
func _screen_activity_inline_math() -> Node:
	var host: Control = await _inline_math_host()
	await _select(host, 1)
	for i: int in 10:
		await get_tree().process_frame
	return host


## ADR-0111: … and in the option feedback and the explanation after a wrong answer.
func _screen_activity_inline_math_feedback() -> Node:
	var sha: String = LearningFixtures.MATH_SHA
	var host: Control = await _inline_math_host()
	await _select(host, 3)
	var data: Dictionary = LearningFixtures.response_result()
	(data["feedback"] as Dictionary)["option_id"] = "o_d"
	(data["feedback"] as Dictionary)["text"] = "Gần đúng rồi! [[math:%s]] là một phân số, em tính tiếp xem được mấy quả nhé." % sha
	(data["feedback"] as Dictionary)["math_assets"] = _inline_math_table()
	data["explanation"] = "Chia 8 quả thành 4 phần bằng nhau, mỗi phần 2 quả; [[math:%s]] là 3 phần nên được 6 quả." % sha
	data["explanation_math_assets"] = _inline_math_table()
	host.call("_apply_result", ResponseResultModel.from_dict(data))
	for i: int in 30:
		await get_tree().process_frame
	return host


func _inline_math_table() -> Array:
	var sha: String = LearningFixtures.MATH_SHA
	return [{"math_id": sha, "sha256": sha, "speech_text": "ba phần tư",
		"svg_url": "https://cdn.example.invalid/math/%s.svg" % sha}]


## One single_choice item: "Mẹ cho em [[math]] số cam đó" in the stem, a tile with words around a formula, a tile
## that is the formula alone.
func _inline_math_host() -> Control:
	var sha: String = LearningFixtures.MATH_SHA
	var table: Array = _inline_math_table()
	var attempt: Dictionary = LearningFixtures.attempt_with_types(PackedStringArray(["single_choice"]))
	var payload: Dictionary = ((attempt["items"] as Array)[0] as Dictionary)["render_payload"] as Dictionary
	payload["stem"] = {"blocks": [{"type": "paragraph",
		"text": "Mẹ có 8 quả cam. Mẹ cho em [[math:%s]] số cam đó. Em được mấy quả cam?" % sha}],
		"math_assets": table}
	payload["shuffle_options"] = false
	var texts: PackedStringArray = ["6 quả", "Lấy [[math:%s]] của 8 là 6 quả" % sha, "4 quả", "[[math:%s]]" % sha]
	var options: Array = payload["options"] as Array
	for i: int in options.size():
		(options[i] as Dictionary)["content"] = {"blocks": [{"type": "paragraph", "text": texts[i]}],
			"math_assets": table}
	return await _activity_host([], attempt)


## Live run 2026-12-06 (F063 #3): "Phép nhân nào có kết quả bằng 24?" — answers that are one formula, sent as a formula
## block (4 × 6, as the seed does) or written alone (5 × 5, 3 × 9), show only the formula, drawn big; the last tile has
## words around a formula (word size; on a phone that tile takes the width its words need). Real MathJax SVGs.
func _formula_options_host(long_count: int = 1) -> Control:
	return await _activity_host([], LearningFixtures.formula_options_attempt(long_count))


## Phone layout of long choices: four tiles of words around a formula stand in two columns on a phone.
func _screen_activity_formula_options_long() -> Node:
	var host: Control = await _formula_options_host(4)
	for i: int in 20:
		await get_tree().process_frame
	return host


func _screen_activity_formula_options() -> Node:
	var host: Control = await _formula_options_host()
	for i: int in 20:
		await get_tree().process_frame
	return host


func _screen_activity_formula_options_selected() -> Node:
	var host: Control = await _formula_options_host()
	await _select(host, 0)
	for i: int in 20:
		await get_tree().process_frame
	return host


## F149: a wrong answer, then "Xem ví dụ giải từng bước" with the getLesson example (`lesson` = {} → `404`).
func _worked_example(lesson: Dictionary, steps: int) -> Node:
	var host: Control = await _screen_activity_incorrect() as Control
	if lesson.is_empty():
		_harness.http.reply(LearningFixtures.ROUTE_LESSON, 404, LearningFixtures.problem(404, "NOT_FOUND"))
	else:
		_harness.http.reply(LearningFixtures.ROUTE_LESSON, 200, lesson)
	LearningFixtures.serve_mathjax(_harness.http)
	var cdn: String = (AppState.services as ServiceLocator).math_svg.cdn_base_url
	_harness.http.reply_bytes("GET %s/math/*" % cdn, 200, LearningFixtures.math_svg())
	await host.call("_on_worked_example_requested", LearningFixtures.LESSON_ID, "we_mul_bags")
	var overlay: Control = host.get_node("%WorkedExample") as Control
	for i: int in steps:
		overlay.call("next_step")
	for i: int in 20:
		await get_tree().process_frame
	return host


func _screen_worked_example_step1() -> Node:
	return await _worked_example(LearningFixtures.lesson_with_examples(), 0)


func _screen_worked_example_last() -> Node:
	return await _worked_example(LearningFixtures.lesson_with_examples(), 2)


## Live run 2026-12-06 (F149 overlay): step 2 with its formula block (real MathJax SVG of "6 × 3 = 18") — the formula
## reads like the step text (same size and colour).
func _screen_worked_example_formula() -> Node:
	return await _worked_example(LearningFixtures.lesson_with_examples(LearningFixtures.MUL_6X3_EQ_18_SHA), 1)


func _screen_worked_example_unavailable() -> Node:
	return await _worked_example({}, 0)


## F097: a hint revealed by Mây.
func _screen_activity_hint() -> Node:
	var host: Control = await _activity_host()
	await host.call("_on_hint_requested")
	for i: int in 10:
		await get_tree().process_frame
	return host


func _one_type(type: String) -> Node:
	return await _activity_host(PackedStringArray([type]))


func _screen_activity_multiple() -> Node:
	var host: Control = await _one_type("multiple_choice")
	await _select(host, 0)
	await _select(host, 2)
	return host


func _screen_activity_true_false() -> Node:
	return await _one_type("true_false")


func _screen_activity_fill_blank() -> Node:
	return await _one_type("fill_in_blank")


func _screen_activity_numeric() -> Node:
	return await _one_type("numeric")


func _screen_activity_matching() -> Node:
	return await _one_type("matching")


func _screen_activity_ordering() -> Node:
	return await _one_type("ordering")


func _screen_activity_matching_more() -> Node:
	return await _pressed_more(await _one_type("matching"))


func _screen_activity_ordering_more() -> Node:
	return await _pressed_more(await _one_type("ordering"))


## Presses "Xem thêm" of the question renderer once the board is laid out (phone layout, §3.3a).
func _pressed_more(host: Control) -> Node:
	for i: int in SETTLE_FRAMES:
		await get_tree().process_frame
	var more: Button = host.find_child("MoreBelow", true, false) as Button
	if more != null and more.visible:
		more.pressed.emit()
	return host


func _screen_activity_drag_drop() -> Node:
	return await _one_type("drag_drop")


func _screen_activity_balance_scale() -> Node:
	return await _one_type("interactive")


## F063: the student put the weights 2 and 4 on the right plate (the left plate still heavier; ghosts in the tray).
func _screen_activity_balance_scale_placed() -> Node:
	var host: Control = await _one_type("interactive")
	var renderer: ActivityRendererBase = host.get("renderer") as ActivityRendererBase
	var question: QuestionRendererBase = renderer.get("question") as QuestionRendererBase if renderer != null else null
	var widget: BalanceScaleWidget = question.get("balance") as BalanceScaleWidget if question != null else null
	if widget != null:
		widget.tray_buttons[2].pressed.emit()
		widget.tray_buttons[1].pressed.emit()
	for i: int in 40:
		await get_tree().process_frame
	return host


## Live run 2026-12-06: the seed's balance question (two-line stem, 3 × 7 g on the left, five tray weights, a hint).
func _screen_activity_balance_scale_live() -> Node:
	return await _activity_host([], LearningFixtures.balance_live_attempt())


## … balanced with 10 + 8 + 2 + 1: the "level" line must show without scrolling.
func _screen_activity_balance_scale_level() -> Node:
	var host: Control = await _activity_host([], LearningFixtures.balance_live_attempt())
	var renderer: ActivityRendererBase = host.get("renderer") as ActivityRendererBase
	var question: QuestionRendererBase = renderer.get("question") as QuestionRendererBase if renderer != null else null
	var widget: BalanceScaleWidget = question.get("balance") as BalanceScaleWidget if question != null else null
	if widget != null:
		for slot: int in [0, 1, 3, 4]:
			widget.tray_buttons[slot].pressed.emit()
	for i: int in 40:
		await get_tree().process_frame
	return host


## Live run 2026-12-08: … then graded with the seed's explanation (the tray stays a grid, the player inside the window).
func _screen_activity_balance_scale_graded() -> Node:
	var host: Control = await _screen_activity_balance_scale_level() as Control
	var graded: Dictionary = LearningFixtures.response_result_correct()
	graded["explanation"] = "Đĩa trái nặng 3 × 7 = 21 g. Đặt 10 g + 8 g + 2 g + 1 g = 21 g lên đĩa phải thì cân thăng bằng."
	graded["explanation_math_assets"] = []
	host.call("_apply_result", ResponseResultModel.from_dict(graded))
	for i: int in 40:
		await get_tree().process_frame
	return host


## Live run 2026-12-08: the seed's inline-formula single choice (two-sentence stem with ¼, tiles "3 quả, vì 12 : 4 = 3").
func _screen_activity_inline_fraction() -> Node:
	var host: Control = await _activity_host([], LearningFixtures.inline_fraction_attempt(3))
	for i: int in 30:
		await get_tree().process_frame
	return host


## … a hint revealed by Mây (the bubble spans the row).
func _screen_activity_inline_fraction_hint() -> Node:
	var host: Control = await _screen_activity_inline_fraction() as Control
	var hint: Dictionary = LearningFixtures.hint(1, 2)
	hint["text"] = "Muốn tìm [[math:%s]] của một số, em chia số đó thành 4 phần bằng nhau." % LearningFixtures.FRAC_1_4_SHA
	hint["math_assets"] = [LearningFixtures.mathjax_ref(LearningFixtures.FRAC_1_4_SHA)]
	_harness.http.clear(LearningFixtures.ROUTE_HINT)
	_harness.http.reply(LearningFixtures.ROUTE_HINT, 200, hint)
	await host.call("_on_hint_requested")
	for i: int in 30:
		await get_tree().process_frame
	return host


## … "6 quả" chosen and graded: not yet right, the option feedback and the explanation (block formula centred), the
## right tile marked — the chosen and the right tile stay in view above Mây's bubble.
func _screen_activity_inline_fraction_feedback() -> Node:
	var host: Control = await _screen_activity_inline_fraction() as Control
	_harness.http.clear(LearningFixtures.ROUTE_RESPOND)
	_harness.http.reply(LearningFixtures.ROUTE_RESPOND, 200, LearningFixtures.inline_fraction_result())
	await _select(host, 1)
	for i: int in 10:
		await get_tree().process_frame
	if int(host.get("state")) == HOST_SCRIPT.State.PRESENTING:
		await host.call("press_primary")
	for i: int in 60:
		await get_tree().process_frame
	return host


## … `409 ANSWER_LIMIT_REACHED`: Mây's kind line, the question locked, "Tiếp".
func _screen_activity_answer_limit() -> Node:
	var host: Control = await _screen_activity_inline_fraction() as Control
	_harness.http.clear(LearningFixtures.ROUTE_RESPOND)
	_harness.http.reply(LearningFixtures.ROUTE_RESPOND, 409, LearningFixtures.problem(409, "ANSWER_LIMIT_REACHED"))
	await _select(host, 1)
	for i: int in 10:
		await get_tree().process_frame
	if int(host.get("state")) == HOST_SCRIPT.State.PRESENTING:
		await host.call("press_primary")
	for i: int in 60:
		await get_tree().process_frame
	return host


# ---------- F064 T029: Exam Zone (ExamFixtures on FakeHttp) ----------

func _exam_lobby(release: String = "after_close") -> Control:
	await _sign_in()
	var lobby: Control = (load("res://scenes/exam/ExamLobby.tscn") as PackedScene).instantiate() as Control
	lobby.set("services", AppState.services)
	lobby.set("grade_band", _band)
	get_tree().root.add_child(lobby)
	_harness.http.reply(ExamFixtures.ROUTE_SESSION, 200, ExamFixtures.session("free", release))
	await lobby.call("open", {"exam_session_id": ExamFixtures.SESSION_ID, "assignment_id": ExamFixtures.ASSIGNMENT_ID})
	return lobby


func _exam_runner(release: String = "after_close") -> Control:
	var lobby: Control = await _exam_lobby(release)
	_harness.http.reply(ExamFixtures.ROUTE_START, 201,
			ExamFixtures.attempt(5, [{"position": 1, "response": {"option_id": "o_b"}}]))
	_harness.http.reply(ExamFixtures.ROUTE_SAVE, 204)
	await lobby.call("start_exam")
	var runner: Control = lobby.get("runner") as Control
	if runner != null:
		runner.call("go_to", 2)
		runner.call("toggle_flag")
	return lobby


func _screen_exam_rules() -> Node:
	return await _exam_lobby()


func _screen_exam_runner() -> Node:
	return await _exam_runner()


func _screen_exam_confirm() -> Node:
	var lobby: Control = await _exam_runner()
	var runner: Control = lobby.get("runner") as Control
	if runner != null:
		runner.call("ask_submit")
	return lobby


func _exam_after_submit(status: int, body: Dictionary) -> Node:
	var lobby: Control = await _exam_runner("immediate")
	var runner: Control = lobby.get("runner") as Control
	_harness.http.reply(ExamFixtures.ROUTE_SUBMIT, 200, ExamFixtures.submit_result("graded"))
	_harness.http.reply(ExamFixtures.ROUTE_RESULT, status, body)
	if runner != null:
		(runner.find_child("SubmitConfirm", true, false) as Control).call("confirm")
	for i: int in 40:
		await get_tree().process_frame
	return lobby


func _screen_exam_result() -> Node:
	return await _exam_after_submit(200, ExamFixtures.result())


func _screen_minigame_not_available() -> Node:
	await _sign_in()
	var host: Control = (load("res://scenes/minigames/MiniGameHost.tscn") as PackedScene).instantiate() as Control
	host.set("services", AppState.services)
	host.set("grade_band", _band)
	get_tree().root.add_child(host)
	_harness.http.reply(MiniGameFixtures.ROUTE_START, 404, {"type": "about:blank", "title": "Not found", "status": 404,
			"code": "NOT_FOUND", "trace_id": "0123456789abcdef0123456789abcdef"})
	host.call("open", {"minigame_config_id": MiniGameFixtures.CONFIG_ID})
	for i: int in 30:
		await get_tree().process_frame
	return host


func _minigame_timed(elapsed_sec: float) -> Node:
	await _sign_in()
	var host: Control = (load("res://scenes/minigames/MiniGameHost.tscn") as PackedScene).instantiate() as Control
	host.set("services", AppState.services)
	host.set("grade_band", _band)
	get_tree().root.add_child(host)
	_harness.http.reply(MiniGameFixtures.ROUTE_START, 201, MiniGameFixtures.session("matching"))
	await host.call("open", {"minigame_config_id": MiniGameFixtures.CONFIG_ID})
	_harness.clock.advance(elapsed_sec)
	host.call("tick_clock")
	for i: int in 20:
		await get_tree().process_frame
	return host


func _screen_minigame_timed() -> Node:
	return await _minigame_timed(0.0)


func _screen_minigame_timed_half() -> Node:
	return await _minigame_timed(90.0)


func _screen_minigame_timed_embedded() -> Node:
	await _sign_in()
	var host: Control = (load("res://scenes/learning/ActivityHost.tscn") as PackedScene).instantiate() as Control
	host.set("services", AppState.services)
	host.set("client_version", AuthHarness.VERSION)
	host.set("grade_band", _band)
	get_tree().root.add_child(host)
	_harness.http.reply(LearningFixtures.ROUTE_START, 201, MiniGameFixtures.attempt("matching"))
	await host.call("open", {"activity_id": LearningFixtures.ACTIVITY_ID, "mode": "assignment"})
	_harness.clock.advance(45.0)
	host.call("tick_clock")
	for i: int in 20:
		await get_tree().process_frame
	return host


## Six pairs: more cards than a phone shows — "Xem thêm" stands above "Xong".
func _screen_minigame_long() -> Node:
	await _sign_in()
	var data: Dictionary = MiniGameFixtures.session("matching")
	var payload: Dictionary = ((data["attempt"] as Dictionary)["items"] as Array)[0]["render_payload"] as Dictionary
	for side: String in ["left", "right"]:
		var list: Array = payload[side] as Array
		var base: int = list.size()
		for i: int in range(base, 6):
			var e: Dictionary = (list[i % base] as Dictionary).duplicate(true)
			e["id"] = "%s_%d" % [side.left(1), i + 1]
			list.append(e)
	var host: Control = (load("res://scenes/minigames/MiniGameHost.tscn") as PackedScene).instantiate() as Control
	host.set("services", AppState.services)
	host.set("grade_band", _band)
	get_tree().root.add_child(host)
	_harness.http.reply(MiniGameFixtures.ROUTE_START, 201, data)
	await host.call("open", {"minigame_config_id": MiniGameFixtures.CONFIG_ID})
	host.call("tick_clock")
	for i: int in 20:
		await get_tree().process_frame
	return host


func _screen_exam_results_pending() -> Node:
	return await _exam_after_submit(403, ExamFixtures.problem(403, ExamService.CODE_RESULTS_NOT_RELEASED))


# ---------- F069: progression, economy, achievements, solo challenge ----------

func _screen_hub_progress() -> Node:
	var world: Node = await _world()
	for i: int in 20:
		await get_tree().process_frame
	return world


func _screen_game_menu() -> Node:
	var world: Node = await _world()
	await _open_panel(world, &"game_menu")
	return world


func _level_up(from_level: int, to_level: int) -> Node:
	var world: Node = await _world()
	for i: int in 10:
		await get_tree().process_frame
	var service: ProgressionService = AppState.get_services().progression
	_harness.http.clear(F069Fixtures.ROUTE_PROGRESSION)
	_harness.http.reply(F069Fixtures.ROUTE_PROGRESSION, 200, F069Fixtures.progression(to_level, 20, 140))
	for level: int in range(from_level, to_level):
		service.handle_message(ProgressionService.MSG_LEVEL_REACHED, F069Fixtures.level_up(level, level + 1, level == from_level))
	for i: int in 20:
		await get_tree().process_frame
	var modal: Control = world.find_child("LevelUpModal", true, false) as Control
	if modal != null:
		modal.call("skip_effect")
	return world


func _screen_level_up() -> Node:
	return await _level_up(3, 4)


func _screen_level_up_multi() -> Node:
	return await _level_up(3, 5)


func _screen_journey() -> Node:
	var world: Node = await _world()
	await _open_panel(world, &"journey")
	return world


func _inventory(tab: String, select: int = -1) -> Node:
	var world: Node = await _world()
	await _open_panel(world, &"inventory", {"tab": tab})
	var screen: Control = world.find_child("InventoryShopScreen", true, false) as Control
	if screen != null and select >= 0:
		screen.call("select_entry", select)
		for i: int in 10:
			await get_tree().process_frame
	return world


func _screen_inventory() -> Node:
	return await _inventory("wardrobe", 1)


func _screen_shop() -> Node:
	return await _inventory("shop", 0)


func _screen_shop_confirm() -> Node:
	var world: Node = await _inventory("shop", 0)
	var screen: Control = world.find_child("InventoryShopScreen", true, false) as Control
	screen.call("ask_purchase")
	for i: int in 10:
		await get_tree().process_frame
	return world


func _screen_shop_need_more() -> Node:
	return await _inventory("shop", 1)


func _screen_history() -> Node:
	return await _inventory("history")


func _achievements(tab: String) -> Node:
	var world: Node = await _world()
	if tab == "showcase":
		_harness.http.clear(F069Fixtures.ROUTE_INVENTORY)
		_harness.http.reply(F069Fixtures.ROUTE_INVENTORY, 200, F069Fixtures.badges())
	await _open_panel(world, &"achievements", {"tab": tab})
	return world


func _screen_achievements() -> Node:
	return await _achievements("achievements")


func _screen_collection() -> Node:
	var world: Node = await _achievements("collections")
	var screen: Control = world.find_child("AchievementCollectionScreen", true, false) as Control
	await screen.call("open_collection", F069Fixtures.COLLECTION_ID)
	for i: int in 10:
		await get_tree().process_frame
	return world


func _screen_showcase() -> Node:
	var world: Node = await _achievements("showcase")
	var screen: Control = world.find_child("AchievementCollectionScreen", true, false) as Control
	screen.call("toggle_badge", "badge_explorer")
	for i: int in 5:
		await get_tree().process_frame
	return world


func _screen_challenge_board() -> Node:
	var world: Node = await _world()
	await _open_panel(world, &"challenge_board")
	return world


func _screen_challenge_locked() -> Node:
	var world: Node = await _world()
	_harness.http.clear(F069Fixtures.ROUTE_CHALLENGE)
	_harness.http.reply(F069Fixtures.ROUTE_CHALLENGE, 200, F069Fixtures.challenge_detail(_band, 3, "", true),
			{"Date": F069Fixtures.SERVER_DATE})
	await _open_panel(world, &"challenge_board")
	return world


func _screen_challenge_no_tries() -> Node:
	var world: Node = await _world()
	_harness.http.clear(F069Fixtures.ROUTE_CHALLENGES)
	_harness.http.clear(F069Fixtures.ROUTE_CHALLENGE)
	_harness.http.reply(F069Fixtures.ROUTE_CHALLENGES, 200, F069Fixtures.challenges(_band, 0))
	_harness.http.reply(F069Fixtures.ROUTE_CHALLENGE, 200, F069Fixtures.challenge_detail(_band, 0, "2026-11-26T07:42:00Z"),
			{"Date": F069Fixtures.SERVER_DATE})
	await _open_panel(world, &"challenge_board")
	return world


func _run_challenge(world: Node) -> ChallengeClient:
	var client: ChallengeClient = AppState.get_services().challenge
	client.intent_sink = func(_screen: StringName, _args: Dictionary) -> void: pass
	await client.list()
	await client.get_challenge(F069Fixtures.CHALLENGE_TIME)
	_harness.http.reply(F069Fixtures.ROUTE_START, 201, F069Fixtures.attempt("in_progress", 2, 2),
			{"Date": F069Fixtures.SERVER_DATE})
	_harness.http.reply(F069Fixtures.ROUTE_NEXT, 200, F069Fixtures.next_activity(F069Fixtures.LEARNING_ATTEMPT_1, 2),
			{"Date": F069Fixtures.SERVER_DATE})
	await client.start(F069Fixtures.CHALLENGE_TIME, "hard")
	for i: int in 10:
		await get_tree().process_frame
	return client


func _screen_challenge_hud() -> Node:
	var world: Node = await _world()
	await _run_challenge(world)
	return world


func _challenge_result(status: String) -> Node:
	var world: Node = await _world()
	var client: ChallengeClient = await _run_challenge(world)
	client.intent_sink = Callable()
	var rewards: Array = [{"kind": "xp", "amount": 60}, {"kind": "currency", "amount": 30}] if status == "succeeded" \
			else [{"kind": "xp", "amount": 10}]
	client.handle_message(ChallengeClient.MSG_UPDATED, {"challenge_attempt_id": F069Fixtures.ATTEMPT_ID, "status": status,
		"activities_completed": 6 if status == "succeeded" else 4, "rewards": rewards})
	# The activity player of the run closes: the held result opens (ChallengeClient.on_activity_closed).
	client.on_activity_closed()
	for i: int in 40:
		await get_tree().process_frame
	return world


func _screen_challenge_result_failed() -> Node:
	return await _challenge_result("failed")


func _screen_challenge_result_succeeded() -> Node:
	return await _challenge_result("succeeded")


# ---------- F098: tap-to-answer ----------

## F098: the tapped tile while the server grades ("Đang chấm…", the other tiles locked). The fake server never
## answers during the capture.
func _screen_activity_tap_grading() -> Node:
	var host: Control = await _activity_host()
	_harness.http.delay_frames = 1000000
	await _select(host, 1)
	for i: int in 5:
		await get_tree().process_frame
	return host


## F098: one tap on the right answer: green tile with a tick and "Đúng rồi!", Mây happy, "Tiếp".
func _screen_activity_tap_correct() -> Node:
	var host: Control = await _activity_host()
	await _select(host, 1)
	for i: int in 20:
		await get_tree().process_frame
	return host


## F098: one tap on a wrong answer: warm tile with a cross and kind words; the right answer is marked because the
## (fake) server sent `correct_response`; the option feedback and explanation in Mây's bubble.
func _screen_activity_tap_incorrect() -> Node:
	var host: Control = await _activity_host()
	var result: Dictionary = LearningFixtures.response_result()
	result["correct_response"] = {"option_id": "o_b"}
	_harness.http.clear(LearningFixtures.ROUTE_RESPOND)
	_harness.http.reply(LearningFixtures.ROUTE_RESPOND, 200, result)
	await _select(host, 0)
	for i: int in 20:
		await get_tree().process_frame
	return host


## F098: a band set to confirm with a second tap, after the first tap (tick + Mây "Chạm lần nữa…").
func _screen_activity_tap_confirm() -> Node:
	ProjectSettings.set_setting(InstantAnswerPolicy.SETTING, PackedStringArray([_band]))
	var host: Control = await _activity_host()
	await _select(host, 1)
	for i: int in 5:
		await get_tree().process_frame
	return host


# ---------- F099: media players ----------

## The activity player on a media attempt (`video_lesson`, `audio_lesson`, `simulation`). TEST-ONLY: the media files
## are placeholders (no decoding) and the playback is swapped for the scripted fakes of res://tests/fakes.
func _media_host(attempt: Dictionary) -> Control:
	await _sign_in()
	_harness.http.reply_bytes("GET https://cdn.example.invalid/ew-media-private/media/*/vi.vtt*", 200,
			VideoFixtures.VTT_VI.to_utf8_buffer())
	_harness.http.reply_bytes("GET https://cdn.example.invalid/ew-media-private/media/*/en.vtt*", 200,
			VideoFixtures.VTT_EN.to_utf8_buffer())
	_harness.http.reply_bytes("GET https://cdn.example.invalid/ew-media-private/media/*/transcript.txt*", 200,
			AudioFixtures.TRANSCRIPT.to_utf8_buffer())
	AppState.services.video_files.downloader = VideoFixtures.fake_download
	var host: Control = (load("res://scenes/learning/ActivityHost.tscn") as PackedScene).instantiate() as Control
	host.set("services", AppState.services)
	host.set("client_version", AuthHarness.VERSION)
	host.set("grade_band", _band)
	get_tree().root.add_child(host)
	_harness.http.reply(LearningFixtures.ROUTE_START, 201, attempt)
	_harness.http.reply(LearningFixtures.ROUTE_RESPOND, 200, LearningFixtures.response_result_correct())
	host.call("open", {"activity_id": LearningFixtures.ACTIVITY_ID, "mode": "practice", "context_type": "free_play"})
	for i: int in 60:
		await get_tree().process_frame
	return host


## Swaps the renderer playback for a scripted fake at `at_ms` and renders one step (the fake does not advance).
func _fake_video(host: Control, at_ms: int, playing: bool) -> VideoLessonRenderer:
	var r: VideoLessonRenderer = host.get("renderer") as VideoLessonRenderer
	if r == null:
		return null
	var fake: FakeVideoPlayback = FakeVideoPlayback.new()
	fake.playback_finished.connect(r._on_finished)
	r.playback.pause()
	r.playback = fake
	fake.pos = at_ms
	fake.playing = true
	r.reporter.ranges.load_from([{"start_ms": 0, "end_ms": maxi(at_ms, 45000)}])
	r._process(0.016)
	fake.playing = playing and not (r.get_node("%Overlay") as Control).visible
	if r.has_method("_refresh_controls"):
		r.call("_refresh_controls")
	return r


## F099: a video lesson playing, with the caption of the teacher and the chapter / question marks on the bar.
func _screen_activity_video() -> Node:
	var host: Control = await _media_host(VideoFixtures.attempt())
	_fake_video(host, 6000, true)
	for i: int in 10:
		await get_tree().process_frame
	return host


## F099: the video stopped at its question (question card + answer tiles of F097 on the board).
func _screen_activity_video_cue() -> Node:
	var host: Control = await _media_host(VideoFixtures.attempt())
	_fake_video(host, 30000, true)
	for i: int in 20:
		await get_tree().process_frame
	return host


## F099: an audio lesson paused in its second play (plays left, the question mark on the bar, the coach hint).
func _screen_activity_audio() -> Node:
	var host: Control = await _media_host(AudioFixtures.attempt(2, 1))
	var r: AudioLessonRenderer = host.get("renderer") as AudioLessonRenderer
	if r != null:
		var fake: FakeAudioPlayback = FakeAudioPlayback.new()
		fake.playback_finished.connect(r._on_finished)
		r.playback.pause()
		r.playback = fake
		fake.pos = 12000
		# The placeholder file cannot be decoded: drop its "not ready" toast (the fake plays instead).
		(r.get_node("%Toast") as Control).visible = false
		r._refresh()
	for i: int in 10:
		await get_tree().process_frame
	return host


## F099: a simulation with its goals, numbered steps and the release / redo buttons.
func _screen_activity_simulation() -> Node:
	var host: Control = await _media_host(SimulationFixtures.attempt())
	for i: int in 20:
		await get_tree().process_frame
	return host


## F113: the rotate prompt of OrientationGuard over the hub HUD of a signed-in student (the guard reacts to the window
## size by itself; capture with --sizes=390x844).
func _screen_rotate_prompt() -> Node:
	return await _world()


# ---------- F141 ----------

## F141: the session flags before the world is built — school work shown or not, the tenant `common` or a school.
func _f141_world(school_work: bool, common: bool, onboarding: bool = false) -> Node:
	return await _world(onboarding, func() -> void:
		AssignmentFixtures.show_in_game(school_work)
		if common:
			var p: Dictionary = AppState.player.duplicate(true)
			p["is_common_tenant"] = true
			if p.get("school") is Dictionary:
				(p["school"] as Dictionary)["is_virtual"] = true
			AppState.player = p
			TenantWording.apply(true))


func _screen_f141_hub_off() -> Node:
	return await _f141_world(false, false)


func _screen_f141_hub_on() -> Node:
	return await _f141_world(true, false)


func _screen_f141_journal_off() -> Node:
	var world: Node = await _f141_world(false, false)
	await _open_panel(world, &"quest_journal", {"tab": "assigned"})
	return world


func _screen_f141_journal_on() -> Node:
	var world: Node = await _f141_world(true, false)
	await _open_panel(world, &"quest_journal", {"tab": "assigned"})
	return world


func _screen_f141_onboarding_off() -> Node:
	var world: Node = await _f141_world(false, false, true)
	var hud: CanvasLayer = world.find_child("MainHud", true, false) as CanvasLayer
	(hud.call("onboarding") as OnboardingHint).next()
	return world


func _screen_f141_notifications_off() -> Node:
	var world: Node = await _f141_world(false, false)
	await _open_panel(world, &"notification_inbox")
	return world


func _screen_f141_common_chat() -> Node:
	var world: Node = await _f141_world(false, true)
	return await F112Screens.capture(world, "hub_world", _harness.http)


func _screen_f141_common_journal_on() -> Node:
	var world: Node = await _f141_world(true, true)
	await _open_panel(world, &"quest_journal", {"tab": "assigned"})
	return world
