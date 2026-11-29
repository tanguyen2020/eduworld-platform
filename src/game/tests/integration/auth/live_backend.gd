class_name LiveBackend
extends RefCounted
## TEST-ONLY: wiring for the F061 integration tests against the backend compose (quickstart §1: `make up`,
## `make migrate`, `make seed`, `make up-app`). The tests are skipped unless EDUWORLD_IT_API_BASE_URL is set
## (e.g. http://localhost:9080/api/v1). Seed passwords come from the environment (EDUWORLD_IT_STUDENT_PASSWORD,
## EDUWORLD_IT_STAFF_PASSWORD) — never from the repository (AGENTS R3/R4). EDUWORLD_IT_CLIENT_VERSION (optional) is the
## SemVer sent as `client_version`, like the version a release build embeds (GODOT_ARCHITECTURE §11): the config loaded
## by the tests may carry the placeholder `0.0.0-dev` (only `config/env/local.json` carries 0.1.0), below the compose
## `EW_GAME_MIN_CLIENT_VERSION` (0.1.0), which the server refuses with `426` before checking the password. Defaults to
## `Config.client_version`. EDUWORLD_IT_STUDENT_USERNAME (optional) is the seeded student of the media flows (F065 T030,
## F066 T040), default `hs.binh.3a` — spreads the logins over the seeded students instead of always `hs.an.3a`.
## EDUWORLD_IT_SESSION_DIR (optional, a folder outside the repository): `sign_in`/`sign_out` keep one stored session per
## account there (`<username>.json`: device id, refresh token, tenant — what SessionStore keeps on a personal device,
## ADR-0086), so several live suites and runs resume with the refresh token (`refreshGameToken mode=resume`) instead of
## sending the password again — the seeded accounts have a small login budget (rate limit, Keycloak brute-force lockout).
## Without the variable `sign_in` is a plain password login and `sign_out` a logout. The folder holds live tokens: it
## stays outside the repository and is deleted after the run (AGENTS R4).


const ENV_BASE: String = "EDUWORLD_IT_API_BASE_URL"
const ENV_STUDENT_PASSWORD: String = "EDUWORLD_IT_STUDENT_PASSWORD"
const ENV_STAFF_PASSWORD: String = "EDUWORLD_IT_STAFF_PASSWORD"
const ENV_CLIENT_VERSION: String = "EDUWORLD_IT_CLIENT_VERSION"
const ENV_STUDENT_USERNAME: String = "EDUWORLD_IT_STUDENT_USERNAME"
const ENV_SESSION_DIR: String = "EDUWORLD_IT_SESSION_DIR"
const DEFAULT_MEDIA_STUDENT: String = "hs.binh.3a"

var api: RestApiClient = null
var auth: GameAuthService = null
var transport: RecordingTransport = RecordingTransport.new()
var storage: SecureStorage = null
var states: Array[int] = []
## Account signed in by `sign_in` (empty for `create` + `auth.login`) and the device id of this client.
var account_name: String = ""
var device_uuid: String = ""


## Records every request (method, path, header names/values) and forwards it to the real HTTP pool.
class RecordingTransport:
	extends HttpTransport
	var inner: HttpTransport = null
	var base_url: String = ""
	var sent: Array[Dictionary] = []

	func send(method: HTTPClient.Method, url: String, headers: PackedStringArray, body: String) -> HttpTransport.Response:
		var names: Dictionary = {}
		for line: String in headers:
			var sep: int = line.find(":")
			names[line.substr(0, sep).strip_edges().to_lower()] = line.substr(sep + 1).strip_edges()
		var path: String = url.trim_prefix(base_url).split("?")[0]
		sent.append({"method": method, "path": path, "headers": names})
		return await inner.send(method, url, headers, body)


static func skip() -> bool:
	return OS.get_environment(ENV_BASE).is_empty()


static func student_password() -> String:
	return OS.get_environment(ENV_STUDENT_PASSWORD)


## The seeded student of the media flows (EDUWORLD_IT_STUDENT_USERNAME, default `hs.binh.3a`).
static func student_username() -> String:
	var username: String = OS.get_environment(ENV_STUDENT_USERNAME)
	return username if not username.is_empty() else DEFAULT_MEDIA_STUDENT


static func staff_password() -> String:
	return OS.get_environment(ENV_STAFF_PASSWORD)


static func client_version() -> String:
	var version: String = OS.get_environment(ENV_CLIENT_VERSION)
	return version if not version.is_empty() else String(Config.client_version)


