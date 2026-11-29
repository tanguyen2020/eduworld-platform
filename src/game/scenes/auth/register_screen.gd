class_name RegisterScreen
extends Control
## S01c "Tạo tài khoản" + S01d "Mã khôi phục của em" (F135, ADR-0104; STUDENT_GAME_UX_CORE S01c/S01d): a window over the
## S01 form with the one red "✕ Đóng" (back to S01, every field cleared — F135-AC-34), a progress bar "Bước n/5", Mây
## with the instruction of the step and "Đọc to", then one step at a time: the grade (9 large tiles), the date of birth
## (day / month / year pickers), the account (username with "Đừng dùng tên thật của em", password twice with show /
## hide), the parent step (terms as plain text read by the footer "Đọc to" after the instruction, "Tôi là phụ huynh và
## đồng ý" never ticked in advance, optional parent e-mail; two columns so the step fits a phone) and, after `201`, the
## recovery code; "Vào game" then signs in through AuthService.login (the password held in RAM only, wiped right after). Refusals show beside the step, icon + words; `CURFEW_ACTIVE` ends on
## CurfewNotice. Renders RegistrationFormModel and calls RegistrationService (AGENTS R1): no rule, no network here.

signal closed()

const ICON_EYE: Texture2D = preload("res://resources/ui/icons/eye.svg")
const ICON_EYE_OFF: Texture2D = preload("res://resources/ui/icons/eye_off.svg")
## Grade tiles per row (9 tiles: 5 + 4).
const GRADE_COLUMNS: int = 5
const STEP_KEYS: Dictionary = {
	&"grade": "ui.register.step.grade", &"birth_date": "ui.register.step.birth_date",
	&"account": "ui.register.step.account", &"parent": "ui.register.step.parent", &"code": "ui.register.step.code",
}
const VOICE_KEYS: Dictionary = {
	&"grade": "ui.register.voice.grade", &"birth_date": "ui.register.voice.birth_date",
	&"account": "ui.register.voice.account", &"parent": "ui.register.voice.parent", &"code": "ui.register.voice.code",
}

## GameAuthService (the AuthService autoload, or a test instance) — sign-in, the curfew notice, the services.
var auth: GameAuthService = null
var model: RegistrationFormModel = RegistrationFormModel.new()

var _ui: Dictionary = {}
var _pages: Dictionary = {}
var _step_label: Label = null
var _progress: ProgressBar = null
var _instruction: Label = null
var _mascot: Control = null
var _coach: Control = null
var _terms_scroll: ScrollContainer = null
var _grades: Array[Button] = []
var _day: OptionButton = null
var _month: OptionButton = null
var _year: OptionButton = null
var _birth_hint: Label = null
var _username: LineEdit = null
var _username_hint: Label = null
var _password: LineEdit = null
var _password_again: LineEdit = null
var _show_password: Button = null
var _password_hint: Label = null
var _terms_text: Label = null
var _consent: CheckBox = null
var _email: LineEdit = null
var _email_hint: Label = null
var _card: RecoveryCodeCard = null
var _error_row: HBoxContainer = null
var _error: Label = null
var _back: Button = null
var _read_step: Button = null
## Field rows of the account and parent steps: the label above its field, beside it on a compact phone (F125).
var _field_rows: Array[BoxContainer] = []
var _scroll: ScrollContainer = null
var _parent_label: Label = null
var _next: Button = null
var _create: Button = null
var _enter: Button = null


func _ready() -> void:
	name = "Register"
	set_anchors_preset(Control.PRESET_FULL_RECT)
	mouse_filter = Control.MOUSE_FILTER_STOP
	if auth == null:
		auth = AuthService
	_build()
	model.changed.connect(_render)
	EventBus.locale_changed.connect(_on_locale_changed)
	AppState.compact_changed.connect(_on_compact_changed)
	_render()


