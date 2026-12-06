# Data Model: F148 — Camera không chui vào nhân vật và tường: lớp va chạm `camera_block`

> Feature chỉ có cấu hình project/scene và trạng thái RAM phía client; không backend, không bảng, không event, không dữ liệu học sinh, không storage.

## 1. Entity

| Model / resource | Nguồn | Trường | Lưu ở |
|---|---|---|---|
| Tên lớp vật lý 3D | `project.godot` `[layer_names]` | `3d_physics/layer_1 = "world"`, `3d_physics/layer_2 = "camera_block"` | cấu hình dự án |
| Body hình học thật | mọi `StaticBody3D` của `scenes/world/zones/**/*.tscn` trừ `Bounds` (`Terrain`, `Static`, `Interactables/*/Board`, `Playground.tscn` `Collision`) | `collision_layer = 3` (world + camera_block), `collision_mask` không đổi | scene |
| `Bounds` | `StaticBody3D` mới, con trực tiếp của gốc zone, ngay sau `Static` | `collision_layer = 1`; con: `Boundary{North,South,East,West}Collision` (Hub: `Hedge{West,East,South,North}Collision`) giữ nguyên transform/shape | scene |
| `SpringArm3D` (`Player.tscn`) | F062 | `collision_mask = 2`; `shape = SphereShape3D(radius = CAMERA_COLLISION_MARGIN)` gán lúc `_ready` của `CameraRig`; `spring_length` = `CAMERA_DISTANCE_DEFAULT`; transform góc −20° giữ (F096) | scene + RAM |
| `CharacterBody3D` người chơi | `Player.tscn` | lớp/mask 1 (không thuộc `camera_block`) — không đổi | scene |
| `CharacterDefaults` | `scripts/player/character_defaults.gd` | thêm `CAMERA_DISTANCE_MIN = 4.0`, `CAMERA_DISTANCE_MAX = 8.0`, `CAMERA_DISTANCE_DEFAULT = 6.0` (`camera_distance`), `CAMERA_PITCH_MIN_DEG = -55.0`, `CAMERA_PITCH_MAX_DEG = -10.0` (CHARACTER_SYSTEM §3), `CAMERA_COLLISION_MARGIN = 0.2` (`camera_collision_margin` [Proposed]) | code |
| `CameraRig` | `scripts/player/camera_rig.gd` | bỏ `@export` `distance_min/max`, `pitch_min/max_deg` (đọc `CharacterDefaults`); `avatar: Node3D` (avatar cục bộ, do `PlayerController` gán); `avatar_hidden: bool`; `_avatar_bounds: AABB` (cục bộ theo avatar, tính lại khi avatar dựng lại); `_saved_shadow: Dictionary` (GeometryInstance3D → `cast_shadow` cũ); hàm thuần `camera_touches_avatar(camera_pos: Vector3, bounds_world: AABB, margin: float) -> bool`; tín hiệu `avatar_visibility_changed(hidden: bool)` | RAM |
| Luật lint | `tools/lib/physics_layer_rules.gd` | `LAYER_WORLD = 1`, `LAYER_CAMERA_BLOCK = 2`, `BOUNDS_NODE = "Bounds"`, mẫu tên shape biên `^(Boundary|Hedge)\w*Collision$`; `check_project(text)`, `check_player(text)`, `check_zone(path, text)` → danh sách vi phạm `file:dòng thông điệp` | — |
| Màn chụp | `tools/lib/screen_capture.gd` (TEST-ONLY) | `hub_edge_south`, `hub_edge_house` (vị trí/yaw nhân vật cố định trong code công cụ) | — |
| Bước chạy thật | `tools/lib/live_world_runner.gd` (TEST-ONLY) | `step_f148`: `_camera_check` ở spawn và mép nam, yêu cầu `get_hit_length` = `spring_length` | — |

## 2. Vòng đời / trạng thái

- **Khởi tạo** (`CameraRig._ready`): gán shape cầu, mask, `spring_length` mặc định; kẹp góc nghiêng hiện có vào khoảng.
- **Zoom/xoay** (`zoom`, `orbit`): kẹp theo `CharacterDefaults`; SpringArm tự rút ngắn khi hình học `camera_block` chắn, duỗi lại khi hết chắn (hành vi Godot, Câu hỏi mở F148-1).
- **Mỗi khung vật lý** (sau SpringArm):
  - `camera_touches_avatar(cam.global_position, avatar.global_transform * _avatar_bounds, CAMERA_COLLISION_MARGIN)`:
    - hiện → ẩn: nhớ `cast_shadow` của mọi `GeometryInstance3D` dưới avatar (trừ `BlobShadow`), đặt `SHADOWS_ONLY`, `avatar_hidden = true`, phát tín hiệu;
    - ẩn → hiện: trả giá trị đã nhớ, `avatar_hidden = false`, phát tín hiệu;
    - không đổi trạng thái → không làm gì (không cấp phát).
- **Avatar dựng lại** (đổi trang phục, `AvatarBuilder` xong): tính lại `_avatar_bounds`; nếu đang ẩn thì áp lại `SHADOWS_ONLY` cho mesh mới.
- **Rời zone / giải phóng Player**: không còn trạng thái lưu (RAM).
