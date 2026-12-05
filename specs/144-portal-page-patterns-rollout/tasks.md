# Tasks: F144 — Áp mẫu trang và trạng thái của F143 cho các màn còn lại của workspace A, B, D, E

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó; MOCK/fixture gắn nhãn (R17); một lần đẩy `main` khi gate xanh: `tsc -p apps/portal/tsconfig.json`, ESLint `--max-warnings=0` file chạm, stylelint, Vitest portal (thư mục chạm) + ops-ui, `check-features`, `check-cross-features`, `check-portal-catalog`, `check-links`. Vitest tối đa 2 worker, Playwright 1 worker.

## Phase 1: Setup

- [ ] T001 Kiểm kê màn A, B, D, E chưa dùng `PageHeader`/`ListToolbar`/`EmptyState` (grep `level={1}`, `emptyText`, `<Space wrap>`, `layout="inline"`), ghi vào plan — file: `specs/144-portal-page-patterns-rollout/plan.md`
- [ ] T002 [P] Ảnh "trước" (MOCK, sáng/tối, 1280 px + 390 px) các màn F144: thêm danh sách màn vào suite `@shots` (biến `EW_MOCK_UI_SET=f144`) — file: `src/cms/frontend/apps/portal/tests/mock-ui/screens.spec.ts`

## Phase 2: Foundational (chặn mọi user story)

- [ ] T003 Test F144-AC-02, F144-AC-10, F144-AC-11: mọi menu A, B, D, E có `pageDescription` vi + en; nhãn đổi chữ không còn tiếng Anh, bản en giữ; khóa mới đủ vi/en (`keys.test.ts`), ESLint/stylelint 0 vi phạm — file: `src/cms/frontend/apps/portal/src/i18n/pageDescriptions.test.ts` — phải FAIL trước khi code
- [ ] T004 File dịch `page-descriptions.{vi,en}.json` + gộp vào `i18n/index.ts`; chuyển mô tả cũ (Tenant, danh sách nội dung, Mô phỏng, Chấm lại) về đây — file: `src/cms/frontend/apps/portal/src/i18n/`
- [ ] T005 `WorkspaceRoutes` truyền `description` (kiểu `MenuScreens` thêm prop tùy chọn); `MenuPlaceholder` → `PageHeader` + `EmptyState` không nút (F144-AC-09) — file: `src/cms/frontend/apps/portal/src/permissions/RequirePermission.tsx`, `src/cms/frontend/apps/portal/src/shell/StatusPages.tsx`

**Checkpoint**: nền tảng sẵn sàng.

## Phase 3: User Story 1 — Đầu trang thống nhất (Priority: P1) 🎯 MVP

### Tests cho User Story 1

- [ ] T006 [P] [US1] Test F144-AC-01, F144-AC-03, F144-AC-09 workspace A: mọi menu một `h1` + mô tả; "Tạo …" trong đầu trang theo action; Người chơi/Party là màn chờ — file: `src/cms/frontend/apps/portal/src/workspaces/game-ops/__tests__/PageTemplates.test.tsx` — phải FAIL trước khi code
- [ ] T007 [P] [US1] Test F144-AC-01, F144-AC-03 workspace B — file: `src/cms/frontend/apps/portal/src/workspaces/content-studio/__tests__/PageTemplates.test.tsx` — phải FAIL trước khi code
- [ ] T008 [P] [US1] Test F144-AC-01 workspace D (15 menu) — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/__tests__/PageTemplates.test.tsx` — phải FAIL trước khi code
- [ ] T009 [P] [US1] Test F144-AC-01, F144-AC-03, F144-AC-09 workspace E — file: `src/cms/frontend/apps/portal/src/workspaces/live-ops/__tests__/PageTemplates.test.tsx` — phải FAIL trước khi code

### Implementation cho User Story 1

- [ ] T010 [US1] Workspace A: `PageHeader` ở Tổng quan game, danh sách cấu hình (nút tạo vào đầu trang), Duyệt & publish, Dịch nội dung game (xuất/nhập vào đầu trang), Media, Vi phạm thi đấu; màn con tạo cấu hình/tạo sự kiện/lịch/thư viện GIF (F144-AC-04) — file: `src/cms/frontend/apps/portal/src/workspaces/game-ops/`
- [ ] T011 [US1] Workspace B: Chương trình học, Hoạt động học tập, Mô phỏng, Chấm lại, Video/audio/media, Duyệt và xem trước, danh sách nội dung (mô tả qua prop), nhập câu hỏi, nhiệm vụ duyệt — file: `src/cms/frontend/apps/portal/src/workspaces/content-studio/`
- [ ] T012 [US1] Workspace D: mô tả qua `PageTitle` mọi menu; danh mục từ nhạy cảm, công tắc kiểm duyệt dùng `PageTitle` — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/`
- [ ] T013 [US1] Workspace E: `PageTitle` ủy quyền `PageHeader` (giữ `id="ew-menu-title"`); hàng đợi case, biện pháp xử lý (nút "Áp biện pháp"), từ bổ sung của tenant; chi tiết case một `h1` — file: `src/cms/frontend/apps/portal/src/workspaces/live-ops/`