func _exit_tree() -> void:
	if EventBus.locale_changed.is_connected(_on_locale_changed):
		EventBus.locale_changed.disconnect(_on_locale_changed)
	if AppState.compact_changed.is_connected(_on_compact_changed):
		AppState.compact_changed.disconnect(_on_compact_changed)
	model.wipe()


func _unhandled_input(event: InputEvent) -> void:
	if visible and event.is_action_pressed("ui_cancel"):
		close()
		get_viewport().set_input_as_handled()


## Opens on the first step with the terms of the S01 check (read again when missing).
func open() -> void:
	model.wipe()
	model.terms = auth.registration.terms if auth != null and auth.registration != null else RegistrationTermsModel.new()
	_apply_lengths()
	show()
	_render()
	if model.terms.terms_version.is_empty() and auth != null and auth.registration != null:
		await auth.registration.fetch_terms()
		model.terms = auth.registration.terms
		_apply_lengths()
		_render()


## "✕ Đóng" / Esc: back to S01, every field cleared (F135-AC-34, AC-37).
func close() -> void:
	model.wipe()
	_clear_fields()
	if auth != null and auth.registration != null:
		auth.registration.forget_code()
	_card.forget()
	hide()
	closed.emit()


## Coroutine: "Tạo tài khoản" — `registerStudent`, then the recovery code or the refusal beside its step.
func submit() -> void:
	if not model.can_submit() or auth == null or auth.registration == null:
		return
	model.busy = true
	_render()
	var result: ApiResult = await auth.registration.register(model)
	model.busy = false
	if result.ok:
		model.mark_done()
		_card.show_code(auth.registration.recovery_code, auth.registration.code_redacted)
		EventBus.audio_requested.emit(&"ui_success")
		_render()
		return
	model.apply_refusal(result)
	if result.code == "CURFEW_ACTIVE":
		var reopen: String = model.reopen_at
		close()
		auth.show_curfew_notice(reopen)
		return
	if model.terms_reload_needed:
		await auth.registration.fetch_terms()
		model.terms = auth.registration.terms
		_consent.set_pressed_no_signal(false)
		_terms_text.text = model.terms.text
	_render()


## "Đọc to" of the footer: the instruction of the step; on the parent step the terms follow it.
func read_step() -> void:
	ReadAloud.speak(read_step_text())


## Text of the footer "Đọc to" for the current step (empty on the code step: "Đọc mã" of the card reads it).
func read_step_text() -> String:
	var step: StringName = model.current_step()
	if step == RegistrationFormModel.STEP_CODE:
		return ""
	var text: String = tr(String(VOICE_KEYS.get(step, "")))
	if step == RegistrationFormModel.STEP_PARENT and not model.terms.text.is_empty():
		text += "\n" + model.terms.text
	return text


## "Vào game" (F135-AC-06): `gameLogin` with the username and the password kept in RAM, then everything is wiped.
func enter_game() -> void:
	if not model.done or not _card.acknowledged() or auth == null:
		return
	var user: String = auth.registration.username if not auth.registration.username.is_empty() else model.normalized_username()
	var secret: String = model.password_text()
	_card.forget()
	auth.registration.forget_code()
	model.wipe()
	_clear_fields()
	hide()
	closed.emit()
	auth.login(user, secret)
	secret = ""


# ---------- building ----------

