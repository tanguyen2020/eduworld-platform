extends GdUnitTestSuite
## F135 (note of 1af7ff0a; F095-AC-23, CHILD_SAFETY §3.6, ADR-0104 item 10): in a tenant `common` friends are on by
## default; when the System Admin turns the incident switch off the bootstrap says the flat key
## `feature_flags["social.friends_enabled"] = false` and the client hides every way to add a friend — "Lời mời",
## "Tìm bạn" (friend code, suggestions, add buttons) and "Tìm bạn" of the empty list — while the friends list, clubs and
## blocks stay. The server refuses anyway (`403 SOCIAL_SCOPE_VIOLATION`); display only, the same rule for every student
## (no account-source branch).

var s: F110SceneHarness = null
var screen: FriendsScreen = null
var _flags: Dictionary = {}


func before_test() -> void:
	_flags = AppState.feature_flags.duplicate(true)
	s = F110SceneHarness.new()
	await s.start("g4_5")


func after_test() -> void:
	if screen != null and screen.visible:
		screen.close()
	AppState.feature_flags = _flags
	s.dispose()


func _open() -> FriendsScreen:
	screen = auto_free((load("res://scenes/social/FriendsScreen.tscn") as PackedScene).instantiate()) as FriendsScreen
	screen.services = s.services
	add_child(screen)
	screen.size = Vector2(1280, 720)
	screen.open({})
	await s.settle(6)
	return screen


func test_friend_buttons_hide_when_friends_are_off() -> void:
	AppState.feature_flags = {"social.friends_enabled": false}
	var fs: FriendsScreen = await _open()
	assert_bool(fs.tab_button(FriendsScreen.TAB_FIND).visible).is_false()
	assert_bool(fs.tab_button(FriendsScreen.TAB_REQUESTS).visible).is_false()
	assert_bool(fs.tab_button(FriendsScreen.TAB_FRIENDS).visible).is_true()
	assert_bool(fs.tab_button(FriendsScreen.TAB_CLUBS).visible).is_true()
	assert_bool((fs.find_child("GoFind", true, false) as Control).visible).is_false()
	fs.select_tab(FriendsScreen.TAB_FIND)
	assert_str(fs.tab).is_equal(FriendsScreen.TAB_FRIENDS)
	assert_bool(SocialPolicyModel.friends_enabled(AppState.feature_flags)).is_false()


func test_friend_buttons_show_by_default() -> void:
	AppState.feature_flags = {}
	var fs: FriendsScreen = await _open()
	assert_bool(fs.tab_button(FriendsScreen.TAB_FIND).visible).is_true()
	assert_bool(fs.tab_button(FriendsScreen.TAB_REQUESTS).visible).is_true()
	assert_bool(SocialPolicyModel.friends_enabled({})).is_true()
	assert_bool(SocialPolicyModel.friends_enabled({"social.friends_enabled": true})).is_true()
