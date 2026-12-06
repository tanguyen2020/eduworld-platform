class_name InteractiveAnswer
extends AnswerModel
## `interactive` → `{state, action_log?}`: the widget state plus its action log, checked by the Go validator the
## question names (server only). Bounded by the contract (≤ 50 state keys, ≤ 500 actions, action ≤ 64 chars).
## Widgets this client draws: `balance_scale@1.x` (state `{right_weights}`, moves `place`/`remove {w}` kept by
## BalanceScaleModel — the server replays them) and `number_line` (state `{value}`); any other widget or major version
## shows "update required" in the item (F063-AC-26).

const MAX_STATE_KEYS: int = 50
const MAX_ACTIONS: int = 500
const ACTION_MAX_LENGTH: int = 64
const MAX_ARGS: int = 20
const NUMBER_LINE: String = "number_line"

var widget: String = ""
var widget_version: String = ""
var config: Dictionary = {}
var state: Dictionary = {}
var action_log: Array[Dictionary] = []
## The balance of a `balance_scale` item (null for other widgets or a config outside the schema).
var balance: BalanceScaleModel = null


func _on_setup() -> void:
	widget = String(payload.get("widget", "")) if payload.get("widget") is String else ""
	widget_version = String(payload.get("widget_version", "")) if payload.get("widget_version") is String else ""
	config = payload.get("config", {}) as Dictionary if payload.get("config") is Dictionary else {}
	state = {}
	action_log = []
	balance = null
	if BalanceScaleModel.supports(widget, widget_version):
		var model: BalanceScaleModel = BalanceScaleModel.new()
		if model.configure(config):
			balance = model


func is_supported() -> bool:
	return widget == NUMBER_LINE or balance != null


func set_state(key: String, value: Variant) -> void:
	if not state.has(key) and state.size() >= MAX_STATE_KEYS:
		return
	state[key] = value
	_notify()


func log_action(t_ms: int, action: String, args: Dictionary = {}) -> void:
	if action_log.size() >= MAX_ACTIONS:
		return
	var entry: Dictionary = {"t_ms": maxi(0, t_ms), "action": action.left(ACTION_MAX_LENGTH)}
	if not args.is_empty() and args.size() <= MAX_ARGS:
		entry["args"] = args
	action_log.append(entry)


## `balance_scale`: puts available weight `slot` on the right pan (one logged move). False when not allowed.
func place_weight(slot: int, t_ms: int) -> bool:
	return balance != null and _record(balance.place(slot), t_ms)


## `balance_scale`: takes weight `slot` back off the right pan (one logged move). False when not allowed.
func remove_weight(slot: int, t_ms: int) -> bool:
	return balance != null and _record(balance.remove(slot), t_ms)


func _record(move: Dictionary, t_ms: int) -> bool:
	if move.is_empty():
		return false
	log_action(t_ms, String(move["action"]), move["args"] as Dictionary)
	set_state("right_weights", balance.right_weights())
	return true


func is_complete() -> bool:
	if balance != null:
		return not balance.right_slots().is_empty()
	return is_supported() and not state.is_empty()


func to_response() -> Dictionary:
	if not is_complete():
		return {}
	var out: Dictionary = {"state": state.duplicate(true)}
	if not action_log.is_empty():
		out["action_log"] = action_log.duplicate(true)
	return out


func restore(response: Dictionary) -> void:
	var saved: Variant = response.get("state")
	if balance != null:
		_restore_balance(saved, response.get("action_log"))
		return
	if saved is Dictionary:
		for key: Variant in (saved as Dictionary).keys():
			set_state(String(key), (saved as Dictionary)[key])


## Resume of a balance: the saved log is replayed (so the next moves extend it and the server replay still matches);
## without a usable log the saved weights go back on the pan, each counted as a move.
func _restore_balance(saved: Variant, log: Variant) -> void:
	action_log = []
	var weights: Variant = (saved as Dictionary).get("right_weights") if saved is Dictionary else null
	if log is Array and not (log as Array).is_empty() and balance.replay(log as Array):
		for entry: Variant in (log as Array):
			var e: Dictionary = entry as Dictionary
			var args: Dictionary = e.get("args", {}) as Dictionary if e.get("args") is Dictionary else {}
			log_action(int(e.get("t_ms", 0)), String(e.get("action", "")), {"w": int(args.get("w", 0))})
	else:
		balance.restore_weights(weights)
	state = {"right_weights": balance.right_weights()} if not balance.right_slots().is_empty() else {}
	_notify()
