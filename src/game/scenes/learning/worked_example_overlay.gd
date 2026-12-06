extends Control
## Read-only worked example, step by step (STUDENT_GAME_UX_LEARNING §4.8, CONTENT_MODEL §9.2, F063-AC-17, F149): the
## lesson named by `feedback.worked_example_ref`, loaded by the host with `getLesson`, opened on the example named by
## `feedback.worked_example_block_id` (else the first one). The problem and step 1 show first; "Tiếp" adds the next
## step under the ones already seen and scrolls to it; after the last step "Tiếp" goes away and the self-explain prompt
## shows under "Em thử nghĩ:" (no input). "Đóng" is always there. Formulas are SVGs of `math_ref` (MathSvgCache),
## images and voice clips come from the example's signed `media[]`. In `g1_3` (auto-read) the clip of what just
## appeared plays by itself through VoiceOverPlayer. A lesson without examples shows its title + summary; a refused
## lesson shows a friendly "not available yet". Display only: the example and its steps are never sent back (R1, R5).

signal closed()

const RICH_SCENE: PackedScene = preload("res://scenes/learning/RichContentView.tscn")
## Speaker icons of design/icons/game (as VoiceOverPlayer).
const ICON_SOUND: Texture2D = preload("res://resources/ui/icons/sound_on.svg")
const ICON_MUTED: Texture2D = preload("res://resources/ui/icons/sound_off.svg")
const KIND_AUDIO: String = "audio"
## Card anchors (left, top, right, bottom): the full example, and the short card of the summary / "not available".
const CARD_FULL: Array[float] = [0.05, 0.04, 0.95, 0.96]
const CARD_COMPACT: Array[float] = [0.2, 0.3, 0.8, 0.7]
## Text of steps and of the prompt: bold body, the caption-like look of the band (STUDENT_GAME_UX_LEARNING §7).
const STEP_LABEL: StringName = &"InstructionLabel"

## The example on screen (null for the summary / "not available" states).
var example: WorkedExample = null
var example_id: String = ""
## 0-based index of the newest step on screen, -1 when none.
var step_index: int = -1

var _ctx: RendererContext = null
var _unavailable: bool = false
var _step_cards: Array[Control] = []
## asset_id → AudioStream of this opening (RAM only, MediaLoader cache).
var _clips: Dictionary = {}
## Asset id of the clip that belongs to what the student is looking at; queued parts read after it in g1_3.
var _voice_ref: String = ""
var _voice_queue: PackedStringArray = []
## Bumped on every opening so a late clip of an older opening is dropped.
var _serial: int = 0

@onready var _card: PanelContainer = %Card
@onready var _title: Label = %Title
@onready var _scroll: ScrollContainer = %Scroll
@onready var _steps: VBoxContainer = %Steps
@onready var _problem: PanelContainer = %Problem
@onready var _problem_view: RichContentView = %ProblemView
@onready var _summary: Label = %Summary
@onready var _unavailable_label: HBoxContainer = %Unavailable
@onready var _think: PanelContainer = %Think
@onready var _think_view: RichContentView = %ThinkView
@onready var _speaker: TextureRect = %SpeakerIcon
@onready var _read: Button = %ReadAloud
@onready var _close: Button = %Close
@onready var _next: Button = %Next
@onready var _voice: PanelContainer = %Voice


func _ready() -> void:
	_close.pressed.connect(close)
	_next.pressed.connect(next_step)
	_read.pressed.connect(_on_read_pressed)
	_voice.connect("playback_finished", _on_voice_finished)
	_speaker.custom_minimum_size = Vector2.ONE * UiTokens.COMPONENT_ICON_SIZE
	_problem_view.label_variation = &"StemLabel"
	_think_view.label_variation = STEP_LABEL
	visible = false


## `lesson` is the decoded `Lesson`; `block_id` the `worked_example_block_id` of the feedback (may be empty).
func open_lesson(lesson: Dictionary, ctx: RendererContext, block_id: String = "") -> void:
	_reset(ctx)
	example = WorkedExample.pick(WorkedExample.list_from(lesson), block_id)
	if example == null:
		_title.text = ctx.text(lesson.get("title"))
		_summary.text = ctx.text(lesson.get("summary"))
		_summary.visible = not _summary.text.is_empty()
	else:
		example_id = example.id
		var heading: String = ctx.text(example.title)
		_title.text = heading if not heading.is_empty() else ctx.text(lesson.get("title"))
		_problem.visible = true
		_problem_view.media_lookup = example.media_url
		_problem_view.show_content(example.problem, ctx)
		_think_view.media_lookup = example.media_url
		_think_view.show_content(example.self_explain_prompt, ctx)
		_show_step(0)
		for ref: String in [example.problem_audio_ref(), example.step_audio_ref(0)]:
			if not ref.is_empty() and not example.media_url(ref).is_empty():
				_voice_queue.append(ref)
		_select_voice(_voice_queue[0] if not _voice_queue.is_empty() else "", _auto_voice())
		if not _voice_queue.is_empty():
			_voice_queue.remove_at(0)
		_load_clips(_serial)
	_title.visible = not _title.text.is_empty()
	_set_card(CARD_FULL if example != null else CARD_COMPACT)
	_open()


## `getLesson` refused or failed (F149-AC-12): a friendly sentence and "Đóng"; nothing is retried.
func show_unavailable(ctx: RendererContext = null) -> void:
	_reset(ctx)
	_unavailable = true
	_unavailable_label.visible = true
	_title.visible = false
	_set_card(CARD_COMPACT)
	_open()


