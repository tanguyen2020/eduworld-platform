class_name AvatarBuilder
extends Node3D
## Assembles an avatar from an `AvatarConfig` (CHARACTER_SYSTEM §5.2; F070-AC-06, F070-AC-18) — shared by the local
## Player, S02 Character Creation, the Wardrobe (CustomizationStudio), RemotePlayer and the profile card (F092/F095).
## Display only and synchronous: no network, no ownership rule (the server decides), so every change of choice redraws
## the preview locally.
## - body type → proportions (`resources/avatar/<code>.tres`), skin tone / hair colour → avatar palette tokens
##   (`ItemVisual.appearance_color`, T041);
## - hair, outfit, accessories (head/face/back/hand) → visual of `resources/items/<item_id>.tres` on its slot;
## - an equipped item without a visual on this client (cosmetic bundle not loaded) → the default item of the same slot
##   from the catalog, `visual_fallback_used` is emitted for the background bundle loader (F070-AC-18); unknown
##   appearance codes keep the neutral look. Never crashes on bad data.
## Textured kit (F138, ADR-0107; CHARACTER_SYSTEM §4.2): when `TexturedKit.avatar_ready()` the rig takes the textured
## rest pose, the body and every slot whose `ItemVisual.textured_model` is usable are merged per LOD into one skinned
## mesh of ≤ 3 surfaces on the shared `chr_skin` / `chr_hair` / `chr_cloth` presets (skin tone / hair colour are
## per-instance parameters: 40 avatars, 3 materials — PERFORMANCE_BUDGET §8), the expression face is a skinned decal
## without outline; three manual LODs by distance (`CharacterDefaults.LOD_DISTANCES`). A slot without its textured
## model draws the F068 code mesh of the same item (fallback, no signal); without the textured body every slot is F068.
## Ink outline (F138-4, PERFORMANCE_BUDGET §5/§7): the textured LOD1 / LOD2 and the face decal draw without the outline
## pass (`TexturedKit.without_outline`); the F068 code avatar drops the outline pass of its own materials with
## `set_outline(false)` — RemotePlayerSync does it past the first `chr_lod_distances` distance — so a distant avatar
## costs one draw call per part instead of two.
## F068 code art (ADR-0102, ADR-0103 "chibi anime cartoon 3D"): a baked chibi body skinned to the `kid_base` rig
## (KidSkeleton), a separate face mesh per expression (`set_expression`, with a blink of the neutral face), baked
## hair/accessories on BoneAttachment3D slot anchors and skinned outfits, drawn with the shared cel presets
## (`Art3dTokens.MATERIAL_PATHS`: `toon_skinned` for skinned meshes, `toon` otherwise).

signal avatar_built(config: AvatarConfigModel)
signal visual_fallback_used(item_id: String, slot: String)
signal expression_changed(expression: String)

const ITEM_SLOTS: PackedStringArray = ["hair", "outfit", "head", "face", "back", "hand"]
const ANCHOR_PATHS: Dictionary = {
	"hair": "Bob/Skeleton3D/HeadAttach/Hair", "outfit": "Bob/Skeleton3D/Outfit", "head": "Bob/Skeleton3D/HeadAttach/Head",
	"face": "Bob/Skeleton3D/HeadAttach/Face", "back": "Bob/Skeleton3D/ChestAttach/Back",
	"hand": "Bob/Skeleton3D/HandAttach/Hand",
}
## Blink of the neutral face (display only, CONFIG_DEFAULTS `avatar_blink`): every BLINK_EVERY s for BLINK_TIME s.
const BLINK_EVERY: float = CharacterDefaults.BLINK_EVERY
const BLINK_TIME: float = CharacterDefaults.BLINK_TIME
## Seconds the mouth stays open, then closed, while speaking (about four syllables a second).
const MOUTH_TIME: float = 0.13
## Instance parameters of the textured presets (toon_textured*.gdshader).
const PARAM_SKIN: StringName = &"skin_tint"
const PARAM_HAIR: StringName = &"hair_tint"
const PARAM_OUTLINE: StringName = &"outline_scale"
const PARAM_DECAL_LIFT: StringName = &"decal_lift"
## Extra lift of the textured face decal above the head (m): the decal is built 2.5 mm above the head of its own
## LOD; the smoothed LOD0 head and depth precision at a distance need a little more.
const FACE_DECAL_LIFT: float = 0.004
## Shadow body of a zone character (ShadowBody; PERFORMANCE_BUDGET §5 "Bóng"): node name under the skeleton and the meta
## that keeps a part's own casting setting while the body casts for it.
const SHADOW_BODY_NAME: String = "ShadowBody"
const META_SHADOW_CAST: StringName = &"shadow_body_cast"
## F148: render layers of a mesh that casts no shadow while the local camera hides the avatar (`set_camera_hidden`).
const META_CAMERA_LAYERS: StringName = &"camera_hidden_layers"

