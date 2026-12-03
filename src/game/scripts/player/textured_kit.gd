class_name TexturedKit
extends RefCounted
## The textured character kit of `assets/models/chr/textured/` on this client (F138, ADR-0107; CHARACTER_SYSTEM §4.2):
## skinned `.glb` models of the `kid_base` rig built by the Blender pipeline (`tools/blender/`), the shared atlas, the
## clip set `anim_kid_a`. Display data only, loaded once and shared by every avatar (AvatarBuilder, AnimDriver):
## - `part(file)`: the meshes of one `.glb` by piece (`head`, `hair`, `top`/`bottom`/`shoes`, `face_<expression>`, …)
##   and LOD (`_LOD0/_LOD1/_LOD2`), with its Skin (bind poses of the textured rest);
## - `rest_origins()`: the textured rest of the 8 bones (rest rotation identity, positions of the new model);
## - `clips()`: the 22 clips retargeted to the AvatarRig skeleton path, with `loop` and the `face` / `ground_speed`
##   extras stored at import (`tools/import/chr_clips_post_import.gd`);
## - `clips_for_rig(rest)`: the same clips for another `kid_base` rest — the F068 code avatar of the release
##   (F138 hybrid, coordinator decision 2026-12-03 [Confirmed — owner giao quyết định]): rotations as authored (rest
##   rotation identity on both rigs), root offsets and `ground_speed` scaled by the hip height ratio (`rig_ratio`) so
##   the soles stay on the ground and the walk / run time scale keeps the feet from sliding.
## A file is used only when it is present, loads, and its manifest record (`assets/models/model_manifest.json`, shipped
## with the build) says `review.agent_checked`; release builds also need `review.owner_approved` (F138 edge case:
## a variant the owner did not approve keeps the code mesh) [Confirmed — owner "chốt hết"] — except the first-party
## clip set marked `review.release_adopted` (hybrid decision: the clips ship on the F068 avatars, the textured models
## stay behind the gate). Otherwise the caller draws the F068 code meshes/clips (fallback), never an error.

## A loaded `.glb` of the kit: piece name → Array[Mesh] by LOD, and the Skin shared by its meshes.
class Part:
	extends RefCounted
	var file: String = ""
	var pieces: Dictionary = {}
	var skin: Skin = null

	## Triangles of every piece at `lod`.
	func triangles(lod: int) -> int:
		var total: int = 0
		for piece: String in pieces:
			var lods: Array = pieces[piece] as Array
			if lod < lods.size() and lods[lod] != null:
				total += (lods[lod] as Mesh).get_faces().size() / 3
		return total


const DIR: String = "res://assets/models/chr/textured"
const MANIFEST: String = "res://assets/models/model_manifest.json"
## Path of a file in the manifest (relative to the game root).
const MANIFEST_DIR: String = "assets/models/chr/textured"
const BODY: String = "chr_body_kid_a"
const CLIPS: String = "anim_kid_a"
## Outfit drawn on a textured avatar that has none (the body file is head + hands only).
const BASE_OUTFIT: String = "chr_outfit_casual_a"
const ATLAS: String = "res://assets/models/chr/textured/chr_kit_a_albedo.png"
const LODS: int = 3
## Node path of the skeleton inside an imported kit scene (glTF skin root `kid_base`).
const IMPORTED_SKELETON: String = "kid_base/Skeleton3D"
const FILE_PATTERN: String = "^(chr|anim)_[a-z0-9_]{1,60}_a$"
## Surface order of a merged avatar mesh (material names of the kit).
const MATERIAL_ORDER: PackedStringArray = ["chr_skin", "chr_hair", "chr_cloth"]

## TEST / quickstart switch (AGENTS R17: not a mock — the real kit or nothing): false draws every avatar with the
## F068 code meshes.
static var enabled: bool = true
## Kit files treated as missing (tests and quickstart scenario 8 "xóa chr_outfit_rain_a.glb khỏi bản build").
static var unavailable: PackedStringArray = []
## TEST / review switch (AGENTS R17: the real manifest, no stand-in): true evaluates the manifest gate as an export
## build does (`review.owner_approved`, or `release_adopted` clips) inside a debug run — the release-adoption test and
## the `capture_zone.gd --release` screenshots. Export builds always use the release gate.
static var release_gate: bool = false

