extends GdUnitTestSuite
## F140 T019 — Friendship Playground of `social_zone` (TC-WLD-007; WORLD_DESIGN §4.1, WORLD_RENDERING §7, §10):
## - F140-AC-01: inside `social_zone` without new area/anchor: spawn, wind gate, Buzzy and the flower seed keep their
##   place and no playground collider covers them; the F094 corner gives way (display fallback only);
## - F140-AC-03: the baked navmesh covers the fenced yard and every navmesh cell of the 1 m grid is reachable from the
##   gate; a seeded bot plays 10 minutes of game time (60 Hz steps of the real PlayerController: joystick wandering
##   + tap-to-move legs to random yard points and to the gate) and never sticks, never leaves the walkable area, never
##   stands on equipment and reaches the gate; tap-to-move (grade 1–3) reaches every 1 m navmesh cell of the yard along
##   the navmesh path and a tap on equipment walks to the closest navmesh point (F140 T029, SC-002); F140-AC-05: `hub_instance_capacity` (40) children of radius 0.4 m fit on it inside the fence;
## - F140-AC-04: simplified collision (convex `-colonly` shapes) on fences, equipment, benches, trunks; none on the
##   flowers; the fence stays below the camera;
## - F140-AC-06: every layout seat is a local `seat` Interactable; using it makes the avatar sit (no server call) and
##   moving stands up;
## - F140-AC-13: fences, trees and flowers are MultiMeshes (decor density per preset), LOD by `env_lod_distances`;
## - PERFORMANCE_BUDGET §8 "bóng từ LOD1": a LOD piece casts its sun shadow from a shadow-only copy of its LOD1;
## - release gate (ADR-0107 §1): a kit file that is not approved → the F094 fallback.

const ZONE: String = "res://scenes/world/zones/social_zone/Zone.tscn"
const PLAYER: String = "res://scenes/character/Player.tscn"
const LAYOUT: String = "res://tools/blender/playground_layout.json"
const CONFIG_DEFAULTS: String = "../../docs/00-overview/CONFIG_DEFAULTS.md"
const CAPACITY: int = 40
const AGENT_RADIUS: float = 0.4
## SC-002: 10 minutes of bot play at the physics rate.
const BOT_SECONDS: float = 600.0
const STEP: float = 1.0 / 60.0
## Stuck = a tap-to-move leg during which the body moves less than 0.25 m for this long.
const STUCK_SECONDS: float = 3.0
## The body may stand this far beside the navmesh edge (navmesh eroded by the 0.4 m agent; capsule 0.35 m) or above it.
const WALKABLE_SLACK: float = 0.6

var _layout: Dictionary = {}


func before() -> void:
	_layout = JSON.parse_string(FileAccess.get_file_as_string(LAYOUT)) as Dictionary


func after_test() -> void:
	TexturedKit.unavailable = PackedStringArray()


func _zone() -> ZoneRoot:
	var zone: ZoneRoot = auto_free((load(ZONE) as PackedScene).instantiate()) as ZoneRoot
	zone.interactive = false
	add_child(zone)
	for i: int in 3:
		await get_tree().physics_frame
	return zone


## The navigation map of `region` once the server has synchronised the region (asynchronous region update).
func _synced_map(region: NavigationRegion3D) -> RID:
	var map: RID = region.get_navigation_map()
	for i: int in 240:
		if NavigationServer3D.map_get_closest_point(map, _origin()) != Vector3.ZERO:
			break
		await get_tree().physics_frame
	return map


func _origin() -> Vector3:
	var o: Array = _layout["origin"] as Array
	return Vector3(float(o[0]), float(o[1]), float(o[2]))


func _v(a: Variant) -> Vector3:
	var arr: Array = a as Array
	return Vector3(float(arr[0]), float(arr[1]), float(arr[2]))


func _config_row(key: String) -> String:
	var path: String = ProjectSettings.globalize_path("res://").path_join(CONFIG_DEFAULTS).simplify_path()
	for line: String in FileAccess.get_file_as_string(path).split("\n"):
		if line.begins_with("| `%s`" % key):
			return line
	return ""


func test_playground_replaces_the_f094_corner_without_new_anchors() -> void:
	var zone: ZoneRoot = await _zone()
	assert_object(zone.get_node_or_null("Playground") as PlaygroundRoot).is_not_null()
	assert_object(zone.get_node_or_null("PlaygroundFallback")).override_failure_message("F094 corner freed").is_null()
	assert_object(zone.get_node_or_null("Static/Playground")).is_null()
	var space: PhysicsDirectSpaceState3D = zone.get_world_3d().direct_space_state
	var playground: Node = zone.get_node("Playground")
	for anchor: Variant in _layout["anchors"] as Array:
		var pos: Vector3 = _v((anchor as Dictionary)["pos"])
		var query: PhysicsShapeQueryParameters3D = PhysicsShapeQueryParameters3D.new()
		var sphere: SphereShape3D = SphereShape3D.new()
		sphere.radius = AGENT_RADIUS
		query.shape = sphere
		query.transform = Transform3D(Basis.IDENTITY, pos + Vector3(0, 0.6, 0))
		for hit: Dictionary in space.intersect_shape(query, 16):
			var collider: Node = hit["collider"] as Node
			assert_bool(playground.is_ancestor_of(collider)).override_failure_message(
					"%s blocked by %s" % [(anchor as Dictionary)["id"], collider.get_path()]).is_false()
	# The seed anchors are unchanged (the F071 block of the scene is the world seed).
	var ids: Dictionary = {}
	for node: Node in zone.find_children("*", "Interactable", true, false):
		var item: Interactable = node as Interactable
		if item.kind != "seat":
			ids[item.interactable_id] = item.global_position
	assert_vector(ids["npc.buzzy"] as Vector3).is_equal_approx(Vector3(0, 0, 2), Vector3.ONE * 0.01)
	assert_vector(ids["collectible.social.flower_seed"] as Vector3).is_equal_approx(Vector3(8, 0, -4), Vector3.ONE * 0.01)
	assert_vector(ids["portal.social.to_hub"] as Vector3).is_equal_approx(Vector3(0, 0, -20), Vector3.ONE * 0.01)


func test_every_layout_piece_is_placed() -> void:
	var zone: ZoneRoot = await _zone()
	var pg: Node = zone.get_node("Playground")
	var counts: Dictionary = {"Ground": 0, "Items": 0, "Fences": 0, "Trees": 0}
	for group: String in counts:
		for child: Node in pg.get_node(group).get_children():
			if child.is_in_group(PlaygroundRoot.SHADOW_PROXY_GROUP):
				continue  # a shadow-only copy of a LOD1, not a layout piece
			if child is PlaygroundMultiMesh:
				var mm: PlaygroundMultiMesh = child as PlaygroundMultiMesh
				assert_object(mm.multimesh.mesh).override_failure_message(String(mm.name)).is_not_null()
				if mm.lod == 0:
					counts[group] = int(counts[group]) + mm.multimesh.instance_count
			else:
				counts[group] = int(counts[group]) + 1
	var placed: int = int(counts["Items"]) + int(counts["Fences"]) + int(counts["Trees"])
	assert_int(placed).is_equal((_layout["items"] as Array).size() + (_layout["fence"] as Array).size())
	assert_int(int(counts["Ground"])).is_equal((_layout["ground"] as Array).size())


