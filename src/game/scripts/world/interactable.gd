class_name Interactable
extends Area3D
## Interaction anchor placed by the level designer (WORLD_RENDERING §5, GODOT_ARCHITECTURE §6, F062-AC-04): a stable
## `interactable_id`, a `kind` and the translation key of its action prompt. It carries no business data and calls no
## service: it only reports the local player entering/leaving its area and emits `interacted(interactable_id)`
## (AGENTS R1). What happens next (open a panel, accept a quest…) is decided by the zone/service layer.

signal interacted(interactable_id: String)
signal player_entered(interactable_id: String)
signal player_exited(interactable_id: String)

const KINDS: PackedStringArray = [
	"npc", "quest_board", "portal", "quest_object", "discovery", "collectible", "info_sign", "minigame_station", "seat", "exam_board",
	# F111: the event board of Quảng trường Tia Sáng (opens the Event center).
	"event_board",
]
## Group of the local player's body (PlayerController).
const PLAYER_GROUP: StringName = &"local_player"
## Group of the anchors of kind `seat` (RemotePlayer looks for the seat of another student in it).
const SEAT_GROUP: StringName = &"world_seat"

@export var interactable_id: String = ""
@export_enum("npc", "quest_board", "portal", "quest_object", "discovery", "collectible", "info_sign",
		"minigame_station", "seat") var kind: String = "info_sign"
## i18n key of the prompt, e.g. `ui.hub.action.read` ("Xem").
@export var prompt_key: String = ""
## WORLD_DESIGN §4.1 "tên nơi gần người chơi" (2026-12-10): icon of the place shown beside its name in the HUD name hint
## (PlaceHintChip) while the player stands in this area; null = the name alone. The name is the translation key of the
## floating zone label (Label3D, group `zone_label`) of this anchor — one key for both, never a second string.
@export var place_icon: Texture2D = null

var player_inside: bool = false
var _place_label: Label3D = null
var _place_label_found: bool = false


func _ready() -> void:
	if kind == "seat":
		add_to_group(SEAT_GROUP)
	monitoring = true
	monitorable = false
	body_entered.connect(_on_body_entered)
	body_exited.connect(_on_body_exited)


## Translation key of the place name: the text of the first zone label (Label3D in the group `zone_label`) under this
## anchor, e.g. `ui.hub.board.exam_sessions` ("Phòng thi"); "" when the anchor has no floating name.
func place_name_key() -> String:
	if not _place_label_found:
		_place_label_found = true
		for node: Node in find_children("*", "Label3D", true, false):
			if node.is_in_group(WorldLabelDeclutter.GROUP):
				_place_label = node as Label3D
				break
	return _place_label.text if is_instance_valid(_place_label) else ""


## The player confirmed the action (key `interact`, the ContextActionButton or a tap).
func interact() -> void:
	interacted.emit(interactable_id)


func _on_body_entered(body: Node3D) -> void:
	if body.is_in_group(PLAYER_GROUP):
		player_inside = true
		player_entered.emit(interactable_id)


func _on_body_exited(body: Node3D) -> void:
	if body.is_in_group(PLAYER_GROUP):
		player_inside = false
		player_exited.emit(interactable_id)
