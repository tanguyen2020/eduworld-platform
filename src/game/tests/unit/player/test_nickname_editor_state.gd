extends GdUnitTestSuite
## F136-AC-01, AC-02, AC-03, AC-05, AC-06 (client part) — T019 (CHARACTER_SYSTEM §5.3, STUDENT_GAME_UX_CORE S02): the
## nickname editor of the name step and of "Hồ sơ của em". Client checks are friendly hints only (length after trimming
## and joining spaces, letters / digits / single spaces, at most `nickname_max_digits` digits, at least one letter): they
## dim "Tiếp" but never decide — there is no word list or moderation in the client (R1, R5, R15). A chip of
## `suggestNicknames` sends `nickname_option_id`; editing the chip text sends the typed `nickname` instead (never both).
## Server refusals map to one generic friendly message per code, never a reason or the matched word.

var h: AuthHarness = null
var profiles: ProfileService = null


func before_test() -> void:
	h = AuthHarness.create()
	await h.sign_in()
	ProfileFixtures.script_first_time(h.http)
	profiles = ProfileService.new(h.api)


func after_test() -> void:
	h.dispose()


func _option(id: String, nick: String) -> NicknameOption:
	var o: NicknameOption = NicknameOption.new()
	o.option_id = id
	o.nickname = nick
	return o


func test_hints_cover_length_characters_digits_and_letters() -> void:
	var e: NicknameEditorState = NicknameEditorState.new()
	assert_bool(e.can_submit(0)).is_false()
	assert_str(e.hint_key()).is_empty()
	e.set_text("Mn")
	assert_str(e.hint_key()).is_equal(NicknameEditorState.HINT_SHORT)
	assert_bool(e.can_submit(0)).is_false()
	e.set_text("Siêu Nhân 123456")
	assert_str(e.hint_key()).is_equal(NicknameEditorState.HINT_DIGITS)
	e.set_text("1234")
	assert_str(e.hint_key()).is_equal(NicknameEditorState.HINT_LETTER)
	e.set_text("[b]An[/b] Vui")
	assert_str(e.hint_key()).is_equal(NicknameEditorState.HINT_CHARS)
	e.set_text("An 😀 Vui")
	assert_str(e.hint_key()).is_equal(NicknameEditorState.HINT_CHARS)
	e.set_text("an_vui")
	assert_str(e.hint_key()).is_equal(NicknameEditorState.HINT_CHARS)
	e.set_text("Đậu Phộng Siêu Tốc 2026")
	assert_str(e.hint_key()).is_empty()
	assert_bool(e.can_submit(0)).is_true()
	e.set_text("Siêu Nhân Sao Băng")
	assert_str(e.hint_key()).is_empty()
	assert_bool(e.can_submit(0)).is_true()
	# Over the contract maximum after trimming (the LineEdit stops at 32 anyway).
	e.set_text("Một Hai Ba Bốn Năm Sáu Bảy Tám Chín")
	assert_str(e.hint_key()).is_equal(NicknameEditorState.HINT_LONG)


func test_spaces_are_trimmed_and_joined_and_the_counter_follows() -> void:
	var e: NicknameEditorState = NicknameEditorState.new()
	e.set_text("   An    Vui  ")
	assert_str(e.normalized()).is_equal("An Vui")
	assert_str(e.counter_text()).is_equal("6/32")
	assert_int(NicknameEditorState.MAX_LENGTH).is_equal(32)
	e.set_text("    ")
	assert_bool(e.can_submit(0)).is_false()
	# A decomposed Vietnamese letter (combining mark) is fine for the hint: the server normalises to NFC.
	e.set_text("Méo Vui")
	assert_str(e.hint_key()).is_empty()


## F136-AC-02: no word list, no moderation in the client — any letters-only text of a valid length passes the hint.
func test_client_has_no_moderation_the_server_decides() -> void:
	var e: NicknameEditorState = NicknameEditorState.new()
	for sample: String in ["Tu Cam Mau", "Placeholder Mot", "Ten Bat Ky"]:
		e.set_text(sample)
		assert_bool(e.can_submit(0)).override_failure_message(sample).is_true()
	var source: String = FileAccess.get_file_as_string("res://scripts/player/nickname_editor_state.gd")
	for forbidden: String in ["blocklist", "badword", "banned", "moderat(", "zalo", "facebook"]:
		assert_bool(source.to_lower().contains(forbidden)).override_failure_message(forbidden).is_false()