## "Tiếp": the next step appears under the ones already seen (F149-AC-09).
func next_step() -> void:
	if example == null or step_index >= example.steps.size() - 1:
		return
	_voice_queue.clear()
	_show_step(step_index + 1)
	_select_voice(example.step_audio_ref(step_index), _auto_voice())
	if _next.visible:
		_next.grab_focus.call_deferred()
	else:
		_close.grab_focus.call_deferred()


func close() -> void:
	_voice.call("stop")
	if visible:
		hide()
		closed.emit()


func title_text() -> String:
	return _title.text


func shown_step_count() -> int:
	return _step_cards.size()


func is_unavailable() -> bool:
	return _unavailable


func is_voice_playing() -> bool:
	return bool(_voice.call("is_playing"))


## Asset id of the clip that goes with what was shown last (empty when it has none).
func current_voice_ref() -> String:
	return _voice_ref


## "sound_on" or "sound_off": the speaker icon of the bar.
func speaker_icon() -> String:
	return "sound_off" if _speaker.texture == ICON_MUTED else "sound_on"


func _unhandled_input(event: InputEvent) -> void:
	if visible and event.is_action_pressed(&"ui_cancel"):
		get_viewport().set_input_as_handled()
		close()


func _open() -> void:
	_render_bar()
	show()
	(_next if _next.visible else _close).grab_focus.call_deferred()


func _set_card(anchors: Array[float]) -> void:
	_card.anchor_left = anchors[0]
	_card.anchor_top = anchors[1]
	_card.anchor_right = anchors[2]
	_card.anchor_bottom = anchors[3]
	# The short card grows to its text (never cut on a 360 px tall phone); the full card scrolls its steps.
	_scroll.vertical_scroll_mode = ScrollContainer.SCROLL_MODE_AUTO if anchors == CARD_FULL \
			else ScrollContainer.SCROLL_MODE_DISABLED


func _reset(ctx: RendererContext) -> void:
	_serial += 1
	_ctx = ctx if ctx != null else RendererContext.new()
	example = null
	example_id = ""
	step_index = -1
	_unavailable = false
	for card: Control in _step_cards:
		_steps.remove_child(card)
		card.queue_free()
	_step_cards.clear()
	_clips.clear()
	_voice_ref = ""
	_voice_queue.clear()
	_voice.call("stop")
	_problem.visible = false
	_summary.visible = false
	_unavailable_label.visible = false
	_think.visible = false
	_scroll.scroll_vertical = 0


func _show_step(index: int) -> void:
	step_index = index
	var total: int = example.steps.size()
	var card: PanelContainer = PanelContainer.new()
	card.theme_type_variation = &"QuestCard"
	var box: VBoxContainer = VBoxContainer.new()
	card.add_child(box)
	var tag: Label = Label.new()
	tag.theme_type_variation = &"SectionTag"
	tag.size_flags_horizontal = Control.SIZE_SHRINK_BEGIN
	tag.auto_translate_mode = Node.AUTO_TRANSLATE_MODE_DISABLED
	tag.text = tr("ui.worked_example.step").format({"n": index + 1, "total": total})
	box.add_child(tag)
	var view: RichContentView = RICH_SCENE.instantiate() as RichContentView
	view.media_lookup = example.media_url
	view.label_variation = STEP_LABEL
	box.add_child(view)
	_steps.add_child(card)
	_steps.move_child(card, _think.get_index())
	_step_cards.append(card)
	view.show_content(example.step_content(index), _ctx)
	_think.visible = index == total - 1 and example.has_self_explain()
	_render_bar()
	if index > 0:
		_scroll_to.call_deferred(card)


## Brings the new step to the top of the scroll area (earlier steps stay above, the prompt below).
func _scroll_to(card: Control) -> void:
	await get_tree().process_frame
	if is_instance_valid(card) and card.is_inside_tree():
		_scroll.scroll_vertical = int(card.position.y)


func _auto_voice() -> bool:
	return _ctx != null and _ctx.auto_voice


## Shows `ref` as the clip of the moment; plays it when `play` and the clip is loaded (else when it arrives).
func _select_voice(ref: String, play: bool) -> void:
	_voice_ref = ref
	var clip: AudioStream = _clips.get(ref) as AudioStream if _clips.has(ref) else null
	_voice.call("present", "", clip, play)
	_render_bar()


func _load_clips(serial: int) -> void:
	if _ctx.media == null or example == null:
		return
	for m: Dictionary in example.media:
		if String(m.get("kind", "")) != KIND_AUDIO:
			continue
		var asset_id: String = String(m.get("asset_id", ""))
		var clip: AudioStream = await _ctx.media.audio(String(m.get("url", "")))
		if serial != _serial:
			return
		if clip == null:
			continue
		_clips[asset_id] = clip
		if asset_id == _voice_ref:
			_select_voice(asset_id, _auto_voice())


## g1_3: the problem has been read, step 1 (already on screen) is read next.
func _on_voice_finished() -> void:
	if _voice_queue.is_empty() or not visible:
		return
	var ref: String = _voice_queue[0]
	_voice_queue.remove_at(0)
	_select_voice(ref, true)


func _on_read_pressed() -> void:
	_voice.call("replay")


func _render_bar() -> void:
	var has_clip: bool = _clips.has(_voice_ref)
	var muted: bool = bool(_voice.call("is_muted"))
	_speaker.visible = example != null
	_speaker.texture = ICON_SOUND if has_clip and not muted else ICON_MUTED
	_read.visible = example != null and has_clip and not muted
	_next.visible = example != null and step_index < example.steps.size() - 1
	# The last step reached: "Đóng" becomes the main action.
	_close.theme_type_variation = &"SecondaryButton" if _next.visible else &""
