# Tasks: F138 — Nhân vật model có texture dựng bằng Blender từ pack CC0: slot tùy biến, rig `kid_base`, atlas, LOD, bộ clip đầy đủ

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó; fixture GLB/PNG tự sinh gắn nhãn TEST DOUBLE (R17); mọi đường dẫn dưới `src/game/` trừ khi ghi khác. **Tải pack** (ADR-0107 mục 3–4): agent được tải, chỉ từ nguồn ở research.md, kiểm license trên trang + file license của gói, thư mục tạm mới ngoài repo, không mở `.blend`/script của pack, Blender `--factory-startup --disable-autoexec`; owner duyệt ảnh trước Done (T043). **Hai đợt**: phase asset (T001–T024, T040–T042) làm trước; tích hợp Godot (T025–T039) là job sau khi slot Godot rảnh.

## Phase 1: Setup

- [x] T001 [P] Thư mục công cụ `tools/blender/` (README ngắn trong docstring script, SPDX MIT), thư viện chung `lib/eduworld_blender.py`: nhập file model an toàn (chỉ `.glb/.gltf/.fbx/.obj`, từ chối `.blend`), đọc token màu từ `design/game-tokens/` + `design/shared-tokens/`, xuất glTF chuẩn §8.1 — file: `src/game/tools/blender/lib/eduworld_blender.py` — **Bằng chứng (2026-11-29):** `lib/eduworld_blender.py`: `safe_import` chỉ mở `.glb/.gltf/.fbx/.obj`, từ chối `.blend`; `Tokens` giải tham chiếu `{…}` của `design/game-tokens/` + `design/shared-tokens/`; PNG ghi tất định (zlib 9, không chunk phụ); `export_glb` (Y-up, không nhúng ảnh, skin)
- [x] T002 [P] Loại `tools/blender/` khỏi mọi preset export và khỏi quét của Godot (`.gdignore`) — file: `src/game/tools/blender/.gdignore`, `src/game/export_presets.cfg` — **Bằng chứng (2026-11-29):** `tools/blender/.gdignore`; `tools/*` đã bị loại khỏi export; thêm `assets/models/chr/textured/*`, `assets/models/model_manifest.json`, `assets/models/licenses/*` vào `exclude_filter` của 3 preset tới khi job tích hợp gỡ (bộ asset chưa được client dùng, không tăng tải đầu Web)
- [x] T003 [P] Mục tiêu Makefile `godot-models-build SRC=…`, `godot-models-lint`, `godot-models-previews` — file: `Makefile` — **Bằng chứng (2026-11-29):** `make godot-models-lint`, `godot-models-build SRC=…` (Blender `--background --factory-startup --disable-autoexec --python-exit-code 1` + merge manifest + lint), `godot-models-previews`

## Phase 2: Foundational (chặn mọi user story)

- [x] T004 JSON Schema `model-manifest.schema.json` (mọi chuỗi có `maxLength`/`pattern`/`enum`, R28) — file: `src/game/tools/blender/schemas/model-manifest.schema.json` — **Bằng chứng (2026-11-29):** `schemas/model-manifest.schema.json` (2020-12, mọi chuỗi có `maxLength`/`pattern`/`enum`, `page_url` chỉ kenney.nl/quaternius.com, license ∈ {CC0-1.0, MIT})
- [x] T005 Dòng `LICENSES.md`: `assets/models/*/textured/**` trỏ manifest (CC0-1.0) và dòng riêng cho file tự sinh MIT (atlas), đứng trên `assets/models/**`; `model_manifest.json` khung hợp lệ — file: `src/game/assets/LICENSES.md`, `src/game/assets/models/model_manifest.json` — **Bằng chứng (2026-11-29):** `assets/LICENSES.md`: dòng atlas MIT, 3 dòng phụ kiện tự dựng MIT, `assets/models/licenses/*.txt`, glob `assets/models/*/textured/**` (CC0-1.0, trỏ manifest) — đứng trên `assets/models/**`; kiểm bằng script mô phỏng `lint_art.gd`: 303 file asset, 0 file thiếu dòng
- [x] T006 Parser GLB (header, chunk JSON/BIN, accessor) và PNG (IHDR) thuần Node; đọc ngưỡng từ CONFIG_DEFAULTS/PERFORMANCE_BUDGET — file: `src/game/tools/blender/glb.mjs`, `src/game/tools/blender/png.mjs`, `src/game/tools/blender/budgets.mjs` — **Bằng chứng (2026-11-29):** `glb.mjs` (GLB header/chunk/accessor, thống kê tam giác theo LOD, joint, ảnh hưởng, material, ảnh, animation; kích thước PNG), `budgets.mjs` đọc `character_asset_budget` (CONFIG_DEFAULTS) + bảng PERFORMANCE_BUDGET §8

