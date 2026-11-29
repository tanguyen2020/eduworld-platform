class_name ForgotPasswordScreen
extends Control
## S01e "Quên mật khẩu?" of a self-registered student (F135-AC-18…AC-21; STUDENT_GAME_UX_CORE S01e): a window over the
## S01 form with the one red "✕ Đóng". "Dùng mã khôi phục": username + recovery code + new password twice → the NEW code
## once (RecoveryCodeCard, like S01d) and "Xong" fills the username on S01. "Gửi link cho phụ huynh": username → always
## "Nếu tài khoản có email phụ huynh đã xác nhận, phụ huynh sẽ nhận thư". Every refusal is one general sentence with an
## icon; the code and both passwords are emptied after every submit. Renders ForgotPasswordModel and calls
## RecoveryService (AGENTS R1).

signal closed()

const MODE_RECOVER: StringName = &"recover"
const MODE_PARENT: StringName = &"parent"
const MODE_CODE: StringName = &"code"

var auth: GameAuthService = null
var model: ForgotPasswordModel = ForgotPasswordModel.new()
var mode: StringName = MODE_RECOVER

var _ui: Dictionary = {}
var _recover_page: VBoxContainer = null
var _parent_page: VBoxContainer = null
var _code_page: VBoxContainer = null
var _user: LineEdit = null
var _code: LineEdit = null
var _pw: LineEdit = null
var _pw2: LineEdit = null
var _pw_hint: Label = null
var _intro: Label = null
## Label rows of the recovery form: label above the field, beside it on a compact phone (F125).
var _field_rows: Array[BoxContainer] = []
var _parent_user: LineEdit = null
var _submit_recovery: Button = null
var _submit_parent: Button = null
var _card: RecoveryCodeCard = null
var _done: Button = null
var _message_row: HBoxContainer = null
var _message_icon: TextureRect = null
var _message: Label = null
var _seen_clear: int = 0


func _ready() -> void:
	name = "ForgotPassword"
	set_anchors_preset(Control.PRESET_FULL_RECT)
	mouse_filter = Control.MOUSE_FILTER_STOP
	if auth == null:
		auth = AuthService
	_build()
	model.changed.connect(_render)
	AppState.compact_changed.connect(_on_compact_changed)
	EventBus.locale_changed.connect(_on_locale_changed)
	_render()


func _exit_tree() -> void:
	if AppState.compact_changed.is_connected(_on_compact_changed):
		AppState.compact_changed.disconnect(_on_compact_changed)
	if EventBus.locale_changed.is_connected(_on_locale_changed):
		EventBus.locale_changed.disconnect(_on_locale_changed)
	model.wipe()


func _unhandled_input(event: InputEvent) -> void:
	if visible and event.is_action_pressed("ui_cancel"):
		close()
		get_viewport().set_input_as_handled()


func open(next_mode: StringName = MODE_RECOVER) -> void:
	model.wipe()
	_user.clear()
	_parent_user.clear()
	mode = next_mode if next_mode in [MODE_RECOVER, MODE_PARENT] else MODE_RECOVER
	show()
	_render()


func close() -> void:
	model.wipe()
	if auth != null and auth.recovery != null:
		auth.recovery.forget_code()
	_card.forget()
	hide()
	closed.emit()


## Coroutine: the submit of the open mode (recovery or parent link).
func submit() -> void:
	if auth == null or auth.recovery == null:
		return
	if mode == MODE_RECOVER:
		if not model.can_recover():
			return
		model.busy = true
		_render()
		var result: ApiResult = await auth.recovery.recover(model.username, model.code, model.password())
		model.busy = false
		model.clear_secrets()
		model.show_answer(result, false)
		if result.ok:
			mode = MODE_CODE
			_card.show_code(auth.recovery.recovery_code, auth.recovery.code_redacted)
	elif mode == MODE_PARENT:
		if not model.can_request_link():
			return
		model.busy = true
		_render()
		var sent: ApiResult = await auth.recovery.request_parent_link(model.username)
		model.busy = false
		model.show_answer(sent, true)
	# F137-AC-18: one soft sound with the answer (success / refusal), never without its words.
	if not model.message_key.is_empty():
		EventBus.audio_requested.emit(&"ui_success" if model.message_ok else &"ui_error")
	_render()