static var _parts: Dictionary = {}
static var _clips: Dictionary = {}
static var _merged: Dictionary = {}
static var _rest: Array[Vector3] = []
static var _clip_rest: Array[Vector3] = []
static var _rig_clips: Dictionary = {}
static var _no_outline: Dictionary = {}
static var _manifest: Dictionary = {}
static var _manifest_loaded: bool = false


static func path_of(file: String) -> String:
	return "%s/%s.glb" % [DIR, file]


static func face_file(expression: String) -> String:
	return "chr_face_%s_a" % expression


## The face files of the kit: every expression plus the blink frame.
static func face_files() -> PackedStringArray:
	var out: PackedStringArray = []
	for expression: String in KidSkeleton.EXPRESSIONS:
		out.append(face_file(expression))
	out.append(face_file(KidSkeleton.BLINK))
	return out


## True when `file` (name without `.glb`) can be drawn on this client.
static func usable(file: String) -> bool:
	return enabled and available(file)


## True when `file` is on this client and passes the manifest gate, whether or not the textured avatar is switched on
## (the clip set also animates the F068 code avatar).
static func available(file: String) -> bool:
	if file in unavailable or RegEx.create_from_string(FILE_PATTERN).search(file) == null:
		return false
	return ResourceLoader.exists(path_of(file)) and approved(file)


## Manifest gate of one record: agent-checked, and in release builds owner-approved — or, for the first-party clip set
## only, adopted for release by the hybrid decision (`review.release_adopted`).
static func record_approved(record: Dictionary, debug: bool) -> bool:
	var review: Dictionary = record.get("review", {}) as Dictionary
	if not bool(review.get("agent_checked", false)):
		return false
	if debug or bool(review.get("owner_approved", false)):
		return true
	return String(record.get("kind", "")) == "character_clips" and bool(review.get("release_adopted", false))


## Manifest gate of `file`: agent-checked, and owner-approved (or release-adopted clips) in release builds.
static func approved(file: String) -> bool:
	_ensure_manifest()
	var record: Dictionary = _manifest.get("%s/%s.glb" % [MANIFEST_DIR, file], {}) as Dictionary
	return record_approved(record, debug_gate())


## True when the manifest gate runs in debug mode (agent-checked is enough): a debug build without `release_gate`.
static func debug_gate() -> bool:
	return OS.is_debug_build() and not release_gate


static func _ensure_manifest() -> void:
	if not _manifest_loaded:
		_manifest_loaded = true
		var data: Variant = JSON.parse_string(FileAccess.get_file_as_string(MANIFEST))
		if data is Dictionary and (data as Dictionary).get("files") is Array:
			for raw: Variant in (data as Dictionary)["files"] as Array:
				if raw is Dictionary:
					_manifest[String((raw as Dictionary).get("path", ""))] = raw


## F140: true when every manifest file of the imported environment kit of `zone` is on this client and passes the
## manifest gate (agent-checked; release builds also owner-approved) — PlaygroundRoot shows the kit, else the F094
## fallback. False when the zone has no imported file.
static func zone_kit_approved(zone: String) -> bool:
	_ensure_manifest()
	var found: bool = false
	for path: String in _manifest:
		var record: Dictionary = _manifest[path] as Dictionary
		if String(record.get("zone", "")) != zone:
			continue
		found = true
		var usable_file: bool = not path.get_file().get_basename() in unavailable and ResourceLoader.exists("res://" + path)
		if not usable_file or not record_approved(record, debug_gate()):
			return false
	return found


## The textured avatar needs the body, every face and the clip-free rest: without them the avatar stays F068.
static func avatar_ready() -> bool:
	if not usable(BODY):
		return false
	for file: String in face_files():
		if not usable(file):
			return false
	return part(BODY) != null and rest_origins().size() == KidSkeleton.BONE_NAMES.size()


