class_name NpcAnchor
extends Interactable
## NPC of a zone (WORLD_DESIGN §2.3, WORLD_RENDERING §9, F071 T037): an Interactable of kind `npc` carrying the stable
## `npc_id` (`npc.mr_numbers`). Name and dialogue come from the server (`getNpcDialogue`), never from the scene (R2).
## Display (F067, F068; F138-AC-28 hybrid, spec Clarifications 2026-12-04): the NPC has the release look of the
## students — the `kid_base` AvatarRig (never the textured kit) with the skinned NPC body `body_variants` chosen from
## `npc_id` (so an NPC keeps its look: nón lá, mũ bưu tá, khăn đóng are part of the body), the F068 expression face
## with its blink, and the AnimDriver playing the release clip set `anim_kid_a` (the baked F068 clips without it);
## the idle clip starts at a phase from `npc_id` so NPCs do not move in step. Like the avatars, the ink outline pass
## is drawn only within the first `chr_lod_distances` distance of the camera (F138-4, RemotePlayerSync.outline_at).
## Life (CHARACTER_SYSTEM §4.3; display only, local to this client): within `npc_notice_distance` the NPC turns to the
## student, stepping on the spot while it turns, and waves once per `npc_greet_cooldown`; past the second distance it
## turns back to its place; it speaks (`say`) while the DialogueBubble shows its line. No logic beyond ACTIVE_DISTANCE.
## "Giảm chuyển động": it faces the student at once and moves its mouth, no steps, wave or gestures.

## WORLD_RENDERING §9: NPC logic runs only this close to the student.
const ACTIVE_DISTANCE: float = 25.0
const GROUP: StringName = &"npc"
const GREETING: String = "emote_wave"
## Angle (rad) to the student under which the NPC does not bother to turn, and the one at which a turn is finished.
const TURN_FROM: float = 0.35
const TURN_DONE: float = 0.02
## Ground speed the steps of a turn look like (m/s): feet at `CharacterDefaults.NPC_TURN_SPEED` around the body axis.
const TURN_STEP_SPEED: float = 1.2
## Seconds a line is spoken: per character, within limits (the student reads it at about this pace).
const TALK_PER_CHAR: float = 0.06
const TALK_MIN: float = 1.2
const TALK_MAX: float = 7.0

@export var npc_id: String = ""
## Villager bodies for an `npc_id` without a body of its own (`look_path`); display only.
@export var body_variants: Array[Mesh] = []

var rig: AvatarBuilder = null
var anim_driver: AnimDriver = null
var _phase_done: bool = false
var _home_yaw: float = 0.0
var _noticed: bool = false
var _turning: bool = false
var _greet_left: float = 0.0
var _greet_due: bool = false
var _talk_left: float = 0.0


func _init() -> void:
	kind = "npc"
	prompt_key = "ui.world.npc.talk"


func _ready() -> void:
	super._ready()
	add_to_group(GROUP)
	rig = get_node_or_null(^"AvatarRig") as AvatarBuilder
	anim_driver = get_node_or_null(^"AnimDriver") as AnimDriver
	if rig != null and rig.body_mesh != null:
		if ResourceLoader.exists(look_path(npc_id)):
			rig.body_mesh.mesh = load(look_path(npc_id)) as Mesh
		elif not body_variants.is_empty():
			rig.body_mesh.mesh = body_variants[variant_index(npc_id, body_variants.size())]
	if rig != null:
		_home_yaw = rig.rotation.y
	set_process(rig != null)


func _process(delta: float) -> void:
	if not _phase_done:
		_phase_done = true
		start_idle_phase()
	var camera: Camera3D = get_viewport().get_camera_3d() if is_inside_tree() else null
	if camera != null:
		update_outline(camera.global_position)
	advance(delta)


## One frame of the NPC's life (called by `_process`; tests call it directly).
func advance(delta: float) -> void:
	if rig == null or anim_driver == null:
		return
	_greet_left = maxf(0.0, _greet_left - delta)
	if _talk_left > 0.0:
		_talk_left -= delta
		if _talk_left <= 0.0:
			stop_talking()
	var student: Node3D = get_tree().get_first_node_in_group(PLAYER_GROUP) as Node3D
	var away: float = INF if student == null else global_position.distance_to(student.global_position)
	# Past ACTIVE_DISTANCE nothing runs, not even the fidget of the driver.
	anim_driver.fidgets = away <= ACTIVE_DISTANCE
	if away > ACTIVE_DISTANCE:
		return
	if not _noticed and away <= CharacterDefaults.NPC_NOTICE_DISTANCE:
		_noticed = true
		_greet_due = _greet_left <= 0.0
	elif _noticed and away > CharacterDefaults.NPC_FORGET_DISTANCE:
		_noticed = false
		_greet_due = false
	var to: Vector3 = to_local(student.global_position)
	_turn(atan2(-to.x, -to.z) if _noticed else _home_yaw, delta)
	if _greet_due and not _turning and _talk_left <= 0.0:
		_greet_due = false
		_greet_left = CharacterDefaults.NPC_GREET_COOLDOWN
		if not Settings.reduce_motion:
			var visual: ItemVisual = ItemVisual.load_item(GREETING)
			anim_driver.play_emote(GREETING, visual.emote_clip if visual != null else null)


