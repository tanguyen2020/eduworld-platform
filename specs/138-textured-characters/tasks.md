# Tasks: F138 — Nhân vật model có texture dựng bằng Blender từ pack CC0: slot tùy biến, rig `kid_base`, atlas, LOD, bộ clip đầy đủ

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó; fixture GLB/PNG tự sinh gắn nhãn TEST DOUBLE (R17); mọi đường dẫn dưới `src/game/` trừ khi ghi khác. **Tải pack** (ADR-0107 mục 3–4): agent được tải, chỉ từ nguồn ở research.md, kiểm license trên trang + file license của gói, thư mục tạm mới ngoài repo, không mở `.blend`/script của pack, Blender `--factory-startup --disable-autoexec`; owner duyệt ảnh trước Done (T043). **Hai đợt**: phase asset (T001–T024, T040–T042) làm trước; tích hợp Godot (T025–T039) là job sau khi slot Godot rảnh.

## Phase 1: Setup

- [ ] T001 [P] Thư mục công cụ `tools/blender/` (README ngắn trong docstring script, SPDX MIT), thư viện chung `lib/eduworld_blender.py`: nhập file model an toàn (chỉ `.glb/.gltf/.fbx/.obj`, từ chối `.blend`), đọc token màu từ `design/game-tokens/` + `design/shared-tokens/`, xuất glTF chuẩn §8.1 — file: `src/game/tools/blender/lib/eduworld_blender.py`
- [ ] T002 [P] Loại `tools/blender/` khỏi mọi preset export và khỏi quét của Godot (`.gdignore`) — file: `src/game/tools/blender/.gdignore`, `src/game/export_presets.cfg`
- [ ] T003 [P] Mục tiêu Makefile `godot-models-build SRC=…`, `godot-models-lint`, `godot-models-previews` — file: `Makefile`

## Phase 2: Foundational (chặn mọi user story)

- [ ] T004 JSON Schema `model-manifest.schema.json` (mọi chuỗi có `maxLength`/`pattern`/`enum`, R28) — file: `src/game/tools/blender/schemas/model-manifest.schema.json`
- [ ] T005 Dòng `LICENSES.md`: `assets/models/*/textured/**` trỏ manifest (CC0-1.0) và dòng riêng cho file tự sinh MIT (atlas), đứng trên `assets/models/**`; `model_manifest.json` khung hợp lệ — file: `src/game/assets/LICENSES.md`, `src/game/assets/models/model_manifest.json`
- [ ] T006 Parser GLB (header, chunk JSON/BIN, accessor) và PNG (IHDR) thuần Node; đọc ngưỡng từ CONFIG_DEFAULTS/PERFORMANCE_BUDGET — file: `src/game/tools/blender/glb.mjs`, `src/game/tools/blender/png.mjs`, `src/game/tools/blender/budgets.mjs`

**Checkpoint**: nền tảng sẵn sàng.

## Phase 3: User Story 2 — License, manifest, lint tự động (Priority: P1)

(Làm trước US1 vì chặn việc commit asset ngoài.)

### Tests cho User Story 2

- [ ] T007 [P] [US2] `node --test` F138-AC-08, F138-AC-09, F138-AC-10, F138-AC-11, F138-AC-12 (bản ghi `packs` có trang, câu chữ license, file license), F138-AC-13: fixture GLB/PNG tự sinh (TEST DOUBLE) — thiếu bản ghi, bản ghi thừa/trùng, sha256 lệch, `CC-BY-4.0`, `Public-Domain`, pack thiếu `license_file`, `.blend` trong assets, thiếu dòng LICENSES, 9.000 tam giác LOD0, 61 xương, 5 ảnh hưởng, 4 material, ảnh nhúng, PNG 600×600 → exit 1 đúng file; bộ hợp lệ → exit 0; đổi ngưỡng trong bản sao CONFIG_DEFAULTS đổi kết quả (TC-UI-019) — file: `src/game/tools/blender/tests/lint_models.test.mjs`, `src/game/tools/blender/tests/glb.test.mjs` — phải FAIL trước khi code

### Implementation cho User Story 2

- [ ] T008 [US2] `lint_models.mjs` (schema, phủ file ↔ bản ghi, sha256, license, LICENSES.md, file cấm, ngân sách theo `budget_class`, tổ hợp avatar nặng nhất, `--json`) — file: `src/game/tools/blender/lint_models.mjs`
- [ ] T009 [US2] Bước `models-lint` trong CI (path filter `src/game/assets/models/**`, `src/game/tools/blender/**`, `docs/00-overview/CONFIG_DEFAULTS.md`, `docs/08-game-client/PERFORMANCE_BUDGET.md`) — file: `.github/workflows/godot.yml`

