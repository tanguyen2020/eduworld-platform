# Implementation Plan: F138 — Nhân vật model có texture dựng bằng Blender từ pack CC0: slot tùy biến, rig `kid_base`, atlas, LOD, bộ clip đầy đủ

**Branch**: `138-textured-characters` · **Date**: 2026-11-29 · **Spec**: [spec.md](spec.md)

## Summary

Dựng bộ nhân vật có texture từ pack CC0 Kenney "Mini Characters" bằng script Blender 4.5 LTS headless commit trong `src/game/tools/blender/`: nhập `.glb` của pack (dữ liệu không tin cậy, chỉ file model), quay/scale về quy chuẩn §8.1, hàn đỉnh + bo tròn (LOD0), phân loại mặt theo màu/xương rồi tô lại màu vào atlas 512² sinh từ design token (mặt nạ tô ở alpha cho da/tóc), thay mặt gốc bằng mặt anime vẽ bằng script, rig lại về `kid_base` 8 xương (rest đơn vị), tách theo slot của catalog (thân, 6 tóc, 6 trang phục có mesh con `top/bottom/shoes`, 4 phụ kiện, 5 mặt, NPC), sinh LOD1/LOD2, xuất `.glb` không nhúng ảnh; clip: mười clip F068 dựng lại theo cùng công thức + clip retarget từ pack (`fall`, `land`, `sit`, `interact`, `pick_up`, `nod`, `shake_head`) vào một `anim_kid_a.glb`. **v2 (owner giao quyết định 2026-11-29):** hình khối bo tròn bằng `chr_refine.py` (Catmull-Clark + siêu-elipxoit, LOD bằng Un-Subdivide), tư thế nghỉ tay buông, tóc khác dáng bằng `chr_hair.py`, mũ nắn theo mọi kiểu tóc, và bộ 22 clip tự dựng (không retarget) có giải tiếp đất và dáng đi không trượt chân ở `walk_speed`/`run_speed` — bảng clip ở CHARACTER_SYSTEM §4.2. Manifest `model_manifest.json` + `lint_models.mjs` (Node, đọc GLB/PNG, ngưỡng từ CONFIG_DEFAULTS/PERFORMANCE_BUDGET) trong CI; `render_previews.py` xuất contact sheet + MP4 cho owner duyệt. Sau đó (job tích hợp Godot): import với material ngoài dùng chung, shader cel có texture + mặt nạ tô, `AvatarBuilder` chọn model có texture khi có, dự phòng mesh sinh bằng code, `AnimationTree` với `chr_anim_blend_time`, benchmark.

## Technical Context

| Mục | Giá trị |
|---|---|
| Language/Version | Python 3.11 nhúng trong Blender 4.5 LTS (bpy, bmesh, mathutils, numpy của Blender); Node 20+ (lint, test); GDScript static typing (tích hợp) |
| Primary Dependencies | Blender 4.5 LTS (glTF exporter/importer đi kèm, EEVEE Next, FFmpeg nội bộ cho MP4); `KidSkeleton`, `AvatarBuilder`, `ItemVisual`, `AnimDriver`, `AvatarRig.tscn`, `Art3dTokens` (F068, F070); `lint_art.gd` (F067); `check-build-size.mjs` (F133) |
| Storage | File trong repo: `src/game/assets/models/chr/textured/*.glb`, `chr_kit_a_albedo.png`, `model_manifest.json`, `licenses/*.txt`; không DB, không API |
| Testing | `node --test src/game/tools/blender/tests/` (parser GLB, lint với fixture GLB/PNG tự sinh, schema manifest, repo thật); kiểm tái lập (dựng hai lần cùng sha256); Blender: kiểm số liệu sau dựng (`build_characters.py --check`); GdUnit4 khi tích hợp (scene test `AvatarBuilder`, ma trận tổ hợp, `AnimationTree`, parity renderer); benchmark Hub; thiết bị lab |
| Target Platform | Web, Android, iOS (ADR-0101) |
| Project Type | công cụ asset (`src/game/tools/blender/`) + asset client + tích hợp Godot (`src/game/`) |
| Performance Goals | Avatar ≤ `character_asset_budget`; Hub 40 avatar ≥ 30 FPS tầm trung; tải đầu Web ≤ 40 MB, nhân vật trong lõi ≤ `chr_textured_core_budget` |
| Constraints | AGENTS R1, R5, R17, R28, R32, R33; ADR-0047, ADR-0057, ADR-0102, ADR-0103, ADR-0107 |
| Scale/Scope | 1 thân, 6 tóc, 6 trang phục, 4 phụ kiện, 5 mặt, 3 NPC, 22 clip (bộ v2), 1 atlas |

## Constitution Check

*GATE: phải đạt trước Phase 0 và kiểm lại sau Phase 1.* Câu hỏi gate ở [constitution](../../.specify/memory/constitution.md).