## Turns the character (not the anchor) to `yaw`; it walks on the spot meanwhile unless it is speaking or waving.
func _turn(yaw: float, delta: float) -> void:
	var left: float = angle_difference(rig.rotation.y, yaw)
	if not _turning and absf(left) < TURN_FROM:
		return
	if Settings.reduce_motion:
		rig.rotation.y = yaw
		_turning = false
		return
	_turning = absf(left) > TURN_DONE
	rig.rotation.y += clampf(left, -CharacterDefaults.NPC_TURN_SPEED * delta, CharacterDefaults.NPC_TURN_SPEED * delta)
	if _turning and anim_driver.state in [AnimDriver.IDLE, AnimDriver.LOOK_AROUND]:
		anim_driver.set_ground_speed(TURN_STEP_SPEED)
		anim_driver.set_locomotion(String(AnimDriver.WALK))
	elif not _turning and anim_driver.state == AnimDriver.WALK:
		anim_driver.set_locomotion(String(AnimDriver.IDLE))


## The NPC speaks a line of `characters` letters: open mouth and explaining hands, for about the time it takes to read.
func say(characters: int) -> void:
	if rig == null or anim_driver == null:
		return
	_talk_left = clampf(float(characters) * TALK_PER_CHAR, TALK_MIN, TALK_MAX)
	rig.set_expression(KidSkeleton.DEFAULT_EXPRESSION)
	rig.set_speaking(true)
	if not Settings.reduce_motion:
		anim_driver.start_talking()


func stop_talking() -> void:
	_talk_left = 0.0
	if rig != null:
		rig.set_speaking(false)
	if anim_driver != null:
		anim_driver.stop_talking()


func is_talking() -> bool:
	return _talk_left > 0.0


## DialogueBubble → the NPC of the current zone with this `id`: speaks a line of `characters` letters, 0 stops it.
static func speak(tree: SceneTree, id: String, characters: int) -> void:
	for node: Node in tree.get_nodes_in_group(GROUP):
		var npc: NpcAnchor = node as NpcAnchor
		if npc == null or npc.npc_id != id:
			continue
		if characters > 0:
			npc.say(characters)
		else:
			npc.stop_talking()


## Moves the idle clip to a phase from `npc_id` (the tree must have run once, so this happens on the first frame).
func start_idle_phase() -> void:
	var tree: AnimationTree = get_node_or_null(^"AnimationTree") as AnimationTree
	if tree == null or not tree.active or anim_driver == null or anim_driver.animation_player == null:
		return
	var idle: StringName = StringName("%s/%s" % [AnimDriver.LIBRARY, AnimDriver.IDLE])
	var machine: AnimationNodeStateMachinePlayback = anim_driver.playback()
	if machine != null and anim_driver.animation_player.has_animation(idle):
		machine.start(AnimDriver.IDLE, true)
		tree.advance(0.0)  # the machine enters the state on this step and drops its time
		tree.advance(float(variant_index(npc_id, 100)) / 100.0 * anim_driver.animation_player.get_animation(idle).length)


## Draws the ink outline only when `viewer` is within the first `chr_lod_distances` distance (F138-4).
func update_outline(viewer: Vector3) -> void:
	if rig != null:
		rig.set_outline(RemotePlayerSync.outline_at(global_position.distance_to(viewer)))


## Baked body of a named NPC (WORLD_DESIGN §2.3): `npc.robo_ben` → chr_npc_robo_ben_a.res.
static func look_path(id: String) -> String:
	return "%s/chr_npc_%s_a.res" % [KidSkeleton.MODELS_DIR, id.trim_prefix("npc.")]


## Stable variant of `id` among `count` looks (0 when there is nothing to choose).
static func variant_index(id: String, count: int) -> int:
	if count <= 0:
		return 0
	var sum: int = 0
	for i: int in id.length():
		sum = (sum * 31 + id.unicode_at(i)) % 1000003
	return sum % count
