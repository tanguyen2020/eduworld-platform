extends RefCounted
## Recipes of the NPC bodies (F138-AC-28 hybrid; WORLD_DESIGN §2.3 who they are, CHARACTER_SYSTEM §4.2 "NPC (hybrid)"):
## one recognisable look per named NPC, all on the chibi body and the `kid_base` rig of the students, so they play the
## same clips. Head size and place are the students' (CharacterArt.HEAD_RADII): the face is the rig's expression mesh,
## never baked. Hats, hair, bags… are bound 100 % to their anchor bone. Colours are palette slots (no per-NPC tint).
## `farmer` and `scholar` are the villagers used for an `npc_id` without its own look.
## SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0102). Bake-time only.

const LowPoly := preload("res://tools/art/lowpoly_mesh.gd")
const Chr := preload("res://tools/art/character_art.gd")
const K := preload("res://scripts/player/kid_skeleton.gd")

## Looks named after `npc.<look>` (WORLD_DESIGN §2.3).
const NAMED: PackedStringArray = ["cloudy", "postie", "cotton", "breeze", "buzzy", "mr_numbers", "mrs_letters", "robo_ben",
	"dr_leaf", "grandpa_chronicle", "judge_stone", "referee_thunder", "madam_calendar"]
const VILLAGERS: PackedStringArray = ["farmer", "scholar"]
const C: Vector3 = KidSkeleton.HEAD_CENTER
const R: Vector3 = KidSkeleton.HEAD_RADII
## Front of the chest (the shirt is about 0.19 m deep here).
const CHEST_FRONT: float = -0.2


static func looks() -> PackedStringArray:
	return NAMED + VILLAGERS


static func npc(look: String) -> ArrayMesh:
	var m: LowPoly = LowPoly.new()
	m.skinned = true
	# NPCs stand around the hub (several per zone): base blob detail keeps them in the NPC budget (F068).
	m.blob_detail = 0
	match look:
		"cloudy": _cloudy(m)
		"postie": _postie(m)
		"cotton": _cotton(m)
		"breeze": _breeze(m)
		"buzzy": _buzzy(m)
		"mr_numbers": _mr_numbers(m)
		"mrs_letters": _mrs_letters(m)
		"robo_ben": _robo_ben(m)
		"dr_leaf": _dr_leaf(m)
		"grandpa_chronicle": _grandpa_chronicle(m)
		"judge_stone": _judge_stone(m)
		"referee_thunder": _referee_thunder(m)
		"madam_calendar": _madam_calendar(m)
		"farmer": _farmer(m)
		"scholar": _scholar(m)
	return m.build()


# ---------- named NPCs ----------

## Mây: a small walking cloud.
static func _cloudy(m: LowPoly) -> void:
	Chr._body(m, "flower_white", "shirt_white", "tile_blue", "tile_blue")
	m.skin_fn = Chr._torso_weights
	for ring: Array in [[0.31, 0.2, 0.095, 8], [0.45, 0.17, 0.085, 7]]:
		for k: int in int(ring[3]):
			var a: float = TAU * float(k) / float(ring[3])
			m.blob(Vector3(sin(a) * float(ring[1]), float(ring[0]), cos(a) * float(ring[1])), Vector3.ONE * float(ring[2]), "shirt_white", 1)
	m.skin_fn = Callable()
	m.bone = K.CHEST
	m.lathe(Vector3.ZERO, PackedVector2Array([Vector2(0.19, 0.53), Vector2(0.21, 0.57), Vector2(0.17, 0.63)]), 14, "tile_blue")
	Chr._lock(m, [Vector3(0.1, 0.57, -0.19), Vector3(0.12, 0.47, -0.25), Vector3(0.11, 0.33, -0.28)], 0.12, 0.05, Vector3(0, 0.45, 0),
			"tile_blue")
	m.bone = K.HEAD
	for p: Array in [[-0.24, 0.17, 0.02, 0.14], [0.24, 0.17, 0.02, 0.14], [-0.12, 0.29, -0.03, 0.15], [0.13, 0.28, -0.02, 0.15],
			[0.0, 0.34, 0.03, 0.15], [-0.28, 0.02, 0.1, 0.13], [0.28, 0.02, 0.1, 0.13], [-0.14, 0.1, 0.24, 0.17], [0.14, 0.1, 0.24, 0.17],
			[0.0, -0.08, 0.26, 0.15]]:
		m.blob(C + Vector3(float(p[0]), float(p[1]), float(p[2])), Vector3.ONE * float(p[3]), "shirt_white", 1)
	m.blob(C + Vector3(0.2, 0.3, -0.13), Vector3(0.055, 0.055, 0.04), "lantern_glow", 1)


