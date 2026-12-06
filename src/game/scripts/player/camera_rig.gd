class_name CameraRig
extends Node3D
## Third-person camera of the local player (F062-AC-02): yaw on this node, pitch and distance on the SpringArm3D
## child (collision-aware). PC: hold the right mouse button (`camera_rotate`) and move to orbit, wheel to zoom
## (`camera_zoom_in/out`). Touch: a one-finger drag outside the joystick/HUD orbits ("vuốt camera"). Movement is
## relative to `yaw()`. Reduced motion (Settings) disables nothing here: there is no camera shake in F062.
## F148 (CHARACTER_SYSTEM §3): distance and pitch stay in `camera_distance` / `camera_pitch` (CharacterDefaults, R33);
## the SpringArm3D masks the physics layer `camera_block` only (Player.tscn; the invisible zone boundary walls are not on
## it) and sweeps a sphere of radius `camera_collision_margin`, so the camera centre keeps that distance from every
## visible surface; while that sphere touches the bounds of the local avatar grown to the rig pivot (the camera pushed
## onto the player by a wall) the avatar is hidden from the camera with its shadow kept (AvatarBuilder.set_camera_hidden). Display only:
## nothing is sent, other players see the avatar as usual.

signal avatar_visibility_changed(hidden: bool)

@export var spring_arm: SpringArm3D = null
@export var mouse_sensitivity: float = 0.005
@export var touch_sensitivity: float = 0.008
@export var zoom_step: float = 0.5

## The local player's avatar (PlayerController sets it); null = no hiding.
var avatar: AvatarBuilder = null
## True while the camera sphere touches the avatar bounds (the avatar is hidden from the camera).
var avatar_hidden: bool = false
var _rotating: bool = false
var _camera: Camera3D = null
## Bounds of the avatar meshes in the avatar's space; recomputed when the avatar is rebuilt.
var _avatar_bounds: AABB = AABB()
var _bounds_dirty: bool = true


func _ready() -> void:
	# After the SpringArm3D child has placed the camera in the same physics frame.
	process_physics_priority = 1
	if spring_arm == null:
		return
	spring_arm.spring_length = CharacterDefaults.CAMERA_DISTANCE_DEFAULT
	var sphere: SphereShape3D = SphereShape3D.new()
	sphere.radius = CharacterDefaults.CAMERA_COLLISION_MARGIN
	spring_arm.shape = sphere
	# The sphere keeps the distance; a margin on top would count it twice.
	spring_arm.margin = 0.0
	spring_arm.rotation.x = clampf(spring_arm.rotation.x, deg_to_rad(CharacterDefaults.CAMERA_PITCH_MIN_DEG),
			deg_to_rad(CharacterDefaults.CAMERA_PITCH_MAX_DEG))
	for child: Node in spring_arm.get_children():
		if child is Camera3D:
			_camera = child as Camera3D


func yaw() -> float:
	return rotation.y


func set_yaw(value: float) -> void:
	rotation.y = wrapf(value, -PI, PI)


func pitch() -> float:
	return spring_arm.rotation.x if spring_arm != null else 0.0


## Rotates by a screen delta in pixels (`sensitivity` rad/px); pitch is clamped to `camera_pitch`.
func orbit(delta_px: Vector2, sensitivity: float) -> void:
	set_yaw(rotation.y - delta_px.x * sensitivity)
	if spring_arm != null:
		spring_arm.rotation.x = clampf(spring_arm.rotation.x - delta_px.y * sensitivity,
				deg_to_rad(CharacterDefaults.CAMERA_PITCH_MIN_DEG), deg_to_rad(CharacterDefaults.CAMERA_PITCH_MAX_DEG))


## Changes the chosen distance, clamped to `camera_distance` (a wall may still shorten the arm for a while).
func zoom(steps: float) -> void:
	if spring_arm != null:
		spring_arm.spring_length = clampf(spring_arm.spring_length + steps * zoom_step,
				CharacterDefaults.CAMERA_DISTANCE_MIN, CharacterDefaults.CAMERA_DISTANCE_MAX)


## The local avatar this camera may hide (PlayerController). Its rebuilds (outfit change) refresh the bounds.
func set_avatar(value: AvatarBuilder) -> void:
	if avatar != null and avatar.avatar_built.is_connected(_on_avatar_built):
		avatar.avatar_built.disconnect(_on_avatar_built)
		avatar.set_camera_hidden(false)
	avatar = value
	_bounds_dirty = true
	if avatar != null:
		avatar.avatar_built.connect(_on_avatar_built)
		avatar.set_camera_hidden(avatar_hidden)


## True when a sphere of radius `margin` at `camera_pos` touches the box `bounds` (world space).
static func camera_touches_avatar(camera_pos: Vector3, bounds: AABB, margin: float) -> bool:
	var closest: Vector3 = camera_pos.clamp(bounds.position, bounds.end)
	return camera_pos.distance_squared_to(closest) <= margin * margin


## The avatar bounds in world space, grown to this rig's pivot (the point the camera orbits, just above the head of the
## chibi avatar): a camera pushed onto the pivot by a wall sees nothing but the top of the head, so it counts as touching
## the avatar (F148 [Confirmed — owner "chốt hết"]). Empty without an avatar in the tree.
func avatar_bounds_world() -> AABB:
	if avatar == null or not avatar.is_inside_tree():
		return AABB()
	if _bounds_dirty:
		_avatar_bounds = avatar.visual_bounds()
		_bounds_dirty = not _avatar_bounds.has_volume()
	if not _avatar_bounds.has_volume():
		return AABB()
	return (avatar.global_transform * _avatar_bounds).expand(global_position)


## Hides (true) or shows the local avatar for this camera; one `avatar_visibility_changed` per change.
func set_avatar_hidden(hidden: bool) -> void:
	if hidden == avatar_hidden:
		return
	avatar_hidden = hidden
	if avatar != null:
		avatar.set_camera_hidden(hidden)
	avatar_visibility_changed.emit(hidden)


func _physics_process(_delta: float) -> void:
	if avatar == null or _camera == null:
		return
	var bounds: AABB = avatar_bounds_world()
	set_avatar_hidden(bounds.has_volume() and camera_touches_avatar(_camera.global_position, bounds,
			CharacterDefaults.CAMERA_COLLISION_MARGIN))


func _on_avatar_built(_config: AvatarConfigModel) -> void:
	_bounds_dirty = true


func _unhandled_input(event: InputEvent) -> void:
	if event.is_action_pressed("camera_rotate"):
		_rotating = true
	elif event.is_action_released("camera_rotate"):
		_rotating = false
	elif event.is_action_pressed("camera_zoom_in"):
		zoom(-1.0)
	elif event.is_action_pressed("camera_zoom_out"):
		zoom(1.0)
	elif event is InputEventMouseMotion and _rotating:
		orbit((event as InputEventMouseMotion).relative, mouse_sensitivity)
	elif event is InputEventScreenDrag:
		orbit((event as InputEventScreenDrag).relative, touch_sensitivity)
