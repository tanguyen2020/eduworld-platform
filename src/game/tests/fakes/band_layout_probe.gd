class_name BandLayoutProbe
extends RefCounted
## TEST-ONLY (AGENTS R17): layout rules of one grade band on a built screen (F098-AC-09; STUDENT_GAME_UX §4.3,
## DESIGN_SYSTEM §5.2, LEARNING_EXPERIENCE §8, NFR-A11Y-001). For the visible controls of `root` drawn in viewport `vp`:
## every button at least the band's touch target (`density.<band>.button.min_height`), every text at least the band's
## smallest font (`density.<band>.font.small`), every answer tile at least `density.<band>.answer.min_height` with the
## stem font size, no text or control outside the view (content of a ScrollContainer is checked through its scroll
## box), no wrapped text taller than its button/label (it would spill over the next control), and no trimmed
## single-line text, no two buttons of the same parent overlapping. Returns one line per problem.
## F125 (STUDENT_GAME_UX §2, DESIGN_SYSTEM §5.2, §9): the phone windows are in compact mode — logical canvas 540 tall,
## touch target and smallest font floored by `density.compact.*` (CompactPolicy) — and the physical probe converts the
## logical sizes to CSS px by the window scale (stretch × content scale): every text ≥ 12 CSS px and every pressable
## control ≥ 40 CSS px on screen.
## F135/F136 phone polish: `overlapping_controls` (pressable controls of any parents whose boxes intersect — a button
## cut by its scroll box right above a footer row) and `hidden_icons` (a button icon < 3:1 on its state background).

## Reference windows → logical size with `stretch canvas_items` + `aspect expand` on the 1280×720 base. Landscape only
## (F113, STUDENT_GAME_UX §2): 1280×720, 1024×600 and two phones held sideways in compact mode (F125: 844×390 →
## 1168×540, 740×360 → 1110×540; `test_compact_policy` checks these against CompactPolicy).
const SIZES: Dictionary = {
	"1280x720": Vector2i(1280, 720), "1024x600": Vector2i(1280, 750), "844x390": Vector2i(1168, 540),
	"740x360": Vector2i(1110, 540),
}
## The window (CSS px, density 1) of every reference size above.
const WINDOWS: Dictionary = {
	"1280x720": Vector2(1280, 720), "1024x600": Vector2(1024, 600), "844x390": Vector2(844, 390),
	"740x360": Vector2(740, 360),
}
## The smallest phone held sideways (a 360×640 phone: 640×360 → logical 960×540 in compact mode, the narrowest
## compact canvas, 16:9). Checked by the question-screen phone tests (`logical_size`), not by every band matrix.
const SMALL_PHONE: String = "640x360"
const SMALL_PHONE_SIZE: Vector2i = Vector2i(960, 540)
const SMALL_PHONE_WINDOW: Vector2 = Vector2(640, 360)
## F125-AC-04 negative check: the phone 844×390 before F125 (factor 1: logical 1558×720, 0.54 CSS px per logical px).
const LEGACY_PHONE: Dictionary = {"844x390-1x": Vector2i(1558, 720)}
## F125: physical floors on a compact phone (DESIGN_SYSTEM §9, test only).
const MIN_TEXT_CSS_PX: float = 12.0
const MIN_TOUCH_CSS_PX: float = 40.0
## F113-AC-05: windows taller than wide (720×1280, a phone held upright 390×844) — only the rotate prompt is checked.
const PORTRAIT_SIZES: Dictionary = {"720x1280": Vector2i(1280, 2276), "390x844": Vector2i(1280, 2770)}
const TOLERANCE_PX: float = 1.0

## Controls checked by the last `check` (buttons, texts) — a screen that checks nothing is a broken probe.
static var last_buttons: int = 0
static var last_texts: int = 0
static var last_tiles: int = 0
## Smallest text and pressable control of the last `check` in CSS px (0 = not measured), for the evidence table.
static var last_min_text_px: float = 0.0
static var last_min_touch_px: float = 0.0


## F125: the reference window `name` is in compact mode (CompactPolicy at density 1).
static func compact_of(name: String) -> bool:
	var window: Vector2 = window_of(name)
	return window != Vector2.ZERO and CompactPolicy.is_compact(window)


