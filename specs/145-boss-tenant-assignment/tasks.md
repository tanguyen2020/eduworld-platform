# Tasks: F145 — Gán boss cho tenant qua API System Admin (ADR-0029)

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó; fake/fixture gắn nhãn TEST DOUBLE/MOCK (R17); thứ tự: contract → module game (bên nhận, chỉ test) → module identity (bên gọi) → portal → seed dev → tài liệu.

## Phase 1: Setup

- [x] T001 Xác nhận hiện trạng (bằng chứng FAIL ban đầu): `assignToTenants` với `resource_type = boss` trả `422 VALIDATION_FAILED`; `platformadmin.Owner("boss")` trả `ErrUnknownResourceType`; ghi lại vào bảng bằng chứng của file này — file: `src/backend/modules/identity/internal/domain/platformadmin/routing.go`

## Phase 2: Foundational (chặn mọi user story)

- [x] T002 [P] Delta D1: `ResourceType` += `boss` trong bundle public, mô tả nhắc F145; `node scripts/openapi/split-public.mjs` → `identity.v1.yaml` — file: `specs/openapi/eduworld-api.v1.yaml`, `specs/openapi/modules/identity.v1.yaml` — kiểm: `node scripts/openapi/split-public.mjs --check`, `make specs-lint`
- [x] T003 [P] Delta D2: `ResourceType` += `boss` trong thư viện facade — file: `specs/openapi/modules/common/internal-common.v1.yaml` — kiểm: `node scripts/specs/check-enums.mjs`, `node scripts/openapi/sync-platform-ops.mjs --check`
- [x] T004 Sinh lại mã: `make gen` (identity, learning, game, competition, chat — mọi module dùng `internal-common`), `pnpm --filter @eduworld/portal gen:api` — file: `src/backend/modules/*/api/facade_gen.go`, `src/cms/frontend/apps/portal/src/shared/api/schema.gen.d.ts` — kiểm: `make gen-check`, `gen:check` của portal
- [x] T005 Kiểm breaking: `make specs-breaking` (oasdiff public + internal); nếu mở rộng enum ở response bị coi là breaking thì thêm mục có lý do (portal sinh lại cùng MR, client duy nhất) — file: `specs/breaking-allowlist.yaml`

**Checkpoint**: contract và mã sinh có `boss`; chưa có định tuyến nên gán vẫn `422`.

## Phase 3: User Story 1 — System Admin gán và gỡ gán boss qua API (Priority: P1) 🎯 MVP

**Goal**: `/admin/tenant-assignments` gán/gỡ/xem boss qua facade game, có event và audit; học sinh chỉ thấy boss được gán.

**Independent Test**: như spec.md.

### Tests cho User Story 1

