class_name QuizActivityRenderer
extends ActivityRendererBase
## Renderer of `quiz` (and base of `interactive_exercise`): one question item at a time from `attempt.items`, drawn by
## the scene QuestionRendererRegistry gives for its `type` (GODOT_ARCHITECTURE §6.2). Resumes at the first item without
## a saved answer and restores saved answers (F063-AC-07). "Kiểm tra" turns the question's `response_prepared` into an
## `ActivityResponseSubmission` `{kind: question, position, response, client_elapsed_ms}` (F063-AC-05); the elapsed
## time is informative only — the server uses its own clock (ADR-0016). An item type this client cannot draw shows
## `ui.activity_player.update_required` in the content area (F063-AC-26).
## Phone layout (STUDENT_GAME_UX_LEARNING §3.3a, same approach as the F073 mini-game fix): on the compact phone canvas
## (AppState.compact) the question is compact (`QuestionCardCompact`, `AnswerBoxCompact`); a question that does not fit
## the board on a larger window turns compact too before it scrolls. While part of the question is still below the
## visible board, "Xem thêm" (arrow down, touch-target sized) stands in a column at the right of the question, just
## above "Kiểm tra", and scrolls one page down. Display only (AGENTS R1).

const UNSUPPORTED_KEY: String = "ui.activity_player.update_required"
const MORE_KEY: String = "ui.activity_player.more_below"
## Times "Xem thêm" may come or go within one frame (see `_more_flips`).
const MORE_FLIPS_MAX: int = 4

var index: int = -1
var question: QuestionRendererBase = null
var unsupported: bool = false
var shown_at_msec: int = 0
## The scroll box of the question and the "Xem thêm" cue beside it (shown while more of the question is below).
var scroll: ScrollContainer = null
var more_below: Button = null
## Times "Xem thêm" came or went in the frame `_flips_frame`: its column narrows the question, which can make it fit
## again — past `MORE_FLIPS_MAX` in one frame the button stays (live run 2026-12-08: it came and went without end inside
## one frame until the player crashed).
var _more_flips: int = 0
var _flips_frame: int = -1


func _ready() -> void:
	scroll = get_node_or_null("Scroll") as ScrollContainer
	if scroll == null:
		return
	# The scroll box moves into a `Play` row (where it stood) with a column for "Xem thêm" on its right.
	var play: HBoxContainer = HBoxContainer.new()
	play.name = "Play"
	play.theme_type_variation = &"ToolbarBox"
	play.size_flags_vertical = Control.SIZE_EXPAND_FILL
	add_child(play)
	move_child(play, scroll.get_index())
	scroll.reparent(play, false)
	scroll.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	var side: VBoxContainer = VBoxContainer.new()
	side.name = "Side"
	side.alignment = BoxContainer.ALIGNMENT_END
	play.add_child(side)
	more_below = UiBuild.button(MORE_KEY, "arrow_down", &"SecondaryButton")
	more_below.name = "MoreBelow"
	more_below.visible = false
	more_below.pressed.connect(scroll_down)
	side.add_child(more_below)
	var bar: VScrollBar = scroll.get_v_scroll_bar()
	bar.changed.connect(_on_bar_changed)
	bar.value_changed.connect(func(_value: float) -> void: _refresh_more())
	AppState.compact_changed.connect(_on_compact_changed)


func _exit_tree() -> void:
	if AppState.compact_changed.is_connected(_on_compact_changed):
		AppState.compact_changed.disconnect(_on_compact_changed)


func setup(attempt_model: AttemptModel, ctx: RendererContext) -> void:
	super.setup(attempt_model, ctx)
	if not attempt.items.is_empty():
		show_index(attempt.resume_index())


