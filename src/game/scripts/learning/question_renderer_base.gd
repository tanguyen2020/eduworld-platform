class_name QuestionRendererBase
extends Control
## Contract of the 11 question scenes (GODOT_ARCHITECTURE §6.2, STUDENT_GAME_UX_LEARNING §4.3, F063 T005). A scene
## draws one `QuestionRenderModel` and feeds the student's input to its AnswerModel; `commit()` emits
## `response_prepared(position, response)` (spec `response_ready`, past tense per GODOT_ARCHITECTURE §7) with exactly
## the `QuestionResponse` shape of the type — no score, no `is_correct`, no answer key (F063-AC-03, ADR-0016).

signal answer_changed(complete: bool)
signal response_prepared(position: int, response: Dictionary)
## F097: the student pressed "Đọc to" on the question card (the host plays the recorded stem).
signal read_aloud_requested()
## F098 (tap-to-answer): the student tapped — or pressed the number key of — an answer tile of a one-step question
## (single choice, true/false with one statement). `repeated` when that tile was already the selected one (the second
## tap of "chạm hai lần", or a re-send after a refused answer). The host decides whether this sends the answer.
@warning_ignore("unused_signal")
signal choice_tapped(repeated: bool)
## The question needs its layout fitted again (a tile of words around a formula measured the width it needs once its
## formula was drawn — phone row of long choices, STUDENT_GAME_UX_LEARNING §3.3a). The host balances the board again.
signal layout_invalidated()

const STEM_SCENE: String = "res://scenes/learning/RichContentView.tscn"
const READ_ALOUD_KEY: String = "ui.activity_player.read_aloud"
const ICON_SOUND: Texture2D = preload("res://resources/ui/icons/sound_on.svg")
## F098: instruction of a one-step question when a tap sends the answer (one tap / two taps).
const TAP_KEY: String = "ui.question.tap_answer"
const TAP_TWICE_KEY: String = "ui.question.tap_answer_twice"
## F098: words of the tag pinned on a tile (grading, right, not yet right, right answer) — never colour alone.
const GRADING_KEY: String = "ui.question.grading"
const TILE_CORRECT_KEY: String = "ui.question.tile_correct"
const TILE_TRY_KEY: String = "ui.question.tile_try"
const TILE_ANSWER_KEY: String = "ui.question.tile_answer"
const TAG_NAME: String = "VerdictTag"
const TAG_TYPES: Dictionary = {
	AnswerBadge.Verdict.PENDING: &"TileTagPending", AnswerBadge.Verdict.CORRECT: &"TileTagCorrect",
	AnswerBadge.Verdict.TRY: &"TileTagTry", AnswerBadge.Verdict.ANSWER: &"TileTagCorrect",
}
const TAG_KEYS: Dictionary = {
	AnswerBadge.Verdict.PENDING: GRADING_KEY, AnswerBadge.Verdict.CORRECT: TILE_CORRECT_KEY,
	AnswerBadge.Verdict.TRY: TILE_TRY_KEY, AnswerBadge.Verdict.ANSWER: TILE_ANSWER_KEY,
}

var item: QuestionRenderModel = null
var answer: AnswerModel = null
var context: RendererContext = null
var locked: bool = false
## Set by the renderer that relays `read_aloud_requested` to the host (F097); without it no button is shown.
var read_aloud_enabled: bool = false
## The question card (stem + read-aloud) built by `_add_stem`.
var card: PanelContainer = null
## Phone fix (F073, activity player: STUDENT_GAME_UX_LEARNING §3.3a): set by the mini-game or quiz renderer on the
## compact phone canvas, or when the question does not fit its board — the card is `QuestionCardCompact` (half the band
## spacing around the stem) and every row box of the question (card, instruction, answers, matching columns, ordering
## rows) `AnswerBoxCompact`. Answer tiles keep the band's height (touch target).
var compact: bool = false
## Theme type of the stem paragraphs (`StemLabel`, the band stem size); a widget question in the phone side layout uses
## `StemLabelCompact` (heading font at the band body size, in a narrow column beside the widget).
var stem_variation: StringName = &"StemLabel"
## Width the activity renderer takes beside the question for its "Xem thêm" column while that shows: the question
## would get it back without the column (QuizActivityRenderer).
var beside_width: float = 0.0
## Width of the whole question row without the "Xem thêm" column, set by the activity renderer from its play row (stable
## while that column comes and goes); 0 = unknown.
var row_width: float = 0.0
## Row width (with the "Xem thêm" column) at which the phone row of choices needed two columns; -1 = none.
var _two_columns_at: float = -1.0
var read_aloud: Button = null
## Scroll box of the question card of a choice question (`_add_stem(parent, true)`); null otherwise. See `cap_stem`.
var stem_scroll: ScrollContainer = null
## The server graded the answer and the question settled for the verdict (`settle_after_grading`).
var graded: bool = false
## F098: a tap sends the answer (set by the host through the renderer); `double_tap` asks for a second tap first.
var instant_answer: bool = false
var double_tap: bool = false
## F098: the answer is being graded — every tile is locked until the result (or a refusal) comes back.
var grading: bool = false


