class_name ZoneRoot
extends Node3D
## Root of a zone scene (WORLD_RENDERING §2; F062 Main Hub greybox). Declares the zone metadata, places the local
## player at the spawn point chosen by the server (fallback: `default_spawn`, F062-AC-01), tracks which Interactable
## the player stands in and turns `interacted` into a UI intent (`EventBus.ui_requested`) — no learning logic here
## (AGENTS R1, G-4). Entering the zone and closing a panel refresh the school assignments through the service layer
## (F062-AC-07); the zone registers itself with QualityManager (dynamic resolution, suspend, shadows, art quality — F067).
## F141-AC-07: while the tenant does not show "Nhà trường giao" in the game (SchoolAssignmentsGate of the bootstrap) the
## "Bảng Nhà trường giao" board is hidden and taken out of physics (not visible, not usable, no invisible wall) and no
## refresh is asked (AssignmentService sends nothing either). The exam board stays (spec Ngoài phạm vi).
## F068 T040: entering a zone with a Spark Tree (the Main Hub) loads the school × grade mastery level through
## GradeMasteryService and hands it to `SparkTree.show_mastery()`; no data → the tree's default stage (3).

signal interaction_focus_changed(interactable_id: String, prompt_key: String)
## WORLD_DESIGN §4.1 "tên nơi gần người chơi" (2026-12-10): the named place (an Interactable with a floating zone label)
## whose interaction area the player stands in, nearest first — `name_key` is the translation key of its label ("" = none),
## `icon` its `place_icon`. The HUD shows it as a name chip (PlaceHintChip): on a phone the world label is often hidden
## by WorldLabelDeclutter (drawn too small), so the student still knows what the board in front of them is.
signal place_hint_changed(name_key: String, icon: Texture2D)
signal player_spawned(spawn_point_id: String)
## F071: intents of the world anchors, handled by WorldRoot through the services (the zone decides nothing).
signal portal_requested(portal_id: String, target_area_id: String)
signal npc_requested(npc_id: String, interactable_id: String)
signal discovery_requested(interactable_id: String)
## A quest object of the layout (F072): the quest service reports it for the active step it belongs to.
signal quest_object_requested(interactable_id: String)

## Screen opened by each Interactable kind (data, not logic: the screen decides what to show).
## `exam_board`: the Exam Zone greybox entry of the Main Hub (F064 T015; the full `exam_zone` scene is F071).
const QUEST_MARKER_SCENE: PackedScene = preload("res://scenes/quest/QuestMarker3D.tscn")
## F111: `event_board` — the event board of Quảng trường Tia Sáng opens the Event center on its "Sự kiện" tab.
const KIND_SCREENS: Dictionary = {"quest_board": &"quest_journal", "exam_board": &"exam_lobby", "event_board": &"event_center"}
## F138 (CHARACTER_SYSTEM §4.2): the one-shot clip the player plays when using an interactable of a kind (display only).
const KIND_ACTIONS: Dictionary = {
	"collectible": &"pick_up", "discovery": &"interact", "quest_object": &"interact", "minigame_station": &"interact",
	"quest_board": &"touch_board", "exam_board": &"touch_board", "event_board": &"touch_board",
}
## Arguments per interactable id (the school assignments board opens the "Nhà trường giao" tab).
const INTERACTABLE_ARGS: Dictionary = {"board.school_assignments": {"tab": "assigned"}, "board.events": {"tab": "events"}}
const SCREEN_QUEST_JOURNAL: StringName = &"quest_journal"
## F068: name of the SparkTree node of the Main Hub layout.
const SPARK_TREE_NODE: String = "SparkTree"
## F141: interactables shown only while "Nhà trường giao" is on for the tenant.
const SCHOOL_WORK_INTERACTABLES: PackedStringArray = ["board.school_assignments"]
## Falling off the greybox below this height puts the player back on the default spawn.
const KILL_Y: float = -30.0

@export var area_id: String = "main_hub"
@export var default_spawn: String = "main_hub.default"
## F137 (F137-AC-02, AC-27): AudioCatalog ids of the zone music and ambience — data only; AudioDirector plays them
## (`hub` when the zone has no track of its own).
@export var music_id: String = ""
@export var ambience_id: String = ""
@export var player_scene: PackedScene = null
## Off for the benchmark/preview instances: no player, no service calls.
@export var interactive: bool = true

var player: CharacterBody3D = null
var focused: Interactable = null
## The named place of the HUD name hint (place_hint_changed), null when the player is near none.
var hinted: Interactable = null
var _inside: Array[Interactable] = []


