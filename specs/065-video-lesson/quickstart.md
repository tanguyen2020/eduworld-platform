# Quickstart: F065 — Bài học video: plugin `video_lesson` và renderer Godot

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F030, F027, F031, F063.
- Lệnh: `make up`, `make migrate`, `make seed`, `make up-app EXCEPT=core-api`, `make gen MOD=learning`, `make run-core-api`, `make run-worker PROFILE=events` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md) §6); Godot `-- --env=local`.
- Tài khoản demo (mật khẩu `Demo@12345`): `hs.an.3a`, `hs.binh.3a` (th-demo-a), `hs.dung.7a` (pgd-demo), `qlcm.truong.a`, `ad.truong.a`.
- Dữ liệu: video mẫu 7:30 đã transcode Theora 480p/720p (F027), phụ đề vi/en, câu chèn bắt buộc tại 01:30, chương 3; một bản có 2 nhánh; `ad.truong.a` giao activity cho 3A.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | Lưu activity với `at_ms` > `duration_ms` qua `updateCmsActivityDraft` | `422 ACTIVITY_CONFIG_INVALID` | F065-AC-01 |
| 2 | Start khi video đang transcode | `422 VIDEO_NOT_READY`; Godot hiện `ui.video.not_ready` | F065-AC-04, F065-AC-22 |
| 3 | `hs.an.3a` start trong Godot | Payload có biến thể, phụ đề, cue không đáp án; video 720p (PC Trung bình) | F065-AC-02, F065-AC-03, F065-AC-15 |
| 4 | Bật phụ đề vi → en → tắt | Phụ đề đúng thời điểm, theo Theme | F065-AC-16 |
| 5 | Kéo thanh tua tới cuối | Không qua được mép đã xem, toast | F065-AC-17 |
| 6 | Gửi heartbeat giả nhảy tới cuối (Postman) | Phần vượt bị cắt, integrity signal; position vượt mép → `422 VIDEO_SEEK_NOT_ALLOWED` | F065-AC-05, F065-AC-06 |
| 7 | Xem tới 01:30 | Video dừng, câu hỏi hiện, không bỏ qua; trả lời → chấm server, phát tiếp | F065-AC-18, F065-AC-08 |
| 8 | Thoát ở 03:12, mở lại | "Xem tiếp từ 03:12?" → tiếp tục | F065-AC-12, F065-AC-20 |
| 9 | Submit khi chưa trả lời cue bắt buộc (API) | `422 CUE_ANSWER_REQUIRED` | F065-AC-10 |
| 10 | Xem hết + trả lời cue → hết video | Submit; màn "Hoàn thành!"; `activity.completed`; `video.progressed` 4 lần | F065-AC-21, F065-AC-10, F065-AC-07 |
| 11 | Submit lại cùng key / khác key | Cùng kết quả / `409 ATTEMPT_ALREADY_SUBMITTED` | F065-AC-11 |
| 12 | `hs.dung.7a` gọi progress cho attempt của `hs.an.3a` | `404` | F065-AC-13 |
| 13 | Video nhánh: chọn "vào nước" | Phát đoạn đúng; `video_branch_choices` có 1 dòng; hoàn thành ở `is_ending` | F065-AC-24, F065-AC-25 |

## 3. Lệnh test tự động

```bash
make gen-check MOD=learning
make lint MOD=learning
make test MOD=learning
make test-integration MOD=learning
make migrate-lint MOD=learning
make godot-test
```

## 4. Bằng chứng cần nộp

- Kết quả test Go + GdUnit4 (pass/fail), output `atlas migrate lint`, trace_id kịch bản 3, 7, 10, ảnh phụ đề vi/en trong Godot, đo FPS 720p trên DEV-AND-MID1.

## 5. Bằng chứng

**2026-11-29 — stack compose (`http://localhost:9080/api/v1`), headless Godot 4.7.2, một lần đăng nhập `hs.binh.3a`** (`tests/integration/video/test_video_flow.gd`, T030: 1/1 PASSED, 3 phút 25 s; activity `01a2207c-9a2f-7093-80ca-03d73caf2300` "[DEV] Video bảng nhân (3:20)"; mật khẩu chỉ qua env, không ghi log):