func setup(question: QuestionRenderModel, ctx: RendererContext) -> void:
	item = question
	context = ctx
	# ADR-0111: the formula tables of the item (stem, options, payload) for the placeholders of its texts.
	if ctx != null:
		MathText.collect(question.render_payload, ctx.math_lookup)
	answer = _make_answer()
	answer.setup(question.render_payload)
	answer.changed.connect(_on_answer_changed)
	_build()
	_apply_box_types()
	_refresh()


## Restores a saved answer (resume).
func restore(response: Dictionary) -> void:
	if answer != null and not response.is_empty():
		answer.restore(response)


func is_complete() -> bool:
	return answer != null and answer.is_complete()


func current_response() -> Dictionary:
	return answer.to_response() if answer != null else {}


## Emits `response_prepared` when the answer is complete and input is not locked.
func commit() -> bool:
	if is_input_locked() or not is_complete():
		return false
	response_prepared.emit(item.position, answer.to_response())
	return true


func set_locked(value: bool) -> void:
	locked = value
	_refresh()


func select_index(_index: int) -> void:
	pass


## Input is refused: after grading / time up (`locked`) or while the server grades a tapped answer (F098).
func is_input_locked() -> bool:
	return locked or grading


## F098: a tap on a tile sends the answer (one-step questions); the instruction tells the student so.
func set_instant_answer(on: bool, two_taps: bool = false) -> void:
	instant_answer = on
	double_tap = on and two_taps
	var prompt: Label = get_node_or_null("%Prompt") as Label
	if prompt != null and on:
		prompt.text = TAP_TWICE_KEY if double_tap else TAP_KEY


## F098: locks every tile while the server grades; the tapped tile shows "Đang chấm…" with a dotted badge.
func set_grading(value: bool) -> void:
	grading = value
	_refresh()
	var tile: Button = _chosen_tile()
	if tile != null:
		_mark_tile(tile, AnswerBadge.Verdict.PENDING if value else AnswerBadge.Verdict.NONE)


## F098: the server's verdict on the chosen tile (right / not yet right, icon + words) and, only when the server sent
## `correct_response`, the right-answer tile. Nothing is marked without `is_correct` (feedback hidden, F063-AC-14).
func show_verdict(result: ResponseResultModel) -> void:
	grading = false
	var chosen: Button = _chosen_tile()
	if chosen != null:
		_mark_tile(chosen, AnswerBadge.Verdict.NONE)
	_refresh()
	if result == null or not result.has_verdict or chosen == null:
		return
	_mark_tile(chosen, AnswerBadge.Verdict.CORRECT if result.is_correct else AnswerBadge.Verdict.TRY)
	var right: Button = null
	if not result.is_correct and not result.correct_response.is_empty():
		right = _tile_for_response(result.correct_response)
		if right != null and right != chosen:
			_mark_tile(right, AnswerBadge.Verdict.ANSWER)
	# F099: every other tile rests in a calm neutral look (number kept) — only the chosen tile and the right answer
	# carry the right / not-yet-right colours, so no candy tile can pass for a graded one.
	for b: Button in _all_tiles():
		if b != chosen and b != right:
			_mark_tile(b, AnswerBadge.Verdict.REST)


## The tile of the current answer of a one-step question (overridden); null otherwise.
func _chosen_tile() -> Button:
	return null


## Every answer tile of a one-step question (overridden); [] otherwise (F099).
func _all_tiles() -> Array[Button]:
	return []


## The tile matching a `QuestionResponse` of the server (overridden); null when none.
func _tile_for_response(_response: Dictionary) -> Button:
	return null


