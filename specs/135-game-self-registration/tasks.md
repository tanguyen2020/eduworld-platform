# Tasks: F135 — Học sinh tự đăng ký trong game vào tenant chung (bước phụ huynh, mã khôi phục, chống lạm dụng)

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó; fake/fixture gắn nhãn TEST DOUBLE (R17); backend dưới `src/backend/modules/identity/`, client dưới `src/game/`, portal dưới `src/cms/frontend/apps/portal/`.

## Phase 1: Setup

- [x] T001 Kiểm tiền đề: adapter Keycloak Admin + thứ tự bước của `createCommonTenantStudents` (F010), hàng đợi email (F124), token một lần (F012), saga gộp (F045), form S01 (F061); thiếu thì dừng và làm feature đó trước — file: `src/backend/modules/identity/`, `src/game/scenes/auth/`
- [x] T002 [P] Delta OpenAPI D1, D6: 7 operation mới, schema, `account_source`, ví dụ; tách bundle, `make gen MOD=identity` — file: `specs/openapi/modules/identity.v1.yaml`, `specs/openapi/eduworld-api.v1.yaml`
- [x] T003 [P] Mã lỗi D2 (`REGISTRATION_DISABLED`, `REGISTRATION_LIMIT_REACHED`, `REGISTRATION_BUSY`, `RECOVERY_INVALID`, `LINK_EXPIRED`) — file: `docs/07-backend/API_DESIGN.md`, `scripts/specs/check-problem-codes.mjs` (dữ liệu)
- [x] T004 [P] Delta event D3 (`user.provisioned.source` thêm `self_registration`) và cài đặt platform D4 — file: `specs/events/payloads/identity/user.provisioned.v1.schema.json`, `docs/07-backend/EVENT_DESIGN.md`, schema cài đặt platform
- [x] T005 [P] Route APISIX công khai + rate limit + tắt log body (D5); khóa HMAC thiết bị `EW_IDENTITY_DEVICE_HASH_KEY` trong `.env.example` và SOPS — file: `deploy/apisix/`, `deploy/compose/.env.example`, `deploy/swarm/`
- [x] T006 [P] Khóa dịch `ui.register.*`, `ui.recovery.*`, `ui.error.<CODE>` (vi/en), mẫu thư `parent_email_confirm`, `parent_password_reset` (vi/en), văn bản điều khoản version đầu tiên (vi/en) để owner duyệt — file: `src/game/locale/{vi,en}.po`, `src/backend/modules/identity/internal/infrastructure/mail/templates/`, `src/backend/modules/identity/seed/registration_terms/` — **Bằng chứng (2026-11-29, phần client):** 80 khóa vi/en `ui.register.*`, `ui.recovery.*`, `ui.error.{REGISTRATION_DISABLED,REGISTRATION_LIMIT_REACHED,REGISTRATION_BUSY,RECOVERY_INVALID,USERNAME_TAKEN,LINK_EXPIRED}`, `ui.login.create_account`, `ui.login.forgot.*`, `ui.quest.empty_explore` (msgstr `ui.login.forgot_password_hint`/`_dialog` sửa theo ba lựa chọn); `messages.pot`, `xx_PS.po` sinh lại, `extract_pot --check`/`pseudo_locale --check` OK; mẫu thư + văn bản điều khoản đã có từ phần backend (T048 chờ owner duyệt)

## Phase 2: Foundational (chặn mọi user story)

- [x] T007 Ent schema `self_registrations`, `recovery_codes`, `recovery_attempts`, `parent_link_tokens` (mixin `entx`, `MaxLen`), cột `identity.users.account_source` + backfill; `make migrate-diff`, RLS/GRANT viết tay — file: `src/backend/modules/identity/internal/infrastructure/persistence/ent/schema/`, `src/backend/modules/identity/migrations/`
- [x] T008 Domain `selfreg` (AgeGradeRule, UsernamePolicy, RecoveryCode, ConsentEvidence, RegistrationLimits) + unit test — file: `src/backend/modules/identity/internal/domain/selfreg/`
- [x] T009 Port + repo ent (write/read) và `DeviceHasher` có version khóa — file: `src/backend/modules/identity/internal/application/port/`, `src/backend/modules/identity/internal/infrastructure/persistence/`
- [x] T010 Đăng ký route + handler khung trong `module.go` (binary `core-api`), `authz` cho API quản trị — file: `src/backend/modules/identity/module.go`, `src/backend/modules/identity/internal/presentation/http/selfreg_handler.go`
- [x] T011 [P] Godot: `RegistrationService`, `RecoveryService` khung + fixture contract sinh từ example (TEST DOUBLE) — file: `src/game/scripts/authentication/`, `src/game/tools/gen_fixtures.mjs`, `src/game/tests/fixtures/contract/` — **Bằng chứng (2026-11-29):** `RegistrationService` (terms + switch, `registerStudent` public, `Idempotency-Key` UUIDv7 theo dấu vân tay body trong RAM), `RecoveryService`, `RegistrationTermsModel`, `RegistrationFormModel`, `ForgotPasswordModel`; fixture contract `RegistrationTerms`, `SelfRegistrationResult`, `SelfRegistrationProblem`, `PasswordRecoveryResult`, `getRegistrationTerms.200`, `registerStudent.201`, `recoverStudentPassword.200` (commit riêng, `gen_fixtures --check` OK)