| # | Kết quả | Bằng chứng |
|---|---|---|
| 3 | ✅ phần API: start `201`, payload có biến thể + phụ đề + cue không đáp án; ⏳ chọn 720p trên PC Trung bình và hình ảnh cần người xem | start `201`; attempt `01a22084-450c-72a9-a2b0-85aa1299e1d9` |
| 6 | ✅ vị trí vượt mép đã xem → `422 VIDEO_SEEK_NOT_ALLOWED`, tiến độ không đổi; heartbeat thời gian thực 21 × `200` | trace `1893b75512b401d1a16cc6e075ca00e6` |
| 7 | ✅ phần API: `cue_answer` chấm server `200`, learning event `video.cue_answered` + `question.answered`; ⏳ video dừng/hiện câu trên màn hình cần người xem | trace `671d1f6854bd27f7af9e006fa35fddd1` |
| 8 | ✅ phần API: start lại trả cùng attempt `in_progress` với `resume_position_ms` đã lưu (F065-AC-12); ⏳ hộp "Xem tiếp từ…" cần người xem | — |
| 9 | ✅ nộp khi chưa trả lời cue bắt buộc → `422 CUE_ANSWER_REQUIRED` | trace `433ce97fb9942ffeacd1e0e02306f546` |
| 10 | ✅ phần API: submit `200` (điểm 1/1), learning event `activity.completed` 1, `video.progressed` **4** (25/50/75/100 %); ⏳ màn "Hoàn thành!" cần người xem | trace `cbc54e8ab4971584f2c9d4214f76daf5` |
| 11 | ✅ cùng key → `200` cùng trạng thái; key khác → `409 ATTEMPT_ALREADY_SUBMITTED` | trace `f2e10c439db08d251ed6081c481f9636` |
| 1, 2 | ⏳ không chạy: cần nhân sự CMS sửa draft / một video đang transcode — đã có bằng chứng ở integration testcontainers của module learning | — |
| 4, 5 | ⏳ cần người (phụ đề vi/en đúng thời điểm, thanh tua + toast) — logic đã có test scene `tests/{unit,scene}/video` | — |
| 12 | ⏳ không chạy: cần đăng nhập `hs.dung.7a` (phiên này chỉ được dùng `hs.binh.3a`) — `404` có bằng chứng ở integration testcontainers | — |
| 13 | ⏳ seed không có video 2 nhánh (LOCAL_DEVELOPMENT §5.2) | — |

Còn lại cho Done: kịch bản 1, 2, 4, 5, 12, 13 và phần hình ảnh của 3, 7, 8, 10 (người xem trên PC/thiết bị), đo 720p@30 trên DEV-AND-MID1 (T038), Postman (T039).

**2026-12-04 — T041 phần API/gateway/CMS, stack compose (`http://localhost:9080/api/v1`, gateway nội bộ `:9180`), không Godot** (Godot do agent khác giữ). Seed mở rộng bằng `make seed-media` (dữ liệu **tổng hợp** [DEV], R17): video rẽ nhánh "[DEV] Video rẽ nhánh (3:20)" `01a23eaf-5b00-7ee8-9c09-05bed1f2a3bf` (điểm rẽ `bo-song` ở 00:10, hai đoạn kết `vao-nuoc`/`len-bo` dùng lại clip tổng hợp). Mỗi tài khoản đăng nhập **một lần** qua `/auth/{game,portal}/login` (mật khẩu chỉ qua env, không ghi log), token gia hạn bằng refresh: `hs.binh.3a` (thay `hs.an.3a` đang được agent khác dùng, cùng tenant/khối), `hs.dung.7a`, `cm.noidung`, `cm.duyet`, `sa.admin`, `ad.truong.a`, `qlcm.truong.a` (seed).

