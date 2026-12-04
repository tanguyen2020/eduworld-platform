extends GdUnitTestSuite
## F138-4 (TC-PERF-027; PERFORMANCE_BUDGET §5, §7, §8; CHARACTER_SYSTEM §4.2 "Gộp mảnh avatar F068"): the release crowd
## (F068 code avatars with the hybrid clips) fits the draw-call budget of the Hub (`scene_budget_hub`, 100) —
## - a remote F068 avatar draws its body, outfit, hair and accessories as ONE merged skinned mesh (CodeAvatarMerge)
##   plus its expression face: ≤ 4 passes within the outline distance (+ the ink outline), ≤ 3 beyond (counting its
##   blob shadow or shadow pass), the parts staying in the tree;
## - per-avatar tints (skin, hair colour, item tints) are the `part_albedo` slots of its own material, the merged mesh
##   is shared by avatars wearing the same items;
## - every impostor of the crowd is one instance of the RemotePlayerSync MultiMesh (one draw call for all), and a far
##   player drawn as an impostor carries no name tag;
## - the local player, previews and NPCs keep their separate parts.
## The engine count on the Mobile / Compatibility renderers is `ZoneBenchmark --area=main_hub --avatars=40 --kit=code`
## (PERFORMANCE_BUDGET §8).

const Bench := preload("res://tests/perf/zone_benchmark.gd")
const RIG: String = "res://scenes/character/AvatarRig.tscn"
const AVATARS: int = 40


func before_test() -> void:
	TexturedKit.enabled = false  # the release look: F068 code avatars
	TexturedKit.unavailable = PackedStringArray()
	CodeAvatarMerge.clear_cache()


func after_test() -> void:
	TexturedKit.enabled = true


func _hub() -> ZoneRoot:
	var zone: ZoneRoot = (load(Bench.zone_path("main_hub")) as PackedScene).instantiate() as ZoneRoot
	zone.interactive = false
	add_child(zone)
	return zone


func _visible_meshes(rp: RemotePlayer) -> Array[MeshInstance3D]:
	var out: Array[MeshInstance3D] = []
	for node: Node in rp.avatar.find_children("*", "MeshInstance3D", true, false):
		var mi: MeshInstance3D = node as MeshInstance3D
		# Main pass: the blob shadow and the shadow-only ShadowBody (sun shadow pass, Thấp/Trung bình) are not counted.
		if mi.is_visible_in_tree() and mi.mesh != null and not mi is BlobShadow \
				and mi.cast_shadow != GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY:
			out.append(mi)
	return out


func _part_meshes(avatar: AvatarBuilder) -> Array[MeshInstance3D]:
	var out: Array[MeshInstance3D] = [avatar.body_mesh]
	for slot: String in AvatarBuilder.ITEM_SLOTS:
		var anchor: Node3D = avatar.slot_anchor(slot)
		if anchor != null:
			for child: Node in anchor.get_children():
				if child is MeshInstance3D:
					out.append(child as MeshInstance3D)
	return out


func test_remote_avatar_draws_one_merged_mesh_and_its_face() -> void:
	var zone: ZoneRoot = _hub()
	var players: Array[RemotePlayer] = Bench.spawn_avatars(zone, 1, Bench.AVATAR_CENTER, QualityPolicy.MEDIUM)
	await get_tree().process_frame
	var rp: RemotePlayer = players[0]
	var merged: MeshInstance3D = rp.avatar.merged_mesh()
	assert_object(merged).is_not_null()
	var parts: Array[MeshInstance3D] = _part_meshes(rp.avatar)
	# Body + outfit + hair + 4 accessories of the heaviest look, all still in the tree but hidden.
	assert_int(parts.size()).is_equal(7)
	var triangles: int = 0
	for mi: MeshInstance3D in parts:
		assert_bool(mi.visible).override_failure_message(String(mi.get_path())).is_false()
		triangles += mi.mesh.get_faces().size() / 3
	assert_int(merged.mesh.get_surface_count()).is_equal(1)
	assert_int(merged.mesh.get_faces().size() / 3).is_equal(triangles)
	assert_bool(AvatarBuilder.is_skinned(merged.mesh)).is_true()
	var shown: Array[MeshInstance3D] = _visible_meshes(rp)
	assert_int(shown.size()).override_failure_message(str(shown)).is_equal(2)
	assert_bool(rp.avatar.face_mesh in shown).is_true()
	# Passes: merged body + its outline + face + blob / shadow within 8 m; no outline beyond.
	var near: Dictionary = Bench.avatar_cost(rp, rp.global_position + Vector3(0, 0, 3))
	assert_int(int(near["passes"])).is_less_equal(4)
	# Sun shadow pass at Trung bình: the single ShadowBody, the merged body and face cast nothing (2026-12-04).
	assert_int(int(near["shadow_passes"])).is_equal(1)
	rp.avatar.set_outline(false)
	var far: Dictionary = Bench.avatar_cost(rp, rp.global_position + Vector3(0, 0, 12))
	assert_int(int(far["passes"])).is_less_equal(3)
	zone.free()


