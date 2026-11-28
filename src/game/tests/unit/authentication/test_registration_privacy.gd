extends GdUnitTestSuite
## F135-AC-37, AC-38 (client part) — T042 (FR-AUTH-003, AGENTS R1, R5, R14, ADR-0068, ADR-0086): after a registration and a
## password recovery the log ring buffer (sent with crash reports), the telemetry queue and the files of `user://` hold
## no password, recovery code, date of birth or parent e-mail; the registration screens are in-game UI calling REST
## through ApiClient — no browser, WebView, Keycloak page or file write — and keep only friendly checks (the server
## decides: no age / grade table, no username blacklist in the client).

const SECRETS: PackedStringArray = ["Mat-khau-cua-Lan-2026", "ABCD-EFGH-JKMN", "PQRS-TVWX-YZ23", "2017-03-01",
	"me.cua.lan@example.invalid", "Mat-khau-moi-2027"]
const SOURCES: PackedStringArray = ["res://scripts/authentication/registration_service.gd",
	"res://scripts/authentication/registration_form.gd", "res://scripts/authentication/recovery_service.gd",
	"res://scenes/auth/register_screen.gd", "res://scenes/auth/forgot_password.gd", "res://scenes/auth/recovery_code_card.gd"]

var h: AuthHarness = null


func before_test() -> void:
	h = AuthHarness.create()


func after_test() -> void:
	h.dispose()


func _scan_user_dir(dir: String, out: PackedStringArray) -> void:
	for sub: String in DirAccess.get_directories_at(dir):
		_scan_user_dir(dir.path_join(sub), out)
	for f: String in DirAccess.get_files_at(dir):
		if f.ends_with(".cfg") or f.ends_with(".json") or f.ends_with(".txt") or f.ends_with(".log"):
			out.append(FileAccess.get_file_as_string(dir.path_join(f)))


func test_secrets_stay_out_of_logs_telemetry_and_disk() -> void:
	Log.set_level_name("debug")
	var form: RegistrationFormModel = RegistrationFormModel.new()
	h.http.reply("GET /auth/game/registration-terms", 200, AuthHarness.fixture("getRegistrationTerms.200"))
	await h.auth.registration.fetch_terms()
	form.terms = h.auth.registration.terms
	form.set_grade(4)
	form.set_birth_date(2017, 3, 1)
	form.set_username("lan.choi")
	form.set_password("Mat-khau-cua-Lan-2026")
	form.set_password_again("Mat-khau-cua-Lan-2026")
	form.set_consent(true)
	form.set_parent_email("me.cua.lan@example.invalid")
	h.http.reply("POST /auth/game/register", 503, AuthHarness.problem(503, "UNAVAILABLE"))
	await h.auth.registration.register(form)
	h.http.reply("POST /auth/game/register", 201, AuthHarness.fixture("registerStudent.201"))
	await h.auth.registration.register(form)
	var recovery: RecoveryService = h.auth.recovery
	var pw: PasswordBuffer = PasswordBuffer.new()
	pw.set_text("Mat-khau-moi-2027")
	h.http.reply("POST /auth/game/password:recover", 200, AuthHarness.fixture("recoverStudentPassword.200"))
	await recovery.recover("lan.choi", "ABCD-EFGH-JKMN", pw)
	var text: String = JSON.stringify(Log.entries()) + JSON.stringify(AppState.pending_telemetry)
	var files: PackedStringArray = []
	_scan_user_dir("user://", files)
	text += "\n".join(files)
	for secret: String in SECRETS:
		assert_str(text).override_failure_message("found %s" % secret).not_contains(secret)
	form.wipe()
	recovery.forget_code()
	h.auth.registration.forget_code()
	assert_str(recovery.recovery_code).is_empty()


func test_screens_are_in_game_ui_with_friendly_checks_only() -> void:
	for path: String in SOURCES:
		var source: String = FileAccess.get_file_as_string(path)
		assert_str(source).override_failure_message("%s missing" % path).is_not_empty()
		for forbidden: String in ["shell_open", "OS.execute", "JavaScriptBridge", "WebView", "openid", "keycloak",
				"FileAccess.open", "ConfigFile", "user://", "Settings.set_", "print("]:
			assert_bool(source.contains(forbidden)).override_failure_message("%s: %s" % [path, forbidden]).is_false()
	# No age / grade table and no reserved-prefix list in the client: the server checks them (R5).
	var form: String = FileAccess.get_file_as_string("res://scripts/authentication/registration_form.gd")
	for rule: String in ["age_margin", "reserved", "\"hs.\""]:
		assert_bool(form.contains(rule)).override_failure_message(rule).is_false()
