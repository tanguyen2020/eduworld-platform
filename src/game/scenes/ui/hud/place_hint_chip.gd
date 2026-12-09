class_name PlaceHintChip
extends PanelContainer
## HUD name hint (WORLD_DESIGN §4.1 "tên nơi gần người chơi", STUDENT_GAME_UX_CORE S03; owner "chốt hết" 2026-12-10):
## while the player stands in the interaction area of a named place (a board with a floating zone label), this chip
## shows the place name — the same translation key as the world label, so one string for both — with the place icon,
## at the band body font, next to the ContextActionButton. On a phone the world label is hidden when drawn below the
## band font (WorldLabelDeclutter), so this is how the student knows what is in front of them. One place at a time
## (the zone sends the nearest), hidden when the player walks away.
## Information, not an action: it wears the dark HUD info panel of the left column (`HudPanel` + `HudLabel`, like the
## name badge and "Việc tiếp theo") — never the light raised look of a button, so a young student does not tap it for
## nothing — and the icon sits on its small white tile (`TitleIconBadge`, every icon colour reads on the dark panel).
## Never takes a touch or the focus (the joystick and the buttons keep every tap). MainHud places it
## (`_place_place_hint`). Display only: no rule, no service (AGENTS R1).

## Translation key of the shown name ("" = hidden).
var name_key: String = ""
## Icon of the shown place (null = the name alone).
var icon: Texture2D = null

var _label: Label = null
var _icon_rect: TextureRect = null
var _badge: PanelContainer = null


func _init() -> void:
	name = "PlaceHint"
	theme_type_variation = &"HudPanel"
	mouse_filter = Control.MOUSE_FILTER_IGNORE
	focus_mode = Control.FOCUS_NONE
	visible = false
	var row: HBoxContainer = UiBuild.hbox(&"ToolbarBox")
	row.name = "Row"
	row.mouse_filter = Control.MOUSE_FILTER_IGNORE
	add_child(row)
	_icon_rect = TextureRect.new()
	_icon_rect.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	_icon_rect.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	_icon_rect.custom_minimum_size = Vector2.ONE * float(UiTokens.COMPONENT_ICON_SIZE)
	_icon_rect.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_badge = UiBuild.icon_badge(_icon_rect)
	row.add_child(_badge)
	# One line, never cut: the chip is as wide as the name (MainHud finds a spot for it).
	_label = UiBuild.label("", &"HudLabel", false)
	_label.name = "Name"
	_label.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	_label.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	_label.mouse_filter = Control.MOUSE_FILTER_IGNORE
	row.add_child(_label)


## Shows the place `key` (translation key of its zone label) with `place_icon` (null = no icon); "" hides the chip.
## A new place pops in (UiMotion, none while "Giảm chuyển động" is on).
func present(key: String, place_icon: Texture2D) -> void:
	var was: String = name_key
	name_key = key
	icon = place_icon
	visible = not key.is_empty()
	_label.text = key
	_icon_rect.texture = place_icon
	_badge.visible = place_icon != null
	reset_size()
	if visible and key != was:
		UiMotion.pop_in(self, Settings.reduce_motion)


## The name in the current language (what the student reads).
func shown_text() -> String:
	return _label.tr(_label.text) if visible else ""


func name_label() -> Label:
	return _label
