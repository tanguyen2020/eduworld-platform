extends GdUnitTestSuite
## F148 (FR-GAME-003, CHARACTER_SYSTEM §3, WORLD_RENDERING §2 "Lớp vật lý"): the real zone scenes with the real player.
## - AC-02/AC-03: in every zone the boundary walls sit in the body `Bounds` (layer `world` only) and still stop the
##   player, and next to every wall (Hub south edge z = 27,1 at the lake opening x = 0 and the hedge x = −15; corners)
##   the SpringArm keeps the chosen length with the camera turned outwards (yaw ±30°) — the live run bug of 2026-12-06
##   (≈ 0,36 m at the Hub south edge, camera inside the head);
## - AC-05/AC-06: visible geometry (bodies of the loaded zone, including ones made at import) is on `camera_block`; next
##   to a Hub house the arm shortens on the player's side of the wall and, all around the corner, a sphere of radius
##   `camera_collision_margin` − 1 cm at the camera touches no `camera_block` shape;
## - AC-07: the camera pushed onto the player hides the avatar (shadow-only, blob shadow kept) and an open spot shows it
##   again, without any request;
## - AC-08: a remote player standing between the player and the camera does not pull the camera in.

const ZONES_DIR: String = "res://scenes/world/zones"
const PLAYER: String = "res://scenes/character/Player.tscn"
const REMOTE: String = "res://scenes/character/RemotePlayer.tscn"
const WORLD_BIT: int = 1
const CAMERA_BLOCK_BIT: int = 2
const BOUNDARY: String = "^(Boundary|Hedge)\\w*Collision$"
## Player capsule radius (Player.tscn) + a gap so the body starts free of the wall.
const STAND_OFF: float = 0.4
const SETTLE_PHYSICS: int = 3
## A free spot of the Hub plaza (south of the fountain, between the two south houses).
const HUB_OPEN: Vector3 = Vector3(0.0, 0.0, 14.0)

var _services: ServiceLocator = null


func before_test() -> void:
	_services = AppState.services


func after_test() -> void:
	AppState.services = _services


func _zone_dirs() -> PackedStringArray:
	var out: PackedStringArray = []
	for dir: String in DirAccess.get_directories_at(ZONES_DIR):
		if FileAccess.file_exists(ZONES_DIR.path_join(dir).path_join("Zone.tscn")):
			out.append(dir)
	out.sort()
	return out


## The zone (non-interactive: no services) with the real player under `Players`.
func _load(dir: String) -> Array:
	var zone: ZoneRoot = (load(ZONES_DIR.path_join(dir).path_join("Zone.tscn")) as PackedScene).instantiate() as ZoneRoot
	zone.interactive = false
	add_child(zone)
	var player: PlayerController = (load(PLAYER) as PackedScene).instantiate() as PlayerController
	zone.get_node("Players").add_child(player)
	await _physics(2)
	return [zone, player]


func _physics(n: int) -> void:
	for i: int in n:
		await get_tree().physics_frame


func _place(player: PlayerController, at: Vector3, yaw: float) -> void:
	player.set_move_input(Vector2.ZERO)
	player.velocity = Vector3.ZERO
	player.global_position = at
	player.camera_rig.set_yaw(yaw)
	await _physics(SETTLE_PHYSICS)


## Yaw that puts the camera (behind the player, +Z at yaw 0) towards `dir`.
static func _yaw_to(dir: Vector3) -> float:
	return atan2(dir.x, dir.z)


func _boundary_shapes(zone: Node) -> Array[CollisionShape3D]:
	var out: Array[CollisionShape3D] = []
	var re: RegEx = RegEx.create_from_string(BOUNDARY)
	for node: Node in zone.find_children("*", "CollisionShape3D", true, false):
		if re.search(String(node.name)) != null:
			out.append(node as CollisionShape3D)
	return out


## One wall as [outward unit direction, inner face coordinate along it, along-wall axis, half length, centre].
static func _wall(shape: CollisionShape3D) -> Array:
	var size: Vector3 = (shape.shape as BoxShape3D).size
	var o: Vector3 = shape.global_position
	if size.x < size.z:
		var out_x: Vector3 = Vector3(signf(o.x), 0.0, 0.0)
		return [out_x, absf(o.x) - size.x * 0.5, Vector3(0.0, 0.0, 1.0), size.z * 0.5, o]
	var out_z: Vector3 = Vector3(0.0, 0.0, signf(o.z))
	return [out_z, absf(o.z) - size.z * 0.5, Vector3(1.0, 0.0, 0.0), size.x * 0.5, o]


func _hit(player: PlayerController) -> float:
	return player.camera_rig.spring_arm.get_hit_length()


func _full(player: PlayerController) -> float:
	return player.camera_rig.spring_arm.spring_length


