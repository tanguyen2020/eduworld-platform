extends GdUnitTestSuite
## F112 / F119 chat polish (owner request 2026-11-29; STUDENT_GAME_UX_SOCIAL §7 "Giao diện chat mềm", DESIGN_SYSTEM §5.1):
## soft bubbles sized to their words (own: right, brand blue, white words; others: left, white, a portrait chip on the
## first bubble of a group), grouping of one sender within `chat_group_window` (name + portrait once, time small at
## the end of the group), the state as a small tick (its word as tooltip + accessible name), a one-line reply strip with a
## straight accent bar, the character counter only near the limit, a new message sliding in (none while "Giảm chuyển
## động" is on), the "↓ Tin mới" pill while the student reads older messages, and chip rows without arrow buttons on a
## phone (compact).

const T0: int = 1763712000000

var s: ChatSceneHarness = null
var dock: ChatDock = null
var _reduce: bool = false
var _seq: int = 100


func before_test() -> void:
	_reduce = Settings.reduce_motion
	Settings.reduce_motion = false
	s = ChatSceneHarness.new()
	await s.start()
	AppState.set_grade_band("g6_7")
	dock = auto_free(await s.party_dock(self, Vector2(700, 760))) as ChatDock


func after_test() -> void:
	Settings.reduce_motion = _reduce
	AppState.set_compact(false)
	AppState.set_grade_band("g4_5")
	s.dispose()


## Pushes a text of `sender` created at T0 + `at_sec` seconds; returns its id.
func _say(sender: String, nickname: String, at_sec: int, body: String = "Đội mình cố lên!") -> String:
	_seq += 1
	var id: String = Uuid.v4()
	s.push("chat.message.created", {"message_id": id, "channel_id": ChatFixtures.PARTY_CHANNEL, "seq": _seq,
		"sender": {"user_id": sender, "nickname": nickname}, "kind": "text", "body": body, "revision": 1,
		"moderation_state": "allowed", "created_at": T0 + at_sec * 1000})
	return id


func _bubble(id: String) -> ChatBubble:
	return dock.list().bubble_for(id)


func _shown(b: ChatBubble, part: String) -> bool:
	var c: Control = b.find_child(part, true, false) as Control
	return c != null and c.visible


func test_one_sender_in_a_row_shows_name_and_portrait_once_and_time_at_the_end() -> void:
	var a: String = _say(ChatFixtures.OTHER, "CaHeoVui07", 0)
	var b: String = _say(ChatFixtures.OTHER, "CaHeoVui07", 30, "Nhanh lên nào!")
	var c: String = _say(ChatFixtures.OTHER, "CaHeoVui07", 60, "Mình tới rồi!")
	var d: String = _say(ChatFixtures.THIRD, "GauNau15", 70)
	await s.settle(dock, 6)
	assert_bool(_shown(_bubble(a), "Sender")).is_true()
	assert_bool(_shown(_bubble(a), "Avatar")).is_true()
	for id: String in [b, c]:
		assert_bool(_shown(_bubble(id), "Sender")).override_failure_message("name repeated in a group").is_false()
		assert_bool(_shown(_bubble(id), "Avatar")).override_failure_message("portrait repeated in a group").is_false()
	assert_bool(_shown(_bubble(a), "Time")).override_failure_message("time inside a group").is_false()
	assert_bool(_shown(_bubble(b), "Time")).is_false()
	assert_bool(_shown(_bubble(c), "Time")).is_true()
	# Another sender starts a new group.
	assert_bool(_shown(_bubble(d), "Sender")).is_true()
	assert_bool(_shown(_bubble(d), "Time")).is_true()
	# The later bubbles of a group keep the indent of the portrait.
	assert_float(_bubble(b).bubble_rect().position.x).is_equal_approx(_bubble(a).bubble_rect().position.x, 0.5)


func test_a_pause_longer_than_the_group_window_starts_a_new_group() -> void:
	var a: String = _say(ChatFixtures.OTHER, "CaHeoVui07", 0)
	var b: String = _say(ChatFixtures.OTHER, "CaHeoVui07", int(ChatMessageList.GROUP_WINDOW_MS / 1000) + 5)
	await s.settle(dock, 6)
	assert_bool(_shown(_bubble(a), "Time")).is_true()
	assert_bool(_shown(_bubble(b), "Sender")).is_true()