## The loaded `.glb` (cached); null when unusable or when it does not load.
static func part(file: String) -> Part:
	if not usable(file):
		return null
	if _parts.has(file):
		return _parts[file] as Part
	var loaded: Part = _load_part(file)
	_parts[file] = loaded
	return loaded


static func _load_part(file: String) -> Part:
	var scene: PackedScene = load(path_of(file)) as PackedScene
	if scene == null:
		return null
	var root: Node = scene.instantiate()
	if root == null:
		return null
	var p: Part = Part.new()
	p.file = file
	var lod_re: RegEx = RegEx.create_from_string("^(.+)_LOD([0-9])$")
	for node: Node in root.find_children("*", "MeshInstance3D", true, false):
		var mi: MeshInstance3D = node as MeshInstance3D
		var m: RegExMatch = lod_re.search(String(mi.name))
		if m == null or mi.mesh == null:
			continue
		var lod: int = m.get_string(2).to_int()
		if lod >= LODS:
			continue
		var piece: String = m.get_string(1)
		if not p.pieces.has(piece):
			var empty: Array = []
			empty.resize(LODS)
			p.pieces[piece] = empty
		(p.pieces[piece] as Array)[lod] = mi.mesh
		if p.skin == null:
			p.skin = mi.skin
	if file == BODY:
		var skeleton: Skeleton3D = root.get_node_or_null(IMPORTED_SKELETON) as Skeleton3D
		_rest = _rest_of(skeleton)
	root.free()
	for piece: String in p.pieces:
		for mesh: Variant in p.pieces[piece] as Array:
			if mesh == null:
				return null
	return p if p.skin != null and not p.pieces.is_empty() else null


static func _rest_of(skeleton: Skeleton3D) -> Array[Vector3]:
	var out: Array[Vector3] = []
	if skeleton == null:
		return out
	for i: int in KidSkeleton.BONE_NAMES.size():
		var bone: int = skeleton.find_bone(KidSkeleton.BONE_NAMES[i])
		if bone < 0 or skeleton.get_bone_parent(bone) != (skeleton.find_bone(KidSkeleton.BONE_NAMES[KidSkeleton.BONE_PARENTS[i]])
				if KidSkeleton.BONE_PARENTS[i] >= 0 else -1):
			return []
		out.append(skeleton.get_bone_rest(bone).origin)
	return out


## Local rest positions of the 8 bones of the textured rig (KidSkeleton order); empty without the body.
static func rest_origins() -> Array[Vector3]:
	if _rest.is_empty():
		part(BODY)
	return _rest


## Puts the textured rest (and pose) on a `kid_base` skeleton.
static func apply_rest(skeleton: Skeleton3D) -> void:
	var rest: Array[Vector3] = rest_origins()
	if skeleton == null or rest.size() != KidSkeleton.BONE_NAMES.size():
		return
	for i: int in rest.size():
		skeleton.set_bone_rest(i, Transform3D(Basis.IDENTITY, rest[i]))
		skeleton.set_bone_pose_position(i, rest[i])
		skeleton.set_bone_pose_rotation(i, Quaternion.IDENTITY)
		skeleton.set_bone_pose_scale(i, Vector3.ONE)


## clip name → Animation on the AvatarRig skeleton path (`KidSkeleton.SKELETON_PATH`); empty when unusable.
static func clips() -> Dictionary:
	if not available(CLIPS):
		return {}
	if not _clips.is_empty():
		return _clips
	var scene: PackedScene = load(path_of(CLIPS)) as PackedScene
	if scene == null:
		return {}
	var root: Node = scene.instantiate()
	_clip_rest = _rest_of(root.get_node_or_null(IMPORTED_SKELETON) as Skeleton3D)
	var player: AnimationPlayer = root.find_child("AnimationPlayer", true, false) as AnimationPlayer
	if player != null:
		for clip: StringName in player.get_animation_list():
			var anim: Animation = player.get_animation(clip).duplicate(true) as Animation
			for t: int in anim.get_track_count():
				var bone: String = String(anim.track_get_path(t).get_concatenated_subnames())
				anim.track_set_path(t, NodePath("%s:%s" % [KidSkeleton.SKELETON_PATH, bone]))
			anim.resource_name = String(clip)
			_clips[clip] = anim
	root.free()
	return _clips