func show_index(i: int) -> void:
	_clear()
	index = clampi(i, 0, attempt.items.size() - 1)
	var item: QuestionRenderModel = attempt.items[index]
	var content: Control = %Content as Control
	question = QuestionRendererRegistry.instantiate(item.type)
	unsupported = question == null
	if unsupported:
		var notice: Label = Label.new()
		notice.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		notice.text = UNSUPPORTED_KEY
		content.add_child(notice)
	else:
		wire_question(question)
		content.add_child(question)
		question.set_compact(AppState.compact)
		question.setup(item, context)
		question.restore(attempt.saved_response(item.position))
		question.answer_changed.connect(_on_question_changed)
		question.response_prepared.connect(_on_response_prepared)
		question.choice_tapped.connect(func(repeated: bool) -> void: choice_tapped.emit(repeated))
	shown_at_msec = context.now_msec() if context != null else Time.get_ticks_msec()
	if scroll != null:
		scroll.scroll_vertical = 0
	_refresh_more.call_deferred()
	item_shown.emit(item.position)
	answer_changed.emit(is_answer_complete())


func check() -> bool:
	return question != null and question.commit()


func show_result(result: ResponseResultModel) -> void:
	if question != null:
		question.set_locked(true)
		# F098: the graded tile shows the server's verdict (and the right answer only when the server sent it).
		question.show_verdict(result)
		if result != null and result.has_verdict:
			question.settle_after_grading()


func supports_instant_answer() -> bool:
	return true


## F099: the question is centred in the scroll box and its answer tiles grow into the free room (STUDENT_GAME_UX_LEARNING
## §3.3a); content taller than the box still scrolls from the top.
func fit_layout(available: float, tall: bool) -> float:
	if question == null:
		return -1.0
	(%Content as VBoxContainer).alignment = BoxContainer.ALIGNMENT_CENTER
	question.size_flags_vertical = Control.SIZE_FILL
	question.row_width = _row_width()
	var used: float = question.fit_height(available, tall)
	if used > available + 1.0 and not question.compact:
		# Too tall for the board: tighten the question before it scrolls ("Xem thêm" then shows what is left).
		question.set_compact(true)
		used = question.fit_height(available, tall)
	if used > available + 1.0 and question.fold_stem():
		# Graded and still too tall (review 2026-12-10, v5): the card folds for good so every tile stands whole.
		used = question.fit_height(available, tall)
	_refresh_more.call_deferred()
	_reveal_verdict.call_deferred()
	return used


## Height of body the graded tiles need to stand whole in view together (their union, top to bottom, with the room of
## this renderer around its scroll box); 0 before grading.
func verdict_height() -> float:
	if question == null or not is_instance_valid(question) or not question.locked:
		return 0.0
	var top: float = INF
	var bottom: float = -INF
	for b: Button in question.verdict_tiles():
		var r: Rect2 = QuestionRendererBase.verdict_rect(b)
		top = minf(top, r.position.y)
		bottom = maxf(bottom, r.end.y)
	if bottom <= top:
		return 0.0
	return bottom - top + maxf(size.y - scroll.size.y, 0.0)


## After grading: the board scrolls so the graded tiles — the chosen one and the right one — are in view (both when they
## fit one page, else the first of them).
func _reveal_verdict() -> void:
	if question == null or not is_instance_valid(question) or scroll == null or not question.locked:
		return
	var tiles: Array[Button] = question.verdict_tiles()
	if tiles.is_empty():
		return
	var origin: float = (%Content as Control).get_global_rect().position.y
	var top: float = INF
	var bottom: float = -INF
	for b: Button in tiles:
		var r: Rect2 = QuestionRendererBase.verdict_rect(b)
		top = minf(top, r.position.y - origin)
		bottom = maxf(bottom, r.end.y - origin)
	var page: float = scroll.size.y
	var at: float = float(scroll.scroll_vertical)
	if bottom - top > page or top < at:
		at = top
	elif bottom > at + page:
		at = bottom - page
	if absf(at - float(scroll.scroll_vertical)) >= 1.0:
		scroll.scroll_vertical = int(at)


## Width of the question row without the "Xem thêm" column: the play row less its spacing (stable while the column
## comes and goes); 0 before the row is laid out. The play row is measured from the window down
## (`UiBuild.room_width`), never from its own size: a question wider than the board widens the play row, and a row width read back from it kept the
## question that wide (live run 2026-12-08: the graded balance pushed the whole player off a 640×360 window).
func _row_width() -> float:
	var play: Control = scroll.get_parent() as Control if scroll != null else null
	if play == null or play.size.x <= 0.0:
		return 0.0
	var room: float = UiBuild.room_width(self)
	var width: float = minf(play.size.x, room) if room > 0.0 else play.size.x
	return width - float(play.get_theme_constant(&"separation"))


