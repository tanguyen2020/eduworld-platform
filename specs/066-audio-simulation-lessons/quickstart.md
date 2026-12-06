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
| 7 | Quét OpenAPI/AsyncAPI + network Godot; tạo activity `speaking` qua API | Không endpoint ghi âm, không xin micro; `422 VALIDATION_FAILED` (enum `ActivityType`, lớp kiểm request; `ACTIVITY_TYPE_NOT_SUPPORTED` là lưới an toàn ở use case — Clarification 2026-12-05) | F066-AC-08, F066-AC-20 |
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

**2026-12-04 — T051 phần API/gateway/CMS, stack compose (`http://localhost:9080/api/v1`, gateway nội bộ `:9180`), không Godot** (Godot do agent khác giữ). Seed mở rộng bằng `make seed-media` (dữ liệu **tổng hợp** [DEV], R17): bài nghe "[DEV] Bài nghe chép số và tên (0:45)" `01a23eaf-5917-756e-ae67-ea46a35bc05e` (3 câu: `ordering`, `fill_in_blank` "Đà Nẵng" chấp nhận thiếu dấu, `single_choice`; `max_plays` 2; transcript `after_complete`); mô phỏng là bản seed có sẵn `01a2207c-9bcb-73e2-a046-4b72b7f46d58` (`max_runs` **3**, không phải 5 như mục 1 — kịch bản 13 dùng 3 + 1). Mỗi tài khoản đăng nhập một lần (mật khẩu chỉ qua env): `hs.binh.3a` (thay `hs.an.3a` đang được agent khác dùng), `hs.dung.7a`, `cm.noidung`, `cm.duyet`, `sa.admin`, `ad.truong.a`.

