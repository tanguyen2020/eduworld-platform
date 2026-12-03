extends GdUnitTestSuite
## Release adoption of F140 and F138 [Confirmed — owner delegated approval 2026-12-03] (ADR-0107 §1, §7;
## WORLD_DESIGN §4.1, CHARACTER_SYSTEM §4.2, WORLD_RENDERING §8.5). The manifest gate evaluated as an export build
## does (`TexturedKit.release_gate`, the real shipped manifest):
## - F140 T018/T030: every file of the Friendship Playground kit of `social_zone` is owner-approved, so the release
##   draws the playground and the F094 corner is gone (it stays only the fallback of a missing file);
## - F138 T043 "hybrid adopted; textured kit not adopted": no textured character model is owner-approved, so the
##   release avatar is the F068 code avatar playing the 22 release-adopted kit clips;
## - every export preset ships the manifest the gate reads and does not filter the imported models out.

const ZONE: String = "res://scenes/world/zones/social_zone/Zone.tscn"
const PLAYER: String = "res://scenes/character/Player.tscn"
const PRESETS: String = "res://export_presets.cfg"


func before_test() -> void:
	TexturedKit.release_gate = true
	TexturedKit.enabled = true
	TexturedKit.unavailable = PackedStringArray()
	TexturedKit.clear_cache()


func after_test() -> void:
	TexturedKit.release_gate = false
	TexturedKit.unavailable = PackedStringArray()
	TexturedKit.clear_cache()


func _manifest_files() -> Array:
	var data: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(TexturedKit.MANIFEST)) as Dictionary
	return data["files"] as Array


func test_release_draws_the_friendship_playground() -> void:
	assert_bool(TexturedKit.debug_gate()).is_false()
	var zone_files: int = 0
	for raw: Variant in _manifest_files():
		var record: Dictionary = raw as Dictionary
		if String(record.get("zone", "")) == "social_zone":
			zone_files += 1
			assert_bool(TexturedKit.record_approved(record, false)).override_failure_message(
					"%s not approved for release" % record["path"]).is_true()
	assert_int(zone_files).is_greater(40)
	assert_bool(TexturedKit.zone_kit_approved("social_zone")).is_true()
	assert_bool(PlaygroundRoot.approved()).is_true()
	var zone: ZoneRoot = auto_free((load(ZONE) as PackedScene).instantiate()) as ZoneRoot
	zone.interactive = false
	add_child(zone)
	await get_tree().process_frame
	assert_object(zone.get_node_or_null("Playground") as PlaygroundRoot).override_failure_message(
			"release shows the F140 playground").is_not_null()
	assert_object(zone.get_node_or_null("PlaygroundFallback")).override_failure_message(
			"the F094 corner is freed in release").is_null()


func test_release_keeps_the_f068_avatar_with_the_kit_clips() -> void:
	for raw: Variant in _manifest_files():
		var record: Dictionary = raw as Dictionary
		var path: String = String(record["path"])
		if not path.begins_with("assets/models/chr/"):
			continue
		var review: Dictionary = record["review"] as Dictionary
		assert_bool(bool(review["owner_approved"])).override_failure_message(
				"%s: textured character kit not adopted (F138 T043)" % path).is_false()
		var clips: bool = path == "assets/models/chr/textured/anim_kid_a.glb"
		assert_bool(TexturedKit.record_approved(record, false)).override_failure_message(path).is_equal(clips)
	assert_bool(TexturedKit.approved(TexturedKit.BODY)).is_false()
	assert_bool(TexturedKit.approved(TexturedKit.CLIPS)).is_true()
	assert_bool(TexturedKit.avatar_ready()).is_false()
	var runner: GdUnitSceneRunner = scene_runner(PLAYER)
	await runner.simulate_frames(1)
	var player: PlayerController = runner.scene() as PlayerController
	assert_bool((player.avatar as AvatarBuilder).textured).override_failure_message(
			"release avatar = F068 code meshes").is_false()
	assert_bool(player.anim_driver.kit_clips).override_failure_message("the 22 kit clips ship (hybrid)").is_true()


func test_export_presets_ship_the_manifest_and_the_models() -> void:
	var cfg: ConfigFile = ConfigFile.new()
	assert_int(cfg.load(PRESETS)).is_equal(OK)
	var presets: int = 0
	for section: String in cfg.get_sections():
		if not section.begins_with("preset.") or section.ends_with(".options"):
			continue
		presets += 1
		var name: String = String(cfg.get_value(section, "name", ""))
		assert_str(String(cfg.get_value(section, "include_filter", ""))).override_failure_message(name) \
				.contains("assets/models/model_manifest.json")
		assert_str(String(cfg.get_value(section, "exclude_filter", ""))).override_failure_message(name) \
				.not_contains("assets/models")
	assert_int(presets).is_greater_equal(3)
