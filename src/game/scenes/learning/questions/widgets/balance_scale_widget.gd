class_name BalanceScaleWidget
extends HBoxContainer
## Widget `balance_scale@1.0` of an `interactive` item (F063, QUESTION_BANK §3.11, STUDENT_GAME_UX_LEARNING §4.3):
## the balance on the left, the tray of weights on the right. The left plate holds the fixed weights of the config
## (calm, not tappable); the status line ("Đĩa trái đang nặng hơn" / "Hai đĩa nặng bằng nhau") stands above the drawing
## so it shows without scrolling on a short board; a tap on a tray weight puts it on the right plate, a tap on it again (on the plate or in the
## tray, where it shows a tick) takes it back — every device, no drag needed. "Còn N lượt" counts the moves left
## (`max_moves`); at 0 the weights stop moving. Each weight is a WeightBlock (drawn school weight, accent colour of
## its slot, the same on the plate and in the tray). Display only: the state lives in BalanceScaleModel (through
## InteractiveAnswer, owned by the question scene) and this widget never knows the target or grades (R6, ADR-0016).

## The student tapped weight `slot` (in the tray or on the right plate).
signal weight_tapped(slot: int)

const STATUS_KEYS: Dictionary = {
	BalanceScaleModel.Tilt.LEFT_DOWN: "ui.balance_scale.left_heavier",
	BalanceScaleModel.Tilt.LEVEL: "ui.balance_scale.level",
	BalanceScaleModel.Tilt.RIGHT_DOWN: "ui.balance_scale.right_heavier",
}
const MOVES_KEY: String = "ui.balance_scale.moves_left"
const NO_MOVES_KEY: String = "ui.balance_scale.no_moves"
const LEFT_PLATE_KEY: String = "ui.balance_scale.left_plate"
const RIGHT_PLATE_KEY: String = "ui.balance_scale.right_plate"

var model: BalanceScaleModel = null
var locked: bool = false
var animate: bool = true
## Tray weight of each slot.
var tray_buttons: Array[WeightBlock] = []
## Plate weight of each slot (built once, shown while the slot sits on the right plate — no node is freed while its
## own tap is being handled).
var plate_buttons: Dictionary = {}

var _view: BalanceScaleView = null
var _tile_side: float = float(UiTokens.SIZE_CONTROL_88)
var _band: String = ""


func setup(balance: BalanceScaleModel, band: String) -> void:
	model = balance
	_view = %Scale as BalanceScaleView
	if not UiTokens.DENSITY_ANSWER_MIN_HEIGHT.has(band):
		band = ThemeService.default_band()
	_band = band
	# A weight is as tall as an answer tile of the band; on the compact phone canvas (F125) it is the touch target, and
	# the plate names and the tray title give their lines to the balance (the prompt above already names the weights).
	var target: float = CompactPolicy.button_target(band, AppState.compact)
	_tile_side = target if AppState.compact else float(UiTokens.DENSITY_ANSWER_MIN_HEIGHT[band])
	_view.tile_max = _tile_side
	_view.tile_min = target
	_view.right_capacity = model.slots.size()
	# The gap between weights on a plate is the tray gap (Theme `AnswerFlow`, from the band spacing token).
	_view.gap = float(get_theme_constant(&"h_separation", &"AnswerFlow"))
	_view.line_width = float(UiTokens.DENSITY_OUTLINE_INTERACTIVE[band])
	_view.left_label = _plate_label(LEFT_PLATE_KEY)
	_view.right_label = _plate_label(RIGHT_PLATE_KEY)
	_view.left_label.visible = not AppState.compact
	_view.right_label.visible = not AppState.compact
	(%TrayTitle as Label).visible = not AppState.compact
	_view.resized.connect(_fit_height)
	var left: Array[Control] = []
	for w: int in model.left_weights:
		var b: WeightBlock = _tile(w, -1, false)
		_lock(b, true)
		_view.add_child(b)
		left.append(b)
	_view.left_tiles = left
	var tray: HFlowContainer = %Weights as HFlowContainer
	for slot: int in model.slots.size():
		var b: WeightBlock = _tile(model.slots[slot], slot, true)
		b.name = "Weight%d" % slot
		b.pressed.connect(func() -> void: weight_tapped.emit(slot))
		tray.add_child(b)
		tray_buttons.append(b)
		var p: WeightBlock = _tile(model.slots[slot], slot, false)
		p.name = "Plate%d" % slot
		p.visible = false
		p.pressed.connect(func() -> void: weight_tapped.emit(slot))
		_view.add_child(p)
		plate_buttons[slot] = p
	refresh(false)


