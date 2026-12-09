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

## Where the balance stands (`set_layout`): STACKED under the question card (larger windows), SIDE right of the question
## card (phone side layout, planned for the whole height) or UNDER the question card on the smallest phone (planned for
## the height left under the card, the tray as a compact grid right of the drawing).
enum Layout { STACKED, SIDE, UNDER }

var layout: Layout = Layout.STACKED
## Phone side layout (Layout.SIDE).
var side_mode: bool = false
## Layout.UNDER: width of the whole question row the balance is planned for (the row without the "Xem thêm" column
## of the activity renderer, which hides once the balance fits); 0 = the balance's own width.
var under_width: float = 0.0
## The weights on the plates take taps. Off while the layout under the card draws them smaller than the touch target
## (the drawing shrinks, not the tray): the tray weight — ticked while its weight is on the plate — takes it back.
var plate_taps: bool = true

var _view: BalanceScaleView = null
## The tray folded away once graded on a phone (`fold_tray`): the drawing gets the whole row.
var tray_folded: bool = false
var _tile_side: float = float(UiTokens.SIZE_CONTROL_88)
## Touch target of the band on this canvas (CompactPolicy.button_target).
var _target: float = float(UiTokens.SIZE_CONTROL_44)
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
	_target = target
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
	if layout == Layout.SIDE:
		return _fit_side(height)
	if layout == Layout.UNDER:
		return _fit_under(height)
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


## Phone side layout on (the question card stands left of the balance) or off (stacked, the default).
func set_side(on: bool) -> void:
	set_layout(Layout.SIDE if on else Layout.STACKED)


## Where the balance stands (Layout): stacked under the card, beside it (phone side layout) or under it on the smallest
## phone (STUDENT_GAME_UX_LEARNING §4.3).
func set_layout(mode: Layout) -> void:
	layout = mode
	side_mode = mode == Layout.SIDE
	if _view == null:
		return
	var phone: bool = mode != Layout.STACKED
	_view.fixed_width = phone
	_view.plate_share = BalanceScaleView.SIDE_PLATE_SHARE if mode == Layout.SIDE \
			else BalanceScaleView.UNDER_PLATE_SHARE if mode == Layout.UNDER else BalanceScaleView.PLATE_SHARE
	# Weights on a plate sit half the band spacing apart in the phone layouts (the compact row spacing), else the tray gap.
	_view.gap = float(get_theme_constant(&"separation", &"AnswerBoxCompact") if phone \
			else get_theme_constant(&"h_separation", &"AnswerFlow"))
	# Under the card the tray is a compact grid (half the band spacing between its weights, Theme `AnswerFlowCompact`).
	(%Weights as Control).theme_type_variation = &"AnswerFlowCompact" if mode == Layout.UNDER else &"AnswerFlow"
	var tray: VBoxContainer = %Tray as VBoxContainer
	# Beside the drawing the tray is as wide as its columns of weights (`_fit_side`, `_fit_under`); stacked, it shares
	# the row.
	tray.size_flags_horizontal = Control.SIZE_FILL if phone else Control.SIZE_EXPAND_FILL
	if not phone:
		tray.custom_minimum_size.x = 0.0
		_view.custom_minimum_size.x = 0.0
		_view.fit_width = INF
	if mode != Layout.UNDER:
		_view.tile_min = _target
		_set_plate_taps(true)
	_show_names(not AppState.compact)


## Phone layout under the question card (smallest phone, STUDENT_GAME_UX_LEARNING §4.3): the whole balance — status
## line, both plates, the tray and the moves left — fits `height`, the room left under the card, without scrolling. The
## tray weights keep the band touch target (never smaller) in a compact grid right of the drawing, with the fewest
## columns that fit the height; the drawing takes the rest of the row: as wide as fits the height (its height grows with
## the beam swing), plates holding every weight in one row or two. When even plates of touch-target weights do not fit,
## the drawing shrinks: the weights on the plates get smaller — never below the size that still draws their number at
## the band's smallest font — and then take no taps (`plate_taps`; the tray takes them back). Plate names and the tray
## title stay hidden. Returns the height the balance then needs.
func _fit_under(height: float) -> float:
	_show_names(false)
	var plan: Dictionary = plan_under(height, under_width if under_width > 0.0 else size.x)
	var side: float = float(plan["side"])
	var width: float = float(plan["width"])
	var tray_side: float = float(plan["tray_side"])
	_view.tile_min = side
	_view.fit_width = width
	_view.custom_minimum_size.x = width
	(%Tray as Control).custom_minimum_size.x = float(plan["tray_width"])
	for b: WeightBlock in tray_buttons:
		b.custom_minimum_size = Vector2(tray_side, tray_side)
	_set_side_of_plates(side)
	_set_plate_taps(side + 0.5 >= _target)
	return float(plan["height"])


