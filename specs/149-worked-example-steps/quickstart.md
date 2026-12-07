# Quickstart: F149 — Ví dụ mẫu giải từng bước tới tay học sinh: `getLesson` trả khối `worked_example` an toàn hiển thị và overlay Godot từng bước

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc: F024, F027, F030, F031 Done; F063 (nút + overlay) đã merge.
- Worktree riêng; `npm ci --prefix scripts` (không junction `node_modules`); Go: `GOCACHE` riêng trên D:, `GOMAXPROCS=6`, `go clean -cache` sau khi chạy; integration qua `bash /d/game/tc-lock.sh run <owner> -- …` (một tiến trình testcontainers trên máy).
- Stack local theo [LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md) (`core-api`, `worker` build từ nhánh), seed: `make seed-content` (gồm `seed/content/player_g3.dev.json`) — seed hội tụ: chạy lại tạo version lesson mới cho "worked-mul7".
- Tài khoản demo: học sinh `hs.an.3a` (khối 3, `th-demo-a`), `hs.dung.7a` (khối 7); nhân sự `cm.noidung` (để kiểm từ chối). Godot 4.7.2, `--import` hai lần ở worktree mới.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | Đếm câu hỏi có `worked_example_ref` trỏ learning material (SQL chỉ đọc trên `eduworld_learning`, có `deleted_at IS NULL`) | Ghi số vào §4; > 0 thì nhắc Câu hỏi mở F149-1 | — |
| 2 | `hs.an.3a` gọi `GET /api/v1/learning/lessons/{worked-mul7}` | `200`; `worked_examples[0].id = we_mul7_add`, đề bài + 3 bước đúng thứ tự; bước có công thức là `{type: math, math_ref, speech_text}`; không `latex`, `answer_key`, `objective_ids` trong khối | F149-AC-01, AC-02, AC-04 |
| 3 | Học sinh tenant B, `cm.noidung` gọi cùng URL | Tenant B `404`; nhân sự bị từ chối như hiện nay | F149-AC-04 |
| 4 | Làm quiz `formula-quiz`, chọn 54 ở câu 1 | `feedback.worked_example_ref` = id lesson, `worked_example_block_id = we_mul7_add` | F149-AC-06 |
| 5 | Client Godot: bấm "Xem ví dụ giải từng bước" | Overlay: đề bài, "Bước 1/3"; "Tiếp" ×2 → 3 bước cộng dồn; "Em thử nghĩ:" nếu có; "Đóng" về câu hỏi; không request ngoài `getLesson` (log FakeHttp/console) | F149-AC-08, AC-09, AC-10, AC-16 |
| 6 | Bật âm thanh, khối `g1_3` | Audio bước (nếu seed có) tự phát, nút loa nghe lại; tắt tiếng → chỉ chữ + icon | F149-AC-11 |
| 7 | Sửa tạm `worked_example_ref` của fixture client trỏ id không tồn tại (GdUnit) | Overlay "chưa xem được" + "Đóng", không lặp request | F149-AC-12 |
| 8 | Chạy lại `make seed-content` hai lần | Lần 1: đúng một version lesson mới; lần 2: 0 ghi | F149-AC-14 |
| 9 | Chụp ảnh overlay (bước 1, bước cuối, chưa xem được) ở 844×390, 1280×720 × `g1_3`/`g6_7`/`g8_9` × `vi`/`en`/`xx_PS` và tự xem | Chữ không tràn, công thức rõ, nút ≥ vùng chạm theo token | F149-AC-13, AC-15 |

## 3. Lệnh test tự động

```bash
make gen-check MOD=learning
make test MOD=learning                     # domain lesson, query Lessons, attemptview
make test-integration MOD=learning         # TestStudentLessonWorkedExamples, TestDevSeedContent, TestDevSeedConverges
make specs-lint && make specs-breaking
node src/game/tools/gen_fixtures.mjs --check
make godot-lint && make godot-test         # test_worked_example*.gd, F063 suite
```

## 4. Bằng chứng cần nộp

- Kết quả test (số pass/fail), số câu hỏi trỏ learning material (bước 1), trace_id bước 2 và 4, ảnh chọn lọc trong `specs/149-worked-example-steps/screenshots/` (tự duyệt).

**Lượt client 2026-12-06 11:47–11:51 UTC** — client Godot 4.7.2 thật (`main` `5e829fac` + bước TEST-ONLY `step_f149` của `tools/lib/live_world_runner.gd`, Compatibility/OpenGL3 1280×720) nối stack local (`core-api`/`worker` dựng lại 11:24 UTC có F149 backend `10816287`, seed "worked-mul7" v3), `hs.an.3a` (`th-demo-a`, `g1_3`): **một** lần đăng nhập mật khẩu 11:47:58 UTC, các lượt sau vào lại bằng refresh token; phiên lưu ngoài repo, đã xóa sau lượt.

