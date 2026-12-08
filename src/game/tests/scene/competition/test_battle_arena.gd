extends GdUnitTestSuite
## T017, T019, T020, T022, T023, T026, T027 (F109-AC-05, AC-06, AC-08…AC-16; TC-CMP-003…007, TC-PERF-018; F119-AC-01…03,
## AC-14): the battle screen on the contract fixtures —
## - the snapshot draws the header (both nicknames, server scores, "Câu 1/3") and the question with the F063 renderer;
## - a tap sends one `battle.answer.submit`, every tile locks and "Đã ghi nhận" shows; ✓ / ✗ in words and the points only
##   after `battle.answer.evaluated`; "Thưởng tốc độ" only when `time_bonus > 0`; the speed hint only when the server's
##   `speed_bonus_enabled` is true (countdown), never while it is false;
## - lớp 1–3: no number of seconds, answer tiles ≥ 64 dp; lớp 4–9: the seconds;
## - team battle: team scores, "Lượt chính của em" and a star on each team's primary player from `primary_user_ids`;
## - the match chat opens on the server's `chat_channel_ids` (team + match in a team battle);
## - the loss-streak `encouragement` of the server: Mây's line with the subject and topic names;
## - "Đối thủ đang kết nối lại…" until the grace, the pause overlay; the 3D world is suspended while open;
## - the match chat is always there (no off switch), shrinks to its 2-line strip while a question is on screen;
## - the result: encouraging outcome, points, tier in words (never a rating number), cancelled = "Trận đã hủy", the
##   Báo cáo / Chặn row for the opponent (never the robot).

var s: CompetitionSceneHarness = null
var arena: BattleArena = null
var shown: int = 0
var hidden: int = 0
var _autostart: bool = true


func before() -> void:
	_autostart = AuthService.autostart
	AuthService.autostart = false


func after() -> void:
	AuthService.autostart = _autostart


func before_test() -> void:
	s = CompetitionSceneHarness.new()
	await s.start("g4_5")
	shown = 0
	hidden = 0
	EventBus.question_shown.connect(_on_shown)
	EventBus.question_hidden.connect(_on_hidden)


func after_test() -> void:
	EventBus.question_shown.disconnect(_on_shown)
	EventBus.question_hidden.disconnect(_on_hidden)
	if arena != null:
		if arena.visible:
			arena.close()
		arena.free()
		arena = null
	s.dispose()


func _on_shown() -> void:
	shown += 1


func _on_hidden() -> void:
	hidden += 1


func _open(match_id: String = CompetitionFixtures.MATCH_ID, mode: String = "battle_1v1") -> void:
	arena = (load("res://scenes/competition/BattleArena.tscn") as PackedScene).instantiate() as BattleArena
	arena.services = s.services
	arena.theme = AppState.theme_service.current_theme
	add_child(arena)
	arena.size = Vector2(1280, 720)
	arena.open({"match_id": match_id, "mode": mode})
	for i: int in 6:
		await await_idle_frame()


func _frames(n: int = 4) -> void:
	for i: int in n:
		await await_idle_frame()


func _question_snapshot() -> void:
	var snap: Dictionary = s.ws("battle.state.snapshot", "question_1v1")
	snap["deadline_at"] = s.services.battle.now_ms() + 15000
	s.push("battle.state.snapshot", snap)
	await _frames()


func _tiles() -> Array[Button]:
	var out: Array[Button] = []
	for node: Node in arena.question_area().find_children("*", "Button", true, false):
		if (node as Button).theme_type_variation.begins_with("AnswerTile"):
			out.append(node as Button)
	return out


func test_snapshot_draws_header_and_question_and_suspends_the_world() -> void:
	await _open()
	assert_bool(QualityManager.suspend_reasons.has(BattleArena.SUSPEND_REASON)).is_true()
	await _question_snapshot()
	assert_str(arena.header().progress_text()).is_equal(tr("ui.arena.battle.progress").format({"n": 1, "total": 3}))
	var sides: String = " ".join(arena.header().side_texts())
	assert_str(sides).contains("CaHeoVui07")
	assert_int(_tiles().size()).is_equal(4)
	assert_bool(arena.question_on()).is_true()
	assert_int(shown).is_equal(1)
	assert_str(arena.header().seconds_text()).is_not_empty()


