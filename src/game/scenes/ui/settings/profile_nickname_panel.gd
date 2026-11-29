class_name ProfileNicknamePanel
extends VBoxContainer
## Cài đặt → "Hồ sơ của em" → Nickname (F136-AC-07, AC-24, AC-25; STUDENT_GAME_UX_SOCIAL §10): the current nickname,
## the field (counter to 32, friendly hint with an icon), "Đừng dùng tên thật của em", the suggestion chips + "Gợi ý
## khác" like S02, the changes left this month, "Đổi tên" and the outcome (icon + words). With no change left the field
## and the chips are locked and the line says the day it can change again (a date, never a countdown — R19). Renders
## NicknameChangeModel; no rules, no network here (AGENTS R1). Styles from the generated Theme (R32), touch targets
## from the band density (UiBuild).

var model: NicknameChangeModel = null

var _current: Label = null
var _input: LineEdit = null
var _counter: Label = null
var _hint_row: HBoxContainer = null
var _hint: Label = null
var _changes: Label = null
var _chips: HFlowContainer = null
var _pick: Label = null
var _more: Button = null
var _save: Button = null
var _status_row: HBoxContainer = null
var _status_icon: TextureRect = null
var _status: Label = null


func _ready() -> void:
	_build()
	EventBus.locale_changed.connect(_on_locale_changed)


func _exit_tree() -> void:
	if EventBus.locale_changed.is_connected(_on_locale_changed):
		EventBus.locale_changed.disconnect(_on_locale_changed)
	if model != null and model.profiles != null and model.profiles.suggestions_updated.is_connected(_on_suggestions):
		model.profiles.suggestions_updated.disconnect(_on_suggestions)


func _process(_delta: float) -> void:
	if model != null and model.editor.locked_until_msec > 0:
		model.tick()


## Opens the page: the profile is read again (changes left) and the suggestions when a change is left.
func open() -> void:
	if model == null:
		var services: ServiceLocator = AppState.get_services()
		if services == null or services.profile == null:
			return
		model = NicknameChangeModel.new(services.profile)
		model.changed.connect(_render)
		services.profile.suggestions_updated.connect(_on_suggestions)
	_render()
	await model.open()
	_build_chips()
	_render()


func _build() -> void:
	_current = UiBuild.data_label("", &"HeadingLabel")
	_current.name = "CurrentNickname"
	add_child(_current)
	var row: HBoxContainer = UiBuild.hbox(&"ToolbarBox")
	row.name = "NicknameRow"
	add_child(row)
	_input = LineEdit.new()
	_input.name = "NicknameInput"
	_input.max_length = NicknameEditorState.MAX_LENGTH
	_input.placeholder_text = "ui.avatar.nickname.placeholder"
	_input.virtual_keyboard_enabled = true
	_input.clear_button_enabled = true
	_input.custom_minimum_size.y = UiBuild.target()
	UiBuild.expand(_input)
	_input.text_changed.connect(_on_text_changed)
	row.add_child(_input)
	_counter = UiBuild.data_label("0/32", &"MutedLabel", false)
	_counter.name = "NicknameCounter"
	row.add_child(_counter)
	# "Đổi tên" beside the field: seen at once, also on a phone (F136-AC-25).
	_save = UiBuild.button("ui.profile.nickname.save", "check")
	_save.name = "SaveNickname"
	_save.pressed.connect(_on_save)
	row.add_child(_save)
	_changes = UiBuild.data_label("", &"MutedLabel")
	_changes.name = "ChangesLeft"
	add_child(_changes)
	_hint_row = UiBuild.hbox(&"ToolbarBox")
	_hint_row.name = "HintRow"
	var hint_icon: TextureRect = UiBuild.icon_rect("info")
	hint_icon.name = "NicknameHintIcon"
	_hint_row.add_child(hint_icon)
	_hint = UiBuild.data_label("", &"MutedLabel")
	_hint.name = "NicknameHint"
	UiBuild.expand(_hint)
	_hint_row.add_child(_hint)
	add_child(_hint_row)
	var reminder: Label = UiBuild.label("ui.avatar.nickname.no_real_name", &"InstructionLabel")
	reminder.name = "NoRealName"
	add_child(reminder)
	_pick = UiBuild.label("ui.avatar.nickname.or_pick", &"MutedLabel")
	_pick.name = "OrPick"
	add_child(_pick)
	_chips = HFlowContainer.new()
	_chips.name = "NicknameChoiceChips"
	_chips.theme_type_variation = &"AnswerFlow"
	add_child(_chips)
	var actions: HFlowContainer = HFlowContainer.new()
	actions.name = "Actions"
	actions.theme_type_variation = &"AnswerFlow"
	add_child(actions)
	_more = UiBuild.button("ui.avatar.more_names", "emoji_light_bulb", &"SecondaryButton")
	_more.name = "MoreNames"
	_more.pressed.connect(_on_more)
	actions.add_child(_more)
	_status_row = UiBuild.hbox(&"ToolbarBox")
	_status_row.name = "StatusRow"
	_status_icon = UiBuild.icon_rect("alert")
	_status_icon.name = "NicknameStatusIcon"
	_status_row.add_child(_status_icon)
	_status = UiBuild.data_label("", &"FeedbackLabel")
	_status.name = "NicknameStatus"
	UiBuild.expand(_status)
	_status_row.add_child(_status)
	add_child(_status_row)
	# The outcome of "Đổi tên" right under the field (seen without scrolling).
	move_child(_status_row, _changes.get_index() + 1)
	_render()


