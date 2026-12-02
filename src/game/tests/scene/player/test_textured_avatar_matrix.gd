extends GdUnitTestSuite
## F138-AC-18, F138-AC-19 (TC-UI-018, TC-GAM-011; SC-001): every catalog item, the 4 body types, the 6 skin tones
## and the 8 hair colours draw on the textured kit — each (body type × skin tone × hair colour) combination once,
## cycling through every hair, outfit and accessory, so every item meets every colour family — with the skin / hair
## colour of the avatar palette tokens as material parameters, the body type as `body_scale`, and no fallback.

const RIG: String = "res://scenes/character/AvatarRig.tscn"
const BODIES: PackedStringArray = ["kid_a", "kid_b", "kid_c", "kid_d"]
const HAIRS: PackedStringArray = ["hair_bob_01", "hair_braids_01", "hair_curly_01", "hair_ponytail_01", "hair_short_01",
	"hair_spiky_01"]
const OUTFITS: PackedStringArray = ["outfit_casual_01", "outfit_explorer_01", "outfit_rain_01", "outfit_school_01",
	"outfit_sport_01", "outfit_star_01"]
const ACCESSORIES: Array = [["head", "acc_cap_star"], ["face", "acc_glasses_round"], ["back", "acc_backpack_owl"],
	["hand", "acc_flag_small"]]


func before_test() -> void:
	TexturedKit.enabled = true
	TexturedKit.unavailable = PackedStringArray()


func test_every_combination_draws_textured() -> void:
	var rig: AvatarBuilder = auto_free((load(RIG) as PackedScene).instantiate()) as AvatarBuilder
	add_child(rig)
	var catalog: CharacterCatalogModel = ProfileFixtures.catalog_model()
	var skins: Array = Art3dTokens.AVATAR_SKIN_TONES.keys()
	var hair_colors: Array = Art3dTokens.AVATAR_HAIR_COLORS.keys()
	assert_int(skins.size()).is_equal(6)
	assert_int(hair_colors.size()).is_equal(8)
	var seen_items: Dictionary = {}
	var n: int = 0
	for body: String in BODIES:
		for skin: Variant in skins:
			for hair_color: Variant in hair_colors:
				var acc: Array = ACCESSORIES[n % ACCESSORIES.size()] as Array
				var config: AvatarConfigModel = AvatarConfigModel.from_dict({"schema_version": 1, "body_type": body,
					"skin_tone": String(skin), "hair": {"item_id": HAIRS[n % HAIRS.size()], "color": String(hair_color)},
					"outfit": {"item_id": OUTFITS[(n / 2) % OUTFITS.size()]},
					"accessories": [{"slot": String(acc[0]), "item_id": String(acc[1])}], "emote_slots": []})
				rig.apply(config, catalog)
				var label: String = "%s %s %s #%d" % [body, skin, hair_color, n]
				assert_array(Array(rig.missing)).override_failure_message(label).is_empty()
				for slot: String in ["hair", "outfit", String(acc[0])]:
					assert_bool(rig.textured_shown.has(slot)).override_failure_message("%s %s" % [label, slot]).is_true()
					assert_int(rig.slot_anchor(slot).get_child_count()).override_failure_message(label).is_equal(0)
				seen_items[rig.shown["hair"]] = true
				seen_items[rig.shown["outfit"]] = true
				seen_items[rig.shown[String(acc[0])]] = true
				var hair_mi: MeshInstance3D = rig.textured_lods()[0]
				assert_object(hair_mi.get_instance_shader_parameter(&"hair_tint")).override_failure_message(label).is_equal(
						Art3dTokens.AVATAR_HAIR_COLORS[hair_color] as Color)
				var body_mi: MeshInstance3D = rig.textured_lods()[0]
				assert_object(body_mi.get_instance_shader_parameter(&"skin_tint")).override_failure_message(label).is_equal(
						Art3dTokens.AVATAR_SKIN_TONES[skin] as Color)
				assert_vector(rig.proportions.scale).is_equal(ItemVisual.load_appearance(body).body_scale)
				n += 1
	assert_int(n).is_equal(4 * 6 * 8)
	for code: String in HAIRS + OUTFITS:
		assert_bool(seen_items.has(code)).override_failure_message(code).is_true()
	for acc: Array in ACCESSORIES:
		assert_bool(seen_items.has(String(acc[1]))).override_failure_message(String(acc[1])).is_true()


func test_each_item_combines_with_every_other_slot_without_fallback() -> void:
	var rig: AvatarBuilder = auto_free((load(RIG) as PackedScene).instantiate()) as AvatarBuilder
	add_child(rig)
	# The heaviest look: every accessory slot at once on every hair × outfit pair.
	var accessories: Array = []
	for acc: Array in ACCESSORIES:
		accessories.append({"slot": String(acc[0]), "item_id": String(acc[1])})
	for hair: String in HAIRS:
		for outfit: String in OUTFITS:
			rig.apply(AvatarConfigModel.from_dict({"schema_version": 1, "body_type": "kid_b", "skin_tone": "tone_04",
				"hair": {"item_id": hair, "color": "hair_col_02"}, "outfit": {"item_id": outfit}, "accessories": accessories,
				"emote_slots": []}), null)
			assert_int(rig.textured_shown.size()).override_failure_message("%s %s" % [hair, outfit]).is_equal(6)