## Slots shown on the right plate, in placement order.
func plate_slots() -> Array[int]:
	return model.right_slots() if model != null else [] as Array[int]


## Fits the balance into `height` (canvas units) before the question scrolls (STUDENT_GAME_UX_LEARNING §4.3): the
## weights — in the tray and on the plates — shrink from the band answer height towards the band touch target, never
## below it; when that is still too tall, the plate names and the tray title give their lines to the balance (as on
## the compact phone canvas — the prompt above already says what to do); then the beam gets shorter (a tilted beam
## swings less), down to plates that still hold two weights side by side. Returns the height the balance then needs
## (more than `height` when even that does not fit: the question scrolls, the status line above the drawing shows).
## The plan holds for a wider row later (BalanceScaleView.fit_width): the "Xem thêm" column hiding cannot make the
## drawing taller again, so the board settles.
func fit_to(height: float) -> float:
	if _view == null:
		return get_combined_minimum_size().y
	_view.fit_width = _view.size.x if _view.size.x > _tile_side else INF
	var names: bool = not AppState.compact
	_show_names(names)
	var side: float = _largest_side(height)
	if names and _height_at(side) > height:
		_show_names(false)
		side = _largest_side(height)
	# A narrower plate may stack its weights in more rows: keep the width that needs the least height.
	var least: float = ceilf((2.0 * side + _view.gap) / BalanceScaleView.PLATE_SHARE)
	var best_width: float = _view.fit_width
	var best: float = _height_at(side)
	while best > height and _view.fit_width < INF and _view.fit_width > least:
		_view.fit_width = maxf(least, _view.fit_width - float(UiTokens.SIZE_SPACE_8))
		var need: float = _height_at(side)
		if need < best:
			best = need
			best_width = _view.fit_width
	_view.fit_width = best_width
	_set_side(side)
	return _height_at(side)


## Largest weight side, from the band answer height down to the touch target, at which the balance fits `height`.
func _largest_side(height: float) -> float:
	var smallest: float = minf(_view.tile_min, _tile_side)
	var side: float = _tile_side
	while side > smallest and _height_at(side) > height:
		side = maxf(smallest, side - 2.0)
	return side


func _show_names(on: bool) -> void:
	_view.left_label.visible = on
	_view.right_label.visible = on
	(%TrayTitle as Label).visible = on


## Side of a weight now (tray and largest plate weight).
func weight_side() -> float:
	return _view.tile_max if _view != null else _tile_side


func set_locked(value: bool) -> void:
	locked = value
	refresh(false)


## Syncs plates, tray, beam and the words with the model; `moved` eases the beam to its new side.
func refresh(moved: bool = true) -> void:
	if model == null or _view == null:
		return
	var can_move: bool = not locked and model.moves_left() > 0
	for slot: int in tray_buttons.size():
		var b: WeightBlock = tray_buttons[slot]
		b.ghost = model.on_right[slot]
		_lock(b, not can_move)
	var right: Array[Control] = []
	for slot: int in model.right_slots():
		right.append(plate_buttons[slot] as Control)
	for slot: Variant in plate_buttons.keys():
		var b: WeightBlock = plate_buttons[slot] as WeightBlock
		b.visible = right.has(b)
		_lock(b, not can_move)
	_view.right_tiles = right
	_view.show_tilt(model.tilt(), moved and animate and not Settings.reduce_motion)
	(%Status as Label).text = String(STATUS_KEYS[model.tilt()])
	var moves: Label = %Moves as Label
	moves.auto_translate_mode = Node.AUTO_TRANSLATE_MODE_DISABLED
	moves.text = tr(MOVES_KEY).format({"count": model.moves_left()}) if model.moves_left() > 0 else tr(NO_MOVES_KEY)
	_fit_height()


