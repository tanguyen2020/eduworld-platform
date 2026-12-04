extends GdUnitTestSuite
## Static sun shadows baked into the zone lightmap (PERFORMANCE_BUDGET §5 "Bóng", WORLD_RENDERING §7) [Confirmed —
## owner "chốt hết" 2026-12-04]:
## - presets Thấp / Trung bình bake (`static_shadows` = "baked"), Cao keeps real-time static shadows;
## - BakedShadowCasters lists the shadow-casting static pieces under its roots — never a character (Skeleton3D /
##   AvatarBuilder), a quest marker, a `dynamic_shadow` node (Spark Tree), a farther LOD or a non-casting piece — and
##   hands them to the lightmapper as occluder-only proxies (UV2 squeezed into a tiny non-degenerate chart, 4x4 lightmap hint, no run-time instance);
##   a mesh the lightmapper bakes itself (static GI + UV2) is not duplicated;
## - ZoneArtQuality: baked → the sources cast nothing and the shadowmask is overlaid; real time → original casting
##   restored (shadow-only proxies too) and the shadowmask off; a zone without a baked shadowmask stays real time;
## - main_hub and social_zone carry a baked shadowmask, their ground is a lightmap user (xatlas-unwrapped UV2), their casters
##   node covers the static pieces and the Spark Tree keeps its real-time shadow.

const HUB: String = "res://scenes/world/zones/main_hub/Zone.tscn"
const SOCIAL: String = "res://scenes/world/zones/social_zone/Zone.tscn"

var _preset: String = ""


func before_test() -> void:
	_preset = QualityManager.preset


func after_test() -> void:
	QualityManager.apply_preset(_preset, false)


static func _box(cast: int = GeometryInstance3D.SHADOW_CASTING_SETTING_ON) -> MeshInstance3D:
	var mi: MeshInstance3D = MeshInstance3D.new()
	mi.mesh = BoxMesh.new()
	mi.cast_shadow = cast as GeometryInstance3D.ShadowCastingSetting
	return mi


## zone ─ Static ─ Box, Off (no cast), Lod1 (range 10 m), Proxy (shadows only), Trees (3 instances), Rig/Skeleton/Body,
##        Spark (dynamic_shadow), Lit (static GI + UV2); Players ─ Player mesh; BakedShadowCasters(roots = [Static]).
func _zone() -> Dictionary:
	var zone: Node3D = auto_free(Node3D.new()) as Node3D
	var static_root: Node3D = Node3D.new()
	static_root.name = "Static"
	zone.add_child(static_root)
	var box: MeshInstance3D = _box()
	box.position = Vector3(2, 0, 0)
	static_root.add_child(box)
	static_root.add_child(_box(GeometryInstance3D.SHADOW_CASTING_SETTING_OFF))
	var lod1: MeshInstance3D = _box()
	lod1.visibility_range_begin = 10.0
	static_root.add_child(lod1)
	var proxy: MeshInstance3D = _box(GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY)
	static_root.add_child(proxy)
	var trees: MultiMeshInstance3D = MultiMeshInstance3D.new()
	trees.multimesh = MultiMesh.new()
	trees.multimesh.transform_format = MultiMesh.TRANSFORM_3D
	trees.multimesh.mesh = BoxMesh.new()
	trees.multimesh.instance_count = 3
	for i: int in 3:
		trees.multimesh.set_instance_transform(i, Transform3D(Basis.IDENTITY, Vector3(i, 0, 5)))
	static_root.add_child(trees)
	var skeleton: Skeleton3D = Skeleton3D.new()
	static_root.add_child(skeleton)
	var body: MeshInstance3D = _box()
	skeleton.add_child(body)
	var spark: MeshInstance3D = _box()
	spark.add_to_group(BakedShadowCasters.DYNAMIC_GROUP)
	static_root.add_child(spark)
	var lit: MeshInstance3D = MeshInstance3D.new()
	lit.mesh = _uv2_quad()
	lit.gi_mode = GeometryInstance3D.GI_MODE_STATIC
	static_root.add_child(lit)
	var players: Node3D = Node3D.new()
	players.name = "Players"
	zone.add_child(players)
	var player: MeshInstance3D = _box()
	players.add_child(player)
	var casters: BakedShadowCasters = BakedShadowCasters.new()
	casters.roots = [NodePath("Static")] as Array[NodePath]
	zone.add_child(casters)
	add_child(zone)
	return {"zone": zone, "box": box, "lod1": lod1, "proxy": proxy, "trees": trees, "body": body, "spark": spark,
		"lit": lit, "player": player, "casters": casters}


## Sum of the UV2 triangle areas of every surface of `mesh` (overlapping charts count twice).
static func _uv2_area(mesh: Mesh) -> float:
	var area: float = 0.0
	for s: int in mesh.get_surface_count():
		var arrays: Array = mesh.surface_get_arrays(s)
		var uv2: PackedVector2Array = arrays[Mesh.ARRAY_TEX_UV2] as PackedVector2Array
		var indices: PackedInt32Array = arrays[Mesh.ARRAY_INDEX] as PackedInt32Array if arrays[Mesh.ARRAY_INDEX] != null 				else PackedInt32Array(range(uv2.size()))
		for t: int in range(0, indices.size() - 2, 3):
			var a: Vector2 = uv2[indices[t]]
			area += absf((uv2[indices[t + 1]] - a).cross(uv2[indices[t + 2]] - a)) * 0.5
	return area


