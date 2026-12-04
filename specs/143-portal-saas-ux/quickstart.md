# Quickstart: F143 — Admin Portal dễ dùng kiểu SaaS giáo dục: shell có nhóm menu, tìm nhanh, trang chủ theo vai trò, trạng thái và mẫu trang thống nhất

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F050, F051, F052, F053, F055, F056.
- Không cần stack hay Keycloak: portal chạy với MOCK backend trong trình duyệt (AGENTS R17).

```bash
cd src/cms/frontend
pnpm install --frozen-lockfile
pnpm --filter @eduworld/portal exec vite --port <cổng trống> --strictPort --host 127.0.0.1
# cửa sổ khác: ảnh các màn chính (tài khoản demo MOCK: ad.truong.a, cm.noidung, sa.admin, qlcm.truong.a)
EW_MOCK_UI_URL=http://127.0.0.1:<cổng> EW_MOCK_UI_SHOT_DIR=<thư mục ngoài repo> \
  npx playwright test -c apps/portal/tests/mock-ui/playwright.config.ts --grep @shots
# axe trên shell, trang chủ, tìm nhanh (sáng/tối)
EW_MOCK_UI_URL=http://127.0.0.1:<cổng> npx playwright test -c apps/portal/tests/mock-ui/playwright.config.ts --grep @a11y
```

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `ad.truong.a` mở `/school-lms` | Trang chủ: lời chào, 4 số liệu (2 bài đang mở, 1 sắp hạn, 60%, 1 thông báo), "Bắt đầu" x/4, lối tắt theo 5 nhóm; không chuyển tới "Trường" | F143-AC-08, F143-AC-09, F143-AC-13 |
| 2 | Sidebar | Mục "Trang chủ" + 5 nhóm có icon, nhãn không bị cắt; bấm tên nhóm thu/mở nhóm | F143-AC-01 |
| 3 | Bấm nút thu sidebar, tải lại trang | Sidebar dải icon vẫn thu; rê chuột/Tab vào icon nhóm hiện menu con | F143-AC-03 |
| 4 | Ctrl+K, gõ "bao cao", Enter | Tới "Báo cáo & phân tích"; Esc đóng hộp, focus về chỗ cũ | F143-AC-04 |
| 5 | Đăng nhập tài khoản thiếu quyền báo cáo (MOCK), Ctrl+K "bao cao" | Không có kết quả, trạng thái rỗng có gợi ý | F143-AC-05 |
| 6 | Menu "?" → "Phím tắt"; → "Hướng dẫn bắt đầu" | Hộp phím tắt; về trang chủ, "Bắt đầu" hiện lại nếu đã ẩn | F143-AC-06, F143-AC-12 |
| 7 | Trang chủ → "Ẩn hướng dẫn", tải lại | Không còn "Bắt đầu" của workspace này cho người xem này | F143-AC-12 |
| 8 | MOCK `listAssignments` lỗi 503 | Bước "Giao bài đầu tiên" hiện "Chưa kiểm tra được", không tính xong | F143-AC-11 |
| 9 | `cm.noidung` mở `/content-studio` | "Bắt đầu" 4 bước của Content Studio từ dữ liệu MOCK | F143-AC-10 |
| 10 | `sa.admin` mở `/platform-admin` và `/school-lms` | Lối tắt theo nhóm; không có "Bắt đầu"/số liệu trường | F143-AC-08, F143-AC-09 |
| 11 | Màn "Bài tập, đề" khi chưa có bài | `EmptyState` + nút "Tạo bài giao" chỉ khi có action tạo | F143-AC-14, F143-AC-15 |
| 12 | Mở một workspace lần đầu (mạng chậm) | Khung xương có `aria-busy`, tên "Đang tải" | F143-AC-16 |
| 13 | Màn Học sinh, Bài tập, Ngân hàng câu hỏi, Tenant | `PageHeader` một `h1`, mô tả, nút chính bên phải; thanh lọc gọn | F143-AC-18, F143-AC-19 |
| 14 | Độ rộng 820, 1024, 1280, 1440 px | Topbar một hàng, không cuộn ngang trang | F143-AC-07 |
| 15 | `make design-tokens-check` | 0 lỗi, mọi cặp mới đạt AA | F143-AC-20 |
| 16 | `@a11y` sáng/tối | axe 0 serious/critical | F143-AC-22 |

## 3. Lệnh test tự động

```bash
cd src/cms/frontend
pnpm typecheck && pnpm lint
pnpm exec vitest run --maxWorkers=1 --minWorkers=1 apps/portal/src/shell apps/portal/src/permissions apps/portal/src/app
pnpm exec vitest run --maxWorkers=1 --minWorkers=1 packages/ops-ui
pnpm build
cd ../../.. && make design-tokens-check
node scripts/specs/check-portal-catalog.mjs && node scripts/specs/check-features.mjs
```

## 4. Bằng chứng cần nộp

- Kết quả test (số pass/fail) mỗi phase, ảnh trước/sau `before/` và `after/` cùng tên màn, báo cáo axe.

## 5. Bằng chứng

(điền khi chạy)
