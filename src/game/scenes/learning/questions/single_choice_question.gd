extends QuestionRendererBase
## `single_choice` (STUDENT_GAME_UX_LEARNING §4.1/4.2): stem + choice cards, 2×2 grid up to 4 short options, else one
## column; keys `1–6` select. Emits `{option_id}`. F098: a tap (or its key) reports `choice_tapped` — the host sends the
## answer at once when the attempt allows it — and the graded tiles show the server's verdict.

var buttons: Dictionary = {}


func _make_answer() -> AnswerModel:
	return SingleChoiceAnswer.new()


func _build() -> void:
	# Phone fit (STUDENT_GAME_UX_LEARNING §3.3a, live run 2026-12-08): on the compact canvas the stem reads at the band
	# body size (Theme `StemLabelPhone`, as over the balance on the smallest phone) so a two-sentence stem and ≤ 4 tiles
	# fit the board; its card scrolls on its own when the stem is still too long (`fit_height`).
	stem_variation = &"StemLabelPhone" if AppState.compact else &"StemLabel"
	_add_stem(%Stem as Control, true)
	var grid: GridContainer = %Answers as GridContainer
	var options: Array = render_options()
	grid.columns = UiBuild.answer_columns(options.size(), false)
	var i: int = 0
	for option: Variant in options:
		var id: String = String((option as Dictionary).get("id", ""))
		var b: Button = _make_choice((option as Dictionary).get("content"), true, i)
		b.pressed.connect(_tap.bind(id))
		grid.add_child(b)
		buttons[id] = b
		i += 1


func render_options() -> Array:
	var raw: Variant = item.render_payload.get("options", [])
	var out: Array = []
	if raw is Array:
		for o: Variant in (raw as Array):
			if o is Dictionary and String((o as Dictionary).get("id", "")) in (answer as SingleChoiceAnswer).options:
				out.append(o)
	return out


func _refresh() -> void:
	var model: SingleChoiceAnswer = answer as SingleChoiceAnswer
	for id: Variant in buttons.keys():
		var b: Button = buttons[id] as Button
		b.set_pressed_no_signal(String(id) == model.selected)
		_lock_tile(b, is_input_locked())


func select_index(index: int) -> void:
	var model: SingleChoiceAnswer = answer as SingleChoiceAnswer
	if not is_input_locked() and index >= 0 and index < model.options.size():
		_tap(model.options[index])


## A tile tapped (or its number key): selects it and reports the tap (`repeated` = it was already selected).
func _tap(option_id: String) -> void:
	if is_input_locked():
		_refresh()
		return
	var model: SingleChoiceAnswer = answer as SingleChoiceAnswer
	var repeated: bool = model.selected == option_id
	model.select(option_id)
	# A second press on a toggle tile would untoggle it: the selection stays (one answer is always chosen).
	_refresh()
	choice_tapped.emit(repeated)


func _chosen_tile() -> Button:
	return buttons.get((answer as SingleChoiceAnswer).selected) as Button


func _tile_for_response(response: Dictionary) -> Button:
	return buttons.get(String(response.get("option_id", ""))) as Button


## Graded (review 2026-12-08, v4): the verdict tags ("Đáp án đúng", "Chưa đúng, không sao!") stand across the top
## edge of their tile — room is kept for them above the grid and between its rows, so they cover no other text.
func _after_grading() -> void:
	var tag_h: float = 0.0
	for b: Button in _all_tiles():
		var tag: Control = b.get_node_or_null(TAG_NAME) as Control
		if tag != null:
			tag_h = maxf(tag_h, tag.get_combined_minimum_size().y)
	if tag_h <= 0.0:
		return
	var grid: GridContainer = %Answers as GridContainer
	var room: Control = grid.get_parent().get_node_or_null("TagRoom") as Control
	if room == null:
		room = Control.new()
		room.name = "TagRoom"
		room.mouse_filter = Control.MOUSE_FILTER_IGNORE
		grid.get_parent().add_child(room)
		grid.get_parent().move_child(room, grid.get_index())
	room.custom_minimum_size.y = ceilf(tag_h / 2.0)
	if grid.columns < _all_tiles().size():
		grid.add_theme_constant_override(&"v_separation", maxi(grid.get_theme_constant(&"v_separation"), ceili(tag_h)))


func _all_tiles() -> Array[Button]:
	var out: Array[Button] = []
	for b: Variant in buttons.values():
		out.append(b as Button)
	return out


## F099: every choice tile grows into the free room; a portrait board shows up to 4 choices in one column.
func _fit_tiles() -> Array[Button]:
	return _all_tiles()


func _fit_rows() -> int:
	var grid: GridContainer = %Answers as GridContainer
	return ceili(float(buttons.size()) / float(maxi(grid.columns, 1)))


func _apply_tall(tall: bool) -> void:
	_apply_choice_columns(%Answers as GridContainer, _all_tiles(), tall)


## Phone (compact canvas, STUDENT_GAME_UX_LEARNING §3.3a): a question taller than the board — long answers wrapped on
## a small phone — gives the instruction line ("Chọn một đáp án") to its answer tiles; tapping a tile is the one thing
## to do. A stem still too long for the board (live run 2026-12-08) is limited to the height left above the tiles and
## scrolls in its card — the answer tiles always stay whole on the board (never the answers scroll), the card keeps at
## least a touch target of height. Elsewhere the instruction stays and nothing is limited.
func fit_height(available: float, tall: bool) -> float:
	var prompt: Label = %Prompt as Label
	prompt.visible = not graded
	cap_stem(-1.0)
	var used: float = super.fit_height(available, tall)
	if AppState.compact and not tall and used > available:
		prompt.visible = false
		used = super.fit_height(available, tall)
	if AppState.compact and not tall and used > available + 1.0 and stem_scroll != null \
			and stem_scroll.is_visible_in_tree():
		var whole: float = stem_scroll.get_combined_minimum_size().y
		cap_stem(maxf(floorf(whole - (used - available)), UiBuild.target()))
		used = super.fit_height(available, tall)
	return used


## Height across the whole row on the compact canvas (QuestionRendererBase.planned_height): the instruction line counted
## only when it fits too (`fit_height` gives it up otherwise).
func planned_height() -> float:
	var h: float = _planned_choice_height(%Answers as GridContainer, _all_tiles())
	var prompt: Label = %Prompt as Label
	if h >= 0.0 and prompt.visible:
		h -= prompt.get_combined_minimum_size().y + float(get_theme_constant(&"separation"))
	return h
