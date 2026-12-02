extends GdUnitTestSuite
## F138-AC-18, F138-AC-19, F138-AC-23 (TC-UI-018, TC-GAM-011; CHARACTER_SYSTEM §4.2, §5.2): when the textured kit of
## `assets/models/chr/textured/` is on the client, `AvatarBuilder.apply()` draws the body, the expression face and
## every slot with the skinned `.glb` models bound to the `kid_base` Skeleton3D of the AvatarRig (rest = the textured
## rig): the body and the textured slots are merged per LOD into one skinned mesh of at most three surfaces
## (CHARACTER_SYSTEM §5.2 "gộp mesh các slot"), on the three shared materials `chr_skin` / `chr_hair` / `chr_cloth`,
## plus the expression face; three manual LODs by distance; the skin tone / hair colour are per-instance parameters
## (no per-avatar material, no new mesh when only a colour changes). A slot whose `.glb` is missing (or fails to load)
## is drawn with the F068 code mesh of the same item, without an error and without the "visual missing" signal.
## Display only: no ownership rule, no network.

const RIG: String = "res://scenes/character/AvatarRig.tscn"
const ITEMS: PackedStringArray = ["hair_bob_01", "hair_braids_01", "hair_curly_01", "hair_ponytail_01", "hair_short_01",
	"hair_spiky_01", "outfit_casual_01", "outfit_explorer_01", "outfit_rain_01", "outfit_school_01", "outfit_sport_01",
	"outfit_star_01", "acc_backpack_owl", "acc_cap_star", "acc_flag_small", "acc_glasses_round"]

var catalog: CharacterCatalogModel = null


func before_test() -> void:
	catalog = ProfileFixtures.catalog_model()
	TexturedKit.enabled = true
	TexturedKit.unavailable = PackedStringArray()


func after_test() -> void:
	TexturedKit.enabled = true
	TexturedKit.unavailable = PackedStringArray()


func _rig() -> AvatarBuilder:
	var rig: AvatarBuilder = auto_free((load(RIG) as PackedScene).instantiate()) as AvatarBuilder
	add_child(rig)
	return rig


func _config(overrides: Dictionary = {}) -> AvatarConfigModel:
	var d: Dictionary = (ProfileFixtures.profile_ready()["avatar_config"] as Dictionary).duplicate(true)
	d.merge(overrides, true)
	return AvatarConfigModel.from_dict(d)


func _materials(mi: MeshInstance3D) -> PackedStringArray:
	var out: PackedStringArray = []
	for i: int in mi.mesh.get_surface_count():
		var m: Material = mi.get_active_material(i)
		# F138-4: LOD1 / LOD2 and the face draw the shared preset's copy without the outline pass.
		if m != null and m.has_meta(&"outline_of"):
			m = m.get_meta(&"outline_of") as Material
		out.append(m.resource_path if m != null else "")
	return out


func test_kit_is_complete_and_usable_in_this_build() -> void:
	assert_bool(TexturedKit.avatar_ready()).is_true()
	for file: String in [TexturedKit.BODY, TexturedKit.CLIPS] + Array(TexturedKit.face_files()):
		assert_bool(TexturedKit.usable(file)).override_failure_message(file).is_true()
	for item_id: String in ITEMS:
		var visual: ItemVisual = ItemVisual.load_item(item_id)
		assert_str(visual.textured_model).override_failure_message(item_id).is_not_empty()
		assert_bool(TexturedKit.usable(visual.textured_model)).override_failure_message(item_id).is_true()