## F136-AC-03, AC-06: a chip sends its option id; an edited chip text (or typed text) sends `nickname`; never both.
func test_chip_then_edit_switches_to_typed_nickname() -> void:
	var e: NicknameEditorState = NicknameEditorState.new()
	e.choose_option(_option("07000000-0000-4000-8000-0000000000a3", "Mèo Mây 15"))
	assert_str(e.text).is_equal("Mèo Mây 15")
	assert_bool(e.uses_option()).is_true()
	assert_dict(e.request_body()).is_equal({"nickname_option_id": "07000000-0000-4000-8000-0000000000a3"})
	assert_bool(e.can_submit(0)).is_true()
	e.set_text("Mèo Mây 16")
	assert_bool(e.uses_option()).is_false()
	assert_dict(e.request_body()).is_equal({"nickname": "Mèo Mây 16"})
	e.set_text("  Siêu   Nhân ")
	assert_dict(e.request_body()).is_equal({"nickname": "Siêu Nhân"})


func test_server_refusals_map_to_one_generic_message_each() -> void:
	var e: NicknameEditorState = NicknameEditorState.new()
	e.set_text("Siêu Nhân Sao Băng")
	var cases: Dictionary = {
		"NICKNAME_NOT_ALLOWED": "ui.error.NICKNAME_NOT_ALLOWED",
		"NICKNAME_UNAVAILABLE": "ui.avatar.nickname_taken",
		"UNAVAILABLE": "ui.avatar.nickname.unavailable",
		"NETWORK_ERROR": "ui.avatar.nickname.unavailable",
		"NICKNAME_CHANGE_LIMIT": "ui.error.NICKNAME_CHANGE_LIMIT",
	}
	for code: String in cases:
		var r: ApiResult = ApiResult.failure(code)
		r.status = 503 if code == "UNAVAILABLE" else 422
		e.apply_refusal(r, 1000)
		assert_str(e.notice_key).override_failure_message(code).is_equal(String(cases[code]))
		# The text stays in the field so the student can fix it.
		assert_str(e.text).is_equal("Siêu Nhân Sao Băng")
	for key: String in cases.values():
		var shown: String = tr(key)
		assert_str(shown).is_not_equal(key)
	var refused: ApiResult = ApiResult.failure("NICKNAME_NOT_ALLOWED")
	refused.status = 422
	e.apply_refusal(refused, 1000)
	assert_bool(e.highlight_more).is_true()
	e.set_text("Siêu Nhân Sao Chổi")
	assert_str(e.notice_key).override_failure_message("typing clears the refusal").is_empty()


## F136-AC-05: `429 RATE_LIMITED` locks the button until `Retry-After` and says "nghỉ một chút".
func test_rate_limited_locks_until_retry_after() -> void:
	var e: NicknameEditorState = NicknameEditorState.new()
	e.set_text("Siêu Nhân Sao Băng")
	var r: ApiResult = ApiResult.failure("RATE_LIMITED")
	r.status = 429
	r.headers["retry-after"] = "120"
	e.apply_refusal(r, 10_000)
	assert_str(e.notice_key).is_equal("ui.avatar.nickname.rate_limited")
	assert_bool(e.can_submit(10_000)).is_false()
	assert_bool(e.can_submit(129_999)).is_false()
	assert_bool(e.can_submit(130_000)).is_true()


## ProfileService: `updateGameProfile` with the typed nickname only; 429 is not retried by ApiClient (the UI locks);
## `409 NICKNAME_UNAVAILABLE` fetches new suggestions like the option path (F070-AC-09).
func test_profile_service_sends_the_typed_nickname() -> void:
	h.http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 200, ProfileFixtures.profile_after_setup("Siêu Nhân Sao Băng"))
	var ok: ApiResult = await profiles.update_nickname({"nickname": "Siêu Nhân Sao Băng"})
	assert_bool(ok.ok).is_true()
	var patch: FakeHttp.Recorded = h.http.last(ProfileFixtures.ROUTE_PATCH_PROFILE)
	assert_dict(patch.body).is_equal({"nickname": "Siêu Nhân Sao Băng"})
	assert_str(profiles.profile.nickname).is_equal("Siêu Nhân Sao Băng")
	h.http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 429, AuthHarness.problem(429, "RATE_LIMITED"), {"Retry-After": "60"})
	var limited: ApiResult = await profiles.update_nickname({"nickname": "Tên Khác Nhé"})
	assert_int(limited.status).is_equal(429)
	assert_int(h.http.count(ProfileFixtures.ROUTE_PATCH_PROFILE)).is_equal(2)
	var before: int = h.http.count(ProfileFixtures.ROUTE_SUGGESTIONS)
	h.http.reply(ProfileFixtures.ROUTE_PATCH_PROFILE, 409, AuthHarness.problem(409, "NICKNAME_UNAVAILABLE"))
	var taken: ApiResult = await profiles.update_nickname({"nickname": "Tên Khác Nhé"})
	assert_str(taken.code).is_equal("NICKNAME_UNAVAILABLE")
	assert_int(h.http.count(ProfileFixtures.ROUTE_SUGGESTIONS)).is_equal(before + 1)
	# Anything else than exactly one nickname field is refused before the network.
	var both: ApiResult = await profiles.update_nickname({"nickname": "A B C", "nickname_option_id": "x"})
	assert_str(both.code).is_equal("VALIDATION_FAILED")
	assert_int(h.http.count(ProfileFixtures.ROUTE_PATCH_PROFILE)).is_equal(3)


