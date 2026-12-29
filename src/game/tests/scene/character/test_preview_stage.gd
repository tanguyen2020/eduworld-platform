extends GdUnitTestSuite
## Owner 2026-12-29 "nhân vật phải có animation và model 3D" (CHARACTER_SYSTEM §4.3): every avatar preview shows the whole
## character, feet included (the camera looked up and cut the legs off, so no movement below the waist could be seen),
## and is lit from above and in front (the light pointed up, shading the forehead instead of the chin).

const PREVIEWS: PackedStringArray = ["res://scenes/character/AvatarPreview3D.tscn", "res://scenes/character/CharacterCreation.tscn",
	"res://scenes/character/CustomizationStudio.tscn"]
## Top of the tallest hat on a kid (m).
const TOP: float = 1.36


func test_whole_character_is_framed_and_lit_from_above() -> void:
	for path: String in PREVIEWS:
		var state: SceneState = (load(path) as PackedScene).get_state()
		var found: int = 0
		for i: int in state.get_node_count():
			var props: Dictionary = {}
			for p: int in state.get_node_property_count(i):
				props[state.get_node_property_name(i, p)] = state.get_node_property_value(i, p)
			if state.get_node_type(i) == &"Camera3D":
				found += 1
				var cam: Transform3D = props[&"transform"] as Transform3D
				var half: float = deg_to_rad(float(props[&"fov"])) * 0.5
				for y: float in [0.0, TOP]:
					var p: Vector3 = cam.affine_inverse() * Vector3(0, y, 0)
					assert_float(absf(atan2(p.y, -p.z))).override_failure_message("%s cuts y = %.2f" % [path, y]).is_less(half)
			elif state.get_node_type(i) == &"DirectionalLight3D":
				found += 1
				var ray: Vector3 = -(props[&"transform"] as Transform3D).basis.z
				assert_float(ray.y).override_failure_message("%s lit from below" % path).is_less(-0.3)
				assert_float(ray.z).override_failure_message("%s lit from behind" % path).is_less(-0.3)
		assert_int(found).is_equal(2)
