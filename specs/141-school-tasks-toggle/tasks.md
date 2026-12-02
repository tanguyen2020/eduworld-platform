# Tasks: F141 — Ẩn/hiện mục "Nhà trường giao" trong game theo tenant; tenant `common` không hiện như một "Trường"

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó; fake/fixture gắn nhãn TEST DOUBLE/MOCK (R17); thứ tự: contract → identity (backend) → portal → client Godot (slot Godot riêng).

## Phase 1: Setup

- [x] T001 [P] Delta contract D1: `PermissionSet.feature_flags` (additive, `maxProperties: 200`, `propertyNames` `maxLength: 128` + pattern), mô tả `PlayerBootstrap.feature_flags` (khóa `learning.school_assignments_in_game`, mặc định `false`), mô tả `listFeatureFlags` (dòng seed) — file: `specs/openapi/eduworld-api.v1.yaml` — **Bằng chứng (2026-11-29):** `PermissionSet.feature_flags` (`maxProperties: 200`, `propertyNames` `maxLength: 128` + pattern, `additionalProperties: boolean`), mô tả `PlayerBootstrap.feature_flags` và `listFeatureFlags` trong bundle; không đổi `examples`
- [x] T002 Sinh lại: `node scripts/openapi/split-public.mjs`, `pnpm --filter @eduworld/portal gen:api` — file: `specs/openapi/modules/identity.v1.yaml`, `src/cms/frontend/apps/portal/src/shared/api/schema.gen.d.ts` — **Bằng chứng (2026-11-29):** `split-public.mjs` → `identity.v1.yaml`; `pnpm --filter @eduworld/portal gen:api` → `schema.gen.d.ts`; `gen:check` OK
- [x] T003 Kiểm contract: Spectral, `check-maxlength`, `check-enums`, `validate-schemas`, `check-problem-codes`, `check-portal-catalog`, `split-public`/`sync-platform-ops --check`, oasdiff `tufin/oasdiff:v1.11.7` 0 breaking — file: `specs/openapi/` — **Bằng chứng (2026-11-29):** check-features (111 feature, 0 lỗi), check-cross-features 0 lỗi, check-portal-catalog 0 lỗi, check-problem-codes 190/190, check-maxlength 6136 chuỗi 0 vi phạm, check-client-authoritative 0, check-enums 0 lỗi, validate-schemas 276 schema 0 lỗi, spectral-functions 6/6, split-public/sync-platform-ops `--check` khớp, postman video-lesson khớp; oasdiff `tufin/oasdiff:v1.11.7` 0 breaking

## Phase 2: Foundational (chặn mọi user story)

- [x] T004 Migration seed dòng `learning.school_assignments_in_game` (`feature`, `default_enabled = false`, `ON CONFLICT DO NOTHING`) + `atlas.sum` — file: `src/backend/modules/identity/migrations/20270205000141_f141_school_assignments_flag.sql` — **Bằng chứng (2026-11-29):** `20270205000141_f141_school_assignments_flag.sql` (INSERT … ON CONFLICT DO NOTHING), `atlas-sum.mjs` + `--check` OK; `TestSchoolAssignmentsFlag` đỏ trước migration (`seeded row: sql: no rows in result set`) → xanh
- [x] T005 [P] Unit domain F141-AC-01, F141-AC-15: bảng mặc định flag `feature` và `EffectiveFeatures` (ghi đè tenant > mặc định platform > mặc định code; tenant nil = platform) — file: `src/backend/modules/identity/internal/domain/settings/features_test.go` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `TestFeatureDefaults`, `TestEffectiveFeatures` FAIL (build: `undefined: FeatureDefaults`) → PASS
- [x] T006 Domain `settings.FeatureDefaults`, `ApplyFeatureDefaults`, `EffectiveFeatures`, hằng `FeatureFriendsEnabled`, `FeatureSchoolAssignmentsInGame` — file: `src/backend/modules/identity/internal/domain/settings/features.go` — **Bằng chứng (2026-11-29):** `features.go` (bảng mặc định một nơi, `ApplyFeatureDefaults`, `EffectiveFeatures`)

**Checkpoint**: nền tảng sẵn sàng.

## Phase 3: User Story 1 — Game ẩn "Nhà trường giao" khi tắt (Priority: P1) 🎯 MVP — phần backend