| Điều | Kết quả | Ghi chú |
|---|---|---|
| I Spec trước, code sau | ✅ | Spec Ready; ADR-0107 Accepted; không delta contract (asset trình bày, item catalog giữ nguyên); không chạm nội dung deferred |
| II Ranh giới module, Clean Architecture + CQRS | ✅ | Chỉ client + công cụ asset; quyết định hiển thị trong `AvatarBuilder`/`ItemVisual`, công cụ không chạy trong game |
| III Cô lập tenant, an toàn dữ liệu | ✅ | Không dữ liệu tenant/học sinh mới, không API mới |
| IV Server-authoritative | ✅ | Sở hữu item vẫn do server (`ITEM_NOT_OWNED`); asset chỉ là hình |
| V Xác thực, phân quyền | ✅ | Không endpoint mới; không secret (tải pack bằng HTTPS công khai, không token) |
| VI An toàn trẻ em | ✅ | Chỉ nhân vật trẻ em, không vũ khí/trang phục người lớn/biểu tượng (F138-AC-07); không lộ danh tính; không dark pattern (không item mới, không bán) |
| VII Một nguồn sự thật, cấu hình | ✅ | Quy tắc ở CHARACTER_SYSTEM §4.2, WORLD_RENDERING §8.5, PERFORMANCE_BUDGET §8/§11; tham số theo tên CONFIG_DEFAULTS (`chr_anim_blend_time`, `chr_textured_core_budget` mới); lint đọc ngưỡng từ tài liệu; schema manifest có `maxLength` |
| VIII UI tách logic, token | ✅ | Màu atlas sinh từ token (R32), material dùng chung tham số token; không UI mới |
| IX Test có bằng chứng | ✅ | Mỗi F138-AC có test (bảng dưới); test lint viết trước và FAIL trước khi có lint; fixture GLB/PNG tự sinh gắn nhãn TEST DOUBLE; ảnh xem trước + owner duyệt trước Done |

### AC → test

| AC | Test |
|---|---|
| F138-AC-01 | `build_characters.py --check` (sau dựng: số liệu, tên) + chạy hai lần so sha256 (`tools/blender/tests/repro.test.mjs`, cần Blender — bỏ qua có báo khi không có) |
| F138-AC-02, AC-03, AC-04, AC-05, AC-13, AC-16 | `tools/blender/tests/assets.test.mjs` (đọc GLB thật: tên file theo catalog, chiều cao/tỉ lệ đầu từ bbox accessor, 8 xương đúng tên/cha, rest đơn vị, ≤ 2 ảnh hưởng, material ∈ {`chr_skin`,`chr_hair`,`chr_cloth`}, không ảnh nhúng, track của clip, thể tích squash) |
| F138-AC-06, AC-07, AC-17 | Ảnh xem trước trong `screenshots/` + review agent (`review.agent_checked`) + owner (`review.owner_approved`) |
| F138-AC-08…AC-11 | `tools/blender/tests/lint_models.test.mjs` (fixture hợp lệ/không hợp lệ) + `lint_models.mjs` trên repo thật |
| F138-AC-12 | Bản ghi `packs` của manifest (trang, câu chữ license, file license, sha256) — kiểm bởi lint + review |
| F138-AC-14, AC-15 | `assets.test.mjs` (tên, độ dài, lặp của 22 animation glTF; `ground_speed` = CONFIG_DEFAULTS; `extras.face`; tư thế nghỉ tay buông) + cổng trong `chr_anim.py` khi dựng (đế giày lệch đất > 1 mm hoặc trượt chân > 10 % tốc độ → dựng thất bại) + contact sheet/MP4 clip |
| F138-AC-18…AC-21, AC-23 | GdUnit4 (tích hợp): `tests/unit/player/test_avatar_builder_textured.gd`, `tests/scene/player/test_textured_avatar_matrix.gd`, `tests/scene/player/test_anim_tree_blend.gd` |
| F138-AC-22 | TC-UI-007 parity Mobile/Compatibility với nhân vật có texture |
| F138-AC-24 | `tests/scene/test_license_page.gd` (mở rộng F096/F137) |
| F138-AC-25…AC-27 | `tests/perf/ZoneBenchmark.tscn --area=main_hub --avatars=40`, `check-build-size.mjs`, thiết bị lab |
| F138-AC-28 | `tests/scene/npc/test_npc_hybrid.gd` (thân skinned, phụ kiện theo xương, không mặt nướng, ngân sách; rig hybrid, clip phát hành / dự phòng F068, lệch pha, viền theo khoảng cách) + `tests/unit/art/test_baked_art.gd` (ngân sách NPC, recipe khớp file) |

## Project Structure

### Documentation (feature này)

```text
specs/138-textured-characters/
├── spec.md · plan.md · research.md · data-model.md · quickstart.md · tasks.md
├── contracts/README.md
├── checklists/requirements.md
└── screenshots/            # contact sheet + MP4 xem trước (owner duyệt)
```