## Face meshes loaded on this client (display data), by expression.
static var _faces: Dictionary = {}

@export var body_mesh: MeshInstance3D = null
## Legacy greybox head (separate skin mesh); the F067 body has the head in `body_mesh`.
@export var head_mesh: MeshInstance3D = null
@export var proportions: Node3D = null
## Expression face (F068): its mesh is swapped by `set_expression`.
@export var face_mesh: MeshInstance3D = null
## `kid_base` skeleton that skinned item meshes (outfits) bind to.
@export var skeleton: Skeleton3D = null
## False keeps the F068 code look even where the textured kit is usable (NPC rigs: F138 hybrid, AC-28).
@export var allow_textured: bool = true
## F138-4: draws the F068 code parts as one merged skinned mesh (CodeAvatarMerge) — remote players (RemotePlayer.tscn).
@export var merge_code_parts: bool = false

## The config last applied, exactly as given (fallbacks are display only).
var config: AvatarConfigModel = null
## slot → item code actually drawn (after fallback); a slot without an item is absent.
var shown: Dictionary = {}
## Equipped item codes that had no visual on this client during the last apply.
var missing: PackedStringArray = []
## F138: true when the avatar is drawn with the textured kit (body + faces present and usable).
var textured: bool = false
## F138: slot → textured kit file drawn for it (absent = code mesh or empty slot).
var textured_shown: Dictionary = {}
## F138-4: true while the F068 parts draw their ink outline pass.
var outline: bool = true
var _skin_material: ShaderMaterial = toon_material(true)
## Materials created for this avatar only (skin + code parts): the ones `set_outline` may change.
var _own_materials: Array[Material] = []
## Expression shown (KidSkeleton.EXPRESSIONS); the blink frame is not an expression.
var expression: String = KidSkeleton.DEFAULT_EXPRESSION
var blinking: bool = false
var _blink_held: bool = false
var _blink_clock: float = 0.0
## True while the character speaks: the mouth opens and closes every MOUTH_TIME (CHARACTER_SYSTEM §4.3).
var speaking: bool = false
var _mouth_open: bool = false
var _skin_color: Color = ItemVisual.UNKNOWN_APPEARANCE_COLOR
var _hair_color: Color = ItemVisual.UNKNOWN_APPEARANCE_COLOR
var _mode_ready: bool = false
var _lods: Array[MeshInstance3D] = []
var _face_lods: Array[MeshInstance3D] = []
var _face_file: String = ""
var _far_cutoff: float = 0.0
var _merged: MeshInstance3D = null
## True while the sun shadow of this avatar comes from its ShadowBody (`set_shadow_body`) instead of its meshes.
var shadow_body: bool = false
var _shadow_body: MeshInstance3D = null
## F148: true while the local player's camera hides this avatar (`set_camera_hidden`).
var camera_hidden: bool = false


func _ready() -> void:
	_ensure_mode()
	set_process(face_mesh != null or textured)


func _process(delta: float) -> void:
	advance_blink(delta)


## F068: shows facial expression `value` (KidSkeleton.EXPRESSIONS). False (unchanged) for an unknown value.
func set_expression(value: String) -> bool:
	if not value in KidSkeleton.EXPRESSIONS:
		return false
	var changed: bool = value != expression or _blink_held
	expression = value
	blinking = false
	_blink_held = false
	_blink_clock = 0.0
	_show_face(value)
	if changed:
		expression_changed.emit(value)
	return true