## Plan of the layout under the card (`_fit_under`) for `height` across `row` (canvas units), nothing changed:
## {side (plate weights), width (drawing), tray_side, tray_width, height (the balance then needs)}.
func plan_under(height: float, row: float) -> Dictionary:
	var tray_side: float = _tile_side
	var flow: HFlowContainer = %Weights as HFlowContainer
	var smallest: float = minf(_tile_side, WeightBlock.side_for_number(CompactPolicy.font_floor(_band, AppState.compact),
			float(UiTokens.DENSITY_DEPTH_REST[_band])))
	var sep: float = float(get_theme_constant(&"separation"))
	# The tray never takes the width the drawing needs at its smallest weights: the balance stays inside its row in every
	# state (live run 2026-12-08: once graded, the tray fell back to one row of five weights and the balance pushed the
	# whole player off the window).
	var columns: int = 0 if tray_folded else _tray_columns(tray_side, height, row - sep - _drawing_width(smallest))
	var tray_width: float = 0.0 if tray_folded \
			else float(columns) * tray_side + float(columns - 1) * float(flow.get_theme_constant(&"h_separation"))
	var room: float = floorf(row) if tray_folded else floorf(row - tray_width - sep)
	var column: VBoxContainer = _view.get_parent() as VBoxContainer
	var status: Label = %Status as Label
	var above: float = 0.0
	if status.visible:
		above = label_height(status, room) + float(column.get_theme_constant(&"separation"))
	var side: float = tray_side
	var width: float = _under_width_for(side, room, height - above)
	while width < 0.0 and side > smallest:
		side = maxf(smallest, side - 2.0)
		width = _under_width_for(side, room, height - above)
	if width < 0.0:
		# Nothing fits (a stem of many lines): the shortest drawing at the smallest weights — the question scrolls.
		width = _shortest_under_width(side, room)
	return {"side": side, "width": width, "tray_side": tray_side, "tray_width": tray_width,
		"height": maxf(above + _drawing_height(side, width), 0.0 if tray_folded else _tray_height(tray_side, columns))}


## Widest drawing (at most `room`, at least plates holding every weight in two rows) whose plates of weights of `side`
## fit `height`; -1 when none does.
func _under_width_for(side: float, room: float, height: float) -> float:
	var least: float = _drawing_width(side)
	if least > room:
		return -1.0
	var width: float = floorf(room)
	while width > least:
		if _drawing_height(side, width) <= height:
			return width
		width -= float(UiTokens.SIZE_SPACE_8)
	return least if _drawing_height(side, least) <= height else -1.0


## Width (at most `room`, at least plates holding every weight in two rows) of the shortest drawing with weights of
## `side` on its plates.
func _shortest_under_width(side: float, room: float) -> float:
	var least: float = _drawing_width(side)
	var best: float = least
	var width: float = floorf(room)
	while width > least:
		if _drawing_height(side, width) < _drawing_height(side, best):
			best = width
		width -= float(UiTokens.SIZE_SPACE_8)
	return best


## Height of the drawing (no status line) at `width` with plate weights of at most `side`.
func _drawing_height(side: float, width: float) -> float:
	var kept_max: float = _view.tile_max
	var kept_min: float = _view.tile_min
	var kept_width: float = _view.fit_width
	_view.tile_max = side
	_view.tile_min = side
	_view.fit_width = width
	var h: float = ceilf(_view.needed_height())
	_view.tile_max = kept_max
	_view.tile_min = kept_min
	_view.fit_width = kept_width
	return h


## Plate weights of at most `side` (the tray keeps its size); the drawing takes the height it then needs.
func _set_side_of_plates(side: float) -> void:
	_view.tile_max = side
	var h: float = ceilf(_view.needed_height())
	if not is_equal_approx(_view.custom_minimum_size.y, h):
		_view.custom_minimum_size = Vector2(_view.custom_minimum_size.x, h)
	_view.queue_redraw()
	_view.call_deferred("_layout_tiles")


func _set_plate_taps(on: bool) -> void:
	if plate_taps == on:
		return
	plate_taps = on
	refresh(false)


