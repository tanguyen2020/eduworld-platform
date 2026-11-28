extends GdUnitTestSuite
## F136-AC-01, AC-02, AC-03, AC-04, AC-05, AC-06 on the S02 name step (T019; STUDENT_GAME_UX_CORE S02, CHARACTER_SYSTEM
## §5.3): a text field (counter to 32), the fixed line "Đừng dùng tên thật của em", the suggestion chips and "Gợi ý
## khác"; every grade finishes with one chip tap (no typing needed); typing shows friendly hints and dims "Tiếp" without
## any request; confirm sends exactly one of `nickname` / `nickname_option_id`; refusals show one generic message (icon +
## words), keep the text and light up "Gợi ý khác"; `429` locks the button; `503` invites a retry or a suggestion.

const SCENE: String = "res://scenes/character/CharacterCreation.tscn"

var h: AuthHarness = null
var _services: ServiceLocator = null
var _band: String = ""
var _locale: String = ""


func before_test() -> void:
	_band = AppState.grade_band
	_locale = String(Settings.locale)
	Settings.set_locale("vi-VN", false)
	_services = AppState.services
	h = AuthHarness.create()
	await h.sign_in()
	ProfileFixtures.script_first_time(h.http)
	AppState.services = ServiceLocator.new(h.api, AppState, h.clock)


func after_test() -> void:
	h.dispose()
	AppState.services = _services
	AppState.set_grade_band(_band)
	Settings.set_locale(_locale, false)


func _open(band: String) -> Array:
	AppState.set_grade_band(band)
	var runner: GdUnitSceneRunner = scene_runner(SCENE)
	var screen: Control = runner.scene() as Control
	for i: int in 40:
		await runner.simulate_frames(1)
		var model: CharacterCreationModel = screen.get("model") as CharacterCreationModel
		if model != null and model.state != CharacterCreationModel.State.LOADING:
			break
	return [runner, screen]


func _model(screen: Control) -> CharacterCreationModel:
	return screen.get("model") as CharacterCreationModel


func _node(screen: Control, unique: String) -> Control:
	return screen.find_child(unique, true, false) as Control


func _press(screen: Control, unique: String) -> void:
	(_node(screen, unique) as Button).pressed.emit()


func _to_name_step(runner: GdUnitSceneRunner, screen: Control) -> void:
	var model: CharacterCreationModel = _model(screen)
	if model.can_skip_customize():
		_press(screen, "SkipCustomize")
	while model.current_step() != CharacterCreationModel.STEP_NAME:
		_press(screen, "Next")
	await runner.simulate_frames(1)


func _type(screen: Control, text: String) -> void:
	var input: LineEdit = _node(screen, "NicknameInput") as LineEdit
	input.text = text
	input.text_changed.emit(text)


func _confirm_until(runner: GdUnitSceneRunner, screen: Control, wanted: int) -> void:
	var model: CharacterCreationModel = _model(screen)
	if model.is_last_step():
		_press(screen, "Confirm")
	else:
		_press(screen, "Next")
		await runner.simulate_frames(1)
		_press(screen, "Confirm")
	for i: int in 30:
		await runner.simulate_frames(1)
		if model.state == wanted:
			break
	await runner.simulate_frames(1)


## F136-AC-01: the field, its counter, the "no real name" line, the chips and "Gợi ý khác" on the name step.
func test_name_step_has_field_counter_reminder_and_chips() -> void:
	for band: String in ["g1_3", "g6_7"]:
		var r: Array = await _open(band)
		var runner: GdUnitSceneRunner = r[0] as GdUnitSceneRunner
		var screen: Control = r[1] as Control
		await _to_name_step(runner, screen)
		var input: LineEdit = _node(screen, "NicknameInput") as LineEdit
		assert_bool(input.is_visible_in_tree()).override_failure_message(band).is_true()
		assert_int(input.max_length).is_equal(32)
		assert_bool(input.virtual_keyboard_enabled).is_true()
		assert_str((_node(screen, "NicknameCounter") as Label).text).is_equal("0/32")
		var reminder: Label = _node(screen, "NoRealName") as Label
		assert_bool(reminder.is_visible_in_tree()).is_true()
		assert_str(tr(reminder.text)).is_equal("Đừng dùng tên thật của em")
		assert_int(_node(screen, "NicknameChoiceChips").get_child_count()).is_equal(6)
		assert_bool(_node(screen, "MoreNames").is_visible_in_tree()).is_true()
		_type(screen, "An Vui")
		await runner.simulate_frames(1)
		assert_str((_node(screen, "NicknameCounter") as Label).text).is_equal("6/32")


