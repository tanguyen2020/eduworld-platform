# Quickstart: F064 — Exam Zone: thi có giờ theo server, tự nộp, resume, thông báo bài mới

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F042, F063 (và F041, F062).
- Lệnh: `make up`, `make migrate`, `make seed`, `make up-app` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md) §6); Godot `-- --env=local`; toxiproxy giữa client và APISIX cho bước mất mạng.
- Tài khoản demo (mật khẩu `Demo@12345`): `qlcm.truong.a` (tạo đề), `ad.truong.a`, `hs.an.3a`, `hs.binh.3a`, `hs.chi.3b`, `hs.dung.7a`.
- Dữ liệu: `qlcm.truong.a` tạo đề "Phép nhân" 15 phút từ blueprint, giao cho 3A (`result_release = after_close`); một đề practice `immediate` cho 3A.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `hs.an.3a` ở Hub; `qlcm.truong.a` giao đề; học sinh đóng một panel → quay lại Hub | Toast bài mới + badge 🔔; chạm mở tab "Nhà trường giao" | F064-AC-20, F064-AC-22 |
| 2 | Mở đề "Phép nhân" | Màn quy chế đủ thông tin | F064-AC-01 |
| 3 | Bắt đầu, trả lời vài câu, đổi đáp án | Đồng hồ khớp server ± 1 s; không đúng/sai; mỗi lần đổi gọi `saveExamAnswer` | F064-AC-02, F064-AC-03, F064-AC-05 |
| 4 | Đánh dấu câu 4, bấm Nộp ở `hs.binh.3a` | Hộp xác nhận liệt kê câu chưa làm/đánh dấu; nộp thành công | F064-AC-07 |
| 5 | `hs.chi.3b` mở đề của 3A | `EXAM_NOT_ASSIGNED`, runner không mở | F064-AC-09 |
| 6 | `hs.an.3a`: cắt mạng 2 phút, trả lời 3 câu, nối mạng | Banner; đồng hồ vẫn chạy; 3 câu đồng bộ | F064-AC-14 |
| 7 | Tắt game, mở lại sau 3 phút, vào lại đề | Làm tiếp đúng câu, thời gian còn lại đúng | F064-AC-15 |
| 8 | Để hết giờ không nộp | Khóa nhập, "bài đã được nộp tự động"; server `submit_reason = auto_timeout` | F064-AC-12 |
| 9 | Xem kết quả trước khi đề đóng | `ui.exam.results_pending` | F064-AC-17 |
| 10 | Đề practice `immediate`: nộp → xem kết quả → "Luyện LO này" | Kết quả theo LO, câu sai; mở activity player | F064-AC-18, F064-AC-19 |
| 11 | `hs.dung.7a` gọi `getExamResult` với attempt của 3A | 404, không hiển thị | F064-AC-10 |

## 3. Lệnh test tự động

```bash
make godot-test
godot --headless --path src/game -s addons/gdUnit4/bin/GdUnitCmdTool.gd -a res://tests/integration/exam
```

## 4. Bằng chứng cần nộp

- Kết quả GdUnit4 (pass/fail), video kịch bản 6–8, log đo lệch đồng hồ, trace_id của start/save/submit, ảnh màn kết quả ở `g1_3` và `g6_7`.

## 5. Bằng chứng chạy trên backend thật (2026-12-06)

Stack compose local (`core-api`/`worker` build `da5fef14`, gateway `http://localhost:9080/api/v1`), Godot 4.7.2 headless, `EDUWORLD_IT_CLIENT_VERSION=0.1.0`, phiên lưu ngoài repo (`EDUWORLD_IT_SESSION_DIR`, đã xóa sau khi chạy). Dữ liệu: seed DEV mới của `make seed-content` (chạy 2026-12-06 01:29 UTC: `published_now=2` blueprint, `created_now=2` bài giao) — "[DEV] Đề Phép nhân (15 phút)" (`graded`, `after_close`, 5 câu, 900 s) và "[DEV] Đề luyện bảng nhân (xem kết quả ngay)" (`practice`, `immediate`, 4 câu, 600 s), khối 3 DEMOA1 trừ `hs.chi.3b`, 5 lượt; nhân sự giao bài là `qlcm.truong.a` trong kịch bản gốc, ở đây seed dùng `ad.truong.a` (cùng quyền giao bài).

