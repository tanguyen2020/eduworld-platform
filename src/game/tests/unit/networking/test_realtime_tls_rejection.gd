extends GdUnitTestSuite
## F092 T030 (OQ 2026-11-20, pinning): the realtime socket trusts only the CA bundle of the build — with
## `GameRealtimeClient.load_tls_options(<ca-bundle.pem>)` passed to `WsPeer.connect_to_url`, a server whose leaf is
## signed by that CA opens and echoes a text frame; a leaf signed by another CA ("rogue") and a self-signed leaf never
## reach OPEN (the TLS handshake fails). Runs against the TEST-ONLY fixture + echo server of LOCAL_DEVELOPMENT §6.7:
##   node scripts/dev/tls-fixture.mjs --out=<dir>     # outside the repo, lives 1 day
##   node scripts/dev/tls-echo-server.mjs --dir=<dir> # 18443 trusted, 18444 rogue, 18445 self-signed
## Skipped unless EDUWORLD_IT_TLS_CA_BUNDLE, EDUWORLD_IT_TLS_TRUSTED_URL, EDUWORLD_IT_TLS_ROGUE_URL and
## EDUWORLD_IT_TLS_SELFSIGNED_URL are set (`make godot-test` stays offline).

const SKIP_REASON: String = "needs the TLS fixture + echo server (EDUWORLD_IT_TLS_*, LOCAL_DEVELOPMENT §6.7)"
const WAIT_SEC: float = 10.0
const PROTOCOL: String = "eduworld.v1"


static func _env(name: String) -> String:
	return OS.get_environment("EDUWORLD_IT_TLS_" + name)


static func _skip() -> bool:
	for n: String in ["CA_BUNDLE", "TRUSTED_URL", "ROGUE_URL", "SELFSIGNED_URL"]:
		if _env(n).is_empty():
			return true
	return false


## Polls `peer` until it leaves CONNECTING (or the wait ends); returns the last ready state.
func _settle(peer: WsPeer) -> WsPeer.ReadyState:
	var end: int = Time.get_ticks_msec() + int(WAIT_SEC * 1000.0)
	while Time.get_ticks_msec() < end:
		peer.poll()
		if peer.get_ready_state() != WsPeer.ReadyState.CONNECTING:
			break
		await get_tree().process_frame
	return peer.get_ready_state()


func _tls() -> TLSOptions:
	return GameRealtimeClient.load_tls_options(_env("CA_BUNDLE"))


func test_bundle_signed_server_opens_and_echoes(do_skip: bool = _skip(), skip_reason: String = SKIP_REASON) -> void:
	var tls: TLSOptions = _tls()
	assert_object(tls).override_failure_message("CA bundle did not load").is_not_null()
	var peer: WsPeer = WsPeer.new()
	assert_int(peer.connect_to_url(_env("TRUSTED_URL"), PackedStringArray([PROTOCOL]), tls)).is_equal(OK)
	var state: WsPeer.ReadyState = await _settle(peer)
	print("tls-pinning: trusted → state %d protocol %s" % [state, peer.get_selected_protocol()])
	assert_int(state).override_failure_message("trusted leaf must open").is_equal(WsPeer.ReadyState.OPEN)
	assert_str(peer.get_selected_protocol()).is_equal(PROTOCOL)
	var text: String = "{\"type\":\"ping\",\"n\":%d}" % (Time.get_ticks_msec() % 100000)
	assert_int(peer.send_text(text)).is_equal(OK)
	var end: int = Time.get_ticks_msec() + int(WAIT_SEC * 1000.0)
	while peer.get_available_packet_count() == 0 and Time.get_ticks_msec() < end:
		peer.poll()
		await get_tree().process_frame
	assert_int(peer.get_available_packet_count()).is_greater(0)
	assert_str(peer.get_packet_text()).is_equal(text)
	peer.close()


func test_leaf_outside_the_bundle_never_opens(do_skip: bool = _skip(), skip_reason: String = SKIP_REASON) -> void:
	var tls: TLSOptions = _tls()
	assert_object(tls).is_not_null()
	for name: String in ["ROGUE_URL", "SELFSIGNED_URL"]:
		var peer: WsPeer = WsPeer.new()
		var err: Error = peer.connect_to_url(_env(name), PackedStringArray([PROTOCOL]), tls)
		var state: WsPeer.ReadyState = WsPeer.ReadyState.CLOSED if err != OK else await _settle(peer)
		print("tls-pinning: %s → connect %d, state %d" % [name, err, state])
		assert_int(state).override_failure_message("%s must be refused" % name).is_not_equal(WsPeer.ReadyState.OPEN)
		assert_int(state).override_failure_message("%s still connecting" % name).is_equal(WsPeer.ReadyState.CLOSED)
		peer.close()