## Bưu tá Nhím: a hedgehog with the postal cap and the letter bag.
static func _postie(m: LowPoly) -> void:
	Chr._body(m, "skin_npc", "cloth_green", "pants")
	m.bone = K.HEAD
	_shell_back(m, "wood")
	for row: Array in [[0.2, 5, 1.0], [0.06, 7, 1.35], [-0.09, 7, 1.35], [-0.2, 5, 1.0]]:
		for k: int in int(row[1]):
			var a: float = lerpf(-float(row[2]), float(row[2]), float(k) / float(int(row[1]) - 1))
			var dir: Vector3 = Vector3(sin(a), float(row[0]) * 1.6, cos(a)).normalized()
			_cone(m, C + dir * R * 0.98, dir + Vector3(0, 0.12, 0), 0.062, 0.15, "wood_dark")
	for s: float in [-1.0, 1.0]:
		m.blob(C + Vector3(s * 0.23, 0.15, -0.13), Vector3(0.065, 0.065, 0.04), "wood", 1)
	m.blob(Chr._on_head(Vector2(0, -0.085), 0.02), Vector3(0.034, 0.026, 0.028), "eye", 1)
	_postal_cap(m)
	_bag(m)


static func _postal_cap(m: LowPoly) -> void:
	m.lathe(C + Vector3(0, 0.2, 0), PackedVector2Array([Vector2(0.27, 0.0), Vector2(0.29, 0.08), Vector2(0.18, 0.13),
		Vector2(0.0, 0.14)]), 14, "cloth_green")
	m.box(C + Vector3(0, 0.2, -0.29), Vector3(0.3, 0.035, 0.16), "wood_dark")
	m.box(C + Vector3(0, 0.255, -0.285), Vector3(0.09, 0.06, 0.02), "lantern_glow")


static func _bag(m: LowPoly) -> void:
	m.bone = K.HIPS
	m.box(Vector3(0.22, 0.36, 0.05), Vector3(0.1, 0.2, 0.25), "wood")
	m.box(Vector3(0.225, 0.47, 0.03), Vector3(0.03, 0.1, 0.16), "shirt_white")
	m.box(Vector3(0.242, 0.49, 0.03), Vector3(0.012, 0.04, 0.04), "cloth_red")
	m.bone = K.CHEST
	Chr._limb(m, Vector3(-0.15, 0.6, -0.02), Vector3(0.22, 0.42, 0.0), 0.014, 0.014, "wood_dark")


## Thợ may Bông: cotton-puff hair with a big needle, tape measure and apron.
static func _cotton(m: LowPoly) -> void:
	Chr._body(m, "skin_npc", "flower_pink", "cloth_violet")
	_apron(m, "shirt_white")
	m.bone = K.CHEST
	m.lathe(Vector3.ZERO, PackedVector2Array([Vector2(0.17, 0.56), Vector2(0.15, 0.6), Vector2(0.09, 0.635)]), 12, "lantern_glow")
	for s: float in [-1.0, 1.0]:
		m.box(Vector3(s * 0.085, 0.47, -0.205), Vector3(0.036, 0.2, 0.014), "lantern_glow")
	m.bone = K.HEAD
	_shell_back(m, "shirt_white")
	for k: int in 9:
		var a: float = lerpf(-2.2, 2.2, float(k) / 8.0)
		m.blob(C + Vector3(sin(a) * 0.27, 0.16 - 0.03 * absf(a), cos(a) * 0.25 + 0.01), Vector3.ONE * 0.105, "shirt_white", 1)
	for x: float in [-0.14, 0.0, 0.14]:
		m.blob(C + Vector3(x, 0.235, -0.17), Vector3(0.1, 0.08, 0.08), "shirt_white", 1)
	m.blob(C + Vector3(0, 0.36, 0.03), Vector3(0.14, 0.12, 0.14), "flower_pink", 1)
	Chr._limb(m, C + Vector3(-0.24, 0.29, -0.02), C + Vector3(0.24, 0.45, -0.02), 0.012, 0.012, "metal")
	m.blob(C + Vector3(0.24, 0.45, -0.02), Vector3(0.03, 0.03, 0.03), "cloth_red", 0)


## Thủ thư Gió: hair blown to one side, round glasses, a book under the arm.
static func _breeze(m: LowPoly) -> void:
	Chr._body(m, "skin_npc", "tile_blue_dark", "pants")
	_skirt(m, "tile_blue_dark", 0.13, 0.235)
	m.bone = K.CHEST
	m.lathe(Vector3.ZERO, PackedVector2Array([Vector2(0.18, 0.54), Vector2(0.17, 0.6), Vector2(0.1, 0.64)]), 12, "wind")
	_streamer(m, [Vector3(0.12, 0.58, 0.12), Vector3(0.28, 0.6, 0.2), Vector3(0.42, 0.55, 0.26)], "wind", 0.11)
	m.bone = K.HEAD
	_shell_back(m, "tile_blue")
	for k: int in 6:
		var y: float = 0.27 - 0.075 * float(k)
		_streamer(m, [C + Vector3(-0.05, y + 0.02, 0.12), C + Vector3(0.24, y + 0.03, 0.16), C + Vector3(0.42, y + 0.07, 0.17),
			C + Vector3(0.54, y + 0.14, 0.14)], "tile_blue" if k % 2 == 0 else "wind", 0.13)
	for x: float in [-0.16, -0.05, 0.07]:
		Chr._lock(m, [C + Vector3(x, 0.29, -0.1), C + Vector3(x + 0.06, 0.22, -0.25), C + Vector3(x + 0.19, 0.13, -0.29)], 0.13, 0.05, C,
				"tile_blue")
	_glasses(m, "wood_dark")
	m.bone = K.ARM_L
	_book(m, K.BONE_REST[K.ARM_L] + Vector3(-0.1, -0.2, -0.05), "cloth_red")