## Window (CSS px) of the reference window `name`, the small phone included; zero for an unknown name.
static func window_of(name: String) -> Vector2:
	if name == SMALL_PHONE:
		return SMALL_PHONE_WINDOW
	return WINDOWS.get(name, Vector2.ZERO) as Vector2


## Logical canvas of the reference window `name` (SIZES, or the small phone).
static func logical_size(name: String) -> Vector2i:
	if name == SMALL_PHONE:
		return SMALL_PHONE_SIZE
	return SIZES[name] as Vector2i


## F125: CSS px per logical px on the reference window `name` (its own content scale); 0 for an unknown name.
static func css_scale_of(name: String) -> float:
	if LEGACY_PHONE.has(name):
		return 844.0 / float((LEGACY_PHONE[name] as Vector2i).x)
	var window: Vector2 = window_of(name)
	if window == Vector2.ZERO:
		return 0.0
	var base: Vector2 = OrientationPolicy.base_size()
	return CompactPolicy.physical_scale(window, base, CompactPolicy.content_scale(window, base, compact_of(name)))


## `compact`: thresholds of compact mode (F125-AC-03); `css_scale` > 0: also the physical floors (12 / 40 CSS px) with
## that many CSS px per logical px.
static func check(root: Node, vp: Viewport, band: String, label: String, compact: bool = false,
		css_scale: float = 0.0) -> PackedStringArray:
	var out: PackedStringArray = []
	last_buttons = 0
	last_texts = 0
	last_tiles = 0
	last_min_text_px = 0.0
	last_min_touch_px = 0.0
	var view: Rect2 = Rect2(Vector2.ZERO, Vector2(vp.size if vp is SubViewport else vp.get_visible_rect().size)).grow(
			TOLERANCE_PX)
	var button_min: float = CompactPolicy.button_target(band, compact)
	var font_min: int = CompactPolicy.font_floor(band, compact)
	var tile_min: float = float(UiTokens.DENSITY_ANSWER_MIN_HEIGHT[band])
	var stem: int = int(UiTokens.DENSITY_FONT_STEM[band])
	for node: Node in root.find_children("*", "Control", true, false):
		var c: Control = node as Control
		if c.get_viewport() != vp or not c.is_visible_in_tree() or c.size.x <= 0.0 or c.size.y <= 0.0:
			continue
		var where: String = "%s %s %s" % [label, band, _short(root, c)]
		if c is BaseButton and not _takes_input(c) and not String(c.theme_type_variation).begins_with("AnswerTile"):
			# Display only (no click, tap or focus — a weight drawn small on a balance plate): not a touch target.
			last_buttons += 1
		elif c is BaseButton:
			last_buttons += 1
			var height: float = maxf(c.get_combined_minimum_size().y, c.size.y)
			if height + 0.5 < button_min:
				out.append("%s: button %.0f px < %.0f" % [where, height, button_min])
			if css_scale > 0.0:
				last_min_touch_px = height * css_scale if last_min_touch_px == 0.0 						else minf(last_min_touch_px, height * css_scale)
				if height * css_scale + 0.05 < MIN_TOUCH_CSS_PX:
					out.append("%s: touch target %.1f CSS px < %.0f" % [where, height * css_scale, MIN_TOUCH_CSS_PX])
			if String(c.theme_type_variation).begins_with("AnswerTile"):
				last_tiles += 1
				if height + 0.5 < tile_min:
					out.append("%s: answer tile %.0f px < %.0f" % [where, height, tile_min])
				if c.get_theme_font_size(&"font_size") != stem:
					out.append("%s: answer tile font %d != %d" % [where, c.get_theme_font_size(&"font_size"), stem])
		var size: int = _font_size(c)
		if size > 0:
			last_texts += 1
		if size > 0 and size < font_min:
			out.append("%s: font %d px < %d" % [where, size, font_min])
		if size > 0 and css_scale > 0.0:
			last_min_text_px = float(size) * css_scale if last_min_text_px == 0.0 					else minf(last_min_text_px, float(size) * css_scale)
			if float(size) * css_scale + 0.05 < MIN_TEXT_CSS_PX:
				out.append("%s: text %.1f CSS px < %.0f" % [where, float(size) * css_scale, MIN_TEXT_CSS_PX])
		if _checked_for_overflow(c) and not _in_scroll(c, root) and not view.encloses(c.get_global_rect()):
			out.append("%s: outside the view %s (view %s)" % [where, c.get_global_rect(), view.size])
		if (c is Button or c is Label) and c.get_combined_minimum_size().y > c.size.y + TOLERANCE_PX:
			out.append("%s: text taller than its box (%.0f > %.0f px)" % [where, c.get_combined_minimum_size().y, c.size.y])
		var spilled: float = _clipped_wrap_overflow(c)
		if spilled > TOLERANCE_PX:
			out.append("%s: wrapped text cut at the bottom (%.0f px more)" % [where, spilled])
		var broken: String = _broken_word(c)
		if not broken.is_empty():
			out.append("%s: word cut across lines \"%s\"" % [where, broken])
		var trimmed: String = _trimmed(c)
		if not trimmed.is_empty():
			out.append("%s: trimmed text \"%s\"" % [where, trimmed])
	for line: String in overlapping_siblings(root, vp):
		out.append("%s %s: %s" % [label, band, line])
	for line: String in overlapping_messages(root, vp):
		out.append("%s %s: %s" % [label, band, line])
	for line: String in toast_covers(root, vp):
		out.append("%s %s: %s" % [label, band, line])
	return out


