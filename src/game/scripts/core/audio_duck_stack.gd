class_name AudioDuckStack
extends RefCounted
## F137 `DuckStack` (F137-AC-07, F137-AC-09; data-model §1): the reasons that lower or silence music + ambience right
## now — `voice` (lồng tiếng, "Đọc to", NPC, Mây: `audio_voice_duck_db`), `stinger` (same level while a stinger plays),
## `listening` (bài nghe/video, F066), `exam` (bài kiểm tra), `timed` (câu/thử thách có giờ), `background` (app ở nền)
## — silenced. Reasons add up; the level in effect is the deepest one; music returns to the Settings level only when
## no reason is left. Pure (no Node).

## Level of a silencing reason (music/ambience paused).
const SILENT_DB: float = -80.0

## reason → level dB (≤ 0).
var _reasons: Dictionary = {}


## Adds or updates `reason` at `level_db` (clamped to [SILENT_DB, 0]).
func push(reason: StringName, level_db: float) -> void:
	_reasons[reason] = clampf(level_db, SILENT_DB, 0.0)


func release(reason: StringName) -> void:
	_reasons.erase(reason)


func has(reason: StringName) -> bool:
	return _reasons.has(reason)


func is_empty() -> bool:
	return _reasons.is_empty()


## The deepest level in effect (0 dB when no reason).
func level_db() -> float:
	var level: float = 0.0
	for v: Variant in _reasons.values():
		level = minf(level, float(v))
	return level


## True when a silencing reason is in effect (music and ambience paused).
func silenced() -> bool:
	return level_db() <= SILENT_DB + 0.5


func reasons() -> Array[StringName]:
	var out: Array[StringName] = []
	for r: Variant in _reasons.keys():
		out.append(r as StringName)
	return out
