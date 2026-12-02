@tool
extends EditorScenePostImport
## Import step of the textured clip set `assets/models/chr/textured/anim_kid_a.glb` (F138 T029; CHARACTER_SYSTEM §4.2):
## glTF has no loop flag and Godot keeps no animation `extras`, so this script reads the `extras` of every animation
## from the `.glb` JSON chunk (data only, no code of the asset runs) and stores them on the imported Animation:
## `loop` → loop_mode, `face` → meta "face" (expression timeline "t expression|…"), `ground_speed` → meta
## "ground_speed" (m/s at time scale 1). Editor-only (tools/* never ships); the imported scene keeps the values.

const GLB_MAGIC: int = 0x46546C67
const CHUNK_JSON: int = 0x4E4F534A


func _post_import(scene: Node) -> Object:
	var extras: Dictionary = read_animation_extras(get_source_file())
	var player: AnimationPlayer = scene.find_child("AnimationPlayer", true, false) as AnimationPlayer
	if player == null:
		return scene
	for clip: StringName in player.get_animation_list():
		var anim: Animation = player.get_animation(clip)
		keep_rig_tracks(anim)
		var e: Dictionary = extras.get(String(clip), {}) as Dictionary
		anim.loop_mode = Animation.LOOP_LINEAR if int(e.get("loop", 0)) == 1 else Animation.LOOP_NONE
		anim.set_meta(&"face", String(e.get("face", "")))
		if e.has("ground_speed"):
			anim.set_meta(&"ground_speed", float(e["ground_speed"]))
	return scene


## Keeps the track set of every clip of the kit (CHARACTER_SYSTEM §4.2, F138-AC-16): rotation of the 8 bones, position
## and scale of `root`, scale of `chest` — even when constant in a clip (blend never falls back to the rest pose); the
## exporter's constant translation / scale of the other bones (their rest) are dropped so the rig rest stays in charge.
static func keep_rig_tracks(anim: Animation) -> void:
	for t: int in range(anim.get_track_count() - 1, -1, -1):
		var bone: String = String(anim.track_get_path(t).get_concatenated_subnames())
		var type: Animation.TrackType = anim.track_get_type(t)
		var keep: bool = type == Animation.TYPE_ROTATION_3D \
				or (type == Animation.TYPE_POSITION_3D and bone == "root") \
				or (type == Animation.TYPE_SCALE_3D and (bone == "root" or bone == "chest"))
		if not keep:
			anim.remove_track(t)


## animation name → extras of a binary glTF (empty when the file is not a valid GLB).
static func read_animation_extras(path: String) -> Dictionary:
	var file: FileAccess = FileAccess.open(path, FileAccess.READ)
	if file == null or file.get_length() < 20 or file.get_32() != GLB_MAGIC:
		return {}
	file.get_32()  # version
	file.get_32()  # total length
	var length: int = file.get_32()
	if file.get_32() != CHUNK_JSON:
		return {}
	var json: Variant = JSON.parse_string(file.get_buffer(length).get_string_from_utf8())
	if not json is Dictionary:
		return {}
	var out: Dictionary = {}
	for raw: Variant in (json as Dictionary).get("animations", []) as Array:
		if raw is Dictionary and (raw as Dictionary).get("extras") is Dictionary:
			out[String((raw as Dictionary).get("name", ""))] = (raw as Dictionary)["extras"]
	return out