## Phase 4: User Story 2 — Thanh lọc (Priority: P2)

### Tests cho User Story 2

- [ ] T014 [P] [US2] Test F144-AC-05, F144-AC-06: màn có bộ lọc có `role="toolbar"` có nhãn chứa bộ lọc; "Tải thêm" và truy vấn trang giữ nguyên — file: các `__tests__/PageTemplates.test.tsx` của T006–T009 — phải FAIL trước khi code

### Implementation cho User Story 2

- [ ] T015 [US2] `ListToolbar` cho bộ lọc của danh sách cấu hình game, Vi phạm thi đấu, Hoạt động học tập, Chương trình học (chọn chương trình/phiên bản), Chấm lại, Media, Duyệt và xem trước (duyệt hàng loạt ở cuối), Nhật ký, Feature flag, Hoạt động đăng nhập, Thùng rác, bảng trong tab của D, hàng đợi case, thông báo trường, biện pháp xử lý, từ bổ sung — file: các màn tương ứng

## Phase 5: User Story 3 — Trạng thái trống (Priority: P2)

### Tests cho User Story 3

- [ ] T016 [P] [US3] Test F144-AC-07, F144-AC-08: danh sách rỗng có `EmptyState` tiêu đề riêng; một nút khi action bật (cấu hình game, Hoạt động học tập, Media, Biện pháp xử lý), không nút khi tắt — file: các `__tests__/PageTemplates.test.tsx` của T006–T009 — phải FAIL trước khi code

### Implementation cho User Story 3

- [ ] T017 [US3] `EmptyState` gọn (tiêu đề + gợi ý + một hành động trong `ActionGate`) thay `emptyText` chữ chung ở bảng chính của A, B, D, E; chuỗi vi/en — file: các màn tương ứng, `src/cms/frontend/apps/portal/src/i18n/*.json`

## Phase 6: User Story 4 — Chữ, token, AA (Priority: P3)

- [ ] T018 [US4] Đổi chữ theo GLOSSARY (danh sách Clarifications) ở file dịch; sửa test Vitest và kịch bản E2E dùng nhãn cũ (F144-AC-10) — file: `src/cms/frontend/apps/portal/src/i18n/`, test liên quan, `src/cms/frontend/apps/portal/tests/e2e/`
- [ ] T019 [P] [US4] axe `@a11y` F144-AC-12 trên màn đại diện A, B, D, E sáng/tối — file: `src/cms/frontend/apps/portal/tests/mock-ui/a11y.spec.ts`

## Phase 7: Polish & Cross-Cutting

- [ ] T020 [P] Tài liệu sở hữu: DESIGN_SYSTEM §4.3 (màn đã áp dụng), ADMIN_PORTAL §1.3 (mô tả trang, màn chờ); CODE_PLAN; CHANGELOG một dòng — file: `docs/05-ux/DESIGN_SYSTEM.md`, `docs/04-admin-portal/ADMIN_PORTAL.md`, `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`, `CHANGELOG.md`
- [ ] T021 Ảnh "sau" + baseline `@F122-mock` (xem từng ảnh rồi mới ghi), chạy [quickstart.md](quickstart.md), ghi bằng chứng — file: `specs/144-portal-page-patterns-rollout/quickstart.md`

## Dependencies & Execution Order

- Setup → Foundational (T003–T005) → US1 (T006–T013) → US2 + US3 (cùng file màn, làm cùng lượt sửa từng màn) → US4 → Polish.
- T010–T013 độc lập theo workspace ([P] về file), nhưng chạy Vitest tuần tự (máy chia sẻ).

## Definition of Done

- [ ] Mọi tiêu chí F144-AC-01…12 có test pass (ghi mã test)
- [ ] Gate xanh và đã đẩy `main`
- [ ] Ảnh trước/sau, điều phối viên duyệt (owner giao "chốt hết")
- [ ] Tài liệu sở hữu, CODE_PLAN, CHANGELOG cập nhật cùng lần đẩy
