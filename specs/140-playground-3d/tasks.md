# Tasks: F140 — Sân Chơi Bạn Bè 3D dựng bằng Blender trong Vườn Bạn Bè: model mô-đun CC0, bố cục đi lại được, ánh sáng bake

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó; fixture tự sinh gắn nhãn TEST DOUBLE (R17); mọi đường dẫn dưới `src/game/` trừ khi ghi khác. **Tải pack** (ADR-0107 mục 3–4): chỉ nguồn ở research.md, kiểm license trên trang + file license của gói, thư mục tạm mới ngoài repo, không mở `.blend` (Quaternius) hay script của pack, Blender `--factory-startup --disable-autoexec`. **Hai đợt**: job asset (T001–T018) sau phase asset của F138; tích hợp Godot (T019–T030) khi slot Godot rảnh.

## Phase 1: Setup

- [x] T001 [P] Mục tiêu Makefile `TARGET=playground` cho `godot-models-build`/`godot-models-previews` (dùng chung F138) — file: `Makefile` — Bằng chứng: `Makefile` `TARGET ?= characters`, `godot-models-build`/`godot-models-previews TARGET=playground` gọi `build_playground.py` / `render_previews.py -- --target=playground`.
- [x] T002 [P] Rà nội dung từng pack ứng viên (danh sách file, không mở `.blend`), chọn model, ghi kết quả research R4 — file: `specs/140-playground-3d/research.md` — Bằng chứng: [research R4](research.md#r4-kết-quả-lượt-tải) — 5 gói Kenney tải + rà (4 dùng), Quaternius MegaKit không tải được (itch "invalid key"), Ultimate Stylized Nature loại (lá alpha + normal map).

## Phase 2: Foundational (chặn mọi user story)

- [x] T003 Công thức `playground_recipe.json` (nguồn → model, màu → token, mô-đun hàng rào/lối đi, LOD, collision) và `playground_layout.json` (khu, hàng rào, cổng, lối đi, `seat`, vùng rải theo preset) — file: `src/game/tools/blender/playground_recipe.json`, `src/game/tools/blender/playground_layout.json` — Bằng chứng: `playground_recipe.json` (34 ô atlas token, 42 model: 24 first-party, 18 từ pack) và `playground_layout.json` (64 mảnh hàng rào/cổng, 15 nền/lối đi, 37 phần tử, 17 `seat`, 5 vùng rải theo preset).
- [x] T004 `budget_class` môi trường (`prop_small`, `prop_large`, `building`, `vegetation`, `terrain`) trong schema manifest + lint, ngưỡng đọc từ PERFORMANCE_BUDGET §8 — file: `src/game/tools/blender/schemas/model-manifest.schema.json`, `src/game/tools/blender/lint_models.mjs`, `src/game/tools/blender/budgets.mjs` — Bằng chứng: schema thêm `zone`, `module_length_m`, `collision`; `budgets.mjs` đọc `lod_required_above` (LOD1 prop lớn = 1k) + `zone_package_mb` (`build_size`); `lint_models.mjs` `lintEnvironment()` + tổng terrain/gói theo zone; `glb.mjs` bỏ nút `-col*` khỏi tam giác vẽ, `glbBounds()`, `collisionShapes()`.

**Checkpoint**: nền tảng sẵn sàng.

## Phase 3: User Story 2 — Model mô-đun tái sử dụng, nguồn CC0 có kiểm (Priority: P1)

### Tests cho User Story 2

- [x] T005 [P] [US2] `node --test` F140-AC-09 (bản ghi `packs` có trang, câu chữ license, file license), F140-AC-10, F140-AC-11: fixture môi trường vượt ngân sách theo `budget_class`, trục/pivot sai, thiếu LOD khi > 1k tam giác → exit 1; bộ hợp lệ → exit 0 (TC-UI-019) — file: `src/game/tools/blender/tests/lint_models.test.mjs` — phải FAIL trước khi code — Bằng chứng: 7 test môi trường mới trong `lint_models.test.mjs` FAIL trên lint HEAD (7/22 fail, chạy bản sao `git show HEAD:` của lint), PASS sau T004; fixture `makeEnvRoot()` (TEST DOUBLE).
- [x] T006 [P] [US2] `node --test` F140-AC-08: đoạn hàng rào/lối đi khớp lưới mô-đun ± 1 mm, pivot đầu đoạn, đủ biến thể (thẳng, góc, trụ, cổng; lối thẳng, cong, ngã ba) (TC-UI-020) — file: `src/game/tools/blender/tests/modules.test.mjs` — phải FAIL trước khi code — Bằng chứng: `modules.test.mjs` 4 test (biến thể đủ; thẳng/cổng đúng 2 m/4 m ± 1 mm; mặt cắt lối đi 1,6 m giống nhau ở mọi cửa, cong/ngã ba ra giữa cạnh bắc; hàng rào ≤ 1,0 m).

### Implementation cho User Story 2

- [x] T007 [US2] Agent tải pack CC0 đã chọn (T002), đọc license trên trang + file license, lưu văn bản license, ghi `packs` của manifest — file: `src/game/assets/models/licenses/`, `src/game/assets/models/model_manifest.json` — Bằng chứng: `packs` của `model_manifest.json` (4 gói: trang, câu chữ license, `License.txt`, sha256 zip, phiên bản, ngày), `src/game/assets/models/licenses/kenney-{nature-kit,platformer-kit,fantasy-town-kit,city-kit-suburban}.txt`; `LICENSES.md` thêm dòng.
- [x] T008 [US2] `build_playground.py`: nhập model pack (chỉ glTF/FBX/OBJ), chuẩn hóa §8.1, tô lại màu vào atlas zone từ token, LOD, collision `-col`/`-colonly`, xuất `.glb`, ghi bản ghi `files`; `--check` — file: `src/game/tools/blender/build_playground.py` — Bằng chứng: `build_playground.py` (atlas, nhập `.glb` qua `safe_import`, màu nguồn → ô atlas theo tên material hoặc lớp màu `colormap.png`, hàn + Catmull-Clark + decimate, LOD, `-colonly`, `seat_<i>`, `--check`); dựng 2 lần sha256 trùng (T016).
- [x] T009 [US2] Thiết bị chơi first-party (cầu trượt, xích đu, bập bênh, khung/nhà leo, vòng quay, hố cát), cổng vòm, nền cao su màu, biển hình: khối bo tròn/vát cạnh, vật liệu token, MIT — file: `src/game/tools/blender/build_playground.py` — Bằng chứng: `pg_equipment.py` + `pg_shapes.py` — cầu trượt, xích đu, bập bênh, khung leo vòm, vòng quay, hố cát, thú nhún ong/bọ rùa, ghế, bàn picnic có dù, biển hình, thùng rác, nền cao su (4 biến thể); thiết bị ≤ 2,5 m (`layout.test.mjs`).
- [x] T010 [US2] Hàng rào và lối đi mô-đun (thẳng, góc, trụ, cổng; lối thẳng, cong, ngã ba) — file: `src/game/tools/blender/build_playground.py` — Bằng chứng: `env_playground_fence_{straight,post,corner}_a`, `env_playground_gate_a` (2 mô-đun), `env_playground_path_{straight,curve,tee}_a`; `modules.test.mjs` pass.
- [x] T011 [US2] Cây bóng mát, bụi, hoa, đá, tiểu cảnh (từ pack, tô lại màu, LOD) — file: `src/game/tools/blender/build_playground.py` — Bằng chứng: `veg_tree_{oak,round,blossom}_a`, `veg_pine_{round,cone}_a`, `veg_bush_round_a`, `veg_fern_a`, `veg_flower_{red,yellow,blue,pink}_a`, `veg_mushroom_a`, `env_playground_{rock_round,rock_big,stepping_stone,stump}_a`; cây 1 862/686/≈200 tam giác.

## Phase 4: User Story 1 — Sân chơi đẹp, đi lại được, an toàn (Priority: P1) 🎯 MVP

### Tests cho User Story 1

- [x] T012 [P] [US1] Test bố cục thuần (Node) trên `playground_layout.json` + bbox GLB: khoảng trống ≥ `playground_min_clearance`, cổng ≥ 2 ×, không vật trong bán kính điểm neo/spawn, đủ khu của F140-AC-02, thiết bị ≤ 2,5 m (F140-AC-02, F140-AC-03, F140-AC-07) — file: `src/game/tools/blender/tests/layout.test.mjs` — phải FAIL trước khi code — Bằng chứng: `layout.test.mjs` 12 test — FAIL trước khi có bố cục (ENOENT `playground_layout.json`), lượt đầu 5 fail (khoảng trống trượt–hàng rào 1,38 m, cụm tây nam 1,17 m, hai ghế 1,14 m, điểm neo hạt giống 2,72 m, cầu trượt 2,504 m), PASS sau khi sửa.

### Implementation cho User Story 1

- [x] T013 [US1] Hoàn thiện bố cục (khu phía đông `social_zone`), ảnh toàn cảnh trong Blender từ công thức bố cục — file: `src/game/tools/blender/playground_layout.json`, `src/game/tools/blender/render_previews.py` — Bằng chứng: bố cục 14 × 20 m tại (15, 0, 10) của `social_zone`, cổng tây thẳng spawn; ảnh toàn cảnh `screenshots/pg_overview_iso.jpg`, `pg_topdown_clearance.jpg`.
- [x] T014 [US1] Rà nội dung an toàn (không chữ/logo/biểu tượng, không vật sắc), `review.agent_checked` — file: `src/game/assets/models/model_manifest.json` — Bằng chứng: agent xem mọi ảnh: không chữ/logo/cờ/biểu tượng thương hiệu (biển chỉ có hình hai bạn + trái tim), mọi khối bo tròn, không đầu nhọn; `review.agent_checked = true` cho bản ghi F140.

## Phase 5: User Story 3 — Ảnh xem trước (F140-AC-14)

- [x] T015 [US3] Contact sheet từng model + ảnh/MP4 toàn cảnh; agent xem và lặp chất lượng — file: `specs/140-playground-3d/screenshots/` — Bằng chứng: `screenshots/` — 4 contact sheet (thiết bị, đồ vật, thực vật, mô-đun), LOD, toàn cảnh, cổng vào, tầm mắt trẻ 1,2 m, hoàng hôn, bản đồ khoảng trống, `pg_flythrough.mp4`; render Cycles (EEVEE Next mất bóng nắng, research R4).
- [x] T016 Chạy `node --test src/game/tools/blender/tests/`, `lint_models.mjs`, dựng hai lần so sha256 — file: `src/game/tools/blender/tests/` — Bằng chứng (2026-11-29): `node --test src/game/tools/blender/tests/` 47/47 pass (lint_models 22 gồm 7 môi trường mới, assets F138 7, modules 4, layout 12, manifest 2); `lint_models.mjs` 67 file, 0 vi phạm; `build_playground.py --check` hai lượt liên tiếp 0 file lệch.
- [x] T017 Cập nhật tài liệu sở hữu nếu đổi chi tiết (WORLD_DESIGN §4.1, WORLD_RENDERING §7/§8.5), research R4, CHANGELOG — file: `docs/01-game-design/WORLD_DESIGN.md`, `CHANGELOG.md` — Bằng chứng: WORLD_DESIGN §4.1 (bố cục đã dựng), WORLD_RENDERING §8.5 (lint môi trường, xem trước, hàng "Sân chơi (F140)"), PERFORMANCE_BUDGET §8 (số đo), research R4, spec Clarifications, CHANGELOG.
- [ ] T018 Owner duyệt ảnh xem trước (F140-2); ghi `review.owner_approved` — file: `src/game/assets/models/model_manifest.json` — ảnh đã nộp trong `screenshots/` (2026-11-29), chờ owner duyệt; `review.owner_approved` vẫn `false`

## Phase 6: Tích hợp Godot — User Story 1, 3, 4

### Tests

- [x] T019 [P] [US1] GdUnit4 F140-AC-01, F140-AC-03, F140-AC-04, F140-AC-05, F140-AC-06: navmesh lưới 1 m tới được từ cổng, bot 10 phút, 40 nhân vật, `seat` cục bộ, collision không chắn điểm neo (TC-WLD-007) — file: `src/game/tests/scene/world/test_playground_walkable.gd` — phải FAIL trước khi code — Bằng chứng (2026-12-03): 8 test (điểm neo F071 giữ nguyên, đủ phần tử bố cục, navmesh phủ 237/280 ô 1 m của sân và mọi ô tới được từ cổng, 202 bé bán kính 0,4 m đứng vừa ≥ 40, va chạm đơn giản hóa + hoa không va chạm, 17 `seat` cục bộ và avatar ngồi, mảnh lặp là MultiMesh có LOD, kit chưa duyệt → dự phòng F094); lượt đỏ trước code 21 case / 3 lỗi / 5 fail, sau code 8/8 pass. **Chưa làm:** bot đi ngẫu nhiên 10 phút + tap-to-move (để T029 / thiết bị lab)
- [x] T020 [P] [US3] Parity Mobile/Compatibility `social_zone` có sân chơi (F140-AC-12, TC-UI-007) — file: `src/game/tests/scene/art/test_renderer_parity_social.gd` — phải FAIL trước khi code — Bằng chứng: 5 test (shader atlas chỉ dùng tính năng chung, preset dùng chung atlas, `.glb.import` gán material ngoài + UV2, đúng một mặt trời + sương nhẹ, ảnh Mobile vs Compatibility SSIM **0,903** ≥ 0,9 — `screenshots/pg_parity-ingame-{mobile,compatibility}.png`); đỏ trước code, 5/5 pass
- [x] T021 [P] [US4] Benchmark `social_zone` (F140-AC-13, F140-AC-15, TC-PERF-028) — file: `src/game/tests/perf/ZoneBenchmark.tscn` — phải FAIL trước khi code — Bằng chứng: proxy tĩnh `social_zone` (CI `test_zone_benchmark.gd`) 88–92 draw call / 116,6k–120,3k tam giác ≤ `scene_budget_zone` 90 / 120k + 5 %; renderer (máy dev, preset Trung bình, max / trung vị): Mobile 190k / 80 (153k / 61), Compatibility 115k / 74 (103k / 57); thêm 40 avatar F068: Mobile 321k / 205, Compatibility 169k / 185 — PERFORMANCE_BUDGET §8. Primitive Mobile vượt 120k do pass bóng nắng (còn mở, đo thiết bị lab ở T029)
- [x] T022 [P] [US4] Size-check gói `social_zone` (F140-AC-16) — file: `scripts/godot/check-build-size.test.mjs` — phải FAIL trước khi code — Bằng chứng: `check-build-size.mjs` thêm hàng "zone social_zone playground" (kind bundle, file `social_zone` của manifest trong `index.pck`); test F140-AC-16 đỏ trước code, `node --test scripts/godot/tests/` 58/58 pass; export Web thật: gói sân chơi **1,53 MB** Brotli ≤ 40 MB, tải đầu Web **34,70 MB** ≤ 40 MB

### Implementation

- [x] T023 [US1] Import `.glb` (material atlas zone, nén texture, LOD, "Static Lightmaps"), đặt model theo `playground_layout.json` vào `social_zone/Zone.tscn` phía trên marker F071; bỏ góc sân chơi cũ khỏi scene (công thức F094 giữ làm dự phòng) — file: `src/game/scenes/world/zones/social_zone/Zone.tscn`, `src/game/tools/art/zone_social_art.gd` — Bằng chứng: 42 `.glb.import` gán `mat_env_playground_a.tres` (bản flat cho mặt sân/vật nhỏ/LOD1+), atlas nén VRAM + mipmap; `tools/gen_playground.mjs` sinh `Playground.tscn` (`--check` trong cổng, 4 test node); `PlaygroundFallback` giữ góc F094; `zone_social_art.gd` bỏ góc F094 khỏi `LAYOUT`/`BLOCKED` (vùng x 3,6…24,4, z −3,5…23,5), `bake_art.gd` bake lại
- [x] T024 [US1] Navmesh bake, collision, điểm `seat` (`interactable.gd` kind `seat`) — file: `src/game/scenes/world/zones/social_zone/Zone.tscn` — Bằng chứng: `navmesh_social_zone.res` 401 polygon (`tools/world/bake_navmesh.gd`, bỏ đảo không nối spawn, `--check` sạch); va chạm lồi từ `-colonly`; 17 `seat` Interactable (prompt `ui.world.action.sit`), `PlayerController.sit_at`/`stand_up`
- [x] T025 [US3] `LightmapGI` bake (`lightmap_texel_size`), mặt trời realtime cho bóng nhân vật, sương token `env.*` — file: `src/game/scenes/world/zones/social_zone/Zone.tscn` — Bằng chứng: `LightmapGI` + `ZoneLightmap` (ambient token, 2 bounce, 2048) bake trong editor → `Zone.lmbake` + `Zone.exr`; một `DirectionalLight3D` thời gian thực, sương token `env.hub.*`
- [x] T026 [US3] MultiMesh cây/hoa theo preset, `visibility_range_end` — file: `src/game/scenes/world/zones/social_zone/Zone.tscn` — Bằng chứng: 32 `PlaygroundMultiMesh` (hàng rào, cây, bụi, hoa, ghế, đèn, ô lối đi), LOD theo `env_lod_distances` 10 / 25 m [Proposed]; hoa/bụi nhóm `decor` theo `decor_density` 25/60/100 %
- [x] T027 [US1] `gen_greybox_zones.mjs --check`, `zone_lint.gd`, `bake_art.gd --check` sạch — file: `src/game/tools/` — Bằng chứng: `gen_greybox_zones.mjs --check` (12 zone), `zone_lint.gd`, `bake_art.gd --check`, `bake_navmesh.gd --check`, `gen_playground.mjs --check` đều exit 0

## Phase 7: Polish & Cross-Cutting

- [x] T028 [P] Ảnh trong game trước/sau trên hai renderer 1280×720 và 844×390 — file: `specs/140-playground-3d/screenshots/` — Bằng chứng: `screenshots/pg_{overview,gate,child_eye}-ingame-web-{1280x720,844x390,740x360}-vi.jpg`, `pg_*-ingame-mobile-1280x720-vi.jpg`, trước F140 `pg_overview-ingame-before-f094-{mobile,web}-1280x720.jpg`, parity `pg_parity-ingame-*.png`; agent đã xem từng ảnh (lượt 1–2 sai hướng xoay, đã sửa thứ tự hàng/cột của `Transform3D`)
- [ ] T029 Chạy `make godot-test`, `make godot-export-check`, quickstart §2 với backend thật; thiết bị lab — file: `specs/140-playground-3d/quickstart.md`
- [ ] T030 Cập nhật dòng F140 trong CODE_PLAN, bằng chứng vào tasks.md; owner duyệt ảnh trong game (SC-004) — file: `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`, `specs/140-playground-3d/tasks.md` — dòng CODE_PLAN cập nhật 2026-12-03 (tích hợp Godot xong; còn owner duyệt T018 + ảnh trong game SC-004, đo thiết bị lab T029)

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
