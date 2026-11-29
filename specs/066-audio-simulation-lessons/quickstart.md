# Quickstart: F066 — Bài nghe và mô phỏng: plugin `audio_lesson`, `simulation` + checker Go, template Godot

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F030, F031, F063, F065, F027, F058.
- Lệnh: `make up`, `make migrate`, `make seed`, `make up-app` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)); Godot chạy `res://scenes/bootstrap/bootstrap.tscn`; web `cd src/cms/frontend && pnpm install && pnpm gen:api && pnpm dev`.
- Tài khoản demo: `hs.an.3a` (học sinh `th-demo-a`), `hs.dung.7a` (tenant `pgd-demo`, thử cô lập), `cm.noidung` (content_admin), `cm.duyet` (content_reviewer), `ad.truong.a` (thử route người chơi).
- Dữ liệu: seed bài nghe Tiếng Anh 3 "My name is Mai" (4 câu: 2 `single_choice`, 1 `ordering`, 1 `fill_in_blank`, `max_plays = 2`, transcript) và mô phỏng `physics.lever` v1 (khối lượng 2 kg/1 kg, mục tiêu "cân bằng đòn bẩy", `max_runs = 5`), đã publish và gán cho `th-demo-a`.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `cm.noidung` lưu bài nghe có đoạn chồng nhau; publish bài nghe thiếu transcript | `422 ACTIVITY_CONFIG_INVALID` chỉ đúng trường | F066-AC-01 |
| 2 | `hs.an.3a` mở bài nghe trong Godot; xem payload (log debug) | Có URL Ogg, câu không đáp án, `plays_used = 0`; transcript ẩn | F066-AC-02, F066-AC-03 |
| 3 | Nghe hết 2 lượt, bấm phát lần 3 | Nút mờ "Em đã nghe đủ số lượt"; API `422 AUDIO_PLAY_LIMIT_REACHED`; vẫn trả lời được | F066-AC-04, F066-AC-18, F066-AC-19 |
| 4 | Câu nghe chép gõ "  da  nang " | Chấm đúng theo chuẩn hóa QUESTION_BANK §4 | F066-AC-05 |
| 5 | Thoát giữa bài, mở lại trên thiết bị khác | Tiếp tục đúng vị trí, `plays_used` giữ, câu đã trả lời giữ | F066-AC-07 |
| 6 | Nộp; gửi lại cùng key; gửi key khác | Hoàn thành; cùng kết quả; `409 ATTEMPT_ALREADY_SUBMITTED` | F066-AC-06 |
| 7 | Quét OpenAPI/AsyncAPI + network Godot; tạo activity `speaking` qua API | Không endpoint ghi âm, không xin micro; `422 ACTIVITY_TYPE_NOT_SUPPORTED` | F066-AC-08, F066-AC-20 |
| 8 | `cm.noidung` lưu mô phỏng có tham số ngoài khoảng / thêm trường `script` | `422 ACTIVITY_CONFIG_INVALID` | F066-AC-09 |
| 9 | `hs.an.3a` mở mô phỏng; xem payload | Có `template_code`, `seed`, `goals` chỉ `goal_id` + mô tả, không `check` | F066-AC-10, F066-AC-21 |
| 10 | Đặt vật cân bằng, bấm Thả | "Đạt mục tiêu!" sau khi server trả `verified`, `goals_met` đạt; learning event `simulation.goal_met`; outbox `simulation.run_verified` | F066-AC-11, F066-AC-22, F066-AC-23 |
| 11 | Postman gửi log không cân bằng + `client_outcome` "đạt" | `goal_met = false`; integrity signal `simulation_outcome_mismatch` | F066-AC-12 |
| 12 | Postman gửi log 501 hành động / `t_ms` giảm / seed khác | `422 SIMULATION_LOG_INVALID`; run `rejected`; Godot hiện "Thí nghiệm chưa ghi đúng" | F066-AC-13, F066-AC-23 |
| 13 | Chạy 5 run, gửi run thứ 6; gửi lại run 3 cùng key | `422 SIMULATION_RUN_LIMIT_REACHED`; run 3 trả kết quả cũ | F066-AC-14 |
| 14 | Template quan sát (`checker_available = false`, fixture test) | Run `not_verifiable`, không evidence từ mô phỏng | F066-AC-15 |
| 15 | Trả lời câu kết luận, nộp | Điểm = câu hỏi + mục tiêu theo run verified cuối; evidence LO | F066-AC-16 |
| 16 | `make test MOD=learning` (vector) và `make godot-test` (vector) | Cùng kết quả mọi vector; checker p95 trong mục tiêu | F066-AC-17, F066-AC-24 |
| 17 | Godot Web export, preset Thấp, mở mô phỏng | Bản giản lược, ≥ 30 FPS, nạp ≤ 3 s | F066-AC-24 |
| 18 | Godot bản cũ không có template | Màn "Cần cập nhật game", không crash | F066-AC-21 |
| 19 | `cm.noidung` soạn bài nghe qua Activity Builder | Chọn audio/transcript, đoạn, câu theo mốc, lượt nghe; lỗi hiển thị theo trường | F066-AC-25 |
| 20 | `cm.noidung` cấu hình mô phỏng; đăng nhập role không có `learning_content.activity.write` | Form từ `parameter_schema`, không ô script; role kia không có nút tạo, API `403` | F066-AC-26 |
| 21 | `hs.dung.7a` gọi attempt/run của `hs.an.3a`; `ad.truong.a` gọi route người chơi | `404`; `403 GAME_ACCESS_STUDENT_ONLY` | F066-AC-27 |
| 22 | Gửi `action` 65 ký tự, `args` 21 thuộc tính | `422 VALIDATION_FAILED` | F066-AC-28 |
| 23 | `sa.admin` tắt `menu.content_studio.simulations` cho `th-demo-a`; `cm.noidung` tạo activity mô phỏng | Menu "Mô phỏng" biến mất; ô chọn template mô phỏng báo "Tính năng đang tạm tắt" (`listSimulationTemplates` → `403 FEATURE_DISABLED`); editor audio vẫn dùng được | F066-AC-29 |