| # | Kết quả | Bằng chứng |
|---|---|---|
| 1 | ✅ đoạn chồng nhau → `422 ACTIVITY_CONFIG_INVALID` `/config/content/segments` "segments dem-1 and dem-2 overlap"; draft thiếu transcript lưu được (`201`), gửi duyệt `200`, duyệt `200` (người duyệt activity là System Admin — `cm.duyet` `403`), publish → `422 ACTIVITY_CONFIG_INVALID` `/config/content/transcript_asset_id` REQUIRED | trace `d704f820d03844160b2eaf0732b1b735`, `cf672de2a59abdb499f73c9a87ef22a7` |
| 2 | ✅ phần API: start `201`, media chỉ `audio/ogg` (signed URL), câu không có khóa đáp án, `plays_used = 0`, chưa có transcript; sau submit `render.media` có `transcript/vtt` (`after_complete`). ⏳ hình — chờ Godot | attempt `01a23eb2-2e37-7024-b9c5-b7ec258cc305` |
| 3 | ✅ phần API: `play_started` lượt 1, 2 → `200` (`plays_used` 1, 2); lượt 3 → `422 AUDIO_PLAY_LIMIT_REACHED`; vẫn trả lời được (3 câu `200`). ⏳ nút mờ "Em đã nghe đủ số lượt" — chờ Godot | trace `d3eae12a8d336dc285c4354fa1cd1d8c` |
| 4 | ✅ câu nghe chép gõ `"  da  nang "` → `is_correct = true`, điểm 1 (chuẩn hóa QUESTION_BANK §4 + `allow_diacritics_missing`) | attempt `01a23eb2-2e37-7024-b9c5-b7ec258cc305` vị trí 2 |
| 5 | ❌ → đã sửa trong code: start lại trả cùng attempt `in_progress`, `plays_used` 1 và `resume_position_ms` 5000 giữ, nhưng **`saved_responses = []`** dù đã trả lời (GET attempt trả 1 câu). Client Godot hiển thị thẳng response của start (`activity_host.gd` → `present`) nên câu đã trả lời bị mất khi mở lại (trái F066-AC-07). Sửa: mọi đường start trả attempt đang mở (cùng key, practice đang mở, ad-hoc, bài giao) đi qua `openView`, nạp câu trả lời mới nhất mỗi vị trí (`AttemptStore.LatestResponses`); unit `TestResumeViewKeepsSavedResponses` đỏ → xanh; integration `TestAudioLessonAttempt` thêm kiểm `saved_responses` của start — lượt đầu đỏ ở nhánh practice đang mở (sửa thêm), lượt sau xanh (`TestAudioLessonAttempt`, `TestAudioLessonConfigAndReadiness`, `TestAudioLessonIsolation`, `TestVideoLessonAttempt`, `TestVideoLessonBranches`: ok 258 s). Chạy lại trên stack: ⏳ cần `core-api` dựng từ commit có bản sửa (bản đang chạy `1cbe1ca6` chưa có) và ngoài giờ giới nghiêm 21:30–06:30. "Thiết bị khác" không thử: một lần đăng nhập mỗi tài khoản | attempt `01a23eba-44af-76f1-8516-2991d1ffe407` (đang mở, dùng để kiểm lại) |
| 6 | ✅ submit `200 graded`; cùng key → `200`, `Idempotent-Replayed: true`; key khác → `409 ATTEMPT_ALREADY_SUBMITTED` | trace `7728b2a349fcf8860f3132be2c3b3e75` |
| 7 | ✅ (đã chốt — [Clarification 2026-12-05](spec.md)) quét OpenAPI (public + internal) và AsyncAPI: không path ghi âm/giọng nói/phát âm; client Godot không có `AudioStreamMicrophone`/`AudioEffectCapture`/quyền `RECORD_AUDIO`; `listActivityTypes` không có `speaking`. Tạo activity `speaking` → `422 VALIDATION_FAILED` (`activity_type` ngoài enum `ActivityType` của OpenAPI, bị lớp kiểm request chặn trước use case), **không phải** `ACTIVITY_TYPE_NOT_SUPPORTED` như F066-AC-08 — cùng tình huống Clarification "Action log > 500" (lớp contract trả `VALIDATION_FAILED` trước); đã chốt `VALIDATION_FAILED` [Confirmed — owner "chốt hết"], test AC-08 chấp nhận cả hai mã | trace `abfe4add90b04aff0f452ecb76134c86` |
| 8 | ✅ `mass_1_kg` 999 → `422 ACTIVITY_CONFIG_INVALID` `/config/content/parameters` "between 0.1 and 50"; thêm `content.script` → `422 ACTIVITY_CONFIG_INVALID` "additional properties 'script' not allowed" | trace `062252a35d811da06070cbed4c6e8e55`, `89ae0a3342353a004ae57f90768ea371` |
| 9, 10 | ✅ phần API: payload `template_code` `physics.lever` v1, `seed`, `goals` chỉ `goal_id` + mô tả, không `check`; run cân bằng `verified`, `goal_met = true`, learning event `simulation.goal_met`, outbox `simulation.run_verified` (0 chưa publish). ⏳ "Đạt mục tiêu!" — chờ Godot | attempt `01a23eb8-28b9-71bf-8e5e-03610474adce` |
| 11 | ✅ log không cân bằng + `client_outcome` "đạt" → `verified`, `goal_met = false`; integrity signal `simulation_outcome_mismatch` 1 | run `01a23eb8-292a-753c-b430-42a228fe9b11` |
| 12 | ✅ `t_ms` giảm → `422 SIMULATION_LOG_INVALID` (`time_not_increasing`); seed khác → `422 SIMULATION_LOG_INVALID` (`pinned_value_mismatch`); hai run lưu `rejected`, outbox `simulation.run_rejected` 2, signal `simulation_log_invalid` 2; 501 hành động → `422 VALIDATION_FAILED` (đúng Clarification "Action log > 500"). ⏳ "Thí nghiệm chưa ghi đúng" — chờ Godot | trace `5a2d1fee81ae8ea5de638668e2052703`, `3c91a241520d9d90a8bfdf966ba897d8`, `2e114ca39d08785ee9bcbd0ef4be354d` |
| 13 | ✅ 3 run (`max_runs` 3) rồi run 4 → `422 SIMULATION_RUN_LIMIT_REACHED`; gửi lại run 2 cùng key → cùng `run_id`, `runs_used` 2, `Idempotent-Replayed: true`. Run `rejected` cũng tính lượt (attempt 1: 2 rejected + 1 verified = 3/3) | trace `09971b6913ccd7e0c0db2df67d1c5727` |
| 15 | ✅ câu kết luận (`simulation_question`) `200`, submit `200 graded` điểm 1/2 (câu sai + mục tiêu đạt theo run verified cuối), `activity.completed` 1, evidence `objective_ids` trên `simulation.goal_met`/`activity.completed` | evaluation `01a23eb8-3413-772d-9e66-a7184d37c3ef` |
| 20 | ✅ phần API: `listSimulationTemplates` (`cm.noidung`) trả `parameter_schema` (6 tham số), không trường script; `cm.duyet` (content_reviewer) và `ad.truong.a` (school_admin) không có `learning_content.activity.write` → `createCmsActivity` `403 PERMISSION_DENIED`. ⏳ form/nút trên portal — cần :8060 (chưa được cấp) | trace `04b684368efc83d9d113ce267b242370`, `a0f12c46915d1b0f9ef85468afeab38e` |
| 21 | ✅ `hs.dung.7a` → 15/15 `404 ATTEMPT_NOT_FOUND` trên attempt nghe/mô phỏng/video của `hs.binh.3a`; `ad.truong.a` trên start/get/simulation-runs/progress → `403 GAME_ACCESS_STUDENT_ONLY` | trace `5d4507ac2e689012dd140878bf124111`, `7e72192f0c5582d65850c23ec9e61736` |
| 22 | ✅ `action` 65 ký tự → `422 VALIDATION_FAILED` `action_log.0.action`; `args` 21 thuộc tính → `422 VALIDATION_FAILED` `action_log.0.args` | trace `ac5031313630845a13b88f8aae7ca761`, `72c77cbec29f844aafd85028474f85ea` |
| 23 | ✅ đã có (T052 Playwright 2026-11-28); không chạy lại để không đổi cấu hình platform | — |
| 14, 16 | ✅ test tự động hiện có (`TestSimulationNotVerifiable`, vector Go + Godot) | — |
| 17, 18 | ⏳ Web export + thiết bị (T048) | — |
| 19 | ⏳ portal Activity Builder — cần :8060 (chưa được cấp) | — |

