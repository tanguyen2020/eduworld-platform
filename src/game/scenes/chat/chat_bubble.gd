class_name ChatBubble
extends Control
## One message of the chat list (F119-AC-18, AC-20; STUDENT_GAME_UX_SOCIAL §7 MessageBubble, "Giao diện chat mềm" — F112
## chat polish, owner 2026-11-29). A soft bubble (no ink outline, a soft shadow, sized to its words up to
## `component.chat.bubble_max_share` of the list): the student's own on the right in brand blue with white words, the
## others on the left in white with the sender's portrait chip on the first bubble of a group, yellow when it mentions
## the student (with the words "Nhắc tới em", never the colour alone). Grouping (ChatMessageList): consecutive messages
## of one sender within `chat_group_window` show the name + portrait once (first bubble) and the time, small and muted,
## only at the end of the group — a tap (or the hover tooltip) shows the time of any bubble. The state of the student's
## messages is a small icon — clock (Đang gửi), ✓ (Đã gửi), ✓✓ (Đã nhận), ✓✓ highlighted (Đã xem) — with its word as
## tooltip and accessible name; "đã chỉnh sửa" is a small muted label beside the time. It shows only what the server
## sent: the masked text, the quick sentence in the viewer's language, an emoji / sticker / GIF picture, the reply or
## quote excerpt of the server on one line behind a straight accent bar ("Tin nhắn gốc không còn" when gone),
## "Đã chuyển tiếp từ {nickname}", the placeholder of a recalled / removed message and the reaction counts (the
## student's own in a yellow pill with a tick). A new message slides up and fades in (`component.chat.enter_*`), never
## while "Giảm chuyển động" is on. Long press (touch), right click, or the "⋯" button that appears on hover / focus open
## the message menu. Pooled and re-bound by ChatMessageList (only bubbles in view exist). UI only (AGENTS R1).

signal menu_requested(message: ChatMessageModel)

## Long press that opens the menu on a touch screen (STUDENT_GAME_UX_SOCIAL §7 "Nhấn giữ").
const LONG_PRESS_SEC: float = 0.45
## Widest share of the list width a bubble takes (sized to its words below that).
const WIDTH_SHARE: float = UiTokens.COMPONENT_CHAT_BUBBLE_MAX_SHARE
## Picture side of a sticker / GIF in touch targets.
const PICTURE_TARGETS: float = 2.2
## A press that moved this far is a scroll, not a tap / long press.
const DRAG_PX: float = 8.0
## Where the time / "đã chỉnh sửa" / tick sit: after the words, on the name line, or on a line under the words.
const META_INLINE: int = 0
const META_HEAD: int = 1
const META_BELOW: int = 2
const STATE_KEYS: Dictionary = {
	ChatMessageModel.LocalState.PENDING: "ui.chat.state.pending",
	ChatMessageModel.LocalState.SENT: "ui.chat.state.sent",
	ChatMessageModel.LocalState.DELIVERED: "ui.chat.state.delivered",
	ChatMessageModel.LocalState.READ: "ui.chat.state.read",
}
## Icons of the state on a light bubble (mention / lit) and on the blue bubble of the student.
const STATE_ICONS: Dictionary = {
	ChatMessageModel.LocalState.PENDING: "clock",
	ChatMessageModel.LocalState.SENT: "tick_sent",
	ChatMessageModel.LocalState.DELIVERED: "tick_double",
	ChatMessageModel.LocalState.READ: "tick_double_read",
}
const STATE_ICONS_LIGHT: Dictionary = {
	ChatMessageModel.LocalState.PENDING: "clock_light",
	ChatMessageModel.LocalState.SENT: "tick_sent_light",
	ChatMessageModel.LocalState.DELIVERED: "tick_double_light",
	ChatMessageModel.LocalState.READ: "tick_double_read_light",
}