## Phone side layout (STUDENT_GAME_UX_LEARNING §4.3): the whole balance — status line, both plates, the tray and the
## moves left — fits `height`, the full height of the board beside the question card. The drawing is as wide as plates
## holding every tray weight in two rows need, the tray beside it has the fewest columns of weights that fit the height;
## the weights shrink from the band answer height towards the band touch target (never below it) until both fit.
## Plate names and the tray title stay hidden (compact canvas). Returns the height the balance then needs.
func _fit_side(height: float) -> float:
	_show_names(false)
	var smallest: float = minf(_view.tile_min, _tile_side)
	var side: float = _tile_side
	while side > smallest and _side_height(side, _tray_columns(side, height)) > height:
		side = maxf(smallest, side - 2.0)
	var columns: int = _tray_columns(side, height)
	var flow: HFlowContainer = %Weights as HFlowContainer
	var h_gap: float = float(flow.get_theme_constant(&"h_separation"))
	_view.fit_width = _drawing_width(side)
	_view.custom_minimum_size.x = _view.fit_width
	(%Tray as Control).custom_minimum_size.x = float(columns) * side + float(columns - 1) * h_gap
	_set_side(side)
	return _side_height(side, columns)


## Width of the drawing whose plates hold the fixed weights and every tray weight in at most two rows.
func _drawing_width(side: float) -> float:
	var most: int = maxi(model.left_weights.size(), model.slots.size())
	var columns: int = maxi(2, ceili(float(most) / float(BalanceScaleView.ROWS_PER_PLATE)))
	return _view.width_for(columns, side)


## Fewest tray columns whose rows of weights (with the moves line) fit `height`. The tray beside the drawing is always a
## grid — at most half its weights in a row, never wider than `max_width`; when no grid fits `height` (a short board: the
## feedback of a graded answer takes the height) it keeps its widest grid and the question scrolls instead of the
## balance growing wider than its row (live run 2026-12-08, STUDENT_GAME_UX_LEARNING §4.3).
func _tray_columns(side: float, height: float, max_width: float = INF) -> int:
	var count: int = maxi(tray_buttons.size(), 1)
	var gap: float = float((%Weights as HFlowContainer).get_theme_constant(&"h_separation"))
	var widest: int = count
	if max_width < INF:
		widest = clampi(floori((max_width + gap) / (side + gap)), 1, count)
	var most: int = mini(widest, ceili(float(count) / 2.0))
	for columns: int in range(1, most + 1):
		if _tray_height(side, columns) <= height:
			return columns
	return most


## Height of the tray column with `columns` weights of `side` per row (title hidden on the phone).
func _tray_height(side: float, columns: int) -> float:
	if tray_folded:
		return 0.0
	var tray: VBoxContainer = %Tray as VBoxContainer
	var flow: HFlowContainer = %Weights as HFlowContainer
	var v_gap: float = float(flow.get_theme_constant(&"v_separation"))
	var rows: int = ceili(float(tray_buttons.size()) / float(maxi(columns, 1)))
	var h: float = rows * side + maxi(rows - 1, 0) * v_gap
	for label: Label in [%TrayTitle as Label, %Moves as Label]:
		if label.visible:
			h += label_height(label, float(columns) * side) + float(tray.get_theme_constant(&"separation"))
	return h


## Height of the side layout: the drawing column (status line above the drawing) or the tray, whichever is taller.
func _side_height(side: float, columns: int) -> float:
	var column: VBoxContainer = _view.get_parent() as VBoxContainer
	var status: Label = %Status as Label
	var kept_max: float = _view.tile_max
	var kept_width: float = _view.fit_width
	_view.tile_max = side
	_view.fit_width = _drawing_width(side)
	var drawing: float = ceilf(_view.needed_height())
	_view.tile_max = kept_max
	_view.fit_width = kept_width
	if status.visible:
		drawing += label_height(status, _drawing_width(side)) + float(column.get_theme_constant(&"separation"))
	return maxf(drawing, _tray_height(side, columns))


## Height of the wrapped `label` at `width` (its current width when it is wider already).
static func label_height(label: Label, width: float) -> float:
	var font: Font = label.get_theme_font(&"font")
	var px: int = label.get_theme_font_size(&"font_size")
	var box: StyleBox = label.get_theme_stylebox(&"normal")
	var text: Vector2 = font.get_multiline_string_size(label.atr(label.text), HORIZONTAL_ALIGNMENT_LEFT,
			maxf(maxf(width, label.size.x), 1.0), px)
	return ceilf(text.y) + (box.get_minimum_size().y if box != null else 0.0)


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


## Graded on a phone (review 2026-12-08, v4): the tray takes no more taps, so it folds away and the drawing — the beam
## and both plates, the reward — gets the whole row under the card (`plan_under`).
func fold_tray() -> void:
	tray_folded = true
	(%Tray as Control).visible = false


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
		# Drawn smaller than the touch target (layout under the card): display only, the tray takes it back.
		_lock(b, not can_move or not plate_taps)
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
		_view.set_deferred("custom_minimum_size", Vector2(_view.custom_minimum_size.x, h))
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
	if tray_folded:
		return left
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
		_view.custom_minimum_size = Vector2(_view.custom_minimum_size.x, h)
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
