class_name MathTileLabel
extends RichTextLabel
## Words of an answer tile with formulas written among them (ADR-0111): drawn inside the tile, each formula's SVG at its
## place (MathText.append_to). The tile itself carries no text — its words with every formula read as its speech text
## are its accessible name and `plain_text` meta (read-aloud, tests). The words take the tile's Theme font, size and
## colour of its current look — read from a hidden probe Button of the tile's Theme type and written as label content,
## never as a theme override (R32) — so they follow the chosen ("pressed"), graded and resting looks (F098/F099). The
## tile grows to fit the words. Display only: input stays on the tile (this label ignores the mouse).

const PLAIN_META: StringName = &"plain_text"

var source: String = ""
var lookup: Dictionary = {}
var cache: MathSvgCache = null
## Colour the words are drawn in (follows the tile's look and state).
var drawn_color: Color = Color(0, 0, 0, 0)
var _tile: Button = null
var _probe: Button = null
var _generation: int = 0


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
	resized.connect(_grow.call_deferred)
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
	var style: Dictionary = {"font": _probe.get_theme_font("font"), "size": _probe.get_theme_font_size("font_size"),
		"color": drawn_color}
	await MathText.append_to(self, source, lookup, cache, func() -> bool: return gen == _generation, style)
	_grow.call_deferred()


## The tile is at least as tall as its words (it has no text of its own to size it).
func _grow() -> void:
	if _tile == null or not is_inside_tree():
		return
	var need: float = get_content_height() + offset_top - offset_bottom
	if need > _tile.custom_minimum_size.y:
		_tile.custom_minimum_size.y = need
