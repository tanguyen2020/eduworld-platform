class_name MathText
extends RefCounted
## Formula placeholders of a student text (ADR-0111, CONTENT_MODEL §9.1). The server never sends LaTeX: a formula
## written inside a text arrives as `[[math:<sha256>]]` (in the line) or `[[math-block:<sha256>]]` (own line) at its
## place, and its `MathAssetRef` (svg_url + speech_text) comes in a table of the same response — `math_assets` of the
## rich content or render payload, or the list next to a plain text (feedback, hint, explanation). The game shows the
## SVG at the placeholder (`append_to`), or reads the formula as its speech text where only words fit (`plain`).
## A placeholder whose formula is not in the table is dropped. Display only: nothing is computed here.

const PATTERN: String = "\\[\\[math(-block)?:([a-f0-9]{64})\\]\\]"
## Key of the formula table of a rich content / render payload.
const TABLE_KEY: String = "math_assets"

static var _regex: RegEx = null


static func _re() -> RegEx:
	if _regex == null:
		_regex = RegEx.create_from_string(PATTERN)
	return _regex


static func has_placeholder(text: String) -> bool:
	return text.contains("[[math") and _re().search(text) != null


## The text cut at its placeholders: `{"text": String}` and `{"math_id": String, "block": bool}` in reading order.
static func segments(text: String) -> Array[Dictionary]:
	var out: Array[Dictionary] = []
	var last: int = 0
	if text.contains("[[math"):
		for m: RegExMatch in _re().search_all(text):
			if m.get_start() > last:
				out.append({"text": text.substr(last, m.get_start() - last)})
			out.append({"math_id": m.get_string(2), "block": not m.get_string(1).is_empty()})
			last = m.get_end()
	if last < text.length():
		out.append({"text": text.substr(last)})
	return out


## Adds the formulas of a MathAssetRef list (raw dictionaries or models) to lookup (math_id → MathAssetRefModel).
static func add_list(lookup: Dictionary, items: Variant) -> void:
	if not items is Array:
		return
	for item: Variant in (items as Array):
		var m: MathAssetRefModel = null
		if item is MathAssetRefModel:
			m = item as MathAssetRefModel
		elif item is Dictionary:
			m = MathAssetRefModel.from_dict(item as Dictionary)
		if m == null:
			continue
		var key: String = m.math_id if not m.math_id.is_empty() else m.sha256
		if not key.is_empty():
			lookup[key] = m


## Lookup of a MathAssetRef list.
static func lookup_of(items: Variant) -> Dictionary:
	var out: Dictionary = {}
	add_list(out, items)
	return out


## Adds every formula table (`math_assets`) found in a decoded content (rich content, render payload…) to lookup.
static func collect(value: Variant, lookup: Dictionary) -> void:
	if value is Dictionary:
		var d: Dictionary = value as Dictionary
		if d.get(TABLE_KEY) is Array:
			add_list(lookup, d[TABLE_KEY])
		for v: Variant in d.values():
			if v is Dictionary or v is Array:
				collect(v, lookup)
	elif value is Array:
		for v: Variant in (value as Array):
			if v is Dictionary or v is Array:
				collect(v, lookup)


## The formula of a text that is only one placeholder (spaces aside), else null.
static func only_formula(text: String, lookup: Dictionary) -> MathAssetRefModel:
	var parts: Array[Dictionary] = []
	for s: Dictionary in segments(text):
		if s.has("text") and String(s["text"]).strip_edges().is_empty():
			continue
		parts.append(s)
	if parts.size() != 1 or not parts[0].has("math_id"):
		return null
	return lookup.get(String(parts[0]["math_id"])) as MathAssetRefModel


## The text with each formula read as its speech text (buttons, short labels, read-aloud); unknown formulas leave.
static func plain(text: String, lookup: Dictionary) -> String:
	if not text.contains("[[math"):
		return text
	var parts: PackedStringArray = []
	for s: Dictionary in segments(text):
		if s.has("text"):
			parts.append(String(s["text"]))
			continue
		var m: MathAssetRefModel = lookup.get(String(s["math_id"])) as MathAssetRefModel
		if m != null:
			parts.append(" %s " % m.fallback_text())
	var out: String = "".join(parts)
	while out.contains("  "):
		out = out.replace("  ", " ")
	return out.strip_edges()