## F136-AC-01 (AC-UX-0201): one chip tap finishes the name step of every grade — no typing.
func test_one_chip_tap_finishes_without_typing() -> void:
	var r: Array = await _open("g1_3")
	var runner: GdUnitSceneRunner = r[0] as GdUnitSceneRunner
	var screen: Control = r[1] as Control
	await _to_name_step(runner, screen)
	assert_bool((_node(screen, "Confirm") as Button).disabled).is_true()
	(_node(screen, "NicknameChoiceChips").get_child(2) as Button).pressed.emit()
	await runner.simulate_frames(1)
	assert_str((_node(screen, "NicknameInput") as LineEdit).text).is_equal("Mèo Mây 15")
	assert_bool((_node(screen, "Confirm") as Button).disabled).is_false()
	h.http.reply(ProfileFixtures.ROUTE_AVATAR, 200, _model(screen).draft.to_dict())
	h.http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 200, ProfileFixtures.profile_after_setup("Mèo Mây 15"))
	await _confirm_until(runner, screen, CharacterCreationModel.State.DONE)
	assert_int(_model(screen).state).is_equal(CharacterCreationModel.State.DONE)
	assert_dict(h.http.last(ProfileFixtures.ROUTE_PATCH_PROFILE).body) \
			.is_equal({"nickname_option_id": "07000000-0000-4000-8000-0000000000a3"})


## F136-AC-02: hints while typing, "Tiếp" dimmed, no request; a valid text enables it.
func test_typing_shows_hints_and_sends_nothing() -> void:
	var r: Array = await _open("g6_7")
	var runner: GdUnitSceneRunner = r[0] as GdUnitSceneRunner
	var screen: Control = r[1] as Control
	await _to_name_step(runner, screen)
	var before: int = h.http.requests.size()
	var hint: Label = _node(screen, "NicknameHint") as Label
	_type(screen, "Mn")
	await runner.simulate_frames(1)
	assert_bool((_node(screen, "Next") as Button).disabled).is_true()
	assert_bool(hint.is_visible_in_tree()).is_true()
	assert_str(hint.text).is_equal(tr(NicknameEditorState.HINT_SHORT))
	assert_bool(_node(screen, "NicknameHintIcon").is_visible_in_tree()).override_failure_message("icon + words").is_true()
	_type(screen, "Siêu Nhân 123456")
	await runner.simulate_frames(1)
	assert_str(hint.text).is_equal(tr(NicknameEditorState.HINT_DIGITS))
	assert_bool((_node(screen, "Next") as Button).disabled).is_true()
	_type(screen, "Siêu Nhân Sao Băng")
	await runner.simulate_frames(1)
	assert_bool(hint.is_visible_in_tree()).is_false()
	assert_bool((_node(screen, "Next") as Button).disabled).is_false()
	assert_int(h.http.requests.size()).is_equal(before)


## F136-AC-03, AC-04: confirm with the typed text sends `nickname` only; the profile is complete.
func test_typed_nickname_is_sent_alone() -> void:
	var r: Array = await _open("g4_5")
	var runner: GdUnitSceneRunner = r[0] as GdUnitSceneRunner
	var screen: Control = r[1] as Control
	await _to_name_step(runner, screen)
	_type(screen, "  Siêu Nhân   Sao Băng ")
	await runner.simulate_frames(1)
	h.http.reply(ProfileFixtures.ROUTE_AVATAR, 200, _model(screen).draft.to_dict())
	h.http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 200, ProfileFixtures.profile_after_setup("Siêu Nhân Sao Băng"))
	await _confirm_until(runner, screen, CharacterCreationModel.State.DONE)
	assert_int(_model(screen).state).is_equal(CharacterCreationModel.State.DONE)
	assert_dict(h.http.last(ProfileFixtures.ROUTE_PATCH_PROFILE).body).is_equal({"nickname": "Siêu Nhân Sao Băng"})


## F136-AC-06: a chip, then one letter changed → the typed text is sent, not the option id.
func test_edited_chip_sends_the_typed_text() -> void:
	var r: Array = await _open("g1_3")
	var runner: GdUnitSceneRunner = r[0] as GdUnitSceneRunner
	var screen: Control = r[1] as Control
	await _to_name_step(runner, screen)
	(_node(screen, "NicknameChoiceChips").get_child(2) as Button).pressed.emit()
	await runner.simulate_frames(1)
	_type(screen, "Mèo Mây 16")
	await runner.simulate_frames(1)
	assert_bool((_node(screen, "NicknameChoiceChips").get_child(2) as Button).button_pressed).is_false()
	h.http.reply(ProfileFixtures.ROUTE_AVATAR, 200, _model(screen).draft.to_dict())
	h.http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 200, ProfileFixtures.profile_after_setup("Mèo Mây 16"))
	await _confirm_until(runner, screen, CharacterCreationModel.State.DONE)
	var body: Dictionary = h.http.last(ProfileFixtures.ROUTE_PATCH_PROFILE).body
	assert_dict(body).is_equal({"nickname": "Mèo Mây 16"})


