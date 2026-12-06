extends PanelContainer
## Quest Tracker of the HUD (F072, STUDENT_GAME_UX_CORE S05): the tracked quest and its current step with the server
## count ("2/3") of a collect/discover step. Updated from QuestService (REST answers and `quest.progress.updated`),
## never polled; hidden without a tracked active quest. UI only (AGENTS R1).
## F110-AC-12: in a party quest session the PartyProgressStrip under the step shows the group share and whether the
## student reached their own part (CoopQuestService; never another member's numbers).

## Where the local player stands on screen with the starting camera of S03 (behind and above, pitch −20°): centred,
## from 48 % to 68 % of the height, as wide as 20 % of the height (the vertical field of view is fixed, so the
## character scales with the height). HUD panels that are always shown keep out of it (STUDENT_GAME_UX_CORE S03).
const PLAYER_ZONE_TOP: float = 0.48
const PLAYER_ZONE_BOTTOM: float = 0.68
const PLAYER_ZONE_HALF_WIDTH: float = 0.1
## Panels of the HUD's left column the compact tracker keeps clear of.
const LEFT_COLUMN: PackedStringArray = ["XpPanel", "NextStep"]

var service: QuestService = null
var coop: CoopQuestService = null
var strip: PartyProgressStrip = null
var _watched: Array[Control] = []

@onready var _title: Label = %Title
@onready var _step: Label = %Step


func _ready() -> void:
	if service == null:
		var services: ServiceLocator = AppState.get_services()
		service = services.quest if services != null else null
		if coop == null and services != null:
			coop = services.coop_quest
	# Live run 2026-12-06: the labels wrap/clip with no minimum width, so the panel collapsed to a one-letter column.
	custom_minimum_size.x = UiTokens.SIZE_LAYOUT_280
	strip = PartyProgressStrip.new()
	(get_node("Box") as Control).add_child(strip)
	if coop != null:
		coop.progress_changed.connect(_on_coop_changed)
	if service != null:
		service.tracked_changed.connect(_on_changed)
		service.progress_updated.connect(_on_changed)
		service.quests_updated.connect(_on_count)
	EventBus.locale_changed.connect(_on_locale_changed)
	AppState.compact_changed.connect(_on_compact_changed)
	get_viewport().size_changed.connect(func() -> void: _place.call_deferred())
	render()


func _exit_tree() -> void:
	if service != null and service.progress_updated.is_connected(_on_changed):
		service.tracked_changed.disconnect(_on_changed)
		service.progress_updated.disconnect(_on_changed)
		service.quests_updated.disconnect(_on_count)
	if EventBus.locale_changed.is_connected(_on_locale_changed):
		EventBus.locale_changed.disconnect(_on_locale_changed)
	if coop != null and coop.progress_changed.is_connected(_on_coop_changed):
		coop.progress_changed.disconnect(_on_coop_changed)
	if AppState.compact_changed.is_connected(_on_compact_changed):
		AppState.compact_changed.disconnect(_on_compact_changed)


func _on_compact_changed(_compact: bool) -> void:
	_place.call_deferred()


## The screen rectangle of the local player (see PLAYER_ZONE_TOP) for a viewport of `screen` pixels.
static func player_zone(screen: Vector2) -> Rect2:
	var half: float = screen.y * PLAYER_ZONE_HALF_WIDTH
	return Rect2(screen.x * 0.5 - half, screen.y * PLAYER_ZONE_TOP, half * 2.0, screen.y * (PLAYER_ZONE_BOTTOM - PLAYER_ZONE_TOP))


## F110: on the HUD the tracker sits under the top bar and left of the right column (it grew with the party strip and
## must not cover the HUD buttons).
## Live run 2026-12-06 (phone landscape): on the compact canvas (F125) the 280-wide card reached down over the player.
## There it widens into the free top band between the left column (XpPanel, "Việc tiếp theo") and the right column — as
## wide as its title and step on one line need — and the party strip puts the own-part sign on the bar row, so the card
## stays short and above `player_zone` (STUDENT_GAME_UX_CORE S03).
func _place() -> void:
	var hud: Node = get_parent()
	if hud == null or not is_inside_tree():
		return
	var top: Control = hud.find_child("TopBar", true, false) as Control
	var side: Control = hud.find_child("SideBar", true, false) as Control
	var left_column: Array[Control] = []
	for column_name: String in LEFT_COLUMN:
		var c: Control = hud.find_child(column_name, true, false) as Control
		if c != null:
			left_column.append(c)
	var gap: float = float(UiTokens.SIZE_SPACE_8)
	var screen_w: float = get_viewport_rect().size.x
	# Placed again whenever the bars change size (first layout, grade band, locale) — not only on a viewport resize.
	for bar: Control in [top, side] + left_column:
		if bar != null and not _watched.has(bar):
			_watched.append(bar)
			bar.resized.connect(func() -> void: _place.call_deferred())
	if top != null and top.is_visible_in_tree():
		offset_top = top.get_global_rect().end.y + gap
	var right_x: float = screen_w - gap
	if side != null and side.is_visible_in_tree():
		right_x = side.get_global_rect().position.x - gap
	var compact: bool = AppState.compact
	if strip != null:
		strip.set_compact(compact)
	var width: float = float(UiTokens.SIZE_LAYOUT_280)
	if compact:
		var left_x: float = gap
		for c: Control in left_column:
			if c.is_visible_in_tree():
				left_x = maxf(left_x, c.get_global_rect().end.x + gap)
		width = _one_line_width(right_x - left_x)
	custom_minimum_size.x = width
	offset_right = right_x - screen_w
	offset_left = offset_right - width
	# The card is as tall as its content (a taller layout before must not leave it long).
	offset_bottom = offset_top


## Width that keeps the title and the step on one line, never under SIZE_LAYOUT_280 nor over `room`.
func _one_line_width(room: float) -> float:
	var need: float = 0.0
	for label: Label in [_title, _step]:
		if label != null:
			need = maxf(need, label.get_theme_font(&"font").get_string_size(tr(label.text), HORIZONTAL_ALIGNMENT_LEFT, -1,
					label.get_theme_font_size(&"font_size")).x)
	var pad: float = get_theme_stylebox(&"panel").get_minimum_size().x if has_theme_stylebox(&"panel") else 0.0
	return clampf(ceilf(need + pad) + 1.0, float(UiTokens.SIZE_LAYOUT_280), maxf(room, float(UiTokens.SIZE_LAYOUT_280)))


func render() -> void:
	var q: QuestModel = service.quest(service.tracked_quest_id) if service != null else null
	visible = q != null and q.is_active()
	_place.call_deferred()
	if not visible or _title == null:
		return
	_title.text = q.display_name()
	var steps: Array[Dictionary] = q.active_steps()
	if steps.is_empty():
		_step.text = ""
		if strip != null:
			strip.show_progress(null)
		return
	var s: Dictionary = steps[0]
	if strip != null:
		strip.show_progress(coop.store.progress(q.quest_id, String(s.get("step_id", ""))) if coop != null else null)
	var text: String = L10n.pick(s.get("title", {}) as Dictionary)
	var st: Dictionary = q.step_states.get(String(s.get("step_id", "")), {}) as Dictionary
	if st.has("target"):
		text = tr("ui.quest.tracker.count").format({"step": text, "count": int(st.get("count", 0)), "target": int(st["target"])})
	_step.text = text


func _on_changed(_quest_id: String) -> void:
	render()


func _on_coop_changed(_quest_id: String, _step_id: String) -> void:
	render()


func _on_count(_count: int) -> void:
	render()


func _on_locale_changed(_locale: String) -> void:
	render()