func test_navmesh_covers_the_yard_and_is_reachable_from_the_gate() -> void:
	var zone: ZoneRoot = await _zone()
	var region: NavigationRegion3D = zone.get_node("Navigation") as NavigationRegion3D
	assert_object(region.navigation_mesh).is_not_null()
	assert_int(region.navigation_mesh.get_polygon_count()).is_greater(0)
	var map: RID = await _synced_map(region)
	var origin: Vector3 = _origin()
	var gate: Vector3 = NavigationServer3D.map_get_closest_point(map, origin + _v((_layout["gate"] as Dictionary)["inside_point"]))
	var bounds: Dictionary = _layout["bounds"] as Dictionary
	var on_mesh: int = 0
	var cells: int = 0
	var x: float = float((bounds["x"] as Array)[0]) + 0.5
	while x < float((bounds["x"] as Array)[1]):
		var z: float = float((bounds["z"] as Array)[0]) + 0.5
		while z < float((bounds["z"] as Array)[1]):
			cells += 1
			var p: Vector3 = origin + Vector3(x, 0, z)
			var closest: Vector3 = NavigationServer3D.map_get_closest_point(map, p)
			if Vector2(closest.x - p.x, closest.z - p.z).length() < 0.3:
				on_mesh += 1
				var path: PackedVector3Array = NavigationServer3D.map_get_path(map, gate, closest, true)
				assert_bool(not path.is_empty() and path[path.size() - 1].distance_to(closest) < 0.3) \
						.override_failure_message("cell %.1f, %.1f not reachable from the gate" % [x, z]).is_true()
			z += 1.0
		x += 1.0
	prints("F140 navmesh: %d of %d yard cells on the navmesh, all reachable from the gate" % [on_mesh, cells])
	assert_float(float(on_mesh) / float(cells)).is_greater(0.6)


func test_forty_children_fit_inside_the_fence() -> void:
	var zone: ZoneRoot = await _zone()
	var map: RID = await _synced_map(zone.get_node("Navigation") as NavigationRegion3D)
	var origin: Vector3 = _origin()
	var bounds: Dictionary = _layout["bounds"] as Dictionary
	var placed: Array[Vector3] = []
	var x: float = float((bounds["x"] as Array)[0]) + 0.4
	while x < float((bounds["x"] as Array)[1]):
		var z: float = float((bounds["z"] as Array)[0]) + 0.4
		while z < float((bounds["z"] as Array)[1]):
			var p: Vector3 = origin + Vector3(x, 0, z)
			var closest: Vector3 = NavigationServer3D.map_get_closest_point(map, p)
			var free: bool = Vector2(closest.x - p.x, closest.z - p.z).length() < 0.05
			for q: Vector3 in placed:
				free = free and q.distance_to(p) >= AGENT_RADIUS * 2.0
			if free:
				placed.append(p)
			z += 0.5
		x += 0.5
	prints("F140 capacity: %d children of radius %.1f m fit on the yard navmesh" % [placed.size(), AGENT_RADIUS])
	assert_int(placed.size()).is_greater_equal(CAPACITY)


func test_collision_is_simplified_and_flowers_have_none() -> void:
	var zone: ZoneRoot = await _zone()
	var pg: Node = zone.get_node("Playground")
	var shapes: int = 0
	for node: Node in pg.find_children("*", "CollisionShape3D", true, false):
		var cs: CollisionShape3D = node as CollisionShape3D
		if cs.get_parent() is Area3D:
			continue  # seat triggers
		shapes += 1
		assert_bool(cs.shape is ConvexPolygonShape3D or cs.shape is ConcavePolygonShape3D or cs.shape is BoxShape3D) \
				.override_failure_message(String(cs.get_path())).is_true()
	assert_int(shapes).is_greater(60)
	for node: Node in pg.get_node("Decor").get_children():
		assert_int(node.find_children("*", "CollisionObject3D", true, false).size()).is_equal(0)
	# The fence stays below the camera (CHARACTER_SYSTEM §3): every fence collider top ≤ 1 m.
	for node: Node in pg.get_node("Collision").get_children():
		var cs: CollisionShape3D = node as CollisionShape3D
		var top: float = -INF
		for p: Vector3 in (cs.shape as ConvexPolygonShape3D).points:
			top = maxf(top, (cs.global_transform * p).y)
		if String(cs.shape.resource_name).begins_with("fence"):
			assert_float(top).override_failure_message(String(cs.name)).is_less_equal(1.0)