func test_one_tap_sends_one_answer_locks_and_shows_recorded() -> void:
	await _open()
	await _question_snapshot()
	arena.choose(1)
	await _frames()
	arena.choose(2)
	await _frames()
	var sent: Array[Dictionary] = s.rt.peer().sent_of(BattleClient.CMD_SUBMIT)
	assert_int(sent.size()).is_equal(1)
	assert_dict((sent[0]["payload"] as Dictionary)["response"] as Dictionary).is_equal({"option_id": "o_b"})
	assert_str(arena.status_text()).is_equal(tr("ui.arena.battle.recorded"))
	assert_bool(arena.question.is_input_locked()).is_true()
	# No verdict before the server's evaluation.
	assert_bool(arena.reveal().visible).is_false()
	for b: Button in _tiles():
		assert_int(QuestionRendererBase.tile_verdict(b)).is_not_equal(AnswerBadge.Verdict.CORRECT)


func test_verdict_in_words_and_speed_bonus_only_when_sent() -> void:
	await _open()
	await _question_snapshot()
	s.push_example("battle.answer.evaluated", "no_bonus")
	await _frames()
	assert_str(arena.reveal().verdict_text()).is_equal(tr("ui.arena.reveal.correct"))
	assert_bool(arena.reveal().bonus_visible()).is_false()
	s.push_example("battle.answer.evaluated", "correct_bonus")
	await _frames()
	assert_bool(arena.reveal().bonus_visible()).is_true()
	s.push_example("battle.answer.evaluated", "incorrect")
	await _frames()
	assert_str(arena.reveal().verdict_text()).is_equal(tr("ui.arena.reveal.try"))
	s.push_example("battle.question.revealed", "battle_1v1")
	await _frames()
	assert_bool(arena.question_on()).is_false()
	assert_int(hidden).is_greater_equal(1)


func test_no_speed_hint_while_the_bonus_is_off() -> void:
	await _open()
	var countdown: Dictionary = s.ws("battle.countdown.started", "battle_1v1")
	countdown["speed_bonus_enabled"] = false
	countdown["starts_at"] = s.services.battle.now_ms() + 3000
	s.push("battle.countdown.started", countdown)
	await _frames()
	assert_bool(arena.speed_hint_visible()).is_false()
	var snap: Dictionary = s.ws("battle.state.snapshot", "question_1v1")
	snap["speed_bonus_enabled"] = false
	snap["deadline_at"] = s.services.battle.now_ms() + 15000
	s.push("battle.state.snapshot", snap)
	await _frames()
	# Every visible word of the match screen outside the chat (the chat's own "tin nhắn nhanh" is quick messages).
	var words: String = " ".join(arena.find_children("*", "Label", true, false).filter(
			func(n: Node) -> bool: return (n as Label).is_visible_in_tree() and not arena.chat_dock().is_ancestor_of(n)).map(
			func(n: Node) -> String: return tr((n as Label).text))).to_lower()
	for hint: String in ["nhanh", "tốc độ", "fast", "speed"]:
		assert_str(words).not_contains(hint)


func test_speed_hint_shows_in_the_countdown_only_when_the_server_enables_it() -> void:
	await _open()
	var countdown: Dictionary = s.ws("battle.countdown.started", "battle_1v1")
	countdown["starts_at"] = s.services.battle.now_ms() + 3000
	s.push("battle.countdown.started", countdown)
	await _frames()
	assert_bool(bool(countdown["speed_bonus_enabled"])).is_true()
	assert_bool(arena.speed_hint_visible()).is_true()
	assert_str(arena.countdown_text()).is_not_empty()
	# The question takes the stage: the hint steps back (the answers are what matter now).
	await _question_snapshot()
	assert_bool(arena.speed_hint_visible()).is_false()


func test_grade_1_3_has_no_seconds_and_big_tiles() -> void:
	AppState.set_grade_band("g1_3")
	await _open()
	await _question_snapshot()
	arena.advance(0.1)
	assert_bool(arena.header().seconds_visible()).is_false()
	for b: Button in _tiles():
		assert_float(b.size.y).is_greater_equal(64.0)


