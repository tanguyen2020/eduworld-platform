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

const PLAIN_META: StringName = &"plain_text"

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
	_grow.call_deferred()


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
	var target: float = maxf(_floor, get_content_height() + offset_top - offset_bottom)
	_grown_to = target
	if not is_equal_approx(target, current):
		_tile.custom_minimum_size.y = target