## "Xem thêm": one page of the question further down.
func scroll_down() -> void:
	if scroll == null:
		return
	var bar: VScrollBar = scroll.get_v_scroll_bar()
	scroll.scroll_vertical = int(minf(bar.value + bar.page, bar.max_value - bar.page))


## Part of the question still below the visible board, in px.
func hidden_below() -> float:
	if scroll == null:
		return 0.0
	var bar: VScrollBar = scroll.get_v_scroll_bar()
	return maxf(bar.max_value - bar.page - bar.value, 0.0)


## The board's content changed size: "Xem thêm" is judged again and, once graded, the graded tiles brought into view
## (a scroll asked for before the content grew was cut to the old end).
func _on_bar_changed() -> void:
	_refresh_more()
	_reveal_verdict()


func _refresh_more() -> void:
	if more_below == null or not is_instance_valid(more_below):
		return
	var was: bool = more_below.visible
	var below: bool = question != null and hidden_below() > 1.0
	if below:
		question.row_width = _row_width()
		# Phone fit (review 2026-12-08): a question that fits across the whole row — its choice tiles wrap less there —
		# gets that width; the column of "Xem thêm" would keep it narrower and taller than the board for good.
		var planned: float = question.planned_height()
		below = not (planned >= 0.0 and planned <= scroll.size.y + 1.0)
	if _flips_frame != Engine.get_process_frames():
		_flips_frame = Engine.get_process_frames()
		_more_flips = 0
	if was and not below and _more_flips >= MORE_FLIPS_MAX:
		below = true
	if below != was:
		_more_flips += 1
	more_below.visible = below
	if question != null:
		if more_below.visible != was:
			# The question lost or got back the width of this column: it lays its rows out again.
			question.layout_invalidated.emit.call_deferred()
		# The question would get this width back without "Xem thêm" (a phone side layout judges its room with it).
		question.beside_width = more_below.get_combined_minimum_size().x if more_below.visible else 0.0


func _on_compact_changed(on: bool) -> void:
	if question != null:
		question.set_compact(on)
	_refresh_more.call_deferred()


func set_instant_answer(on: bool, two_taps: bool = false) -> void:
	if question != null:
		question.set_instant_answer(on, two_taps)


func set_grading(on: bool) -> void:
	if question != null:
		question.set_grading(on)


func advance() -> bool:
	if is_last():
		return false
	show_index(index + 1)
	return true


func current_position() -> int:
	var item: QuestionRenderModel = current_item()
	return item.position if item != null else 0


func current_item() -> QuestionRenderModel:
	return attempt.items[index] if attempt != null and index >= 0 and index < attempt.items.size() else null


func is_last() -> bool:
	return attempt == null or index >= attempt.items.size() - 1


func progress() -> Vector2i:
	return Vector2i(index + 1, attempt.items.size() if attempt != null else 0)


func is_answer_complete() -> bool:
	return question != null and question.is_complete() and not question.locked


func select_index(i: int) -> void:
	if question != null:
		question.select_index(i)


func set_locked(locked: bool) -> void:
	if question != null:
		question.set_locked(locked)


func current_item_unsupported() -> bool:
	return unsupported


func teardown() -> void:
	_clear()


func _clear() -> void:
	var content: Control = get_node_or_null("%Content") as Control
	if content != null:
		for child: Node in content.get_children():
			content.remove_child(child)
			child.queue_free()
	question = null
	unsupported = false


func _on_question_changed(complete: bool) -> void:
	answer_changed.emit(complete and not question.locked)


func _on_response_prepared(position: int, response: Dictionary) -> void:
	var now: int = context.now_msec() if context != null else Time.get_ticks_msec()
	response_submitted.emit({
		"kind": "question", "position": position, "response": response, "client_elapsed_ms": maxi(0, now - shown_at_msec),
	})