- [x] T006 [P] [US1] Unit F145-AC-01, F145-AC-10: `Owner("boss") = game`, `Assignable("boss") = true`, `Clonable("boss") = false`; `TestRoutingCoversResourceTypeEnum` đọc enum mới — file: `src/backend/modules/identity/internal/domain/platformadmin/routing_test.go` — phải FAIL trước khi code
- [x] T007 [P] [US1] Facade test bên nhận (module game) F145-AC-02, F145-AC-03: `applyTenantAssignments`/`revokeTenantAssignments`/`listResourceAssignments` với `boss` (boss publish → dòng gán + audit `tenant_data.assigned`; chưa publish → `409 CONTENT_NOT_PUBLISHED`; không tồn tại → `404`); ví dụ trong `game.internal.v1.yaml` — file: `src/backend/modules/game/tests/contract/f145_boss_assignment_facade_test.go`
- [x] T008 [P] [US1] Integration module game F145-AC-04, F145-AC-05: gán boss cho tenant A → `listBosses` học sinh A có, B không; `createBossEncounter` B → `404`; gỡ gán → A `404` khi tạo mới, encounter đang chạy vẫn nộp câu được, encounter/phần thưởng cũ còn (TC-TEN-019, TC-TEN-001) — file: `src/backend/modules/game/tests/integration/f145_boss_assignment_test.go`
- [x] T009 [P] [US1] Integration module identity (fake facade game TEST DOUBLE + facade thật trong `core-api` test env) F145-AC-02, F145-AC-05, F145-AC-06, F145-AC-07, F145-AC-08: assign/unassign/list `boss`, event `tenant_data.assigned`/`unassigned` (`owner_module = game`), gán mặc định khi `tenant.created` (`via = default_for_new_tenant`), replay cùng key, `409 IDEMPOTENCY_KEY_REUSED` — file: `src/backend/modules/identity/tests/integration/f145_boss_assignment_integration_test.go` — phải FAIL trước khi code
- [x] T010 [P] [US1] Integration authorization + tenant F145-AC-09, F145-AC-10: `tenant_admin`, `school_admin`, `academic_manager`, `content_admin`, `game_designer`, `safety_moderator` gọi assign/unassign/list `boss` → `403 PERMISSION_DENIED` + audit `authz.denied`, không ghi gì; `createTenantClone` `boss` → `422` (TC-TEN-004) — file: `src/backend/modules/identity/tests/integration/f145_boss_assignment_integration_test.go` — phải FAIL trước khi code

### Implementation cho User Story 1

- [x] T011 [US1] Thêm `"boss": ModuleGame` vào `owners` (comment F145, không thêm vào `cloneAllowlist`) — file: `src/backend/modules/identity/internal/domain/platformadmin/routing.go`
- [x] T012 [US1] Kiểm adapter facade game của module identity chuyển `boss` sang `api.CommonInternalCommonV1ResourceType` sinh lại (không có switch theo loại cần sửa; nếu có thì thêm `boss`) — file: `src/backend/modules/identity/internal/infrastructure/` (adapter `OwnerServiceGateway` game)
- [x] T013 [US1] Chạy `make arch-check`, `make test-contract` (bên gọi identity với fake facade, bên nhận game với ví dụ spec) — file: `src/backend/modules/game/api/facade_gen.go`

**Checkpoint**: User Story 1 chạy và kiểm độc lập được.

## Phase 4: User Story 2 — Gán boss trên "Dữ liệu tenant" của workspace D (Priority: P2)

### Tests cho User Story 2

- [x] T014 [P] [US2] Vitest F145-AC-11, F145-AC-12: bộ chọn loại có "Boss" (vi/en); chọn `boss` + UUID → `listTenantAssignments` `resource_type = boss`; hộp gán gửi `assignToTenants` `boss` + `Idempotency-Key`; ẩn nút khi thiếu `action.platform_admin.tenant_data.assign`; `409 CONTENT_NOT_PUBLISHED` hiện thông báo dịch — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/__tests__/TenantDataBoss.test.tsx` — phải FAIL trước khi code

### Implementation cho User Story 2

- [x] T015 [US2] `ASSIGNABLE_TYPES` += `'boss'`; nhãn `platform.resourceType.boss` vi "Boss" / en "Boss"; MOCK backend của test nhận `boss` (nhãn MOCK) — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/api/assignments.ts`, `src/cms/frontend/apps/portal/src/i18n/platform/vi.json`, `src/cms/frontend/apps/portal/src/i18n/platform/en.json`
- [x] T016 [US2] `make web-lint`, `make web-test` (phạm vi workspace D) — file: `src/cms/frontend/apps/portal/`

## Phase 5: User Story 3 — Seed dev gán boss qua API (Priority: P3)

### Tests cho User Story 3

- [x] T017 [P] [US3] Test `cmd/seed-content` (stack giả TEST DOUBLE) F145-AC-13: `boss_assignments` → `POST /admin/tenant-assignments` `resource_type = boss` chỉ cho tenant chưa có trong `listTenantAssignments`; chạy lại 0 yêu cầu gán — file: `src/backend/modules/game/cmd/seed-content/main_test.go` — phải FAIL trước khi code
- [x] T018 [P] [US3] Test `cmd/seed` F145-AC-14: không còn gọi `AssignSeedQuests` với `ItemBoss` (không dòng gán boss sau `make seed-game` trên DB rỗng) — file: `src/backend/modules/game/cmd/seed/main_test.go` — phải FAIL trước khi code

### Implementation cho User Story 3

- [x] T019 [US3] `cmd/seed-content`: gộp `boss_assignments` vào vòng gán qua API (resource_type theo `itemKinds` `boss_id` → `boss`), bỏ log "boss assignments are written by make seed-game" — file: `src/backend/modules/game/cmd/seed-content/main.go`
- [x] T020 [US3] `cmd/seed`: bỏ nhánh gán boss; `seedfiles.BossAssignments` gỡ hoặc chỉ còn cho `cmd/seed-content`; sửa `$comment` DEV SEED của file gán — file: `src/backend/modules/game/cmd/seed/main.go`, `src/backend/modules/game/internal/infrastructure/seedfiles/world.go`, `src/backend/modules/game/seed/console/assignments.v1.json`

## Phase 6: Polish & Cross-Cutting

- [x] T021 [P] Tài liệu sở hữu: ADMIN_PORTAL §3.7 (danh sách dữ liệu gán được thêm boss), DATABASE_DESIGN §2.0 (`resource_type` của `infra.tenant_resource_assignments` thêm `boss`), CHALLENGE_BOSS_SYSTEM §6 (boss platform gán tenant qua ADR-0029, F145), LOCAL_DEVELOPMENT §5 (`seed-game-content` gán boss qua API; `seed-game` không gán boss) — file: `docs/04-admin-portal/ADMIN_PORTAL.md`, `docs/07-backend/DATABASE_DESIGN.md`, `docs/01-game-design/CHALLENGE_BOSS_SYSTEM.md`, `docs/11-operations/LOCAL_DEVELOPMENT.md`
- [x] T022 [P] CHANGELOG (một dòng dưới `### Added`/`### Changed` của `[Unreleased]`) + trạng thái F145 trong CODE_PLAN — file: `CHANGELOG.md`, `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`
- [x] T023 Chạy [quickstart.md](quickstart.md) trên stack local (10 kịch bản) và ghi bằng chứng (trace_id kịch bản 3, ảnh màn hình "Dữ liệu tenant") — file: `specs/145-boss-tenant-assignment/quickstart.md` — 2026-12-06: 9/10 kịch bản đạt trên stack; kịch bản 1 chấp nhận bằng test tự động (xem bảng bằng chứng) [Confirmed — owner "chốt hết"]
- [x] T024 Kiểm toàn bộ: `make specs-lint`, `node scripts/specs/check-features.mjs`, `node scripts/specs/check-cross-features.mjs`, `node scripts/docs/check-links.mjs`, `make lint MOD=identity`, `make lint MOD=game` — file: `specs/145-boss-tenant-assignment/tasks.md`

## Dependencies & Execution Order

- Setup → Foundational (T002–T005) → US1 (T006–T013) → US2 (T014–T016) và US3 (T017–T020) song song được → Polish (T021–T024).
- T011 phụ thuộc T004 (mã sinh có `boss`); T019 phụ thuộc US1 (API gán được `boss`); T020 chỉ sau T019 (không để boss mất gán trên stack dev giữa chừng).
- Module nhận (game, chỉ test) trước module gọi (identity) theo AGENTS §3.

## Definition of Done

- [x] Mọi tiêu chí F145-AC-01…F145-AC-14 có test pass (ghi mã test/TC)
- [ ] `make gen-check`, `make lint`, `make test`, `make test-integration` (identity, game), `make test-contract`, `make arch-check`, `make web-test` xanh — đã chạy: gen + các lệnh `--check`, golangci-lint gói chạm, unit toàn module identity + game, integration tập con (F145 + platform admin của identity; F145 + boss + game admin + console seed của game); 2026-12-10: gen-check, lint, test, test-integration toàn module (identity 47 + game 44 gói), test-contract, arch-check xanh (xem dòng "DoD" ở Bằng chứng); `web-test` toàn workspace chưa chạy trọn trên Node 20 (file F145 111/111 PASS, xem Bằng chứng)
- [x] Constitution Check trong plan.md vẫn đạt; không mock trong đường chạy thật (R17)
- [x] Tài liệu sở hữu, CHANGELOG cập nhật
- [x] Trạng thái feature trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật

## Bằng chứng

| Task | Lệnh | Kết quả |
|---|---|---|
| T001 (FAIL ban đầu) | `go test -run TestRouting ./modules/identity/internal/domain/platformadmin/` trước T011 · `go test -tags integration -run TestF145 ./modules/identity/tests/integration/` trước T011 | `TestRoutingBoss` FAIL `platformadmin: unknown resource_type "boss"`; `TestF145BossAssignments` FAIL `assign boss: 422 VALIDATION_FAILED … "is not a platform resource type that can be assigned"` |
| T002, T003 | `node scripts/openapi/split-public.mjs --check`, `check-enums.mjs`, `sync-platform-ops.mjs --check`, `check-maxlength.mjs` | 0 lỗi (check-enums 19 khai báo; maxLength 6308 schema string, 0 vi phạm) |
| T004 | `make gen` (chạy từng lệnh của Makefile) · `facadegen --check`, `allowedcallers --check`, `infragen --check`, `archgen --check`, `routematrix check` | facade sinh lại cho learning, game, competition, chat; oapi-codegen đổi tên hằng `QuestionPlanRequestMode*` của facade learning vì giá trị `boss` trùng hai enum → sửa 2 chỗ gọi (`learning_boss.go`, `question_plan_boss_test.go`); archgen 0 vi phạm, routematrix 0 vấn đề; `schema.gen.d.ts` portal sinh lại (`gen:api`) |
| T005 | `bash scripts/ci/specs-breaking.sh origin/main` | 11 file `ok`, 0 breaking — không cần allowlist |
| T006 | `go test ./modules/identity/internal/domain/platformadmin/` | PASS (`TestRoutingBoss`, `TestRoutingCoversResourceTypeEnum`) |
| T007 | `go test -run Facade ./modules/game/tests/contract/` | PASS `TestBossTenantAssignmentsFacade` (request/response hợp lệ với `internal-common`) — đỏ trước T004 vì chưa có hằng `CommonInternalCommonV1ResourceTypeBoss` |
| T008 | `tc-lock run f145 -- go test -tags integration -p 1 -run TestF145 ./modules/game/tests/integration/` | PASS `TestF145BossAssignmentThroughFacade` (12,7 s); cùng lượt chạy tập con `TestBossCreateSolo`, `TestBossSoloPhasesAndRewards`, `TestGameAdminReleases`, `TestConsoleSeedFiles` PASS |
| T009, T010 | `tc-lock run f145 -- go test -tags integration -p 1 -run 'TestF145\|TestPlatformAdmin\|TestDefaultAssignments' ./modules/identity/tests/integration/` | 9/9 PASS (`TestF145BossAssignments`, `TestF145BossAssignmentsDenied`, `TestPlatformAdminAssignments`, `…Clone`, `…CloneSettings`, `…Merge`, `…CrossTenantTrash`, `…TrashOwnerModules`, `TestDefaultAssignmentsInConsumerTx`) |
| T011, T012 | `routing.go` thêm `"boss": ModuleGame` (không vào `cloneAllowlist`); adapter `modules.Gateway` chuyển `resource_type` nguyên vẹn, không có switch theo loại | Không sửa adapter |
| T013 | `archgen --check`, `routematrix check`, `go test -run Facade ./modules/...` + `./pkg/testkit/contract/... ./cmd/internal/wiring/...` | xem dòng T024 |
| T014, T015 | Vitest `TenantDataBoss.test.tsx` | Trước T015: 5/5 FAIL; sau: 5/5 PASS (+ `limits.test.ts` 66/66) |
| T016 | `tsc -p apps/portal/tsconfig.json`, ESLint `--max-warnings=0` file chạm, Vitest (2 worker) `TenantDataBoss`, `AssignToTenantsDialog`, `TrashPage`, `CloneWizard`, `limits`, `i18n/*` | tsc 0 lỗi, ESLint 0; Vitest 7 file, 96/96 PASS. `Users.test.tsx` (F059, không chạm) có 2 test quá thời gian khi chạy cả thư mục dưới tải CPU, chạy riêng PASS (91 s) — không liên quan F145 |
| T017, T018 | `go test ./modules/game/cmd/seed/ ./modules/game/cmd/seed-content/` | Trước T019/T020: `TestConsoleSeedLoad`, `TestBossAssignmentsThroughSystemAdminAPI`, `TestSeedGameAssignsNoBoss` FAIL; sau: `ok` cả hai gói |
| T021, T022 | ADMIN_PORTAL §3.7, DATABASE_DESIGN §2.0, CHALLENGE_BOSS_SYSTEM §6, LOCAL_DEVELOPMENT §5, seed README, F110 quickstart; CHANGELOG `### Added`; CODE_PLAN | `check-links` 0 hỏng, RTM khớp |
| T023 | quickstart 10 kịch bản trên stack `bd992c90` (2026-12-06, [quickstart §5](quickstart.md#5-kết-quả-chạy-2026-12-06)) | Kịch bản 2–10 đạt, có trace_id. Kịch bản 3: `9d2221773b11a6a763004cf30a2ccfef` (NATS `tenant_data.assigned`, `owner_module = game`, có audit). Kịch bản 10: ảnh "Dữ liệu tenant" loại "Boss" chụp trên stack thật. Kịch bản 1 mới đạt một phần: dòng gán `th-demo-a` của boss seed là dữ liệu `seed-game` trước F145, không có event; muốn thấy event của seed qua API phải gỡ dòng gán đó rồi chạy lại seed, việc này chờ owner quyết. Vì vậy T023 chưa đánh dấu xong Kịch bản 1 đóng bằng `TestBossAssignmentsThroughSystemAdminAPI` (seed gán boss qua `/admin/tenant-assignments`, chỉ tenant chưa gán) cùng kịch bản 2 (`assigned_now=0`) và 3 (event + audit qua API): gỡ dòng gán seed của `th-demo-a` để quan sát lại event bị chặn bởi kiểm tra quyền và không thực hiện. |
| T024 | golangci-lint (2 config, gói chạm, build tag `integration`) · `ewlint` · `go test -run Facade ./modules/...` + `./pkg/testkit/contract/...` + `./cmd/internal/wiring/...` · `check-features`, `check-cross-features`, `check-portal-catalog`, `check-problem-codes`, `check-client-authoritative`, `validate-schemas`, `node --test specs/spectral-functions/`, Postman `--check`, `check-links`, `build-rtm --check`; `go vet -tags integration` 5 module; gofmt; unit `go test ./modules/identity/... ./modules/game/...` | golangci-lint 0 issues ×2; ewlint sạch; contract `ok`, 0 FAIL; specs 0 lỗi; vet OK; gofmt OK; unit 87 gói `ok`, 0 FAIL; sau rebase lên `origin/main` build + vet + check-features/links/RTM/cross-features lại xanh |
| DoD (gate toàn module, 2026-12-10, `origin/main` `90e9ddc04`) | Chạy từng lệnh của Makefile (không có `make`), `GOMAXPROCS=4`, `-p 4`: `gen` + `gen-check` (8 bước) · `lint` (gofmt identity/game, `go vet -tags integration ./...`, `ewlint`, golangci-lint 2 config cho `./modules/identity/... ./modules/game/...`) · `test` (`go test -count=1 ./modules/identity/... ./modules/game/...`, CGO tắt nên không `-race`) · `test-integration` qua `tc-lock` (`-p 2 -timeout 90m -tags integration`, identity rồi game) · `test-contract` · `arch-check` · `web-test` (`pnpm test`, 1 worker) | `gen-check`: ban đầu `routegroups --check` lệch — `route_groups.json` cũ so với `routes.yaml` từ `a554b5e04` (3 route) → sinh lại, sau đó 8/8 bước xanh; trong lúc chạy, `origin/main` đã sinh lại cùng file (`20c26adfd`, `6851ff18a`), sau rebase `routegroups --check` vẫn xanh. `lint`: gofmt 0 file, vet OK, ewlint sạch, golangci-lint 0 issues ×2. `test`: 89 gói `ok`, 0 FAIL. `test-integration`: identity 47 gói `ok`, 0 FAIL (gói `tests/integration` 3684 s); game 44 gói `ok`, 0 FAIL. `test-contract`: 192 gói `ok`, 0 FAIL. `arch-check`: build OK, archgen 0 vi phạm (771 gói, 72 call site facade), ewlint sạch, routematrix 628 operation 0 vấn đề, entlint OK, tenancyguard OK. `web-test`: chưa xanh — xem dòng dưới |
| DoD `web-test` (2026-12-10) | `pnpm test` (Vitest 1 worker) toàn workspace; sau đó chạy lại với Node 20.19 (`PATH=/c/nvm4w/nodejs:$PATH`, như CI `node-version: 20`) | Lần đầu chạy nhầm Node 24.14 (`C:/Program Files/nodejs` đứng trước trong PATH): hàng loạt file đỏ vì `TypeError: RequestInit: Expected signal ("AbortSignal {}") to be an instance of AbortSignal` (undici của Node 24 từ chối `AbortSignal` của jsdom) cộng timeout 90 s do máy tải nặng; dừng sau 4 h (34 file đỏ, không phải lỗi sản phẩm). Với Node 20: `ConfigEditor.test.tsx` (một file đỏ ở Node 24) 8/8 PASS nhưng mất 989 s, nên chạy cả ~200 file trên máy dùng chung không khả thi lúc này. File F145 chạm (`TenantDataBoss.test.tsx` + 4 `limits.test.ts`): 5 file, 111/111 PASS (258 s). Toàn bộ `web-test` còn chờ một lần chạy trên Node 20 khi máy rảnh |

### Tiêu chí → test

| AC | Test |
|---|---|
| F145-AC-01 | `TestRoutingBoss`, `TestRoutingCoversResourceTypeEnum` (identity domain), `TestBossTenantAssignmentsFacade` (game contract) |
| F145-AC-02, AC-06 | `TestF145BossAssignments` (identity), `TestF145BossAssignmentThroughFacade` (game) |
| F145-AC-03 | như trên (409 `CONTENT_NOT_PUBLISHED`; boss không tồn tại → 422 theo Clarification [Confirmed]) |
| F145-AC-04, AC-05 | `TestF145BossAssignmentThroughFacade` (TC-TEN-019, TC-TEN-001) + `TestF145BossAssignments` |
| F145-AC-07, AC-08 | `TestF145BossAssignments` |
| F145-AC-09, AC-10 | `TestF145BossAssignmentsDenied` (TC-TEN-004) |
| F145-AC-11, AC-12 | `TenantDataBoss.test.tsx` (5 test) |
| F145-AC-13 | `TestBossAssignmentsThroughSystemAdminAPI`, `TestConsoleSeedLoad` |
| F145-AC-14 | `TestSeedGameAssignsNoBoss` |