**Checkpoint**: nền tảng sẵn sàng.

## Phase 3: User Story 2 — License, manifest, lint tự động (Priority: P1)

(Làm trước US1 vì chặn việc commit asset ngoài.)

### Tests cho User Story 2

- [x] T007 [P] [US2] `node --test` F138-AC-08, F138-AC-09, F138-AC-10, F138-AC-11, F138-AC-12 (bản ghi `packs` có trang, câu chữ license, file license), F138-AC-13: fixture GLB/PNG tự sinh (TEST DOUBLE) — thiếu bản ghi, bản ghi thừa/trùng, sha256 lệch, `CC-BY-4.0`, `Public-Domain`, pack thiếu `license_file`, `.blend` trong assets, thiếu dòng LICENSES, 9.000 tam giác LOD0, 61 xương, 5 ảnh hưởng, 4 material, ảnh nhúng, PNG 600×600 → exit 1 đúng file; bộ hợp lệ → exit 0; đổi ngưỡng trong bản sao CONFIG_DEFAULTS đổi kết quả (TC-UI-019) — file: `src/game/tools/blender/tests/lint_models.test.mjs`, `src/game/tools/blender/tests/glb.test.mjs` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `node --test src/game/tools/blender/tests/` → `lint_models.test.mjs` 15/15 (thiếu/thừa/trùng bản ghi, sha256, CC-BY-4.0/Public-Domain/CC-BY-SA-4.0, file license pack, `.blend`/`.fbx`, dòng LICENSES khác license, 9000/3100/1100 tam giác, 61 joint, 5 ảnh hưởng, 4 material, ảnh nhúng, PNG 600², ngưỡng đổi theo bản sao CONFIG_DEFAULTS, mã thoát CLI, repo thật). Ghi chú: test viết cùng lượt với lint (không có bản chạy đỏ riêng được lưu)

### Implementation cho User Story 2

- [x] T008 [US2] `lint_models.mjs` (schema, phủ file ↔ bản ghi, sha256, license, LICENSES.md, file cấm, ngân sách theo `budget_class`, tổ hợp avatar nặng nhất, `--json`) — file: `src/game/tools/blender/lint_models.mjs` — **Bằng chứng (2026-11-29):** `lint_models.mjs` trên repo: 24 file, tổ hợp avatar nặng nhất LOD0/1/2 = 7918/1580/713 tam giác (≤ 8000/3000/1000), material `chr_cloth,chr_hair,chr_skin`, 0 vi phạm
- [x] T009 [US2] Bước `models-lint` trong CI (path filter `src/game/assets/models/**`, `src/game/tools/blender/**`, `docs/00-overview/CONFIG_DEFAULTS.md`, `docs/08-game-client/PERFORMANCE_BUDGET.md`) — file: `.github/workflows/godot.yml` — **Bằng chứng (2026-11-29):** job `models-lint` (`needs: tokens`, `make godot-models-lint`) trong `.github/workflows/godot.yml`, `export` cần `models-lint`; `scripts/ci/godot-rules.test.mjs` 17/17, `check-workflows.mjs` 17 workflow 0 lỗi

## Phase 4: User Story 1 — Nhân vật có texture, đủ mọi item catalog (Priority: P1) 🎯 MVP

### Tests cho User Story 1

