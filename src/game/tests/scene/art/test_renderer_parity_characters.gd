extends GdUnitTestSuite
## F138-AC-22 (TC-UI-007; PERFORMANCE_BUDGET §4, ADR-0103): the textured characters are drawn by one cel shader with
## the atlas + paint mask and a skinned ink outline (`toon_textured*.gdshader`, parameters from the generated presets
## `mat_chr_*`), using only features shared by the Mobile and Compatibility (Web) renderers; the blob shadow stays on
## the rig. The renderer captures (`tools/capture_avatars.gd --shots=parity` on both renderers) are compared with SSIM
## ≥ PARITY_SSIM (TEST_STRATEGY TC-UI-007).

const Ssim := preload("res://tools/lib/image_ssim.gd")
const SHADERS: PackedStringArray = ["res://resources/art/shaders/toon_textured.gdshader",
	"res://resources/art/shaders/toon_textured_outline.gdshader"]
const FORBIDDEN: PackedStringArray = ["hint_screen_texture", "hint_depth_texture", "hint_normal_roughness_texture",
	"SCREEN_TEXTURE", "DEPTH_TEXTURE", "sdfgi", "BACKLIGHT", "SSS_STRENGTH", "textureLod", "texelFetch"]
## TEST_STRATEGY TC-UI-007: renderer parity threshold of the character captures.
const PARITY_SSIM: float = 0.9
const CAPTURES: String = "../../specs/138-textured-characters/screenshots"


func test_textured_shaders_use_shared_features_only() -> void:
	for path: String in SHADERS:
		var code: String = FileAccess.get_file_as_string(path)
		assert_str(code).override_failure_message(path).is_not_empty()
		for forbidden: String in FORBIDDEN:
			assert_bool(code.contains(forbidden)).override_failure_message("%s uses %s" % [path, forbidden]).is_false()
		# No colour in the shader (R32): every colour is a uniform set by a generated preset or an instance parameter.
		assert_bool(RegEx.create_from_string("vec[34]\\(\\s*[0-9.]+\\s*,").search(code) == null).override_failure_message(path).is_true()


func test_three_presets_share_the_atlas_and_the_outline() -> void:
	var atlas: Texture2D = null
	for key: String in ["chr_skin", "chr_hair", "chr_cloth"]:
		var material: ShaderMaterial = load(String(Art3dTokens.MATERIAL_PATHS[key])) as ShaderMaterial
		assert_object(material).override_failure_message(key).is_not_null()
		assert_str(material.shader.resource_path).is_equal(SHADERS[0])
		var texture: Texture2D = material.get_shader_parameter(&"atlas") as Texture2D
		assert_object(texture).is_not_null()
		if atlas == null:
			atlas = texture
		assert_str(texture.resource_path).is_equal(atlas.resource_path)
		var outline: ShaderMaterial = material.next_pass as ShaderMaterial
		assert_object(outline).override_failure_message(key).is_not_null()
		assert_str(outline.shader.resource_path).is_equal(SHADERS[1])
		assert_object(outline.get_shader_parameter(&"outline_color")).is_equal(Art3dTokens.OUTLINE_COLOR)
	# The tint mode of each preset: cloth keeps the atlas colour, skin / hair multiply the masked area.
	assert_int(int((load(String(Art3dTokens.MATERIAL_PATHS["chr_cloth"])) as ShaderMaterial).get_shader_parameter(&"tint_mode"))).is_equal(0)
	assert_int(int((load(String(Art3dTokens.MATERIAL_PATHS["chr_skin"])) as ShaderMaterial).get_shader_parameter(&"tint_mode"))).is_equal(1)
	assert_int(int((load(String(Art3dTokens.MATERIAL_PATHS["chr_hair"])) as ShaderMaterial).get_shader_parameter(&"tint_mode"))).is_equal(2)


func test_atlas_is_vram_compressed_with_mipmaps() -> void:
	# F138-AC-27: ETC2/ASTC (mobile) + S3TC/BPTC (Web) from one import with mipmaps for the 3D atlas.
	var cfg: ConfigFile = ConfigFile.new()
	assert_int(cfg.load(TexturedKit.ATLAS + ".import")).is_equal(OK)
	assert_int(int(cfg.get_value("params", "compress/mode"))).is_equal(2)
	assert_bool(bool(cfg.get_value("params", "mipmaps/generate"))).is_true()
	assert_bool(bool(ProjectSettings.get_setting("rendering/textures/vram_compression/import_etc2_astc"))).is_true()
	assert_bool(bool(ProjectSettings.get_setting("rendering/textures/vram_compression/import_s3tc_bptc"))).is_true()


func test_blob_shadow_stays_under_the_textured_avatar() -> void:
	TexturedKit.enabled = true
	var rig: AvatarBuilder = auto_free((load("res://scenes/character/AvatarRig.tscn") as PackedScene).instantiate()) as AvatarBuilder
	add_child(rig)
	assert_bool(rig.textured).is_true()
	assert_object(rig.get_node_or_null("BlobShadow")).is_not_null()


func test_ssim_of_the_parity_helper() -> void:
	var a: Image = Image.create(64, 64, false, Image.FORMAT_RGB8)
	a.fill(Color(0.6, 0.4, 0.3))
	for i: int in 64:
		a.set_pixel(i, i, Color(0.1, 0.1, 0.2))
	assert_float(Ssim.ssim(a, a)).is_equal_approx(1.0, 0.0001)
	var b: Image = a.duplicate() as Image
	for i: int in 64:
		b.set_pixel(63 - i, i, Color(0.9, 0.9, 0.9))
	assert_float(Ssim.ssim(a, b)).is_less(0.99)


func test_mobile_and_compatibility_captures_are_alike() -> void:
	var dir: String = ProjectSettings.globalize_path("res://").path_join(CAPTURES).simplify_path()
	var mobile: Image = Image.load_from_file(dir.path_join("chr_parity-ingame-mobile.png"))
	var compat: Image = Image.load_from_file(dir.path_join("chr_parity-ingame-compatibility.png"))
	assert_object(mobile).override_failure_message("capture missing: tools/capture_avatars.gd --shots=parity").is_not_null()
	assert_object(compat).is_not_null()
	var score: float = Ssim.ssim(mobile, compat)
	prints("F138 renderer parity SSIM", score)
	assert_float(score).is_greater_equal(PARITY_SSIM)