**Checkpoint**: nền tảng sẵn sàng.

## Phase 3: User Story 1 — Tự tạo tài khoản và vào game (Priority: P1) 🎯 MVP

### Tests cho User Story 1

- [x] T012 [P] [US1] Integration F135-AC-03, F135-AC-04, F135-AC-05: tạo đủ bản ghi + Keycloak thật, outbox `user.provisioned` `source = self_registration` + `student.placement_changed` không PII, bù Keycloak khi transaction lỗi (TC-AUTH-102, TC-AUTH-106) — file: `src/backend/modules/identity/tests/integration/self_registration_test.go` — phải FAIL trước khi code
- [x] T013 [P] [US1] Unit + integration F135-AC-07, F135-AC-08, F135-AC-09: biên tuổi/khối, tiền tố dành riêng, trường lạ, trùng tên (khác hoa thường, tenant khác, soft-delete), giới nghiêm (TC-AUTH-103, TC-AUTH-092) — file: `src/backend/modules/identity/internal/domain/selfreg/age_grade_rule_test.go`, `src/backend/modules/identity/tests/integration/self_registration_validation_test.go` — phải FAIL trước khi code
- [x] T014 [P] [US1] Scene F135-AC-01, F135-AC-02, F135-AC-06: nút theo `enabled`, đủ 5 bước không ô họ tên, sau `201` gọi `gameLogin` và xóa mật khẩu khỏi RAM (TC-AUTH-102) — file: `src/game/tests/scene/auth/test_register_flow.gd`, `src/game/tests/unit/auth/test_registration_service.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** viết trước — đỏ: suite không nạp được (`Could not find type "RegisterScreen"`/`"RegistrationService"`/`"RegistrationFormModel"`) → `test_registration_service.gd` 6/6, `test_register_flow.gd` 5/5 PASS (file thật `tests/unit/authentication/`, thư mục unit có sẵn)

### Implementation cho User Story 1

- [x] T015 [US1] Command `RegisterStudent` theo luồng plan.md (Keycloak trước transaction, bù, outbox, audit) + query `GetRegistrationTerms` — file: `src/backend/modules/identity/internal/application/command/selfreg/register_student.go`, `src/backend/modules/identity/internal/application/query/selfreg/get_registration_terms.go`
- [x] T016 [US1] Handler `registerStudent`, `getRegistrationTerms` (`no-store`, Problem Details) — file: `src/backend/modules/identity/internal/presentation/http/selfreg_handler.go`
- [x] T017 [US1] Godot màn `Register` (bước khối, ngày sinh, tài khoản, phụ huynh — US2 điền nội dung bước), nút "Tạo tài khoản" trên S01, nối `AuthService.login` — file: `src/game/scenes/auth/Register.tscn`, `src/game/scenes/auth/register*.gd`, `src/game/scenes/auth/login_form.gd` — **Bằng chứng (2026-11-29):** `Register.tscn` + `register_screen.gd` (một cửa sổ: thanh tiến độ "Bước n/5", Mây + hướng dẫn, 4 bước + mã, ✕ Đóng xóa mọi ô; các bước dựng trong một script thay vì `register_*_step.gd`), "Tạo tài khoản" trên S01 theo `getRegistrationTerms.enabled`, `CURFEW_ACTIVE` → `AuthService.show_curfew_notice`, "Vào game" → `AuthService.login` (mật khẩu RAM, xóa ngay)

**Checkpoint**: US1 chạy và kiểm độc lập được.

## Phase 4: User Story 2 — Bước phụ huynh, bằng chứng, email tùy chọn (Priority: P1)

### Tests cho User Story 2

- [x] T018 [P] [US2] Integration F135-AC-11, F135-AC-12, F135-AC-13, F135-AC-14, F135-AC-15: bằng chứng (server time, version, HMAC, không IP/UA), email mã hóa + thư xếp hàng, link một lần/hết hạn `410`, giới hạn thư/địa chỉ, version điều khoản cũ `422` (TC-AUTH-104) — file: `src/backend/modules/identity/tests/integration/self_registration_evidence_test.go` — phải FAIL trước khi code
- [x] T019 [P] [US2] Scene F135-AC-10: ô đồng ý không đánh dấu sẵn, nút mờ, "Đọc to", gửi `terms_version` (TC-AUTH-104) — file: `src/game/tests/scene/auth/test_parent_step.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `test_parent_step.gd` viết trước — đỏ (`RegisterScreen`/`ReadAloud` chưa có) → 3/3 PASS
- [x] T020 [P] [US2] Vitest trang công khai xác nhận email (thành công, `410`) — file: `src/cms/frontend/apps/portal/src/public/parent/ParentConfirmPage.test.tsx` — phải FAIL trước khi code

### Implementation cho User Story 2

