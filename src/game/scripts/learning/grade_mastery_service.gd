class_name GradeMasteryService
extends RefCounted
## The Spark Tree data of the Main Hub (F068 T040, WORLD_DESIGN §4.1): reads ONE aggregate mastery level of the playing
## student's own school × grade with `getMySchoolGradeMastery` (`GET /learning/mastery/school-grade`) through ApiClient
## (session `X-Tenant-Id`, refresh, retries — F061). The server picks the school and the grade and answers
## `insufficient_data` under `analytics_min_cell_size`; this service only turns the answer into the list of
## `MasteryLevel` values `SparkTree.show_mastery()` takes — empty when there is no data, so the tree keeps
## `SparkTreeModel.DEFAULT_STAGE`. No rule here (AGENTS R1/R5): no averaging, no threshold, nothing kept on disk.

signal levels_loaded(levels: PackedStringArray)
## A refusal that ends the session (`403 GAME_ACCESS_STUDENT_ONLY`…), handled like the other services (F062-AC-12).
signal access_denied(code: String)

const PATH: String = "/learning/mastery/school-grade"
const STATUS_AVAILABLE: String = "available"
const ACCESS_DENIED_CODES: PackedStringArray = [
	"GAME_ACCESS_STUDENT_ONLY", "ACCESS_OUTSIDE_ALLOWED_HOURS", "ACCOUNT_LOCKED", "ACCOUNT_DEACTIVATED",
	"NO_ACTIVE_ENROLLMENT", "TENANT_ACCESS_DISABLED", "ACCOUNT_NOT_PROVISIONED",
]

var api: RestApiClient = null
## The last levels loaded (RAM only); empty = no data.
var levels: PackedStringArray = PackedStringArray()
## Error code of the last failed load (`NETWORK_ERROR`, `HTTP_503`, Problem code…), empty after a success.
var last_error_code: String = ""


func _init(rest: RestApiClient = null) -> void:
	api = rest


## Coroutine: loads the level of the school × grade; returns the levels for `SparkTree.show_mastery()` (empty when the
## cell has not enough data, on any failure, or without an ApiClient).
func load_levels() -> PackedStringArray:
	if api == null:
		return PackedStringArray()
	var result: ApiResult = await api.send(ApiRequest.make_get(PATH))
	if not result.ok:
		last_error_code = result.code if not result.code.is_empty() else ApiResult.CODE_INVALID_RESPONSE
		levels = PackedStringArray()
		if result.status == 403 and result.code in ACCESS_DENIED_CODES:
			access_denied.emit(result.code)
		levels_loaded.emit(levels)
		return levels
	last_error_code = ""
	levels = levels_of(result.body())
	levels_loaded.emit(levels)
	return levels


## The `MasteryLevel` list of a `SchoolGradeMastery` body: one level when `available` with a known level, else empty.
static func levels_of(body: Dictionary) -> PackedStringArray:
	var level: Variant = body.get("level")
	if String(body.get("status", "")) != STATUS_AVAILABLE or not level is String:
		return PackedStringArray()
	if not SparkTreeModel.LEVELS.has(level as String):
		return PackedStringArray()
	return PackedStringArray([level as String])
