# Tasks: F146 — Đủ loại dữ liệu gán được ở "Dữ liệu tenant" của workspace D (ADR-0029)

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó (trừ test hồi quy của US2, vốn xanh vì backend không đổi — ghi rõ trong bằng chứng); MOCK backend của portal và fake facade gắn nhãn MOCK/TEST DOUBLE (R17); không sửa `specs/145-*`; chỉ bắt đầu khi F145 không còn sửa `assignments.ts`/`limits.test.ts` (rebase lên `main` mới nhất trước T003).

## Phase 1: Setup

- [x] T001 Xác nhận hiện trạng (ghi vào bảng bằng chứng): `ASSIGNABLE_TYPES` có 14 loại, thiếu `learning_material`, `activity`, `shop_item`, `event_template`, `sticker_pack`; enum `ResourceType` (public + `internal-common`) có đủ năm loại; nhãn `platform.resourceType.*` vi/en có đủ; `gameconfig.trashTypes` không có `boss` — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/api/assignments.ts`, `specs/openapi/eduworld-api.v1.yaml`, `src/backend/modules/game/internal/domain/gameconfig/trash.go`

## Phase 2: Foundational (chặn mọi user story)

- [x] T002 Kiểm không cần delta contract: `node scripts/specs/check-enums.mjs`, `node scripts/openapi/split-public.mjs --check`, `pnpm --filter @eduworld/portal gen:check` xanh trên `main` (nếu `gen:check` đỏ vì thay đổi của feature khác thì dừng và báo, không sinh lại trong F146) — file: `src/cms/frontend/apps/portal/src/shared/api/schema.gen.d.ts`

**Checkpoint**: contract và mã sinh đã có năm loại; chỉ còn hằng của portal.

## Phase 3: User Story 1 — Gán, xem, gỡ gán mọi loại trên "Dữ liệu tenant" (Priority: P1) 🎯 MVP

**Goal**: bộ chọn loại có đủ 19 loại gán được; tab "Tenant được gán", hộp gán, gỡ gán chạy với năm loại mới.

**Independent Test**: như spec.md.

### Tests cho User Story 1

- [x] T003 [P] [US1] Vitest bảo vệ F146-AC-01, F146-AC-07: trong `describe('resource types …')` thay khẳng định cũ bằng `ASSIGNABLE_TYPES` = enum `ResourceType` trừ `school_settings`, `tenant_settings`, `user`, `student` (cùng thứ tự enum, không trùng); mọi phần tử có nhãn vi/en `resourceType.*`; giữ `TRASH_TYPES` = enum trừ `boss` và `CLONABLE_TYPES` không đổi (so với giá trị trước F146) — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/limits.test.ts` — phải FAIL trước T005
- [x] T004 [P] [US1] Vitest màn F146-AC-02, F146-AC-03, F146-AC-04, F146-AC-05, F146-AC-06 (MOCK backend, nhãn MOCK): `it.each` năm loại — chọn loại + UUID → `GET /admin/tenant-assignments` đúng `resource_type`; link sâu `?resource_type=event_template&resource_id=<uuid>` điền sẵn và hiện tab, `resource_type=user` không gọi API; hộp gán gửi `POST` có `Idempotency-Key`, gỡ gán gửi `DELETE` sau xác nhận; `409 CONTENT_NOT_PUBLISHED` (shop_item), `422 VALIDATION_FAILED` (`activity`), `403` hiện thông báo dịch; thiếu `action.platform_admin.tenant_data.assign` thì không có nút — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/__tests__/TenantDataAssignableTypes.test.tsx` — phải FAIL trước T005

### Implementation cho User Story 1

- [x] T005 [US1] `ASSIGNABLE_TYPES` theo thứ tự enum: `curriculum, lesson, learning_material, question, question_set, assessment_blueprint, media, assignment, activity, challenge, boss, challenge_template, tournament_template, quest, minigame_config, item, shop_item, event_template, sticker_pack`; sửa comment (nguồn: `platformadmin.Assignable`, F146) — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/api/assignments.ts`
- [x] T006 [US1] Chạy lại test liên quan còn xanh: `TenantDataBoss`, `TrashPage`, `CloneWizard`, `AssignToTenantsDialog`, `limits`, `i18n/*`; `tsc -p apps/portal/tsconfig.json`; `make web-lint` (ESLint + stylelint, `--max-warnings=0` file chạm) — file: `src/cms/frontend/apps/portal/`

**Checkpoint**: User Story 1 chạy và kiểm độc lập được với MOCK backend.

## Phase 4: User Story 2 — Backend gán năm loại qua đúng module sở hữu (Priority: P2)

