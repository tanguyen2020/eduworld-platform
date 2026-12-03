class_name CodeAvatarMerge
extends RefCounted
## F138-4 (PERFORMANCE_BUDGET §7/§8, CHARACTER_SYSTEM §4.2 "Gộp mảnh avatar F068"): merges the F068 code parts of one
## avatar — the skinned body and outfit, the hair and accessories on their bone-attachment anchors — into ONE skinned
## mesh on the `kid_base` rig, so a remote player costs one surface (+ the ink outline pass within 8 m) instead of one
## per part. Display only, no game rule.
## - Skinned parts keep their vertices and bone weights; a part on an anchor is moved to the skeleton rest space
##   (bone global rest × anchor × part transform) and bound 100 % to the anchor bone, like its BoneAttachment3D.
## - Palette faces keep their slot; the per-avatar tinted faces (`LowPoly.ALBEDO`, UV.y in (1, 2)) of part k get
##   UV.y = PART_UV_BASE + k + 0.5 and take `part_albedo[k]` of the toon shader (skin, hair colour, item tints are
##   parameters, so avatars with the same items share the mesh and differ only by their material).
## - The merged mesh depends only on the part meshes and their rest transforms: cached by that key.

## UV.y of the first merged part slot (toon.gdshader: UV.y ≥ 2 → `part_albedo[int(UV.y) - 2]`).
const PART_UV_BASE: float = 2.0
## Size of the `part_albedo` array of toon.gdshader.
const MAX_PARTS: int = 8
const PARAM_PART_ALBEDO: StringName = &"part_albedo"

static var _cache: Dictionary = {}


## One part to merge: its mesh, the rest transform from mesh space to skeleton space, the bone of an unskinned part
## (-1 when the mesh is skinned) and its tint slot.
class Part:
	extends RefCounted
	var mesh: Mesh = null
	var to_skeleton: Transform3D = Transform3D.IDENTITY
	var bone: int = -1
	var slot: int = 0

	func _init(m: Mesh, xform: Transform3D, bone_index: int, tint_slot: int) -> void:
		mesh = m
		to_skeleton = xform
		bone = bone_index
		slot = tint_slot


## The merged skinned mesh of `parts` (cached); null when there is nothing to merge or a part is not mergeable.
static func merged(parts: Array[Part]) -> ArrayMesh:
	if parts.is_empty() or parts.size() > MAX_PARTS:
		return null
	var key: String = cache_key(parts)
	if _cache.has(key):
		return _cache[key] as ArrayMesh
	var out: Array = []
	out.resize(Mesh.ARRAY_MAX)
	var verts: PackedVector3Array = PackedVector3Array()
	var normals: PackedVector3Array = PackedVector3Array()
	var colors: PackedColorArray = PackedColorArray()
	var uvs: PackedVector2Array = PackedVector2Array()
	var bones: PackedInt32Array = PackedInt32Array()
	var weights: PackedFloat32Array = PackedFloat32Array()
	for part: Part in parts:
		if not mergeable(part.mesh):
			return null
		var a: Array = part.mesh.surface_get_arrays(0)
		var pv: PackedVector3Array = a[Mesh.ARRAY_VERTEX] as PackedVector3Array
		var pn: PackedVector3Array = a[Mesh.ARRAY_NORMAL] as PackedVector3Array
		var pc: PackedColorArray = a[Mesh.ARRAY_COLOR] as PackedColorArray
		var pu: PackedVector2Array = a[Mesh.ARRAY_TEX_UV] as PackedVector2Array
		var skinned: bool = part.bone < 0
		var basis: Basis = part.to_skeleton.basis
		var normal_basis: Basis = basis.inverse().transposed()
		var pb: PackedInt32Array = a[Mesh.ARRAY_BONES] as PackedInt32Array if skinned else PackedInt32Array()
		var pw: PackedFloat32Array = a[Mesh.ARRAY_WEIGHTS] as PackedFloat32Array if skinned else PackedFloat32Array()
		for i: int in pv.size():
			verts.append(part.to_skeleton * pv[i])
			normals.append((normal_basis * pn[i]).normalized())
			var c: Color = pc[i]
			var welded: Vector3 = normal_basis * Vector3(c.r * 2.0 - 1.0, c.g * 2.0 - 1.0, c.b * 2.0 - 1.0)
			welded = welded.normalized() if welded.length_squared() > 1e-12 else Vector3.UP
			colors.append(Color(welded.x * 0.5 + 0.5, welded.y * 0.5 + 0.5, welded.z * 0.5 + 0.5, c.a))
			var uv: Vector2 = pu[i]
			uvs.append(Vector2(uv.x, PART_UV_BASE + float(part.slot) + 0.5) if uv.y > 1.0 else uv)
		if skinned:
			bones.append_array(pb)
			weights.append_array(pw)
		else:
			for i: int in pv.size():
				bones.append_array(PackedInt32Array([part.bone, 0, 0, 0]))
				weights.append_array(PackedFloat32Array([1.0, 0.0, 0.0, 0.0]))
	out[Mesh.ARRAY_VERTEX] = verts
	out[Mesh.ARRAY_NORMAL] = normals
	out[Mesh.ARRAY_COLOR] = colors
	out[Mesh.ARRAY_TEX_UV] = uvs
	out[Mesh.ARRAY_BONES] = bones
	out[Mesh.ARRAY_WEIGHTS] = weights
	var mesh: ArrayMesh = ArrayMesh.new()
	mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, out)
	_cache[key] = mesh
	return mesh


## True when `mesh` is a one-surface, non-indexed baked F068 mesh (vertex, normal, colour, palette UV; 4 bone
## weights when skinned) — what LowPoly.build() writes.
static func mergeable(mesh: Mesh) -> bool:
	if mesh == null or mesh.get_surface_count() != 1:
		return false
	var format: int = mesh.surface_get_format(0)
	var needed: int = Mesh.ARRAY_FORMAT_VERTEX | Mesh.ARRAY_FORMAT_NORMAL | Mesh.ARRAY_FORMAT_COLOR | Mesh.ARRAY_FORMAT_TEX_UV
	if (format & needed) != needed or (format & Mesh.ARRAY_FORMAT_INDEX) != 0:
		return false
	if (format & Mesh.ARRAY_FORMAT_BONES) != 0 and (format & Mesh.ARRAY_FLAG_USE_8_BONE_WEIGHTS) != 0:
		return false
	return mesh.surface_get_primitive_type(0) == Mesh.PRIMITIVE_TRIANGLES


static func cache_key(parts: Array[Part]) -> String:
	var bits: PackedStringArray = []
	for part: Part in parts:
		bits.append("%d|%s|%d|%d" % [part.mesh.get_instance_id(), var_to_str(part.to_skeleton), part.bone, part.slot])
	return ";".join(bits)


## The `part_albedo` array of a merged material: `colors[k]` for slot k, the rest transparent black.
static func albedo_array(colors: Array[Color]) -> PackedColorArray:
	var out: PackedColorArray = PackedColorArray()
	out.resize(MAX_PARTS)
	for k: int in mini(colors.size(), MAX_PARTS):
		out[k] = colors[k]
	return out


static func clear_cache() -> void:
	_cache.clear()