func test_seats_are_local_interactables_and_the_avatar_sits() -> void:
	var zone: ZoneRoot = await _zone()
	var seats: Dictionary = {}
	for node: Node in zone.find_children("*", "Interactable", true, false):
		var item: Interactable = node as Interactable
		if item.kind == "seat":
			seats[item.interactable_id] = item
			assert_str(item.prompt_key).is_equal("ui.world.action.sit")
			assert_str(tr(item.prompt_key)).is_not_equal(item.prompt_key)
	for s: Variant in _layout["seats"] as Array:
		assert_bool(seats.has(String((s as Dictionary)["seat_id"]))).override_failure_message(String((s as Dictionary)["seat_id"])).is_true()
	assert_int(seats.size()).is_equal((_layout["seats"] as Array).size())
	# Using a seat: the zone asks the local player to sit (display only), moving stands up.
	var runner: GdUnitSceneRunner = scene_runner(PLAYER)
	await runner.simulate_frames(1)
	var player: PlayerController = runner.scene() as PlayerController
	zone.player = player
	var seat: Interactable = seats["playground.swing.0"] as Interactable
	zone.call("_on_interacted", seat.interactable_id, seat)
	assert_bool(player.seated).is_true()
	assert_str(String(player.anim_driver.state)).is_equal("sit")
	assert_float(Vector2(player.avatar.global_position.x - seat.global_position.x,
			player.avatar.global_position.z - seat.global_position.z).length()).is_less(0.01)
	player.set_move_input(Vector2(0, 1))
	player.step(0.016)
	assert_bool(player.seated).is_false()
	assert_vector(player.avatar.position).is_equal(Vector3.ZERO)
	zone.player = null


func test_repeated_pieces_are_multimeshes_with_lods() -> void:
	var zone: ZoneRoot = await _zone()
	var pg: Node = zone.get_node("Playground")
	var decor: int = 0
	for node: Node in pg.find_children("*", "MultiMeshInstance3D", true, false):
		var mm: PlaygroundMultiMesh = node as PlaygroundMultiMesh
		if mm == null and node.is_in_group(PlaygroundRoot.SHADOW_PROXY_GROUP):
			continue  # a shadow-only copy of a LOD1 (test_lod_pieces_cast_their_shadow_from_lod1)
		# Never GI_MODE_DYNAMIC: inside the zone LightmapGI (no probes baked) a dynamic instance takes an empty probe
		# capture and loses its ambient light (2026-12-04, static shadows baked).
		assert_int(mm.gi_mode).is_equal(GeometryInstance3D.GI_MODE_DISABLED)
		if mm.decor:
			decor += 1
			assert_bool(mm.is_in_group(ZoneArtQuality.DECOR_GROUP)).is_true()
			assert_object(mm.material_override).is_equal(PlaygroundRoot.flat_material())
		else:
			var ranges: Vector2 = PlaygroundRoot.lod_ranges(mm.lod, mm.lod_count)
			assert_float(mm.visibility_range_begin).is_equal(ranges.x)
			assert_float(mm.visibility_range_end).is_equal(ranges.y)
	assert_int(decor).is_greater_equal(5)
	assert_int((pg.get_node("Fences/FenceStraightALOD0") as MultiMeshInstance3D).multimesh.instance_count).is_equal(32)
	# Imported LOD meshes switch by distance; only LOD0 is lightmapped, the farther LODs take no GI (environment ambient).
	var slide: Node = pg.get_node("Items/Slide")
	var lod0: MeshInstance3D = slide.find_child("*_LOD0", true, false) as MeshInstance3D
	var lod1: MeshInstance3D = slide.find_child("*_LOD1", true, false) as MeshInstance3D
	assert_float(lod0.visibility_range_end).is_equal(PlaygroundRoot.LOD_DISTANCES[0])
	assert_float(lod1.visibility_range_begin).is_equal(PlaygroundRoot.LOD_DISTANCES[0])
	assert_int(lod0.gi_mode).is_equal(GeometryInstance3D.GI_MODE_STATIC)
	assert_int(lod1.gi_mode).is_equal(GeometryInstance3D.GI_MODE_DISABLED)
	# R33: the LOD distances are CONFIG_DEFAULTS `env_lod_distances`.
	var nums: Array[float] = []
	for m: RegExMatch in RegEx.create_from_string("[0-9]+(?:,[0-9]+)?").search_all(_config_row("env_lod_distances").split("|")[2]):
		nums.append(m.get_string().replace(",", ".").to_float())
	assert_array(nums.slice(0, 2)).is_equal([PlaygroundRoot.LOD_DISTANCES[0], PlaygroundRoot.LOD_DISTANCES[1]])