func _ready() -> void:
	if interactive:
		AppState.current_zone = area_id
		AudioDirector.enter_zone(area_id, music_id, ambience_id)
		if player_scene != null:
			player = player_scene.instantiate() as CharacterBody3D
			get_node("Players").add_child(player)
			place_player(AppState.spawn_point_id)
		var school_work: bool = SchoolAssignmentsGate.enabled(AppState.feature_flags)
		for node: Node in find_children("*", "Area3D", true, false):
			if node is Interactable:
				if not school_work and (node as Interactable).interactable_id in SCHOOL_WORK_INTERACTABLES:
					hide_interactable(node as Interactable)
					continue
				_connect_interactable(node as Interactable)
		EventBus.ui_closed.connect(_on_ui_closed)
		EventBus.zone_changed.emit(area_id)
		refresh_assignments()
		refresh_spark_tree()
	# F097 (F096-4): markers near the camera are hidden so they never cover the player.
	add_child(MarkerFader.new())
	# WORLD_DESIGN §4.1: floating zone labels never cover each other (the nearer one stays shown).
	add_child(WorldLabelDeclutter.new())
	QualityManager.register_world(self)
	QualityManager.quality_changed.connect(_on_quality_changed)
	_on_quality_changed(QualityManager.preset)


func _exit_tree() -> void:
	QualityManager.unregister_world(self)
	if QualityManager.quality_changed.is_connected(_on_quality_changed):
		QualityManager.quality_changed.disconnect(_on_quality_changed)
	if EventBus.ui_closed.is_connected(_on_ui_closed):
		EventBus.ui_closed.disconnect(_on_ui_closed)


func spawn_points() -> Array[SpawnPoint]:
	var out: Array[SpawnPoint] = []
	for node: Node in get_node("SpawnPoints").get_children():
		if node is SpawnPoint:
			out.append(node as SpawnPoint)
	return out


## F062-AC-01: the spawn point with `id`, else `default_spawn` (warning logged when `id` is unknown).
func find_spawn(id: String) -> SpawnPoint:
	var fallback: SpawnPoint = null
	for point: SpawnPoint in spawn_points():
		if not id.is_empty() and point.spawn_point_id == id:
			return point
		if point.spawn_point_id == default_spawn:
			fallback = point
	if not id.is_empty():
		Log.warn("spawn_point_missing", {"area_id": area_id, "spawn_point_id": id, "fallback": default_spawn})
	return fallback


func place_player(id: String) -> SpawnPoint:
	var point: SpawnPoint = find_spawn(id)
	if player == null or point == null:
		return point
	player.global_position = point.pick_position()
	player.velocity = Vector3.ZERO
	player.call("face", deg_to_rad(point.facing))
	player_spawned.emit(point.spawn_point_id)
	return point


## "Về Quảng trường" (S03 🏠): back to the default spawn of the Hub.
func return_home() -> void:
	place_player(default_spawn)


## The `interact` action / ContextActionButton: activates the Interactable the player stands in.
func interact_focused() -> bool:
	if focused == null:
		return false
	focused.interact()
	return true


func request_screen(screen_id: StringName, args: Dictionary = {}) -> void:
	EventBus.ui_requested.emit(screen_id, args)


## F141-AC-07: an interactable that must not show — hidden and out of physics (Area3D and its board body).
static func hide_interactable(item: Interactable) -> void:
	item.visible = false
	item.monitoring = false
	item.monitorable = false
	item.process_mode = Node.PROCESS_MODE_DISABLED


## F062-AC-07: entering/returning to the Hub reloads "Nhà trường giao" (signed-in sessions only; F141-AC-07: never while
## it is hidden for the tenant).
func refresh_assignments() -> void:
	if AppState.player.is_empty() or not SchoolAssignmentsGate.enabled(AppState.feature_flags):
		return
	AppState.get_services().assignments.refresh()


## F068 T040: shows the school × grade mastery on the Spark Tree of the zone (none outside the Main Hub). `service`
## defaults to the session's GradeMasteryService (signed-in sessions only); empty levels keep the default stage.
func refresh_spark_tree(service: GradeMasteryService = null) -> void:
	var tree: SparkTree = find_child(SPARK_TREE_NODE, true, false) as SparkTree
	if tree == null:
		return
	var source: GradeMasteryService = service
	if source == null:
		if AppState.player.is_empty():
			return
		source = AppState.get_services().grade_mastery
	var levels: PackedStringArray = await source.load_levels()
	if is_instance_valid(tree):
		tree.show_mastery(levels)


func _physics_process(_delta: float) -> void:
	if player != null and player.global_position.y < KILL_Y:
		return_home()
	# Two areas overlap: the nearer one wins as the player walks (focus and name hint follow).
	if _inside.size() > 1:
		_refresh_nearest()


