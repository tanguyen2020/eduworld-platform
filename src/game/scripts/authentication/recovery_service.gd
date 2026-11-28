class_name RecoveryService
extends RefCounted
## "Quên mật khẩu?" of a self-registered student (F135 US3, ADR-0104; STUDENT_GAME_UX_CORE S01e). Public routes of
## module identity through ApiClient (no token, no `X-Tenant-Id`, the body never logged — R14):
## - `recoverStudentPassword` (username + recovery code + new password) with one UUIDv7 `Idempotency-Key` kept while
##   the body is the same; `200` keeps the NEW one-time code in RAM only (`recovery_code`, empty on a replay);
##   `401 RECOVERY_INVALID`, `422` and `429` are mapped by the screen to one general sentence each (F135-AC-19, AC-21).
## - `requestParentPasswordReset` (username) — the server always answers `202`, the screen always says the same.

const PATH_RECOVER: String = "/auth/game/password:recover"
const PATH_PARENT_LINK: String = "/auth/game/password:parent-link"
const CODE_KEY_REUSED: String = "IDEMPOTENCY_KEY_REUSED"

var api: RestApiClient = null
var device_id: String = ""
var recovery_code: String = ""
var code_redacted: bool = false

var _key: String = ""
var _fingerprint: String = ""


func _init(rest: RestApiClient = null, install_id: String = "") -> void:
	api = rest
	device_id = install_id


## The code as the student typed it, in the contract form `XXXX-XXXX-XXXX` (case, spaces and dashes ignored).
static func normalize_code(value: String) -> String:
	var raw: String = value.to_upper().replace(" ", "").replace("-", "")
	if raw.length() != 12:
		return value.strip_edges().to_upper()
	return "%s-%s-%s" % [raw.substr(0, 4), raw.substr(4, 4), raw.substr(8, 4)]


## Coroutine: `recoverStudentPassword`. `new_password` is read once into the body; the caller wipes it after.
func recover(username: String, code: String, new_password: PasswordBuffer) -> ApiResult:
	if api == null:
		return ApiResult.failure(ApiResult.CODE_NETWORK_ERROR)
	var body: Dictionary = {"username": username.strip_edges(), "recovery_code": normalize_code(code),
		"new_password": new_password.text(), "device_id": device_id}
	var fingerprint: String = JSON.stringify(body).sha256_text()
	if fingerprint != _fingerprint or _key.is_empty():
		_fingerprint = fingerprint
		_key = Uuid.v7()
	var req: ApiRequest = ApiRequest.make_post(PATH_RECOVER, body).as_public()
	req.idempotency_key = _key
	req.max_rate_limit_retries = 0
	var result: ApiResult = await api.send(req)
	req.body = null
	body.clear()
	if result.ok:
		var data: Dictionary = result.body()
		var fresh: String = DataRead.str_of(data, "recovery_code")
		code_redacted = DataRead.bool_of(data, "recovery_code_redacted") \
				or RegEx.create_from_string(RegistrationService.CODE_PATTERN).search(fresh) == null
		recovery_code = "" if code_redacted else fresh
		_key = ""
		_fingerprint = ""
	elif result.code == CODE_KEY_REUSED:
		_key = ""
	return result


## Coroutine: `requestParentPasswordReset` — always `202` with the same message (no hint whether a letter goes out).
func request_parent_link(username: String) -> ApiResult:
	if api == null:
		return ApiResult.failure(ApiResult.CODE_NETWORK_ERROR)
	var req: ApiRequest = ApiRequest.make_post(PATH_PARENT_LINK, {"username": username.strip_edges(), "device_id": device_id})
	req = req.as_public()
	req.max_rate_limit_retries = 0
	return await api.send(req)


func forget_code() -> void:
	recovery_code = ""
	code_redacted = false


func _to_string() -> String:
	return "RecoveryService([REDACTED])"