func _build_chips() -> void:
	UiBuild.clear(_chips)
	if model == null:
		return
	for option: NicknameOption in model.profiles.suggestions:
		var chip: Button = UiBuild.chip("")
		chip.name = "Chip%d" % _chips.get_child_count()
		chip.text = option.nickname
		chip.auto_translate_mode = Node.AUTO_TRANSLATE_MODE_DISABLED
		chip.set_meta(&"code", option.option_id)
		chip.pressed.connect(model.choose_option.bind(option.option_id))
		_chips.add_child(chip)
	_render()


func _render() -> void:
	if _current == null:
		return
	var ready_state: bool = model != null and model.state == NicknameChangeModel.State.READY
	var locked: bool = model != null and model.locked()
	var nick: String = model.current_nickname() if model != null else ""
	_current.text = tr("ui.profile.nickname.current").format({"nickname": PlayerName.shown(nick)})
	_current.visible = model != null and model.state != NicknameChangeModel.State.LOADING
	var editor: NicknameEditorState = model.editor if model != null else null
	if editor != null and _input.text != editor.text:
		_input.text = editor.text
		_input.caret_column = _input.text.length()
	_input.editable = ready_state and not locked
	_counter.text = editor.counter_text() if editor != null else "0/32"
	var hint: String = editor.hint_key() if editor != null else ""
	_hint.text = tr(hint) if not hint.is_empty() else ""
	_hint_row.visible = not hint.is_empty()
	_chips.visible = not locked and _chips.get_child_count() > 0
	_pick.visible = _chips.visible
	_more.visible = not locked
	_more.theme_type_variation = &"" if editor != null and editor.highlight_more else &"SecondaryButton"
	for b: Node in _chips.get_children():
		(b as Button).set_pressed_no_signal(editor != null and editor.uses_option()
				and String(b.get_meta(&"code", "")) == editor.option_id)
	UiBuild.mark_chips(_chips.get_children())
	_save.disabled = model == null or not model.can_save()
	if model == null:
		_changes.text = ""
	elif locked:
		_changes.text = tr("ui.profile.nickname.locked_until").format({"date": model.available_date_text()})
	elif model.changes_left() >= 0:
		_changes.text = tr("ui.profile.nickname.changes_left").format({"n": model.changes_left()})
	else:
		_changes.text = ""
	_changes.visible = not _changes.text.is_empty()
	var status_key: String = model.status_key if model != null else ""
	if model != null and model.state == NicknameChangeModel.State.ERROR:
		status_key = L10n.ERROR_PREFIX + model.error_code
		_status.text = L10n.error_text(model.error_code)
	elif model != null and model.state == NicknameChangeModel.State.LOADING:
		_status.text = tr("ui.profile.nickname.loading")
		status_key = ""
	else:
		_status.text = tr(status_key) if not status_key.is_empty() else ""
	_status_row.visible = not _status.text.is_empty()
	var good: bool = status_key == NicknameChangeModel.KEY_SAVED
	_status_icon.texture = UiBuild.icon("check" if good else "alert")
	_status_icon.visible = not status_key.is_empty()
	UiBuild.size_buttons(self)


func _on_text_changed(text: String) -> void:
	if model != null:
		model.set_text(text)


func _on_more() -> void:
	if model != null:
		await model.refresh_suggestions()


func _on_save() -> void:
	if model != null:
		await model.save()
		_build_chips()


func _on_suggestions(_count: int) -> void:
	_build_chips()


func _on_locale_changed(_locale: String) -> void:
	_render()