## F138: shows the blink frame (eyes closed) until the next `set_expression` — the "blink" events of a clip's face
## timeline (`sad_gentle`: "Ôi…"), not the automatic blink of the neutral face.
func hold_blink() -> void:
	blinking = true
	_blink_held = true
	_show_face(KidSkeleton.BLINK)


## Starts or stops the talking mouth. The kit face set has no open mouth, so a textured avatar keeps its face.
func set_speaking(on: bool) -> void:
	if on == speaking or textured:
		return
	speaking = on
	_mouth_open = false
	blinking = false
	_blink_clock = 0.0
	_show_face(expression)


## Blink clock of the neutral face (called from `_process`; tests call it directly).
func advance_blink(delta: float) -> void:
	if expression != KidSkeleton.DEFAULT_EXPRESSION or _blink_held:
		return
	_blink_clock += delta
	if speaking:
		if _blink_clock >= MOUTH_TIME:
			_blink_clock = 0.0
			_mouth_open = not _mouth_open
			_show_face(KidSkeleton.TALK if _mouth_open else expression)
		return
	if blinking and _blink_clock >= BLINK_TIME:
		blinking = false
		_blink_clock = 0.0
		_show_face(expression)
	elif not blinking and _blink_clock >= BLINK_EVERY:
		blinking = true
		_blink_clock = 0.0
		_show_face(KidSkeleton.BLINK)


## F138-4: draws (true) or drops (false) the ink outline pass of the F068 code parts of this avatar; kept across
## `apply()`. The textured avatar picks its outline by LOD (LOD0 only), so this changes nothing there.
func set_outline(enabled: bool) -> void:
	if enabled == outline:
		return
	outline = enabled
	_apply_outline()


func _apply_outline() -> void:
	for mat: Material in _own_materials:
		if mat == null:
			continue
		if not mat.has_meta(&"outline_pass"):
			if mat.next_pass == null:
				continue
			mat.set_meta(&"outline_pass", mat.next_pass)
		mat.next_pass = mat.get_meta(&"outline_pass") as Material if outline else null


## F138: the textured face file shown ("" on the code avatar).
func face_file() -> String:
	return _face_file


func _show_face(value: String) -> void:
	if textured:
		_show_textured_face(value)
		return
	if face_mesh == null:
		return
	if not _faces.has(value):
		var path: String = KidSkeleton.face_path(value)
		_faces[value] = load(path) as Mesh if ResourceLoader.exists(path) else null
	if _faces[value] != null:
		face_mesh.mesh = _faces[value] as Mesh


func _show_textured_face(value: String) -> void:
	var file: String = TexturedKit.face_file(value)
	var face: TexturedKit.Part = TexturedKit.part(file)
	if face == null or not face.pieces.has("face_" + value):
		return
	var lods: Array = face.pieces["face_" + value] as Array
	for lod: int in _face_lods.size():
		_face_lods[lod].mesh = lods[lod] as Mesh
		_drop_outline(_face_lods[lod])
	_face_file = file
	_apply_textured_colors()


## Redraws the avatar for `new_config` (null clears the items). `catalog` gives the default item of each slot.
func apply(new_config: AvatarConfigModel, catalog: CharacterCatalogModel = null) -> void:
	_ensure_mode()
	config = new_config
	shown.clear()
	missing.clear()
	textured_shown.clear()
	for slot: String in ITEM_SLOTS:
		_clear_anchor(slot)
	if new_config == null:
		_merge_textured()
		_merge_code()
		_apply_shadow_body()
		avatar_built.emit(new_config)
		return
	_apply_body(new_config)
	var defaults: PackedStringArray = catalog.default_item_ids if catalog != null else PackedStringArray()
	_place("hair", new_config.hair_item_id, defaults)
	_place("outfit", new_config.outfit_item_id, defaults)
	for slot: String in AvatarConfigModel.ACCESSORY_SLOTS:
		if new_config.accessories.has(slot):
			_place(slot, String(new_config.accessories[slot]), defaults)
	_merge_textured()
	_merge_code()
	_own_materials = _own_materials.filter(func(m: Material) -> bool: return m == _skin_material or _in_use(m))
	_apply_outline()
	_apply_shadow_body()
	avatar_built.emit(new_config)


