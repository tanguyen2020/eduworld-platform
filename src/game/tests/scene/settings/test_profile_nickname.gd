extends GdUnitTestSuite
## F136-AC-07, AC-08 (client part) — T024 (STUDENT_GAME_UX_SOCIAL §10, CHARACTER_SYSTEM §5.3): Cài đặt → "Hồ sơ của em"
## → Nickname shows the current nickname, the field + chips + "Gợi ý khác" like S02, "Đừng dùng tên thật của em" and the
## changes left this month; with none left the field is locked with the date it can change again (a date in the
## locale, never a countdown of hours or minutes, R19). Saving sends `updateGameProfile` then reads the profile again.

const SCENE: String = "res://scenes/ui/settings/SettingsPanel.tscn"
const SETTINGS_PATH: String = "user://test_f136_settings.cfg"

var h: AuthHarness = null
var _services: ServiceLocator = null
var _locale: String = ""
var _path: String = ""


func before_test() -> void:
	_locale = String(Settings.locale)
	_path = Settings.path
	Settings.path = SETTINGS_PATH
	Settings.set_locale("vi-VN", false)
	_services = AppState.services
	h = AuthHarness.create()
	await h.sign_in()
	ProfileFixtures.script_ready(h.http)
	h.http.reply(ProfileFixtures.ROUTE_SUGGESTIONS, 200, ProfileFixtures.suggestions())
	AppState.services = ServiceLocator.new(h.api, AppState, h.clock)


func after_test() -> void:
	h.dispose()
	AppState.services = _services
	Settings.set_locale(_locale, false)
	Settings.path = _path
	DirAccess.remove_absolute(SETTINGS_PATH)


func _profile(left: int, available_at: Variant = null) -> Dictionary:
	var body: Dictionary = ProfileFixtures.profile_ready()
	body["nickname_changes_left"] = left
	body["nickname_change_available_at"] = available_at
	return body


func _open_tab() -> Control:
	var panel: Control = auto_free((load(SCENE) as PackedScene).instantiate()) as Control
	add_child(panel)
	panel.call("open")
	panel.call("show_tab", "profile")
	var page: Control = panel.call("page", "profile") as Control
	var nick: Control = page.find_child("ProfileNickname", true, false) as Control
	for i: int in 30:
		await get_tree().process_frame
		if nick.get("model") != null and int((nick.get("model") as NicknameChangeModel).state) != NicknameChangeModel.State.LOADING:
			break
	return panel


func _find(panel: Control, unique: String) -> Control:
	return panel.find_child(unique, true, false) as Control


func test_profile_tab_shows_current_nickname_field_chips_and_changes_left() -> void:
	h.http.clear(ProfileFixtures.ROUTE_PROFILE)
	h.http.reply(ProfileFixtures.ROUTE_PROFILE, 200, _profile(1))
	var panel: Control = await _open_tab()
	var tab: Button = panel.call("tab_button", "profile") as Button
	assert_str(tr(tab.text)).is_equal("Hồ sơ của em")
	assert_object(tab.icon).is_not_null()
	assert_str((_find(panel, "CurrentNickname") as Label).text).contains("Cú Mèo Chăm Chỉ 27")
	var input: LineEdit = _find(panel, "NicknameInput") as LineEdit
	assert_bool(input.is_visible_in_tree()).is_true()
	assert_bool(input.editable).is_true()
	assert_int(input.max_length).is_equal(32)
	assert_str(tr((_find(panel, "NoRealName") as Label).text)).is_equal("Đừng dùng tên thật của em")
	assert_int(_find(panel, "NicknameChoiceChips").get_child_count()).is_equal(6)
	assert_bool(_find(panel, "MoreNames").is_visible_in_tree()).is_true()
	assert_str((_find(panel, "ChangesLeft") as Label).text).is_equal(
			tr("ui.profile.nickname.changes_left").format({"n": 1}))
	# Save: typed nickname, then the profile is read again (changes left come from getGameProfile).
	input.text = "Siêu Nhân Sao Băng"
	input.text_changed.emit(input.text)
	await get_tree().process_frame
	var saved: Dictionary = _profile(0, "2026-11-30T17:00:00Z")
	saved["nickname"] = "Siêu Nhân Sao Băng"
	h.http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 200, saved)
	h.http.clear(ProfileFixtures.ROUTE_PROFILE)
	h.http.reply(ProfileFixtures.ROUTE_PROFILE, 200, saved)
	var gets: int = h.http.count(ProfileFixtures.ROUTE_PROFILE)
	(_find(panel, "SaveNickname") as Button).pressed.emit()
	for i: int in 30:
		await get_tree().process_frame
		if h.http.count(ProfileFixtures.ROUTE_PROFILE) > gets:
			break
	await get_tree().process_frame
	await get_tree().process_frame
	assert_dict(h.http.last(ProfileFixtures.ROUTE_PATCH_PROFILE).body).is_equal({"nickname": "Siêu Nhân Sao Băng"})
	assert_int(h.http.count(ProfileFixtures.ROUTE_PROFILE)).is_greater(gets)
	assert_str((_find(panel, "CurrentNickname") as Label).text).contains("Siêu Nhân Sao Băng")
	assert_str((_find(panel, "NicknameStatus") as Label).text).is_equal(tr("ui.profile.nickname.saved"))
	assert_bool((_find(panel, "NicknameInput") as LineEdit).editable).is_false()