## F136-AC-07: the profile shows the changes left and the date it can change again (no countdown).
func test_profile_parses_the_monthly_allowance() -> void:
	var body: Dictionary = ProfileFixtures.profile_ready()
	body["nickname_changes_left"] = 0
	body["nickname_change_available_at"] = "2026-11-30T17:00:00Z"
	var p: GameProfileModel = GameProfileModel.from_dict(body)
	assert_int(p.nickname_changes_left).is_equal(0)
	assert_str(p.nickname_change_available_at).is_equal("2026-11-30T17:00:00Z")
	assert_bool(p.nickname_locked()).is_true()
	body["nickname_changes_left"] = 1
	body["nickname_change_available_at"] = null
	p = GameProfileModel.from_dict(body)
	assert_bool(p.nickname_locked()).is_false()
	# Unknown (older server): never locked by the client.
	body.erase("nickname_changes_left")
	p = GameProfileModel.from_dict(body)
	assert_int(p.nickname_changes_left).is_equal(-1)
	assert_bool(p.nickname_locked()).is_false()


## F136 client delta (2026-11-29, ClientConfig.nickname_min_length / nickname_max_digits): the hint thresholds come
## from client-config; the mirrored constants are only the fallback when the fields are absent (older server).
func test_hint_thresholds_follow_client_config_with_constant_fallback() -> void:
	var cfg: ClientConfig = ClientConfig.from_dict({"min_client_version": "0.1.0", "maintenance": {"active": false},
		"nickname_min_length": 5, "nickname_max_digits": 1})
	assert_int(cfg.nickname_min_length).is_equal(5)
	assert_int(cfg.nickname_max_digits).is_equal(1)
	NicknameEditorState.apply_client_config(cfg)
	var e: NicknameEditorState = NicknameEditorState.new()
	e.set_text("Mèo")
	assert_str(e.hint_key()).is_equal(NicknameEditorState.HINT_SHORT)
	e.set_text("Mèo Xanh 12")
	assert_str(e.hint_key()).is_equal(NicknameEditorState.HINT_DIGITS)
	e.set_text("Mèo Xanh 1")
	assert_str(e.hint_key()).is_empty()
	# Absent fields (older server): the CONFIG_DEFAULTS mirrors (3, 4).
	var old: ClientConfig = ClientConfig.from_dict({"min_client_version": "0.1.0", "maintenance": {"active": false}})
	assert_int(old.nickname_min_length).is_equal(-1)
	NicknameEditorState.apply_client_config(old)
	e.set_text("Mèo")
	assert_str(e.hint_key()).is_empty()
	e.set_text("Mèo 12345")
	assert_str(e.hint_key()).is_equal(NicknameEditorState.HINT_DIGITS)
	NicknameEditorState.apply_client_config(null)


## F136 client delta: a reset is told by `GameProfile.nickname_reset_pending`, not guessed from avatar + no nickname.
func test_reset_comes_from_nickname_reset_pending() -> void:
	var body: Dictionary = ProfileFixtures.profile_ready()
	body["nickname"] = null
	body["setup_required"] = true
	body["nickname_reset_pending"] = true
	assert_bool(GameProfileModel.from_dict(body).needs_name_only()).is_true()
	# Avatar kept but never named (not a reset): the server says false → no "chưa phù hợp" name-only step.
	body["nickname_reset_pending"] = false
	assert_bool(GameProfileModel.from_dict(body).needs_name_only()).is_false()
	# Older server without the field: the former guess (avatar kept, no nickname) stays the fallback.
	body.erase("nickname_reset_pending")
	assert_bool(GameProfileModel.from_dict(body).needs_name_only()).is_true()