## Builds an AuthService + ApiClient pair talking to the real backend; `host` keeps the HTTPRequest nodes.
static func create(host: Node, device_id: String, secure_storage: SecureStorage = null) -> LiveBackend:
	var live: LiveBackend = LiveBackend.new()
	var base: String = OS.get_environment(ENV_BASE)
	live.api = RestApiClient.new()
	host.add_child(live.api)
	live.transport.inner = HttpRequestPool.new(live.api)
	live.transport.base_url = base
	live.api.configure(live.transport, ClientClock.new(), TokenStore.new(), device_id, base, client_version(),
			RestApiClient.client_platform())
	live.storage = secure_storage if secure_storage != null else FakeSecureStorage.new()
	live.auth = GameAuthService.new()
	host.add_child(live.auth)
	live.auth.configure(live.api, live.api.clock, live.storage, null, device_id, client_version(),
			RestApiClient.client_platform(), false)
	live.auth.navigator = func(s: int) -> void: live.states.append(s)
	live.auth.quitter = func() -> void: pass
	live.device_uuid = device_id
	return live


## Coroutine: signs `username` in. With EDUWORLD_IT_SESSION_DIR and a stored session of that account: resume with its
## refresh token on its device (VersionCheck → ResumeConfirm → "Tiếp tục" → game session; a session left active on
## another device is taken over). Otherwise, or when the stored session is no longer valid (the form shows): a password
## login on the stored device (or a new one). Afterwards the account is signed in (IN_WORLD, or CHARACTER_CREATION
## while the profile needs setup).
static func sign_in(host: Node, username: String) -> LiveBackend:
	var record: Dictionary = _read_session(username)
	var device: String = String(record.get("device_id", ""))
	if not Uuid.is_valid(device):
		device = Uuid.v4()
	var live: LiveBackend = null
	if not String(record.get("refresh_token", "")).is_empty():
		var stored: FakeSecureStorage = FakeSecureStorage.new()
		SessionStore.new(stored).save(String(record["refresh_token"]), String(record.get("tenant_id", "")))
		live = create(host, device, stored)
		live.account_name = username
		await live.auth.start()
		if live.last_state() == GameStateMachine.State.RESUME_CONFIRM:
			await live.auth.continue_resume()
		if live.last_state() == GameStateMachine.State.TAKEOVER_CONFIRM:
			await live.auth.confirm_takeover()
		if live.auth.signed_in:
			print("LiveBackend: %s resumed with the stored session (no password)" % username)
			live.save_session()
			return live
		live.dispose()
	live = create(host, device)
	live.account_name = username
	print("LiveBackend: password login of %s" % username)
	await live.auth.login(username, student_password())
	if live.last_state() == GameStateMachine.State.TAKEOVER_CONFIRM:
		await live.auth.confirm_takeover()
	live.save_session()
	return live


## Coroutine: with EDUWORLD_IT_SESSION_DIR, closes the game like a personal device (`endGameSession` only, the stored
## session kept) and writes the rotated refresh token back; otherwise logs out. Then frees the nodes.
func sign_out() -> void:
	if OS.get_environment(ENV_SESSION_DIR).is_empty() or account_name.is_empty():
		await auth.logout()
	else:
		await auth.close_game()
		save_session()
	dispose()


## Writes the session SessionStore holds now (rotated refresh token) to `<dir>/<username>.json`, keeping the other keys
## of the file (another live tool may share it). No-op without EDUWORLD_IT_SESSION_DIR or a stored session.
func save_session() -> void:
	var dir: String = OS.get_environment(ENV_SESSION_DIR)
	var record: Dictionary = SessionStore.new(storage).load_record()
	if dir.is_empty() or account_name.is_empty() or record.is_empty():
		return
	var data: Dictionary = _read_session(account_name)
	data["device_id"] = device_uuid
	data["refresh_token"] = String(record["refresh_token"])
	data["tenant_id"] = String(record["tenant_id"])
	var f: FileAccess = FileAccess.open(dir.path_join("%s.json" % account_name), FileAccess.WRITE)
	if f != null:
		f.store_string(JSON.stringify(data))
		f.close()


static func _read_session(username: String) -> Dictionary:
	var dir: String = OS.get_environment(ENV_SESSION_DIR)
	if dir.is_empty():
		return {}
	var path: String = dir.path_join("%s.json" % username)
	if not FileAccess.file_exists(path):
		return {}
	var parsed: Variant = JSON.parse_string(FileAccess.get_file_as_string(path))
	return parsed as Dictionary if parsed is Dictionary else {}


func dispose() -> void:
	auth.sessions.stop_heartbeat()
	auth.queue_free()
	api.queue_free()


func last_state() -> int:
	return states[states.size() - 1] if not states.is_empty() else -1