## Verdict of tile `b`: badge shape, graded Theme type (right / not yet right) and the tag pinned on its top edge.
func _mark_tile(b: Button, verdict: AnswerBadge.Verdict) -> void:
	var badge: AnswerBadge = b.get_node_or_null("Badge") as AnswerBadge
	if badge != null:
		badge.verdict = verdict
	var old: Node = b.get_node_or_null(TAG_NAME)
	if old != null:
		b.remove_child(old)
		old.queue_free()
	if not b.has_meta(&"tile_type"):
		b.set_meta(&"tile_type", b.theme_type_variation)
	match verdict:
		AnswerBadge.Verdict.CORRECT, AnswerBadge.Verdict.ANSWER:
			b.theme_type_variation = &"AnswerTileCorrect"
		AnswerBadge.Verdict.TRY:
			b.theme_type_variation = &"AnswerTileTry"
		AnswerBadge.Verdict.REST:
			b.theme_type_variation = &"AnswerTileRest"
		_:
			b.theme_type_variation = b.get_meta(&"tile_type") as StringName
	if verdict == AnswerBadge.Verdict.NONE or verdict == AnswerBadge.Verdict.REST:
		return
	var tag: Label = Label.new()
	tag.name = TAG_NAME
	tag.theme_type_variation = TAG_TYPES[verdict] as StringName
	# The tile itself does not translate (option text is content); the tag is UI words.
	tag.auto_translate_mode = Node.AUTO_TRANSLATE_MODE_ALWAYS
	tag.text = String(TAG_KEYS[verdict])
	tag.mouse_filter = Control.MOUSE_FILTER_IGNORE
	tag.set_anchors_preset(Control.PRESET_TOP_RIGHT)
	tag.grow_horizontal = Control.GROW_DIRECTION_BEGIN
	tag.grow_vertical = Control.GROW_DIRECTION_BOTH
	var inset: float = float(UiTokens.COMPONENT_ANSWER_TILE_RADIUS)
	tag.offset_left = -inset
	tag.offset_right = -inset
	b.add_child(tag)


## Rectangle tile `b` takes on screen with its verdict tag ("Đáp án đúng" stands across its top edge).
static func verdict_rect(b: Button) -> Rect2:
	var r: Rect2 = b.get_global_rect()
	var tag: Control = b.get_node_or_null(TAG_NAME) as Control
	if tag != null and tag.visible:
		r = r.merge(tag.get_global_rect())
	return r


## The verdict drawn on tile `b` (F098).
static func tile_verdict(b: Button) -> AnswerBadge.Verdict:
	var badge: AnswerBadge = b.get_node_or_null("Badge") as AnswerBadge
	return badge.verdict if badge != null else AnswerBadge.Verdict.NONE


## The AnswerModel of this type (overridden by each scene).
func _make_answer() -> AnswerModel:
	return AnswerModel.new()


## Builds the controls from the render payload (overridden).
func _build() -> void:
	pass


## Syncs the controls with the answer state (overridden).
func _refresh() -> void:
	pass


func _on_answer_changed() -> void:
	_refresh()
	answer_changed.emit(is_complete())


## Adds the question card to `parent` (F097, STUDENT_GAME_UX_LEARNING §4.1): the stem (rich content in the attempt
## language, `StemLabel` at the band's stem size) and, when the item has a recorded stem, a "Đọc to" button. The
## stem is drawn once: the host's voice caption does not repeat it (F096-3). Returns the stem view.
func _add_stem(parent: Control, scrollable: bool = false) -> Control:
	card = PanelContainer.new()
	card.name = "QuestionCard"
	card.theme_type_variation = _card_type()
	if scrollable:
		# Phone fit of a choice question (STUDENT_GAME_UX_LEARNING §3.3a): the card stands in a scroll box of its own —
		# transparent until `cap_stem` limits it, then a stem too long for the board scrolls there, not the answers.
		stem_scroll = ScrollContainer.new()
		stem_scroll.name = "StemScroll"
		stem_scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
		stem_scroll.vertical_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
		parent.add_child(stem_scroll)
		card.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		stem_scroll.add_child(card)
	else:
		parent.add_child(card)
	var row: HBoxContainer = HBoxContainer.new()
	card.add_child(row)
	var view: Control = (load(STEM_SCENE) as PackedScene).instantiate() as Control
	view.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	view.set("label_variation", stem_variation)
	row.add_child(view)
	view.call("show_content", item.stem(), context, item)
	if read_aloud_enabled and not item.voice_url().is_empty():
		read_aloud = Button.new()
		read_aloud.name = "ReadAloud"
		read_aloud.theme_type_variation = &"SecondaryButton"
		read_aloud.icon = ICON_SOUND
		read_aloud.text = READ_ALOUD_KEY
		read_aloud.tooltip_text = READ_ALOUD_KEY
		read_aloud.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
		read_aloud.pressed.connect(func() -> void: read_aloud_requested.emit())
		row.add_child(read_aloud)
	return view