## Phase 4: User Story 1 — Nhân vật có texture, đủ mọi item catalog (Priority: P1) 🎯 MVP

### Tests cho User Story 1

- [ ] T010 [P] [US1] `node --test` F138-AC-02, F138-AC-03, F138-AC-04, F138-AC-05, F138-AC-16 trên asset thật: đủ tên file theo catalog, cao 1,1–1,4 m, đầu 1/3–1/2, rig 8 joint đúng tên/cha, rest đơn vị, ≤ 2 ảnh hưởng, material ∈ {`chr_skin`,`chr_hair`,`chr_cloth`}, không ảnh nhúng, trang phục có `top`/`bottom`/`shoes` (TC-UI-018) — file: `src/game/tools/blender/tests/assets.test.mjs` — phải FAIL trước khi code

### Implementation cho User Story 1

- [ ] T011 [US1] Công thức `chr_recipe.json`: nhân vật nguồn cho từng tóc/trang phục, lớp mặt (da/tóc/áo/quần/giày/chi tiết) → token, tham số bo tròn/LOD — file: `src/game/tools/blender/chr_recipe.json`
- [ ] T012 [US1] Agent tải Kenney Mini Characters (ADR-0107 mục 3–4): đọc license trên trang + `License.txt`, lưu văn bản license, ghi `packs` của manifest (trang, câu chữ license, `pack_sha256`, phiên bản, ngày) — file: `src/game/assets/models/licenses/kenney-mini-characters.txt`, `src/game/assets/models/model_manifest.json`
- [ ] T013 [US1] Atlas 512² từ token: ô màu trang phục/giày/chi tiết, ô da/tóc xám sáng có mặt nạ tô, năm mặt anime (mắt lòng trắng, tròng hai tông, hai điểm sáng, má hồng, miệng) — file: `src/game/tools/blender/chr_atlas.py`
- [ ] T014 [US1] `build_characters.py`: nhập, quay/scale, hàn đỉnh, phân loại mặt theo màu + xương, tô lại UV vào atlas, rig `kid_base` (dải eo 2 ảnh hưởng), tách slot (thân, tóc, trang phục `top/bottom/shoes`), mesh mặt ôm đầu, bo tròn LOD0 + LOD1/LOD2, xuất `.glb` không nhúng ảnh, ghi bản ghi `files` (sha256, generator); `--check` — file: `src/game/tools/blender/build_characters.py`
- [ ] T015 [US1] Phụ kiện catalog (ba lô cú, mũ sao, cờ nhỏ, kính tròn): dựng bằng script (khối bo tròn, màu token; kính có thể từ `aid-glasses` của pack), gắn 100% vào xương neo — file: `src/game/tools/blender/build_characters.py`
- [ ] T016 [US1] Rà nội dung (F138-AC-07): chỉ nhân vật trẻ em, không vũ khí/râu/băng mắt; ghi `review.agent_checked` — file: `src/game/assets/models/model_manifest.json`

**Checkpoint**: US1 + US2 kiểm độc lập được (asset + lint xanh).

## Phase 5: User Story 3 — Chuyển động có hồn, chuyển mượt (Priority: P1)

### Tests cho User Story 3

- [ ] T017 [P] [US3] `node --test` F138-AC-14, F138-AC-15, F138-AC-16: 17 animation glTF đúng tên/độ dài/lặp, đủ channel 8 joint + `root` T/S + `chest` S, clip lặp khóa đầu = cuối, thể tích squash 1 ± 0,02 (TC-UI-018) — file: `src/game/tools/blender/tests/assets.test.mjs` — phải FAIL trước khi code

### Implementation cho User Story 3

- [ ] T018 [US3] `chr_anim.py`: port công thức `character_anim.gd` (Euler YXZ Godot → quaternion trên xương rest đơn vị, squash giữ thể tích, nội suy mượt) cho 10 clip — file: `src/game/tools/blender/chr_anim.py`
- [ ] T019 [US3] Retarget clip pack (`fall`, `sit`, `interact-right` → `interact`, `pick-up` → `pick_up`, `emote-yes` → `nod`, `emote-no` → `shake_head`) + dựng `land`; bỏ clip bạo lực/không dùng; xuất `anim_kid_a.glb` — file: `src/game/tools/blender/chr_anim.py`

