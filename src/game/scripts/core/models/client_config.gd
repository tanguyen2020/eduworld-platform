class_name ClientConfig
extends RefCounted
## Public client configuration `GET /game/client-config` (`ClientConfig` in specs/openapi/eduworld-api.v1.yaml).
## F060 only parses it (contract test, F060-AC-22); F061 fetches it during VersionCheck; F062 reads
## `device_profiles` (QualityManager forces renderer/preset for known devices, F062-AC-15).

var min_client_version: String = ""
var latest_client_version: String = ""
var update_required: bool = false
var maintenance_active: bool = false
var maintenance_until: String = ""
var login_url: String = ""
var world_manifest_url: String = ""
var realtime_url: String = ""
var feature_flags: Dictionary = {}
var supported_locales: PackedStringArray = []
## `DeviceProfile` dictionaries as received (matched by QualityPolicy.match_device_profile).
var device_profiles: Array[Dictionary] = []
## F080-AC-03 (GAME_ANALYTICS §3.2): false = do not send `screen_view`/`tutorial_step` — the platform value, or the
## tenant's when fetched with `tenant_id`. Absent → CONFIG_DEFAULTS `analytics_product_telemetry_enabled` (on).
var product_telemetry_enabled: bool = true
## F136: the nickname hint thresholds in effect on the server (-1 = not sent by an older server).
var nickname_min_length: int = -1
var nickname_max_digits: int = -1


## Parses a decoded JSON body; returns null when a required field is missing or has the wrong shape.
static func from_dict(data: Dictionary) -> ClientConfig:
	if not data.has("min_client_version") or not data.get("maintenance") is Dictionary:
		return null
	var maintenance: Dictionary = data["maintenance"] as Dictionary
	if not maintenance.get("active") is bool:
		return null
	var config: ClientConfig = ClientConfig.new()
	config.min_client_version = String(data["min_client_version"])
	config.latest_client_version = String(data.get("latest_client_version", ""))
	config.update_required = bool(data.get("update_required", false))
	config.maintenance_active = maintenance["active"] as bool
	config.maintenance_until = String(maintenance.get("until", ""))
	var login: Dictionary = data.get("login", {}) as Dictionary
	config.login_url = String(login.get("login_url", ""))
	config.world_manifest_url = String(data.get("world_manifest_url", ""))
	config.realtime_url = String(data.get("realtime_url", ""))
	var product: Variant = data.get("product_telemetry_enabled")
	if product is bool:
		config.product_telemetry_enabled = product as bool
	var min_len: Variant = data.get("nickname_min_length")
	if (min_len is int or min_len is float) and int(min_len) >= 1 and int(min_len) <= 32:
		config.nickname_min_length = int(min_len)
	var max_digits: Variant = data.get("nickname_max_digits")
	if (max_digits is int or max_digits is float) and int(max_digits) >= 0 and int(max_digits) <= 32:
		config.nickname_max_digits = int(max_digits)
	var flags: Variant = data.get("feature_flags", {})
	if flags is Dictionary:
		for key: Variant in (flags as Dictionary).keys():
			config.feature_flags[String(key)] = bool((flags as Dictionary)[key])
	var profiles: Variant = data.get("device_profiles", [])
	if profiles is Array:
		for profile: Variant in (profiles as Array):
			if profile is Dictionary:
				config.device_profiles.append(profile as Dictionary)
	for locale: Variant in (data.get("supported_locales", []) as Array):
		if L10n.is_supported(String(locale), false):
			config.supported_locales.append(String(locale))
	return config
