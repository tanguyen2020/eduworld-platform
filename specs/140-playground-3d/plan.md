# Implementation Plan: F140 — Sân Chơi Bạn Bè 3D dựng bằng Blender trong Vườn Bạn Bè: model mô-đun CC0, bố cục đi lại được, ánh sáng bake

**Branch**: `140-playground-3d` · **Date**: 2026-11-29 · **Spec**: [spec.md](spec.md)

## Summary

Dựng **Sân Chơi Bạn Bè** — khu có hàng rào phía đông Vườn Bạn Bè (`social_zone`) — từ model mô-đun: tải pack CC0 (Kenney Nature/City/Furniture…, Quaternius Nature/Stylized…) theo [research.md](research.md), chuẩn hóa bằng script Blender 4.5 LTS headless (pipeline chung với F138: `lib/eduworld_blender.py`), tô lại màu từ token vào một atlas zone, LOD, collision `-col`; thiết bị chơi và cổng vòm không có trong pack dựng bằng script first-party (MIT) khối bo tròn. Mỗi phần tử một `.glb` dưới `assets/models/{prop,env,veg}/textured/`, có bản ghi `model_manifest.json` và qua `lint_models.mjs` (thêm `budget_class` môi trường). Công thức bố cục `playground_layout.json` (vị trí khu, hàng rào theo mô-đun, cổng, lối đi, điểm `seat`, vùng rải cây) dùng cho ảnh xem trước toàn cảnh trong Blender và, ở bước tích hợp Godot, cho scene `social_zone` (phần làm tay phía trên marker F071): đặt model, MultiMesh cây/hoa, navmesh, `LightmapGI` bake, sương token, test đi lại và benchmark.

## Technical Context

| Mục | Giá trị |
|---|---|
| Language/Version | Python 3.11 trong Blender 4.5 LTS; Node 20+ (lint/test); GDScript static typing (tích hợp) |
| Primary Dependencies | Pipeline + lint của F138 (`tools/blender/`); `social_zone` scene + `zone_social_art.gd` (F094), `ZoneKit`; `gen_greybox_zones.mjs`, `zone_lint.gd` (F071); `Interactable` kind `seat`; clip `sit` (F138); `ZoneBenchmark.tscn`; `check-build-size.mjs` (F133) |
| Storage | File trong repo: `.glb`, atlas `.png`, `model_manifest.json`, `licenses/*.txt`, công thức bố cục; lightmap `.exr/.lmbake` trong gói vùng khi tích hợp |
| Testing | `node --test src/game/tools/blender/tests/` (lint + test mô-đun ghép lưới + asset thật); GdUnit4 headless: test đi lại (navmesh lưới 1 m, bot 10 phút), collision không chắn điểm neo, `seat`, sức chứa 40; `gen_greybox_zones.mjs --check`, `zone_lint.gd`; parity renderer; `ZoneBenchmark --area=social_zone` |
| Target Platform | Web, Android, iOS (ADR-0101) |
| Project Type | công cụ asset + asset client + tích hợp scene Godot |
| Performance Goals | `social_zone` ≤ `scene_budget_zone`; ≥ 30 FPS tầm trung; gói vùng ≤ 40 MB |
| Constraints | AGENTS R1, R2, R17, R28, R32, R33; ADR-0047, ADR-0057, ADR-0103, ADR-0107 |
| Scale/Scope | ~25–40 model (thiết bị 6–8, hàng rào/lối đi mô-đun 8–10, ghế/bàn 3–4, cây/bụi/hoa/đá 10–15, đèn/biển/cổng 3–4), một atlas zone, một khu ~15 × 15 m |

## Constitution Check

*GATE: phải đạt trước Phase 0 và kiểm lại sau Phase 1.* Câu hỏi gate ở [constitution](../../.specify/memory/constitution.md).

| Điều | Kết quả | Ghi chú |
|---|---|---|
| I Spec trước, code sau | ✅ | Spec Ready; ADR-0107 Accepted; không delta contract (không `area_id`, API, seed mới); không chạm nội dung deferred |
| II Ranh giới module, Clean Architecture + CQRS | ✅ | Chỉ client + công cụ asset; `seat` hiển thị cục bộ, không logic trong scene |
| III Cô lập tenant, an toàn dữ liệu | ✅ | Không dữ liệu tenant/học sinh mới, không API |
| IV Server-authoritative | ✅ | Không phần thưởng/điểm; điểm neo và khám phá giữ nguyên, server kiểm như cũ |
| V Xác thực, phân quyền | ✅ | Không endpoint mới |
| VI An toàn trẻ em | ✅ | Thiết bị an toàn, không chữ/biểu tượng (F140-AC-07); không lộ danh tính; không dark pattern |
| VII Một nguồn sự thật, cấu hình | ✅ | Vị trí/bố cục ở WORLD_DESIGN §4.1, ánh sáng WORLD_RENDERING §7, pipeline §8.5, ngân sách PERFORMANCE_BUDGET; tham số mới `playground_min_clearance`, `lightmap_texel_size` trong CONFIG_DEFAULTS |
| VIII UI tách logic, token | ✅ | Màu từ token (R32); không UI mới |
| IX Test có bằng chứng | ✅ | Mỗi F140-AC có test (bảng dưới), test viết trước và FAIL; fixture tự sinh gắn nhãn TEST DOUBLE; owner duyệt ảnh |