func _build() -> void:
	_ui = UiBuild.window(self, "ui.register.title", "invite")
	UiBuild.fit_window(_ui["window"] as Control)
	(_ui["close"] as Button).pressed.connect(close)
	var body: VBoxContainer = _ui["body"] as VBoxContainer
	var top: HBoxContainer = UiBuild.hbox(&"ToolbarBox")
	top.name = "ProgressRow"
	_step_label = UiBuild.data_label("", &"HeadingLabel", false)
	_step_label.name = "StepLabel"
	top.add_child(_step_label)
	_progress = UiBuild.progress_bar()
	_progress.name = "Progress"
	UiBuild.expand(_progress)
	top.add_child(_progress)
	body.add_child(top)
	var content: HBoxContainer = UiBuild.hbox(&"ToolbarBox")
	content.name = "Content"
	UiBuild.expand(content, true, true)
	body.add_child(content)
	var coach: Dictionary = UiBuild.coach(CloudyMascot.Mood.HAPPY)
	var coach_row: Control = coach["row"] as Control
	coach_row.name = "Coach"
	coach_row.size_flags_stretch_ratio = 0.6
	coach_row.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
	UiBuild.expand(coach_row)
	_mascot = coach["mascot"] as Control
	var bubble: VBoxContainer = coach["bubble_box"] as VBoxContainer
	_instruction = UiBuild.keep_words(UiBuild.label("", &"SpeechBubbleLabel"))
	_instruction.name = "Instruction"
	bubble.add_child(_instruction)
	_coach = coach_row
	content.add_child(coach_row)
	var scroll: ScrollContainer = ScrollContainer.new()
	scroll.name = "Scroll"
	scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	UiBuild.expand(scroll, true, true)
	content.add_child(scroll)
	_scroll = scroll
	scroll.resized.connect(_fit_terms, CONNECT_DEFERRED)
	var pages: VBoxContainer = UiBuild.vbox(&"FormBox")
	pages.name = "Pages"
	UiBuild.expand(pages, true, true)
	scroll.add_child(pages)
	_pages[RegistrationFormModel.STEP_GRADE] = _build_grade(pages)
	_pages[RegistrationFormModel.STEP_BIRTH_DATE] = _build_birth(pages)
	_pages[RegistrationFormModel.STEP_ACCOUNT] = _build_account(pages)
	_pages[RegistrationFormModel.STEP_PARENT] = _build_parent(pages)
	_card = RecoveryCodeCard.new()
	_card.acknowledged_changed.connect(func(_on: bool) -> void: _render())
	pages.add_child(_card)
	_pages[RegistrationFormModel.STEP_CODE] = _card
	_error_row = UiBuild.hbox(&"ToolbarBox")
	_error_row.name = "ErrorRow"
	var icon: TextureRect = UiBuild.icon_rect("alert")
	icon.name = "FieldErrorIcon"
	_error_row.add_child(icon)
	_error = UiBuild.data_label("", &"InlineErrorLabel")
	_error.name = "FieldError"
	UiBuild.expand(_error)
	_error_row.add_child(_error)
	# The refusal first, above the step it is about (seen at rest on a phone too).
	pages.add_child(_error_row)
	pages.move_child(_error_row, 0)
	var footer: HBoxContainer = UiBuild.hbox(&"ToolbarBox")
	footer.name = "Footer"
	body.add_child(footer)
	_back = UiBuild.button("ui.avatar.back", "arrow_left", &"SecondaryButton")
	_back.name = "Back"
	_back.pressed.connect(func() -> void: model.back())
	footer.add_child(_back)
	# The one "Đọc to" of a form step, in the footer so it stays on a phone where Mây and the bubble are hidden: the
	# instruction, and on the parent step the terms after it (no second button beside the terms). The code step has its
	# own "Đọc mã" beside the code instead.
	_read_step = UiBuild.button("ui.register.read_aloud", "sound_on", &"SecondaryButton")
	_read_step.name = "ReadStep"
	_read_step.pressed.connect(read_step)
	footer.add_child(_read_step)
	var spacer: Control = Control.new()
	spacer.mouse_filter = Control.MOUSE_FILTER_IGNORE
	UiBuild.expand(spacer)
	footer.add_child(spacer)
	_next = UiBuild.button("ui.avatar.next", "next_light")
	_next.name = "Next"
	_next.pressed.connect(func() -> void: model.next())
	footer.add_child(_next)
	_create = UiBuild.button("ui.register.create", "check")
	_create.name = "Create"
	_create.pressed.connect(submit)
	footer.add_child(_create)
	_enter = UiBuild.button("ui.register.enter_game", "play_light")
	_enter.name = "EnterGame"
	_enter.pressed.connect(enter_game)
	footer.add_child(_enter)
	UiBuild.size_buttons(self)