## Compact question on / off (before or after `setup`).
func set_compact(on: bool) -> void:
	compact = on
	if card != null:
		card.theme_type_variation = _card_type()
	_apply_box_types()


## Phone fit of a choice question (STUDENT_GAME_UX_LEARNING §3.3a, live run 2026-12-08): the question card is at most
## `height` tall and its stem scrolls inside it (`stem_scroll`); `height` < 0 lifts the limit. No-op without a stem
## scroll box.
func cap_stem(height: float) -> void:
	if stem_scroll == null:
		return
	var mode: ScrollContainer.ScrollMode = ScrollContainer.SCROLL_MODE_DISABLED if height < 0.0 \
			else ScrollContainer.SCROLL_MODE_AUTO
	if stem_scroll.vertical_scroll_mode != mode:
		stem_scroll.vertical_scroll_mode = mode
	var want: float = maxf(height, 0.0)
	if absf(stem_scroll.custom_minimum_size.y - want) > 0.5:
		stem_scroll.custom_minimum_size.y = want


## The question card is limited and its stem scrolls (`cap_stem`).
func stem_capped() -> bool:
	return stem_scroll != null and stem_scroll.vertical_scroll_mode != ScrollContainer.SCROLL_MODE_DISABLED


## The server graded the answer (review 2026-12-08, v4): the instruction line goes (nothing more to tap) and, on the
## compact phone canvas, the question card folds away whole — decided once from the window and the graded state, never
## from measured sizes — so the verdict tiles (or the balanced scale) stand whole above Mây's bubble, with no stem line
## half shown at the board edge. A larger window keeps the card (unless the tiles cannot stand whole, `fold_stem`).
func settle_after_grading() -> void:
	graded = true
	var prompt: Control = get_node_or_null("%Prompt") as Control
	if prompt != null:
		prompt.visible = false
	if AppState.compact:
		var holder: Control = _stem_holder()
		if holder != null:
			holder.visible = false
	_after_grading()
	layout_invalidated.emit.call_deferred()


## Graded on any window (review 2026-12-10, v5): a question taller than its board even after it tightened folds its
## card away so every answer tile stands whole — never one cut at the board edge behind "Xem thêm". One way only: the
## card never comes back for this item, so no later layout pass can toggle it (no "Xem thêm" loop). True when it folded.
func fold_stem() -> bool:
	if not graded:
		return false
	var holder: Control = _stem_holder()
	if holder == null or not holder.visible:
		return false
	holder.visible = false
	return true


func _stem_holder() -> Control:
	var holder: Control = get_node_or_null("%Stem") as Control
	if holder == null:
		holder = stem_scroll if stem_scroll != null else card
	return holder


## Hook of `settle_after_grading` for each question type (overridden).
func _after_grading() -> void:
	pass


## Tiles carrying a verdict after grading (the chosen tile, and the right one when the server sent it).
func verdict_tiles() -> Array[Button]:
	var out: Array[Button] = []
	for b: Button in _all_tiles():
		var v: AnswerBadge.Verdict = tile_verdict(b)
		if v != AnswerBadge.Verdict.NONE and v != AnswerBadge.Verdict.REST:
			out.append(b)
	return out


