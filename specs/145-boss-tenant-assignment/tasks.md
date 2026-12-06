# Tasks: F145 — Gán boss cho tenant qua API System Admin (ADR-0029)

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó; fake/fixture gắn nhãn TEST DOUBLE/MOCK (R17); thứ tự: contract → module game (bên nhận, chỉ test) → module identity (bên gọi) → portal → seed dev → tài liệu.

## Phase 1: Setup

- [ ] T001 Xác nhận hiện trạng (bằng chứng FAIL ban đầu): `assignToTenants` với `resource_type = boss` trả `422 VALIDATION_FAILED`; `platformadmin.Owner("boss")` trả `ErrUnknownResourceType`; ghi lại vào bảng bằng chứng của file này — file: `src/backend/modules/identity/internal/domain/platformadmin/routing.go`

## Phase 2: Foundational (chặn mọi user story)

- [ ] T002 [P] Delta D1: `ResourceType` += `boss` trong bundle public, mô tả nhắc F145; `node scripts/openapi/split-public.mjs` → `identity.v1.yaml` — file: `specs/openapi/eduworld-api.v1.yaml`, `specs/openapi/modules/identity.v1.yaml` — kiểm: `node scripts/openapi/split-public.mjs --check`, `make specs-lint`
- [ ] T003 [P] Delta D2: `ResourceType` += `boss` trong thư viện facade — file: `specs/openapi/modules/common/internal-common.v1.yaml` — kiểm: `node scripts/specs/check-enums.mjs`, `node scripts/openapi/sync-platform-ops.mjs --check`
- [ ] T004 Sinh lại mã: `make gen` (identity, learning, game, competition, chat — mọi module dùng `internal-common`), `pnpm --filter @eduworld/portal gen:api` — file: `src/backend/modules/*/api/facade_gen.go`, `src/cms/frontend/apps/portal/src/shared/api/schema.gen.d.ts` — kiểm: `make gen-check`, `gen:check` của portal
- [ ] T005 Kiểm breaking: `make specs-breaking` (oasdiff public + internal); nếu mở rộng enum ở response bị coi là breaking thì thêm mục có lý do (portal sinh lại cùng MR, client duy nhất) — file: `specs/breaking-allowlist.yaml`

**Checkpoint**: contract và mã sinh có `boss`; chưa có định tuyến nên gán vẫn `422`.

## Phase 3: User Story 1 — System Admin gán và gỡ gán boss qua API (Priority: P1) 🎯 MVP

**Goal**: `/admin/tenant-assignments` gán/gỡ/xem boss qua facade game, có event và audit; học sinh chỉ thấy boss được gán.

**Independent Test**: như spec.md.

### Tests cho User Story 1