func _notification(what: int) -> void:
	if what == NOTIFICATION_TRANSLATION_CHANGED and model != null and _view != null:
		refresh(false)


## The drawing is as tall as the fullest plate needs (it depends on the width the row gives it).
func _fit_height() -> void:
	if _view == null:
		return
	var h: float = ceilf(_view.needed_height())
	if not is_equal_approx(_view.custom_minimum_size.y, h):
		_view.set_deferred("custom_minimum_size", Vector2(0.0, h))
	_view.call_deferred("_layout_tiles")


## Height of the balance with weights of `side`: the larger of the drawing column (status line above the drawing) and
## the tray column (title, rows of weights, moves left) at their current widths.
func _height_at(side: float) -> float:
	var column: VBoxContainer = _view.get_parent() as VBoxContainer
	var status: Label = %Status as Label
	var kept: float = _view.tile_max
	_view.tile_max = side
	var drawing: float = ceilf(_view.needed_height())
	_view.tile_max = kept
	var left: float = drawing
	if status.visible:
		left += status.get_combined_minimum_size().y + float(column.get_theme_constant(&"separation"))
	var tray: VBoxContainer = %Tray as VBoxContainer
	var flow: HFlowContainer = %Weights as HFlowContainer
	var sep: float = float(tray.get_theme_constant(&"separation"))
	var h_gap: float = float(flow.get_theme_constant(&"h_separation"))
	var v_gap: float = float(flow.get_theme_constant(&"v_separation"))
	var per_row: int = maxi(1, floori((flow.size.x + h_gap) / (side + h_gap))) if flow.size.x > 0.0 else 1
	var rows: int = ceili(float(tray_buttons.size()) / float(per_row))
	var right: float = rows * side + maxi(rows - 1, 0) * v_gap
	for label: Label in [%TrayTitle as Label, %Moves as Label]:
		if label.visible:
			right += label.get_combined_minimum_size().y + sep
	return maxf(left, right)


## Weights of `side`: the tray weights and the largest plate weight; the drawing takes the height it then needs.
func _set_side(side: float) -> void:
	if not is_equal_approx(_view.tile_max, side):
		_view.tile_max = side
		for b: WeightBlock in tray_buttons:
			b.custom_minimum_size = Vector2(side, side)
	var h: float = ceilf(_view.needed_height())
	if not is_equal_approx(_view.custom_minimum_size.y, h):
		_view.custom_minimum_size = Vector2(0.0, h)
	_view.queue_redraw()
	_view.call_deferred("_layout_tiles")


## A weight of value `w` in colour set `palette` (-1 = fixed), shaded for the band; a tray weight has the band
## answer size (or less, down to the touch target, when the balance is fitted to a short board — `fit_to`), a plate
## weight is sized by the drawing (BalanceScaleView).
func _tile(w: int, palette: int, in_tray: bool) -> WeightBlock:
	var b: WeightBlock = WeightBlock.new(w, palette)
	b.custom_minimum_size = Vector2(_tile_side, _tile_side) if in_tray else Vector2.ZERO
	b.depth_rest = float(UiTokens.DENSITY_DEPTH_REST[_band])
	b.depth_pressed = float(UiTokens.DENSITY_DEPTH_PRESSED[_band])
	b.line_width = float(UiTokens.DENSITY_OUTLINE_INTERACTIVE[_band])
	return b


func _plate_label(key: String) -> Label:
	var l: Label = Label.new()
	l.theme_type_variation = &"MutedLabel"
	l.text = key
	l.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_view.add_child(l)
	return l


## A weight that cannot move keeps its look but takes no click, tap or focus (like a locked answer tile).
static func _lock(b: BaseButton, value: bool) -> void:
	b.disabled = false
	b.mouse_filter = Control.MOUSE_FILTER_IGNORE if value else Control.MOUSE_FILTER_STOP
	b.focus_mode = Control.FOCUS_NONE if value else Control.FOCUS_ALL
