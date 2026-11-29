class_name ChatSheet
extends Control
## Modal sheet of the chat panel (F119 US3/US4): the message menu, the report dialog, "Ai đã xem", the forward
## targets, the players of a match / party and the recall confirmation. F114 style like PartyDialog: nested scrim, a
## tier 1 `FormCard` frame, a blue `WindowTitleBar` (yellow `ConfirmTitleBar` for a confirmation), a body that scrolls
## when it does not fit a phone in landscape, and footer buttons with an icon beside their label. The safe choice
## ("Đóng" / "Hủy") is focused; `Esc` / Back = that choice. Red only for leaving / ending (never used here). UI only:
## the owner acts on `chosen(action)`.

signal chosen(action: StringName)

const CANCEL: StringName = &"cancel"
## Largest share of the view the sheet may take (it never covers the whole screen).
const MAX_HEIGHT_SHARE: float = 0.92
const MAX_WIDTH_SHARE: float = 0.9

var _window: PanelContainer = null
var _bar: PanelContainer = null
var _title: Label = null
var _scroll: ScrollContainer = null
var _body: VBoxContainer = null
var _footer: HFlowContainer = null
var _safe: Button = null
## The control last scrolled into view by `reveal` (the student moved on from the sheet at rest).
var _revealed: Control = null


func _init() -> void:
	name = "ChatSheet"
	# Covers the whole view whatever the size of its host (the chat dock is a small part of a screen).
	top_level = true
	mouse_filter = Control.MOUSE_FILTER_STOP
	visible = false
	_build()


## Clears and opens the sheet with `title` (already translated or a key); `confirm` picks the yellow title bar.
func open_sheet(title: String, confirm: bool = false) -> VBoxContainer:
	UiBuild.clear(_body)
	UiBuild.clear(_footer)
	_safe = null
	_revealed = null
	_title.text = title
	_bar.theme_type_variation = &"ConfirmTitleBar" if confirm else &"WindowTitleBar"
	_title.theme_type_variation = &"ConfirmTitleLabel" if confirm else &"WindowTitleLabel"
	show()
	_fit()
	UiMotion.pop_in(_window, Settings.reduce_motion)
	return _body


## A footer button; the one with CANCEL is the safe, focused choice.
func add_button(action: StringName, label_key: String, icon_name: String, variation: StringName = &"SecondaryButton") -> Button:
	var b: Button = UiBuild.button(label_key, icon_name, variation)
	b.name = String(action).capitalize().replace(" ", "")
	b.pressed.connect(_on_pressed.bind(action))
	_footer.add_child(b)
	if action == CANCEL:
		_safe = b
		_safe.grab_focus.call_deferred(true)
	UiBuild.size_buttons(_footer)
	_fit.call_deferred()
	return b


func body() -> VBoxContainer:
	return _body


func footer_button(action: StringName) -> Button:
	for b: Node in _footer.get_children():
		if b.name == String(action).capitalize().replace(" ", ""):
			return b as Button
	return null


func title_text() -> String:
	return _title.text


func dismiss() -> void:
	hide()
	UiBuild.clear(_body)


func _unhandled_input(event: InputEvent) -> void:
	if visible and event.is_action_pressed("ui_cancel"):
		get_viewport().set_input_as_handled()
		_on_pressed(CANCEL)


func _on_pressed(action: StringName) -> void:
	hide()
	chosen.emit(action)


func _notification(what: int) -> void:
	if what == NOTIFICATION_RESIZED and visible:
		_fit()


## Width ≈ a dialog (660 px) but never wider than the view; the body scrolls past 92% of the view height.
func _fit() -> void:
	var view: Vector2 = get_viewport_rect().size if is_inside_tree() else size
	if is_inside_tree():
		global_position = Vector2.ZERO
		size = view
	_window.custom_minimum_size.x = minf(float(UiTokens.SIZE_LAYOUT_660), view.x * MAX_WIDTH_SHARE)
	# F125: everything of the sheet but the scrolling body (frame, title bar, footer, gaps) measured, not estimated —
	# the compact phone canvas is only 540 tall.
	var frame: float = _window.get_combined_minimum_size().y - _scroll.get_combined_minimum_size().y
	var room: float = view.y * MAX_HEIGHT_SHARE - frame
	var height: float = clampf(_body.get_combined_minimum_size().y, 0.0, maxf(room, UiBuild.target()))
	_scroll.custom_minimum_size.y = height
	# The centred frame follows its new height at once (a late footer/body change left it at the old size).
	(_window.get_parent() as Container).queue_sort()
	if height < _body.get_combined_minimum_size().y - 0.5:
		_end_on_whole_controls.call_deferred(height)