## Chú Ong Kết Nối: a bumblebee.
static func _buzzy(m: LowPoly) -> void:
	Chr._body(m, "lantern_glow", "lantern_glow", "eye")
	m.skin_fn = Chr._torso_weights
	for band: Array in [[0.2, 0.17, "eye"], [0.29, 0.235, "lantern_glow"], [0.37, 0.25, "eye"], [0.45, 0.235, "lantern_glow"],
			[0.53, 0.2, "eye"]]:
		m.lathe(Vector3(0, float(band[0]), 0), PackedVector2Array([Vector2(float(band[1]) - 0.03, -0.012), Vector2(float(band[1]), 0.02),
			Vector2(float(band[1]), 0.06), Vector2(float(band[1]) - 0.03, 0.09)]), 14, band[2] as String)
	m.skin_fn = Callable()
	m.bone = K.HIPS
	_cone(m, Vector3(0, 0.3, 0.2), Vector3(0, -0.15, 1), 0.05, 0.12, "eye")
	m.bone = K.CHEST
	for s: float in [-1.0, 1.0]:
		m.push(Transform3D(Basis.from_euler(Vector3(0.2, s * 0.35, s * -0.55)), Vector3(s * 0.2, 0.62, 0.22)))
		m.blob(Vector3(s * 0.1, 0.05, 0), Vector3(0.2, 0.12, 0.02), "wind", 1)
		m.pop()
		m.push(Transform3D(Basis.from_euler(Vector3(0.2, s * 0.35, s * 0.35)), Vector3(s * 0.2, 0.47, 0.22)))
		m.blob(Vector3(s * 0.07, 0, 0), Vector3(0.14, 0.085, 0.02), "wind", 1)
		m.pop()
	m.bone = K.HEAD
	m.lathe(C + Vector3(0, 0.13, 0.01), PackedVector2Array([Vector2(0.292, 0.0), Vector2(0.27, 0.07), Vector2(0.2, 0.135), Vector2(0.0, 0.178)]),
			14, "eye")
	for s: float in [-1.0, 1.0]:
		Chr._limb(m, C + Vector3(s * 0.08, 0.27, -0.06), C + Vector3(s * 0.17, 0.43, -0.12), 0.014, 0.012, "eye")
		m.blob(C + Vector3(s * 0.18, 0.445, -0.125), Vector3.ONE * 0.042, "flower_pink", 1)


## Ông Số: an old man with a white moustache, a mortarboard and an abacus.
static func _mr_numbers(m: LowPoly) -> void:
	Chr._body(m, "skin_npc", "shirt_white", "wood_dark")
	m.skin_fn = Chr._torso_weights
	m.lathe(Vector3.ZERO, PackedVector2Array([Vector2(0.205, 0.27), Vector2(0.21, 0.38), Vector2(0.2, 0.47), Vector2(0.165, 0.57)]), 12,
			"subject_math")
	m.skin_fn = Callable()
	m.bone = K.CHEST
	# The abacus hangs on his chest.
	for y: float in [0.33, 0.52]:
		m.box(Vector3(0, y, CHEST_FRONT - 0.03), Vector3(0.27, 0.025, 0.03), "wood")
	for s: float in [-1.0, 1.0]:
		m.box(Vector3(s * 0.13, 0.425, CHEST_FRONT - 0.03), Vector3(0.025, 0.2, 0.03), "wood")
	for row: int in 3:
		var y: float = 0.375 + 0.05 * float(row)
		for k: int in 4:
			var x: float = -0.09 + 0.045 * float(k) + (0.03 if k > row else 0.0)
			m.blob(Vector3(x, y, CHEST_FRONT - 0.035), Vector3(0.02, 0.022, 0.02), ["cloth_red", "lantern_glow", "cloth_green"][row] as String, 0)
	m.bone = K.HEAD
	_old_hair(m, "shirt_white")
	_moustache(m, "shirt_white")
	m.lathe(C + Vector3(0, 0.17, 0.01), PackedVector2Array([Vector2(0.28, 0.0), Vector2(0.24, 0.1), Vector2(0.0, 0.13)]), 12, "subject_math")
	m.push(Transform3D(Basis(Vector3.RIGHT, 0.22) * Basis(Vector3.UP, 0.5), C + Vector3(0, 0.32, 0.01)))
	m.box(Vector3.ZERO, Vector3(0.5, 0.03, 0.5), "subject_math")
	m.pop()
	Chr._limb(m, C + Vector3(0, 0.345, 0), C + Vector3(-0.27, 0.32, -0.13), 0.01, 0.01, "lantern_glow")
	Chr._limb(m, C + Vector3(-0.27, 0.32, -0.13), C + Vector3(-0.28, 0.17, -0.14), 0.012, 0.026, "lantern_glow")