var message: ChatMessageModel = null
var self_id: String = ""
var catalog: QuickMessageCatalog = null
var assets: ChatAssetCache = null
var budget: ChatAnimationBudget = null
## F112-AC-17: the card reached from a search, lit for 2 s (ChatMessageList.flash).
var flashing: bool = false
## Place in its group (ChatMessageList): the first bubble shows the name + portrait, the last one the time.
var group_first: bool = true
var group_last: bool = true
## A tap showed the time of a bubble inside a group.
var time_revealed: bool = false
var _avatar: AvatarThumb = null
var _panel: PanelContainer = null
var _box: VBoxContainer = null
var _head: HBoxContainer = null
var _name: Label = null
var _forwarded: Label = null
var _quote: PanelContainer = null
var _quote_label: Label = null
var _content: HBoxContainer = null
var _text: Label = null
var _picture: TextureRect = null
var _picture_tag: Label = null
var _held: HBoxContainer = null
var _held_label: Label = null
var _reactions: HFlowContainer = null
var _meta: HBoxContainer = null
var _mention: Label = null
var _edited: Label = null
var _time: Label = null
var _state_icon: TextureRect = null
var _state_key: String = ""
var _menu: Button = null
var _press_left: float = -1.0
var _press_moved: bool = false
var _tween: Tween = null
var _playing: bool = false
var _enter: Tween = null
## Slide offset of the bubble while it enters (px, down → 0).
var _slide: float = 0.0
var _mine: bool = false
## Width of the words on one line, measured once per refresh (-1 = not yet).
var _natural_w: float = -1.0
## The same with the time / tick on a line of their own under the words (used when the words + time pass the cap).
var _natural_below: float = -1.0
## The same with the time on the name line (first bubble of another player's group).
var _natural_head: float = -1.0
## Sender whose portrait is drawn (a portrait is set again only for another sender).
var _avatar_sender: String = ""
## What the bubble showed at its last refresh (ChatMessageList redraws only bubbles whose message changed).
var _shown_sig: String = ""


func _init() -> void:
	name = "ChatBubble"
	mouse_filter = Control.MOUSE_FILTER_PASS
	_build()
	mouse_entered.connect(func() -> void: _menu.visible = message != null and not message.is_pending())
	mouse_exited.connect(func() -> void: _menu.visible = _menu.has_focus())


## Binds a message (pool re-use). `ctx`: {self_id, catalog, assets, budget, flash_key}; `first` / `last`: its place in
## its group (ChatMessageList).
func bind(m: ChatMessageModel, ctx: Dictionary, first: bool = true, last: bool = true) -> void:
	message = m
	self_id = String(ctx.get("self_id", ""))
	catalog = ctx.get("catalog") as QuickMessageCatalog
	assets = ctx.get("assets") as ChatAssetCache
	budget = ctx.get("budget") as ChatAnimationBudget
	flashing = String(ctx.get("flash_key", "")) == m.key()
	group_first = first
	group_last = last
	time_revealed = false
	_stop_animation()
	_stop_enter()
	refresh()


## The list moved the message inside its group (a newer message of the same sender arrived, an older one was recalled).
func set_group(first: bool, last: bool) -> void:
	if first == group_first and last == group_last:
		return
	group_first = first
	group_last = last
	refresh()


