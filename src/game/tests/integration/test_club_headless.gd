extends GdUnitTestSuite
## T044 live part, clubs (F111-AC-19, AC-20, AC-22, AC-23; quickstart #13, #14; TC-SOC-004, TC-SOC-005): against the
## backend compose with the social seed (`make seed-social`) — A (TH Demo A, `student_club_creation = disabled`, member of
## the synthetic club "[DEV] CLB Toán") sees that club under "club của em" with members shown by nickname / role only (a
## school_club is preferred; the seed makes an active interest_group because no staff path creates a school_club), and creating a club is
## refused (`403`, the form closes); D (THCS Demo B, `requires_approval`) cannot send a 1-letter name (form check, no
## request) and a valid name creates an `interest_group` waiting for the school (`pending_approval`, not active).
## Skipped unless EDUWORLD_IT_API_BASE_URL is set (LiveBackend; with EDUWORLD_IT_SESSION_DIR the stored sessions are
## resumed). EDUWORLD_IT_CLUBS_A / _D (optional) pick the students (defaults `hs.chi.3b`, `hs.dung.7a`). Each run leaves
## one pending club of D (synthetic name "Nhom Doc Sach <time>") for the school to review or reject.

const SKIP_REASON: String = "needs the backend compose with the social seed (EDUWORLD_IT_API_BASE_URL)"
const PRIVATE_KEYS: Array[String] = ["full_name", "first_name", "last_name", "school_id", "grade_level", "username", "email"]


static func _user(suffix: String, fallback: String) -> String:
	var v: String = OS.get_environment("EDUWORLD_IT_CLUBS_" + suffix)
	return v if not v.is_empty() else fallback


func test_school_club_shown_creation_closed_and_pending_where_approval_is_required(
		do_skip: bool = LiveBackend.skip(), skip_reason: String = SKIP_REASON) -> void:
	var a_live: LiveBackend = await LiveBackend.sign_in(self, _user("A", "hs.chi.3b"))
	var a: ClubService = ClubService.new(a_live.api)
	assert_bool((await a.load_lists("g1_3")).ok).override_failure_message("A listClubs").is_true()
	var school: ClubModel = null
	var names: PackedStringArray = []
	for c: ClubModel in a.store.mine:
		names.append("%s:%s:%s" % [c.club_type, c.status, c.name])
		if c.club_type == "school_club" or (school == null and c.is_active()):
			school = c
	print("clubs-live: A's clubs %s" % [names])
	assert_object(school).override_failure_message("A has no active club (%s)" % [names]).is_not_null()
	assert_array(a.store.discoverable).is_empty()
	if school != null:
		assert_bool((await a.open_club(school.club_id)).ok).override_failure_message("A getClub").is_true()
		assert_int(a.store.members.size()).is_greater(0)
		var raw: ApiResult = await a_live.api.send(ApiRequest.make_get(ClubService.PATH_MEMBERS % school.club_id))
		var text: String = JSON.stringify(raw.body()).to_lower()
		for k: String in PRIVATE_KEYS:
			assert_bool(text.contains("\"%s\"" % k)).override_failure_message("club members carry %s" % k).is_false()
	var closed: ApiResult = await a.create({"club_type": "interest_group", "name": "Nhom Thu Nghiem"})
	print("clubs-live: A create → %d %s (creation_closed=%s)" % [closed.status, closed.code, a.creation_closed])
	assert_bool(closed.ok).is_false()
	assert_int(closed.status).is_equal(403)
	await a_live.sign_out()

	var d_live: LiveBackend = await LiveBackend.sign_in(self, _user("D", "hs.dung.7a"))
	var d: ClubService = ClubService.new(d_live.api)
	var sent_before: int = d_live.transport.sent.size()
	var short: ApiResult = await d.create({"club_type": "interest_group", "name": "A"})
	assert_str(short.code).is_equal("VALIDATION_FAILED")
	assert_int(d_live.transport.sent.size()).is_equal(sent_before)
	var club_name: String = "Nhom Doc Sach %d" % (int(Time.get_unix_time_from_system()) % 100000)
	var made: ApiResult = await d.create({"club_type": "interest_group", "name": club_name})
	print("clubs-live: D create → %d %s status=%s" % [made.status, made.code, str(made.body().get("status", ""))])
	assert_bool(made.ok).override_failure_message("D createClub %d %s" % [made.status, made.code]).is_true()
	var club: ClubModel = ClubModel.from_dict(made.body())
	assert_object(club).is_not_null()
	if club != null:
		assert_bool(club.is_active()).override_failure_message("a club of a requires_approval school must wait").is_false()
	await d_live.sign_out()
