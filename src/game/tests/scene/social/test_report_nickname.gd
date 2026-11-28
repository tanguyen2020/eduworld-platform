extends GdUnitTestSuite
## F136-AC-17 (T028; MODERATION §5, AGENTS R5, R16): the shared report sheet (chat message menu, "Người chơi cùng em",
## the friend profile, the match result) offers "Tên không phù hợp" (icon + words) right after "Báo cáo"; choosing it
## sends `createReport` with `target_type = user`, `reason = inappropriate_content` and `context.reported_field =
## nickname` (no nickname in the body — the server takes it from its projection), then the thanks + "Chặn".

var s: ChatSceneHarness = null


func before_test() -> void:
	s = ChatSceneHarness.new()
	await s.start()
	AppState.set_grade_band("g4_5")


func after_test() -> void:
	s.dispose()


func _dialogs(context: Dictionary) -> Array:
	var sheet: ChatSheet = auto_free(ChatSheet.new()) as ChatSheet
	add_child(sheet)
	var dialogs: ChatDialogs = ChatDialogs.new(sheet)
	dialogs.bind(s.chat, s.services.social, s.services.reports)
	dialogs.context = context
	return [sheet, dialogs]


func test_player_report_has_the_nickname_reason_and_sends_reported_field() -> void:
	var pair: Array = _dialogs({"match_id": ChatFixtures.MATCH_ID})
	var sheet: ChatSheet = pair[0] as ChatSheet
	var dialogs: ChatDialogs = pair[1] as ChatDialogs
	dialogs.open_report(ReportService.TARGET_USER, ChatFixtures.THIRD, "Mèo Mây 15", ChatFixtures.THIRD)
	var chip: Button = sheet.find_child("Reason_nickname", true, false) as Button
	assert_object(chip).is_not_null()
	assert_str(tr(chip.text)).is_equal("Tên không phù hợp")
	assert_object(chip.icon).is_not_null()
	# Second choice right after "Báo cáo": first chip of the sheet.
	assert_int(chip.get_index()).is_equal(0)
	chip.pressed.emit()
	sheet.footer_button(ChatDialogs.ACT_SEND).pressed.emit()
	await s.settle(sheet, 4)
	var rec: FakeHttp.Recorded = s.h.http.last(ChatFixtures.ROUTE_REPORT)
	assert_str(String(rec.body["target_type"])).is_equal("user")
	assert_str(String(rec.body["target_id"])).is_equal(ChatFixtures.THIRD)
	assert_str(String(rec.body["reason"])).is_equal("inappropriate_content")
	assert_dict(rec.body["context"] as Dictionary).is_equal({"match_id": ChatFixtures.MATCH_ID, "reported_field": "nickname"})
	assert_bool(JSON.stringify(rec.body).contains("Mèo Mây")).override_failure_message("no nickname sent").is_false()
	assert_bool(rec.body.has("note")).is_false()
	assert_str(String(dialogs.view)).is_equal("thanks")
	assert_object(sheet.footer_button(ChatDialogs.ACT_BLOCK)).is_not_null()


## From a message menu the nickname reason reports the sender (a user), not the message.
func test_message_report_with_the_nickname_reason_targets_the_sender() -> void:
	var pair: Array = _dialogs({"party_id": ChatFixtures.PARTY_ID})
	var sheet: ChatSheet = pair[0] as ChatSheet
	var dialogs: ChatDialogs = pair[1] as ChatDialogs
	var message_id: String = "0192f0a0-7b1c-7cde-8f00-00000000c0de"
	dialogs.open_report(ReportService.TARGET_MESSAGE, message_id, "Mèo Mây 15", ChatFixtures.OTHER)
	(sheet.find_child("Reason_nickname", true, false) as Button).pressed.emit()
	sheet.footer_button(ChatDialogs.ACT_SEND).pressed.emit()
	await s.settle(sheet, 4)
	var rec: FakeHttp.Recorded = s.h.http.last(ChatFixtures.ROUTE_REPORT)
	assert_str(String(rec.body["target_type"])).is_equal("user")
	assert_str(String(rec.body["target_id"])).is_equal(ChatFixtures.OTHER)
	assert_str(String((rec.body["context"] as Dictionary)["reported_field"])).is_equal("nickname")


## ReportService never sends `reported_field` for a message target or with another reason.
func test_report_service_keeps_reported_field_for_user_nickname_reports_only() -> void:
	var reports: ReportService = s.services.reports
	await reports.create_report(ReportService.TARGET_MESSAGE, ChatFixtures.OTHER, "spam", {"reported_field": "nickname"})
	assert_bool((s.h.http.last(ChatFixtures.ROUTE_REPORT).body as Dictionary).has("context")).is_false()
	await reports.report_nickname(ChatFixtures.OTHER, {"channel_id": "not-a-uuid"})
	var body: Dictionary = s.h.http.last(ChatFixtures.ROUTE_REPORT).body
	assert_dict(body).is_equal({"target_type": "user", "target_id": ChatFixtures.OTHER, "reason": "inappropriate_content",
		"context": {"reported_field": "nickname"}})