## The Interactable the player stands in that is nearest to the player (`named_only`: only those with a place name);
## null when none. Without a player body the last one entered.
func nearest_inside(named_only: bool = false) -> Interactable:
	var best: Interactable = null
	var best_d: float = INF
	for item: Interactable in _inside:
		if not is_instance_valid(item) or not item.is_visible_in_tree():
			continue
		if named_only and item.place_name_key().is_empty():
			continue
		var d: float = item.global_position.distance_squared_to(player.global_position) if player != null else 0.0
		if best == null or d <= best_d:
			best = item
			best_d = d
	return best


## WORLD_DESIGN §4.1: focus = the nearest area the player stands in; name hint = the nearest named place among them.
func _refresh_nearest() -> void:
	var near: Interactable = nearest_inside()
	if near != focused:
		_set_focus(near)
	var place: Interactable = nearest_inside(true)
	if place != hinted:
		hinted = place
		place_hint_changed.emit(place.place_name_key() if place != null else "", place.place_icon if place != null else null)


func _unhandled_input(event: InputEvent) -> void:
	if not interactive:
		return
	if event.is_action_pressed("interact") and interact_focused():
		get_viewport().set_input_as_handled()
	elif event.is_action_pressed("open_journal"):
		# The journal opens "Đang làm" instead while school work is hidden (F141-AC-06).
		request_screen(SCREEN_QUEST_JOURNAL, {"tab": "assigned"})
		get_viewport().set_input_as_handled()


func _connect_interactable(item: Interactable) -> void:
	item.interacted.connect(_on_interacted.bind(item))
	item.player_entered.connect(_on_player_entered.bind(item))
	item.player_exited.connect(_on_player_exited.bind(item))


func _on_player_entered(_id: String, item: Interactable) -> void:
	if not item in _inside:
		_inside.append(item)
	_refresh_nearest()


func _on_player_exited(_id: String, item: Interactable) -> void:
	_inside.erase(item)
	_refresh_nearest()


func _set_focus(item: Interactable) -> void:
	focused = item
	interaction_focus_changed.emit(item.interactable_id if item != null else "", item.prompt_key if item != null else "")


func _on_interacted(interactable_id: String, item: Interactable) -> void:
	var driver: AnimDriver = player.get("anim_driver") as AnimDriver if player != null else null
	if driver != null and KIND_ACTIONS.has(item.kind):
		driver.play_action(KIND_ACTIONS[item.kind] as StringName)
	match item.kind:
		"portal":
			portal_requested.emit(interactable_id, String(item.get("target_area_id")) if item is AreaPortal else "")
			return
		"npc":
			var npc_id: String = (item as NpcAnchor).npc_id if item is NpcAnchor else interactable_id
			npc_requested.emit(npc_id, interactable_id)
			return
		"discovery", "collectible":
			discovery_requested.emit(interactable_id)
			return
		"quest_object":
			quest_object_requested.emit(interactable_id)
			return
		"seat":
			# F140-AC-06: a playground seat is local display only (no service, no server call).
			if player != null and player.has_method("sit_at"):
				player.call("sit_at", item)
			return
	var screen: StringName = KIND_SCREENS.get(item.kind, &"") as StringName
	if screen.is_empty():
		Log.debug("interactable_without_screen", {"interactable_id": interactable_id})
		return
	request_screen(screen, (INTERACTABLE_ARGS.get(interactable_id, {}) as Dictionary).duplicate())


func _on_ui_closed(_screen_id: StringName) -> void:
	refresh_assignments()


func _on_quality_changed(_preset: String) -> void:
	var light: DirectionalLight3D = get_node_or_null("Environment/Sun") as DirectionalLight3D
	if light != null:
		light.light_color = Art3dTokens.LIGHT_SUN_COLOR
		light.light_energy = Art3dTokens.LIGHT_SUN_ENERGY
		light.shadow_enabled = QualityManager.shadows_enabled() \
				and QualityPolicy.shadows_supported(RenderingServer.get_current_rendering_method())
	ZoneArtQuality.apply(self, QualityManager.preset)


## F072: puts a QuestMarker3D above every interactable whose id is in ids (targets of the active steps of the tracked
## quest, from the server delivery) and removes the others.
func mark_quest_targets(ids: PackedStringArray) -> void:
	for node: Node in find_children("*", "Interactable", true, false):
		var item: Interactable = node as Interactable
		var marker: Node = item.get_node_or_null(^"QuestMarker3D")
		var wanted: bool = item.interactable_id in ids
		if wanted and marker == null:
			var m: Node3D = QUEST_MARKER_SCENE.instantiate() as Node3D
			m.name = "QuestMarker3D"
			item.add_child(m)
		elif not wanted and marker != null:
			marker.queue_free()