- [x] T021 [US2] Lưu bằng chứng + email (mã hóa, HMAC) trong `RegisterStudent`; command `ConfirmParentEmail`; mẫu thư qua hàng đợi F124 — file: `src/backend/modules/identity/internal/application/command/selfreg/confirm_parent_email.go`, `src/backend/modules/identity/internal/infrastructure/mail/templates/`
- [x] T022 [US2] Bước phụ huynh trong Godot (văn bản thuần, "Đọc to", ô email tùy chọn) — file: `src/game/scenes/auth/register_parent_step.gd` — **Bằng chứng (2026-11-29):** bước phụ huynh: điều khoản văn bản thuần (`auto_translate` tắt, ô cuộn riêng, ngắn hơn trên điện thoại), ô "Tôi là phụ huynh và đồng ý" (không đánh dấu sẵn) ngay dưới, "Đọc to điều khoản" (TTS `ReadAloud`), email phụ huynh tùy chọn (254, gợi ý định dạng); `422 parent_consent.terms_version` → tải lại điều khoản + bỏ đánh dấu (file thật `register_screen.gd`)
- [x] T023 [US2] Trang công khai `/phu-huynh/xac-nhan` (shell công khai, không nạp workspace) — file: `src/cms/frontend/apps/portal/src/public/parent/ParentConfirmPage.tsx`, router công khai

## Phase 5: User Story 3 — Mã khôi phục và "Quên mật khẩu" (Priority: P1)

### Tests cho User Story 3

- [x] T024 [P] [US3] Integration F135-AC-17, F135-AC-18, F135-AC-19, F135-AC-20: băm argon2id, replay không mã, khôi phục đổi mật khẩu + mã mới + thu hồi phiên + `user.access_revoked`, `401` chung thời gian không phân biệt, `429` không khóa đăng nhập, `202` luôn, link phụ huynh đặt lại (TC-AUTH-105) — file: `src/backend/modules/identity/tests/integration/password_recovery_test.go` — phải FAIL trước khi code
- [x] T025 [P] [US3] Scene F135-AC-16, F135-AC-21: màn mã (nhóm 4, "Đã ghi lại mã" bắt buộc, không lưu đĩa), "Quên mật khẩu?" ba lựa chọn, xóa ô sau mỗi lần gửi (TC-AUTH-105) — file: `src/game/tests/scene/auth/test_recovery_code_card.gd`, `src/game/tests/scene/auth/test_forgot_password.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `test_recovery_code_card.gd` 3/3, `test_forgot_password.gd` 4/4 viết trước — đỏ (`RecoveryCodeCard`, `ForgotPasswordScreen` chưa có) → PASS
- [x] T026 [P] [US3] Vitest trang công khai đặt lại mật khẩu qua link — file: `src/cms/frontend/apps/portal/src/public/parent/ParentResetPasswordPage.test.tsx` — phải FAIL trước khi code

### Implementation cho User Story 3

- [x] T027 [US3] Commands `RecoverStudentPassword`, `RequestParentPasswordReset`, `ResetPasswordByParentLink` + handler — file: `src/backend/modules/identity/internal/application/command/selfreg/`, `src/backend/modules/identity/internal/presentation/http/selfreg_handler.go`
- [x] T028 [US3] Godot `RecoveryCodeCard`, `ForgotPassword` + `RecoveryService` — file: `src/game/scenes/auth/recovery_code_card.gd`, `src/game/scenes/auth/forgot_password.gd`, `src/game/scripts/authentication/recovery_service.gd` — **Bằng chứng (2026-11-29):** `RecoveryCodeCard` (mã nhóm 4 cỡ lớn, "Đọc to" từng ký tự, "Đã ghi lại mã" cạnh mã, hướng dẫn "Chép lại / chụp lại", replay → câu "Tài khoản đã tạo…"), `ForgotPassword.tscn` + `ForgotPasswordScreen` (khôi phục bằng mã → mã mới một lần; link phụ huynh luôn cùng một câu; xóa mã + mật khẩu sau mỗi lần gửi), `RecoveryService`; S01 "Quên mật khẩu?" mở ba lựa chọn
- [x] T029 [US3] Trang `/phu-huynh/dat-lai-mat-khau` — file: `src/cms/frontend/apps/portal/src/public/parent/ParentResetPasswordPage.tsx`

## Phase 6: User Story 4 — Chống lạm dụng, idempotency, công tắc (Priority: P2)

### Tests cho User Story 4

- [x] T030 [P] [US4] Integration F135-AC-22, F135-AC-23, F135-AC-24, F135-AC-25: giới hạn thiết bị từ PostgreSQL (không IP), trần giờ, idempotency (replay/khác body), audit + metric, công tắc (role tenant `403`) (TC-AUTH-106) — file: `src/backend/modules/identity/tests/integration/self_registration_limits_test.go` — phải FAIL trước khi code
- [x] T031 [P] [US4] Test F135-AC-26: route công khai không cần token/`X-Tenant-Id`, rate limit APISIX, không log body (TC-AUTH-100) — file: `deploy/apisix/tests/`, `src/backend/modules/identity/tests/integration/public_auth_routes_log_test.go` — phải FAIL trước khi code

### Implementation cho User Story 4

- [x] T032 [US4] `RegistrationLimits` + đếm SQL có điều kiện tenant + soft-delete (có test), công tắc từ cài đặt platform (cache theo F015), metric — file: `src/backend/modules/identity/internal/infrastructure/persistence/registration_counter.go`, `src/backend/modules/identity/internal/application/command/selfreg/register_student.go`

## Phase 7: User Story 5 — Đủ tính năng như học sinh tenant chung, gộp, dọn (Priority: P2)

### Tests cho User Story 5

- [x] T033 [P] [US5] E2E chéo module F135-AC-27: cùng bộ kiểm quyền (chat policy, kết bạn, club, ghép trận, quest, luyện tập) cho học sinh `self_registration` và `platform_common` → cùng kết quả; quét mã: không nhánh nào đọc `account_source` ngoài màn quản trị (TC-AUTH-102, TC-CHAT-047) — file: `tests/e2e/self_registered_parity_test.go`, `src/backend/tools/archcheck/` — phải FAIL trước khi code — ✅ 2026-11-29: `src/backend/cmd/worker/self_registered_parity_integration_test.go::TestSelfRegisteredStudentParity` (vị trí theo Clarifications 2026-11-29) + quét mã `tests/contract/account_source_scope_test.go`
- [x] T034 [P] [US5] Scene F135-AC-28: "Nhà trường giao" rỗng thân thiện — file: `src/game/tests/scene/hub/test_school_tasks_empty.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `test_school_tasks_empty.gd` viết trước — đỏ (1 lỗi + 1 thất bại: không có `EmptyCoach`) → 1/1 PASS
- [x] T035 [P] [US5] Integration F135-AC-29, F135-AC-30: saga gộp giữ XP/vật phẩm/quest/attempts (câu hỏi mở F135-2), dọn + ẩn danh hóa xóa ngày sinh/email/mã (TC-AUTH-107) — file: `src/backend/modules/identity/tests/integration/self_registered_lifecycle_test.go` — phải FAIL trước khi code — 2026-11-29: AC-30 ✅ (`TestSelfRegisteredCleanupLikeCommon`, `TestSelfRegisteredAnonymize`); AC-29 ❌ không đạt được bằng F045 — `TestSelfRegisteredMergeAcrossTenantsRefused` ghim hành vi từ chối an toàn, gộp chéo tenant cần feature + ADR riêng (F135-2, Clarifications 2026-11-29) — **2026-11-29:** phần AC-30 đạt; AC-29 (gộp chéo tenant) owner hoãn sang F139 (Deferred), hiện từ chối an toàn (`TestSelfRegisteredMergeAcrossTenantsRefused`)

