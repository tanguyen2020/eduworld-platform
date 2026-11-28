extends GdUnitTestSuite
## F135-AC-01, AC-03, AC-06, AC-07…AC-09, AC-17, AC-22…AC-24 (client part) — T014 (ACCOUNT_PROVISIONING §3.5, ADR-0104):
## RegistrationService reads `getRegistrationTerms` (public; `enabled = false` or a failure hides "Tạo tài khoản") and
## sends `registerStudent` (public, no token, no `X-Tenant-Id`) with exactly the fields of `StudentSelfRegistration` — no
## real name, school, phone or photo — and one UUIDv7 `Idempotency-Key` kept while the body is the same (503 / no answer
## → the same key; a changed body → a new key). Refusal codes map to friendly messages; a replay
## (`recovery_code_redacted`) has no code. The password lives in a PasswordBuffer only.

const ROUTE_TERMS: String = "GET /auth/game/registration-terms"
const ROUTE_REGISTER: String = "POST /auth/game/register"

var h: AuthHarness = null
var service: RegistrationService = null


func before_test() -> void:
	h = AuthHarness.create()
	service = RegistrationService.new(h.api, AuthHarness.DEVICE_ID, "android", AuthHarness.VERSION)


func after_test() -> void:
	h.dispose()


func _terms(enabled: bool = true) -> Dictionary:
	var body: Dictionary = AuthHarness.fixture("getRegistrationTerms.200")
	body["enabled"] = enabled
	return body


func _form() -> RegistrationFormModel:
	var f: RegistrationFormModel = RegistrationFormModel.new()
	f.terms = RegistrationTermsModel.from_dict(_terms())
	f.set_grade(4)
	f.set_birth_date(2017, 3, 1)
	f.set_username("  Lan.Choi ")
	f.set_password("Mat-khau-cua-Lan-2026")
	f.set_password_again("Mat-khau-cua-Lan-2026")
	f.set_consent(true)
	return f


func test_terms_enabled_disabled_and_failure() -> void:
	h.http.reply(ROUTE_TERMS, 200, _terms())
	var ok: ApiResult = await service.fetch_terms()
	assert_bool(ok.ok).is_true()
	assert_bool(service.terms.enabled).is_true()
	assert_str(service.terms.terms_version).is_equal("2026-11-28")
	assert_int(service.terms.max_username).is_equal(32)
	var rec: FakeHttp.Recorded = h.http.last(ROUTE_TERMS)
	assert_bool(rec.headers.has("authorization")).is_false()
	assert_bool(rec.headers.has("x-tenant-id")).is_false()
	h.http.reply(ROUTE_TERMS, 200, _terms(false))
	await service.fetch_terms()
	assert_bool(service.terms.enabled).is_false()
	h.http.reply(ROUTE_TERMS, 503, AuthHarness.problem(503, "UNAVAILABLE"))
	await service.fetch_terms()
	assert_bool(service.terms.enabled).override_failure_message("a failure hides the button").is_false()
	h.http.fail(ROUTE_TERMS)
	await service.fetch_terms()
	assert_bool(service.terms.enabled).is_false()


## F135-AC-02, AC-03: exactly the contract fields, public, with an Idempotency-Key (UUIDv7).
func test_register_sends_only_the_contract_fields() -> void:
	var f: RegistrationFormModel = _form()
	f.set_parent_email("me.cua.lan@example.invalid")
	h.http.reply(ROUTE_REGISTER, 201, AuthHarness.fixture("registerStudent.201"))
	var result: ApiResult = await service.register(f)
	assert_bool(result.ok).is_true()
	var rec: FakeHttp.Recorded = h.http.last(ROUTE_REGISTER)
	assert_array(rec.body.keys()).contains_exactly_in_any_order(["username", "password", "grade_level", "date_of_birth",
		"device_id", "platform", "client_version", "parent_consent", "parent_email"])
	assert_str(String(rec.body["username"])).is_equal("lan.choi")
	assert_str(String(rec.body["password"])).is_equal("Mat-khau-cua-Lan-2026")
	assert_int(int(rec.body["grade_level"])).is_equal(4)
	assert_str(String(rec.body["date_of_birth"])).is_equal("2017-03-01")
	assert_str(String(rec.body["device_id"])).is_equal(AuthHarness.DEVICE_ID)
	assert_str(String(rec.body["platform"])).is_equal("android")
	assert_dict(rec.body["parent_consent"] as Dictionary).is_equal({"accepted": true, "terms_version": "2026-11-28"})
	assert_str(String(rec.body["parent_email"])).is_equal("me.cua.lan@example.invalid")
	assert_bool(rec.headers.has("authorization")).is_false()
	assert_bool(rec.headers.has("x-tenant-id")).is_false()
	assert_bool(Uuid.is_v7(String(rec.headers.get("idempotency-key", "")))).is_true()
	assert_str(service.recovery_code).is_equal("ABCD-EFGH-JKMN")
	assert_bool(service.code_redacted).is_false()
	# No e-mail typed → no field.
	var g: RegistrationFormModel = _form()
	h.http.reply(ROUTE_REGISTER, 201, AuthHarness.fixture("registerStudent.201"))
	await service.register(g)
	assert_bool(h.http.last(ROUTE_REGISTER).body.has("parent_email")).is_false()


