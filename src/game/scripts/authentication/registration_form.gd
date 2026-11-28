class_name RegistrationFormModel
extends RefCounted
## S01c "Tạo tài khoản" (F135, ADR-0104; STUDENT_GAME_UX_CORE S01c): pure state of the in-game registration (AGENTS R1).
## Steps in order — grade (1–9), date of birth (day / month / year pickers, no typing), account (username + password
## twice), parent (terms, "Tôi là phụ huynh và đồng ý" never ticked in advance, optional parent e-mail) — then the
## recovery code (S01d). There is no field for a real name, a school, a phone or a photo (F135-AC-02).
## Client checks are friendly only (the username shape of the contract, the two passwords alike, a real day not in the
## future): the server checks again and decides everything else (age against grade, names kept for schools, password policy,
## terms version — R5). The passwords live in PasswordBuffer, the date of birth and the parent e-mail only here; `wipe()`
## clears them all (closing the window, after sign-in, F135-AC-37). Nothing here is ever printed.

signal changed()

const STEP_GRADE: StringName = &"grade"
const STEP_BIRTH_DATE: StringName = &"birth_date"
const STEP_ACCOUNT: StringName = &"account"
const STEP_PARENT: StringName = &"parent"
const STEP_CODE: StringName = &"code"
const GRADES: int = 9
## The school years of a grade 1…9 student, with room (the server checks the age against the grade): the year
## pickers offer birth years from this many years ago …
const YEARS_BACK_MAX: int = 16
## … to this many years ago.
const YEARS_BACK_MIN: int = 5
## `StudentSelfRegistration.username` after trimming and lower case (contract pattern of the registration screen).
const USERNAME_PATTERN: String = "^[a-z0-9._-]{3,32}$"
const HINT_USERNAME: String = "ui.register.hint.username"
const HINT_PASSWORD_MISMATCH: String = "ui.register.hint.password_mismatch"
const HINT_BIRTH_DATE: String = "ui.register.hint.birth_date"
const HINT_EMAIL: String = "ui.register.hint.parent_email"
## Problem code → [message key, step to show it on ("" = the current step)].
const CODE_MESSAGES: Dictionary = {
	"USERNAME_TAKEN": ["ui.register.error.username_taken", STEP_ACCOUNT],
	"REGISTRATION_DISABLED": ["ui.register.error.disabled", &""],
	"REGISTRATION_BUSY": ["ui.register.error.busy", &""],
	"RATE_LIMITED": ["ui.register.error.busy", &""],
	"REGISTRATION_LIMIT_REACHED": ["ui.register.error.device_limit", &""],
	"CURFEW_ACTIVE": ["ui.register.error.curfew", &""],
	"IDEMPOTENCY_KEY_REUSED": ["ui.register.error.unavailable", &""],
}
## `errors[].field` of a `422 VALIDATION_FAILED` → [message key, step].
const FIELD_MESSAGES: Dictionary = {
	"grade_level": ["ui.register.error.grade", STEP_GRADE],
	"date_of_birth": ["ui.register.error.birth_date", STEP_BIRTH_DATE],
	"username": ["ui.register.error.username", STEP_ACCOUNT],
	"password": ["ui.register.error.password", STEP_ACCOUNT],
	"parent_consent.accepted": ["ui.register.error.consent", STEP_PARENT],
	"parent_consent.terms_version": ["ui.register.error.terms_changed", STEP_PARENT],
	"parent_email": ["ui.register.error.parent_email", STEP_PARENT],
}
const KEY_PASSWORD_POLICY: String = "ui.register.error.password_policy"
const KEY_UNAVAILABLE: String = "ui.register.error.unavailable"
const KEY_GENERIC: String = "ui.register.error.generic"
const SUB_PASSWORD_POLICY: String = "PASSWORD_POLICY_VIOLATION"