- [x] T010 [P] [US1] `node --test` F138-AC-02, F138-AC-03, F138-AC-04, F138-AC-05, F138-AC-16 trên asset thật: đủ tên file theo catalog, cao 1,1–1,4 m, đầu 1/3–1/2, rig 8 joint đúng tên/cha, rest đơn vị, ≤ 2 ảnh hưởng, material ∈ {`chr_skin`,`chr_hair`,`chr_cloth`}, không ảnh nhúng, trang phục có `top`/`bottom`/`shoes` (TC-UI-018) — file: `src/game/tools/blender/tests/assets.test.mjs` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `assets.test.mjs` 7/7 trên bộ asset trong repo (đủ file, rig 8 joint đúng tên/cha + rest đơn vị, ≤ 2 ảnh hưởng, material, không ảnh nhúng, LOD giảm dần, `top/bottom/shoes`, cao 1,1–1,4 m + đầu 1/3–1/2, clip, phần cứng gắn một xương)

### Implementation cho User Story 1

- [x] T011 [US1] Công thức `chr_recipe.json`: nhân vật nguồn cho từng tóc/trang phục, lớp mặt (da/tóc/áo/quần/giày/chi tiết) → token, tham số bo tròn/LOD — file: `src/game/tools/blender/chr_recipe.json` — **Bằng chứng (2026-11-29):** `chr_recipe.json`: nguồn từng tóc/trang phục (Kenney female-b/c/d/e/f, male-a/d/e/f), ánh xạ ô màu → lớp (theo xương khi cần), màu = tên token, tham số scale 1,8, hạ tay (+40°), thu gọn tay (0,82 dày, 0,6 dài), bo tròn 1 bậc, LOD2 0,45
- [x] T012 [US1] Agent tải Kenney Mini Characters (ADR-0107 mục 3–4): đọc license trên trang + `License.txt`, lưu văn bản license, ghi `packs` của manifest (trang, câu chữ license, `pack_sha256`, phiên bản, ngày) — file: `src/game/assets/models/licenses/kenney-mini-characters.txt`, `src/game/assets/models/model_manifest.json` — **Bằng chứng (2026-11-29):** Kenney Mini Characters 2.0 tải 2026-11-29 qua link ký của trang (thư mục tạm scratchpad ngoài repo, chỉ mở `Models/GLB format/*.glb`); trang ghi "License: Creative Commons CC0", `License.txt` "Creative Commons Zero, CC0" → `assets/models/licenses/kenney-mini-characters.txt`; `pack_sha256` add348e9…bb7 + `source_sha256` từng file nhân vật trong manifest
- [x] T013 [US1] Atlas 512² từ token: ô màu trang phục/giày/chi tiết, ô da/tóc xám sáng có mặt nạ tô, năm mặt anime (mắt lòng trắng, tròng hai tông, hai điểm sáng, má hồng, miệng) — file: `src/game/tools/blender/chr_atlas.py` — **Bằng chứng (2026-11-29):** `chr_atlas.py`: atlas 512² (13 KB) — ô màu token (16 px), da/tóc xám sáng có mặt nạ tô, 5 mặt anime (lòng trắng, tròng hai tông, hai điểm sáng, mi đậm, lông mày cong, má hồng, miệng; blink, happy ^^, surprised "o", trying > < + giọt mồ hôi), 6 hình in ngực (huy hiệu, tim, sọc, sao, cúc áo, túi)
- [x] T014 [US1] `build_characters.py`: nhập, quay/scale, hàn đỉnh, phân loại mặt theo màu + xương, tô lại UV vào atlas, rig `kid_base` (dải eo 2 ảnh hưởng), tách slot (thân, tóc, trang phục `top/bottom/shoes`), mesh mặt ôm đầu, bo tròn LOD0 + LOD1/LOD2, xuất `.glb` không nhúng ảnh, ghi bản ghi `files` (sha256, generator); `--check` — file: `src/game/tools/blender/build_characters.py` — **Bằng chứng (2026-11-29):** `build_characters.py`: tư thế nghỉ từ khung 0 clip `idle` của pack + hạ tay, hàn đỉnh, phân loại mặt (màu ô + xương + vị trí; che bụng hở), tô lại UV/material, rig `kid_base` 8 xương (eo 2 ảnh hưởng), tách slot, mặt dán ôm đầu (offset 2,5 mm), LOD0 Subdivision 1 bậc, LOD2 Decimate, thứ tự phần tử chuẩn hóa; **dựng hai lần → 24 file trùng sha256**
- [x] T015 [US1] Phụ kiện catalog (ba lô cú, mũ sao, cờ nhỏ, kính tròn): dựng bằng script (khối bo tròn, màu token; kính có thể từ `aid-glasses` của pack), gắn 100% vào xương neo — file: `src/game/tools/blender/build_characters.py` — **Bằng chứng (2026-11-29):** `chr_props.py`: mũ lưỡi trai có sao (lantern_glow), ba lô cú (mắt, mỏ, nắp), cờ đuôi nheo tam giác không sao (tránh biểu tượng quốc kỳ/chính trị — CHILD_SAFETY), kính tròn lấy gọng từ male-a của pack (bỏ tròng để mắt anime lộ ra); gắn 100% vào `head`/`chest`/`arm_r`
- [x] T016 [US1] Rà nội dung (F138-AC-07): chỉ nhân vật trẻ em, không vũ khí/râu/băng mắt; ghi `review.agent_checked` — file: `src/game/assets/models/model_manifest.json` — **Bằng chứng (2026-11-29):** Đã loại khi dựng: người lớn có râu, cảnh sát, cướp biển, zombie, hiệp sĩ, vũ khí/khiên/xe lăn của pack; bụng hở (crop top) → phủ áo; `review.agent_checked = true` cho 24 file sau khi xem ảnh

