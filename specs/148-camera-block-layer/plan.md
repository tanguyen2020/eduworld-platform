# Implementation Plan: F148 — Camera không chui vào nhân vật và tường: lớp va chạm `camera_block`

**Branch**: `148-camera-block-layer` · **Date**: 2026-12-06 · **Spec**: [spec.md](spec.md)

## Summary

Chỉ phía client Godot, theo [CHARACTER_SYSTEM §3](../../docs/01-game-design/CHARACTER_SYSTEM.md#3-camera-controller):

- **Lớp vật lý (US1, US2)**: `project.godot` `[layer_names] 3d_physics/layer_1="world"`, `3d_physics/layer_2="camera_block"`. Mọi `StaticBody3D` hình học thật của 12 scene zone (`Terrain`, `Static`, `Interactables/*/Board`, `social_zone/Playground.tscn` `Collision`) đặt `collision_layer = 3` (world + camera_block). Hình va chạm tường biên (`Boundary*Collision`; Hub `Hedge*Collision`) chuyển từ body `Static` sang body mới `Bounds` (`collision_layer = 1`), giữ nguyên transform/shape nên di chuyển và navmesh không đổi. `SpringArm3D` của `Player.tscn`: `collision_mask = 2`, `shape` = `SphereShape3D` bán kính `CharacterDefaults.CAMERA_COLLISION_MARGIN`. `CharacterBody3D` người chơi giữ lớp/mask 1 (không thuộc lớp 2) nên `Area3D` vật tương tác vẫn thấy người chơi.
- **Camera (US2, US3)**: `CameraRig` đọc `CAMERA_DISTANCE_MIN/MAX/DEFAULT`, `CAMERA_PITCH_MIN/MAX_DEG`, `CAMERA_COLLISION_MARGIN` từ `CharacterDefaults` (bỏ `@export` số riêng), gán `spring_length` mặc định và shape lúc `_ready`. Mỗi khung (`_physics_process` sau SpringArm), `CameraRig` tính vị trí camera và so với AABB hiển thị của avatar cục bộ nới `CAMERA_COLLISION_MARGIN` (tính lại chỉ khi avatar dựng lại — tín hiệu của `AvatarBuilder`); chạm → mọi `GeometryInstance3D` của avatar (trừ `BlobShadow`) chuyển `cast_shadow = SHADOWS_ONLY`, hết chạm → trả giá trị đã nhớ. Không cấp phát mỗi khung; không gửi gì qua mạng.
- **Lint (US1)**: `tools/lint_physics_layers.gd` (CLI, mẫu `lint_layers.gd`) + `tools/lib/physics_layer_rules.gd` (đọc văn bản `project.godot`, `Player.tscn`, mọi `scenes/world/zones/**/*.tscn`), thêm vào `make godot-lint` ngay sau `lint_layers.gd` (job CI `godot.yml` chạy `make godot-lint`). Generator: `gen_greybox_zones.mjs` sinh `collision_layer = 3` cho `Terrain`/`Static` và body `Bounds` rỗng trong scene mới; `gen_playground.mjs` sinh `collision_layer = 3` cho `Collision`; chạy lại, `--check` sạch.
- **Bằng chứng (US4)**: `tools/lib/screen_capture.gd` thêm màn `hub_edge_south` (nhân vật ở (0, 0, 26,8), quay về bắc, camera sau lưng hướng ra hồ) và `hub_edge_house` (nhân vật sát mặt bắc nhà `HouseSouthWest`, camera xoay ra sau vào tường); `tools/lib/live_world_runner.gd` thêm bước `f148` (dịch nhân vật tới mép nam bằng `PlayerController` cục bộ, `_camera_check` yêu cầu độ dài thực = độ dài đã chọn). Cả hai là công cụ TEST-ONLY.

## Technical Context

| Mục | Giá trị |
|---|---|
| Language/Version | GDScript (Godot 4.7.2, static typing); Node 20 (generator `.mjs`) |
| Primary Dependencies | GdUnit4 |
| Storage | Không |
| Testing | GdUnit4 headless (unit, scene nạp vùng thật); lint CLI headless; capture có renderer (Compatibility); chạy thật `live_world.gd` với stack local |
| Target Platform | Web (Compatibility/WebGL 2), Android, iOS (ADR-0101) |
| Project Type | game client |
| Performance Goals | Không thêm draw call/tam giác (Hub benchmark `test_zones_stay_in_the_scene_budget` giữ xanh); kiểm mỗi khung = một phép so AABB, không cấp phát — [PERFORMANCE_BUDGET §7](../../docs/08-game-client/PERFORMANCE_BUDGET.md) |
| Constraints | AGENTS R1, R17, R18, R33, R34 · ADR-0101, ADR-0103 |
| Scale/Scope | 1 cấu hình project, 1 scene nhân vật, 1 script camera, 1 file giá trị, 12 scene zone + 1 scene sân chơi, 2 generator, 1 lint, 2 công cụ ảnh/chạy thật, ~4 file test |

## Constitution Check

*GATE: phải đạt trước Phase 0 và kiểm lại sau Phase 1.* Câu hỏi gate ở [constitution](../../.specify/memory/constitution.md).

| Điều | Kết quả | Ghi chú |
|---|---|---|
| I Spec trước, code sau | ✅ | spec.md Ready, không contract mới; không chạm nội dung deferred |
| II Ranh giới module, Clean Architecture + CQRS | ✅ | Chỉ client; không backend, không module |
| III Cô lập tenant, an toàn dữ liệu | ✅ | Không dữ liệu, không storage mới |
| IV Server-authoritative | ✅ | Camera/ẩn avatar là hiển thị cục bộ; vị trí người chơi vẫn do `remote_player_sync.gd` gửi như cũ, server kiểm biên (ADR-0011) |
| V Xác thực, phân quyền | ✅ | Không endpoint mới |
| VI An toàn trẻ em | ✅ | Không chat/PII; giảm trải nghiệm gây khó chịu (camera trong đầu nhân vật); ẩn avatar chỉ trên màn hình của chính học sinh |
| VII Một nguồn sự thật, cấu hình | ✅ | Giá trị camera một nguồn `CharacterDefaults` ↔ CONFIG_DEFAULTS (test); bảng lớp ở `WORLD_RENDERING` §2, quy tắc camera ở `CHARACTER_SYSTEM` §3; `camera_collision_margin` dùng số đã có, đăng ký [Proposed] |
| VIII UI tách logic, token | ✅ | Logic trong `CameraRig` (gameplay script, `scripts/player/`), không trong UI; không màu/cỡ mới |
| IX Test có bằng chứng | ✅ | Mỗi F148-AC có test viết trước (tasks.md) hoặc bằng chứng ảnh/chạy thật (quickstart §4) |

## Project Structure

### Documentation (feature này)

```text
specs/148-camera-block-layer/
├── spec.md
├── plan.md              # file này
├── data-model.md
├── quickstart.md
├── contracts/README.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository)

```text
src/game/project.godot                                   # [layer_names] 3d_physics/layer_1, layer_2
src/game/scenes/character/Player.tscn                    # SpringArm3D collision_mask = 2, shape cầu
src/game/scripts/player/{camera_rig.gd,character_defaults.gd}
src/game/scenes/world/zones/<12 vùng>/Zone.tscn          # Bounds (layer 1) + collision_layer = 3 cho body thật
src/game/scenes/world/zones/social_zone/Playground.tscn  # sinh lại từ gen_playground.mjs
src/game/tools/{gen_greybox_zones.mjs,gen_playground.mjs}
src/game/tools/{lint_physics_layers.gd,lib/physics_layer_rules.gd}
src/game/tools/lib/{screen_capture.gd,live_world_runner.gd}   # TEST-ONLY
src/game/tests/unit/player/{test_camera_rig.gd,test_character_defaults.gd}
src/game/tests/unit/core/test_lint_physics_layers.gd
src/game/tests/scene/world/test_camera_block.gd
Makefile (godot-lint: thêm lint_physics_layers.gd; CI godot.yml gọi make godot-lint)
```

**Structure Decision**: Giữ lớp 1 cho mọi va chạm di chuyển hiện có (không đụng mask của `CharacterBody3D`, `Area3D`, tia tap-to-move, bóng tròn) và chỉ **thêm** lớp 2 cho hình học thật — thay đổi nhỏ nhất để SpringArm phân biệt được tường vô hình mà không đổi hành vi đi lại hay tương tác.

## Phase 0: Research

Không cần `research.md` riêng; các quyết định và căn cứ:

- **Nguyên nhân**: `Player.tscn` không đặt `collision_mask` cho `SpringArm3D` (mặc định lớp 1); tường biên Hub `HedgeSouthCollision` (z = 28, dày 1 m → mặt trong z = 27,5, cao 0–2 m) trong cùng body `Static` với công trình. Người chơi đứng z ≈ 27,15 (bán kính capsule 0,35), tia SpringArm từ gốc 1,4 m dốc lên 20° gặp tường ở ≈ 0,35 m ngang, y ≈ 1,53 m < 2 m → co còn ≈ 0,36 m, khớp số đo chạy thật. Lối mở phía nam (x −3,6…3,6) không có mesh hàng rào nhưng có tường va chạm.
- **Tường biên ở mọi vùng**: `ZoneKit.boundary` (11 vùng) và `hub_art._hedges` vẽ hàng rào cao 1,1 m; va chạm cao 2 m. Gốc camera 1,4 m và góc nghiêng âm → camera luôn trên 1,4 m → hàng rào nhìn thấy không bao giờ ở giữa gốc và camera. Vì vậy coi cả tường biên là vô hình đối với camera mà không thấy camera xuyên hàng rào.
- **Lớp thuộc body**: Godot gán `collision_layer` cho `CollisionObject3D`, không cho `CollisionShape3D` → cần body `Bounds` riêng. Navmesh `social_zone` bake từ va chạm (`bake_navmesh.gd`, mask mặc định mọi lớp) nên vẫn thấy tường biên; `bake_navmesh.gd --check` phải sạch.
- **Hình cầu thay tia**: tia + `margin` chỉ giữ khoảng cách dọc theo tia; ở góc xoay sát mép tường, tâm camera có thể cách bề mặt < `near`. `SpringArm3D.shape` = cầu bán kính 0,2 m (= `margin` hiện có) giữ khoảng cách theo mọi phương. `margin` của SpringArm đặt 0 khi dùng shape để không cộng đôi (kiểm bằng F148-AC-06).
- **Ẩn thay mờ**: vật trong suốt trên Compatibility/Mobile cần pass alpha + sắp thứ tự, xung đột viền mực (shader cel, ADR-0103) và tốn trên máy tầm trung; `cast_shadow = SHADOWS_ONLY` giữ bóng nắng (thân bóng `ShadowBody` ở Thấp/Trung bình đã là mesh riêng, giữ nguyên) mà không vẽ mesh. Ngưỡng = AABB hiển thị của avatar (gộp mesh của `AvatarBuilder`) nới `camera_collision_margin` — hình học, không thêm tham số.
- **Không đổi tia khác**: `tap_to_move.gd` và `blob_shadow.gd` dùng mask mặc định (mọi lớp) — không đổi; đổi chúng là ngoài phạm vi.
- **`lint_layers.gd`** đã có nghĩa "tầng kiến trúc" (R1, G-4) → lint mới đặt tên `lint_physics_layers.gd` để không nhầm.

## Phase 1: Design & Contracts

- **Data model** → [data-model.md](data-model.md) (không backend; chỉ cấu hình/scene/trạng thái RAM client)
- **Contracts** → [contracts/README.md](contracts/README.md) (không có)
- **Quickstart** → [quickstart.md](quickstart.md)

### Module và tầng

| Tầng | Thành phần | Ghi chú |
|---|---|---|
| domain | — | Không backend |
| application | — | Không backend |
| infrastructure | — | Không backend |
| presentation (client) | `CameraRig` (gameplay), `Player.tscn`, scene zone, `CharacterDefaults` | Không UI mới, không chuỗi dịch mới |

### Tích hợp và phụ thuộc

- Feature phụ thuộc: F062 (camera rig, Hub), F068 (Hub art pass 2, tường biên Hub), F093/F094 (tường biên 11 vùng còn lại qua `zone_kit.gd`), F096 (góc ban đầu −20°). F140 (In progress) cùng sửa `Playground.tscn` qua generator — rebase nếu chồng.
- Facade/event: không có.

### Bảo mật, tenant, idempotency, audit

- Không áp dụng (không request mới). Trạng thái ẩn avatar không rời client.

### Quan sát

- Không metric mới. `live_world_runner.gd` in `LIVE_CHECK` (spawn, mép nam: độ dài đã chọn/thực, vật chắn nếu có) làm bằng chứng.

## Complexity Tracking

> Không có ⚠️ trong Constitution Check.

| Vi phạm | Vì sao cần | Phương án đơn giản hơn bị loại vì |
|---|---|---|
| — | — | — |
