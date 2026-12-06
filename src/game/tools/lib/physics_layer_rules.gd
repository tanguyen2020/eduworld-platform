extends RefCounted
## Physics layer rules (F148-AC-04; CHARACTER_SYSTEM §3, WORLD_RENDERING §2 "Lớp vật lý"): layer 1 `world` blocks the
## movement, layer 2 `camera_block` holds only the visible geometry the third-person camera stops at. Text checks of
## `project.godot`, `Player.tscn` and every zone scene under `scenes/world/zones/`:
## - `project.godot` names 3D physics layer 1 `world` and layer 2 `camera_block`;
## - the SpringArm3D of the player masks `camera_block` only (`collision_mask = 2`; absent = the default layer 1);
## - in a zone scene the body `Bounds` (the invisible boundary walls) is on `world` and off `camera_block`, every other
##   StaticBody3D is on both layers, and a boundary shape (`Boundary*Collision`, Hub `Hedge*Collision`) sits under
##   `Bounds` only.
## Bodies created at import (`-colonly` meshes) are not in the text: the scene test `test_camera_block.gd` checks the
## loaded zones.

const ToolFiles := preload("res://tools/lib/tool_files.gd")

## Layer numbers and bits from the one client source (scripts/world/physics_layers.gd).
const Layers := preload("res://scripts/world/physics_layers.gd")
const LAYER_WORLD: int = Layers.WORLD
const LAYER_CAMERA_BLOCK: int = Layers.CAMERA_BLOCK
const WORLD_BIT: int = Layers.WORLD_BIT
const CAMERA_BLOCK_BIT: int = Layers.CAMERA_BLOCK_BIT
const LAYER_NAMES: Dictionary = {LAYER_WORLD: "world", LAYER_CAMERA_BLOCK: "camera_block"}
const BOUNDS_NODE: String = "Bounds"
const BOUNDARY_SHAPE: String = "^(Boundary|Hedge)\\w*Collision$"
const PROJECT_FILE: String = "res://project.godot"
const PLAYER_SCENE: String = "res://scenes/character/Player.tscn"
const ZONES_DIR: String = "res://scenes/world/zones"
## Godot's default `collision_layer` / `collision_mask` of a CollisionObject3D / SpringArm3D.
const DEFAULT_LAYER: int = 1


static func check_project(path: String, text: String) -> PackedStringArray:
	var out: PackedStringArray = []
	var section: String = ""
	var found: Dictionary = {}
	var lines: PackedStringArray = text.split("\n")
	for i: int in lines.size():
		var line: String = lines[i].strip_edges()
		if line.begins_with("[") and line.ends_with("]"):
			section = line
			continue
		if section != "[layer_names]":
			continue
		for layer: int in LAYER_NAMES:
			var key: String = "3d_physics/layer_%d=" % layer
			if line.begins_with(key):
				found[layer] = [line.trim_prefix(key).trim_prefix("\"").trim_suffix("\""), i + 1]
	for layer: int in LAYER_NAMES:
		var wanted: String = String(LAYER_NAMES[layer])
		if not found.has(layer):
			out.append("%s:1 [layer_names] 3d_physics/layer_%d must be \"%s\"" % [path, layer, wanted])
		elif String((found[layer] as Array)[0]) != wanted:
			out.append("%s:%d 3d_physics/layer_%d is \"%s\", must be \"%s\"" % [path, int((found[layer] as Array)[1]),
					layer, (found[layer] as Array)[0], wanted])
	return out


static func check_player(path: String, text: String) -> PackedStringArray:
	var out: PackedStringArray = []
	var arms: int = 0
	for node: Dictionary in nodes(text):
		if String(node["type"]) != "SpringArm3D":
			continue
		arms += 1
		var mask: int = _int_prop(node, "collision_mask", DEFAULT_LAYER)
		if mask != CAMERA_BLOCK_BIT:
			out.append("%s:%d SpringArm3D %s collision_mask is %d, must be %d (camera_block only)" % [path,
					int(node["line"]), node["path"], mask, CAMERA_BLOCK_BIT])
	if arms == 0:
		out.append("%s:1 no SpringArm3D (the camera rig must mask camera_block)" % path)
	return out


static func check_zone(path: String, text: String) -> PackedStringArray:
	var out: PackedStringArray = []
	var boundary: RegEx = RegEx.create_from_string(BOUNDARY_SHAPE)
	for node: Dictionary in nodes(text):
		var node_path: String = String(node["path"])
		var line: int = int(node["line"])
		if String(node["type"]) == "StaticBody3D":
			var layer: int = _int_prop(node, "collision_layer", DEFAULT_LAYER)
			if String(node["name"]) == BOUNDS_NODE:
				if layer & CAMERA_BLOCK_BIT != 0 or layer & WORLD_BIT == 0:
					out.append("%s:%d %s collision_layer is %d, must be world only (%d): boundary walls are invisible to the camera" % [
							path, line, node_path, layer, WORLD_BIT])
			elif layer & (WORLD_BIT | CAMERA_BLOCK_BIT) != (WORLD_BIT | CAMERA_BLOCK_BIT):
				out.append("%s:%d StaticBody3D %s collision_layer is %d, must include world and camera_block (%d)" % [
						path, line, node_path, layer, WORLD_BIT | CAMERA_BLOCK_BIT])
		elif String(node["type"]) == "CollisionShape3D" and boundary.search(String(node["name"])) != null \
				and String(node["parent"]) != BOUNDS_NODE:
			out.append("%s:%d boundary shape %s must be under %s (not under %s)" % [path, line, node_path, BOUNDS_NODE,
					node["parent"]])
	return out


## Every `[node]` of a scene text: name, type, parent, path, line and its `key = value` properties.
static func nodes(text: String) -> Array[Dictionary]:
	var out: Array[Dictionary] = []
	var header: RegEx = RegEx.create_from_string("^\\[node name=\"([^\"]+)\"(?: type=\"([^\"]+)\")?(?: parent=\"([^\"]*)\")?")
	var current: Dictionary = {}
	var lines: PackedStringArray = text.split("\n")
	for i: int in lines.size():
		var line: String = lines[i]
		if line.begins_with("["):
			current = {}
			var m: RegExMatch = header.search(line)
			if m == null:
				continue
			var parent: String = m.get_string(3)
			var has_parent: bool = line.contains(" parent=\"")
			var node_path: String = m.get_string(1) if not has_parent or parent == "." else parent + "/" + m.get_string(1)
			current = {"name": m.get_string(1), "type": m.get_string(2), "parent": parent, "path": node_path,
				"line": i + 1, "props": {}}
			out.append(current)
		elif not current.is_empty() and line.contains(" = "):
			(current["props"] as Dictionary)[line.get_slice(" = ", 0).strip_edges()] = line.split(" = ", true, 1)[1].strip_edges()
	return out


static func _int_prop(node: Dictionary, key: String, fallback: int) -> int:
	var props: Dictionary = node["props"] as Dictionary
	return String(props[key]).to_int() if props.has(key) else fallback


## Runs every rule on the project files; returns `[violations: PackedStringArray, files checked: int]`.
static func check_all() -> Array:
	var violations: PackedStringArray = []
	violations.append_array(check_project(PROJECT_FILE, ToolFiles.read_text(PROJECT_FILE)))
	violations.append_array(check_player(PLAYER_SCENE, ToolFiles.read_text(PLAYER_SCENE)))
	var checked: int = 2
	for path: String in ToolFiles.list_files(ZONES_DIR, PackedStringArray(["tscn"])):
		checked += 1
		violations.append_array(check_zone(path, ToolFiles.read_text(path)))
	return [violations, checked]
