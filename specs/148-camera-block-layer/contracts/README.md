# Contracts: F148 — Camera không chui vào nhân vật và tường: lớp va chạm `camera_block`

> Feature chỉ đổi cấu hình va chạm và camera phía client; không đổi hợp đồng giữa client và server.

## 1. API (OpenAPI)

Không có operation mới hay thay đổi. Vị trí người chơi vẫn gửi qua `remote_player_sync.gd` như cũ; trạng thái ẩn avatar cục bộ không được gửi.

## 2. Internal API

Không có.

## 3. Realtime (AsyncAPI)

Không có.

## 4. Event (NATS)

Không có.

## 5. JSON Schema nội dung

Không có. Hợp đồng nội bộ client: tên lớp `project.godot` ↔ mask `Player.tscn` ↔ `collision_layer` của scene zone (`tools/lint_physics_layers.gd`); giá trị camera `CharacterDefaults` ↔ CONFIG_DEFAULTS (`test_character_defaults.gd`); scene sinh ↔ generator (`gen_greybox_zones.mjs --check`, `gen_playground.mjs --check`).

## 6. Delta cần thực hiện

- Không có delta contract API/event/schema.