**Goal**: khóa bằng test rằng định tuyến và facade của năm loại đúng; không sửa mã backend.

### Tests cho User Story 2

- [x] T007 [P] [US2] Unit F146-AC-08: `TestRoutingTenantDataTypes` table-driven — `Owner`, `Assignable`, `Clonable` của `learning_material` (learning, true, true), `activity` (learning, true, false), `shop_item`, `event_template` (game, true, false), `sticker_pack` (chat, true, false) — file: `src/backend/modules/identity/internal/domain/platformadmin/platformadmin_test.go` (xanh ngay: hồi quy)
- [x] T008 [P] [US2] Facade test bên gọi F146-AC-09: `OwnerServiceGateway` gọi `applyTenantAssignments`/`revokeTenantAssignments`/`listResourceAssignments` của fake facade learning (TEST DOUBLE `fakeLearning` có sẵn) với `learning_material` và `activity`: caller `identity`, Principal gốc, `Idempotency-Key`, `resource_type` giữ nguyên — file: `src/backend/modules/identity/tests/contract/owner_gateway_learning_assign_test.go` (xanh ngay: hồi quy)
- [x] T009 [US2] Chạy lại test có sẵn F146-AC-09, F146-AC-10, F146-AC-11 (một tiến trình testcontainers mỗi lần, tối đa 6 core): `go test ./modules/identity/tests/contract/ -run 'OwnerGateway(Game|Chat)Assignments'`; integration identity `TestPlatformAdminAssignments` và `TestF145BossAssignmentsDenied` (`403` role platform khác + role tenant, TC-TEN-004; NẾU chưa có case `403` cho một loại không phải `boss` thì thêm case `shop_item` cho `shop_item` và `learning_material` vào `TestPlatformAdminAssignments`; đã làm: test riêng `TestF146TenantDataTypesDenied` cho cả năm loại + `TestF146LearningTypesAssignments` cho đường gán learning qua HTTP, file `src/backend/modules/identity/tests/integration/f146_tenant_data_types_integration_test.go`); integration learning `media_assignment_test.go`, `assignment_create_test.go` (gán `activity`), `question_plan_boss_test.go` (gán `learning_material`) — TC-TEN-019; `make test-contract`, `make arch-check` — file: `src/backend/modules/identity/tests/integration/platform_admin_assign_integration_test.go`

### Implementation cho User Story 2

- [x] T010 [US2] Không sửa mã backend. NẾU T007–T009 lộ loại nào định tuyến sai hoặc facade từ chối, THÌ dừng, ghi "Câu hỏi mở" trong spec.md và báo (không tự mở rộng phạm vi — R34) — file: `specs/146-tenant-data-assignable-types/spec.md`

**Checkpoint**: User Story 2 có bằng chứng xanh cho cả năm loại.

## Phase 5: Polish & Cross-Cutting

- [x] T011 [P] Tài liệu sở hữu: ADMIN_PORTAL §3.7 — danh sách dữ liệu gán được thêm học liệu, mặt hàng Shop, template sự kiện, sticker pack (gán ở workspace A hoặc D, xem/gỡ gán ở workspace D), bộ chọn loại = enum trừ loại identity (F146); §3.8 — `boss` không có ở Thùng rác (module game không phục vụ Thùng rác cho `boss`, không có đường xóa mục cấu hình game) — file: `docs/04-admin-portal/ADMIN_PORTAL.md`
- [x] T012 [P] CHANGELOG (một dòng dưới `### Changed` của `[Unreleased]`) + trạng thái F146 trong CODE_PLAN — file: `CHANGELOG.md`, `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`
- [x] T013 Chạy [quickstart.md](quickstart.md) trên stack local (11 kịch bản) và ghi bằng chứng (trace_id bước 3 và 7, ảnh bộ chọn loại vi và tab sticker pack — tự duyệt ảnh) — file: `specs/146-tenant-data-assignable-types/quickstart.md`
- [x] T014 Kiểm toàn bộ: `node scripts/specs/check-features.mjs`, `node scripts/specs/check-cross-features.mjs`, `node scripts/specs/check-portal-catalog.mjs`, `node scripts/docs/check-links.mjs`, `node scripts/docs/build-rtm.mjs --check`, `make lint MOD=identity`; `go clean -cache` sau khi chạy Go — file: `specs/146-tenant-data-assignable-types/tasks.md`

## Dependencies & Execution Order

- Setup (T001) → Foundational (T002) → US1 (T003–T006) và US2 (T007–T010) song song được → Polish (T011–T014).
- T005 sau T003, T004 (test đỏ trước). T003 phải rebase lên `main` có F145 (cùng file `limits.test.ts`).
- Không có thứ tự module nhận → module gọi vì backend không đổi.

