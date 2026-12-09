class_name ChatMessageList
extends ScrollContainer
## Virtualised chat list (F119-AC-21, TC-PERF-009; STUDENT_GAME_UX_SOCIAL §7 "MessageList ảo hóa"): bubbles exist only
## for the messages inside the visible part (+ one above and below), taken from a small pool and re-bound while
## scrolling — 500 messages never make 500 Controls. Heights are measured once a bubble is laid out at its width and
## cached by message key, width and place in its group (an estimate before that); the list stays pinned to the newest
## message unless the student scrolled up. A new message, an edit or a reaction redraws only what changed (no full
## rebuild). F112 chat polish (owner 2026-11-29, STUDENT_GAME_UX_SOCIAL §7 "Giao diện chat mềm"):
## - grouping: consecutive messages of one sender within `GROUP_WINDOW_MS` (CONFIG_DEFAULTS `chat_group_window`) make one
##   group — name + portrait on the first bubble, time on the last, `component.chat.group_gap` between its bubbles, the
##   band spacing between groups;
## - every bubble is sized to its words (ChatBubble.fit_width): the student's own on the right, the others on the left;
## - motion: a message that arrives at the end slides in and the list glides (`component.chat.enter_duration`) to it
##   while the student follows the newest message; nothing moves while "Giảm chuyển động" is on;
## - while the student reads older messages, new ones are counted (`unseen_changed`) for the "↓ Tin mới" pill of the
##   dock instead of moving the list. UI only.

signal menu_requested(message: ChatMessageModel)
## The student reached the top: older history may be loaded.
signal top_reached()
## Messages that arrived below while the student read older ones (0 = none / back at the newest message).
signal unseen_changed(count: int)

## Bubbles kept beyond the visible ones at each end.
const OVERSCAN: int = 1
## Distance from the bottom (px) still counted as "at the newest message".
const STICK_PX: float = 24.0
## Messages of one sender closer than this make one group (name + portrait once, time at the end; CONFIG_DEFAULTS
## `chat_group_window`).
const GROUP_WINDOW_MS: int = 180000
## Height cache key part of the place in a group (bit 1 = first, bit 0 = last).
const GROUP_TAGS: PackedStringArray = ["0", "1", "2", "3"]
## Measure passes allowed per frame before the rest waits for the next frame (a card settles in 2–3).
const MAX_PASSES_PER_FRAME: int = 8

var entries: Array[ChatMessageModel] = []
## Bubble context: {self_id, catalog, assets, budget}.
var context: Dictionary = {}
var _content: Control = null
var _heights: Dictionary = {}
var _offsets: PackedFloat32Array = PackedFloat32Array()
var _total: float = 0.0
var _active: Dictionary = {}
var _pool: Array[ChatBubble] = []
var _width: float = 0.0
var _stick: bool = true
var _measure: bool = false
## A measure pass is queued for the end of this frame (`_queue_measure`).
var _measure_queued: bool = false
## Measure passes run since the last `_process` (bounded so a height that keeps changing cannot stall a frame; the
## next `_process` goes on).
var _passes: int = 0
var _gap: float = 0.0
## A scroll set by the list itself (pinning to the newest message) — not the student scrolling away.
var _auto: bool = false
## F112-AC-17: the message lit after a search jump ("" = none) and the seconds it stays lit.
var flash_key: String = ""
var _flash_left: float = 0.0
## Messages already shown (by key and by object: a pending message keeps its object when the server id arrives).
var _known_keys: Dictionary = {}
var _known_ids: Dictionary = {}
## Keys of messages that arrived at the end and slide in when their bubble is bound.
var _fresh: Dictionary = {}
var _unseen: int = 0
## The next pin to the newest message jumps (a channel shown for the first time) instead of gliding.
var _snap_next: bool = true
## Smooth scroll to the newest message: start value and seconds since it started (-1 = none).
var _scroll_from: float = 0.0
var _scroll_t: float = -1.0
## Place of every entry in its group, worked out once per layout (bit 1 = first, bit 0 = last).
var _groups: PackedByteArray = PackedByteArray()
## Band font size, touch target and student id read once per layout for the height estimates (theme lookups are slow).
var _est_font: float = 0.0
var _est_target: float = 0.0
var _est_self: String = ""
## "@<width>@" part of the height cache keys (made once per layout).
var _wkey: String = ""


