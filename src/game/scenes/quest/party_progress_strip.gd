class_name PartyProgressStrip
extends VBoxContainer
## The shared progress of a party quest step on the Quest Tracker (F110-AC-12; QUEST_SYSTEM §6, PARTY_SYSTEM §7.1,
## US-PTY-003): the group share of `collective_progress` as a bar AND "75%", and whether THIS student reached their part
## (✓ "Em đã góp đủ phần" / the clock "Em góp thêm phần của mình nhé") — a frame step done for the whole party reads
## ✓ "Cả nhóm đã xong bước này". Never a count, a result or a name of another member (FR-PTY-013, R19). UI only.

var _bar: ProgressBar = null
var _pct: Label = null
var _mine_icon: TextureRect = null
var _mine: Label = null
var _bar_row: HBoxContainer = null
var _mine_row: HBoxContainer = null
## Compact canvas (F125, phone landscape): the own-part sign sits at the end of the bar row and its sentence becomes
## the tooltip / accessible name, so the Quest Tracker stays short above the player (QuestTracker `_place`).
var _mine_inline: TextureRect = null
var _compact: bool = false


func _init() -> void:
	name = "PartyProgressStrip"
	mouse_filter = Control.MOUSE_FILTER_IGNORE
	_bar_row = UiBuild.hbox()
	_bar_row.mouse_filter = Control.MOUSE_FILTER_IGNORE
	add_child(_bar_row)
	var group: TextureRect = UiBuild.icon_rect("group", 0.7)
	group.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	_bar_row.add_child(group)
	_bar = UiBuild.progress_bar(0.0)
	_bar.name = "GroupBar"
	_bar.mouse_filter = Control.MOUSE_FILTER_IGNORE
	UiBuild.expand(_bar)
	_bar_row.add_child(_bar)
	_pct = UiBuild.data_label("", &"MutedLabel", false)
	_pct.name = "GroupPercent"
	_bar_row.add_child(_pct)
	_mine_inline = UiBuild.icon_rect("clock", 0.7)
	_mine_inline.name = "MineInline"
	_mine_inline.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	_mine_inline.visible = false
	_bar_row.add_child(_mine_inline)
	var mine: HBoxContainer = UiBuild.hbox()
	mine.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_mine_row = mine
	add_child(mine)
	_mine_icon = UiBuild.icon_rect("clock", 0.7)
	_mine_icon.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	mine.add_child(_mine_icon)
	_mine = UiBuild.keep_words(UiBuild.label("", &"MutedLabel"))
	_mine.name = "Mine"
	UiBuild.expand(_mine)
	mine.add_child(_mine)
	visible = false


func show_progress(p: PartyQuestProgressModel) -> void:
	visible = p != null
	if p == null:
		return
	_bar_row.visible = p.has_collective() and not p.shared_completed
	_bar.value = maxf(p.collective_progress, 0.0)
	_pct.text = tr("ui.quest.coop.group_progress").format({"pct": LocaleFormat.number(roundf(maxf(p.collective_progress, 0.0) * 100.0), "", 0)})
	if p.shared_completed:
		_mine_icon.texture = UiBuild.icon("verdict_correct")
		_mine.text = "ui.quest.coop.shared_done"
	elif p.my_contribution_met:
		_mine_icon.texture = UiBuild.icon("verdict_correct")
		_mine.text = "ui.quest.coop.my_part_done"
	else:
		_mine_icon.texture = UiBuild.icon("clock")
		_mine.text = "ui.quest.coop.my_part_needed"
	_fold()


## Compact canvas on/off (QuestTracker): the own-part sentence folds into the sign on the bar row while the bar shows.
func set_compact(value: bool) -> void:
	_compact = value
	_fold()


func _fold() -> void:
	var fold: bool = _compact and _bar_row.visible
	_mine_row.visible = not fold
	_mine_inline.visible = fold
	_mine_inline.texture = _mine_icon.texture
	_mine_inline.tooltip_text = tr(_mine.text)


func percent_text() -> String:
	return _pct.text if _bar_row.visible else ""


func mine_text() -> String:
	return _mine.text


func bar_value() -> float:
	return _bar.value
