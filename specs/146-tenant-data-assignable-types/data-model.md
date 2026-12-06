# Data Model: F146 — Đủ loại dữ liệu gán được ở "Dữ liệu tenant" của workspace D (ADR-0029)

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · Nguồn sự thật bảng: [DATABASE_DESIGN](../../docs/07-backend/DATABASE_DESIGN.md)

Feature **không** thêm bảng, cột, index hay migration. Mọi entity dưới đây có sẵn; F146 chỉ cho portal chọn thêm năm giá trị `resource_type` mà backend đã ghi được.

## 1. Entity

### TenantResourceAssignment — `infra.tenant_resource_assignments` (Có sẵn, một bảng trong database của mỗi module sở hữu)

| Trường | Kiểu (ent / SQL) | Ràng buộc | Ghi chú |
|---|---|---|---|
| `assignment_id` | uuid | PK | |
| `resource_type` | `varchar` (CHECK theo module) | `learning_material`, `activity` ở `eduworld_learning`; `shop_item`, `event_template` ở `eduworld_game`; `sticker_pack` ở `eduworld_chat` — các giá trị đã có trong CHECK của từng module | Không đổi |
| `resource_id` | uuid | NOT NULL | Bản ghi platform (`tenant_id` NULL) của bên sở hữu; game: `config_id` của `game.config_items` |
| `tenant_id` | uuid | NOT NULL | R8 |
| `assigned_by`, `assigned_at` | uuid, timestamptz | NOT NULL | System Admin |
| `deleted_at`, `deleted_by` | timestamptz, uuid | UNIQUE `(resource_type, resource_id, tenant_id) WHERE deleted_at IS NULL` | Gỡ gán = soft-delete (R21) |

### TenantDefaultAssignment — `platform.tenant_default_assignments` (Có sẵn, `eduworld_identity`)

Quy tắc "gán cho mọi tenant mới" (`apply_to_new_tenants`), `owner_module` theo bảng định tuyến `platformadmin`. Không đổi.

### ResourceType (enum contract, có sẵn)

Không đổi. Phân loại dùng ở portal sau F146:

| Nhóm | Giá trị | Bộ chọn "Gán cho tenant" | Bộ lọc Thùng rác |
|---|---|---|---|
| Learning | `curriculum`, `lesson`, `learning_material`, `question`, `question_set`, `assessment_blueprint`, `media`, `assignment`, `activity` | có (`learning_material`, `activity` mới) | có |
| Game | `challenge`, `boss`, `quest`, `minigame_config`, `item`, `shop_item`, `event_template` | có (`shop_item`, `event_template` mới) | có, trừ `boss` |
| Competition | `challenge_template`, `tournament_template` | có | có |
| Chat | `sticker_pack` | có (mới) | có |
| Identity | `school_settings`, `tenant_settings`, `user`, `student` | không (không phải dữ liệu platform) | có |

## 2. Vòng đời / trạng thái

| Từ | Thao tác | Tới |
|---|---|---|
| (không có dòng) | `assignToTenants` / gán mặc định khi `tenant.created` | active (`deleted_at IS NULL`) |
| active | `unassignFromTenants` | đã gỡ (`deleted_at`, `deleted_by`) |
| đã gỡ | `assignToTenants` lại | dòng active mới |

## 3. Quy tắc kiểm tra dữ liệu

- Bên sở hữu quyết định bản ghi nào gán được: game và chat chỉ gán bản đã publish (`409 CONTENT_NOT_PUBLISHED`); learning gán bản ghi platform còn sống, từ chối công cụ nghiên cứu hiệu quả (`422`). Portal không kiểm lại (R1).
- Không clone thêm loại nào (R22): `cloneAllowlist` không đổi.

## 4. Event / outbox

| Event | Khi nào | Payload schema |
|---|---|---|
| `tenant_data.assigned` | Module identity sau khi facade bên sở hữu gán (mỗi tenant mới) | `specs/events/payloads/identity/tenant_data.assigned.v1.schema.json` (owner F045, không đổi) |
| `tenant_data.unassigned` | Module identity sau khi facade bên sở hữu gỡ gán | `specs/events/payloads/identity/tenant_data.unassigned.v1.schema.json` (owner F045, không đổi) |
