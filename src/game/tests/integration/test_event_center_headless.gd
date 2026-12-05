extends GdUnitTestSuite
## T044 live part, events (F111-AC-09, AC-10, AC-14; quickstart #7, #8 part; TC-EVT-001, TC-EVT-003): against the backend
## compose with the liveops seed ("Lễ hội Trăng Rằm" `world_festival` live for TH Demo A): A (TH Demo A) lists the
## events and sees the festival (dates, no seconds countdown in the model), opens it and joins it — a second "Tham gia"
## with the same intent joins once; D (another tenant) never gets that event in `listLiveEvents` nor its detail
## (`404`). Skipped unless EDUWORLD_IT_API_BASE_URL is set (LiveBackend; with EDUWORLD_IT_SESSION_DIR the stored
## sessions are resumed). EDUWORLD_IT_EVENTS_A / _D (optional) pick the students (defaults `hs.an.3a`, `hs.dung.7a`).

const SKIP_REASON: String = "needs the backend compose with the liveops seed (EDUWORLD_IT_API_BASE_URL)"
const KIND_FESTIVAL: String = "world_festival"


static func _user(suffix: String, fallback: String) -> String:
	var v: String = OS.get_environment("EDUWORLD_IT_EVENTS_" + suffix)
	return v if not v.is_empty() else fallback


func test_school_sees_and_joins_its_festival_another_tenant_never(
		do_skip: bool = LiveBackend.skip(), skip_reason: String = SKIP_REASON) -> void:
	var a_live: LiveBackend = await LiveBackend.sign_in(self, _user("A", "hs.an.3a"))
	var a: LiveEventService = LiveEventService.new(a_live.api)
	assert_bool((await a.load_list()).ok).override_failure_message("A listLiveEvents").is_true()
	var festival: LiveEventModel = null
	var names: PackedStringArray = []
	for e: LiveEventModel in a.store.events:
		names.append("%s:%s:%s" % [e.event_kind, e.status, e.event_id])
		if e.event_kind == KIND_FESTIVAL and festival == null:
			festival = e
	print("events-live: A sees %s" % [names])
	assert_object(festival).override_failure_message("no world_festival for A (%s)" % [names]).is_not_null()
	if festival == null:
		await a_live.sign_out()
		return
	assert_str(festival.ends_at).is_not_empty()
	assert_bool((await a.get_detail(festival.event_id)).ok).override_failure_message("A getLiveEvent").is_true()
	# F111-AC-10: "Tham gia" twice (slow network) → joined once, same answer.
	var first: ApiResult = await a.join(festival.event_id)
	var again: ApiResult = await a.join(festival.event_id)
	print("events-live: join %d %s / again %d %s (joined=%s)" % [first.status, first.code, again.status, again.code,
			a.store.event(festival.event_id).joined])
	assert_bool(first.ok or first.code == "CONFLICT").is_true()
	assert_bool(again.ok or again.code == "CONFLICT").is_true()
	assert_bool(a.store.event(festival.event_id).joined).is_true()
	var festival_id: String = festival.event_id
	await a_live.sign_out()

	# F111-AC-09 / tenant isolation: D never gets the festival of TH Demo A.
	var d_live: LiveBackend = await LiveBackend.sign_in(self, _user("D", "hs.dung.7a"))
	var d: LiveEventService = LiveEventService.new(d_live.api)
	assert_bool((await d.load_list()).ok).override_failure_message("D listLiveEvents").is_true()
	assert_object(d.store.event(festival_id)).override_failure_message("D sees TH Demo A's festival").is_null()
	var detail: ApiResult = await d_live.api.send(ApiRequest.make_get(LiveEventService.PATH_EVENT % festival_id))
	assert_int(detail.status).is_equal(404)
	await d_live.sign_out()