## Scrolls `c` of the body into view (F109 T049: the note under the report reasons once a reason is chosen).
func reveal(c: Control) -> void:
	_revealed = c
	_reveal.call_deferred(c)


func _reveal(c: Control) -> void:
	if is_instance_valid(c) and c.is_inside_tree() and visible:
		# The height the body may take (an earlier cut at rest is given back), then the control into view.
		var frame: float = _window.get_combined_minimum_size().y - _scroll.get_combined_minimum_size().y
		var view: Vector2 = get_viewport_rect().size
		_scroll.custom_minimum_size.y = clampf(_body.get_combined_minimum_size().y, 0.0,
				maxf(view.y * MAX_HEIGHT_SHARE - frame, UiBuild.target()))
		(_window.get_parent() as Container).queue_sort()
		await get_tree().process_frame
		if is_instance_valid(c) and visible:
			_scroll.ensure_control_visible(c)


## F125 / F135 phone polish (UiBuild.end_on_whole_controls): a body that scrolls ends at rest just above the first
## button, field or line of text its bottom edge would cut in two — nothing is seen half-hidden right above the footer
## buttons (it reads as drawn under them); the rest scrolls in.
func _end_on_whole_controls(height: float) -> void:
	# The body is laid out at its final width first (wrapped chips and texts settle in the frame after the fit).
	await get_tree().process_frame
	if not visible or _scroll.scroll_vertical != 0 or is_instance_valid(_revealed) 			or not is_equal_approx(_scroll.custom_minimum_size.y, height):
		return
	var keep: float = height
	for node: Node in _body.find_children("*", "Control", true, false):
		var c: Control = node as Control
		var text: bool = c is Label and not (c as Label).text.is_empty()
		if not c.is_visible_in_tree() or c.size.y <= 0.0 or not (text or c is BaseButton or c is LineEdit or c is TextEdit):
			continue
		var top: float = c.global_position.y - _body.global_position.y
		if top > 0.0 and top < height - 0.5 and top + c.size.y > height + 0.5:
			keep = minf(keep, top)
	if keep < height - 0.5:
		_scroll.custom_minimum_size.y = floorf(keep)
		(_window.get_parent() as Container).queue_sort()


func _build() -> void:
	add_child(UiBuild.scrim(true))
	var center: CenterContainer = CenterContainer.new()
	center.set_anchors_preset(Control.PRESET_FULL_RECT)
	center.mouse_filter = Control.MOUSE_FILTER_IGNORE
	add_child(center)
	_window = UiBuild.panel(&"FormCard")
	_window.name = "Window"
	center.add_child(_window)
	var box: VBoxContainer = UiBuild.vbox(&"FormBox")
	_window.add_child(box)
	_bar = UiBuild.panel(&"WindowTitleBar")
	_bar.name = "TitleBar"
	box.add_child(_bar)
	_title = UiBuild.data_label("", &"WindowTitleLabel")
	_title.name = "Title"
	_title.uppercase = true
	_title.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	_bar.add_child(_title)
	_scroll = ScrollContainer.new()
	_scroll.name = "Scroll"
	_scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	box.add_child(_scroll)
	_body = UiBuild.vbox(&"FormBox")
	_body.name = "Body"
	UiBuild.expand(_body)
	_body.resized.connect(func() -> void: if visible: _fit())
	_scroll.add_child(_body)
	_footer = HFlowContainer.new()
	_footer.name = "Footer"
	_footer.alignment = FlowContainer.ALIGNMENT_CENTER
	box.add_child(_footer)
