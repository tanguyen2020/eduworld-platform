class_name NicknameChangeModel
extends RefCounted
## Cài đặt → "Hồ sơ của em" → Nickname (F136 US2, F136-AC-07, AC-08; CHARACTER_SYSTEM §5.3). Pure flow state the
## ProfileNicknamePanel renders (AGENTS R1): reads `getGameProfile` (current nickname, `nickname_changes_left`,
## `nickname_change_available_at`), the suggestions when a change is left, and saves with `updateGameProfile` (typed text
## or a chip, NicknameEditorState) before reading the profile again (the changes left come from `getGameProfile` only).
## The server decides the monthly limit (`409 NICKNAME_CHANGE_LIMIT`) and moderates the text; nothing is retried here.

signal changed()

enum State { IDLE, LOADING, READY, SAVING, ERROR }

const KEY_SAVED: String = "ui.profile.nickname.saved"
const CODE_CHANGE_LIMIT: String = "NICKNAME_CHANGE_LIMIT"

var profiles: ProfileService = null
var editor: NicknameEditorState = NicknameEditorState.new()
var state: State = State.IDLE
## Translation key of the last outcome ("ui.profile.nickname.saved" or a refusal message).
var status_key: String = ""
var error_code: String = ""
var now_msec: Callable = func() -> int: return Time.get_ticks_msec()


func _init(profile_service: ProfileService) -> void:
	profiles = profile_service


## Coroutine: the profile (always read again: another device may have changed it) and the suggestions if not locked.
func open() -> bool:
	if profiles == null or state == State.LOADING or state == State.SAVING:
		return false
	_set_state(State.LOADING)
	status_key = ""
	editor.reset()
	var result: ApiResult = await profiles.fetch_profile()
	if not result.ok:
		error_code = result.code
		_set_state(State.ERROR)
		return false
	if not locked():
		await profiles.suggest_nicknames()
	_set_state(State.READY)
	return true


func current_nickname() -> String:
	return profiles.profile.nickname if profiles != null and profiles.profile != null else ""


## -1 when the server did not say (an older server): the client never locks then.
func changes_left() -> int:
	return profiles.profile.nickname_changes_left if profiles != null and profiles.profile != null else -1


func locked() -> bool:
	return profiles != null and profiles.profile != null and profiles.profile.nickname_locked()


## Day the nickname can change again, in the locale ("" when unknown) — a date, never a countdown (R19).
func available_date_text() -> String:
	var at: String = profiles.profile.nickname_change_available_at if profiles != null and profiles.profile != null else ""
	if at.is_empty():
		return ""
	return LocaleFormat.date(LocaleFormat.from_unix(int(Time.get_unix_time_from_datetime_string(at))))


func can_save() -> bool:
	return state == State.READY and not locked() and editor.can_submit(int(now_msec.call())) \
			and editor.normalized() != current_nickname()


func set_text(text: String) -> void:
	editor.set_text(text)
	status_key = ""
	changed.emit()


func choose_option(option_id: String) -> void:
	for option: NicknameOption in profiles.suggestions:
		if option.option_id == option_id:
			editor.choose_option(option)
			status_key = ""
			changed.emit()
			return


## Coroutine: "Gợi ý khác".
func refresh_suggestions() -> void:
	var result: ApiResult = await profiles.suggest_nicknames()
	if result.ok:
		editor.drop_option()
	changed.emit()


func tick() -> void:
	if editor.tick(int(now_msec.call())):
		changed.emit()


## Coroutine: saves, then reads the profile again (changes left, lock date). True on success.
func save() -> bool:
	if not can_save():
		return false
	_set_state(State.SAVING)
	var result: ApiResult = await profiles.update_nickname(editor.request_body())
	if result.ok:
		editor.reset()
		await profiles.fetch_profile()
		status_key = KEY_SAVED
		_set_state(State.READY)
		return true
	editor.apply_refusal(result, int(now_msec.call()))
	status_key = editor.notice_key
	if result.code == CODE_CHANGE_LIMIT:
		await profiles.fetch_profile()
	_set_state(State.READY)
	return false


func _set_state(next: State) -> void:
	state = next
	changed.emit()