### Source Code (repository)

```text
src/game/
├── tools/blender/
│   ├── lib/eduworld_blender.py      # nhập an toàn, chuẩn hóa, token màu, LOD, xuất glTF, mở rộng rig kid_base
│   ├── build_characters.py          # pipeline nhân vật (entry), --check
│   ├── chr_recipe.json              # nguồn → slot, ánh xạ màu nguồn → token, tham số bo tròn/LOD
│   ├── chr_atlas.py                 # vẽ atlas 512² (ô màu token, mặt anime, mặt nạ tô)
│   ├── chr_anim.py                  # bộ clip v2 tự dựng: đường cong, giải tiếp đất (FK), dáng đi không trượt chân
│   ├── chr_refine.py                # bo tròn hình khối pack (Catmull-Clark + siêu-elipxoit, xóa mặt bị che)
│   ├── chr_hair.py                  # dáng riêng từng kiểu tóc (lọn xoăn, bím, đuôi ngựa, chỏm nhọn, loe bob)
│   ├── render_previews.py           # contact sheet + MP4
│   ├── lint_models.mjs · glb.mjs · png.mjs · budgets.mjs
│   ├── schemas/model-manifest.schema.json
│   └── tests/*.test.mjs
├── assets/models/chr/textured/      # *.glb, chr_kit_a_albedo.png
├── assets/models/model_manifest.json
├── assets/models/licenses/kenney-mini-characters.txt
├── assets/LICENSES.md               # SỬA: dòng glob textured/** + dòng atlas MIT, trên dòng assets/models/**
├── scripts/player/avatar_builder.gd # SỬA (tích hợp): chọn model có texture, dự phòng
├── scripts/player/item_visual.gd    # SỬA (tích hợp): đường dẫn model có texture theo code
├── scripts/player/anim_driver.gd    # SỬA (tích hợp): clip mới, blend
├── resources/art/shaders/toon_textured.gdshader  # MỚI (tích hợp): cel + atlas + mặt nạ tô
└── tests/{unit,scene,perf}/…
Makefile                             # godot-models-build, godot-models-lint
.github/workflows/godot.yml          # SỬA: bước models-lint
```

**Structure Decision**: Công cụ Blender đặt cạnh công cụ asset khác của client (`tools/art/`, `tools/audio/`) nhưng thư mục riêng `tools/blender/` vì chạy bằng Python của Blender, không phải Godot; lint viết bằng Node (như `lint_audio.mjs`) để CI không cần Blender. Asset nhập ở thư mục con `textured/` để dòng glob của `LICENSES.md` tách khỏi asset tự làm `.res`.

## Phase 0: Research

[research.md](research.md): ứng viên pack, lý do chọn Kenney Mini Characters, kỹ thuật bo tròn/tô lại màu/rig/retarget đã thử, nguồn đã loại.

## Phase 1: Design & Contracts

- **Data model** → [data-model.md](data-model.md)
- **Contracts** → [contracts/README.md](contracts/README.md)
- **Quickstart** → [quickstart.md](quickstart.md)

### Module và tầng

| Tầng | Thành phần | Ghi chú |
|---|---|---|
| Công cụ dựng (ngoài game) | `tools/blender/*.py` | Chạy trên máy dựng asset; không vào bản build (exclude khỏi preset export) |
| Công cụ kiểm (CI) | `lint_models.mjs` + parser | Node thuần, đọc file nhị phân |
| domain (client, tích hợp) | `KidSkeleton` (tên xương, điểm neo), `ItemVisual` (đường dẫn model theo code) | Thuần, hiển thị |
| application (client) | `AvatarBuilder`, `AnimDriver` | Chọn model/clip, dự phòng, biểu cảm |
| presentation | `AvatarRig.tscn`, S02, Tủ đồ, RemotePlayer, NPC | Không logic mới trong scene |

### Tích hợp và phụ thuộc

- F068: `KidSkeleton`, clip sinh bằng code, mặt theo biểu cảm — giữ làm dự phòng; tên xương giữ nguyên.
- F070: `AvatarBuilder.apply()`, `ItemVisual`, `visual_fallback_used`; F096/F137: trang Giấy phép; F133: `check-build-size.mjs`, preset export (loại `tools/blender/` khỏi build).
- Không cần backend.

### Bảo mật, tenant, idempotency, audit

- Không thao tác server. Pack tải qua HTTPS từ nguồn đã liệt kê, xử lý như dữ liệu không tin cậy (ADR-0107 mục 4): không mở `.blend`, không chạy gì trong pack, Blender `--factory-startup --disable-autoexec`.

### Quan sát

- Telemetry client (tích hợp): số lần dùng dự phòng theo slot (đếm, không PII).

## Complexity Tracking

> Không có vi phạm.

| Vi phạm | Vì sao cần | Phương án đơn giản hơn bị loại vì |
|---|---|---|