- [ ] T006 [P] [US1] Unit F145-AC-01, F145-AC-10: `Owner("boss") = game`, `Assignable("boss") = true`, `Clonable("boss") = false`; `TestRoutingCoversResourceTypeEnum` đọc enum mới — file: `src/backend/modules/identity/internal/domain/platformadmin/routing_test.go` — phải FAIL trước khi code
- [ ] T007 [P] [US1] Facade test bên nhận (module game) F145-AC-02, F145-AC-03: `applyTenantAssignments`/`revokeTenantAssignments`/`listResourceAssignments` với `boss` (boss publish → dòng gán + audit `tenant_data.assigned`; chưa publish → `409 CONTENT_NOT_PUBLISHED`; không tồn tại → `404`); ví dụ trong `game.internal.v1.yaml` — file: `src/backend/modules/game/tests/contract/f145_boss_assignment_facade_test.go`
- [ ] T008 [P] [US1] Integration module game F145-AC-04, F145-AC-05: gán boss cho tenant A → `listBosses` học sinh A có, B không; `createBossEncounter` B → `404`; gỡ gán → A `404` khi tạo mới, encounter đang chạy vẫn nộp câu được, encounter/phần thưởng cũ còn (TC-TEN-019, TC-TEN-001) — file: `src/backend/modules/game/tests/integration/f145_boss_assignment_test.go`
- [ ] T009 [P] [US1] Integration module identity (fake facade game TEST DOUBLE + facade thật trong `core-api` test env) F145-AC-02, F145-AC-05, F145-AC-06, F145-AC-07, F145-AC-08: assign/unassign/list `boss`, event `tenant_data.assigned`/`unassigned` (`owner_module = game`), gán mặc định khi `tenant.created` (`via = default_for_new_tenant`), replay cùng key, `409 IDEMPOTENCY_KEY_REUSED` — file: `src/backend/modules/identity/tests/integration/f145_boss_assignment_integration_test.go` — phải FAIL trước khi code
- [ ] T010 [P] [US1] Integration authorization + tenant F145-AC-09, F145-AC-10: `tenant_admin`, `school_admin`, `academic_manager`, `content_admin`, `game_designer`, `safety_moderator` gọi assign/unassign/list `boss` → `403 PERMISSION_DENIED` + audit `authz.denied`, không ghi gì; `createTenantClone` `boss` → `422` (TC-TEN-004) — file: `src/backend/modules/identity/tests/integration/f145_boss_assignment_integration_test.go` — phải FAIL trước khi code

### Implementation cho User Story 1

- [ ] T011 [US1] Thêm `"boss": ModuleGame` vào `owners` (comment F145, không thêm vào `cloneAllowlist`) — file: `src/backend/modules/identity/internal/domain/platformadmin/routing.go`
- [ ] T012 [US1] Kiểm adapter facade game của module identity chuyển `boss` sang `api.CommonInternalCommonV1ResourceType` sinh lại (không có switch theo loại cần sửa; nếu có thì thêm `boss`) — file: `src/backend/modules/identity/internal/infrastructure/` (adapter `OwnerServiceGateway` game)
- [ ] T013 [US1] Chạy `make arch-check`, `make test-contract` (bên gọi identity với fake facade, bên nhận game với ví dụ spec) — file: `src/backend/modules/game/api/facade_gen.go`

**Checkpoint**: User Story 1 chạy và kiểm độc lập được.

## Phase 4: User Story 2 — Gán boss trên "Dữ liệu tenant" của workspace D (Priority: P2)

### Tests cho User Story 2

- [ ] T014 [P] [US2] Vitest F145-AC-11, F145-AC-12: bộ chọn loại có "Boss" (vi/en); chọn `boss` + UUID → `listTenantAssignments` `resource_type = boss`; hộp gán gửi `assignToTenants` `boss` + `Idempotency-Key`; ẩn nút khi thiếu `action.platform_admin.tenant_data.assign`; `409 CONTENT_NOT_PUBLISHED` hiện thông báo dịch — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/__tests__/TenantDataBoss.test.tsx` — phải FAIL trước khi code

### Implementation cho User Story 2

- [ ] T015 [US2] `ASSIGNABLE_TYPES` += `'boss'`; nhãn `platform.resourceType.boss` vi "Boss" / en "Boss"; MOCK backend của test nhận `boss` (nhãn MOCK) — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/api/assignments.ts`, `src/cms/frontend/apps/portal/src/i18n/platform/vi.json`, `src/cms/frontend/apps/portal/src/i18n/platform/en.json`
- [ ] T016 [US2] `make web-lint`, `make web-test` (phạm vi workspace D) — file: `src/cms/frontend/apps/portal/`

## Phase 5: User Story 3 — Seed dev gán boss qua API (Priority: P3)

### Tests cho User Story 3