func _in_use(mat: Material) -> bool:
	for slot: String in ITEM_SLOTS:
		var anchor: Node3D = slot_anchor(slot)
		if anchor == null:
			continue
		for child: Node in anchor.get_children():
			if not child.is_queued_for_deletion() and child is MeshInstance3D and (child as MeshInstance3D).material_override == mat:
				return true
	return false


func slot_anchor(slot: String) -> Node3D:
	return get_node_or_null(String(ANCHOR_PATHS.get(slot, ""))) as Node3D


func skin_color() -> Color:
	return _skin_color


func hair_color() -> Color:
	return _hair_color


## F138: the merged textured meshes (LOD0, LOD1, LOD2); empty on the code avatar.
func textured_lods() -> Array[MeshInstance3D]:
	return _lods.duplicate()


## F138: the textured expression face (LOD0, LOD1, LOD2); empty on the code avatar.
func face_lods() -> Array[MeshInstance3D]:
	return _face_lods.duplicate()


## F138-4: the merged mesh of the F068 code parts when it is drawn (merge_code_parts), else null.
func merged_mesh() -> MeshInstance3D:
	return _merged if _merged != null and _merged.visible else null


## F138: the far end of LOD2 (m; 0 = no end). RemotePlayer sets the impostor distance so the avatar gives way to its
## impostor (CHARACTER_SYSTEM §4.2, PERFORMANCE_BUDGET §8 "impostor billboard > 30 m").
func set_far_cutoff(distance: float) -> void:
	_far_cutoff = maxf(distance, 0.0)
	for lods: Array[MeshInstance3D] in [_lods, _face_lods]:
		if lods.size() == TexturedKit.LODS:
			lods[TexturedKit.LODS - 1].visibility_range_end = _far_cutoff
	if _shadow_body != null:
		_shadow_body.visibility_range_end = _far_cutoff


## Zone characters at the presets whose `character_shadow` is "body" (QualityPolicy.character_shadow_body; PERFORMANCE_BUDGET
## §5 "Bóng", 2026-12-04 [Confirmed — owner "chốt hết"]): every mesh of the avatar stops casting a sun shadow and one
## low-poly ShadowBody under the skeleton casts it (shadow only); off restores each mesh's own setting. Display only.
func set_shadow_body(on: bool) -> void:
	shadow_body = on
	_apply_shadow_body()


## F148 (CHARACTER_SYSTEM §3, F148-AC-07): the local player's camera is against this avatar (CameraRig) — every mesh
## stops being drawn by the camera but keeps its sun shadow: a mesh that casts one turns shadow-only, a mesh that casts
## none (or whose shadow the ShadowBody casts) leaves every render layer; off restores each mesh exactly. A rebuild
## (`apply`) keeps the state. Display only, this client only (never sent, other players see the avatar as usual).
func set_camera_hidden(on: bool) -> void:
	if camera_hidden == on:
		return
	camera_hidden = on
	_apply_shadow_body()


## F148: bounds of the drawn avatar meshes in this node's space (rest pose; ShadowBody and BlobShadow excluded).
## Needs the avatar in the tree; empty when nothing is drawn.
func visual_bounds() -> AABB:
	var out: AABB = AABB()
	if skeleton == null or not is_inside_tree():
		return out
	var to_local: Transform3D = global_transform.affine_inverse()
	var first: bool = true
	for node: Node in skeleton.find_children("*", "GeometryInstance3D", true, false):
		var g: GeometryInstance3D = node as GeometryInstance3D
		if g == _shadow_body or g.is_queued_for_deletion():
			continue
		var box: AABB = to_local * g.global_transform * g.get_aabb()
		out = box if first else out.merge(box)
		first = false
	return out