static func _uv2_quad() -> ArrayMesh:
	var arrays: Array = []
	arrays.resize(Mesh.ARRAY_MAX)
	arrays[Mesh.ARRAY_VERTEX] = PackedVector3Array([Vector3(0, 0, 0), Vector3(1, 0, 0), Vector3(0, 0, 1)])
	arrays[Mesh.ARRAY_NORMAL] = PackedVector3Array([Vector3.UP, Vector3.UP, Vector3.UP])
	arrays[Mesh.ARRAY_TEX_UV2] = PackedVector2Array([Vector2.ZERO, Vector2.RIGHT, Vector2.DOWN])
	var mesh: ArrayMesh = ArrayMesh.new()
	mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, arrays)
	return mesh


## A LightmapGI with data holding one shadowmask texture (no bake needed to test the switching).
static func _lightmap(with_shadowmask: bool) -> LightmapGI:
	var lightmap: LightmapGI = LightmapGI.new()
	var data: LightmapGIData = LightmapGIData.new()
	if with_shadowmask:
		data.set_shadowmask_textures(_layered(Image.create(4, 4, false, Image.FORMAT_RGBA8)))
	lightmap.light_data = data
	return lightmap


static func _layered(image: Image) -> Array[TextureLayered]:
	var tex: Texture2DArray = Texture2DArray.new()
	tex.create_from_images([image])
	return [tex] as Array[TextureLayered]


func test_presets_bake_low_and_medium_and_keep_high_realtime() -> void:
	assert_str(String(QualityPolicy.preset_value(QualityPolicy.LOW, "static_shadows"))).is_equal("baked")
	assert_str(String(QualityPolicy.preset_value(QualityPolicy.MEDIUM, "static_shadows"))).is_equal("baked")
	assert_str(String(QualityPolicy.preset_value(QualityPolicy.HIGH, "static_shadows"))).is_equal("realtime")


func test_sources_are_the_static_casters_only() -> void:
	var z: Dictionary = _zone()
	var sources: Array[GeometryInstance3D] = (z["casters"] as BakedShadowCasters).sources()
	assert_bool(z["box"] in sources).is_true()
	assert_bool(z["proxy"] in sources).is_true()
	assert_bool(z["trees"] in sources).is_true()
	assert_bool(z["lit"] in sources).is_true()
	# A farther LOD casts in its own distance band: switched at run time too (it is only left out of the bake).
	assert_bool(z["lod1"] in sources).is_true()
	for excluded: String in ["body", "spark", "player"]:
		assert_bool(z[excluded] in sources).override_failure_message(excluded).is_false()
	assert_int(sources.size()).is_equal(5)


func test_bake_meshes_are_occluder_proxies_without_instances() -> void:
	var z: Dictionary = _zone()
	var casters: BakedShadowCasters = z["casters"] as BakedShadowCasters
	var pairs: Array = casters.get_bake_meshes()
	# box + proxy + 3 tree instances; the lightmapped quad is baked by the lightmapper itself.
	assert_int(pairs.size()).is_equal(2 * 5)
	for i: int in range(0, pairs.size(), 2):
		var mesh: ArrayMesh = pairs[i] as ArrayMesh
		assert_object(mesh).is_not_null()
		assert_bool(mesh.surface_get_format(0) & Mesh.ARRAY_FORMAT_TEX_UV2 != 0).is_true()
		assert_that(mesh.lightmap_size_hint).is_equal(BakedShadowCasters.PROXY_LIGHTMAP_SIZE)
		# The lightmapper ignores occluder triangles whose UV2 has no area (a one-point UV2 cast no baked shadow).
		assert_float(_uv2_area(mesh)).is_greater(0.01)
		assert_bool(pairs[i + 1] is Transform3D).is_true()
		assert_bool(casters.get_bake_mesh_instance(i / 2).is_valid()).is_false()
	assert_vector((pairs[1] as Transform3D).origin).is_equal(Vector3(2, 0, 0))
	assert_bool(BakedShadowCasters.is_lightmapped(z["lit"] as MeshInstance3D)).is_true()
	assert_bool(BakedShadowCasters.is_lightmapped(z["box"] as MeshInstance3D)).is_false()


