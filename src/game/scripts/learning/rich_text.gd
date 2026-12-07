class_name RichText
extends RefCounted
## Helpers over a rich content of the render payload (`{blocks: [...]}`, specs/schemas/question.schema.json
## `richContent`; formulas are already `{type: math, math_ref, speech_text}` blocks, ADR-0055, and formulas written
## inside a text are placeholders with the content's `math_assets` table, ADR-0111). Text is taken in the attempt's
## content language through RendererContext (F063-AC-13).

const TEXT_BLOCKS: PackedStringArray = ["paragraph", "heading", "callout"]


static func blocks_of(rich: Variant) -> Array[Dictionary]:
	var out: Array[Dictionary] = []
	if rich is Dictionary and (rich as Dictionary).get("blocks") is Array:
		for b: Variant in ((rich as Dictionary)["blocks"] as Array):
			if b is Dictionary:
				out.append(b as Dictionary)
	return out


## Formulas known for a rich content: the context's lookup plus the content's own tables (ADR-0111).
static func lookup_of(rich: Variant, ctx: RendererContext) -> Dictionary:
	var out: Dictionary = ctx.math_lookup.duplicate() if ctx != null else {}
	MathText.collect(rich, out)
	return out


## Text of a rich content on one line: paragraphs, lists and formulas (their `speech_text`), for buttons, captions and
## read-aloud.
static func plain_text(rich: Variant, ctx: RendererContext) -> String:
	var lookup: Dictionary = lookup_of(rich, ctx)
	var parts: PackedStringArray = []
	for b: Dictionary in blocks_of(rich):
		var kind: String = String(b.get("type", ""))
		if kind in TEXT_BLOCKS:
			parts.append(MathText.plain(raw_text(b.get("text"), ctx), lookup))
		elif kind == "list" and b.get("items") is Array:
			for entry: Variant in (b["items"] as Array):
				parts.append(MathText.plain(raw_text(entry, ctx), lookup))
		elif kind == "math":
			var m: MathAssetRefModel = MathAssetRefModel.from_dict(b)
			if m != null:
				parts.append(m.fallback_text())
	return " ".join(parts).strip_edges()


## Formula blocks of a rich content.
static func math_of(rich: Variant) -> Array[MathAssetRefModel]:
	var out: Array[MathAssetRefModel] = []
	for b: Dictionary in blocks_of(rich):
		if String(b.get("type", "")) == "math":
			var m: MathAssetRefModel = MathAssetRefModel.from_dict(b)
			if m != null:
				out.append(m)
	return out


## Text of a short content (an answer tile) on one line with every formula as a placeholder at its place (ADR-0111):
## formulas written in the text stay placeholders, a formula block becomes `[[math:<sha256>]]` and joins `lookup`; a
## block without a sha256 is read as its speech text. Draw it with MathText (MathTileLabel), read it with MathText.plain.
static func text_with_math(rich: Variant, ctx: RendererContext, lookup: Dictionary) -> String:
	var parts: PackedStringArray = []
	for b: Dictionary in blocks_of(rich):
		var kind: String = String(b.get("type", ""))
		if kind in TEXT_BLOCKS:
			parts.append(raw_text(b.get("text"), ctx))
		elif kind == "math":
			var m: MathAssetRefModel = MathAssetRefModel.from_dict(b)
			if m == null:
				continue
			if m.sha256.is_empty():
				parts.append(m.fallback_text())
			else:
				lookup[m.sha256] = m
				parts.append("[[math:%s]]" % m.sha256)
	return " ".join(parts).strip_edges()


## A content string in the attempt language with its formula placeholders.
static func raw_text(value: Variant, ctx: RendererContext) -> String:
	if ctx != null:
		return ctx.raw_text(value)
	return value as String if value is String else ""