func _ready() -> void:
	horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	UiBuild.expand(self, true, true)
	_content = Control.new()
	_content.name = "Content"
	_content.mouse_filter = Control.MOUSE_FILTER_PASS
	add_child(_content)
	_gap = float(get_theme_constant(&"separation", &"VBoxContainer"))
	get_v_scroll_bar().value_changed.connect(_on_scrolled)
	resized.connect(relayout)


## Replaces the entries (order = display order). Keeps the view on the newest message when it was there.
func set_entries(list: Array[ChatMessageModel]) -> void:
	var was_bottom: bool = _stick
	var arrived: int = _note_arrivals(list)
	entries = list
	# Content of a message on screen may have changed (recall, removal, a reply losing its original): redraw those.
	for bubble: Variant in _active.values():
		if (bubble as ChatBubble).is_stale():
			(bubble as ChatBubble).refresh()
	_queue_measure()
	relayout()
	if was_bottom:
		scroll_to_bottom()
	elif arrived > 0:
		_set_unseen(_unseen + arrived)


## A new channel is shown: what is on screen is history (no slide-in, no unseen count, a jump to the newest message).
func reset_view() -> void:
	_known_keys.clear()
	_known_ids.clear()
	_fresh.clear()
	_scroll_t = -1.0
	_snap_next = true
	_stick = true
	_set_unseen(0)


## Redraws the bubble of `key` if it is on screen (edit, reaction, receipt state).
func refresh_key(key: String) -> void:
	for i: Variant in _active.keys():
		var b: ChatBubble = _active[i] as ChatBubble
		if b.message != null and b.message.key() == key:
			b.refresh()
			_queue_measure()


## Texts changed for every message (locale, density, quick catalog): heights are measured again, bubbles redrawn.
func invalidate() -> void:
	_heights.clear()
	for b: Variant in _active.values():
		(b as ChatBubble).refresh()
	_queue_measure()
	relayout()


func bubble_count() -> int:
	return _active.size()


func bubbles() -> Array[ChatBubble]:
	var out: Array[ChatBubble] = []
	for b: Variant in _active.values():
		out.append(b as ChatBubble)
	return out


func bubble_for(key: String) -> ChatBubble:
	for b: Variant in _active.values():
		if (b as ChatBubble).message != null and (b as ChatBubble).message.key() == key:
			return b as ChatBubble
	return null


func pool_size() -> int:
	return _active.size() + _pool.size()


## Width the bubbles are laid out in (the list without its scroll bar).
func content_width() -> float:
	return _width


func is_at_bottom() -> bool:
	return _stick


## Messages that arrived below while the student read older ones.
func unseen() -> int:
	return _unseen


## The list is gliding to the newest message.
func is_scroll_animating() -> bool:
	return _scroll_t >= 0.0


func scroll_to_bottom() -> void:
	_stick = true
	_set_unseen(0)
	_apply_bottom.call_deferred()


## F112-AC-17: brings `key` into view and lights its card for `seconds` (the mention style, a static highlight).
func flash(key: String, seconds: float) -> void:
	flash_key = key
	_flash_left = seconds
	context["flash_key"] = key
	scroll_to_key(key)
	_mark_flash()


## The cards on screen take the lit state of `flash_key` (the others are bound with it as they scroll in).
func _mark_flash() -> void:
	for b: Variant in _active.values():
		var bubble: ChatBubble = b as ChatBubble
		bubble.flashing = bubble.message != null and bubble.message.key() == flash_key and not flash_key.is_empty()
		bubble.refresh()


## Brings the message `key` into view (a pinned message tapped).
func scroll_to_key(key: String) -> void:
	for i: int in entries.size():
		if entries[i].key() == key:
			_stick = false
			_scroll_t = -1.0
			scroll_vertical = int(maxf(0.0, _offsets[i] - size.y * 0.3))
			_layout_visible()
			return


