extends GdUnitTestSuite
## F135-AC-18…AC-21 (client part) — T025, T028 (STUDENT_GAME_UX_CORE S01e): "Quên mật khẩu?" on S01 offers "Dùng mã
## khôi phục", "Gửi link cho phụ huynh" and "Học sinh của trường: liên hệ nhà trường". Recovery sends
## `recoverStudentPassword` (username + code + new password twice, one Idempotency-Key kept for the same body) and shows
## the NEW code once (like S01d); every refusal is one general sentence; the code and password fields are emptied after
## every submit. The parent link always answers the same "202" message.

const LOGIN: String = "res://scenes/auth/Login.tscn"
const FORGOT: String = "res://scenes/auth/ForgotPassword.tscn"
const ROUTE_RECOVER: String = "POST /auth/game/password:recover"
const ROUTE_PARENT: String = "POST /auth/game/password:parent-link"
const ROUTE_TERMS: String = "GET /auth/game/registration-terms"
const NEW_PASSWORD: String = "Mat-khau-moi-2027"

var h: AuthHarness = null
var _autostart: bool = true
var _locale: String = ""
var _registration: RegistrationService = null


func before() -> void:
	_autostart = AuthService.autostart
	AuthService.autostart = false


func after() -> void:
	AuthService.autostart = _autostart


func before_test() -> void:
	_locale = String(Settings.locale)
	Settings.set_locale("vi-VN", false)
	h = AuthHarness.create()
	h.http.reply(ROUTE_TERMS, 200, AuthHarness.fixture("getRegistrationTerms.200"))
	_registration = AuthService.registration
	AuthService.registration = h.auth.registration
	AuthService.form.load_memory(true, "", false)
	AuthService.form.end_submit("")


func after_test() -> void:
	AuthService.registration = _registration
	h.dispose()
	Settings.set_locale(_locale, false)


func _forgot(mode: StringName) -> ForgotPasswordScreen:
	var screen: ForgotPasswordScreen = auto_free((load(FORGOT) as PackedScene).instantiate()) as ForgotPasswordScreen
	screen.auth = h.auth
	add_child(screen)
	screen.open(mode)
	await get_tree().process_frame
	return screen


func _type(root: Node, name: String, text: String) -> void:
	var e: LineEdit = root.find_child(name, true, false) as LineEdit
	e.text = text
	e.text_changed.emit(text)


func _settle() -> void:
	for i: int in 20:
		await get_tree().process_frame


func test_forgot_offers_the_three_ways() -> void:
	var runner: GdUnitSceneRunner = scene_runner(LOGIN)
	await runner.simulate_frames(4)
	var scene: Node = runner.scene()
	(scene.find_child("Forgot", true, false) as Button).pressed.emit()
	await runner.simulate_frames(1)
	var recovery: Button = scene.find_child("UseRecovery", true, false) as Button
	var parent: Button = scene.find_child("ParentLink", true, false) as Button
	var school: Label = scene.find_child("ForgotHint", true, false) as Label
	for c: Control in [recovery, parent, school]:
		assert_bool(c.is_visible_in_tree()).override_failure_message(String(c.name)).is_true()
	assert_str(tr(recovery.text)).is_equal("Dùng mã khôi phục")
	assert_str(tr(parent.text)).is_equal("Gửi link cho phụ huynh")
	assert_str(tr(school.text)).contains("nhà trường")
	recovery.pressed.emit()
	await runner.simulate_frames(1)
	var overlay: Node = scene.find_child("ForgotPassword", true, false)
	assert_object(overlay).is_not_null()
	assert_str(String((overlay as ForgotPasswordScreen).mode)).is_equal(String(ForgotPasswordScreen.MODE_RECOVER))


