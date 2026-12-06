extends SceneTree
## CLI: `godot --headless --path src/game -s res://tools/lint_physics_layers.gd` (F148-AC-04). Physics layers `world` /
## `camera_block` of project.godot, the player's SpringArm3D and every zone scene (rules: tools/lib/physics_layer_rules.gd).
## Exit 1 on violations. Not the architecture layer lint (`lint_layers.gd`, R1 / G-4).

const ToolFiles := preload("res://tools/lib/tool_files.gd")
const PhysicsLayerRules := preload("res://tools/lib/physics_layer_rules.gd")


func _initialize() -> void:
	var result: Array = PhysicsLayerRules.check_all()
	quit(ToolFiles.report("lint_physics_layers", result[0] as PackedStringArray, int(result[1])))