### Tests cho User Story 1

- [x] T007 [P] [US1] Integration F141-AC-01, F141-AC-02, F141-AC-21: bootstrap (`gameLogin` tenant trường và `common`) luôn có `learning.school_assignments_in_game = false` sau migration; `common` giữ `is_common_tenant`/`school.is_virtual` (TC-LMS-002) — file: `src/backend/modules/identity/tests/integration/game_login_integration_test.go`, `src/backend/modules/identity/tests/integration/school_assignments_flag_integration_test.go` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `TestGameLogin` (tenant trường + `common`: khóa luôn có, `false`; `common` giữ `is_common_tenant`/`school.is_virtual`), `TestSchoolAssignmentsFlag` PASS; đỏ ở bước dòng seed trước migration (phần mặc định code đỏ ở T005)

### Implementation cho User Story 1

- [x] T008 [US1] `BootstrapReader` áp `settings.ApplyFeatureDefaults` (thay nhánh riêng của `social.friends_enabled`) — file: `src/backend/modules/identity/internal/infrastructure/persistence/read/bootstrap_reader.go` — **Bằng chứng (2026-11-29):** `BootstrapReader` dùng `settings.ApplyFeatureDefaults`; `TestFeatureFlagsAndMenuCatalog` cập nhật (`len(fa) == 3`, khóa F141 `false`) PASS
- [x] T009 [US1] F141-AC-09: không đổi module learning; bằng chứng = diff không chạm `src/backend/modules/learning/` + trình tạo bài portal vẫn gửi được khi cờ tắt (T016) — file: `src/backend/modules/learning/` — **Bằng chứng (2026-11-29):** diff không chạm `src/backend/modules/learning/`; `wizard.test.tsx`, `detail.test.tsx` + `gameVisibility.test.tsx` (nút Tiếp/Nhắc vẫn bật khi cờ tắt) PASS

## Phase 4: User Story 2 — System Admin bật lại theo tenant (Priority: P1)

### Tests cho User Story 2

- [x] T010 [P] [US2] Integration F141-AC-10, F141-AC-11, F141-AC-12, F141-AC-13: `putFeatureFlag` của khóa F141 — role tenant `403`, thiếu `If-Match` `428`, cũ `412`, audit `feature_flag.updated`; ghi đè tenant A bật → bootstrap A `true`, B `false`; `inherit` → `false`; `getMyPermissions.feature_flags` theo tenant (TC-TEN-001, TC-TEN-004) — file: `src/backend/modules/identity/tests/integration/school_assignments_flag_integration_test.go` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `TestSchoolAssignmentsFlag` — tenant_admin/school_admin/content_admin `403`, `428`, `412`, thiếu lý do `422`, bản ghi không đổi khi bị từ chối; System Admin bật A → audit `feature_flag.updated` + `platform_settings.changed`; bootstrap A `true`/B `false`; `getMyPermissions` theo tenant; `inherit` → `false` — PASS
- [x] T011 [P] [US2] Vitest F141-AC-14: thẻ "Nhà trường giao trong game" (mặc định platform, chọn tenant, Bật/Tắt/Theo mặc định, lý do bắt buộc, xác nhận, `If-Match`, `412` → "Đã có người sửa", chỉ xem khi thiếu action) — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/__tests__/SchoolAssignmentsInGame.test.tsx` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `SchoolAssignmentsInGame.test.tsx` đỏ 4/4 (chưa có thẻ) → 4/4 PASS

### Implementation cho User Story 2

- [x] T012 [US2] Thẻ `SchoolAssignmentsInGameCard` trong `SystemSettingsPage` (hooks `useFeatureFlags`/`usePutFeatureFlag` sẵn có, tải đủ trang tới khi thấy khóa), i18n vi/en — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/settings/SchoolAssignmentsInGameCard.tsx`, `src/cms/frontend/apps/portal/src/workspaces/platform-admin/settings/SystemSettingsPage.tsx`, `src/cms/frontend/apps/portal/src/workspaces/platform-admin/i18n/{vi,en}.json` — **Bằng chứng (2026-11-29):** `SchoolAssignmentsInGameCard.tsx` (hiện khi có `action.platform_admin.feature_toggles.view`, sửa khi có `system_settings.edit` + ActionGate `feature_toggles.update`), i18n vi/en; MOCK feature flag theo tenant trong `platform-backend.ts`

