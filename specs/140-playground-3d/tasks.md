# Tasks: F140 — Sân Chơi Bạn Bè 3D dựng bằng Blender trong Vườn Bạn Bè: model mô-đun CC0, bố cục đi lại được, ánh sáng bake

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó; fixture tự sinh gắn nhãn TEST DOUBLE (R17); mọi đường dẫn dưới `src/game/` trừ khi ghi khác. **Tải pack** (ADR-0107 mục 3–4): chỉ nguồn ở research.md, kiểm license trên trang + file license của gói, thư mục tạm mới ngoài repo, không mở `.blend` (Quaternius) hay script của pack, Blender `--factory-startup --disable-autoexec`. **Hai đợt**: job asset (T001–T018) sau phase asset của F138; tích hợp Godot (T019–T030) khi slot Godot rảnh.

## Phase 1: Setup

- [ ] T001 [P] Mục tiêu Makefile `TARGET=playground` cho `godot-models-build`/`godot-models-previews` (dùng chung F138) — file: `Makefile`
- [ ] T002 [P] Rà nội dung từng pack ứng viên (danh sách file, không mở `.blend`), chọn model, ghi kết quả research R4 — file: `specs/140-playground-3d/research.md`

## Phase 2: Foundational (chặn mọi user story)

- [ ] T003 Công thức `playground_recipe.json` (nguồn → model, màu → token, mô-đun hàng rào/lối đi, LOD, collision) và `playground_layout.json` (khu, hàng rào, cổng, lối đi, `seat`, vùng rải theo preset) — file: `src/game/tools/blender/playground_recipe.json`, `src/game/tools/blender/playground_layout.json`
- [ ] T004 `budget_class` môi trường (`prop_small`, `prop_large`, `building`, `vegetation`, `terrain`) trong schema manifest + lint, ngưỡng đọc từ PERFORMANCE_BUDGET §8 — file: `src/game/tools/blender/schemas/model-manifest.schema.json`, `src/game/tools/blender/lint_models.mjs`, `src/game/tools/blender/budgets.mjs`

**Checkpoint**: nền tảng sẵn sàng.

## Phase 3: User Story 2 — Model mô-đun tái sử dụng, nguồn CC0 có kiểm (Priority: P1)

### Tests cho User Story 2

- [ ] T005 [P] [US2] `node --test` F140-AC-09 (bản ghi `packs` có trang, câu chữ license, file license), F140-AC-10, F140-AC-11: fixture môi trường vượt ngân sách theo `budget_class`, trục/pivot sai, thiếu LOD khi > 1k tam giác → exit 1; bộ hợp lệ → exit 0 (TC-UI-019) — file: `src/game/tools/blender/tests/lint_models.test.mjs` — phải FAIL trước khi code
- [ ] T006 [P] [US2] `node --test` F140-AC-08: đoạn hàng rào/lối đi khớp lưới mô-đun ± 1 mm, pivot đầu đoạn, đủ biến thể (thẳng, góc, trụ, cổng; lối thẳng, cong, ngã ba) (TC-UI-020) — file: `src/game/tools/blender/tests/modules.test.mjs` — phải FAIL trước khi code

### Implementation cho User Story 2

- [ ] T007 [US2] Agent tải pack CC0 đã chọn (T002), đọc license trên trang + file license, lưu văn bản license, ghi `packs` của manifest — file: `src/game/assets/models/licenses/`, `src/game/assets/models/model_manifest.json`
- [ ] T008 [US2] `build_playground.py`: nhập model pack (chỉ glTF/FBX/OBJ), chuẩn hóa §8.1, tô lại màu vào atlas zone từ token, LOD, collision `-col`/`-colonly`, xuất `.glb`, ghi bản ghi `files`; `--check` — file: `src/game/tools/blender/build_playground.py`
- [ ] T009 [US2] Thiết bị chơi first-party (cầu trượt, xích đu, bập bênh, khung/nhà leo, vòng quay, hố cát), cổng vòm, nền cao su màu, biển hình: khối bo tròn/vát cạnh, vật liệu token, MIT — file: `src/game/tools/blender/build_playground.py`
- [ ] T010 [US2] Hàng rào và lối đi mô-đun (thẳng, góc, trụ, cổng; lối thẳng, cong, ngã ba) — file: `src/game/tools/blender/build_playground.py`
- [ ] T011 [US2] Cây bóng mát, bụi, hoa, đá, tiểu cảnh (từ pack, tô lại màu, LOD) — file: `src/game/tools/blender/build_playground.py`

## Phase 4: User Story 1 — Sân chơi đẹp, đi lại được, an toàn (Priority: P1) 🎯 MVP

### Tests cho User Story 1

- [ ] T012 [P] [US1] Test bố cục thuần (Node) trên `playground_layout.json` + bbox GLB: khoảng trống ≥ `playground_min_clearance`, cổng ≥ 2 ×, không vật trong bán kính điểm neo/spawn, đủ khu của F140-AC-02, thiết bị ≤ 2,5 m (F140-AC-02, F140-AC-03, F140-AC-07) — file: `src/game/tools/blender/tests/layout.test.mjs` — phải FAIL trước khi code

### Implementation cho User Story 1