func _page(parent: Container, page_name: String) -> VBoxContainer:
	var p: VBoxContainer = UiBuild.vbox(&"FormBox")
	p.name = page_name
	UiBuild.expand(p, true, true)
	parent.add_child(p)
	return p


func _build_grade(parent: Container) -> Control:
	var p: VBoxContainer = _page(parent, "PageGrade")
	p.add_child(UiBuild.label("ui.register.grade_label", &"InstructionLabel"))
	var grid: GridContainer = GridContainer.new()
	grid.name = "GradeGrid"
	grid.columns = GRADE_COLUMNS
	grid.theme_type_variation = &"AnswerGrid"
	p.add_child(grid)
	var group: ButtonGroup = ButtonGroup.new()
	for g: int in range(1, RegistrationFormModel.GRADES + 1):
		var b: Button = UiBuild.chip("", group)
		b.name = "Grade%d" % g
		b.text = tr("ui.register.grade_n").format({"n": g})
		b.auto_translate_mode = Node.AUTO_TRANSLATE_MODE_DISABLED
		b.custom_minimum_size = Vector2(UiBuild.target() * 1.6, UiBuild.target() * 1.2)
		b.pressed.connect(func() -> void: model.set_grade(g))
		grid.add_child(b)
		_grades.append(b)
	return p


func _build_birth(parent: Container) -> Control:
	var p: VBoxContainer = _page(parent, "PageBirth")
	p.add_child(UiBuild.label("ui.register.birth_label", &"InstructionLabel"))
	var row: HFlowContainer = HFlowContainer.new()
	row.name = "BirthRow"
	row.theme_type_variation = &"AnswerFlow"
	p.add_child(row)
	_day = _picker(row, "BirthDay")
	_month = _picker(row, "BirthMonth")
	_year = _picker(row, "BirthYear")
	_fill_birth_pickers()
	for o: OptionButton in [_day, _month, _year]:
		o.item_selected.connect(func(_i: int) -> void: _on_birth_picked())
	_birth_hint = UiBuild.data_label("", &"MutedLabel")
	_birth_hint.name = "BirthHint"
	p.add_child(_birth_hint)
	p.add_child(UiBuild.label("ui.register.birth_private", &"MutedLabel"))
	return p


func _picker(row: Container, picker_name: String) -> OptionButton:
	var o: OptionButton = OptionButton.new()
	o.name = picker_name
	o.auto_translate_mode = Node.AUTO_TRANSLATE_MODE_DISABLED
	o.custom_minimum_size = Vector2(UiBuild.target() * 2.4, UiBuild.target())
	row.add_child(o)
	return o


## Day / month / year items (the item id is the value; id 0 = nothing chosen yet).
func _fill_birth_pickers() -> void:
	var keep: Array[int] = [model.birth_day, model.birth_month, model.birth_year]
	_day.clear()
	_day.add_item(tr("ui.register.day"), 0)
	var days: int = RegistrationFormModel.days_in_month(maxi(model.birth_year, 2000), maxi(model.birth_month, 1)) \
			if model.birth_month > 0 else 31
	for d: int in range(1, days + 1):
		_day.add_item(str(d), d)
	_month.clear()
	_month.add_item(tr("ui.register.month"), 0)
	for m: int in range(1, 13):
		_month.add_item(tr("ui.register.month_n").format({"n": m}), m)
	_year.clear()
	_year.add_item(tr("ui.register.year"), 0)
	for y: int in RegistrationFormModel.birth_years():
		_year.add_item(str(y), y)
	_select_id(_day, keep[0])
	_select_id(_month, keep[1])
	_select_id(_year, keep[2])


static func _select_id(o: OptionButton, id: int) -> void:
	var index: int = o.get_item_index(id)
	o.select(index if index >= 0 else 0)


func _on_birth_picked() -> void:
	var month_before: int = model.birth_month
	var year_before: int = model.birth_year
	model.set_birth_date(_year.get_selected_id(), _month.get_selected_id(), _day.get_selected_id())
	if model.birth_month != month_before or model.birth_year != year_before:
		_fill_birth_pickers()