| # | Kết quả | Bằng chứng |
|---|---|---|
| 1 | ✅ `updateCmsActivityDraft` với `at_ms` 250000 > `duration_ms` 200000 → `422 ACTIVITY_CONFIG_INVALID`, `/config/content/embedded_questions/0/at_ms` "must be before the end of the video"; cùng body `at_ms` 90000 → `200` (draft platform `[DEV] QA F065 quickstart video`, `cm.noidung`) | trace `3bbac845f6788cef2c111516a0332366` |
| 2 | ✅ phần API: video platform "[DEV] Video bảng nhân" đã publish được gán cho `th-demo-a` **không kèm media** (tenant không có biến thể Theora đọc được) → `hs.binh.3a` start `422 VIDEO_NOT_READY`, 0 attempt; gỡ gán ngay sau (`204`). Trạng thái "đang transcode" đúng nghĩa không dựng được trên stack: publish bị chặn `MEDIA_NOT_READY` và không có API transcode lại — đường này có ở integration testcontainers. ⏳ `ui.video.not_ready` — chờ Godot | trace `857b5661e9cbe18eb3911ffb692d46b6` |
| 6, 9, 11 | ✅ lại qua collection Postman T039 với token học sinh thật: start `201`, heartbeat `200`, resume `200`, submit/replay/409. **Lỗi tìm thấy (collection):** script start lấy `options[].option_id` trong khi `QuestionRender` dùng `options[].id` → câu chèn gửi `option_id` rỗng → `422`, nộp `422 CUE_ANSWER_REQUIRED` (7 assertion fail). Đã sửa `generate.mjs` (`opts[0].id`), sinh lại, `--check` khớp; gọi tay cùng body với `id` → `200`. Chạy lại collection sau sửa: ⏳ stack dừng lúc 09:00 (engine khởi động lại), lên lại sau 00:00 trong giờ giới nghiêm 21:30–06:30 (học sinh không đăng nhập được) — chạy lại sau 06:30 | lượt đỏ: attempt `01a23ebf-d68d-7c77-ba2f-6927a3b6ec40` |
| 12 | ✅ `hs.dung.7a` (`pgd-demo`) gọi GET, progress, responses, submit, simulation-runs trên attempt video/nghe/mô phỏng của `hs.binh.3a` → 15/15 `404 ATTEMPT_NOT_FOUND`; token nhân sự `ad.truong.a` trên route người chơi → `403 GAME_ACCESS_STUDENT_ONLY` (F065-AC-13) | trace `44203e174ef68c0209eb6bbd2830d9c5`, `fb3a29093c5641070edac3cc722f7483`, `68c8ce6df84ad42fbedd98c82e9657cd` |
| 13 | ✅ phần API: payload có `branches` (không `target_segment_id`) + `segments` `is_ending`; heartbeat thời gian thực tới 10 s; `branch_choice` `vao-nuoc` → `200 next_segment_id = vao-nuoc`; cùng key → `Idempotent-Replayed: true`; lựa chọn khác → `409 CONFLICT`; `video_branch_choices` 1 dòng; submit `200 graded`, `reached_ending = true` (xem 5 %), `activity.completed` 1. ⏳ video dừng + hiện lựa chọn — chờ Godot | attempt `01a23eb0-8c2b-72ae-9f4d-f90e54bbd333`, trace `a3b43be7d62d52ebe01edf6a4201081f` |
| 3, 4, 5, 7, 8, 10 (phần hình) | ⏳ chờ Godot (lệnh dưới) | — |
| 6, 9, 11 (Postman, chạy lại 2026-12-05) | ✅ `core-api` `be510a68`, `hs.trung.a1` (một lần đăng nhập; `hs.binh.3a` đang được agent Godot dùng), env theo template (`cue_option_id` rỗng), `--delay-request 1500`: **7/7 request, 15/15 assertion pass** (start `201`, heartbeat `200`, resume `200`, câu chèn `200` `is_correct` boolean, submit `200`, cùng key `Idempotent-Replayed: true`, key mới `409 ATTEMPT_ALREADY_SUBMITTED`). Lượt chạy đầu sáng nay vẫn đỏ 7 assertion: **lỗi thứ hai của collection** — biến môi trường `cue_option_id` (rỗng trong template) che biến collection cùng tên mà script start đặt (Postman ưu tiên environment hơn collection), nên `option_id` luôn rỗng. Sửa `generate.mjs`: body đọc biến collection `cue_answer_option` = giá trị env nếu điền, nếu không là option đầu của câu chèn; sinh lại, `--check` khớp; lượt chạy lại xanh | attempt `01a243a4-3c46-76ba-97ff-6d7eefd88c40`; lượt đỏ `01a24399-7b26-7cd0-928f-3970ca5c6646` (attempt của phiên `hs.binh.3a` khác, không bị nộp) |

