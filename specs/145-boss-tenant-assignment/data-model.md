# Data Model: F145 — Gán boss cho tenant qua API System Admin (ADR-0029)

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · Nguồn sự thật bảng: [DATABASE_DESIGN](../../docs/07-backend/DATABASE_DESIGN.md)

Feature không thêm bảng, cột hay migration. Mọi entity dưới đây **có sẵn**; F145 chỉ dùng thêm giá trị `resource_type = boss`.

## 1. Entity

### TenantResourceAssignment — `infra.tenant_resource_assignments` (Có sẵn, DB `eduworld_game`)

| Trường | Kiểu (ent / SQL) | Ràng buộc | Ghi chú |
|---|---|---|---|
| `assignment_id` | uuid | PK | |
| `resource_type` | `varchar(64)` | CHECK `tra_resource_type_ck` đã gồm `boss` (migration `20270101000103_f103_boss_coop.sql`) | F145 dùng `boss` |
| `resource_id` | uuid | NOT NULL | `boss_definitions.boss_id` (platform, `tenant_id` NULL) |
| `tenant_id` | uuid | NOT NULL | R8 |
| `assigned_by`, `assigned_at` | uuid, timestamptz | NOT NULL | System Admin |
| `deleted_at`, `deleted_by` | | UNIQUE `(resource_type, resource_id, tenant_id) WHERE deleted_at IS NULL` | Gỡ gán = soft-delete (R21) |

**Index**: `tra_tenant_idx (tenant_id, resource_type, resource_id) WHERE deleted_at IS NULL` (có sẵn) — `listBosses`/`BossAssigned` dùng.

### TenantDefaultAssignment — `platform.tenant_default_assignments` (Có sẵn, DB `eduworld_identity`)

| Trường | Kiểu (ent / SQL) | Ràng buộc | Ghi chú |
|---|---|---|---|
| `resource_type`, `resource_id`, `owner_module` | `varchar`, uuid, `varchar` | partial unique `(resource_type, resource_id) WHERE deleted_at IS NULL` | `boss` → `owner_module = game` |

### BossDefinition — `game.boss_definitions` (Có sẵn, F103)

Dữ liệu platform (`owner_scope = platform`), con trỏ `current_version_id` quyết định "đã publish" (gán chưa publish → `409 CONTENT_NOT_PUBLISHED`). Không đổi.

## 2. Vòng đời / trạng thái

| Từ | Thao tác | Tới |
|---|---|---|
| (không có dòng) | `assignToTenants` / gán mặc định khi `tenant.created` | active (`deleted_at IS NULL`) |
| active | `unassignFromTenants` | đã gỡ (`deleted_at`, `deleted_by`) |
| đã gỡ | `assignToTenants` lại | dòng active **mới** (partial unique cho phép) |

## 3. Quy tắc kiểm tra dữ liệu

- Chỉ boss platform đã publish mới gán được ([ADR-0029](../../docs/adr/ADR-0029-system-admin-gan-du-lieu-cho-tenant-va-clone-du-lieu-giua-te.md), F078-AC-21).
- `boss` không thuộc danh sách clone (R22).
- Bảng định tuyến `platformadmin.owners` phủ đủ enum `ResourceType` (test `TestRoutingCoversResourceTypeEnum`).

## 4. Event / outbox

| Event | Khi nào | Payload schema |
|---|---|---|
| `tenant_data.assigned` | Module identity sau khi facade game gán thành công (mỗi tenant mới) | `specs/events/payloads/identity/tenant_data.assigned.v1.schema.json` (owner F045, không đổi) |
| `tenant_data.unassigned` | Module identity sau khi facade game gỡ gán | `specs/events/payloads/identity/tenant_data.unassigned.v1.schema.json` (owner F045, không đổi) |