Lệnh Godot (kịch bản 2, 3, 9, 10, 12 phần hình) khi được dùng tiến trình Godot, một lần đăng nhập `hs.binh.3a`, ngoài giờ giới nghiêm:

```bash
EDUWORLD_IT_API_BASE_URL=http://localhost:9080/api/v1 EDUWORLD_IT_STUDENT_PASSWORD=$EW_SEED_PASSWORD EDUWORLD_IT_CLIENT_VERSION=0.1.0 \
  EDUWORLD_IT_AUDIO_ACTIVITY_ID=01a23eaf-5917-756e-ae67-ea46a35bc05e EDUWORLD_IT_SIMULATION_ACTIVITY_ID=01a2207c-9bcb-73e2-a046-4b72b7f46d58 \
  "$GODOT" --headless --path src/game -s res://addons/gdUnit4/bin/GdUnitCmdTool.gd --ignoreHeadlessMode -c -a res://tests/integration/audio_simulation/test_audio_simulation_flow.gd -rd res://reports
```

Còn lại cho Done: ~~chạy lại kịch bản 5 sau khi dựng lại `core-api`~~ (✅ 2026-12-05, dưới), chốt mã lỗi kịch bản 7, phần hình Godot, portal (19, 20), T048.

**2026-12-05 — kiểm lại kịch bản 5 trên stack** (`core-api` dựng từ `main` `be510a68`, đã có bản sửa `235754f0`; 07:39 giờ địa phương, ngoài giờ giới nghiêm). Attempt `01a23eba-…` không dùng được nữa: đã bị nộp `manual` lúc 06:54 bởi một phiên khác của `hs.binh.3a` (agent Godot chạy hai client), nên theo coordinator dùng học sinh khối 3 khác của `th-demo-a` được giao bài [DEV]: **`hs.trung.a1`** (seed SIS `DEMOA1-HS004`, khối 3, có trong 2 bài giao "[DEV] Xem video bảng nhân"/"[DEV] Nghe đếm số"), đăng nhập game **một lần** rồi logout `204`.