## Phase 5: User Story 3 — Nhà trường biết bài chưa hiện trong game (Priority: P2)

### Tests cho User Story 3

- [x] T013 [P] [US3] Unit F141-AC-15: `Me.GetMyPermissions` trả `feature_flags` (fake `FeatureValues` TEST DOUBLE; nil → bảng mặc định; lỗi → `503`) — file: `src/backend/modules/identity/internal/application/query/me_features_test.go` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `TestGetMyPermissionsFeatureFlags` FAIL (build: `out.FeatureFlags undefined`) → PASS
- [x] T014 [P] [US3] Vitest F141-AC-16, F141-AC-17: thông báo ở trình tạo bài và trang chi tiết khi cờ khác `true`; không chặn tạo; không hiện khi `true` — file: `src/cms/frontend/apps/portal/src/workspaces/school-lms/lms/assignments/gameVisibility.test.tsx` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `gameVisibility.test.tsx` đỏ 2/3 (hai ca cờ tắt) → 3/3 PASS

### Implementation cho User Story 3

- [x] T015 [US3] Port `FeatureValues`, `featuretoggle.Source.Features` (cache `ew:fg:*` thêm `f`), `PermissionSet.FeatureFlags`, nối trong `wire.go` — file: `src/backend/modules/identity/internal/application/port/portal.go`, `src/backend/modules/identity/internal/application/query/me.go`, `src/backend/modules/identity/internal/infrastructure/featuretoggle/source.go`, `src/backend/modules/identity/wire.go` — **Bằng chứng (2026-11-29):** port `FeatureValues`, `Source.Features` (cache `ew:fg:*` thêm `f`, mục cũ thiếu `f` = miss; kiểm bằng Valkey thật trong `TestFeatureFlagsAndMenuCatalog`), `Me.Features` nối trong `wire.go` và môi trường HTTP test
- [x] T016 [US3] Hook `useFeatureFlag`, `GameVisibilityNotice` trong `AssignmentWizard` + `AssignmentDetailPage`, i18n `lms.*.json`, MOCK `feature_flags` trong `mock-backend.ts` — file: `src/cms/frontend/apps/portal/src/permissions/useFeatureFlag.ts`, `src/cms/frontend/apps/portal/src/workspaces/school-lms/lms/assignments/GameVisibilityNotice.tsx`, `src/cms/frontend/apps/portal/src/test/mock-backend.ts` — **Bằng chứng (2026-11-29):** `useFeatureFlag.ts`, `GameVisibilityNotice.tsx` trong wizard + chi tiết, `lms.gameVisibility.*` vi/en, MOCK `featureFlags` (mặc định như backend) trong `mock-backend.ts`/`lms-harness.tsx`

## Phase 6: User Story 1 + User Story 4 — client Godot (slot Godot riêng)

Tên trường bootstrap dùng: `feature_flags["learning.school_assignments_in_game"]` (bool, vắng = `false`), `is_common_tenant` (bool), `school.is_virtual` (bool) — đều đã có trong `PlayerBootstrap`, `AppState.feature_flags` đã lưu `feature_flags`.

### Tests cho client

- [ ] T017 [P] [US1] GdUnit4 F141-AC-03, F141-AC-04, F141-AC-05, F141-AC-06, F141-AC-07, F141-AC-08: model cờ (vắng = tắt), HUD không có `AssignmentsChip` và dồn nút, `NextStepHint` luôn khám phá, `OnboardingHint` 2 bước, `NotificationService` lọc `assignments_pending`/`assignment_new`/`assignment_results_released` (toast + hộp + chuông), `QuestJournal` không có `TabAssigned` và mở `active`, `board.school_assignments` ẩn, không gọi `AssignmentService.refresh`; cờ `true` → như F062/F064 — file: `src/game/tests/unit/core/test_school_assignments_gate.gd`, `src/game/tests/scene/hub/test_school_tasks_hidden.gd` — phải FAIL trước khi code
- [ ] T018 [P] [US4] GdUnit4 F141-AC-18, F141-AC-19, F141-AC-20: tab chat thế giới "Cộng đồng"/"Community" khi `is_common_tenant`, không tên trường ảo, test quét `locale/*.po` (khóa sau đăng nhập có "trường"/"school" → biến thể `.common` hoặc danh sách ẩn) — file: `src/game/tests/unit/chat/test_common_tenant_labels.gd`, `src/game/tests/unit/locale/test_common_tenant_wording.gd` — phải FAIL trước khi code