func test_own_bubble_is_right_and_blue_others_left_and_both_fit_their_words() -> void:
	var list: ChatMessageList = dock.list()
	var mine: ChatBubble = _bubble(ChatFixtures.MSG_MINE)
	var other: ChatBubble = _bubble(ChatFixtures.MSG_TEXT)
	var width: float = list.content_width()
	assert_float(mine.position.x + mine.size.x).is_equal_approx(width, 1.0)
	assert_float(other.position.x).is_equal_approx(0.0, 0.5)
	assert_bool(mine.is_mine_style()).is_true()
	assert_bool(other.is_mine_style()).is_false()
	var text: Label = mine.find_child("Text", true, false) as Label
	assert_str(String(text.theme_type_variation)).is_equal("ChatTextLabelMine")
	# Sized to the words: a short message is narrower than the widest bubble (70% of the list).
	assert_float(mine.bubble_rect().size.x).is_less(width * UiTokens.COMPONENT_CHAT_BUBBLE_MAX_SHARE - 1.0)
	var long_id: String = _say(ChatFixtures.OTHER, "CaHeoVui07", 900,
			"Một câu thật dài để kiểm tra bong bóng không bao giờ rộng hơn bảy phần mười danh sách tin nhắn của em nhé")
	await s.settle(dock, 6)
	var long_b: ChatBubble = _bubble(long_id)
	assert_float(long_b.bubble_rect().size.x).is_less_equal(width * UiTokens.COMPONENT_CHAT_BUBBLE_MAX_SHARE + 1.0)


func test_state_is_a_small_tick_with_its_word_as_tooltip() -> void:
	var mine: ChatBubble = _bubble(ChatFixtures.MSG_MINE)
	assert_bool(mine.find_child("State", true, false) == null or not _shown(mine, "State")).is_true()
	var tick: TextureRect = mine.find_child("StateIcon", true, false) as TextureRect
	assert_bool(tick.visible).is_true()
	assert_str(tick.tooltip_text).is_equal("ui.chat.state.sent")
	assert_str(mine.state_text()).is_equal("ui.chat.state.sent")


func test_reply_strip_is_one_muted_line_with_a_straight_accent_bar() -> void:
	var reply: ChatBubble = _bubble(ChatFixtures.MSG_MASKED)
	var quote: PanelContainer = reply.find_child("Quote", true, false) as PanelContainer
	assert_bool(quote.visible).is_true()
	# One line in the usual case (the bubble grows for it); a longer excerpt wraps instead of being cut (F125 probe).
	assert_int((reply.find_child("QuoteText", true, false) as Label).get_line_count()).is_equal(1)
	var box: StyleBoxFlat = quote.get_theme_stylebox(&"panel") as StyleBoxFlat
	assert_int(box.border_width_left).is_greater(0)
	# A rounded left corner bends the bar into a stray "(" glyph.
	assert_int(box.corner_radius_top_left).is_equal(0)
	assert_int(box.corner_radius_bottom_left).is_equal(0)


func test_edited_is_a_muted_label_beside_the_time() -> void:
	var edited: ChatBubble = _bubble(ChatFixtures.MSG_MASKED)
	var label: Label = edited.find_child("Edited", true, false) as Label
	assert_bool(label.visible).is_true()
	assert_str(String(label.theme_type_variation)).is_equal("ChatMetaLabel")
	assert_object(label.get_parent()).is_same(edited.find_child("Meta", true, false))


func test_counter_shows_only_near_the_limit() -> void:
	var c: ChatComposer = dock.composer()
	c.input().text = "Chào"
	c.input().text_changed.emit()
	assert_bool((c.find_child("Counter", true, false) as Control).visible).is_false()
	var limit: int = s.chat.store.channel(ChatFixtures.PARTY_CHANNEL).text_limit()
	c.input().text = "a".repeat(int(ceil(float(limit) * ChatComposer.COUNTER_SHARE)) + 1)
	c.input().text_changed.emit()
	assert_bool((c.find_child("Counter", true, false) as Control).visible).is_true()


