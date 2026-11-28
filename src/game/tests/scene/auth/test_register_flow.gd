extends GdUnitTestSuite
## F135-AC-01, AC-02, AC-06, AC-08, AC-09, AC-16, AC-23, AC-34 (client part) — T014, T017, T043 (STUDENT_GAME_UX_CORE S01,
## S01c, S01d; ADR-0104): "Tạo tài khoản" shows on S01 only when `getRegistrationTerms.enabled`; the registration window
## (one red "✕ Đóng" that clears every field and goes back to S01) has, in this order, the grade (9 large tiles), the date
## of birth (day / month / year pickers, no typing), the username ("Đừng dùng tên thật của em") with the password twice
## (show / hide), the parent step — and NO field for a real name, a school, a phone or a photo. After `201` the recovery
## code shows; "Đã ghi lại mã" then "Vào game" signs in with `gameLogin` (the password kept in RAM, wiped afterwards).

const LOGIN: String = "res://scenes/auth/Login.tscn"
const REGISTER: String = "res://scenes/auth/Register.tscn"
const ROUTE_TERMS: String = "GET /auth/game/registration-terms"
const ROUTE_REGISTER: String = "POST /auth/game/register"
const PASSWORD: String = "Mat-khau-cua-Lan-2026"

var h: AuthHarness = null
var _autostart: bool = true
var _registration: RegistrationService = null
var _locale: String = ""


func before() -> void:
	_autostart = AuthService.autostart
	AuthService.autostart = false


func after() -> void:
	AuthService.autostart = _autostart
	AuthService.form.load_memory(true, "", false)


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


func _login() -> Node:
	var runner: GdUnitSceneRunner = scene_runner(LOGIN)
	await runner.simulate_frames(6)
	return runner.scene()


func _register() -> RegisterScreen:
	var screen: RegisterScreen = auto_free((load(REGISTER) as PackedScene).instantiate()) as RegisterScreen
	screen.auth = h.auth
	add_child(screen)
	screen.open()
	for i: int in 10:
		await get_tree().process_frame
	return screen


func _press(root: Node, name: String) -> void:
	var b: Button = root.find_child(name, true, false) as Button
	assert_object(b).override_failure_message(name).is_not_null()
	b.pressed.emit()


func _type(root: Node, name: String, text: String) -> void:
	var e: LineEdit = root.find_child(name, true, false) as LineEdit
	e.text = text
	e.text_changed.emit(text)


func _pick(root: Node, name: String, value: int) -> void:
	var o: OptionButton = root.find_child(name, true, false) as OptionButton
	for i: int in o.item_count:
		if o.get_item_id(i) == value:
			o.select(i)
			o.item_selected.emit(i)
			return
	assert_bool(false).override_failure_message("%s has no %d" % [name, value]).is_true()


## Fills grade → date of birth → account and reaches the parent step.
func _to_parent(screen: RegisterScreen, year: int = 2017) -> void:
	_press(screen, "Grade4")
	_press(screen, "Next")
	_pick(screen, "BirthDay", 1)
	_pick(screen, "BirthMonth", 3)
	_pick(screen, "BirthYear", year)
	_press(screen, "Next")
	_type(screen, "Username", "lan.choi")
	_type(screen, "Password", PASSWORD)
	_type(screen, "PasswordAgain", PASSWORD)
	_press(screen, "Next")
	await get_tree().process_frame


func test_create_account_shows_only_when_enabled() -> void:
	var scene: Node = await _login()
	var create: Button = scene.find_child("CreateAccount", true, false) as Button
	assert_object(create).is_not_null()
	assert_bool(create.visible).is_true()
	assert_str(tr(create.text)).is_equal("Tạo tài khoản")
	create.pressed.emit()
	await get_tree().process_frame
	var overlay: Node = scene.find_child("Register", true, false)
	assert_object(overlay).is_not_null()
	assert_bool((overlay as Control).visible).is_true()
	for enabled: Variant in [false, null]:
		if enabled == null:
			h.http.reply(ROUTE_TERMS, 503, AuthHarness.problem(503, "UNAVAILABLE"))
		else:
			var terms: Dictionary = AuthHarness.fixture("getRegistrationTerms.200")
			terms["enabled"] = false
			h.http.reply(ROUTE_TERMS, 200, terms)
		var other: Node = await _login()
		assert_bool((other.find_child("CreateAccount", true, false) as Button).visible) \
				.override_failure_message(str(enabled)).is_false()
		# Sign-in still works.
		assert_object(other.find_child("SignIn", true, false)).is_not_null()