## Phone polish (F125, STUDENT_GAME_UX_CORE S01c): two columns side by side under `page` on every screen, so a step
## (account, parent) fits the room at rest instead of a tall form whose last field hides under the footer.
func _two_columns(page: Container, box_name: String) -> Array[VBoxContainer]:
	var box: HBoxContainer = UiBuild.hbox(&"ToolbarBox")
	box.name = box_name
	UiBuild.expand(box, true, true)
	page.add_child(box)
	var out: Array[VBoxContainer] = []
	for column_name: String in ["Left", "Right"]:
		var column: VBoxContainer = UiBuild.vbox(&"FormBox")
		column.name = column_name
		UiBuild.expand(column)
		box.add_child(column)
		out.append(column)
	return out


func _label_row(parent: Container, key: String, row_name: String) -> BoxContainer:
	var row: BoxContainer = UiBuild.label_row(parent, key, row_name)
	_field_rows.append(row)
	return row


func _build_account(parent: Container) -> Control:
	var page: VBoxContainer = _page(parent, "PageAccount")
	var columns: Array[VBoxContainer] = _two_columns(page, "AccountColumns")
	var p: VBoxContainer = columns[0]
	_username = _field(_label_row(p, "ui.register.username_label", "UsernameRow"), "Username",
			"ui.register.username_placeholder")
	_username.text_changed.connect(func(t: String) -> void: model.set_username(t))
	_username_hint = UiBuild.data_label("", &"MutedLabel")
	_username_hint.name = "UsernameHint"
	p.add_child(_username_hint)
	var reminder: Label = UiBuild.label("ui.avatar.nickname.no_real_name", &"InstructionLabel")
	reminder.name = "NoRealName"
	p.add_child(reminder)
	p = columns[1]
	var row: HBoxContainer = UiBuild.hbox(&"ToolbarBox")
	row.name = "PasswordRow"
	UiBuild.expand(row)
	_label_row(p, "ui.login.password_label", "PasswordField").add_child(row)
	_password = _field(row, "Password", "")
	_password.secret = true
	_password.virtual_keyboard_type = LineEdit.KEYBOARD_TYPE_PASSWORD
	_password.context_menu_enabled = false
	_password.text_changed.connect(func(t: String) -> void: model.set_password(t))
	_show_password = UiBuild.button("", "", &"IconButton")
	_show_password.name = "ShowPassword"
	_show_password.toggle_mode = true
	_show_password.toggled.connect(_on_show_password)
	row.add_child(_show_password)
	_password_again = _field(_label_row(p, "ui.register.password_again_label", "PasswordAgainRow"), "PasswordAgain", "")
	_password_again.secret = true
	_password_again.virtual_keyboard_type = LineEdit.KEYBOARD_TYPE_PASSWORD
	_password_again.context_menu_enabled = false
	_password_again.text_changed.connect(func(t: String) -> void: model.set_password_again(t))
	_on_show_password(false)
	_password_hint = UiBuild.data_label("", &"MutedLabel")
	_password_hint.name = "PasswordHint"
	p.add_child(_password_hint)
	return page


func _field(parent: Container, field_name: String, placeholder: String) -> LineEdit:
	var e: LineEdit = LineEdit.new()
	e.name = field_name
	e.placeholder_text = placeholder
	e.virtual_keyboard_enabled = true
	e.custom_minimum_size.y = UiBuild.target()
	UiBuild.expand(e)
	parent.add_child(e)
	return e