## Rest of the 8 bones the clip set was solved on (the skeleton of `anim_kid_a.glb`); empty without the clip set.
static func clip_rest_origins() -> Array[Vector3]:
	if _clip_rest.is_empty():
		clips()
	return _clip_rest


## Size of a `kid_base` rest against the clip set's: hip height ratio (legs hang from the hips, the soles are at
## y = 0 on both rigs). 1 when either rest is unknown.
static func rig_ratio(rest: Array[Vector3]) -> float:
	var solved: Array[Vector3] = clip_rest_origins()
	if solved.size() != KidSkeleton.BONE_NAMES.size() or rest.size() != KidSkeleton.BONE_NAMES.size() \
			or solved[KidSkeleton.HIPS].y <= 0.0 or rest[KidSkeleton.HIPS].y <= 0.0:
		return 1.0
	return rest[KidSkeleton.HIPS].y / solved[KidSkeleton.HIPS].y


## The clip set for a rig of rest `rest` (F138 hybrid: the F068 code avatar): copies with the root position keys and
## `ground_speed` scaled by `rig_ratio(rest)`, and both arms rolled `arm_spread` degrees outward (the rig's arms hang
## that far from its rest without touching the body: `KidSkeleton.ARM_REST_SPREAD_DEG` for F068, whose own clips never
## bring the arms closer) — other rotations, scales, loop and the face timeline unchanged. Cached per ratio and spread;
## the kit's own clips are never modified. Empty without the clip set.
static func clips_for_rig(rest: Array[Vector3], arm_spread: float = 0.0) -> Dictionary:
	var source: Dictionary = clips()
	if source.is_empty():
		return {}
	var ratio: float = rig_ratio(rest)
	var key: String = "%.5f|%.3f" % [ratio, arm_spread]
	var spread: Dictionary = {
		"arm_r": Quaternion.from_euler(Vector3(0, 0, deg_to_rad(arm_spread))),
		"arm_l": Quaternion.from_euler(Vector3(0, 0, -deg_to_rad(arm_spread))),
	}
	if _rig_clips.has(key):
		return _rig_clips[key] as Dictionary
	var out: Dictionary = {}
	for clip: StringName in source:
		var src: Animation = source[clip] as Animation
		var anim: Animation = src.duplicate(true) as Animation
		for meta: StringName in src.get_meta_list():
			anim.set_meta(meta, src.get_meta(meta))
		if anim.has_meta(&"ground_speed"):
			anim.set_meta(&"ground_speed", float(src.get_meta(&"ground_speed")) * ratio)
		for t: int in anim.get_track_count():
			var bone: String = String(anim.track_get_path(t).get_concatenated_subnames())
			if anim.track_get_type(t) == Animation.TYPE_POSITION_3D and bone == "root":
				for k: int in anim.track_get_key_count(t):
					anim.track_set_key_value(t, k, (anim.track_get_key_value(t, k) as Vector3) * ratio)
			elif anim.track_get_type(t) == Animation.TYPE_ROTATION_3D and spread.has(bone) and arm_spread != 0.0:
				for k: int in anim.track_get_key_count(t):
					anim.track_set_key_value(t, k, (spread[bone] as Quaternion) * (anim.track_get_key_value(t, k) as Quaternion))
		anim.resource_name = src.resource_name
		out[clip] = anim
	_rig_clips[key] = out
	return out


## Ground speed (m/s at time scale 1) the clip was solved for; 0 for clips without one.
static func ground_speed(anim: Animation) -> float:
	return float(anim.get_meta(&"ground_speed", 0.0)) if anim != null else 0.0


