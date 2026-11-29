# Contracts: F140 — Sân Chơi Bạn Bè 3D dựng bằng Blender trong Vườn Bạn Bè: model mô-đun CC0, bố cục đi lại được, ánh sáng bake

**Spec**: [../spec.md](../spec.md) · **Plan**: [../plan.md](../plan.md)

## 1. API (OpenAPI)

F140 không thêm hay đổi operation nào; không thêm `area_id` (sân chơi là một khu của `social_zone`).

| operationId / schema | Trường dùng | Dùng cho | Trạng thái |
|---|---|---|---|
| `POST /api/v1/game/world/areas/{area_id}:enter` (`social_zone`) | `spawn_point_id`, instance | Vào Vườn Bạn Bè như hiện nay | Có sẵn |

## 2. Internal API

| operationId | Gọi từ → tới | Spec | `x-allowed-callers` | Trạng thái |
|---|---|---|---|---|
| — | Không có | — | — | — |

## 3. Realtime (AsyncAPI)

| Message | Hướng | Trạng thái |
|---|---|---|
| Không thêm message. Ngồi (`seat`) chỉ hiển thị cục bộ; vị trí người chơi đồng bộ như cũ (`hub.snapshot.updated`) | — | Có sẵn |

## 4. Event (NATS)

| Event | Phát / tiêu thụ | Schema | Trạng thái |
|---|---|---|---|
| — | Không áp dụng | — | — |

## 5. JSON Schema / file dữ liệu client

| File | Schema | Kiểm bởi | Trạng thái |
|---|---|---|---|
| `src/game/assets/models/model_manifest.json` | `src/game/tools/blender/schemas/model-manifest.schema.json` (F138) | `lint_models.mjs` | Có từ F138; thêm `budget_class` môi trường nếu chưa có |
| `src/game/tools/blender/playground_recipe.json`, `playground_layout.json` | Kiểm trong `build_playground.py --check` và test bố cục | `build_playground.py`, `test_playground_walkable.gd` | Cần thêm |

## 6. Delta cần thực hiện

| Delta | Nơi | Ghi chú |
|---|---|---|
| Không có delta OpenAPI/AsyncAPI/event/seed | — | Khu trong `social_zone`, điểm neo F071 giữ nguyên |
| `budget_class` môi trường trong schema manifest + lint | `src/game/tools/blender/` | T004 |
| Câu hỏi mở F140-1 (trượt/đu có tương tác) | Feature sau (client; nếu có thưởng thì module `game`) | Ngoài phạm vi |