func test_input_and_send_sit_in_one_rounded_bar_with_the_smile_inside() -> void:
	var c: ChatComposer = dock.composer()
	var bar: PanelContainer = c.find_child("ComposerBar", true, false) as PanelContainer
	assert_object(bar).is_not_null()
	for part: Control in [c.input(), c.send_button(), c.smile_button()]:
		assert_bool(bar.is_ancestor_of(part)).override_failure_message(part.name).is_true()


func test_new_message_slides_in_and_not_with_reduced_motion() -> void:
	var a: String = _say(ChatFixtures.OTHER, "CaHeoVui07", 1000)
	await s.settle(dock, 1)
	var b: ChatBubble = _bubble(a)
	assert_bool(b.is_entering()).override_failure_message("no slide-in").is_true()
	await s.settle(dock, 6)
	Settings.reduce_motion = true
	var c: String = _say(ChatFixtures.THIRD, "GauNau15", 1010)
	await s.settle(dock, 1)
	var cb: ChatBubble = _bubble(c)
	assert_bool(cb.is_entering()).is_false()
	assert_float(cb.modulate.a).is_equal(1.0)
	assert_bool(dock.list().is_scroll_animating()).is_false()


func test_history_already_on_screen_does_not_slide() -> void:
	for b: ChatBubble in dock.list().bubbles():
		assert_bool(b.is_entering()).is_false()


func test_tin_moi_pill_when_reading_older_messages() -> void:
	for i: int in 30:
		_say(ChatFixtures.OTHER if i % 2 == 0 else ChatFixtures.THIRD, "Ban%d" % i, 2000 + i * 400)
	await s.settle(dock, 8)
	var list: ChatMessageList = dock.list()
	list.scroll_vertical = 0
	await s.settle(dock, 3)
	assert_bool(list.is_at_bottom()).is_false()
	assert_bool(dock.new_pill().visible).is_false()
	_say(ChatFixtures.OTHER, "CaHeoVui07", 30000)
	await s.settle(dock, 3)
	assert_bool(dock.new_pill().visible).is_true()
	assert_str(dock.new_pill().text).is_equal("ui.chat.new_messages")
	assert_int(list.scroll_vertical).is_less(10)
	dock.new_pill().pressed.emit()
	await s.settle(dock, 30)
	assert_bool(list.is_at_bottom()).is_true()
	assert_bool(dock.new_pill().visible).is_false()


func test_no_pill_when_the_list_follows_the_newest_message() -> void:
	_say(ChatFixtures.OTHER, "CaHeoVui07", 3000)
	await s.settle(dock, 3)
	assert_bool(dock.new_pill().visible).is_false()


func test_quick_row_has_no_arrow_buttons_on_a_phone() -> void:
	var bar: ChipScroller = dock.composer().find_child("QuickBar", true, false) as ChipScroller
	dock.size = Vector2(320, 760)
	await s.settle(dock, 6)
	assert_bool(bar.overflows()).is_true()
	AppState.set_compact(true)
	await s.settle(dock, 6)
	assert_bool(bar.prev.visible).is_false()
	assert_bool(bar.next.visible).is_false()
	assert_bool(bar.scroll.follow_focus).is_true()
	for b: Node in dock.composer().quick_buttons():
		assert_str(String((b as Button).theme_type_variation)).is_equal("ChatQuickChip")


func test_mouse_wheel_scrolls_a_chip_row_sideways() -> void:
	var bar: ChipScroller = dock.composer().find_child("QuickBar", true, false) as ChipScroller
	dock.size = Vector2(320, 760)
	await s.settle(dock, 6)
	var before: int = bar.scroll.scroll_horizontal
	var wheel: InputEventMouseButton = InputEventMouseButton.new()
	wheel.button_index = MOUSE_BUTTON_WHEEL_DOWN
	wheel.pressed = true
	wheel.factor = 1.0
	bar.wheel(wheel)
	await s.settle(dock, 2)
	assert_int(bar.scroll.scroll_horizontal).is_greater(before)
