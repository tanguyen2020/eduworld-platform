# Tasks: F143 — Admin Portal dễ dùng kiểu SaaS giáo dục: shell có nhóm menu, tìm nhanh, trang chủ theo vai trò, trạng thái và mẫu trang thống nhất

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó; MOCK/fixture gắn nhãn (R17); mỗi phase (A shell, B trang chủ + trạng thái, C mẫu trang) đẩy lên `main` khi gate xanh: `pnpm typecheck`, `pnpm lint`, Vitest theo thư mục chạm + ops-ui, `pnpm build`, `make design-tokens-check`, `check-portal-catalog`, `check-features`, `check-links`.

## Phase 1: Setup

- [ ] T001 Kiểm tra trước: ảnh "trước" 14 màn chính bằng MOCK, ghi khoảng trống UX vào báo cáo — file: `apps/portal/tests/mock-ui/screens.spec.ts`
- [ ] T002 [P] MOCK entry trình duyệt + suite Playwright `tests/mock-ui` (đổi entry của trang dev server, tài khoản demo qua sessionStorage, ảnh `@shots`, axe `@a11y`) — file: `src/cms/frontend/apps/portal/src/test/mock-main.tsx`, `src/cms/frontend/apps/portal/tests/mock-ui/`

## Phase 2: Foundational (chặn mọi user story)

- [ ] T003 Token Phase A: nền nhấn thương hiệu nhạt + chữ trên nó, nền nhóm menu con/khung bật ra của sidebar, bề rộng sidebar mở/thu (sáng/tối, `contrastWith`), `Menu.collapsedWidth`; giữ nguyên token của F122 T047; `make design-tokens`, chỉ commit file do thay đổi này sinh; `design/CHANGELOG.md` — file: `design/admin-tokens/seed.json`, `design/admin-tokens/semantic.json`, `design/admin-tokens/modes/{light,dark}.json`, `src/cms/frontend/packages/ops-ui/src/theme/{antd-theme.ts,tokens.css}` — kiểm: `make design-tokens-check` (F143-AC-20)
- [ ] T004 [P] Tùy chọn `siderCollapsed` trong `UserPreference` (đọc/ghi an toàn) + test — file: `src/cms/frontend/apps/portal/src/app/preferences.ts`, `src/cms/frontend/apps/portal/src/app/preferences.test.ts`

**Checkpoint**: nền tảng sẵn sàng.

## Phase 3: User Story 1 — Shell rõ ràng (Priority: P1) 🎯 MVP · Phase A

### Tests cho User Story 1

- [ ] T005 [P] [US1] Test F143-AC-01, F143-AC-02: mọi menu danh mục thuộc đúng một nhóm; `navTree(view)` bỏ nhóm rỗng, giữ thứ tự `order` — file: `src/cms/frontend/apps/portal/src/shell/navigation.test.ts` — phải FAIL trước khi code
- [ ] T006 [P] [US1] Test F143-AC-04, F143-AC-05: `paletteEntries` chỉ có workspace/menu thấy được + trang chủ; lọc không dấu; Ctrl+K mở, mũi tên + Enter điều hướng, Esc đóng và trả focus; không kết quả → trạng thái rỗng — file: `src/cms/frontend/apps/portal/src/shell/commandPalette.test.tsx` — phải FAIL trước khi code
- [ ] T007 [P] [US1] Test F143-AC-01, F143-AC-03, F143-AC-06: sidebar nhóm + icon + "Trang chủ"; thu/mở nhớ sau tải lại; topbar có tìm nhanh, Trợ giúp (phím tắt), bộ đổi workspace có mô tả; breadcrumb Workspace › Menu — file: `src/cms/frontend/apps/portal/src/shell/layout.test.tsx` — phải FAIL trước khi code

### Implementation cho User Story 1

