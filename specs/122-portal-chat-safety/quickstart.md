# Quickstart: F122 — Portal an toàn chat: kiểm duyệt (E), danh mục và công tắc (D), chính sách chat trường (C)

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F051, F050, F116, F120, F121.
- Lệnh: `make up`, `make migrate`, `make seed`, `make up-app`; `cd src/cms/frontend && pnpm install && pnpm gen:api && pnpm dev` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)).
- Tài khoản: `sm.antoan`, `sa.admin` (chỉ mật khẩu — không MFA, ADR-0094), `ad.truong.a`, `ad.truong.b`, `ad.donvi`, `qlcm.truong.a`, `cm.noidung`; học sinh `hs.an.3a`, `hs.binh.3a`, `hs.em.4a` để sinh case/club.
- Dữ liệu: 2 case (p1 TH Demo A, p2 `pgd-demo`) tạo bằng kịch bản F121; danh mục placeholder seed module chat.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `sm.antoan` mở `/live-ops/moderation/cases`, lọc p1, 2 tenant | Danh sách có cột Tenant (tên tenant), SLA; dropdown tenant từ `listModerationCaseTenants` (mọi trang), không gọi `listTenants` (T064); chỉ thấy menu Kiểm duyệt | F122-AC-01, F122-AC-24 |
| 2 | Mở case p1 | Panel bằng chứng (gốc, revision), lịch sử; ô tìm chỉ trong case | F122-AC-02 |
| 3 | Nhận case ở hàng chờ (T067), ẩn tin, áp `restrict_text` có lý do, đóng | Network: `Idempotency-Key`, `If-Match`, `X-Tenant-Id` = tenant case | F122-AC-03 |
| 4 | Mở cùng case ở tab khác, thao tác với ETag cũ; áp `account_lock` bằng `sm.antoan` | Thông báo theo `code` + `trace_id`, tải lại; `403` hiển thị "cần trưởng ca" | F122-AC-04 |
| 5 | "Gửi thông báo trường" cho TH Demo A; mở case `hs.tudo` | Chỉ chọn học sinh trường đó; case tenant chung không có nút | F122-AC-05 |
| 6 | Mở "Thông báo nhà trường", lọc `overdue` | Danh sách đúng trạng thái | F122-AC-06 |
| 7 | `sa.admin` mở `/platform-admin/chat-safety/catalog`, thêm term placeholder, xóa mềm một term; lọc Ngôn ngữ `en`, Kiểu khớp, Trạng thái | Validate schema; xóa có xác nhận; network: `listSensitiveTerms?locale=…&match_type=…&status=…` (lọc trong SQL, T063) | F122-AC-07 |
| 8 | Thử chuỗi; publish có `change_summary` | Quyết định + `masked_text`; version mới có chỉ số hồi quy | F122-AC-08 |
| 9 | `sm.antoan` mở danh mục (menu D "Danh mục từ nhạy cảm"); kiểm `localStorage` và log console; mở `/platform-admin/moderation-switches` | Chỉ đọc; không có nội dung term trong storage/log; Công tắc → 403 (T062) | F122-AC-09, F122-AC-24 |
| 10 | `sa.admin` mở Công tắc, lọc TH Demo A | Dòng Platform + tenant, 6 công tắc; bước cấp trên tắt bị khóa | F122-AC-10 |
| 11 | Tắt `spam` của TH Demo A không lý do, rồi có lý do + `expires_at` 2 giờ | Bị chặn; xác nhận rủi ro; yêu cầu được gửi | F122-AC-11 |
| 12 | Mở Lịch sử | Before/after, lý do, actor | F122-AC-12 |
| 13 | `ad.truong.a`, `sm.antoan`, `sa.admin` (lọc TH Demo A) mở bất kỳ màn; `sa.admin` bỏ lọc tenant | Banner đỏ "Đang tắt kiểm duyệt: spam — đến …"; không lọc: "N tenant đang tắt ít nhất một bước" + link Công tắc (`disabled_tenant_count`, T065); tua quá hạn → mất ≤ 60 s | F122-AC-13 |
| 14 | `ad.truong.b` mở portal | Không banner; banner của tenant A không có lý do | F122-AC-14 |
| 15 | `sm.antoan` chọn một tenant có case (danh sách `listModerationCaseTenants`, vd. TH Demo A — [Clarifications 2026-11-29](spec.md#session-2026-11-29-chạy-thật-t050-bằng-smantoan--confirmed--owner-chốt-hết)), thêm term bổ sung, publish với mã yêu cầu | Thành công; thiếu mã yêu cầu bị chặn | F122-AC-15 |
| 16 | Bật/tắt category `allow_tenant_toggle=true` và `false` | Được / công tắc khóa | F122-AC-16 |
| 17 | `ad.donvi` mở `/school-lms/safety/categories` | Chỉ đọc, không nội dung term | F122-AC-17 |
| 18 | `ad.truong.a` mở `/school-lms/safety/notifications` | Thấy thông báo trường mình 30 ngày gần đây (`created_from`, T066), không có nội dung chat, badge số | F122-AC-18 |
| 19 | Xác nhận đã liên hệ; xác nhận lần 2 | Lưu; "Thông báo đã được xác nhận" | F122-AC-19 |
| 20 | Mở bước 18 trên viewport 390 px | Dạng thẻ + màn chi tiết | F122-AC-20 |
| 21 | `ad.truong.a` mở Chat policy, tắt DM, thu hẹp giờ, lưu có lý do | `200`; giá trị kế thừa hiển thị nhãn | F122-AC-21 |
| 22 | Thử nới rate vượt platform; tìm control `match` | Thông báo `CHAT_POLICY_RELAX_NOT_ALLOWED` tại control; `match`/`team`/`party` khóa "Luôn bật"; không có control theo khối | F122-AC-22 |
| 23 | `ad.truong.a` duyệt club `pending_approval` của `hs.em.4a` (trường C — dùng School Admin tương ứng); mở Thành viên của club đang hoạt động, Gỡ một thành viên có lý do | `active`; danh sách biệt danh (cursor); gỡ → `removeSchoolClubMember` có `Idempotency-Key`, thành viên rời channel `team` (T061); không có màn chat club | F122-AC-23 |
| 24 | `ad.truong.a`, `qlcm.truong.a`, `cm.noidung` mở `/live-ops/moderation/cases`, `/platform-admin/chat-safety/switches` | Trang 403, không tải chunk | F122-AC-24 |
| 25 | Tắt gateway nội bộ (không còn step-up MFA — ADR-0094) | "Cần kết nối mạng quản trị (VPN)" | F122-AC-25 |
| 26 | Dán chuỗi dài vào lý do/tóm tắt/ghi chú; ngắt mạng giữa lúc xác nhận rồi thử lại | Bị giới hạn có bộ đếm; cùng `Idempotency-Key` | F122-AC-26 |
| 27 | `sa.admin` gửi yêu cầu tắt `spam`; `sa.admin` mở danh sách chờ; `sa.admin2` phê duyệt; gửi yêu cầu khác, `sa.admin2` Từ chối có lý do | "Chờ phê duyệt"; người đề xuất không có nút Phê duyệt/Từ chối; sau duyệt công tắc hiệu lực; từ chối → `rejectModerationSwitchChange` (`If-Match`, `Idempotency-Key`), yêu cầu biến mất, công tắc không đổi (T060); PII/grooming "Luôn bật" | F122-AC-27 |
| 28 | `ad.truong.a` chọn preset `quick_message_emote_only` cho trường có lý do | Không có lựa chọn theo khối; lưu thành công | F122-AC-28 |
| 29 | `sa.admin` tắt mặc định platform `menu.live_ops.tenant_terms`; `sm.antoan` tải lại portal; `sa.admin` thử tắt `menu.live_ops.moderation_cases` | Menu "Từ bổ sung / nhóm từ của tenant" biến mất, `createTenantSensitiveTerm` → `403 FEATURE_DISABLED`; tắt hàng đợi case → `422 FEATURE_NOT_DISABLEABLE`, hàng đợi case vẫn hiện | F122-AC-29 |

## 3. Lệnh test tự động

```bash
cd src/cms/frontend
pnpm --filter ops-ui test -- src/chat-safety
pnpm --filter portal test -- src/workspaces/live-ops/moderation src/workspaces/platform-admin/chat-safety src/workspaces/school-lms/safety src/shell/banners
pnpm --filter portal exec playwright test tests/e2e/chat-safety
make web-lint
make web-test
```

## 4. Bằng chứng cần nộp

- Kết quả Vitest/Playwright; network log kịch bản 3, 13, 24; ảnh màn hình sáng/tối kịch bản 1, 7, 10, 18, 21; `trace_id` kịch bản 3, 11, 19.

## 5. Kết quả chạy thật (T050)

- **2026-11-29:** bước 3, 4, 15, 16 bằng `sm.antoan` (portal dev từ worktree, stack image `6b499803`); chi tiết ở [tasks.md](tasks.md) T050.
- **2026-12-03:** mọi bước còn lại trên stack local đang chạy (gateway `:9080`, gateway nội bộ `:9180`), portal dev từ worktree (Vite `:5173`, mã đã sửa của lượt này), backend **chưa build lại** (image hiện hành). Playwright `apps/portal/tests/e2e/chat-safety/safety-team-live.spec.ts`, các describe `@F122-live quickstart T050 …` (tài khoản seed, mật khẩu qua biến môi trường). Ghi chú "stack dừng" của lượt trước cùng ngày là sai. Mọi công tắc, cờ và chính sách test đổi đều được khôi phục và kiểm lại trong teardown: `spam` của TH Demo A (tắt ~30 giây mỗi lượt chạy bước 10–14), cờ `menu.live_ops.tenant_terms` (bước 29), nhóm từ "Chính trị, tôn giáo" (bước 26), chính sách chat của DEMOA1 (bước 21/28 — không xóa được tài liệu cấp trường, nên còn lại một tài liệu `E2E F122: khôi phục …` có rule bằng giá trị cấp trên, preset `standard`, không giờ riêng).

| # | Kết quả | Đạt |
|---|---|---|
| 1 | `sm.antoan`: chỉ menu Kiểm duyệt (+ danh mục D chỉ đọc); cột Tenant, SLA; dropdown tenant từ `listModerationCaseTenants` ("EduWorld chung", "th-demo-a" — TH Demo A hiện mã vì projection tên tenant chưa có tên hiển thị), không gọi `listTenants`; lọc p1 → `severity=p1` (26 dòng) | ✓ |
| 2 | Mở case p1: bằng chứng (gốc, revision), lịch sử; ô tìm `q` chỉ gọi `…/cases/{id}/messages` của case | ✓ |
| 3 | (2026-11-29) Nhận case ở hàng chờ `200`, `restrict_text` `200`, đóng `200`; header đủ. "Ẩn tin" không chạy (case nickname) | ✓ (trừ ẩn tin) |
| 4 | (2026-11-29) ETag cũ → `412` + tải lại; `account_lock` → `403` + mã truy vết | ✓ |
| 5 | Case mở của TH Demo A: chọn trường → danh sách học sinh của trường đó (≤ 20); gửi `2xx` (lượt chạy sau: case đã có thông báo, không gửi lại); case tenant chung không có nút, ghi "liên hệ trực tiếp". **Lỗi đã sửa (T068):** case nickname (không có tin trong bằng chứng) không liệt kê học sinh nào | ✓ |
| 6 | "Thông báo nhà trường" của platform: lọc `overdue=true`, `acknowledged=true` đúng tham số, danh sách theo trạng thái | ✓ |
| 7 | `sa.admin`: lọc Ngôn ngữ/Kiểu khớp/Trạng thái → `listSensitiveTerms?locale=…&match_type=…&status=…`; thêm term placeholder (validate trước) rồi xóa mềm có xác nhận. **Lỗi đã sửa (T069):** mức `watch` hiện khóa i18n thô | ✓ |
| 8 | Thử chuỗi → quyết định (+ `masked_text` khi che); tab Phiên bản có Recall / Tỉ lệ chặn nhầm; publish thiếu tóm tắt bị chặn, có tóm tắt → `2xx`, phiên bản danh mục 2 (Recall 100%, chặn nhầm 0%; test chỉ publish khi không có bản nháp của người khác) | ✓ |
| 9 | `sm.antoan` mở danh mục: chỉ đọc (không Thêm/Sửa/Xóa/Publish), không nội dung term trong `localStorage`/console; `/platform-admin/moderation-switches` → trang 403 | ✓ |
| 10 | `sa.admin` lọc TH Demo A: dòng Platform + TH Demo A, 10 công tắc (5 + 5), PII/dụ dỗ "Luôn bật". **2026-12-04 (stack build lại):** `sa.admin` đề nghị tắt "Lọc spam" cấp platform 3 phút (không `X-Tenant-Id`), `sa.admin2` duyệt → dòng TH Demo A: công tắc "Lọc spam" bị khóa (`disabled`, tắt) kèm "Platform đang tắt", các bước khác vẫn bật/tắt được; hết hạn → bước platform tự bật lại sau 4 s | ✓ |
| 11 | Không lý do/thời hạn → lỗi form, không request; lý do ngắn bị form chặn; lý do + "2 giờ" → `2xx` `pending_approval`, có `X-Tenant-Id` | ✓ |
| 12 | Lịch sử: trước/sau "Mọi bước bật" → "Lọc spam", lý do, "Đã duyệt", actor + approver | ✓ |
| 13 | `ad.truong.a`: banner "Đang tắt kiểm duyệt: Lọc spam — đến …" không có lý do; `sa.admin` lọc TH Demo A thấy banner; bỏ lọc → "N tenant đang tắt ít nhất một bước" + link Công tắc; bật lại → banner trường mất. `sm.antoan` không có banner (Clarifications 2026-11-24). **2026-12-04:** công tắc "Lọc spam" của TH Demo A tắt 3 phút (có duyệt) → banner trường hiện, hết hạn → banner mất sau 5 s (ngưỡng 60 s + một lần tải lại 5 s) và công tắc tự bật lại. **MÔ PHỎNG thời hạn:** form chỉ cho chọn từ 1 giờ, test sửa `expires_at` của chính request PUT thành now + 3 phút (backend chấp nhận vì nằm trong (now, now + 24 h]); hết hạn là thật, không đổi đồng hồ | ✓ (thời hạn rút ngắn) |
| 14 | `ad.truong.b`: `moderation-status` `200`, không banner | ✓ |
| 15, 16 | (2026-11-29) từ bổ sung có mã yêu cầu; nhóm từ bật/tắt, "Từ thô tục" khóa | ✓ |
| 17 | `ad.donvi`: nhóm từ của tenant chỉ đọc (không công tắc, không cột term, mọi nhãn đã dịch) | ✓ |
| 18 | `ad.truong.a`: danh sách gọi `created_from` (30 ngày), badge, không vùng chat; chi tiết có học sinh theo mã **và khối** — 2026-12-04 (T071, `core-api` `03d7c98a`): lọc "Tất cả" → `students[].grade_level` = 3 (`hs.an.3a`), cột "(Khối 3)" ở danh sách và "Khối 3" ở chi tiết; không có `body`/`class_name`. `display_name` vẫn trống lúc chạy (sau đó T073: portal phân giải bằng `getStudentProfile` có sẵn — chưa chạy lại trên stack thật) | ✓ |
| 19 | Tab thứ hai mở cùng thông báo; tab đầu xác nhận `2xx`; tab hai → `409` + "Thông báo đã được xác nhận" | ✓ |
| 20 | 390 px: dạng thẻ (không bảng) + trang chi tiết có nút xác nhận | ✓ |
| 21 | Tắt nhắn riêng + thu hẹp giờ World 07:00–20:00 → `200` có `If-Match`; thẻ "Trường đặt"/"Kế thừa" đúng. **Lỗi đã sửa (T070):** kênh kế thừa gửi `strictness: standard` (platform `strict`) → mọi lần lưu `422`; trường tắt nhắn riêng rồi không bật lại được. **2026-12-04, `core-api` build lại (`364adf6b`, rồi `71f92e6a`):** thẻ kênh kế thừa hiện sẵn "Nghiêm" (test khẳng định, không tự chọn), lưu `200`, teardown bật lại nhắn riêng bằng UI, không request sửa body | ✓ |
| 22 | `match`/`team`/`party` "Luôn bật", không control khối/lớp; nới giờ 05:00–23:00 → `422 CHAT_POLICY_RELAX_NOT_ALLOWED` (`field: allowed_hours`, `channel_type: direct`), hiện "(giờ chat)" trên thẻ Nhắn riêng | ✓ |
| 23 | 2026-12-04 (học sinh seed DEMOA1 qua gateway thật, mỗi lượt một lần đăng nhập; club **tổng hợp** `E2E F122 CLB …`, R17): `ad.truong.a` bật "Cho học sinh tạo câu lạc bộ" (`200`, sau khi sửa T072) → `hs.phuc.5` (khối 5) `createClub` `interest_group` → `201 pending_approval` → portal "Duyệt" `approveClub` `200 active` có `Idempotency-Key` → `hs.nam.2` `requestJoinClub` `201`, chủ club `acceptClubJoinRequest` `200` → portal "Thành viên" `listSchoolClubMembers` `200` (2 người, chỉ biệt danh/vai trò, không tên thật/khối) → "Gỡ thành viên" có lý do `removeSchoolClubMember` `204` có `Idempotency-Key`; DB: `social.club_members.left_at` và `chat.channel_members.left_at` (channel `team` của club) của thành viên được đặt; không có nút/link chat trên dòng club. Dọn: club lưu trữ (`204`), game session kết thúc, công tắc trường trả về tắt và đọc lại | ✓ |
| 24 | `ad.truong.a`, `qlcm.truong.a` (vào TH Demo A), `cm.noidung`: 4 URL E/D → trang 403, không tải chunk live-ops/platform, không gọi API E/D | ✓ |
| 25 | **MÔ PHỎNG (chỉ bằng chứng UI):** route chặn mọi request tới tiền tố gateway nội bộ (6 request bị chặn) → "Cần kết nối mạng quản trị (VPN)". Không tắt gateway thật (stack dùng chung) | ✓ (mô phỏng) |
| 26 | Ghi chú case dán 1200 ký tự → còn 1000, "1000/1000"; rớt mạng lúc xác nhận nhóm từ → client tự thử lại với **cùng** `Idempotency-Key`, ghi đúng một lần; khôi phục và kiểm lại | ✓ |
| 27 | Người đề xuất thấy "Yêu cầu của bạn — cần System Admin khác duyệt", không nút Phê duyệt; `sa.admin2` duyệt → công tắc tắt; yêu cầu khác bị `sa.admin2` từ chối (thiếu lý do bị chặn) → `2xx` có `If-Match`, `Idempotency-Key`, yêu cầu biến mất, công tắc không đổi | ✓ |
| 28 | Preset `quick_message_emote_only` cho cả trường → `200` (body `chat_policy_preset`), không lựa chọn theo khối; chạy lại 2026-12-04 trên `core-api` build lại → `200` | ✓ |
| 29 | Tắt mặc định platform `menu.live_ops.tenant_terms` → `sm.antoan` nhận `403 FEATURE_DISABLED`, "Tính năng đang tắt", menu mất; `menu.live_ops.moderation_cases` "Mục được bảo vệ: không tắt được", gửi `disabled` → `422 FEATURE_NOT_DISABLEABLE`; cờ khôi phục và kiểm lại | ✓ |

**Sau khi stack được tạo lại từ image `ead05b3e` (2026-12-03, Keycloak khởi động lại):** không chạy lại được từ worktree: cổng `:5173` đã có tiến trình khác giữ, còn gateway công khai chỉ cho CORS từ `http://localhost:5173`/`:8060` (`deploy/apisix/standalone/public/apisix.yaml`), nên portal ở cổng khác báo "Cannot reach the server" ngay khi đăng nhập (môi trường, không phải lỗi sản phẩm). Kết quả bảng trên là của stack trước khi tạo lại.

**2026-12-04 — stack build lại từ `main` (`364adf6b`, sau đó `core-api` `71f92e6a`), portal dev từ worktree trên Vite `:8060` có proxy cùng origin tới gateway `:9080` (cổng `:5173` của tiến trình khác, không đổi CORS gateway):** bước 21/28 chạy lại không sửa body (1 test, 39,8 s); bước 10 và 13 chạy thật (1 test, 6,9 phút). Mọi công tắc trả về trạng thái đầu (platform và TH Demo A "Lọc spam" bật, không còn yêu cầu chờ duyệt — test khẳng định trong `finally`).

**2026-12-04 (lượt cuối — bước 18, 23):** `core-api` build lại từ `main` `03d7c98a` (T071), portal dev từ worktree trên Vite `:8060` (proxy cùng origin tới `:9080`). Playwright `safety-team-live.spec.ts`: `step 18 (T071)` pass (5,6 s, chỉ đọc); `step 23: student club …` pass (1,1 phút, `EW_E2E_CLUB_WRITE=1`). Lượt trước của bước 23 hỏng ở test (khóa `Idempotency-Key` phải là UUIDv7, đọc body của `204`, hộp thoại còn mở khi dọn) — đã sửa test; một lượt dừng giữa chừng được dọn bằng `step 23 (cleanup)` (club lưu trữ, công tắc tắt, kiểm lại trong DB). Lỗi sản phẩm tìm thấy: T072 (trường chưa đặt giờ truy cập không lưu được công tắc club — `422 allowed_hours.windows`). Công tắc `student_club_creation` của DEMOA1 trước đó **vắng**, nay lưu `false` (cùng nghĩa "tắt"). Hai club tổng hợp `E2E F122 CLB …` còn ở trạng thái `archived` (chỉ xóa mềm, R21). Sự cố vận hành: `docker compose up core-api` lúc deploy tạo lại container `postgres` (volume giữ nguyên, dữ liệu còn, gián đoạn ~16 s, relay của worker tự hồi phục).

**T050 xong (2026-12-04):** bước 1–29 đã chạy trên stack thật và đạt. Còn ghi rõ: bước 3 không chạy "Ẩn tin" (case báo cáo nickname, không có tin nhắn); bước 13 rút ngắn thời hạn công tắc bằng `expires_at` của request (**mô phỏng** thời hạn, hết hạn thật); bước 25 là **mô phỏng** (route chặn gateway nội bộ). Ngoài phạm vi T050: `students[].display_name` chưa được điền (portal hiển thị mã học sinh).

**2026-12-10 — chạy lại toàn bộ E2E F122 trên stack build lại từ `main` (`90e9ddc0`)** (portal Vite `:5173` từ worktree, Node 20.19, một worker, storage state đăng nhập trong thư mục tạm ngoài repo, chỉ tài khoản nhân sự, không trace/video):

| Spec | Kết quả | Ghi chú |
|---|---|---|
| `chat-safety.spec.ts` (@F122, T003 — lần đầu trên stack thật) | 3/3 pass (lượt 2) | Lượt 1 0/3 do test: tab `Từ` khớp cả `Nhóm từ`; danh sách thông báo trường dùng trang 50 nên bị lọc chung với badge → locator `exact`, chờ request có `created_from` |
| `safety-team-live.spec.ts` (@F122-live) | 13/13 test chạy được pass (lượt 1: 9 pass, 8 fail; lượt 2 các test đã sửa: 7 pass, 1 skip, 10,0 phút) | Lỗi của test so với F144: người đề xuất/duyệt hiện bằng `IdLabel` (không còn `<code>`), trạng thái trống là template trang (không `.ant-empty`), màn công tắc giữ tab "Lịch sử" khi điều hướng lại cùng route, mục "Hàng đợi case" nằm trong nhóm menu thu gọn (kiểm `attached`). Bước 13: platform bật lại 3 s, banner trường mất 1 s sau `expires_at` (thời hạn rút ngắn — **mô phỏng**) |
| `a11y-visual.spec.ts` (@F122-mock, MOCK) | 11/11, 22 axe 0 vi phạm | Toast "Trình duyệt đang chặn cookie" chập chờn trong ảnh (mock không đặt cookie CSRF như gateway) → mock đặt cookie `__Host-ew_portal_csrf`; cập nhật 6 baseline (công tắc sáng/tối có dòng "Chưa chọn tenant…" mới; 2 màn 390 px sáng/tối bỏ toast) |

Skip có lý do (không giả lập): bước 3+4, F136 bước 13, 15+16 cần `EW_E2E_CHAT_CASE_ID`/`EW_E2E_NICKNAME_CASE_ID`/`EW_E2E_TERMS_TENANT` (case do học sinh báo cáo — phiên này không đăng nhập học sinh); bước 18–20 không còn thông báo trường chờ xác nhận (bước 5 không gửi lại khi case đã có thông báo); club bước 23 ghi/dọn cần `EW_E2E_CLUB_WRITE`/`EW_E2E_CLUB_CLEANUP`. **Sự cố lượt 1:** test bước 10–14 lỗi ở bước 12 rồi teardown đứng ở tab "Lịch sử" và bỏ chọn bộ lọc tenant thay vì chọn → "Lọc spam" của TH Demo A còn tắt (yêu cầu đã duyệt 2 giờ) khoảng 50 phút; đã bật lại bằng test mới `switches (cleanup)` (`EW_E2E_SWITCH_RESTORE=1`, từ chối yêu cầu E2E còn treo, bật lại mọi bước, kiểm lại trên màn) và `openSwitches` nay luôn về tab "Công tắc". Chờ tín hiệu thay cho `waitForTimeout` cố định (danh sách theo phản hồi API, banner theo `getTenantModerationStatus`, tạo club bằng `expect.poll`); giữ một chờ cố định có chú thích: chờ tới `expires_at` đã rút ngắn (bước 13).
