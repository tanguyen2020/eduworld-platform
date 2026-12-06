class_name MiniGameQuestionScene
extends MiniGameBase
## Shared look of the mini-game scenes (F073 US5/US6): a stage panel (restyled by the variant), the item drawn by the
## F063 question scene of its type (QuestionRendererRegistry — the same answer models, so the response is exactly the
## `QuestionResponse` of the type), a "Xong" button, an effect strip (✓/✗ icon + text + the server's points) and the
## end summary. `auto_commit`: a single-choice / single true-false item is sent as soon as it is tapped (balloon, gate,
## sign), the other types wait for "Xong" / Enter. An item whose type the mini-game does not accept, or that this client
## cannot draw, shows "update required" and the host lets the student skip it. No clock on the stage: the HUD of
## MiniGameHost (or the ActivityHost header when embedded) is the only one. Display only (AGENTS R1).
## Phone fix (STUDENT_GAME_UX_LEARNING §3.3a): the stage and the "Xong" row share a `Play` row. On the compact phone
## canvas (AppState.compact, 540 logical px tall) "Xong" stands at the bottom-right beside the stage instead of under
## it and the question is compact (`QuestionCardCompact`, `AnswerBoxCompact`), so a 740×360 phone keeps two full rows
## of cards in view; a question that does not fit its stage on a larger window (inside the activity player) turns
## compact too. When more of the question is below, "Xem thêm" (arrow down, beside "Xong") scrolls one page down.

const UNSUPPORTED_KEY: String = "ui.activity_player.update_required"
const AUTO_TYPES: PackedStringArray = ["single_choice", "true_false"]
const MORE_KEY: String = "ui.minigame.more_below"

## Tap = answer for single-choice / single true-false items.
@export var auto_commit: bool = false

var question: QuestionRendererBase = null
var unsupported: bool = false
## The stage plus, on the compact canvas, the action column; and the "Xem thêm" cue (shown while more is below).
var play: HBoxContainer = null
var more_below: Button = null

@onready var _stage: PanelContainer = %Stage
@onready var _content: VBoxContainer = %Content
@onready var _done: Button = %Done
@onready var _effect: PanelContainer = %Effect
@onready var _effect_icon: TextureRect = %EffectIcon
@onready var _effect_text: Label = %EffectText
@onready var _effect_points: Label = %EffectPoints
@onready var _explanation: Label = %Explanation
@onready var _summary: VBoxContainer = %Summary
@onready var _summary_score: Label = %SummaryScore
@onready var _summary_completion: Label = %SummaryCompletion
@onready var _summary_marks: Label = %SummaryMarks
@onready var _actions: BoxContainer = get_node("Actions") as BoxContainer
@onready var _scroll: ScrollContainer = _stage.get_node("Scroll") as ScrollContainer


func _ready() -> void:
	_done.pressed.connect(func() -> void: press_primary())
	_effect.visible = false
	_summary.visible = false
	_done.disabled = true
	_build_play_row()
	var bar: VScrollBar = _scroll.get_v_scroll_bar()
	bar.changed.connect(_refresh_more)
	bar.value_changed.connect(func(_value: float) -> void: _refresh_more())
	AppState.compact_changed.connect(_apply_compact)
	_apply_compact(AppState.compact)


func _exit_tree() -> void:
	if AppState.compact_changed.is_connected(_apply_compact):
		AppState.compact_changed.disconnect(_apply_compact)


## The stage moves into the `Play` row (first child where it stood); "Xem thêm" joins the action box before "Xong".
func _build_play_row() -> void:
	play = HBoxContainer.new()
	play.name = "Play"
	play.theme_type_variation = &"ToolbarBox"
	play.size_flags_vertical = Control.SIZE_EXPAND_FILL
	add_child(play)
	move_child(play, _stage.get_index())
	_stage.reparent(play, false)
	_stage.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	more_below = UiBuild.button(MORE_KEY, "arrow_down", &"SecondaryButton")
	more_below.name = "MoreBelow"
	more_below.visible = false
	more_below.pressed.connect(scroll_down)
	_actions.add_child(more_below)
	_actions.move_child(more_below, 0)


## Compact canvas: the action box is a column at the right of the stage, its buttons at the bottom; otherwise the row
## under the stage (after the effect strip). The question follows (`QuestionCardCompact`, `AnswerBoxCompact`).
func _apply_compact(compact: bool) -> void:
	var host: Node = play if compact else self
	if _actions.get_parent() != host:
		_actions.reparent(host, false)
	if not compact:
		move_child(_actions, _effect.get_index() + 1)
	_actions.vertical = compact
	_actions.size_flags_horizontal = Control.SIZE_SHRINK_END if compact else Control.SIZE_FILL
	if question != null:
		question.set_compact(compact)
	_refresh_more.call_deferred()


## "Xem thêm": one page of the stage further down.
func scroll_down() -> void:
	var bar: VScrollBar = _scroll.get_v_scroll_bar()
	_scroll.scroll_vertical = int(minf(bar.value + bar.page, bar.max_value - bar.page))


