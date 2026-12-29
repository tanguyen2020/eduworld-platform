extends GdUnitTestSuite
## Owner round 2026-12-30 "each named NPC has its own recognisable look" (WORLD_DESIGN §2.3, CHARACTER_SYSTEM §4.2): the
## body comes from the `npc_id`, no two named NPCs look alike — by outline or by colour — and every body stays one surface
## (one draw call plus its ink pass) inside the NPC triangle budget.

const NPC: String = "res://scenes/npc/NPC.tscn"
const ZONES_DIR: String = "res://scenes/world/zones"
const NpcArt := preload("res://tools/art/npc_art.gd")
## PERFORMANCE_BUDGET §8 "NPC chính".
const BUDGET_NPC: int = 10000
## Share of the surface that must be painted differently between any two NPCs.
const COLOUR_DIFFERENCE: float = 0.3


## npc ids placed in the zone scenes.
static func _placed() -> PackedStringArray:
	var out: PackedStringArray = PackedStringArray()
	var pattern: RegEx = RegEx.create_from_string("npc_id = \"([^\"]+)\"")
	for zone: String in DirAccess.get_directories_at(ZONES_DIR):
		for hit: RegExMatch in pattern.search_all(FileAccess.get_file_as_string("%s/%s/Zone.tscn" % [ZONES_DIR, zone])):
			if not out.has(hit.get_string(1)):
				out.append(hit.get_string(1))
	return out


func _mesh(id: String) -> ArrayMesh:
	var npc: NpcAnchor = auto_free((load(NPC) as PackedScene).instantiate()) as NpcAnchor
	npc.npc_id = id
	add_child(npc)
	return npc.rig.body_mesh.mesh as ArrayMesh


## palette slot → share of the surface area.
static func _colours(mesh: ArrayMesh) -> Dictionary:
	var arrays: Array = mesh.surface_get_arrays(0)
	var verts: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX] as PackedVector3Array
	var uvs: PackedVector2Array = arrays[Mesh.ARRAY_TEX_UV] as PackedVector2Array
	var index: Variant = arrays[Mesh.ARRAY_INDEX]
	var order: PackedInt32Array = index as PackedInt32Array if index != null else PackedInt32Array(range(verts.size()))
	var out: Dictionary = {}
	var total: float = 0.0
	for i: int in range(0, order.size(), 3):
		var a: Vector3 = verts[order[i]]
		var area: float = (verts[order[i + 1]] - a).cross(verts[order[i + 2]] - a).length() * 0.5
		var slot: int = int(uvs[order[i]].x)
		out[slot] = float(out.get(slot, 0.0)) + area
		total += area
	for slot: int in out:
		out[slot] = float(out[slot]) / total
	return out


func test_every_npc_of_the_zones_has_a_look_of_its_own() -> void:
	var ids: PackedStringArray = _placed()
	assert_int(ids.size()).is_equal(NpcArt.NAMED.size())
	var seen: Dictionary = {}
	for id: String in ids:
		assert_bool(id.trim_prefix("npc.") in NpcArt.NAMED).override_failure_message(id).is_true()
		var path: String = _mesh(id).resource_path
		assert_str(path).is_equal(NpcAnchor.look_path(id))
		assert_bool(seen.has(path)).override_failure_message(id).is_false()
		seen[path] = true


func test_no_two_named_npcs_are_painted_alike() -> void:
	var colours: Array[Dictionary] = []
	for look: String in NpcArt.NAMED:
		colours.append(_colours(_mesh("npc." + look)))
	for i: int in colours.size():
		for j: int in range(i + 1, colours.size()):
			var shared: float = 0.0
			for slot: int in colours[i]:
				shared += minf(float(colours[i][slot]), float(colours[j].get(slot, 0.0)))
			assert_float(1.0 - shared).override_failure_message("%s and %s share %.2f of their colours" % [NpcArt.NAMED[i], NpcArt.NAMED[j],
				shared]).is_greater(COLOUR_DIFFERENCE)


func test_named_npcs_stay_inside_the_budget() -> void:
	for look: String in NpcArt.NAMED:
		var mesh: ArrayMesh = _mesh("npc." + look)
		assert_int(mesh.get_surface_count()).override_failure_message(look).is_equal(1)
		assert_int(mesh.get_faces().size() / 3).override_failure_message(look).is_less_equal(BUDGET_NPC)


func test_an_unknown_npc_is_a_villager_and_always_the_same_one() -> void:
	var first: ArrayMesh = _mesh("npc.nobody_yet")
	assert_object(first).is_same(_mesh("npc.nobody_yet"))
	assert_bool(first.resource_path.contains("farmer") or first.resource_path.contains("scholar")).is_true()