### Implementation cho User Story 5

- [x] T036 [US5] Ẩn danh hóa mở rộng (`self_registrations.parent_email_*`, `recovery_codes` revoke `anonymized`); trạng thái rỗng "Nhà trường giao" nếu thiếu — file: `src/backend/modules/identity/internal/application/command/lifecycle/anonymize_user.go`, `src/game/scenes/ui/hud/` — 2026-11-29: phần backend ✅ (`write/anonymize_repo.go`, `TestSelfRegisteredAnonymize`; API trả danh sách rỗng `data: []` cho "Nhà trường giao" — `TestSelfRegisteredStudentParity`); còn trạng thái rỗng phía Godot (slot Godot) — **Bằng chứng (2026-11-29, phần client):** tab "Nhà trường giao" rỗng → Mây + "Em chưa có bài nhà trường giao. Mình cùng khám phá thế giới nhé!" (`QuestJournal` `EmptyCoach`), cùng một màn cho mọi học sinh (không rẽ nhánh `account_source`)

## Phase 8: User Story 6 — System Admin quản lý (Priority: P2)

### Tests cho User Story 6

- [x] T037 [P] [US6] Integration F135-AC-31, F135-AC-32, F135-AC-33: `account_source` + lọc + phân trang, tenant isolation (role tenant `404`), bằng chứng (email che, audit mỗi lần xem), `resetStudentPassword` cấp mã mới (TC-AUTH-107) — file: `src/backend/modules/identity/tests/integration/self_registration_admin_test.go` — phải FAIL trước khi code
- [x] T038 [P] [US6] Vitest + Playwright portal: nhãn/bộ lọc "Tự đăng ký", khung bằng chứng — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/__tests__/SelfRegistered.test.tsx` (+ `SystemSettings.test.tsx`, `src/auth/ParentPages.test.tsx`), `src/cms/frontend/apps/portal/tests/e2e/platform/self-registered.spec.ts` (@F135, 5 test) — phải FAIL trước khi code — ✅ 2026-11-29 (bằng chứng dưới)

### Implementation cho User Story 6

- [x] T039 [US6] Query `GetSelfRegistrationEvidence`, `account_source` trong query danh sách, mở rộng `ResetStudentPassword` — file: `src/backend/modules/identity/internal/application/query/selfreg/get_self_registration_evidence.go`, `src/backend/modules/identity/internal/application/command/account/reset_student_password.go`
- [x] T040 [US6] Portal: nhãn, bộ lọc, khung bằng chứng ở chi tiết học sinh tenant `common` — file: `src/cms/frontend/apps/portal/src/workspaces/platform/students/`

## Phase 9: User Story 7 — Giao diện lớp 1–9, điện thoại, song ngữ, riêng tư (Priority: P2)

### Tests cho User Story 7

- [x] T041 [P] [US7] Ma trận khối + pseudo-locale F135-AC-34, F135-AC-35, F135-AC-36 cho mọi màn mới (TC-UI-003, TC-I18N-006) — file: `src/game/tests/scene/test_grade_band_matrix.gd`, `src/game/tests/scene/test_pseudo_locale.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `test_f135_band_matrix.gd` + `tests/fakes/f135_screens.gd` (12 màn × 4 khối × 4 cửa sổ + `en`/pseudo, nút chính + ô đồng ý + "Đã ghi lại mã" phải thấy không cần cuộn) viết trước — đỏ (`F135Screens` chưa có); các lần đỏ sau đó dẫn tới sửa: mã + nút chồng cao trên điện thoại, ô đồng ý dưới nếp gập, chữ dài pseudo → 4/4 PASS
- [x] T042 [P] [US7] Unit F135-AC-37, F135-AC-38: quét log/telemetry/`user://` không mật khẩu/mã/ngày sinh/email; không WebView/trang Keycloak (TC-AUTH-100, TC-AUTH-001) — file: `src/game/tests/unit/auth/test_registration_privacy.gd`, `src/game/tests/unit/auth/test_auth_boundaries.gd` — phải FAIL trước khi code — **Bằng chứng (2026-11-29):** `test_registration_privacy.gd` viết trước — đỏ (`RegistrationFormModel` chưa có) → 2/2 PASS (log ring buffer, telemetry, file `user://` không có mật khẩu/mã/ngày sinh/email; script màn không mở trình duyệt/WebView/Keycloak, không ghi đĩa, không có bảng tuổi/khối hay tiền tố dành riêng)