## "Xong": back to S01 with the username filled (the student signs in with the new password).
func finish() -> void:
	if mode == MODE_CODE and not _card.acknowledged():
		return
	var user: String = model.username.strip_edges()
	if auth != null and not user.is_empty():
		auth.form.username = LoginFormModel.normalize_username(user)
		auth.form.changed.emit()
	close()


func _build() -> void:
	_ui = UiBuild.window(self, "ui.recovery.title", "lock")
	UiBuild.fit_window(_ui["window"] as Control)
	(_ui["close"] as Button).pressed.connect(close)
	var body: VBoxContainer = _ui["body"] as VBoxContainer
	var scroll: ScrollContainer = ScrollContainer.new()
	scroll.name = "Scroll"
	scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	UiBuild.expand(scroll, true, true)
	body.add_child(scroll)
	var pages: VBoxContainer = UiBuild.vbox(&"FormBox")
	pages.name = "Pages"
	UiBuild.expand(pages)
	scroll.add_child(pages)
	_recover_page = UiBuild.vbox(&"FormBox")
	_recover_page.name = "RecoverPage"
	pages.add_child(_recover_page)
	_intro = UiBuild.label("ui.recovery.recover_intro", &"InstructionLabel")
	_intro.name = "RecoverIntro"
	_recover_page.add_child(_intro)
	# Phone polish: username + code on the left, the new password twice on the right — the whole form and "Đổi mật
	# khẩu" seen at rest on every screen (no field half-hidden under the footer).
	var columns: HBoxContainer = UiBuild.hbox(&"ToolbarBox")
	columns.name = "RecoverColumns"
	_recover_page.add_child(columns)
	var left: VBoxContainer = UiBuild.vbox(&"FormBox")
	left.name = "Left"
	UiBuild.expand(left)
	columns.add_child(left)
	var right: VBoxContainer = UiBuild.vbox(&"FormBox")
	right.name = "Right"
	UiBuild.expand(right)
	columns.add_child(right)
	_user = _field(_label_row(left, "ui.login.username_label", "UserRow"), "RecoveryUsername")
	_user.text_changed.connect(func(t: String) -> void: model.set_username(t))
	_code = _field(_label_row(left, "ui.recovery.code_label", "RecoveryCodeRow"), "RecoveryCodeInput")
	_code.placeholder_text = "ui.recovery.code_placeholder"
	_code.max_length = 20
	_code.text_changed.connect(func(t: String) -> void: model.set_code(t))
	_pw = _field(_label_row(right, "ui.recovery.new_password_label", "NewPasswordRow"), "NewPassword")
	_pw2 = _field(_label_row(right, "ui.register.password_again_label", "NewPasswordAgainRow"), "NewPasswordAgain")
	for e: LineEdit in [_pw, _pw2]:
		e.secret = true
		e.max_length = 128
		e.context_menu_enabled = false
		e.virtual_keyboard_type = LineEdit.KEYBOARD_TYPE_PASSWORD
	_pw.text_changed.connect(func(t: String) -> void: model.set_password(t))
	_pw2.text_changed.connect(func(t: String) -> void: model.set_password_again(t))
	_pw_hint = UiBuild.data_label("", &"MutedLabel")
	_pw_hint.name = "PasswordHint"
	right.add_child(_pw_hint)
	_parent_page = UiBuild.vbox(&"FormBox")
	_parent_page.name = "ParentPage"
	pages.add_child(_parent_page)
	_parent_page.add_child(UiBuild.label("ui.recovery.parent_intro", &"InstructionLabel"))
	_parent_page.add_child(UiBuild.label("ui.login.username_label", &"InstructionLabel"))
	_parent_user = _field(_parent_page, "ParentUsername")
	_parent_user.text_changed.connect(func(t: String) -> void: model.set_username(t))
	_code_page = UiBuild.vbox(&"FormBox")
	_code_page.name = "CodePage"
	pages.add_child(_code_page)
	_code_page.add_child(UiBuild.label("ui.recovery.recovered", &"HeadingLabel"))
	_card = RecoveryCodeCard.new()
	_card.acknowledged_changed.connect(func(_on: bool) -> void: _render())
	_code_page.add_child(_card)
	_message_row = UiBuild.hbox(&"ToolbarBox")
	_message_row.name = "MessageRow"
	_message_icon = UiBuild.icon_rect("alert")
	_message_icon.name = "MessageIcon"
	_message_row.add_child(_message_icon)
	_message = UiBuild.data_label("", &"FeedbackLabel")
	_message.name = "Message"
	UiBuild.expand(_message)
	_message_row.add_child(_message)
	# The answer first (a refusal is read before the form it is about; "sent" is the whole page of the parent link).
	pages.add_child(_message_row)
	pages.move_child(_message_row, 0)
	var footer: HBoxContainer = UiBuild.hbox(&"ToolbarBox")
	footer.name = "Footer"
	body.add_child(footer)
	var spacer: Control = Control.new()
	spacer.mouse_filter = Control.MOUSE_FILTER_IGNORE
	UiBuild.expand(spacer)
	footer.add_child(spacer)
	_submit_recovery = UiBuild.button("ui.recovery.submit", "check")
	_submit_recovery.name = "SubmitRecovery"
	_submit_recovery.pressed.connect(submit)
	footer.add_child(_submit_recovery)
	_submit_parent = UiBuild.button("ui.recovery.send_link", "send")
	_submit_parent.name = "SubmitParentLink"
	_submit_parent.pressed.connect(submit)
	footer.add_child(_submit_parent)
	_done = UiBuild.button("ui.recovery.done", "check")
	_done.name = "Done"
	_done.pressed.connect(finish)
	footer.add_child(_done)
	UiBuild.size_buttons(self)


