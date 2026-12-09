extends GdUnitTestSuite
## WORLD_DESIGN §4.1 "nhãn vùng không chồng nhau" (hubui 2026-12-08): the floating labels of the Main Hub boards
## ("Phòng thi", "Bảng tin sự kiện", "Bảng Nhà trường giao") never cover each other on screen at the default Hub camera
## views — the review shots of tools/capture_hub.gd (`overview`, `player`) and the real third-person camera at the
## default spawn (`spawn`, from Player.tscn + CharacterDefaults) — on PC (1280×720) and phones held sideways (844×390,
## 640×360), in Vietnamese and English, with every board shown (the school board too: worst case). The layout alone keeps
## them clear; WorldLabelDeclutter hides the farther of two labels at any other angle, and any label drawn below the
## smallest body font of the band (g1_3, g6_7; compact floor on a phone) — every label left on screen is readable.

const ZONE: String = "res://scenes/world/zones/main_hub/Zone.tscn"
const PLAYER: String = "res://scenes/character/Player.tscn"
## Same shots as tools/capture_hub.gd SHOTS: name → [position, look-at target, vertical FOV].
const SHOTS: Dictionary = {
	"overview": [Vector3(0, 21, 31), Vector3(0, 0, -5), 55.0],
	"player": [Vector3(0, 3.4, 15.5), Vector3(0, 1.4, 4), 60.0],
}
const SIZES: Array[Vector2i] = [Vector2i(1280, 720), Vector2i(844, 390), Vector2i(640, 360)]
const LOCALES: PackedStringArray = ["vi-VN", "en-US"]
const BANDS: PackedStringArray = ["g1_3", "g6_7"]

var _locale: String = ""
var _ports: Array[SubViewport] = []
var _band: String = ""
var _compact: bool = false
var _summary: PackedStringArray = []


func before_test() -> void:
	_locale = String(Settings.locale)
	_band = AppState.grade_band
	_compact = AppState.compact


func after_test() -> void:
	Settings.set_locale(_locale, false)
	AppState.set_grade_band(_band)
	AppState.set_compact(_compact)
	for port: SubViewport in _ports:
		if is_instance_valid(port):
			port.free()
	_ports.clear()


## A non-interactive Hub (no player, no service call; every board shown) in a window of `size`, with a free camera.
func _hub(size: Vector2i) -> Array:
	var port: SubViewport = SubViewport.new()
	_ports.append(port)
	port.size = size
	port.render_target_update_mode = SubViewport.UPDATE_DISABLED
	add_child(port)
	var zone: ZoneRoot = (load(ZONE) as PackedScene).instantiate() as ZoneRoot
	zone.interactive = false
	port.add_child(zone)
	# The test drives the declutter of the zone itself (refresh), not its timer.
	(zone.get_node("LabelDeclutter") as Node).set_process(false)
	var camera: Camera3D = Camera3D.new()
	zone.add_child(camera)
	camera.make_current()
	await await_idle_frame()
	await await_idle_frame()
	return [zone, camera]


## The real game camera at the default spawn: the Player.tscn rig (offset, spring-arm pitch, FOV) at its default distance.
func _spawn_view(zone: ZoneRoot) -> Array:
	var player: Node3D = (load(PLAYER) as PackedScene).instantiate() as Node3D
	var rig: Node3D = player.get_node("CameraRig") as Node3D
	var arm: Node3D = rig.get_node("SpringArm3D") as Node3D
	var cam: Camera3D = arm.get_node("Camera3D") as Camera3D
	var pivot: Vector3 = zone.find_spawn(zone.default_spawn).global_position + rig.position
	var eye: Vector3 = pivot + arm.transform.basis * Vector3(0.0, 0.0, CharacterDefaults.CAMERA_DISTANCE_DEFAULT)
	var fov: float = cam.fov
	player.free()
	return [eye, pivot, fov]


func _place(camera: Camera3D, view: Array) -> void:
	camera.fov = float(view[2])
	camera.global_position = view[0] as Vector3
	camera.look_at(view[1] as Vector3, Vector3.UP)


func _rects(zone: ZoneRoot, camera: Camera3D) -> Dictionary:
	var out: Dictionary = {}
	var declutter: WorldLabelDeclutter = zone.get_node("LabelDeclutter") as WorldLabelDeclutter
	for label: Label3D in WorldLabelDeclutter.labels_by_distance(zone.get_tree(), camera, declutter.hidden):
		if zone.is_ancestor_of(label):
			out[String(label.get_parent().get_parent().name)] = WorldLabelDeclutter.screen_rect(label, camera)
	return out


func test_hub_board_labels_do_not_overlap_at_the_default_views() -> void:
	for locale: String in LOCALES:
		Settings.set_locale(locale, false)
		for size: Vector2i in SIZES:
			# A phone held sideways (short side < 500) runs in compact mode (CompactPolicy, F125).
			AppState.set_compact(size.y < 500)
			var made: Array = await _hub(size)
			var zone: ZoneRoot = made[0] as ZoneRoot
			var camera: Camera3D = made[1] as Camera3D
			var views: Dictionary = SHOTS.duplicate()
			views["spawn"] = _spawn_view(zone)
			for view_name: String in views:
				_place(camera, views[view_name] as Array)
				var rects: Dictionary = _rects(zone, camera)
				var where: String = "%s %s %dx%d %s" % [view_name, locale, size.x, size.y, str(rects)]
				assert_int(rects.size()).override_failure_message("labels seen: " + where).is_equal(3)
				var gap: float = WorldLabelDeclutter.GAP_PX * float(size.y) / WorldLabelDeclutter.REFERENCE_HEIGHT
				# A label drawn below the band's smallest body font is hidden; the labels left are readable and never
				# overlap (where two readable labels would touch, the nearer stays and the farther is hidden).
				var declutter: WorldLabelDeclutter = zone.get_node("LabelDeclutter") as WorldLabelDeclutter
				for band: String in BANDS:
					AppState.set_grade_band(band)
					_reset(declutter)
					declutter.refresh(camera)
					var floor_px: float = declutter.floor_px(float(size.y))
					var at: String = "%s %s: floor %.1f px" % [band, where, floor_px]
					var small_seen: PackedStringArray = []
					var shown: Dictionary = {}
					for label: Label3D in WorldLabelDeclutter.labels_by_distance(zone.get_tree(), camera, declutter.hidden):
						var rect: Rect2 = WorldLabelDeclutter.screen_rect(label, camera)
						var font_px: float = WorldLabelDeclutter.screen_font_px(label, rect)
						var board: String = String(label.get_parent().get_parent().name)
						assert_bool(rect.has_area()).override_failure_message("empty rect %s: %s" % [board, at]).is_true()
						if label in declutter.too_small:
							small_seen.append("%s %.1f" % [board, font_px])
							assert_float(font_px).override_failure_message("hidden but readable %s: %s" % [board, at]) \
									.is_less(floor_px)
						elif label in declutter.hidden:
							continue  # hidden for overlap: checked below
						else:
							assert_bool(label.visible).override_failure_message("%s hidden: %s" % [board, at]).is_true()
							assert_float(font_px).override_failure_message("tiny %s %.1f px: %s" % [board, font_px, at]) \
									.is_greater_equal(floor_px)
							for other: String in shown:
								assert_bool(rect.grow(gap).intersects(shown[other] as Rect2)).override_failure_message(
										"%s overlaps %s: %s" % [board, other, at]).is_false()
							shown[board] = rect
					# A readable label hidden for overlap really touches a nearer shown one (the nearer label wins).
					for label: Label3D in declutter.hidden:
						if label in declutter.too_small:
							continue
						var hidden_rect: Rect2 = WorldLabelDeclutter.screen_rect(label, camera).grow(gap)
						var touches: bool = false
						for other: String in shown:
							touches = touches or hidden_rect.intersects(shown[other] as Rect2)
						assert_bool(touches).override_failure_message("hidden for nothing %s: %s" % [label.get_path(), at]) \
								.is_true()
					if view_name == "player" and size.y == 720:
						# The review shot: "Phòng thi" (near) stays readable; for lớp 1–3 "Bảng tin sự kiện" (far) is hidden.
						assert_array(shown.keys()).override_failure_message("near board hidden: " + at).contains(["ExamBoard"])
						if band == "g1_3":
							assert_array(shown.keys()).override_failure_message("tiny board shown: " + at).not_contains(["EventBoard"])
					_summary.append("%s %s %dx%d %s: small %s" % [view_name, locale, size.x, size.y, band, str(small_seen)])
			(made[0] as Node).get_parent().free()
			await await_idle_frame()
	print("hub labels: ", "\n".join(_summary))


## Shows again what the declutter hid (each default view starts from a fresh state, no hysteresis carried over).
func _reset(declutter: WorldLabelDeclutter) -> void:
	for label: Label3D in declutter.hidden:
		label.visible = true
	declutter.hidden.clear()
	declutter.too_small.clear()


## A label too far away for the band's smallest body font is hidden (never drawn tiny) and shows again when near.
func test_a_label_drawn_below_the_smallest_body_font_is_hidden() -> void:
	Settings.set_locale("vi-VN", false)
	AppState.set_grade_band("g1_3")
	var made: Array = await _hub(Vector2i(1280, 720))
	var zone: ZoneRoot = made[0] as ZoneRoot
	var camera: Camera3D = made[1] as Camera3D
	var declutter: WorldLabelDeclutter = zone.get_node("LabelDeclutter") as WorldLabelDeclutter
	var title: Label3D = zone.get_node("Interactables/ExamBoard/Board/Title") as Label3D
	# The floor is the band's smallest body font (canvas px of the 720-px UI canvas = window px at 1280×720).
	assert_float(declutter.floor_px(720.0)).is_equal(float(CompactPolicy.font_floor("g1_3", false)))
	var toward: Vector3 = Vector3(0.0, 0.0, 1.0)
	_place(camera, [title.global_position + toward * 3.0, title.global_position, 60.0])
	declutter.refresh(camera)
	assert_bool(title.visible).is_true()
	_place(camera, [title.global_position + toward * 40.0, title.global_position, 60.0])
	declutter.refresh(camera)
	assert_bool(title.visible).is_false()
	assert_array(declutter.too_small).contains([title])
	assert_float(WorldLabelDeclutter.screen_font_px(title, WorldLabelDeclutter.screen_rect(title, camera))).is_less(
			declutter.floor_px(720.0))
	_place(camera, [title.global_position + toward * 3.0, title.global_position, 60.0])
	declutter.refresh(camera)
	assert_bool(title.visible).is_true()
	assert_array(declutter.too_small).not_contains([title])
	# A phone in compact mode measures against the compact canvas (540 px high) and the compact font floor.
	AppState.set_compact(true)
	assert_float(declutter.floor_px(390.0)).is_equal_approx(
			float(CompactPolicy.font_floor("g1_3", true)) * 390.0 / float(UiTokens.COMPONENT_COMPACT_LOGICAL_HEIGHT), 0.01)

func test_declutter_hides_the_farther_label_and_shows_it_again() -> void:
	Settings.set_locale("vi-VN", false)
	var made: Array = await _hub(Vector2i(1280, 720))
	var zone: ZoneRoot = made[0] as ZoneRoot
	var camera: Camera3D = made[1] as Camera3D
	var near: Label3D = zone.get_node("Interactables/ExamBoard/Board/Title") as Label3D
	var far: Label3D = zone.get_node("Interactables/EventBoard/Board/Title") as Label3D
	# Line the two titles up: the camera on the line through both, a little behind the nearer one.
	var from_far: Vector3 = (near.global_position - far.global_position).normalized()
	_place(camera, [near.global_position + from_far * 8.0, far.global_position, 60.0])
	var declutter: WorldLabelDeclutter = zone.get_node("LabelDeclutter") as WorldLabelDeclutter
	# Overlap only: no size floor here (the size rule has its own test).
	declutter.min_font_px = 0.0
	declutter.refresh(camera)
	assert_bool(near.visible).is_true()
	assert_bool(far.visible).is_false()
	assert_array(declutter.hidden).contains_exactly([far])
	# Turn to a default view: both clear again, the hidden one comes back.
	_place(camera, SHOTS["overview"] as Array)
	declutter.refresh(camera)
	assert_bool(far.visible).is_true()
	assert_array(declutter.hidden).is_empty()


func test_a_label_behind_the_camera_or_of_a_hidden_board_is_left_alone() -> void:
	Settings.set_locale("vi-VN", false)
	var made: Array = await _hub(Vector2i(844, 390))
	var zone: ZoneRoot = made[0] as ZoneRoot
	var camera: Camera3D = made[1] as Camera3D
	var title: Label3D = zone.get_node("Interactables/ExamBoard/Board/Title") as Label3D
	_place(camera, [title.global_position + Vector3(0.0, 0.0, -3.0), title.global_position + Vector3(0.0, 0.0, -10.0), 60.0])
	assert_bool(WorldLabelDeclutter.screen_rect(title, camera).has_area()).is_false()
	zone.hide_interactable(zone.get_node("Interactables/SchoolAssignmentsBoard") as Interactable)
	_place(camera, SHOTS["player"] as Array)
	var names: Array = _rects(zone, camera).keys()
	assert_array(names).not_contains(["SchoolAssignmentsBoard"])


## The height of a billboard label comes from the font metrics: the font the rule measures with is the one the label
## draws with (its width matches the drawn text width of the label's own box).
func test_text_box_matches_the_drawn_text() -> void:
	for locale: String in LOCALES:
		Settings.set_locale(locale, false)
		var made: Array = await _hub(Vector2i(1280, 720))
		var zone: ZoneRoot = made[0] as ZoneRoot
		for node: Node in zone.get_tree().get_nodes_in_group(WorldLabelDeclutter.GROUP):
			var label: Label3D = node as Label3D
			if not zone.is_ancestor_of(label):
				continue
			var font: Font = ThemeDB.get_project_theme().default_font if label.font == null else label.font
			var drawn: float = (font.get_string_size(label.atr(label.text), HORIZONTAL_ALIGNMENT_LEFT, -1,
					label.font_size).x + float(label.outline_size)) * label.pixel_size
			var box: Rect2 = WorldLabelDeclutter.text_box(label)
			assert_float(box.size.x).override_failure_message("%s %s: box %.3f, drawn %.3f" % [locale, label.get_path(),
					box.size.x, drawn]).is_between(drawn * 0.9, drawn * 1.1)
			assert_float(box.size.y).is_between(label.font_size * label.pixel_size, box.size.x)
