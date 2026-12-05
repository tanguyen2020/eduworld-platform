# Tasks: F143 — Admin Portal dễ dùng kiểu SaaS giáo dục: shell có nhóm menu, tìm nhanh, trang chủ theo vai trò, trạng thái và mẫu trang thống nhất

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó; MOCK/fixture gắn nhãn (R17); mỗi phase (A shell, B trang chủ + trạng thái, C mẫu trang) đẩy lên `main` khi gate xanh: `pnpm typecheck`, `pnpm lint`, Vitest theo thư mục chạm + ops-ui, `pnpm build`, `make design-tokens-check`, `check-portal-catalog`, `check-features`, `check-links`.

## Phase 1: Setup

- [x] T001 Kiểm tra trước: ảnh "trước" 14 màn chính bằng MOCK, ghi khoảng trống UX vào báo cáo — file: `apps/portal/tests/mock-ui/screens.spec.ts`
- [x] T002 [P] MOCK entry trình duyệt + suite Playwright `tests/mock-ui` (đổi entry của trang dev server, tài khoản demo qua sessionStorage, ảnh `@shots`, axe `@a11y`) — file: `src/cms/frontend/apps/portal/src/test/mock-main.tsx`, `src/cms/frontend/apps/portal/tests/mock-ui/`

## Phase 2: Foundational (chặn mọi user story)

- [x] T003 Token Phase A: nền nhấn thương hiệu nhạt + chữ trên nó, nền nhóm menu con/khung bật ra của sidebar, bề rộng sidebar mở/thu (sáng/tối, `contrastWith`), `Menu.collapsedWidth`; giữ nguyên token của F122 T047; `make design-tokens`, chỉ commit file do thay đổi này sinh; `design/CHANGELOG.md` — file: `design/admin-tokens/seed.json`, `design/admin-tokens/semantic.json`, `design/admin-tokens/modes/{light,dark}.json`, `src/cms/frontend/packages/ops-ui/src/theme/{antd-theme.ts,tokens.css}` — kiểm: `make design-tokens-check` (F143-AC-20)
- [x] T004 [P] Tùy chọn `siderCollapsed` trong `UserPreference` (đọc/ghi an toàn) + test — file: `src/cms/frontend/apps/portal/src/app/preferences.ts`, `src/cms/frontend/apps/portal/src/app/preferences.test.ts`

**Checkpoint**: nền tảng sẵn sàng.

## Phase 3: User Story 1 — Shell rõ ràng (Priority: P1) 🎯 MVP · Phase A

### Tests cho User Story 1

- [x] T005 [P] [US1] Test F143-AC-01, F143-AC-02: mọi menu danh mục thuộc đúng một nhóm; `navTree(view)` bỏ nhóm rỗng, giữ thứ tự `order` — file: `src/cms/frontend/apps/portal/src/shell/navigation.test.ts` — phải FAIL trước khi code
- [x] T006 [P] [US1] Test F143-AC-04, F143-AC-05: `paletteEntries` chỉ có workspace/menu thấy được + trang chủ; lọc không dấu; Ctrl+K mở, mũi tên + Enter điều hướng, Esc đóng và trả focus; không kết quả → trạng thái rỗng — file: `src/cms/frontend/apps/portal/src/shell/paletteSearch.test.tsx` — phải FAIL trước khi code
- [x] T007 [P] [US1] Test F143-AC-01, F143-AC-03, F143-AC-06: sidebar nhóm + icon + "Trang chủ"; thu/mở nhớ sau tải lại; topbar có tìm nhanh, Trợ giúp (phím tắt), bộ đổi workspace có mô tả; breadcrumb Workspace › Menu — file: `src/cms/frontend/apps/portal/src/shell/layout.test.tsx` — phải FAIL trước khi code

### Implementation cho User Story 1

