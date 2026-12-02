extends GdUnitTestSuite
## F138-AC-25, F138-AC-27 (TC-PERF-027, TC-PERF-009; PERFORMANCE_BUDGET §5, §7, §8; CHARACTER_SYSTEM §4.2, §5.2): the
## Main Hub with 40 different textured avatars in their heaviest looks (every accessory slot) stays inside
## `scene_budget_hub` (static proxy of the benchmark, Mobile/Web column + CI tolerance) when each avatar draws the LOD
## of its distance (LOD0 < 1st distance, LOD1 < 2nd, LOD2 beyond, impostor past the 3rd / past `full_characters`), the
## 40 avatars share exactly the three materials `chr_skin` / `chr_hair` / `chr_cloth` (per-instance colours), and one
## textured avatar costs at most 4 surfaces (≤ 8 passes with the outline). FPS p10 on the renderers is the
## `ZoneBenchmark.tscn --area=main_hub --avatars=40` run (quickstart §5).

const Bench := preload("res://tests/perf/zone_benchmark.gd")
const HubBench := preload("res://tests/perf/main_hub_benchmark.gd")
const AVATARS: int = 40


func before_test() -> void:
	TexturedKit.enabled = true
	TexturedKit.unavailable = PackedStringArray()


func _hub() -> ZoneRoot:
	var zone: ZoneRoot = (load(Bench.zone_path("main_hub")) as PackedScene).instantiate() as ZoneRoot
	zone.interactive = false
	add_child(zone)
	return zone


func test_forty_heaviest_avatars_stay_in_the_hub_budget() -> void:
	var zone: ZoneRoot = _hub()
	await get_tree().process_frame
	var hub_stats: Dictionary = HubBench.scene_stats(zone)
	var viewer: Vector3 = Bench.AVATAR_CENTER
	var players: Array[RemotePlayer] = Bench.spawn_avatars(zone, AVATARS, viewer, QualityPolicy.MEDIUM)
	await get_tree().process_frame
	assert_int(players.size()).is_equal(AVATARS)
	var triangles: int = 0
	var passes: int = 0
	var full: int = 0
	var materials: Dictionary = {}
	for rp: RemotePlayer in players:
		assert_bool(rp.avatar.textured).is_true()
		var cost: Dictionary = Bench.avatar_cost(rp, viewer)
		triangles += int(cost["triangles"])
		passes += int(cost["passes"])
		full += 1 if rp.lod != RemotePlayer.Lod.IMPOSTOR else 0
		for mi: MeshInstance3D in rp.avatar.textured_lods() + rp.avatar.face_lods():
			for s: int in mi.mesh.get_surface_count():
				var m: Material = mi.get_active_material(s)
				materials[m.get_meta(&"outline_of", m)] = true  # F138-4: the no-outline copy of LOD1+ is the same preset
			assert_int(mi.mesh.get_surface_count()).is_less_equal(3)
	prints("F138 hub40 static:", JSON.stringify(hub_stats), "avatars triangles", triangles, "passes", passes, "full", full)
	assert_int(full).is_equal(QualityPolicy.full_characters(QualityPolicy.MEDIUM, false))
	assert_int(materials.size()).is_equal(3)
	assert_int(int(hub_stats["triangles"]) + triangles).is_less_equal(int(HubBench.BUDGET_TRIANGLES * HubBench.TOLERANCE))
	zone.free()


func test_one_textured_avatar_costs_at_most_eight_passes() -> void:
	var zone: ZoneRoot = _hub()
	var players: Array[RemotePlayer] = Bench.spawn_avatars(zone, 1, Bench.AVATAR_CENTER, QualityPolicy.HIGH)
	await get_tree().process_frame
	var cost: Dictionary = Bench.avatar_cost(players[0], Bench.AVATAR_CENTER + Vector3(0, 0, 3))
	assert_int(int(cost["passes"])).is_less_equal(8)
	assert_int(int(cost["triangles"])).is_less_equal(8000)
	zone.free()
