class_name MathTileLabel
extends RichTextLabel
## Words of an answer tile with formulas written among them (ADR-0111): drawn inside the tile, each formula's SVG at its
## place (MathText.append_to). The tile itself carries no text — its words with every formula read as its speech text
## are its accessible name and `plain_text` meta (read-aloud, tests). The words take the tile's Theme font, size and
## colour of its current look — read from a hidden probe Button of the tile's Theme type and written as label content,
## never as a theme override (R32) — so they follow the chosen ("pressed"), graded and resting looks (F098/F099). The
## tile grows to fit the words. A tile whose answer is one formula (written alone or sent as a formula block) shows only
## that formula, drawn bigger (`is_formula_only`) — never next to its speech text. Display only: input stays on the tile
## (this label ignores the mouse).

## The room the words need changed (`natural_width` / `widest_width` after a fill, or the tile grew to its wrapped
## words): the question lays its row of tiles out again (phone row of long choices, STUDENT_GAME_UX_LEARNING §3.3a).
signal measured()

const PLAIN_META: StringName = &"plain_text"
## Most lines the words of a tile may wrap to in a row of tiles (STUDENT_GAME_UX_LEARNING §3.3a).
const MAX_LINES: int = 2

## Width the words need on one line with every formula at its full drawn size (canvas units, content only); -1 until
## the first fill has drawn its formulas.
var natural_width: float = -1.0
## Width of its widest unbreakable piece — a word, a formula, a formula with the punctuation stuck to it — (canvas
## units): the narrowest the words fit without a word cut across lines; -1 until measured.
var widest_width: float = -1.0
## Narrowest width (canvas units, content only) at which the words wrap to at most `MAX_LINES` lines (phone rule of
## STUDENT_GAME_UX_LEARNING §3.3a: the words of a tile never take more than two lines); -1 until measured.
var two_line_width: float = -1.0
var source: String = ""
var lookup: Dictionary = {}
var cache: MathSvgCache = null
## Colour the words are drawn in (follows the tile's look and state).
var drawn_color: Color = Color(0, 0, 0, 0)
## Font size the formulas of the last fill were drawn for (the tile font size, or more for a formula-only answer).
var formula_px: int = 0
var _tile: Button = null
var _probe: Button = null
var _generation: int = 0
## Width of the last fill; the tile height set by the question before this label grew it, and the height it grew to.
var _filled_width: float = -1.0
var _floor: float = 0.0
var _grown_to: float = -1.0
## Height the words needed at the last `_grow` (the question was told when it changed).
var _reported_need: float = -1.0
## Unbreakable pieces of the words and the width of a space, from the last measure (`height_at`).
var _pieces: Array[float] = []
var _space: float = 0.0


## Puts the words of `text` (formula placeholders, looked up in `formulas`) inside tile; `plain` is the same text with
## each formula read as its speech text.
static func attach(tile: Button, text: String, formulas: Dictionary, svg_cache: MathSvgCache, plain: String) -> MathTileLabel:
	var label: MathTileLabel = MathTileLabel.new()
	label.name = "MathText"
	label.source = text
	label.lookup = formulas
	label.cache = svg_cache
	label._tile = tile
	tile.text = ""
	tile.set_meta(PLAIN_META, plain)
	tile.accessibility_name = plain
	tile.add_child(label)
	return label


## Words of a tile as read aloud: its text, or the plain text of its formula label.
static func plain_text(tile: Button) -> String:
	return String(tile.get_meta(PLAIN_META, tile.text))


## The tile's answer is one formula and nothing else: it is drawn at `component.answer_tile.formula_scale` × the tile
## font size, so it reads at least as big as the words of the band (formulas among words keep the word size).
func is_formula_only() -> bool:
	return MathText.only_formula(source, lookup) != null