func refresh() -> void:
	if message == null:
		return
	var m: ChatMessageModel = message
	_mine = m.is_mine(self_id)
	var mine: bool = _mine
	var mentioned: bool = m.mentions.has(self_id) and not mine
	var lit: bool = mentioned or flashing
	# The student's own message is blue with white words unless lit (search hit: the yellow light style, dark words).
	var blue: bool = mine and not lit
	_panel.theme_type_variation = &"ChatBubbleMention" if lit else (&"ChatBubbleMine" if mine else &"ChatBubbleOther")
	var meta_style: StringName = &"ChatMetaLabelMine" if blue else &"ChatMetaLabel"
	var system: bool = m.is_system()
	_name.text = ChatText.sender_text(m, self_id)
	_name.visible = not mine and not system and group_first
	_mention.visible = mentioned
	_head.visible = _name.visible or _mention.visible
	_avatar.visible = not mine and not system and group_first
	if _avatar.visible and _avatar_sender != m.sender_id:
		_avatar_sender = m.sender_id
		# The portrait colours read the outfit item: drawn after the message is applied (a realtime message stays inside
		# the UI update budget even when the outfit is read for the first time).
		_apply_look.call_deferred(m.sender_avatar.duplicate())
	_forwarded.visible = m.is_forwarded and not m.recalled
	_forwarded.text = ChatText.forwarded_text(m) if m.is_forwarded else ""
	_forwarded.theme_type_variation = meta_style
	var has_reply: bool = not m.reply_to_message_id.is_empty()
	var has_quote: bool = not m.quote_message_id.is_empty()
	_quote.visible = (has_reply or has_quote) and not m.recalled and not m.is_removed()
	_quote.theme_type_variation = &"ChatQuoteBoxMine" if blue else &"ChatQuoteBox"
	_quote_label.theme_type_variation = meta_style
	if has_quote:
		_quote_label.text = TranslationServer.translate(ChatText.KEY_QUOTE).format({"text": ChatText.quote_text(m)})
	elif has_reply:
		_quote_label.text = TranslationServer.translate(ChatText.KEY_REPLY_TO).format({"text": ChatText.reply_text(m)})
	_bind_content(m, blue)
	_held.visible = mine and m.is_held()
	_held_label.theme_type_variation = meta_style
	_bind_reactions(m)
	_edited.visible = m.edited_at_ms > 0 and not m.recalled and not m.is_removed()
	_edited.theme_type_variation = meta_style
	var time_text: String = ChatText.time_text(m.created_at_ms)
	_time.text = time_text
	_time.theme_type_variation = meta_style
	# The time closes the group (or a tap showed it); a system line has none.
	_time.visible = not time_text.is_empty() and not system and (group_last or time_revealed)
	_state_key = String(STATE_KEYS[m.local_state]) if mine and not m.is_held() else ""
	# The state of the student's messages: a small icon (its word as tooltip / accessible name) at the end of the group,
	# on every bubble while it is still being sent.
	_state_icon.visible = not _state_key.is_empty() and (group_last or time_revealed or m.is_pending())
	if not _state_key.is_empty():
		_state_icon.texture = UiBuild.icon(String((STATE_ICONS_LIGHT if blue else STATE_ICONS)[m.local_state]))
		_state_icon.tooltip_text = _state_key
	_meta.visible = _edited.visible or _time.visible or _state_icon.visible
	_menu.visible = false
	# Hover shows the time of any bubble (the group shows it once).
	tooltip_text = time_text if not _time.visible and not system else ""
	accessibility_name = _accessible_text()
	_shown_sig = _signature()
	_natural_w = -1.0
	update_minimum_size()
	_layout_parts()


## The message changed since the bubble was drawn (recall, removal, a reply losing its original, an edit, a state).
func is_stale() -> bool:
	return message != null and _signature() != _shown_sig


func _signature() -> String:
	var m: ChatMessageModel = message
	return "%d|%d|%s|%s|%s|%d|%d|%d|%s" % [m.revision, int(m.recalled), m.moderation_state, m.reply_excerpt,
		m.quote_excerpt, int(m.local_state), m.edited_at_ms, m.reactions.size(), m.body.length()]


## The text a screen reader / the copy action would use (what the bubble shows).
func shown_text() -> String:
	return _text.text if _text.visible else ChatText.visible_text(message, catalog, assets)


func menu_button() -> Button:
	return _menu


## The state of the student's message (translation key: Đang gửi / Đã gửi / Đã nhận / Đã xem), "" for the others.
func state_text() -> String:
	return _state_key


func reaction_count() -> int:
	return _reactions.get_child_count()


func is_animating() -> bool:
	return _playing


func is_mention_style() -> bool:
	return _panel.theme_type_variation == &"ChatBubbleMention"


func is_mine_style() -> bool:
	return _panel.theme_type_variation == &"ChatBubbleMine"