Lệnh: `-a res://tests/integration/exam/test_exam_flow.gd` (T011) → **1/1 PASSED**; `-a res://tests/integration/exam/test_exam_time_up_live.gd` (#8) → **1/1 PASSED**; `-a res://tests/integration/exam/test_assignment_notice.gd` (T026) → lần đầu **FAILED** ở bước thông báo (xem #1), sau khi build lại `worker` **1/1 PASSED**.

| # | Kết quả | Bằng chứng (trace_id) |
|---|---|---|
| 1 | ⛔ **chặn bởi lỗi backend, đã sửa, chờ build lại `worker`:** Hub + realtime `ONLINE`, toast gộp đầu phiên đúng, `ad.truong.a` tạo/publish/hủy bài giao cho `hs.an.3a` đều 200/201, nhưng không có thông báo `assignment_new` (30 s) — `chat.notify_assignment` dead-letter `assignment.published` v2 (`unsupported schema_version 2`), kể cả 2 bài đề của seed lúc 01:29; sửa ở module chat (`NotifierRoute.MaxSchema`) | `f6084a0a9716d3e93d7199adfe120126` (create), `5f88243893c4db1b9695d5fe091a6201` (publish), `e755b6bbd60956d2f789f1a87d7ac8d8` (cancel) |
| 1 | ✅ 2026-12-06 02:31 UTC, `worker` build lại tại 31eeafcd: `hs.an.3a` ở Hub nhận toast `assignment_new` (`assignment.new`, action `open_assignment`) sau khi `ad.truong.a` publish; rồi hủy bài giao — `test_assignment_notice.gd` **1/1 PASSED**; chạm mở tab bằng tay ⏳ | `3ab868a91e06710eb33abe30176aa2a3` (create), `7da34a62d0e8d23bb3b0cc8bcdf3f30f` (publish), `f4bcde712f92390d7f440d212546c01d` (cancel) |
| 2 | ✅ `getExamSession` → màn quy chế (số câu, thời gian, điều hướng, công bố kết quả, "thời gian vẫn chạy khi mất mạng") — hình: `screenshots/exam_rules-*` | `d76035a985635ba81607f60cf47e7dc8` |
| 3 | ✅ phần API: `startExamAttempt` 201 (`deadline_at` server, còn 895 s sau khi trả lời 5 câu), mỗi câu một `saveExamAnswer` 204, không có đúng/sai trong phản hồi; đo lệch đồng hồ ± 1 s và đổi đáp án bằng tay ⏳ | `fc04dd7191db09774ab951f40d23e76f` (start), `174df58490d17c1c290bb9d095d77e3b`…`956fac9e92992c383a33b31b04e25a37` (save 1–5; vài lượt `429 RATE_LIMITED` khi test lưu liên tiếp, ApiClient tự thử lại) |
| 4 | ✅ nộp bài (`hs.an.3a`) → 200; hộp xác nhận liệt kê câu chưa làm/đánh dấu: hình `screenshots/exam_confirm-*` + scene test; lượt `hs.binh.3a` ⏳ | `3d44716034bf0fe6eb296816ce779648` |
| 5 | ✅ `hs.chi.3b` → `403 EXAM_NOT_ASSIGNED`, không có attempt | `252e926d7468d080b68a96ed6eeba109` |
| 6 | ⏳ cắt mạng 2 phút — T019 (toxiproxy) chưa làm trong lượt này; phủ bằng `test_exam_offline.gd` | — |
| 7 | ⏳ tắt game 3 phút rồi vào lại — chạy tay; resume phủ bằng `test_exam_resume.gd` | — |
| 8 | ✅ tự động với phiên thi 1 phút (`test_exam_time_up_live.gd`, 1/1 PASSED): `ad.truong.a` tạo `createExamSession` (`duration_seconds = 60`, chỉ `hs.an.3a`, 1 lượt, kết quả `immediate`) trên blueprint DEV; học sinh bắt đầu, trả lời 1 câu, để hết giờ → client khóa nhập đúng `deadline_at` và tự nộp (`submitted`, không mã lỗi); sau hạn + grace kết quả đọc được, bắt đầu lại → `403 EXAM_MAX_ATTEMPTS`. `submit_reason = auto_timeout` chỉ có trong audit (không có API cho học sinh) — chưa kiểm | `39655fd78c70ba196068566980498d2e` (create session), `ff09b9b9d238a04bf3da99ba35d3bcd7` (restart 403) |
| 9 | ✅ xem kết quả đề `after_close` trước khi đóng → `403 EXAM_RESULTS_NOT_RELEASED` → `ui.exam.results_pending` (hình `screenshots/exam_results_pending-*`) | `5c604de912b1d25dd980ae4396c01405` |
| 10 | ✅ đề luyện `immediate`: nộp → lần đọc đầu `EXAM_RESULTS_NOT_RELEASED` (worker đang chấm), lần sau 200: điểm 2,5, 1 phần, 1 mục tiêu; nút "Luyện LO này" mở activity player — scene test `test_exam_result.gd`, bằng tay ⏳ | `339029a6320e0fe2d0638093357a4814` (start), `33a69e616616e21a0be2d4e29dc5a543` (submit), `5e1fa1486666435c60f6e2569d6d9d8b` (result 200) |
| 11 | ✅ `hs.dung.7a` (`pgd-demo`): `getExamSession` → `404 NOT_FOUND`, `getExamResult` attempt của `hs.an.3a` → `404 NOT_FOUND` | `65dc489e15e5bcbf6048cd64d706d8c5`, `e6a560080c96726b931bcb9142871ea7` |

Ảnh (T029, renderer `gl_compatibility`, 1280×720, vi/en/xx-PS × `g1_3`/`g6_7`): `screenshots/`. Lượt xem ảnh đầu lộ 2 lỗi giao diện đã sửa test-first: icon dấu tích/lá cờ màu chính trên nút màu chính (không thấy) và đồng hồ cát lớp 1–3 chỉ là một vạch mảnh, icon trống.

Còn chờ: phần chạm tay của #1, #6 (T019 toxiproxy), #7, phần bấm tay của #3, #4, #10; T028 (DEV-AND-MID1).
