class_name RecoveryCodeCard
extends VBoxContainer
## S01d "Mã khôi phục của em" (F135-AC-16, AC-17; STUDENT_GAME_UX_CORE S01d): the one-time recovery code in groups of 4
## in large type, "Phụ huynh hãy ghi lại hoặc chụp màn hình mã này", the "Chép lại / chụp lại" guidance, "Đọc mã" (reads
## the code character by character; the one read-aloud button of the step) and "Đã ghi lại mã" — ticked before the screen
## goes on; on a phone the whole card fits without scrolling. A replay (no code) shows a
## short note instead. The code lives only in this Label while the card is open (`forget()` clears it): never on disk,
## in a log or in telemetry. Display only (AGENTS R1); styles from the generated Theme (R32).

signal acknowledged_changed(on: bool)

var _code: Label = null
var _redacted: Label = null
var _saved: CheckBox = null
var _read: Button = null
var _hint: Label = null
var _how: Label = null
var _row: HFlowContainer = null
var _value: String = ""


func _init() -> void:
	name = "RecoveryCodeCard"
	theme_type_variation = &"FormBox"
	_hint = UiBuild.label("ui.recovery.code_hint", &"HeadingLabel")
	_hint.name = "CodeHint"
	add_child(_hint)
	# Phone polish: the code with "Đọc mã" + "Đã ghi lại mã" beside it and the how-to hint the full width under them —
	# the whole card seen without scrolling on a phone. "Đọc mã" is the one read-aloud button of the step. A flow: the
	# actions wrap under the code when both do not fit one line (a long translation).
	_row = HFlowContainer.new()
	_row.theme_type_variation = &"AnswerFlow"
	_row.name = "CodeRow"
	add_child(_row)
	var panel: PanelContainer = UiBuild.panel(&"FeedbackCorrectPanel")
	panel.name = "CodePanel"
	_row.add_child(panel)
	_code = UiBuild.data_label("", &"CountdownLabel", false)
	_code.name = "RecoveryCode"
	_code.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	panel.add_child(_code)
	_redacted = UiBuild.label("ui.recovery.code_redacted", &"InfoBannerLabel")
	_redacted.name = "CodeRedacted"
	_redacted.visible = false
	add_child(_redacted)
	var side: VBoxContainer = UiBuild.vbox(&"FieldBox")
	side.name = "CodeActions"
	side.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	UiBuild.expand(side)
	_row.add_child(side)
	var buttons: HFlowContainer = HFlowContainer.new()
	buttons.name = "CodeButtons"
	buttons.theme_type_variation = &"AnswerFlow"
	side.add_child(buttons)
	_read = UiBuild.button("ui.recovery.read_code", "sound_on", &"SecondaryButton")
	_read.name = "ReadCode"
	_read.pressed.connect(_on_read)
	buttons.add_child(_read)
	_saved = CheckBox.new()
	_saved.name = "CodeSaved"
	_saved.text = "ui.recovery.code_saved"
	_saved.toggled.connect(func(on: bool) -> void: acknowledged_changed.emit(on))
	buttons.add_child(_saved)
	_how = UiBuild.label("ui.recovery.code_how_to", &"MutedLabel")
	_how.name = "CodeHowTo"
	add_child(_how)


func _enter_tree() -> void:
	if not AppState.compact_changed.is_connected(_on_compact_changed):
		AppState.compact_changed.connect(_on_compact_changed)


func _exit_tree() -> void:
	if AppState.compact_changed.is_connected(_on_compact_changed):
		AppState.compact_changed.disconnect(_on_compact_changed)


func _on_compact_changed(_on: bool) -> void:
	_fit_type()


## F125 compact: the large code type of a phone (still the largest text of the screen) keeps the actions beside it,
## and the instruction above it takes the field-label type (one line, so the whole card fits at rest).
func _fit_type() -> void:
	_code.theme_type_variation = &"LogoLabel" if AppState.compact else &"CountdownLabel"
	_hint.theme_type_variation = &"InstructionLabel" if AppState.compact else &"HeadingLabel"


## `code` of the answer (contract pattern) or `redacted` (a replay): the code, or the note without it.
func show_code(code: String, redacted: bool) -> void:
	var valid: bool = RegEx.create_from_string(RegistrationService.CODE_PATTERN).search(code) != null
	_value = code if valid and not redacted else ""
	_code.text = _value
	_fit_type()
	(find_child("CodeRow", false, false) as Control).visible = not _value.is_empty()
	_code.visible = not _value.is_empty()
	_redacted.visible = _value.is_empty()
	_read.visible = not _value.is_empty()
	_saved.visible = not _value.is_empty()
	_saved.set_pressed_no_signal(false)
	_how.visible = not _value.is_empty()
	_hint.visible = not _value.is_empty()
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