func relayout() -> void:
	if _content == null:
		return
	var width: float = maxf(size.x - float(get_v_scroll_bar().size.x if get_v_scroll_bar().visible else 0.0), 0.0)
	# F125 polish: a new width (column resized, title dropped, band / compact change) wraps every card again — measure
	# the cards on screen at that width instead of keeping the estimate.
	if not is_equal_approx(width, _width):
		_queue_measure()
	_width = width
	_wkey = "@%d@" % int(_width)
	_offsets.resize(entries.size())
	_est_font = float(_font_px())
	_est_target = UiBuild.target()
	_est_self = String(context.get("self_id", ""))
	var n: int = entries.size()
	_groups.resize(n)
	var joined_prev: bool = false
	for i: int in n:
		var joined_next: bool = i + 1 < n and same_group(entries[i], entries[i + 1])
		_groups[i] = (2 if not joined_prev else 0) | (1 if not joined_next else 0)
		joined_prev = joined_next
	var y: float = 0.0
	var group_gap: float = float(UiTokens.COMPONENT_CHAT_GROUP_GAP)
	for i: int in n:
		_offsets[i] = y
		y += _height_of(entries[i], i) + (group_gap if _groups[i] & 1 == 0 else _gap)
	_total = maxf(y - _gap, 0.0)
	# Height only: the scroll box gives the content its own width (a width here would stop the list from shrinking).
	_content.custom_minimum_size = Vector2(0.0, _total)
	_layout_visible()


## Two messages in a row that belong to one group: same sender, neither a system line, at most `GROUP_WINDOW_MS` apart.
static func same_group(a: ChatMessageModel, b: ChatMessageModel) -> bool:
	return a.sender_id == b.sender_id and not a.sender_id.is_empty() and not a.is_system() and not b.is_system() \
			and absi(b.created_at_ms - a.created_at_ms) <= GROUP_WINDOW_MS


## Place of entry `i` in its group: x = first (1/0), y = last (1/0).
func group_of(i: int) -> Vector2i:
	if _groups.size() == entries.size() and i < _groups.size():
		return Vector2i((_groups[i] >> 1) & 1, _groups[i] & 1)
	var first: bool = i == 0 or not same_group(entries[i - 1], entries[i])
	var last: bool = i == entries.size() - 1 or not same_group(entries[i], entries[i + 1])
	return Vector2i(int(first), int(last))


func _height_key(m: ChatMessageModel, i: int) -> String:
	var bits: int = 0
	if _groups.size() == entries.size() and i < _groups.size():
		bits = int(_groups[i])
	else:
		var g: Vector2i = group_of(i)
		bits = g.x * 2 + g.y
	if _wkey.is_empty():
		_wkey = "@%d@" % int(_width)
	return m.key() + _wkey + GROUP_TAGS[bits]


func _height_of(m: ChatMessageModel, i: int) -> float:
	var key: String = _height_key(m, i)
	if _heights.has(key):
		return float(_heights[key])
	# Estimate: one text line per ~32 characters of the bubble width at the band font, plus the name line of a group.
	if _est_font <= 0.0:
		_est_font = float(_font_px())
		_est_target = UiBuild.target()
	var lines: int = 1
	if m.kind == ChatChannelModel.KIND_TEXT:
		var per_line: float = maxf(8.0, _width * ChatBubble.WIDTH_SHARE / maxf(_est_font * 0.55, 1.0))
		lines = clampi(ceili(float(m.body.length()) / per_line), 1, 12)
	elif m.kind == ChatChannelModel.KIND_STICKER or m.kind == ChatChannelModel.KIND_GIF:
		return _est_target * ChatBubble.PICTURE_TARGETS + _est_font * 2.0
	if group_of(i).x == 1 and m.sender_id != _est_self:
		lines += 1
	return _est_font * 1.45 * float(lines) + _est_target * 0.25


func _font_px() -> int:
	return get_theme_font_size(&"font_size", &"Label")


