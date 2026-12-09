class_name WorldLabelDeclutter
extends Node
## Keeps the floating zone labels (Label3D in the group `zone_label`, e.g. "Phòng thi", "Bảng tin sự kiện" of the Main
## Hub) from covering each other on screen (WORLD_DESIGN §4.1 rule "nhãn vùng không chồng nhau", 2026-12-08): the labels
## are projected with the active camera, nearest first; a label whose screen rectangle (plus `GAP_PX`) meets the rectangle
## of a nearer shown label is hidden, and shows again once it is clear by `HYSTERESIS_PX` more (no flicker while the
## camera moves). The Hub layout keeps every label clear at the default views (test_hub_label_layout); this guards every
## other camera angle the student orbits to. A label whose text would be drawn below the smallest body font of the band
## (too far away) is hidden too, never drawn tiny (2026-12-09). Rendering only: the interactable keeps working, no service is told (R1).
## Checked a few times per second, not per frame (same cadence as MarkerFader).

const GROUP: StringName = &"zone_label"
## Space kept between two labels on screen, in pixels of a 720-pixel-high window (scaled with the window height).
const GAP_PX: float = 16.0
## Extra space before a hidden label shows again.
const HYSTERESIS_PX: float = 6.0
const CHECK_INTERVAL_SEC: float = 0.1
const REFERENCE_HEIGHT: float = 720.0

## A label drawn smaller than this share of the readable floor shows again only above floor × (1 + this): no flicker.
const SIZE_HYSTERESIS: float = 0.05

## Labels hidden by this node (it only shows again what it hid itself): covered by a nearer label or too small.
var hidden: Array[Label3D] = []
## The subset of `hidden` hidden because their text is drawn below the readable floor.
var too_small: Array[Label3D] = []
## Smallest readable text in UI canvas px; < 0 = the smallest body font of the student's band (`density.<band>.font.small`,
## compact floor on a phone — CompactPolicy.font_floor). Tests set it.
var min_font_px: float = -1.0
var _accum: float = 0.0


func _ready() -> void:
	name = "LabelDeclutter"


func _process(delta: float) -> void:
	_accum += delta
	if _accum < CHECK_INTERVAL_SEC:
		return
	_accum = 0.0
	var camera: Camera3D = get_viewport().get_camera_3d() if get_viewport() != null else null
	if camera != null:
		refresh(camera)


## Readable floor of a label's glyphs in window pixels: the band's smallest body font (canvas px) scaled from the UI
## canvas (720 px high; `component.compact.logical_height` in compact mode) to the window height.
func floor_px(window_height: float) -> float:
	var canvas_px: float = min_font_px
	if canvas_px < 0.0:
		canvas_px = float(CompactPolicy.font_floor(AppState.grade_band, AppState.compact))
	var logical: float = float(UiTokens.COMPONENT_COMPACT_LOGICAL_HEIGHT) if AppState.compact else REFERENCE_HEIGHT
	return canvas_px * window_height / logical


## Applies the rules for `camera` (also used by tests): first the size (a label drawn below the readable floor is hidden,
## never drawn tiny), then the overlap (nearer readable label wins).
func refresh(camera: Camera3D) -> void:
	var window_height: float = camera.get_viewport().get_visible_rect().size.y
	var scale: float = window_height / REFERENCE_HEIGHT
	var readable_px: float = floor_px(window_height)
	var shown: Array[Rect2] = []
	for label: Label3D in labels_by_distance(get_tree(), camera, hidden):
		var rect: Rect2 = screen_rect(label, camera)
		var was_small: bool = label in too_small
		var need: float = readable_px * (1.0 + SIZE_HYSTERESIS) if was_small else readable_px
		var small: bool = rect.has_area() and screen_font_px(label, rect) < need
		if small != was_small:
			if small:
				too_small.append(label)
			else:
				too_small.erase(label)
		var was_hidden: bool = label in hidden
		var margin: float = (GAP_PX + (HYSTERESIS_PX if was_hidden and not was_small else 0.0)) * scale
		var blocked: bool = small or (rect.has_area() and _meets(rect.grow(margin), shown))
		if blocked and not was_hidden:
			label.visible = false
			hidden.append(label)
		elif not blocked and was_hidden:
			label.visible = true
			hidden.erase(label)
		if not blocked and rect.has_area():
			shown.append(rect)
	for i: int in range(hidden.size() - 1, -1, -1):
		if not is_instance_valid(hidden[i]):
			hidden.remove_at(i)
	for i: int in range(too_small.size() - 1, -1, -1):
		if not is_instance_valid(too_small[i]) or not too_small[i] in hidden:
			too_small.remove_at(i)


