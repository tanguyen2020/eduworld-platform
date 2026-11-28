class_name ForgotPasswordModel
extends RefCounted
## S01e "Quên mật khẩu?" (F135-AC-18…AC-21, STUDENT_GAME_UX_CORE S01e): pure state of the recovery screen (AGENTS R1).
## Recovery: username + recovery code + new password twice → the new code once; parent link: username → always the same
## "Nếu tài khoản có email phụ huynh đã xác nhận…" message. Every refusal is one general sentence; the code and both
## password fields are emptied after every submit (F135-AC-21). The passwords live in PasswordBuffer only.

signal changed()

const KEY_INVALID: String = "ui.recovery.error.invalid"
const KEY_RATE_LIMITED: String = "ui.recovery.error.rate_limited"
const KEY_PARENT_SENT: String = "ui.recovery.parent_link_sent"
const KEY_PASSWORD_MISMATCH: String = "ui.register.hint.password_mismatch"

var username: String = ""
var code: String = ""
## Message key of the last answer ("" = none) and whether it is good news (icon tick) or a refusal (icon alert).
var message_key: String = ""
var message_ok: bool = false
var busy: bool = false
## Incremented when the code / password fields must be emptied (after every submit).
var clear_count: int = 0

var _password: PasswordBuffer = PasswordBuffer.new()
var _password_again: PasswordBuffer = PasswordBuffer.new()


func set_username(value: String) -> void:
	username = value.left(128)
	changed.emit()


func set_code(value: String) -> void:
	code = value.left(20)
	changed.emit()


func set_password(value: String) -> void:
	_password.set_text(value.left(128))
	changed.emit()


func set_password_again(value: String) -> void:
	_password_again.set_text(value.left(128))
	changed.emit()


func password_hint() -> String:
	if _password_again.is_empty() or _password.text() == _password_again.text():
		return ""
	return KEY_PASSWORD_MISMATCH


func can_recover() -> bool:
	return not busy and not username.strip_edges().is_empty() and RecoveryService.normalize_code(code).length() >= 12 \
			and not _password.is_empty() and password_hint().is_empty() and not _password_again.is_empty()


func can_request_link() -> bool:
	return not busy and not username.strip_edges().is_empty()


func password() -> PasswordBuffer:
	return _password


## After every submit (any answer): the code and both password fields are emptied.
func clear_secrets() -> void:
	code = ""
	_password.wipe()
	_password_again.wipe()
	clear_count += 1
	changed.emit()


func show_answer(result: ApiResult, parent_link: bool) -> void:
	message_ok = result.ok
	if parent_link:
		# Always the same sentence for a 202 (and for an unknown name); only a hard failure says otherwise.
		message_ok = result.ok or result.status == 202
		message_key = KEY_PARENT_SENT if message_ok else _refusal_key(result)
	else:
		message_key = "" if result.ok else _refusal_key(result)
	changed.emit()


func wipe() -> void:
	username = ""
	message_key = ""
	message_ok = false
	clear_secrets()


static func _refusal_key(result: ApiResult) -> String:
	match result.code:
		"RECOVERY_INVALID":
			return KEY_INVALID
		"RATE_LIMITED":
			return KEY_RATE_LIMITED
		"VALIDATION_FAILED":
			if result.problem != null:
				for e: Dictionary in result.problem.errors:
					if DataRead.str_of(e, "code") == RegistrationFormModel.SUB_PASSWORD_POLICY:
						return RegistrationFormModel.KEY_PASSWORD_POLICY
			return KEY_INVALID
	if result.status == 429:
		return KEY_RATE_LIMITED
	if result.network_error or result.status >= 500:
		return RegistrationFormModel.KEY_UNAVAILABLE
	return KEY_INVALID


func _to_string() -> String:
	return "ForgotPasswordModel([REDACTED])"
