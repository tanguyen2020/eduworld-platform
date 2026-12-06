# Quickstart: F144 — Áp mẫu trang và trạng thái của F143 cho các màn còn lại của workspace A, B, D, E

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F143 và các feature của màn (F053–F059, F066, F079, F080, F082, F108, F122, F142, F035).
- Không cần stack hay Keycloak: portal chạy với MOCK backend trong trình duyệt (AGENTS R17).

```bash
cd src/cms/frontend
pnpm install --frozen-lockfile
pnpm --filter @eduworld/portal exec vite --port 8063 --strictPort --host 127.0.0.1
# cửa sổ khác: ảnh các màn F144 (MOCK; sáng/tối; 1280 px và 390 px)
EW_MOCK_UI_URL=http://127.0.0.1:8063 EW_MOCK_UI_SHOT_DIR=<thư mục ngoài repo> EW_MOCK_UI_SET=f144 \
  npx playwright test -c apps/portal/tests/mock-ui/playwright.config.ts --grep @shots --workers=1
# axe (màn đại diện A, B, D, E — sáng/tối)
EW_MOCK_UI_URL=http://127.0.0.1:8063 npx playwright test -c apps/portal/tests/mock-ui/playwright.config.ts --grep @a11y --workers=1
# visual MOCK của F122 (sau khi xem ảnh mới thêm --update-snapshots)
EW_E2E_PORTAL_URL=http://127.0.0.1:8063 npx playwright test -c apps/portal/tests/e2e/playwright.config.ts --grep @F122-mock --workers=1
```

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `sa.admin` mở lần lượt mọi menu của Game Operations Console | Mỗi màn một `h1` + câu mô tả; danh sách cấu hình có nút "Tạo …" bên phải tiêu đề | F144-AC-01, F144-AC-03 |
| 2 | `/game-ops/quests` khi chưa có quest; rồi `?status=archived` | "Chưa có chương truyện nào" + một nút "Tạo chương truyện" (tên loại viết thường giữa câu); tắt action soạn → không nút; đang lọc → "Không có chương truyện phù hợp bộ lọc", không nút | F144-AC-07, F144-AC-08, F144-AC-10 |
| 3 | `/game-ops/players` | Đầu trang + "Màn hình này chưa có trong bản phát hành", mô tả chỉ nơi làm thay, không nút | F144-AC-09 |
| 4 | `cm.noidung` mở Hoạt động học tập, Video/audio/media, Duyệt và xem trước, Mô phỏng, Chấm lại, Chương trình học | Đầu trang + mô tả; bộ lọc trong thanh có nhãn; trống có tiêu đề riêng ("Tải lên" chỉ khi có quyền) | F144-AC-01, F144-AC-05, F144-AC-07 |
| 5 | `sa.admin` mở 15 menu của Quản trị nền tảng | Đầu trang + mô tả; bảng trống không còn "Không có dữ liệu" | F144-AC-01, F144-AC-07 |
| 6 | `sa.admin` mở Hàng đợi case kiểm duyệt, Biện pháp xử lý, Từ bổ sung của tenant, Giám sát trực tiếp, Phân tích game | Đầu trang + mô tả; "Áp biện pháp" bên phải tiêu đề; nhãn tiếng Việt | F144-AC-01, F144-AC-03, F144-AC-10 |
| 7 | Bề rộng 390 px và 1280 px, sáng/tối | Thanh lọc xuống dòng, không cuộn ngang trang | F144-AC-05 |
| 8 | Bấm "Tải thêm" ở danh sách cấu hình game có > 1 trang | Trang kế tiếp đọc từ server (cursor), không tải cả danh sách | F144-AC-06 |
| 9 | `@a11y` sáng/tối | axe 0 serious/critical | F144-AC-12 |
| 10 | `cm.noidung` mở Ngân hàng câu hỏi trống, chưa lọc; rồi tìm "zzz" | "Chưa có câu hỏi nào" + một nút "Tạo mới"; sau khi tìm → "Không có câu hỏi phù hợp bộ lọc", không nút (cùng quy tắc ở Tenant, Role, Người dùng, Biện pháp xử lý, Thư viện GIF…) | F144-AC-07, F144-AC-08 |
| 11 | Sidebar 1280 px của Game Operations Console | "Tiến trình & phần thưởng" cắt "…" (tooltip tên đầy đủ), không chạm mũi tên | F143-AC-01 (DESIGN_SYSTEM §4.2) |

## 3. Lệnh test tự động

```bash
cd src/cms/frontend
pnpm exec tsc -p apps/portal/tsconfig.json
pnpm exec vitest run --maxWorkers=2 --minWorkers=1 apps/portal/src/i18n apps/portal/src/workspaces/game-ops apps/portal/src/workspaces/content-studio apps/portal/src/workspaces/platform-admin apps/portal/src/workspaces/live-ops apps/portal/src/shell
pnpm exec vitest run --maxWorkers=2 --minWorkers=1 packages/ops-ui
cd ../../.. && node scripts/specs/check-features.mjs && node scripts/specs/check-portal-catalog.mjs && node scripts/docs/check-links.mjs
```

## 4. Bằng chứng cần nộp

- Kết quả test (số pass/fail), ảnh trước/sau `before/` và `after/` cùng tên màn, báo cáo axe.

## 5. Bằng chứng

2026-12-06 (MOCK, R17): kịch bản 1–9 chạy bằng Vitest `PageTemplates` của bốn workspace (74 test xanh), ảnh `@shots` F144 43/43 (kịch bản 1–7: điều phối viên xem tờ ghép sáng/tối 1280/390 px; Giám sát trực tiếp, Phân tích game, Tích hợp chỉ kiểm bằng Vitest vì MOCK trình duyệt không có dữ liệu đối tượng của chúng), kịch bản 8 bằng `PageTemplates` A "Tải thêm" + `ConfigListPage.test.tsx`, kịch bản 9 `@a11y` 30/30. Chi tiết số liệu ở [tasks.md](tasks.md#bằng-chứng-2026-12-06).

2026-12-06, lượt sửa sau duyệt ảnh thứ hai (MOCK, R17): kịch bản 2, 10 bằng Vitest `PageTemplates` A/B/D/E + `shell/pageTemplates.test.tsx` (chưa lọc/đang lọc), kịch bản 11 bằng `shell/layout.test.tsx` + đo trên MOCK 1280 px mọi workspace (chỉ "Tiến trình & phần thưởng" bị cắt "…", nhãn kết thúc cách mũi tên 8 px); ảnh 13 màn chạm chụp lại sáng/tối 1280/390 px; `@a11y` 30/30; `@F122-mock` 11/11 không đổi baseline. Chi tiết ở [tasks.md](tasks.md#bằng-chứng-lượt-sửa-2026-12-06).
