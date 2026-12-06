# Tasks: F146 — Đủ loại dữ liệu gán được ở "Dữ liệu tenant" của workspace D (ADR-0029)

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó (trừ test hồi quy của US2, vốn xanh vì backend không đổi — ghi rõ trong bằng chứng); MOCK backend của portal và fake facade gắn nhãn MOCK/TEST DOUBLE (R17); không sửa `specs/145-*`; chỉ bắt đầu khi F145 không còn sửa `assignments.ts`/`limits.test.ts` (rebase lên `main` mới nhất trước T003).

## Phase 1: Setup

- [ ] T001 Xác nhận hiện trạng (ghi vào bảng bằng chứng): `ASSIGNABLE_TYPES` có 14 loại, thiếu `learning_material`, `activity`, `shop_item`, `event_template`, `sticker_pack`; enum `ResourceType` (public + `internal-common`) có đủ năm loại; nhãn `platform.resourceType.*` vi/en có đủ; `gameconfig.trashTypes` không có `boss` — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/api/assignments.ts`, `specs/openapi/eduworld-api.v1.yaml`, `src/backend/modules/game/internal/domain/gameconfig/trash.go`

## Phase 2: Foundational (chặn mọi user story)

- [ ] T002 Kiểm không cần delta contract: `node scripts/specs/check-enums.mjs`, `node scripts/openapi/split-public.mjs --check`, `pnpm --filter @eduworld/portal gen:check` xanh trên `main` (nếu `gen:check` đỏ vì thay đổi của feature khác thì dừng và báo, không sinh lại trong F146) — file: `src/cms/frontend/apps/portal/src/shared/api/schema.gen.d.ts`

**Checkpoint**: contract và mã sinh đã có năm loại; chỉ còn hằng của portal.

## Phase 3: User Story 1 — Gán, xem, gỡ gán mọi loại trên "Dữ liệu tenant" (Priority: P1) 🎯 MVP

**Goal**: bộ chọn loại có đủ 19 loại gán được; tab "Tenant được gán", hộp gán, gỡ gán chạy với năm loại mới.

**Independent Test**: như spec.md.

### Tests cho User Story 1

- [ ] T003 [P] [US1] Vitest bảo vệ F146-AC-01, F146-AC-07: trong `describe('resource types …')` thay khẳng định cũ bằng `ASSIGNABLE_TYPES` = enum `ResourceType` trừ `school_settings`, `tenant_settings`, `user`, `student` (cùng thứ tự enum, không trùng); mọi phần tử có nhãn vi/en `resourceType.*`; giữ `TRASH_TYPES` = enum trừ `boss` và `CLONABLE_TYPES` không đổi (so với giá trị trước F146) — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/limits.test.ts` — phải FAIL trước T005
- [ ] T004 [P] [US1] Vitest màn F146-AC-02, F146-AC-03, F146-AC-04, F146-AC-05, F146-AC-06 (MOCK backend, nhãn MOCK): `it.each` năm loại — chọn loại + UUID → `GET /admin/tenant-assignments` đúng `resource_type`; link sâu `?resource_type=event_template&resource_id=<uuid>` điền sẵn và hiện tab, `resource_type=user` không gọi API; hộp gán gửi `POST` có `Idempotency-Key`, gỡ gán gửi `DELETE` sau xác nhận; `409 CONTENT_NOT_PUBLISHED` (shop_item), `422 VALIDATION_FAILED` (`activity`), `403` hiện thông báo dịch; thiếu `action.platform_admin.tenant_data.assign` thì không có nút — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/__tests__/TenantDataAssignableTypes.test.tsx` — phải FAIL trước T005

### Implementation cho User Story 1

- [ ] T005 [US1] `ASSIGNABLE_TYPES` theo thứ tự enum: `curriculum, lesson, learning_material, question, question_set, assessment_blueprint, media, assignment, activity, challenge, boss, challenge_template, tournament_template, quest, minigame_config, item, shop_item, event_template, sticker_pack`; sửa comment (nguồn: `platformadmin.Assignable`, F146) — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/api/assignments.ts`
- [ ] T006 [US1] Chạy lại test liên quan còn xanh: `TenantDataBoss`, `TrashPage`, `CloneWizard`, `AssignToTenantsDialog`, `limits`, `i18n/*`; `tsc -p apps/portal/tsconfig.json`; `make web-lint` (ESLint + stylelint, `--max-warnings=0` file chạm) — file: `src/cms/frontend/apps/portal/`

**Checkpoint**: User Story 1 chạy và kiểm độc lập được với MOCK backend.

## Phase 4: User Story 2 — Backend gán năm loại qua đúng module sở hữu (Priority: P2)

**Goal**: khóa bằng test rằng định tuyến và facade của năm loại đúng; không sửa mã backend.

### Tests cho User Story 2

