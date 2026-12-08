extends VBoxContainer
## Feedback strip of the activity player (STUDENT_GAME_UX_LEARNING §3.3, §4.8, F063-AC-14/17): after the server grades
## an answer it shows ✓/✗ + text (never colour alone, NFR-A11Y-001) in the Theme feedback panel, the feedback of the
## option the student chose, the explanation (with formulas) and "Xem ví dụ giải từng bước" when a worked example
## exists. When FeedbackTiming hides the verdict (`is_correct`/`feedback`/`explanation` null) it only says the answer
## was saved — it never shows right/wrong. Display only: nothing here is computed.

## F149: `block_id` is `feedback.worked_example_block_id` (empty: the overlay opens the first example).
signal worked_example_requested(lesson_id: String, block_id: String)
signal math_failed()

## F096-AC-15 / F097: tick and cross in a coloured disc (design/icons/game; the shipped fonts have no ✓/✗). A wrong
## answer gets a warm, soft panel and kind words — never a punishing red (F097-AC-06, NFR-SAFE-003).
const ICON_CORRECT: Texture2D = preload("res://resources/ui/icons/verdict_correct.svg")
const ICON_INCORRECT: Texture2D = preload("res://resources/ui/icons/verdict_try.svg")

var result: ResponseResultModel = null
var worked_example_ref: String = ""
var worked_example_block_id: String = ""

@onready var _verdict_panel: PanelContainer = %VerdictPanel
@onready var _icon: TextureRect = %Icon
@onready var _verdict: Label = %Verdict
@onready var _details: HBoxContainer = %Details
@onready var _feedback: RichTextLabel = %FeedbackText
@onready var _explanation: RichTextLabel = %Explanation
@onready var _saved: Label = %Saved
@onready var _worked: Button = %WorkedExample


func _ready() -> void:
	_icon.custom_minimum_size = Vector2.ONE * UiTokens.COMPONENT_ANSWER_TILE_BADGE_SIZE
	_worked.pressed.connect(_on_worked_pressed)
	clear()


func clear() -> void:
	cap_explanation(-1.0)
	result = null
	worked_example_ref = ""
	worked_example_block_id = ""
	visible = false


## Coroutine: shows the server's grading of one answer.
func show_result(graded: ResponseResultModel, math: MathSvgCache) -> void:
	result = graded
	visible = true
	_verdict_panel.visible = graded.has_verdict
	if graded.has_verdict:
		_verdict_panel.theme_type_variation = &"FeedbackCorrectPanel" if graded.is_correct else &"FeedbackIncorrectPanel"
		_icon.texture = ICON_CORRECT if graded.is_correct else ICON_INCORRECT
		_verdict.text = "ui.feedback.correct" if graded.is_correct else "ui.feedback.incorrect"
	var fb: ResponseResultModel.AnswerFeedback = graded.feedback
	worked_example_ref = fb.worked_example_ref if fb != null else ""
	worked_example_block_id = fb.worked_example_block_id if fb != null else ""
	_worked.visible = not worked_example_ref.is_empty()
	_saved.visible = not graded.has_feedback_content()
	# An option feedback may be a formula alone (`text` empty, `math_assets` set, F063-AC-18).
	_feedback.visible = fb != null and (not fb.text.is_empty() or not fb.math_assets.is_empty())
	# An explanation may be a formula alone (`explanation` empty, `explanation_math_assets` set, F063-AC-18).
	_explanation.visible = not graded.explanation.is_empty() or not graded.explanation_math.is_empty()
	_details.visible = _feedback.visible or _explanation.visible or _saved.visible or _worked.visible
	if _feedback.visible:
		await _fill(_feedback, fb.text, fb.math_assets, math)
	if _explanation.visible and result == graded:
		await _fill(_explanation, graded.explanation, graded.explanation_math, math)


## Phone fit (STUDENT_GAME_UX_LEARNING §4.8, live run 2026-12-08): the explanation is at most `height` tall and scrolls
## in its place, so the tile the student chose and the right one stay on the board above Mây's bubble; `height` < 0
## lifts the limit (the explanation grows with its text).
func cap_explanation(height: float) -> void:
	var capped: bool = height >= 0.0
	if _explanation.fit_content == capped:
		_explanation.fit_content = not capped
	_explanation.scroll_active = capped
	var want: float = height if capped else 0.0
	if absf(_explanation.custom_minimum_size.y - want) > 0.5:
		_explanation.custom_minimum_size.y = want


## (height of the whole explanation text, height it takes now) — both 0 while it is hidden.
func explanation_heights() -> Vector2:
	if not visible or not _explanation.visible:
		return Vector2.ZERO
	var whole: float = float(_explanation.get_content_height())
	var now: float = _explanation.custom_minimum_size.y if not _explanation.fit_content else whole
	return Vector2(whole, now)


## Height of one line of the explanation (the least it is limited to: one line shows, the rest scrolls).
func explanation_line() -> float:
	var font: Font = _explanation.get_theme_font(&"normal_font")
	return ceilf(font.get_height(_explanation.get_theme_font_size(&"normal_font_size"))) if font != null else 0.0


## Whether the explanation is limited and scrolls in its place (`cap_explanation`).
func explanation_capped() -> bool:
	return not _explanation.fit_content


## Whether the last verdict was "correct" (Mây smiles), "incorrect" (Mây encourages) or hidden ("").
func verdict_kind() -> String:
	return verdict_icon() if visible else ""


## Text shown for the verdict (tests and read-aloud).
func verdict_text() -> String:
	return tr(_verdict.text) if _verdict_panel.visible else ""


## "correct" / "incorrect": the icon shown with the verdict ("" when the verdict is hidden).
func verdict_icon() -> String:
	if not _verdict_panel.visible:
		return ""
	return "correct" if _icon.texture == ICON_CORRECT else "incorrect"


func _fill(label: RichTextLabel, text: String, formulas: Array[MathAssetRefModel], math: MathSvgCache) -> void:
	label.clear()
	# ADR-0111: the formulas are placeholders at their place in the text, `formulas` is their table.
	if MathText.has_placeholder(text) or formulas.is_empty():
		if not await MathText.append_to(label, text, MathText.lookup_of(formulas), math):
			math_failed.emit()
		return
	# A server before ADR-0111 sends the formulas after the text.
	label.add_text(text)
	var started: bool = not text.is_empty()
	for formula: MathAssetRefModel in formulas:
		if formula.is_block() and started:
			label.newline()
		elif started:
			label.add_text(" ")
		started = true
		var ok: bool = await MathInline.append_to(label, formula, math)
		if not ok:
			math_failed.emit()


func _on_worked_pressed() -> void:
	if not worked_example_ref.is_empty():
		worked_example_requested.emit(worked_example_ref, worked_example_block_id)