## 3. Lệnh test tự động

```bash
make gen-check MOD=learning
make test MOD=learning
make test-integration MOD=learning
make migrate-lint MOD=learning
make godot-test
cd src/cms/frontend && pnpm --filter portal test -- src/workspaces/content-studio/activities/editors
```

## 4. Bằng chứng cần nộp

- Kết quả test (số pass/fail), báo cáo vector chung Go + GdUnit4, `trace_id` kịch bản 3, 10, 12, số đo FPS/thời gian nạp kịch bản 17, ảnh màn hình bài nghe, mô phỏng và editor.

## 5. Bằng chứng

**2026-11-29 — stack compose (`http://localhost:9080/api/v1`), headless Godot 4.7.2, một lần đăng nhập `hs.binh.3a`** (`tests/integration/audio_simulation/test_audio_simulation_flow.gd`, T040: 1 case, **3 failure** — xem kịch bản 3; audio `01a2207c-9b15-7036-8e32-7a0385e07153`, mô phỏng `01a2207c-9bcb-73e2-a046-4b72b7f46d58`; mật khẩu chỉ qua env, không ghi log):

| # | Kết quả | Bằng chứng |
|---|---|---|
| 2 | ✅ phần API: start `201`, `plays_used = 0`, câu không đáp án; ⏳ transcript ẩn trên màn hình cần người xem | attempt `01a22084-4621-713e-baff-a243ae8d6b6f` |
| 3 | ❌ **lỗi server tìm thấy:** heartbeat `play_started` ở 0 s (chưa có đoạn đã nghe) → `500 INTERNAL` ×3 (trace `f14b14b5ef3252243ff0b0a2f8f74da9`, `3dc2404a6ee7911baab37da5deedccc1`, `10a7b56d7f1833a5ed814ac03dce8787`); PostgreSQL: `violates check constraint "video_progress_ranges_ck"` — `videolesson.Merge` trả slice nil → `watched_ranges = null`. Đã sửa trong code (`Merge` luôn trả mảng, test `TestEmptyRangesStayAnArray` FAIL trước → PASS); stack chưa dựng lại `core-api` nên chưa chạy lại | — |
| 6 | ✅ submit `200`; cùng key → `200` cùng trạng thái; key khác → `409 ATTEMPT_ALREADY_SUBMITTED` | trace `2756c2c9849a5792dcd91dd011f782a8`, `20ff4334a44ee791bacfe8b97f8ac069` |
| 9 | ✅ payload có `template_code`, `seed`, `goals` không có `check` | attempt `01a22084-46e9-7cd5-8e41-95dacc8e2446` |
| 10 | ✅ phần API: run cân bằng `200`, `goal_met = true`, learning event `simulation.goal_met`; ⏳ "Đạt mục tiêu!" trên màn hình cần người xem | trace `0a2a2f1c2bd959a61cdb9d36d24b28d0` |
| 15 | ✅ trả lời câu kết luận, submit `200` (điểm 1/2), `activity.completed` | trace `57e74f768ef703deeae94fc2d579e2da` |
| — | Câu trả lời liền nhau < 1 s → `429 RATE_LIMITED` (`answer_rate` tối thiểu 1 s/câu): lỗi của test, đã sửa (`_pace()` 1,1 s giữa hai câu) | trace `77470c2bcb2d8bf37928ca900dc53e06` |
| 4, 5, 11–14, 22 | ⏳ không chạy trong phiên này (giới hạn 2 lần đăng nhập học sinh); đã có bằng chứng ở integration testcontainers của module learning | — |
| 1, 7, 8, 19, 20, 23 | ⏳ cần nhân sự CMS/portal (T052 Playwright đã pass kịch bản 23) | — |
| 16 | ✅ vector checker Go + Godot (test tự động hiện có) | — |
| 17, 18 | ⏳ cần Web export + thiết bị (T048) | — |
| 21 | ⏳ cần `hs.dung.7a`/`ad.truong.a` — `404`/`403` có bằng chứng ở integration testcontainers | — |

**2026-11-29 (chạy lại) — `core-api`/`realtime`/`worker` + `migrate` dựng lại từ `main` `a0c77deb`, cùng stack và cùng hai activity, một lần đăng nhập `hs.binh.3a`** (T040: **1/1 PASSED, 0 lỗi, 0 failure, 5,8 s**; mật khẩu chỉ qua env, không ghi log):

| # | Kết quả | Bằng chứng |
|---|---|---|
| 2 | ✅ phần API: start `201`, `plays_used = 0` | attempt `01a225c0-877d-77ae-b6e8-5d78d57eec95`, trace `7085ecca5b2abd22e5061bdef50552d8` |
| 3 | ✅ **đã đóng lỗi `500`:** `play_started` lượt 1, 2 → `200`; lượt 3 → `422 AUDIO_PLAY_LIMIT_REACHED`; vẫn trả lời được (2 câu `200`). DB: `plays_used = 2`, `watched_ranges = []` | trace `d0eb2d275069b8bddf23146f5e8caf87`, `0b690d68bc07137877f332052c4998d2`, `bd01ecfb008b4712553e4537ee2328e8` |
| 6 | ✅ submit `200`; cùng key `200` cùng trạng thái; key khác `409 ATTEMPT_ALREADY_SUBMITTED` | trace `2d2ef71373061e9775783d8eb0dcc63f`, `c571c21e6d76e443300ddb0f8aa42415`, `310521727107158c12da37e2d7fbd4ef` |
| 9, 10 | ✅ phần API: start mô phỏng `201`; run 1 `verified`, goal `balance` met; learning event `simulation.goal_met` 1, outbox `simulation.run_verified` 1 | attempt `01a225c0-932f-7826-8a48-aced74d19c2a`, trace `a670013b5720c651a7f0301e45f02714` |
| 15 | ✅ câu kết luận `200`, submit `200`, `activity.completed` 1 | trace `73cbd02f4d2643c54d7484dacbfaedfc` |
| — | Learning events của hai activity: `activity.started` 2, `question.answered` 3, `activity.submitted` 2, `activity.graded` 2; 0 event outbox chưa publish; log `core-api` 0 dòng ERROR; kết thúc phiên `204`, `gameLogout` `204` | trace đăng nhập `c4187d3e17c0f2baaf1414bcc065c3dc` |

Còn lại cho Done: các kịch bản ⏳ ở trên (T051), T048 (AC-15 có `TestSimulationNotVerifiable` từ 2026-11-29).
