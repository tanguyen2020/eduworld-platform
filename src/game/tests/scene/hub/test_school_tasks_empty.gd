extends GdUnitTestSuite
## F135-AC-28 (T034; STUDENT_GAME_UX §7 trạng thái chuẩn, FR-LMS-006): a student without school work — a self-registered
## student of the tenant `common` has none — sees on "Nhà trường giao" Mây with a friendly line inviting them to explore
## ("Em chưa có bài nhà trường giao. Mình cùng khám phá thế giới nhé!"), never an error or a "Thử lại". The same screen
## for every student (no branch on the account source, F135-AC-27).

const JOURNAL: String = "res://scenes/quest/QuestJournal.tscn"
const ROUTE: String = "GET /learning/my-assignments"

var h: AuthHarness = null
var _services: ServiceLocator = null
var _locale: String = ""


## F141: the flags before the test (school work is shown in the game for these F062/F064/F123 tests).
var _f141_flags: Dictionary = {}


func before_test() -> void:
	_f141_flags = AppState.feature_flags
	_locale = String(Settings.locale)
	Settings.set_locale("vi-VN", false)
	_services = AppState.services
	h = AuthHarness.create()
	await h.sign_in()
	AppState.services = ServiceLocator.new(h.api, AppState, h.clock)
	AssignmentFixtures.show_in_game()


func after_test() -> void:
	h.dispose()
	AppState.services = _services
	Settings.set_locale(_locale, false)
	AppState.feature_flags = _f141_flags


func test_empty_school_tasks_show_cloudy_and_an_invitation_to_explore() -> void:
	h.http.reply(ROUTE, 200, AssignmentFixtures.empty())
	var runner: GdUnitSceneRunner = scene_runner(JOURNAL)
	await runner.simulate_frames(1)
	var journal: Control = runner.scene() as Control
	journal.call("open", {"tab": "assigned"})
	await runner.simulate_frames(6)
	var coach: Control = journal.find_child("EmptyCoach", true, false) as Control
	assert_object(coach).is_not_null()
	assert_bool(coach.is_visible_in_tree()).is_true()
	assert_object(coach.find_child("Mascot", true, false)).is_not_null()
	var line: Label = coach.find_child("EmptyLine", true, false) as Label
	assert_str(tr(line.text)).is_equal("Em chưa có bài nhà trường giao. Mình cùng khám phá thế giới nhé!")
	assert_bool((journal.find_child("Retry", true, false) as Control).visible).is_false()
	# With school work the coach hides.
	h.http.reply(ROUTE, 200, AssignmentFixtures.two())
	journal.call("open", {"tab": "assigned"})
	await runner.simulate_frames(6)
	assert_bool(coach.is_visible_in_tree()).is_false()
	var source: String = FileAccess.get_file_as_string("res://scenes/quest/quest_journal.gd")
	assert_bool(source.contains("account_source")).is_false()
