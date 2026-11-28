class_name UiMotion
extends RefCounted
## F114-AC-07 (DESIGN_SYSTEM §5.1, STUDENT_GAME_UX_LEARNING §10.3): a modal window opens with a light zoom
## 0.96 → 1 in at most 0.2 s (`component.window.pop_*` tokens); no animation at all while "Giảm chuyển động" is on.

const POP_SCALE: float = UiTokens.COMPONENT_WINDOW_POP_SCALE
const POP_DURATION: float = UiTokens.COMPONENT_WINDOW_POP_DURATION


## Starts the opening zoom of `window` around its centre; returns the tween, or null when motion is reduced (the
## window is then shown at full size at once).
static func pop_in(window: Control, reduce_motion: bool) -> Tween:
	window.scale = Vector2.ONE
	if reduce_motion or not window.is_inside_tree():
		return null
	var tween: Tween = window.create_tween()
	tween.tween_method(_zoom.bind(window), POP_SCALE, 1.0, POP_DURATION) \
			.set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_OUT)
	return tween


## One zoom step: the pivot follows the window centre (a container may lay the window out after it opens).
static func _zoom(value: float, window: Control) -> void:
	if not is_instance_valid(window):
		return
	window.pivot_offset = window.size * 0.5
	window.scale = Vector2(value, value)


## F112 chat polish (STUDENT_GAME_UX_SOCIAL §7 "Giao diện chat mềm"): `panel` slides in from the left edge of the screen
## (`component.chat.slide_duration`, ease out); returns the tween, or null when motion is reduced (shown in place).
static func slide_in_left(panel: Control, reduce_motion: bool) -> Tween:
	_set_shift(0.0, panel)
	if reduce_motion or not panel.is_inside_tree():
		return null
	var distance: float = _off_screen_left(panel)
	_set_shift(-distance, panel)
	var tween: Tween = panel.create_tween()
	tween.tween_method(_set_shift.bind(panel), -distance, 0.0, UiTokens.COMPONENT_CHAT_SLIDE_DURATION) \
			.set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_OUT)
	return tween


## F112 chat polish: `panel` slides out to the left, then `done` runs (it hides the screen); with motion reduced `done`
## runs at once and null is returned.
static func slide_out_left(panel: Control, reduce_motion: bool, done: Callable) -> Tween:
	if reduce_motion or not panel.is_inside_tree():
		_set_shift(0.0, panel)
		done.call()
		return null
	var tween: Tween = panel.create_tween()
	tween.tween_method(_set_shift.bind(panel), panel.offset_left, -_off_screen_left(panel),
			UiTokens.COMPONENT_CHAT_SLIDE_DURATION).set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_IN)
	tween.tween_callback(func() -> void:
		_set_shift(0.0, panel)
		done.call())
	return tween


## F112 chat polish: `control` fades in while it rises `offset` px (the chat list when the dock opens again); null and
## no motion while motion is reduced.
static func rise_in(control: Control, offset: float, reduce_motion: bool) -> Tween:
	control.modulate.a = 1.0
	if reduce_motion or not control.is_inside_tree():
		return null
	control.modulate.a = 0.0
	var tween: Tween = control.create_tween().set_parallel(true)
	tween.tween_property(control, "modulate:a", 1.0, UiTokens.COMPONENT_CHAT_ENTER_DURATION) \
			.set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_OUT)
	var from: float = control.position.y + offset
	var to: float = control.position.y
	control.position.y = from
	tween.tween_property(control, "position:y", to, UiTokens.COMPONENT_CHAT_ENTER_DURATION) \
			.set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_OUT)
	return tween


## Distance that puts the right edge of `panel` past the left edge of the screen.
static func _off_screen_left(panel: Control) -> float:
	var parent_w: float = panel.get_parent_area_size().x
	return maxf(panel.get_rect().end.x, parent_w * panel.anchor_right) + float(UiTokens.SIZE_SPACE_8)


## Moves an anchored panel sideways by `shift` px (both side offsets, so its width stays).
static func _set_shift(shift: float, panel: Control) -> void:
	if not is_instance_valid(panel):
		return
	panel.offset_left = shift
	panel.offset_right = shift
