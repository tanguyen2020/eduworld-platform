class_name RegistrationService
extends RefCounted
## Self-registration in the game (F135, ADR-0104, ACCOUNT_PROVISIONING §3.5). Public routes of module identity through
## ApiClient (no token, no `X-Tenant-Id`, the body never logged — R14):
## - `getRegistrationTerms` → RegistrationTermsModel (switch + parent-step terms); any failure = `enabled = false`.
## - `registerStudent` with the body of RegistrationFormModel and one UUIDv7 `Idempotency-Key` kept while the body is
##   the same (ApiClient retries `503` / no answer with it; a manual retry reuses it; a changed body gets a new one —
##   F135-AC-05, AC-24). `201` keeps the one-time recovery code in RAM only (`recovery_code`, empty on a replay with
##   `recovery_code_redacted = true`); it never returns tokens — the screen then calls `gameLogin` (one sign-in path, R30).
## The body (with the password) is dropped right after the request. Nothing here is ever printed.

const PATH_TERMS: String = "/auth/game/registration-terms"
const PATH_REGISTER: String = "/auth/game/register"
## `StudentSelfRegistration.platform` (contract enum).
const PLATFORMS: PackedStringArray = ["android", "ios", "web", "macos", "linux"]
const CODE_PATTERN: String = "^[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}$"
const CODE_KEY_REUSED: String = "IDEMPOTENCY_KEY_REUSED"

var api: RestApiClient = null
var device_id: String = ""
var platform: String = ""
var client_version: String = ""
var terms: RegistrationTermsModel = RegistrationTermsModel.new()
## One-time recovery code of the last `201` (RAM only) and whether the answer was a replay without it.
var recovery_code: String = ""
var code_redacted: bool = false
var username: String = ""

var _key: String = ""
var _fingerprint: String = ""


func _init(rest: RestApiClient = null, install_id: String = "", client_platform: String = "", version: String = "") -> void:
	api = rest
	device_id = install_id
	platform = client_platform
	client_version = version


## Coroutine: `getRegistrationTerms` in the UI language; a failure keeps `enabled = false`.
func fetch_terms() -> ApiResult:
	if api == null:
		terms = RegistrationTermsModel.new()
		return ApiResult.failure(ApiResult.CODE_NETWORK_ERROR)
	var req: ApiRequest = ApiRequest.make_get(PATH_TERMS).as_public()
	req.max_rate_limit_retries = 0
	var result: ApiResult = await api.send(req)
	terms = RegistrationTermsModel.from_dict(result.data) if result.ok else RegistrationTermsModel.new()
	return result


## Coroutine: `registerStudent`. The form keeps its fields on failure; the screen maps the refusal.
func register(form: RegistrationFormModel) -> ApiResult:
	if api == null:
		return ApiResult.failure(ApiResult.CODE_NETWORK_ERROR)
	var body: Dictionary = form.request_body(device_id, contract_platform(), client_version)
	var fingerprint: String = JSON.stringify(body).sha256_text()
	if fingerprint != _fingerprint or _key.is_empty():
		_fingerprint = fingerprint
		_key = Uuid.v7()
	var req: ApiRequest = ApiRequest.make_post(PATH_REGISTER, body).as_public()
	req.idempotency_key = _key
	req.max_rate_limit_retries = 0
	var result: ApiResult = await api.send(req)
	req.body = null
	body.clear()
	if result.ok:
		var data: Dictionary = result.body()
		var code: String = DataRead.str_of(data, "recovery_code")
		code_redacted = DataRead.bool_of(data, "recovery_code_redacted") or RegEx.create_from_string(CODE_PATTERN).search(code) == null
		recovery_code = "" if code_redacted else code
		username = DataRead.str_of(data, "username", form.normalized_username()).left(32)
		_key = ""
		_fingerprint = ""
	elif result.code == CODE_KEY_REUSED:
		_key = ""
	return result


## The contract value of this device: the release platforms are Web, Android and iOS (ADR-0101); a desktop dev build
## (Windows editor) reports the generic desktop value.
func contract_platform() -> String:
	return platform if platform in PLATFORMS else "linux"


func forget_code() -> void:
	recovery_code = ""
	code_redacted = false


func _to_string() -> String:
	return "RegistrationService([REDACTED])"