## F136-AC-05: `422 NICKNAME_NOT_ALLOWED` → one generic message with an icon, the text kept, "Gợi ý khác" lit up; the
## avatar is not saved twice on the next try.
func test_not_allowed_keeps_the_text_and_lights_up_more_names() -> void:
	var r: Array = await _open("g6_7")
	var runner: GdUnitSceneRunner = r[0] as GdUnitSceneRunner
	var screen: Control = r[1] as Control
	await _to_name_step(runner, screen)
	_type(screen, "Ten Bat Ky")
	await runner.simulate_frames(1)
	h.http.reply(ProfileFixtures.ROUTE_AVATAR, 200, _model(screen).draft.to_dict())
	var problem: Dictionary = AuthHarness.problem(422, "NICKNAME_NOT_ALLOWED")
	problem["detail"] = "server detail never shown"
	h.http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 422, problem)
	await _confirm_until(runner, screen, CharacterCreationModel.State.READY)
	var model: CharacterCreationModel = _model(screen)
	assert_str(String(model.current_step())).is_equal(String(CharacterCreationModel.STEP_NAME))
	var status: Label = _node(screen, "StatusLabel") as Label
	assert_str(status.text).is_equal(tr("ui.error.NICKNAME_NOT_ALLOWED"))
	assert_str(tr("ui.error.NICKNAME_NOT_ALLOWED")).is_equal("Tên này chưa dùng được, em thử tên khác hoặc chọn tên gợi ý nhé")
	assert_bool(status.text.contains("server detail")).is_false()
	assert_bool(_node(screen, "StatusIcon").is_visible_in_tree()).is_true()
	assert_str((_node(screen, "NicknameInput") as LineEdit).text).is_equal("Ten Bat Ky")
	assert_str(String((_node(screen, "MoreNames") as Button).theme_type_variation)).is_equal("")
	# Another try: the avatar is already saved, only the nickname goes again.
	_type(screen, "Ten Khac Nhe")
	await runner.simulate_frames(1)
	assert_str(String((_node(screen, "MoreNames") as Button).theme_type_variation)).is_equal("SecondaryButton")
	h.http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 200, ProfileFixtures.profile_after_setup("Ten Khac Nhe"))
	await _confirm_until(runner, screen, CharacterCreationModel.State.DONE)
	assert_int(h.http.count(ProfileFixtures.ROUTE_AVATAR)).is_equal(1)
	assert_int(model.state).is_equal(CharacterCreationModel.State.DONE)


## F136-AC-05: 409 taken (typed text kept, new chips), 429 (button locked) and 503 (retry or a suggestion).
func test_taken_rate_limited_and_unavailable_messages() -> void:
	var r: Array = await _open("g8_9")
	var runner: GdUnitSceneRunner = r[0] as GdUnitSceneRunner
	var screen: Control = r[1] as Control
	await _to_name_step(runner, screen)
	var model: CharacterCreationModel = _model(screen)
	var status: Label = _node(screen, "StatusLabel") as Label
	_type(screen, "Siêu Nhân Sao Băng")
	await runner.simulate_frames(1)
	h.http.reply(ProfileFixtures.ROUTE_AVATAR, 200, model.draft.to_dict())
	h.http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 409, AuthHarness.problem(409, "NICKNAME_UNAVAILABLE"))
	h.http.reply(ProfileFixtures.ROUTE_SUGGESTIONS, 200, ProfileFixtures.suggestions_more())
	await _confirm_until(runner, screen, CharacterCreationModel.State.READY)
	assert_str(status.text).is_equal(tr("ui.avatar.nickname_taken"))
	assert_str(tr("ui.avatar.nickname_taken")).contains("Tên này đã có bạn dùng rồi")
	assert_str((_node(screen, "NicknameInput") as LineEdit).text).is_equal("Siêu Nhân Sao Băng")
	assert_str((_node(screen, "NicknameChoiceChips").get_child(0) as Button).text).is_equal("Thỏ Ngọc Siêng Năng 11")
	# 429: locked until Retry-After.
	var now: Array[int] = [5000]
	model.now_msec = func() -> int: return now[0]
	_type(screen, "Siêu Nhân Sao Chổi")
	h.http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 429, AuthHarness.problem(429, "RATE_LIMITED"), {"Retry-After": "60"})
	await _confirm_until(runner, screen, CharacterCreationModel.State.READY)
	assert_str(status.text).is_equal(tr("ui.avatar.nickname.rate_limited"))
	assert_str(tr("ui.avatar.nickname.rate_limited")).is_equal("Em nghỉ một chút rồi thử lại nhé")
	assert_bool(model.can_advance()).is_false()
	now[0] = 65_000
	model.tick()
	await runner.simulate_frames(1)
	assert_bool(model.can_advance()).is_true()
	# 503: fail-closed on the server, a retry or a suggestion here.
	h.http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 503, AuthHarness.problem(503, "UNAVAILABLE"))
	await _confirm_until(runner, screen, CharacterCreationModel.State.READY)
	assert_str(status.text).is_equal(tr("ui.avatar.nickname.unavailable"))
	assert_str(tr("ui.avatar.nickname.unavailable")).is_equal("Chưa kiểm tra được tên lúc này, em thử lại hoặc chọn tên gợi ý")
	assert_int(model.state).is_equal(CharacterCreationModel.State.READY)
