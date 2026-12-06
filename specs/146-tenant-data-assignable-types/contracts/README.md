# Contracts: F146 — Đủ loại dữ liệu gán được ở "Dữ liệu tenant" của workspace D (ADR-0029)

**Spec**: [../spec.md](../spec.md) · **Plan**: [../plan.md](../plan.md)

## 1. API (OpenAPI)

| operationId | Method + path | Spec | Permission | Trạng thái |
|---|---|---|---|---|
| `assignToTenants` | `POST /api/v1/admin/tenant-assignments` (gateway nội bộ, `Idempotency-Key`) | `specs/openapi/eduworld-api.v1.yaml` → `modules/identity.v1.yaml` | `platform.tenant_data.assign` | Có sẵn (F045) — enum `ResourceType` đã có cả năm loại |
| `unassignFromTenants` | `DELETE /api/v1/admin/tenant-assignments` (`Idempotency-Key`) | như trên | `platform.tenant_data.assign` | Có sẵn (F045) |
| `listTenantAssignments` | `GET /api/v1/admin/tenant-assignments?resource_type=&resource_id=` | như trên | `platform.tenant_data.assign` (action `action.platform_admin.tenant_data.view`) | Có sẵn (F045) |
| `listCmsLearningMaterials`, `listCmsActivities` | `GET /api/v1/cms/learning/learning-materials`, `GET /api/v1/cms/learning/activities` | `modules/learning.v1.yaml` | `learning_content.read` | Có sẵn — chỉ dùng để lấy mã bản ghi khi kiểm (quickstart), portal F146 không gọi |
| `listGameConfigs` | `GET /api/v1/game-admin/{config_type}` (`shop-items`, `event-templates`, `sticker-packs`) | `specs/openapi/eduworld-api.v1.yaml` (`GameConfigType`; mục chat do module chat phục vụ) | quyền đọc cấu hình game/chat có sẵn | Có sẵn — như trên |

Không có endpoint mới, permission mới, menu/action mới hay `x-portal-action` mới (danh mục portal ADR-0090 không đổi).

## 2. Facade giữa module (spec internal)

| operationId | Module gọi → module nhận | Spec | `x-allowed-callers` · `x-context-required` | Trạng thái |
|---|---|---|---|---|
| `applyTenantAssignments`, `revokeTenantAssignments`, `listResourceAssignments` | identity → learning | `specs/openapi/modules/learning.internal.v1.yaml` (+ `common/internal-common.v1.yaml`) | `[identity]` | Có sẵn (F020) — nhận `learning_material`, `activity` |
| như trên | identity → game | `specs/openapi/modules/game.internal.v1.yaml` | `[identity]` | Có sẵn (F078) — nhận `shop_item`, `event_template` |
| như trên | identity → chat | `specs/openapi/modules/chat.internal.v1.yaml` | `[identity]` | Có sẵn (F082) — nhận `sticker_pack` |

## 3. Realtime (AsyncAPI)

| Message | Hướng | Trạng thái |
|---|---|---|
| — | Không có message mới | — |

## 4. Event (NATS)

| Event | Phát / Tiêu thụ | Payload schema | Trạng thái |
|---|---|---|---|
| `tenant_data.assigned` | identity phát | `specs/events/payloads/identity/tenant_data.assigned.v1.schema.json` | owner F045 — không đổi |
| `tenant_data.unassigned` | identity phát | `specs/events/payloads/identity/tenant_data.unassigned.v1.schema.json` | owner F045 — không đổi |

## 5. JSON Schema nội dung

| Schema | Dùng để | Trạng thái |
|---|---|---|
| — | Không có schema mới | — |

## 6. Delta cần thực hiện

- **Không có delta contract.** Enum `ResourceType` (public, `identity.v1.yaml`, `internal-common`) đã có `learning_material`, `activity`, `shop_item`, `event_template`, `sticker_pack`; `schema.gen.d.ts` của portal đã sinh từ enum đó.
- Kiểm (không đổi kết quả): `node scripts/specs/check-enums.mjs`, `node scripts/openapi/split-public.mjs --check`, `pnpm --filter @eduworld/portal gen:check` (nếu có thay đổi ở `main` từ F145).
- Delta duy nhất ngoài code: tài liệu sở hữu [ADMIN_PORTAL §3.7](../../../docs/04-admin-portal/ADMIN_PORTAL.md#37-gán-dữ-liệu-cho-tenant-và-clone-giữa-tenant-adr-0029--chỉ-system-admin-workspace-d) (thêm học liệu, mặt hàng Shop, template sự kiện, sticker pack vào danh sách gán được; sticker pack xem/gỡ gán ở workspace D) và §3.8 (vì sao `boss` không có ở Thùng rác).