func _layout_visible() -> void:
	if entries.is_empty():
		for i: Variant in _active.keys():
			_recycle(int(i))
		return
	var top: float = float(scroll_vertical)
	var bottom: float = top + size.y
	var first: int = _index_at(top)
	var last: int = _index_at(bottom)
	first = maxi(0, first - OVERSCAN)
	last = mini(entries.size() - 1, last + OVERSCAN)
	# A bubble follows its message when the indexes shift (the oldest message left the buffer, older history arrived on
	# top): it is moved, not re-bound.
	var by_message: Dictionary = {}
	for b: Variant in _active.values():
		var bubble: ChatBubble = b as ChatBubble
		if bubble.message != null:
			by_message[bubble.message.get_instance_id()] = bubble
	var kept: Dictionary = {}
	for idx: int in range(first, last + 1):
		var keep: ChatBubble = by_message.get(entries[idx].get_instance_id()) as ChatBubble
		if keep != null:
			kept[idx] = keep
			by_message.erase(entries[idx].get_instance_id())
	for b: Variant in by_message.values():
		_release(b as ChatBubble)
	_active = kept
	for idx: int in range(first, last + 1):
		var b: ChatBubble = _active.get(idx) as ChatBubble
		var g: Vector2i = group_of(idx)
		if b == null:
			b = _take()
			b.bind(entries[idx], context, g.x == 1, g.y == 1)
			_active[idx] = b
			_queue_measure()
			_place(b, idx)
			if _fresh.has(entries[idx].key()):
				_fresh.erase(entries[idx].key())
				b.play_enter()
		else:
			if b.group_first != (g.x == 1) or b.group_last != (g.y == 1):
				b.set_group(g.x == 1, g.y == 1)
				_queue_measure()
			_place(b, idx)
		var shown: bool = _offsets[idx] + b.size.y > top and _offsets[idx] < bottom
		b.update_animation(shown)


func _place(b: ChatBubble, idx: int) -> void:
	var m: ChatMessageModel = entries[idx]
	var w: float = b.fit_width(_width)
	var x: float = (_width - w) if m.is_mine(String(context.get("self_id", ""))) else 0.0
	b.position = Vector2(x, _offsets[idx])
	b.size = Vector2(w, _height_of(m, idx))


func _index_at(y: float) -> int:
	var lo: int = 0
	var hi: int = entries.size() - 1
	while lo < hi:
		var mid: int = (lo + hi + 1) / 2
		if _offsets[mid] <= y:
			lo = mid
		else:
			hi = mid - 1
	return lo


func _take() -> ChatBubble:
	var b: ChatBubble = _pool.pop_back() if not _pool.is_empty() else null
	if b == null:
		b = ChatBubble.new()
		b.menu_requested.connect(func(m: ChatMessageModel) -> void: menu_requested.emit(m))
		# F125 polish: a card whose real height changed after it was laid out is measured again (no overlap).
		b.minimum_size_changed.connect(_queue_measure)
		_content.add_child(b)
	b.visible = true
	return b


func _recycle(idx: int) -> void:
	var b: ChatBubble = _active.get(idx) as ChatBubble
	if b == null:
		return
	_active.erase(idx)
	_release(b)


func _release(b: ChatBubble) -> void:
	if b in _pool:
		return
	b.release()
	b.visible = false
	_pool.append(b)


## Marks the messages of `list` that arrived after the last one already shown (they slide in); returns how many. The
## first list of a channel and older history loaded on top are not new.
func _note_arrivals(list: Array[ChatMessageModel]) -> int:
	var first_fill: bool = _known_keys.is_empty() and _known_ids.is_empty()
	if first_fill:
		_snap_next = true
	# From the end back to the last message already shown: those arrived (only the new ones are visited).
	var arrived: int = 0
	var i: int = list.size() - 1
	while i >= 0 and not _is_known(list[i]):
		if not first_fill:
			arrived += 1
			_fresh[list[i].key()] = true
		_mark_known(list[i])
		i -= 1
	# Older history loaded on top: known without sliding in.
	var j: int = 0
	while j < i and not _is_known(list[j]):
		_mark_known(list[j])
		j += 1
	# A message whose key changed (a pending one got its server id) keeps its object.
	if i >= 0:
		_mark_known(list[i])
	# The channel keeps a bounded buffer: forget what scrolled out of it long ago.
	if _known_keys.size() > list.size() * 4 + 64:
		_known_keys.clear()
		_known_ids.clear()
		for m: ChatMessageModel in list:
			_mark_known(m)
	return arrived