## Font size of a control that shows text (0 when it shows none).
static func _font_size(c: Control) -> int:
	if c is Label:
		return c.get_theme_font_size(&"font_size") if not (c as Label).text.strip_edges().is_empty() else 0
	if c is Button:
		return c.get_theme_font_size(&"font_size") if not (c as Button).text.strip_edges().is_empty() else 0
	if c is LineEdit:
		return c.get_theme_font_size(&"font_size")
	if c is RichTextLabel:
		return c.get_theme_font_size(&"normal_font_size") if not (c as RichTextLabel).text.is_empty() else 0
	return 0


## Text, buttons, fields and bars must be inside the view; decoration (backdrops, art) may bleed off it.
static func _checked_for_overflow(c: Control) -> bool:
	return c is BaseButton or c is Label or c is RichTextLabel or c is LineEdit or c is Range or c is ScrollContainer


## Inside a ScrollContainer (reachable by scrolling; the scroll box itself is checked).
static func _in_scroll(c: Control, root: Node) -> bool:
	var p: Node = c.get_parent()
	while p != null and p != root.get_parent():
		if p is ScrollContainer:
			return true
		p = p.get_parent()
	return false


## The text of a single-line label/button that is cut by its width (clip or ellipsis), else "".
static func _trimmed(c: Control) -> String:
	var text: String = ""
	var font: Font = null
	var font_size: int = 0
	var available: float = c.size.x
	if c is Label:
		var l: Label = c as Label
		if l.autowrap_mode != TextServer.AUTOWRAP_OFF or (not l.clip_text
				and l.text_overrun_behavior == TextServer.OVERRUN_NO_TRIMMING):
			return ""
		text = l.tr(l.text) if l.can_auto_translate() else l.text
		font = l.get_theme_font(&"font")
		font_size = l.get_theme_font_size(&"font_size")
		var box: StyleBox = l.get_theme_stylebox(&"normal")
		if box != null:
			available -= box.get_margin(SIDE_LEFT) + box.get_margin(SIDE_RIGHT)
	elif c is Button:
		var b: Button = c as Button
		if b.autowrap_mode != TextServer.AUTOWRAP_OFF or (not b.clip_text
				and b.text_overrun_behavior == TextServer.OVERRUN_NO_TRIMMING):
			return ""
		text = b.tr(b.text) if b.can_auto_translate() else b.text
		font = b.get_theme_font(&"font")
		font_size = b.get_theme_font_size(&"font_size")
		var box: StyleBox = b.get_theme_stylebox(&"normal")
		if box != null:
			available -= box.get_margin(SIDE_LEFT) + box.get_margin(SIDE_RIGHT)
		if b.icon != null:
			available -= minf(float(b.get_theme_constant(&"icon_max_width")), float(b.icon.get_width())) \
					+ float(b.get_theme_constant(&"h_separation"))
	else:
		return ""
	if text.strip_edges().is_empty() or font == null:
		return ""
	var needed: float = font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1.0, font_size).x
	return text if needed > available + TOLERANCE_PX else ""


## Visible buttons of the same parent that overlap (a cell or tile grown by its text over its neighbour), one line each.
static func overlapping_siblings(root: Node, vp: Viewport) -> PackedStringArray:
	var out: PackedStringArray = []
	var by_parent: Dictionary = {}
	for node: Node in root.find_children("*", "BaseButton", true, false):
		var b: Control = node as Control
		if b.get_viewport() != vp or not b.is_visible_in_tree() or b.size.x <= 0.0 or b.size.y <= 0.0:
			continue
		var key: int = b.get_parent().get_instance_id()
		if not by_parent.has(key):
			by_parent[key] = []
		(by_parent[key] as Array).append(b)
	for group: Variant in by_parent.values():
		var list: Array = group as Array
		for i: int in list.size():
			for j: int in range(i + 1, list.size()):
				var a: Rect2 = (list[i] as Control).get_global_rect().grow(-TOLERANCE_PX)
				var c: Rect2 = (list[j] as Control).get_global_rect().grow(-TOLERANCE_PX)
				if a.intersects(c):
					out.append("%s and %s overlap" % [_short(root, list[i]), _short(root, list[j])])
	return out


## F135/F136 phone polish: visible interactive controls (buttons, check boxes, fields, sliders) of `root` in `vp` whose
## boxes intersect, whatever their parents (`overlapping_siblings` only compares buttons of one parent). A control cut by
## the edge of its scroll box keeps its whole box, so one half-hidden under a footer row is reported; a control wholly
## scrolled out of view is not shown at rest and is skipped. One line per pair (pairs of one parent are left to
## `overlapping_siblings`).
static func overlapping_controls(root: Node, vp: Viewport) -> PackedStringArray:
	var out: PackedStringArray = []
	var view: Rect2 = Rect2(Vector2.ZERO, Vector2(vp.size if vp is SubViewport else vp.get_visible_rect().size))
	var shown: Array[Control] = []
	for node: Node in root.find_children("*", "Control", true, false):
		var c: Control = node as Control
		if c.get_viewport() != vp or not c.is_visible_in_tree() or c.size.x <= 0.0 or c.size.y <= 0.0 \
				or not _interactive(c) or _under_interactive(c, root):
			continue
		var seen: Rect2 = c.get_global_rect().intersection(view)
		var p: Node = c.get_parent()
		while p != null and p != root.get_parent():
			if p is ScrollContainer:
				seen = seen.intersection((p as Control).get_global_rect())
			p = p.get_parent()
		if seen.size.x > TOLERANCE_PX and seen.size.y > TOLERANCE_PX:
			shown.append(c)
	for i: int in shown.size():
		for j: int in range(i + 1, shown.size()):
			var a: Control = shown[i]
			var b: Control = shown[j]
			if a.get_parent() == b.get_parent() or a.is_ancestor_of(b) or b.is_ancestor_of(a):
				continue
			var ra: Rect2 = a.get_global_rect().grow(-TOLERANCE_PX)
			var rb: Rect2 = b.get_global_rect().grow(-TOLERANCE_PX)
			if ra.intersects(rb):
				var both: Rect2 = ra.intersection(rb)
				out.append("%s and %s overlap (%.0f×%.0f px)" % [_short(root, a), _short(root, b), both.size.x,
						both.size.y])
	return out


## A control the student presses or types in (scroll bars belong to their scroll box and are left out).
static func _interactive(c: Control) -> bool:
	return c is BaseButton or c is LineEdit or c is TextEdit or c is Slider or c is SpinBox


static func _under_interactive(c: Control, root: Node) -> bool:
	var p: Node = c.get_parent()
	while p != null and p != root.get_parent():
		if p is Control and _interactive(p as Control):
			return true
		p = p.get_parent()
	return false


## Minimum contrast of a button icon on its own background (WCAG 1.4.11 non-text contrast).
const MIN_ICON_CONTRAST: float = 3.0
static var _icon_means: Dictionary = {}