## Casting setting and render layers of every avatar mesh from its own setting (kept in META_SHADOW_CAST while changed),
## the ShadowBody (`set_shadow_body`) and the local camera (`set_camera_hidden`).
func _apply_shadow_body() -> void:
	if skeleton == null:
		return
	if shadow_body and _shadow_body == null:
		var mesh: ArrayMesh = ShadowBody.mesh_for(skeleton)
		if mesh != null:
			_shadow_body = MeshInstance3D.new()
			_shadow_body.name = SHADOW_BODY_NAME
			skeleton.add_child(_shadow_body)
			_shadow_body.skeleton = _shadow_body.get_path_to(skeleton)
			_shadow_body.mesh = mesh
			_shadow_body.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY
			_shadow_body.gi_mode = GeometryInstance3D.GI_MODE_DISABLED
			_shadow_body.visibility_range_end = _far_cutoff
	if _shadow_body != null:
		_shadow_body.visible = shadow_body
	var body_casts: bool = shadow_body and _shadow_body != null
	for node: Node in skeleton.find_children("*", "GeometryInstance3D", true, false):
		var g: GeometryInstance3D = node as GeometryInstance3D
		if g == _shadow_body or g.is_queued_for_deletion():
			continue
		var own: GeometryInstance3D.ShadowCastingSetting = g.cast_shadow
		if g.has_meta(META_SHADOW_CAST):
			own = int(g.get_meta(META_SHADOW_CAST)) as GeometryInstance3D.ShadowCastingSetting
		var cast: GeometryInstance3D.ShadowCastingSetting = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF if body_casts else own
		var off_layers: bool = camera_hidden and cast == GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		if camera_hidden and not off_layers:
			cast = GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY
		if body_casts or camera_hidden:
			if not g.has_meta(META_SHADOW_CAST):
				g.set_meta(META_SHADOW_CAST, own)
		elif g.has_meta(META_SHADOW_CAST):
			g.remove_meta(META_SHADOW_CAST)
		g.cast_shadow = cast
		if off_layers and not g.has_meta(META_CAMERA_LAYERS):
			g.set_meta(META_CAMERA_LAYERS, g.layers)
			g.layers = 0
		elif not off_layers and g.has_meta(META_CAMERA_LAYERS):
			g.layers = int(g.get_meta(META_CAMERA_LAYERS))
			g.remove_meta(META_CAMERA_LAYERS)


func _apply_body(c: AvatarConfigModel) -> void:
	var shape: ItemVisual = ItemVisual.load_appearance(c.body_type)
	if proportions != null:
		proportions.scale = shape.body_scale if shape != null else Vector3.ONE
	_skin_color = ItemVisual.appearance_color(c.skin_tone)
	_skin_material.set_shader_parameter(&"albedo", _skin_color)
	_hair_color = ItemVisual.appearance_color(c.hair_color)


## Colour of the `ALBEDO` faces of a character without a student's config (the boss and its phases): a design token.
func set_body_color(color: Color) -> void:
	_skin_color = color
	_skin_material.set_shader_parameter(&"albedo", color)


## Draws `item_id` on `slot`, or the slot's default when the visual is missing / for another slot.
func _place(slot: String, item_id: String, defaults: PackedStringArray) -> void:
	var visual: ItemVisual = ItemVisual.load_item(item_id)
	var drawn: String = item_id
	if visual == null or visual.slot != slot:
		missing.append(item_id)
		drawn = ItemVisual.first_for_slot(slot, defaults, item_id)
		visual = ItemVisual.load_item(drawn) if not drawn.is_empty() else null
		visual_fallback_used.emit(item_id, slot)
	if visual == null:
		return
	if textured and not visual.textured_model.is_empty() and TexturedKit.part(visual.textured_model) != null:
		textured_shown[slot] = visual.textured_model
		shown[slot] = drawn
		return
	var anchor: Node3D = slot_anchor(slot)
	if anchor == null:
		return
	anchor.add_child(_build_part(visual, slot))
	shown[slot] = drawn


