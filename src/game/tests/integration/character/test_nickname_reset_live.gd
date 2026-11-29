extends GdUnitTestSuite
## F136 T042 (quickstart §2 step 13, client part; F136-AC-20, AC-23, AC-33 against the real backend): a student whose
## nickname was just reset (school `resetStudentNickname` or Safety sanction `nickname_reset`) signs in; the real
## `GameProfile` says `nickname_reset_pending = true`, so S02 opens on the name step only with the short line "Tên của em
## chưa phù hợp, em chọn tên mới nhé"; tapping a suggestion chip of the real `suggestNicknames` and "Xác nhận" saves
## the nickname only (no avatar request), and the server then reports a nickname and `nickname_reset_pending = false`.
## The reset must happen before the run (it is done by staff), so the suite is skipped unless
## EDUWORLD_IT_NICKNAME_RESET_USERNAME names that student (and EDUWORLD_IT_API_BASE_URL is set, LiveBackend).
## `LiveBackend.sign_in` resumes the stored session of EDUWORLD_IT_SESSION_DIR when there is one (no password).

const SKIP_REASON: String = "needs the backend compose and a student whose nickname was just reset (EDUWORLD_IT_NICKNAME_RESET_USERNAME)"
const ENV_RESET_USERNAME: String = "EDUWORLD_IT_NICKNAME_RESET_USERNAME"
const SCENE: String = "res://scenes/character/CharacterCreation.tscn"
const PATH_PROFILE: String = "/game/profile"
const PATH_AVATAR: String = "/game/profile/avatar"

var _services: ServiceLocator = null
var _locale: String = ""


static func _skip() -> bool:
	return LiveBackend.skip() or OS.get_environment(ENV_RESET_USERNAME).is_empty()


func before_test() -> void:
	_services = AppState.services
	_locale = String(Settings.locale)
	Settings.set_locale("vi-VN", false)


func after_test() -> void:
	AppState.services = _services
	Settings.set_locale(_locale, false)


func _count(live: LiveBackend, method: HTTPClient.Method, path: String) -> int:
	var n: int = 0
	for rec: Dictionary in live.transport.sent:
		if int(rec["method"]) == method and String(rec["path"]) == path:
			n += 1
	return n


func test_reset_student_picks_a_new_name_on_the_name_step_only(
		do_skip: bool = _skip(), skip_reason: String = SKIP_REASON) -> void:
	var live: LiveBackend = await LiveBackend.sign_in(self, OS.get_environment(ENV_RESET_USERNAME))
	assert_bool(live.auth.signed_in).override_failure_message("not signed in").is_true()
	assert_int(live.last_state()).override_failure_message("setup_required opens S02") \
			.is_equal(GameStateMachine.State.CHARACTER_CREATION)
	AppState.services = ServiceLocator.new(live.api, AppState, live.api.clock)
	var runner: GdUnitSceneRunner = scene_runner(SCENE)
	var screen: Control = runner.scene() as Control
	var model: CharacterCreationModel = null
	for i: int in 600:
		await runner.simulate_frames(1)
		model = screen.get("model") as CharacterCreationModel
		if model != null and model.state != CharacterCreationModel.State.LOADING:
			break
	assert_int(model.state).is_equal(CharacterCreationModel.State.READY)
	# F136-AC-23 / AC-33: the server says the nickname was reset — only the name step, the short neutral line.
	assert_bool(model.renaming).is_true()
	assert_array(model.steps).contains_exactly([CharacterCreationModel.STEP_NAME])
	var notice: Label = screen.find_child("NicknameReset", true, false) as Label
	assert_bool(notice.is_visible_in_tree()).is_true()
	assert_str(tr(notice.text)).is_equal("Tên của em chưa phù hợp, em chọn tên mới nhé")
	var chips: Node = screen.find_child("NicknameChoiceChips", true, false)
	for i: int in 600:
		if chips.get_child_count() > 0:
			break
		await runner.simulate_frames(1)
	assert_int(chips.get_child_count()).override_failure_message("no suggestion from suggestNicknames").is_greater(0)
	(chips.get_child(0) as Button).pressed.emit()
	(screen.find_child("Confirm", true, false) as Button).pressed.emit()
	for i: int in 600:
		await runner.simulate_frames(1)
		if model.state == CharacterCreationModel.State.DONE:
			break
	assert_int(model.state).is_equal(CharacterCreationModel.State.DONE)
	assert_int(_count(live, HTTPClient.METHOD_PATCH, PATH_PROFILE)).is_equal(1)
	assert_int(_count(live, HTTPClient.METHOD_PUT, PATH_AVATAR) + _count(live, HTTPClient.METHOD_PATCH, PATH_AVATAR)) \
			.override_failure_message("avatar kept").is_equal(0)
	# The server now holds a nickname and no pending reset.
	var read: ApiResult = await live.api.send(ApiRequest.make_get(PATH_PROFILE))
	assert_bool(read.ok).is_true()
	var profile: Dictionary = read.body()
	print("F136 live: new nickname after the reset = %s" % str(profile.get("nickname")))
	assert_bool(profile.get("nickname") is String and not String(profile["nickname"]).is_empty()).is_true()
	assert_bool(bool(profile.get("nickname_reset_pending", true))).is_false()
	await live.sign_out()
