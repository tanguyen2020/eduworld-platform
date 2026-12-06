class_name PhysicsLayers
extends RefCounted
## 3D physics layers of the world (F148; WORLD_RENDERING §2 "Lớp vật lý", names in project.godot `[layer_names]`):
## layer 1 `world` blocks the movement (ground, buildings, boundary walls, boards); layer 2 `camera_block` holds only the
## visible geometry the third-person camera stops at (CHARACTER_SYSTEM §3) — the invisible boundary walls (`Bounds`), the
## player body, remote players and NPCs are never on it. Checked by tools/lint_physics_layers.gd and the scene test
## tests/scene/world/test_camera_block.gd.

const WORLD: int = 1
const CAMERA_BLOCK: int = 2
## Bit values of the layers (`collision_layer` / `collision_mask`).
const WORLD_BIT: int = 1 << (WORLD - 1)
const CAMERA_BLOCK_BIT: int = 1 << (CAMERA_BLOCK - 1)
## Visible geometry: blocks the movement and the camera.
const VISIBLE_GEOMETRY: int = WORLD_BIT | CAMERA_BLOCK_BIT


## Puts every StaticBody3D under `root` on `camera_block` too — the bodies an imported model makes from its `-colonly`
## meshes (PlaygroundRoot), which no scene text sets. Returns how many bodies were changed.
static func mark_visible_geometry(root: Node) -> int:
	var changed: int = 0
	for node: Node in root.find_children("*", "StaticBody3D", true, false):
		var body: StaticBody3D = node as StaticBody3D
		if body.collision_layer & VISIBLE_GEOMETRY != VISIBLE_GEOMETRY:
			body.collision_layer |= VISIBLE_GEOMETRY
			changed += 1
	return changed