var steps: Array[StringName] = [STEP_GRADE, STEP_BIRTH_DATE, STEP_ACCOUNT, STEP_PARENT]
var step_index: int = 0
var terms: RegistrationTermsModel = RegistrationTermsModel.new()
var grade: int = 0
var birth_day: int = 0
var birth_month: int = 0
var birth_year: int = 0
var username: String = ""
var consent: bool = false
var parent_email: String = ""
## Last refusal: message key, the step it belongs to, `reopen_at` of CURFEW_ACTIVE, `retry_after` of the device limit.
var error_key: String = ""
var error_step: StringName = &""
var reopen_at: String = ""
var retry_after: String = ""
## `422 parent_consent.terms_version`: the screen reloads the terms (the consent box is cleared).
var terms_reload_needed: bool = false
var busy: bool = false
var done: bool = false

var _password: PasswordBuffer = PasswordBuffer.new()
var _password_again: PasswordBuffer = PasswordBuffer.new()
var _username_re: RegEx = RegEx.create_from_string(USERNAME_PATTERN)
var _email_re: RegEx = RegEx.create_from_string("^[^@\\s]+@[^@\\s]+\\.[^@\\s]+$")


func current_step() -> StringName:
	return STEP_CODE if done else steps[step_index]


func step_number() -> int:
	return steps.size() + 1 if done else step_index + 1


## Steps of the progress bar: the four form steps and the recovery code.
func step_count() -> int:
	return steps.size() + 1


func is_last_form_step() -> bool:
	return not done and step_index == steps.size() - 1


func next() -> bool:
	if done or is_last_form_step() or not can_advance():
		return false
	step_index += 1
	_clear_error()
	changed.emit()
	return true


func back() -> bool:
	if done or step_index == 0:
		return false
	step_index -= 1
	_clear_error()
	changed.emit()
	return true


func go_to(step: StringName) -> void:
	var i: int = steps.find(step)
	if i >= 0 and not done:
		step_index = i
		changed.emit()


## The step can be left (friendly checks only; the server decides).
func can_advance() -> bool:
	match current_step():
		STEP_GRADE:
			return grade >= 1 and grade <= GRADES
		STEP_BIRTH_DATE:
			return not date_of_birth().is_empty()
		STEP_ACCOUNT:
			return username_hint().is_empty() and not normalized_username().is_empty() and not _password.is_empty() \
					and password_hint().is_empty() and not _password_again.is_empty()
		STEP_PARENT:
			return consent and email_hint().is_empty() and not terms.terms_version.is_empty()
	return false


func can_submit() -> bool:
	return is_last_form_step() and not busy and can_advance()


# ---------- fields ----------

func set_grade(value: int) -> void:
	grade = value if value >= 1 and value <= GRADES else 0
	_clear_error()
	changed.emit()


func set_birth_date(year: int, month: int, day: int) -> void:
	birth_year = year
	birth_month = month
	birth_day = day
	_clear_error()
	changed.emit()


func set_username(value: String) -> void:
	username = value.left(terms.max_username + 8)
	_clear_error()
	changed.emit()


func set_password(value: String) -> void:
	_password.set_text(value.left(terms.max_password))
	_clear_error()
	changed.emit()


func set_password_again(value: String) -> void:
	_password_again.set_text(value.left(terms.max_password))
	changed.emit()


func set_consent(value: bool) -> void:
	consent = value
	if value:
		terms_reload_needed = false
	changed.emit()


func set_parent_email(value: String) -> void:
	parent_email = value.strip_edges().left(terms.max_email)
	changed.emit()


func password_empty() -> bool:
	return _password.is_empty() and _password_again.is_empty()


## The password for `gameLogin` right after the account exists (the only reader besides the request body).
func password_text() -> String:
	return _password.text()


func normalized_username() -> String:
	return username.strip_edges().to_lower()


func username_hint() -> String:
	var u: String = normalized_username()
	if u.is_empty() or _username_re.search(u) != null:
		return ""
	return HINT_USERNAME


func password_hint() -> String:
	if _password_again.is_empty() or _password.text() == _password_again.text():
		return ""
	return HINT_PASSWORD_MISMATCH


func email_hint() -> String:
	if parent_email.is_empty() or _email_re.search(parent_email) != null:
		return ""
	return HINT_EMAIL


