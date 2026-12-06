# Tasks: F147 — Bài giao (`assignment`) không phải dữ liệu platform gán được cho tenant (ADR-0029)

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước code của story đó (trừ test khóa hành vi có sẵn của module learning F147-AC-05 và consumer F147-AC-06, vốn xanh — ghi rõ trong bằng chứng); fake facade gắn nhãn TEST DOUBLE, MOCK backend của portal gắn nhãn MOCK (R17); không sửa `specs/144-*`, `specs/145-*`; chỉ bắt đầu khi F146 Done (rebase lên `main` mới nhất trước T001).

## Phase 1: Setup

- [ ] T001 Xác nhận hiện trạng (ghi vào bảng bằng chứng): `platformadmin.Assignable("assignment") = true`; `ASSIGNABLE_TYPES` (sau F146) có `assignment`; learning `Registry.Assignable` không có `assignment`; không seed/test nào gán `assignment` (`rg "resource_type.*assignment" src/backend src/cms/frontend/apps/portal/src/test`) — file: `src/backend/modules/identity/internal/domain/platformadmin/routing.go`, `src/cms/frontend/apps/portal/src/workspaces/platform-admin/api/assignments.ts`, `src/backend/modules/learning/module.go`

## Phase 2: Foundational (chặn mọi user story)

- [ ] T002 Contract (chỉ mô tả, không breaking): thêm câu về `assignment` vào `ResourceType.description` của `specs/openapi/eduworld-api.v1.yaml` và `specs/openapi/modules/common/internal-common.v1.yaml` theo [contracts §6](contracts/README.md#6-delta-cần-thực-hiện); chạy `node scripts/openapi/split-public.mjs`, `make gen MOD=identity`, `make gen MOD=learning`, `pnpm --filter @eduworld/portal gen`; kiểm `make specs-lint`, `node scripts/specs/check-enums.mjs`, `make specs-breaking` (không breaking), `make gen-check` — file: `specs/openapi/eduworld-api.v1.yaml`, `specs/openapi/modules/common/internal-common.v1.yaml`, `specs/openapi/modules/identity.v1.yaml`

**Checkpoint**: contract mô tả đúng quyết định; tập enum không đổi.

## Phase 3: User Story 1 — Backend từ chối gán bài giao trước khi ghi gì (Priority: P1) 🎯 MVP

**Goal**: module identity trả `422` cho `assignment` ở gán/gỡ/xem gán trước mọi lời gọi facade và mọi ghi.

**Independent Test**: như spec.md.

### Tests cho User Story 1

- [ ] T003 [P] [US1] Unit F147-AC-01: `TestRoutingAssignment` (`Owner = learning`, `Assignable = false`, `Clonable = true`, `RestorableThroughTrash = true`) và `TestAssignableMatchesResourceTypeEnum` (đọc enum `ResourceType` từ `specs/openapi/eduworld-api.v1.yaml` như `TestRoutingCoversResourceTypeEnum`; `Assignable(rt)` ⇔ `rt ∉ {school_settings, tenant_settings, user, student, assignment}`) — file: `src/backend/modules/identity/internal/domain/platformadmin/platformadmin_test.go` — phải FAIL trước T007
- [ ] T004 [P] [US1] Unit use case F147-AC-02, F147-AC-03, F147-AC-04: `AssignToTenants` với `assignment` (ba biến thể `tenant_ids`, `apply_to_all_tenants`, `apply_to_new_tenants` không `tenant_ids`) → `422` `resource_type`, fake `Owners` (TEST DOUBLE) ghi nhận 0 lời gọi, fake repo 0 `AddDefaultAssignment`, 0 outbox/audit `tenant_data.*`; `UnassignFromTenants` và `ListTenantAssignments` → `422`, 0 lời gọi facade; Principal `school_admin`/Content Admin → `403` trước kiểm loại — file: `src/backend/modules/identity/internal/application/command/platform_admin_assign_test.go`, `src/backend/modules/identity/internal/application/query/platform_admin_assign_test.go` (mới; thêm vào file test có sẵn nếu đã có) — phải FAIL trước T007 (các case `403` xanh ngay: hồi quy)
- [ ] T005 [US1] Integration F147-AC-02, F147-AC-06 (TC-TEN-019): trong `TestPlatformAdminAssignments` thêm case `assignment` qua HTTP `core-api` (`422`, 0 dòng `platform.tenant_default_assignments`, 0 outbox `tenant_data.assigned`); case quy tắc mặc định `assignment` cũ (chèn trực tiếp bằng repo của test, nhãn TEST FIXTURE) + một quy tắc `learning_material` hợp lệ → xử lý `tenant.created`: tenant mới có gán `learning_material`, không có gán `assignment`, consumer trả `nil` (không dead letter) — file: `src/backend/modules/identity/tests/integration/platform_admin_assign_integration_test.go` — phần `422` phải FAIL trước T007
- [ ] T006 [P] [US1] Integration F147-AC-05 (TC-TEN-019): facade `applyTenantAssignments`/`revokeTenantAssignments`/`listResourceAssignments` của module learning với `resource_type = assignment` → `422` `resource_type`, `infra.tenant_resource_assignments` không có dòng `assignment` — file: `src/backend/modules/learning/tests/integration/assignment_apply_test.go` (xanh ngay: hồi quy, không sửa mã learning)

### Implementation cho User Story 1

- [ ] T007 [US1] Domain: thêm tập loại chỉ của tenant `tenantOnly = []string{"assignment"}` (comment: bài giao `lms.assignments` là dữ liệu tenant, `tenant_id NOT NULL` — ADR-0029 mục 1, DATABASE_DESIGN §2.14, F147) và `Assignable(rt)` trả `false` cho các loại đó; `Owner`, `cloneAllowlist`, `RestorableThroughTrash` giữ nguyên — file: `src/backend/modules/identity/internal/domain/platformadmin/routing.go`
- [ ] T008 [US1] NẾU T005 cho thấy consumer gán mặc định không thỏa F147-AC-06 (vd. lỗi không phải `4xx` từ facade), THÌ kiểm `platformadmin.Assignable` trước khi gọi facade trong `ApplyDefaultAssignments` (bỏ qua + WARN `default assignment skipped` với `resource_type`, `code`); ngược lại không sửa — file: `src/backend/modules/identity/internal/application/command/platform_admin.go`
- [ ] T009 [US1] Chạy lại: `go test ./modules/identity/...` (unit), integration T005, T006 (một tiến trình testcontainers mỗi lần, ≤ 6 core), `make test-contract`, `make arch-check`, `make lint MOD=identity`; `go clean -cache` sau khi chạy — file: `src/backend/modules/identity/`

**Checkpoint**: backend từ chối `assignment` ở mọi đường gán; test US1 xanh.

## Phase 4: User Story 2 — Portal không còn cho chọn "Bài giao" (Priority: P2)

**Goal**: bộ chọn loại của "Dữ liệu tenant" chỉ có loại backend nhận; Thùng rác và Clone không đổi.

### Tests cho User Story 2

- [ ] T010 [P] [US2] Vitest chống lệch F147-AC-07, F147-AC-09: đổi tập của F146 thành `ASSIGNABLE_TYPES` = enum `ResourceType` trừ `school_settings`, `tenant_settings`, `user`, `student`, `assignment` (thứ tự enum, không trùng, comment trỏ `platformadmin.Assignable` + F147); khẳng định `TRASH_TYPES`, `CLONABLE_TYPES` có `assignment` — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/limits.test.ts` — phải FAIL trước T012
- [ ] T011 [P] [US2] Vitest màn F147-AC-08, F147-AC-09 (MOCK backend, nhãn MOCK): bộ chọn loại không có "Bài giao"; link sâu `?resource_type=assignment&resource_id=<uuid>` không điền sẵn, 0 request `GET /admin/tenant-assignments`, không tab; `TENANT_TRASH_TYPES` của workspace B vẫn có `assignment` — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/__tests__/TenantDataAssignmentType.test.tsx` (mới) — phải FAIL trước T012

### Implementation cho User Story 2

- [ ] T012 [US2] Bỏ `assignment` khỏi `ASSIGNABLE_TYPES`; sửa comment (nguồn `platformadmin.Assignable`; bài giao là dữ liệu tenant — F147) — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/api/assignments.ts`
- [ ] T013 [US2] Chạy lại: `TenantDataAssignableTypes` (F146), `TenantDataBoss`, `TrashPage`, `CloneWizard`, `AssignToTenantsDialog`, `limits`, `i18n/*`; `tsc -p apps/portal/tsconfig.json`; `make web-lint` — file: `src/cms/frontend/apps/portal/`

**Checkpoint**: User Story 2 kiểm độc lập được với MOCK backend.

## Phase 5: Polish & Cross-Cutting

- [ ] T014 [P] Tài liệu sở hữu: ADMIN_PORTAL §3.7 — sau danh sách dữ liệu gán được thêm câu "Bài giao (`assignment`) là dữ liệu tenant của nhà trường, không gán được (`422`); dùng Clone (giao bài mẫu) — F147"; MULTITENANCY §10 — chỉ dữ liệu `tenant_id = NULL` gán được, ví dụ bài giao là dữ liệu tenant; ghi ngày cập nhật đầu file — file: `docs/04-admin-portal/ADMIN_PORTAL.md`, `docs/06-architecture/MULTITENANCY.md`
- [ ] T015 [P] CHANGELOG (một dòng dưới `### Changed` của `[Unreleased]`) + trạng thái F147 trong CODE_PLAN — file: `CHANGELOG.md`, `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`
- [ ] T016 Chạy [quickstart.md](quickstart.md) trên stack local (9 kịch bản) và ghi bằng chứng (số quy tắc mặc định `assignment` còn sót, trace_id bước 1 và 3, ảnh bộ chọn loại — tự duyệt ảnh); NẾU số quy tắc còn sót > 0 thì ghi "Câu hỏi mở" trong spec.md — file: `specs/147-assignment-not-tenant-assignable/quickstart.md`
- [ ] T017 Kiểm toàn bộ: `node scripts/specs/check-features.mjs`, `node scripts/specs/check-cross-features.mjs`, `node scripts/specs/check-portal-catalog.mjs`, `node scripts/docs/check-links.mjs`, `node scripts/docs/build-rtm.mjs --check`, `make specs-breaking` — file: `specs/147-assignment-not-tenant-assignable/tasks.md`

## Dependencies & Execution Order

- F146 Done → Setup (T001) → Foundational (T002) → US1 (T003–T009) → US2 (T010–T013) → Polish (T014–T017).
- T007 sau T003, T004, T005 (test đỏ trước); T012 sau T010, T011. US2 sau US1 để portal không bỏ lựa chọn trước khi backend chặn (R7).
- Không có thứ tự module nhận → module gọi vì facade không đổi.

## Definition of Done

- [ ] Mọi tiêu chí F147-AC-01…F147-AC-09 có test pass (ghi mã test/TC)
- [ ] `go test` identity (unit + integration liên quan), integration learning T006, `make test-contract`, `make arch-check`, Vitest workspace D, `make web-lint`, `make specs-breaking` xanh
- [ ] Constitution Check trong plan.md vẫn đạt; không mock trong đường chạy thật (R17)
- [ ] Tài liệu sở hữu (ADMIN_PORTAL §3.7, MULTITENANCY §10), CHANGELOG cập nhật
- [ ] Trạng thái feature trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật

## Bằng chứng

| Task | Lệnh | Kết quả |
|---|---|---|
| — | (điền khi triển khai) | — |