### Implementation cho User Story 7

- [x] T043 [US7] Bố cục `compact` (F125), "Đọc to" mỗi bước, ✕ Đóng, lỗi cạnh ô có icon + chữ; sửa theo ma trận tới khi xanh — file: `src/game/scenes/auth/register*.gd`, `src/game/scenes/auth/forgot_password.gd` — **Bằng chứng (2026-11-29):** `compact`: Mây + bong bóng ẩn, "Đọc to" ở chân cửa sổ, ô điều khoản ngắn, mã dùng cỡ chữ lớn nhỏ hơn để "Đã ghi lại mã" nằm cạnh; lỗi cạnh bước bằng icon + chữ (`FieldErrorIcon`/`FieldError`); một ✕ Đóng đỏ mỗi cửa sổ; ma trận T041 xanh — **Phone polish (2026-11-29, sau khi owner xem ảnh 740×360):** `BandLayoutProbe.overlapping_controls` (điều khiển bấm được bất kỳ cha nào giao nhau, kể cả bị hộp cuộn cắt dở ngay trên hàng nút chân) + `hidden_icons` (icon nút ≥ 3:1 trên nền của trạng thái) thêm vào `test_f135_band_matrix.gd`, cùng "một nút đọc to mỗi bước", ô điều khoản ≥ 3 dòng, thẻ mã + câu hướng dẫn và lỗi thấy trọn — đỏ 3/4 test ("Đọc to điều khoản" dưới hàng chân, ô mật khẩu cắt nửa trên nút "Tiếp", icon nút chính mờ không thấy, `send` trắng trên nút phụ, hai "Đọc to", câu hướng dẫn mã bị cắt) → sửa: bước tài khoản/phụ huynh/"Quên mật khẩu" hai cột, nhãn cạnh ô trên điện thoại (`UiBuild.label_row`), một "Đọc to" ở chân đọc hướng dẫn + điều khoản, "Đọc mã" cạnh mã, lỗi ở đầu bước, Theme `icon_disabled_color` → 4/4 PASS; ảnh `screenshots/*-polish-*` (1280×720, 844×390, 740×360; vi `g1_3`, `g8_9`, en). Cổng: GdUnit4 toàn bộ 326 suite / 1841 case → 2 fail (ma trận pseudo khi thử tỉ lệ nhãn 0,7 — trả về 0,8; `messages.pot` chưa sinh lại cho `ui.recovery.read_code`) → sửa, chạy lại 12 suite liên quan (F135/F136, auth, settings, grade band, extract_pot) 92/92 pass; lint Godot (check_typed, theme_overrides, layers, signals, art, bake_art, brand_assets, extract_pot, pseudo_locale, gen_fixtures, no_admin_ui) OK; `design` test 57/57, `design-tokens-check` OK (958/958 cặp tương phản)
- [x] T044 [US7] Alert số đăng ký bất thường + runbook ngắn — file: `deploy/observability/prometheus/rules/identity.yml`, `docs/11-operations/runbooks/`

## Phase 10: Polish & Cross-Cutting

