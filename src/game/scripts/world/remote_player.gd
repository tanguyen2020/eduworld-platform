class_name RemotePlayer
extends Node3D
## Another student in the hub (GODOT_ARCHITECTURE §3 `RemotePlayer.tscn`; F092-AC-13, AC-15, AC-16, AC-21): the avatar
## built by AvatarBuilder from `PublicPlayer.avatar_config`, the nickname above the head and the emotes it plays.
## Only nickname and avatar are shown — no real name, school or class (R16). Position, yaw and animation come from
## the Interpolator (display only, R5). Pooled by RemotePlayerSync; `fade_out()` hides it in 0.3 s before reuse.
## Level of detail (PERFORMANCE_BUDGET §5, §13): `full` draws the avatar and animates every frame; beyond 30 m the
## animation advances every few frames; `impostor` replaces the avatar by a light stand-in. F138: a textured avatar
## draws its LOD0/LOD1/LOD2 by distance and gives way to the impostor past the last LOD distance by itself
## (visibility ranges, CHARACTER_SYSTEM §4.2: impostor > 30 m). F138-4: RemotePlayerSync draws the impostors of the
## F068 avatars in one MultiMesh (`batched_impostor`, own Impostor node hidden), and the nickname is shown only while
## the avatar is drawn (not on an impostor: far players carry no name tag).

signal fade_completed(eid: int)

## F092-AC-13 / GAME_NETWORKING §5.2: fade-out of a player who left.
const FADE_SEC: float = 0.3
## Frames between two animation updates of a far player (> ANIM_LOD_DISTANCE).
const FAR_ANIM_EVERY: int = 4
## A faster move between two frames is a correction or a respawn, not a stride (m/s).
const MAX_STRIDE_SPEED: float = CharacterDefaults.RUN_SPEED * 1.6
## Seconds the shown speed takes to follow the real one (snapshots arrive in steps).
const SPEED_SMOOTH: float = 0.12
## F140-AC-06: a student sits from inside the area of the seat, so the body the server relays is at most this far from it
## (radius of the seat areas 0.9 m + the body, on the ground plane).
const SEAT_REACH: float = 1.3
const SIT: String = "sit"

enum Lod { FULL, FAR, IMPOSTOR }

var eid: int = -1
var player: PublicPlayerModel = null
var lod: Lod = Lod.FULL
## F138-4: true when RemotePlayerSync draws this player's impostor in its shared MultiMesh.
var batched_impostor: bool = false
var fading: bool = false
var _fade_left: float = 0.0
var _anim_frame: int = 0
var _far_delta: float = 0.0
var _speed: float = 0.0
var _seated: bool = false
var _avatar_home: Vector3 = Vector3.ZERO
var _nickname_home: Vector3 = Vector3.ZERO

@onready var avatar: AvatarBuilder = $AvatarRig as AvatarBuilder
@onready var anim_driver: AnimDriver = $AnimDriver as AnimDriver
@onready var nickname_label: Label3D = $Nickname as Label3D
@onready var impostor: MeshInstance3D = $Impostor as MeshInstance3D
@onready var animation_tree: AnimationTree = $AnimationTree as AnimationTree


func _ready() -> void:
	_avatar_home = avatar.position
	_nickname_home = nickname_label.position
	# A nickname is never a translation key.
	nickname_label.auto_translate_mode = Node.AUTO_TRANSLATE_MODE_DISABLED
	# Font, size and colours from the generated Theme/tokens (R32), never literals in the scene.
	var theme: Theme = load(UiTokens.BASE_THEME_PATH) as Theme
	if theme != null and theme.default_font != null:
		nickname_label.font = theme.default_font
	nickname_label.font_size = UiTokens.SIZE_FONT_36
	nickname_label.outline_size = UiTokens.SIZE_BORDER_4
	nickname_label.modulate = UiTokens.COLOR_TEXT_ON_ACCENT
	nickname_label.outline_modulate = UiTokens.COLOR_SURFACE_HUD
	impostor.visible = false
	if avatar.textured:
		avatar.set_far_cutoff(CharacterDefaults.LOD_DISTANCES[CharacterDefaults.LOD_DISTANCES.size() - 1])
		_set_impostor(false)


## Shows `who` (pool reuse): avatar, nickname, visible, opaque.
func setup(entity_id: int, who: PublicPlayerModel, catalog: CharacterCatalogModel) -> void:
	eid = entity_id
	player = who
	name = "Remote_%d" % entity_id
	fading = false
	_fade_left = 0.0
	_speed = 0.0
	_leave_seat()
	_set_transparency(0.0)
	nickname_label.text = who.nickname
	apply_avatar(catalog)
	visible = true


## `hub.player.appearance_changed` / first build: the avatar from the public config (default look without one).
func apply_avatar(catalog: CharacterCatalogModel) -> void:
	var config: AvatarConfigModel = player.avatar() if player != null else null
	if config != null:
		avatar.apply(config, catalog)


