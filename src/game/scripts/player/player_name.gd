class_name PlayerName
extends RefCounted
## How another player's name is shown (F136-AC-23, AGENTS R16): the nickname, or — while it is `null` after a nickname
## reset (or not chosen yet) — the neutral words `ui.player.unnamed` ("Bạn mới" / "New friend"). Never an old nickname,
## never a username or a real name. Display only; the models of other players call it when they parse a card.

const KEY_UNNAMED: String = "ui.player.unnamed"


static func shown(nickname: String) -> String:
	return nickname if not nickname.strip_edges().is_empty() else TranslationServer.translate(KEY_UNNAMED)


## Parses the `nickname` of a card: a string of at most `max_length`, or null / "" (no nickname yet) → the neutral
## words; anything else (too long, not a string) → "" (the caller drops the card).
static func of_card(value: Variant, max_length: int) -> String:
	if value == null:
		return shown("")
	if not value is String or (value as String).length() > max_length:
		return ""
	return shown(value as String)