## F135/F136 phone polish: every visible button of `root` in `vp` with words and an icon shows that icon in its current
## state (normal, pressed, disabled) — its mean colour times the theme `icon_<state>_color`, blended on the state's
## background, has ≥ 3:1 contrast. A white icon multiplied away on a light disabled background leaves an empty slot
## and pushes the words off centre ("   Tiếp"). One line per button.
static func hidden_icons(root: Node, vp: Viewport) -> PackedStringArray:
	var out: PackedStringArray = []
	for node: Node in root.find_children("*", "Button", true, false):
		var b: Button = node as Button
		if b.get_viewport() != vp or not b.is_visible_in_tree() or b.size.x <= 0.0 or b.icon == null \
				or b.text.strip_edges().is_empty():
			continue
		var state: String = "disabled" if b.disabled else ("pressed" if b.toggle_mode and b.button_pressed else "normal")
		var box: StyleBoxFlat = b.get_theme_stylebox(StringName(state)) as StyleBoxFlat
		var mean: Color = _icon_mean(b.icon)
		if box == null or mean.a <= 0.0:
			continue
		var ink: Color = mean * b.get_theme_color(StringName("icon_%s_color" % state))
		var bg: Color = _backdrop(b)
		if box.draw_center:
			bg = bg.lerp(Color(box.bg_color.r, box.bg_color.g, box.bg_color.b, 1.0), box.bg_color.a)
		var drawn: Color = bg.lerp(Color(ink.r, ink.g, ink.b, 1.0), clampf(ink.a, 0.0, 1.0))
		var ratio: float = _contrast(drawn, bg)
		if ratio + 0.005 < MIN_ICON_CONTRAST:
			out.append("%s: icon of \"%s\" (%s) hardly seen, contrast %.2f < %.1f" % [_short(root, b), b.tr(b.text),
					state, ratio, MIN_ICON_CONTRAST])
	return out


## The colour drawn behind `c`: the first filled panel among its ancestors (white when there is none).
static func _backdrop(c: Control) -> Color:
	var p: Node = c.get_parent()
	while p != null:
		if p is PanelContainer or p is Panel:
			var box: StyleBoxFlat = (p as Control).get_theme_stylebox(&"panel") as StyleBoxFlat
			if box != null and box.draw_center and box.bg_color.a > 0.0:
				var under: Color = _backdrop(p as Control) if box.bg_color.a < 1.0 else Color.WHITE
				return under.lerp(Color(box.bg_color.r, box.bg_color.g, box.bg_color.b, 1.0), box.bg_color.a)
		p = p.get_parent()
	return Color.WHITE


## Mean colour of the opaque pixels of `tex` (alpha 1; alpha 0 when it cannot be read), cached by path.
static func _icon_mean(tex: Texture2D) -> Color:
	var key: String = tex.resource_path if not tex.resource_path.is_empty() else str(tex.get_instance_id())
	if _icon_means.has(key):
		return _icon_means[key] as Color
	var img: Image = tex.get_image()
	var mean: Color = Color(0, 0, 0, 0)
	if img != null and not img.is_empty():
		if img.is_compressed():
			img.decompress()
		var sum: Vector3 = Vector3.ZERO
		var count: int = 0
		for y: int in img.get_height():
			for x: int in img.get_width():
				var px: Color = img.get_pixel(x, y)
				if px.a > 0.5:
					sum += Vector3(px.r, px.g, px.b)
					count += 1
		if count > 0:
			mean = Color(sum.x / count, sum.y / count, sum.z / count, 1.0)
	_icon_means[key] = mean
	return mean


static func _contrast(a: Color, b: Color) -> float:
	var la: float = _luminance(a)
	var lb: float = _luminance(b)
	return (maxf(la, lb) + 0.05) / (minf(la, lb) + 0.05)


static func _luminance(c: Color) -> float:
	var ch: Array[float] = []
	for v: float in [c.r, c.g, c.b]:
		ch.append(v / 12.92 if v <= 0.03928 else pow((v + 0.055) / 1.055, 2.4))
	return 0.2126 * ch[0] + 0.7152 * ch[1] + 0.0722 * ch[2]