func _label_row(parent: Container, key: String, row_name: String) -> BoxContainer:
	var row: BoxContainer = UiBuild.label_row(parent, key, row_name)
	_field_rows.append(row)
	return row


func _field(parent: Container, field_name: String) -> LineEdit:
	var e: LineEdit = LineEdit.new()
	e.name = field_name
	e.virtual_keyboard_enabled = true
	e.max_length = 128
	e.custom_minimum_size.y = UiBuild.target()
	UiBuild.expand(e)
	parent.add_child(e)
	return e


func _render() -> void:
	if _recover_page == null:
		return
	if model.clear_count != _seen_clear:
		_seen_clear = model.clear_count
		for e: LineEdit in [_code, _pw, _pw2]:
			e.clear()
	var parent_sent: bool = mode == MODE_PARENT and model.message_ok
	_recover_page.visible = mode == MODE_RECOVER
	_parent_page.visible = mode == MODE_PARENT and not parent_sent
	_code_page.visible = mode == MODE_CODE
	var hint: String = model.password_hint()
	_pw_hint.text = tr(hint) if not hint.is_empty() else ""
	_pw_hint.visible = not hint.is_empty()
	_submit_recovery.visible = mode == MODE_RECOVER
	_submit_recovery.disabled = not model.can_recover()
	_submit_parent.visible = mode == MODE_PARENT and not parent_sent
	_submit_parent.disabled = not model.can_request_link()
	_done.visible = mode == MODE_CODE or parent_sent
	_done.disabled = mode == MODE_CODE and not _card.acknowledged()
	var shown: bool = not model.message_key.is_empty() and mode != MODE_CODE
	_message.text = tr(model.message_key) if shown else ""
	_message_row.visible = shown
	# Phone polish: on a phone a refusal takes the place of the intro (it says what to check), so the form and "Đổi mật
	# khẩu" still fit at rest.
	_intro.visible = not (shown and AppState.compact)
	for row: BoxContainer in _field_rows:
		row.vertical = not AppState.compact
	# A coloured tick (the white "check" of a primary button is not seen on the light window).
	_message_icon.texture = UiBuild.icon("verdict_correct" if model.message_ok else "alert")
	(_ui["close"] as Button).disabled = model.busy


func _on_compact_changed(_on: bool) -> void:
	UiBuild.fit_window(_ui["window"] as Control)
	UiBuild.size_buttons(self)
	_render()


func _on_locale_changed(_locale: String) -> void:
	_render()
