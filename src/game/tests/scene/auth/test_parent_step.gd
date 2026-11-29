extends GdUnitTestSuite
## F135-AC-10, AC-12, AC-14, AC-15 (client part) — T019, T022 (CHILD_SAFETY §3.6, ADR-0104): the parent step shows the
## terms text of `getRegistrationTerms` as plain text read by the step's one "Đọc to", the box "Tôi là phụ huynh và
## đồng ý" NOT ticked, "Tạo tài khoản" dimmed until it is ticked, an OPTIONAL parent e-mail; the body carries the `terms_version` that was
## shown. A stale version (`422`, `parent_consent.terms_version`) reloads the terms and asks for the tick again.

const REGISTER: String = "res://scenes/auth/Register.tscn"
const ROUTE_TERMS: String = "GET /auth/game/registration-terms"
const ROUTE_REGISTER: String = "POST /auth/game/register"
const PASSWORD: String = "Mat-khau-cua-Lan-2026"

var h: AuthHarness = null
var _locale: String = ""
var _spoken: PackedStringArray = []


func before_test() -> void:
	_locale = String(Settings.locale)
	Settings.set_locale("vi-VN", false)
	h = AuthHarness.create()
	h.http.reply(ROUTE_TERMS, 200, AuthHarness.fixture("getRegistrationTerms.200"))
	_spoken.clear()
	ReadAloud.speaker = func(text: String) -> bool:
		_spoken.append(text)
		return true


func after_test() -> void:
	ReadAloud.speaker = Callable()
	h.dispose()
	Settings.set_locale(_locale, false)


func _parent_step() -> RegisterScreen:
	await h.auth.registration.fetch_terms()
	var screen: RegisterScreen = auto_free((load(REGISTER) as PackedScene).instantiate()) as RegisterScreen
	screen.auth = h.auth
	add_child(screen)
	screen.open()
	await get_tree().process_frame
	var m: RegistrationFormModel = screen.model
	m.set_grade(2)
	m.next()
	m.set_birth_date(2019, 5, 20)
	m.next()
	m.set_username("minh.vui")
	m.set_password(PASSWORD)
	m.set_password_again(PASSWORD)
	m.next()
	for i: int in 3:
		await get_tree().process_frame
	return screen


func test_terms_plain_text_read_aloud_and_unticked_consent() -> void:
	var screen: RegisterScreen = await _parent_step()
	assert_str(String(screen.model.current_step())).is_equal(String(RegistrationFormModel.STEP_PARENT))
	var text: Label = screen.find_child("TermsText", true, false) as Label
	assert_bool(text.is_visible_in_tree()).is_true()
	assert_str(text.text).is_equal(h.auth.registration.terms.text)
	assert_int(text.auto_translate_mode).is_equal(Node.AUTO_TRANSLATE_MODE_DISABLED)
	var consent: CheckBox = screen.find_child("Consent", true, false) as CheckBox
	assert_bool(consent.button_pressed).override_failure_message("never ticked in advance (R19)").is_false()
	assert_str(tr(consent.text)).is_equal("Tôi là phụ huynh và đồng ý")
	var create: Button = screen.find_child("Create", true, false) as Button
	assert_bool(create.disabled).is_true()
	# Phone polish: one "Đọc to" per step — the footer button reads the instruction then the terms (no second button).
	assert_object(screen.find_child("ReadAloud", true, false)).is_null()
	(screen.find_child("ReadStep", true, false) as Button).pressed.emit()
	assert_int(_spoken.size()).is_equal(1)
	assert_str(_spoken[0]).starts_with(tr("ui.register.voice.parent"))
	assert_str(_spoken[0]).ends_with(h.auth.registration.terms.text)
	consent.button_pressed = true
	await get_tree().process_frame
	assert_bool(create.disabled).is_false()
	var email: LineEdit = screen.find_child("ParentEmail", true, false) as LineEdit
	assert_bool(email.is_visible_in_tree()).is_true()
	assert_int(email.max_length).is_equal(254)
	assert_str(tr((screen.find_child("ParentEmailOptional", true, false) as Label).text)).contains("không bắt buộc")


func test_body_carries_the_shown_terms_version_and_optional_email() -> void:
	var screen: RegisterScreen = await _parent_step()
	(screen.find_child("Consent", true, false) as CheckBox).button_pressed = true
	h.http.reply(ROUTE_REGISTER, 201, AuthHarness.fixture("registerStudent.201"))
	(screen.find_child("Create", true, false) as Button).pressed.emit()
	for i: int in 20:
		await get_tree().process_frame
	var body: Dictionary = h.http.last(ROUTE_REGISTER).body
	assert_dict(body["parent_consent"] as Dictionary).is_equal({"accepted": true, "terms_version": "2026-11-28"})
	assert_bool(body.has("parent_email")).override_failure_message("empty e-mail is not sent").is_false()


func test_stale_terms_reload_and_ask_for_the_tick_again() -> void:
	var screen: RegisterScreen = await _parent_step()
	(screen.find_child("Consent", true, false) as CheckBox).button_pressed = true
	h.http.reply(ROUTE_REGISTER, 422, AuthHarness.problem(422, "VALIDATION_FAILED",
			{"errors": [{"field": "parent_consent.terms_version", "code": "INVALID"}]}))
	var newer: Dictionary = AuthHarness.fixture("getRegistrationTerms.200")
	newer["terms_version"] = "2026-12-01"
	newer["text"] = "Điều khoản phiên bản 2026-12-01"
	h.http.reply(ROUTE_TERMS, 200, newer)
	var before: int = h.http.count(ROUTE_TERMS)
	(screen.find_child("Create", true, false) as Button).pressed.emit()
	for i: int in 30:
		await get_tree().process_frame
		if h.http.count(ROUTE_TERMS) > before:
			break
	for i: int in 4:
		await get_tree().process_frame
	assert_int(h.http.count(ROUTE_TERMS)).is_greater(before)
	assert_str((screen.find_child("TermsText", true, false) as Label).text).is_equal("Điều khoản phiên bản 2026-12-01")
	assert_bool((screen.find_child("Consent", true, false) as CheckBox).button_pressed).is_false()
	assert_bool((screen.find_child("Create", true, false) as Button).disabled).is_true()
	assert_str((screen.find_child("FieldError", true, false) as Label).text).is_equal(tr("ui.register.error.terms_changed"))
	(screen.find_child("Consent", true, false) as CheckBox).button_pressed = true
	h.http.reply(ROUTE_REGISTER, 201, AuthHarness.fixture("registerStudent.201"))
	(screen.find_child("Create", true, false) as Button).pressed.emit()
	for i: int in 20:
		await get_tree().process_frame
	assert_str(String((h.http.last(ROUTE_REGISTER).body["parent_consent"] as Dictionary)["terms_version"])) \
			.is_equal("2026-12-01")
