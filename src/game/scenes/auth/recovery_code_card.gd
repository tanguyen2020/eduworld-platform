class_name RecoveryCodeCard
extends VBoxContainer
## S01d "Mã khôi phục của em" (F135-AC-16, AC-17; STUDENT_GAME_UX_CORE S01d): the one-time recovery code in groups of 4
## in large type, "Phụ huynh hãy ghi lại hoặc chụp màn hình mã này", the "Chép lại / chụp lại" guidance, "Đọc to" (reads
## the code character by character) and "Đã ghi lại mã" — ticked before the screen goes on. A replay (no code) shows a
## short note instead. The code lives only in this Label while the card is open (`forget()` clears it): never on disk,
## in a log or in telemetry. Display only (AGENTS R1); styles from the generated Theme (R32).

signal acknowledged_changed(on: bool)

var _code: Label = null
var _redacted: Label = null
var _saved: CheckBox = null
var _read: Button = null
var _value: String = ""


func _init() -> void:
	name = "RecoveryCodeCard"
	theme_type_variation = &"FormBox"
	var hint: Label = UiBuild.label("ui.recovery.code_hint", &"HeadingLabel")
	hint.name = "CodeHint"
	add_child(hint)
	# The code and, beside it, "Đọc to" + "Đã ghi lại mã" (all seen without scrolling on a phone).
	var code_row: HBoxContainer = UiBuild.hbox(&"ToolbarBox")
	code_row.name = "CodeRow"
	add_child(code_row)
	var panel: PanelContainer = UiBuild.panel(&"FeedbackCorrectPanel")
	panel.name = "CodePanel"
	code_row.add_child(panel)
	_code = UiBuild.data_label("", &"CountdownLabel", false)
	_code.name = "RecoveryCode"
	_code.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	panel.add_child(_code)
	_redacted = UiBuild.label("ui.recovery.code_redacted", &"InfoBannerLabel")
	_redacted.name = "CodeRedacted"
	_redacted.visible = false
	add_child(_redacted)
	var row: VBoxContainer = UiBuild.vbox(&"FieldBox")
	row.name = "CodeActions"
	row.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	UiBuild.expand(row)
	code_row.add_child(row)
	_read = UiBuild.button("ui.register.read_aloud", "sound_on", &"SecondaryButton")
	_read.name = "ReadCode"
	_read.size_flags_horizontal = Control.SIZE_SHRINK_BEGIN
	_read.pressed.connect(_on_read)
	row.add_child(_read)
	_saved = CheckBox.new()
	_saved.name = "CodeSaved"
	_saved.text = "ui.recovery.code_saved"
	_saved.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_saved.toggled.connect(func(on: bool) -> void: acknowledged_changed.emit(on))
	row.add_child(_saved)
	var how: Label = UiBuild.label("ui.recovery.code_how_to", &"MutedLabel")
	how.name = "CodeHowTo"
	add_child(how)


## `code` of the answer (contract pattern) or `redacted` (a replay): the code, or the note without it.
func show_code(code: String, redacted: bool) -> void:
	var valid: bool = RegEx.create_from_string(RegistrationService.CODE_PATTERN).search(code) != null
	_value = code if valid and not redacted else ""
	_code.text = _value
	# F125 compact: the large code type of a phone (still the largest text of the screen) keeps the tick beside it.
	_code.theme_type_variation = &"LogoLabel" if AppState.compact else &"CountdownLabel"
	_code.get_parent_control().visible = not _value.is_empty()
	_code.visible = not _value.is_empty()
	_redacted.visible = _value.is_empty()
	_read.visible = not _value.is_empty()
	_saved.visible = not _value.is_empty()
	_saved.set_pressed_no_signal(false)
	(find_child("CodeHowTo", false, false) as Control).visible = not _value.is_empty()
	(find_child("CodeHint", false, false) as Control).visible = not _value.is_empty()
	UiBuild.size_buttons(self)


## True when the screen may go on: the code was ticked as noted down (or there is no code to note).
func acknowledged() -> bool:
	return _value.is_empty() or _saved.button_pressed


## Clears the code (the screen goes on or closes).
func forget() -> void:
	_value = ""
	_code.text = ""
	_saved.set_pressed_no_signal(false)
	ReadAloud.stop()


func _on_read() -> void:
	if _value.is_empty():
		return
	var groups: PackedStringArray = []
	for group: String in _value.split("-"):
		var chars: PackedStringArray = []
		for i: int in group.length():
			chars.append(group[i])
		groups.append(" ".join(chars))
	ReadAloud.speak(", ".join(groups))
