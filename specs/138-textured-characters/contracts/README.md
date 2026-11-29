# Contracts: F138 — Nhân vật model có texture dựng bằng Blender từ pack CC0: slot tùy biến, rig `kid_base`, atlas, LOD, bộ clip đầy đủ

**Spec**: [../spec.md](../spec.md) · **Plan**: [../plan.md](../plan.md)

## 1. API (OpenAPI)

F138 không thêm hay đổi operation nào. Client tiếp tục đọc:

| operationId / schema | Trường dùng | Dùng cho | Trạng thái |
|---|---|---|---|
| `getGameProfile` / `AvatarConfig` (`specs/openapi/modules/game.v1.yaml`) | `body_type`, `skin_tone`, `hair`, `outfit`, `accessories[]`, `emote_slots[]` | Chọn model có texture theo mã item | Có sẵn |
| `getCharacterCatalog` / item catalog | `item_id`, `equip_slot`, `default_item_ids` | Item mặc định khi thiếu visual | Có sẵn |

## 2. Internal API

| operationId | Gọi từ → tới | Spec | `x-allowed-callers` | Trạng thái |
|---|---|---|---|---|
| — | Không có (chỉ client + công cụ asset) | — | — | — |

## 3. Realtime (AsyncAPI)

| Message | Hướng | Trạng thái |
|---|---|---|
| Không thêm message. `hub.player.joined` / `hub.player.appearance_changed` (`avatar_config`) và `hub.player.emoted` giữ nguyên | server → client | Có sẵn |

## 4. Event (NATS)

| Event | Phát / tiêu thụ | Schema | Trạng thái |
|---|---|---|---|
| — | Không áp dụng | — | — |

## 5. JSON Schema / file dữ liệu client

| File | Schema | Kiểm bởi | Trạng thái |
|---|---|---|---|
| `src/game/assets/models/model_manifest.json` | `src/game/tools/blender/schemas/model-manifest.schema.json` (mọi chuỗi có `maxLength`/`pattern`/`enum`, R28) | `lint_models.mjs` | Cần thêm (T004) |
| `src/game/tools/blender/chr_recipe.json` | Kiểm trong `build_characters.py` (khóa bắt buộc, token tồn tại) | `build_characters.py --check` | Cần thêm (T010) |

Schema là công cụ asset nội bộ của client, không phải contract API, nên đặt cạnh tool (không trong `specs/schemas/`) — như F137.

## 6. Delta cần thực hiện

| Delta | Nơi | Ghi chú |
|---|---|---|
| Không có delta OpenAPI/AsyncAPI/event | — | Asset trình bày; item catalog, slot, `AvatarConfig` giữ nguyên |
| Thêm JSON Schema manifest | `src/game/tools/blender/schemas/` | T004 |
| Dòng `LICENSES.md` cho `assets/models/*/textured/**` + atlas MIT | client | T005 |
| Câu hỏi mở F138-1 (slot `top`/`bottom`/`shoes`) | Feature sau, module `game` + INVENTORY_ECONOMY §2 | Ngoài phạm vi |