## Every row box of the question (itself, the stem box, the matching columns, the ordering list…) takes the spacing of
## the mode: `AnswerBoxCompact` (half the band spacing) or `AnswerBox`; every grid of tiles (choices, true/false,
## matching, keypad) `AnswerGridCompact` or `AnswerGrid` (phone fit, review 2026-12-08: the rows of answers keep their
## height, the gaps between them give room).
func _apply_box_types() -> void:
	var type: StringName = &"AnswerBoxCompact" if compact else &"AnswerBox"
	var boxes: Array[Node] = find_children("*", "BoxContainer", true, false)
	boxes.append(self)
	for node: Node in boxes:
		var box: Control = node as Control
		if box.theme_type_variation in [&"AnswerBox", &"AnswerBoxCompact"]:
			box.theme_type_variation = type
	var grid_type: StringName = &"AnswerGridCompact" if compact else &"AnswerGrid"
	for node: Node in find_children("*", "GridContainer", true, false):
		var grid: Control = node as Control
		if grid.theme_type_variation in [&"AnswerGrid", &"AnswerGridCompact"]:
			grid.theme_type_variation = grid_type


func _card_type() -> StringName:
	return &"QuestionCardCompact" if compact else &"QuestionCard"


## Styles `b` as answer tile `index` (F097): a big rounded tile in one of six colour sets (Theme `AnswerTile1…6`,
## sized for the grade band) with its number badge (keyboard key) on the left.
func _style_tile(b: Button, index: int, badge: bool = true) -> void:
	b.theme_type_variation = AnswerBadge.tile_type(index)
	b.auto_translate_mode = Node.AUTO_TRANSLATE_MODE_DISABLED
	b.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	b.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	b.alignment = HORIZONTAL_ALIGNMENT_LEFT
	if badge:
		b.add_child(AnswerBadge.new(index + 1, index))


## Minimum answer tile height of the grade band (F097, `density.<band>.answer.min_height`).
func _tile_height() -> float:
	var band: String = context.grade_band if context != null and not context.grade_band.is_empty() \
			else String(AppState.grade_band)
	if not UiTokens.DENSITY_ANSWER_MIN_HEIGHT.has(band):
		band = ThemeService.default_band()
	return float(UiTokens.DENSITY_ANSWER_MIN_HEIGHT[band])


## Locks a tile without greying it out (F097): the chosen answer keeps its selected look after grading, but the
## tile no longer takes clicks, taps or focus.
static func _lock_tile(b: BaseButton, value: bool) -> void:
	b.disabled = false
	b.mouse_filter = Control.MOUSE_FILTER_IGNORE if value else Control.MOUSE_FILTER_STOP
	b.focus_mode = Control.FOCUS_NONE if value else Control.FOCUS_ALL


## Plain text of a rich content (`{blocks}`) — formulas read as their `speech_text`.
func _plain(rich: Variant) -> String:
	return RichText.plain_text(rich, context)


## A choice card for an option content (text in the attempt language). A tile with a formula — written inside the text
## (ADR-0111) or as a formula block — draws it at its place over the tile (MathTileLabel, tile Theme font and colour);
## a formula that is the whole answer is drawn bigger (`component.answer_tile.formula_scale`) and never next to its
## speech text, which stays the tile's accessible name and read-aloud text. The tile's badge carries its keyboard number
## (`1–6`, F097).
func _make_choice(content: Variant, toggle: bool, index: int = -1) -> Button:
	var b: Button = Button.new()
	b.toggle_mode = toggle
	_style_tile(b, maxi(index, 0), index >= 0)
	var lookup: Dictionary = RichText.lookup_of(content, context)
	var raw: String = RichText.text_with_math(content, context, lookup)
	var text: String = MathText.plain(raw, lookup)
	b.text = text
	if MathText.has_placeholder(raw):
		var label: MathTileLabel = MathTileLabel.attach(b, raw, lookup, context.math if context != null else null, text)
		label.measured.connect(func() -> void: layout_invalidated.emit())
	return b


# ---------- F099: balanced layout ----------

## Rows of a four-choice question — a 2×2 grid on a landscape board, one column on a portrait board: the growth
## reference of the tile block (two true/false tiles may grow as much as the four tiles of a choice question).
const GROW_REFERENCE_ROWS: int = 2
const GROW_REFERENCE_ROWS_TALL: int = 4

## Answer tiles that grow into the free room of the board (overridden by the one-step choice questions); [] = this
## question keeps its tiles at the band's height (STUDENT_GAME_UX_LEARNING §3.3a).
func _fit_tiles() -> Array[Button]:
	return []


## Rows of `_fit_tiles()` (overridden).
func _fit_rows() -> int:
	return 0


## Layout of a portrait board: one column of choices (overridden).
func _apply_tall(_tall: bool) -> void:
	pass


