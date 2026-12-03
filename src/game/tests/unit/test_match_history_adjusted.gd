extends GdUnitTestSuite
## T039 / T041 (F142-AC-26, F142-AC-27; ANTI_CHEAT §9.1, SOCIAL_SYSTEM §8, AGENTS R14/R16, ADR-0056): a voided match
## reaches the student as one neutral sentence and one neutral flag —
## - the notification text `ui.notification.match_result_adjusted` and the history label `ui.arena.history.adjusted`
##   exist in vi and en (translation files, never a literal in a scene/script) and accuse nobody (no "gian lận"/cheat);
## - `MatchRecord.result_adjusted` is read from the server field (`listMyMatches` / `getMatch`), false when absent;
## - the history card and the detail show "Đã điều chỉnh" only when the server says so;
## - the `match_result_adjusted` notification (AsyncAPI example) is a known kind, shows the translated sentence and its
##   deep link `open_match_history` opens the arena on the history tab with the detail of that match.

const PoFileScript := preload("res://tools/lib/po_file.gd")
const KEY_NOTICE: String = "ui.notification.match_result_adjusted"
const KEY_LABEL: String = "ui.arena.history.adjusted"
## ANTI_CHEAT §9.1 (owner sentence, F142 Clarifications).
const VI_NOTICE: String = "Một trận đấu em tham gia đã được kiểm tra lại, nên kết quả và điểm của trận đó đã được điều chỉnh. Hãy tiếp tục thi đấu công bằng và vui vẻ nhé!"
const ACCUSING: PackedStringArray = ["gian lận", "vi phạm", "phạt", "cheat", "violat", "punish", "ban"]
const NOTIFICATION_FIXTURE: String = "res://tests/fixtures/contract/asyncapi/notification.item.created.match_result_adjusted.json"

var s: CompetitionSceneHarness = null
var screen: ArenaScreen = null
var _autostart: bool = true
var _locale: String = ""


func before() -> void:
	_autostart = AuthService.autostart
	AuthService.autostart = false


func after() -> void:
	AuthService.autostart = _autostart


func before_test() -> void:
	_locale = String(Settings.locale)


func after_test() -> void:
	if screen != null:
		screen.free()
		screen = null
	if s != null:
		s.dispose()
		s = null
	Settings.set_locale(_locale, false)


func _start() -> void:
	s = CompetitionSceneHarness.new()
	await s.start("g4_5")


## `listMyMatches` with the first (completed) match adjusted by the server; the second keeps the field absent.
func _adjusted_history() -> void:
	var page: Dictionary = CompetitionFixtures.openapi("listMyMatches.200", s.self_id)
	((page["data"] as Array)[0] as Dictionary)["result_adjusted"] = true
	s.h.http.clear(CompetitionFixtures.ROUTE_MATCHES).reply(CompetitionFixtures.ROUTE_MATCHES, 200, page)
	var detail: Dictionary = CompetitionFixtures.openapi("getMatch.200", s.self_id)
	detail["result_adjusted"] = true
	s.h.http.clear(CompetitionFixtures.ROUTE_MATCH).reply(CompetitionFixtures.ROUTE_MATCH, 200, detail)


func _open(args: Dictionary) -> void:
	screen = (load("res://scenes/competition/ArenaScreen.tscn") as PackedScene).instantiate() as ArenaScreen
	screen.services = s.services
	add_child(screen)
	await screen.open(args)
	for i: int in 10:
		await await_idle_frame()


static func _texts(root: Node) -> PackedStringArray:
	var out: PackedStringArray = []
	for node: Node in root.find_children("*", "Label", true, false):
		var l: Label = node as Label
		if l.is_visible_in_tree():
			out.append(l.tr(l.text) if l.can_auto_translate() else l.text)
	return out


func test_translation_keys_exist_in_vi_and_en_and_accuse_nobody() -> void:
	var vi: Dictionary = PoFileScript.parse(FileAccess.get_file_as_string("res://locale/vi.po"))
	var en: Dictionary = PoFileScript.parse(FileAccess.get_file_as_string("res://locale/en.po"))
	for key: String in [KEY_NOTICE, KEY_LABEL]:
		assert_str(String(vi.get(key, ""))).override_failure_message("vi " + key).is_not_empty()
		assert_str(String(en.get(key, ""))).override_failure_message("en " + key).is_not_empty()
		for word: String in ACCUSING:
			assert_str(String(vi[key]).to_lower()).not_contains(word)
			assert_str(String(en[key]).to_lower()).not_contains(word)
	assert_str(String(vi[KEY_NOTICE])).is_equal(VI_NOTICE)
	assert_str(String(vi[KEY_LABEL])).is_equal("Đã điều chỉnh")
	# No placeholder: the same sentence for every participant (no nickname, no reason — F142-AC-26).
	assert_str(String(vi[KEY_NOTICE])).not_contains("{")
	assert_str(String(en[KEY_NOTICE])).not_contains("{")