## F135-AC-02: the steps in order, the progress, no real-name / school / phone / photo field.
func test_steps_in_order_without_personal_fields() -> void:
	var screen: RegisterScreen = await _register()
	var model: RegistrationFormModel = screen.model
	assert_array(model.steps).contains_exactly([RegistrationFormModel.STEP_GRADE, RegistrationFormModel.STEP_BIRTH_DATE,
		RegistrationFormModel.STEP_ACCOUNT, RegistrationFormModel.STEP_PARENT])
	assert_int(screen.find_children("Grade*", "Button", true, false).size()).is_equal(9)
	assert_object(screen.find_child("Progress", true, false)).is_not_null()
	assert_bool((screen.find_child("Next", true, false) as Button).disabled).is_true()
	_press(screen, "Grade4")
	assert_bool((screen.find_child("Next", true, false) as Button).disabled).is_false()
	_press(screen, "Next")
	assert_str(String(model.current_step())).is_equal(String(RegistrationFormModel.STEP_BIRTH_DATE))
	for picker: String in ["BirthDay", "BirthMonth", "BirthYear"]:
		assert_object(screen.find_child(picker, true, false) as OptionButton).override_failure_message(picker).is_not_null()
	assert_int(screen.find_children("*", "LineEdit", true, false).filter(
			func(n: Node) -> bool: return (n as Control).is_visible_in_tree()).size()).is_equal(0)
	await _to_parent_from_birth(screen)
	var all_edits: PackedStringArray = []
	for n: Node in screen.find_children("*", "LineEdit", true, false):
		# Engine-internal fields (the pickers' popups) have generated "@" names.
		if not String(n.name).begins_with("@"):
			all_edits.append(String(n.name))
	all_edits.sort()
	assert_array(Array(all_edits)).contains_exactly(["ParentEmail", "Password", "PasswordAgain", "Username"])
	for n: Node in screen.find_children("*", "", true, false):
		var lower: String = String(n.name).to_lower()
		for word: String in ["fullname", "full_name", "school", "phone", "photo", "avatar_upload"]:
			assert_bool(lower.contains(word)).override_failure_message(String(n.name)).is_false()
	# One red close button in the window; it clears every field and goes back.
	var closes: Array[Node] = screen.find_children("Close", "Button", true, false)
	assert_int(closes.size()).is_equal(1)
	assert_str(String((closes[0] as Button).theme_type_variation)).is_equal("DangerButton")
	var closed: Array[bool] = []
	screen.closed.connect(func() -> void: closed.append(true))
	(closes[0] as Button).pressed.emit()
	assert_int(closed.size()).is_equal(1)
	assert_bool(model.password_empty()).is_true()
	assert_str(model.username).is_empty()
	assert_int(model.grade).is_equal(0)


func _to_parent_from_birth(screen: RegisterScreen) -> void:
	_pick(screen, "BirthDay", 1)
	_pick(screen, "BirthMonth", 3)
	_pick(screen, "BirthYear", 2017)
	_press(screen, "Next")
	var reminder: Label = screen.find_child("NoRealName", true, false) as Label
	assert_bool(reminder.is_visible_in_tree()).is_true()
	assert_str(tr(reminder.text)).is_equal("Đừng dùng tên thật của em")
	var password: LineEdit = screen.find_child("Password", true, false) as LineEdit
	assert_bool(password.secret).is_true()
	_type(screen, "Username", "lan.choi")
	_type(screen, "Password", PASSWORD)
	_type(screen, "PasswordAgain", "khac")
	assert_bool((screen.find_child("Next", true, false) as Button).disabled).override_failure_message("mismatch").is_true()
	_type(screen, "PasswordAgain", PASSWORD)
	(screen.find_child("ShowPassword", true, false) as Button).button_pressed = true
	assert_bool(password.secret).is_false()
	_press(screen, "Next")
	await get_tree().process_frame


## F135-AC-06, AC-16: 201 → the code; "Đã ghi lại mã" → "Vào game" → gameLogin with the RAM password, then wiped.
func test_after_201_code_then_game_login_and_password_wiped() -> void:
	var screen: RegisterScreen = await _register()
	await _to_parent(screen)
	(screen.find_child("Consent", true, false) as CheckBox).button_pressed = true
	h.http.reply(ROUTE_REGISTER, 201, AuthHarness.fixture("registerStudent.201"))
	_press(screen, "Create")
	for i: int in 20:
		await get_tree().process_frame
		if screen.model.current_step() == RegistrationFormModel.STEP_CODE:
			break
	assert_str(String(screen.model.current_step())).is_equal(String(RegistrationFormModel.STEP_CODE))
	var code: Label = screen.find_child("RecoveryCode", true, false) as Label
	assert_str(code.text).is_equal("ABCD-EFGH-JKMN")
	var enter: Button = screen.find_child("EnterGame", true, false) as Button
	assert_bool(enter.disabled).is_true()
	(screen.find_child("CodeSaved", true, false) as CheckBox).button_pressed = true
	await get_tree().process_frame
	assert_bool(enter.disabled).is_false()
	h.script_login_and_session()
	enter.pressed.emit()
	for i: int in 30:
		await get_tree().process_frame
		if h.http.count("POST /auth/game/login") > 0:
			break
	var login: FakeHttp.Recorded = h.http.last("POST /auth/game/login")
	assert_object(login).is_not_null()
	assert_str(String(login.body["username"])).is_equal("lan.choi")
	assert_str(String(login.body["password"])).is_equal(PASSWORD)
	assert_bool(screen.model.password_empty()).override_failure_message("password wiped").is_true()
	assert_str(h.auth.registration.recovery_code).override_failure_message("code forgotten").is_empty()


## F135-AC-08, AC-23: a taken username and a busy server — friendly words beside the field, with an icon.
func test_refusals_show_friendly_messages_with_an_icon() -> void:
	var screen: RegisterScreen = await _register()
	await _to_parent(screen)
	(screen.find_child("Consent", true, false) as CheckBox).button_pressed = true
	h.http.reply(ROUTE_REGISTER, 409, AuthHarness.problem(409, "USERNAME_TAKEN"))
	_press(screen, "Create")
	for i: int in 20:
		await get_tree().process_frame
	assert_str(String(screen.model.current_step())).is_equal(String(RegistrationFormModel.STEP_ACCOUNT))
	var error: Label = screen.find_child("FieldError", true, false) as Label
	assert_bool(error.is_visible_in_tree()).is_true()
	assert_str(error.text).is_equal("Tên đăng nhập đã có người dùng, em chọn tên khác nhé")
	assert_bool((screen.find_child("FieldErrorIcon", true, false) as Control).is_visible_in_tree()).is_true()
	_type(screen, "Username", "lan.choi.2")
	_press(screen, "Next")
	h.http.reply(ROUTE_REGISTER, 429, AuthHarness.problem(429, "REGISTRATION_BUSY"), {"Retry-After": "300"})
	_press(screen, "Create")
	for i: int in 20:
		await get_tree().process_frame
	assert_str((screen.find_child("FieldError", true, false) as Label).text) \
			.is_equal("Nhiều bạn đang đăng ký, em thử lại sau ít phút nhé")


## F135-AC-09: in the curfew the registration ends on CurfewNotice with the reopening time; nothing is created.
func test_curfew_opens_the_curfew_notice() -> void:
	var screen: RegisterScreen = await _register()
	await _to_parent(screen)
	(screen.find_child("Consent", true, false) as CheckBox).button_pressed = true
	h.http.reply(ROUTE_REGISTER, 403, AuthHarness.problem(403, "CURFEW_ACTIVE", {"reopen_at": "2026-11-29T23:30:00Z"},
			"SelfRegistrationProblem"))
	_press(screen, "Create")
	for i: int in 20:
		await get_tree().process_frame
		if h.last_state() == GameStateMachine.State.CURFEW:
			break
	assert_int(h.last_state()).is_equal(GameStateMachine.State.CURFEW)
	assert_str(h.auth.reopen_text).is_not_empty()
	assert_bool(screen.model.password_empty()).is_true()