## Definition of Done

- [x] Mọi tiêu chí F146-AC-01…F146-AC-11 có test pass (ghi mã test/TC) — bảng AC → test bên dưới
- [x] `make web-lint` (ESLint file chạm; stylelint không áp — không đổi CSS), Vitest workspace D, `go test` identity (unit + contract), `make test-contract`, `make arch-check` xanh; integration liên quan chạy lại xanh
- [x] Constitution Check trong plan.md vẫn đạt; không mock trong đường chạy thật (R17)
- [x] Tài liệu sở hữu (ADMIN_PORTAL §3.7, §3.8), CHANGELOG cập nhật
- [x] Trạng thái feature trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật

## Bằng chứng

| Task | Lệnh | Kết quả |
|---|---|---|
| T001 | đọc `assignments.ts`, enum `ResourceType` (public + `internal-common`), `i18n/platform/{vi,en}.json`, `gameconfig/trash.go` | `ASSIGNABLE_TYPES` 14 loại, thiếu đúng năm loại; enum public 23 giá trị, `internal-common` 21 (không có `user`, `student`) — cả hai có năm loại; nhãn vi/en có đủ; `trashTypes` = challenge, quest, minigame_config, item, shop_item, event_template (không `boss`) |
| T002 | `node scripts/specs/check-enums.mjs` · `node scripts/openapi/split-public.mjs --check` · `pnpm --filter @eduworld/portal gen:check` | 0 lỗi · exit 0 · 4 bước khớp (op-meta, menu-catalog, 33 schema, 4 validator) — không delta contract |
| T003/T004 (đỏ) | `vitest run --maxWorkers=2 limits.test.ts TenantDataAssignableTypes.test.tsx` trước T005 | **21 failed / 74 passed**: `F146-AC-01 ASSIGNABLE_TYPES = ResourceType minus the identity types` đỏ (14 ≠ 19 phần tử); 5 test bộ chọn đỏ (không có mục), 5 test link sâu đỏ (không tab), 3 test lỗi backend + 5 test quyền đỏ (không tab); 2 test đỏ do lỗi viết test (bộ chọn "Loại dữ liệu" của Clone; render đầu > 30 s) — đã sửa test |
| T005 | `ASSIGNABLE_TYPES` 19 loại theo thứ tự enum | — |
| T003/T004 (xanh) | `vitest run --maxWorkers=2 limits.test.ts TenantDataAssignableTypes.test.tsx …` | `limits.test.ts` 69/69; `TenantDataAssignableTypes.test.tsx` **26/26** (lần chạy 2026-12-06, 1471 s trên CPU dùng chung) |
| T006 | Vitest `TrashPage`, `CloneWizard`, `limits`, `i18n/*` · `TenantDataBoss` · `AssignToTenantsDialog` · `tsc -p apps/portal/tsconfig.json --noEmit` · `eslint --max-warnings=0` (5 file chạm) | 6/6, 3/3, 69/69, 16/16 · **5/5** sau khi sửa test F145 (19 mục vượt cửa sổ virtual list của Ant Design trong jsdom → test gõ tìm "Boss" như người dùng) · **4/4** sau khi cho lần tìm đầu 90 s (2 test này đỏ cả trên `main` khi CPU bận — render đầu > 30 s, không do F146) · TSC_OK · ESLINT_OK |
| T007 | `go test ./modules/identity/internal/domain/platformadmin/ -run TestRoutingTenantDataTypes -v` | PASS 5/5 subtest (xanh ngay: hồi quy, backend không đổi) |
| T008 | `go test ./modules/identity/tests/contract/ -run 'TestOwnerGatewayLearningAssignments\|OwnerGateway(Game\|Chat)Assignments' -v` | PASS (`learning_material`, `activity`; game, chat có sẵn) — xanh ngay: hồi quy |
| T009 | `tc-lock run f146 -- go test -tags integration ./modules/identity/tests/integration/ -run 'TestF146\|TestPlatformAdminAssignments$\|TestF145BossAssignments' -v` | PASS: `TestF146LearningTypesAssignments` (2 subtest, event `owner_module = learning`), `TestF146TenantDataTypesDenied` (6 role × 5 loại × 3 thao tác → `403`, audit `authz.denied`, không gọi module sở hữu), `TestPlatformAdminAssignments`, `TestF145BossAssignments`, `TestF145BossAssignmentsDenied` — ok 303.9 s |
| T009 | `tc-lock run f146 -- go test -tags integration` learning `-run 'TestPlatformMediaAssignment\|TestAssignmentCreate$\|TestQuestionPlanBossAndMaterials'` · game `-run TestGameAdminReleases` · chat `-run TestChatAssignmentsFacade` | ok 459.2 s · ok 93.9 s · ok 113.2 s |
| T009 | `make test-contract` (tương đương: `go test ./pkg/testkit/contract/... ./cmd/internal/wiring/...` + `-run Facade` module identity/learning/game/chat) · `make arch-check` (phần liên quan: `archgen --check`, `routematrix check`, `ewlint ./modules/identity/...`) | ok · ok · archgen 0 vi phạm (766 package, 71 call site) · routematrix 626 operation, 0 vấn đề · ewlint exit 0 |
| T010 | — | Không có loại nào định tuyến sai hay bị facade từ chối; không sửa mã backend, không Câu hỏi mở |
| T011/T012 | ADMIN_PORTAL §3.7/§3.8, CHANGELOG `### Changed`, CODE_PLAN | Cập nhật cùng MR |
| T013 | MOCK backend (Vite dev + `mock-main.tsx`, cổng 5281, đã dừng) | Ảnh tự duyệt: bộ chọn vi/en (đầu/cuối danh sách), tab sticker pack sáng/tối sau khi gán TH Demo A, hộp xác nhận gỡ gán, màn 390 px chỉ xem — giao diện Admin UI gọn, không lệch token. **Stack local 2026-12-06** (`core-api`/`worker` `7bb1282a`, portal Vite dev `:5173` từ nhánh, đăng nhập form): 11/11 kịch bản đạt — trace_id bước 3 `06b58c11a4f0b38daba18b2c094f378e` (NATS seq 79302 `owner_module = learning`), bước 7 `515154677aaa2fe43ea419b9f17a9c89` (seq 79325 `tenant_data.unassigned` `owner_module = chat`); chi tiết từng kịch bản, event, audit ở [quickstart §5](quickstart.md#5-kết-quả-chạy-2026-12-06). Ảnh tự duyệt trên stack (không commit): bộ chọn vi/en, tab "Tenant được gán" hiện tên "TH Demo A" (không còn UUID), hộp gán ở editor sticker pack (workspace A), hộp gỡ gán có lý do, lỗi `409` đã dịch, link sâu, "Không có quyền truy cập" của `lo.vanhanh`, bộ lọc Thùng rác |
| T014 | `check-features` · `check-cross-features` · `check-portal-catalog` · `check-links` · `build-rtm --check` · `gofmt -l` + `go vet` + `golangci-lint run --build-tags integration` (3 package identity chạm) | 0 lỗi · 0 lỗi · 0 lỗi · 0 link hỏng · RTM khớp · sạch · VET_OK · 0 issues |

### AC → test

| AC | Test |
|---|---|
| F146-AC-01 | `limits.test.ts` "F146-AC-01: ASSIGNABLE_TYPES = ResourceType minus the identity types…", "every assignable type has a vi and en label"; `TenantDataAssignableTypes` "labels …" (5) và "the picker offers …" (5) |
| F146-AC-02 | `TenantDataAssignableTypes` "the picker offers … type + id lists its assigned tenants" (5) |
| F146-AC-03 | `TenantDataAssignableTypes` "deep link … fills the form" (5), "a deep link with an identity type / a non-UUID id calls nothing" (2) |
| F146-AC-04 | `TenantDataAssignableTypes` "deep link … assign then unassign, each with an Idempotency-Key" (5) |
| F146-AC-05 | `TenantDataAssignableTypes` "… refused with 409/422/403 shows the translated message" (3) |
| F146-AC-06 | `TenantDataAssignableTypes` "without action.platform_admin.tenant_data.assign …" (5), "without action.platform_admin.tenant_data.view …" (1) |
| F146-AC-07 | `limits.test.ts` "the trash lists them all" (enum trừ `boss`), "F146-AC-07: the clone types are unchanged"; `TrashPage`, `CloneWizard` xanh |
| F146-AC-08 | `platformadmin_test.go` `TestRoutingTenantDataTypes` |
| F146-AC-09 | `owner_gateway_learning_assign_test.go` `TestOwnerGatewayLearningAssignments`; integration `TestF146LearningTypesAssignments`; learning `TestPlatformMediaAssignment`, `TestAssignmentCreate`, `TestQuestionPlanBossAndMaterials` |
| F146-AC-10 | `TestOwnerGatewayGameAssignments`, `TestOwnerGatewayChatAssignments`; game `TestGameAdminReleases`; chat `TestChatAssignmentsFacade` |
| F146-AC-11 | integration `TestF146TenantDataTypesDenied` (TC-TEN-004) |