- [ ] T008 [US1] `navigation.ts` (nhóm, icon nhóm/workspace, `navTree`) + i18n nhãn nhóm/mô tả workspace vi/en — file: `src/cms/frontend/apps/portal/src/shell/navigation.ts`, `src/cms/frontend/apps/portal/src/i18n/{vi,en}.json`
- [ ] T009 [US1] `SideNav` (Menu inline, nhóm thu gọn được, mục "Trang chủ", dải icon khi thu, badge thông báo an toàn giữ nguyên) — file: `src/cms/frontend/apps/portal/src/shell/SideNav.tsx`
- [ ] T010 [US1] `commandPalette.ts` + `CommandPalette.tsx` (hộp thoại có `role="dialog"`, listbox, phím tắt toàn cục) — file: `src/cms/frontend/apps/portal/src/shell/commandPalette.ts`, `src/cms/frontend/apps/portal/src/shell/CommandPalette.tsx`
- [ ] T011 [US1] `HelpMenu` + hộp "Phím tắt"; `WorkspaceSwitcher` có icon/mô tả; breadcrumb; topbar một hàng ≥ 768 px (F143-AC-07) — file: `src/cms/frontend/apps/portal/src/shell/HelpMenu.tsx`, `src/cms/frontend/apps/portal/src/shell/PortalLayout.tsx`
- [ ] T012 [US1] Đổi chữ tiếng Việt (workspace B, menu B/C theo Clarifications) + sửa test dùng nhãn cũ — file: `src/cms/frontend/apps/portal/src/i18n/catalog.vi.json`, test liên quan (F143-AC-21)

**Checkpoint**: Phase A — gate, ảnh `after/`, đẩy `main`.

## Phase 4: User Story 2 — Trang chủ theo vai trò (Priority: P1) · Phase B

### Tests cho User Story 2

- [ ] T013 [P] [US2] Test F143-AC-11: `stepState`/`progress` thuần (done/todo/unknown, bước ẩn khi action không bật, x/y theo bước hiện) — file: `src/cms/frontend/apps/portal/src/shell/home/onboarding.test.ts` — phải FAIL trước khi code
- [ ] T014 [P] [US2] Test F143-AC-08, F143-AC-09, F143-AC-12, F143-AC-13: `/school-lms` hiện trang chủ (không chuyển menu đầu); bước C theo MOCK có/không dữ liệu, lỗi → "Chưa kiểm tra được"; ẩn/mở lại hướng dẫn; 4 số liệu đúng MOCK `getSchoolDashboard`; System Admin không có "Bắt đầu" — file: `src/cms/frontend/apps/portal/src/workspaces/school-lms/home/SchoolHome.test.tsx` — phải FAIL trước khi code
- [ ] T015 [P] [US2] Test F143-AC-10: bước B theo MOCK — file: `src/cms/frontend/apps/portal/src/workspaces/content-studio/home/ContentHome.test.tsx` — phải FAIL trước khi code

### Implementation cho User Story 2

- [ ] T016 [US2] `WorkspaceRoutes` index → trang chủ của workspace (prop `home`), khung `WorkspaceHome` + `OnboardingChecklist` + hook `useOnboardingSteps` — file: `src/cms/frontend/apps/portal/src/permissions/RequirePermission.tsx`, `src/cms/frontend/apps/portal/src/shell/home/`
- [ ] T017 [US2] Trang chủ C (bước, số liệu từ `useSchoolDashboard`) và B (bước), A/D/E (lối tắt) — file: `src/cms/frontend/apps/portal/src/workspaces/*/home/`, `src/cms/frontend/apps/portal/src/workspaces/*/index.tsx`
- [ ] T018 [US2] Sửa test cũ mong chờ chuyển tới menu đầu tiên (router, catalogMenus, E2E nếu có) — file: `src/cms/frontend/apps/portal/src/app/router.test.tsx`

## Phase 5: User Story 3 — Trạng thái thân thiện (Priority: P2) · Phase B

### Tests cho User Story 3

- [ ] T019 [P] [US3] Test F143-AC-14, F143-AC-16, F143-AC-17: `EmptyState`, `ErrorState`, `PageSkeleton` (vai trò, nhãn, một hành động, `aria-busy`); `renderEmpty` mặc định — file: `src/cms/frontend/packages/ops-ui/src/states/states.test.tsx` — phải FAIL trước khi code