## Size of the label's font on screen (window px) for its projected rectangle `rect` (screen_rect).
static func screen_font_px(label: Label3D, rect: Rect2) -> float:
	var box: Rect2 = text_box(label)
	if box.size.y <= 0.0:
		return 0.0
	return float(label.font_size) * label.pixel_size * rect.size.y / box.size.y


## The zone labels whose parent chain is shown (a hidden board takes its label away), nearest to `camera` first.
static func labels_by_distance(tree: SceneTree, camera: Camera3D, hidden_too: Array[Label3D] = []) -> Array[Label3D]:
	var out: Array[Label3D] = []
	for node: Node in tree.get_nodes_in_group(GROUP):
		var label: Label3D = node as Label3D
		if label == null or not label.is_inside_tree():
			continue
		var parent: Node3D = label.get_parent() as Node3D
		if parent != null and not parent.is_visible_in_tree():
			continue
		if not label.visible and not label in hidden_too:
			continue
		out.append(label)
	var eye: Vector3 = camera.global_position
	out.sort_custom(func(a: Label3D, b: Label3D) -> bool:
		return a.global_position.distance_squared_to(eye) < b.global_position.distance_squared_to(eye))
	return out


## Text block of `label` in its own plane (metres, before node scale): x/y extents of the drawn glyphs + outline.
## A billboard Label3D reports a cube AABB (its largest half-extent on every axis, so it holds the text at any turn):
## its x extent is the text width (a one-line label is wider than tall), the height comes from the font metrics.
static func text_box(label: Label3D) -> Rect2:
	var box: AABB = label.get_aabb()
	if label.billboard == BaseMaterial3D.BILLBOARD_DISABLED:
		return Rect2(box.position.x, box.position.y, box.size.x, box.size.y)
	var font: Font = label.font
	if font == null:
		var theme: Theme = ThemeDB.get_project_theme()
		font = theme.default_font if theme != null and theme.default_font != null else ThemeDB.fallback_font
	var lines: int = label.atr(label.text).count("\n") + 1
	var height: float = (float(lines) * font.get_height(label.font_size) + float(lines - 1) * label.line_spacing
			+ float(label.outline_size)) * label.pixel_size
	var center_y: float = label.offset.y * label.pixel_size
	return Rect2(box.position.x, center_y - height * 0.5, box.size.x, height)


## Screen rectangle (pixels) of a `label` seen by `camera`; empty when it is behind the camera.
static func screen_rect(label: Label3D, camera: Camera3D) -> Rect2:
	var box: Rect2 = text_box(label)
	var origin: Vector3 = label.global_position
	if camera.is_position_behind(origin):
		return Rect2()
	var basis: Basis = camera.global_transform.basis.orthonormalized()
	var scale: Vector3 = label.global_transform.basis.get_scale()
	var right: Vector3 = basis.x
	var up: Vector3 = basis.y
	if label.billboard == BaseMaterial3D.BILLBOARD_DISABLED:
		right = label.global_transform.basis.x.normalized()
		up = label.global_transform.basis.y.normalized()
	elif label.billboard == BaseMaterial3D.BILLBOARD_FIXED_Y:
		right = Vector3(basis.x.x, 0.0, basis.x.z).normalized()
		up = Vector3.UP
	var rect: Rect2 = Rect2()
	var first: bool = true
	for x: float in [box.position.x, box.end.x]:
		for y: float in [box.position.y, box.end.y]:
			var corner: Vector3 = origin + right * x * scale.x + up * y * scale.y
			if camera.is_position_behind(corner):
				return Rect2()
			var p: Vector2 = camera.unproject_position(corner)
			if first:
				rect = Rect2(p, Vector2.ZERO)
				first = false
			else:
				rect = rect.expand(p)
	return rect


static func _meets(rect: Rect2, others: Array[Rect2]) -> bool:
	for other: Rect2 in others:
		if rect.intersects(other):
			return true
	return false
