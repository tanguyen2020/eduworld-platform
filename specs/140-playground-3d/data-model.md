# Data Model: F140 — Sân Chơi Bạn Bè 3D dựng bằng Blender trong Vườn Bạn Bè: model mô-đun CC0, bố cục đi lại được, ánh sáng bake

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · Nguồn sự thật bảng: [DATABASE_DESIGN](../../docs/07-backend/DATABASE_DESIGN.md)

## 1. Entity

Không áp dụng cho database — F140 không thêm bảng, cột, `area_id` hay contract server. Dữ liệu là file trong repo client:

| Thực thể | Nơi lưu | Trường chính | Ghi chú |
|---|---|---|---|
| `EnvModel` | `src/game/assets/models/{prop,env,veg}/textured/<category>_<name>_<variant>.glb` | mesh `_LOD0/_LOD1` (khi > 1k tam giác), collision `-col`/`-colonly`, material atlas zone, pivot đáy giữa (mô-đun: đầu đoạn) | `budget_class` ∈ `prop_small`, `prop_large`, `building`, `vegetation`, `terrain` |
| `ZoneAtlas` | `…/textured/env_playground_a_albedo.png` | RGB(A) lũy thừa 2, ô màu token + chi tiết vẽ bằng script | MIT (tự sinh) |
| `PlaygroundRecipe` | `src/game/tools/blender/playground_recipe.json` | `packs`, `models{<name>: {source pack/file hoặc first-party, budget_class, colors{<lớp>: <token>}, module_length_m, lod, collision}}` | Dữ liệu dựng |
| `PlaygroundLayout` | `src/game/tools/blender/playground_layout.json` | `origin`, `bounds`, `gate`, `fence[]` (mô-đun + góc), `paths[]`, `areas[]` (khu: cầu trượt, xích đu, …), `seats[]` (`seat_id`, transform), `scatter[]` (loài, vùng, mật độ theo preset) | Không nội dung học tập (R2); `seat_id` chỉ cục bộ |
| `ModelManifest` | `src/game/assets/models/model_manifest.json` | Như [F138 data-model](../138-textured-characters/data-model.md) | Thêm bản ghi môi trường |

## 2. Vòng đời / trạng thái

- Asset: `candidate` → `built` (`review.agent_checked`) → `approved` (`review.owner_approved`) → `integrated` (scene `social_zone`).
- Scene: góc sân chơi sinh bằng code (F094) giữ tới khi sân chơi mới tích hợp và owner duyệt; sau đó scene dùng sân chơi mới, công thức cũ còn trong `tools/art/` (dự phòng, `bake_art --check` vẫn chạy).

## 3. Quy tắc kiểm tra dữ liệu

- Như F138 (phủ file ↔ bản ghi, sha256, license, file cấm) + ngân sách theo `budget_class` từ PERFORMANCE_BUDGET §8.
- Mô-đun hàng rào/lối đi: bbox theo trục dài = `module_length_m` ± 1 mm; pivot ở đầu đoạn.
- Bố cục: khoảng trống ≥ `playground_min_clearance`, cổng ≥ 2 ×; không vật nào trong bán kính `interact_radius_default` của điểm neo F071 hay spawn.

## 4. Event / outbox

| Event | Vai trò | Ghi chú |
|---|---|---|
| — | Không áp dụng | Asset client, không domain event |