func test_lod_pieces_cast_their_shadow_from_lod1() -> void:
	# Real-time static shadows (preset Cao); at Thấp/Trung bình the zone bakes them (test_baked_static_shadows.gd).
	var preset: String = QualityManager.preset
	QualityManager.apply_preset(QualityPolicy.HIGH, false)
	var zone: ZoneRoot = await _zone()
	var pg: Node = zone.get_node("Playground")
	# An imported piece: LOD0 casts nothing, a SHADOWS_ONLY copy of LOD1 covers the LOD0 range.
	var slide: Node = pg.get_node("Items/Slide")
	var lod0: MeshInstance3D = slide.find_child("*_LOD0", true, false) as MeshInstance3D
	var lod1: MeshInstance3D = slide.find_child("*_LOD1", true, false) as MeshInstance3D
	var proxy: MeshInstance3D = lod0.get_parent().get_node_or_null(String(lod0.name) + "Shadow") as MeshInstance3D
	assert_object(proxy).is_not_null()
	assert_int(lod0.cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_OFF)
	assert_object(proxy.mesh).is_same(lod1.mesh)
	assert_object(proxy.transform).is_equal(lod1.transform)
	assert_int(proxy.cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY)
	assert_float(proxy.visibility_range_begin).is_equal(lod0.visibility_range_begin)
	assert_float(proxy.visibility_range_end).is_equal(lod0.visibility_range_end)
	assert_int(lod1.cast_shadow).is_not_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_OFF)
	# A repeated tree: the LOD1 MultiMesh (same transforms) is drawn shadow-only for the LOD0 range.
	var oak0: PlaygroundMultiMesh = pg.get_node("Trees/TreeOakALOD0") as PlaygroundMultiMesh
	var oak1: PlaygroundMultiMesh = pg.get_node("Trees/TreeOakALOD1") as PlaygroundMultiMesh
	var oak: MultiMeshInstance3D = pg.get_node_or_null("Trees/TreeOakALOD0Shadow") as MultiMeshInstance3D
	assert_object(oak).is_not_null()
	assert_int(oak0.cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_OFF)
	assert_object(oak.multimesh).is_same(oak1.multimesh)
	assert_int(oak.cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY)
	assert_float(oak.visibility_range_end).is_equal(PlaygroundRoot.LOD_DISTANCES[0])
	# Pieces that cast no shadow (flat ground pieces, bushes, decor) get no copy; every copy is shadow-only.
	var copies: int = 0
	for node: Node in pg.find_children("*Shadow", "GeometryInstance3D", true, false):
		copies += 1
		assert_bool(node.is_in_group(PlaygroundRoot.SHADOW_PROXY_GROUP)).is_true()
		assert_int((node as GeometryInstance3D).cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY)
	assert_object(pg.get_node("Trees").get_node_or_null("BushRoundALOD0Shadow")).is_null()
	assert_int(copies).is_greater_equal(10)
	QualityManager.apply_preset(preset, false)


func test_unapproved_kit_shows_the_f094_fallback() -> void:
	assert_bool(TexturedKit.zone_kit_approved("social_zone")).is_true()
	TexturedKit.unavailable = PackedStringArray(["prop_playground_slide_a"])
	assert_bool(TexturedKit.zone_kit_approved("social_zone")).is_false()
	var zone: ZoneRoot = await _zone()
	assert_object(zone.get_node_or_null("Playground")).is_null()
	var fallback: Node3D = zone.get_node("PlaygroundFallback") as Node3D
	assert_bool(fallback.visible).is_true()


