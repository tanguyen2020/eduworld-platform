extends GdUnitTestSuite
## F137-AC-20 (TC-UI-016): chat never rings; a new inbox notification (F123) rings `ui_notify` once with its toast while
## the app is open and not in an exam; the service never asks for a toast when "Hiện thông báo nhỏ khi đang chơi" is
## off, so nothing rings then; nothing rings in the background.


func test_the_hud_toast_rings_once() -> void:
	var hud_text: String = FileAccess.get_file_as_string("res://scenes/ui/hud/main_hud.gd")
	var body: String = hud_text.get_slice("func _on_toast_requested", 1).get_slice("\nfunc ", 0)
	assert_int(body.count("ui_notify")).is_equal(1)


func test_chat_never_rings() -> void:
	var dir: String = "res://scenes/chat"
	for f: String in DirAccess.get_files_at(dir):
		if f.ends_with(".gd"):
			var text: String = FileAccess.get_file_as_string(dir.path_join(f))
			assert_str(text).override_failure_message(f).not_contains("ui_notify")
			assert_str(text).override_failure_message(f).not_contains("AudioDirector")


func test_chime_rules() -> void:
	var d: Node = AudioHarness.director(self)
	assert_bool(bool(d.call("play_ui", &"ui_notify"))).is_true()
	# Once: the same notification sound never repeats within the guard (no reminder loop).
	assert_bool(bool(d.call("play_ui", &"ui_notify"))).is_false()
	await get_tree().create_timer(0.1).timeout
	d.call("set_blocking_activity", &"exam")
	assert_bool(bool(d.call("play_ui", &"ui_notify"))).is_false()
	d.call("set_blocking_activity", &"")
	d.call("set_background", true)
	assert_bool(bool(d.call("play_ui", &"ui_notify"))).is_false()
	d.free()


## TEST DOUBLE: Settings with the popups switch off.
class PopupsOff:
	var notification_popups: bool = false


func test_popups_off_means_no_toast_so_no_chime() -> void:
	var service: NotificationService = NotificationService.new(null, null, PopupsOff.new())
	var asked: Array[int] = [0]
	service.toast_requested.connect(func(_m: NotificationModel) -> void: asked[0] += 1)
	service.handle_message(NotificationService.MSG_CREATED, {"notification_id": "0190a0a0-0000-7000-8000-000000000001",
		"kind": NotificationService.POPUP_KINDS[0], "message_code": "x"})
	assert_int(asked[0]).is_equal(0)
	assert_int(service.unread_count).is_equal(1)