func test_team_battle_scores_and_primary_marker() -> void:
	await _open(CompetitionFixtures.TEAM_MATCH_ID, "team_battle")
	var snap: Dictionary = s.ws("battle.state.snapshot", "team_battle")
	snap["primary_user_ids"] = [s.self_id]
	s.push("battle.state.snapshot", snap)
	await _frames()
	var sides: String = " ".join(arena.header().side_texts())
	assert_str(sides).contains(tr("ui.arena.battle.my_team"))
	assert_str(sides).contains(tr("ui.arena.battle.score").format({"score": "390"}))
	assert_str(arena.header().role_text()).is_equal(tr("ui.arena.battle.role_primary"))
	assert_array(arena.header().primary_names()).is_equal(PackedStringArray(["MeoXanh42"]))
	# A player away is said in words by the banner.
	arena.advance(0.1)
	assert_str(arena.banner_text()).contains("SaoBang09")


func test_opponent_reconnecting_banner_and_pause_overlay() -> void:
	await _open()
	await _question_snapshot()
	var st: Dictionary = s.ws("battle.participant.status_changed", "opponent_disconnected")
	st["grace_until"] = s.services.battle.now_ms() + 20000
	s.push("battle.participant.status_changed", st)
	arena.advance(0.1)
	assert_str(arena.banner_text()).contains("CaHeoVui07")
	s.push_example("battle.match.paused", "server_failover")
	await _frames()
	assert_bool(arena.pause_visible()).is_true()
	s.push_example("battle.match.resumed", "replay")
	await _frames()
	assert_bool(arena.pause_visible()).is_false()
	assert_bool(arena.question_on()).is_true()


func test_match_chat_is_always_there_and_shrinks_during_a_question() -> void:
	await _open()
	await _question_snapshot()
	await _frames(8)
	var dock: ChatDock = arena.chat_dock()
	assert_bool(dock.is_visible_in_tree()).is_true()
	assert_str(String(dock.context_kind)).is_equal("match")
	assert_int(dock.channel_ids.size()).is_greater_equal(1)
	assert_int(dock.mode).is_equal(ChatDock.Mode.MINI)
	# The 2-line strip sits beside the header (never over the answers), the question takes the whole width below.
	assert_bool(arena.strip_slot().is_ancestor_of(dock)).is_true()
	assert_bool(dock.get_global_rect().intersects(arena.question_area().get_global_rect())).is_false()
	for name: String in dock.control_names():
		assert_str(name.to_lower()).not_contains("disable")
		assert_str(name.to_lower()).not_contains("off")
	s.push_example("battle.question.revealed", "battle_1v1")
	await _frames()
	assert_int(dock.mode).is_not_equal(ChatDock.Mode.MINI)
	# Between questions the chat is the right column again.
	assert_bool(arena.chat_column().is_ancestor_of(dock)).is_true()
	assert_bool(arena.chat_column().visible).is_true()


func test_result_win_points_tier_in_words_and_safety_row() -> void:
	await _open()
	await _question_snapshot()
	s.services.matchmaking.last_search = {"mode": "battle_1v1", "subject_id": CompetitionFixtures.MATH, "topic_id": ""}
	s.push_example("battle.match.ended", "win")
	await _frames(12)
	var r: MatchResultView = arena.result_view()
	assert_bool(r.visible).is_true()
	assert_str(r.outcome_key()).is_equal("ui.arena.result.win")
	var text: String = " ".join(r.texts())
	assert_str(text).contains(tr("ui.arena.result.points").format({"points": "12"}))
	assert_str(r.tier_text()).contains("Bạc II")
	assert_object(RegEx.create_from_string("\\b1[0-9]{3}\\b").search(text + r.tier_text())).is_null()
	assert_int(r.safety().player_count()).is_equal(1)
	assert_object(r.safety().report_button(CompetitionFixtures.OPPONENT)).is_not_null()
	assert_bool(r.again_button().visible).is_true()
	assert_bool(arena.question_on()).is_false()


func test_result_loss_is_encouraging_and_cancelled_says_not_counted() -> void:
	await _open()
	await _question_snapshot()
	s.push_example("battle.match.ended", "loss")
	await _frames(8)
	assert_str(arena.result_view().outcome_key()).is_equal("ui.arena.result.not_won")
	var words: String = " ".join(arena.result_view().texts()).to_lower()
	for harsh: String in ["thua", "kém", "lose", "loser"]:
		assert_str(words).not_contains(harsh)
	arena.close()
	await _open()
	await _question_snapshot()
	s.push_example("battle.match.ended", "cancelled")
	await _frames(8)
	assert_str(arena.result_view().outcome_key()).is_equal("ui.arena.result.void")
	assert_bool(arena.result_view().again_button().visible).is_false()