func _build_part(visual: ItemVisual, slot: String) -> Node3D:
	if visual.scene != null:
		var instance: Node3D = visual.scene.instantiate() as Node3D
		if instance != null:
			instance.position = visual.offset
			return instance
	var part: MeshInstance3D = MeshInstance3D.new()
	part.name = "Part"
	part.mesh = visual.mesh
	part.position = visual.offset
	var skinned: bool = is_skinned(visual.mesh) and skeleton != null
	if skinned:
		# Outfits bend with the rig: bound to the kid_base skeleton (the anchor sits under it).
		part.skeleton = NodePath("../..")
	var material: ShaderMaterial = null
	if visual.material_override is ShaderMaterial:
		material = (visual.material_override as ShaderMaterial).duplicate() as ShaderMaterial
	else:
		material = toon_material(skinned)
	material.set_shader_parameter(&"albedo", _hair_color if slot == "hair" else visual.display_tint())
	part.material_override = material
	_own_materials.append(material)
	return part


## True when `mesh` carries bone weights (skinned to the kid_base rig).
static func is_skinned(mesh: Mesh) -> bool:
	if mesh == null or mesh.get_surface_count() == 0:
		return false
	return (mesh.surface_get_format(0) & Mesh.ARRAY_FORMAT_BONES) != 0


## A per-avatar copy of the shared toon preset (generated from the tokens): `toon_skinned` (outline along the skinned
## normal) for skinned meshes, `toon` otherwise; the outline pass stays shared.
static func toon_material(skinned: bool = false) -> ShaderMaterial:
	var key: String = "toon_skinned" if skinned else "toon"
	var preset: ShaderMaterial = load(String(Art3dTokens.MATERIAL_PATHS[key])) as ShaderMaterial
	return preset.duplicate() as ShaderMaterial if preset != null else ShaderMaterial.new()


func _clear_anchor(slot: String) -> void:
	var anchor: Node3D = slot_anchor(slot)
	if anchor == null:
		return
	for child: Node in anchor.get_children():
		anchor.remove_child(child)
		child.queue_free()


## Decides once whether this rig draws the textured kit and builds its mesh instances (F138).
func _ensure_mode() -> void:
	if _mode_ready:
		return
	_mode_ready = true
	_own_materials.append(_skin_material)
	if body_mesh != null:
		body_mesh.material_override = _skin_material
	if head_mesh != null:
		head_mesh.material_override = _skin_material
	textured = allow_textured and skeleton != null and TexturedKit.avatar_ready()
	if not textured:
		return
	TexturedKit.apply_rest(skeleton)
	if body_mesh != null:
		body_mesh.visible = false
	if face_mesh != null:
		face_mesh.visible = false
	var skin: Skin = TexturedKit.part(TexturedKit.BODY).skin
	for lod: int in TexturedKit.LODS:
		_lods.append(_skinned_instance("TexturedLOD%d" % lod, lod, skin, 1.0))
		_face_lods.append(_skinned_instance("TexturedFaceLOD%d" % lod, lod, skin, 0.0))
	_merge_textured()
	_show_textured_face(expression)


func _skinned_instance(node_name: String, lod: int, skin: Skin, outline: float) -> MeshInstance3D:
	var mi: MeshInstance3D = MeshInstance3D.new()
	mi.name = node_name
	skeleton.add_child(mi)
	mi.skeleton = mi.get_path_to(skeleton)
	mi.skin = skin
	mi.visibility_range_begin = 0.0 if lod == 0 else CharacterDefaults.LOD_DISTANCES[lod - 1]
	mi.visibility_range_end = CharacterDefaults.LOD_DISTANCES[lod] if lod < TexturedKit.LODS - 1 else _far_cutoff
	mi.set_instance_shader_parameter(PARAM_OUTLINE, outline)
	# The face decal sits 2.5 mm above the head: casting a shadow would stripe the head (shadow acne), as F068 FaceMesh.
	if outline <= 0.0:
		mi.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	return mi