## Bà Chữ: a grandmother in áo dài, silver bun held by a writing brush, a scroll in her hand.
static func _mrs_letters(m: LowPoly) -> void:
	Chr._body(m, "skin_npc", "subject_vietnamese", "shirt_white")
	_robe(m, "subject_vietnamese")
	_sleeves(m, "subject_vietnamese")
	m.bone = K.CHEST
	m.lathe(Vector3.ZERO, PackedVector2Array([Vector2(0.13, 0.6), Vector2(0.09, 0.64)]), 12, "lantern_glow")
	m.bone = K.HEAD
	_shell_back(m, "ash")
	for s: float in [-1.0, 1.0]:
		Chr._lock(m, [C + Vector3(s * 0.01, 0.29, -0.13), C + Vector3(s * 0.15, 0.22, -0.24), C + Vector3(s * 0.28, 0.06, -0.15)], 0.15, 0.05,
				C, "ash")
	m.blob(C + Vector3(0, 0.34, 0.08), Vector3(0.145, 0.12, 0.13), "ash", 1)
	Chr._limb(m, C + Vector3(-0.27, 0.27, 0.08), C + Vector3(0.23, 0.43, 0.08), 0.013, 0.013, "wood")
	_cone(m, C + Vector3(0.23, 0.43, 0.08), Vector3(1, 0.32, 0), 0.03, 0.09, "eye")
	_glasses(m, "bronze")
	m.bone = K.ARM_R
	_scroll(m, K.BONE_REST[K.ARM_R] + Vector3(0.075, -0.25, -0.06))


## Robo Ben: a friendly round robot.
static func _robo_ben(m: LowPoly) -> void:
	Chr._body(m, "metal", "metal", "metal_dark", "subject_english")
	m.skin_fn = Chr._torso_weights
	m.box(Vector3(0, 0.42, 0), Vector3(0.42, 0.34, 0.36), "subject_english")
	m.skin_fn = Callable()
	m.bone = K.CHEST
	m.box(Vector3(0, 0.46, -0.185), Vector3(0.24, 0.13, 0.03), "metal_dark")
	for k: int in 3:
		m.box(Vector3(-0.07 + 0.07 * k, 0.445 + 0.015 * k, -0.202), Vector3(0.036, 0.05 + 0.03 * k, 0.014), "spark")
	for k: int in 3:
		m.blob(Vector3(-0.08 + 0.08 * k, 0.33, -0.185), Vector3(0.024, 0.024, 0.018), ["cloth_red", "lantern_glow", "cloth_green"][k] as String, 1)
	for side: int in [K.ARM_L, K.ARM_R]:
		m.bone = side
		var s: float = signf(K.BONE_REST[side].x)
		var at: Vector3 = K.BONE_REST[side]
		m.blob(at + Vector3(s * 0.02, 0, 0), Vector3(0.082, 0.082, 0.082), "metal_dark", 1)
		m.blob(at + Vector3(s * 0.045, -0.13, 0), Vector3(0.062, 0.03, 0.062), "subject_english", 1)
	m.bone = K.HEAD
	# Helmet: rim around the face, ear discs, bolts and an antenna with a light.
	m.lathe(C + Vector3(0, 0.14, 0.01), PackedVector2Array([Vector2(0.3, 0.0), Vector2(0.285, 0.06), Vector2(0.21, 0.13), Vector2(0.0, 0.17)]), 16,
			"subject_english")
	m.lathe(C + Vector3(0, -0.235, 0.01), PackedVector2Array([Vector2(0.15, -0.03), Vector2(0.215, 0.0), Vector2(0.21, 0.035)]), 16,
			"subject_english")
	for s: float in [-1.0, 1.0]:
		m.push(Transform3D(Basis(Vector3.BACK, -s * PI * 0.5), C + Vector3(s * 0.28, -0.02, 0.01)))
		m.cylinder(Vector3.ZERO, 0.1, 0.09, 0.07, 14, "metal_dark")
		m.cylinder(Vector3(0, 0.07, 0), 0.055, 0.045, 0.03, 12, "lantern_glow")
		m.pop()
	m.cylinder(C + Vector3(0, 0.29, 0.01), 0.055, 0.04, 0.04, 12, "metal_dark")
	Chr._limb(m, C + Vector3(0, 0.32, 0.01), C + Vector3(0, 0.45, 0.01), 0.013, 0.013, "metal_dark")
	m.blob(C + Vector3(0, 0.475, 0.01), Vector3.ONE * 0.048, "lantern_glow", 1)


## Tiến sĩ Lá: lab coat, hair of leaves with a sprout on top, goggles pushed up on the forehead.
static func _dr_leaf(m: LowPoly) -> void:
	Chr._body(m, "skin_npc", "leaf_light", "pants")
	_robe(m, "shirt_white", 0.14)
	_sleeves(m, "shirt_white")
	m.bone = K.CHEST
	m.box(Vector3(0, 0.42, CHEST_FRONT - 0.002), Vector3(0.05, 0.3, 0.03), "leaf_light")
	m.box(Vector3(0.1, 0.46, CHEST_FRONT), Vector3(0.07, 0.07, 0.03), "wind")
	Chr._limb(m, Vector3(0.11, 0.47, CHEST_FRONT - 0.02), Vector3(0.11, 0.54, CHEST_FRONT - 0.01), 0.012, 0.012, "cloth_green")
	m.bone = K.HEAD
	_shell_back(m, "leaf_dark")
	for k: int in 11:
		var a: float = lerpf(-2.3, 2.3, float(k) / 10.0)
		var p: Vector3 = Vector3(sin(a) * 0.27, 0.13, cos(a) * 0.25 + 0.01)
		_leaf(m, C + p, (p + Vector3(0, 0.12, 0)).normalized(), 0.2, "leaf" if k % 2 == 0 else "leaf_dark")
	for x: float in [-0.15, 0.0, 0.15]:
		_leaf(m, C + Vector3(x, 0.24, -0.16), Vector3(x * 1.4, 0.55, -0.55), 0.18, "leaf_light")
	Chr._limb(m, C + Vector3(0, 0.27, 0), C + Vector3(0.01, 0.41, 0), 0.016, 0.012, "leaf_dark")
	for s: float in [-1.0, 1.0]:
		m.push(Transform3D(Basis(Vector3.BACK, s * 0.45) * Basis(Vector3.RIGHT, -0.5), C + Vector3(s * 0.085, 0.435, 0)))
		m.blob(Vector3.ZERO, Vector3(0.1, 0.018, 0.055), "leaf_light" if s < 0.0 else "leaf", 1)
		m.pop()
	for s: float in [-1.0, 1.0]:
		m.push(Transform3D(Basis(Vector3.RIGHT, 0.55), C + Vector3(s * 0.085, 0.165, -0.262)))
		Chr._ring_xy(m, 0.062, 0.014, 14, "wood_dark")
		m.blob(Vector3.ZERO, Vector3(0.054, 0.054, 0.014), "wind", 1)
		m.pop()


## Cụ Sử: khăn đóng, long robe, a long white beard and an old book.
static func _grandpa_chronicle(m: LowPoly) -> void:
	Chr._body(m, "skin_npc", "subject_history", "subject_history")
	_robe(m, "subject_history")
	_sleeves(m, "subject_history")
	m.skin_fn = Chr._torso_weights
	m.lathe(Vector3.ZERO, PackedVector2Array([Vector2(0.238, 0.325), Vector2(0.238, 0.375), Vector2(0.21, 0.385)]), 12, "lantern_glow")
	m.skin_fn = Callable()
	m.bone = K.HEAD
	_old_hair(m, "shirt_white")
	_moustache(m, "shirt_white")
	for x: float in [-0.1, 0.0, 0.1]:
		var low: float = -0.46 if x == 0.0 else -0.38
		Chr._lock(m, [C + Vector3(x, -0.2, -0.215), C + Vector3(x * 0.95, -0.29, -0.25), C + Vector3(x * 0.5, low, -0.24)], 0.14, 0.06, C,
				"shirt_white")
	m.lathe(C + Vector3(0, 0.12, 0.02), PackedVector2Array([Vector2(0.325, 0.0), Vector2(0.34, 0.05), Vector2(0.32, 0.1),
		Vector2(0.28, 0.16), Vector2(0.0, 0.18)]), 16, "eye")
	m.lathe(C + Vector3(0, 0.165, 0.02), PackedVector2Array([Vector2(0.342, 0.0), Vector2(0.338, 0.025)]), 16, "lantern_glow")
	m.bone = K.ARM_L
	_book(m, K.BONE_REST[K.ARM_L] + Vector3(-0.1, -0.2, -0.05), "wood_dark")