## The new message is still sliding in.
func is_entering() -> bool:
	return _enter != null and _enter.is_valid() and _enter.is_running()


## Rectangle of the bubble itself in the list content (the portrait chip and its indent left out).
func bubble_rect() -> Rect2:
	return Rect2(_panel.position + position, _panel.size)


## Width the bubble row needs in a list `list_width` wide: the portrait indent (others) plus the bubble sized to its
## words, at most `WIDTH_SHARE` of the list (a system line takes the whole width).
func fit_width(list_width: float) -> float:
	if message == null:
		return list_width * WIDTH_SHARE
	if message.is_system():
		return list_width
	var cap: float = maxf(list_width * WIDTH_SHARE, 1.0)
	if _natural_w < 0.0:
		_natural_w = _natural_width()
	# Words + time on one line when they fit; else the time moves under the words (no word squeezed beside it).
	# Words + time on one line when they fit; else the time goes up to the name line when name + time fit (a typical
	# message stays two lines, F119 "≥ 3 tin"), else under the words — no word squeezed or cut beside it.
	var place: int = META_INLINE
	if _meta.visible and _natural_w > cap:
		place = META_HEAD if _name.visible and _natural_head <= cap else META_BELOW
	_place_meta(place)
	var natural: float = _natural_w
	if place == META_HEAD:
		natural = _natural_head
	elif place == META_BELOW:
		natural = _natural_below
	return minf(_indent() + minf(natural, cap), list_width)


## Slides the new message in (fade + rise of `component.chat.enter_offset`); nothing while motion is reduced.
func play_enter() -> void:
	_stop_enter()
	if Settings.reduce_motion or not is_inside_tree():
		return
	modulate.a = 0.0
	_set_slide(float(UiTokens.COMPONENT_CHAT_ENTER_OFFSET))
	_enter = create_tween().set_parallel(true)
	_enter.tween_property(self, "modulate:a", 1.0, UiTokens.COMPONENT_CHAT_ENTER_DURATION) \
			.set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_OUT)
	_enter.tween_method(_set_slide, float(UiTokens.COMPONENT_CHAT_ENTER_OFFSET), 0.0,
			UiTokens.COMPONENT_CHAT_ENTER_DURATION).set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_OUT)


## Visible area check of the list: an animated sticker / GIF plays only while visible and a slot is free (F119-AC-17).
func update_animation(is_visible_now: bool) -> void:
	if message == null or not (message.kind in [ChatChannelModel.KIND_STICKER, ChatChannelModel.KIND_GIF]) or budget == null:
		return
	var play: bool = budget.request(message.key(), is_visible_now) and not Settings.reduce_motion
	if play and not _playing:
		_start_animation()
	elif not play and _playing:
		_stop_animation()


## Gives the animation slot back (recycled or scrolled away).
func release() -> void:
	_stop_animation()
	_stop_enter()
	if budget != null and message != null:
		budget.release(message.key())
	message = null


func _get_minimum_size() -> Vector2:
	if _panel == null:
		return Vector2.ZERO
	var inner: Vector2 = _panel.get_combined_minimum_size()
	var h: float = inner.y
	if _avatar != null and _avatar.visible:
		h = maxf(h, _avatar.custom_minimum_size.y)
	return Vector2(_indent() + inner.x, h)


func _notification(what: int) -> void:
	if what == NOTIFICATION_RESIZED:
		_layout_parts()


## Portrait at the top left (others), the bubble beside it filling the rest of the row.
func _layout_parts() -> void:
	if _panel == null:
		return
	var indent: float = _indent()
	_panel.position = Vector2(indent, _slide)
	_panel.size = Vector2(maxf(size.x - indent, 0.0), size.y)
	_avatar.position = Vector2(0.0, _slide)
	_avatar.size = _avatar.custom_minimum_size


## Room of the portrait (and the gap after it) on the left of the others' bubbles — kept by every bubble of the group.
func _indent() -> float:
	if message == null or _mine or message.is_system():
		return 0.0
	return float(UiTokens.COMPONENT_CHAT_AVATAR_SIZE) + float(UiTokens.COMPONENT_CHAT_GROUP_GAP) * 2.0


## Width the bubble needs to show its words on one line (wrapped past the cap by the list).
func _natural_width() -> float:
	var box: StyleBox = _panel.get_theme_stylebox(&"panel")
	var pad: float = box.get_margin(SIDE_LEFT) + box.get_margin(SIDE_RIGHT) if box != null else 0.0
	var sep: float = float(_content.get_theme_constant(&"separation"))
	var w: float = 0.0
	var head_w: float = 0.0
	if _head.visible:
		head_w = _line_width(_name) if _name.visible else 0.0
		if _mention.visible:
			head_w += _line_width(_mention) + float(_head.get_theme_constant(&"separation"))
		w = maxf(w, head_w)
	if _forwarded.visible:
		w = maxf(w, _line_width(_forwarded))
	if _quote.visible:
		var qbox: StyleBox = _quote.get_theme_stylebox(&"panel")
		var qpad: float = qbox.get_margin(SIDE_LEFT) + qbox.get_margin(SIDE_RIGHT) if qbox != null else 0.0
		w = maxf(w, _line_width(_quote_label) + qpad)
	var row: float = 0.0
	var parts: int = 0
	for part: Control in [_picture, _text, _picture_tag]:
		if not part.visible:
			continue
		row += _line_width(part as Label) if part is Label else part.get_combined_minimum_size().x
		parts += 1
	row += sep * float(maxi(parts - 1, 0))
	var meta_w: float = _meta.get_combined_minimum_size().x if _meta.visible else 0.0
	var inline: float = row + (meta_w + (sep if parts > 0 else 0.0) if _meta.visible else 0.0)
	var below: float = maxf(row, meta_w)
	var head_meta: float = head_w + float(_head.get_theme_constant(&"separation")) + meta_w
	if _held.visible:
		w = maxf(w, _line_width(_held_label) + float(UiTokens.COMPONENT_ICON_SIZE) + sep)
	if _reactions.visible:
		var pills: float = 0.0
		for pill: Node in _reactions.get_children():
			pills += (pill as Control).get_combined_minimum_size().x
		pills += float(_reactions.get_theme_constant(&"h_separation")) * float(maxi(_reactions.get_child_count() - 1, 0))
		w = maxf(w, pills)
	_natural_below = ceilf(maxf(w, below) + pad) + 1.0
	_natural_head = ceilf(maxf(maxf(w, head_meta), row) + pad) + 1.0
	return ceilf(maxf(w, inline) + pad) + 1.0


## Time / "đã chỉnh sửa" / tick: at the end of the words, on the name line, or on a line of their own under the words.
func _place_meta(place: int) -> void:
	var parent: Node = _content
	if place == META_HEAD:
		parent = _head
	elif place == META_BELOW:
		parent = _box
	if _meta.get_parent() != parent:
		_meta.get_parent().remove_child(_meta)
		parent.add_child(_meta)
		if place == META_BELOW:
			_box.move_child(_meta, _content.get_index() + 1)
	_meta.size_flags_horizontal = Control.SIZE_SHRINK_END if place == META_BELOW else Control.SIZE_FILL
	_meta.size_flags_vertical = Control.SIZE_SHRINK_CENTER if place == META_HEAD else Control.SIZE_SHRINK_END


## Width of a label's words on one line (its longest line when it has line breaks).
static func _line_width(l: Label) -> float:
	var font: Font = l.get_theme_font(&"font")
	if font == null:
		return l.get_combined_minimum_size().x
	var px: int = l.get_theme_font_size(&"font_size")
	var text: String = l.tr(l.text) if l.can_auto_translate() else l.text
	var widest: float = 0.0
	for line: String in text.split("\n"):
		widest = maxf(widest, font.get_string_size(line, HORIZONTAL_ALIGNMENT_LEFT, -1.0, px).x)
	var box: StyleBox = l.get_theme_stylebox(&"normal")
	return widest + (box.get_margin(SIDE_LEFT) + box.get_margin(SIDE_RIGHT) if box != null else 0.0)