func test_report_from_the_result_uses_the_f119_sheet_with_the_match_context() -> void:
	await _open()
	await _question_snapshot()
	s.push_example("battle.match.ended", "win")
	await _frames(8)
	var r: MatchResultView = arena.result_view()
	r.safety().report_button(CompetitionFixtures.OPPONENT).pressed.emit()
	await _frames()
	assert_str(String(r.dialogs().view)).is_equal("report")
	assert_str(String(r.dialogs().context["match_id"])).is_equal(CompetitionFixtures.MATCH_ID)


## T049 (F109-AC-16, owner 2026-11-29: keep `note`): the arena report sheet has an optional note with a counter, blocks
## typing past `ReportCreate.note` maxLength, sends `note` once with the reason and the match context, and never shows
## the words back (the thanks sheet, the result screen); a new report starts empty.
func test_result_report_sends_the_optional_note_with_a_counter_and_never_shows_it_back() -> void:
	await _open()
	await _question_snapshot()
	s.push_example("battle.match.ended", "win")
	await _frames(8)
	var r: MatchResultView = arena.result_view()
	r.safety().report_button(CompetitionFixtures.OPPONENT).pressed.emit()
	await _frames()
	var d: ChatDialogs = r.dialogs()
	var field: LineEdit = d.note_field()
	assert_object(field).is_not_null()
	assert_int(field.max_length).is_equal(ReportService.NOTE_MAX_LENGTH)
	assert_str(field.placeholder_text).is_equal("ui.report.note.placeholder")
	assert_str(d.note_counter_text()).is_equal(_counter(0))
	var words: String = "Bạn ấy nói lời không hay"
	field.text = words
	field.text_changed.emit(words)
	assert_str(d.note_counter_text()).is_equal(_counter(words.length()))
	(r.find_child("Reason_bullying", true, false) as Button).pressed.emit()
	d.sheet.footer_button(ChatDialogs.ACT_SEND).pressed.emit()
	await _frames(6)
	assert_int(s.h.http.count(CompetitionFixtures.ROUTE_REPORT)).is_equal(1)
	var rec: FakeHttp.Recorded = s.h.http.last(CompetitionFixtures.ROUTE_REPORT)
	assert_dict(rec.body).is_equal({"target_type": "user", "target_id": CompetitionFixtures.OPPONENT, "reason": "bullying",
		"note": words, "context": {"match_id": CompetitionFixtures.MATCH_ID}})
	assert_str(String(d.view)).is_equal("thanks")
	for l: Label in _labels(r):
		assert_str(tr(l.text)).not_contains(words)
	# The next report of the same screen starts with an empty note.
	d.sheet.footer_button(ChatSheet.CANCEL).pressed.emit()
	r.safety().report_button(CompetitionFixtures.OPPONENT).pressed.emit()
	await _frames()
	assert_str(d.note_field().text).is_equal("")


func test_result_report_without_a_note_sends_no_note() -> void:
	await _open()
	await _question_snapshot()
	s.push_example("battle.match.ended", "win")
	await _frames(8)
	var r: MatchResultView = arena.result_view()
	r.safety().report_button(CompetitionFixtures.OPPONENT).pressed.emit()
	await _frames()
	(r.find_child("Reason_cheating", true, false) as Button).pressed.emit()
	r.dialogs().sheet.footer_button(ChatDialogs.ACT_SEND).pressed.emit()
	await _frames(6)
	var body: Dictionary = s.h.http.last(CompetitionFixtures.ROUTE_REPORT).body
	assert_bool(body.has("note")).is_false()
	assert_str(String(body["reason"])).is_equal("cheating")