| Bước | Kết quả | Ghi chú (trace_id) |
|---|---|---|
| 1 | ⏳ chưa đếm — cần SQL chỉ đọc trên `eduworld_learning` (không đọc secret từ container trong lượt này) | Câu hỏi mở F149-1 giữ nguyên |
| 2 | ✅ `getLesson` `200`, lesson v3, `worked_examples[0].id = we_mul7_add`, 3 bước đúng thứ tự, có `self_explain_prompt`; bước 1 có khối `{type: math, math_ref: math/daf47681….svg, speech_text: "7 nhân 8"}`; quét `worked_examples` không có `latex`, `answer_key`, `correct_option_id`, `explanation`, `hints`, `feedback`, `objective_ids`; `media` rỗng (seed chưa có audio) | `013e8b3bf68ce0eb8d730ca7ec2002c8` (lượt đầu `ef605d6a9faa594e6dfd338922f46b85`) |
| 3 | ⏳ không chạy thật (cần đăng nhập thêm tài khoản tenant B/nhân sự); phủ bằng integration `TestStudentLessonWorkedExamples` (tenant B `404`, nhân sự bị từ chối) | — |
| 4 | ✅ bài giao "[DEV] Công thức, gợi ý và phản hồi (bản mới nhất)": attempt cũ đang ở câu 2 nên bước chạy làm hết rồi mở attempt mới (DEV), câu 1 chọn "54" → `feedback.worked_example_ref = 01a24a09-f0dc-76c1-9922-03d68dbcd777`, `worked_example_block_id = we_mul7_add` | responses `c95665d8bbf94270cf85dd51e927d030` |
| 5 | ✅ một phần: nút "Xem ví dụ giải từng bước" → một `getLesson` → overlay "[DEV] Ví dụ mẫu: 7 × 8 từ 7 × 7", "Đề bài", "Bước 1/3"; "Tiếp" ×2 → 3 bước cộng dồn, "Tiếp" ẩn, "Em thử nghĩ: Vì sao lại cộng thêm 7 vào 49?"; "Đóng" → về câu hỏi (trạng thái `FEEDBACK`); ngoài `getLesson` chỉ có `POST /game/telemetry` (báo SVG công thức tải lỗi), không attempt/evidence. ❌ **công thức SVG không hiện** (chữ dự phòng "7 nhân 8"): `http://localhost:8090/math/daf47681….svg` → `404`, tệp có ở `/ew-media-public/math/…` (`200`) — cùng lỗi backend/CDN của [F063 #3](../063-activity-player/quickstart.md) (khối `math` chỉ có `math_ref`, không `svg_url`); đề câu 1 trong player cũng chỉ hiện chữ dự phòng. **Đã sửa backend 2026-12-06**: khối `math` của `worked_examples` và của AttemptItem nay có `svg_url` (`TestGetLessonWorkedExamples`, `TestDevSeedContent`); chờ chạy lại sau khi build lại `core-api` | getLesson `a3096aca5197b25f8e152ac0cd9dfb4c`; ảnh `screenshots/live-f149-04-wrong_answer.jpg`, `live-f149-05-step1.jpg`, `live-f149-05-step2.jpg`, `live-f149-05-last_step.jpg`, `live-f149-05-closed.jpg` (đã xem) |
| 6 | ⏳ seed "worked-mul7" chưa có audio (`media` rỗng): overlay hiện icon loa tắt, không nút "Đọc to"; tự phát/đọc lại/dừng phủ bằng GdUnit `test_worked_example_voice.gd` (5/5) | — |
| 7 | ✅ GdUnit `test_refused_lesson_shows_not_available_without_retry` (`404` → "chưa xem được" + "Đóng", 1 request, attempt còn, nút dùng lại được) | — |
| 8 | ⏳ việc seed của coordinator (`TestDevSeedConverges` xanh ở lượt backend) | — |
| 9 | ✅ ảnh `capture_screens.gd` 24 ảnh (3 màn × 844×390/740×360/1280×720 × `g1_3`/`g8_9` + `g6_7` 844×390/1280×720), tự xem, đã sửa lỗi thấy được (tasks T022) | `screenshots/worked_example_*` |

Kết luận: F149 **chưa Done** — F149-AC-16 cần công thức SVG hiện trên stack (chặn bởi lỗi backend/CDN F063 #3), bước 1, 3, 6, 8 còn ⏳.

**Lượt 2 — 2026-12-06 23:30–23:51 UTC, stack dựng lại ở `main` `2d6bb18e` (có `b11d1d49` `svg_url` của công thức ví dụ mẫu và `c8b5af0f`), seed học tập 23:20 UTC, client Godot 4.7.2 thật** (`live_world.gd`, Compatibility/OpenGL3; bước TEST-ONLY `step_f149`, `step_f149_other_tenant`). Đăng nhập mật khẩu: `hs.an.3a` 23:32:09 (các lượt sau resume bằng refresh token), `hs.dung.7a` 23:39:07, `cm.noidung` 23:38:38 (portalLogin); phiên lưu ngoài repo, đã xóa sau lượt.

| Bước | Kết quả | Ghi chú (trace_id) |
|---|---|---|
| 1 | ✅ SQL chỉ đọc (`BEGIN READ ONLY`) trên `eduworld_learning`: `content.question_versions` có `worked_example_ref` (`deleted_at IS NULL`) = **1**, trỏ lesson 1, trỏ learning material **0** → không cần nhắc Câu hỏi mở F149-1 | — |
| 2 | ✅ `getLesson` `200`, lesson v3, `we_mul7_add`, 3 bước, `self_explain_prompt`; bước 1 `{type: math, math_ref: math/daf47681….svg, speech_text: "7 nhân 8"}`; không `latex`, `answer_key`, `correct_option_id`, `explanation`, `hints`, `feedback`, `objective_ids` | `1609fbac4c2f5f5a9e4e53e32bffacaf` (1280×720), `4e3725fbc075fe385a497b05afae4f73` (844×390) |
| 3 | ✅ `hs.dung.7a` (tenant `pgd-demo`) gọi cùng URL → `404 NOT_FOUND`, không lộ `we_mul7_add`; `cm.noidung` (token portal) → `403 TENANT_MISMATCH` với `X-Tenant-Id` th-demo-a, `400 TENANT_HEADER_REQUIRED` khi không có header — nhân sự bị từ chối như trước | `1f07c34607ced660a7cdecf8f6f65a0d`; staff `e8ac7b206d985e5f13ff33748c687435`, `38000056a5031b6d7c4e3940071ffdac` |
| 4 | ✅ bài "[DEV] Công thức, gợi ý và phản hồi (bản mới nhất)" (attempt cũ ở câu 2 → làm hết, mở attempt mới), câu 1 chọn "54" → `worked_example_ref = 01a24a09-f0dc-76c1-9922-03d68dbcd777`, `worked_example_block_id = we_mul7_add` | responses `8077c8b51d8233ddb0f883798a25b656`, `e111b9e1acbeb0cfe8889ddd42b62892` |
| 5 | ✅ nút "Xem ví dụ giải từng bước" → đúng một `getLesson` → overlay "Đề bài", "Bước 1/3"; "Tiếp" ×2 → 3 bước cộng dồn, "Tiếp" ẩn, "Em thử nghĩ: Vì sao lại cộng thêm 7 vào 49?"; **công thức SVG hiện** ("7 × 8", `MathInline.loaded` 1/1, `http://localhost:8090/ew-media-public/math/daf47681….svg` → `200`); không request API nào khác (không attempt/evidence/telemetry); "Đóng" → về câu hỏi (`FEEDBACK`). F149-AC-16 đạt | getLesson `4dc0b07e5675d2e4ff83fc396229c104`, `621e56613b75dacf438c703d45c501b3`; ảnh `screenshots/live2-f149-05-step1-1280x720.jpg`, `live2-f149-05-last_step-1280x720.jpg`, `live2-f149-05-step1-844x390.jpg`, `live2-f149-05-last_step-844x390.jpg` (đã xem) |
| 6 | ✅ theo điều kiện của bước: seed "worked-mul7" không có audio (`media` rỗng, `audio_exempt_reason` DEV) → overlay chỉ chữ + icon loa tắt, không lỗi (ảnh bước 5); tự phát/nút loa nghe lại/tắt tiếng phủ bằng GdUnit `test_worked_example_voice.gd` (5/5, T015) | — |
| 7 | ✅ GdUnit `test_refused_lesson_shows_not_available_without_retry` (lượt 1) | — |
| 8 | ✅ lần chạy seed mang version mới là lượt 2026-12-06 11:26 UTC (lesson v3 có khối `worked_example`, `TestDevSeedConverges`); chạy lại `seed-content` (binary build từ `main` `f2fb4ad4`, 23:50:21–23:50:36 UTC) → `published_now=0` (learning content, player content), `created_now=0 published_now=0` (2 lượt bài giao); DB: lesson vẫn 3 version (v3 11:26:22 UTC), 0 `question_versions` mới trong 30 phút. Seed đăng nhập `cm.noidung`, `cm.duyet`, `sa.admin`, `ad.truong.a` mỗi tài khoản 1 lần ~23:50 UTC | — |
| 9 | ✅ ảnh fixture 24 file (lượt 1, T022) + ảnh chạy thật 1280×720 và 844×390 (`g1_3`, `vi`): chữ không tràn, công thức rõ, "Tiếp"/"Đóng" đủ vùng chạm; ở 844×390 các bước cuộn, nhãn "Bước n/N" và "Em thử nghĩ:" dễ đọc | ảnh như bước 5 |

Kết luận lượt 2: 9/9 kịch bản đạt → T023 xong, F149 **Done**. Ghi nhận UX (không chặn): công thức SVG trong bước hiện nhỏ hơn và mảnh hơn chữ bước (nét LaTeX mảnh, cỡ theo `normal_font_size`) — cùng nhóm với lỗi phương án công thức của [F063 #3 lượt 4](../063-activity-player/quickstart.md#5-bằng-chứng-chạy-trên-backend-thật-2026-12-06).