| # | Kết quả | Bằng chứng |
|---|---|---|
| 5 | ✅ start `201` attempt mới (`saved_responses` 0, `plays_used` 0) → `play_started` `200` (`plays_used` 1) → heartbeat thời gian thực 5000 ms `200` → trả lời `fill_in_blank` vị trí 2 `200` (`is_correct = true`) → **start lại** `201` cùng attempt, `in_progress`, `saved_responses = [{position 2, blanks.b_1 "  da  nang ", hints_revealed 0}]`, `plays_used` 1, `resume_position_ms` 5000; GET attempt trả cùng `saved_responses` (F066-AC-07) | attempt `01a243a4-072b-734b-8c86-294b2455d1f0` (để mở), req `71840cad-20f9-45c9-b237-5e66ca199c62` |


**2026-12-05 — phần Godot (T051), stack compose, `hs.binh.3a`** (resume phiên lưu, không thêm đăng nhập mật khẩu ngoài 2 lần của F065). Suite `src/game/tests/integration/media/test_media_live_screens.gd` (TEST-ONLY, cần renderer), PNG 1280×720 ngoài repo. Chạy cuối trên `core-api` `be510a68` (đã có bản sửa `saved_responses` 235754f0): `test_audio_lesson_screens` 1/1 PASSED, `test_simulation_screens` 1/1 PASSED (lượt 2026-12-05 sáng), `test_audio_simulation_flow.gd` (headless, lệnh trên) 1/1 PASSED.

| # | Kết quả | Bằng chứng |
|---|---|---|
| 2 | ✅ trước khi nghe "Lượt nghe: 0/2", chưa có transcript; bấm "Nghe" → phát thật, "Tạm dừng", thẻ đoạn "Đếm 1–5" | `f066-02-audio_before_play`, `f066-02-audio_playing` |
| 3 | ✅ dùng hết lượt (`play_started` lượt 3 → `422 AUDIO_PLAY_LIMIT_REACHED`) → "Lượt nghe: 2/2", nút "Nghe lại" mờ + "Em đã nghe đủ số lượt. Em vẫn trả lời được câu hỏi.", câu chưa trả lời **mở ngay** (sau bản sửa); bấm nút mờ → toast cùng câu | trace `e6c6a154c49478829463e1584cbf702d`, `f066-03-audio_plays_used`, `f066-03-audio_plays_used_press` |
| 5 | ✅ trên `be510a68`: trả lời 1 câu, thoát như học sinh, mở lại → cùng attempt, `saved_responses` 1, `plays_used` 1, vị trí giữ (00:42). Trên `1cbe1ca6` (sáng cùng ngày) vẫn `saved = 0` — đúng lỗi đã sửa ở 235754f0 | attempt `01a243a7-efa6-7e60-8cf4-9d4e463601e8` (nộp `200`, trace `3bacc6a1bb21b025121d18411db3e231`), `f066-05-audio_reopened_saved` |
| 6 (hình) | ✅ "Hoàn thành!" + "Đúng n/3 câu · Cần ôn thêm: 1 mục tiêu" | `f066-audio_finished` |
| 9 | ✅ mở mô phỏng đòn bẩy: "Mục tiêu: Cân bằng đòn bẩy", "Các bước", "Lượt thử: 0/3" | `f066-09-simulation_open` |
| 10 | ✅ 2,0 kg ở nấc 2 trái, 1,0 kg ở nấc 4 phải → "Thả" → run `verified` → ô mục tiêu tích + "Đạt mục tiêu!" | attempt `01a2437b-8061-7eb3-a223-cb41b77719d5`, trace `84b32c80eb15c70e87503877ec0d4b04`, `f066-10-simulation_goal_reached` |
| 12 | ✅ log có `t_ms` giảm → `422 SIMULATION_LOG_INVALID` → "Thí nghiệm chưa ghi đúng, em làm lại nhé.", lượt vẫn tính (2/3) | trace `a8f3b5b3c8515a64dcab7e7d5a0ce4c8`, `f066-12-simulation_log_invalid` |

