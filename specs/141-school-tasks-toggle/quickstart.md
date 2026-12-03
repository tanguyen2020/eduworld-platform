# Quickstart: F141 — Ẩn/hiện mục "Nhà trường giao" trong game theo tenant; tenant `common` không hiện như một "Trường"

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc Done: F015 (feature flag, bootstrap), F055 (bài giao portal), F057/F059 (Workspace D), F062/F064/F096/F112 (client), F135 (tenant `common`).
- Lệnh: `make up`, `make seed`, `make up-app` (migration identity chạy khi `cmd/migrate`), portal `pnpm --filter @eduworld/portal dev`; Godot 4.x mở `src/game/` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)).
- Tài khoản demo: `sa.admin` (System Admin), `ad.donvi` (Tenant Admin tenant `pgd-demo`; bản trước ghi nhầm `ad.donvi.a` — realm dev không có), `ad.truong.a` (School Admin TH Demo A), `hs.an.3a` (TH Demo A), một học sinh THCS Demo B (tenant `pgd-demo`), một học sinh tự đăng ký của tenant `common`.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | Sau migration, `hs.an.3a` đăng nhập game; học sinh THCS Demo B và học sinh `common` đăng nhập | Bootstrap của cả ba có `feature_flags["learning.school_assignments_in_game"] = false` | F141-AC-01, F141-AC-02 |
| 2 | Ở Quảng trường Tia Sáng với cờ tắt | Không có nút HUD "Nhà trường giao" (HUD dồn gọn), không toast "bài nhà trường giao", "Việc tiếp theo" = "Mở Bản đồ để khám phá", không có "Bảng Nhà trường giao", hướng dẫn lần đầu 2 bước; Nhật ký nhiệm vụ mở tab "Đang làm", không có tab "Nhà trường giao"; không có request `listMyAssignments` | F141-AC-03…F141-AC-07 |
| 3 | `ad.truong.a` tạo + công bố bài cho khối 3 trên portal | Trình tạo bài và trang chi tiết có "Học sinh chưa thấy bài trong game vì tính năng đang tắt"; bài lưu và công bố được | F141-AC-09, F141-AC-16, F141-AC-17 |
| 4 | `ad.donvi` gọi `PUT /admin/feature-flags/learning.school_assignments_in_game` | `403`, không đổi gì | F141-AC-10 |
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

## 6. Kết quả chạy với stack thật (T026, 2026-12-03)

Stack compose đang chạy (gateway `localhost:9080`, nội bộ `localhost:9180`, portal dev `localhost:5173`); script Playwright/Node tạm (không commit), mật khẩu demo chỉ qua biến môi trường của lệnh, token chỉ trong RAM. Ngân sách: **một** lần đăng nhập mật khẩu học sinh (`hs.an.3a`); nhân sự đăng nhập form portal. Cờ đổi xong đều được trả lại và đọc lại.

| # | Kết quả |
|---|---|
| 1 | **Đạt một phần.** Bootstrap `gameLogin` của `hs.an.3a` (tenant TH Demo A): `feature_flags` = `{"learning.school_assignments_in_game": false, "social.friends_enabled": true}` — khóa phẳng. THCS Demo B (tenant `pgd-demo`) và tenant `common`: `listFeatureFlags?tenant_id=` → không ghi đè, `effective_enabled = false` (cùng phép phân giải với bootstrap); bootstrap của hai học sinh này chưa đọc (ngân sách đăng nhập). |
| 2 | Không chạy trên stack; vẫn là GdUnit + ảnh với fixture hợp đồng (T017–T024). |
| 3 | **Đạt.** `ad.truong.a`: trình tạo bài hiện "Học sinh chưa thấy bài trong game vì tính năng đang tắt" ở bước 1 và bước Xem lại; bài khối 3 "[E2E] F141 T026 …" lưu + công bố được; trang chi tiết hiện thông báo. Bài E2E đã hủy (có lý do) cuối lượt chạy. |
| 4 | **Đạt.** `ad.donvi` `PUT` cho tenant mình → `403 PERMISSION_DENIED`, cho TH Demo A → `403 TENANT_MISMATCH`, `scope = platform` → `403 PERMISSION_DENIED`; `ad.truong.a` → `403 PERMISSION_DENIED`; version cờ không đổi. |
| 5 | **UI và 412 đạt; audit lỗi → đã sửa trong code.** Lưu không lý do → lỗi trường "Trường này bắt buộc.", không mở hộp xác nhận; Bật cho TH Demo A + lý do "Trường đã tích hợp SIS" + Xác nhận → `PUT 200`, đọc lại ghi đè `true`, hiệu lực `true`; `If-Match` cũ → `412 VERSION_MISMATCH`, không đổi. Audit `feature_flag.updated` có lý do, `changes.tenant_id` = TH Demo A, `scope`, `state` nhưng **`before` = `after`** (bật: cả hai `{"default_enabled":false,"tenant_override":true}`; gỡ ghi đè: cả hai `{"default_enabled":false}`) — `before` dùng chung map ghi đè với giá trị vừa ghi; event `platform_settings.changed` cùng lỗi. Sửa test-first (`command/feature_flags.go` sao chép map, `TestPutFeatureFlagTenantOverrideAuditsBeforeAndAfter`); stack đang chạy binary cũ → **chờ** kiểm lại bước 5 sau khi dựng lại `core-api`. |
| 6 | **Một phần.** Khi TH Demo A bật, PGD Demo (THCS Demo B) vẫn `effective_enabled = false`. Bootstrap của An sau khi bật và `listMyAssignments` **chưa đọc**: lượt chạy đầu dừng ở bước 4 (tài khoản `ad.donvi.a` không có) sau khi đã đăng xuất phiên của An; không đăng nhập học sinh lần hai. |
| 7 | **Đạt.** Chi tiết bài của TH Demo A hết thông báo ở lần tải lại đầu (~5 s sau khi bật, ≤ `feature_toggle_cache_ttl`); trình tạo bài không còn thông báo. |
| 8 | **Portal đạt; bootstrap chờ.** "Theo mặc định platform" qua thẻ Cấu hình hệ thống → `PUT 200`, đọc lại không ghi đè, hiệu lực `false`; thông báo ở chi tiết bài hiện lại. Bootstrap của An chưa đọc lại (như bước 6). |
| 9 | **Chờ** — cần một phiên học sinh tenant `common` (ngân sách đăng nhập). |
| 10 | (Đã có) `test_common_tenant_wording.gd` 5/5. |
| 11 | **Một phần** — `listTenants`: tenant `common` có `tenant_type = common`; bootstrap của học sinh `common` chưa đọc. |

**Khôi phục (đọc lại bằng `listFeatureFlags`):** mặc định platform `false`, TH Demo A "Theo mặc định platform" (không ghi đè, hiệu lực `false`), PGD Demo không ghi đè (version cờ 3).

**Còn chờ:** bước 5 (audit trước/sau) sau khi dựng lại `core-api`; bước 1/6/8 bootstrap học sinh, 9 và 11 trên stack — mỗi lượt sau chỉ một lần đăng nhập mật khẩu học sinh và giữ phiên bằng `refreshGameToken mode = resume` tới hết kịch bản (bài học lượt này: không đăng xuất phiên học sinh trước khi các bước cần nó xong).
