class_name F136Screens
extends RefCounted
## TEST-ONLY (AGENTS R17): the F136 screens built the same way for the grade-band matrix and the review captures, on
## FakeHttp + the profile fixtures (no network, no server state). Views of the S02 name step: `name_empty`,
## `name_typing` (a valid text), `name_hint` (too short), `name_suggest` (a chip chosen), `name_not_allowed` (422),
## `name_unavailable` (503), `name_reset` (after a nickname reset: the name step only); Cài đặt → "Hồ sơ của em":
## `profile_left` (one change left) and `profile_locked` (none left, the date it can change again).

const VIEWS: PackedStringArray = ["name_empty", "name_typing", "name_hint", "name_suggest", "name_not_allowed",
	"name_unavailable", "name_reset", "profile_left", "profile_locked"]
## Review captures of tools/capture_screens.gd (`f136_<view>`).
const CAPTURES: PackedStringArray = ["f136_name_empty", "f136_name_typing", "f136_name_hint", "f136_name_suggest",
	"f136_name_not_allowed", "f136_name_unavailable", "f136_name_reset", "f136_profile_left", "f136_profile_locked"]
const CREATION: String = "res://scenes/character/CharacterCreation.tscn"
const SETTINGS: String = "res://scenes/ui/settings/SettingsPanel.tscn"
const FRAMES: int = 40
const AVAILABLE_AT: String = "2026-11-30T17:00:00Z"


## Coroutine: builds `view` under `parent` (a SubViewport or the root window) with `services` on `http`; returns the root.
static func build(view: String, parent: Node, services: ServiceLocator, http: FakeHttp) -> Control:
	_script(view, http)
	services.profile.profile = null
	if view.begins_with("profile_"):
		return await _settings(parent, http)
	var screen: Control = (load(CREATION) as PackedScene).instantiate() as Control
	_theme(screen, parent)
	parent.add_child(screen)
	var model: CharacterCreationModel = await _ready_model(screen)
	if model == null:
		return screen
	if model.can_skip_customize():
		model.skip_customize()
	while model.current_step() != CharacterCreationModel.STEP_NAME and model.next():
		pass
	var tree: SceneTree = Engine.get_main_loop() as SceneTree
	await tree.process_frame
	match view:
		"name_typing":
			_type(screen, "Siêu Nhân Sao Băng")
		"name_hint":
			_type(screen, "Mn")
		"name_suggest":
			(screen.find_child("NicknameChoiceChips", true, false).get_child(1) as Button).pressed.emit()
		"name_not_allowed", "name_unavailable":
			_type(screen, "Ten Bat Ky")
			http.reply(ProfileFixtures.ROUTE_AVATAR, 200, model.draft.to_dict())
			if view == "name_not_allowed":
				http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 422, AuthHarness.problem(422, "NICKNAME_NOT_ALLOWED"))
			else:
				http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 503, AuthHarness.problem(503, "UNAVAILABLE"))
			if not model.is_last_step():
				model.next()
			await model.confirm()
			if model.current_step() != CharacterCreationModel.STEP_NAME:
				model.back()
	for i: int in 4:
		await tree.process_frame
	return screen


static func _script(view: String, http: FakeHttp) -> void:
	ProfileFixtures.script_first_time(http)
	if view == "name_reset":
		var reset: Dictionary = ProfileFixtures.profile_ready()
		reset["nickname"] = null
		reset["setup_required"] = true
		reset["nickname_reset_pending"] = true
		http.clear(ProfileFixtures.ROUTE_PROFILE)
		http.reply(ProfileFixtures.ROUTE_PROFILE, 200, reset)
	elif view.begins_with("profile_"):
		var body: Dictionary = ProfileFixtures.profile_ready()
		var locked: bool = view == "profile_locked"
		body["nickname_changes_left"] = 0 if locked else 1
		body["nickname_change_available_at"] = AVAILABLE_AT if locked else null
		http.clear(ProfileFixtures.ROUTE_PROFILE)
		http.reply(ProfileFixtures.ROUTE_PROFILE, 200, body)


static func _settings(parent: Node, _http: FakeHttp) -> Control:
	var panel: Control = (load(SETTINGS) as PackedScene).instantiate() as Control
	_theme(panel, parent)
	parent.add_child(panel)
	panel.call("open")
	panel.call("show_tab", "profile")
	var tree: SceneTree = Engine.get_main_loop() as SceneTree
	var nick: Node = panel.find_child("ProfileNickname", true, false)
	for i: int in FRAMES:
		await tree.process_frame
		var m: Variant = nick.get("model") if nick != null else null
		if m is NicknameChangeModel and int((m as NicknameChangeModel).state) != NicknameChangeModel.State.LOADING:
			break
	for i: int in 4:
		await tree.process_frame
	return panel


static func _ready_model(screen: Control) -> CharacterCreationModel:
	var tree: SceneTree = Engine.get_main_loop() as SceneTree
	for i: int in FRAMES:
		await tree.process_frame
		var model: CharacterCreationModel = screen.get("model") as CharacterCreationModel
		if model != null and model.state != CharacterCreationModel.State.LOADING:
			return model
	return screen.get("model") as CharacterCreationModel


static func _type(screen: Control, text: String) -> void:
	var input: LineEdit = screen.find_child("NicknameInput", true, false) as LineEdit
	input.text = text
	input.text_changed.emit(text)


## A SubViewport does not inherit the window Theme: the band Theme of AppState goes on the screen root.
static func _theme(screen: Control, parent: Node) -> void:
	if parent is SubViewport and AppState.theme_service != null:
		screen.theme = AppState.theme_service.current_theme