## Phase 6: Ảnh xem trước (US1, US3 — F138-AC-06, F138-AC-17)

- [ ] T020 [US1] `render_previews.py`: EEVEE, camera/ánh sáng/nền cố định, material xem trước (atlas × màu token); contact sheet dáng người × màu da, tóc × màu tóc, trang phục, phụ kiện, mặt, LOD, trước/sau — file: `src/game/tools/blender/render_previews.py`, `specs/138-textured-characters/screenshots/`
- [ ] T021 [US3] Contact sheet khung hình từng clip + MP4 turntable và clip — file: `specs/138-textured-characters/screenshots/`
- [ ] T022 [US1] Agent xem từng ảnh, lặp chất lượng (bo tròn, tỉ lệ đầu, mặt, màu, clip) tới khi đạt; ghi nhận xét vào quickstart §5 — file: `specs/138-textured-characters/quickstart.md`

## Phase 7: Commit asset phase (cổng trước tích hợp)

- [ ] T023 Chạy `node --test src/game/tools/blender/tests/`, `lint_models.mjs`, dựng hai lần so sha256, `lint_art.gd` không vỡ (khi có slot Godot) — file: `src/game/tools/blender/tests/`
- [ ] T024 Cập nhật tài liệu sở hữu nếu triển khai đổi chi tiết (CHARACTER_SYSTEM §4.2, WORLD_RENDERING §8.5, PERFORMANCE_BUDGET §8/§11), research R4, CHANGELOG — file: `docs/01-game-design/CHARACTER_SYSTEM.md`, `CHANGELOG.md`

## Phase 8: User Story 4 — Tích hợp vào game, không mất tính năng (Priority: P2)

### Tests cho User Story 4

- [ ] T025 [P] [US4] GdUnit4 F138-AC-18, F138-AC-19, F138-AC-23: `AvatarBuilder.apply()` mọi tổ hợp item × 4 dáng × 6 da × 8 tóc với model có texture; thiếu file → mesh sinh bằng code của cùng item; màu qua tham số material (TC-UI-018, TC-GAM-011) — file: `src/game/tests/unit/player/test_avatar_builder_textured.gd`, `src/game/tests/scene/player/test_textured_avatar_matrix.gd` — phải FAIL trước khi code
- [ ] T026 [P] [US4] GdUnit4 F138-AC-20, F138-AC-21: đổi mặt, chớp mắt, `AnimationTree` mọi trạng thái (gồm Fall/Land/Sit/Interact), xfade `chr_anim_blend_time`, dự phòng clip F068 (TC-UI-018) — file: `src/game/tests/scene/player/test_anim_tree_blend.gd` — phải FAIL trước khi code
- [ ] T027 [P] [US4] Ảnh parity Mobile/Compatibility nhân vật có texture (F138-AC-22, TC-UI-007) — file: `src/game/tests/scene/art/test_renderer_parity_characters.gd` — phải FAIL trước khi code
- [ ] T028 [P] [US4] Trang Giấy phép có mục pack đồ họa từ manifest (F138-AC-24) — file: `src/game/tests/scene/test_license_page.gd` — phải FAIL trước khi code

### Implementation cho User Story 4

- [ ] T029 [US4] Import `.glb`: material ngoài dùng chung `chr_skin`/`chr_hair`/`chr_cloth`, nén atlas theo nền tảng + mipmap, LOD thủ công — file: `src/game/assets/models/chr/textured/*.glb.import`, `src/game/resources/art/generated/`
- [ ] T030 [US4] Shader cel có texture + mặt nạ tô + viền mực skinned (tham số từ token; chạy Mobile + Compatibility) — file: `src/game/resources/art/shaders/toon_textured.gdshader`, `design/game-tokens/art3d.json` (nếu cần token mới, `make design-tokens`)
- [ ] T031 [US4] `ItemVisual`/`KidSkeleton`: đường dẫn model có texture theo mã, `AvatarBuilder`: gắn mesh skinned vào skeleton, dự phòng mesh sinh bằng code, đổi mặt có texture — file: `src/game/scripts/player/item_visual.gd`, `src/game/scripts/player/kid_skeleton.gd`, `src/game/scripts/player/avatar_builder.gd`
- [ ] T032 [US4] `AnimDriver`/`AvatarRig`: thư viện clip `anim_kid_a`, trạng thái Fall/Land/Sit/Interact, xfade `chr_anim_blend_time`, dự phòng clip F068 — file: `src/game/scripts/player/anim_driver.gd`, `src/game/scenes/character/AvatarRig.tscn`
- [ ] T033 [US4] Trang Giấy phép: mục đồ họa nhập sinh từ manifest; manifest vào `include_filter` của preset export — file: `src/game/scenes/ui/settings/`, `src/game/export_presets.cfg`