Lệnh Godot khi được dùng tiến trình Godot (một lần đăng nhập `hs.binh.3a`, ngoài giờ giới nghiêm):

```bash
EDUWORLD_IT_API_BASE_URL=http://localhost:9080/api/v1 EDUWORLD_IT_STUDENT_PASSWORD=$EW_SEED_PASSWORD EDUWORLD_IT_CLIENT_VERSION=0.1.0 \
  EDUWORLD_IT_VIDEO_ACTIVITY_ID=01a2207c-9a2f-7093-80ca-03d73caf2300 \
  "$GODOT" --headless --path src/game -s res://addons/gdUnit4/bin/GdUnitCmdTool.gd --ignoreHeadlessMode -c -a res://tests/integration/video/test_video_flow.gd -rd res://reports
```

Kịch bản 4, 5 (phụ đề vi/en, thanh tua + toast), hình của 3/7/8/10/13 và đo 720p@30 trên DEV-AND-MID1 (T038) cần người xem/thiết bị.

**2026-12-05 — phần Godot (T041), stack compose (`http://localhost:9080/api/v1`), `hs.binh.3a`** (2 lần đăng nhập mật khẩu cả ngày, còn lại resume phiên lưu ngoài repo — `EDUWORLD_IT_SESSION_DIR`). Suite mới `src/game/tests/integration/media/test_media_live_screens.gd` (TEST-ONLY, cần renderer): ActivityHost + renderer thật trên ServiceLocator thật (start, file Theora thật từ signed URL, heartbeat, server chấm), lưu PNG 1280×720 cho người duyệt (ngoài repo). Chạy cuối (`core-api` `be510a68`): `test_video_lesson_screens` + `test_branch_video_screens` 2/2 PASSED; `test_video_flow.gd` (headless, lệnh trên) 1/1 PASSED (3 phút 24 s).

| # | Kết quả | Bằng chứng |
|---|---|---|
| 3 | ✅ video thật phát, thanh có dấu "?" ở 01:30, "Phụ đề · VI"; phụ đề hiện trong khung (đoạn nhánh: "[DEV] Phụ đề mẫu — video tự sinh, không có lời.") | `f065-03-video_playing_caption`, `f065-13-branch_segment_playing` |
| 5 | ✅ tua quá phần đã xem → đứng lại + toast "Em xem tới đây rồi mới tua tiếp được nhé!" và dòng "Em xem hết phần này trước nhé." | `f065-05-seek_locked_toast` |
| 8 | ✅ thoát như học sinh ("Thoát" → tạm dừng, heartbeat cuối) ở 12 050 ms → mở lại hỏi "Xem tiếp từ 00:12?", `resume_position_ms` 12 050 (trước đó test đóng thẳng host không gửi heartbeat cuối → hỏi 00:07: lỗi của test, đã sửa) | `f065-08-resume_prompt` |
| 7 | ✅ video dừng ở câu 01:30, chọn đáp án → server chấm "Đúng rồi! Em giỏi quá!" + giải thích | `f065-07-cue_open`, `f065-07-cue_feedback` |
| 10 | ✅ hết video → nộp `200` → "Hoàn thành! · Đúng 1/1 câu" | attempt `01a24392-906a-7d30-a70d-c0a919fb9bc0`, trace `743448fa7c10ca398b46f2b5d8d46161`, `f065-10-finished` |
| 13 | ✅ dừng ở 00:10 "Bạn nhỏ nên đi đường nào?" (Vào nước / Lên bờ) → chọn → đoạn `vao-nuoc` **phát ngay** (sau bản sửa) | attempt `01a24398-5798-753d-86ef-d3f572413952`, trace `cb891e8003d256d9d4978a45b92b5513`, `f065-13-branch_prompt`, `f065-13-branch_segment_playing`; attempt cũ đã chọn nhánh resume vào đúng đoạn rồi nộp `200` (`01a2437a-…`, trace `f8246cf402d94a968b96f99bb220aa9c`, `f065-13-branch_segment_resumed`) |

