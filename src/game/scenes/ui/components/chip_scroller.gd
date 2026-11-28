class_name ChipScroller
extends HBoxContainer
## A long row of chips on one line (F099, STUDENT_GAME_UX_CORE S08 filter chips): the row scrolls sideways inside a
## ScrollContainer and, only when it does not fit, an arrow button on each side shows that more chips are hidden and
## scrolls by most of the visible width (the arrow at an end of the row is disabled). Swiping still works. Built by
## `UiBuild.chip_scroller`. Display only.
## F112 chat polish (owner 2026-11-29, STUDENT_GAME_UX_SOCIAL §7 "Giao diện chat mềm"): `make_soft()` — the chat rows
## (channel tabs, quick messages, smile board): no arrow buttons on a phone (compact) or a touch screen — the row is
## swiped —, small flat arrows on a PC with a mouse; the mouse wheel scrolls the row sideways and keyboard / gamepad focus
## brings the focused chip into view.

## Share of the visible width scrolled by one arrow press.
const PAGE_SHARE: float = 0.7
## Share of the visible width scrolled by one wheel step.
const WHEEL_SHARE: float = 0.25

var scroll: ScrollContainer = null
var prev: Button = null
var next: Button = null
## The soft chat row (see `make_soft`).
var soft: bool = false


func _init(row: Control = null) -> void:
	name = "ChipScroller"
	size_flags_horizontal = Control.SIZE_EXPAND_FILL
	prev = UiBuild.button("", "arrow_left", &"SecondaryButton")
	prev.name = "ScrollPrev"
	prev.tooltip_text = "ui.common.scroll_back"
	prev.pressed.connect(func() -> void: _page(-1.0))
	add_child(prev)
	scroll = ScrollContainer.new()
	scroll.vertical_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_SHOW_NEVER
	scroll.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	add_child(scroll)
	next = UiBuild.button("", "arrow_right", &"SecondaryButton")
	next.name = "ScrollNext"
	next.tooltip_text = "ui.common.scroll_more"
	next.pressed.connect(func() -> void: _page(1.0))
	add_child(next)
	if row != null:
		scroll.add_child(row)
		row.resized.connect(_refresh)
		# Chips that get narrower (a chosen tab, a translation) may fit again without any resize of the row.
		row.minimum_size_changed.connect(func() -> void: _refresh.call_deferred())
	scroll.resized.connect(_refresh)
	scroll.get_h_scroll_bar().value_changed.connect(func(_v: float) -> void: _refresh())
	# The bar learns its range after the row is laid out.
	scroll.get_h_scroll_bar().changed.connect(_refresh)
	prev.visible = false
	next.visible = false


## F112 chat polish: the soft chat row — flat arrows only on a PC with a mouse (none on a phone / touch screen), the
## wheel scrolls sideways, the focused chip scrolls into view. Returns itself (builder style).
func make_soft() -> ChipScroller:
	soft = true
	scroll.follow_focus = true
	for arrow: Button in [prev, next]:
		arrow.theme_type_variation = &"ChatFlatIconButton"
		# A mouse target (the arrows never show on a touch screen): an icon wide, the row height.
		arrow.custom_minimum_size.x = float(UiTokens.COMPONENT_ICON_SIZE)
	if not scroll.gui_input.is_connected(wheel):
		scroll.gui_input.connect(wheel)
	if not AppState.compact_changed.is_connected(_on_compact_changed):
		AppState.compact_changed.connect(_on_compact_changed)
	_refresh.call_deferred()
	return self


## A vertical mouse wheel step over the row scrolls it sideways (a horizontal wheel / Shift is left to the scroll box).
func wheel(event: InputEvent) -> void:
	var mb: InputEventMouseButton = event as InputEventMouseButton
	if mb == null or not mb.pressed or mb.shift_pressed:
		return
	var direction: float = 0.0
	if mb.button_index == MOUSE_BUTTON_WHEEL_DOWN:
		direction = 1.0
	elif mb.button_index == MOUSE_BUTTON_WHEEL_UP:
		direction = -1.0
	if direction == 0.0:
		return
	var step: float = maxf(scroll.size.x * WHEEL_SHARE, float(UiTokens.COMPONENT_ICON_SIZE)) * maxf(mb.factor, 1.0)
	scroll.scroll_horizontal += int(direction * step)
	if scroll.is_inside_tree():
		scroll.accept_event()
	_refresh()


## Whether the arrows may show: never on a soft row of a phone (compact) or a touch screen.
func arrows_allowed() -> bool:
	return not soft or not (AppState.compact or DisplayServer.is_touchscreen_available())


## Whether the chips are wider than the room of the row (the arrows are shown).
func overflows() -> bool:
	var row: Control = scroll.get_child(0) as Control if scroll.get_child_count() > 0 else null
	if row == null:
		return false
	# The room of the whole row: the arrows shown now give their width back when the chips fit without them (a row
	# laid out narrow first must not keep its arrows once it is wide enough).
	var room: float = scroll.size.x
	var sep: float = float(get_theme_constant(&"separation"))
	for arrow: Button in [prev, next]:
		if arrow.visible:
			room += arrow.size.x + sep
	return row.get_combined_minimum_size().x > room + 1.0


func _exit_tree() -> void:
	if AppState.compact_changed.is_connected(_on_compact_changed):
		AppState.compact_changed.disconnect(_on_compact_changed)


func _enter_tree() -> void:
	if soft and not AppState.compact_changed.is_connected(_on_compact_changed):
		AppState.compact_changed.connect(_on_compact_changed)


func _on_compact_changed(_compact: bool) -> void:
	_refresh.call_deferred()


func _refresh() -> void:
	var more: bool = overflows() and arrows_allowed()
	if prev.visible != more:
		prev.visible = more
		next.visible = more
		# Shown / hidden while this row was being laid out (a resize signal): lay it out again afterwards, else the
		# scroll box keeps the room of the arrows.
		queue_sort.call_deferred()
	if not more:
		return
	var bar: HScrollBar = scroll.get_h_scroll_bar()
	prev.disabled = bar.value <= bar.min_value + 0.5
	next.disabled = bar.value + bar.page >= bar.max_value - 0.5


func _page(direction: float) -> void:
	scroll.scroll_horizontal += int(direction * scroll.size.x * PAGE_SHARE)
	_refresh()
