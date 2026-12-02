extends SceneTree
## F140 T024 (TC-WLD-007; WORLD_RENDERING §10): bakes the navigation mesh of a zone scene from its static colliders
## (terrain, boundary walls, buildings and the playground's simplified `-colonly` collision) with the agent of the
## playground layout (radius `agent_radius_m` 0.4 m, child height), and saves it next to the scene. The zone's
## `Navigation` region references the file. Headless and deterministic:
##   godot --headless --path src/game -s res://tools/world/bake_navmesh.gd -- --area=social_zone [--check]
## `--check` exits 1 when the committed navmesh differs from a fresh bake (vertices/polygons).

const AGENT_RADIUS: float = 0.4
const AGENT_HEIGHT: float = 1.2
const AGENT_MAX_CLIMB: float = 0.2
const CELL_SIZE: float = 0.1
const CELL_HEIGHT: float = 0.1


func _initialize() -> void:
	_run.call_deferred()


func _arg(arg_name: String, fallback: String) -> String:
	for arg: String in OS.get_cmdline_user_args():
		if arg.begins_with("--%s=" % arg_name):
			return arg.trim_prefix("--%s=" % arg_name)
	return fallback


static func navmesh_path(area: String) -> String:
	return "res://scenes/world/zones/%s/navmesh_%s.res" % [area, area]


## A fresh navigation mesh of `zone` (already in the tree, one frame after `_ready`).
static func bake(zone: Node3D) -> NavigationMesh:
	var nav: NavigationMesh = NavigationMesh.new()
	nav.agent_radius = AGENT_RADIUS
	nav.agent_height = AGENT_HEIGHT
	nav.agent_max_climb = AGENT_MAX_CLIMB
	nav.cell_size = CELL_SIZE
	nav.cell_height = CELL_HEIGHT
	nav.geometry_parsed_geometry_type = NavigationMesh.PARSED_GEOMETRY_STATIC_COLLIDERS
	nav.geometry_source_geometry_mode = NavigationMesh.SOURCE_GEOMETRY_ROOT_NODE_CHILDREN
	var source: NavigationMeshSourceGeometryData3D = NavigationMeshSourceGeometryData3D.new()
	NavigationServer3D.parse_source_geometry_data(nav, source, zone)
	NavigationServer3D.bake_from_source_geometry_data(nav, source)
	var spawn: Node3D = zone.find_child("SpawnPoints", false, false) as Node3D
	var seed_point: Vector3 = spawn.get_child(0).global_position if spawn != null and spawn.get_child_count() > 0 else Vector3.ZERO
	return prune_islands(nav, seed_point)


## Keeps only the polygons connected (by a shared edge) to the polygon nearest `seed_point` (the default spawn): the
## floors enclosed by a collider (inside the sand pit ring, under the climbing dome) are not places a child can walk to
## (F140-AC-03: every navmesh point reachable from the gate).
static func prune_islands(nav: NavigationMesh, seed_point: Vector3) -> NavigationMesh:
	var verts: PackedVector3Array = nav.get_vertices()
	var polys: Array[PackedInt32Array] = []
	for i: int in nav.get_polygon_count():
		polys.append(nav.get_polygon(i))
	var by_edge: Dictionary = {}
	for i: int in polys.size():
		var p: PackedInt32Array = polys[i]
		for k: int in p.size():
			var a: int = p[k]
			var b: int = p[(k + 1) % p.size()]
			var key: Vector2i = Vector2i(mini(a, b), maxi(a, b))
			if not by_edge.has(key):
				by_edge[key] = []
			(by_edge[key] as Array).append(i)
	var start: int = -1
	var best: float = INF
	for i: int in polys.size():
		var c: Vector3 = Vector3.ZERO
		for v: int in polys[i]:
			c += verts[v]
		c /= float(polys[i].size())
		var d: float = Vector2(c.x - seed_point.x, c.z - seed_point.z).length() + absf(c.y - seed_point.y)
		if d < best:
			best = d
			start = i
	if start < 0:
		return nav
	var keep: Dictionary = {start: true}
	var queue: Array[int] = [start]
	while not queue.is_empty():
		var i: int = queue.pop_back()
		var p: PackedInt32Array = polys[i]
		for k: int in p.size():
			var key: Vector2i = Vector2i(mini(p[k], p[(k + 1) % p.size()]), maxi(p[k], p[(k + 1) % p.size()]))
			for j: Variant in by_edge[key] as Array:
				if not keep.has(int(j)):
					keep[int(j)] = true
					queue.append(int(j))
	var remap: Dictionary = {}
	var out_verts: PackedVector3Array = []
	var out_polys: Array[PackedInt32Array] = []
	for i: int in polys.size():
		if not keep.has(i):
			continue
		var q: PackedInt32Array = []
		for v: int in polys[i]:
			if not remap.has(v):
				remap[v] = out_verts.size()
				out_verts.append(verts[v])
			q.append(int(remap[v]))
		out_polys.append(q)
	nav.clear_polygons()
	nav.set_vertices(out_verts)
	for q: PackedInt32Array in out_polys:
		nav.add_polygon(q)
	return nav


static func same(a: NavigationMesh, b: NavigationMesh) -> bool:
	if a == null or b == null or a.get_polygon_count() != b.get_polygon_count():
		return false
	var va: PackedVector3Array = a.get_vertices()
	var vb: PackedVector3Array = b.get_vertices()
	if va.size() != vb.size():
		return false
	for i: int in va.size():
		if not va[i].is_equal_approx(vb[i]):
			return false
	return true


func _run() -> void:
	var area: String = _arg("area", "social_zone")
	if RegEx.create_from_string("^[a-z0-9_]{1,64}$").search(area) == null:
		quit(2)
		return
	var zone: Node3D = (load("res://scenes/world/zones/%s/Zone.tscn" % area) as PackedScene).instantiate() as Node3D
	zone.set("interactive", false)
	root.add_child(zone)
	for i: int in 3:
		await process_frame
	var nav: NavigationMesh = bake(zone)
	var path: String = navmesh_path(area)
	if OS.get_cmdline_user_args().has("--check"):
		var current: NavigationMesh = load(path) as NavigationMesh if ResourceLoader.exists(path) else null
		var ok: bool = same(current, nav)
		print("bake_navmesh: %s %s (%d polygons)" % [path, "matches" if ok else "DIFFERS", nav.get_polygon_count()])
		quit(0 if ok else 1)
		return
	var err: int = ResourceSaver.save(nav, path)
	print("bake_navmesh: %s %d polygons, %d vertices (%s)" % [path, nav.get_polygon_count(), nav.get_vertices().size(),
			error_string(err)])
	quit(0 if err == OK else 1)