func test_merged_tints_and_attached_parts_follow_the_rig() -> void:
	var zone: ZoneRoot = _hub()
	var players: Array[RemotePlayer] = Bench.spawn_avatars(zone, 1, Bench.AVATAR_CENTER, QualityPolicy.MEDIUM)
	await get_tree().process_frame
	var avatar: AvatarBuilder = players[0].avatar
	var merged: MeshInstance3D = avatar.merged_mesh()
	var mat: ShaderMaterial = merged.material_override as ShaderMaterial
	var tints: PackedColorArray = mat.get_shader_parameter(CodeAvatarMerge.PARAM_PART_ALBEDO) as PackedColorArray
	assert_int(tints.size()).is_equal(CodeAvatarMerge.MAX_PARTS)
	assert_object(tints[0]).is_equal(avatar.skin_color())
	assert_bool(tints.has(avatar.hair_color())).is_true()
	# Tinted faces moved to the part slots (UV.y ≥ 2); palette faces untouched.
	var arrays: Array = merged.mesh.surface_get_arrays(0)
	var uvs: PackedVector2Array = arrays[Mesh.ARRAY_TEX_UV] as PackedVector2Array
	var slots: Dictionary = {}
	for uv: Vector2 in uvs:
		assert_bool(uv.y < 1.0 or uv.y >= CodeAvatarMerge.PART_UV_BASE).override_failure_message(str(uv)).is_true()
		if uv.y >= CodeAvatarMerge.PART_UV_BASE:
			slots[int(uv.y - CodeAvatarMerge.PART_UV_BASE)] = true
	assert_bool(slots.has(0)).override_failure_message("skin slot").is_true()
	assert_bool(slots.has(1) or slots.has(2)).override_failure_message("hair / outfit slots").is_true()
	# The hair (an unskinned part on the head anchor) is bound 100 % to the head bone at its rest place.
	var hair: MeshInstance3D = avatar.slot_anchor("hair").get_child(0) as MeshInstance3D
	var hair_aabb: AABB = avatar.skeleton.get_bone_global_rest(KidSkeleton.HEAD) * avatar.slot_anchor("hair").transform \
			* hair.transform * hair.mesh.get_aabb()
	var verts: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX] as PackedVector3Array
	var bones: PackedInt32Array = arrays[Mesh.ARRAY_BONES] as PackedInt32Array
	var weights: PackedFloat32Array = arrays[Mesh.ARRAY_WEIGHTS] as PackedFloat32Array
	var head_count: int = 0
	var head_box: AABB = AABB()
	for v: int in verts.size():
		if bones[v * 4] == KidSkeleton.HEAD and is_equal_approx(weights[v * 4], 1.0):
			head_box = AABB(verts[v], Vector3.ZERO) if head_count == 0 else head_box.expand(verts[v])
			head_count += 1
	assert_int(head_count).is_greater(hair.mesh.get_faces().size())
	assert_bool(head_box.grow(0.001).encloses(hair_aabb)).override_failure_message("%s vs %s" % [head_box, hair_aabb]).is_true()
	zone.free()


