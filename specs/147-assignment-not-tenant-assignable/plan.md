# Implementation Plan: F147 — Bài giao (`assignment`) không phải dữ liệu platform gán được cho tenant (ADR-0029)

**Branch**: `147-assignment-not-tenant-assignable` · **Date**: 2026-12-06 · **Spec**: [spec.md](spec.md)

## Summary

Bài giao (`lms.assignments`) là dữ liệu tenant (`tenant_id NOT NULL`), không bao giờ là dữ liệu platform, nên không gán được (ADR-0029 mục 1, Clarifications 2026-12-06). Module identity: `platformadmin.Assignable` trả `false` cho `assignment` (thêm một tập "loại chỉ của tenant" cạnh bảng `owners`, giữ `Owner`/`Clonable`), nên ba use case `AssignToTenants`, `UnassignFromTenants`, `ListTenantAssignments` trả `422 VALIDATION_FAILED` trên `resource_type` trước mọi lời gọi facade và mọi ghi (kể cả quy tắc `apply_to_new_tenants`). Module learning: không đổi mã, thêm test khóa `422` của facade. Portal: bỏ `assignment` khỏi `ASSIGNABLE_TYPES`, đổi test chống lệch của F146 thành enum trừ bốn loại identity và `assignment`. Contract: chỉ sửa mô tả `ResourceType` (không breaking). Cập nhật ADMIN_PORTAL §3.7 và MULTITENANCY §10 (bài giao không gán được, chỉ clone).

## Technical Context

| Mục | Giá trị |
|---|---|
| Language/Version | Go ≥ 1.24 (module identity, test learning) · TypeScript (React 18, Vite — portal) |
| Primary Dependencies | `src/backend/pkg/problem`, `pkg/modcall`, `pkg/outbox` (có sẵn) · Vitest, `js-yaml` (test chống lệch có sẵn) |
| Storage | Không đổi; không migration. Đọc kiểm: `platform.tenant_default_assignments` (`eduworld_identity`), `infra.tenant_resource_assignments` (`eduworld_learning`) |
| Testing | go test unit (`platformadmin`, use case identity với fake facade TEST DOUBLE) · integration testcontainers (identity `platform_admin_assign_integration_test.go`, learning `assignment_apply_test.go`; một tiến trình mỗi lần, ≤ 6 core) · Vitest portal (MOCK backend có nhãn) |
| Target Platform | Linux container `core-api` (identity + learning), `worker` (consumer `tenant.created`, profile `events`) · trình duyệt (portal) |
| Project Type | modular monolith backend + web app `src/cms/frontend/apps/portal` |
| Performance Goals | Không đổi — yêu cầu `assignment` dừng sớm hơn (không gọi facade) |
| Constraints | AGENTS R1, R7, R12, R14, R20, R21, R29, R33, R34 · ADR-0027, ADR-0028, ADR-0029, ADR-0074, ADR-0095 |
| Scale/Scope | 1 giá trị enum đổi ngữ nghĩa "gán được"; 3 use case identity; 1 hằng portal; 2 tài liệu sở hữu |

## Constitution Check

*GATE: phải đạt trước Phase 0 và kiểm lại sau Phase 1.* Câu hỏi gate ở [constitution](../../.specify/memory/constitution.md).

| Điều | Kết quả | Ghi chú |
|---|---|---|
| I Spec trước, code sau | ✅ | spec Ready, quyết định chính [Confirmed] theo ADR-0029/DATABASE_DESIGN/SCHOOL_LMS; delta contract (mô tả `ResourceType`) là task Phase 2 trước code; không chạm nội dung deferred; clone/Thùng rác bài giao để ngoài (R34) |
| II Ranh giới module, Clean Architecture + CQRS | ✅ | Quy tắc nằm ở domain `platformadmin` của module identity (Go thuần); use case command/query chỉ gọi hàm domain; module learning không đổi mã; không import chéo `internal`, facade giữ nguyên `x-allowed-callers: [identity]` |
| III Cô lập tenant, an toàn dữ liệu | ✅ | Không bảng/truy vấn mới; không hard-delete, không migration dữ liệu; quy tắc mặc định cũ (nếu có) giữ nguyên, consumer bỏ qua (R12, R21) |
| IV Server-authoritative | ✅ | Backend quyết định loại gán được; portal chỉ bỏ lựa chọn; thao tác gán vẫn idempotent + audit (R10), yêu cầu bị từ chối không ghi gì |
| V Xác thực, phân quyền | ✅ | Kiểm `platform.tenant_data.assign` (System Admin) trước kiểm loại; role khác → `403` + `authz.denied` (F147-AC-04); route `/admin/*` chỉ gateway nội bộ (không đổi) |
| VI An toàn trẻ em | ✅ | Không dữ liệu học sinh/chat mới; log WARN của consumer chỉ có `resource_type` + mã lỗi (R14) |
| VII Một nguồn sự thật, cấu hình | ✅ | "Gán được" định nghĩa một chỗ (`platformadmin.Assignable`); portal + test chống lệch suy ra; tài liệu sở hữu ADMIN_PORTAL §3.7/MULTITENANCY §10 cập nhật cùng MR; không tham số mới; không mã FR mới |
| VIII UI tách logic, token | ✅ | Chỉ đổi hằng lựa chọn; không chuỗi/màu mới |
| IX Test có bằng chứng | ✅ | Test viết trước và đỏ trước code (unit `Assignable`, use case `422` không gọi facade, Vitest chống lệch); mỗi F147-AC có task test; fake facade/MOCK backend gắn nhãn |

## Project Structure

### Documentation (feature này)

```text
specs/147-assignment-not-tenant-assignable/
├── spec.md
├── plan.md              # file này
├── data-model.md
├── quickstart.md
├── contracts/README.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository)

```text
specs/openapi/eduworld-api.v1.yaml                                    # mô tả ResourceType: assignment không gán (nguồn; split-public sinh identity.v1.yaml)
specs/openapi/modules/common/internal-common.v1.yaml                  # mô tả ResourceType (cùng câu)
src/backend/modules/identity/
├── internal/domain/platformadmin/routing.go                         # tenantOnly = {"assignment"}; Assignable loại trừ
├── internal/domain/platformadmin/platformadmin_test.go              # TestRoutingAssignment + bảng Assignable theo enum (F147-AC-01)
├── internal/application/command/platform_admin_assign_test.go       # mới: 422 trước facade/ghi cho assign/unassign (F147-AC-02, AC-03, AC-04)
├── internal/application/query/platform_admin_assign_test.go         # mới: 422 trước facade cho list (F147-AC-03)
└── tests/integration/platform_admin_assign_integration_test.go      # case assignment (422, không dòng default/outbox) + quy tắc cũ khi tenant.created (F147-AC-02, AC-06)
src/backend/modules/learning/tests/integration/assignment_apply_test.go   # case facade assignment → 422, không dòng gán (F147-AC-05)
src/cms/frontend/apps/portal/src/workspaces/platform-admin/
├── api/assignments.ts                                                # ASSIGNABLE_TYPES − assignment
├── limits.test.ts                                                    # tập chống lệch: enum − {identity 4, assignment} (F147-AC-07, AC-09)
└── __tests__/TenantDataAssignmentType.test.tsx                       # mới: link sâu assignment không gọi API (F147-AC-08)
docs/04-admin-portal/ADMIN_PORTAL.md                                  # §3.7: bài giao không gán được, chỉ clone
docs/06-architecture/MULTITENANCY.md                                  # §10: chỉ dữ liệu platform gán được; bài giao là dữ liệu tenant
```

**Structure Decision**: Một thay đổi hành vi ở domain identity (một hàm), một ở portal (một hằng); phần còn lại là test, mô tả contract và tài liệu. Không thêm operation, bảng, permission, menu/action, nhãn dịch, event. Tên file test mới là đề xuất; nếu module đã có file test cùng use case thì thêm case vào file đó.

## Phase 0: Research

Không cần `research.md`. Kiểm mã và tài liệu trên `main` `3e956dea`:

| Nơi | Hiện trạng `assignment` | Sau F147 |
|---|---|---|
| ADR-0029 mục 1 | Chỉ dữ liệu `tenant_id = NULL`, `owner_scope = platform` gán được | Không đổi (căn cứ) |
| `lms.assignments` (migration `20261216000001_f041_assignments.sql`, DATABASE_DESIGN §2.14) | Bảng T, `tenant_id uuid NOT NULL` — không có bài giao platform | Không đổi |
| ADMIN_PORTAL §3.7 | Danh sách gán không có bài giao; "giao bài mẫu" chỉ ở Clone | Ghi rõ "bài giao không gán được" |
| DATABASE_DESIGN §2.17 | Tài nguyên gán được của learning không có bài giao | Không đổi |
| identity `platformadmin.owners` | `assignment → learning`, `Assignable = true`, `Clonable = true` | `Assignable = false`, phần còn lại giữ |
| identity `AssignToTenants` | `apply_to_new_tenants` + `tenant_ids` rỗng lưu quy tắc mặc định không qua learning | `422` trước mọi ghi |
| learning `Registry.Assignable` | Không có `assignment` → `422` "cannot be assigned yet" | Không đổi mã; test khóa |
| learning `Registry.Get` (Thùng rác, clone) | Không có `assignment` | Ngoài phạm vi (spec sau) |
| learning CHECK `tra_resource_type_ck` | Cho phép `assignment` | Không đổi (R12) |
| portal `ASSIGNABLE_TYPES` | Có `assignment` | Bỏ |
| portal `TRASH_TYPES`, `TENANT_TRASH_TYPES`, `CLONABLE_TYPES` | Có `assignment` | Không đổi |
| consumer `tenant.created` (`ApplyDefaultAssignments`) | Bỏ qua quy tắc khi bên sở hữu trả `4xx` (WARN) | Không đổi; test với quy tắc `assignment` cũ |

## Phase 1: Design & Contracts

- **Data model** → [data-model.md](data-model.md)
- **Contracts** → [contracts/README.md](contracts/README.md)
- **Quickstart** (cách chạy và kiểm) → [quickstart.md](quickstart.md)

### Module và tầng

| Tầng | Thành phần | Ghi chú |
|---|---|---|
| domain | identity `platformadmin`: `tenantOnly` (tập loại chỉ của tenant, hiện chỉ `assignment`), `Assignable(rt) = owner tồn tại ∧ owner ≠ identity ∧ rt ∉ tenantOnly` | Go thuần; comment nêu ADR-0029 mục 1 + DATABASE_DESIGN §2.14 |
| application | identity `AssignToTenants`, `UnassignFromTenants` (command), `ListTenantAssignments` (query) | Không đổi mã: đã gọi `platformadmin.Assignable` sau kiểm quyền, trước `asPlatform`/facade/`UoW` — test chứng minh |
| application | identity `ApplyDefaultAssignments` | Không đổi: bỏ qua quy tắc khi facade trả `4xx`; tùy chọn hiện thực kiểm `Assignable` trước khi gọi facade nếu test F147-AC-06 cần (WARN cùng nội dung) |
| infrastructure | identity `OwnerServiceGateway` · learning facade | Không đổi |
| presentation | portal `TenantDataPage` (bộ chọn + link sâu) | Chỉ đổi `ASSIGNABLE_TYPES` |

### Tích hợp và phụ thuộc

- Feature phụ thuộc: F041, F045, F057, F146 (Done trước F147) · Facade (có sẵn, không đổi): identity → learning `applyTenantAssignments`, `revokeTenantAssignments`, `listResourceAssignments` · Event (owner F045, không đổi): `tenant_data.assigned`, `tenant_data.unassigned` — F147 bảo đảm không phát cho `assignment`.
- Thứ tự: contract (mô tả) → identity (domain + test) → learning (test) → portal → tài liệu. Không có thứ tự module nhận → module gọi vì facade không đổi.

### Bảo mật, tenant, idempotency, audit

- Kiểm quyền System Admin trước kiểm loại (F147-AC-04) — đúng thứ tự hiện có, test khóa.
- Yêu cầu bị từ chối không ghi dòng gán, quy tắc mặc định, outbox, audit `tenant_data.*`; audit `authz.denied` chỉ cho `403` (không đổi).
- Không đổi permission, route, `Idempotency-Key`.

### Quan sát

- Không metric/span mới. Log WARN có sẵn của consumer gán mặc định (`default assignment skipped`, thuộc tính `resource_type`, `code`) — không PII (R14).

## Complexity Tracking

> Không có ⚠️.

| Vi phạm | Vì sao cần | Phương án đơn giản hơn bị loại vì |
|---|---|---|
| — | — | — |
