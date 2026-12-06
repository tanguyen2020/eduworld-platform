# Tasks: F148 — Camera không chui vào nhân vật và tường: lớp va chạm `camera_block`

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md) · **Prerequisites**: F062, F068, F093, F094, F096 · ADR-0101, ADR-0103

Test của mỗi story viết trước phần code của story và phải FAIL trên code hiện tại (constitution điều IX); ghi kết quả FAIL đầu tiên vào báo cáo.

## Phase 1: Setup

- [x] T001 Worktree riêng, `npm ci --prefix scripts`, Godot `--import` hai lần; chạy `live_world.gd --steps=hub` trên stack local và ghi số đo hiện tại (độ dài SpringArm ở mép nam ≈ 0,36 m) làm bằng chứng "trước" (ảnh "trước" ở T017) — F148-AC-12
  - 2026-12-06: worktree, `npm ci --prefix scripts`, `--import` ×2 xong. Số đo "trước" ngoại tuyến (cùng code `origin/main`): `test_camera_block.gd` đỏ — mép nam Hub (0; 27,1) SpringArm 0,41 / 6,00 m (yaw 0°), 0,48 m (±30°), 429 vị trí sát tường biên ở 12 vùng co; ảnh "trước" `hub_edge_south` 0,73–0,76 / 6,00 m, `hub_edge_house` 0,41 / 4,00 m. **Còn mở**: lượt chạy thật `live_world.gd --steps=hub` trên stack (cần đăng nhập học sinh — lượt này không đăng nhập mật khẩu).

## Phase 2: Foundational (chặn mọi user story)

- [x] T002 [P] Test `tests/unit/player/test_character_defaults.gd`: `CAMERA_DISTANCE_MIN/MAX/DEFAULT` = `camera_distance` của CONFIG_DEFAULTS, `CAMERA_PITCH_MIN/MAX_DEG` = −55/−10 (CHARACTER_SYSTEM §3), `CAMERA_COLLISION_MARGIN` = `camera_collision_margin` — phải FAIL — F148-AC-10
- [x] T003 `scripts/player/character_defaults.gd`: thêm các hằng camera ở T002 (chú thích nguồn từng hằng) — F148-AC-10
- [x] T004 [P] Test `tests/unit/core/test_lint_physics_layers.gd` cho `tools/lib/physics_layer_rules.gd` với văn bản mẫu: `project.godot` thiếu/sai tên lớp; `SpringArm3D` mask mặc định/khác 2; `Bounds` có lớp 2; `StaticBody3D` không có lớp 2; shape `Boundary*`/`Hedge*Collision` ngoài `Bounds`; mẫu đúng → 0 vi phạm; và một ca chạy luật trên mọi scene zone thật — phải FAIL — F148-AC-04
- [x] T005 `tools/lib/physics_layer_rules.gd` + CLI `tools/lint_physics_layers.gd` (mẫu `lint_layers.gd`, `ToolFiles.report`, exit 1); `Makefile` `godot-lint` thêm `$(GODOT_HL) -s res://tools/lint_physics_layers.gd` sau `lint_layers.gd` — F148-AC-04

**Checkpoint**: lint chạy được và đỏ trên scene hiện tại (bằng chứng lỗi).

## Phase 3: User Story 1 — Tường biên vô hình không kéo camera vào người (P1) 🎯 MVP

### Tests cho User Story 1

- [x] T006 [P] [US1] `tests/scene/world/test_camera_block.gd` (nạp `Zone.tscn` thật + `Player.tscn`, `interactive = false`, chờ khung vật lý): với 12 vùng, nhân vật sát mỗi cạnh tường biên (Hub: z = 27,1 tại x = 0 lối mở và x = −15 đoạn hàng rào; các cạnh còn lại), yaw camera hướng ra ngoài ±30° → `get_hit_length` = `spring_length` ±1 cm; đẩy nhân vật vào tường bằng `move_and_slide` → không vượt mặt trong tường; góc giữa hai cạnh — phải FAIL — F148-AC-02, F148-AC-03
- [x] T007 [P] [US1] `tests/unit/player/test_camera_rig.gd`: `collision_mask` của `SpringArm3D` sau `_ready` = 2; body `Player` không có bit lớp 2 — phải FAIL — F148-AC-01, F148-AC-08

### Implementation cho User Story 1

- [x] T008 [US1] `project.godot` `[layer_names]` `3d_physics/layer_1="world"`, `3d_physics/layer_2="camera_block"`; `Player.tscn` `SpringArm3D` `collision_mask = 2` — F148-AC-01
- [x] T009 [US1] 12 scene zone: tạo `StaticBody3D` `Bounds` (`collision_layer = 1`) và chuyển mọi `Boundary*Collision`/`Hedge*Collision` sang đó, giữ transform/shape/thứ tự `sub_resource`; `Terrain`, `Static`, `Interactables/*/Board` đặt `collision_layer = 3`; phần sinh dưới marker `BEGIN F071 generated anchors` không đổi tay — F148-AC-02, F148-AC-05
- [x] T010 [US1] `tools/gen_greybox_zones.mjs` (scene mới: `Terrain`/`Static` `collision_layer = 3`, body `Bounds` rỗng) và `tools/gen_playground.mjs` (`Collision` `collision_layer = 3`); sinh lại `social_zone/Playground.tscn`; `--check` của cả hai sạch; `bake_navmesh.gd -- --area=social_zone --check` sạch (navmesh không đổi) — F148-AC-04, F148-AC-05
- [x] T011 [US1] Chạy lại T004, T006, T007 → xanh; `lint_physics_layers.gd` 0 vi phạm; `test_zone_lint.gd`, `test_main_hub_zone.gd`, `test_subject_zone_art.gd`, `test_zone_art_pass_4.gd`, `test_playground_walkable.gd` xanh — F148-AC-02…F148-AC-04

