@tool
class_name BakedShadowCasters
extends Node3D
## Static sun shadows baked into the zone lightmap (PERFORMANCE_BUDGET §5 "Bóng", WORLD_RENDERING §7) [Confirmed — owner
## "chốt hết" 2026-12-04]: at the presets whose `static_shadows` is "baked" (Thấp, Trung bình) the static pieces of the
## zone stop casting a real-time sun shadow — the Mobile renderer no longer redraws them in the shadow pass — and their
## shadow comes from the shadowmask of the zone's `LightmapGI` (mode overlay: the characters' real-time shadow and the
## baked static shadow both darken the lightmapped ground). Preset Cao keeps today's real-time static shadows.
## - Bake (editor only, tools/world/lightmap_bake): `get_bake_meshes()` hands the lightmapper every shadow-casting static
##   piece under `roots` that is not itself a lightmapped mesh (merged zone meshes without UV2, MultiMesh trees and
##   fences) as an occluder; its UV2 squeezes the whole piece into a tiny chart (the Godot 4.7 lightmapper ignores triangles whose UV2 has no area as occluders, so it cannot be one point). `get_bake_mesh_instance()` gives
##   no instance: those pieces keep their dynamic light at run time.
## - Run time: ZoneArtQuality switches `cast_shadow` of `sources()` (the original setting is kept in a meta) and the
##   shadowmask mode of the zone's LightmapGI.
## Characters (anything under a Skeleton3D / AvatarBuilder), quest markers and nodes in the `dynamic_shadow` group (the
## Spark Tree, whose growth stage changes at run time) are never part of it: they always cast in real time.

const GROUP: StringName = &"baked_shadow_casters"
const META_CAST: StringName = &"baked_shadow_cast"
const DYNAMIC_GROUP: StringName = &"dynamic_shadow"
## Lightmap size hint of an occluder-only proxy (texels: a tiny chart, never sampled at run time).
const PROXY_LIGHTMAP_SIZE: Vector2i = Vector2i(4, 4)

## Roots of the static pieces, relative to this node's parent (the zone).
@export var roots: Array[NodePath] = []

## Source mesh → occluder proxy (vertices + normals, UV2 squeezed into one tiny chart).
var _proxies: Dictionary = {}


func _ready() -> void:
	add_to_group(GROUP)


## Every shadow-casting static GeometryInstance3D under `roots` (original casting setting, not the current one).
func sources() -> Array[GeometryInstance3D]:
	var out: Array[GeometryInstance3D] = []
	var zone: Node = get_parent()
	if zone == null:
		return out
	for path: NodePath in roots:
		var root: Node = zone.get_node_or_null(path)
		if root != null:
			_collect(root, out)
	return out


static func original_cast(g: GeometryInstance3D) -> int:
	return int(g.get_meta(META_CAST, g.cast_shadow))


## Applies the mode: baked → every source casts nothing; real time → the original setting is restored. A shadow-only
## source (the LOD1 shadow copy of a playground piece) is hidden instead: switched to "off" it would be drawn in the main
## pass over its LOD0.
func set_baked(baked: bool) -> void:
	for g: GeometryInstance3D in sources():
		if not g.has_meta(META_CAST):
			g.set_meta(META_CAST, g.cast_shadow)
		if original_cast(g) == GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY:
			g.visible = not baked
			continue
		g.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF if baked \
				else original_cast(g) as GeometryInstance3D.ShadowCastingSetting