**Lỗi tìm thấy và đã sửa (client, đỏ → xanh):** mở lại bài nghe khi đã hết lượt (đóng sau lượt cuối hoặc dùng lượt ở thiết bị khác) — nút mờ, câu chưa trả lời không mở, học sinh chỉ còn "Thoát" (trái F066-AC-19 "vẫn cho trả lời"); `AudioLessonRenderer.setup` mở câu chưa trả lời như sau lượt cuối (đang giữa lượt cuối thì nghe tiếp); `test_audio_lesson_player.gd` 5/6 → 6/6.

Còn lại cho Done: chốt mã lỗi kịch bản 7, ~~portal (19, 20)~~ (✅ 2026-12-05, dưới), T048 (Web/thiết bị).

**2026-12-05 — portal (kịch bản 19, 20), stack compose, portal dev cùng origin `:8060`** (Vite `:8062` sau proxy cùng origin `:8060` → gateway `:9080`/`:9180`; CDN và gateway chỉ cho phép `:5173`/`:8060`). Suite mới `src/cms/frontend/apps/portal/tests/e2e/content-studio/audio-simulation-builder.spec.ts` (`@F066`): **3/3 PASS** (46,5 s, 1 worker). Tác giả là `qlcm.truong.a` (TH Demo A), không phải `cm.noidung` như bảng §2: media seed của `make seed-media` là media **tenant** th-demo-a (media nền tảng chưa gán được cho tenant — `media_g3.dev.json`), `cm.noidung` chỉ thấy media nền tảng. Mỗi tài khoản đăng nhập một lần cho cả phiên (`qlcm.truong.a`, `ad.truong.a`; trạng thái phiên dùng lại giữa các suite, mật khẩu chỉ qua env). Mỗi lượt chạy để lại hai bản nháp "[E2E] …" trong th-demo-a (không xóa, ADR-0028).

| # | Kết quả | Bằng chứng |
|---|---|---|
| 19 | ✅ chọn "Bài nghe" → editor; audio `devseed-g3-audio-dem-so.ogg` và transcript `.vi.vtt` từ "Thư viện phương tiện", thời lượng 45 giây lấy từ tệp; lỗi theo trường của kiểm tra sớm: "Đoạn 2 vượt quá thời lượng âm thanh.", "Đoạn 2 chồng lấn với đoạn 1.", "Mốc của câu 1 nằm ngoài thời lượng âm thanh." (hết khi sửa); câu `single_choice` từ Question Bank hỏi tại 20 s; `max_plays` 2, tắt đổi tốc độ, transcript "Luôn hiện" → Lưu: `createCmsActivity` `201` **một lần** có `Idempotency-Key`, config lưu `segments` 2, `at_ms` 20000, `interaction` đúng; đoạn bị sửa chồng nhau trên đường gửi → server `422 ACTIVITY_CONFIG_INVALID` `/config/content/segments` hiện trong danh sách chặn; lưu lại không sửa → `200` | draft `01a24416-147d-7335-8760-ff548b02cddc`, trace `ef73f655b37609d43d856b8d6b76b386` |
| 20 | ✅ chọn "Mô phỏng" → `listSimulationTemplates` `200`; chọn `physics.lever` → form tham số sinh từ `parameter_schema`: đúng 6 ô (một ô mỗi thuộc tính, nhãn = `title`), không `textarea`, không ô script/code, dòng "Mô phỏng chỉ dùng template đóng gói sẵn; không có ô nhập script hay mã."; danh sách đại lượng của mục tiêu = `metrics` của template; thêm bước, câu kết luận, seed "Cố định", `max_runs` 3. Lưu khi chưa nhập tham số bắt buộc → server `422 ACTIVITY_CONFIG_INVALID` `/config/content/parameters` ("arm_length_m must be between 0.2 and 5") hiện dưới form tham số; nhập 4 tham số bắt buộc → `201` | trace `11470134a4a3c64b0a11a9d1c08dff88`, draft `01a24416-4c4e-73cf-bf3e-dae02ce7f302` |
| 20 (role không có quyền) | ✅ `ad.truong.a` (school_admin, không có `learning_content.activity.write`): danh sách hoạt động "Bạn chỉ có quyền xem hoạt động học tập.", không nút "Tạo hoạt động"; editor mô phỏng mở bằng URL chỉ đọc (không "+ Thêm mục tiêu"/"+ Thêm bước", ô template bị khóa); gửi lại đúng body tạo mô phỏng ở trên bằng phiên này → `403 PERMISSION_DENIED` (gateway đòi `Idempotency-Key` UUIDv7 trước, `400` nếu sai định dạng) | trace `dd803717156d9d89a2c85ea6ad25121a` |