- [x] T008 [US1] `navigation.ts` (nhóm, icon nhóm/workspace, `navTree`) + i18n nhãn nhóm/mô tả workspace vi/en — file: `src/cms/frontend/apps/portal/src/shell/navigation.ts`, `src/cms/frontend/apps/portal/src/i18n/{vi,en}.json`
- [x] T009 [US1] `SideNav` (Menu inline, nhóm thu gọn được, mục "Trang chủ", dải icon khi thu, badge thông báo an toàn giữ nguyên) — file: `src/cms/frontend/apps/portal/src/shell/SideNav.tsx`
- [x] T010 [US1] `paletteSearch.ts` + `CommandPalette.tsx` (hộp thoại có `role="dialog"`, listbox, phím tắt toàn cục) — file: `src/cms/frontend/apps/portal/src/shell/paletteSearch.ts`, `src/cms/frontend/apps/portal/src/shell/CommandPalette.tsx`
- [x] T011 [US1] `HelpMenu` + hộp "Phím tắt"; `WorkspaceSwitcher` có icon/mô tả; breadcrumb; topbar một hàng ≥ 768 px (F143-AC-07) — file: `src/cms/frontend/apps/portal/src/shell/HelpMenu.tsx`, `src/cms/frontend/apps/portal/src/shell/PortalLayout.tsx`
- [x] T012 [US1] Đổi chữ tiếng Việt (workspace B, menu B/C theo Clarifications) + sửa test dùng nhãn cũ — file: `src/cms/frontend/apps/portal/src/i18n/catalog.vi.json`, test liên quan (F143-AC-21)

**Checkpoint**: Phase A — gate, ảnh `after/`, đẩy `main`.

## Phase 4: User Story 2 — Trang chủ theo vai trò (Priority: P1) · Phase B

### Tests cho User Story 2

- [x] T013 [P] [US2] Test F143-AC-11: `stepState`/`progress` thuần (done/todo/unknown, bước ẩn khi action không bật, x/y theo bước hiện) — file: `src/cms/frontend/apps/portal/src/shell/home/onboarding.test.ts` — phải FAIL trước khi code
- [x] T014 [P] [US2] Test F143-AC-08, F143-AC-09, F143-AC-12, F143-AC-13: `/school-lms` hiện trang chủ (không chuyển menu đầu); bước C theo MOCK có/không dữ liệu, lỗi → "Chưa kiểm tra được"; ẩn/mở lại hướng dẫn; 4 số liệu đúng MOCK `getSchoolDashboard`; System Admin không có "Bắt đầu" — file: `src/cms/frontend/apps/portal/src/workspaces/school-lms/home/SchoolHome.test.tsx` — phải FAIL trước khi code
- [x] T015 [P] [US2] Test F143-AC-10: bước B theo MOCK — file: `src/cms/frontend/apps/portal/src/workspaces/content-studio/home/ContentHome.test.tsx` — phải FAIL trước khi code

### Implementation cho User Story 2

- [x] T016 [US2] `WorkspaceRoutes` index → trang chủ của workspace (prop `home`), khung `WorkspaceHome` + `OnboardingChecklist` + hook `useOnboardingSteps` — file: `src/cms/frontend/apps/portal/src/permissions/RequirePermission.tsx`, `src/cms/frontend/apps/portal/src/shell/home/`
- [x] T017 [US2] Trang chủ C (bước, số liệu từ `useSchoolDashboard`) và B (bước), A/D/E (lối tắt) — file: `src/cms/frontend/apps/portal/src/workspaces/*/home/`, `src/cms/frontend/apps/portal/src/workspaces/*/index.tsx`
- [x] T018 [US2] Sửa test cũ mong chờ chuyển tới menu đầu tiên (router, catalogMenus, E2E nếu có) — file: `src/cms/frontend/apps/portal/src/app/router.test.tsx`

## Phase 5: User Story 3 — Trạng thái thân thiện (Priority: P2) · Phase B

### Tests cho User Story 3

- [x] T019 [P] [US3] Test F143-AC-14, F143-AC-16, F143-AC-17: `EmptyState`, `ErrorState`, `PageSkeleton` (vai trò, nhãn, một hành động, `aria-busy`); `renderEmpty` mặc định — file: `src/cms/frontend/packages/ops-ui/src/states/states.test.tsx` — phải FAIL trước khi code

### Implementation cho User Story 3

- [x] T020 [US3] Component + story sáng/tối + chuỗi ops-ui vi/en; `renderEmpty` trong `OpsThemeProvider`; `Loading` của shell → `PageSkeleton`; lỗi tải shell → `ErrorState` — file: `src/cms/frontend/packages/ops-ui/src/states/`, `src/cms/frontend/packages/ops-ui/src/theme/OpsThemeProvider.tsx`, `src/cms/frontend/apps/portal/src/permissions/RequirePermission.tsx`

**Checkpoint**: Phase B — gate, ảnh `after/`, đẩy `main`.

## Phase 6: User Story 4 — Mẫu trang thống nhất (Priority: P2) · Phase C

