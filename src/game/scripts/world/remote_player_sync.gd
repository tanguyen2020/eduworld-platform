class_name RemotePlayerSync
extends Node3D
## The other players of the hub instance (F092-AC-12, AC-13, AC-15, AC-16, AC-21, AC-23): renders HubSync signals —
## one pooled RemotePlayer per entity (at most `hub_instance_capacity`, reused after the 0.3 s fade-out so a long
## session with players coming and going allocates nothing new), the interpolated state every frame (frozen while
## the connection is not Online, F092-AC-08), emotes and appearance changes. Level of detail by `quality_presets`
## (PERFORMANCE_BUDGET §5): the N closest players are drawn in full, the rest as impostors; players beyond
## ANIM_LOD_DISTANCE animate at a lower rate; every impostor is one instance of `impostor_batch` (one MultiMesh draw call
## instead of one per far player — F138-4, PERFORMANCE_BUDGET §8). Glue only: no rule about who may be shown — only players the server
## sent for this room exist (F092-AC-19).

## CONFIG_DEFAULTS `hub_instance_capacity` (WORLD_DESIGN, ADR-0012).
const CAPACITY: int = 40
## PERFORMANCE_BUDGET §13 / GAME_NETWORKING §5.2: animation LOD beyond 30 m.
const ANIM_LOD_DISTANCE: float = 30.0
const REMOTE_SCENE: String = "res://scenes/character/RemotePlayer.tscn"

var hub: HubSync = null
## `() -> CharacterCatalogModel` (avatar fallbacks of AvatarBuilder); null → builder defaults.
var catalog_source: Callable = Callable()
## Reference point of the LOD (the local player); null → this node's origin.
var viewer: Node3D = null
var quality_preset: String = QualityPolicy.MEDIUM
var is_pc: bool = true
## eid → RemotePlayer currently shown (fading ones included until they are back in the pool).
var active: Dictionary = {}
var pool: Array[RemotePlayer] = []
## RemotePlayer nodes ever created (AC-23: stays ≤ CAPACITY however many players come and go).
var created: int = 0
## F138-4: the impostors of every IMPOSTOR player (one MultiMesh).
var impostor_batch: MultiMeshInstance3D = null
var _scene: PackedScene = null


func _ready() -> void:
	_scene = load(REMOTE_SCENE) as PackedScene
	impostor_batch = new_impostor_batch()
	add_child(impostor_batch)
	QualityManager.quality_changed.connect(_on_quality_changed)
	quality_preset = QualityManager.preset
	is_pc = not (OS.has_feature("mobile") or OS.has_feature("web"))


func _exit_tree() -> void:
	if QualityManager.quality_changed.is_connected(_on_quality_changed):
		QualityManager.quality_changed.disconnect(_on_quality_changed)
	unbind()


func bind(service: HubSync) -> void:
	unbind()
	hub = service
	if hub == null:
		return
	hub.remote_player_joined.connect(_on_joined)
	hub.remote_player_left.connect(_on_left)
	hub.remote_player_emoted.connect(_on_emoted)
	hub.remote_appearance_changed.connect(_on_appearance_changed)
	for eid: Variant in hub.room.players.keys():
		_on_joined(int(eid), hub.room.players[eid] as PublicPlayerModel, null)


func unbind() -> void:
	if hub == null:
		return
	for pair: Array in [[hub.remote_player_joined, _on_joined], [hub.remote_player_left, _on_left],
			[hub.remote_player_emoted, _on_emoted], [hub.remote_appearance_changed, _on_appearance_changed]]:
		var sig: Signal = pair[0] as Signal
		if sig.is_connected(pair[1] as Callable):
			sig.disconnect(pair[1] as Callable)
	hub = null


func player_for(eid: int) -> RemotePlayer:
	return active.get(eid) as RemotePlayer


func shown_count() -> int:
	var n: int = 0
	for rp: Variant in active.values():
		if not (rp as RemotePlayer).fading:
			n += 1
	return n


func _process(delta: float) -> void:
	if hub == null or active.is_empty():
		if impostor_batch != null:
			impostor_batch.multimesh.visible_instance_count = 0  # nobody left to stand in for
		return
	if not hub.is_frozen():
		var now: int = hub.realtime.server_now_ms()
		for eid: Variant in active.keys():
			var rp: RemotePlayer = active[eid] as RemotePlayer
			if not rp.fading:
				rp.apply_state(hub.remote_state(int(eid), now), delta)
	update_lod()


## Assigns FULL / FAR / IMPOSTOR: the closest `full_characters` players are full (FAR beyond 30 m), the rest impostors.
func update_lod() -> void:
	var origin: Vector3 = viewer.global_position if viewer != null and viewer.is_inside_tree() else global_position
	var list: Array[RemotePlayer] = []
	for rp: Variant in active.values():
		if not (rp as RemotePlayer).fading:
			list.append(rp as RemotePlayer)
	assign_lods(list, origin, QualityPolicy.full_characters(quality_preset, is_pc), impostor_batch,
			QualityPolicy.character_shadow_body(quality_preset))


## The LOD rule (also used by the Hub benchmark): the `full` closest players to `origin` are full — FAR beyond 30 m —,
## the rest impostors; a full avatar draws its ink outline only within the first LOD distance (F138-4, `outline_at`).
## With `batch`, the impostors are instances of that MultiMesh instead of one mesh per player (F138-4). With
## `shadow_body`, each avatar casts its sun shadow from a low-poly ShadowBody (`character_shadow`, PERFORMANCE_BUDGET §5).
static func assign_lods(players: Array[RemotePlayer], origin: Vector3, full: int, batch: MultiMeshInstance3D = null,
		shadow_body: bool = false) -> void:
	var list: Array[RemotePlayer] = players.duplicate()
	list.sort_custom(func(a: RemotePlayer, b: RemotePlayer) -> bool:
		return a.position.distance_squared_to(origin) < b.position.distance_squared_to(origin))
	for i: int in list.size():
		var rp: RemotePlayer = list[i]
		var d: float = rp.position.distance_to(origin)
		rp.set_impostor_batched(batch != null)
		if i >= full:
			rp.set_lod(RemotePlayer.Lod.IMPOSTOR)
		elif d > ANIM_LOD_DISTANCE:
			rp.set_lod(RemotePlayer.Lod.FAR)
		else:
			rp.set_lod(RemotePlayer.Lod.FULL)
		rp.avatar.set_outline(outline_at(d))
		if rp.avatar.shadow_body != shadow_body:
			rp.avatar.set_shadow_body(shadow_body)
	if batch != null:
		fill_impostors(batch, list)


## F138-4: an empty impostor MultiMesh (room for CAPACITY players; the mesh comes from the first player's impostor).
static func new_impostor_batch() -> MultiMeshInstance3D:
	var batch: MultiMeshInstance3D = MultiMeshInstance3D.new()
	batch.name = "ImpostorBatch"
	batch.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var mm: MultiMesh = MultiMesh.new()
	mm.transform_format = MultiMesh.TRANSFORM_3D
	mm.instance_count = CAPACITY
	mm.visible_instance_count = 0
	batch.multimesh = mm
	return batch


## Places one instance of `batch` on the impostor of every IMPOSTOR player of `players` (a textured avatar keeps its
## own impostor, drawn by distance); the other instances are not drawn.
static func fill_impostors(batch: MultiMeshInstance3D, players: Array[RemotePlayer]) -> void:
	var mm: MultiMesh = batch.multimesh
	var n: int = 0
	var to_local: Transform3D = batch.global_transform.affine_inverse() if batch.is_inside_tree() else Transform3D.IDENTITY
	for rp: RemotePlayer in players:
		if n >= mm.instance_count or rp.lod != RemotePlayer.Lod.IMPOSTOR or rp.avatar.textured or not rp.visible:
			continue
		if mm.mesh == null:
			mm.mesh = rp.impostor.mesh
		var xform: Transform3D = rp.impostor.global_transform if rp.impostor.is_inside_tree() else rp.transform * rp.impostor.transform
		mm.set_instance_transform(n, to_local * xform)
		n += 1
	mm.visible_instance_count = n


## F138-4 (CHARACTER_SYSTEM §4.2, PERFORMANCE_BUDGET §5): the ink outline of an avatar is drawn only within the first
## `chr_lod_distances` distance (the textured LOD0 range); beyond it the outline pass is dropped.
static func outline_at(distance: float) -> bool:
	return distance <= CharacterDefaults.LOD_DISTANCES[0]


func _on_joined(eid: int, player: PublicPlayerModel, state: SnapshotSample) -> void:
	var rp: RemotePlayer = active.get(eid) as RemotePlayer
	if rp == null:
		rp = _take()
		if rp == null:
			Log.warn("remote_player_capacity", {"capacity": CAPACITY})
			return
		active[eid] = rp
	rp.setup(eid, player, _catalog())
	if state != null:
		rp.position = state.p
		rp.avatar.rotation.y = state.yaw


func _on_left(eid: int) -> void:
	var rp: RemotePlayer = active.get(eid) as RemotePlayer
	if rp != null and not rp.fading:
		rp.fade_out()


func _on_emoted(eid: int, emote_id: String) -> void:
	var rp: RemotePlayer = active.get(eid) as RemotePlayer
	if rp != null and not rp.fading:
		rp.play_emote(emote_id)


func _on_appearance_changed(eid: int, player: PublicPlayerModel) -> void:
	var rp: RemotePlayer = active.get(eid) as RemotePlayer
	if rp != null:
		rp.player = player
		rp.apply_avatar(_catalog())


func _on_fade_completed(eid: int) -> void:
	var rp: RemotePlayer = active.get(eid) as RemotePlayer
	if rp == null or rp.visible:
		return
	active.erase(eid)
	rp.eid = -1
	rp.player = null
	pool.append(rp)


## A pooled RemotePlayer, or a new one while fewer than CAPACITY exist.
func _take() -> RemotePlayer:
	if not pool.is_empty():
		return pool.pop_back()
	if created >= CAPACITY or _scene == null:
		return null
	var rp: RemotePlayer = _scene.instantiate() as RemotePlayer
	add_child(rp)
	rp.fade_completed.connect(_on_fade_completed)
	created += 1
	return rp


func _catalog() -> CharacterCatalogModel:
	return catalog_source.call() as CharacterCatalogModel if catalog_source.is_valid() else null


func _on_quality_changed(preset: String) -> void:
	quality_preset = preset
