class_name NicknameEditorState
extends RefCounted
## Nickname being chosen on the S02 name step or in Cài đặt → "Hồ sơ của em" (F136, ADR-0105, CHARACTER_SYSTEM §5.3).
## Pure state (AGENTS R1): the text in the field, the suggestion chip it came from, a friendly hint and the message of the
## last server refusal. The hints (length after trimming and joining spaces, letters / digits / single spaces, a letter,
## at most MAX_DIGITS digits) only dim "Tiếp" and explain why — there is no word list and no moderation here: the server
## normalises (NFC) and decides every nickname (R5, R15). A chip whose text is untouched sends its
## `nickname_option_id`; any other text is sent as the typed `nickname` — never both (F136-AC-03, AC-06).

signal changed()

## `GameProfileUpdate.nickname` maxLength (specs/openapi, CHARACTER_SYSTEM §5.3).
const MAX_LENGTH: int = 32
## Fallback hint thresholds mirroring CONFIG_DEFAULTS `nickname_min_length` (3) and `nickname_max_digits` (4), used only
## when client-config does not send them (older server); hint only — the server applies its own values (F136-AC-34).
const MIN_LENGTH: int = 3
const MAX_DIGITS: int = 4
const HINT_SHORT: String = "ui.avatar.nickname.hint_short"
const HINT_LONG: String = "ui.avatar.nickname.hint_long"
const HINT_CHARS: String = "ui.avatar.nickname.hint_chars"
const HINT_DIGITS: String = "ui.avatar.nickname.hint_digits"
const HINT_LETTER: String = "ui.avatar.nickname.hint_letter"
## One generic, friendly message per refusal code — never the reason, the matched word or a position (F136-AC-05, R15).
const REFUSAL_KEYS: Dictionary = {
	"NICKNAME_NOT_ALLOWED": "ui.error.NICKNAME_NOT_ALLOWED",
	"VALIDATION_FAILED": "ui.error.NICKNAME_NOT_ALLOWED",
	"NICKNAME_UNAVAILABLE": "ui.avatar.nickname_taken",
	"RATE_LIMITED": "ui.avatar.nickname.rate_limited",
	"NICKNAME_CHANGE_LIMIT": "ui.error.NICKNAME_CHANGE_LIMIT",
}
const KEY_UNAVAILABLE: String = "ui.avatar.nickname.unavailable"
## Codes after which "Gợi ý khác" is lit up (a suggestion always works, F136-AC-14).
const SUGGEST_CODES: PackedStringArray = ["NICKNAME_NOT_ALLOWED", "VALIDATION_FAILED", "NICKNAME_UNAVAILABLE"]
## Vietnamese precomposed letters (lower case; upper case is derived) — the Latin set the server allows besides A–Z.
const VIETNAMESE_LETTERS: String = "àáảãạăằắẳẵặâầấẩẫậèéẻẽẹêềếểễệìíỉĩịòóỏõọôồốổỗộơờớởỡợùúủũụưừứửữựỳýỷỹỵđ"

var text: String = ""
var option_id: String = ""
var option_text: String = ""
## Translation key of the last server refusal ("" = none); cleared when the student types.
var notice_key: String = ""
## True after a refusal a suggestion can fix: the UI makes "Gợi ý khác" the primary button.
var highlight_more: bool = false
## Monotonic time (msec) until which `429 RATE_LIMITED` keeps the button off (0 = not locked).
var locked_until_msec: int = 0

static var _letters: String = ""
## Thresholds in effect: `ClientConfig.nickname_min_length` / `nickname_max_digits`, else the constants above.
static var min_length: int = MIN_LENGTH
static var max_digits: int = MAX_DIGITS


## Takes the hint thresholds of client-config (VersionCheck); a missing field (or no config) keeps the fallback.
static func apply_client_config(cfg: ClientConfig) -> void:
	min_length = cfg.nickname_min_length if cfg != null and cfg.nickname_min_length >= 1 else MIN_LENGTH
	max_digits = cfg.nickname_max_digits if cfg != null and cfg.nickname_max_digits >= 0 else MAX_DIGITS


func set_text(value: String) -> void:
	if value == text:
		return
	text = value
	notice_key = ""
	highlight_more = false
	changed.emit()


## A suggestion chip: its text goes in the field; sent as `nickname_option_id` while the text is untouched.
func choose_option(option: NicknameOption) -> void:
	option_id = option.option_id
	option_text = option.nickname
	text = option.nickname
	notice_key = ""
	highlight_more = false
	changed.emit()


