class_name BalanceScaleView
extends Control
## Drawing of the `balance_scale` widget (F063, STUDENT_GAME_UX_LEARNING §4.3): a school balance — stand, beam and
## two plates on top of the beam ends — with the weight tiles stacked on the plates (at most two rows per plate; the
## tiles shrink to fit, never below the band's button height). The beam tilts towards the heavier plate
## (`BalanceScaleModel.tilt`, display only); with "reduce motion" it snaps instead of easing. Colours and sizes come
## from UiTokens (R32); the tiles are WeightBlocks owned by BalanceScaleWidget.

const MAX_TILT_DEG: float = 7.0
## Share of the width taken by the beam and by each plate.
const BEAM_SHARE: float = 0.56
const PLATE_SHARE: float = 0.4
## Plate share of the phone side layout (`fixed_width`): wider plates on a narrower drawing — the plates nearly meet
## above the stand — so the question card beside the balance keeps a readable column.
const SIDE_PLATE_SHARE: float = 0.44
## Plate share of the phone layout under the question card (smallest phone): plates wide enough to hold their weights
## in one row on a short drawing (the plates, centred at the beam ends, still leave a gap above the stand at full tilt).
const UNDER_PLATE_SHARE: float = 0.5
const ROWS_PER_PLATE: int = 2

## Tiles on each plate (bottom row first), laid out by `_layout_tiles`.
var left_tiles: Array[Control] = []
var right_tiles: Array[Control] = []
## Labels under the plates ("Đĩa trái" / "Đĩa phải").
var left_label: Label = null
var right_label: Label = null
## Largest / smallest tile side (band answer height / band button height).
var tile_max: float = float(UiTokens.SIZE_CONTROL_88)
var tile_min: float = float(UiTokens.SIZE_CONTROL_44)
var gap: float = float(UiTokens.SIZE_SPACE_8)
var line_width: float = float(UiTokens.SIZE_BORDER_3)
## Weights the right plate can hold (every tray weight): the height is planned for the fullest right plate.
var right_capacity: int = 0
## Widest the drawing is laid out (set by BalanceScaleWidget.fit_to to the width it was fitted at): when the row gets
## wider afterwards (the "Xem thêm" column hides), the drawing keeps its fitted size, centred, so its height — which
## grows with the width — does not push the question past the board again.
var fit_width: float = INF
## Phone side layout (BalanceScaleWidget.set_side): the drawing is laid out at exactly `fit_width` — the width it
## asks for as its minimum — so its height is known before the row is laid out.
var fixed_width: bool = false
## Share of the drawing width taken by each plate (PLATE_SHARE; SIDE_/UNDER_PLATE_SHARE in the phone layouts).
var plate_share: float = PLATE_SHARE
## Current beam angle in degrees (positive = right plate down).
var tilt_deg: float = 0.0:
	set(value):
		tilt_deg = value
		_layout_tiles()
		queue_redraw()

var _tween: Tween = null


func _notification(what: int) -> void:
	if what == NOTIFICATION_RESIZED:
		_layout_tiles()


## Turns the beam to `tilt` (-1 left down, 0 level, 1 right down).
func show_tilt(tilt: int, animate: bool) -> void:
	var target: float = MAX_TILT_DEG * float(signi(tilt))
	if _tween != null:
		_tween.kill()
		_tween = null
	if not animate or not is_inside_tree() or is_equal_approx(target, tilt_deg):
		tilt_deg = target
		return
	_tween = create_tween().set_trans(Tween.TRANS_BACK).set_ease(Tween.EASE_OUT)
	_tween.tween_property(self, "tilt_deg", target, UiTokens.DURATION_SLOW)


## Height the drawing needs: the tiles of the fullest plate on a raised plate (the right plate counted with every
## weight it can take, so the drawing keeps its height while the student plays), and below the pivot a lowered plate
## with the plate names under it (the names sit beside the stand foot, at the bottom).
func needed_height() -> float:
	var right: int = maxi(right_tiles.size(), right_capacity)
	var stack: float = maxf(_stack_height(left_tiles.size()), _stack_height(right))
	return maxf(stack, tile_max) + _swing() + _post() + _stand_height()


## Height of `count` tiles stacked on one plate.
func _stack_height(count: int) -> float:
	if count <= 0:
		return 0.0
	var s: float = _tile_side(count)
	var rows: int = ceili(float(count) / float(_columns_at(count, s)))
	return rows * s + (rows - 1) * gap


## Width the drawing is laid out in: the control's width, at most `fit_width`.
func _width() -> float:
	if fixed_width and fit_width < INF:
		return fit_width
	return minf(size.x, fit_width)


func _plate_width() -> float:
	return _width() * _plate_share()


func _half_beam() -> float:
	return _width() * BEAM_SHARE / 2.0


func _swing() -> float:
	return _half_beam() * sin(deg_to_rad(MAX_TILT_DEG))


## Pivot to the bottom: room for a lowered plate and the plate names under it.
func _stand_height() -> float:
	return _swing() + _label_height() + gap


## Height of the post between a beam end and its plate.
func _post() -> float:
	return line_width * 5.0


func _label_height() -> float:
	var h: float = 0.0
	for l: Label in [left_label, right_label]:
		if l != null and l.visible:
			h = maxf(h, l.get_combined_minimum_size().y)
	return h