### AC → test

| AC | Test |
|---|---|
| F140-AC-01, AC-03, AC-04, AC-05, AC-06 | `src/game/tests/scene/world/test_playground_walkable.gd` (navmesh lưới 1 m tới được từ cổng, khoảng trống ≥ `playground_min_clearance`, bot 10 phút, 40 nhân vật, `seat`, collision không chắn điểm neo) + `gen_greybox_zones.mjs --check` + `zone_lint.gd` |
| F140-AC-02, AC-07 | `test_playground_walkable.gd` (đủ khu theo công thức bố cục) + ảnh xem trước + `zone_lint.gd` |
| F140-AC-08 | `src/game/tools/blender/tests/modules.test.mjs` (đầu đoạn hàng rào/lối đi khớp lưới mô-đun ± 1 mm, đọc bbox GLB) |
| F140-AC-09…AC-11 | `lint_models.mjs` + `tools/blender/tests/assets.test.mjs` (môi trường: trục, pivot, LOD, material, màu token) + manifest `packs` |
| F140-AC-12 | TC-UI-007 parity Mobile/Compatibility `social_zone` + bake thành công trong editor |
| F140-AC-13, AC-15 | `tests/perf/ZoneBenchmark.tscn --area=social_zone` (Mobile + Compatibility), thiết bị lab |
| F140-AC-14 | Ảnh/MP4 trong `screenshots/` + review agent + owner |
| F140-AC-16 | `check-build-size.mjs` gói `social_zone` |

## Project Structure

### Documentation (feature này)

```text
specs/140-playground-3d/
├── spec.md · plan.md · research.md · data-model.md · quickstart.md · tasks.md
├── contracts/README.md
├── checklists/requirements.md
└── screenshots/            # contact sheet model, toàn cảnh, ảnh trong game (owner duyệt)
```

### Source Code (repository)

```text
src/game/
├── tools/blender/
│   ├── build_playground.py          # nhập pack môi trường, chuẩn hóa, tô lại màu, LOD, collision; dựng thiết bị first-party
│   ├── playground_recipe.json       # nguồn → model, ánh xạ màu → token, mô-đun hàng rào/lối đi
│   ├── playground_layout.json       # bố cục khu (dùng cho ảnh toàn cảnh và scene)
│   └── tests/modules.test.mjs
├── assets/models/{prop,env,veg}/textured/*.glb, env_playground_a_albedo.png
├── assets/models/model_manifest.json · licenses/<pack>.txt
├── scenes/world/zones/social_zone/Zone.tscn   # SỬA (tích hợp): khu sân chơi, navmesh, LightmapGI
├── tools/art/zone_social_art.gd               # SỬA (tích hợp): bỏ góc sân chơi cũ khỏi bố cục/BLOCKED, giữ công thức làm dự phòng
└── tests/{scene/world,perf}/…
```

**Structure Decision**: Dùng chung pipeline/lint/manifest của F138 (một công cụ cho mọi asset nhập); công thức bố cục là dữ liệu JSON để cả Blender (ảnh toàn cảnh) và bước tích hợp Godot dùng cùng một nguồn vị trí.

## Phase 0: Research

[research.md](research.md): vị trí (đã chọn khu của Vườn Bạn Bè), pack ứng viên, kỹ thuật mô-đun/màu/ánh sáng.

## Phase 1: Design & Contracts

- **Data model** → [data-model.md](data-model.md)
- **Contracts** → [contracts/README.md](contracts/README.md)
- **Quickstart** → [quickstart.md](quickstart.md)

### Module và tầng

| Tầng | Thành phần | Ghi chú |
|---|---|---|
| Công cụ dựng | `build_playground.py`, công thức | Ngoài bản build |
| Công cụ kiểm | `lint_models.mjs`, `modules.test.mjs` | CI |
| presentation (client) | `social_zone/Zone.tscn` (model, MultiMesh, navmesh, LightmapGI, `seat`) | Chỉ dữ liệu, script có sẵn (`interactable.gd`) |

### Tích hợp và phụ thuộc

- F094: bố cục Vườn Bạn Bè (`zone_social_art.gd` `LAYOUT`/`BLOCKED`) — khu phía đông nhường cho sân chơi; điểm neo F071 giữ nguyên.
- F138: pipeline, manifest, lint, clip `sit`. F133: size-check gói vùng.
- Không cần backend.

### Bảo mật, tenant, idempotency, audit

- Không thao tác server. Pack xử lý như dữ liệu không tin cậy (ADR-0107 mục 4); không mở `.blend` của Quaternius.

### Quan sát

- Không telemetry mới (FPS/zone đã có).

## Complexity Tracking

> Không có vi phạm.

| Vi phạm | Vì sao cần | Phương án đơn giản hơn bị loại vì |
|---|---|---|