## Expression timeline of a clip (`extras.face` "t expression|…") as [[t, expression], …], expressions of the kit only.
static func face_timeline(anim: Animation) -> Array:
	var out: Array = []
	if anim == null:
		return out
	for event: String in String(anim.get_meta(&"face", "")).split("|", false):
		var bits: PackedStringArray = event.strip_edges().split(" ", false)
		if bits.size() == 2 and KidSkeleton.is_expression(bits[1]) and bits[0].is_valid_float():
			out.append([bits[0].to_float(), bits[1]])
	return out


## The shared material `mat` without its ink outline pass (F138-4: LOD1 and LOD2 draw no outline) — one copy per
## material, shared by every avatar; `mat` itself when it has no outline pass.
static func without_outline(mat: Material) -> Material:
	if mat == null or mat.next_pass == null:
		return mat
	if not _no_outline.has(mat):
		var copy: Material = mat.duplicate() as Material
		copy.next_pass = null
		copy.resource_name = "%s_no_outline" % mat.resource_name
		copy.set_meta(&"outline_of", mat)
		_no_outline[mat] = copy
	return _no_outline[mat] as Material


## Shared material preset of a kit material name (`chr_skin`, `chr_hair`, `chr_cloth`); null for another name.
static func material(material_name: String) -> Material:
	if not Art3dTokens.MATERIAL_PATHS.has(material_name) or not material_name.begins_with("chr_"):
		return null
	return load(String(Art3dTokens.MATERIAL_PATHS[material_name])) as Material


## One skinned mesh of `files` at `lod` (CHARACTER_SYSTEM §5.2 "gộp mesh các slot thành một mesh skinned"): every
## surface of every piece appended into one surface per material, in the order skin, hair, cloth — at most three draw
## calls (plus the outline pass) for the whole avatar. Cached by the file list, so avatars wearing the same items
## share it. The parts must share the bind poses of the body (same `kid_base` export); a part that does not is
## left out (the caller draws its code mesh). Null when nothing can be merged.
static func merged(files: PackedStringArray, lod: int) -> ArrayMesh:
	var key: String = "%s#%d" % ["|".join(files), lod]
	if _merged.has(key):
		return _merged[key] as ArrayMesh
	var body: Part = part(BODY)
	if body == null:
		return null
	var groups: Dictionary = {}
	for file: String in files:
		var p: Part = part(file)
		if p == null or not same_binds(p.skin, body.skin):
			continue
		for piece: String in p.pieces:
			var mesh: Mesh = (p.pieces[piece] as Array)[lod] as Mesh
			for s: int in mesh.get_surface_count():
				var mat: Material = mesh.surface_get_material(s)
				var key_mat: String = mat.resource_path if mat != null else ""
				if not groups.has(key_mat):
					groups[key_mat] = {"material": mat, "arrays": _empty_arrays()}
				_append((groups[key_mat] as Dictionary)["arrays"] as Array, mesh.surface_get_arrays(s))
	if groups.is_empty():
		return null
	var out: ArrayMesh = ArrayMesh.new()
	out.resource_name = "chr_merged_LOD%d" % lod
	var order: Array = groups.keys()
	order.sort_custom(func(a: String, b: String) -> bool: return _material_rank(a) < _material_rank(b))
	for path: String in order:
		var group: Dictionary = groups[path] as Dictionary
		out.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, group["arrays"] as Array)
		out.surface_set_material(out.get_surface_count() - 1, group["material"] as Material)
	_merged[key] = out
	return out


## True when two skins bind the same bones with the same bind poses.
static func same_binds(a: Skin, b: Skin) -> bool:
	if a == null or b == null or a.get_bind_count() != b.get_bind_count():
		return false
	for i: int in a.get_bind_count():
		if a.get_bind_name(i) != b.get_bind_name(i) or a.get_bind_bone(i) != b.get_bind_bone(i) \
				or not a.get_bind_pose(i).is_equal_approx(b.get_bind_pose(i)):
			return false
	return true


