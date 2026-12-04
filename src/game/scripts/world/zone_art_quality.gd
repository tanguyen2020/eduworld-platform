class_name ZoneArtQuality
extends RefCounted
## Applies the art settings of a quality preset to a zone (F067; PERFORMANCE_BUDGET §5 "Outline toon", "Mật độ cỏ / vật
## trang trí", "Khoảng cách nhìn"; values in QualityPolicy.PRESETS, CONFIG_DEFAULTS `quality_presets`). Display only:
## - the global shader parameter `outline_fade_distance` of the toon outline (0 = outline at every distance);
## - every MultiMeshInstance3D in the `decor` group draws `decor_density` of its instances (spatially uniform: the
##   bake shuffles placements) up to the preset's visibility range;
## - every BlobShadow (F068) is shown only where the sun casts no real-time shadow (QualityPolicy.blob_shadow_visible);
## - static sun shadows (`static_shadows`, 2026-12-04): "baked" in a zone whose LightmapGI has a shadowmask → the static
##   pieces (BakedShadowCasters) cast no real-time shadow and the shadowmask draws theirs (overlay); otherwise (preset Cao,
##   or a zone without a baked shadowmask) every static piece casts in real time and the shadowmask is off;
## - character sun shadows (`character_shadow`, 2026-12-04): "body" → every avatar of the zone (local player, NPCs,
##   remote players) casts from its low-poly ShadowBody; "full" (preset Cao) → from its own meshes.

const DECOR_GROUP: StringName = &"decor"
const OUTLINE_PARAMETER: StringName = &"outline_fade_distance"


static func outline_distance(preset: String) -> float:
	return float(QualityPolicy.preset_value(preset, "outline_distance"))


## True when the static pieces of `zone` take their sun shadow from its baked shadowmask at `preset`.
static func static_shadows_baked(zone: Node, preset: String) -> bool:
	return String(QualityPolicy.preset_value(preset, "static_shadows")) == "baked" and has_shadowmask(zone)


## The zone has a BakedShadowCasters node and a LightmapGI whose data holds a shadowmask.
static func has_shadowmask(zone: Node) -> bool:
	if zone.find_children("*", "BakedShadowCasters", true, false).is_empty():
		return false
	for node: Node in zone.find_children("*", "LightmapGI", true, false):
		var data: LightmapGIData = (node as LightmapGI).light_data
		if data != null and not data.get_shadowmask_textures().is_empty():
			return true
	return false


## Static sun shadows of `zone`: baked (sources cast nothing, shadowmask overlay) or real time (shadowmask off).
static func apply_static_shadows(zone: Node, preset: String) -> bool:
	var baked: bool = static_shadows_baked(zone, preset)
	for node: Node in zone.find_children("*", "BakedShadowCasters", true, false):
		(node as BakedShadowCasters).set_baked(baked)
	for node: Node in zone.find_children("*", "LightmapGI", true, false):
		var lightmap: LightmapGI = node as LightmapGI
		if lightmap.light_data != null and not lightmap.light_data.get_shadowmask_textures().is_empty():
			lightmap.shadowmask_mode = LightmapGIData.SHADOWMASK_MODE_OVERLAY if baked else LightmapGIData.SHADOWMASK_MODE_NONE
	return baked


static func decor_density(preset: String) -> float:
	return clampf(float(QualityPolicy.preset_value(preset, "decor_density")), 0.0, 1.0)


## Instances of a decor MultiMesh drawn at `density` (at least one when the MultiMesh has any).
static func visible_count(instance_count: int, density: float) -> int:
	if instance_count <= 0:
		return 0
	return clampi(roundi(float(instance_count) * density), 1, instance_count)


static func apply(zone: Node, preset: String) -> void:
	RenderingServer.global_shader_parameter_set(OUTLINE_PARAMETER, outline_distance(preset))
	apply_static_shadows(zone, preset)
	apply_character_shadows(zone, preset)
	var density: float = decor_density(preset)
	var view: float = float(QualityPolicy.preset_value(preset, "view_distance"))
	if zone.is_inside_tree():
		var blob: bool = QualityPolicy.blob_shadow_visible(RenderingServer.get_current_rendering_method(),
				BlobShadow.sun_shadows(zone))
		for node: Node in zone.get_tree().get_nodes_in_group(BlobShadow.GROUP):
			(node as Node3D).visible = blob
	for node: Node in zone.find_children("*", "MultiMeshInstance3D", true, false):
		var decor: MultiMeshInstance3D = node as MultiMeshInstance3D
		if not decor.is_in_group(DECOR_GROUP) or decor.multimesh == null:
			continue
		decor.multimesh.visible_instance_count = visible_count(decor.multimesh.instance_count, density)
		decor.visibility_range_end = view


## Every avatar under `zone` casts its sun shadow from its ShadowBody at the presets whose `character_shadow` is "body"
## (remote players spawned later get it from RemotePlayerSync). Returns the number of avatars switched.
static func apply_character_shadows(zone: Node, preset: String) -> int:
	var body: bool = QualityPolicy.character_shadow_body(preset)
	var count: int = 0
	for node: Node in zone.find_children("*", "Node3D", true, false):
		var avatar: AvatarBuilder = node as AvatarBuilder
		if avatar != null:
			avatar.set_shadow_body(body)
			count += 1
	return count
