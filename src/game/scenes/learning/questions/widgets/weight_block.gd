class_name WeightBlock
extends BaseButton
## One weight of the `balance_scale` widget (F063): a school weight — a ring handle on a rounded trapezoid body — with
## its value in white in the middle, drawn with UiTokens colours like AnswerBadge (R32). A movable weight takes the
## accent colour of answer tile `palette` (six sets); a fixed weight of the left plate is slate grey; `ghost` is the
## empty outline left in the tray while the weight sits on the plate (shape + muted number, never colour alone). The
## body sits on a darker edge that sinks when pressed (band depth tokens); a focus ring shows keyboard focus.

const ACCENTS: Array[Color] = AnswerBadge.ACCENTS
## Share of the height taken by the handle above the body.
const HANDLE_SHARE: float = 0.24
## Largest share of the body height taken by the number.
const NUMBER_SHARE: float = 0.62

## Value printed on the weight.
var weight: int = 1:
	set(value):
		weight = value
		queue_redraw()
## Colour set of a movable weight (0-based); -1 = fixed weight of the left plate.
var palette: int = 0:
	set(value):
		palette = value
		queue_redraw()
## The weight is on the plate: the tray keeps an outline in its place.
var ghost: bool = false:
	set(value):
		ghost = value
		queue_redraw()
var depth_rest: float = float(UiTokens.DENSITY_G1_3_DEPTH_REST)
var depth_pressed: float = float(UiTokens.DENSITY_G1_3_DEPTH_PRESSED)
var line_width: float = float(UiTokens.SIZE_BORDER_3)


func _init(value: int = 1, colour_set: int = 0) -> void:
	weight = value
	palette = colour_set
	focus_mode = Control.FOCUS_ALL
	mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND


func _ready() -> void:
	focus_entered.connect(queue_redraw)
	focus_exited.connect(queue_redraw)
	mouse_entered.connect(queue_redraw)
	mouse_exited.connect(queue_redraw)


## Body colour (filled weights).
func body_colour() -> Color:
	return UiTokens.COLOR_TEXT_SECONDARY if palette < 0 else ACCENTS[posmod(palette, ACCENTS.size())]


func _body(offset: float) -> PackedVector2Array:
	var w: float = size.x
	var top: float = size.y * HANDLE_SHARE + offset
	var bottom: float = size.y - depth_rest + offset
	var inset: float = w * 0.14
	var r: float = minf(w, bottom - top) * 0.18
	# A trapezoid with rounded corners (two points per corner).
	return PackedVector2Array([
		Vector2(inset + r, top), Vector2(w - inset - r, top), Vector2(w - inset, top + r),
		Vector2(w - line_width / 2.0, bottom - r), Vector2(w - line_width / 2.0 - r, bottom),
		Vector2(line_width / 2.0 + r, bottom), Vector2(line_width / 2.0, bottom - r), Vector2(inset, top + r),
	])


func _draw() -> void:
	if size.x <= 0.0 or size.y <= 0.0:
		return
	var pressed_now: bool = get_draw_mode() == DRAW_PRESSED or get_draw_mode() == DRAW_HOVER_PRESSED
	var sink: float = depth_rest - depth_pressed if pressed_now else 0.0
	var ink: Color = UiTokens.COLOR_OUTLINE
	var handle_c: Vector2 = Vector2(size.x / 2.0, size.y * HANDLE_SHARE * 0.62 + sink)
	var handle_r: float = size.y * HANDLE_SHARE * 0.5
	var body: PackedVector2Array = _body(sink)
	var closed: PackedVector2Array = body + PackedVector2Array([body[0]])
	if ghost:
		var rest: Color = UiTokens.COMPONENT_ANSWER_TILE_REST_BORDER
		draw_arc(handle_c, handle_r, PI, TAU, 16, rest, line_width, true)
		draw_colored_polygon(body, UiTokens.COMPONENT_ANSWER_TILE_REST_BG)
		draw_polyline(closed, rest, line_width, true)
		_draw_number(body, UiTokens.COLOR_TEXT_MUTED)
	else:
		draw_arc(handle_c, handle_r, PI, TAU, 16, ink, line_width * 2.0, true)
		if sink < depth_rest:
			var edge: PackedVector2Array = _body(depth_rest)
			draw_colored_polygon(edge, ink)
		draw_colored_polygon(body, body_colour())
		draw_polyline(closed, ink, line_width, true)
		_draw_number(body, UiTokens.COMPONENT_ANSWER_TILE_TEXT_SELECTED)
	if has_focus():
		var ring: Rect2 = Rect2(Vector2.ZERO, size).grow(-float(UiTokens.COMPONENT_FOCUS_RING_WIDTH) / 2.0)
		draw_rect(ring, UiTokens.COMPONENT_FOCUS_RING_COLOR, false, float(UiTokens.COMPONENT_FOCUS_RING_WIDTH))


## The value centred in the body, as large as the band's answer text allows.
func _draw_number(body: PackedVector2Array, colour: Color) -> void:
	var font: Font = get_theme_font(&"font", &"AnswerTile1")
	var top: float = body[0].y
	var bottom: float = body[5].y
	var font_size: int = mini(get_theme_font_size(&"font_size", &"AnswerTile1"), int((bottom - top) * NUMBER_SHARE))
	var text: String = str(weight)
	var text_size: Vector2 = font.get_string_size(text, HORIZONTAL_ALIGNMENT_CENTER, -1, font_size)
	while text_size.x > size.x * 0.7 and font_size > 8:
		font_size -= 2
		text_size = font.get_string_size(text, HORIZONTAL_ALIGNMENT_CENTER, -1, font_size)
	var baseline: float = (top + bottom) / 2.0 + (font.get_ascent(font_size) - font.get_descent(font_size)) / 2.0
	draw_string(font, Vector2(size.x / 2.0 - text_size.x / 2.0, baseline), text, HORIZONTAL_ALIGNMENT_LEFT, -1,
			font_size, colour)


## Smallest side of a weight whose number is still drawn at `px` (the band's smallest font) with a bottom edge of
## `depth`: a weight drawn smaller on a plate (the phone layout under the question card) stays readable.
static func side_for_number(px: int, depth: float) -> float:
	return ceilf((float(px) / NUMBER_SHARE + 1.0 + depth) / (1.0 - HANDLE_SHARE))
