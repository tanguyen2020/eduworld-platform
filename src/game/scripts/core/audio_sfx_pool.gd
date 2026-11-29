class_name AudioSfxPool
extends RefCounted
## F137 SFX pool rules (F137-AC-19; PERFORMANCE_BUDGET §8 `audio_sfx_max_voices`): at most `size` short sounds at once;
## the same event is never started twice within `repeat_guard_ms` (a child tapping fast hears one tick per 80 ms); when
## every voice is busy the lowest-priority one gives way (UI before learning feedback), and a new sound of lower priority
## than every busy voice is dropped. Pure: the voices are slot numbers, AudioDirector owns the players.

## `audio_sfx_max_voices` (CONFIG_DEFAULTS).
var size: int = 8
var repeat_guard_ms: int = 80
## slot → {event, priority, ends_ms}
var _slots: Array[Dictionary] = []
## event → last start ms
var _last: Dictionary = {}


func _init(voices: int = 8, guard_ms: int = 80) -> void:
	size = maxi(1, voices)
	repeat_guard_ms = maxi(0, guard_ms)
	for i: int in size:
		_slots.append({})


## The slot for `event` (priority rank, length `length_ms`) at `now_ms`, or -1 when it must not play.
func claim(event: StringName, priority: int, now_ms: int, length_ms: int) -> int:
	if _last.has(event) and now_ms - int(_last[event]) < repeat_guard_ms:
		return -1
	var pick: int = -1
	var lowest: int = 1 << 30
	for i: int in _slots.size():
		var s: Dictionary = _slots[i]
		if s.is_empty() or int(s.get("ends_ms", 0)) <= now_ms:
			pick = i
			break
		var p: int = int(s.get("priority", 0))
		if p < lowest:
			lowest = p
			pick = i
	if pick < 0:
		return -1
	var busy: Dictionary = _slots[pick]
	if not busy.is_empty() and int(busy.get("ends_ms", 0)) > now_ms and int(busy.get("priority", 0)) > priority:
		return -1
	_slots[pick] = {"event": event, "priority": priority, "ends_ms": now_ms + maxi(1, length_ms)}
	_last[event] = now_ms
	return pick


## Busy voices at `now_ms`.
func busy(now_ms: int) -> int:
	var n: int = 0
	for s: Dictionary in _slots:
		if not s.is_empty() and int(s.get("ends_ms", 0)) > now_ms:
			n += 1
	return n


func release(slot: int) -> void:
	if slot >= 0 and slot < _slots.size():
		_slots[slot] = {}
