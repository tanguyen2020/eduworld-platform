class_name TapToMove
extends Node
## "Bấm-để-đi" (STUDENT_GAME_UX §4, S03 §10, F062-AC-02): only for grade band `g1_3`. A tap/click on the ground (not
## on the HUD — the HUD consumes its own input first) sets a destination; the controller walks there. Dragging is
## camera/joystick input, not a tap.
## F140-AC-03 (WORLD_RENDERING §10): on a zone with a baked navmesh (a region of the world's navigation map under the
## tap) the destination snaps to the closest navmesh point — a tap on a slide or a bench walks to the nearest walkable
## spot, never onto its roof — and the walk follows the navmesh path around fences and equipment; a zone without a
## navmesh keeps the straight walk. Display/movement only, no rule (AGENTS R1).

signal target_set(position: Vector3)
signal target_cleared()

const ENABLED_BANDS: PackedStringArray = ["g1_3"]
const RAY_LENGTH: float = 200.0
## A press that moves more than this (px) before release is a drag, not a tap.
const TAP_MAX_TRAVEL_PX: float = 16.0
const ARRIVE_DISTANCE: float = 0.4
## A path corner counts as passed this close (m, horizontal): small, so the walk never cuts the 0.4 m navmesh clearance
## around fences and equipment (capsule radius 0.35 m).
const WAYPOINT_REACHED: float = 0.1

@export var camera: Camera3D = null

var enabled: bool = false
var has_target: bool = false
var target: Vector3 = Vector3.ZERO
## Navigation map to plan on (tests); invalid = the navigation map of the controlled body's world.
var navigation_map: RID = RID()
## The navmesh path to the target (empty on a zone without navmesh: straight walk).
var path: PackedVector3Array = PackedVector3Array()
var _path_index: int = 0
var _needs_path: bool = false
var _press_position: Vector2 = Vector2.ZERO
var _pressed: bool = false


static func is_enabled_for(band: String) -> bool:
	return band in ENABLED_BANDS


func set_band(band: String) -> void:
	enabled = is_enabled_for(band)
	if not enabled:
		clear()


func set_target(point: Vector3) -> void:
	if not enabled:
		return
	target = point
	path = PackedVector3Array()
	_path_index = 0
	_needs_path = false
	var map: RID = _map()
	if map.is_valid() and NavigationServer3D.map_get_closest_point_owner(map, point).is_valid():
		target = NavigationServer3D.map_get_closest_point(map, point)
		_needs_path = true
	has_target = true
	target_set.emit(target)


func clear() -> void:
	path = PackedVector3Array()
	_needs_path = false
	if has_target:
		has_target = false
		target_cleared.emit()


## Horizontal direction (unit or zero) from `from` to the next corner of the path (or straight to the target without a
## navmesh); clears the target on arrival.
func direction_from(from: Vector3) -> Vector3:
	if not has_target:
		return Vector3.ZERO
	if _needs_path:
		_plan(from)
	var to_target: Vector3 = Vector3(target.x - from.x, 0.0, target.z - from.z)
	if to_target.length() <= ARRIVE_DISTANCE:
		clear()
		return Vector3.ZERO
	if path.is_empty():
		return to_target.normalized()
	while _path_index < path.size() - 1 and _flat_distance(path[_path_index], from) <= WAYPOINT_REACHED:
		_path_index += 1
	var corner: Vector3 = path[_path_index]
	var delta: Vector3 = Vector3(corner.x - from.x, 0.0, corner.z - from.z)
	return delta.normalized() if delta.length() > 0.001 else to_target.normalized()


## Plans the navmesh path from `from` (snapped to the navmesh) to the target.
func _plan(from: Vector3) -> void:
	_needs_path = false
	var map: RID = _map()
	if not map.is_valid():
		return
	var start: Vector3 = NavigationServer3D.map_get_closest_point(map, from)
	path = NavigationServer3D.map_get_path(map, start, target, true)
	_path_index = mini(1, maxi(path.size() - 1, 0))


func _map() -> RID:
	if navigation_map.is_valid():
		return navigation_map
	var body: Node3D = get_parent() as Node3D
	if body != null and body.is_inside_tree():
		return body.get_world_3d().navigation_map
	return RID()


static func _flat_distance(a: Vector3, b: Vector3) -> float:
	return Vector2(a.x - b.x, a.z - b.z).length()


func _unhandled_input(event: InputEvent) -> void:
	if not enabled:
		return
	var pressed: bool = false
	var released: bool = false
	var position: Vector2 = Vector2.ZERO
	if event is InputEventScreenTouch:
		pressed = (event as InputEventScreenTouch).pressed
		released = not pressed
		position = (event as InputEventScreenTouch).position
	elif event is InputEventMouseButton and (event as InputEventMouseButton).button_index == MOUSE_BUTTON_LEFT:
		pressed = (event as InputEventMouseButton).pressed
		released = not pressed
		position = (event as InputEventMouseButton).position
	else:
		return
	if pressed:
		_pressed = true
		_press_position = position
	elif released and _pressed:
		_pressed = false
		if position.distance_to(_press_position) <= TAP_MAX_TRAVEL_PX:
			_tap(position)


func _tap(screen_position: Vector2) -> void:
	if camera == null or not camera.is_inside_tree():
		return
	var from: Vector3 = camera.project_ray_origin(screen_position)
	var to: Vector3 = from + camera.project_ray_normal(screen_position) * RAY_LENGTH
	var query: PhysicsRayQueryParameters3D = PhysicsRayQueryParameters3D.create(from, to)
	var hit: Dictionary = camera.get_world_3d().direct_space_state.intersect_ray(query)
	if not hit.is_empty():
		set_target(hit["position"] as Vector3)