Lệnh (trong `src/cms/frontend`, portal dev theo LOCAL_DEVELOPMENT §6.4 trên origin được CDN/gateway cho phép):

```bash
EW_E2E_PORTAL_URL=http://localhost:8060 EW_E2E_PASSWORD=<mật khẩu demo> \
  pnpm exec playwright test -c apps/portal/tests/e2e/playwright.config.ts apps/portal/tests/e2e/content-studio/audio-simulation-builder.spec.ts --workers=1
```

Ghi chú: bộ chặn sớm của mô phỏng chỉ kiểm template, mục tiêu và đại lượng; tham số bắt buộc do server kiểm theo luật template (`ACTIVITY_CONFIG_INVALID` hiện dưới form) — đúng chú thích "Early checks only" của `SimulationEditor`, không coi là lỗi.

Còn lại cho Done: ~~chốt mã lỗi kịch bản 7~~ (✅ 2026-12-05, Clarification trong spec — bằng chứng API ở bảng trên), T048 (Web/thiết bị).

**2026-12-06 — T048 phần Web export (TC-SIM-005, TC-PERF-020), máy dev Intel Iris Xe (không phải thiết bị lab):** bench TEST-ONLY `src/game/tests/perf/SimulationLeverBenchmark.tscn` (+ `simulation_lever_benchmark.gd`) dựng `SimulationRenderer` thật với `SimulationFixtures.attempt()` (`physics.lever@1`), mô phỏng học sinh chọn khối/khe/làm lại 20 lần, in `SIM_BENCH {json}`. GdUnit `tests/perf/test_simulation_lever_benchmark.gd` 3/3 (nạp đã cache tốt nhất 5 lần 33 ms ≤ 1 s; preset Thấp mở bản giản lược; vòng học sinh di chuyển đòn bẩy và làm lại).
- `scripts/godot/export.sh web`: `index.wasm` 39 514 754 B, `index.pck` 36 674 600 B; `check_web_export`, `scan_artifact`, `check-secure-storage` OK; `check-build-size.mjs --web` tải đầu 36,10 MB Brotli ≤ 40 MB.
- Gói template `physics.lever@1` trong PCK: 10 file, 10 648 B thô / 9 639 B Brotli (≤ 15 MB).
- Bản Web export của bench (export tạm `main_scene` = bench, file dự án khôi phục sau đó) chạy trong Chromium (Playwright, `serve_web`): GPU ANGLE D3D11 — nạp 265 ms, FPS p10 = p50 = 30 (trần `Engine.max_fps` của QualityManager), khung p95 33,3 ms, `lite = true`, `web = true`, 0 lỗi trang; SwiftShader (không GPU) p50 11,3 FPS — sàn máy không có GPU.
- ⏳ DEV-AND-MID1 (FPS/kích thước/thời gian nạp trên Android tầm trung) và DEV-WEB-MID — cần thiết bị lab.