## F148-AC-02, AC-03, AC-05 (SC-001): every zone, every wall, walls invisible to the camera and still solid.
func test_boundary_walls_keep_the_camera_length_and_stop_the_player() -> void:
	var dirs: PackedStringArray = _zone_dirs()
	assert_int(dirs.size()).is_equal(12)
	for dir: String in dirs:
		var r: Array = await _load(dir)
		var zone: ZoneRoot = r[0] as ZoneRoot
		var player: PlayerController = r[1] as PlayerController
		_assert_layers(dir, zone)
		var shapes: Array[CollisionShape3D] = _boundary_shapes(zone)
		assert_int(shapes.size()).override_failure_message("%s: 4 boundary walls" % dir).is_equal(4)
		var walls: Array = []
		for shape: CollisionShape3D in shapes:
			assert_str(String(shape.get_parent().name)).override_failure_message("%s %s under Bounds" % [dir, shape.name]).is_equal("Bounds")
			walls.append(_wall(shape))
		for wall: Array in walls:
			var out_dir: Vector3 = wall[0] as Vector3
			var along: Vector3 = wall[2] as Vector3
			var centre: Vector3 = wall[4] as Vector3
			var inner: float = float(wall[1])
			var spots: Array[float] = [centre.dot(along), centre.dot(along) + float(wall[3]) * 0.5, centre.dot(along) - float(wall[3]) * 0.5]
			if dir == "main_hub" and out_dir.z > 0.5:
				spots = [0.0, -15.0]
			for s: float in spots:
				var at: Vector3 = out_dir * (inner - STAND_OFF) + along * s
				for deg: float in [0.0, 30.0, -30.0]:
					var yaw: float = _yaw_to(out_dir) + deg_to_rad(deg)
					await _place(player, at, yaw)
					assert_float(_hit(player)).override_failure_message("%s wall %s at %s yaw %+d°: spring %.2f / %.2f" % [
							dir, out_dir, player.global_position, int(deg), _hit(player), _full(player)]).is_equal_approx(_full(player), 0.01)
			# Walking into the wall: still stopped at the zone edge.
			await _place(player, out_dir * (inner - STAND_OFF - 1.0) + along * centre.dot(along), _yaw_to(out_dir))
			player.set_move_input(Vector2(0.0, -1.0))
			await _physics(45)
			player.set_move_input(Vector2.ZERO)
			assert_float(player.global_position.dot(out_dir)).override_failure_message("%s: player passed the wall %s (%s)" % [
					dir, out_dir, player.global_position]).is_less_equal(inner - 0.3)
		# Corner between two walls (first x wall + first z wall), camera outwards diagonally ±30°.
		var wx: Array = walls.filter(func(w: Array) -> bool: return absf((w[0] as Vector3).x) > 0.5)[0]
		var wz: Array = walls.filter(func(w: Array) -> bool: return absf((w[0] as Vector3).z) > 0.5)[0]
		var corner: Vector3 = (wx[0] as Vector3) * (float(wx[1]) - STAND_OFF) + (wz[0] as Vector3) * (float(wz[1]) - STAND_OFF)
		for deg: float in [0.0, 30.0, -30.0]:
			await _place(player, corner, _yaw_to((wx[0] as Vector3) + (wz[0] as Vector3)) + deg_to_rad(deg))
			assert_float(_hit(player)).override_failure_message("%s corner %s yaw %+d°: spring %.2f" % [dir, corner, int(deg),
					_hit(player)]).is_equal_approx(_full(player), 0.01)
		zone.queue_free()
		await await_idle_frame()


## The loaded zone (bodies made at import included): Bounds on world only, every other static body on world +
## camera_block; no other collision object (areas, the player) on camera_block.
func _assert_layers(dir: String, zone: Node) -> void:
	var bounds: StaticBody3D = zone.get_node_or_null("Bounds") as StaticBody3D
	assert_object(bounds).override_failure_message("%s: Bounds" % dir).is_not_null()
	if bounds != null:
		assert_int(bounds.collision_layer).override_failure_message("%s: Bounds layer" % dir).is_equal(WORLD_BIT)
	for node: Node in zone.find_children("*", "CollisionObject3D", true, false):
		var body: CollisionObject3D = node as CollisionObject3D
		if body == bounds:
			continue
		if body is StaticBody3D:
			assert_int(body.collision_layer & (WORLD_BIT | CAMERA_BLOCK_BIT)).override_failure_message("%s: %s on world + camera_block" % [
					dir, zone.get_path_to(body)]).is_equal(WORLD_BIT | CAMERA_BLOCK_BIT)
		else:
			assert_int(body.collision_layer & CAMERA_BLOCK_BIT).override_failure_message("%s: %s off camera_block" % [
					dir, zone.get_path_to(body)]).is_equal(0)


