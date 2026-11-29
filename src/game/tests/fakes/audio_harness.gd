class_name AudioHarness
extends RefCounted
## TEST DOUBLE (AGENTS R17, F137-AC-32): a fixture AudioCatalog and generated MIT test streams (sine tones made here,
## no file on disk, no asset) for the F137 tests, and a fresh AudioDirector instance (not the autoload) wired to them.
## File names with `missing` are "not on the device" (a zone pack not downloaded yet); with `broken` they "do not decode".

const DIRECTOR: String = "res://scripts/core/audio_director.gd"
const MIX_RATE: int = 8000

## id → [kind, bundle_id, priority, extra]
const ENTRIES: Dictionary = {
	"menu": ["music", "core", "", {}], "hub": ["music", "core", "", {}], "learning": ["music", "core", "", {}],
	"boss": ["music", "core", "", {}], "arena": ["music", "zone.arena", "", {}],
	"zone.learning_zone.math": ["music", "zone.learning_zone.math", "", {}],
	"zone.quest_zone.discovery_ocean": ["music", "zone.quest_zone.discovery_ocean", "", {"file": "missing_ocean"}],
	"zone.broken": ["music", "zone.broken", "", {"file": "broken_track"}],
	"mg_music": ["music", "core", "", {}],
	"amb.main_hub": ["ambience", "zone.main_hub", "", {}],
	"amb.learning_zone.math": ["ambience", "zone.learning_zone.math", "", {}],
	"ui_tap": ["ui", "core", "ui", {}], "ui_open": ["ui", "core", "ui", {}], "ui_close": ["ui", "core", "ui", {}],
	"ui_tab": ["ui", "core", "ui", {}], "ui_error": ["ui", "core", "ui", {}], "ui_success": ["ui", "core", "ui", {}],
	"ui_notify": ["sfx", "core", "ui", {}],
	"correct": ["sfx", "core", "feedback", {}], "try_again": ["sfx", "core", "feedback", {}],
	"saved": ["sfx", "core", "feedback", {}], "xp_tick": ["sfx", "core", "stinger", {}],
	"boss_hit": ["sfx", "core", "feedback", {}],
	"footstep_grass_a": ["sfx", "core", "world", {}], "footstep_grass_b": ["sfx", "core", "world", {}],
	"footstep_grass_c": ["sfx", "core", "world", {}], "footstep_stone_a": ["sfx", "core", "world", {}],
	"footstep_stone_b": ["sfx", "core", "world", {}], "footstep_stone_c": ["sfx", "core", "world", {}],
	"streak": ["stinger", "core", "stinger", {}],
	"quest_complete": ["stinger", "core", "stinger", {"reduced": true}],
	"reward": ["stinger", "core", "stinger", {"reduced": true}],
	"level_up": ["stinger", "core", "stinger", {"reduced": true}],
	"boss_defeated": ["stinger", "core", "stinger", {"reduced": true}],
	"match_start": ["stinger", "core", "stinger", {}],
	"match_win": ["stinger", "core", "stinger", {"reduced": true}],
	"match_lose_gentle": ["stinger", "core", "stinger", {}],
}

static var _streams: Dictionary = {}


## The fixture catalog (files under res://tests/fixtures/audio/, never loaded from disk — see `stream`).
static func catalog() -> AudioCatalog:
	var list: Array = []
	for id: String in ENTRIES.keys():
		var row: Array = ENTRIES[id] as Array
		var extra: Dictionary = row[3] as Dictionary
		var kind: String = String(row[0])
		var e: Dictionary = {"id": id, "kind": kind, "bundle_id": row[1],
			"file": "res://tests/fixtures/audio/%s.ogg" % String(extra.get("file", id)),
			"bus": "Music" if kind == "music" else "SFX", "loop": kind in ["music", "ambience"]}
		if not String(row[2]).is_empty():
			e["priority"] = row[2]
		if kind in ["sfx", "ui", "stinger"]:
			e["visual_cue"] = "cue_" + id
		if bool(extra.get("reduced", false)):
			e["reduced_motion_file"] = "res://tests/fixtures/audio/%s_short.ogg" % id
		list.append(e)
	var c: AudioCatalog = AudioCatalog.from_dict({"version": 1, "entries": list})
	c.exists = func(path: String) -> bool: return not path.contains("missing")
	return c


## A generated tone for `path` (0.2 s for a short sound, 1 s for music/ambience; null for a `broken` file).
static func stream(path: String) -> AudioStream:
	if path.contains("broken") or path.contains("missing"):
		return null
	if _streams.has(path):
		return _streams[path] as AudioStream
	var long: bool = path.contains("/zone.") or path.contains("/amb.") or path.get_file().get_basename() in [
		"menu", "hub", "learning", "boss", "arena", "mg_music"]
	var seconds: float = 1.0 if long else 0.2
	var data: PackedByteArray = PackedByteArray()
	var count: int = int(seconds * MIX_RATE)
	var freq: float = 220.0 + float(path.hash() % 400)
	for i: int in count:
		var sample: int = int(sin(TAU * freq * float(i) / MIX_RATE) * 0.2 * 32767.0)
		data.append(sample & 0xFF)
		data.append((sample >> 8) & 0xFF)
	var wav: AudioStreamWAV = AudioStreamWAV.new()
	wav.format = AudioStreamWAV.FORMAT_16_BITS
	wav.mix_rate = MIX_RATE
	wav.data = data
	_streams[path] = wav
	return wav


## A fresh AudioDirector under `parent` on the fixture catalog: no crossfade time, no Web interaction gate.
static func director(parent: Node, voices: int = 8) -> Node:
	var d: Node = (load(DIRECTOR) as GDScript).new() as Node
	d.name = "TestAudioDirector"
	d.set("follow_settings", false)
	parent.add_child(d)
	d.call("setup", catalog(), voices)
	d.set("loader", func(path: String) -> AudioStream: return stream(path))
	d.set("require_interaction", false)
	d.set("crossfade_seconds", 0.0)
	return d
