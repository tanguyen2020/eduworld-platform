class_name MathInline
extends HBoxContainer
## One formula (ADR-0055, F063-AC-19/20): shows `speech_text` at once, then the SVG rasterized by MathSvgCache at
## the DPI × font scale and tinted with the Theme text colour (`text_variation`, else `RichTextLabel.default_color`). `display = block`
## centres it on its own line. When the SVG fails (download, sha256, `math_svg_max`) the speech text stays and
## `math_failed` is emitted (telemetry by the host). Display only: the game has no formula input.
## `append_to()` places a formula inline in a RichTextLabel instead.

signal math_failed()

var asset: MathAssetRefModel = null
var loaded: bool = false
## Label Theme variation of the text around the formula (e.g. `StemLabel`, `InstructionLabel`): the formula takes its
## font size and colour, and the speech text its look, so a formula block reads like its paragraphs. Empty = the
## `RichTextLabel` defaults.
var text_variation: StringName = &""

@onready var _fallback: Label = %Fallback
@onready var _image: TextureRect = %Image


## Coroutine: shows `formula` (fallback text first).
func show_formula(formula: MathAssetRefModel, cache: MathSvgCache) -> void:
	asset = formula
	loaded = false
	alignment = BoxContainer.ALIGNMENT_CENTER if formula.is_block() else BoxContainer.ALIGNMENT_BEGIN
	_fallback.text = formula.fallback_text()
	_fallback.visible = true
	_image.visible = false
	tooltip_text = formula.speech_text
	var px: int = font_px(self)
	var tint: Color = text_color(self)
	if not text_variation.is_empty():
		_fallback.theme_type_variation = text_variation
		var style: Dictionary = MathText.style_of(self, "Label", text_variation)
		px = int(style.get("size", px))
		tint = style.get("color", tint) as Color
	var tex: Texture2D = null
	if cache != null:
		tex = await cache.texture(formula, MathSvgCache.scale_for(px, screen_scale()), tint)
	if not is_instance_valid(self) or asset != formula:
		return
	if tex == null:
		math_failed.emit()
		return
	_image.texture = tex
	# Drawn at its canvas size (the texture holds screen pixels, `drawn_size`).
	_image.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	_image.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	_image.custom_minimum_size = drawn_size(tex)
	_image.visible = true
	_fallback.visible = false
	loaded = true


## Coroutine: appends `formula` inline into `label` (SVG image, or its speech text on failure). Returns false on failure.
## `color` / `px` (optional): the colour and font size of the words around it when the label's text is styled from
## another Theme type (MathText.style_of); by default the label's own Theme colour and size. `max_width` (optional,
## canvas units): a wider formula is drawn smaller to fit (an answer tile on a phone). `alive` (optional, no argument →
## bool): when it returns false once the SVG is there (the label was cleared and refilled meanwhile), nothing is added.
static func append_to(label: RichTextLabel, formula: MathAssetRefModel, cache: MathSvgCache,
		color: Color = Color(0, 0, 0, 0), px: int = 0, max_width: float = 0.0, alive: Callable = Callable()) -> bool:
	var tex: Texture2D = null
	if cache != null:
		var tint: Color = color if color.a > 0.0 else text_color(label)
		var size: int = px if px > 0 else font_px(label)
		tex = await cache.texture(formula, MathSvgCache.scale_for(size, screen_scale()), tint)
	if not is_instance_valid(label) or (alive.is_valid() and not bool(alive.call())):
		return false
	if tex == null:
		label.add_text(" %s " % formula.fallback_text())
		return false
	var drawn: Vector2 = drawn_size(tex, max_width)
	label.add_image(tex, roundi(drawn.x), roundi(drawn.y), Color.WHITE, INLINE_ALIGNMENT_CENTER, Rect2(), null, false,
			formula.speech_text)
	return true


## Size a formula texture is drawn at, in canvas units: the texture is rasterized for the screen's pixels
## (`screen_scale`), so it is drawn at its size / that scale — never bigger or smaller than its font size asks — and
## shrunk to `max_width` (> 0) when wider. The scale has the floor of the rasterizer (`MathSvgCache.MIN_SCREEN_SCALE`),
## so a tiny window (a headless run: 64×64) does not draw a formula several times its font size.
static func drawn_size(tex: Texture2D, max_width: float = 0.0) -> Vector2:
	var out: Vector2 = Vector2(tex.get_size()) / maxf(screen_scale(), MathSvgCache.MIN_SCREEN_SCALE)
	if max_width > 0.0 and out.x > max_width:
		out *= max_width / out.x
	return out


## Theme text colour used to tint formulas.
static func text_color(control: Control) -> Color:
	return control.get_theme_color("default_color", "RichTextLabel")


static func font_px(control: Control) -> int:
	return control.get_theme_font_size("normal_font_size", "RichTextLabel")


## Screen pixels per canvas unit of the window (stretch × `content_scale_factor`, e.g. 0.67 on a 740×360 phone with
## the compact 540-unit canvas, 1.5 on a 1920×1080 window): formulas are rasterized at that density so they stay sharp
## and are drawn at their canvas size (`drawn_size`).
static func screen_scale() -> float:
	var tree: SceneTree = Engine.get_main_loop() as SceneTree
	if tree == null or tree.root == null:
		return 1.0
	var canvas: Vector2 = tree.root.get_visible_rect().size
	if canvas.y <= 0.0 or tree.root.size.y <= 0:
		return 1.0
	return float(tree.root.size.y) / canvas.y