func _is_known(m: ChatMessageModel) -> bool:
	return _known_keys.has(m.key()) or _known_ids.has(m.get_instance_id())


func _mark_known(m: ChatMessageModel) -> void:
	_known_keys[m.key()] = true
	_known_ids[m.get_instance_id()] = true


func _set_unseen(count: int) -> void:
	if count == _unseen:
		return
	_unseen = count
	unseen_changed.emit(count)


func _process(delta: float) -> void:
	if _flash_left > 0.0:
		_flash_left -= delta
		if _flash_left <= 0.0:
			flash_key = ""
			context.erase("flash_key")
			_mark_flash()
	# The scroll bar learns a new range a frame after the content grew: keep the newest message in view meanwhile —
	# gliding there (`component.chat.enter_duration`) unless motion is reduced or the channel was just shown.
	if _stick and _content != null:
		var bottom: float = maxf(0.0, _total - size.y)
		if absf(float(scroll_vertical) - bottom) > 1.0:
			if _snap_next or Settings.reduce_motion or not is_visible_in_tree():
				_scroll_t = -1.0
				_set_scroll(bottom)
			else:
				if _scroll_t < 0.0:
					_scroll_t = 0.0
					_scroll_from = float(scroll_vertical)
				_scroll_t += delta
				var k: float = clampf(_scroll_t / UiTokens.COMPONENT_CHAT_ENTER_DURATION, 0.0, 1.0)
				_set_scroll(lerpf(_scroll_from, bottom, ease(k, 0.4)))
				if k >= 1.0:
					_scroll_t = -1.0
		else:
			_scroll_t = -1.0
			_snap_next = false
	_passes = 0
	if _measure:
		_measure_pass()


## A bubble was bound, re-wrapped or changed its real height: measure the cards on screen again at the end of this
## frame — after the containers sorted, before the frame is drawn — so no frame shows one card drawn over the next
## (a pooled card re-bound with an estimated height when the list resized, scrolled or changed language / band).
func _queue_measure() -> void:
	_measure = true
	if _measure_queued:
		return
	_measure_queued = true
	_measure_deferred.call_deferred()


func _measure_deferred() -> void:
	_measure_queued = false
	if not _measure or _content == null or _passes >= MAX_PASSES_PER_FRAME:
		return
	_passes += 1
	_measure_pass()


## Stores the real height of every card on screen and lays the list out again when one changed; else sizes each card
## to its measured height.
func _measure_pass() -> void:
	_measure = false
	var changed: bool = false
	for i: Variant in _active.keys():
		var b: ChatBubble = _active[i] as ChatBubble
		if b.message == null:
			continue
		var real: float = b.get_combined_minimum_size().y
		var key: String = _height_key(b.message, int(i))
		if absf(float(_heights.get(key, -1.0)) - real) > 0.5:
			_heights[key] = real
			changed = true
	if changed:
		relayout()
		return
	# F125 polish: a card sized while its old (taller) minimum still held keeps that height — size it again to its
	# measured height (and the width of its words) so it does not reach over the next card.
	for i: Variant in _active.keys():
		var b: ChatBubble = _active[i] as ChatBubble
		if b.message == null:
			continue
		var idx: int = int(i)
		if absf(b.size.y - _height_of(b.message, idx)) > 0.5 or absf(b.size.x - b.fit_width(_width)) > 0.5:
			_place(b, idx)


func _set_scroll(value: float) -> void:
	_auto = true
	scroll_vertical = int(value)
	_auto = false


## The first pin of a channel (or with motion reduced) jumps to the newest message; else `_process` glides there.
func _apply_bottom() -> void:
	if _content == null:
		return
	if _snap_next or Settings.reduce_motion or not is_visible_in_tree():
		_set_scroll(maxf(0.0, _total - size.y))
	_layout_visible()


func _on_scrolled(value: float) -> void:
	if not _auto:
		_stick = value + size.y >= _total - STICK_PX
		_scroll_t = -1.0
		if _stick:
			_set_unseen(0)
	_layout_visible()
	if value <= 0.5 and not entries.is_empty() and _total > size.y:
		top_reached.emit()
