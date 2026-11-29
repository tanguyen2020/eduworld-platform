class_name AudioCatalog
extends RefCounted
## F137 `AudioCatalog` (F137-AC-01, data-model §1; GODOT_ARCHITECTURE §10.3): pure reader of
## `res://resources/audio/audio_catalog.json` — context/event id → file, `kind`, bus, `bundle_id`, `loop`, `priority`,
## `reduced_motion_file`, `visual_cue`. Presentation data, not learning content (AGENTS R2). An unknown id gives an empty
## entry and one WARN (never an error); `available` tells whether the file of an id can be loaded (a zone pack that is
## not there yet → false). No Node, no audio server: unit-testable (F137-AC-32).

const PATH: String = "res://resources/audio/audio_catalog.json"
const KINDS: PackedStringArray = ["music", "ambience", "sfx", "ui", "stinger"]
## Kinds that are events (a short sound with a visual cue, F137-AC-23).
const EVENT_KINDS: PackedStringArray = ["sfx", "ui", "stinger"]
const BUSES: PackedStringArray = ["Music", "SFX", "Voice"]
const CORE_BUNDLE: String = "core"
## SFX pool priority: feedback > stinger > ui > world (F137-AC-19: UI sounds give way first).
const PRIORITY_RANK: Dictionary = {"feedback": 3, "stinger": 2, "ui": 1, "world": 0}

## id → entry Dictionary (as in the JSON).
var entries: Dictionary = {}
## Ids already reported missing (one WARN per id).
var _warned: Dictionary = {}
## `func(path: String) -> bool`: whether a file can be loaded (tests replace it; default ResourceLoader.exists).
var exists: Callable = Callable()


## The catalog of `path` (empty catalog + WARN when the file cannot be read).
static func load_file(path: String = PATH) -> AudioCatalog:
	var text: String = FileAccess.get_file_as_string(path)
	var data: Variant = JSON.parse_string(text) if not text.is_empty() else null
	if not data is Dictionary:
		_warn("audio_catalog_unreadable", {})
		return AudioCatalog.new()
	return from_dict(data as Dictionary)


## A catalog from parsed JSON `{version, entries: [...]}`; entries without a valid id/kind/file are skipped.
static func from_dict(data: Dictionary) -> AudioCatalog:
	var c: AudioCatalog = AudioCatalog.new()
	var list: Variant = data.get("entries", [])
	if not list is Array:
		return c
	for raw: Variant in list as Array:
		if not raw is Dictionary:
			continue
		var e: Dictionary = raw as Dictionary
		var id: String = String(e.get("id", ""))
		if id.is_empty() or not String(e.get("kind", "")) in KINDS or String(e.get("file", "")).is_empty():
			continue
		c.entries[id] = e
	return c


func has(id: String) -> bool:
	return entries.has(id)


## The entry of `id`, or {} with one WARN `audio_missing` (no error, no crash).
func entry(id: String) -> Dictionary:
	if entries.has(id):
		return entries[id] as Dictionary
	if not id.is_empty() and not _warned.has(id):
		_warned[id] = true
		_warn("audio_missing", {"id": id.left(64)})
	return {}


func kind_of(id: String) -> String:
	return String((entries.get(id, {}) as Dictionary).get("kind", ""))


## Bus of `id` (`Music`/`SFX`/`Voice`; music → Music, everything else → SFX when the entry says nothing valid).
func bus_of(id: String) -> StringName:
	var e: Dictionary = entries.get(id, {}) as Dictionary
	var bus: String = String(e.get("bus", ""))
	if bus in BUSES:
		return StringName(bus)
	return &"Music" if String(e.get("kind", "")) == "music" else &"SFX"


func bundle_of(id: String) -> String:
	return String((entries.get(id, {}) as Dictionary).get("bundle_id", CORE_BUNDLE))


func loops(id: String) -> bool:
	var e: Dictionary = entries.get(id, {}) as Dictionary
	return bool(e.get("loop", String(e.get("kind", "")) in ["music", "ambience"]))


func priority_of(id: String) -> int:
	return int(PRIORITY_RANK.get(String((entries.get(id, {}) as Dictionary).get("priority", "ui")), 1))


func visual_cue(id: String) -> String:
	return String((entries.get(id, {}) as Dictionary).get("visual_cue", ""))


## File of `id`; `reduced` (Giảm chuyển động, F137-AC-24) picks `reduced_motion_file` when the entry has one.
func file_of(id: String, reduced: bool = false) -> String:
	var e: Dictionary = entries.get(id, {}) as Dictionary
	if reduced and not String(e.get("reduced_motion_file", "")).is_empty():
		return String(e["reduced_motion_file"])
	return String(e.get("file", ""))


## True when the file of `id` can be loaded now (the zone pack is there; F137-AC-05).
func available(id: String, reduced: bool = false) -> bool:
	var path: String = file_of(id, reduced)
	if path.is_empty():
		return false
	if exists.is_valid():
		return bool(exists.call(path))
	return ResourceLoader.exists(path)


## Event ids (`sfx`, `ui`, `stinger`).
func events() -> PackedStringArray:
	var out: PackedStringArray = []
	for id: String in entries.keys():
		if kind_of(id) in EVENT_KINDS:
			out.append(id)
	out.sort()
	return out


## Ids of `kind`.
func ids_of_kind(kind: String) -> PackedStringArray:
	var out: PackedStringArray = []
	for id: String in entries.keys():
		if kind_of(id) == kind:
			out.append(id)
	out.sort()
	return out


static func _warn(event: String, fields: Dictionary) -> void:
	var logger: Node = (Engine.get_main_loop() as SceneTree).root.get_node_or_null("Log") \
			if Engine.get_main_loop() is SceneTree else null
	if logger != null:
		logger.call("warn", event, fields)
