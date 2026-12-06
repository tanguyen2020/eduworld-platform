extends GdUnitTestSuite
## F148-AC-04 (CHARACTER_SYSTEM §3, WORLD_RENDERING §2): the physics layer lint (`tools/lint_physics_layers.gd`, rules
## in `tools/lib/physics_layer_rules.gd`) names layer 1 `world` and layer 2 `camera_block`, keeps the SpringArm3D of the
## player on `camera_block` only, keeps the zone boundary walls (invisible to the camera) in the `Bounds` body off
## `camera_block` and every other static body of a zone on it — and accepts the project as it is.

const Rules := preload("res://tools/lib/physics_layer_rules.gd")

const PROJECT_OK: String = "[application]\n\nconfig/name=\"EduWorld\"\n\n[layer_names]\n\n3d_physics/layer_1=\"world\"\n3d_physics/layer_2=\"camera_block\"\n\n[rendering]\n"
const PLAYER_OK: String = "[gd_scene format=3]\n\n[node name=\"Player\" type=\"CharacterBody3D\"]\n\n[node name=\"CameraRig\" type=\"Node3D\" parent=\".\"]\n\n[node name=\"SpringArm3D\" type=\"SpringArm3D\" parent=\"CameraRig\"]\ncollision_mask = 2\n\n[node name=\"Camera3D\" type=\"Camera3D\" parent=\"CameraRig/SpringArm3D\"]\n"
const ZONE_OK: String = """[gd_scene format=3]

[node name="Zone" type="Node3D"]

[node name="Terrain" type="StaticBody3D" parent="."]
collision_layer = 3

[node name="Collision" type="CollisionShape3D" parent="Terrain"]

[node name="Static" type="StaticBody3D" parent="."]
collision_layer = 3

[node name="HallCollision" type="CollisionShape3D" parent="Static"]

[node name="Bounds" type="StaticBody3D" parent="."]

[node name="BoundarySouthCollision" type="CollisionShape3D" parent="Bounds"]

[node name="HedgeNorthCollision" type="CollisionShape3D" parent="Bounds"]

[node name="Board" type="StaticBody3D" parent="Interactables/ExamBoard"]
collision_layer = 3
"""
const ZONE_PATH: String = "res://scenes/world/zones/x/Zone.tscn"


func test_correct_samples_have_no_violation() -> void:
	assert_array(Rules.check_project("res://project.godot", PROJECT_OK)).is_empty()
	assert_array(Rules.check_player("res://scenes/character/Player.tscn", PLAYER_OK)).is_empty()
	assert_array(Rules.check_zone(ZONE_PATH, ZONE_OK)).is_empty()


func test_project_without_or_with_wrong_layer_names_fails() -> void:
	var missing: PackedStringArray = Rules.check_project("res://project.godot", "[application]\n\nconfig/name=\"EduWorld\"\n")
	assert_int(missing.size()).is_equal(2)
	assert_str(missing[0]).contains("res://project.godot")
	var wrong: PackedStringArray = Rules.check_project("res://project.godot",
			PROJECT_OK.replace("layer_2=\"camera_block\"", "layer_2=\"camera\""))
	assert_int(wrong.size()).is_equal(1)
	assert_str(wrong[0]).contains("camera_block")


func test_spring_arm_with_default_or_other_mask_fails() -> void:
	var default_mask: PackedStringArray = Rules.check_player("res://scenes/character/Player.tscn",
			PLAYER_OK.replace("collision_mask = 2\n", ""))
	assert_int(default_mask.size()).is_equal(1)
	assert_str(default_mask[0]).contains("SpringArm3D")
	assert_int(Rules.check_player("res://scenes/character/Player.tscn", PLAYER_OK.replace("collision_mask = 2", "collision_mask = 3")).size()).is_equal(1)
	assert_int(Rules.check_player("res://scenes/character/Player.tscn", "[gd_scene format=3]\n\n[node name=\"Player\" type=\"CharacterBody3D\"]\n").size()).is_equal(1)


func test_bounds_on_camera_block_fails() -> void:
	var text: String = ZONE_OK.replace("[node name=\"Bounds\" type=\"StaticBody3D\" parent=\".\"]\n",
			"[node name=\"Bounds\" type=\"StaticBody3D\" parent=\".\"]\ncollision_layer = 3\n")
	var v: PackedStringArray = Rules.check_zone(ZONE_PATH, text)
	assert_int(v.size()).is_equal(1)
	assert_str(v[0]).contains("Bounds").contains(ZONE_PATH)


func test_static_body_off_camera_block_fails() -> void:
	# Default layer (1) on Terrain, and a body on camera_block only (off `world`, the player would walk through it).
	var text: String = ZONE_OK.replace("[node name=\"Terrain\" type=\"StaticBody3D\" parent=\".\"]\ncollision_layer = 3\n",
			"[node name=\"Terrain\" type=\"StaticBody3D\" parent=\".\"]\n").replace(
			"[node name=\"Board\" type=\"StaticBody3D\" parent=\"Interactables/ExamBoard\"]\ncollision_layer = 3",
			"[node name=\"Board\" type=\"StaticBody3D\" parent=\"Interactables/ExamBoard\"]\ncollision_layer = 2")
	var v: PackedStringArray = Rules.check_zone(ZONE_PATH, text)
	assert_int(v.size()).is_equal(2)
	assert_str(v[0]).contains("Terrain")
	assert_str(v[1]).contains("Interactables/ExamBoard/Board")


func test_boundary_shape_outside_bounds_fails() -> void:
	var text: String = ZONE_OK.replace("[node name=\"BoundarySouthCollision\" type=\"CollisionShape3D\" parent=\"Bounds\"]",
			"[node name=\"BoundarySouthCollision\" type=\"CollisionShape3D\" parent=\"Static\"]").replace(
			"[node name=\"HedgeNorthCollision\" type=\"CollisionShape3D\" parent=\"Bounds\"]",
			"[node name=\"HedgeNorthCollision\" type=\"CollisionShape3D\" parent=\"Terrain\"]")
	var v: PackedStringArray = Rules.check_zone(ZONE_PATH, text)
	assert_int(v.size()).is_equal(2)
	assert_str(v[0]).contains("BoundarySouthCollision")
	assert_str(v[1]).contains("HedgeNorthCollision")


func test_violation_names_the_line() -> void:
	var v: PackedStringArray = Rules.check_zone(ZONE_PATH, ZONE_OK.replace("parent=\"Bounds\"]\n\n[node name=\"HedgeNorth",
			"parent=\"Static\"]\n\n[node name=\"HedgeNorth"))
	assert_int(v.size()).is_equal(1)
	assert_str(v[0]).starts_with(ZONE_PATH + ":")


func test_project_scenes_have_no_violation() -> void:
	var result: Array = Rules.check_all()
	var violations: PackedStringArray = result[0] as PackedStringArray
	assert_int(int(result[1])).override_failure_message("project + player + 13 zone scenes").is_greater_equal(15)
	assert_array(violations).override_failure_message("\n".join(violations)).is_empty()