## Birth years the pickers offer (newest first), from the device date.
static func birth_years(today: Dictionary = Time.get_date_dict_from_system()) -> PackedInt32Array:
	var out: PackedInt32Array = []
	var year: int = int(today.get("year", 2026))
	for y: int in range(year - YEARS_BACK_MIN, year - YEARS_BACK_MAX - 1, -1):
		out.append(y)
	return out


static func days_in_month(year: int, month: int) -> int:
	if month == 2:
		var leap: bool = (year % 4 == 0 and year % 100 != 0) or year % 400 == 0
		return 29 if leap else 28
	return 30 if month in [4, 6, 9, 11] else 31


## "YYYY-MM-DD", or "" while incomplete, not a real day or in the future.
func date_of_birth(today: Dictionary = Time.get_date_dict_from_system()) -> String:
	if birth_year <= 0 or birth_month < 1 or birth_month > 12 or birth_day < 1:
		return ""
	if birth_day > days_in_month(birth_year, birth_month):
		return ""
	var iso: String = "%04d-%02d-%02d" % [birth_year, birth_month, birth_day]
	var now: String = "%04d-%02d-%02d" % [int(today.get("year", 0)), int(today.get("month", 0)), int(today.get("day", 0))]
	return iso if iso <= now else ""


func birth_date_hint() -> String:
	if birth_year <= 0 or birth_month <= 0 or birth_day <= 0:
		return ""
	return HINT_BIRTH_DATE if date_of_birth().is_empty() else ""


## `StudentSelfRegistration` body (contract fields only, no real name / school / phone / photo).
func request_body(device_id: String, platform: String, client_version: String) -> Dictionary:
	var body: Dictionary = {
		"username": normalized_username(),
		"password": _password.text(),
		"grade_level": grade,
		"date_of_birth": date_of_birth(),
		"device_id": device_id,
		"platform": platform,
		"client_version": client_version,
		"parent_consent": {"accepted": consent, "terms_version": terms.terms_version},
	}
	if not parent_email.is_empty():
		body["parent_email"] = parent_email
	return body


## A refused `registerStudent`: a friendly message and the step to show it on (F135-AC-07…AC-09, AC-22, AC-23).
func apply_refusal(result: ApiResult) -> void:
	_clear_error()
	var code: String = result.code
	var body: Dictionary = result.body()
	if code == "VALIDATION_FAILED" and result.problem != null and not result.problem.errors.is_empty():
		var first: Dictionary = result.problem.errors[0]
		var field: String = DataRead.str_of(first, "field")
		var spec: Array = FIELD_MESSAGES.get(field, [KEY_GENERIC, &""]) as Array
		error_key = String(spec[0])
		error_step = spec[1] as StringName
		if field in ["password", "new_password"] and DataRead.str_of(first, "code") == SUB_PASSWORD_POLICY:
			error_key = KEY_PASSWORD_POLICY
		if field == "parent_consent.terms_version":
			consent = false
			terms_reload_needed = true
	elif CODE_MESSAGES.has(code):
		var spec2: Array = CODE_MESSAGES[code] as Array
		error_key = String(spec2[0])
		error_step = spec2[1] as StringName
	elif result.network_error or result.status >= 500 or code == "UNAVAILABLE" or code == ApiResult.CODE_NETWORK_ERROR:
		error_key = KEY_UNAVAILABLE
	else:
		error_key = KEY_GENERIC
	reopen_at = DataRead.str_of(body, "reopen_at").left(40)
	retry_after = DataRead.str_of(body, "retry_after").left(40)
	if not String(error_step).is_empty():
		go_to(error_step)
	changed.emit()


## The account exists: show the recovery code step.
func mark_done() -> void:
	done = true
	_clear_error()
	changed.emit()


## Clears every field (the window closes, the student signed in, F135-AC-37).
func wipe() -> void:
	_password.wipe()
	_password_again.wipe()
	grade = 0
	birth_day = 0
	birth_month = 0
	birth_year = 0
	username = ""
	consent = false
	parent_email = ""
	step_index = 0
	done = false
	busy = false
	_clear_error()
	changed.emit()


func _clear_error() -> void:
	error_key = ""
	error_step = &""
	reopen_at = ""
	retry_after = ""


func _to_string() -> String:
	return "RegistrationFormModel([REDACTED])"