func test_texts_are_keys_not_literals_in_the_client() -> void:
	for path: String in ["res://scenes/competition/match_history_view.gd", "res://scripts/notifications/models/notification_model.gd",
			"res://scripts/notifications/notification_service.gd", "res://scenes/competition/arena_screen.gd",
			"res://scripts/competition/models/match_record.gd"]:
		var src: String = FileAccess.get_file_as_string(path)
		assert_str(src).override_failure_message(path).not_contains("Đã điều chỉnh")
		assert_str(src).override_failure_message(path).not_contains("kiểm tra lại")
	assert_str(FileAccess.get_file_as_string("res://scenes/competition/match_history_view.gd")).contains(KEY_LABEL)
	assert_bool(KEY_NOTICE in NotificationModel.MESSAGE_KEYS).is_true()


func test_match_record_reads_the_server_flag() -> void:
	var page: Dictionary = CompetitionFixtures.openapi("listMyMatches.200")
	var raw: Dictionary = ((page["data"] as Array)[0] as Dictionary).duplicate(true)
	raw.erase("result_adjusted")
	assert_bool(MatchRecord.from_dict(raw).result_adjusted).is_false()
	raw["result_adjusted"] = true
	assert_bool(MatchRecord.from_dict(raw).result_adjusted).is_true()
	raw["result_adjusted"] = "true"
	assert_bool(MatchRecord.from_dict(raw).result_adjusted).is_false()
	raw["result_adjusted"] = false
	assert_bool(MatchRecord.from_dict(raw).result_adjusted).is_false()


func test_history_card_and_detail_show_the_label_only_from_the_server_field() -> void:
	Settings.set_locale("vi-VN", false)
	await _start()
	_adjusted_history()
	await _open({"tab": ArenaScreen.TAB_HISTORY})
	var view: MatchHistoryView = screen.history()
	var cards: Array[Node] = view.cards()
	assert_int(cards.size()).is_equal(2)
	var adjusted: Label = cards[0].find_child("Adjusted", true, false) as Label
	assert_object(adjusted).is_not_null()
	assert_str(adjusted.text).is_equal(KEY_LABEL)
	assert_str(adjusted.tr(adjusted.text)).is_equal("Đã điều chỉnh")
	assert_object(cards[1].find_child("Adjusted", true, false)).is_null()
	# The card never tells why or who (R16): only the flag.
	var words: String = " ".join(_texts(cards[0]))
	for word: String in ACCUSING:
		assert_str(words.to_lower()).not_contains(word)
	await view.open_detail(CompetitionFixtures.MATCH_ID)
	assert_bool(view.detail_visible()).is_true()
	assert_bool("Đã điều chỉnh" in view.detail_texts()).is_true()
	Settings.set_locale("en-US", false)
	await await_idle_frame()
	assert_str(adjusted.tr(adjusted.text)).is_equal("Adjusted")


func test_history_without_the_flag_has_no_label() -> void:
	await _start()
	await _open({"tab": ArenaScreen.TAB_HISTORY})
	var view: MatchHistoryView = screen.history()
	for card: Node in view.cards():
		assert_object(card.find_child("Adjusted", true, false)).is_null()
	await view.open_detail(CompetitionFixtures.MATCH_ID)
	assert_bool(view.detail_texts().has(tr(KEY_LABEL))).is_false()


func test_notification_is_neutral_and_opens_the_match_history() -> void:
	Settings.set_locale("vi-VN", false)
	await _start()
	var env: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(NOTIFICATION_FIXTURE)) as Dictionary
	var item: NotificationModel = NotificationModel.from_dict(env["payload"])
	assert_object(item).is_not_null()
	assert_bool(item.is_known_kind()).is_true()
	assert_bool(item.params.is_empty()).is_true()
	assert_str(item.display_text()).is_equal(VI_NOTICE)
	var n: NotificationService = s.services.notifications
	assert_bool(n.can_open(item)).is_true()
	var opened: Array = []
	var sink: Callable = func(screen_id: StringName, args: Dictionary) -> void: opened.append([screen_id, args])
	EventBus.ui_requested.connect(sink)
	var ok: bool = n.open(item)
	EventBus.ui_requested.disconnect(sink)
	assert_bool(ok).is_true()
	assert_int(opened.size()).is_equal(1)
	assert_str(String(opened[0][0])).is_equal("arena")
	var args: Dictionary = opened[0][1] as Dictionary
	assert_str(String(args.get("tab", ""))).is_equal(ArenaScreen.TAB_HISTORY)
	assert_str(String(args.get("id", ""))).is_equal(CompetitionFixtures.MATCH_ID)
	# The deep link lands on the detail of that match, with the neutral flag.
	_adjusted_history()
	await _open(args)
	assert_str(screen.tab).is_equal(ArenaScreen.TAB_HISTORY)
	assert_bool(screen.history().detail_visible()).is_true()
	assert_bool("Đã điều chỉnh" in screen.history().detail_texts()).is_true()
	assert_str(s.h.http.last(CompetitionFixtures.ROUTE_MATCH).path).contains(CompetitionFixtures.MATCH_ID)


func test_inbox_icon_exists_for_the_kind() -> void:
	var src: String = FileAccess.get_file_as_string("res://scenes/ui/notifications/notification_inbox.gd")
	assert_str(src).contains("\"match_result_adjusted\"")