## Coroutine: appends text to label with each formula drawn at its place (`MathInline.append_to`: SVG, or its speech
## text while it fails), a block formula on its own line. `alive` (optional, no argument → bool) stops the filling when
## it returns false (the label was refilled meanwhile). Returns false when a formula could not be drawn.
## `style` (optional, `style_of`): the words are written in that Theme font, size and colour — pushed as content of the
## label, never as a theme override (R32) — and the formulas are tinted and sized to match (`style.formula_size`, if
## set, is the font size the formulas are drawn for instead: a formula that is the whole text of an answer tile;
## `style.max_width`, if set, the widest a formula may be drawn — wider ones shrink to fit).
static func append_to(label: RichTextLabel, text: String, lookup: Dictionary, cache: MathSvgCache,
		alive: Callable = Callable(), style: Dictionary = {}) -> bool:
	var color: Color = style.get("color", Color(0, 0, 0, 0)) as Color
	var px: int = int(style.get("size", 0))
	var styled: bool = style.get("font") is Font and px > 0
	if styled:
		label.push_font(style["font"] as Font, px)
		label.push_color(color)
	var ok: bool = await _append(label, text, lookup, cache, alive, color, int(style.get("formula_size", px)),
			float(style.get("max_width", 0.0)))
	# A stale fill (the label was cleared and refilled meanwhile) leaves the font and colour of the new fill pushed.
	if styled and is_instance_valid(label) and (not alive.is_valid() or bool(alive.call())):
		label.pop_all()
	return ok


## Theme font, size and colour of a Control of Theme type `variation` (base `base_type`), read from a temporary probe
## under `parent` so the grade band Theme applies: `{"font", "size", "color"}` for `append_to`.
static func style_of(parent: Node, base_type: String, variation: StringName, color_name: String = "font_color") -> Dictionary:
	var probe: Control = ClassDB.instantiate(base_type) as Control
	if probe == null:
		return {}
	probe.visible = false
	if not variation.is_empty():
		probe.theme_type_variation = variation
	parent.add_child(probe)
	var out: Dictionary = {"font": probe.get_theme_font("font"), "size": probe.get_theme_font_size("font_size"),
		"color": probe.get_theme_color(color_name)}
	parent.remove_child(probe)
	probe.free()
	return out


static func _append(label: RichTextLabel, text: String, lookup: Dictionary, cache: MathSvgCache, alive: Callable,
		color: Color, px: int, max_width: float = 0.0) -> bool:
	var ok: bool = true
	var started: bool = false
	var after_block: bool = false
	var parts: Array[Dictionary] = segments(text)
	for i: int in parts.size():
		var s: Dictionary = parts[i]
		if not is_instance_valid(label) or (alive.is_valid() and not bool(alive.call())):
			return ok
		if s.has("text"):
			var t: String = String(s["text"])
			if after_block:
				t = t.lstrip(" ")
			after_block = false
			if not t.is_empty():
				label.add_text(t)
				started = true
			continue
		var m: MathAssetRefModel = lookup.get(String(s["math_id"])) as MathAssetRefModel
		if m == null:
			continue
		var block: bool = bool(s["block"])
		if block and started:
			label.newline()
		# A block formula stands centred on its own line (STUDENT_GAME_UX_LEARNING §4.4; live run 2026-12-08: it sat at
		# the left edge of the explanation).
		if block:
			label.push_paragraph(HORIZONTAL_ALIGNMENT_CENTER)
		var drawn: bool = await MathInline.append_to(label, m, cache, color, px, max_width, alive)
		ok = ok and drawn
		if not is_instance_valid(label) or (alive.is_valid() and not bool(alive.call())):
			return ok
		if block:
			label.pop()
		started = not block
		if block and i < parts.size() - 1:
			label.newline()
			after_block = true
	return ok
