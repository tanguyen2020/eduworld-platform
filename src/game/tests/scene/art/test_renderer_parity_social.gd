extends GdUnitTestSuite
## F140 T020 — F140-AC-12 (TC-UI-007, TC-UI-020; PERFORMANCE_BUDGET §4, WORLD_RENDERING §7): the Friendship Playground is
## drawn by one cel shader on the zone atlas (`toon_atlas.gdshader`, parameters from the generated presets
## `mat_env_playground_a*`), using only features shared by the Mobile and Compatibility (Web) renderers; the atlas is
## VRAM-compressed with mipmaps; `social_zone` keeps exactly one realtime DirectionalLight3D (bake mode dynamic: the
## LightmapGI keeps the indirect light, the sun its toon bands and the character shadows) and the light fog of its
## environment; the renderer captures of the playground (`tools/capture_zone.gd --area=social_zone --shot=playground`
## on both renderers) are compared with SSIM ≥ PARITY_SSIM.

const Ssim := preload("res://tools/lib/image_ssim.gd")
const SHADER: String = "res://resources/art/shaders/toon_atlas.gdshader"
const FORBIDDEN: PackedStringArray = ["hint_screen_texture", "hint_depth_texture", "hint_normal_roughness_texture",
	"SCREEN_TEXTURE", "DEPTH_TEXTURE", "sdfgi", "BACKLIGHT", "SSS_STRENGTH", "textureLod", "texelFetch"]
const PARITY_SSIM: float = 0.9
const CAPTURES: String = "../../specs/140-playground-3d/screenshots"
const ATLAS: String = "res://assets/models/env/textured/env_playground_a_albedo.png"
const ZONE: String = "res://scenes/world/zones/social_zone/Zone.tscn"


func test_atlas_shader_uses_shared_features_only() -> void:
	var code: String = FileAccess.get_file_as_string(SHADER)
	assert_str(code).is_not_empty()
	for forbidden: String in FORBIDDEN:
		assert_bool(code.contains(forbidden)).override_failure_message("uses %s" % forbidden).is_false()
	assert_bool(RegEx.create_from_string("vec[34]\\(\\s*[0-9.]+\\s*,").search(code) == null).is_true()
	assert_bool(code.contains("shadows_disabled")).override_failure_message("the playground receives the sun shadow").is_false()


func test_presets_share_the_zone_atlas() -> void:
	var kit: ShaderMaterial = load(String(Art3dTokens.MATERIAL_PATHS["env_playground_a"])) as ShaderMaterial
	var flat: ShaderMaterial = load(String(Art3dTokens.MATERIAL_PATHS["env_playground_a_flat"])) as ShaderMaterial
	for material: ShaderMaterial in [kit, flat]:
		assert_str(material.shader.resource_path).is_equal(SHADER)
		assert_str((material.get_shader_parameter(&"atlas") as Texture2D).resource_path).is_equal(ATLAS)
	assert_object(kit.next_pass).is_not_null()
	assert_object(flat.next_pass).is_null()
	var cfg: ConfigFile = ConfigFile.new()
	assert_int(cfg.load(ATLAS + ".import")).is_equal(OK)
	assert_int(int(cfg.get_value("params", "compress/mode"))).is_equal(2)
	assert_bool(bool(cfg.get_value("params", "mipmaps/generate"))).is_true()


func test_glb_imports_map_the_shared_material_and_lightmap_uv2() -> void:
	for dir: String in ["res://assets/models/prop/textured", "res://assets/models/env/textured", "res://assets/models/veg/textured"]:
		for file: String in DirAccess.get_files_at(dir):
			if not file.ends_with(".glb.import"):
				continue
			var cfg: ConfigFile = ConfigFile.new()
			assert_int(cfg.load(dir.path_join(file))).is_equal(OK)
			var subs: Dictionary = cfg.get_value("params", "_subresources", {}) as Dictionary
			var mat: Dictionary = ((subs.get("materials", {}) as Dictionary).get("env_playground_a", {})) as Dictionary
			assert_str(String(mat.get("use_external/path", ""))).override_failure_message(file) \
					.is_equal(String(Art3dTokens.MATERIAL_PATHS["env_playground_a"]))
			var repeated: bool = file.begins_with("veg_") or file.begins_with("env_playground_fence_")
			assert_int(int(cfg.get_value("params", "meshes/light_baking"))).override_failure_message(file).is_equal(1 if repeated else 2)
			assert_float(float(cfg.get_value("params", "meshes/lightmap_texel_size"))).is_equal_approx(0.2, 0.0001)


func test_one_realtime_sun_and_light_fog() -> void:
	var zone: Node = auto_free((load(ZONE) as PackedScene).instantiate()) as Node
	var suns: Array[Node] = zone.find_children("*", "DirectionalLight3D", true, false)
	assert_int(suns.size()).is_equal(1)
	assert_int((suns[0] as DirectionalLight3D).light_bake_mode).is_equal(Light3D.BAKE_DYNAMIC)
	var env: Environment = (zone.get_node("Environment/WorldEnvironment") as WorldEnvironment).environment
	assert_bool(env.fog_enabled).override_failure_message("light fog of the zone environment").is_true()
	var lightmap: LightmapGI = zone.find_child("LightmapGI", true, false) as LightmapGI
	assert_object(lightmap).is_not_null()


func test_mobile_and_compatibility_captures_are_alike() -> void:
	var dir: String = ProjectSettings.globalize_path("res://").path_join(CAPTURES).simplify_path()
	var mobile: Image = Image.load_from_file(dir.path_join("pg_parity-ingame-mobile.png"))
	var compat: Image = Image.load_from_file(dir.path_join("pg_parity-ingame-compatibility.png"))
	assert_object(mobile).override_failure_message("capture missing (pg_parity-ingame-*.png)").is_not_null()
	assert_object(compat).is_not_null()
	var score: float = Ssim.ssim(mobile, compat)
	prints("F140 renderer parity SSIM", score)
	assert_float(score).is_greater_equal(PARITY_SSIM)