- [x] T045 Chạy lệnh quickstart §3 (Go identity, specs, Godot, web) và ghi số pass/fail — file: `specs/135-game-self-registration/tasks.md`
- [x] T046 Chụp ảnh trước/sau theo F135-AC-36, xem từng ảnh, ghi bảng ở quickstart §5 — file: `specs/135-game-self-registration/screenshots/`, `specs/135-game-self-registration/quickstart.md` — **Bằng chứng (2026-11-29):** 144 ảnh `screenshots/f135_*` (12 màn × 844×390/740×360 × 4 khối `vi` + 1280×720 `g1_3`/`g8_9` + mẫu `en`), xem từng nhóm, lỗi thấy → sửa ghi ở quickstart §5
- [x] T047 Chạy quickstart §2 với stack thật (Keycloak, Mailpit) và ghi kết quả — file: `specs/135-game-self-registration/quickstart.md` — 2026-11-29: một phần (kịch bản 2, 6, 10, 14, 15 chạy sống — quickstart §5); **xong 2026-11-29 09:34–10:43 ICT**: #1–#4, #6, #8–#10, #13, #19, #20 chạy sống trên gateway `localhost:9080` + Mailpit, tất cả đạt (`createGameSession` với `X-Tenant-Id` lấy từ `bootstrap` → `201`; mã khôi phục đúng → mật khẩu + mã mới, phiên D1 bị thu hồi; 5 × `401` rồi `429`, đăng nhập vẫn `200`; xác nhận email `204`/`410`; link đặt lại `200`/`410`; nhân sự `403 GAME_ACCESS_STUDENT_ONLY`; quét log 0 lộ); #5 quan sát; #7, #11, #12, #17 bằng integration test (không giả lỗi/tràn tải/đổi cài đặt trên stack dùng chung — spec Clarifications 2026-11-29 T047); #16 hoãn F139. Một học sinh mới `e2e-selfreg-c22fc6` (+ user Keycloak mồ côi `e2e-selfreg-af320b` của lần chạy hỏng đầu, đã tắt), 2 lần đăng nhập học sinh, 1 lần nhân sự
- [x] T048 Owner duyệt văn bản điều khoản version đầu; ghi khuyến nghị pháp chế (câu hỏi mở F135-4) — file: `src/backend/modules/identity/seed/registration_terms/`, `docs/12-project/OPEN_QUESTIONS.md` — **xong 2026-11-29:** owner duyệt văn bản điều khoản version `2026-11-28` [Confirmed — owner 2026-11-29]; khuyến nghị giữ nguyên: pháp chế rà soát văn bản và cách đồng ý bằng ô đánh dấu trước khi mở ngoài pilot (ADR-0104 mục 9)
- [x] T049 Cập nhật tài liệu sở hữu nếu triển khai đổi chi tiết (ACCOUNT_PROVISIONING §3.5, KEYCLOAK_SSO, CHILD_SAFETY §3.6, DATA_PRIVACY §2, STUDENT_GAME_UX_CORE S01), CODE_PLAN dòng F135, CHANGELOG — file: `docs/09-identity/ACCOUNT_PROVISIONING.md`, `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`, `CHANGELOG.md`

## Bằng chứng triển khai backend + portal (2026-11-28/29)

Phần Godot (T011, T014, T017, T019, T022, T025, T028, T034, T041, T042, T043, T046 và phần client của T006, T036) **đã làm 2026-11-29** — xem mục "Bằng chứng triển khai client Godot" bên dưới. T033 (e2e chéo module) chỉ có phần quét mã; T035 chỉ có phần ẩn danh hóa (saga gộp = câu hỏi mở F135-2); T038 có Vitest, chưa có Playwright.

| Test (viết trước) | Lần chạy đầu (FAIL) | Sau triển khai (PASS) |
|---|---|---|
| `internal/domain/selfreg/selfreg_test.go` (7 test: năm học, ngày sinh/khối, tên đăng nhập + tiền tố, mã khôi phục, email, ngày ICT, đồng ý) | build failed: `undefined: ErrDateFuture`… | ok |
| `internal/infrastructure/selfregcrypto/crypto_test.go` (4 test: thiếu khóa, xoay khóa HMAC, AES-GCM, argon2id) | viết cùng adapter | ok |
| `pkg/httpx/public_idempotency_test.go` (route công khai idempotent cần `PublicIdempotencySubject`) | viết cùng middleware | ok |
| `internal/infrastructure/mail/staff_test.go` (`TestStaffMailTemplates` + `TestParentMailTemplates`) | FAIL: danh sách mẫu thiếu 2 mẫu phụ huynh | ok |
| `tests/integration/self_registration_test.go` (9 test, F135-AC-03…AC-25, AC-30…AC-33) | lần 1: 8/9 FAIL (`503` do CHECK `users_display_name_chk`); lần 2: 3 FAIL (CHECK `platform_settings_key_check` → `500` khi tắt công tắc; giới hạn khôi phục đếm sai trong test; fixture) | 9/9 ok sau migration mở rộng hai CHECK |
| `tests/integration/school_scope_integration_test.go` `TestSchoolScopedRoutes` | FAIL: thêm field `account_source` | ok (danh sách field cập nhật) |
| `tests/contract/no_self_registration_test.go` (F010-AC-26 sửa theo ADR-0104) | FAIL: route `/auth/game/register` bị coi là tự đăng ký cấm | ok |
| `tests/contract/account_source_scope_test.go` (F135-AC-27) | FAIL lần đầu (bắt nhầm khóa cài đặt `self_registration`) | ok |
| Portal `src/auth/ParentPages.test.tsx` (7 test) | FAIL: `Failed to resolve import "./ParentPages"` | 7/7 ok |
| Portal `platform-admin/__tests__/SelfRegistered.test.tsx` (nhãn, bộ lọc, bằng chứng) + `SystemSettings.test.tsx` (công tắc) | viết trước màn | ok |
| promtool `identity.test.yaml` `SelfRegistrationSpike` | — | SUCCESS |