## Drops the chip (expired or taken): the field empties when it still held the chip text.
func drop_option() -> void:
	if uses_option():
		text = ""
	option_id = ""
	option_text = ""
	changed.emit()


func uses_option() -> bool:
	return not option_id.is_empty() and text == option_text


## The text as the server will see it before its NFC step: trimmed, runs of spaces joined.
func normalized() -> String:
	var parts: PackedStringArray = text.strip_edges().split(" ", false)
	return " ".join(parts)


## Visible length (combining marks of a decomposed letter do not count).
func length() -> int:
	var n: int = 0
	var s: String = normalized()
	for i: int in s.length():
		if not _is_combining(s.unicode_at(i)):
			n += 1
	return n


func counter_text() -> String:
	return "%d/%d" % [length(), MAX_LENGTH]


## Friendly hint for the current text ("" = nothing to say). A chip text never has a hint.
func hint_key() -> String:
	var s: String = normalized()
	if s.is_empty() or uses_option():
		return ""
	var digits: int = 0
	var letters: int = 0
	for i: int in s.length():
		var c: int = s.unicode_at(i)
		if c >= 0x30 and c <= 0x39:
			digits += 1
		elif c == 0x20 or _is_combining(c):
			pass
		elif _is_letter(c):
			letters += 1
		else:
			return HINT_CHARS
	if length() < min_length:
		return HINT_SHORT
	if length() > MAX_LENGTH:
		return HINT_LONG
	if letters == 0:
		return HINT_LETTER
	if digits > max_digits:
		return HINT_DIGITS
	return ""


## True when "Tiếp" / "Đổi tên" may be pressed (a chip, or a text without hint, and no rate-limit lock).
func can_submit(now_msec: int) -> bool:
	if locked_until_msec > 0 and now_msec < locked_until_msec:
		return false
	if uses_option():
		return true
	return not normalized().is_empty() and hint_key().is_empty()


## `GameProfileUpdate` body: exactly one of the two nickname fields.
func request_body() -> Dictionary:
	if uses_option():
		return {"nickname_option_id": option_id}
	return {"nickname": normalized()}


## A refused `updateGameProfile`: the message key of its code, the text kept; `429` locks until `Retry-After`.
func apply_refusal(result: ApiResult, now_msec: int) -> void:
	var code: String = result.code
	notice_key = String(REFUSAL_KEYS.get(code, ""))
	if notice_key.is_empty():
		notice_key = KEY_UNAVAILABLE if is_unavailable(result) else L10n.ERROR_PREFIX + code
	highlight_more = code in SUGGEST_CODES or is_unavailable(result)
	if result.status == 429 or code == "RATE_LIMITED":
		locked_until_msec = now_msec + int(ceilf(result.retry_after_sec()) * 1000.0)
	if code == "NICKNAME_UNAVAILABLE" and uses_option():
		drop_option()
	changed.emit()


## Ends an elapsed rate-limit lock; true when the state changed.
func tick(now_msec: int) -> bool:
	if locked_until_msec > 0 and now_msec >= locked_until_msec:
		locked_until_msec = 0
		if notice_key == REFUSAL_KEYS["RATE_LIMITED"]:
			notice_key = ""
		changed.emit()
		return true
	return false


func reset() -> void:
	text = ""
	option_id = ""
	option_text = ""
	notice_key = ""
	highlight_more = false
	locked_until_msec = 0
	changed.emit()


## No answer, a server error or the fail-closed `503` of the moderation: "Chưa kiểm tra được tên lúc này…".
static func is_unavailable(result: ApiResult) -> bool:
	return result.network_error or result.code == ApiResult.CODE_NETWORK_ERROR or result.code == "UNAVAILABLE" \
			or result.status >= 500


static func _is_letter(c: int) -> bool:
	if (c >= 0x41 and c <= 0x5A) or (c >= 0x61 and c <= 0x7A):
		return true
	if _letters.is_empty():
		_letters = VIETNAMESE_LETTERS + VIETNAMESE_LETTERS.to_upper()
	return _letters.contains(char(c))


## Combining diacritics (a decomposed Vietnamese letter typed by some keyboards; the server composes it).
static func _is_combining(c: int) -> bool:
	return (c >= 0x0300 and c <= 0x036F)