func _accessible_text() -> String:
	if message == null:
		return ""
	var parts: PackedStringArray = []
	if not _mine and not message.is_system():
		parts.append(message.sender_nickname)
	parts.append(shown_text())
	if not _time.text.is_empty():
		parts.append(_time.text)
	if not _state_key.is_empty():
		parts.append(TranslationServer.translate(_state_key))
	return " · ".join(parts)


func _apply_look(config: Dictionary) -> void:
	if not is_instance_valid(_avatar):
		return
	var look: AvatarConfigModel = AvatarConfigModel.from_dict(config) if not config.is_empty() else null
	_avatar.set_look(look if look != null else AvatarConfigModel.from_dict(PartyMemberCard.DEFAULT_AVATAR))


func _gui_input(event: InputEvent) -> void:
	if message == null or message.is_pending():
		return
	if event is InputEventMouseButton:
		var mb: InputEventMouseButton = event as InputEventMouseButton
		if mb.button_index == MOUSE_BUTTON_RIGHT and mb.pressed:
			accept_event()
			menu_requested.emit(message)
		elif mb.button_index == MOUSE_BUTTON_LEFT:
			if mb.pressed:
				_press_left = LONG_PRESS_SEC
				_press_moved = false
			else:
				# A short tap (no long press, no scroll) shows / hides the time of a bubble inside a group.
				if _press_left > 0.0 and not _press_moved:
					_toggle_time()
				_press_left = -1.0
	elif event is InputEventScreenTouch:
		_press_left = LONG_PRESS_SEC if (event as InputEventScreenTouch).pressed else -1.0
	elif event is InputEventScreenDrag or (event is InputEventMouseMotion and (event as InputEventMouseMotion).relative.length() > DRAG_PX):
		_press_left = -1.0
		_press_moved = true


func _toggle_time() -> void:
	if group_last or message.is_system():
		return
	time_revealed = not time_revealed
	refresh()


func _process(delta: float) -> void:
	if _press_left < 0.0:
		return
	_press_left -= delta
	if _press_left <= 0.0:
		_press_left = -1.0
		if message != null:
			menu_requested.emit(message)


func _bind_content(m: ChatMessageModel, blue: bool) -> void:
	_picture.visible = false
	_picture_tag.visible = false
	_text.visible = true
	var text_style: StringName = &"ChatTextLabelMine" if blue else &"ChatTextLabel"
	var meta_style: StringName = &"ChatMetaLabelMine" if blue else &"ChatMetaLabel"
	_text.theme_type_variation = text_style
	if m.recalled or m.is_removed():
		_text.text = ChatText.visible_text(m, catalog, assets)
		_text.theme_type_variation = meta_style
		return
	match m.kind:
		ChatChannelModel.KIND_EMOJI:
			_text.visible = false
			_picture.visible = true
			_picture.texture = UiBuild.icon(ChatText.emoji_icon(m.emoji))
			_picture.custom_minimum_size = Vector2.ONE * UiBuild.target() * 1.2
			_picture.tooltip_text = ChatText.emoji_name(m.emoji)
		ChatChannelModel.KIND_QUICK:
			_text.text = ChatText.visible_text(m, catalog, assets)
			var code: String = catalog.emoji_for(m.quick_message_id) if catalog != null else ""
			if not code.is_empty():
				_picture.visible = true
				_picture.texture = UiBuild.icon(ChatText.emoji_icon(code))
				_picture.custom_minimum_size = Vector2.ONE * float(UiTokens.COMPONENT_ICON_SIZE)
		ChatChannelModel.KIND_STICKER, ChatChannelModel.KIND_GIF:
			_bind_picture(m, meta_style)
		ChatMessageModel.KIND_SYSTEM:
			_text.text = ChatText.visible_text(m, catalog, assets)
			_text.theme_type_variation = meta_style
		_:
			_text.text = m.body


## A sticker / GIF from the internal library (cached); the alt text shows while loading or when it fails.
func _bind_picture(m: ChatMessageModel, meta_style: StringName) -> void:
	var gif: bool = m.kind == ChatChannelModel.KIND_GIF
	var info: Dictionary = {}
	var url: String = ""
	if assets != null:
		info = assets.gif(m.gif_id) if gif else assets.sticker(m.sticker_id)
		url = String(info.get("preview_url" if gif else "url", ""))
	_text.text = ChatText.visible_text(m, catalog, assets)
	_text.theme_type_variation = meta_style
	_picture_tag.visible = gif
	var side: float = UiBuild.target() * PICTURE_TARGETS
	_picture.custom_minimum_size = Vector2(side, side)
	var tex: Texture2D = assets.cached_texture(url) if assets != null else null
	if tex != null:
		_show_picture(tex)
	elif assets != null and assets.is_allowed(url):
		_load_picture(m.key(), url)


func _load_picture(key: String, url: String) -> void:
	var tex: Texture2D = await assets.texture(url)
	if tex != null and message != null and message.key() == key:
		_show_picture(tex)


func _show_picture(tex: Texture2D) -> void:
	_picture.texture = tex
	_picture.visible = true
	_picture.tooltip_text = _text.text
	_text.visible = false
	_natural_w = -1.0
	update_minimum_size()


func _bind_reactions(m: ChatMessageModel) -> void:
	UiBuild.clear(_reactions)
	var codes: Array = m.reactions.keys()
	codes.sort()
	for code: Variant in codes:
		var mine: bool = String(code) in m.my_reactions
		var pill: PanelContainer = UiBuild.panel(&"ReactionPillMine" if mine else &"ReactionPill")
		pill.tooltip_text = ChatText.emoji_name(String(code))
		var row: HBoxContainer = UiBuild.hbox()
		pill.add_child(row)
		var icon: TextureRect = UiBuild.icon_rect(ChatText.emoji_icon(String(code)), 0.75)
		row.add_child(icon)
		row.add_child(UiBuild.data_label(str(int(m.reactions[code])), &"ReactionLabel", false))
		if mine:
			row.add_child(UiBuild.icon_rect("tick", 0.6))
		_reactions.add_child(pill)
	_ignore_mouse(_reactions)
	_reactions.visible = _reactions.get_child_count() > 0


func _start_animation() -> void:
	_playing = true
	_picture.pivot_offset = _picture.size / 2.0
	_tween = create_tween().set_loops()
	_tween.tween_property(_picture, "scale", Vector2(1.06, 1.06), 0.45).set_trans(Tween.TRANS_SINE)
	_tween.tween_property(_picture, "scale", Vector2.ONE, 0.45).set_trans(Tween.TRANS_SINE)


func _stop_animation() -> void:
	_playing = false
	if _tween != null:
		_tween.kill()
		_tween = null
	if _picture != null:
		_picture.scale = Vector2.ONE


func _stop_enter() -> void:
	if _enter != null:
		_enter.kill()
		_enter = null
	modulate.a = 1.0
	_set_slide(0.0)


func _set_slide(value: float) -> void:
	_slide = value
	_layout_parts()


func _build() -> void:
	_avatar = AvatarThumb.new()
	_avatar.name = "Avatar"
	_avatar.standalone = true
	_avatar.custom_minimum_size = Vector2.ONE * float(UiTokens.COMPONENT_CHAT_AVATAR_SIZE)
	_avatar.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_avatar.visible = false
	add_child(_avatar)
	_panel = UiBuild.panel(&"ChatBubbleOther")
	_panel.name = "Bubble"
	_panel.mouse_filter = Control.MOUSE_FILTER_IGNORE
	add_child(_panel)
	_box = UiBuild.vbox()
	_box.name = "Box"
	_box.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_panel.add_child(_box)
	_head = UiBuild.hbox()
	_head.name = "Head"
	_head.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_box.add_child(_head)
	_name = UiBuild.data_label("", &"ChatNameLabel", false)
	_name.name = "Sender"
	_name.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	UiBuild.expand(_name)
	_head.add_child(_name)
	_mention = UiBuild.label("ui.chat.mentioned_you", &"ChatMetaLabel", false)
	_mention.name = "Mention"
	_mention.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	_head.add_child(_mention)
	_forwarded = UiBuild.data_label("", &"ChatMetaLabel")
	_forwarded.name = "Forwarded"
	_box.add_child(_forwarded)
	_quote = UiBuild.panel(&"ChatQuoteBox")
	_quote.name = "Quote"
	_quote.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_box.add_child(_quote)
	# A muted line behind the accent bar: the bubble grows to show it on one line, a longer excerpt (a long translation)
	# wraps instead of being cut.
	_quote_label = UiBuild.data_label("", &"ChatMetaLabel")
	_quote_label.name = "QuoteText"
	_quote.add_child(_quote_label)
	_content = UiBuild.hbox()
	_content.name = "Content"
	_content.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_box.add_child(_content)
	_picture = TextureRect.new()
	_picture.name = "Picture"
	_picture.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	_picture.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	_picture.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_picture.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	_content.add_child(_picture)
	_text = UiBuild.data_label("", &"ChatTextLabel")
	_text.name = "Text"
	UiBuild.expand(_text)
	_content.add_child(_text)
	_picture_tag = UiBuild.label("ui.chat.gif_tag", &"SectionTag", false)
	_picture_tag.name = "GifTag"
	_picture_tag.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
	_content.add_child(_picture_tag)
	# Time (end of a group), "đã chỉnh sửa" and the state tick sit at the end of the last line of words.
	_meta = UiBuild.hbox()
	_meta.name = "Meta"
	_meta.alignment = BoxContainer.ALIGNMENT_END
	_meta.size_flags_vertical = Control.SIZE_SHRINK_END
	_meta.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_content.add_child(_meta)
	_edited = UiBuild.label(ChatText.KEY_EDITED, &"ChatMetaLabel", false)
	_edited.name = "Edited"
	_meta.add_child(_edited)
	_time = UiBuild.data_label("", &"ChatMetaLabel", false)
	_time.name = "Time"
	_meta.add_child(_time)
	_state_icon = UiBuild.icon_rect("tick_sent", 0.6)
	_state_icon.name = "StateIcon"
	_state_icon.size_flags_vertical = Control.SIZE_SHRINK_CENTER
	_meta.add_child(_state_icon)
	_held = UiBuild.hbox()
	_held.name = "Held"
	_held.add_child(UiBuild.icon_rect("clock", 0.7))
	_held_label = UiBuild.label(ChatText.KEY_HELD_OWN, &"ChatMetaLabel")
	_held.add_child(_held_label)
	_box.add_child(_held)
	_reactions = HFlowContainer.new()
	_reactions.name = "Reactions"
	_reactions.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_box.add_child(_reactions)
	_menu = UiBuild.button("", "menu", &"IconButton")
	_menu.name = "MenuButton"
	_menu.tooltip_text = "ui.chat.menu.open"
	_menu.set_anchors_preset(Control.PRESET_TOP_RIGHT)
	_menu.grow_horizontal = Control.GROW_DIRECTION_BEGIN
	_menu.visible = false
	_menu.pressed.connect(func() -> void: if message != null: menu_requested.emit(message))
	_menu.focus_entered.connect(func() -> void: _menu.visible = true)
	add_child(_menu)
	_ignore_mouse(_panel)
	_panel.minimum_size_changed.connect(update_minimum_size)


## Only the bubble itself takes the pointer (long press, right click); its parts never swallow it.
static func _ignore_mouse(root: Control) -> void:
	root.mouse_filter = Control.MOUSE_FILTER_IGNORE
	for c: Node in root.find_children("*", "Control", true, false):
		(c as Control).mouse_filter = Control.MOUSE_FILTER_IGNORE