## F138-4: merges the body and every F068 part drawn with the shared toon shader into one skinned mesh and hides the
## parts (they stay in the tree: slots, `shown`, fallbacks are unchanged); a part with its own look (scene, another
## shader, a skinned part moved off the skeleton) keeps its node. Nothing to do on the textured avatar.
func _merge_code() -> void:
	if not merge_code_parts or textured or skeleton == null or body_mesh == null:
		return
	var parts: Array[CodeAvatarMerge.Part] = [CodeAvatarMerge.Part.new(body_mesh.mesh, Transform3D.IDENTITY, -1, 0)]
	var colors: Array[Color] = [_skin_color]
	var drawn: Array[MeshInstance3D] = [body_mesh]
	for slot: String in ITEM_SLOTS:
		var anchor: Node3D = slot_anchor(slot)
		if anchor == null:
			continue
		for child: Node in anchor.get_children():
			var mi: MeshInstance3D = child as MeshInstance3D
			if mi == null or mi.is_queued_for_deletion() or mi.mesh == null:
				continue
			var mat: ShaderMaterial = mi.material_override as ShaderMaterial
			if mat == null or mat.shader != _skin_material.shader:
				continue
			var bone: int = -1
			var xform: Transform3D = Transform3D.IDENTITY
			if is_skinned(mi.mesh):
				if anchor.get_parent() != skeleton or anchor.transform != Transform3D.IDENTITY or mi.transform != Transform3D.IDENTITY:
					continue
			else:
				var attach: BoneAttachment3D = anchor.get_parent() as BoneAttachment3D
				if attach == null or attach.bone_idx < 0:
					continue
				bone = attach.bone_idx
				xform = skeleton.get_bone_global_rest(bone) * anchor.transform * mi.transform
			parts.append(CodeAvatarMerge.Part.new(mi.mesh, xform, bone, parts.size()))
			colors.append(mat.get_shader_parameter(&"albedo") as Color)
			drawn.append(mi)
	var mesh: ArrayMesh = CodeAvatarMerge.merged(parts)
	if mesh == null:
		body_mesh.visible = true
		if _merged != null:
			_merged.visible = false
		return
	if _merged == null:
		_merged = MeshInstance3D.new()
		_merged.name = "MergedBody"
		skeleton.add_child(_merged)
		_merged.skeleton = _merged.get_path_to(skeleton)
	_merged.mesh = mesh
	_merged.material_override = _skin_material
	_skin_material.set_shader_parameter(CodeAvatarMerge.PARAM_PART_ALBEDO, CodeAvatarMerge.albedo_array(colors))
	_merged.visible = true
	for mi: MeshInstance3D in drawn:
		mi.visible = false


## The merged body + textured slots per LOD; the mesh object is kept when the parts did not change (colour-only
## changes touch parameters only).
func _merge_textured() -> void:
	if not textured:
		return
	var files: PackedStringArray = [TexturedKit.BODY]
	for slot: String in ITEM_SLOTS:
		if textured_shown.has(slot):
			files.append(String(textured_shown[slot]))
	# The textured body is head + hands only: without any outfit (no config, or no outfit drawn at all) the base outfit
	# keeps the child dressed instead of a floating head.
	var outfit_anchor: Node3D = slot_anchor("outfit")
	if not textured_shown.has("outfit") and (outfit_anchor == null or outfit_anchor.get_child_count() == 0) \
			and TexturedKit.part(TexturedKit.BASE_OUTFIT) != null:
		files.append(TexturedKit.BASE_OUTFIT)
	for lod: int in _lods.size():
		var mesh: ArrayMesh = TexturedKit.merged(files, lod)
		if _lods[lod].mesh != mesh:
			_lods[lod].mesh = mesh
			if lod > 0:
				_drop_outline(_lods[lod])
	_apply_textured_colors()


## F138-4: LOD1 / LOD2 and the face decal draw the shared materials without their outline pass.
static func _drop_outline(mi: MeshInstance3D) -> void:
	if mi.mesh == null:
		return
	for s: int in mi.mesh.get_surface_count():
		mi.set_surface_override_material(s, TexturedKit.without_outline(mi.mesh.surface_get_material(s)))


## Instance parameters of every textured mesh (re-set after a mesh change so the renderer binds them to its material).
func _apply_textured_colors() -> void:
	for mi: MeshInstance3D in _lods + _face_lods:
		mi.set_instance_shader_parameter(PARAM_SKIN, _skin_color)
		mi.set_instance_shader_parameter(PARAM_HAIR, _hair_color)
		mi.set_instance_shader_parameter(PARAM_OUTLINE, 0.0 if mi in _face_lods else 1.0)
		mi.set_instance_shader_parameter(PARAM_DECAL_LIFT, FACE_DECAL_LIFT if mi in _face_lods else 0.0)