## Part of the question (cards) still below the visible stage, in px.
func hidden_below() -> float:
	var bar: VScrollBar = _scroll.get_v_scroll_bar()
	return maxf(bar.max_value - bar.page - bar.value, 0.0)


func _refresh_more() -> void:
	if more_below == null or not is_instance_valid(more_below):
		return
	var hidden: bool = _stage.visible and question != null and hidden_below() > 1.0
	if hidden and not question.compact:
		# Tighten the question first (the next layout pass calls this again).
		question.set_compact(true)
		_refresh_more.call_deferred()
		return
	more_below.visible = hidden


func _apply_variant(style: String) -> void:
	_stage.theme_type_variation = StringName(style)


func _on_present(next: QuestionRenderModel) -> void:
	_clear_content()
	_scroll.scroll_vertical = 0
	_refresh_more.call_deferred()
	_effect.visible = false
	_stage.visible = true
	_summary.visible = false
	question = null
	unsupported = not MiniGameRegistry.accepts(minigame_type, next.type)
	if not unsupported:
		question = QuestionRendererRegistry.instantiate(next.type)
		unsupported = question == null
	if unsupported:
		var notice: Label = Label.new()
		notice.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		notice.text = UNSUPPORTED_KEY
		_content.add_child(notice)
		_done.visible = false
		return
	_done.visible = not (auto_commit and _auto_type(next))
	_content.add_child(question)
	question.set_compact(AppState.compact)
	question.setup(next, context)
	question.answer_changed.connect(_on_answer_changed)
	question.response_prepared.connect(_on_question_prepared)
	_done.disabled = true


func press_primary() -> bool:
	if locked or question == null:
		return false
	return question.commit()


func select_index(index: int) -> void:
	if not locked and question != null:
		question.select_index(index)


func set_locked(value: bool) -> void:
	super.set_locked(value)
	if question != null:
		question.set_locked(value)
	_done.disabled = value or question == null or not question.is_complete()


func is_answer_complete() -> bool:
	return question != null and not locked and question.is_complete()


func current_item_unsupported() -> bool:
	return unsupported


func _on_answer_changed(complete: bool) -> void:
	_done.disabled = locked or not complete
	apply_touch_targets(_content)
	if complete and auto_commit and item != null and _auto_type(item):
		press_primary()


func _on_question_prepared(position: int, response: Dictionary) -> void:
	set_locked(true)
	response_prepared.emit(str(position), response)


func _show_effect(kind: String, result: ResponseResultModel) -> void:
	_effect.visible = true
	match kind:
		MiniGameFeedbackSfx.KIND_CORRECT:
			_effect.theme_type_variation = &"FeedbackCorrectPanel"
			_effect_text.text = "ui.feedback.correct"
		MiniGameFeedbackSfx.KIND_INCORRECT:
			_effect.theme_type_variation = &"FeedbackIncorrectPanel"
			_effect_text.text = "ui.feedback.incorrect"
		_:
			_effect.theme_type_variation = &""
			_effect_text.text = "ui.feedback.saved"
	_effect_icon.custom_minimum_size = Vector2.ONE * UiTokens.COMPONENT_ICON_SIZE
	_effect_icon.texture = MiniGameBase.icon_of(kind)
	_effect_points.text = ("+%d" % result.game_points) if result.has_game_points and result.game_points > 0 else ""
	_explanation.text = result.explanation
	_explanation.visible = not result.explanation.is_empty()


func _on_deferred(_result: ResponseResultModel) -> void:
	_effect.visible = true
	_effect.theme_type_variation = &""
	_effect_icon.texture = MiniGameBase.ICON_SAVED
	_effect_text.text = "ui.feedback.saved"
	_effect_points.text = ""
	_explanation.visible = false


func _on_finish(summary: MiniGameSummaryModel, marks: Array[ResponseResultModel]) -> void:
	_clear_content()
	question = null
	_stage.visible = false
	_done.visible = false
	more_below.visible = false
	_effect.visible = false
	_summary.visible = true
	_summary_score.visible = summary != null and summary.has_game_score
	if _summary_score.visible:
		_summary_score.text = tr("ui.minigame.game_score").format({"points": summary.game_score})
	_summary_completion.visible = summary != null and summary.has_completion
	if _summary_completion.visible:
		_summary_completion.text = tr("ui.minigame.completed" if summary.completion_met else "ui.minigame.not_completed")
	var parts: PackedStringArray = []
	for r: ResponseResultModel in marks:
		parts.append("%d %s" % [r.position, tr(MiniGameBase.mark_key(MiniGameBase.kind_of(r)))])
	_summary_marks.text = "  ".join(parts)
	_summary_marks.visible = not parts.is_empty()


func _on_teardown() -> void:
	_clear_content()
	question = null


func _clear_content() -> void:
	if _content == null:
		return
	for child: Node in _content.get_children():
		_content.remove_child(child)
		child.queue_free()


func _auto_type(q: QuestionRenderModel) -> bool:
	if not q.type in AUTO_TYPES:
		return false
	return q.type != "true_false" or not q.render_payload.has("statements")