- [ ] T013 [US1] Hoàn thiện bố cục (khu phía đông `social_zone`), ảnh toàn cảnh trong Blender từ công thức bố cục — file: `src/game/tools/blender/playground_layout.json`, `src/game/tools/blender/render_previews.py`
- [ ] T014 [US1] Rà nội dung an toàn (không chữ/logo/biểu tượng, không vật sắc), `review.agent_checked` — file: `src/game/assets/models/model_manifest.json`

## Phase 5: User Story 3 — Ảnh xem trước (F140-AC-14)

- [ ] T015 [US3] Contact sheet từng model + ảnh/MP4 toàn cảnh; agent xem và lặp chất lượng — file: `specs/140-playground-3d/screenshots/`
- [ ] T016 Chạy `node --test src/game/tools/blender/tests/`, `lint_models.mjs`, dựng hai lần so sha256 — file: `src/game/tools/blender/tests/`
- [ ] T017 Cập nhật tài liệu sở hữu nếu đổi chi tiết (WORLD_DESIGN §4.1, WORLD_RENDERING §7/§8.5), research R4, CHANGELOG — file: `docs/01-game-design/WORLD_DESIGN.md`, `CHANGELOG.md`
- [ ] T018 Owner duyệt ảnh xem trước (F140-2); ghi `review.owner_approved` — file: `src/game/assets/models/model_manifest.json`

## Phase 6: Tích hợp Godot — User Story 1, 3, 4

### Tests

- [ ] T019 [P] [US1] GdUnit4 F140-AC-01, F140-AC-03, F140-AC-04, F140-AC-05, F140-AC-06: navmesh lưới 1 m tới được từ cổng, bot 10 phút, 40 nhân vật, `seat` cục bộ, collision không chắn điểm neo (TC-WLD-007) — file: `src/game/tests/scene/world/test_playground_walkable.gd` — phải FAIL trước khi code
- [ ] T020 [P] [US3] Parity Mobile/Compatibility `social_zone` có sân chơi (F140-AC-12, TC-UI-007) — file: `src/game/tests/scene/art/test_renderer_parity_social.gd` — phải FAIL trước khi code
- [ ] T021 [P] [US4] Benchmark `social_zone` (F140-AC-13, F140-AC-15, TC-PERF-028) — file: `src/game/tests/perf/ZoneBenchmark.tscn` — phải FAIL trước khi code
- [ ] T022 [P] [US4] Size-check gói `social_zone` (F140-AC-16) — file: `scripts/godot/check-build-size.test.mjs` — phải FAIL trước khi code

### Implementation

- [ ] T023 [US1] Import `.glb` (material atlas zone, nén texture, LOD, "Static Lightmaps"), đặt model theo `playground_layout.json` vào `social_zone/Zone.tscn` phía trên marker F071; bỏ góc sân chơi cũ khỏi scene (công thức F094 giữ làm dự phòng) — file: `src/game/scenes/world/zones/social_zone/Zone.tscn`, `src/game/tools/art/zone_social_art.gd`
- [ ] T024 [US1] Navmesh bake, collision, điểm `seat` (`interactable.gd` kind `seat`) — file: `src/game/scenes/world/zones/social_zone/Zone.tscn`
- [ ] T025 [US3] `LightmapGI` bake (`lightmap_texel_size`), mặt trời realtime cho bóng nhân vật, sương token `env.*` — file: `src/game/scenes/world/zones/social_zone/Zone.tscn`
- [ ] T026 [US3] MultiMesh cây/hoa theo preset, `visibility_range_end` — file: `src/game/scenes/world/zones/social_zone/Zone.tscn`
- [ ] T027 [US1] `gen_greybox_zones.mjs --check`, `zone_lint.gd`, `bake_art.gd --check` sạch — file: `src/game/tools/`

## Phase 7: Polish & Cross-Cutting

- [ ] T028 [P] Ảnh trong game trước/sau trên hai renderer 1280×720 và 844×390 — file: `specs/140-playground-3d/screenshots/`
- [ ] T029 Chạy `make godot-test`, `make godot-export-check`, quickstart §2 với backend thật; thiết bị lab — file: `specs/140-playground-3d/quickstart.md`
- [ ] T030 Cập nhật dòng F140 trong CODE_PLAN, bằng chứng vào tasks.md; owner duyệt ảnh trong game (SC-004) — file: `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`, `specs/140-playground-3d/tasks.md`

## Dependencies & Execution Order

- F138 phase asset (pipeline, manifest, lint) có trước; F094, F071, F133 đã có.
- Setup (T001–T002) → Foundational (T003–T004) → US2 (T005–T011) → US1 (T012–T014) → ảnh xem trước + cổng asset (T015–T018) → tích hợp Godot (T019–T027) → Polish (T028–T030).
- Trong mỗi story: test (FAIL) → code → test pass.

## Definition of Done

- [ ] Mọi tiêu chí F140-AC-01…F140-AC-16 có test pass (bảng AC → test ở plan.md) và ghi mã test/TC
- [ ] `node --test src/game/tools/blender/tests/`, `lint_models.mjs`, `make godot-test`, `make godot-export-check` xanh; ngân sách vùng và gói vùng đạt
- [ ] Mọi file asset nhập có bản ghi manifest CC0-1.0/MIT với sha256 khớp; owner đã duyệt ảnh (SC-004)
- [ ] Constitution Check trong plan.md vẫn đạt; không mock trong đường chạy thật (R17); kịch bản quickstart §2 chạy với backend thật
- [ ] Tài liệu sở hữu, CHANGELOG cập nhật; trạng thái feature trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật
