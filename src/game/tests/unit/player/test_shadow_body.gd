extends GdUnitTestSuite
## Characters' sun shadow from a low-poly shadow body (PERFORMANCE_BUDGET §5 "Bóng", §8; CHARACTER_SYSTEM §4.2)
## [Confirmed — owner "chốt hết" 2026-12-04]: at the presets whose `character_shadow` is "body" (Thấp, Trung bình) the
## avatar meshes of every zone character (local player, NPCs, remote players) cast no sun shadow and one shadow-only
## skinned body (≤ ShadowBody.MAX_TRIANGLES, each vertex bound 100 % to one `kid_base` bone, so it follows every
## animation) casts it instead — the Mobile shadow pass no longer redraws ~8k triangles per avatar. Preset Cao keeps
## the full avatar shadow. Display only.

const RIG: String = "res://scenes/character/AvatarRig.tscn"

var catalog: CharacterCatalogModel = null


func before_test() -> void:
	TexturedKit.enabled = false
	catalog = ProfileFixtures.catalog_model()


func after_test() -> void:
	TexturedKit.enabled = true


func _rig(merge: bool = true) -> AvatarBuilder:
	var rig: AvatarBuilder = auto_free((load(RIG) as PackedScene).instantiate()) as AvatarBuilder
	rig.merge_code_parts = merge
	add_child(rig)
	rig.apply(AvatarConfigModel.from_dict(ProfileFixtures.profile_ready()["avatar_config"] as Dictionary), catalog)
	return rig


## The avatar's own geometry (everything under the skeleton except the shadow body) that is drawn.
static func _casting(rig: AvatarBuilder) -> Array[GeometryInstance3D]:
	var out: Array[GeometryInstance3D] = []
	for node: Node in rig.skeleton.find_children("*", "GeometryInstance3D", true, false):
		var g: GeometryInstance3D = node as GeometryInstance3D
		if g.name != AvatarBuilder.SHADOW_BODY_NAME and g.is_visible_in_tree() \
				and g.cast_shadow != GeometryInstance3D.SHADOW_CASTING_SETTING_OFF:
			out.append(g)
	return out


static func _triangles(mesh: Mesh) -> int:
	var n: int = 0
	for s: int in mesh.get_surface_count():
		var a: Array = mesh.surface_get_arrays(s)
		var idx: Variant = a[Mesh.ARRAY_INDEX]
		n += ((idx as PackedInt32Array).size() if idx is PackedInt32Array and not (idx as PackedInt32Array).is_empty()
				else (a[Mesh.ARRAY_VERTEX] as PackedVector3Array).size()) / 3
	return n


func test_presets_use_the_body_at_low_and_medium_and_the_full_avatar_at_high() -> void:
	assert_bool(QualityPolicy.character_shadow_body(QualityPolicy.LOW)).is_true()
	assert_bool(QualityPolicy.character_shadow_body(QualityPolicy.MEDIUM)).is_true()
	assert_bool(QualityPolicy.character_shadow_body(QualityPolicy.HIGH)).is_false()
	# An unknown preset reads as Trung bình (QualityPolicy.preset_value).
	assert_bool(QualityPolicy.character_shadow_body("nonsense")).is_true()


func test_body_mesh_is_low_poly_and_rigidly_skinned_to_the_kid_rig() -> void:
	var rig: AvatarBuilder = _rig()
	var mesh: ArrayMesh = ShadowBody.mesh_for(rig.skeleton)
	assert_object(mesh).is_not_null()
	var tris: int = _triangles(mesh)
	assert_int(tris).is_greater(100)
	assert_int(tris).is_less_equal(ShadowBody.MAX_TRIANGLES)
	var a: Array = mesh.surface_get_arrays(0)
	var verts: PackedVector3Array = a[Mesh.ARRAY_VERTEX] as PackedVector3Array
	var bones: PackedInt32Array = a[Mesh.ARRAY_BONES] as PackedInt32Array
	var weights: PackedFloat32Array = a[Mesh.ARRAY_WEIGHTS] as PackedFloat32Array
	assert_int(bones.size()).is_equal(verts.size() * 4)
	var used: Dictionary = {}
	for i: int in verts.size():
		assert_float(weights[i * 4]).is_equal(1.0)
		assert_int(bones[i * 4]).is_between(0, KidSkeleton.BONE_NAMES.size() - 1)
		used[bones[i * 4]] = true
	# Head, chest, hips, both arms, both legs: the silhouette of the child.
	for bone: int in [KidSkeleton.HEAD, KidSkeleton.CHEST, KidSkeleton.HIPS, KidSkeleton.ARM_L, KidSkeleton.ARM_R,
			KidSkeleton.LEG_L, KidSkeleton.LEG_R]:
		assert_bool(used.has(bone)).override_failure_message(KidSkeleton.BONE_NAMES[bone]).is_true()
	# Inside the chibi body box (feet on the floor, head top ≈ 1.2 m).
	var box: AABB = mesh.get_aabb()
	assert_float(box.position.y).is_between(-0.05, 0.05)
	assert_float(box.end.y).is_between(1.1, 1.35)
	assert_float(box.size.x).is_between(0.5, 0.9)
	# One mesh for every avatar of the same rig rest (cached).
	assert_object(ShadowBody.mesh_for(_rig().skeleton)).is_same(mesh)


func test_shadow_body_replaces_the_avatar_shadow_and_is_undone() -> void:
	var rig: AvatarBuilder = _rig()
	assert_int(_casting(rig).size()).is_greater(0)
	rig.set_shadow_body(true)
	assert_array(_casting(rig)).is_empty()
	var body: MeshInstance3D = rig.skeleton.get_node_or_null(NodePath(AvatarBuilder.SHADOW_BODY_NAME)) as MeshInstance3D
	assert_object(body).is_not_null()
	assert_bool(body.visible).is_true()
	assert_int(body.cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY)
	assert_int(body.gi_mode).is_equal(GeometryInstance3D.GI_MODE_DISABLED)
	assert_object(body.get_node_or_null(body.skeleton)).is_same(rig.skeleton)
	rig.set_shadow_body(false)
	assert_bool(body.visible).is_false()
	assert_int(_casting(rig).size()).is_greater(0)


func test_rebuilt_parts_stay_without_their_own_shadow() -> void:
	var rig: AvatarBuilder = _rig(false)
	rig.set_shadow_body(true)
	var d: Dictionary = (ProfileFixtures.profile_ready()["avatar_config"] as Dictionary).duplicate(true)
	d["outfit"] = {"item_id": "outfit_explorer_01"}
	rig.apply(AvatarConfigModel.from_dict(d), catalog)
	assert_array(_casting(rig)).is_empty()
	rig.set_shadow_body(false)
	assert_int(_casting(rig).size()).is_greater(0)


func test_lod_rule_switches_the_remote_avatars() -> void:
	var players: Array[RemotePlayer] = []
	for i: int in 3:
		var rp: RemotePlayer = auto_free((load("res://scenes/character/RemotePlayer.tscn") as PackedScene).instantiate()) as RemotePlayer
		add_child(rp)
		rp.position = Vector3(float(i) * 2.0, 0, 0)
		players.append(rp)
	RemotePlayerSync.assign_lods(players, Vector3.ZERO, 2, null, true)
	for rp: RemotePlayer in players:
		assert_bool(rp.avatar.shadow_body).is_true()
	RemotePlayerSync.assign_lods(players, Vector3.ZERO, 2, null, false)
	for rp: RemotePlayer in players:
		assert_bool(rp.avatar.shadow_body).is_false()


func test_zone_quality_switches_every_character_of_the_zone() -> void:
	var zone: Node3D = auto_free(Node3D.new()) as Node3D
	add_child(zone)
	var npc: AvatarBuilder = (load(RIG) as PackedScene).instantiate() as AvatarBuilder
	zone.add_child(npc)
	var player: Node3D = (load("res://scenes/character/Player.tscn") as PackedScene).instantiate() as Node3D
	zone.add_child(player)
	assert_int(ZoneArtQuality.apply_character_shadows(zone, QualityPolicy.MEDIUM)).is_equal(2)
	for avatar: Node in zone.find_children("*", "Node3D", true, false):
		if avatar is AvatarBuilder:
			assert_bool((avatar as AvatarBuilder).shadow_body).is_true()
	ZoneArtQuality.apply_character_shadows(zone, QualityPolicy.HIGH)
	for avatar: Node in zone.find_children("*", "Node3D", true, false):
		if avatar is AvatarBuilder:
			assert_bool((avatar as AvatarBuilder).shadow_body).is_false()
