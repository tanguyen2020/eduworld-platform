# Data Model: F147 — Bài giao (`assignment`) không phải dữ liệu platform gán được cho tenant (ADR-0029)

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · Nguồn sự thật bảng: [DATABASE_DESIGN](../../docs/07-backend/DATABASE_DESIGN.md)

Feature **không** thêm hay sửa bảng, cột, index, CHECK hay migration, và không có migration dữ liệu. Các entity dưới đây có sẵn; F147 chỉ đổi quy tắc "loại nào gán được" ở domain `platformadmin` của module identity.

## 1. Entity

### Assignment — `lms.assignments` (Có sẵn, `eduworld_learning`, loại T)

| Trường | Kiểu | Ràng buộc | Ghi chú |
|---|---|---|---|
| `assignment_id` | uuid | PK | |
| `tenant_id` | uuid | NOT NULL, RLS | Căn cứ quyết định: không tồn tại bài giao platform (`tenant_id` NULL) nên không có gì để gán (ADR-0029 mục 1) |
| `school_id`, `subject_id`, `created_by`, `created_by_role` | | NOT NULL | Người tạo `school_admin`/`academic_manager`/`system_admin` (thao tác thay trên tenant đích, SCHOOL_LMS §4.1) |

Chi tiết đầy đủ: [data-model F041](../041-school-assignments/data-model.md), [DATABASE_DESIGN §2.14](../../docs/07-backend/DATABASE_DESIGN.md#214-lms-t--db-eduworld_learning).

### TenantResourceAssignment — `infra.tenant_resource_assignments` (Có sẵn, `eduworld_learning`)

| Trường | Kiểu | Ràng buộc | Ghi chú |
|---|---|---|---|
| `resource_type` | `varchar` | CHECK `tra_resource_type_ck` (có `assignment`) | Không bao giờ có dòng `assignment` (learning chưa từng nhận, identity chặn sau F147); CHECK không thu hẹp trong F147 (R12) |

### TenantDefaultAssignment — `platform.tenant_default_assignments` (Có sẵn, `eduworld_identity`)

| Trường | Kiểu | Ràng buộc | Ghi chú |
|---|---|---|---|
| `resource_type`, `resource_id`, `owner_module` | | partial unique `(resource_type, resource_id) WHERE deleted_at IS NULL` | Sau F147 không nhận dòng mới `resource_type = assignment`; dòng cũ (nếu có) giữ nguyên, consumer `tenant.created` bỏ qua (F147-AC-06) |

### ResourceType (enum contract, có sẵn)

Giá trị không đổi. Ngữ nghĩa theo thao tác sau F147:

| Giá trị | Module sở hữu | Gán cho tenant | Clone | Thùng rác |
|---|---|---|---|---|
| `assignment` | learning | **không** (dữ liệu tenant — F147) | có trong allowlist (hiện thực ở spec sau) | có trong bộ lọc (hiện thực ở spec sau) |
| `school_settings`, `tenant_settings`, `user`, `student` | identity | không (không phải dữ liệu platform) | settings: có · `user`/`student`: không | có |
| Mọi giá trị còn lại | learning/game/competition/chat | có | theo `cloneAllowlist` | theo bên sở hữu |

## 2. Vòng đời / trạng thái

| Từ | Thao tác | Tới |
|---|---|---|
| (yêu cầu `assignToTenants`/`unassignFromTenants`/`listTenantAssignments`, `resource_type = assignment`) | module identity kiểm quyền → kiểm loại | `422 VALIDATION_FAILED` (`resource_type`), không trạng thái nào đổi |
| quy tắc mặc định `assignment` cũ (nếu có) | `tenant.created` | bỏ qua, WARN; quy tắc giữ nguyên |

## 3. Quy tắc kiểm tra dữ liệu

- `platformadmin.Assignable(rt)` đúng khi và chỉ khi `rt` có module sở hữu, module đó không phải identity, và `rt` không thuộc tập loại chỉ của tenant (`assignment`).
- Thứ tự trong use case: kiểm quyền System Admin → kiểm `Assignable` → (mới tới) giải tenant, gọi facade, ghi.
- Không thay đổi quy tắc clone (`cloneAllowlist` giữ `assignment`; R22 áp khi clone được hiện thực).

## 4. Event / outbox

| Event | Khi nào | Payload schema |
|---|---|---|
| `tenant_data.assigned` | Không bao giờ cho `resource_type = assignment` (F147-AC-02) | `specs/events/payloads/identity/tenant_data.assigned.v1.schema.json` (owner F045, không đổi) |
| `tenant_data.unassigned` | Không bao giờ cho `resource_type = assignment` (F147-AC-03) | `specs/events/payloads/identity/tenant_data.unassigned.v1.schema.json` (owner F045, không đổi) |