## Giám khảo Đá: a mossy stone golem with a judge's collar.
static func _judge_stone(m: LowPoly) -> void:
	Chr._body(m, "stone", "stone_dark", "stone_dark", "stone_dark")
	m.skin_fn = Chr._torso_weights
	for r: Array in [[0.0, 0.4, 0.02, 0.44, 0.3, 0.36], [-0.12, 0.29, 0.0, 0.2, 0.16, 0.34], [0.12, 0.29, 0.0, 0.2, 0.16, 0.34]]:
		m.box(Vector3(float(r[0]), float(r[1]), float(r[2])), Vector3(float(r[3]), float(r[4]), float(r[5])), "stone_dark")
	m.skin_fn = Callable()
	m.bone = K.CHEST
	m.lathe(Vector3.ZERO, PackedVector2Array([Vector2(0.2, 0.53), Vector2(0.17, 0.6), Vector2(0.1, 0.64)]), 12, "shirt_white")
	for s: float in [-1.0, 1.0]:
		m.box(Vector3(s * 0.045, 0.46, CHEST_FRONT + 0.005), Vector3(0.075, 0.17, 0.03), "shirt_white")
	for side: int in [K.ARM_L, K.ARM_R]:
		m.bone = side
		var s: float = signf(K.BONE_REST[side].x)
		m.box(K.BONE_REST[side] + Vector3(s * 0.035, 0.0, 0), Vector3(0.17, 0.13, 0.18), "stone")
		m.box(K.BONE_REST[side] + Vector3(s * 0.07, -0.23, -0.01), Vector3(0.13, 0.12, 0.14), "stone_dark")
	m.bone = K.HEAD
	for r: Array in [[0.0, 0.25, 0.02, 0.46, 0.14, 0.42, 0.1, "stone_dark"], [-0.07, 0.34, 0.04, 0.27, 0.12, 0.26, -0.3, "stone"],
			[-0.26, 0.07, 0.1, 0.13, 0.27, 0.25, 0.15, "stone_dark"], [0.27, -0.03, 0.1, 0.13, 0.33, 0.27, -0.2, "stone_dark"],
			[0.0, 0.0, 0.2, 0.42, 0.42, 0.2, 0.0, "stone_dark"]]:
		m.push(Transform3D(Basis(Vector3.UP, float(r[6])), C + Vector3(float(r[0]), float(r[1]), float(r[2]))))
		m.box(Vector3.ZERO, Vector3(float(r[3]), float(r[4]), float(r[5])), r[7] as String)
		m.pop()
	for p: Array in [[0.16, 0.33, -0.06, 0.09], [-0.02, 0.41, 0.03, 0.1], [0.12, 0.33, 0.12, 0.08]]:
		m.blob(C + Vector3(float(p[0]), float(p[1]), float(p[2])), Vector3(1.0, 0.45, 1.0) * float(p[3]), "leaf", 1)
	_leaf(m, C + Vector3(0.0, 0.43, 0.03), Vector3(0.3, 1, 0), 0.1, "leaf_light")


## Trọng tài Sấm: striped shirt, lightning hair, headband and whistle.
static func _referee_thunder(m: LowPoly) -> void:
	Chr._body(m, "skin_npc", "shirt_white", "eye", "cloth_red")
	m.skin_fn = Chr._torso_weights
	for k: int in 5:
		var a: float = lerpf(-1.2, 1.2, float(k) / 4.0)
		for back: float in [0.0, PI]:
			var out: Vector3 = Vector3(sin(a + back), 0, -cos(a + back))
			for part: Array in [[0.3, 0.2], [0.38, 0.203], [0.46, 0.193], [0.53, 0.172]]:
				m.push(Transform3D(Basis(Vector3.UP, -(a + back)), Vector3(0, float(part[0]), 0) + out * float(part[1])))
				m.box(Vector3.ZERO, Vector3(0.042, 0.085, 0.014), "eye")
				m.pop()
	m.skin_fn = Callable()
	m.bone = K.CHEST
	for s: float in [-1.0, 1.0]:
		Chr._limb(m, Vector3(s * 0.1, 0.61, -0.1), Vector3(0, 0.44, -0.222), 0.01, 0.01, "cloth_red")
	m.blob(Vector3(0, 0.42, -0.23), Vector3(0.04, 0.034, 0.03), "lantern_glow", 1)
	m.box(Vector3(0.045, 0.432, -0.23), Vector3(0.05, 0.024, 0.026), "lantern_glow")
	m.bone = K.HEAD
	_shell_back(m, "lantern_glow")
	for k: int in 7:
		var a: float = lerpf(-1.25, 1.25, float(k) / 6.0)
		var tall: float = 0.27 if k == 3 else 0.22
		m.push(Transform3D(Basis(Vector3.BACK, -a * 0.85) * Basis(Vector3.UP, 0.15), C + Vector3(sin(a) * 0.22, 0.2 + cos(a) * 0.06, 0.02)))
		m.extrude(PackedVector2Array([Vector2(-0.07, 0), Vector2(0.07, 0), Vector2(0.035, tall * 0.42), Vector2(0.085, tall * 0.42),
			Vector2(-0.02, tall), Vector2(0.0, tall * 0.55), Vector2(-0.05, tall * 0.55)]), 0.07, "lantern_glow")
		m.pop()
	m.lathe(C + Vector3(0, 0.12, 0.0), PackedVector2Array([Vector2(0.302, 0.0), Vector2(0.302, 0.02), Vector2(0.29, 0.065)]), 18, "cloth_red")