**Checkpoint**: US1 + US2 kiểm độc lập được (asset + lint xanh).

## Phase 5: User Story 3 — Chuyển động có hồn, chuyển mượt (Priority: P1)

### Tests cho User Story 3

- [x] T017 [P] [US3] `node --test` F138-AC-14, F138-AC-15, F138-AC-16: 17 animation glTF đúng tên/độ dài/lặp, đủ channel 8 joint + `root` T/S + `chest` S, clip lặp khóa đầu = cuối, thể tích squash 1 ± 0,02 (TC-UI-018) — file: `src/game/tools/blender/tests/assets.test.mjs` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `assets.test.mjs` (clip): 17 animation đúng tên, độ dài clip công thức ±0,04 s, cờ `extras.loop`, đủ 8 rotation + `root` translation/scale + `chest` scale, khóa đầu = cuối với clip lặp, squash giữ thể tích ±0,02

### Implementation cho User Story 3

- [x] T018 [US3] `chr_anim.py`: port công thức `character_anim.gd` (Euler YXZ Godot → quaternion trên xương rest đơn vị, squash giữ thể tích, nội suy mượt) cho 10 clip — file: `src/game/tools/blender/chr_anim.py` — **Bằng chứng (2026-11-29):** `chr_anim.py`: 10 clip F068 + `land` theo đúng số của `character_anim.gd`, Euler YXZ Godot → quaternion `qy·qx·qz` trên xương rest đơn vị (kiểm bằng giá trị glTF: `idle` head (−0,017, 0, 0,026, 1)), Bezier auto-clamped, clip lặp có Cycles
- [x] T019 [US3] Retarget clip pack (`fall`, `sit`, `interact-right` → `interact`, `pick-up` → `pick_up`, `emote-yes` → `nod`, `emote-no` → `shake_head`) + dựng `land`; bỏ clip bạo lực/không dùng; xuất `anim_kid_a.glb` — file: `src/game/tools/blender/chr_anim.py` — **Bằng chứng (2026-11-29):** Retarget `fall`, `sit`, `interact-right`→`interact`, `pick-up`→`pick_up`, `emote-yes`→`nod`, `emote-no`→`shake_head` (đổi tên action pack `pack_*`, đặt lại tư thế giữa clip); bỏ attack/die/holding/drive/wheelchair

## Phase 6: Ảnh xem trước (US1, US3 — F138-AC-06, F138-AC-17)