Gate (2026-11-29): gofmt sạch; `go build ./...`; `go vet` ± `-tags integration`; golangci-lint main + arch (`--build-tags integration`) identity + httpx 0 issue; archgen 0 vi phạm, ewlint, routematrix (615 operation, 0 vấn đề), entlint, tenancyguard, allowedcallers/facadegen/infragen/routegroups `--check`; specs: check-features, check-cross-features, check-portal-catalog, check-problem-codes (189 mã), check-maxlength (0 vi phạm), check-enums, validate-schemas, check-client-authoritative, split-public/sync-platform-ops `--check`, spectral-functions 6/6, check-acl-templates; oasdiff `tufin/oasdiff:v1.11.7` 0 breaking (spec chỉ thêm); APISIX check-routes/check-no-body-logging/node test 45/45; check-secret-refs 2 môi trường ok; check-alerts 0 vi phạm; docs check-links 0 hỏng, RTM khớp; portal ESLint sạch, `tsc` sạch, `gen:check` khớp; `gen_fixtures.mjs --check` OK (285 file — fixture Godot không đổi).

## Bằng chứng T033, T035, T038 (2026-11-29)

Chỉ thêm test + tài liệu (không đổi mã sản phẩm, contract, migration). Quyết định ở spec Clarifications 2026-11-29.

| Test (viết trước) | Lần chạy đầu (FAIL) | Sau cùng (PASS) |
|---|---|---|
| `cmd/worker/self_registered_parity_integration_test.go::TestSelfRegisteredStudentParity` (T033, core-api + worker events thật, Keycloak TEST DOUBLE) | lần 1: `428 IDEMPOTENCY_KEY_REQUIRED` (test quên `Idempotency-Key`); lần 2: chiếu `ref.students` 4 module đạt, nhưng `/auth/session` `404` cả hai (bootstrap game lấy từ `gameLogin`, không phải route đó) và danh sách đọc sai khóa `items` (API trả `data`) | PASS (60 s): `gameLogin` hai em, PlayerBootstrap giống nhau, 14 lời gọi cùng mã (`201` game session, `200` hồ sơ/quest/luyện tập/"Nhà trường giao" `data: []`/bạn bè/channel/club/chế độ/rating, `201` mã kết bạn, `404` party; tiến trình/XP `503` cả hai vì database thử chưa có cấu hình tiến trình), kết bạn hai em chạy, quét 4 database không thấy ngày sinh/email phụ huynh/tên đăng nhập |
| `self_registered_lifecycle_test.go::TestSelfRegisteredMergeAcrossTenantsRefused` (T035, AC-29 — F135-2) | viết theo AC-29 (chờ `202`): FAIL `404 NOT_FOUND` — F045 chỉ gộp trong một tenant | test đổi sang ghim hành vi từ chối an toàn (`404` hai hướng, không ghi gì) → PASS; **AC-29 vẫn mở** |
| `self_registered_lifecycle_test.go::TestSelfRegisteredCleanupLikeCommon` (T035, AC-30) | PASS ngay lần đầu (hành vi có sẵn từ F016; test ghim nó) | PASS |
| Sửa audit sink (phát hiện bởi T038 trên stack): integration `audit_sink_integration_test.go::TestAuditSinkTenantEventInConsumerTx` + unit `pkg/outbox/scope_test.go::TestEventScope` | FAIL: `audit insert: ERROR: permission denied for table audit_logs (SQLSTATE 42501)` — đúng lỗi của 938 dead letter trên stack | PASS sau `PlatformTx` (`TestAuditSink` cũ vẫn PASS); e2e T033 thêm kiểm `user.self_registered` trong `audit.audit_logs` → PASS (90 s) |
| Playwright `tests/e2e/platform/self-registered.spec.ts` @F135 (T038, stack compose thật, portal dev của worktree) | 2 test trang công khai FAIL: kiểm "không API nào khác" bắt lời khôi phục phiên `token:refresh` của shell (đúng thiết kế F051) | trang công khai 2/2 PASS; công tắc `self_registration_enabled` tắt → bật lại PASS (đọc lại `registration-terms` `enabled = true`); link thật Mailpit PASS (lần 1 dừng ở kiểm URL trang đặt lại → test chờ form), nhãn/bộ lọc/bằng chứng + audit PASS sau sửa audit sink (lần 1 FAIL: audit không vào Nhật ký) — 5/5 test @F135 đã PASS trên stack (quickstart §5) |

Gate (2026-11-29, lần 2 sau sửa audit sink): gofmt sạch; `go build ./...`; `go vet` ± `-tags integration` (`./...`); golangci-lint main + arch (`--build-tags integration`, `./cmd/... ./modules/identity/... ./pkg/outbox/...`) 0 issue; unit `./modules/identity/... ./cmd/... ./pkg/...` + contract 253 package ok; integration `./pkg/outbox/` ok (35 s), `TestAuditSink*` ok. Lần 1: golangci-lint main + arch 0 issue (lần đầu 4 issue trong test mới — `rowserrcheck`, `sqlclosecheck`, `unused` — đã sửa); archgen 750 package 0 vi phạm, allowedcallers/facadegen/infragen/routegroups `--check`, ewlint, routematrix 617 operation 0 vấn đề, entlint, tenancyguard; unit `./modules/identity/... ./cmd/...` + contract (`pkg/testkit/contract`, `cmd/internal/wiring`, `-run Facade ./modules/...`) 223 package ok; integration `TestSelfRegisteredStudentParity` PASS (56 s), identity 12 test F135 (`TestRegisterStudent*`, `TestSelfRegistration*`, `TestRecoverStudentPassword`, `TestParentEmailFlow`, `TestSelfRegistered*`, `TestSchoolScopedRoutes`) ok (139 s); check-features 108 feature 0 lỗi, check-cross-features 0 lỗi, docs check-links 0 hỏng, RTM khớp; portal ESLint sạch, `tsc` sạch, Vitest `ParentPages` + `SelfRegistered` + `SystemSettings` 3 file 16/16; Playwright `--list` 5 test @F135. Contract không đổi → không chạy specs-lint/oasdiff.