### Implementation cho User Story 3

- [ ] T020 [US3] Component + story sáng/tối + chuỗi ops-ui vi/en; `renderEmpty` trong `OpsThemeProvider`; `Loading` của shell → `PageSkeleton`; lỗi tải shell → `ErrorState` — file: `src/cms/frontend/packages/ops-ui/src/states/`, `src/cms/frontend/packages/ops-ui/src/theme/OpsThemeProvider.tsx`, `src/cms/frontend/apps/portal/src/permissions/RequirePermission.tsx`

**Checkpoint**: Phase B — gate, ảnh `after/`, đẩy `main`.

## Phase 6: User Story 4 — Mẫu trang thống nhất (Priority: P2) · Phase C

### Tests cho User Story 4

- [ ] T021 [P] [US4] Test F143-AC-18: `PageHeader`, `ListToolbar` — file: `src/cms/frontend/packages/ops-ui/src/layout/layout.test.tsx` — phải FAIL trước khi code
- [ ] T022 [P] [US4] Test F143-AC-15, F143-AC-19: màn áp dụng có một `h1` + mô tả + nút chính đúng quyền; rỗng có một hành động khi action bật — file: `src/cms/frontend/apps/portal/src/workspaces/school-lms/__tests__/pageTemplates.test.tsx`

### Implementation cho User Story 4

- [ ] T023 [US4] `PageHeader`, `ListToolbar` + story; `PageTitle` của workspace C ủy quyền `PageHeader`; áp trên Học sinh, Bài tập/đề, Ngân hàng câu hỏi, Tenant — file: `src/cms/frontend/packages/ops-ui/src/layout/`, `src/cms/frontend/apps/portal/src/workspaces/school-lms/common/ui.tsx`, màn liên quan

**Checkpoint**: Phase C — gate, ảnh `after/`, đẩy `main`.

## Phase 7: User Story 5 — Token, chữ, AA (Priority: P3)

- [ ] T024 [P] [US5] Test F143-AC-21: khóa dịch mới đủ vi/en (`keys.test.ts` có sẵn), nhãn đổi chữ không còn chuỗi tiếng Anh — file: `src/cms/frontend/apps/portal/src/i18n/keys.test.ts`
- [ ] T025 [US5] axe `@a11y` F143-AC-22 trên shell, trang chủ 5 workspace, hộp tìm nhanh, sáng/tối — file: `src/cms/frontend/apps/portal/tests/mock-ui/a11y.spec.ts`

## Phase 8: Polish & Cross-Cutting

- [ ] T026 [P] Tài liệu sở hữu: ADMIN_PORTAL §1.3 (bảng nhóm, trang chủ workspace, tìm nhanh chức năng, Trợ giúp), §1.5 (topbar một hàng); DESIGN_SYSTEM §4.1 (token mới), §4.2, §4.3 (mẫu trang, trạng thái); CODE_PLAN; CHANGELOG một dòng mỗi lần đẩy — file: `docs/04-admin-portal/ADMIN_PORTAL.md`, `docs/05-ux/DESIGN_SYSTEM.md`, `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`, `CHANGELOG.md`
- [ ] T027 Chạy [quickstart.md](quickstart.md), ảnh trước/sau, ghi bằng chứng

## Dependencies & Execution Order

- Setup → Foundational (T003 chờ rebase lên thay đổi token F122 T047) → US1 (Phase A) → US2 + US3 (Phase B) → US4 (Phase C) → US5/Polish đi cùng từng phase.
- US2 cần `navigation.ts` (T008) cho lối tắt theo nhóm; US4 cần `EmptyState` (T020).

## Definition of Done

- [ ] Mọi tiêu chí F143-AC-01…22 có test pass (ghi mã test/TC)
- [ ] Gate mỗi phase xanh và đã đẩy `main`
- [ ] Ảnh trước/sau 14 màn, owner duyệt
- [ ] Tài liệu sở hữu, CODE_PLAN, CHANGELOG cập nhật cùng lần đẩy