func test_no_change_left_locks_the_field_with_the_date() -> void:
	h.http.clear(ProfileFixtures.ROUTE_PROFILE)
	h.http.reply(ProfileFixtures.ROUTE_PROFILE, 200, _profile(0, "2026-11-30T17:00:00Z"))
	var panel: Control = await _open_tab()
	var input: LineEdit = _find(panel, "NicknameInput") as LineEdit
	assert_bool(input.editable).is_false()
	assert_bool((_find(panel, "SaveNickname") as Button).disabled).is_true()
	var locked: Label = _find(panel, "ChangesLeft") as Label
	var day: String = LocaleFormat.date(LocaleFormat.from_unix(
			int(Time.get_unix_time_from_datetime_string("2026-11-30T17:00:00Z"))))
	assert_str(locked.text).is_equal(tr("ui.profile.nickname.locked_until").format({"date": day}))
	# A date, never a countdown of hours / minutes (R19).
	var clock: RegEx = RegEx.create_from_string("\\d{1,2}:\\d{2}")
	assert_object(clock.search(locked.text)).is_null()
	assert_bool(_find(panel, "NicknameChoiceChips").is_visible_in_tree()).is_false()
	# No suggestion request while locked.
	assert_int(h.http.count(ProfileFixtures.ROUTE_SUGGESTIONS)).is_equal(0)


## A `409 NICKNAME_CHANGE_LIMIT` (another device changed it meanwhile) reads the profile again and locks the field.
func test_change_limit_from_the_server_locks_after_reload() -> void:
	h.http.clear(ProfileFixtures.ROUTE_PROFILE)
	h.http.reply(ProfileFixtures.ROUTE_PROFILE, 200, _profile(1))
	var panel: Control = await _open_tab()
	var input: LineEdit = _find(panel, "NicknameInput") as LineEdit
	input.text = "Ten Moi Nhe"
	input.text_changed.emit(input.text)
	var problem: Dictionary = AuthHarness.problem(409, "NICKNAME_CHANGE_LIMIT")
	problem["retry_after"] = "2026-11-30T17:00:00Z"
	h.http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 409, problem)
	h.http.clear(ProfileFixtures.ROUTE_PROFILE)
	h.http.reply(ProfileFixtures.ROUTE_PROFILE, 200, _profile(0, "2026-11-30T17:00:00Z"))
	(_find(panel, "SaveNickname") as Button).pressed.emit()
	var nick: ProfileNicknamePanel = _find(panel, "ProfileNickname") as ProfileNicknamePanel
	for i: int in 40:
		await get_tree().process_frame
		if nick.model.locked() and nick.model.state == NicknameChangeModel.State.READY:
			break
	await get_tree().process_frame
	assert_bool(input.editable).is_false()
	var shown: String = (_find(panel, "NicknameStatus") as Label).text
	assert_str(shown).override_failure_message("%s vs %s" % [shown.to_utf8_buffer().hex_encode(),
			tr("ui.error.NICKNAME_CHANGE_LIMIT").to_utf8_buffer().hex_encode()]).is_equal(tr("ui.error.NICKNAME_CHANGE_LIMIT"))