## HUD toasts (F064-AC-21, F123-AC-16, STUDENT_GAME_UX_CORE S03 §6): a toast of a visible `ToastStack` of `root` in
## `vp` never covers another HUD element — a text, a button or a panel (the XP panel "40/120 XP", "Việc tiếp theo", the
## top bar, the side bar) outside the stack. One line per toast × covered control.
static func toast_covers(root: Node, vp: Viewport) -> PackedStringArray:
	var out: PackedStringArray = []
	var stacks: Array[Node] = root.find_children("ToastStack", "Control", true, false)
	if stacks.is_empty():
		return out
	var others: Array[Control] = []
	for node: Node in root.find_children("*", "Control", true, false):
		var c: Control = node as Control
		if c.get_viewport() != vp or not c.is_visible_in_tree() or c.size.x <= 0.0 or c.size.y <= 0.0:
			continue
		if c is BaseButton or c is PanelContainer or c is Range or (c is Label and not (c as Label).text.is_empty()):
			others.append(c)
	for stack_node: Node in stacks:
		var stack: Control = stack_node as Control
		if stack.get_viewport() != vp or not stack.is_visible_in_tree():
			continue
		for child: Node in stack.get_children():
			var toast: Control = child as Control
			if toast == null or not toast.is_visible_in_tree():
				continue
			var rt: Rect2 = toast.get_global_rect().grow(-TOLERANCE_PX)
			for c: Control in others:
				if stack.is_ancestor_of(c) or c == stack or c.is_ancestor_of(stack):
					continue
				if rt.intersects(c.get_global_rect().grow(-TOLERANCE_PX)):
					var both: Rect2 = rt.intersection(c.get_global_rect())
					out.append("toast %s covers %s (%.0f×%.0f px)" % [_short(root, toast), _short(root, c), both.size.x,
							both.size.y])
	return out


## F125 polish (STUDENT_GAME_UX_SOCIAL §7 MessageList): the message cards of every visible chat list of `root` in `vp`
## never overlap — each card (at least its own minimum height, the real text height) ends above the next one — so no
## card is drawn over another card's name row or time. One line per pair.
static func overlapping_messages(root: Node, vp: Viewport) -> PackedStringArray:
	var out: PackedStringArray = []
	var lists: Array[Node] = root.find_children("*", "ChatMessageList", true, false)
	if root is ChatMessageList:
		lists.append(root)
	for node: Node in lists:
		var list: ChatMessageList = node as ChatMessageList
		if list.get_viewport() != vp or not list.is_visible_in_tree():
			continue
		var shown: Array[ChatBubble] = []
		for b: ChatBubble in list.bubbles():
			if b.visible and b.message != null:
				shown.append(b)
		shown.sort_custom(func(a: ChatBubble, c: ChatBubble) -> bool: return a.position.y < c.position.y)
		for i: int in range(1, shown.size()):
			var above: ChatBubble = shown[i - 1]
			var below: ChatBubble = shown[i]
			var bottom: float = above.position.y + maxf(above.size.y, above.get_combined_minimum_size().y)
			if bottom > below.position.y + TOLERANCE_PX:
				out.append("%s: message \"%s\" is drawn %.0f px over \"%s\"" % [_short(root, list),
						above.shown_text().left(24), bottom - below.position.y, below.shown_text().left(24)])
	return out


## F125 polish (STUDENT_GAME_UX_SOCIAL §8 ResultScreen): the button row `footer` under the scroll box `scroll` never
## covers it, and every control of `keep` (what the student must read at once, e.g. the outcome and the score of a
## result) is wholly inside the part of `scroll` seen at rest — not cut by its bottom edge just above the buttons, nor
## hidden under them. The seen part is the scroll box clipped by the scroll boxes around it and by the view.
static func footer_cuts(scroll: ScrollContainer, footer: Control, keep: Array[Control], vp: Viewport,
		label: String) -> PackedStringArray:
	var out: PackedStringArray = []
	var seen: Rect2 = scroll.get_global_rect().intersection(
			Rect2(Vector2.ZERO, Vector2(vp.size if vp is SubViewport else vp.get_visible_rect().size)))
	var p: Node = scroll.get_parent()
	while p != null:
		if p is ScrollContainer:
			seen = seen.intersection((p as Control).get_global_rect())
		p = p.get_parent()
	if footer != null and footer.is_visible_in_tree():
		for node: Node in footer.find_children("*", "BaseButton", true, false):
			var b: Control = node as Control
			if b.is_visible_in_tree() and b.get_global_rect().grow(-TOLERANCE_PX).intersects(seen):
				out.append("%s: button %s covers the scroll box %s" % [label, b.name, seen])
	for c: Control in keep:
		if c == null or not c.is_visible_in_tree() or c.size.y <= 0.0:
			continue
		var r: Rect2 = c.get_global_rect()
		if r.end.y > seen.end.y + TOLERANCE_PX:
			out.append("%s: %s cut at the bottom of the scroll box (%.0f px hidden above the buttons)" % [label, c.name,
					r.end.y - maxf(seen.end.y, r.position.y)])
	return out