## Lightmapper hook (LightmapGI bake in the editor): [mesh, transform relative to this node, …] of the occluders.
func get_bake_meshes() -> Array:
	var out: Array = []
	var inverse: Transform3D = global_transform.affine_inverse()
	for g: GeometryInstance3D in sources():
		# A farther LOD (visibility range starting away from the camera) would be a second occluder of the same piece.
		if not g.is_visible_in_tree() or original_cast(g) == GeometryInstance3D.SHADOW_CASTING_SETTING_OFF \
				or g.visibility_range_begin > 0.0:
			continue
		if g is MeshInstance3D:
			var mi: MeshInstance3D = g as MeshInstance3D
			if mi.mesh == null or is_lightmapped(mi):
				continue
			out.append(_proxy(mi.mesh))
			out.append(inverse * mi.global_transform)
		elif g is MultiMeshInstance3D:
			var mm: MultiMesh = (g as MultiMeshInstance3D).multimesh
			var data: Variant = g.get("scatter")
			if mm == null and data is ScatterSet:
				# A ScatterInstance builds its MultiMesh at run time (not a tool script): the baked set is read in the editor.
				var scatter_set: ScatterSet = data as ScatterSet
				if scatter_set.mesh == null:
					continue
				var scatter_proxy: ArrayMesh = _proxy(scatter_set.mesh)
				for t: Transform3D in scatter_set.transforms:
					out.append(scatter_proxy)
					out.append(inverse * g.global_transform * t)
				continue
			if mm == null or mm.mesh == null or mm.transform_format != MultiMesh.TRANSFORM_3D:
				continue
			var count: int = mm.instance_count if mm.visible_instance_count < 0 else mini(mm.visible_instance_count, mm.instance_count)
			var proxy: ArrayMesh = _proxy(mm.mesh)
			for i: int in count:
				out.append(proxy)
				out.append(inverse * g.global_transform * mm.get_instance_transform(i))
	return out


## Lightmapper hook: the occluders are drawn by their own nodes and never take the lightmap.
func get_bake_mesh_instance(_index: int) -> RID:
	return RID()


## A mesh the lightmapper bakes itself (static GI with a UV2 on every surface): it is a lightmap user, not a proxy.
static func is_lightmapped(mi: MeshInstance3D) -> bool:
	if mi.gi_mode != GeometryInstance3D.GI_MODE_STATIC or mi.mesh == null:
		return false
	for s: int in mi.mesh.get_surface_count():
		var uv2: Variant = mi.mesh.surface_get_arrays(s)[Mesh.ARRAY_TEX_UV2]
		if not (uv2 is PackedVector2Array) or (uv2 as PackedVector2Array).is_empty():
			return false
	return true


static func _collect(node: Node, out: Array[GeometryInstance3D]) -> void:
	if node is Skeleton3D or node is AvatarBuilder or String(node.name) == "QuestMarker3D" or node.is_in_group(DYNAMIC_GROUP):
		return
	var g: GeometryInstance3D = node as GeometryInstance3D
	# Every LOD casts in its own distance band (and PlaygroundRoot's LOD1 shadow proxies): all of them are switched.
	if g != null and (g is MeshInstance3D or g is MultiMeshInstance3D) \
			and original_cast(g) != GeometryInstance3D.SHADOW_CASTING_SETTING_OFF:
		out.append(g)
	for child: Node in node.get_children():
		_collect(child, out)


func _proxy(source: Mesh) -> ArrayMesh:
	if _proxies.has(source):
		return _proxies[source] as ArrayMesh
	var out: ArrayMesh = ArrayMesh.new()
	for s: int in source.get_surface_count():
		# A PrimitiveMesh is always triangles; an ArrayMesh says so.
		if source is ArrayMesh and (source as ArrayMesh).surface_get_primitive_type(s) != Mesh.PRIMITIVE_TRIANGLES:
			continue
		var arrays: Array = source.surface_get_arrays(s)
		var proxy: Array = []
		proxy.resize(Mesh.ARRAY_MAX)
		proxy[Mesh.ARRAY_VERTEX] = arrays[Mesh.ARRAY_VERTEX]
		proxy[Mesh.ARRAY_NORMAL] = arrays[Mesh.ARRAY_NORMAL]
		proxy[Mesh.ARRAY_INDEX] = arrays[Mesh.ARRAY_INDEX]
		var verts: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX] as PackedVector3Array
		var box: AABB = source.get_aabb()
		var size: Vector3 = Vector3(maxf(box.size.x, 0.001), maxf(box.size.y, 0.001), maxf(box.size.z, 0.001))
		var uv2: PackedVector2Array = PackedVector2Array()
		uv2.resize(verts.size())
		for i: int in verts.size():
			# Any non-degenerate map will do (overlap is harmless: the proxy lightmap is never drawn); height is mixed in
			# so vertical faces keep an area.
			var p: Vector3 = (verts[i] - box.position) / size
			uv2[i] = Vector2((p.x + 0.5 * p.y) / 1.5, (p.z + 0.5 * p.y) / 1.5)
		proxy[Mesh.ARRAY_TEX_UV2] = uv2
		out.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, proxy)
	out.lightmap_size_hint = PROXY_LIGHTMAP_SIZE
	_proxies[source] = out
	return out