- [x] T020 [US1] `render_previews.py`: EEVEE, camera/ánh sáng/nền cố định, material xem trước (atlas × màu token); contact sheet dáng người × màu da, tóc × màu tóc, trang phục, phụ kiện, mặt, LOD, trước/sau — file: `src/game/tools/blender/render_previews.py`, `specs/138-textured-characters/screenshots/` — **Bằng chứng (2026-11-29):** `render_previews.py` (EEVEE, camera/ánh sáng/nền cố định, material xem trước = atlas × mặt nạ tô × màu token, 3 dải sáng + viền mực inverted hull): `screenshots/chr_lineup_outfits.jpg`, `chr_skin_tones_body_types.jpg`, `chr_hair_styles_colors.jpg` (6 kiểu × 8 màu), `chr_accessories.jpg`, `chr_expressions.jpg`, `chr_lods.jpg`; ảnh trước = F068 `avatars_after_lineup.png`
- [x] T021 [US3] Contact sheet khung hình từng clip + MP4 turntable và clip — file: `specs/138-textured-characters/screenshots/` — **Bằng chứng (2026-11-29):** `chr_clips_contact_sheet.jpg` (17 clip × 6 khung), `chr_turntable.mp4` (4 s), `chr_clips_reel.mp4` (480², mọi clip nối nhau, cách 8 khung)
- [x] T022 [US1] Agent xem từng ảnh, lặp chất lượng (bo tròn, tỉ lệ đầu, mặt, màu, clip) tới khi đạt; ghi nhận xét vào quickstart §5 — file: `specs/138-textured-characters/quickstart.md` — **Bằng chứng (2026-11-29):** Agent xem mọi ảnh qua 6 vòng: hàn đỉnh trước khi bo tròn (vỡ hình), hạ tay theo idle + 40° và thu gọn tay (tay "chạm gối"), phủ áo hở bụng, sửa trọng số mặt dán (mặt biến mất khi đầu quay — trọng số mang theo từ lưới đầu), bỏ tròng kính, mũ đặt trên tóc, cờ đuôi nheo trơn, đặt lại tư thế giữa clip retarget (nod/shake bị ngồi), màu explorer; ghi nhận xét ở quickstart §5

## Phase 7: Commit asset phase (cổng trước tích hợp)

- [ ] T023 Chạy `node --test src/game/tools/blender/tests/`, `lint_models.mjs`, dựng hai lần so sha256, `lint_art.gd` không vỡ (khi có slot Godot) — file: `src/game/tools/blender/tests/`
  - Tiến độ (2026-11-29): `node --test src/game/tools/blender/tests/` 22/22, `lint_models.mjs` 0 vi phạm, dựng hai lần trùng sha256 24/24 file, mô phỏng phủ dòng của `lint_art.gd` bằng Node (303 file, 0 thiếu); còn chạy `lint_art.gd`/`make godot-lint` thật khi có slot Godot; v2 (2026-11-29): `node --test` 24/24, `lint_models.mjs` 0 vi phạm, dựng hai lần trùng sha256 24/24
- [x] T024 Cập nhật tài liệu sở hữu nếu triển khai đổi chi tiết (CHARACTER_SYSTEM §4.2, WORLD_RENDERING §8.5, PERFORMANCE_BUDGET §8/§11), research R4, CHANGELOG — file: `docs/01-game-design/CHARACTER_SYSTEM.md`, `CHANGELOG.md` — **Bằng chứng (2026-11-29):** CHARACTER_SYSTEM §4.2 (kính bỏ tròng, cờ đuôi nheo), research R4 (pack, sha256, file dùng, đã loại), quickstart §5, CODE_PLAN F138 In progress, CHANGELOG

## Phase 7b: Tinh chỉnh v2 — owner giao quyết định 2026-11-29 (Clarifications)