- [ ] T007 [P] [US2] Unit F146-AC-08: `TestRoutingTenantDataTypes` table-driven — `Owner`, `Assignable`, `Clonable` của `learning_material` (learning, true, true), `activity` (learning, true, false), `shop_item`, `event_template` (game, true, false), `sticker_pack` (chat, true, false) — file: `src/backend/modules/identity/internal/domain/platformadmin/platformadmin_test.go` (xanh ngay: hồi quy)
- [ ] T008 [P] [US2] Facade test bên gọi F146-AC-09: `OwnerServiceGateway` gọi `applyTenantAssignments`/`revokeTenantAssignments`/`listResourceAssignments` của fake facade learning (TEST DOUBLE `fakeLearning` có sẵn) với `learning_material` và `activity`: caller `identity`, Principal gốc, `Idempotency-Key`, `resource_type` giữ nguyên — file: `src/backend/modules/identity/tests/contract/owner_gateway_learning_assign_test.go` (xanh ngay: hồi quy)
- [ ] T009 [US2] Chạy lại test có sẵn F146-AC-09, F146-AC-10, F146-AC-11 (một tiến trình testcontainers mỗi lần, tối đa 6 core): `go test ./modules/identity/tests/contract/ -run 'OwnerGateway(Game|Chat)Assignments'`; integration identity `TestPlatformAdminAssignments` và `TestF145BossAssignmentsDenied` (`403` role platform khác + role tenant, TC-TEN-004; NẾU chưa có case `403` cho một loại không phải `boss` thì thêm case `shop_item` và `learning_material` vào `TestPlatformAdminAssignments`); integration learning `media_assignment_test.go`, `assignment_create_test.go` (gán `activity`), `question_plan_boss_test.go` (gán `learning_material`) — TC-TEN-019; `make test-contract`, `make arch-check` — file: `src/backend/modules/identity/tests/integration/platform_admin_assign_integration_test.go`

### Implementation cho User Story 2

- [ ] T010 [US2] Không sửa mã backend. NẾU T007–T009 lộ loại nào định tuyến sai hoặc facade từ chối, THÌ dừng, ghi "Câu hỏi mở" trong spec.md và báo (không tự mở rộng phạm vi — R34) — file: `specs/146-tenant-data-assignable-types/spec.md`

**Checkpoint**: User Story 2 có bằng chứng xanh cho cả năm loại.

## Phase 5: Polish & Cross-Cutting

- [ ] T011 [P] Tài liệu sở hữu: ADMIN_PORTAL §3.7 — danh sách dữ liệu gán được thêm học liệu, mặt hàng Shop, template sự kiện, sticker pack (gán ở workspace A hoặc D, xem/gỡ gán ở workspace D), bộ chọn loại = enum trừ loại identity (F146); §3.8 — `boss` không có ở Thùng rác (module game không phục vụ Thùng rác cho `boss`, không có đường xóa mục cấu hình game) — file: `docs/04-admin-portal/ADMIN_PORTAL.md`
- [ ] T012 [P] CHANGELOG (một dòng dưới `### Changed` của `[Unreleased]`) + trạng thái F146 trong CODE_PLAN — file: `CHANGELOG.md`, `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`
- [ ] T013 Chạy [quickstart.md](quickstart.md) trên stack local (11 kịch bản) và ghi bằng chứng (trace_id bước 3 và 7, ảnh bộ chọn loại vi và tab sticker pack — tự duyệt ảnh) — file: `specs/146-tenant-data-assignable-types/quickstart.md`
- [ ] T014 Kiểm toàn bộ: `node scripts/specs/check-features.mjs`, `node scripts/specs/check-cross-features.mjs`, `node scripts/specs/check-portal-catalog.mjs`, `node scripts/docs/check-links.mjs`, `node scripts/docs/build-rtm.mjs --check`, `make lint MOD=identity`; `go clean -cache` sau khi chạy Go — file: `specs/146-tenant-data-assignable-types/tasks.md`

## Dependencies & Execution Order

- Setup (T001) → Foundational (T002) → US1 (T003–T006) và US2 (T007–T010) song song được → Polish (T011–T014).
- T005 sau T003, T004 (test đỏ trước). T003 phải rebase lên `main` có F145 (cùng file `limits.test.ts`).
- Không có thứ tự module nhận → module gọi vì backend không đổi.

## Definition of Done

- [ ] Mọi tiêu chí F146-AC-01…F146-AC-11 có test pass (ghi mã test/TC)
- [ ] `make web-lint`, Vitest workspace D, `go test` identity (unit + contract), `make test-contract`, `make arch-check` xanh; integration liên quan chạy lại xanh
- [ ] Constitution Check trong plan.md vẫn đạt; không mock trong đường chạy thật (R17)
- [ ] Tài liệu sở hữu (ADMIN_PORTAL §3.7, §3.8), CHANGELOG cập nhật
- [ ] Trạng thái feature trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật

## Bằng chứng

| Task | Lệnh | Kết quả |
|---|---|---|
| — | (điền khi triển khai) | — |