### Tests cho User Story 4

- [x] T021 [P] [US4] Test F143-AC-18: `PageHeader`, `ListToolbar` — file: `src/cms/frontend/packages/ops-ui/src/layout/layout.test.tsx` — phải FAIL trước khi code
- [x] T022 [P] [US4] Test F143-AC-15, F143-AC-19: màn áp dụng có một `h1` + mô tả + nút chính đúng quyền; rỗng có một hành động khi action bật — file: `src/cms/frontend/apps/portal/src/workspaces/school-lms/__tests__/pageTemplates.test.tsx`

### Implementation cho User Story 4

- [x] T023 [US4] `PageHeader`, `ListToolbar` + story; `PageTitle` của workspace C ủy quyền `PageHeader`; áp trên Học sinh, Bài tập/đề, Ngân hàng câu hỏi, Tenant — file: `src/cms/frontend/packages/ops-ui/src/layout/`, `src/cms/frontend/apps/portal/src/workspaces/school-lms/common/ui.tsx`, màn liên quan
- [x] T028 [US4] F143-AC-23 (điều phối viên rà ảnh F122/F142, 2026-12-05): `IdLabel` (nhãn ngắn một dòng + tooltip id) thay chip id thô ở hàng đợi/chi tiết case, sanction, gán tenant và người soạn của Game Ops; nhãn vi/en cho mã nhóm vi phạm (`categoryLabel`); cột ngắn của hàng đợi không xuống dòng; thông báo cookie theo ngôn ngữ portal, góc dưới — test: `src/cms/frontend/apps/portal/src/shared/ui/IdLabel.test.tsx`, `workspaces/live-ops/moderation/__tests__/Cases.test.tsx`
- [x] T029 [US1][US4] Điều phối viên duyệt ảnh (2026-12-05): sidebar accordion + nhớ nhóm tự mở/đóng + tooltip nhãn dài (`shell/navGroups.ts`, `SideNav.tsx`, test `navGroups.test.ts`, `layout.test.tsx`); trống có một hành động (`school-lms/common/SisSyncAction.tsx`, Học sinh, Trường, Bài tập); Tổng quan học tập một h1, thẻ LO cần củng cố; E2E chuyển menu nhóm đóng bằng `spaGoto`/lối tắt trang chủ
  - **Thẻ LO (cập nhật 2026-12-05):** contract có `weak_objectives[].lo_title` (F043 T049) → dòng chính là tên LO (đậm, một dòng "…" + tooltip), mã + YCCĐ là dòng phụ nhỏ (một dòng "…" + tooltip), kết luận tỉ lệ · khối ở dòng dưới; thiếu `lo_title` thì mã là dòng chính, không lặp dòng phụ (F056 T058, `dashboard/__tests__/overview.test.tsx`)

**Checkpoint**: Phase C — gate, ảnh `after/`, đẩy `main`.

## Phase 7: User Story 5 — Token, chữ, AA (Priority: P3)

- [x] T024 [P] [US5] Test F143-AC-21: khóa dịch mới đủ vi/en (`keys.test.ts` có sẵn), nhãn đổi chữ không còn chuỗi tiếng Anh — file: `src/cms/frontend/apps/portal/src/i18n/keys.test.ts`
- [x] T025 [US5] axe `@a11y` F143-AC-22 trên shell, trang chủ 5 workspace, hộp tìm nhanh, sáng/tối — file: `src/cms/frontend/apps/portal/tests/mock-ui/a11y.spec.ts`

## Phase 8: Polish & Cross-Cutting

- [x] T026 [P] Tài liệu sở hữu: ADMIN_PORTAL §1.3 (bảng nhóm, trang chủ workspace, tìm nhanh chức năng, Trợ giúp), §1.5 (topbar một hàng); DESIGN_SYSTEM §4.1 (token mới), §4.2, §4.3 (mẫu trang, trạng thái); CODE_PLAN; CHANGELOG một dòng mỗi lần đẩy — file: `docs/04-admin-portal/ADMIN_PORTAL.md`, `docs/05-ux/DESIGN_SYSTEM.md`, `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`, `CHANGELOG.md`
- [x] T027 Chạy [quickstart.md](quickstart.md), ảnh trước/sau, ghi bằng chứng

## Bằng chứng (2026-12-05)

