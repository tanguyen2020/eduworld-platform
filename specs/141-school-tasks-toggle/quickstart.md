# Quickstart: F141 — Ẩn/hiện mục "Nhà trường giao" trong game theo tenant; tenant `common` không hiện như một "Trường"

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc Done: F015 (feature flag, bootstrap), F055 (bài giao portal), F057/F059 (Workspace D), F062/F064/F096/F112 (client), F135 (tenant `common`).
- Lệnh: `make up`, `make seed`, `make up-app` (migration identity chạy khi `cmd/migrate`), portal `pnpm --filter @eduworld/portal dev`; Godot 4.x mở `src/game/` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)).
- Tài khoản demo: `sa.admin` (System Admin), `ad.donvi.a` (Tenant Admin), `ad.truong.a` (School Admin TH Demo A), `hs.an.3a` (TH Demo A), một học sinh THCS Demo B, một học sinh tự đăng ký của tenant `common`.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | Sau migration, `hs.an.3a` đăng nhập game; học sinh THCS Demo B và học sinh `common` đăng nhập | Bootstrap của cả ba có `feature_flags["learning.school_assignments_in_game"] = false` | F141-AC-01, F141-AC-02 |
| 2 | Ở Quảng trường Tia Sáng với cờ tắt | Không có nút HUD "Nhà trường giao" (HUD dồn gọn), không toast "bài nhà trường giao", "Việc tiếp theo" = "Mở Bản đồ để khám phá", không có "Bảng Nhà trường giao", hướng dẫn lần đầu 2 bước; Nhật ký nhiệm vụ mở tab "Đang làm", không có tab "Nhà trường giao"; không có request `listMyAssignments` | F141-AC-03…F141-AC-07 |
| 3 | `ad.truong.a` tạo + công bố bài cho khối 3 trên portal | Trình tạo bài và trang chi tiết có "Học sinh chưa thấy bài trong game vì tính năng đang tắt"; bài lưu và công bố được | F141-AC-09, F141-AC-16, F141-AC-17 |
| 4 | `ad.donvi.a` gọi `PUT /admin/feature-flags/learning.school_assignments_in_game` | `403`, không đổi gì | F141-AC-10 |
| 5 | `sa.admin` → Cấu hình hệ thống → "Nhà trường giao trong game" → chọn TH Demo A → Bật, lý do "Trường đã tích hợp SIS", xác nhận | `200`, audit `feature_flag.updated` (trước/sau, lý do, tenant); thiếu lý do → báo lỗi; sửa ở tab khác rồi lưu → "Đã có người sửa" (`412`) | F141-AC-11, F141-AC-14 |
| 6 | `hs.an.3a` đăng nhập lại; học sinh THCS Demo B đăng nhập lại | An thấy nút + tab "Nhà trường giao" với bài ở bước 3; THCS Demo B vẫn tắt | F141-AC-08, F141-AC-12, F141-AC-13 |
| 7 | `ad.truong.a` mở lại trang chi tiết bài (sau ≤ `feature_toggle_cache_ttl`) | Không còn thông báo | F141-AC-15, F141-AC-17 |
| 8 | `sa.admin` đặt TH Demo A về "Theo mặc định platform" | Bootstrap An lại `false` | F141-AC-12 |
| 9 | Học sinh `common` mở chat | Tab "Khu vực", "Cộng đồng", "Bạn bè" — không có "Cả trường"; hồ sơ/thẻ không có tên trường; `en` → "Community" | F141-AC-18, F141-AC-19 |
| 10 | Chạy test quét file dịch tenant `common` | Mọi khóa sau đăng nhập có "trường"/"school" có biến thể `.common` hoặc trong danh sách ẩn | F141-AC-20 |
| 11 | Bootstrap học sinh `common` | Vẫn `is_common_tenant = true`, `school.is_virtual = true` (backend không đổi) | F141-AC-21 |

## 3. Lệnh test tự động

```bash
export GOCACHE=D:/game/.gocache-f141 GOMAXPROCS=6
cd src/backend && go test ./modules/identity/internal/domain/settings/... ./modules/identity/internal/application/query/...
bash /d/game/tc-lock.sh run f141 -- go test -tags integration -p 2 -run 'TestSchoolAssignmentsFlag|TestFeatureFlagsAndMenuCatalog|TestGameLogin' ./modules/identity/tests/integration/
node scripts/specs/check-features.mjs && node scripts/specs/check-maxlength.mjs && node scripts/openapi/split-public.mjs --check
cd src/cms/frontend && pnpm exec vitest run apps/portal/src/workspaces/platform-admin/__tests__/SystemSettings.test.tsx apps/portal/src/workspaces/school-lms/lms/assignments
# Godot (slot riêng): make godot-test
```

## 4. Dữ liệu mẫu

- Không có seed mới ngoài dòng flag của migration; không ghi đè tenant demo nào (owner: mặc định tắt ở mọi tenant).

## 5. Bằng chứng

- Ghi kết quả từng lần chạy vào [tasks.md](tasks.md) (cột Bằng chứng) và ảnh client Godot (slot Godot) vào `screenshots/`.
