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

@export var npc_id: String = ""
## Baked skinned NPC bodies (res://assets/models/chr/chr_npc_*.res); display only.
@export var body_variants: Array[Mesh] = []

var rig: AvatarBuilder = null
var anim_driver: AnimDriver = null
var _phase_done: bool = false


func _init() -> void:
	kind = "npc"
	prompt_key = "ui.world.npc.talk"


func _ready() -> void:
	super._ready()
	rig = get_node_or_null(^"AvatarRig") as AvatarBuilder
	anim_driver = get_node_or_null(^"AnimDriver") as AnimDriver
	if rig != null and rig.body_mesh != null and not body_variants.is_empty():
		rig.body_mesh.mesh = body_variants[variant_index(npc_id, body_variants.size())]
	set_process(rig != null)


func _process(_delta: float) -> void:
	if not _phase_done:
		_phase_done = true
		start_idle_phase()
	var camera: Camera3D = get_viewport().get_camera_3d() if is_inside_tree() else null
	if camera != null:
		update_outline(camera.global_position)


## Moves the idle clip to a phase from `npc_id` (the tree must have run once, so this happens on the first frame).
func start_idle_phase() -> void:
	var tree: AnimationTree = get_node_or_null(^"AnimationTree") as AnimationTree
	if tree == null or not tree.active or anim_driver == null or anim_driver.animation_player == null:
		return
	var idle: StringName = StringName("%s/%s" % [AnimDriver.LIBRARY, AnimDriver.IDLE])
	var machine: AnimationNodeStateMachinePlayback = anim_driver.playback()
	if machine != null and anim_driver.animation_player.has_animation(idle):
		machine.start(AnimDriver.IDLE, true)
		tree.advance(float(variant_index(npc_id, 100)) / 100.0 * anim_driver.animation_player.get_animation(idle).length)


## Draws the ink outline only when `viewer` is within the first `chr_lod_distances` distance (F138-4).
func update_outline(viewer: Vector3) -> void:
	if rig != null:
		rig.set_outline(RemotePlayerSync.outline_at(global_position.distance_to(viewer)))


## Stable variant of `id` among `count` looks (0 when there is nothing to choose).
static func variant_index(id: String, count: int) -> int:
	if count <= 0:
		return 0
	var sum: int = 0
	for i: int in id.length():
		sum = (sum * 31 + id.unicode_at(i)) % 1000003
	return sum % count