## A clipping, wrapping button (e.g. a picture tile): how much taller its wrapped text is than the room left under
## its top margin (0 when it fits or the button does not clip) — clipped text would lose its last lines.
static func _clipped_wrap_overflow(c: Control) -> float:
	if not c is Button:
		return 0.0
	var b: Button = c as Button
	if not b.clip_text or b.autowrap_mode == TextServer.AUTOWRAP_OFF or b.text.strip_edges().is_empty():
		return 0.0
	var box: StyleBox = b.get_theme_stylebox(&"normal")
	var margins: Vector2 = Vector2.ZERO
	var top_bottom: float = 0.0
	if box != null:
		margins.x = box.get_margin(SIDE_LEFT) + box.get_margin(SIDE_RIGHT)
		top_bottom = box.get_margin(SIDE_TOP) + box.get_margin(SIDE_BOTTOM)
	var font: Font = b.get_theme_font(&"font")
	if font == null:
		return 0.0
	var text: String = b.tr(b.text) if b.can_auto_translate() else b.text
	var needed: float = font.get_multiline_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, b.size.x - margins.x,
			b.get_theme_font_size(&"font_size"), -1, TextServer.BREAK_MANDATORY | TextServer.BREAK_WORD_BOUND).y
	return needed - (b.size.y - top_bottom)


## A word wider than the text width of a wrapping label/button (autowrap then cuts it inside the word), else "".
static func _broken_word(c: Control) -> String:
	var text: String = ""
	var available: float = c.size.x
	var box: StyleBox = null
	if c is Label:
		var l: Label = c as Label
		if l.autowrap_mode == TextServer.AUTOWRAP_OFF:
			return ""
		text = l.tr(l.text) if l.can_auto_translate() else l.text
		box = l.get_theme_stylebox(&"normal")
	elif c is Button:
		var b: Button = c as Button
		if b.autowrap_mode == TextServer.AUTOWRAP_OFF:
			return ""
		text = b.tr(b.text) if b.can_auto_translate() else b.text
		box = b.get_theme_stylebox(&"normal")
		if b.icon != null and b.icon_alignment != HORIZONTAL_ALIGNMENT_CENTER:
			available -= minf(float(b.get_theme_constant(&"icon_max_width")), float(b.icon.get_width())) \
					+ float(b.get_theme_constant(&"h_separation"))
	else:
		return ""
	if box != null:
		available -= box.get_margin(SIDE_LEFT) + box.get_margin(SIDE_RIGHT)
	var font: Font = c.get_theme_font(&"font")
	var font_size: int = c.get_theme_font_size(&"font_size")
	if font == null or text.strip_edges().is_empty():
		return ""
	for word: String in text.replace("\n", " ").split(" ", false):
		if font.get_string_size(word, HORIZONTAL_ALIGNMENT_LEFT, -1.0, font_size).x > available + TOLERANCE_PX:
			return word
	return ""


static func _short(root: Node, c: Node) -> String:
	return String(root.get_path_to(c))


