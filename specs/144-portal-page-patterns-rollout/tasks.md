# Tasks: F144 — Áp mẫu trang và trạng thái của F143 cho các màn còn lại của workspace A, B, D, E

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

Quy ước: test viết trước và phải FAIL trước khi code của story đó; MOCK/fixture gắn nhãn (R17); một lần đẩy `main` khi gate xanh: `tsc -p apps/portal/tsconfig.json`, ESLint `--max-warnings=0` file chạm, stylelint, Vitest portal (thư mục chạm) + ops-ui, `check-features`, `check-cross-features`, `check-portal-catalog`, `check-links`. Vitest tối đa 2 worker, Playwright 1 worker.

## Phase 1: Setup

- [x] T001 Kiểm kê màn A, B, D, E chưa dùng `PageHeader`/`ListToolbar`/`EmptyState` (grep `level={1}`, `emptyText`, `<Space wrap>`, `layout="inline"`), ghi vào plan — file: `specs/144-portal-page-patterns-rollout/plan.md`
- [x] T002 [P] Ảnh "trước" (MOCK, sáng/tối, 1280 px + 390 px) các màn F144: thêm danh sách màn vào suite `@shots` (biến `EW_MOCK_UI_SET=f144`) — file: `src/cms/frontend/apps/portal/tests/mock-ui/screens.spec.ts`

## Phase 2: Foundational (chặn mọi user story)

- [x] T003 Test F144-AC-02, F144-AC-10, F144-AC-11: mọi menu A, B, D, E có `pageDescription` vi + en; nhãn đổi chữ không còn tiếng Anh, bản en giữ; khóa mới đủ vi/en (`keys.test.ts`), ESLint/stylelint 0 vi phạm — file: `src/cms/frontend/apps/portal/src/i18n/pageDescriptions.test.ts` — phải FAIL trước khi code
- [x] T004 File dịch `page-descriptions.{vi,en}.json` + gộp vào `i18n/index.ts`; chuyển mô tả cũ (Tenant, danh sách nội dung, Mô phỏng, Chấm lại) về đây — file: `src/cms/frontend/apps/portal/src/i18n/`
- [x] T005 `WorkspaceRoutes` truyền `description` (kiểu `MenuScreens` thêm prop tùy chọn); `MenuPlaceholder` → `PageHeader` + `EmptyState` không nút (F144-AC-09) — file: `src/cms/frontend/apps/portal/src/permissions/RequirePermission.tsx`, `src/cms/frontend/apps/portal/src/shell/StatusPages.tsx`

**Checkpoint**: nền tảng sẵn sàng.

## Phase 3: User Story 1 — Đầu trang thống nhất (Priority: P1) 🎯 MVP

### Tests cho User Story 1