func test_recovery_sends_the_body_shows_the_new_code_and_clears_fields() -> void:
	var screen: ForgotPasswordScreen = await _forgot(ForgotPasswordScreen.MODE_RECOVER)
	_type(screen, "RecoveryUsername", "lan.choi")
	_type(screen, "RecoveryCodeInput", "abcd efgh jkmn")
	_type(screen, "NewPassword", NEW_PASSWORD)
	_type(screen, "NewPasswordAgain", NEW_PASSWORD)
	var submit: Button = screen.find_child("SubmitRecovery", true, false) as Button
	assert_bool(submit.disabled).is_false()
	h.http.reply(ROUTE_RECOVER, 401, AuthHarness.problem(401, "RECOVERY_INVALID"))
	submit.pressed.emit()
	await _settle()
	assert_str((screen.find_child("Message", true, false) as Label).text) \
			.is_equal(tr("ui.recovery.error.invalid"))
	assert_bool((screen.find_child("MessageIcon", true, false) as Control).is_visible_in_tree()).is_true()
	for field: String in ["RecoveryCodeInput", "NewPassword", "NewPasswordAgain"]:
		assert_str((screen.find_child(field, true, false) as LineEdit).text).override_failure_message(field).is_empty()
	assert_str((screen.find_child("RecoveryUsername", true, false) as LineEdit).text).is_equal("lan.choi")
	var first: FakeHttp.Recorded = h.http.last(ROUTE_RECOVER)
	assert_dict(first.body).is_equal({"username": "lan.choi", "recovery_code": "ABCD-EFGH-JKMN",
		"new_password": NEW_PASSWORD, "device_id": AuthHarness.DEVICE_ID})
	assert_bool(first.headers.has("authorization")).is_false()
	assert_bool(Uuid.is_v7(String(first.headers.get("idempotency-key", "")))).is_true()
	# Again with the right code: the new code shows once.
	_type(screen, "RecoveryCodeInput", "ABCD-EFGH-JKMN")
	_type(screen, "NewPassword", NEW_PASSWORD)
	_type(screen, "NewPasswordAgain", NEW_PASSWORD)
	h.http.reply(ROUTE_RECOVER, 200, AuthHarness.fixture("recoverStudentPassword.200"))
	submit.pressed.emit()
	await _settle()
	assert_str(String(screen.mode)).is_equal(String(ForgotPasswordScreen.MODE_CODE))
	assert_str((screen.find_child("RecoveryCode", true, false) as Label).text).is_equal("PQRS-TVWX-YZ23")
	for field: String in ["RecoveryCodeInput", "NewPassword", "NewPasswordAgain"]:
		assert_str((screen.find_child(field, true, false) as LineEdit).text).is_empty()


func test_recovery_rate_limited_and_policy_are_general_sentences() -> void:
	var screen: ForgotPasswordScreen = await _forgot(ForgotPasswordScreen.MODE_RECOVER)
	var cases: Array = [
		[429, "RATE_LIMITED", {}, "ui.recovery.error.rate_limited"],
		[422, "VALIDATION_FAILED", {"errors": [{"field": "new_password", "code": "PASSWORD_POLICY_VIOLATION"}]},
			"ui.register.error.password_policy"],
		[503, "UNAVAILABLE", {}, "ui.register.error.unavailable"],
	]
	for c: Array in cases:
		_type(screen, "RecoveryUsername", "lan.choi")
		_type(screen, "RecoveryCodeInput", "ABCD-EFGH-JKMN")
		_type(screen, "NewPassword", NEW_PASSWORD)
		_type(screen, "NewPasswordAgain", NEW_PASSWORD)
		h.http.reply(ROUTE_RECOVER, int(c[0]), AuthHarness.problem(int(c[0]), String(c[1]), c[2] as Dictionary),
				{"Retry-After": "3600"})
		(screen.find_child("SubmitRecovery", true, false) as Button).pressed.emit()
		await _settle()
		assert_str((screen.find_child("Message", true, false) as Label).text).override_failure_message(String(c[1])) \
				.is_equal(tr(String(c[3])))


func test_parent_link_always_shows_the_same_message() -> void:
	var screen: ForgotPasswordScreen = await _forgot(ForgotPasswordScreen.MODE_PARENT)
	_type(screen, "ParentUsername", "lan.choi")
	h.http.reply(ROUTE_PARENT, 202, null)
	(screen.find_child("SubmitParentLink", true, false) as Button).pressed.emit()
	await _settle()
	var sent: String = (screen.find_child("Message", true, false) as Label).text
	assert_str(sent).is_equal(tr("ui.recovery.parent_link_sent"))
	assert_str(sent).contains("Nếu tài khoản có email phụ huynh đã xác nhận")
	assert_dict(h.http.last(ROUTE_PARENT).body).is_equal({"username": "lan.choi", "device_id": AuthHarness.DEVICE_ID})
	# An unknown username answers the same 202: the screen says the same.
	_type(screen, "ParentUsername", "khong.co.ai")
	(screen.find_child("SubmitParentLink", true, false) as Button).pressed.emit()
	await _settle()
	assert_str((screen.find_child("Message", true, false) as Label).text).is_equal(sent)