func test_baked_mode_switches_casting_and_shadowmask() -> void:
	var z: Dictionary = _zone()
	var zone: Node3D = z["zone"] as Node3D
	var lightmap: LightmapGI = _lightmap(true)
	zone.add_child(lightmap)
	assert_bool(ZoneArtQuality.apply_static_shadows(zone, QualityPolicy.MEDIUM)).is_true()
	assert_int(lightmap.shadowmask_mode).is_equal(LightmapGIData.SHADOWMASK_MODE_OVERLAY)
	for key: String in ["box", "trees"]:
		assert_int((z[key] as GeometryInstance3D).cast_shadow).override_failure_message(key) \
				.is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_OFF)
	# A shadow-only copy is hidden, not switched to "off" (off would draw it in the main pass over its LOD0).
	assert_bool((z["proxy"] as GeometryInstance3D).visible).is_false()
	assert_int((z["proxy"] as GeometryInstance3D).cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY)
	for key: String in ["body", "spark", "player"]:
		assert_int((z[key] as GeometryInstance3D).cast_shadow).override_failure_message(key) \
				.is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_ON)
	assert_bool(ZoneArtQuality.apply_static_shadows(zone, QualityPolicy.HIGH)).is_false()
	assert_int(lightmap.shadowmask_mode).is_equal(LightmapGIData.SHADOWMASK_MODE_NONE)
	assert_int((z["box"] as GeometryInstance3D).cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_ON)
	assert_int((z["proxy"] as GeometryInstance3D).cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY)
	assert_bool((z["proxy"] as GeometryInstance3D).visible).is_true()
	# Low bakes too, and switching back again keeps the original settings (meta kept once).
	assert_bool(ZoneArtQuality.apply_static_shadows(zone, QualityPolicy.LOW)).is_true()
	assert_bool(ZoneArtQuality.apply_static_shadows(zone, QualityPolicy.HIGH)).is_false()
	assert_int((z["proxy"] as GeometryInstance3D).cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY)
	assert_bool((z["proxy"] as GeometryInstance3D).visible).is_true()


func test_zone_without_a_shadowmask_stays_realtime() -> void:
	var z: Dictionary = _zone()
	var zone: Node3D = z["zone"] as Node3D
	var lightmap: LightmapGI = _lightmap(false)
	zone.add_child(lightmap)
	assert_bool(ZoneArtQuality.apply_static_shadows(zone, QualityPolicy.MEDIUM)).is_false()
	assert_int((z["box"] as GeometryInstance3D).cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_ON)


func _check_zone(path: String, ground: String) -> void:
	var zone: Node3D = (load(path) as PackedScene).instantiate() as Node3D
	var lightmap: LightmapGI = zone.find_child("LightmapGI", true, false) as LightmapGI
	assert_object(lightmap).override_failure_message(path).is_not_null()
	assert_object(lightmap.light_data).override_failure_message(path + ": not baked").is_not_null()
	assert_int(lightmap.light_data.get_shadowmask_textures().size()).override_failure_message(path + ": no shadowmask") \
			.is_greater(0)
	var users: PackedStringArray = []
	for i: int in lightmap.light_data.get_user_count():
		users.append(String(lightmap.light_data.get_user_path(i)))
	assert_bool(users.has(ground)).override_failure_message("%s: ground not lightmapped %s" % [path, users]).is_true()
	var ground_mesh: Mesh = (zone.get_node(ground.trim_prefix("../")) as MeshInstance3D).mesh
	assert_bool(BakedShadowCasters.is_lightmapped(zone.get_node(ground.trim_prefix("../")) as MeshInstance3D)).is_true()
	# Unwrapped, not projected: the stacked ground layers (plaza, paths) must not share lightmap texels — a planar UV2
	# covered the unit square more than once and darkened the plaza.
	assert_float(_uv2_area(ground_mesh)).override_failure_message(path + ": ground UV2 overlaps").is_less(1.0)
	var casters: BakedShadowCasters = zone.find_child("BakedShadowCasters", true, false) as BakedShadowCasters
	assert_object(casters).is_not_null()
	for root: NodePath in casters.roots:
		assert_object(zone.get_node_or_null(root)).override_failure_message("%s: root %s" % [path, root]).is_not_null()
	zone.free()


func test_hub_and_social_zone_have_a_baked_shadowmask_on_their_ground() -> void:
	_check_zone(HUB, "../Terrain/Ground")
	_check_zone(SOCIAL, "../Terrain/Ground")


func test_hub_at_medium_keeps_only_dynamic_casters() -> void:
	QualityManager.apply_preset(QualityPolicy.MEDIUM, false)
	var zone: ZoneRoot = (load(HUB) as PackedScene).instantiate() as ZoneRoot
	zone.interactive = false
	add_child(zone)
	await await_idle_frame()
	assert_int((zone.get_node("Static/Buildings") as GeometryInstance3D).cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_OFF)
	assert_int((zone.get_node("Ambient/Trees") as GeometryInstance3D).cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_OFF)
	assert_int((zone.get_node("Static/SparkTree") as GeometryInstance3D).cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_ON)
	assert_int((zone.find_child("LightmapGI", true, false) as LightmapGI).shadowmask_mode).is_equal(LightmapGIData.SHADOWMASK_MODE_OVERLAY)
	QualityManager.apply_preset(QualityPolicy.HIGH, false)
	assert_int((zone.get_node("Static/Buildings") as GeometryInstance3D).cast_shadow).is_equal(GeometryInstance3D.SHADOW_CASTING_SETTING_ON)
	assert_int((zone.find_child("LightmapGI", true, false) as LightmapGI).shadowmask_mode).is_equal(LightmapGIData.SHADOWMASK_MODE_NONE)
	zone.free()