- [ ] T017 [P] [US3] Test `cmd/seed-content` (stack giả TEST DOUBLE) F145-AC-13: `boss_assignments` → `POST /admin/tenant-assignments` `resource_type = boss` chỉ cho tenant chưa có trong `listTenantAssignments`; chạy lại 0 yêu cầu gán — file: `src/backend/modules/game/cmd/seed-content/main_test.go` — phải FAIL trước khi code
- [ ] T018 [P] [US3] Test `cmd/seed` F145-AC-14: không còn gọi `AssignSeedQuests` với `ItemBoss` (không dòng gán boss sau `make seed-game` trên DB rỗng) — file: `src/backend/modules/game/cmd/seed/main_test.go` — phải FAIL trước khi code

### Implementation cho User Story 3

- [ ] T019 [US3] `cmd/seed-content`: gộp `boss_assignments` vào vòng gán qua API (resource_type theo `itemKinds` `boss_id` → `boss`), bỏ log "boss assignments are written by make seed-game" — file: `src/backend/modules/game/cmd/seed-content/main.go`
- [ ] T020 [US3] `cmd/seed`: bỏ nhánh gán boss; `seedfiles.BossAssignments` gỡ hoặc chỉ còn cho `cmd/seed-content`; sửa `$comment` DEV SEED của file gán — file: `src/backend/modules/game/cmd/seed/main.go`, `src/backend/modules/game/internal/infrastructure/seedfiles/world.go`, `src/backend/modules/game/seed/console/assignments.v1.json`

## Phase 6: Polish & Cross-Cutting

- [ ] T021 [P] Tài liệu sở hữu: ADMIN_PORTAL §3.7 (danh sách dữ liệu gán được thêm boss), DATABASE_DESIGN §2.0 (`resource_type` của `infra.tenant_resource_assignments` thêm `boss`), CHALLENGE_BOSS_SYSTEM §6 (boss platform gán tenant qua ADR-0029, F145), LOCAL_DEVELOPMENT §5 (`seed-game-content` gán boss qua API; `seed-game` không gán boss) — file: `docs/04-admin-portal/ADMIN_PORTAL.md`, `docs/07-backend/DATABASE_DESIGN.md`, `docs/01-game-design/CHALLENGE_BOSS_SYSTEM.md`, `docs/11-operations/LOCAL_DEVELOPMENT.md`
- [ ] T022 [P] CHANGELOG (một dòng dưới `### Added`/`### Changed` của `[Unreleased]`) + trạng thái F145 trong CODE_PLAN — file: `CHANGELOG.md`, `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`
- [ ] T023 Chạy [quickstart.md](quickstart.md) trên stack local (10 kịch bản) và ghi bằng chứng (trace_id kịch bản 3, ảnh màn hình "Dữ liệu tenant") — file: `specs/145-boss-tenant-assignment/quickstart.md`
- [ ] T024 Kiểm toàn bộ: `make specs-lint`, `node scripts/specs/check-features.mjs`, `node scripts/specs/check-cross-features.mjs`, `node scripts/docs/check-links.mjs`, `make lint MOD=identity`, `make lint MOD=game` — file: `specs/145-boss-tenant-assignment/tasks.md`

## Dependencies & Execution Order

- Setup → Foundational (T002–T005) → US1 (T006–T013) → US2 (T014–T016) và US3 (T017–T020) song song được → Polish (T021–T024).
- T011 phụ thuộc T004 (mã sinh có `boss`); T019 phụ thuộc US1 (API gán được `boss`); T020 chỉ sau T019 (không để boss mất gán trên stack dev giữa chừng).
- Module nhận (game, chỉ test) trước module gọi (identity) theo AGENTS §3.

## Definition of Done

- [ ] Mọi tiêu chí F145-AC-01…F145-AC-14 có test pass (ghi mã test/TC)
- [ ] `make gen-check`, `make lint`, `make test`, `make test-integration` (identity, game), `make test-contract`, `make arch-check`, `make web-test` xanh
- [ ] Constitution Check trong plan.md vẫn đạt; không mock trong đường chạy thật (R17)
- [ ] Tài liệu sở hữu, CHANGELOG cập nhật
- [ ] Trạng thái feature trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật
