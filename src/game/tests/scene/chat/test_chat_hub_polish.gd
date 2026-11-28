extends GdUnitTestSuite
## F112 chat polish (owner request 2026-11-29; STUDENT_GAME_UX_SOCIAL §7 "Giao diện chat mềm"): the channel tabs are
## pills (the one on screen brand blue with a tick; on the blue title bar of a phone a white pill), each with its unread
## count / "@" as a small red badge; a name longer than `component.chat.tab_label_max` ends with … and keeps its full words
## as tooltip and accessible name; on a phone the tab row has no arrow buttons (swipe, wheel, focus); the window slides in
## from the left and out when closed, with no motion while "Giảm chuyển động" is on; the dock inside the window draws no
## second frame (no outline in the normal theme).

var s: F112SceneHarness = null
var hub_screen: ChatHub = null
var _autostart: bool = true
var _reduce: bool = false


func before() -> void:
	_autostart = AuthService.autostart
	AuthService.autostart = false


func after() -> void:
	AuthService.autostart = _autostart


func before_test() -> void:
	_reduce = Settings.reduce_motion
	Settings.reduce_motion = false
	s = F112SceneHarness.new()
	await s.start("g6_7")
	hub_screen = auto_free((load("res://scenes/chat/ChatHub.tscn") as PackedScene).instantiate()) as ChatHub
	hub_screen.services = s.services
	add_child(hub_screen)
	hub_screen.size = Vector2(1280, 720)


func after_test() -> void:
	if hub_screen.visible:
		hub_screen.close()
	Settings.reduce_motion = _reduce
	AppState.set_compact(false)
	s.dispose()


func _open(args: Dictionary = {}) -> void:
	await hub_screen.open(args)
	await s.settle(10)


## Waits (at most 240 frames) until `done` holds — a slide lasts `component.chat.slide_duration` of real time.
func _until(done: Callable) -> void:
	for i: int in 240:
		if done.call():
			return
		await s.settle(1)


func test_tabs_are_pills_and_the_one_on_screen_is_blue_with_a_tick() -> void:
	await _open({"tab": "world"})
	assert_str(String(hub_screen.tab_button("world").theme_type_variation)).is_equal("ChatTabPillSelected")
	assert_str(String(hub_screen.tab_button("area").theme_type_variation)).is_equal("ChatTabPill")
	assert_object(hub_screen.tab_button("world").icon).is_same(UiBuild.icon("check"))
	var badge: Label = hub_screen.tab_button("club:%s" % F111Fixtures.CLUB_SCHOOL).get_parent().find_child("Badge", false,
			false) as Label
	assert_str(String(badge.theme_type_variation)).is_equal("ChatUnreadBadge")
	assert_str(badge.text).is_equal("3")


func test_a_long_tab_name_ends_with_an_ellipsis_and_keeps_its_words_as_tooltip() -> void:
	await _open({"tab": "area"})
	var id: String = "club:%s" % F111Fixtures.CLUB_SCHOOL
	var long_name: String = "Câu lạc bộ Toán học vui vẻ của khối sáu trường mình"
	hub_screen.hub_service.state.tab(id).title = long_name
	hub_screen._render_tabs()
	await s.settle(4)
	var b: Button = hub_screen.tab_button(id)
	assert_str(b.text).is_equal(long_name)
	assert_int(b.text_overrun_behavior).is_equal(TextServer.OVERRUN_TRIM_ELLIPSIS)
	assert_bool(b.clip_text).is_true()
	assert_str(b.tooltip_text).is_equal(long_name)
	assert_str(b.accessibility_name).is_equal(long_name)
	assert_float(b.size.x).is_less(float(UiTokens.COMPONENT_CHAT_TAB_LABEL_MAX) + UiBuild.target() * 2.0)
	# A short name is shown whole, without tooltip.
	var short: Button = hub_screen.tab_button("world")
	assert_bool(short.clip_text).is_false()
	assert_str(short.tooltip_text).is_empty()


func test_phone_tab_row_has_no_arrow_buttons_and_follows_focus() -> void:
	AppState.set_compact(true)
	hub_screen.size = Vector2(740, 360)
	await _open({"tab": "world"})
	var row: ChipScroller = hub_screen.find_child("ChipScroller", true, false) as ChipScroller
	assert_object(row).is_not_null()
	assert_bool(row.prev.visible).is_false()
	assert_bool(row.next.visible).is_false()
	assert_bool(row.scroll.follow_focus).is_true()
	# On the blue title bar: the tab on screen is a white pill, the others darker blue pills.
	assert_str(String(hub_screen.tab_button("world").theme_type_variation)).is_equal("ChatTabPillBarSelected")
	assert_str(String(hub_screen.tab_button("area").theme_type_variation)).is_equal("ChatTabPillBar")


func test_window_slides_in_and_out_and_not_with_reduced_motion() -> void:
	await hub_screen.open({"tab": "world"})
	assert_bool(hub_screen.is_sliding()).override_failure_message("no slide-in").is_true()
	await _until(func() -> bool: return not hub_screen.is_sliding())
	assert_bool(hub_screen.is_sliding()).is_false()
	hub_screen.close()
	assert_bool(hub_screen.is_sliding()).override_failure_message("no slide-out").is_true()
	assert_bool(hub_screen.is_open()).is_false()
	await _until(func() -> bool: return not hub_screen.visible)
	assert_bool(hub_screen.visible).is_false()
	Settings.reduce_motion = true
	await hub_screen.open({"tab": "world"})
	assert_bool(hub_screen.is_sliding()).is_false()
	hub_screen.close()
	assert_bool(hub_screen.is_sliding()).is_false()
	assert_bool(hub_screen.visible).is_false()


func test_the_dock_inside_the_window_draws_no_second_frame() -> void:
	await _open({"tab": "world"})
	var panel: PanelContainer = hub_screen.dock().find_child("Panel", false, false) as PanelContainer
	var box: StyleBoxFlat = panel.get_theme_stylebox(&"panel") as StyleBoxFlat
	assert_int(box.border_width_left + box.border_width_top + box.border_width_right + box.border_width_bottom).is_equal(0)