## Columns of the choice grid `grid` holding `tiles` (UiBuild.answer_columns). Phone row of long choices
## (STUDENT_GAME_UX_LEARNING §3.3a): on the compact canvas up to four choices share one row, so every choice shows
## without scrolling. A tile whose words (each formula at its drawn size) do not fit its share of the row on one line —
## "Lấy 6 bốn lần: 6 × 4" — gets the width they need and the others share the rest. When the row cannot give every
## tile its one-line width, an answer that is one formula first gives up its big size (back to the word size), then the
## widths are levelled (the widest wishes are cut first, never below the width at which the words of a tile take two
## lines nor the band tile height) and the words wrap — the tile grows taller (MathTileLabel), never clipped, no word
## cut across lines, never more than two lines (review 2026-12-08). A row that cannot hold that takes two columns (a
## 2×2 grid of four choices). Idempotent: the same
## tiles and grid width give the same columns and widths, and nothing is written when they did not change (the host
## balances again whenever a tile resizes).
func _apply_choice_columns(grid: GridContainer, tiles: Array[Button], tall: bool) -> void:
	# The grid width the board gives (measured from the window down), never the width the tiles already widened it to
	# (live run 2026-12-08: tiles sized for the row without "Xem thêm" kept the player wider than a 640×360 window).
	var width: float = grid.size.x
	var room: float = UiBuild.room_width(grid)
	if room > 0.0:
		width = minf(width, room)
	var plan: Array = _plan_choice_columns(grid, tiles, tall, width, width + beside_width, true)
	var columns: int = int(plan[0])
	var widths: Array[float] = []
	widths.assign(plan[1] as Array)
	if grid.columns != columns:
		grid.columns = columns
	for i: int in tiles.size():
		if absf(tiles[i].custom_minimum_size.x - widths[i]) > 0.5:
			tiles[i].custom_minimum_size.x = widths[i]


## Plan of the choice grid `grid` holding `tiles` at grid width `width` (`_apply_choice_columns`): [columns, tile widths
## (0 = the tile shares the row)]. `whole` is the row width with the "Xem thêm" column (the key of the sticky two-column
## fallback, kept when `remember`).
func _plan_choice_columns(grid: GridContainer, tiles: Array[Button], tall: bool, width: float, whole: float,
		remember: bool) -> Array:
	var columns: int = UiBuild.answer_columns(tiles.size(), tall)
	var widths: Array[float] = []
	widths.resize(tiles.size())
	widths.fill(0.0)
	if not tall and AppState.compact and columns > 2 and columns == tiles.size() and width > 0.0 \
			and absf(whole - _two_columns_at) < 1.0:
		# Two columns were needed at this row width already (kept while "Xem thêm" comes and goes: no flicker).
		columns = 2
	elif not tall and AppState.compact and columns > 2 and columns == tiles.size() and width > 0.0:
		var room: float = width - float(grid.get_theme_constant(&"h_separation")) * float(columns - 1)
		var share: float = room / float(columns)
		var tile_h: float = _tile_height()
		var wants: Array[float] = []
		var floors: Array[float] = []
		for b: Button in tiles:
			var need: Vector2 = _tile_demand(b)
			floors.append(maxf(tile_h, need.y))
			wants.append(maxf(need.x, maxf(tile_h, need.y)))
		if wants.max() > share:
			# A formula drawn big (an answer that is one formula) gives its extra width first: back to the word size.
			var kept: Array[float] = []
			for i: int in tiles.size():
				var label: MathTileLabel = tiles[i].get_node_or_null("MathText") as MathTileLabel
				kept.append(floors[i] if _sum(wants) > room and label != null and label.is_formula_only() else wants[i])
			if _sum(kept) <= room:
				for i: int in tiles.size():
					if kept[i] > share or kept[i] < wants[i]:
						widths[i] = kept[i]
			elif _sum(floors) <= room:
				widths = _levelled(kept, floors, room)
			else:
				columns = 2
				# Sticky only once every formula is drawn and measured (before that a formula counts as its wider
				# speech text: the row may still hold the tiles once measured).
				if remember and _all_measured(tiles):
					_two_columns_at = whole
	return [columns, widths]