## Bà Lịch: a tear-off calendar on her chest, two hair buns with a sun and a moon.
static func _madam_calendar(m: LowPoly) -> void:
	Chr._body(m, "skin_npc", "cloth_violet", "cloth_violet", "cloth_red")
	_skirt(m, "cloth_violet", 0.1, 0.27)
	_sleeves(m, "cloth_violet")
	m.bone = K.CHEST
	m.box(Vector3(0, 0.4, CHEST_FRONT - 0.03), Vector3(0.25, 0.24, 0.035), "shirt_white")
	m.box(Vector3(0, 0.5, CHEST_FRONT - 0.034), Vector3(0.262, 0.065, 0.04), "cloth_red")
	for s: float in [-1.0, 1.0]:
		m.cylinder(Vector3(s * 0.07, 0.51, CHEST_FRONT - 0.045), 0.012, 0.012, 0.05, 6, "metal")
	for row: int in 3:
		for k: int in 4:
			m.box(Vector3(-0.078 + 0.052 * k, 0.435 - 0.052 * row, CHEST_FRONT - 0.05), Vector3(0.03, 0.03, 0.008),
					"cloth_red" if row == 1 and k == 2 else "metal_dark")
	m.bone = K.HEAD
	_shell_back(m, "wood_dark")
	for s: float in [-1.0, 1.0]:
		Chr._lock(m, [C + Vector3(s * 0.01, 0.29, -0.13), C + Vector3(s * 0.14, 0.22, -0.25), C + Vector3(s * 0.29, 0.05, -0.15)], 0.16, 0.05,
				C, "wood_dark")
		m.blob(C + Vector3(s * 0.24, 0.26, 0.04), Vector3(0.12, 0.12, 0.12), "wood_dark", 1)
	# Sun on one bun, crescent moon on the other.
	m.push(Transform3D(Basis.IDENTITY, C + Vector3(-0.25, 0.3, -0.1)))
	for k: int in 8:
		var a: float = TAU * float(k) / 8.0
		_cone(m, Vector3(cos(a), sin(a), 0) * 0.05, Vector3(cos(a), sin(a), 0), 0.022, 0.06, "lantern")
	m.blob(Vector3.ZERO, Vector3(0.065, 0.065, 0.03), "lantern_glow", 1)
	m.pop()
	m.push(Transform3D(Basis(Vector3.BACK, 0.4), C + Vector3(0.25, 0.3, -0.1)))
	m.extrude(Chr._arc_band(Vector2.ZERO, Vector2(0.07, 0.07), 0.6, TAU - 0.6, 0.055, 14), 0.03, "lantern_glow")
	m.pop()


# ---------- villagers ----------

## Áo bà ba and nón lá.
static func _farmer(m: LowPoly) -> void:
	Chr._body(m, "skin_npc", "cloth_blue", "wood_dark")
	m.bone = K.HEAD
	Chr._hair_cap(m, "eye")
	m.push(Transform3D(Basis.IDENTITY, C + Vector3(0, 0.21, 0)))
	m.cylinder(Vector3.ZERO, 0.56, 0.0, 0.3, 18, "basket", "", false)
	m.lathe(Vector3.ZERO, PackedVector2Array([Vector2(0.56, -0.012), Vector2(0.56, 0.004)]), 18, "wood")
	m.pop()
	Chr._limb(m, Vector3(-0.31, C.y + 0.2, -0.02), Vector3(-0.27, C.y - 0.15, -0.08), 0.008, 0.008, "wood_dark")


## Áo dài-style long robe and khăn đóng.
static func _scholar(m: LowPoly) -> void:
	Chr._body(m, "skin_npc", "cloth_violet", "cloth_violet")
	m.skin_fn = Chr._torso_weights
	m.lathe(Vector3.ZERO, PackedVector2Array([Vector2(0.25, 0.08), Vector2(0.22, 0.3), Vector2(0.2, 0.46), Vector2(0.16, 0.56)]), 12,
			"cloth_violet")
	m.blob(Vector3(0, 0.42, -0.2), Vector3(0.12, 0.13, 0.03), "flower_white", 1)
	m.skin_fn = Callable()
	m.bone = K.HEAD
	Chr._hair_cap(m, "eye")
	m.lathe(C + Vector3(0, 0.12, 0.02), PackedVector2Array([Vector2(0.325, 0.0), Vector2(0.335, 0.07), Vector2(0.29, 0.15),
		Vector2(0.0, 0.17)]), 16, "eye")


# ---------- shared parts ----------

## Hair (or fur) around the head that leaves the face open.
static func _shell_back(m: LowPoly, color: String) -> void:
	Chr._hair_cap(m, color)


