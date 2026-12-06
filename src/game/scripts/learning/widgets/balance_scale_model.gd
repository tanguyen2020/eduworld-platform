class_name BalanceScaleModel
extends RefCounted
## Client state of the `balance_scale@1.0` widget (QUESTION_BANK §3.11, specs/schemas/question-widgets/
## balance_scale.v1.schema.json). The weights of the left pan are fixed; the student moves the available weights
## (each one at most once) onto the right pan and back, at most `max_moves` moves — the same moves the server replays
## (`place {w}` / `remove {w}`, widget/balance_scale_v1.go). Pure state, no scoring: the target of the validator
## (`answer_key.params.target`) never reaches the client (AGENTS R6); `tilt()` only says which pan holds more, the
## way a real scale shows it (display, like the lever of physics_lever), never right / wrong (ADR-0016).

enum Tilt { LEFT_DOWN = -1, LEVEL = 0, RIGHT_DOWN = 1 }

const WIDGET: String = "balance_scale"
## Widget versions this client draws (major 1; another major → "update required" in the item, F063-AC-26).
const MAJOR: String = "1"
## Bounds of the config schema.
const MAX_WEIGHTS: int = 10
const MIN_WEIGHT: int = 1
const MAX_WEIGHT: int = 1000
const MAX_MOVES_LIMIT: int = 50
const CONFIG_KEYS: PackedStringArray = ["left_weights", "available_weights", "max_moves"]
const ACTION_PLACE: String = "place"
const ACTION_REMOVE: String = "remove"

var left_weights: Array[int] = []
## The available weights in config order; one slot per weight (two weights of 2 are two slots).
var slots: Array[int] = []
## `on_right[i]`: slot `i` sits on the right pan.
var on_right: Array[bool] = []
var max_moves: int = 0
var moves_used: int = 0
## Slots on the right pan in the order they were placed (the order of `right_weights`).
var _right_order: Array[int] = []


static func supports(widget: String, version: String) -> bool:
	return widget == WIDGET and version.get_slice(".", 0) == MAJOR


## Reads the render payload `config`; false when it is outside the schema (the item then shows "update required").
func configure(config: Dictionary) -> bool:
	for key: Variant in config.keys():
		if not String(key) in CONFIG_KEYS:
			return false
	var left: Array[int] = _weights(config.get("left_weights"))
	var available: Array[int] = _weights(config.get("available_weights"))
	var moves: int = _integer(config.get("max_moves"))
	if left.is_empty() or available.is_empty() or moves < 1 or moves > MAX_MOVES_LIMIT:
		return false
	left_weights = left
	slots = available
	max_moves = moves
	reset()
	return true


func reset() -> void:
	on_right = []
	on_right.resize(slots.size())
	on_right.fill(false)
	_right_order = []
	moves_used = 0


func moves_left() -> int:
	return maxi(0, max_moves - moves_used)


## Slot `slot` can move (onto or off the right pan) now.
func can_move(slot: int) -> bool:
	return slot >= 0 and slot < slots.size() and moves_left() > 0


## Puts slot `slot` on the right pan; returns the logged move `{action, args: {w}}` or {} when not allowed.
func place(slot: int) -> Dictionary:
	if not can_move(slot) or on_right[slot]:
		return {}
	on_right[slot] = true
	_right_order.append(slot)
	moves_used += 1
	return {"action": ACTION_PLACE, "args": {"w": slots[slot]}}


## Takes slot `slot` back off the right pan; returns the logged move or {} when not allowed.
func remove(slot: int) -> Dictionary:
	if not can_move(slot) or not on_right[slot]:
		return {}
	on_right[slot] = false
	_right_order.erase(slot)
	moves_used += 1
	return {"action": ACTION_REMOVE, "args": {"w": slots[slot]}}


## Weights on the right pan, in the order they were placed (`state.right_weights`).
func right_weights() -> Array[int]:
	var out: Array[int] = []
	for slot: int in _right_order:
		out.append(slots[slot])
	return out


## Slots on the right pan in placement order.
func right_slots() -> Array[int]:
	return _right_order.duplicate()


func left_total() -> int:
	return _sum(left_weights)


func right_total() -> int:
	return _sum(right_weights())


func tilt() -> Tilt:
	var diff: int = right_total() - left_total()
	if diff == 0:
		return Tilt.LEVEL
	return Tilt.RIGHT_DOWN if diff > 0 else Tilt.LEFT_DOWN


## Rebuilds the slots from a saved action log (resume): the same rules as the server replay. False (and an empty
## scale) when one move is not allowed.
func replay(log: Array) -> bool:
	reset()
	if log.size() > max_moves:
		return false
	for entry: Variant in log:
		if not entry is Dictionary:
			reset()
			return false
		var e: Dictionary = entry as Dictionary
		var args: Dictionary = e.get("args", {}) as Dictionary if e.get("args") is Dictionary else {}
		var w: int = _integer(args.get("w"))
		var slot: int = -1
		match String(e.get("action", "")):
			ACTION_PLACE:
				slot = _find_slot(w, false)
				if slot < 0 or place(slot).is_empty():
					reset()
					return false
			ACTION_REMOVE:
				slot = _find_slot(w, true)
				if slot < 0 or remove(slot).is_empty():
					reset()
					return false
			_:
				reset()
				return false
	return true


## Puts the saved `right_weights` back on the right pan when no log came with them; each weight counts as one move
## (no move is invented for the log). Weights that are not available are ignored.
func restore_weights(weights: Variant) -> void:
	reset()
	if not weights is Array:
		return
	for value: Variant in (weights as Array):
		var slot: int = _find_slot(_integer(value), false)
		if slot >= 0:
			place(slot)


func _find_slot(w: int, placed: bool) -> int:
	for i: int in slots.size():
		if slots[i] == w and on_right[i] == placed:
			return i
	return -1


## Integer weights of a JSON array (numbers arrive as floats); [] when the list is outside the schema.
static func _weights(value: Variant) -> Array[int]:
	var out: Array[int] = []
	if not value is Array or (value as Array).is_empty() or (value as Array).size() > MAX_WEIGHTS:
		return out
	for v: Variant in (value as Array):
		var w: int = _integer(v)
		if w < MIN_WEIGHT or w > MAX_WEIGHT:
			return [] as Array[int]
		out.append(w)
	return out


## A JSON integer (int or whole float); -1 otherwise.
static func _integer(value: Variant) -> int:
	if value is int:
		return value as int
	if value is float and is_equal_approx(float(value), roundf(float(value))):
		return int(value)
	return -1


static func _sum(ws: Array[int]) -> int:
	var t: int = 0
	for w: int in ws:
		t += w
	return t
