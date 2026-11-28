extends GdUnitTestSuite
## F135-AC-16, AC-17 (client part) — T025, T028 (STUDENT_GAME_UX_CORE S01d): "Mã khôi phục của em" shows the code in
## groups of 4 in large type, "Phụ huynh hãy ghi lại hoặc chụp màn hình mã này", "Chép lại / chụp lại" guidance, "Đọc
## to" (reads the code character by character) and "Đã ghi lại mã" that must be ticked before going on. A replay
## (`recovery_code_redacted = true`) shows no code but a short note. The code is never written to disk or a log.

var _spoken: PackedStringArray = []


func before_test() -> void:
	_spoken.clear()
	ReadAloud.speaker = func(text: String) -> bool:
		_spoken.append(text)
		return true


func after_test() -> void:
	ReadAloud.speaker = Callable()


func _card() -> RecoveryCodeCard:
	var card: RecoveryCodeCard = auto_free(RecoveryCodeCard.new()) as RecoveryCodeCard
	add_child(card)
	return card


func test_code_in_large_groups_with_guidance_and_required_tick() -> void:
	Log.clear()
	var card: RecoveryCodeCard = _card()
	card.show_code("ABCD-EFGH-JKMN", false)
	await get_tree().process_frame
	var code: Label = card.find_child("RecoveryCode", true, false) as Label
	assert_str(code.text).is_equal("ABCD-EFGH-JKMN")
	assert_str(String(code.theme_type_variation)).is_equal("CountdownLabel")
	assert_int(code.auto_translate_mode).is_equal(Node.AUTO_TRANSLATE_MODE_DISABLED)
	assert_str(tr((card.find_child("CodeHint", true, false) as Label).text)) \
			.is_equal("Phụ huynh hãy ghi lại hoặc chụp màn hình mã này")
	assert_str(tr((card.find_child("CodeHowTo", true, false) as Label).text)).contains("Chép lại")
	var saved: CheckBox = card.find_child("CodeSaved", true, false) as CheckBox
	assert_bool(saved.button_pressed).is_false()
	assert_bool(card.acknowledged()).is_false()
	saved.button_pressed = true
	assert_bool(card.acknowledged()).is_true()
	(card.find_child("ReadCode", true, false) as Button).pressed.emit()
	assert_int(_spoken.size()).is_equal(1)
	assert_str(_spoken[0]).is_equal("A B C D, E F G H, J K M N")
	assert_bool(JSON.stringify(Log.entries()).contains("ABCD")).is_false()
	card.forget()
	assert_str(code.text).is_empty()


func test_replay_shows_no_code_but_a_note() -> void:
	var card: RecoveryCodeCard = _card()
	card.show_code("", true)
	await get_tree().process_frame
	assert_bool((card.find_child("RecoveryCode", true, false) as Label).visible).is_false()
	var note: Label = card.find_child("CodeRedacted", true, false) as Label
	assert_bool(note.visible).is_true()
	assert_str(tr(note.text)).contains("Tài khoản đã tạo")
	assert_bool(card.acknowledged()).override_failure_message("nothing to note down").is_true()


## A code that is not in the contract pattern is never shown (defensive parse).
func test_invalid_code_is_not_shown() -> void:
	var card: RecoveryCodeCard = _card()
	card.show_code("<b>ABCD</b>", false)
	assert_bool((card.find_child("RecoveryCode", true, false) as Label).visible).is_false()
	assert_bool((card.find_child("CodeRedacted", true, false) as Label).visible).is_true()