func _build_parent(parent: Container) -> Control:
	var page: VBoxContainer = _page(parent, "PageParent")
	# Phone polish: the terms (several lines, scrolling inside their box) on the left, the consent box and the optional
	# e-mail on the right — the whole step seen at rest. The footer "Đọc to" reads the instruction then the terms (one
	# read-aloud button per step).
	var columns: Array[VBoxContainer] = _two_columns(page, "ParentColumns")
	var p: VBoxContainer = columns[0]
	_parent_label = UiBuild.label("ui.register.parent_label", &"InstructionLabel")
	_parent_label.resized.connect(_fit_terms, CONNECT_DEFERRED)
	p.add_child(_parent_label)
	var terms_box: PanelContainer = UiBuild.panel(&"InfoBannerPanel")
	terms_box.name = "TermsBox"
	p.add_child(terms_box)
	var terms_scroll: ScrollContainer = ScrollContainer.new()
	terms_scroll.name = "TermsScroll"
	terms_scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	terms_scroll.custom_minimum_size.y = float(UiTokens.SIZE_LAYOUT_120)
	terms_box.add_child(terms_scroll)
	_terms_text = UiBuild.data_label("", &"InfoBannerLabel")
	_terms_text.name = "TermsText"
	UiBuild.expand(_terms_text)
	terms_scroll.add_child(_terms_text)
	_terms_scroll = terms_scroll
	# The consent box first in the right column, beside the terms.
	p = columns[1]
	_consent = CheckBox.new()
	_consent.name = "Consent"
	_consent.text = "ui.register.consent"
	_consent.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_consent.toggled.connect(func(on: bool) -> void: model.set_consent(on))
	p.add_child(_consent)
	_email = _field(_label_row(p, "ui.register.parent_email_label", "EmailRow"), "ParentEmail",
			"ui.register.parent_email_placeholder")
	_email.virtual_keyboard_type = LineEdit.KEYBOARD_TYPE_EMAIL_ADDRESS
	_email.text_changed.connect(func(t: String) -> void: model.set_parent_email(t))
	_email_hint = UiBuild.data_label("", &"MutedLabel")
	_email_hint.name = "ParentEmailHint"
	p.add_child(_email_hint)
	var optional: Label = UiBuild.label("ui.register.parent_email_optional", &"MutedLabel")
	optional.name = "ParentEmailOptional"
	p.add_child(optional)
	return page


## Phone polish: the terms box takes the whole height of the step under its heading (several lines; the rest scrolls
## inside the box) and never more, so the box is wholly seen at rest (an answer row above it takes its share).
func _fit_terms() -> void:
	if _terms_scroll == null or not is_inside_tree():
		return
	var column: VBoxContainer = _parent_label.get_parent() as VBoxContainer
	var frame: StyleBox = (_terms_scroll.get_parent() as Control).get_theme_stylebox(&"panel")
	var margins: float = frame.get_margin(SIDE_TOP) + frame.get_margin(SIDE_BOTTOM) if frame != null else 0.0
	var gap: float = float(column.get_theme_constant(&"separation"))
	# The heading's laid-out height (its minimum is too tall while the page is still hidden and 0 px wide).
	var heading: float = _parent_label.size.y if _parent_label.size.x > 1.0 else _parent_label.get_combined_minimum_size().y
	# One gap under the box too, so it never touches the footer row.
	var room: float = _scroll.size.y - heading - 2.0 * gap - margins
	if _error_row.visible:
		var pages: Container = _error_row.get_parent() as Container
		room -= _error_row.get_combined_minimum_size().y + float(pages.get_theme_constant(&"separation"))
	var floor_px: float = UiBuild.target() * 2.0 if AppState.compact else float(UiTokens.SIZE_LAYOUT_120)
	var height: float = maxf(floor_px, floorf(room))
	if not is_equal_approx(_terms_scroll.custom_minimum_size.y, height):
		_terms_scroll.custom_minimum_size.y = height


func _apply_lengths() -> void:
	_username.max_length = model.terms.max_username
	_password.max_length = model.terms.max_password
	_password_again.max_length = model.terms.max_password
	_email.max_length = model.terms.max_email
	_terms_text.text = model.terms.text


func _clear_fields() -> void:
	for e: LineEdit in [_username, _password, _password_again, _email]:
		e.clear()
	_consent.set_pressed_no_signal(false)
	for b: Button in _grades:
		b.set_pressed_no_signal(false)
	_fill_birth_pickers()