## F148-AC-05, AC-06: a Hub house stops the camera on the player's side; around its corner the camera keeps
## `camera_collision_margin` from every camera_block surface.
func test_house_wall_stops_the_camera_outside_the_wall() -> void:
	var r: Array = await _load("main_hub")
	var zone: ZoneRoot = r[0] as ZoneRoot
	var player: PlayerController = r[1] as PlayerController
	var house: CollisionShape3D = zone.get_node("Static/HouseSouthWestCollision") as CollisionShape3D
	var half: Vector3 = (house.shape as BoxShape3D).size * 0.5
	var north_face: float = house.global_position.z - half.z
	var west_face: float = house.global_position.x - half.x
	# Back to the north face, camera turned towards the house (+Z).
	await _place(player, Vector3(house.global_position.x, 0.0, north_face - STAND_OFF), 0.0)
	var camera: Camera3D = player.find_child("Camera3D", true, false) as Camera3D
	assert_float(_hit(player)).override_failure_message("arm shortened by the house").is_less(_full(player) - 1.0)
	assert_float(camera.global_position.z).override_failure_message("camera on the player's side").is_less_equal(north_face - CharacterDefaults.CAMERA_COLLISION_MARGIN + 0.01)
	# Around the north-west corner, every 15°.
	var space: PhysicsDirectSpaceState3D = player.get_world_3d().direct_space_state
	var sphere: SphereShape3D = SphereShape3D.new()
	sphere.radius = CharacterDefaults.CAMERA_COLLISION_MARGIN - 0.01
	var query: PhysicsShapeQueryParameters3D = PhysicsShapeQueryParameters3D.new()
	query.shape = sphere
	query.collision_mask = CAMERA_BLOCK_BIT
	for spot: Vector3 in [Vector3(west_face - STAND_OFF, 0.0, north_face - STAND_OFF), Vector3(west_face - STAND_OFF, 0.0, north_face + 1.0)]:
		for step: int in 24:
			await _place(player, spot, deg_to_rad(15.0 * step))
			query.transform = Transform3D(Basis.IDENTITY, camera.global_position)
			var hits: Array[Dictionary] = space.intersect_shape(query, 4)
			assert_array(hits).override_failure_message("camera at %s (yaw %d°, spring %.2f) inside %s" % [camera.global_position,
					15 * step, _hit(player), hits]).is_empty()
	zone.queue_free()
	await await_idle_frame()


## F148-AC-07, AC-08: next to the house, zoomed to 4 m at −10°, the avatar hides (blob shadow kept); on an open spot it
## shows again on the next frame; a remote player between the player and the camera does not move the camera; no
## request leaves the client.
func test_camera_on_the_player_hides_the_avatar_and_others_do_not_block() -> void:
	var harness: AuthHarness = AuthHarness.create()
	AppState.services = ServiceLocator.new(harness.api, AppState, harness.clock)
	var r: Array = await _load("main_hub")
	var zone: ZoneRoot = r[0] as ZoneRoot
	var player: PlayerController = r[1] as PlayerController
	var rig: CameraRig = player.camera_rig
	var requests_before: int = harness.http.requests.size()
	var house: CollisionShape3D = zone.get_node("Static/HouseSouthWestCollision") as CollisionShape3D
	var north_face: float = house.global_position.z - (house.shape as BoxShape3D).size.z * 0.5
	var blob: BlobShadow = player.avatar.find_child("BlobShadow", true, false) as BlobShadow
	var blob_visible: bool = blob.visible
	for i: int in 10:
		rig.zoom(-1.0)
	rig.orbit(Vector2(0.0, -100000.0), 0.01)
	assert_float(rad_to_deg(rig.pitch())).is_equal_approx(CharacterDefaults.CAMERA_PITCH_MAX_DEG, 0.01)
	await _place(player, Vector3(house.global_position.x, 0.0, north_face - STAND_OFF), 0.0)
	assert_bool(rig.avatar_hidden).override_failure_message("camera %.2f m out at %s, avatar bounds %s, avatar hidden" % [_hit(player), (player.find_child("Camera3D", true, false) as Camera3D).global_position, rig.avatar_bounds_world()]).is_true()
	var shadow_only: int = 0
	for node: Node in player.avatar.find_children("*", "GeometryInstance3D", true, false):
		var g: GeometryInstance3D = node as GeometryInstance3D
		if g is BlobShadow:
			continue
		if g.cast_shadow == GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY:
			shadow_only += 1
		else:
			assert_int(g.layers).override_failure_message("%s not drawn" % g.name).is_equal(0)
	assert_int(shadow_only).override_failure_message("the avatar keeps a sun shadow").is_greater(0)
	assert_bool(blob.visible).is_equal(blob_visible)
	# Open spot: shown again on the next physics frame.
	player.global_position = HUB_OPEN
	await _physics(2)
	assert_bool(rig.avatar_hidden).is_false()
	# A remote player right behind the player, between it and the camera.
	await _place(player, HUB_OPEN, 0.0)
	assert_float(_hit(player)).is_equal_approx(_full(player), 0.01)
	var remote: Node3D = (load(REMOTE) as PackedScene).instantiate() as Node3D
	zone.add_child(remote)
	remote.global_position = HUB_OPEN + Vector3(0.0, 0.0, 1.5)
	for node: Node in remote.find_children("*", "CollisionObject3D", true, false):
		assert_int((node as CollisionObject3D).collision_layer & CAMERA_BLOCK_BIT).is_equal(0)
	await _physics(SETTLE_PHYSICS)
	assert_float(_hit(player)).override_failure_message("remote player does not block").is_equal_approx(_full(player), 0.01)
	assert_bool(rig.avatar_hidden).is_false()
	assert_int(harness.http.requests.size()).override_failure_message("no request").is_equal(requests_before)
	zone.queue_free()
	await await_idle_frame()
	harness.dispose()
