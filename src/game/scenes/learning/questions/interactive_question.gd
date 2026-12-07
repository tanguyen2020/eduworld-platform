extends QuestionRendererBase
## `interactive`: draws the widget named by the payload. This client ships `balance_scale@1.x` (BalanceScale.tscn:
## tap a weight to put it on the right plate, tap it again to take it off; each tap is one `place`/`remove {w}` move
## of the action log the server replays) and `number_line` (a slider over `config.min…max` by `config.step`, state
## `{value}`, each move logged); another widget or major version shows "update required" in the item (F063-AC-26) —
## the student can leave and keep the progress. Emits `{state, action_log}`.
## Phone layout of the balance (STUDENT_GAME_UX_LEARNING §4.3): on the compact phone canvas the question card and the
## instruction stand in a column on the left and the whole balance (status, both plates, tray) on the right, from the
## top of the board — stacked under the card, the balance would sit below the fold of the 540-unit canvas. Elsewhere
## the rows stack. A board too narrow for that (the question card column would be narrower than
## `component.question_card.side_min_width`: the smallest phone at the bigger sizes of grades 1–5) stacks the balance
## under the card as on a larger window (the status line above the drawing still shows without scrolling; the
## instruction line gives its room for it when needed), as does a question too tall for its column.

const BALANCE_SCENE: PackedScene = preload("res://scenes/learning/questions/widgets/BalanceScale.tscn")
const BALANCE_PROMPT_KEY: String = "ui.balance_scale.prompt"

var slider: HSlider = null
var value_label: Label = null
var notice: Label = null
var balance: BalanceScaleWidget = null
## Width of the row at which the side layout left the question card too narrow (stacked there); -1 = none.
var _narrow_width: float = -1.0


func _make_answer() -> AnswerModel:
	return InteractiveAnswer.new()


func _build() -> void:
	var model: InteractiveAnswer = answer as InteractiveAnswer
	stem_variation = _stem_variation_for(model.is_supported() and model.balance != null and AppState.compact)
	_add_stem(%Stem as Control)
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
		# The card column changed width or height (side layout laid out, words wrapped): fitted again, so a side layout
		# that leaves the card too narrow or too tall gives way at once.
		(%Lead as Control).resized.connect(func() -> void: layout_invalidated.emit())
		_apply_side()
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
## band touch target (BalanceScaleWidget.fit_to), so the status line above the drawing shows without scrolling. In the
## phone side layout the balance is fitted to the whole height, beside the question card.
func fit_height(available: float, tall: bool) -> float:
	if balance != null and _wants_side() != is_side():
		_apply_side()
	if balance != null:
		(%Prompt as Label).visible = true
	var used: float = super.fit_height(available, tall)
	if balance == null:
		return used
	if is_side():
		var split: BoxContainer = %Split as BoxContainer
		var row: float = split.get_combined_minimum_size().y
		var fitted: float = balance.fit_to(available)
		# The question card keeps a readable column beside the balance, else the balance stacks under it. Judged on the
		# whole row (the "Xem thêm" column of a stacked layout gives its width back once the balance fits beside).
		var card_width: float = _row_width() - balance.get_combined_minimum_size().x \
				- float(split.get_theme_constant(&"separation"))
		if split.size.x > 0.0 and card_width < float(UiTokens.COMPONENT_QUESTION_CARD_SIDE_MIN_WIDTH):
			return _stack_instead(available, tall)
		# A question card too long for the column: the instruction line gives its lines to it (the status line and the
		# tray beside it still show what to do), as the plate names do on the balance.
		var prompt: Label = %Prompt as Label
		var lead: float = (%Lead as Control).get_combined_minimum_size().y
		if lead > available:
			prompt.visible = false
			lead = (%Lead as Control).get_combined_minimum_size().y
		var side_used: float = used - row + maxf(lead, fitted)
		# Even so taller than the board (a long question in its column): stacked, the card gets the whole width.
		if split.size.x > 0.0 and side_used > available + 1.0:
			return _stack_instead(available, tall)
		return side_used
	var rest: float = used - balance.get_combined_minimum_size().y
	# Stacked on a phone (a board too narrow for the side layout): the instruction line gives its room when the balance
	# does not fit under the card — the status line and as much of the drawing as possible show without scrolling.
	if AppState.compact and rest + balance.fit_to(available - rest) > available + 1.0:
		(%Prompt as Label).visible = false
		rest = super.fit_height(available, tall) - balance.get_combined_minimum_size().y
	return rest + balance.fit_to(available - rest)


## The side layout does not fit this row: the balance stacks under the card at this row width (judged again on the
## next pass once laid out — the first pass may run before the board has its width).
func _stack_instead(available: float, tall: bool) -> float:
	_narrow_width = _row_width()
	_apply_side()
	layout_invalidated.emit.call_deferred()
	return fit_height(available, tall)


## The question card and the instruction stand left of the balance (phone side layout).
func is_side() -> bool:
	return balance != null and not (%Split as BoxContainer).vertical


func set_compact(on: bool) -> void:
	super.set_compact(on)
	_apply_side()


## Side layout on the compact phone canvas only (AppState.compact): a larger window keeps the stacked balance, which
## fits there (a question that turns compact on it only tightens its spacing).
func _apply_side() -> void:
	if balance == null:
		return
	var side: bool = _wants_side()
	(%Split as BoxContainer).vertical = not side
	(%Prompt as Label).visible = true
	# On the compact canvas the stem reads between the band body and stem sizes (Theme `StemLabelCompact`) — beside the
	# balance and stacked over it alike: redrawn when the window crosses the compact breakpoint.
	if stem_variation != _stem_variation_for(AppState.compact) and card != null:
		stem_variation = _stem_variation_for(AppState.compact)
		var stem: Control = %Stem as Control
		for child: Node in stem.get_children():
			stem.remove_child(child)
			child.queue_free()
		read_aloud = null
		_add_stem(stem)
	# Beside the question the balance column is as wide as the balance needs (BalanceScaleWidget.fit_to); the question
	# card takes the rest of the row.
	(%Answers as Control).size_flags_horizontal = Control.SIZE_FILL if side else Control.SIZE_EXPAND_FILL
	# A taller question card does not stretch the balance (it stays at the top of the board, whole).
	(%Answers as Control).size_flags_vertical = Control.SIZE_SHRINK_BEGIN if side else Control.SIZE_FILL
	balance.set_side(side)


## Side layout wanted: the compact canvas, unless this row width already left the card too narrow.
func _wants_side() -> bool:
	return AppState.compact and not (_narrow_width > 0.0 and absf(_row_width() - _narrow_width) < 1.0)


## Width of the question row without the "Xem thêm" column of the activity renderer.
func _row_width() -> float:
	return (%Split as Control).size.x + beside_width


static func _stem_variation_for(compact_canvas: bool) -> StringName:
	return &"StemLabelCompact" if compact_canvas else &"StemLabel"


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
