extends GdUnitTestSuite
## F138-AC-28 (US6, T037) under the hybrid decision (spec Clarifications 2026-12-04 [Confirmed — owner "chốt hết"]):
## the main NPCs (Bưu tá, Nông dân, Học giả) share the release look of the students — the F068 code character on the
## `kid_base` rig, animated by the release clip set `anim_kid_a` (adapted to the F068 rest), the F068 face meshes
## with their blink — and keep their cultural accessories (nón lá, mũ bưu tá + túi thư, khăn đóng + áo dài) built by
## script, bound 100 % to their anchor bone. The textured kit (not adopted) never takes over an NPC; without the clip
## set the NPC plays the baked F068 clips.

const NPC: String = "res://scenes/npc/NPC.tscn"
const CharacterArt := preload("res://tools/art/character_art.gd")
const ArtCatalog := preload("res://tools/art/art_catalog.gd")
## PERFORMANCE_BUDGET §8 "NPC chính": ≤ 10k triangles at LOD0 (same row as test_baked_art.gd).
const BUDGET_NPC: int = 10000


func before_test() -> void:
	TexturedKit.enabled = true
	TexturedKit.unavailable = PackedStringArray()


func after_test() -> void:
	TexturedKit.enabled = true
	TexturedKit.unavailable = PackedStringArray()


static func npc_mesh_path(look: String) -> String:
	return "%s/chr/chr_npc_%s_a.res" % [ArtCatalog.MODELS_DIR, look]


func _npc(npc_id: String) -> NpcAnchor:
	var npc: NpcAnchor = (load(NPC) as PackedScene).instantiate() as NpcAnchor
	npc.npc_id = npc_id
	npc.interactable_id = npc_id
	add_child(npc)
	auto_free(npc)
	await get_tree().process_frame
	await get_tree().process_frame
	return npc


## Index of the bone holding the most weight of vertex `v` (arrays of one skinned surface).
static func _main_bone(bones: PackedInt32Array, weights: PackedFloat32Array, v: int) -> Vector2:
	var best: int = 0
	for k: int in 4:
		if weights[v * 4 + k] > weights[v * 4 + best]:
			best = k
	return Vector2(bones[v * 4 + best], weights[v * 4 + best])


func test_npc_meshes_are_skinned_to_kid_base_with_their_accessories_on_the_head() -> void:
	for look: String in CharacterArt.NPC_LOOKS:
		var mesh: ArrayMesh = load(npc_mesh_path(look)) as ArrayMesh
		assert_object(mesh).override_failure_message(look).is_not_null()
		assert_bool(AvatarBuilder.is_skinned(mesh)).override_failure_message("%s skinned" % look).is_true()
		assert_int(mesh.get_faces().size() / 3).override_failure_message(look).is_less_equal(BUDGET_NPC)
		var height: float = mesh.get_aabb().end.y
		assert_float(height).override_failure_message("%s height" % look).is_between(1.1, 1.45)
		var arrays: Array = mesh.surface_get_arrays(0)
		var verts: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX] as PackedVector3Array
		var bones: PackedInt32Array = arrays[Mesh.ARRAY_BONES] as PackedInt32Array
		var weights: PackedFloat32Array = arrays[Mesh.ARRAY_WEIGHTS] as PackedFloat32Array
		var above_head: int = 0
		for v: int in verts.size():
			var main: Vector2 = _main_bone(bones, weights, v)
			assert_int(int(main.x)).is_between(0, KidSkeleton.BONE_NAMES.size() - 1)
			# Hats / khăn đóng above the head follow the head bone fully (no stretching between bones).
			if verts[v].y > KidSkeleton.HEAD_CENTER.y + KidSkeleton.HEAD_RADII.y * 0.6:
				above_head += 1
				assert_int(int(main.x)).override_failure_message("%s vertex %d" % [look, v]).is_equal(KidSkeleton.HEAD)
				assert_float(main.y).is_equal_approx(1.0, 0.001)
		assert_int(above_head).override_failure_message("%s has headwear" % look).is_greater(20)


func test_npc_meshes_carry_no_baked_face() -> void:
	# The face is the rig's expression mesh (blink, clip face timeline), not part of the body.
	var face_slots: Array[int] = []
	for color: String in ["eye_white", "eye_iris", "eye_light", "cheek"]:
		face_slots.append(Art3dTokens.ART_PALETTE.find(color))
	for look: String in CharacterArt.NPC_LOOKS:
		var mesh: ArrayMesh = load(npc_mesh_path(look)) as ArrayMesh
		var uvs: PackedVector2Array = mesh.surface_get_arrays(0)[Mesh.ARRAY_TEX_UV] as PackedVector2Array
		for uv: Vector2 in uvs:
			if uv.y < 1.0 and int(uv.x) in face_slots:
				assert_bool(false).override_failure_message("%s bakes a face colour (slot %d)" % [look, int(uv.x)]).is_true()
				break


func test_npc_scene_uses_the_hybrid_rig_and_the_release_clips() -> void:
	var npc: NpcAnchor = await _npc("npc.postie")
	var rig: AvatarBuilder = npc.rig
	assert_object(rig).is_not_null()
	# The textured kit (debug only, not adopted) never takes over an NPC.
	assert_bool(rig.textured).is_false()
	var look: String = CharacterArt.NPC_LOOKS[NpcAnchor.variant_index("npc.postie", CharacterArt.NPC_LOOKS.size())]
	assert_str(rig.body_mesh.mesh.resource_path).is_equal(npc_mesh_path(look))
	assert_bool(rig.body_mesh.visible).is_true()
	assert_object(rig.body_mesh.get_node_or_null(rig.body_mesh.skeleton)).is_same(rig.skeleton)
	# Same clip set as the release students (F138 hybrid), F068 face with its blink.
	var driver: AnimDriver = npc.anim_driver
	assert_bool(driver.kit_clips).is_true()
	assert_str(String(driver.state)).is_equal("idle")
	assert_str(rig.expression).is_equal(KidSkeleton.DEFAULT_EXPRESSION)
	assert_str(rig.face_mesh.mesh.resource_path).is_equal(KidSkeleton.face_path("neutral"))
	assert_bool(rig.is_processing()).override_failure_message("blinks").is_true()
	# No item slot is drawn on an NPC (its accessories are part of its body).
	for slot: String in AvatarBuilder.ITEM_SLOTS:
		var anchor: Node3D = rig.slot_anchor(slot)
		if anchor != null:
			assert_int(anchor.get_child_count()).override_failure_message(slot).is_equal(0)
	# One soft blob shadow per character (F068-AC-08), from the rig.
	var blobs: Array[Node] = npc.find_children("*", "MeshInstance3D", true, false).filter(
			func(n: Node) -> bool: return n is BlobShadow)
	assert_int(blobs.size()).is_equal(1)


func test_every_look_is_reachable_and_stable_per_npc() -> void:
	var seen: Dictionary = {}
	for id: String in ["npc.cloudy", "npc.postie", "npc.cotton", "npc.mr_numbers", "npc.breeze", "npc.lumi"]:
		var npc: NpcAnchor = await _npc(id)
		var again: NpcAnchor = await _npc(id)
		assert_object(npc.rig.body_mesh.mesh).is_same(again.rig.body_mesh.mesh)
		seen[npc.rig.body_mesh.mesh.resource_path] = true
	assert_int(seen.size()).is_equal(CharacterArt.NPC_LOOKS.size())


func test_npcs_do_not_idle_in_step() -> void:
	var a: NpcAnchor = await _npc("npc.cloudy")
	var b: NpcAnchor = await _npc("npc.postie")
	var pa: float = a.anim_driver.playback().get_current_play_position()
	var pb: float = b.anim_driver.playback().get_current_play_position()
	assert_str(String(a.anim_driver.playback().get_current_node())).is_equal("idle")
	assert_float(absf(pa - pb)).override_failure_message("%f vs %f" % [pa, pb]).is_greater(0.05)


func test_without_the_clip_set_the_npc_plays_the_f068_clips() -> void:
	TexturedKit.unavailable = PackedStringArray([TexturedKit.CLIPS])
	TexturedKit.clear_cache()
	var npc: NpcAnchor = await _npc("npc.cotton")
	assert_bool(npc.anim_driver.kit_clips).is_false()
	assert_bool(npc.anim_driver.rig_clips).is_true()
	assert_bool(npc.rig.body_mesh.visible).is_true()
	TexturedKit.clear_cache()


func test_outline_follows_the_avatar_rule() -> void:
	# F138-4: an NPC drops its ink outline pass past the first LOD distance like the avatars (RemotePlayerSync.outline_at).
	var npc: NpcAnchor = await _npc("npc.cloudy")
	npc.update_outline(Vector3(0, 0, 2) + npc.global_position)
	assert_bool(npc.rig.outline).is_true()
	npc.update_outline(Vector3(0, 0, CharacterDefaults.LOD_DISTANCES[0] + 5.0) + npc.global_position)
	assert_bool(npc.rig.outline).is_false()