- [x] T006 [P] [US1] Test F144-AC-01, F144-AC-03, F144-AC-09 workspace A: mọi menu một `h1` + mô tả; "Tạo …" trong đầu trang theo action; Người chơi/Party là màn chờ — file: `src/cms/frontend/apps/portal/src/workspaces/game-ops/__tests__/PageTemplates.test.tsx` — phải FAIL trước khi code
- [x] T007 [P] [US1] Test F144-AC-01, F144-AC-03 workspace B — file: `src/cms/frontend/apps/portal/src/workspaces/content-studio/__tests__/PageTemplates.test.tsx` — phải FAIL trước khi code
- [x] T008 [P] [US1] Test F144-AC-01 workspace D (15 menu) — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/__tests__/PageTemplates.test.tsx` — phải FAIL trước khi code
- [x] T009 [P] [US1] Test F144-AC-01, F144-AC-03, F144-AC-09 workspace E — file: `src/cms/frontend/apps/portal/src/workspaces/live-ops/__tests__/PageTemplates.test.tsx` — phải FAIL trước khi code

### Implementation cho User Story 1

- [x] T010 [US1] Workspace A: `PageHeader` ở Tổng quan game, danh sách cấu hình (nút tạo vào đầu trang), Duyệt & publish, Dịch nội dung game (xuất/nhập vào đầu trang), Media, Vi phạm thi đấu; màn con tạo cấu hình/tạo sự kiện/lịch/thư viện GIF (F144-AC-04) — file: `src/cms/frontend/apps/portal/src/workspaces/game-ops/`
- [x] T011 [US1] Workspace B: Chương trình học, Hoạt động học tập, Mô phỏng, Chấm lại, Video/audio/media, Duyệt và xem trước, danh sách nội dung (mô tả qua prop), nhập câu hỏi, nhiệm vụ duyệt — file: `src/cms/frontend/apps/portal/src/workspaces/content-studio/`
- [x] T012 [US1] Workspace D: mô tả qua `PageTitle` mọi menu; danh mục từ nhạy cảm, công tắc kiểm duyệt dùng `PageTitle` — file: `src/cms/frontend/apps/portal/src/workspaces/platform-admin/`
- [x] T013 [US1] Workspace E: `PageTitle` ủy quyền `PageHeader` (giữ `id="ew-menu-title"`); hàng đợi case, biện pháp xử lý (nút "Áp biện pháp"), từ bổ sung của tenant; chi tiết case một `h1` — file: `src/cms/frontend/apps/portal/src/workspaces/live-ops/`

## Phase 4: User Story 2 — Thanh lọc (Priority: P2)

### Tests cho User Story 2

- [x] T014 [P] [US2] Test F144-AC-05, F144-AC-06: màn có bộ lọc có `role="toolbar"` có nhãn chứa bộ lọc; "Tải thêm" và truy vấn trang giữ nguyên — file: các `__tests__/PageTemplates.test.tsx` của T006–T009 — phải FAIL trước khi code

### Implementation cho User Story 2

- [x] T015 [US2] `ListToolbar` cho bộ lọc của danh sách cấu hình game, Vi phạm thi đấu, Hoạt động học tập, Chương trình học (chọn chương trình/phiên bản), Chấm lại, Media, Duyệt và xem trước (duyệt hàng loạt ở cuối), Nhật ký, Feature flag, Hoạt động đăng nhập, Thùng rác, bảng trong tab của D, hàng đợi case, thông báo trường, biện pháp xử lý, từ bổ sung — file: các màn tương ứng

## Phase 5: User Story 3 — Trạng thái trống (Priority: P2)

### Tests cho User Story 3

- [x] T016 [P] [US3] Test F144-AC-07, F144-AC-08: danh sách rỗng có `EmptyState` tiêu đề riêng; một nút khi action bật (cấu hình game, Hoạt động học tập, Media, Biện pháp xử lý), không nút khi tắt — file: các `__tests__/PageTemplates.test.tsx` của T006–T009 — phải FAIL trước khi code

### Implementation cho User Story 3

- [x] T017 [US3] `EmptyState` gọn (tiêu đề + gợi ý + một hành động trong `ActionGate`) thay `emptyText` chữ chung ở bảng chính của A, B, D, E; chuỗi vi/en — file: các màn tương ứng, `src/cms/frontend/apps/portal/src/i18n/*.json`

## Phase 6: User Story 4 — Chữ, token, AA (Priority: P3)

- [x] T018 [US4] Đổi chữ theo GLOSSARY (danh sách Clarifications) ở file dịch; sửa test Vitest và kịch bản E2E dùng nhãn cũ (F144-AC-10) — file: `src/cms/frontend/apps/portal/src/i18n/`, test liên quan, `src/cms/frontend/apps/portal/tests/e2e/`
- [x] T019 [P] [US4] axe `@a11y` F144-AC-12 trên màn đại diện A, B, D, E sáng/tối — file: `src/cms/frontend/apps/portal/tests/mock-ui/a11y.spec.ts`

## Phase 7: Polish & Cross-Cutting

- [x] T020 [P] Tài liệu sở hữu: DESIGN_SYSTEM §4.3 (màn đã áp dụng), ADMIN_PORTAL §1.3 (mô tả trang, màn chờ); CODE_PLAN; CHANGELOG một dòng — file: `docs/05-ux/DESIGN_SYSTEM.md`, `docs/04-admin-portal/ADMIN_PORTAL.md`, `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`, `CHANGELOG.md`
- [x] T021 Ảnh "sau" + baseline `@F122-mock` (xem từng ảnh rồi mới ghi), chạy [quickstart.md](quickstart.md), ghi bằng chứng — file: `specs/144-portal-page-patterns-rollout/quickstart.md`

## Bằng chứng (2026-12-06)

- Vitest (MOCK, R17), máy chia sẻ, tối đa 2 worker: lượt toàn bộ thư mục chạm (`workspaces/{game-ops,content-studio,platform-admin,live-ops}`, `shell`, `permissions`, `i18n`, `app`, `packages/ops-ui`) 125 file — 893 pass, 6 fail; cả 6 sửa và chạy lại xanh: 7 file / 55 test (`research.test.ts`: khóa `platform.research.*` chuyển về `research/i18n`; `IntegrationsGuard`: sidebar accordion F143 — mở nhóm trước khi tìm link, hỏng từ F143; `LoginEventsFlags`/`TrashPage`: câu mô tả không còn chữ "IP"/"xóa vĩnh viễn"; `TenantFormQa`: "Phân tích game"); sau sửa ảnh chạy lại 13 file / 110 test xanh.
- Test theo AC: `i18n/pageDescriptions.test.ts` (AC-02, AC-10, AC-11) 3/3; `game-ops/__tests__/PageTemplates.test.tsx` 29/29 (AC-01, 03, 04, 05, 06, 07, 08, 09); `content-studio/__tests__/PageTemplates.test.tsx` 16/16 (AC-01, 03, 04, 05, 07, 08); `platform-admin/__tests__/PageTemplates.test.tsx` 18/18 (AC-01, 05, 07); `live-ops/__tests__/PageTemplates.test.tsx` 11/11 (AC-01, 03, 05, 07, 08, 09); `i18n/keys.test.ts` 9/9 (AC-11).
- axe `@a11y` (AC-12): `tests/mock-ui/a11y.spec.ts` 30/30 (14 F143 + 16 F144: Quest, Người chơi, Hoạt động học tập, Media, Nhật ký, Thùng rác, Biện pháp xử lý, Hàng đợi case — sáng/tối).
- Visual MOCK `@F122-mock`: 6 màn D/E đổi đầu trang + nhãn → 11 baseline ghi lại sau khi xem ảnh; lượt cuối 11/11.
- Gate: `tsc -p apps/portal/tsconfig.json` 0 lỗi; ESLint `--max-warnings=0` mọi file chạm 0; stylelint 0; `pnpm --filter @eduworld/portal build` + `check-chunks` xanh; `check-features` 0 lỗi; `check-cross-features` 0 lỗi; `check-portal-catalog` 0 lỗi; `check-links` 0 hỏng; RTM khớp.
- Ảnh trước/sau (MOCK, sáng/tối, 1280 px + 390 px, 43 màn, tờ ghép `*.sheet.png`) ở thư mục tạm của điều phối viên, điều phối viên xem từng tờ thay owner. Sửa sau khi xem: bảng D cuộn ngang trong khung, form lọc dọc dưới 768 px, đầu trang trên màn "Cần màn hình lớn hơn", ô chọn chương trình/phiên bản có placeholder, ô tìm media không chiếm cả hàng, `IdLabel` ở Thùng rác/lịch sử công tắc, tab "Danh mục quyền". Giám sát trực tiếp, Phân tích game, Tích hợp không dựng được trên MOCK trình duyệt (MOCK chung trả trang rỗng cho API dạng đối tượng) — kiểm bằng Vitest.

## Phase 8: Sửa sau lượt duyệt ảnh thứ hai (2026-12-06)

Điều phối viên xem tờ ghép `after/` thấy ba lỗi thuộc F144 (Clarifications 2026-12-06, câu 2) và yêu cầu chạy lại toàn bộ Vitest một lượt.

- [x] T022 [US3] Test trước: `shell/listFilters.test.ts` (giá trị mặc định không tính là lọc); `PageTemplates` A/B/D/E + `shell/pageTemplates.test.tsx`: chưa lọc → "Chưa có … nào" + đúng một hành động, đang lọc → "Không có … phù hợp bộ lọc" không nút (Ngân hàng câu hỏi, Bài học, Tenant, Bật/tắt menu & action, Hàng đợi case, Biện pháp xử lý, Thư viện GIF, cấu hình game) — 17 test FAIL trước khi sửa (F144-AC-07, F144-AC-08)
- [x] T023 [US3] Helper `hasActiveFilters` (`shell/listFilters.ts`) và tiêu đề trống theo chưa lọc/đang lọc ở `ContentListPage` (4 danh sách của B), `TenantListPage`, `PlatformRoleListPage`, `PlatformUserPage`, `UserRoleListPage`, `FeatureFlagListPage`, `SchoolCatalogPage`, `SisConnectionsTab`, `CasesScreen`, `SanctionsScreen`, `GifLibraryPage` (thêm `ListToolbar`, nút "Tải GIF lên" lên `PageHeader`); chuỗi vi/en
- [x] T024 [US4] Tên loại giữa câu: `gameOps.typeInline`, `content_studio.activity.typesInline`, `content_studio.contentTypeInline` (vi/en, viết thường trừ từ viết tắt, tiếng Anh số ít) dùng ở "Tạo …", "Chưa có … nào", "Không có … phù hợp bộ lọc", "Bản … được gửi duyệt", tiêu đề trình soạn hoạt động và nhiệm vụ duyệt; test `i18n/inlineLabels.test.ts` (đủ khóa, đúng kiểu chữ) (F144-AC-07, F144-AC-10)
- [x] T025 Sidebar: nhãn nhóm co lại, cắt "…" + `title`, cách mũi tên `--ew-ops-size-space-4` — `shell/SideNav.tsx`, test `shell/layout.test.tsx`; đo trên MOCK 1280 px mọi workspace: chỉ "Tiến trình & phần thưởng" bị cắt, nhãn kết thúc cách mũi tên 8 px
- [x] T026 Chạy lại toàn bộ Vitest portal + ops-ui một lượt (tối đa 2 worker), ảnh `@shots` F144 các màn đổi, `@a11y`, `@F122-mock`; ghi bằng chứng

### Bằng chứng lượt sửa (2026-12-06)

- Test trước (đỏ): 8 file chạm — 17 fail / 89 pass trước khi sửa (inlineLabels 4, layout 1, pageTemplates F143 2, PageTemplates A 5, B 2, D 1, E 2); sau khi sửa: 11 file / 131 test xanh (hai test lọc ở A chuyển sang chọn bộ lọc trên giao diện vì đường dẫn `/game-ops/quests` chuyển hướng bỏ query).
- Toàn bộ Vitest portal + ops-ui một lượt (`vitest run --project portal --project ops-ui --maxWorkers=2`): 194 file / 1488 test — 1480 pass, 8 fail. Sửa: `content-studio/media/media.test.tsx` (2 test, hồi quy của F144 — thư viện trống nay có "Tải lên" ở cả đầu trang và trạng thái trống; test bấm nút của `PageHeader`) → chạy lại 3/3 xanh. 6 test còn lại là lỗi chờ quá giờ khi máy chia sẻ tải nặng, **có sẵn trên commit gốc 12fa2214** (chạy riêng từng file, 1 worker, trên worktree tạm của commit gốc: `sessionLifecycle` 4 fail, `activityRelease` 1, `mathAudio` 2, `schools` 1 fail ở cả hai lượt, mỗi lượt một test khác); trên nhánh này `schools.test.tsx` chạy lại 8/8 hai lượt; các file này không dùng chuỗi hay màn F144 đổi — để nguyên, ghi nhận là test chập chờn theo tải [TBD: tăng ổn định ở feature sở hữu F051/F058].
- axe `@a11y` (`tests/mock-ui/a11y.spec.ts`, 1 worker): 30/30. Visual MOCK `@F122-mock`: 11/11, không baseline nào đổi.
- Ảnh `@shots` F144 (MOCK, sáng/tối, 1280 + 390 px, tờ ghép `*.sheet.png`) 13 màn chạm (thêm màn `a-gifs`) chụp lại và điều phối viên xem: Quest chương truyện ("Chưa có chương truyện nào"/"Tạo chương truyện"), Thư viện GIF (thanh lọc, ô tag không chiếm cả hàng, nút ở đầu trang), Duyệt & publish ("Bản vùng thế giới…"), Ngân hàng câu hỏi ("Chưa có câu hỏi nào" + "Tạo mới" nút thường — một nút chính mỗi trang), Người dùng ("Chưa có người dùng nào"), sidebar 1280 px "Tiến trình & phần thư…" cách mũi tên.
- Gate: `tsc` portal 0 lỗi; ESLint `--max-warnings=0` 28 file chạm 0; stylelint 0; `check-features` 0 lỗi; `check-portal-catalog` 0 lỗi; `check-links` 0 hỏng.

## Dependencies & Execution Order

- Setup → Foundational (T003–T005) → US1 (T006–T013) → US2 + US3 (cùng file màn, làm cùng lượt sửa từng màn) → US4 → Polish.
- T010–T013 độc lập theo workspace ([P] về file), nhưng chạy Vitest tuần tự (máy chia sẻ).

## Definition of Done

- [x] Mọi tiêu chí F144-AC-01…12 có test pass (ghi mã test)
- [x] Gate xanh và đã đẩy `main`
- [x] Ảnh trước/sau, điều phối viên duyệt (owner giao "chốt hết")
- [x] Tài liệu sở hữu, CODE_PLAN, CHANGELOG cập nhật cùng lần đẩy