func test_same_items_share_the_merged_mesh_and_a_new_look_rebuilds_it() -> void:
	var zone: ZoneRoot = _hub()
	var players: Array[RemotePlayer] = Bench.spawn_avatars(zone, 37, Bench.AVATAR_CENTER, QualityPolicy.MEDIUM)
	await get_tree().process_frame
	# heavy_look(i) repeats its items every 36 looks (hair × outfit cycles), with another skin / hair colour.
	var a: RemotePlayer = players[0]
	var b: RemotePlayer = players[36]
	if Bench.heavy_look(0)["hair"]["item_id"] == Bench.heavy_look(36)["hair"]["item_id"] \
			and Bench.heavy_look(0)["outfit"]["item_id"] == Bench.heavy_look(36)["outfit"]["item_id"]:
		assert_object(a.avatar.merged_mesh().mesh).is_same(b.avatar.merged_mesh().mesh)
	var before: Mesh = a.avatar.merged_mesh().mesh
	var look: Dictionary = Bench.heavy_look(1)
	a.avatar.apply(AvatarConfigModel.from_dict(look))
	assert_object(a.avatar.merged_mesh().mesh).is_not_same(before)
	for mi: MeshInstance3D in _part_meshes(a.avatar):
		assert_bool(mi.visible).is_false()
	assert_int(_visible_meshes(a).size()).is_equal(2)
	zone.free()


func test_local_rig_keeps_separate_parts() -> void:
	var rig: AvatarBuilder = auto_free((load(RIG) as PackedScene).instantiate()) as AvatarBuilder
	add_child(rig)
	rig.apply(AvatarConfigModel.from_dict(Bench.heavy_look(3)))
	assert_object(rig.merged_mesh()).is_null()
	for mi: MeshInstance3D in _part_meshes(rig):
		assert_bool(mi.visible).is_true()


func test_impostors_are_one_multimesh_and_carry_no_name_tag() -> void:
	var zone: ZoneRoot = _hub()
	var players: Array[RemotePlayer] = Bench.spawn_avatars(zone, AVATARS, Bench.AVATAR_CENTER, QualityPolicy.MEDIUM)
	await get_tree().process_frame
	var batch: MultiMeshInstance3D = null
	for node: Node in zone.get_children():
		if node is MultiMeshInstance3D and node.name.begins_with("ImpostorBatch"):
			batch = node as MultiMeshInstance3D
	assert_object(batch).is_not_null()
	var full: int = QualityPolicy.full_characters(QualityPolicy.MEDIUM, false)
	assert_int(batch.multimesh.visible_instance_count).is_equal(AVATARS - full)
	assert_object(batch.multimesh.mesh).is_not_null()
	for rp: RemotePlayer in players:
		var impostor: bool = rp.lod == RemotePlayer.Lod.IMPOSTOR
		assert_bool(rp.impostor_shown()).is_equal(impostor)
		assert_bool(rp.impostor.visible).override_failure_message("own impostor node is batched").is_false()
		assert_bool(rp.nickname_label.visible).is_equal(not impostor)
	zone.free()


func test_forty_f068_avatars_cost_a_bounded_number_of_passes() -> void:
	var zone: ZoneRoot = _hub()
	await get_tree().process_frame
	var viewer: Vector3 = Bench.AVATAR_CENTER
	var players: Array[RemotePlayer] = Bench.spawn_avatars(zone, AVATARS, viewer, QualityPolicy.MEDIUM)
	await get_tree().process_frame
	var passes: int = 0
	var labels: int = 0
	var full: int = 0
	for rp: RemotePlayer in players:
		assert_bool(rp.avatar.textured).is_false()
		passes += int(Bench.avatar_cost(rp, viewer)["passes"])
		labels += 1 if rp.nickname_label.is_visible_in_tree() else 0
		full += 0 if rp.lod == RemotePlayer.Lod.IMPOSTOR else 1
	# Structural bound of the crowd, whatever the hub around it: ≤ 4 passes per full avatar (merged body, outline, face,
	# blob / shadow), the impostors cost nothing on their own (one MultiMesh for all of them), one name tag per full
	# avatar. The engine count of hub + crowd is ZoneBenchmark on Mobile / Compatibility (PERFORMANCE_BUDGET §8).
	assert_int(full).is_equal(QualityPolicy.full_characters(QualityPolicy.MEDIUM, false))
	assert_int(passes).is_less_equal(full * 4)
	assert_int(labels).is_equal(full)
	prints("F138-4 hub40 F068 static:", JSON.stringify({"full": full, "passes": passes, "labels": labels}))
	zone.free()