## F099-AC-07: empty horizontal bands of the activity board. Every control showing something (text, button, bar,
## picture, Mây) of the board in viewport `vp` is projected on the vertical axis (content of a ScrollContainer clipped
## to its scroll box); no gap between two neighbouring contents — or from the last one to the bottom of the board — may
## be taller than `max_ratio` × the view height. Returns one line per band too tall.
static func empty_bands(root: Node, vp: Viewport, label: String, max_ratio: float = 0.25) -> PackedStringArray:
	var out: PackedStringArray = []
	var board: Control = _board(root, vp)
	if board == null:
		return PackedStringArray(["%s: no activity board" % label])
	var view_h: float = float(vp.size.y if vp is SubViewport else vp.get_visible_rect().size.y)
	var inner: Rect2 = board.get_global_rect()
	var box: StyleBox = board.get_theme_stylebox(&"panel")
	if box != null:
		inner = Rect2(inner.position + Vector2(box.get_margin(SIDE_LEFT), box.get_margin(SIDE_TOP)),
				inner.size - Vector2(box.get_margin(SIDE_LEFT) + box.get_margin(SIDE_RIGHT),
				box.get_margin(SIDE_TOP) + box.get_margin(SIDE_BOTTOM)))
	var spans: Array[Vector2] = []
	for node: Node in board.find_children("*", "Control", true, false):
		var c: Control = node as Control
		if c.get_viewport() != vp or not c.is_visible_in_tree() or c.size.x <= 0.0 or c.size.y <= 0.0 \
				or not _shows_content(c):
			continue
		var rect: Rect2 = c.get_global_rect()
		var scroll: ScrollContainer = _scroll_of(c, board)
		if scroll != null:
			rect = rect.intersection(scroll.get_global_rect())
		rect = rect.intersection(inner)
		if rect.size.y > 0.0:
			spans.append(Vector2(rect.position.y, rect.end.y))
	if spans.is_empty():
		return PackedStringArray(["%s: nothing shown on the board" % label])
	spans.sort_custom(func(a: Vector2, b: Vector2) -> bool: return a.x < b.x)
	var limit: float = max_ratio * view_h
	var reach: float = spans[0].y
	for i: int in range(1, spans.size()):
		var gap: float = spans[i].x - reach
		if gap > limit:
			out.append("%s: empty band %.0f px (%.0f%% of the view) at y=%.0f" % [label, gap, gap / view_h * 100.0, reach])
		reach = maxf(reach, spans[i].y)
	var tail: float = inner.end.y - reach
	if tail > limit:
		out.append("%s: empty band %.0f px (%.0f%% of the view) under the content" % [label, tail, tail / view_h * 100.0])
	last_largest_band = 0.0
	reach = spans[0].y
	for i: int in range(1, spans.size()):
		last_largest_band = maxf(last_largest_band, spans[i].x - reach)
		reach = maxf(reach, spans[i].y)
	last_largest_band = maxf(last_largest_band, inner.end.y - reach) / view_h
	return out


## Largest empty band of the last `empty_bands` call, as a share of the view height (for the evidence table).
static var last_largest_band: float = 0.0


static func _board(root: Node, vp: Viewport) -> Control:
	var nodes: Array[Node] = [root]
	nodes.append_array(root.find_children("*", "Control", true, false))
	for node: Node in nodes:
		var c: Control = node as Control
		if c != null and c.get_viewport() == vp and c.is_visible_in_tree() and c.theme_type_variation == &"ActivityBoard":
			return c
	return null


static func _shows_content(c: Control) -> bool:
	if c is Label:
		return not (c as Label).text.strip_edges().is_empty()
	if c is RichTextLabel:
		return not (c as RichTextLabel).text.is_empty()
	if c is TextureRect:
		return (c as TextureRect).texture != null
	return c is BaseButton or c is Range or c is LineEdit or c is CloudyMascot


static func _scroll_of(c: Control, stop: Node) -> ScrollContainer:
	var p: Node = c.get_parent()
	while p != null and p != stop:
		if p is ScrollContainer:
			return p as ScrollContainer
		p = p.get_parent()
	return null


## Control `c` takes a click, tap or keyboard focus (a locked or display-only control takes none).
static func _takes_input(c: Control) -> bool:
	return c.mouse_filter != Control.MOUSE_FILTER_IGNORE or c.focus_mode != Control.FOCUS_NONE


## Text lines cut by the edge of a scrolling `board` (review 2026-12-08, v4): every visible Label / RichTextLabel under
## `root` is either whole inside what `board` (and any scroll box between them) shows, or wholly out of view — never a
## line half shown. `skip` holds controls left out (a text that scrolls on purpose).
static func partial_text_problems(root: Control, board: ScrollContainer, where: String,
		skip: Array[Control] = []) -> PackedStringArray:
	var out: PackedStringArray = []
	for node: Node in root.find_children("*", "Control", true, false):
		var c: Control = node as Control
		if not (c is Label or c is RichTextLabel) or not c.is_visible_in_tree() or skip.has(c):
			continue
		if c is Label and (c as Label).text.is_empty():
			continue
		var shown: Rect2 = board.get_global_rect()
		var up: Node = c.get_parent()
		while up != null and up != board:
			if up is ScrollContainer:
				shown = shown.intersection((up as Control).get_global_rect())
			up = up.get_parent()
		var r: Rect2 = c.get_global_rect()
		var cut: Rect2 = r.intersection(shown)
		if cut.get_area() > TOLERANCE_PX * r.size.x and not shown.grow(TOLERANCE_PX).encloses(r):
			out.append("%s: text %s %s half shown in %s" % [where, c.name, r, shown])
	return out