**Lỗi tìm thấy và đã sửa (client, đỏ → xanh):** (a) sau khi chọn nhánh, đoạn mới đứng ở 00:00 sau nút "Phát" — `VideoPlayback.play()` không bỏ `paused` khi nạp stream mới lúc đang dừng ở lời nhắc; `tests/scene/learning/test_video_playback_real.gd` (VideoStreamPlayer thật, clip Theora tổng hợp 4 s do Movie Maker của Godot sinh) 1/3 → 3/3; (b) heartbeat cuối khi hết video chạy song song với `:submit` → server trả `409 ATTEMPT_ALREADY_SUBMITTED` cho attempt còn `in_progress` (trace `c9708d672d87c4bc874fe2eaed4ad201`) và player hiện "Bài đã nộp! Kết quả sẽ có khi nhà trường công bố." — `LearningService.submit` chờ heartbeat đang bay, `409` mà attempt còn mở thì nộp lại một lần với key mới; `test_learning_service.gd` 10/12 → 12/12. **Còn mở (server, module learning):** `attempt_commands.go` ánh xạ `VersionMismatch` của `UpdateAttempt` thành `ATTEMPT_ALREADY_SUBMITTED` dù attempt chưa nộp — cần đọc lại trạng thái (báo coordinator).

Còn lại cho Done: kịch bản 4 (seed chỉ có phụ đề `vi`), đo 720p@30 trên DEV-AND-MID1 (T038).

**2026-12-06 — kịch bản 2 và 4 (T041), quyết định:** cả hai vẫn ⏳, không giả lập trên stack dùng chung.
- **Kịch bản 2** (`ui.video.not_ready` trong Godot): cần một activity video mà `start` trả `422 VIDEO_NOT_READY`; trên stack chỉ dựng được bằng cách System Admin gán video platform cho tenant **không kèm media** (như lượt 2026-12-04), mà `sa.admin` đang được agent khác dùng hôm nay; nhân sự tenant không publish được video thiếu media (`MEDIA_NOT_READY`). Phía client: `tests/scene/video/test_video_resume_errors.gd::test_video_not_ready_shows_its_message` pass (lượt `tests/scene/video` + `tests/unit/video` 33/33, 2026-12-06); phía server: phần API ✅ 2026-12-04.
- **Kịch bản 2 — ✅ lượt 3 (2026-12-06 04:23–04:30 UTC, stack `bd992c90`, client Godot thật `tools/live_world.gd`, `hs.an.3a`):** `sa.admin` gán activity video platform `01a2206b-f0e4-7f20-8502-d0b7d81b04c9` cho `th-demo-a` **không kèm** media `01a22064-822c-7c6b-b5b4-92a45ca42908` (`POST /admin/tenant-assignments` qua gateway nội bộ `:9180`, `200`, req `5591de33-c17d-4edd-bab7-f4a12768e65a`) → Godot mở activity: `start` `422 VIDEO_NOT_READY` (trace `637d9842e486b6ac245424c91a37d95b`), 0 attempt, màn "Video đang được chuẩn bị, em quay lại sau nhé." với Quay lại / Chi tiết / Thử lại; gỡ gán ngay sau (`204`, req `da2d6e95-08cc-4ae5-9f8c-2549ea272172`). Ảnh trong phiên (không commit — dữ liệu thật của stack).
- **Kịch bản 4** (phụ đề vi → en → tắt): seed chỉ có phụ đề `vi`; thêm `en` cần tải VTT qua CMS + duyệt + publish version mới của nội dung seed dùng chung — để cho lượt seed media kế tiếp (`make seed-media` thêm phụ đề `en`). Logic chọn/tắt phụ đề và parser VTT có test pass (`test_media_player_ux.gd`, `test_video_player_quality.gd`, `test_vtt_parser.gd` trong lượt 33/33).
