class_name ShadowBody
extends RefCounted
## Low-poly shadow body of a character in a zone (PERFORMANCE_BUDGET §5 "Bóng", §8; CHARACTER_SYSTEM §4.2) [Confirmed — owner
## "chốt hết" 2026-12-04]: at the presets whose `character_shadow` is "body" the avatar meshes of a character (local
## player, NPC, remote player) cast no sun shadow and this shadow-only mesh casts it instead, so the shadow pass of the
## Mobile renderer draws a few hundred triangles per character instead of the whole avatar. Display only, no game rule.
## - Seven ellipsoids on the `kid_base` rig (head with room for the hair, chest, hips, arms, legs), each vertex bound
##   100 % to its bone: it follows every animation clip like the body.
## - Built in the rest space of the given skeleton (bone global rest × offset), so it fits the rig the avatar uses;
##   one mesh per rig rest (cached).

## Upper bound of the body's triangles (the full F068 avatar is ≤ 8k at LOD0 — PERFORMANCE_BUDGET §8).
const MAX_TRIANGLES: int = 600
## Head ellipsoid scale over `KidSkeleton.HEAD_RADII`: hair and hats make the head silhouette a little larger.
const HEAD_SCALE: float = 1.12
## [bone, centre offset from the bone's rest (body axes), radii, segments, rings] of each ellipsoid.
const PARTS: Array = [
	[KidSkeleton.CHEST, Vector3(0, 0.06, 0), Vector3(0.2, 0.13, 0.17), 8, 6],
	[KidSkeleton.HIPS, Vector3(0, 0.04, 0), Vector3(0.19, 0.12, 0.16), 8, 6],
	[KidSkeleton.ARM_L, Vector3(-0.03, -0.12, 0), Vector3(0.065, 0.14, 0.065), 6, 5],
	[KidSkeleton.ARM_R, Vector3(0.03, -0.12, 0), Vector3(0.065, 0.14, 0.065), 6, 5],
	[KidSkeleton.LEG_L, Vector3(0, -0.15, 0), Vector3(0.08, 0.16, 0.085), 6, 5],
	[KidSkeleton.LEG_R, Vector3(0, -0.15, 0), Vector3(0.08, 0.16, 0.085), 6, 5],
]
const HEAD_SEGMENTS: int = 10
const HEAD_RINGS: int = 7

static var _cache: Dictionary = {}


## The shadow body for `skeleton` (null without a skeleton or when it is not the `kid_base` rig).
static func mesh_for(skeleton: Skeleton3D) -> ArrayMesh:
	if skeleton == null or skeleton.get_bone_count() < KidSkeleton.BONE_NAMES.size():
		return null
	var rests: Array[Transform3D] = []
	for i: int in KidSkeleton.BONE_NAMES.size():
		var bone: int = skeleton.find_bone(KidSkeleton.BONE_NAMES[i])
		if bone < 0:
			return null
		rests.append(skeleton.get_bone_global_rest(bone))
	var key: String = var_to_str(rests)
	if _cache.has(key):
		return _cache[key] as ArrayMesh
	var verts: PackedVector3Array = PackedVector3Array()
	var normals: PackedVector3Array = PackedVector3Array()
	var bones: PackedInt32Array = PackedInt32Array()
	var weights: PackedFloat32Array = PackedFloat32Array()
	var head_offset: Vector3 = KidSkeleton.HEAD_CENTER - KidSkeleton.BONE_REST[KidSkeleton.HEAD]
	_ellipsoid(skeleton.find_bone(KidSkeleton.BONE_NAMES[KidSkeleton.HEAD]), rests[KidSkeleton.HEAD], head_offset,
			KidSkeleton.HEAD_RADII * HEAD_SCALE, HEAD_SEGMENTS, HEAD_RINGS, verts, normals, bones, weights)
	for part: Array in PARTS:
		var b: int = int(part[0])
		_ellipsoid(skeleton.find_bone(KidSkeleton.BONE_NAMES[b]), rests[b], part[1] as Vector3, part[2] as Vector3,
				int(part[3]), int(part[4]), verts, normals, bones, weights)
	var arrays: Array = []
	arrays.resize(Mesh.ARRAY_MAX)
	arrays[Mesh.ARRAY_VERTEX] = verts
	arrays[Mesh.ARRAY_NORMAL] = normals
	arrays[Mesh.ARRAY_BONES] = bones
	arrays[Mesh.ARRAY_WEIGHTS] = weights
	var mesh: ArrayMesh = ArrayMesh.new()
	mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, arrays)
	_cache[key] = mesh
	return mesh


## Appends a UV-sphere ellipsoid (non-indexed triangles) around `rest * offset`, bound to `bone`.
static func _ellipsoid(bone: int, rest: Transform3D, offset: Vector3, radii: Vector3, segments: int, rings: int,
		verts: PackedVector3Array, normals: PackedVector3Array, bones: PackedInt32Array, weights: PackedFloat32Array) -> void:
	var centre: Vector3 = rest * offset
	var unit: Callable = func(ring: int, seg: int) -> Vector3:
		var theta: float = PI * float(ring) / float(rings)
		var phi: float = TAU * float(seg) / float(segments)
		return Vector3(sin(theta) * cos(phi), cos(theta), sin(theta) * sin(phi))
	for ring: int in rings:
		for seg: int in segments:
			var a: Vector3 = unit.call(ring, seg)
			var b: Vector3 = unit.call(ring + 1, seg)
			var c: Vector3 = unit.call(ring + 1, seg + 1)
			var d: Vector3 = unit.call(ring, seg + 1)
			var tris: Array = []
			if ring > 0:
				tris.append([a, d, c])
			if ring < rings - 1:
				tris.append([a, c, b])
			for tri: Array in tris:
				for p: Vector3 in tri:
					verts.append(centre + rest.basis * (p * radii))
					normals.append((rest.basis * (p / radii)).normalized())
					bones.append_array(PackedInt32Array([bone, 0, 0, 0]))
					weights.append_array(PackedFloat32Array([1.0, 0.0, 0.0, 0.0]))


static func clear_cache() -> void:
	_cache.clear()
