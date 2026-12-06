# Contracts: F147 — Bài giao (`assignment`) không phải dữ liệu platform gán được cho tenant (ADR-0029)

**Spec**: [../spec.md](../spec.md) · **Plan**: [../plan.md](../plan.md)

## 1. API (OpenAPI)

| operationId | Method + path | Spec | Permission | Trạng thái |
|---|---|---|---|---|
| `assignToTenants` | `POST /api/v1/admin/tenant-assignments` (gateway nội bộ, `Idempotency-Key`) | `specs/openapi/eduworld-api.v1.yaml` → `modules/identity.v1.yaml` | `platform.tenant_data.assign` | Có sẵn (F045) — hành vi: `resource_type = assignment` → `422 VALIDATION_FAILED` (`resource_type`) do module identity trả (trước F147 do module learning trả); response `422` đã khai báo |
| `unassignFromTenants` | `DELETE /api/v1/admin/tenant-assignments` (`Idempotency-Key`) | như trên | `platform.tenant_data.assign` | Có sẵn (F045) — như trên |
| `listTenantAssignments` | `GET /api/v1/admin/tenant-assignments?resource_type=&resource_id=` | như trên | `platform.tenant_data.assign` | Có sẵn (F045) — như trên; response `422` **chưa** khai báo trước F147 (dù identity đã trả cho loại không gán được) → F147 khai báo thêm `422 ValidationFailed` (không breaking, Clarifications phiên triển khai) |
| `listTrash`, `restoreTrashItem`, `listTenantTrash`, `restoreTenantTrashItem`, `createTenantClone` | `/api/v1/admin/trash*`, `/api/v1/tenant/trash*`, `/api/v1/admin/tenant-clones` | như trên | có sẵn | Không đổi — vẫn nhận `assignment` |

Không có endpoint, permission, menu/action hay `x-portal-action` mới (danh mục portal ADR-0090 không đổi).

## 2. Facade giữa module (spec internal)

| operationId | Module gọi → module nhận | Spec | `x-allowed-callers` · `x-context-required` | Trạng thái |
|---|---|---|---|---|
| `applyTenantAssignments`, `revokeTenantAssignments`, `listResourceAssignments` | identity → learning | `specs/openapi/modules/learning.internal.v1.yaml` (+ `common/internal-common.v1.yaml`) | `[identity]` | Có sẵn (F020) — không đổi; với `assignment` vẫn `422` (F147-AC-05), sau F147 module identity không gọi với loại này |

## 3. Realtime (AsyncAPI)

| Message | Hướng | Trạng thái |
|---|---|---|
| — | Không có message mới | — |

## 4. Event (NATS)

| Event | Phát / Tiêu thụ | Payload schema | Trạng thái |
|---|---|---|---|
| `tenant_data.assigned` | identity phát | `specs/events/payloads/identity/tenant_data.assigned.v1.schema.json` | owner F045 — không đổi (không bao giờ phát cho `assignment`) |
| `tenant_data.unassigned` | identity phát | `specs/events/payloads/identity/tenant_data.unassigned.v1.schema.json` | owner F045 — không đổi |
| `tenant.created` | identity phát, consumer gán mặc định của identity tiêu thụ | có sẵn | owner F010 — không đổi — consumer bỏ qua quy tắc `assignment` cũ (F147-AC-06) |

## 5. JSON Schema nội dung

| Schema | Dùng để | Trạng thái |
|---|---|---|
| — | Không có schema mới | — |

## 6. Delta cần thực hiện

- **Chỉ mô tả + khai báo `422` cho `listTenantAssignments`, không breaking.** `components.schemas.ResourceType.description` ở `specs/openapi/eduworld-api.v1.yaml` (nguồn; chạy `node scripts/openapi/split-public.mjs` để sinh `modules/identity.v1.yaml`) và `specs/openapi/modules/common/internal-common.v1.yaml` thêm câu: "`assignment` (bài giao của nhà trường, dữ liệu tenant) chỉ dùng cho Thùng rác và clone, không gán cho tenant — gán/gỡ/xem gán trả `422` (F147)". Tập giá trị enum giữ nguyên.
- Mã sinh: `make gen MOD=identity` và `MOD=learning` nếu mô tả đi vào comment của kiểu sinh; `pnpm --filter @eduworld/portal gen` nếu `schema.gen.d.ts` mang mô tả; kiểm `make gen-check`.
- Kiểm: `make specs-lint`, `node scripts/specs/check-enums.mjs`, `node scripts/openapi/split-public.mjs --check`, `make specs-breaking` (oasdiff không báo breaking).
- Tài liệu sở hữu: [ADMIN_PORTAL §3.7](../../../docs/04-admin-portal/ADMIN_PORTAL.md#37-gán-dữ-liệu-cho-tenant-và-clone-giữa-tenant-adr-0029--chỉ-system-admin-workspace-d) (bài giao không gán được, chỉ clone giao bài mẫu) và [MULTITENANCY §10](../../../docs/06-architecture/MULTITENANCY.md#10-gán-và-clone-dữ-liệu-giữa-tenant-adr-0029) (chỉ dữ liệu platform gán được).