## Bằng chứng triển khai client Godot (2026-11-29)

Máy local, Godot 4.7.2 (headless cho GdUnit4, Compatibility/OpenGL cho ảnh), FakeHttp + fixture contract (TEST-ONLY, AGENTS R17).

| Test (viết trước) | Lần chạy đầu (đỏ) | Sau triển khai (xanh) |
|---|---|---|
| `tests/unit/authentication/test_registration_service.gd` | không nạp được: `Could not find type "RegistrationService"`, `"RegistrationFormModel" not declared` | 6/6 |
| `tests/unit/authentication/test_registration_privacy.gd` | không nạp được (`RegistrationFormModel`, `RecoveryService`) | 2/2 |
| `tests/scene/auth/test_register_flow.gd` | không nạp được (`RegisterScreen`) | 5/5 (lần 2 đỏ 5/5 do `_on_show_password` gọi trước khi có ô nhập lại → sửa) |
| `tests/scene/auth/test_parent_step.gd` | không nạp được (`RegisterScreen`, `ReadAloud`) | 3/3 |
| `tests/scene/auth/test_recovery_code_card.gd` | không nạp được (`RecoveryCodeCard`) | 3/3 |
| `tests/scene/auth/test_forgot_password.gd` | không nạp được (`ForgotPasswordScreen`) | 4/4 |
| `tests/scene/hub/test_school_tasks_empty.gd` | 1 lỗi + 1 thất bại (không có `EmptyCoach`) | 1/1 |
| `tests/scene/social/test_friends_disabled.gd` (ghi chú 1af7ff0a) | không nạp được (`SocialPolicyModel.friends_enabled()`) | 2/2 |
| `tests/scene/test_f135_band_matrix.gd` + `tests/fakes/f135_screens.gd` | không nạp được (`F135Screens`); sau đó đỏ theo bố cục: mã + nút cao quá màn điện thoại, ô đồng ý và "Đã ghi lại mã" dưới nếp gập, chữ dài pseudo cắt từ | 4/4 |

Test cũ sửa theo hành vi mới: `test_quest_journal_assigned.gd` (trạng thái rỗng = Mây + lời mời khám phá, F135-AC-28). GdUnit4 toàn bộ 1840 test, 16 skip — 1 test đỏ (test cũ ở trên) → sửa → các suite liên quan chạy lại 169/169 và 29/29 xanh. Lint Godot (check_typed, theme override, layers, signals, art, bake_art, brand_assets, extract_pot, pseudo_locale, gen_fixtures, no admin UI) xanh; check-features, check-cross-features, docs check-links 0 lỗi.

## Dependencies & Execution Order

- F010, F012, F013, F016, F045, F061, F124 có sẵn (T001 chặn mọi story); F136 nên xong trước để S02 có ô gõ nickname (không chặn).
- Setup (T001–T006) → Foundational (T007–T011) → US1 (MVP) → US2, US3 (P1, song song được sau US1) → US4, US5, US6 (P2, độc lập nhau) → US7 (ma trận, quét riêng tư trên mọi màn) → Polish.
- Trong mỗi story: test (FAIL) → code → test pass. T041 chạy lại sau mỗi story có màn mới.

## Definition of Done

- [x] Mọi tiêu chí F135-AC-01…F135-AC-38 có test pass (bảng AC → test ở plan.md) — trừ F135-AC-29, owner hoãn sang F139 (2026-11-29)
- [x] `make test MOD=identity`, `make test-integration MOD=identity`, `make migrate-lint MOD=identity`, `make specs-lint`, `make godot-test`, `make web-test` xanh — 2026-11-29 lượt T047: `go test -tags integration ./modules/identity/...` mọi package ok (`tests/integration` 688 s, `tests/contract` ok) trừ `sis/contractv1client.TestClientRetries` (F017, chập chờn có sẵn: trên `main` FAIL 5/10 lần chạy — đo thời gian chờ khi máy tải nặng, không liên quan F135); migrate-lint, specs-lint, GdUnit4 (1840 test), Vitest theo gate ở các mục bằng chứng trên
- [x] Ảnh ma trận khối đã chụp và xem (F135-AC-36); kịch bản quickstart §2 chạy với stack thật (T047, quickstart §5)
- [x] Constitution Check vẫn đạt; không mock trong đường chạy thật (R17) — Keycloak/SMTP TEST DOUBLE chỉ trong test; T047 chạy với Keycloak + Mailpit thật
- [x] Văn bản điều khoản được owner duyệt (2026-11-29); tài liệu sở hữu, CHANGELOG, CODE_PLAN cập nhật
