class_name F135Screens
extends RefCounted
## TEST-ONLY (AGENTS R17): the F135 screens built the same way for the grade-band matrix and the review captures, on
## FakeHttp + the contract fixtures (no network, no server state). Views: `login` (S01 with "Tạo tài khoản" and the
## open "Quên mật khẩu?" choices), `register_grade`, `register_birth`, `register_account`, `register_account_error`
## (username taken), `register_parent`, `register_code` (S01d), `register_code_redacted` (a replay), `forgot_recover`,
## `forgot_recover_error`, `forgot_code` (the new code), `forgot_parent_sent`.

const VIEWS: PackedStringArray = ["login", "register_grade", "register_birth", "register_account",
	"register_account_error", "register_parent", "register_code", "register_code_redacted", "forgot_recover",
	"forgot_recover_error", "forgot_code", "forgot_parent_sent"]
## Review captures of tools/capture_screens.gd (`f135_<view>`).
const CAPTURES: PackedStringArray = ["f135_login", "f135_register_grade", "f135_register_birth", "f135_register_account",
	"f135_register_account_error", "f135_register_parent", "f135_register_code", "f135_register_code_redacted",
	"f135_forgot_recover", "f135_forgot_recover_error", "f135_forgot_code", "f135_forgot_parent_sent"]
const LOGIN: String = "res://scenes/auth/Login.tscn"
const REGISTER: String = "res://scenes/auth/Register.tscn"
const FORGOT: String = "res://scenes/auth/ForgotPassword.tscn"
const PASSWORD: String = "Mat-khau-cua-Lan-2026"


## Coroutine: builds `view` under `parent` with `auth` (a GameAuthService on `http`); returns the root.
static func build(view: String, parent: Node, auth: GameAuthService, http: FakeHttp) -> Control:
	var tree: SceneTree = Engine.get_main_loop() as SceneTree
	http.reply("GET /auth/game/registration-terms", 200, AuthHarness.fixture("getRegistrationTerms.200"))
	await auth.registration.fetch_terms()
	if view == "login":
		AuthService.registration = auth.registration
		var login: Control = (load(LOGIN) as PackedScene).instantiate() as Control
		_theme(login, parent)
		parent.add_child(login)
		for i: int in 6:
			await tree.process_frame
		(login.find_child("Forgot", true, false) as Button).pressed.emit()
		await tree.process_frame
		return login
	if view.begins_with("forgot_"):
		return await _forgot(view, parent, auth, http)
	var screen: RegisterScreen = (load(REGISTER) as PackedScene).instantiate() as RegisterScreen
	screen.auth = auth
	_theme(screen, parent)
	parent.add_child(screen)
	screen.open()
	await tree.process_frame
	var m: RegistrationFormModel = screen.model
	if view != "register_grade":
		m.set_grade(4)
		m.next()
	if view in ["register_account", "register_account_error", "register_parent", "register_code", "register_code_redacted"]:
		m.set_birth_date(2017, 3, 1)
		m.next()
	if view in ["register_account_error", "register_parent", "register_code", "register_code_redacted"]:
		m.set_username("lan.choi")
		m.set_password(PASSWORD)
		m.set_password_again(PASSWORD)
		m.next()
	match view:
		"register_account":
			m.set_username("lan.choi")
		"register_account_error":
			m.set_consent(true)
			http.reply("POST /auth/game/register", 409, AuthHarness.problem(409, "USERNAME_TAKEN"))
			await screen.submit()
		"register_code", "register_code_redacted":
			m.set_consent(true)
			var body: Dictionary = AuthHarness.fixture("registerStudent.201")
			if view == "register_code_redacted":
				body.erase("recovery_code")
				body["recovery_code_redacted"] = true
			http.reply("POST /auth/game/register", 201, body)
			await screen.submit()
	for i: int in 6:
		await tree.process_frame
	return screen


static func _forgot(view: String, parent: Node, auth: GameAuthService, http: FakeHttp) -> Control:
	var tree: SceneTree = Engine.get_main_loop() as SceneTree
	var screen: ForgotPasswordScreen = (load(FORGOT) as PackedScene).instantiate() as ForgotPasswordScreen
	screen.auth = auth
	_theme(screen, parent)
	parent.add_child(screen)
	var parent_mode: bool = view == "forgot_parent_sent"
	screen.open(ForgotPasswordScreen.MODE_PARENT if parent_mode else ForgotPasswordScreen.MODE_RECOVER)
	await tree.process_frame
	var m: ForgotPasswordModel = screen.model
	if parent_mode:
		m.set_username("lan.choi")
		http.reply("POST /auth/game/password:parent-link", 202, null)
		await screen.submit()
	elif view != "forgot_recover":
		m.set_username("lan.choi")
		m.set_code("ABCD-EFGH-JKMN")
		m.set_password("Mat-khau-moi-2027")
		m.set_password_again("Mat-khau-moi-2027")
		if view == "forgot_recover_error":
			http.reply("POST /auth/game/password:recover", 401, AuthHarness.problem(401, "RECOVERY_INVALID"))
		else:
			http.reply("POST /auth/game/password:recover", 200, AuthHarness.fixture("recoverStudentPassword.200"))
		await screen.submit()
	for i: int in 6:
		await tree.process_frame
	return screen


static func _theme(screen: Control, parent: Node) -> void:
	if parent is SubViewport and AppState.theme_service != null:
		screen.theme = AppState.theme_service.current_theme
