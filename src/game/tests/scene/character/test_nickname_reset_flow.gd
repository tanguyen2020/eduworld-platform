extends GdUnitTestSuite
## F136-AC-23 (T033, Godot part; MODERATION §7, AGENTS R16, R19): after a nickname reset (`setup_required = true`, the
## avatar kept, `nickname = null`) S02 opens on the name step only, with the short age-friendly line "Tên của em chưa phù
## hợp, em chọn tên mới nhé" (no word about who reset or reported it); the choice saves the nickname only (no avatar
## request). While a player has no nickname every client shows the neutral `ui.player.unnamed` ("Bạn mới" / "New
## friend") — never an old nickname or a username — on the cards of others (party, friends, chat, hub labels).

const SCENE: String = "res://scenes/character/CharacterCreation.tscn"
const OTHER_ID: String = "0192f0a0-7b1c-7cde-8f00-0000000000b7"

var h: AuthHarness = null
var _services: ServiceLocator = null
var _band: String = ""
var _locale: String = ""


func before_test() -> void:
	_band = AppState.grade_band
	_locale = String(Settings.locale)
	Settings.set_locale("vi-VN", false)
	_services = AppState.services
	h = AuthHarness.create()
	await h.sign_in()
	ProfileFixtures.script_first_time(h.http)
	AppState.services = ServiceLocator.new(h.api, AppState, h.clock)


static func _reset_profile() -> Dictionary:
	var reset: Dictionary = ProfileFixtures.profile_ready()
	reset["nickname"] = null
	reset["setup_required"] = true
	# The server tells the reset (F136 client delta: never guessed from avatar + no nickname).
	reset["nickname_reset_pending"] = true
	return reset


func after_test() -> void:
	h.dispose()
	AppState.services = _services
	AppState.set_grade_band(_band)
	Settings.set_locale(_locale, false)


func test_reset_opens_only_the_name_step_with_a_short_reason() -> void:
	for band: String in ["g1_3", "g8_9"]:
		AppState.set_grade_band(band)
		# Each band starts from the reset profile (the previous band saved a nickname).
		AppState.services.profile.profile = null
		h.http.clear(ProfileFixtures.ROUTE_PROFILE)
		h.http.reply(ProfileFixtures.ROUTE_PROFILE, 200, _reset_profile())
		var runner: GdUnitSceneRunner = scene_runner(SCENE)
		var screen: Control = runner.scene() as Control
		var model: CharacterCreationModel = null
		for i: int in 40:
			await runner.simulate_frames(1)
			model = screen.get("model") as CharacterCreationModel
			if model != null and model.state != CharacterCreationModel.State.LOADING:
				break
		assert_int(model.state).override_failure_message(band).is_equal(CharacterCreationModel.State.READY)
		assert_bool(model.renaming).is_true()
		assert_array(model.steps).contains_exactly([CharacterCreationModel.STEP_NAME])
		var notice: Label = screen.find_child("NicknameReset", true, false) as Label
		assert_bool(notice.is_visible_in_tree()).is_true()
		assert_str(tr(notice.text)).is_equal("Tên của em chưa phù hợp, em chọn tên mới nhé")
		for word: String in ["báo cáo", "giáo viên", "nhà trường", "an toàn"]:
			assert_bool(tr(notice.text).to_lower().contains(word)).override_failure_message(word).is_false()
		assert_bool((screen.find_child("Confirm", true, false) as Button).visible).is_true()
		(screen.find_child("NicknameChoiceChips", true, false).get_child(0) as Button).pressed.emit()
		h.http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 200, ProfileFixtures.profile_after_setup("Cú Mèo Chăm Chỉ 27"))
		(screen.find_child("Confirm", true, false) as Button).pressed.emit()
		for i: int in 30:
			await runner.simulate_frames(1)
			if model.state == CharacterCreationModel.State.DONE:
				break
		assert_int(model.state).is_equal(CharacterCreationModel.State.DONE)
		assert_int(h.http.count(ProfileFixtures.ROUTE_AVATAR)).override_failure_message("avatar kept").is_equal(0)


## `ui.player.unnamed` while a player has no nickname: the models keep the player and show the neutral words.
func test_players_without_a_nickname_show_the_neutral_name() -> void:
	assert_str(tr("ui.player.unnamed")).is_equal("Bạn mới")
	assert_str(PlayerName.shown("")).is_equal("Bạn mới")
	assert_str(PlayerName.shown("Mèo Mây 15")).is_equal("Mèo Mây 15")
	var card: Dictionary = {"user_id": OTHER_ID, "nickname": null, "level": 3}
	var friend: FriendModel = FriendModel.from_card(card)
	assert_object(friend).is_not_null()
	assert_str(friend.nickname).is_equal("Bạn mới")
	var player: PublicPlayerModel = PublicPlayerModel.from_dict(card)
	assert_object(player).is_not_null()
	assert_str(player.nickname).is_equal("Bạn mới")
	var member: PartyMemberModel = PartyMemberModel.from_rest({"student_id": OTHER_ID, "nickname": null})
	assert_object(member).is_not_null()
	assert_str(member.nickname).is_equal("Bạn mới")
	var relation: RelationModel = RelationModel.from_dict({"user_id": OTHER_ID, "nickname": ""}, "blocked")
	assert_object(relation).is_not_null()
	assert_str(relation.nickname).is_equal("Bạn mới")
	var club_member: ClubMemberModel = ClubMemberModel.from_dict({"user_id": OTHER_ID, "nickname": null, "role": "member"})
	assert_object(club_member).is_not_null()
	assert_str(club_member.nickname).is_equal("Bạn mới")
	Settings.set_locale("en-US", false)
	assert_str(PlayerName.shown("")).is_equal("New friend")
