extends GdUnitTestSuite
## F125 / F135 (ChatSheet, UiBuild.end_on_whole_controls): a body that scrolls ends at rest above the first control its
## bottom edge would cut. The cut is measured while the sheet still pops in (UiMotion.pop_in scales the window), so it
## must not depend on that scale: measured in scaled pixels, a control cut by a few pixels was judged to fit and stayed
## half-hidden behind the footer (the intermittent failure of tests/scene/competition/test_report_note_bands.gd).

const POP_SCALE: float = 0.96

var _reduce: bool = false


func before_test() -> void:
	_reduce = Settings.reduce_motion
	Settings.reduce_motion = true


func after_test() -> void:
	Settings.reduce_motion = _reduce


## Height kept by a sheet whose body has a `lead` px block before a column of buttons, laid out at window `zoom`.
func _kept(lead: float, zoom: float) -> float:
	var sheet: ChatSheet = auto_free(ChatSheet.new()) as ChatSheet
	add_child(sheet)
	var body: VBoxContainer = sheet.open_sheet("ui.common.close")
	var block: Control = Control.new()
	block.custom_minimum_size.y = lead
	body.add_child(block)
	for i: int in 24:
		body.add_child(UiBuild.button("ui.common.close", "", &"SecondaryButton"))
	sheet.add_button(ChatSheet.CANCEL, "ui.common.close", "")
	var window: Control = sheet.find_child("Window", true, false) as Control
	window.scale = Vector2(zoom, zoom)
	for i: int in 4:
		await get_tree().process_frame
		# Every layout pass of the container puts the scale back to 1; the pop-in tween sets it again each frame.
		window.scale = Vector2(zoom, zoom)
	window.scale = Vector2.ONE
	await get_tree().process_frame
	var scroll: ScrollContainer = sheet.find_child("Scroll", true, false) as ScrollContainer
	var kept: float = scroll.custom_minimum_size.y
	for node: Node in body.get_children():
		if node is Button:
			var c: Control = node as Control
			assert_bool(c.position.y < kept - 0.5 and c.position.y + c.size.y > kept + 0.5) \
					.override_failure_message("lead %.0f zoom %.2f: a button is cut at %.1f" % [lead, zoom, kept]).is_false()
	remove_child(sheet)
	return kept


func test_sheet_cut_does_not_depend_on_the_pop_in_scale() -> void:
	for lead: int in range(0, 64, 4):
		var still: float = await _kept(float(lead), 1.0)
		var popping: float = await _kept(float(lead), POP_SCALE)
		assert_float(popping).override_failure_message("lead %d: %.1f while popping in, %.1f at rest" % [lead, popping, still]) \
				.is_equal_approx(still, 0.5)


func test_shared_cut_does_not_depend_on_the_scale() -> void:
	for lead: int in range(0, 64, 4):
		var kept: PackedFloat32Array = []
		for zoom: float in [1.0, POP_SCALE]:
			var holder: Control = auto_free(Control.new()) as Control
			add_child(holder)
			var scroll: ScrollContainer = ScrollContainer.new()
			scroll.size = Vector2(300, 400)
			holder.add_child(scroll)
			var column: VBoxContainer = VBoxContainer.new()
			scroll.add_child(column)
			var block: Control = Control.new()
			block.custom_minimum_size.y = float(lead)
			column.add_child(block)
			for i: int in 20:
				column.add_child(UiBuild.button("ui.common.close", "", &"SecondaryButton"))
			await get_tree().process_frame
			holder.scale = Vector2(zoom, zoom)
			kept.append(UiBuild.end_on_whole_controls(scroll, 400.0))
			remove_child(holder)
		assert_float(kept[1]).override_failure_message("lead %d: %s" % [lead, str(kept)]).is_equal_approx(kept[0], 0.5)