## Height the question needs (no F099 growth) once its choice grid `grid` of `tiles` is laid out across `row_width` —
## the whole row, without the "Xem thêm" column — on the compact canvas: the plan of `_plan_choice_columns` there, each
## tile as tall as its words wrap at its planned width (MathTileLabel.height_at), never below the band tile height. -1
## when unknown (not compact, row width unknown, a formula not yet measured). The activity renderer hides "Xem thêm"
## when this fits (the column would otherwise keep the tiles narrower — and taller — than they need, for good).
func _planned_choice_height(grid: GridContainer, tiles: Array[Button]) -> float:
	if not AppState.compact or row_width <= 0.0 or tiles.is_empty() or not _all_measured(tiles):
		return -1.0
	var plan: Array = _plan_choice_columns(grid, tiles, false, row_width, row_width, false)
	var columns: int = maxi(int(plan[0]), 1)
	var widths: Array[float] = []
	widths.assign(plan[1] as Array)
	var room: float = row_width - float(grid.get_theme_constant(&"h_separation")) * float(columns - 1)
	# Column widths as the grid shares the row: a column narrower than an equal share of what is left gets that share.
	var mins: Array[float] = []
	mins.resize(columns)
	mins.fill(0.0)
	for i: int in tiles.size():
		mins[i % columns] = maxf(mins[i % columns], widths[i])
	var shared: Array[bool] = []
	shared.resize(columns)
	shared.fill(true)
	var share: float = room / float(columns)
	for pass_index: int in columns:
		var fixed: float = 0.0
		var count: int = 0
		for j: int in columns:
			if shared[j]:
				count += 1
			else:
				fixed += mins[j]
		share = (room - fixed) / float(maxi(count, 1))
		var changed: bool = false
		for j: int in columns:
			if shared[j] and mins[j] > share:
				shared[j] = false
				changed = true
		if not changed:
			break
	var tile_h: float = _tile_height()
	var total: float = 0.0
	var rows: int = ceili(float(tiles.size()) / float(columns))
	for r: int in rows:
		var row_h: float = tile_h
		for j: int in columns:
			var i: int = r * columns + j
			if i < tiles.size():
				row_h = maxf(row_h, _planned_tile_height(tiles[i], share if shared[j] else mins[j]))
		total += row_h
	total += float(grid.get_theme_constant(&"v_separation")) * float(maxi(rows - 1, 0))
	return get_combined_minimum_size().y - grid.get_combined_minimum_size().y + total


## Height tile `b` needs for its words at `width` (content margins of its look included).
func _planned_tile_height(b: Button, width: float) -> float:
	var label: MathTileLabel = b.get_node_or_null("MathText") as MathTileLabel
	if label != null:
		return label.height_at(width)
	var box: StyleBox = b.get_theme_stylebox(&"normal")
	var margins: Vector2 = Vector2(box.get_margin(SIDE_LEFT) + box.get_margin(SIDE_RIGHT),
			box.get_margin(SIDE_TOP) + box.get_margin(SIDE_BOTTOM)) if box != null else Vector2.ZERO
	var font: Font = b.get_theme_font(&"font")
	var px: int = b.get_theme_font_size(&"font_size")
	var pieces: Array[float] = []
	for word: String in MathTileLabel.plain_text(b).split(" ", false):
		pieces.append(font.get_string_size(word, HORIZONTAL_ALIGNMENT_LEFT, -1.0, px).x)
	var space: float = font.get_string_size(" ", HORIZONTAL_ALIGNMENT_LEFT, -1.0, px).x
	return float(MathTileLabel.lines_at(pieces, space, width - margins.x)) * font.get_height(px) + margins.y


## Height the question needs (no F099 growth) across `row_width`, the whole row without the "Xem thêm" column, on the
## compact canvas (overridden by the choice questions); -1 = unknown (the renderer then trusts the scroll box alone).
func planned_height() -> float:
	return -1.0


## Widths that share `room` among tiles wishing `wants`, each at least its floor: every wish is cut to one level, the
## highest at which the widths still fit `room` (a short tile keeps its whole wish).
static func _levelled(wants: Array[float], floors: Array[float], room: float) -> Array[float]:
	var low: float = 0.0
	var high: float = wants.max()
	for step: int in 24:
		var level: float = (low + high) / 2.0
		var total: float = 0.0
		for i: int in wants.size():
			total += maxf(floors[i], minf(wants[i], level))
		if total <= room:
			low = level
		else:
			high = level
	var out: Array[float] = []
	for i: int in wants.size():
		out.append(floorf(maxf(floors[i], minf(wants[i], low))))
	return out