- Gộp ba phase A + B + C vào **một** lần đẩy `main` (các commit WIP chưa từng đẩy; gate chạy một lần cho cả ba) — [Confirmed — owner "chốt hết"].
- Vitest (MOCK, R17) theo thư mục chạm, máy chia sẻ nên chạy từng nhóm: xem báo cáo cuối của agent; file chính: `shell/layout.test.tsx` (AC-01, 03, 06, 07), `shell/paletteSearch.test.tsx` (AC-04, 05), `shell/navigation.test.ts` (AC-02), `shell/home/onboarding.test.ts` (AC-11, 12), `school-lms/home/SchoolHome.test.tsx` (AC-08, 09, 11, 12, 13), `content-studio/home/ContentHome.test.tsx` (AC-10), `ops-ui/src/states` (AC-14, 16, 17), `ops-ui/src/layout/layout.test.tsx` (AC-18), `shell/pageTemplates.test.tsx` (AC-15, 19), `i18n/keys.test.ts` (AC-21), `shared/ui/IdLabel.test.tsx` + `live-ops/moderation/__tests__/Cases.test.tsx` (AC-23).
- axe `@a11y` (AC-22): `tests/mock-ui/a11y.spec.ts` 14/14 (5 trang chủ, Học sinh, Tìm nhanh — sáng/tối).
- Token (AC-20): `design` `pnpm check` → contrast 964/964, generated 206 file khớp, semver `tokens@0.25.0`.
- Visual: 22 baseline `f122-*` (`tests/e2e/__screenshots__/win32`) cập nhật có chủ đích (19 đổi); suite `@F122-mock` 11/11.
- Ảnh trước/sau 14 màn (MOCK, `tests/mock-ui/screens.spec.ts` `@shots`) — điều phối viên duyệt thay owner.
- ~~[Proposed] Baseline `@visual` trên stack thật~~ **2026-12-05 xong trên stack compose** (portal dev cùng origin `:8060`, mỗi tài khoản đăng nhập một lần: `ad.truong.a`, `qlcm.truong.a`): ghi lại 24 baseline `tests/e2e/__screenshots__/win32` sau khi điều phối viên xem từng ảnh — `dashboard-*` 12 (sidebar nhóm, Tìm nhanh, Trợ giúp, tiêu đề "Tổng quan học tập"; lời chào che bằng `dashboard-greeting-text`), `lms-*` 6, `activity-quiz-builder--*`/`activity-video-manager--*` 6; cộng 2 baseline MOCK `f122-school-notification(s)-phone--dark` còn topbar cũ. **Lỗi tìm thấy và đã sửa (đỏ → xanh):** tài khoản nhiều tenant ở 1280 px — bộ chọn "Đơn vị làm việc" giữ bề rộng nội dung và trượt dưới nút "Tìm nhanh" (trái F143-AC-07): `TenantSwitcherView` co lại (`min-width: 0`, tối đa bề rộng sidebar) và cắt "…" (`shell/TenantSwitcher.test.tsx` 1/2 → 2/2). Sửa test: mask `lms-wizard` trỏ vào tab panel rỗng nên danh sách nội dung (mọi "[E2E] …" của suite khác) lọt vào ảnh → mask `.ant-list`; `activity-a11y-visual` tìm video seed qua "Xem thêm" (bản nháp E2E đẩy nó khỏi trang đầu), cuộn vùng nội dung về đầu trước ảnh quiz, chờ modal Chấm lại xong hiệu ứng trước axe (một lần lỗi contrast giả). Lượt cuối `--grep @visual` không cập nhật: dashboard 18/18, LMS 12/12, Activity Builder 18/18, `@F122-mock` 11/11 (sau khi ghi 2 ảnh phone dark). Baseline Storybook còn thiếu vẫn do CI ghi [Proposed].

## Dependencies & Execution Order

- Setup → Foundational (T003 chờ rebase lên thay đổi token F122 T047) → US1 (Phase A) → US2 + US3 (Phase B) → US4 (Phase C) → US5/Polish đi cùng từng phase.
- US2 cần `navigation.ts` (T008) cho lối tắt theo nhóm; US4 cần `EmptyState` (T020).

## Definition of Done

- [x] Mọi tiêu chí F143-AC-01…23 có test pass (ghi mã test/TC)
- [x] Gate xanh và đã đẩy `main` (A + B + C một lần đẩy)
- [x] Ảnh trước/sau 14 màn, điều phối viên duyệt (owner giao "chốt hết")
- [x] Tài liệu sở hữu, CODE_PLAN, CHANGELOG cập nhật cùng lần đẩy