**Checkpoint**: mép nam Hub giữ đủ độ dài camera; lint xanh.

## Phase 4: User Story 2 — Không nhìn thấy bên trong nhân vật hay tường (P1)

### Tests cho User Story 2

- [x] T012 [P] [US2] `test_camera_block.gd` thêm: sát mặt bắc nhà `HouseSouthWest`, camera quay về nhà → SpringArm co và camera ở phía nhân vật của tường; quét yaw 0…360° bước 15° quanh góc nhà → `intersect_shape` cầu bán kính `CAMERA_COLLISION_MARGIN` − 1 cm tại camera, mask 2 → rỗng; chỗ trống có `RemotePlayer` đứng giữa → độ dài thực = đã chọn; sát nhà, zoom 4 m, góc −10° → avatar ẩn (mesh `SHADOWS_ONLY`, `BlobShadow` còn hiện), ra chỗ trống → hiện lại khung sau; không có request/lệnh nào qua `ApiClient`/`RealtimeClient` giả của test — phải FAIL — F148-AC-05…F148-AC-08
- [x] T013 [P] [US2] `test_camera_rig.gd` thêm: `camera_touches_avatar` (trong, ngoài, chạm đúng biên nới `margin`); đổi trạng thái chỉ khi khác (một tín hiệu mỗi lần), trả đúng `cast_shadow` cũ; avatar dựng lại khi đang ẩn → mesh mới cũng ẩn — phải FAIL — F148-AC-07

### Implementation cho User Story 2

- [x] T014 [US2] `scripts/player/camera_rig.gd`: shape `SphereShape3D` bán kính `CAMERA_COLLISION_MARGIN` cho `SpringArm3D` (`margin` = 0 để không cộng đôi), kiểm mỗi khung vật lý + ẩn/hiện avatar cục bộ (không cấp phát, không mạng); `PlayerController` gán `avatar` cho `CameraRig` và báo khi `AvatarBuilder` dựng lại — F148-AC-06, F148-AC-07; chạy lại T012, T013 → xanh

**Checkpoint**: hình học thật chắn camera, camera không vào tường, không thấy trong đầu nhân vật.

## Phase 5: User Story 3 — Zoom và góc nghiêng đúng tài liệu (P2)

- [x] T015 [P] [US3] `test_camera_rig.gd` thêm: zoom kẹp 4–8 m (nhiều bước vào/ra), `spring_length` mặc định 6; `orbit` kẹp góc −10°…−55°; góc ban đầu −20° nằm trong khoảng (F096-AC-07); không còn `@export` số khoảng cách/góc trong `camera_rig.gd` và không có `spring_length`/`margin` số riêng trong `Player.tscn` ngoài giá trị gán từ `CharacterDefaults` — phải FAIL — F148-AC-09, F148-AC-10
- [x] T016 [US3] `camera_rig.gd` đọc `CharacterDefaults`, bỏ `@export` `distance_min/max`, `pitch_min/max_deg`; `Player.tscn` bỏ số trùng; cập nhật `test_camera_rig.gd` hiện có (F096) dùng hằng mới; chạy lại T015 → xanh — F148-AC-09, F148-AC-10

## Phase 6: User Story 4 — Bằng chứng trên màn thật (P2)

- [x] T017 [US4] `tools/lib/screen_capture.gd` (TEST-ONLY), rồi chụp ảnh **trước** bằng công cụ mới trên scene/script của `origin/main` (worktree tạm, không commit scene cũ) cùng cỡ/khối như T018: màn `hub_edge_south` (nhân vật (0, 0, 26,8), quay về bắc, camera sau lưng hướng ra hồ) và `hub_edge_house` (sát mặt bắc nhà `HouseSouthWest`, camera xoay về nhà, zoom 4 m); `tools/lib/live_world_runner.gd` (TEST-ONLY): bước `f148` — `_camera_check` ở spawn và sau khi đưa nhân vật tới mép nam bằng điều khiển cục bộ, yêu cầu `get_hit_length` = `spring_length` — F148-AC-11, F148-AC-12
- [x] T018 [US4] Chụp ảnh sau theo [quickstart §2 bước 6](quickstart.md#2-kịch-bản-kiểm-tra) (844×390, 1280×720; `g1_3`, `g6_7`, `g8_9`), xem từng ảnh, sửa lỗi hoặc ghi Câu hỏi mở; chép ảnh trước/sau vào `specs/148-camera-block-layer/screenshots/`; chạy thật `live_world.gd --steps=hub,f148` trên stack local, ghi `LIVE_CHECK` + commit stack vào quickstart §4 — F148-AC-11, F148-AC-12
  - 2026-12-06: ảnh trước/sau 36 file trong `screenshots/` (844×390, 740×360, 1280×720 × `g1_3`/`g6_7`/`g8_9`), đã xem từng ảnh — xem quickstart §4. Lần chụp đầu `hub_edge_house` còn "đầy tóc" (hình bao 1,2 m thấp hơn gốc camera 1,4 m) → sửa: hình bao nới tới gốc camera (spec Clarifications), chụp lại sạch. **Còn mở**: chạy thật `live_world.gd --steps=hub,f148` trên stack local (bước `step_f148` đã có trong `live_world_runner.gd`).

## Phase 7: Polish & Cross-Cutting

- [x] T019 [P] Tài liệu sở hữu: [WORLD_RENDERING §2](../../docs/08-game-client/WORLD_RENDERING.md#2-cấu-trúc-scene-theo-zone) (cây node thêm `Bounds`; bảng lớp vật lý `world`/`camera_block` và quy tắc body nào thuộc lớp nào — [Proposed]; §10 thêm lint), [CHARACTER_SYSTEM §3](../../docs/01-game-design/CHARACTER_SYSTEM.md#3-camera-controller) (link bảng lớp; hàng "Va chạm" ghi dò hình cầu `camera_collision_margin`, tường biên không chắn camera, ẩn avatar cục bộ khi camera chạm hình bao — [Proposed]; §9 thêm test camera), [CONFIG_DEFAULTS](../../docs/00-overview/CONFIG_DEFAULTS.md) (`camera_pitch` −10…−55° nguồn CHARACTER_SYSTEM §3, `camera_collision_margin` 0,2 m [Proposed]), [GODOT_ARCHITECTURE §12](../../docs/08-game-client/GODOT_ARCHITECTURE.md#12-testing) (lint `lint_physics_layers.gd`), CODE_PLAN, TRACEABILITY_MATRIX (`build-rtm.mjs`), CHANGELOG — F148-AC-01…F148-AC-12
- [x] T020 Gate: `make godot-lint` (gdlint, `check_typed`, `lint_theme_overrides`, `lint_layers`, `lint_physics_layers`, `lint_signals`, `lint_art`, `bake_art --check`, `brand_assets --check`, `extract_pot --check`, `pseudo_locale --check`, `gen_fixtures --check`, `check_no_admin_ui`), `make godot-test` toàn bộ (F062, F068, F093, F094, F096, F140 xanh; ngân sách cảnh `test_zones_stay_in_the_scene_budget` giữ), `gen_greybox_zones.mjs --check`, `gen_playground.mjs --check`, `bake_navmesh.gd --check`, export Web + `check_web_export`, `check-features`, `check-cross-features`, `check-links`, `check-mermaid`, `build-rtm --check` — F148-AC-04, F148-AC-12
  - 2026-12-06: kết quả ở quickstart §4. Không chạy được trong lượt này: `gdlint` (không cài trên máy), export Web + `check_web_export` (không đổi asset/export; để CI).

## Dependencies & Execution Order

- Phase 1 (ảnh/số đo trước) → Phase 2 (giá trị + lint, chặn mọi story) → US1 (lớp, `Bounds`) → US2 (hình cầu, ẩn avatar; cần US1 để hình học thật có lớp 2) → US3 (có thể song song với US2 sau T003 — khác phần của `camera_rig.gd`, làm tuần tự nếu cùng người) → US4 → Polish.
- Ảnh "trước" (T017) chụp bằng công cụ mới trên scene/script của `origin/main`; có thể làm T017 ngay sau Phase 2 để có ảnh trước sớm.
- F140 In progress cùng sửa `Playground.tscn` qua `gen_playground.mjs`: rebase trước T010 nếu có thay đổi mới.

## Definition of Done

- Mọi F148-AC-* có test GdUnit4/lint pass hoặc bằng chứng ảnh/chạy thật (quickstart §4); ảnh trong `screenshots/`.
- Gate T020 xanh; không mock trong đường chạy thật (công cụ ảnh/chạy thật gắn nhãn TEST-ONLY — R17).
- Tài liệu sở hữu, CONFIG_DEFAULTS, RTM, CHANGELOG cập nhật trong cùng push; trạng thái F148 trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật.
| T001, T018 (chạy thật) | `live_world.gd --steps=hub,f148` trên stack local 2026-12-06 11:51 UTC (`hs.an.3a`, refresh token) | 7/7 `LIVE_CHECK ok`; mép nam Hub SpringArm 6,00/6,00 m (số đo "trước" ≈ 0,36 m lấy từ lỗi chạy thật 2026-12-06 và ảnh "trước" của T017 — 0,73–0,76 m); chi tiết [quickstart §4.1](quickstart.md#41-kết-quả-lượt-hiện-thực-2026-12-06) |