func _ready() -> void:
	mouse_filter = Control.MOUSE_FILTER_IGNORE
	scroll_active = false
	autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	auto_translate_mode = Node.AUTO_TRANSLATE_MODE_DISABLED
	if _tile == null:
		return
	_probe = Button.new()
	_probe.visible = false
	add_child(_probe)
	set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	_sync_probe(true)
	_tile.draw.connect(_on_tile_draw)
	resized.connect(_on_resized)
	_on_tile_draw()


## Colour of the tile's words in its current look (Theme type) and state.
func tile_color() -> Color:
	if _tile == null or _probe == null:
		return get_theme_color("default_color")
	_sync_probe()
	return _probe.get_theme_color("font_pressed_color" if _tile.button_pressed else "font_color")


## The probe follows the tile's Theme type; the label sits inside the content margins of that look.
func _sync_probe(force: bool = false) -> void:
	if not force and _probe.theme_type_variation == _tile.theme_type_variation:
		return
	_probe.theme_type_variation = _tile.theme_type_variation
	var box: StyleBox = _probe.get_theme_stylebox("normal")
	if box != null:
		offset_left = box.get_margin(SIDE_LEFT)
		offset_top = box.get_margin(SIDE_TOP)
		offset_right = -box.get_margin(SIDE_RIGHT)
		offset_bottom = -box.get_margin(SIDE_BOTTOM)


func _on_tile_draw() -> void:
	var c: Color = tile_color()
	if c != drawn_color:
		drawn_color = c
		_refill.call_deferred()


func _refill() -> void:
	_generation += 1
	var gen: int = _generation
	clear()
	_sync_probe()
	_filled_width = size.x
	var px: int = _probe.get_theme_font_size("font_size")
	var style: Dictionary = {"font": _probe.get_theme_font("font"), "size": px, "color": drawn_color}
	formula_px = px
	if is_formula_only():
		formula_px = roundi(float(px) * UiTokens.COMPONENT_ANSWER_TILE_FORMULA_SCALE)
		style["formula_size"] = formula_px
	if size.x > 0.0:
		style["max_width"] = size.x
	await MathText.append_to(self, source, lookup, cache, func() -> bool: return gen == _generation, style)
	if not is_instance_valid(self) or gen != _generation:
		return
	_grow.call_deferred()
	var widths: Vector3 = await _measure(style, gen)
	if is_instance_valid(self) and gen == _generation and not (is_equal_approx(widths.x, natural_width) \
			and is_equal_approx(widths.y, widest_width) and is_equal_approx(widths.z, two_line_width)):
		natural_width = widths.x
		widest_width = widths.y
		two_line_width = widths.z
		measured.emit()


## Coroutine: (width of the words of `source` on one line, width of its widest unbreakable piece, narrowest width for
## at most `MAX_LINES` lines) in `style` with every formula at its full drawn size (the textures are in the cache after
## the fill: no new download). A line breaks only at a space: a formula with words or punctuation stuck to it is one
## piece. The last widths while a newer fill started.
func _measure(style: Dictionary, gen: int) -> Vector3:
	var font: Font = style["font"] as Font
	var px: int = int(style["size"])
	var width: float = 0.0
	var pieces: Array[float] = []
	var piece: float = 0.0
	for s: Dictionary in MathText.segments(source):
		if s.has("text"):
			var text: String = String(s["text"])
			width += font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1.0, px).x
			var words: PackedStringArray = text.split(" ")
			for i: int in words.size():
				if i > 0 and piece > 0.0:
					pieces.append(piece)
					piece = 0.0
				if not words[i].is_empty():
					piece += font.get_string_size(words[i], HORIZONTAL_ALIGNMENT_LEFT, -1.0, px).x
			continue
		var m: MathAssetRefModel = lookup.get(String(s["math_id"])) as MathAssetRefModel
		if m == null:
			continue
		var tex: Texture2D = null
		if cache != null:
			tex = await cache.texture(m, MathSvgCache.scale_for(formula_px, MathInline.screen_scale()), drawn_color)
		if not is_instance_valid(self) or gen != _generation:
			return Vector3(natural_width, widest_width, two_line_width)
		var drawn: float = MathInline.drawn_size(tex).x if tex != null \
				else font.get_string_size(" %s " % m.fallback_text(), HORIZONTAL_ALIGNMENT_LEFT, -1.0, px).x
		width += drawn
		piece += drawn
	if piece > 0.0:
		pieces.append(piece)
	var widest: float = 0.0
	for p: float in pieces:
		widest = maxf(widest, p)
	var space: float = font.get_string_size(" ", HORIZONTAL_ALIGNMENT_LEFT, -1.0, px).x
	_pieces = pieces
	_space = space
	return Vector3(ceilf(width), ceilf(widest), ceilf(narrowest_for(pieces, space, MAX_LINES)))