func test_body_face_and_slots_use_the_textured_models() -> void:
	var rig: AvatarBuilder = _rig()
	assert_bool(rig.textured).is_true()
	rig.apply(_config(), catalog)
	# The F068 body and face are hidden; the textured body/face are skinned to the rig skeleton.
	assert_bool(rig.body_mesh.visible).is_false()
	assert_bool(rig.face_mesh.visible).is_false()
	var parts: Array[MeshInstance3D] = rig.textured_lods() + rig.face_lods()
	assert_int(parts.size()).is_equal(6)
	for mi: MeshInstance3D in parts:
		assert_object(mi.skin).override_failure_message(mi.name).is_not_null()
		assert_object(mi.get_node_or_null(mi.skeleton)).is_same(rig.skeleton)
		assert_int(mi.mesh.get_surface_count()).is_less_equal(3)
	assert_str(String(rig.textured_shown["hair"])).is_equal("chr_hair_bob_a")
	assert_str(String(rig.textured_shown["outfit"])).is_equal("chr_outfit_casual_a")
	assert_str(String(rig.textured_shown["face"])).is_equal("chr_acc_glasses_round_a")
	# Code meshes are not drawn for textured slots.
	for slot: String in ["hair", "outfit", "face"]:
		assert_int(rig.slot_anchor(slot).get_child_count()).override_failure_message(slot).is_equal(0)
	assert_array(Array(rig.missing)).is_empty()
	# The merged LOD0 holds exactly the triangles of its parts (body + hair + outfit + glasses).
	var expected: int = 0
	for file: String in [TexturedKit.BODY, "chr_hair_bob_a", "chr_outfit_casual_a", "chr_acc_glasses_round_a"]:
		expected += TexturedKit.part(file).triangles(0)
	assert_int(rig.textured_lods()[0].mesh.get_faces().size() / 3).is_equal(expected)


func test_outfit_has_top_bottom_and_shoes_in_three_lods() -> void:
	for outfit: String in ["casual", "explorer", "rain", "school", "sport", "star"]:
		var part: TexturedKit.Part = TexturedKit.part("chr_outfit_%s_a" % outfit)
		assert_array(part.pieces.keys()).contains_exactly_in_any_order(["top", "bottom", "shoes"])
		for piece: String in part.pieces:
			assert_int((part.pieces[piece] as Array).size()).override_failure_message(piece).is_equal(3)
		assert_int(part.triangles(0)).is_greater(part.triangles(1))
		assert_int(part.triangles(1)).is_greater(part.triangles(2))
	# LOD by distance: LOD0 near, LOD1 middle, LOD2 far (visibility ranges in increasing order, CHARACTER_SYSTEM §4.2).
	var rig: AvatarBuilder = _rig()
	rig.apply(_config(), catalog)
	for lods: Array[MeshInstance3D] in [rig.textured_lods(), rig.face_lods()]:
		assert_float(lods[0].visibility_range_begin).is_equal(0.0)
		assert_float(lods[0].visibility_range_end).is_equal(CharacterDefaults.LOD_DISTANCES[0])
		assert_float(lods[1].visibility_range_begin).is_equal(CharacterDefaults.LOD_DISTANCES[0])
		assert_float(lods[1].visibility_range_end).is_equal(CharacterDefaults.LOD_DISTANCES[1])
		assert_float(lods[2].visibility_range_begin).is_equal(CharacterDefaults.LOD_DISTANCES[1])
		assert_float(lods[2].visibility_range_end).is_equal(0.0)
	# A remote avatar ends at the impostor distance.
	rig.set_far_cutoff(CharacterDefaults.LOD_DISTANCES[2])
	assert_float(rig.textured_lods()[2].visibility_range_end).is_equal(CharacterDefaults.LOD_DISTANCES[2])
	assert_float(rig.face_lods()[2].visibility_range_end).is_equal(CharacterDefaults.LOD_DISTANCES[2])


func test_rig_skeleton_takes_the_textured_rest_pose() -> void:
	var rig: AvatarBuilder = _rig()
	var rest: Array[Vector3] = TexturedKit.rest_origins()
	assert_int(rest.size()).is_equal(KidSkeleton.BONE_NAMES.size())
	for i: int in KidSkeleton.BONE_NAMES.size():
		assert_str(rig.skeleton.get_bone_name(i)).is_equal(KidSkeleton.BONE_NAMES[i])
		assert_vector(rig.skeleton.get_bone_rest(i).origin).is_equal_approx(rest[i], Vector3.ONE * 0.0001)
		assert_bool(rig.skeleton.get_bone_rest(i).basis.is_equal_approx(Basis.IDENTITY)).is_true()


func test_three_shared_materials_and_colours_as_instance_parameters() -> void:
	var rig: AvatarBuilder = _rig()
	rig.apply(_config({"skin_tone": "tone_02", "hair": {"item_id": "hair_curly_01", "color": "hair_col_06"}}), catalog)
	var used: Dictionary = {}
	for mi: MeshInstance3D in rig.textured_lods() + rig.face_lods():
		for path: String in _materials(mi):
			used[path] = true
		assert_object(mi.get_instance_shader_parameter(&"skin_tint")).is_equal(Art3dTokens.AVATAR_SKIN_TONES["tone_02"] as Color)
		assert_object(mi.get_instance_shader_parameter(&"hair_tint")).is_equal(Art3dTokens.AVATAR_HAIR_COLORS["hair_col_06"] as Color)
	var expected: Array = [Art3dTokens.MATERIAL_PATHS["chr_skin"], Art3dTokens.MATERIAL_PATHS["chr_hair"],
		Art3dTokens.MATERIAL_PATHS["chr_cloth"]]
	assert_array(used.keys()).contains_exactly_in_any_order(expected)
	# Changing only a colour changes parameters: same nodes, same merged mesh (AC-19, instant preview).
	var before: Array[MeshInstance3D] = rig.textured_lods()
	var mesh_before: Mesh = before[0].mesh
	rig.apply(_config({"skin_tone": "tone_06", "hair": {"item_id": "hair_curly_01", "color": "hair_col_01"}}), catalog)
	assert_array(rig.textured_lods()).is_equal(before)
	assert_object(rig.textured_lods()[0].mesh).is_same(mesh_before)
	assert_object(before[0].get_instance_shader_parameter(&"hair_tint")).is_equal(Art3dTokens.AVATAR_HAIR_COLORS["hair_col_01"] as Color)
	assert_object(before[0].get_instance_shader_parameter(&"skin_tint")).is_equal(Art3dTokens.AVATAR_SKIN_TONES["tone_06"] as Color)


func test_face_decal_has_no_ink_outline() -> void:
	var rig: AvatarBuilder = _rig()
	rig.apply(_config(), catalog)
	for mi: MeshInstance3D in rig.face_lods():
		assert_float(float(mi.get_instance_shader_parameter(&"outline_scale"))).is_equal(0.0)
	for mi: MeshInstance3D in rig.textured_lods():
		assert_float(float(mi.get_instance_shader_parameter(&"outline_scale"))).is_equal(1.0)
	# F138-4: the outline pass itself (one draw call per surface) exists on LOD0 only — not on LOD1 / LOD2 / the face.
	var lods: Array[MeshInstance3D] = rig.textured_lods()
	for lod: int in lods.size():
		for s: int in lods[lod].mesh.get_surface_count():
			assert_bool(lods[lod].get_active_material(s).next_pass != null).override_failure_message("LOD%d" % lod) \
					.is_equal(lod == 0)
	for mi: MeshInstance3D in rig.face_lods():
		for s: int in mi.mesh.get_surface_count():
			assert_object(mi.get_active_material(s).next_pass).is_null()


func test_missing_textured_file_falls_back_to_the_code_mesh_of_the_same_item() -> void:
	TexturedKit.unavailable = PackedStringArray(["chr_outfit_rain_a", "chr_hair_ponytail_a"])
	var rig: AvatarBuilder = _rig()
	var fallbacks: Array = []
	rig.visual_fallback_used.connect(func(item_id: String, slot: String) -> void: fallbacks.append([item_id, slot]))
	rig.apply(_config({"outfit": {"item_id": "outfit_rain_01"}, "hair": {"item_id": "hair_ponytail_01", "color": "hair_col_03"}}),
			catalog)
	# Same item, code mesh on its anchor; the other slots stay textured; no "visual missing" signal.
	assert_str(String(rig.shown["outfit"])).is_equal("outfit_rain_01")
	assert_str(String(rig.shown["hair"])).is_equal("hair_ponytail_01")
	assert_int(rig.slot_anchor("outfit").get_child_count()).is_equal(1)
	assert_int(rig.slot_anchor("hair").get_child_count()).is_equal(1)
	assert_bool(rig.textured_shown.has("outfit")).is_false()
	assert_bool(rig.textured_shown.has("hair")).is_false()
	assert_str(String(rig.textured_shown["face"])).is_equal("chr_acc_glasses_round_a")
	assert_array(fallbacks).is_empty()
	assert_array(Array(rig.missing)).is_empty()


func test_without_the_textured_body_everything_is_the_code_avatar() -> void:
	TexturedKit.unavailable = PackedStringArray([TexturedKit.BODY])
	var rig: AvatarBuilder = _rig()
	assert_bool(rig.textured).is_false()
	rig.apply(_config(), catalog)
	assert_bool(rig.body_mesh.visible).is_true()
	assert_bool(rig.face_mesh.visible).is_true()
	assert_bool(rig.textured_shown.is_empty()).is_true()
	assert_array(rig.textured_lods()).is_empty()
	assert_int(rig.slot_anchor("hair").get_child_count()).is_equal(1)
	# The F068 rest pose stays.
	assert_vector(rig.skeleton.get_bone_rest(KidSkeleton.LEG_L).origin).is_equal_approx(
			KidSkeleton.rest_local(KidSkeleton.LEG_L).origin, Vector3.ONE * 0.0001)


func test_textured_expressions_and_blink() -> void:
	var rig: AvatarBuilder = _rig()
	rig.apply(_config(), catalog)
	assert_str(rig.face_file()).is_equal("chr_face_neutral_a")
	rig.advance_blink(AvatarBuilder.BLINK_EVERY + 0.01)
	assert_str(rig.face_file()).is_equal("chr_face_blink_a")
	rig.advance_blink(AvatarBuilder.BLINK_TIME + 0.01)
	assert_str(rig.face_file()).is_equal("chr_face_neutral_a")
	for expression: String in KidSkeleton.EXPRESSIONS:
		assert_bool(rig.set_expression(expression)).is_true()
		assert_str(rig.face_file()).is_equal("chr_face_%s_a" % expression)
		assert_str(rig.face_lods()[0].mesh.resource_name).contains("face_%s_LOD0" % expression)
	assert_bool(rig.set_expression("angry")).is_false()


func test_display_only_no_ownership_in_the_scene() -> void:
	# AC-23: the rig scene carries only display scripts; the builder draws what the config says (the server owns
	# ownership: ITEM_NOT_OWNED), without network or inventory look-ups.
	var text: String = FileAccess.get_file_as_string(RIG)
	var scripts: PackedStringArray = []
	for m: RegExMatch in RegEx.create_from_string("path=\"(res://[^\"]+\\.gd)\"").search_all(text):
		scripts.append(m.get_string(1))
	assert_array(Array(scripts)).contains_exactly_in_any_order(["res://scripts/player/avatar_builder.gd",
		"res://scripts/world/blob_shadow.gd"])
	var source: String = FileAccess.get_file_as_string("res://scripts/player/textured_kit.gd")
	for forbidden: String in ["HTTPRequest", "AppState", "inventory", "owned"]:
		assert_bool(source.contains(forbidden)).override_failure_message(forbidden).is_false()
	var rig: AvatarBuilder = _rig()
	rig.apply(_config({"hair": {"item_id": "hair_spiky_01", "color": "hair_col_08"}}), null)
	assert_str(String(rig.textured_shown["hair"])).is_equal("chr_hair_spiky_a")


func test_textured_avatar_without_outfit_wears_the_base_outfit() -> void:
	# The textured body file is head + hands only: no config / no outfit never shows a floating head.
	var rig: AvatarBuilder = _rig()
	rig.apply(null, null)
	var expected: int = TexturedKit.part(TexturedKit.BODY).triangles(0) + TexturedKit.part(TexturedKit.BASE_OUTFIT).triangles(0)
	assert_int(rig.textured_lods()[0].mesh.get_faces().size() / 3).is_equal(expected)