static func _sum(values: Array[float]) -> float:
	var total: float = 0.0
	for v: float in values:
		total += v
	return total


## Every formula label among `tiles` has measured its words (MathTileLabel.natural_width).
static func _all_measured(tiles: Array[Button]) -> bool:
	for b: Button in tiles:
		var label: MathTileLabel = b.get_node_or_null("MathText") as MathTileLabel
		if label != null and label.natural_width < 0.0:
			return false
	return true


## Width tile `b` wants (x: its words on one line) and the narrowest it may be (y: its words on at most
## `MathTileLabel.MAX_LINES` = 2 lines, never a word cut across lines — STUDENT_GAME_UX_LEARNING §3.3a), with the content
## margins of its look (number badge included); each formula at its drawn size (MathTileLabel, once drawn — until then a
## formula counts as its speech text, wider than the drawn formula). An answer that is one formula wants its big drawn
## size (`component.answer_tile.formula_scale`) and may shrink to the word size (y): it is drawn to fit.
func _tile_demand(b: Button) -> Vector2:
	var box: StyleBox = b.get_theme_stylebox(&"normal")
	var margins: float = box.get_margin(SIDE_LEFT) + box.get_margin(SIDE_RIGHT) if box != null else 0.0
	var label: MathTileLabel = b.get_node_or_null("MathText") as MathTileLabel
	if label != null and label.natural_width >= 0.0:
		var narrowest: float = ceilf(label.widest_width / UiTokens.COMPONENT_ANSWER_TILE_FORMULA_SCALE + margins) \
				if label.is_formula_only() else ceilf(label.two_line_width + margins)
		return Vector2(ceilf(label.natural_width + margins), narrowest)
	if label != null and label.is_formula_only():
		return Vector2.ZERO
	var font: Font = b.get_theme_font(&"font")
	var px: int = b.get_theme_font_size(&"font_size")
	var text: String = MathTileLabel.plain_text(b)
	var pieces: Array[float] = []
	for word: String in text.split(" ", false):
		pieces.append(font.get_string_size(word, HORIZONTAL_ALIGNMENT_LEFT, -1.0, px).x)
	var space: float = font.get_string_size(" ", HORIZONTAL_ALIGNMENT_LEFT, -1.0, px).x
	return Vector2(ceilf(font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1.0, px).x + margins),
			ceilf(MathTileLabel.narrowest_for(pieces, space, MathTileLabel.MAX_LINES) + margins))


## F099: the answer tiles share `available` px of height — never below the band's tile height, never above
## `component.answer_tile.grow_max` × it (`grow_max_tall` × on a portrait board); the font stays the band's stem size.
## Returns the height of the question once fitted.
func fit_height(available: float, tall: bool) -> float:
	_apply_tall(tall)
	var tiles: Array[Button] = _fit_tiles()
	var tile_h: float = _tile_height()
	# A tile of words around a formula (MathTileLabel) starts at the band height or the height its words need at its
	# width, whichever is more — counted in the base, so the growth below never pushes the block past the board.
	for b: Button in tiles:
		var label: MathTileLabel = b.get_node_or_null("MathText") as MathTileLabel
		b.custom_minimum_size.y = maxf(tile_h, ceilf(label.needed_height())) if label != null else 0.0
	var base: float = get_combined_minimum_size().y
	var rows: int = _fit_rows()
	if tiles.is_empty() or rows <= 0 or available <= base:
		return base
	var grow: float = UiTokens.COMPONENT_ANSWER_TILE_GROW_MAX_TALL if tall else UiTokens.COMPONENT_ANSWER_TILE_GROW_MAX
	# The block of tiles may grow as much as the block of a four-choice question would, so a question with fewer rows
	# (true/false) does not leave a hole.
	var share: float = maxf(float(GROW_REFERENCE_ROWS_TALL if tall else GROW_REFERENCE_ROWS) / float(rows), 1.0)
	var extra: float = floorf(minf((available - base) / float(rows), tile_h * maxf(grow - 1.0, 0.0) * share))
	if extra < 1.0:
		return base
	for b: Button in tiles:
		b.custom_minimum_size.y = maxf(b.get_combined_minimum_size().y, tile_h) + extra
	return get_combined_minimum_size().y