## Phase 9: User Story 5 — Đúng ngân sách máy tầm trung (Priority: P2)

### Tests cho User Story 5

- [ ] T034 [P] [US5] Benchmark Hub 40 avatar tổ hợp nặng nhất (F138-AC-25, F138-AC-27, TC-PERF-027) — file: `src/game/tests/perf/ZoneBenchmark.tscn`, `src/game/tests/perf/test_textured_avatars_budget.gd` — phải FAIL trước khi code
- [ ] T035 [P] [US5] `check-build-size.mjs` thêm hàng nhân vật có texture ≤ `chr_textured_core_budget` (F138-AC-26) — file: `scripts/godot/check-build-size.mjs`, `scripts/godot/check-build-size.test.mjs` — phải FAIL trước khi code

### Implementation cho User Story 5

- [ ] T036 [US5] LOD theo khoảng cách + impostor > 30 m cho model có texture; số nhân vật đầy đủ theo preset — file: `src/game/scripts/player/avatar_builder.gd`, `src/game/scripts/player/remote_player.gd`

## Phase 10: User Story 6 — NPC cùng phong cách (Priority: P3)

- [ ] T037 [P] [US6] `node --test` + scene test NPC dùng `chr_npc_<tên>_a` khi có (F138-AC-28) — file: `src/game/tools/blender/tests/assets.test.mjs`, `src/game/tests/scene/npc/test_npc_textured.gd` — phải FAIL trước khi code
- [ ] T038 [US6] Công thức NPC (Bưu tá, Nông dân, Học giả) trong `chr_recipe.json`, xuất `chr_npc_*_a.glb` — file: `src/game/tools/blender/chr_recipe.json`, `src/game/tools/blender/build_characters.py`
- [ ] T039 [US6] Scene NPC dùng model có texture, dự phòng mesh sinh bằng code — file: `src/game/scenes/npc/`

## Phase 11: Polish & Cross-Cutting

- [ ] T040 [P] Ảnh trong game (Hub, S02, Tủ đồ) trước/sau 1280×720 và 844×390 khi tích hợp — file: `specs/138-textured-characters/screenshots/`
- [ ] T041 Chạy `make godot-test`, `node --test src/game/tools/blender/tests/`, `make godot-export-check`, quickstart §2 với backend thật — file: `specs/138-textured-characters/quickstart.md`
- [ ] T042 Cập nhật dòng F138 trong CODE_PLAN và ghi bằng chứng vào tasks.md — file: `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`, `specs/138-textured-characters/tasks.md`
- [ ] T043 Owner duyệt ảnh xem trước (SC-005, F138-3); ghi `review.owner_approved` vào manifest — file: `src/game/assets/models/model_manifest.json`

## Dependencies & Execution Order

- F068, F070, F137 đã có; F133 cho đo ngân sách Web.
- Setup (T001–T003) → Foundational (T004–T006) → US2 (T007–T009, chặn commit asset ngoài) → US1 (T010–T016) và US3 (T017–T019) → ảnh xem trước (T020–T022) → cổng asset (T023–T024) → **job tích hợp Godot**: US4 (T025–T033) → US5 (T034–T036) → US6 (T037–T039, có thể song song US5) → Polish (T040–T042) → owner duyệt (T043).
- Trong mỗi story: test (FAIL) → code → test pass.

## Definition of Done

- [ ] Mọi tiêu chí F138-AC-01…F138-AC-28 có test pass (bảng AC → test ở plan.md) và ghi mã test/TC
- [ ] `node --test src/game/tools/blender/tests/`, `lint_models.mjs`, `make godot-test`, `make godot-export-check` xanh; ngân sách đạt
- [ ] Mọi file asset nhập có bản ghi manifest CC0-1.0/MIT với sha256 khớp, `review.agent_checked`; owner đã duyệt ảnh (SC-005)
- [ ] Constitution Check trong plan.md vẫn đạt; không mock trong đường chạy thật (R17); kịch bản quickstart §2 chạy với backend thật
- [ ] Tài liệu sở hữu, CHANGELOG cập nhật; trạng thái feature trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật
