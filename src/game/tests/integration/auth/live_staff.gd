extends RefCounted
## TEST-ONLY: a school staff member of the live suites (F064 T026) — `portalLogin` (POST /auth/portal/login, ADR-0091:
## the access token comes in the body; the refresh/CSRF cookies are not kept) then JSON calls to the public API with
## `Authorization`, `X-Tenant-Id`, an `Idempotency-Key` (UUIDv7, API_DESIGN) on every write and a `traceparent` (the
## trace id of the last call is kept as evidence). The password comes from EDUWORLD_IT_STAFF_PASSWORD only and is never
## logged or stored (AGENTS R3/R4/R14). With EDUWORLD_IT_SESSION_DIR the access token is kept in
## `<dir>/<username>.staff.json` and reused while the API still takes it (the staff login budget: one password login per
## account per 15 minutes); that folder holds live tokens, stays outside the repository and is deleted after the run.
## Never part of the game build (tests/ is not exported).

var base_url: String = ""
var tenant_id: String = ""
var token: String = ""
var last_status: int = 0
var last_code: String = ""
## Problem `detail` and field codes of the last refused call (server text, no request data).
var last_detail: String = ""
var last_trace_id: String = ""
var last_etag: String = ""
var _pool: HttpRequestPool = null


func _init(host: Node) -> void:
	base_url = OS.get_environment(LiveBackend.ENV_BASE)
	_pool = HttpRequestPool.new(host)


## Coroutine: reuses the access token stored for `username` while `probe_path` answers 200, else one password login
## (stored again). True when signed in.
func sign_in(username: String, probe_path: String) -> bool:
	var dir: String = OS.get_environment(LiveBackend.ENV_SESSION_DIR)
	var file: String = dir.path_join("%s.staff.json" % username) if not dir.is_empty() else ""
	if not file.is_empty() and FileAccess.file_exists(file):
		var saved: Variant = JSON.parse_string(FileAccess.get_file_as_string(file))
		token = String((saved as Dictionary).get("access_token", "")) if saved is Dictionary else ""
		if not token.is_empty():
			await call_api(HTTPClient.METHOD_GET, probe_path)
			if last_status == 200:
				print("LiveStaff: %s reuses the stored token (no password)" % username)
				return true
	token = ""
	print("LiveStaff: password login of %s" % username)
	if not await login(username):
		return false
	if not file.is_empty():
		var f: FileAccess = FileAccess.open(file, FileAccess.WRITE)
		if f != null:
			f.store_string(JSON.stringify({"access_token": token}))
			f.close()
	return true


## Coroutine: one password login of `username`. True when signed in.
func login(username: String) -> bool:
	var body: Dictionary = {"username": username, "password": LiveBackend.staff_password(), "device_id": Uuid.v4(),
		"locale": "vi-VN"}
	var out: Variant = await call_api(HTTPClient.METHOD_POST, "/auth/portal/login", body, false)
	token = String((out as Dictionary).get("access_token", "")) if out is Dictionary else ""
	return not token.is_empty()


## Coroutine: one JSON call; returns the decoded body (null when empty or not JSON). `last_status`, `last_code` (Problem
## `code`), `last_detail`, `last_etag` and `last_trace_id` describe the answer. Writes carry a fresh UUIDv7
## Idempotency-Key unless `headers` has one.
func call_api(method: HTTPClient.Method, path: String, body: Variant = null, with_tenant: bool = true,
		headers: Dictionary = {}) -> Variant:
	var traceparent: String = TraceContext.new_traceparent()
	last_trace_id = TraceContext.trace_id_of(traceparent)
	var lines: PackedStringArray = ["Accept: application/json", "Accept-Language: vi-VN", "traceparent: " + traceparent]
	if not token.is_empty():
		lines.append("Authorization: Bearer " + token)
	if with_tenant and not tenant_id.is_empty():
		lines.append("X-Tenant-Id: " + tenant_id)
	if method != HTTPClient.METHOD_GET and not headers.has("Idempotency-Key") and path != "/auth/portal/login":
		lines.append("Idempotency-Key: " + Uuid.v7())
	for k: String in headers:
		lines.append("%s: %s" % [k, headers[k]])
	var text: String = ""
	if body != null:
		lines.append("Content-Type: application/json")
		text = JSON.stringify(body)
	var res: HttpTransport.Response = await _pool.send(method, base_url + path, lines, text)
	last_status = res.status
	last_etag = ""
	for h: String in res.headers:
		if h.to_lower().begins_with("etag:"):
			last_etag = h.substr(5).strip_edges()
	var parsed: Variant = JSON.parse_string(res.body.get_string_from_utf8()) if res.body.size() > 0 else null
	last_code = ""
	last_detail = ""
	if parsed is Dictionary and last_status >= 400:
		var problem: Dictionary = parsed as Dictionary
		last_code = String(problem.get("code", ""))
		last_detail = "%s %s" % [problem.get("detail", ""), JSON.stringify(problem.get("errors", []))]
	return parsed