## Bald old man: hair only around the sides and the back.
static func _old_hair(m: LowPoly, color: String) -> void:
	for k: int in 7:
		var a: float = lerpf(-1.75, 1.75, float(k) / 6.0)
		m.blob(C + Vector3(sin(a) * 0.28, 0.0, cos(a) * 0.26 + 0.01), Vector3(0.09, 0.11, 0.08), color, 1)


## Two soft locks between nose and mouth.
static func _moustache(m: LowPoly, color: String) -> void:
	for s: float in [-1.0, 1.0]:
		m.push(Transform3D(Basis(Vector3.BACK, -s * 0.3), Chr._on_head(Vector2(s * 0.05, -0.095), 0.008)))
		m.blob(Vector3.ZERO, Vector3(0.058, 0.024, 0.022), color, 1)
		m.pop()


static func _glasses(m: LowPoly, color: String) -> void:
	for s: float in [-1.0, 1.0]:
		m.push(Transform3D(Basis.IDENTITY, C + Vector3(s * Chr.EYE_U, Chr.EYE_V, -0.302)))
		Chr._ring_xy(m, 0.076, 0.009, 18, color)
		m.pop()
		Chr._limb(m, C + Vector3(s * 0.18, Chr.EYE_V + 0.01, -0.3), C + Vector3(s * 0.3, Chr.EYE_V + 0.02, -0.03), 0.008, 0.008, color)
	m.box(C + Vector3(0, Chr.EYE_V + 0.01, -0.302), Vector3(0.05, 0.014, 0.014), color)


## Long robe over the legs (áo dài, coat), blended along the torso.
static func _robe(m: LowPoly, color: String, bottom: float = 0.08) -> void:
	m.skin_fn = Chr._torso_weights
	m.lathe(Vector3.ZERO, PackedVector2Array([Vector2(0.25, bottom), Vector2(0.225, 0.3), Vector2(0.207, 0.46), Vector2(0.172, 0.55),
		Vector2(0.125, 0.61)]), 14, color)
	m.skin_fn = Callable()


static func _skirt(m: LowPoly, color: String, bottom: float, wide: float) -> void:
	m.bone = K.HIPS
	m.lathe(Vector3.ZERO, PackedVector2Array([Vector2(wide, bottom), Vector2(wide * 0.93, bottom + 0.09), Vector2(0.2, 0.36)]), 14, color)


static func _apron(m: LowPoly, color: String) -> void:
	m.skin_fn = Chr._torso_weights
	m.blob(Vector3(0, 0.36, -0.15), Vector3(0.15, 0.17, 0.075), color, 1)
	m.skin_fn = Callable()


## Sleeves down to the wrist.
static func _sleeves(m: LowPoly, color: String) -> void:
	for side: int in [K.ARM_L, K.ARM_R]:
		m.bone = side
		var s: float = signf(K.BONE_REST[side].x)
		var at: Vector3 = K.BONE_REST[side]
		m.blob(at, Vector3(0.068, 0.066, 0.068), color, 0)
		Chr._limb(m, at, at + Vector3(s * 0.055, -0.185, -0.005), 0.064, 0.074, color)


static func _cone(m: LowPoly, base: Vector3, dir: Vector3, radius: float, length: float, color: String) -> void:
	Chr._limb(m, base, base + dir.normalized() * length, radius, radius * 0.12, color)


## Flat lock blown by the wind along `path`.
static func _streamer(m: LowPoly, path: Array, color: String, width: float) -> void:
	Chr._lock(m, path, width, 0.05, C, color)


## One leaf from `at` along `dir`.
static func _leaf(m: LowPoly, at: Vector3, dir: Vector3, length: float, color: String) -> void:
	var d: Vector3 = dir.normalized()
	Chr._lock(m, [at, at + d * length * 0.45, at + d * length * 0.8 + Vector3(0, -0.01, 0), at + d * length], length * 0.6, 0.03,
			at - Vector3(0, 0.5, 0), color)


static func _book(m: LowPoly, at: Vector3, color: String) -> void:
	m.box(at, Vector3(0.05, 0.2, 0.16), color)
	m.box(at + Vector3(0, 0, -0.012), Vector3(0.034, 0.184, 0.16), "shirt_white")
	m.box(at + Vector3(-0.026, 0.02, 0), Vector3(0.01, 0.05, 0.08), "lantern_glow")


static func _scroll(m: LowPoly, at: Vector3) -> void:
	m.push(Transform3D(Basis(Vector3.RIGHT, PI * 0.5), at + Vector3(0, 0, 0.12)))
	m.cylinder(Vector3(0, -0.0, 0), 0.04, 0.04, 0.24, 10, "flower_white")
	m.cylinder(Vector3(0, 0.1, 0), 0.044, 0.044, 0.04, 10, "cloth_red")
	m.pop()