## Interpolated state of this frame (`Interpolator.sample_at`). The walk / run clip plays at the real speed between two
## frames `delta` apart, so the feet do not slide at a joystick speed between walk and run.
func apply_state(state: Dictionary, delta: float = 0.0) -> void:
	if state.is_empty() or fading:
		return
	var to: Vector3 = state["p"] as Vector3
	if delta > 0.0:
		var moved: float = Vector2(to.x - position.x, to.z - position.z).length() / delta
		if moved <= MAX_STRIDE_SPEED:
			_speed = lerpf(_speed, moved, clampf(delta / SPEED_SMOOTH, 0.0, 1.0))
			anim_driver.set_ground_speed(_speed)
	position = to
	avatar.rotation.y = float(state["yaw"])
	if String(state["anim"]) == SIT:
		_take_seat()
	else:
		_leave_seat()
	if lod != Lod.IMPOSTOR:
		anim_driver.set_locomotion(String(state["anim"]))


## Sitting is local display (F140-AC-06, no seat in the messages): the relayed position is where the student stood when
## they sat down. The avatar and its name move onto the nearest seat within reach, like `PlayerController.sit_at`.
func _take_seat() -> void:
	var seat: Interactable = _seat_near()
	if seat == null:
		_leave_seat()
		return
	_seated = true
	avatar.global_position = PlayerController.seat_pivot(seat, avatar)
	var shift: Vector3 = avatar.position - _avatar_home
	nickname_label.position = _nickname_home + shift


func _leave_seat() -> void:
	if not _seated:
		return
	_seated = false
	avatar.position = _avatar_home
	nickname_label.position = _nickname_home


func _seat_near() -> Interactable:
	var best: Interactable = null
	var reach: float = SEAT_REACH * SEAT_REACH
	for node: Node in get_tree().get_nodes_in_group(Interactable.SEAT_GROUP):
		var seat: Interactable = node as Interactable
		var away: Vector3 = seat.global_position - global_position
		var d: float = away.x * away.x + away.z * away.z
		if d <= reach:
			reach = d
			best = seat
	return best


func play_emote(emote_id: String) -> void:
	if lod == Lod.IMPOSTOR:
		return
	var visual: ItemVisual = ItemVisual.load_item(emote_id)
	anim_driver.play_emote(emote_id, visual.emote_clip if visual != null else null)


func set_lod(next: Lod) -> void:
	if next == lod:
		return
	lod = next
	var full_avatar: bool = next != Lod.IMPOSTOR
	avatar.visible = full_avatar
	nickname_label.visible = full_avatar
	_set_impostor(not full_avatar)
	animation_tree.active = full_avatar
	animation_tree.callback_mode_process = AnimationMixer.ANIMATION_CALLBACK_MODE_PROCESS_MANUAL if next == Lod.FAR \
			else AnimationMixer.ANIMATION_CALLBACK_MODE_PROCESS_IDLE


## True when this player shows an impostor (IMPOSTOR level, or a textured avatar past its last LOD).
func impostor_shown() -> bool:
	return lod == Lod.IMPOSTOR or avatar.textured


## F138-4: RemotePlayerSync batches (true) or not (false) the impostor of this player.
func set_impostor_batched(on: bool) -> void:
	if on == batched_impostor:
		return
	batched_impostor = on
	_set_impostor(lod == Lod.IMPOSTOR)


## The impostor of an IMPOSTOR player is always drawn (by this node, or by the sync's MultiMesh when batched); a
## textured avatar also shows its own past its last LOD (F138).
func _set_impostor(forced: bool) -> void:
	var far: bool = avatar.textured and not forced
	impostor.visible = (forced and not (batched_impostor and not avatar.textured)) or avatar.textured
	impostor.visibility_range_begin = CharacterDefaults.LOD_DISTANCES[CharacterDefaults.LOD_DISTANCES.size() - 1] if far else 0.0


func fade_out() -> void:
	fading = true
	# A leaving impostor fades on its own node (the MultiMesh instance cannot fade).
	set_impostor_batched(false)
	_fade_left = FADE_SEC


func _process(delta: float) -> void:
	if lod == Lod.FAR and animation_tree.active:
		_far_delta += delta
		_anim_frame += 1
		if _anim_frame >= FAR_ANIM_EVERY:
			animation_tree.advance(_far_delta)
			_anim_frame = 0
			_far_delta = 0.0
	if not fading:
		return
	_fade_left -= delta
	_set_transparency(clampf(1.0 - _fade_left / FADE_SEC, 0.0, 1.0))
	if _fade_left <= 0.0:
		fading = false
		visible = false
		fade_completed.emit(eid)


func _set_transparency(value: float) -> void:
	for node: Node in find_children("*", "GeometryInstance3D", true, false):
		(node as GeometryInstance3D).transparency = value
	nickname_label.transparency = value