static func _material_rank(path: String) -> int:
	for i: int in MATERIAL_ORDER.size():
		if path.ends_with("mat_%s.tres" % MATERIAL_ORDER[i]):
			return i
	return MATERIAL_ORDER.size()


static func _empty_arrays() -> Array:
	var arrays: Array = []
	arrays.resize(Mesh.ARRAY_MAX)
	arrays[Mesh.ARRAY_VERTEX] = PackedVector3Array()
	arrays[Mesh.ARRAY_NORMAL] = PackedVector3Array()
	arrays[Mesh.ARRAY_TEX_UV] = PackedVector2Array()
	arrays[Mesh.ARRAY_BONES] = PackedInt32Array()
	arrays[Mesh.ARRAY_WEIGHTS] = PackedFloat32Array()
	arrays[Mesh.ARRAY_INDEX] = PackedInt32Array()
	return arrays


## Appends one surface (vertices, normals, UV, 4 bone weights, indices) to `into`.
## Packed arrays are values in GDScript: each one is read, extended and stored back.
static func _append(into: Array, src: Array) -> void:
	var out_verts: PackedVector3Array = into[Mesh.ARRAY_VERTEX] as PackedVector3Array
	var base: int = out_verts.size()
	var verts: PackedVector3Array = src[Mesh.ARRAY_VERTEX] as PackedVector3Array
	var count: int = verts.size()
	out_verts.append_array(verts)
	into[Mesh.ARRAY_VERTEX] = out_verts
	var normals: PackedVector3Array = src[Mesh.ARRAY_NORMAL] as PackedVector3Array if src[Mesh.ARRAY_NORMAL] != null \
			else PackedVector3Array()
	normals.resize(count)
	var out_normals: PackedVector3Array = into[Mesh.ARRAY_NORMAL] as PackedVector3Array
	out_normals.append_array(normals)
	into[Mesh.ARRAY_NORMAL] = out_normals
	var uv: PackedVector2Array = src[Mesh.ARRAY_TEX_UV] as PackedVector2Array if src[Mesh.ARRAY_TEX_UV] != null \
			else PackedVector2Array()
	uv.resize(count)
	var out_uv: PackedVector2Array = into[Mesh.ARRAY_TEX_UV] as PackedVector2Array
	out_uv.append_array(uv)
	into[Mesh.ARRAY_TEX_UV] = out_uv
	var bones: PackedInt32Array = src[Mesh.ARRAY_BONES] as PackedInt32Array if src[Mesh.ARRAY_BONES] != null \
			else PackedInt32Array()
	var weights: PackedFloat32Array = src[Mesh.ARRAY_WEIGHTS] as PackedFloat32Array if src[Mesh.ARRAY_WEIGHTS] != null \
			else PackedFloat32Array()
	bones.resize(count * 4)
	weights.resize(count * 4)
	var out_bones: PackedInt32Array = into[Mesh.ARRAY_BONES] as PackedInt32Array
	out_bones.append_array(bones)
	into[Mesh.ARRAY_BONES] = out_bones
	var out_weights: PackedFloat32Array = into[Mesh.ARRAY_WEIGHTS] as PackedFloat32Array
	out_weights.append_array(weights)
	into[Mesh.ARRAY_WEIGHTS] = out_weights
	var src_index: PackedInt32Array = src[Mesh.ARRAY_INDEX] as PackedInt32Array if src[Mesh.ARRAY_INDEX] != null \
			else PackedInt32Array()
	if src_index.is_empty():
		src_index.resize(count)
		for i: int in count:
			src_index[i] = i
	var index: PackedInt32Array = into[Mesh.ARRAY_INDEX] as PackedInt32Array
	var start: int = index.size()
	index.resize(start + src_index.size())
	for i: int in src_index.size():
		index[start + i] = src_index[i] + base
	into[Mesh.ARRAY_INDEX] = index


## Drops the caches (tests that change `enabled` / `unavailable` keep working without them).
static func clear_cache() -> void:
	_parts.clear()
	_clips.clear()
	_merged.clear()
	_rest = []
	_clip_rest = []
	_rig_clips.clear()