- [x] T044 [US1] Bo tròn hình khối pack bằng script: hàn đỉnh, Catmull-Clark 2 bậc, kéo về siêu-elipxoit theo hướng (đầu, thân, tay/chân bo mặt cắt, bàn tay tròn, giày đế phẳng, tai 0,8), xóa mặt bị che cùng xương, thu dải eo/viền rộng hơn thân; LOD0/LOD1 = Un-Subdivide 2/4 bước, LOD2 = collapse; lớp lấy lại theo mặt gần nhất cùng đảo — file: `src/game/tools/blender/chr_refine.py`, `src/game/tools/blender/build_characters.py`, `src/game/tools/blender/chr_recipe.json` — **Bằng chứng (2026-11-29):** `screenshots/chr_lineup_outfits-v2.jpg`, `chr_skin_tones_body_types-v2.jpg`, `chr_lods-v2.jpg`; `lint_models.mjs` avatar nặng nhất LOD0/1/2 = 7756/2910/914 (trước 7918/1580/713; ngân sách 8000/3000/1000)
- [x] T045 [US1] Tư thế nghỉ tay buông dọc thân (hạ 66° từ chữ T, trước 6°, quanh khớp vai `kid_base`), bỏ tư thế "bưng khay" của khung 0 clip `idle` pack — file: `src/game/tools/blender/build_characters.py` — **Bằng chứng (2026-11-29):** test `rest pose: arms relaxed down…` (`assets.test.mjs`, mọi trang phục: |x| tay < 0,42 m, bàn tay thấp hơn 0,36 m)
- [x] T046 [US1] Dáng tóc riêng: curly = cụm lọn tròn Fibonacci, bob loe chuông, braids (nguồn female-d bỏ búi + hai bím 4 hạt + dây buộc), ponytail (bỏ búi cao + đuôi ngựa vắt phải + dây buộc), spiky chỏm nhọn; mũ sao nắn theo mọi điểm tóc của 6 kiểu (không xuyên tóc); kính căn theo đường mắt anime, đặt trước mặt 1,2 cm — file: `src/game/tools/blender/chr_hair.py`, `src/game/tools/blender/chr_props.py` — **Bằng chứng (2026-11-29):** `screenshots/chr_hair_styles_colors-v2.jpg`, `chr_accessories-v2.jpg`, `chr_expressions-v2.jpg`
- [x] T047 [US3] Bộ 22 clip v2 tự dựng (không retarget pack), giải tiếp đất FK (đế giày chạm y = 0), `walk`/`run` không trượt chân ở `walk_speed`/`run_speed` (CONFIG_DEFAULTS) với đế giày thật, `extras.ground_speed`, `extras.face`; cổng khi dựng (lệch đất > 1 mm hoặc trượt > 10 % tốc độ → lỗi) — file: `src/game/tools/blender/chr_anim.py`, `src/game/tools/blender/chr_recipe.json` — **Bằng chứng (2026-11-29):** log dựng: mọi clip `ground_error_m` 0,0; `walk` 0,4 s ground_speed 3,0 trượt tối đa 0,20 m/s; `run` 0,4 s ground_speed 5,5 trượt 0,0; `screenshots/chr_clips_contact_sheet-v2.jpg`, `chr_clips_reel-v2.mp4` (tên clip trên hình, mặt theo dòng thời gian)
- [x] T048 [US3] Test node cho bộ v2: tên/độ dài/lặp 22 clip, `ground_speed` = CONFIG_DEFAULTS, `extras.face` hợp lệ, tư thế nghỉ — file: `src/game/tools/blender/tests/assets.test.mjs` — **Bằng chứng (2026-11-29):** `node --test src/game/tools/blender/tests/` 24/24
- [x] T049 Manifest + LICENSES: `anim_kid_a.glb` thành MIT (không còn nguồn pack) có dòng riêng trên glob; nguồn braids đổi female-d — file: `src/game/assets/models/model_manifest.json`, `src/game/assets/LICENSES.md` — **Bằng chứng (2026-11-29):** `lint_models.mjs` 24 file, 0 vi phạm; dựng hai lần trùng sha256 24/24
- [x] T050 Ảnh xem trước v2 cùng khung hình (giữ ảnh cũ) + ảnh trước/sau; agent xem từng ảnh và lặp — file: `specs/138-textured-characters/screenshots/*-v2.*`, `chr_before_after-v2.jpg` — **Bằng chứng (2026-11-29):** quickstart §5 (v2)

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
