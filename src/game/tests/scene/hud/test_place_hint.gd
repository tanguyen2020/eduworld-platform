extends GdUnitTestSuite
## WORLD_DESIGN §4.1 "tên nơi gần người chơi" (hubhint, owner "chốt hết" 2026-12-10): on a phone the floating board labels
## of the Main Hub are hidden when drawn below the band font (WorldLabelDeclutter), so the HUD shows the name of the place
## the player stands next to — the same translation key as its world label, with its icon — in a chip beside the action
## button. It appears inside the interaction area, hides outside it, the nearest named place wins when two areas
## overlap (the action button follows the same place), and the chip stays inside the safe area and covers no HUD control
## (joystick, top bar, side bar, chat / action / home row, emote button) at 640×360, 740×360, 844×390 and 1280×720 for
## the bands g1_3 and g6_7, in Vietnamese and English.

const ZONE: String = "res://scenes/world/zones/main_hub/Zone.tscn"
const HUD: String = "res://scenes/ui/hud/MainHud.tscn"
const WHEEL: String = "res://scenes/character/EmoteWheel.tscn"
## Free point of the Main Hub out of reach of every anchor (test_interactable WALK_OFF).
const WALK_OFF: Vector3 = Vector3(0.0, 0.2, 18.0)
const SIZES: Array[Vector2i] = [Vector2i(640, 360), Vector2i(740, 360), Vector2i(844, 390), Vector2i(1280, 720)]
const BANDS: PackedStringArray = ["g1_3", "g6_7"]
const LOCALES: PackedStringArray = ["vi-VN", "en-US"]
## The longest names of the Hub boards (vi "Bảng Nhà trường giao", en "School Assignments Board") and "Phòng thi".
const NAMES: Dictionary = {
	"ui.hub.board.school_assignments": "res://resources/ui/icons/assignments.svg",
	"ui.hub.board.exam_sessions": "res://resources/ui/icons/area_exam.svg",
}

var _band: String = ""
var _locale: String = ""
var _compact: bool = false
var _flags: Dictionary = {}
var _hints: Array[Array] = []


func before_test() -> void:
	_band = AppState.grade_band
	_locale = String(Settings.locale)
	_compact = AppState.compact
	_flags = AppState.feature_flags
	_hints.clear()
	AppState.spawn_point_id = ""
	Settings.set_locale("vi-VN", false)


func after_test() -> void:
	AppState.set_grade_band(_band)
	AppState.set_compact(_compact)
	AppState.feature_flags = _flags
	Settings.set_locale(_locale, false)
	get_tree().root.content_scale_factor = 1.0


func _zone() -> Array:
	var runner: GdUnitSceneRunner = scene_runner(ZONE)
	await runner.simulate_frames(2)
	var zone: ZoneRoot = runner.scene() as ZoneRoot
	zone.place_hint_changed.connect(func(key: String, icon: Texture2D) -> void: _hints.append([key, icon]))
	zone.player.global_position = WALK_OFF
	await AwaitUntil.physics_ticks(AwaitUntil.OVERLAP_TICKS)
	return [runner, zone]


func test_hint_appears_near_a_board_and_hides_far_away() -> void:
	var made: Array = await _zone()
	var runner: GdUnitSceneRunner = made[0] as GdUnitSceneRunner
	var zone: ZoneRoot = made[1] as ZoneRoot
	var exam: Interactable = zone.get_node("Interactables/ExamBoard") as Interactable
	assert_str(exam.place_name_key()).is_equal("ui.hub.board.exam_sessions")
	# Same key as the world label of the board (one string for both).
	assert_str(exam.place_name_key()).is_equal((exam.get_node("Board/Title") as Label3D).text)
	zone.player.global_position = exam.global_position + Vector3(0.0, 0.2, 0.5)
	await AwaitUntil.physics_ticks(AwaitUntil.OVERLAP_TICKS)
	assert_bool(exam.player_inside).is_true()
	assert_array(_hints).is_not_empty()
	assert_str(String(_hints.back()[0])).is_equal("ui.hub.board.exam_sessions")
	assert_object(_hints.back()[1]).is_not_null()
	assert_object(zone.hinted).is_same(exam)
	zone.player.global_position = WALK_OFF
	await AwaitUntil.physics_ticks(AwaitUntil.OVERLAP_TICKS)
	assert_bool(exam.player_inside).is_false()
	assert_str(String(_hints.back()[0])).is_equal("")
	assert_object(_hints.back()[1]).is_null()
	assert_object(zone.hinted).is_null()


func test_an_anchor_without_a_zone_label_gives_no_hint() -> void:
	var made: Array = await _zone()
	var zone: ZoneRoot = made[1] as ZoneRoot
	for node: Node in zone.find_children("*", "Interactable", true, false):
		var item: Interactable = node as Interactable
		var labelled: bool = not item.find_children("*", "Label3D", true, false).filter(
				func(l: Node) -> bool: return l.is_in_group(WorldLabelDeclutter.GROUP)).is_empty()
		assert_bool(item.place_name_key().is_empty()).override_failure_message(item.interactable_id).is_equal(not labelled)


func test_nearest_named_place_wins_where_two_areas_overlap() -> void:
	var made: Array = await _zone()
	var runner: GdUnitSceneRunner = made[0] as GdUnitSceneRunner
	var zone: ZoneRoot = made[1] as ZoneRoot
	var exam: Interactable = zone.get_node("Interactables/ExamBoard") as Interactable
	var events: Interactable = zone.get_node("Interactables/EventBoard") as Interactable
	# The event board stands 2.5 m east of the exam board: their 4 m areas overlap between them.
	events.global_position = exam.global_position + Vector3(2.5, 0.0, 0.0)
	await AwaitUntil.physics_ticks(AwaitUntil.OVERLAP_TICKS)
	zone.player.global_position = exam.global_position + Vector3(0.8, 0.2, 0.6)
	await AwaitUntil.physics_ticks(AwaitUntil.OVERLAP_TICKS)
	assert_bool(exam.player_inside and events.player_inside).override_failure_message("in both areas").is_true()
	assert_str(String(_hints.back()[0])).is_equal("ui.hub.board.exam_sessions")
	assert_object(zone.focused).is_same(exam)
	zone.player.global_position = exam.global_position + Vector3(1.7, 0.2, 0.6)
	await AwaitUntil.physics_ticks(AwaitUntil.OVERLAP_TICKS)
	assert_bool(exam.player_inside and events.player_inside).override_failure_message("still in both").is_true()
	assert_str(String(_hints.back()[0])).is_equal("ui.hub.board.events")
	assert_object(zone.hinted).is_same(events)
	# One hint at a time: the action button acts on the same place the chip names.
	assert_object(zone.focused).is_same(events)


func test_hud_chip_shows_the_translated_name_and_icon() -> void:
	var runner: GdUnitSceneRunner = scene_runner(HUD)
	await runner.simulate_frames(2)
	var hud: CanvasLayer = runner.scene() as CanvasLayer
	var chip: PlaceHintChip = hud.call("place_hint") as PlaceHintChip
	assert_bool(chip.visible).is_false()
	hud.call("set_place_hint", "ui.hub.board.exam_sessions", load(NAMES["ui.hub.board.exam_sessions"]) as Texture2D)
	await runner.simulate_frames(2)
	assert_bool(chip.visible).is_true()
	assert_str(chip.shown_text()).is_equal("Phòng thi")
	assert_object(chip.icon).is_not_null()
	# Information only: never takes a tap or the focus (the joystick and the buttons keep them).
	assert_int(chip.mouse_filter).is_equal(Control.MOUSE_FILTER_IGNORE)
	assert_int(chip.focus_mode).is_equal(Control.FOCUS_NONE)
	# Looks like information, not a button (coordinator review 2026-12-10): the dark HUD info panel of the left column
	# with its white HUD text, no button anywhere inside, every part ignoring the mouse.
	assert_str(String(chip.theme_type_variation)).is_equal("HudPanel")
	assert_str(String(chip.name_label().theme_type_variation)).is_equal("HudLabel")
	assert_str(String(chip.theme_type_variation)).is_equal(String((hud.find_child("NextStep", true, false) as Control).theme_type_variation))
	assert_array(chip.find_children("*", "BaseButton", true, false)).is_empty()
	for node: Node in chip.find_children("*", "Control", true, false):
		assert_int((node as Control).mouse_filter).override_failure_message(String(node.name)).is_equal(Control.MOUSE_FILTER_IGNORE)
	hud.call("set_place_hint", "", null)
	assert_bool(chip.visible).is_false()


func test_chip_fits_the_safe_area_and_covers_no_hud_control() -> void:
	# The density Theme of each band and compact mode, as the game attaches it (ThemeService on the window).
	AppState.start_ui(get_tree().root)
	var runner: GdUnitSceneRunner = scene_runner(HUD)
	await runner.simulate_frames(2)
	var hud: CanvasLayer = runner.scene() as CanvasLayer
	# Phone layout: the joystick shows (touch screen) and the emote button of its own layer sits on the right edge.
	var joystick: Control = hud.find_child("Joystick", true, false) as Control
	joystick.visible = true
	var layer: CanvasLayer = CanvasLayer.new()
	layer.layer = 3
	add_child(layer)
	var wheel: EmoteWheel = (load(WHEEL) as PackedScene).instantiate() as EmoteWheel
	layer.add_child(wheel)
	var clear: Array[Control] = [wheel.touch_button()]
	hud.set("keep_clear", clear)
	hud.call("set_context_action", "board.exam_sessions", "ui.hub.action.read")
	var chip: PlaceHintChip = hud.call("place_hint") as PlaceHintChip
	var root_size: Vector2i = get_tree().root.size
	for size: Vector2i in SIZES:
		get_tree().root.size = size
		# As OrientationGuard does on a phone: compact Theme + the logical canvas of CompactPolicy.
		var compact: bool = CompactPolicy.is_compact(Vector2(size))
		AppState.set_compact(compact)
		get_tree().root.content_scale_factor = CompactPolicy.content_scale(Vector2(size), Vector2(1280, 720), compact)
		for locale: String in LOCALES:
			Settings.set_locale(locale, false)
			for band_name: String in BANDS:
				AppState.set_grade_band(band_name)
				for key: String in NAMES:
					hud.call("set_place_hint", key, load(NAMES[key]) as Texture2D)
					await runner.simulate_frames(8)
					_check(hud, chip, "%dx%d %s %s %s" % [size.x, size.y, locale, band_name, key], band_name, compact)
	AppState.set_compact(false)
	get_tree().root.content_scale_factor = 1.0
	get_tree().root.size = root_size
	layer.free()


func _check(hud: CanvasLayer, chip: PlaceHintChip, at: String, band_name: String, compact: bool) -> void:
	assert_bool(chip.is_visible_in_tree()).override_failure_message(at).is_true()
	# The layout rectangle (the pop-in zoom only scales it around its centre for 0.2 s).
	var rect: Rect2 = Rect2((chip.get_parent() as Control).get_global_rect().position + chip.position, chip.size)
	var safe: Rect2 = hud.call("safe_rect") as Rect2
	assert_bool(safe.encloses(rect)).override_failure_message("%s: chip %s outside safe %s" % [at, rect, safe]).is_true()
	for other: Rect2 in hud.call("place_hint_avoid") as Array[Rect2]:
		assert_bool(rect.intersects(other)).override_failure_message("%s: chip %s covers %s" % [at, rect, other]).is_false()
	# Next to the action button: it touches the bottom-right group (chat, action, home) — beside it, at most the chat
	# button between, or right above it — and shares the action button's line or the line above.
	var action: Rect2 = (hud.find_child("ContextActionButton", true, false) as Control).get_global_rect()
	var group: Rect2 = (hud.find_child("BottomRight", true, false) as Control).get_global_rect()
	var gap: float = float(UiTokens.SIZE_SPACE_16)
	assert_bool(group.grow(gap).intersects(rect)).override_failure_message("%s: chip %s away from the action group %s" % [at,
			rect, group]).is_true()
	var by_action: bool = rect.end.y >= action.position.y - gap and rect.position.y <= action.end.y
	assert_bool(by_action).override_failure_message("%s: chip %s not by the action button %s" % [at, rect, action]).is_true()
	# Readable: the band body font (never below the band floor), the whole name on one line, never cut.
	var name_label: Label = chip.name_label()
	var font: Font = name_label.get_theme_font(&"font")
	var px: int = name_label.get_theme_font_size(&"font_size")
	assert_int(px).override_failure_message("%s: font %d px" % [at, px]).is_greater_equal(CompactPolicy.font_floor(band_name, compact))
	var needed: float = font.get_string_size(chip.shown_text(), HORIZONTAL_ALIGNMENT_LEFT, -1.0, px).x
	assert_float(rect.size.x).override_failure_message("%s: name needs %s px, chip %s" % [at, needed, rect.size.x]) \
			.is_greater(needed)
	assert_int(name_label.autowrap_mode).override_failure_message("%s: chip wraps" % at).is_equal(TextServer.AUTOWRAP_OFF)
	var box: StyleBox = chip.get_theme_stylebox(&"panel")
	var line: float = maxf(font.get_height(px), float(UiTokens.COMPONENT_ICON_SIZE) * 2.0)
	assert_float(rect.size.y).override_failure_message("%s: chip %s taller than one line (%s)" % [at, rect.size.y, line]) \
			.is_less(line + font.get_height(px) + (box.get_minimum_size().y if box != null else 0.0))