## The report limit (429 RATE_LIMITED, SECURITY_ARCHITECTURE §14): the sheet closes and the result screen says "try
## again later, tell a trusted adult now" above its buttons (before: the sheet closed and nothing was said); sent once.
func test_result_report_over_the_limit_says_try_later_above_the_buttons() -> void:
	await _open()
	await _question_snapshot()
	s.push_example("battle.match.ended", "win")
	await _frames(8)
	s.h.http.clear(CompetitionFixtures.ROUTE_REPORT).reply(CompetitionFixtures.ROUTE_REPORT, 429,
			AuthHarness.problem(429, "RATE_LIMITED"), {"Retry-After": "3600"})
	var r: MatchResultView = arena.result_view()
	assert_str(r.notice_text()).is_empty()
	r.safety().report_button(CompetitionFixtures.OPPONENT).pressed.emit()
	await _frames()
	(r.find_child("Reason_bullying", true, false) as Button).pressed.emit()
	r.dialogs().sheet.footer_button(ChatDialogs.ACT_SEND).pressed.emit()
	await _frames(6)
	assert_int(s.h.http.count(CompetitionFixtures.ROUTE_REPORT)).is_equal(1)
	assert_str(String(r.dialogs().view)).is_not_equal("thanks")
	assert_str(r.notice_text()).is_equal(tr("ui.chat.report.rate_limited"))
	assert_bool(r.back_button().is_visible_in_tree()).is_true()


func _counter(n: int) -> String:
	return tr("ui.report.note.counter").format({"n": LocaleFormat.number(n), "max": LocaleFormat.number(ReportService.NOTE_MAX_LENGTH)})


func _labels(root: Node) -> Array[Label]:
	var out: Array[Label] = []
	for n: Node in root.find_children("*", "Label", true, false):
		out.append(n as Label)
	return out


func test_team_battle_marks_each_teams_primary_player_and_opens_both_chat_channels() -> void:
	await _open(CompetitionFixtures.TEAM_MATCH_ID, "team_battle")
	var snap: Dictionary = s.ws("battle.state.snapshot", "team_battle")
	snap["deadline_at"] = s.services.battle.now_ms() + 15000
	s.push("battle.state.snapshot", snap)
	await _frames(8)
	# The server named one primary player per team for this question (a1 = the student, a2 = the other team).
	var names: PackedStringArray = arena.header().primary_names()
	assert_array(names).contains_exactly_in_any_order(PackedStringArray(["MeoXanh42", "CaHeoVui07"]))
	assert_str(arena.header().role_text()).is_equal(tr("ui.arena.battle.role_primary"))
	# The chat ids are the server's: the student's team channel first, then the whole match.
	var ids: Dictionary = snap["chat_channel_ids"] as Dictionary
	assert_array(arena.chat_dock().channel_ids).is_equal(PackedStringArray([String(ids["team"]), String(ids["match"])]))


func test_match_chat_uses_the_assigned_channel_before_the_snapshot() -> void:
	s.push_example("matchmaking.match.assigned", "battle_1v1")
	await _open()
	assert_array(arena.chat_dock().channel_ids).is_equal(PackedStringArray(["5bc7f014-e25a-5bc9-b357-7c1090ed139b"]))


func test_loss_streak_encouragement_names_the_subject_and_topic() -> void:
	await _open()
	await _question_snapshot()
	var ended: Dictionary = s.ws("battle.match.ended", "loss_streak_encouragement")
	# The fixture student lost this one; the topic is one of the subject's topics (listTopics).
	(ended["encouragement"] as Dictionary)["topic_id"] = "0193b0a0-0000-7000-8000-000000000611"
	s.push("battle.match.ended", ended)
	await _frames(12)
	var line: String = arena.result_view().encouragement_text()
	assert_str(line).is_equal(tr("ui.competition.encouragement.loss_streak_review").format({"subject": "Toán",
		"topic": "Phép nhân"}))
	# Without a topic the sentence names the subject only; nothing about how many matches were lost.
	arena.close()
	await _open()
	await _question_snapshot()
	var no_topic: Dictionary = s.ws("battle.match.ended", "loss_streak_encouragement")
	(no_topic["encouragement"] as Dictionary).erase("topic_id")
	s.push("battle.match.ended", no_topic)
	await _frames(12)
	line = arena.result_view().encouragement_text()
	assert_str(line).is_equal(tr("ui.competition.encouragement.loss_streak_review.subject").format({"subject": "Toán"}))
	for word: String in ["3", "thua", "lose"]:
		assert_str(line.to_lower()).not_contains(word)
	# A match end without the field shows no extra line.
	arena.close()
	await _open()
	await _question_snapshot()
	s.push_example("battle.match.ended", "loss")
	await _frames(8)
	assert_str(arena.result_view().encouragement_text()).is_empty()
