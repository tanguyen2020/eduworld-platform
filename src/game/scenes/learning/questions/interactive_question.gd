extends QuestionRendererBase
## `interactive`: draws the widget named by the payload. This client ships `balance_scale@1.x` (BalanceScale.tscn:
## tap a weight to put it on the right plate, tap it again to take it off; each tap is one `place`/`remove {w}` move
## of the action log the server replays) and `number_line` (a slider over `config.min…max` by `config.step`, state
## `{value}`, each move logged); another widget or major version shows "update required" in the item (F063-AC-26) —
## the student can leave and keep the progress. Emits `{state, action_log}`.

const BALANCE_SCENE: PackedScene = preload("res://scenes/learning/questions/widgets/BalanceScale.tscn")
const BALANCE_PROMPT_KEY: String = "ui.balance_scale.prompt"

var slider: HSlider = null
var value_label: Label = null
var notice: Label = null
var balance: BalanceScaleWidget = null


func _make_answer() -> AnswerModel:
	return InteractiveAnswer.new()


func _build() -> void:
	_add_stem(%Stem as Control)
	var model: InteractiveAnswer = answer as InteractiveAnswer
	var box: VBoxContainer = %Answers as VBoxContainer
	if not model.is_supported():
		notice = Label.new()
		notice.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		notice.text = "ui.activity_player.update_required"
		box.add_child(notice)
		return
	if model.balance != null:
		(%Prompt as Label).text = BALANCE_PROMPT_KEY
		balance = BALANCE_SCENE.instantiate() as BalanceScaleWidget
		box.add_child(balance)
		balance.setup(model.balance, _band())
		balance.weight_tapped.connect(_on_weight_tapped)
		return
	slider = HSlider.new()
	slider.min_value = float(model.config.get("min", 0))
	slider.max_value = float(model.config.get("max", 10))
	slider.step = maxf(0.0001, float(model.config.get("step", 1)))
	slider.tick_count = clampi(int((slider.max_value - slider.min_value) / slider.step) + 1, 2, 51)
	slider.ticks_on_borders = true
	slider.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	slider.value_changed.connect(_on_value_changed)
	box.add_child(slider)
	value_label = Label.new()
	value_label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	box.add_child(value_label)


## F099 + live run 2026-12-06: the balance fits the board before the question scrolls — its weights shrink towards the
## band touch target (BalanceScaleWidget.fit_to), so the status line above the drawing shows without scrolling.
func fit_height(available: float, tall: bool) -> float:
	var used: float = super.fit_height(available, tall)
	if balance == null:
		return used
	var rest: float = used - balance.get_combined_minimum_size().y
	return rest + balance.fit_to(available - rest)


func is_supported() -> bool:
	return (answer as InteractiveAnswer).is_supported()


func _band() -> String:
	return context.grade_band if context != null and not context.grade_band.is_empty() else String(AppState.grade_band)


## A tap on weight `slot`: off the plate → `place`, on the plate → `remove` (one move each; refused when locked or
## when no move is left).
func _on_weight_tapped(slot: int) -> void:
	if is_input_locked():
		return
	var model: InteractiveAnswer = answer as InteractiveAnswer
	var t_ms: int = context.now_msec() if context != null else 0
	if model.balance.on_right[slot]:
		model.remove_weight(slot, t_ms)
	else:
		model.place_weight(slot, t_ms)


func _on_value_changed(value: float) -> void:
	if locked:
		return
	var model: InteractiveAnswer = answer as InteractiveAnswer
	model.log_action(context.now_msec() if context != null else 0, "set_value", {"value": value})
	model.set_state("value", value)


func _refresh() -> void:
	if balance != null:
		balance.locked = is_input_locked()
		balance.refresh()
		return
	if slider == null:
		return
	var model: InteractiveAnswer = answer as InteractiveAnswer
	if model.state.has("value") and not is_equal_approx(slider.value, float(model.state["value"])):
		slider.set_value_no_signal(float(model.state["value"]))
	slider.editable = not locked
	value_label.text = str(model.state.get("value", "")) if model.state.has("value") else ""