## Height the tile would need for its words in a tile `tile_width` wide (content margins of its look included): its
## lines there at the height of a line now. -1 until measured.
func height_at(tile_width: float) -> float:
	if _pieces.is_empty() or natural_width < 0.0:
		return -1.0
	var lines: int = lines_at(_pieces, _space, tile_width - offset_left + offset_right)
	var now: int = maxi(get_line_count(), 1)
	var line: float = get_content_height() / float(now) if get_content_height() > 0.0 \
			else (_probe.get_theme_font("font").get_height(_probe.get_theme_font_size("font_size")) if _probe != null else 0.0)
	return ceilf(float(lines) * line) + offset_top - offset_bottom


## Lines the unbreakable `pieces` (a `space` apart) take when wrapped at `width`, as the label wraps them.
static func lines_at(pieces: Array[float], space: float, width: float) -> int:
	var lines: int = 0
	var line: float = -1.0
	for p: float in pieces:
		if line >= 0.0 and line + space + p <= width + 0.5:
			line += space + p
		else:
			lines += 1
			line = p
	return lines


## Narrowest width at which `pieces` (a `space` apart) wrap to at most `max_lines` lines; never below the widest piece.
static func narrowest_for(pieces: Array[float], space: float, max_lines: int) -> float:
	var low: float = 0.0
	var high: float = 0.0
	for p: float in pieces:
		low = maxf(low, p)
		high += p + space
	if lines_at(pieces, space, low) <= max_lines:
		return low
	for step: int in 20:
		var mid: float = (low + high) / 2.0
		if lines_at(pieces, space, mid) <= max_lines:
			high = mid
		else:
			low = mid
	return high


## A new width (the board laid out, a phone row of tiles): the words wrap again and a formula wider than the tile is
## drawn again to fit.
func _on_resized() -> void:
	_grow.call_deferred()
	if size.x > 0.0 and absf(size.x - _filled_width) > 1.0 and drawn_color.a > 0.0:
		_filled_width = size.x
		_refill.call_deferred()


## The tile is as tall as its words need, never below the height the question gave it (band height, F099 growth): a
## first fill at a narrow width does not leave the tile too tall once it is wider.
func _grow() -> void:
	if _tile == null or not is_inside_tree():
		return
	var current: float = _tile.custom_minimum_size.y
	if _grown_to < 0.0 or not is_equal_approx(current, _grown_to):
		_floor = current
	var need: float = needed_height()
	var target: float = maxf(_floor, need)
	_grown_to = target
	var changed: bool = absf(need - _reported_need) > 0.5
	_reported_need = need
	if not is_equal_approx(target, current):
		_tile.custom_minimum_size.y = target
		changed = true
	# The question fits its tiles again (QuestionRendererBase.fit_height reads `needed_height`): a tile whose words now
	# need fewer lines gives its height back.
	if changed:
		measured.emit()


## Height the tile needs for its words at the current width (content height + the content margins of its look).
func needed_height() -> float:
	return get_content_height() + offset_top - offset_bottom
