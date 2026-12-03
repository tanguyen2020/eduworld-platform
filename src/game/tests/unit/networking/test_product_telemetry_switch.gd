extends GdUnitTestSuite
## F080-AC-03 (FR-ANL-011, AC-ANL-107, GAME_ANALYTICS §3.2; F062-AC-24): the tenant's product telemetry switch reaches
## the client through `ClientConfig.product_telemetry_enabled` (`getClientConfig?tenant_id=` of the session's tenant),
## not through the bootstrap feature flags (identity never publishes it there):
## - absent from ClientConfig → CONFIG_DEFAULTS `analytics_product_telemetry_enabled` (on);
## - after sign-in the client asks client-config again with the session tenant and applies the answer: off → no
##   `screen_view`/`tutorial_step` (queued ones dropped), perf / errors / `break_reminder_shown` still go;
## - the tenant config cannot be read → the platform value of the start-up VersionCheck stays (one attempt, no retry).

const ROUTE: String = "GET /game/client-config"

var h: AuthHarness = null


func before_test() -> void:
	h = AuthHarness.create()


func after_test() -> void:
	h.dispose()
	AppState.get_services().telemetry.clear()
	AppState.get_services().telemetry.set_product_telemetry(true)


func _config(product: Variant) -> Dictionary:
	var c: Dictionary = AuthHarness.fixture("ClientConfig")
	c["min_client_version"] = "1.0.0"
	c["update_required"] = false
	c["maintenance"] = {"active": false}
	if product == null:
		c.erase("product_telemetry_enabled")
	else:
		c["product_telemetry_enabled"] = product
	return c


func _telemetry() -> TelemetryService:
	return AppState.get_services().telemetry


func _settle() -> void:
	for i: int in 6:
		await get_tree().process_frame


func test_client_config_carries_the_switch_default_on() -> void:
	assert_bool(ClientConfig.from_dict(_config(false)).product_telemetry_enabled).is_false()
	assert_bool(ClientConfig.from_dict(_config(true)).product_telemetry_enabled).is_true()
	assert_bool(ClientConfig.from_dict(_config(null)).product_telemetry_enabled).is_true()


func test_the_tenant_switch_reaches_the_client_after_sign_in() -> void:
	h.http.reply(ROUTE + "?*tenant_id=" + AuthHarness.TENANT_ID, 200, _config(false))
	h.http.reply(ROUTE, 200, _config(true))
	await h.auth.start()
	assert_bool(_telemetry().product_telemetry_enabled).is_true()
	await h.sign_in()
	await _settle()
	var rec: FakeHttp.Recorded = null
	for r: FakeHttp.Recorded in h.http.find(ROUTE):
		if r.query.contains("tenant_id=" + AuthHarness.TENANT_ID):
			rec = r
	assert_object(rec).override_failure_message("client-config asked with the session tenant").is_not_null()
	assert_str(rec.query).contains("platform=windows")
	assert_str(String(rec.headers.get("authorization", ""))).is_empty()
	assert_str(String(rec.headers.get("x-tenant-id", ""))).is_empty()
	assert_bool(_telemetry().product_telemetry_enabled).is_false()
	assert_bool(_telemetry().queue_event("screen_view", {"screen_code": "hub"}).is_empty()).is_true()
	assert_bool(_telemetry().queue_event("perf_sample", {"fps_p50": 60}).is_empty()).is_false()
	assert_bool(_telemetry().queue_break_reminder(1, 30).is_empty()).is_false()


func test_bootstrap_feature_flags_are_not_the_source() -> void:
	var services: ServiceLocator = ServiceLocator.new(h.api, AppState, h.clock)
	services.start_session({"feature_flags": {"product_telemetry_enabled": false}})
	assert_bool(services.telemetry.product_telemetry_enabled).is_true()
	services.apply_client_config(ClientConfig.from_dict(_config(false)))
	assert_bool(services.telemetry.product_telemetry_enabled).is_false()
	# A new session starts again from the default until its tenant's config arrives.
	services.start_session({})
	assert_bool(services.telemetry.product_telemetry_enabled).is_true()


func test_switching_off_drops_the_queued_product_events() -> void:
	var t: TelemetryService = TelemetryService.new(h.api, h.clock)
	t.queue_event("screen_view", {"screen_code": "hub"})
	t.queue_event("tutorial_step", {"step_code": "move"})
	t.queue_event("perf_sample", {"fps_p50": 55})
	t.set_product_telemetry(false)
	assert_int(t.queue.size()).is_equal(1)
	assert_str(String(t.queue[0]["type"])).is_equal("perf_sample")


func test_unreadable_tenant_config_keeps_the_platform_value() -> void:
	h.http.reply(ROUTE + "?*tenant_id=" + AuthHarness.TENANT_ID, 503, {})
	h.http.reply(ROUTE, 200, _config(false))
	await h.auth.start()
	await h.sign_in()
	await _settle()
	assert_bool(_telemetry().product_telemetry_enabled).is_false()
	# A background refresh: one attempt, no backoff retries (the next sign-in asks again).
	var tenant_asks: int = 0
	for r: FakeHttp.Recorded in h.http.find(ROUTE):
		if r.query.contains("tenant_id="):
			tenant_asks += 1
	assert_int(tenant_asks).is_equal(1)
