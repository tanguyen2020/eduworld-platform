class_name RichContentView
extends VBoxContainer
## Draws a rich content of the render payload (stem, worked example text…): paragraphs, headings, lists, callouts,
## formulas (MathInline) and images (MediaLoader), in the attempt's content language (F063-AC-04, F063-AC-13).
## Vietnamese diacritics come from the Theme fonts (Be Vietnam Pro). Audio is played by the host's VoiceOverPlayer.

signal math_failed()

const MATH_SCENE: PackedScene = preload("res://scenes/learning/math/MathInline.tscn")

## Theme variation of paragraph labels (F097: `StemLabel` for a question stem); empty = default Label.
var label_variation: StringName = &""
## F149: signed URL of an image `media_ref` when the content is not a question item (worked example: `media[]`).
var media_lookup: Callable = Callable()
var formulas: Array[MathInline] = []
var images: Array[TextureRect] = []
## Texts whose formulas are drawn at their place (ADR-0111).
var inline_labels: Array[RichTextLabel] = []


func show_content(rich: Dictionary, ctx: RendererContext, item: QuestionRenderModel = null) -> void:
	for child: Node in get_children():
		child.queue_free()
	formulas.clear()
	images.clear()
	inline_labels.clear()
	# ADR-0111: formulas written inside the texts are placeholders; their table is `math_assets` of the content.
	MathText.collect(rich, ctx.math_lookup)
	for block: Dictionary in RichText.blocks_of(rich):
		_add_block(block, ctx, item)


func _add_block(block: Dictionary, ctx: RendererContext, item: QuestionRenderModel) -> void:
	match String(block.get("type", "")):
		"paragraph", "callout":
			_add_text(ctx.raw_text(block.get("text")), label_variation, ctx)
		"heading":
			_add_text(ctx.raw_text(block.get("text")), &"HeadingLabel", ctx)
		"list":
			if block.get("items") is Array:
				for entry: Variant in (block["items"] as Array):
					_add_text("• " + ctx.raw_text(entry), label_variation, ctx)
		"table":
			if block.get("rows") is Array:
				for row: Variant in (block["rows"] as Array):
					var cells: PackedStringArray = []
					if row is Array:
						for cell: Variant in (row as Array):
							cells.append(ctx.text(cell))
					_add_label(" | ".join(cells), &"")
		"math":
			var formula: MathAssetRefModel = MathAssetRefModel.from_dict(block)
			if formula != null:
				var view: MathInline = MATH_SCENE.instantiate() as MathInline
				# A formula block reads like the paragraphs around it (same size and colour as `label_variation`).
				view.text_variation = label_variation
				add_child(view)
				formulas.append(view)
				view.math_failed.connect(_on_math_failed)
				view.show_formula(formula, ctx.math)
		"image":
			var ref: String = String(block.get("media_ref", ""))
			var url: String = ""
			if item != null:
				url = item.media_url(ref)
			elif media_lookup.is_valid():
				url = String(media_lookup.call(ref))
			var rect: TextureRect = TextureRect.new()
			rect.expand_mode = TextureRect.EXPAND_FIT_WIDTH_PROPORTIONAL
			rect.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
			rect.tooltip_text = ctx.text(block.get("alt"))
			add_child(rect)
			images.append(rect)
			if not url.is_empty() and ctx.media != null:
				_load_image(rect, url, ctx.media)


## A text: a Label, or — when formulas are written inside it — a RichTextLabel that looks like that Label (same Theme
## font, size and colour of the variation) with each formula's SVG at its place (ADR-0111).
func _add_text(raw: String, variation: StringName, ctx: RendererContext) -> void:
	if not MathText.has_placeholder(raw):
		_add_label(raw, variation)
		return
	if MathText.plain(raw, ctx.math_lookup).is_empty():
		return
	var label: RichTextLabel = RichTextLabel.new()
	label.fit_content = true
	label.scroll_active = false
	label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	label.selection_enabled = false
	label.mouse_filter = Control.MOUSE_FILTER_PASS
	label.auto_translate_mode = Node.AUTO_TRANSLATE_MODE_DISABLED
	label.tooltip_text = MathText.plain(raw, ctx.math_lookup)
	add_child(label)
	inline_labels.append(label)
	_fill_inline(label, raw, ctx, MathText.style_of(self, "Label", variation))


func _fill_inline(label: RichTextLabel, raw: String, ctx: RendererContext, style: Dictionary) -> void:
	if not await MathText.append_to(label, raw, ctx.math_lookup, ctx.math, Callable(), style):
		math_failed.emit()


func _add_label(text: String, variation: StringName) -> void:
	if text.is_empty():
		return
	var label: Label = Label.new()
	label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	label.text = text
	label.auto_translate_mode = Node.AUTO_TRANSLATE_MODE_DISABLED
	if not variation.is_empty():
		label.theme_type_variation = variation
	add_child(label)


func _load_image(rect: TextureRect, url: String, media: MediaLoader) -> void:
	var tex: Texture2D = await media.texture(url)
	if is_instance_valid(rect) and tex != null:
		rect.texture = tex


func _on_math_failed() -> void:
	math_failed.emit()