# ---------- render ----------

func _render() -> void:
	if _step_label == null:
		return
	var step: StringName = model.current_step()
	_step_label.text = tr("ui.register.step_of").format({"n": model.step_number(), "total": model.step_count(),
		"name": tr(String(STEP_KEYS.get(step, "")))})
	_progress.value = float(model.step_number()) / float(model.step_count())
	_instruction.text = tr(String(VOICE_KEYS.get(step, "")))
	UiBuild.fit_words(_instruction)
	# F125 compact: Mây and the bubble give their room to the step (the words stay readable with "Đọc to").
	# The parent and code steps are for the parent (terms + consent, the code to note): the full width, no bubble.
	_coach.visible = not AppState.compact and not step in [RegistrationFormModel.STEP_CODE,
			RegistrationFormModel.STEP_PARENT]
	# Phone polish: a label beside its field on a phone; the terms box fills the height of its column.
	for row: BoxContainer in _field_rows:
		row.vertical = not AppState.compact
	_fit_terms.call_deferred()
	for key: StringName in _pages.keys():
		(_pages[key] as Control).visible = key == step
	for i: int in _grades.size():
		_grades[i].set_pressed_no_signal(model.grade == i + 1)
	UiBuild.mark_chips(_grades)
	_set_hint(_birth_hint, model.birth_date_hint())
	_set_hint(_username_hint, model.username_hint())
	_set_hint(_password_hint, model.password_hint())
	_set_hint(_email_hint, model.email_hint())
	_consent.set_pressed_no_signal(model.consent)
	if _terms_text.text != model.terms.text:
		_terms_text.text = model.terms.text
	var message: String = ""
	if not model.error_key.is_empty():
		message = tr(model.error_key)
		if not model.retry_after.is_empty():
			message = message.format({"date": _date_of(model.retry_after)})
	_error.text = message
	var shown: bool = not message.is_empty() and step != RegistrationFormModel.STEP_CODE
	# F137-AC-18: the soft error sound once when a refusal appears (with its icon + words).
	if shown and not _error_row.visible:
		EventBus.audio_requested.emit(&"ui_error")
	_error_row.visible = shown
	var form_step: bool = not model.done
	(_ui["close"] as Button).disabled = model.busy
	_back.visible = form_step and model.step_index > 0
	_back.disabled = model.busy
	_read_step.visible = step != RegistrationFormModel.STEP_CODE
	_next.visible = form_step and not model.is_last_form_step()
	_next.disabled = not model.can_advance()
	_create.visible = model.is_last_form_step()
	_create.disabled = not model.can_submit()
	_create.text = "ui.register.creating" if model.busy else "ui.register.create"
	_enter.visible = model.done
	_enter.disabled = not _card.acknowledged()


static func _set_hint(l: Label, key: String) -> void:
	l.text = l.tr(key) if not key.is_empty() else ""
	l.visible = not key.is_empty()


static func _date_of(iso: String) -> String:
	return LocaleFormat.date(LocaleFormat.from_unix(int(Time.get_unix_time_from_datetime_string(iso))))


func _on_show_password(shown: bool) -> void:
	for e: LineEdit in [_password, _password_again]:
		e.secret = not shown
	var label: String = tr("ui.login.hide_password") if shown else tr("ui.login.show_password")
	_show_password.icon = ICON_EYE_OFF if shown else ICON_EYE
	_show_password.tooltip_text = label
	_show_password.accessibility_name = label


func _on_locale_changed(_locale: String) -> void:
	for i: int in _grades.size():
		_grades[i].text = tr("ui.register.grade_n").format({"n": i + 1})
	_fill_birth_pickers()
	_on_show_password(_show_password.button_pressed)
	_render()


func _on_compact_changed(_on: bool) -> void:
	UiBuild.fit_window(_ui["window"] as Control)
	UiBuild.size_buttons(self)
	_render()