## The local player in the zone, driven step by step by the test (no frame waits: 60 Hz steps of game time).
func _bot_player(zone: ZoneRoot, map: RID) -> PlayerController:
	var player: PlayerController = (load(PLAYER) as PackedScene).instantiate() as PlayerController
	zone.add_child(player)
	player.set_physics_process(false)
	player.tap_to_move.set_band("g1_3")
	player.tap_to_move.navigation_map = map
	player.global_position = _origin() + _v((_layout["gate"] as Dictionary)["inside_point"]) + Vector3(0, 0.05, 0)
	for i: int in 30:
		player.step(STEP)
	return player


func _flat(a: Vector3, b: Vector3) -> float:
	return Vector2(a.x - b.x, a.z - b.z).length()


## "" when `p` stands on the walkable area, else why not.
func _off_walkable(map: RID, p: Vector3) -> String:
	var closest: Vector3 = NavigationServer3D.map_get_closest_point(map, p)
	if _flat(closest, p) > WALKABLE_SLACK:
		return "%.2f m beside the navmesh" % _flat(closest, p)
	if absf(p.y - closest.y) > WALKABLE_SLACK:
		return "%.2f m above/below the navmesh (on equipment?)" % (p.y - closest.y)
	return ""


## Walks with tap-to-move to `point`; returns "" on arrival, else the failure (stuck / off the walkable area).
## `counter[0]` (when given) adds the physics steps taken.
func _walk_to(player: PlayerController, map: RID, point: Vector3, timeout: float, counter: Array[int] = []) -> String:
	var tap: TapToMove = player.tap_to_move
	tap.set_target(point)
	var goal: Vector3 = tap.target
	# Stuck = the body moved less than 0.25 m during the last STUCK_SECONDS (a detour around the fence is progress).
	var anchor: Vector3 = player.global_position
	var since_progress: float = 0.0
	var t: float = 0.0
	while tap.has_target:
		player.step(STEP)
		t += STEP
		if not counter.is_empty():
			counter[0] += 1
		var off: String = _off_walkable(map, player.global_position)
		if not off.is_empty():
			tap.clear()
			return "left the walkable area at %s: %s" % [player.global_position, off]
		var d: float = _flat(player.global_position, goal)
		if _flat(player.global_position, anchor) >= 0.25:
			anchor = player.global_position
			since_progress = 0.0
		else:
			since_progress += STEP
		if since_progress > STUCK_SECONDS or t > timeout:
			var path_text: String = str(tap.path)
			tap.clear()
			return "stuck at %s on the way to %s (%.2f m left, velocity %s; path %s)" % [player.global_position, goal, d,
					player.velocity, path_text.left(300)]
	if _flat(player.global_position, goal) > TapToMove.ARRIVE_DISTANCE + 0.05:
		return "stopped %.2f m from %s" % [_flat(player.global_position, goal), goal]
	return ""


func _random_yard_point(rng: RandomNumberGenerator) -> Vector3:
	var bounds: Dictionary = _layout["bounds"] as Dictionary
	var bx: Array = bounds["x"] as Array
	var bz: Array = bounds["z"] as Array
	return _origin() + Vector3(rng.randf_range(float(bx[0]), float(bx[1])), 0.0,
			rng.randf_range(float(bz[0]), float(bz[1])))