func _pivot() -> Vector2:
	return Vector2(size.x / 2.0, size.y - _stand_height())


## End of the beam on `side` (-1 left, 1 right) at the current angle.
func _beam_end(side: int) -> Vector2:
	var a: float = deg_to_rad(tilt_deg)
	return _pivot() + Vector2(cos(a), sin(a)) * _half_beam() * float(side)


## Top of the plate on `side` (the plate sits on a short post above the beam end).
func _plate_top(side: int) -> Vector2:
	return _beam_end(side) - Vector2(0.0, _post())


func _columns_at(count: int, side: float) -> int:
	var fit: int = maxi(1, floori((_plate_width() + gap) / (side + gap)))
	return mini(fit, maxi(1, count))


## Width of the drawing whose plates hold `columns` weights of `side` side by side (the phone side layout plans the
## right plate for every tray weight in at most two rows).
func width_for(columns: int, side: float) -> float:
	return ceilf((float(columns) * side + float(maxi(columns - 1, 0)) * gap) / _plate_share())


## Tile side for `count` tiles on a plate: as big as the band allows while the tiles fit in two rows.
func _tile_side(count: int) -> float:
	var cols: int = maxi(1, ceili(float(count) / float(ROWS_PER_PLATE)))
	var fit: float = (_plate_width() - (cols - 1) * gap) / float(cols)
	return clampf(fit, tile_min, tile_max)


func _layout_tiles() -> void:
	_place(left_tiles, -1)
	_place(right_tiles, 1)
	_place_label(left_label, -1)
	_place_label(right_label, 1)


func _place(tiles: Array[Control], side: int) -> void:
	if tiles.is_empty():
		return
	var s: float = _tile_side(tiles.size())
	var cols: int = _columns_at(tiles.size(), s)
	var top: Vector2 = _plate_top(side)
	for i: int in tiles.size():
		var row: int = i / cols
		var col: int = i % cols
		var in_row: int = mini(cols, tiles.size() - row * cols)
		var row_width: float = in_row * s + (in_row - 1) * gap
		var start: float = clampf(top.x - row_width / 2.0, 0.0, maxf(0.0, size.x - row_width))
		var t: Control = tiles[i]
		t.size = Vector2(s, s)
		t.position = Vector2(start + col * (s + gap), top.y - (row + 1) * s - row * gap)


func _place_label(l: Label, side: int) -> void:
	if l == null:
		return
	var w: float = l.get_combined_minimum_size().x
	var x: float = size.x / 2.0 + _half_beam() * float(side) - w / 2.0
	l.position = Vector2(clampf(x, 0.0, maxf(0.0, size.x - w)), size.y - _label_height())
	l.size = Vector2(w, _label_height())


func _draw() -> void:
	var pivot: Vector2 = _pivot()
	var ink: Color = UiTokens.COLOR_OUTLINE
	# Stand: a wide foot and a post up to the pivot.
	var foot_w: float = tile_max * 1.2
	var foot_y: float = size.y
	var foot: PackedVector2Array = [
		Vector2(pivot.x - foot_w / 2.0, foot_y), Vector2(pivot.x + foot_w / 2.0, foot_y),
		Vector2(pivot.x + foot_w / 4.0, foot_y - line_width * 4.0), Vector2(pivot.x - foot_w / 4.0, foot_y - line_width * 4.0),
	]
	draw_colored_polygon(foot, UiTokens.COLOR_TEXT_SECONDARY)
	draw_line(pivot, Vector2(pivot.x, foot_y - line_width * 4.0), UiTokens.COLOR_TEXT_SECONDARY, line_width * 3.0)
	# Beam: a thick gold bar with an ink outline.
	var a: float = deg_to_rad(tilt_deg)
	var along: Vector2 = Vector2(cos(a), sin(a)) * _half_beam()
	var across: Vector2 = Vector2(-sin(a), cos(a)) * line_width * 2.0
	var beam: PackedVector2Array = [pivot - along - across, pivot + along - across, pivot + along + across,
		pivot - along + across]
	draw_colored_polygon(beam, UiTokens.COLOR_ACCENT_REWARD)
	draw_polyline(beam + PackedVector2Array([beam[0]]), ink, line_width, true)
	# Plates on short posts at both ends.
	for side: int in [-1, 1]:
		var end: Vector2 = _beam_end(side)
		var top: Vector2 = _plate_top(side)
		draw_line(end, top, ink, line_width * 1.5)
		# A shallow pan: wide rim on top, narrower base.
		var half: float = _plate_width() / 2.0
		var deep: float = line_width * 4.0
		var pan: PackedVector2Array = [Vector2(top.x - half, top.y), Vector2(top.x + half, top.y),
			Vector2(top.x + half * 0.86, top.y + deep), Vector2(top.x - half * 0.86, top.y + deep)]
		draw_colored_polygon(pan, UiTokens.COMPONENT_DROP_ZONE_BORDER)
		draw_polyline(pan + PackedVector2Array([pan[0]]), ink, line_width, true)
	draw_circle(pivot, line_width * 3.0, UiTokens.COLOR_ACCENT_REWARD)
	draw_circle(pivot, line_width * 3.0, ink, false, line_width)


func _plate_share() -> float:
	return plate_share
