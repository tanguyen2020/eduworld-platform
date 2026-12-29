class_name AvatarPreview3D
extends SubViewportContainer
## One 3D preview of the student's character (F069-AC-07; STUDENT_GAME_UX_SOCIAL §3 "chỉ một AvatarPreview3D",
## STUDENT_GAME_UX §6): the F070 AvatarRig in its own SubViewport (≤ 512×512). The character is alive (breathes, blinks,
## looks around — CHARACTER_SYSTEM §4.3): while the preview can be seen it renders at LIVE_FPS, never at the full frame
## rate and never while hidden (NFR-COMP-001). With "Giảm chuyển động" it renders once per change: a new look
## (`show_config`) or a drag/turn. Display only: the look comes from the server's avatar config or a try-on draft built
## by the screen; nothing is saved here.

const TURN_STEP: float = PI / 6.0
const DRAG_TURN_FACTOR: float = 0.01
## STUDENT_GAME_UX "Xem trước 3D": 30 frames a second, nothing while not shown.
const LIVE_FPS: float = 30.0
## Longest side rendered (px): a larger preview renders at half, a third… and is scaled up.
const MAX_SIDE: int = 512
## Width (m) around the character always in the picture: a narrow preview steps back instead of cutting the arms off.
const MIN_WIDTH: float = 1.1

## Renders since the preview was created (tests: never above LIVE_FPS, none while hidden).
var render_requests: int = 0
var config: AvatarConfigModel = null
var _frame_time: float = 0.0
var _fov: float = 0.0

@onready var _viewport: SubViewport = $Viewport
@onready var _camera: Camera3D = $Viewport/Camera3D
@onready var _rig: AvatarBuilder = $Viewport/AvatarRig


func _ready() -> void:
	gui_input.connect(_on_gui_input)
	resized.connect(_on_resized)
	_fov = _camera.fov
	_on_resized()


func _process(delta: float) -> void:
	advance(delta)


## Clock of the live preview (called by `_process`; tests call it directly).
func advance(delta: float) -> void:
	if not is_visible_in_tree() or Settings.reduce_motion:
		return
	_frame_time += delta
	if _frame_time + 0.0001 >= 1.0 / LIVE_FPS:
		_frame_time = 0.0
		refresh()


## Draws `look` (missing visuals fall back to the default item of the slot, F070-AC-18).
func show_config(look: AvatarConfigModel, catalog: CharacterCatalogModel = null) -> void:
	if look == null:
		return
	config = look
	_rig.apply(look, catalog)
	refresh()


func turn(radians: float) -> void:
	_rig.rotation.y += radians
	refresh()


func _on_resized() -> void:
	stretch_shrink = maxi(1, ceili(maxf(size.x, size.y) / float(MAX_SIDE)))
	if size.x > 0.0:
		var tall: float = tan(deg_to_rad(_fov) * 0.5)
		var wide: float = MIN_WIDTH * 0.5 / _camera.position.z * size.y / size.x
		_camera.fov = rad_to_deg(atan(maxf(tall, wide))) * 2.0
	refresh()


## Asks the viewport for one new frame.
func refresh() -> void:
	if _viewport == null:
		return
	render_requests += 1
	_viewport.render_target_update_mode = SubViewport.UPDATE_ONCE


func is_continuous() -> bool:
	return _viewport != null and _viewport.render_target_update_mode == SubViewport.UPDATE_ALWAYS


func _on_gui_input(event: InputEvent) -> void:
	if event is InputEventScreenDrag:
		turn((event as InputEventScreenDrag).relative.x * DRAG_TURN_FACTOR)
	elif event is InputEventMouseMotion and (event as InputEventMouseMotion).button_mask != 0:
		turn((event as InputEventMouseMotion).relative.x * DRAG_TURN_FACTOR)