func test_bot_random_walk_for_ten_minutes_never_sticks() -> void:
	var zone: ZoneRoot = await _zone()
	var map: RID = await _synced_map(zone.get_node("Navigation") as NavigationRegion3D)
	var player: PlayerController = _bot_player(zone, map)
	var gate: Vector3 = _origin() + _v((_layout["gate"] as Dictionary)["inside_point"])
	var rng: RandomNumberGenerator = RandomNumberGenerator.new()
	rng.seed = 140
	var failures: PackedStringArray = []
	var steps: int = 0
	var legs: int = 0
	var gate_reached: int = 0
	var started: int = Time.get_ticks_msec()
	while float(steps) * STEP < BOT_SECONDS and failures.size() < 5:
		legs += 1
		if rng.randf() < 0.5:
			# Joystick wandering: a random direction and speed for 0.5–3 s (bumping into fences is allowed).
			player.set_move_input(Vector2.from_angle(rng.randf() * TAU) * rng.randf_range(0.4, 1.0))
			var n: int = int(rng.randf_range(0.5, 3.0) / STEP)
			for i: int in n:
				player.step(STEP)
				steps += 1
				var off: String = _off_walkable(map, player.global_position)
				if not off.is_empty():
					failures.append("wander left the walkable area at %s: %s" % [player.global_position, off])
					break
			player.set_move_input(Vector2.ZERO)
			continue
		# Tap-to-move leg: every fifth one to the gate, else a random point of the yard.
		var to_gate: bool = legs % 5 == 0
		var counter: Array[int] = [0]
		var why: String = _walk_to(player, map, gate if to_gate else _random_yard_point(rng), 60.0, counter)
		steps += counter[0]
		if not why.is_empty():
			failures.append(why)
		elif to_gate:
			gate_reached += 1
	prints("F140 bot: %.0f s of play in %d ms, %d legs, gate reached %d times" % [float(steps) * STEP,
			Time.get_ticks_msec() - started, legs, gate_reached])
	assert_array(Array(failures)).override_failure_message("\n".join(failures)).is_empty()
	assert_float(float(steps) * STEP).is_greater_equal(BOT_SECONDS)
	assert_int(gate_reached).is_greater(5)
	player.free()


func test_tap_to_move_reaches_every_yard_cell_and_never_climbs_equipment() -> void:
	var zone: ZoneRoot = await _zone()
	var map: RID = await _synced_map(zone.get_node("Navigation") as NavigationRegion3D)
	var player: PlayerController = _bot_player(zone, map)
	var origin: Vector3 = _origin()
	var bounds: Dictionary = _layout["bounds"] as Dictionary
	var cells: Array[Vector3] = []
	var x: float = float((bounds["x"] as Array)[0]) + 0.5
	while x < float((bounds["x"] as Array)[1]):
		var z: float = float((bounds["z"] as Array)[0]) + 0.5
		while z < float((bounds["z"] as Array)[1]):
			var p: Vector3 = origin + Vector3(x, 0, z)
			if _flat(NavigationServer3D.map_get_closest_point(map, p), p) < 0.3:
				cells.append(p)
			z += 1.0
		x += 1.0
	var rng: RandomNumberGenerator = RandomNumberGenerator.new()
	rng.seed = 29
	for i: int in range(cells.size() - 1, 0, -1):
		var j: int = rng.randi_range(0, i)
		var tmp: Vector3 = cells[i]
		cells[i] = cells[j]
		cells[j] = tmp
	var failures: PackedStringArray = []
	for cell: Vector3 in cells:
		var why: String = _walk_to(player, map, cell, 30.0)
		if not why.is_empty():
			failures.append(why)
	prints("F140 tap-to-move: %d of %d yard cells reached along the navmesh" % [cells.size() - failures.size(),
			cells.size()])
	assert_int(cells.size()).is_greater(200)
	assert_array(Array(failures)).override_failure_message("\n".join(failures)).is_empty()
	# A tap on equipment (above the slide, the swing, the carousel) walks to the closest navmesh point, not onto it.
	for id: String in ["slide", "swing", "carousel"]:
		var item: Dictionary = {}
		for raw: Variant in _layout["items"] as Array:
			if String((raw as Dictionary)["id"]) == id:
				item = raw as Dictionary
		var top: Vector3 = origin + _v(item["at"]) + Vector3(0, 2.0, 0)
		player.tap_to_move.set_target(top)
		assert_float(player.tap_to_move.target.y).override_failure_message(id).is_less(origin.y + 0.5)
		assert_str(_walk_to(player, map, top, 30.0)).override_failure_message(id).is_empty()
		assert_float(player.global_position.y).override_failure_message(id).is_less(origin.y + 0.5)
	player.free()