## F135-AC-05, AC-24: 503 / no answer → the same key (ApiClient retries, then a manual retry); a changed body → new key.
func test_idempotency_key_is_kept_while_the_body_is_the_same() -> void:
	var f: RegistrationFormModel = _form()
	h.http.reply(ROUTE_REGISTER, 503, AuthHarness.problem(503, "UNAVAILABLE"))
	h.http.reply(ROUTE_REGISTER, 503, AuthHarness.problem(503, "UNAVAILABLE"))
	h.http.reply(ROUTE_REGISTER, 503, AuthHarness.problem(503, "UNAVAILABLE"))
	h.http.reply(ROUTE_REGISTER, 503, AuthHarness.problem(503, "UNAVAILABLE"))
	var first: ApiResult = await service.register(f)
	assert_bool(first.ok).is_false()
	var keys: Dictionary = {}
	for rec: FakeHttp.Recorded in h.http.find(ROUTE_REGISTER):
		keys[String(rec.headers.get("idempotency-key", ""))] = true
	assert_int(keys.size()).is_equal(1)
	h.http.reply(ROUTE_REGISTER, 201, AuthHarness.fixture("registerStudent.201"))
	assert_bool((await service.register(f)).ok).is_true()
	for rec: FakeHttp.Recorded in h.http.find(ROUTE_REGISTER):
		keys[String(rec.headers.get("idempotency-key", ""))] = true
	assert_int(keys.size()).override_failure_message("manual retry keeps the key").is_equal(1)
	f.set_username("lan.choi2")
	h.http.reply(ROUTE_REGISTER, 201, AuthHarness.fixture("registerStudent.201"))
	await service.register(f)
	keys[String(h.http.last(ROUTE_REGISTER).headers.get("idempotency-key", ""))] = true
	assert_int(keys.size()).override_failure_message("a new body has a new key").is_equal(2)


## F135-AC-17: a replay has no code (`recovery_code_redacted = true`).
func test_replay_has_no_recovery_code() -> void:
	var body: Dictionary = AuthHarness.fixture("registerStudent.201")
	body.erase("recovery_code")
	body["recovery_code_redacted"] = true
	h.http.reply(ROUTE_REGISTER, 201, body, {"Idempotent-Replayed": "true"})
	assert_bool((await service.register(_form())).ok).is_true()
	assert_str(service.recovery_code).is_empty()
	assert_bool(service.code_redacted).is_true()


## F135-AC-07…AC-09, AC-22, AC-23: each refusal → a friendly message (and the step it belongs to).
func test_refusals_map_to_friendly_messages_and_steps() -> void:
	var f: RegistrationFormModel = _form()
	var cases: Array = [
		[409, "USERNAME_TAKEN", {}, "ui.register.error.username_taken", RegistrationFormModel.STEP_ACCOUNT],
		[403, "REGISTRATION_DISABLED", {}, "ui.register.error.disabled", ""],
		[429, "REGISTRATION_BUSY", {}, "ui.register.error.busy", ""],
		[429, "REGISTRATION_LIMIT_REACHED", {"retry_after": "2026-11-29T17:00:00Z"}, "ui.register.error.device_limit", ""],
		[422, "VALIDATION_FAILED", {"errors": [{"field": "date_of_birth", "code": "INVALID"}]},
			"ui.register.error.birth_date", RegistrationFormModel.STEP_BIRTH_DATE],
		[422, "VALIDATION_FAILED", {"errors": [{"field": "password", "code": "PASSWORD_POLICY_VIOLATION"}]},
			"ui.register.error.password_policy", RegistrationFormModel.STEP_ACCOUNT],
		[422, "VALIDATION_FAILED", {"errors": [{"field": "username", "code": "INVALID"}]},
			"ui.register.error.username", RegistrationFormModel.STEP_ACCOUNT],
		[422, "VALIDATION_FAILED", {"errors": [{"field": "parent_email", "code": "INVALID"}]},
			"ui.register.error.parent_email", RegistrationFormModel.STEP_PARENT],
		[422, "VALIDATION_FAILED", {"errors": [{"field": "parent_consent.terms_version", "code": "INVALID"}]},
			"ui.register.error.terms_changed", RegistrationFormModel.STEP_PARENT],
		[503, "UNAVAILABLE", {}, "ui.register.error.unavailable", ""],
	]
	for c: Array in cases:
		var p: Dictionary = AuthHarness.problem(int(c[0]), String(c[1]), c[2] as Dictionary)
		var r: ApiResult = ApiResult.failure(String(c[1]))
		r.status = int(c[0])
		r.data = p
		r.problem = ApiProblem.from_dict(p)
		f.apply_refusal(r)
		assert_str(f.error_key).override_failure_message(String(c[1])).is_equal(String(c[3]))
		assert_str(String(f.error_step)).override_failure_message(String(c[3])).is_equal(String(c[4]))
		assert_str(tr(f.error_key)).override_failure_message(f.error_key).is_not_equal(f.error_key)
	# Stale terms: the consent box is cleared (the parent reads and ticks again).
	assert_bool(f.consent).is_false()
	assert_bool(f.terms_reload_needed).is_true()


## F135-AC-37: the password and the code never reach a log line or the string form of the models.
func test_secrets_are_never_printed() -> void:
	var f: RegistrationFormModel = _form()
	assert_bool(str(f).contains("Mat-khau")).is_false()
	h.http.reply(ROUTE_REGISTER, 201, AuthHarness.fixture("registerStudent.201"))
	await service.register(f)
	assert_bool(str(service).contains("ABCD")).is_false()
	f.wipe()
	assert_bool(f.password_empty()).is_true()
	assert_str(f.date_of_birth()).is_empty()
	assert_str(f.parent_email).is_empty()
	service.forget_code()
	assert_str(service.recovery_code).is_empty()