### Implementation cho client

- [ ] T019 [US1] Model thuần đọc cờ (`SchoolAssignmentsGate.enabled(AppState.feature_flags)`) — file: `src/game/scripts/core/school_assignments_gate.gd`
- [ ] T020 [US1] HUD ẩn `AssignmentsChip` + dồn nút; `NextStepHint.for_assignments` nhận cờ; `OnboardingHint` bỏ bước 2 — file: `src/game/scenes/ui/hud/main_hud.gd`, `src/game/scripts/core/next_step_hint.gd`
- [ ] T021 [US1] `NotificationService` lọc ba loại thông báo bài giao khi cờ tắt — file: `src/game/scripts/notifications/notification_service.gd`
- [ ] T022 [US1] `QuestJournal` ẩn tab + mặc định `active`; `ZoneRoot` ẩn `board.school_assignments` và không gọi `refresh_assignments` — file: `src/game/scenes/quest/quest_journal.gd`, `src/game/scripts/world/zone_root.gd`
- [ ] T023 [US4] Khóa `ui.chat.hub.tab.community` ("Cộng đồng"/"Community"), biến thể `.common` cho chuỗi sau đăng nhập, chọn khóa theo `is_common_tenant`, ẩn tên trường ảo; sinh lại `messages.pot`, `xx_PS.po` — file: `src/game/scripts/chat/chat_hub_service.gd`, `src/game/locale/{vi,en}.po`
- [ ] T024 Fixture hợp đồng client: bootstrap mẫu có khóa `learning.school_assignments_in_game` (`gen_fixtures`), ma trận khối + ảnh HUD/journal/chat ở `screenshots/` (cờ tắt/bật, tenant `common`) — file: `src/game/tests/contract/`, `specs/141-school-tasks-toggle/screenshots/`

## Phase 7: Polish & Cross-Cutting

- [ ] T025 Tài liệu sở hữu + CONFIG_DEFAULTS + PRD + CHANGELOG (SCHOOL_LMS §4.6, MULTITENANCY §8.3, ADMIN_PORTAL §3.10/§3.18, LEARNING_EXPERIENCE, STUDENT_GAME_UX_CORE/SOCIAL, API_DESIGN) — file: `docs/`, `CHANGELOG.md`
- [ ] T026 Chạy quickstart §2 với stack thật (bước 1–8 backend + portal; 2, 9, 10 cần client Godot) — file: `specs/141-school-tasks-toggle/quickstart.md`
- [ ] T027 Cập nhật dòng F141 trong CODE_PLAN và bằng chứng trong tasks.md — file: `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`

## Dependencies & Execution Order

- F015, F055, F057, F059, F062, F064, F096, F112, F135 Done/In progress với phần cần dùng đã có. Setup (T001–T003) → Foundational (T004–T006) → US1 backend (T007–T009) → US2 (T010–T012) → US3 (T013–T016) → client Godot (T017–T024, slot Godot riêng, sau khi backend lên main) → Polish.
- Trong mỗi story: test (FAIL) → code → test pass.

## Definition of Done

- [ ] Mọi tiêu chí F141-AC-01…F141-AC-21 có test pass và ghi mã test
- [ ] Gate backend (gofmt, build, vet ±integration, golangci-lint main + arch, archgen/allowedcallers/facadegen/infragen/tenancyguard/routematrix, unit + integration identity), specs (Spectral, maxlength, check-features, check-cross-features, validate-schemas, problem-codes, portal-catalog, split-public/sync-platform-ops `--check`, oasdiff 0 breaking), portal (vitest, lint, typecheck), Godot (`make godot-test`, `godot-export-check`) xanh
- [ ] Constitution Check trong plan.md vẫn đạt; không mock trong đường chạy thật (R17)
- [ ] Tài liệu sở hữu, CONFIG_DEFAULTS, CHANGELOG cập nhật
- [ ] Trạng thái feature trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật
