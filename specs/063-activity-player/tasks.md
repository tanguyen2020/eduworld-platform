# Tasks: F063 — Activity player: renderer registry, renderer 11 loại câu hỏi, gợi ý, kết quả, công thức SVG

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

## Phase 1: Setup

- [x] T001 [P] Khóa dịch `ui.activity_player.*`, `ui.question.*`, `ui.feedback.worked_example`, `ui.result.*`, `ui.learning.no_translation`, `ui.error.<CODE>` cho mã lỗi attempt — file: `src/game/locale/vi.po`, `src/game/locale/en.po` — ✅ 62 khóa mới vi/en (`ui.activity_player.*`, `ui.question.*`, `ui.feedback.*`, `ui.result.*`, `ui.learning.no_translation`, `ui.error.{ATTEMPT_EXPIRED, ATTEMPT_NOT_IN_PROGRESS, ASSIGNMENT_MAX_ATTEMPTS, INVALID_RESPONSE, HINTS_NOT_ALLOWED, HINTS_EXHAUSTED, ACTIVITY_TYPE_NOT_SUPPORTED, NOT_FOUND}` — thêm vào `L10n.ERROR_KEYS`); `messages.pot` 257 khóa, `xx_PS.po` sinh lại; `extract_pot --check` OK
- [x] T002 [P] Script sinh fixture từ example OpenAPI (`Attempt` 11 loại câu, `ActivityResponseResult` có/không feedback, `HintResult`, `AttemptReview`) — file: `src/game/tests/fixtures/learning/`, `src/game/tools/gen_fixtures.gd` — ✅ dùng `src/game/tools/gen_fixtures.mjs` có sẵn (không viết `gen_fixtures.gd`): sinh `tests/fixtures/contract/openapi/{Attempt,ActivityResponseResult,HintResult,AttemptReview}.json` từ `example` thêm vào OpenAPI (T004); biến thể (không feedback, đúng, đã nộp, theo loại câu…) dựng trong `tests/fakes/learning_fixtures.gd` từ chính fixture; SVG công thức mẫu `tests/fixtures/learning/math_three_quarters.svg.txt` (sha256 khớp example) — `gen_fixtures --check` OK (26 file)
- [x] T003 [P] Typed model parse JSON — file: `src/game/scripts/learning/models/attempt.gd`, `question_render.gd`, `response_result.gd`, `attempt_review.gd` — ✅ `models/{attempt,question_render,activity_render,response_result,hint_result,attempt_review,math_asset_ref}.gd` — `test_attempt_fixtures.gd` (6 test)

## Phase 2: Foundational (chặn mọi user story)

- [x] T004 Delta contract: `QuestionRender.hint_count`, `ContentManifest.activity_min_client_versions` — file: `specs/openapi/eduworld-api.v1.yaml`, `specs/openapi/modules/learning.v1.yaml`, `specs/openapi/modules/game.v1.yaml` — kiểm: `make specs-lint`, `make specs-breaking` — ✅ additive: `QuestionRender.hint_count` (0–5), `ContentManifest.activity_min_client_versions` (key `ActivityType`, value ≤ 32), `AttemptReview.recommendations[].recommendation_id` (cần cho F063-AC-24, Clarifications 2026-11-20), `example` cho `Attempt` (11 loại câu), `ActivityResponseResult`, `HintResult`, `AttemptReview`; `split-public.mjs`, portal `pnpm gen:api` (`schema.gen.d.ts`), `routematrix gen`/`facadegen --check` không đổi; `check-maxlength`/`check-enums`/`validate-schemas` OK; `make specs-breaking` (oasdiff qua docker) không chạy local — chỉ thêm trường tùy chọn và example. Backend chưa điền `hint_count` (client có fallback theo Clarifications 2026-11-16)
- [x] T005 Hợp đồng `ActivityRendererBase`, `QuestionRendererBase`, `ActivityRendererRegistry` (autoload), `QuestionRendererRegistry` — file: `src/game/scripts/learning/activity_renderer_base.gd`, `question_renderer_base.gd`, `activity_renderer_registry.gd`, `question_renderer_registry.gd` — ✅ `activity_renderer_base.gd`, `question_renderer_base.gd`, autoload `ActivityRendererRegistry` (#13, `test_boot.gd`), `question_renderer_registry.gd`; signal thì quá khứ theo lint (`response_submitted`/`response_prepared` = `response_ready` của plan)
- [x] T006 `PendingWrites` (hàng đợi RAM, flush theo thứ tự, giữ `Idempotency-Key`) — file: `src/game/scripts/networking/pending_writes.gd` — ✅ `pending_writes.gd` (RAM, ≤ 200, giữ key, dừng ở lỗi tạm thời) — `test_pending_writes.gd` (5 test)

**Checkpoint**: nền tảng sẵn sàng, các story có thể bắt đầu.

## Phase 3: User Story 1 — Làm hoạt động câu hỏi trong khung activity player (Priority: P1) 🎯 MVP

**Goal**: làm và nộp hoạt động `quiz`/`interactive_exercise`, resume được.

**Independent Test**: như spec.md US1.

### Tests cho User Story 1

- [x] T007 [P] [US1] Unit test `LearningService` F063-AC-01, F063-AC-05, F063-AC-08 (body start, `Idempotency-Key` mới mỗi lần trả lời, giữ khi retry, 409 → thành công) — file: `src/game/tests/unit/learning/test_learning_service.gd` — phải FAIL trước khi code — ✅ `test_learning_service.gd` 10/10 pass
- [x] T008 [P] [US1] Scene test 11 renderer câu hỏi F063-AC-02, F063-AC-03 (payload fixture → `response_ready` đúng shape `QuestionResponse`; không có trường điểm) — file: `src/game/tests/scene/learning/test_question_renderers.gd` — ✅ `test_question_renderers.gd` 17/17 pass (11 loại; ghép cặp/kéo thả chạm-chạm; không trường điểm)
- [x] T009 [P] [US1] Contract test F063-AC-03 (parse mọi fixture; quét không có `answer_key`, `correct_option_id(s)`, `feedback`, `hints`, `explanation` trước chấm) — file: `src/game/tests/contract/learning/test_attempt_fixtures.gd` — ✅ `test_attempt_fixtures.gd` 6/6 pass
- [x] T010 [P] [US1] Scene test F063-AC-04 (dấu tiếng Việt, ảnh, audio; `g1_3` tự phát lồng tiếng, tắt tiếng → phụ đề + icon) — file: `src/game/tests/scene/learning/test_voice_over.gd` — ✅ `test_voice_over.gd` 6/6 pass
- [x] T011 [P] [US1] Unit test F063-AC-06 (mất mạng → `PendingWrites`, banner, flush cùng key; không ghi `user://`) — file: `src/game/tests/unit/learning/test_pending_writes.gd` — ✅ `test_pending_writes.gd` 5/5 pass
- [x] T012 [P] [US1] Unit test F063-AC-07 (thoát → `:pause`; resume dựng đúng position, `saved_responses`, `hints_revealed`) — file: `src/game/tests/unit/learning/test_learning_service_resume.gd` — ✅ `test_learning_service_resume.gd` 5/5 pass
- [x] T013 [P] [US1] Scene test F063-AC-09 (mở → `suspend_world("activity")`, đóng → `resume_world`, quay đúng cảnh) — file: `src/game/tests/scene/learning/test_activity_host.gd` — ✅ `test_activity_host.gd` 11/11 pass (suspend/resume, luồng Kiểm tra → Tiếp → Hoàn thành → kết quả, 409 khi nộp, thoát → pause, lỗi giữ câu trả lời, mất mạng, phím tắt, intent `question_set_id`, 404)
- [x] T014 [P] [US1] Unit test F063-AC-10, F063-AC-11 (map `ATTEMPT_EXPIRED`, `ASSIGNMENT_NOT_OPEN`, `ASSIGNMENT_MAX_ATTEMPTS`, `ATTEMPT_NOT_IN_PROGRESS`, `INVALID_RESPONSE` → `ui.error.<CODE>`; 404/`GAME_ACCESS_STUDENT_ONLY` → không hiển thị dữ liệu) — file: `src/game/tests/unit/learning/test_learning_errors.gd` — ✅ `test_learning_errors.gd` 7/7 pass
- [x] T015 [P] [US1] Scene test F063-AC-12, F063-AC-13 (giới hạn độ dài ô nhập; `translation_missing` → nhãn; đổi locale giữ ngôn ngữ câu đang làm) — file: `src/game/tests/scene/learning/test_question_input_limits.gd` — ✅ `test_question_input_limits.gd` 8/8 pass
- [x] T016 [US1] Integration headless với compose: `hs.an.3a` làm hết activity; truy cập attempt của `hs.dung.7a` → 404 (tenant isolation + authorization, TC-TEN-001) — file: `src/game/tests/integration/learning/test_activity_flow.gd` — ✅ 2026-12-06 trên stack compose (`core-api`/`worker` `da5fef14`): 1/1 PASSED — `hs.an.3a` mở bài giao activity `quiz` đầu tiên còn mở ("[DEV] Luyện bảng nhân"), trả lời mọi câu, nộp (`graded`), nộp lại → `409 ATTEMPT_ALREADY_SUBMITTED` coi như thành công (F063-AC-21); `hs.dung.7a` (`pgd-demo`) đọc attempt đó → `404 ATTEMPT_NOT_FOUND`, không dữ liệu ([quickstart §5](quickstart.md#5-bằng-chứng-chạy-trên-backend-thật-2026-12-06)). Chạy thật lộ: test cũ chờ mã `NOT_FOUND` (server trả `ATTEMPT_NOT_FOUND` theo F030-AC-06) và client hiện thông báo chung + telemetry thiếu khóa cho mã này → sửa test-first: `L10n.CODE_ALIASES` `ATTEMPT_NOT_FOUND` → `ui.error.NOT_FOUND` (`test_l10n.gd::test_attempt_not_found_reads_like_not_found`, `test_learning_errors.gd` dùng mã thật); lambda `intent_sink` của test cũ không ghi được biến ngoài (GDScript chụp theo giá trị) → dùng `Dictionary.merge`; test dùng `LiveBackend.sign_in` (phiên lưu `EDUWORLD_IT_SESSION_DIR`)

### Implementation cho User Story 1

- [x] T017 [US1] `LearningService` (start/resume/respond/pause/submit, signal) — file: `src/game/scripts/learning/learning_service.gd` — ✅ `scripts/learning/learning_service.gd` (+ `ServiceLocator.learning`, `math_svg`, `media`)
- [x] T018 [P] [US1] 11 answer model — file: `src/game/scripts/learning/answer_models/*_answer.gd` — ✅ `answer_models/*_answer.gd` (11 + `answer_model.gd`)
- [x] T019 [P] [US1] 11 scene câu hỏi theo bố cục §4.3 + skin grade band — file: `src/game/scenes/learning/questions/*.tscn` — ✅ `scenes/learning/questions/*.tscn` (11) + `drop_button.gd`; widget `interactive` có `balance_scale@1.x` (`questions/widgets/BalanceScale.tscn`, 2026-12-06) và `number_line`, widget khác → thông báo cập nhật trong item
- [x] T020 [US1] `QuizRenderer`, `InteractiveExerciseRenderer`, đăng ký registry — file: `src/game/scenes/learning/activity_renderers/quiz/QuizRenderer.tscn`, `src/game/scenes/learning/activity_renderers/interactive_exercise/InteractiveExerciseRenderer.tscn` — ✅ `QuizRenderer.tscn` (`QuizActivityRenderer`), `InteractiveExerciseRenderer.tscn`
- [x] T021 [US1] `ActivityHost` (header, tiến độ, đồng hồ theo `Clock`, action bar, hộp thoát, phím tắt `Enter/Esc/H/R/1–6/Tab`), `VoiceOverPlayer`, đăng ký màn `activity_host` cho intent F062 — file: `src/game/scenes/learning/ActivityHost.tscn`, `src/game/scenes/learning/activity_host.gd`, `src/game/scenes/learning/VoiceOverPlayer.tscn` — ✅ `ActivityHost.tscn` + `activity_host.gd`, `VoiceOverPlayer.tscn`, `RichContentView.tscn`; `UiScreenRegistry` có `activity_host`; dải phản hồi/gợi ý/kết quả/cập nhật dùng scene của US2–US5 (cùng lát)

**Checkpoint**: User Story 1 chạy và kiểm độc lập được.

## Phase 4: User Story 2 — Phản hồi sau chấm và gợi ý nhiều cấp (Priority: P1)

**Goal**: phản hồi theo FeedbackTiming, gợi ý từng cấp.

**Independent Test**: như spec.md US2.

### Tests cho User Story 2

- [x] T022 [P] [US2] Scene test F063-AC-14 (có/không `is_correct`, feedback theo phương án, icon + chữ) — file: `src/game/tests/scene/learning/test_feedback_strip.gd` — phải FAIL trước khi code — ✅ `test_feedback_strip.gd` 5/5 pass (✗/✓ + chữ, panel `FeedbackIncorrectPanel`/`FeedbackCorrectPanel` từ Theme sinh, feedback theo phương án + giải thích, null → chỉ "Đã lưu câu trả lời")
- [x] T023 [P] [US2] Unit + scene test F063-AC-15, F063-AC-16 (`revealNextHint` với key; `HINTS_EXHAUSTED` → mờ; `HINTS_NOT_ALLOWED`/mode exam → ẩn; không tự đếm) — file: `src/game/tests/scene/learning/test_hint_panel.gd` — ✅ `test_hint_panel.gd` 8/8 pass (key mới mỗi cấp, `Gợi ý n/total`, `HINTS_EXHAUSTED` → mờ + thông điệp, `HINTS_NOT_ALLOWED`/`hint_count = 0`/mode exam·diagnostic·competition → ẩn, phím `H`)
- [x] T024 [P] [US2] Scene test F063-AC-17 (nút ví dụ mẫu → overlay từ `getLesson`) — file: `src/game/tests/scene/learning/test_worked_example.gd` — ✅ `test_worked_example.gd` 2/2 pass (nút → `getLesson` → overlay chỉ đọc, không ô nhập; không có ref → ẩn nút)

### Implementation cho User Story 2

- [x] T025 [US2] `FeedbackStrip`, `HintPanel`, `WorkedExampleOverlay`, `LearningService.request_next_hint` — file: `src/game/scenes/learning/FeedbackStrip.tscn`, `src/game/scenes/learning/HintPanel.tscn`, `src/game/scenes/learning/WorkedExampleOverlay.tscn`, `src/game/scripts/learning/learning_service.gd` — ✅ `FeedbackStrip.tscn` (+ `feedback_strip.gd`), `HintPanel.tscn` (+ `hint_panel.gd`), `WorkedExampleOverlay.tscn`, `LearningService.request_next_hint`/`get_lesson`; nối trong `ActivityHost` (lát US1)

## Phase 5: User Story 3 — Hiển thị công thức Toán/Lý/Hóa (Priority: P1)

**Goal**: SVG công thức cache bất biến, đúng Theme.

**Independent Test**: như spec.md US3.

### Tests cho User Story 3

- [x] T026 [P] [US3] Unit test F063-AC-18, F063-AC-20 (kiểm `sha256`, cache path, khóa texture `(sha256, scale, màu)`, lỗi/vượt `math_svg_max` → `speech_text`) — file: `src/game/tests/unit/learning/test_math_svg_cache.gd` — phải FAIL trước khi code — ✅ `test_math_svg_cache.gd` 9/9 pass (sha256 + cache `user://…/<sha256>.svg`, tải lại khi file hỏng, khối render payload → `cdn_base_url` + `math_ref`, texture theo `(sha256, scale, màu)`, sai sha256 / > `math_svg_max` / lỗi tải → null + `speech_text` + telemetry `math_svg_failed`)
- [x] T027 [P] [US3] Visual test F063-AC-19 (bộ công thức mẫu, TC-MATH-001) — file: `src/game/tests/visual/test_math_inline.gd` — ✅ `tests/visual/test_math_inline.gd` 4/4 pass headless (block căn giữa, pixel gạch phân số đúng màu Theme, scale DPI 2× → texture 2×, inline trong `RichTextLabel`, không ô nhập); ảnh chụp baseline màn player thuộc T035

### Implementation cho User Story 3

- [x] T028 [US3] `MathSvgCache`, `MathInline` (inline/block, màu Theme) — file: `src/game/scripts/learning/math_svg_cache.gd`, `src/game/scenes/learning/math/MathInline.tscn` — ✅ `math_svg_cache.gd`, `scenes/learning/math/MathInline.tscn` (+ `math_inline.gd`, `append_to` cho inline), dùng trong `RichContentView`, nút lựa chọn (icon), gợi ý, phản hồi, giải thích

## Phase 6: User Story 4 — Màn kết quả học tập (Priority: P2)

**Goal**: kết quả học tập tách phần thưởng, theo grade band.

**Independent Test**: như spec.md US4.

### Tests cho User Story 4

- [x] T029 [P] [US4] Scene test F063-AC-21, F063-AC-22 (2 vùng; rewards rỗng → ẩn; `g1_3` không thang 10; không có so sánh/nhận xét) — file: `src/game/tests/scene/learning/test_activity_result.gd` — phải FAIL trước khi code — ✅ `test_activity_result.gd` (AC-21/22: 2 vùng, phần thưởng chỉ từ server và ẩn khi rỗng, `g1_3` "⭐ Đúng x/y câu" không thang 10, không chữ so sánh/nhận xét giáo viên kể cả khi payload có trường lạ) — 9/9 pass cùng T030
- [x] T030 [P] [US4] Scene test F063-AC-23, F063-AC-24 (`results_later`; gợi ý → `startAdHocAttempt` có `recommendation_id`) — file: `src/game/tests/scene/learning/test_activity_result.gd` — ✅ `test_activity_result.gd` (AC-23: `result_release = manual` → `results_later`, 0 lần gọi review ngay sau nộp; mở lại attempt chưa công bố → review đúng 1 lần; AC-24: nút gợi ý → `startAdHocAttempt` có `recommendation_id`, `source.question_set_id`, key v7)

### Implementation cho User Story 4

- [x] T031 [US4] `ActivityResult` + `LearningService.review()` — file: `src/game/scenes/learning/ActivityResult.tscn`, `src/game/scenes/learning/activity_result.gd` — ✅ `ActivityResult.tscn` (+ `activity_result.gd`), `LearningService.review()`/`practice_args()`/`last_rewards`; luồng `_show_results` trong `ActivityHost`

## Phase 7: User Story 5 — Phiên bản client và loại chưa hỗ trợ (Priority: P2)

**Goal**: không crash với loại/dạng chưa hỗ trợ.

**Independent Test**: như spec.md US5.

### Tests cho User Story 5

- [x] T032 [P] [US5] Scene test F063-AC-25, F063-AC-26 (registry thiếu loại, `min_client_version` cao, `422 ACTIVITY_TYPE_NOT_SUPPORTED`, item `type` lạ → màn cập nhật + telemetry) — file: `src/game/tests/scene/learning/test_update_required.gd` — phải FAIL trước khi code — ✅ `test_update_required.gd` 9/9 pass (loại không có renderer, `activity_type` của intent kiểm trước khi start — 0 lời gọi, `min_client_version` 9.0.0 > 1.2.3, map manifest, `422 ACTIVITY_TYPE_NOT_SUPPORTED` → màn cập nhật + nút + telemetry `activity_update_required` với `activity_type`; "Quay lại" đóng và resume world; item `type` lạ / widget lạ → thông báo trong item, thoát → pause)

### Implementation cho User Story 5

- [x] T033 [US5] `UpdateRequired` + kiểm phiên bản theo `ActivityRender.min_client_version` và manifest — file: `src/game/scenes/learning/UpdateRequired.tscn`, `src/game/scripts/learning/activity_renderer_registry.gd` — ✅ `UpdateRequired.tscn` (+ `update_required.gd`, nút mở `store_url` qua `AuthService.open_store`), `ActivityRendererRegistry.check()` theo `ActivityRender.min_client_version` + `LearningService.activity_min_client_versions` (điểm nạp manifest, Clarifications 2026-11-20)

## Phase 8: Polish & Cross-Cutting

- [ ] T034 [P] Benchmark/đo activity player trên DEV-AND-MID1 (FPS, mở ≤ `load_time`, TC-PERF-020) — file: `src/game/tests/perf/activity_player_benchmark.gd` — **chưa làm**: cần thiết bị lab DEV-AND-MID1 (F133); bằng chứng hiện có: thế giới tạm dừng khi mở player (`test_activity_host.gd`), đồng hồ 1 lần/giây (P-6), telemetry `load_time` `activity_open`
- [x] T035 [P] Visual `vi`/`en`/`xx-PS` cho player, câu hỏi, kết quả (TC-I18N-006) — file: `src/game/tests/visual/learning_screens.gd` — ✅ 2026-12-06 dùng công cụ chụp có sẵn `tools/capture_screens.gd` (đã có các màn player, không viết `learning_screens.gd` riêng): 13 màn (`activity`, `activity_selected`, `activity_feedback`, `activity_incorrect`, `activity_hint`, `activity_multiple`, `activity_true_false`, `activity_fill_blank`, `activity_numeric`, `activity_matching`, `activity_ordering`, `activity_drag_drop`, `result`) × vi/en/xx-PS, `g1_3`, 1280×720, renderer `gl_compatibility` → 39 ảnh `screenshots/`, đã xem từng ảnh: không chồng/cắt chữ ở cả xx-PS (chuỗi dài nhất), thẻ đáp án lớn có số + màu, phản hồi đúng/chưa đúng có icon + chữ, Mây + Gợi ý rõ; ghi chú không chặn: công thức SVG trong ảnh là chữ thay thế (fixture không có CDN), bàn phím số đặt chữ "quả" sát phím 1
- [ ] T036 Chạy [quickstart.md](quickstart.md) trên backend thật (sau F030, F032 Done) và ghi bằng chứng — file: `specs/063-activity-player/quickstart.md` — **2026-12-08 sửa client sau lượt 6 (chờ chạy lại trên stack, [quickstart §5](quickstart.md#5-bằng-chứng-chạy-trên-backend-thật-2026-12-06)):** cân đã chấm 640×360 trong cửa sổ (`test_balance_board_layout.gd::test_graded_balance_keeps_the_player_inside_the_window`); đề hai câu + công thức vừa điện thoại, sau khi chấm ô đã chọn/ô đúng luôn thấy, bong bóng gợi ý trải hàng (`test_inline_math_phone_fit.gd`); `409 ANSWER_LIMIT_REACHED` lời riêng + "Tiếp" (`test_activity_host.gd::test_answer_limit_reached_says_so_and_moves_on`) — **2026-12-08 lượt 6 (stack `6916f0db`, [quickstart §5](quickstart.md#5-bằng-chứng-chạy-trên-backend-thật-2026-12-06)):** HTTP ADR-0111 `inline-math` ✅ (mọi chữ học sinh có `[[math:…]]`/`[[math-block:…]]` + bảng, 0 LaTeX, 5/5 SVG `200` sha khớp; `hints_used` review 0 ≠ 2 — stack có trước `08c70538`); Godot `inline_math` 9/9 ở 1280×720/844×390/640×360 sau sửa client (công thức vẽ hai lần khi ô vẽ lại — `test_math_text.gd::test_a_stale_fill_adds_no_formula_after_a_refill`); `balance` chấm đúng ở 3 cửa sổ nhưng ❌ 640×360 sau khi chấm trình phát lệch ngang ra ngoài cửa sổ (chưa sửa) — T036 còn mở (+ 6, 12, Android) — **2026-12-08 sửa client điện thoại (chờ chạy lại trên stack):** đáp án dài chữ + công thức giữ một hàng, chữ xuống dòng không cắt (`test_choice_phone_row.gd`); `balance_scale` bố cục bên, cả cân thấy ngay trên điện thoại (`test_balance_board_layout.gd`); thêm cửa sổ 640×360 — **2026-12-08 lượt 2 (điện thoại nhỏ):** 640×360 cân dưới thẻ câu hỏi, cả cân + khay thấy ngay (`test_balance_board_layout.gd`); chữ thẻ đáp án tối đa 2 dòng, 1×4 không đủ thì 2×2, ≤ 4 đáp án vừa bảng không "Xem thêm" ở 640×360/740×360/844×390 (`test_choice_phone_row.gd`) — **2026-12-07 seed cho chỗ giữ chỗ:** quiz `inline-math` (câu `devseed-pl-i1`, công thức viết trong văn bản) + bài "[DEV] Công thức trong câu chữ (bản mới nhất)" và bước `inline_math` của `live_world.gd` (quickstart §6) — chờ chạy `make seed-content` + bước đó trên stack — **2026-12-07 sửa client (chờ chạy lại trên stack):** #3 phương án chỉ là công thức vẽ to `formula_scale` × cỡ chữ thẻ, không kèm chữ đọc, kể cả ô dựng ngoài cây (`test_inline_math.gd::test_formula_only_tiles_draw_the_formula_big_without_speech_text`, mọi khối); `balance_scale` dòng trạng thái trên hình cân, cân vừa bảng 1280×720 (`test_balance_board_layout.gd`, 1280×720/844×390/740×360 × 4 khối) — **2026-12-07 lượt 5 (stack `1f38ec48` có ADR-0111, [quickstart §5](quickstart.md#5-bằng-chứng-chạy-trên-backend-thật-2026-12-06)):** HTTP học sinh (start/get/hints/answer/submit/review/getLesson) 0 LaTeX, 9 khối `math` có `svg_url` + `speech_text`, 9/9 SVG `200` sha khớp; seed không có công thức trong văn bản nên chỗ giữ chỗ `[[math:…]]` chưa kiểm được trên stack; Godot: công thức khối đúng chỗ giữa đoạn ✅, phương án chỉ là công thức vẫn ❌ (SVG ~10 px + chữ dự phòng, `_make_choice`/`_load_icon` không đổi bởi `c7a8ea98`) — T036 còn mở — **2026-12-06 lượt 4 (stack dựng lại `2d6bb18e`, [quickstart §5](quickstart.md#5-bằng-chứng-chạy-trên-backend-thật-2026-12-06)):** 3 ✅ công thức trong đề + ví dụ mẫu (`svg_url` `/ew-media-public/math/…` `200`) nhưng ❌ client: phương án công thức hiện SVG ~10 px + chữ dự phòng (`question_renderer_base.gd` `_make_choice`/`_load_icon`), 5 ✅ (nút + overlay F149), 9 ✅ backend `result_release = manual`, 10 ✅ `translation_missing`, câu `balance_scale` ✅ (server phát lại action log, chấm đúng); T036 còn mở: 3 phương án công thức (client), 6, 12, Android — **2026-12-06 lượt 3 (client Godot thật nối stack `bd992c90`, [quickstart §5](quickstart.md#5-bằng-chứng-chạy-trên-backend-thật-2026-12-06)):** 2 ✅ PC (9/11 dạng), 4 ✅, 5 ✅ phản hồi phương án + nút + ref + getLesson 200 (nội dung overlay: tiêu đề + summary ✅ sau seed lesson v2 08:12 UTC, getLesson trace `99137979c581e4a4e510e064cf5de40b`; các bước (blocks) để F149), 3 ❌ backend (`svg_url` thiếu), 9 ✅ phía client sau 2 sửa test-first (chạy lại 06:28 UTC) nhưng backend vẫn thiếu `result_release` trong attempt, 10 ❌ backend (`translation_missing` luôn false) — 3, 9, 10 **đã sửa backend 2026-12-06** (Clarifications Session 2026-12-06), chờ rebuild `core-api` rồi chạy lại — 2026-12-06 phần tự động đã chạy trên stack ([quickstart §5](quickstart.md#5-bằng-chứng-chạy-trên-backend-thật-2026-12-06)): #1, #8, #11 ✅, #2/#7 một phần; còn #3–#6, #9, #10, #12 (cần nội dung DEV có công thức/gợi ý 2 cấp/feedback phương án, bài `manual`, cắt mạng, Android, bản thiếu renderer) — chạy tay

## OQ chốt 2026-11-20 (việc bổ sung)

Việc phát sinh khi owner chốt câu hỏi mở ngày 2026-11-20 (nguồn: Clarifications "Session 2026-11-20 (owner chốt)" của feature này hoặc feature ghi trong ngoặc). Chưa làm.

- [x] T037 **OQ chốt 2026-11-20** (OQ F062-2) `ActivityHost`/`LearningService` nhận intent `question_set_id` → `startAdHocAttempt` (`mode = assignment`); test với FakeHttp — file: `src/game/scripts/learning/learning_service.gd`, `src/game/tests/unit/learning/` — kiểm: `make godot-test` — cỡ S — ✅ `LearningService.start_request` (`question_set_id` → `startAdHocAttempt`, `source.kind = question_set`, mặc định `mode = assignment`) — `test_learning_service.gd::test_question_set_assignment_starts_an_ad_hoc_attempt`, `test_activity_host.gd::test_question_set_assignment_intent_uses_an_ad_hoc_attempt`

## Dependencies & Execution Order

- Setup → Foundational → US1 → (US2 ∥ US3) → US4 → US5 → Polish.
- T004 cần trước khi bỏ fallback ẩn/hiện nút Gợi ý theo lỗi; Bước 0 S1/S4 cần trước T018.
- F064, F065 dùng T005 (hợp đồng renderer) và T019 (renderer câu hỏi).

## Definition of Done

- [x] Mọi tiêu chí F063-AC-* có test pass (ghi mã test/TC) — 26/26 với FakeHttp + fixture hợp đồng (2026-11-20): AC-01 `test_learning_service`/`test_activity_host`; AC-02, AC-03 `test_question_renderers`, `test_attempt_fixtures`; AC-04 `test_voice_over`; AC-05, AC-08 `test_learning_service`, `test_activity_host`; AC-06 `test_pending_writes`, `test_activity_host`; AC-07 `test_learning_service_resume`, `test_activity_host`; AC-09 `test_activity_host`; AC-10, AC-11 `test_learning_errors`, `test_activity_host`; AC-12, AC-13 `test_question_input_limits`; AC-14 `test_feedback_strip`; AC-15, AC-16 `test_hint_panel`; AC-17 `test_worked_example`; AC-18, AC-20 `test_math_svg_cache`; AC-19 `test_math_inline`; AC-21…24 `test_activity_result`; AC-25, AC-26 `test_update_required`
- [ ] `make godot-test`, `make design-tokens-check` xanh; integration với F030/F032 thật pass — GdUnit4 435 test (429 pass, 6 integration skip) + export check + design-tokens-check xanh (2026-11-20); integration thật T016 PASSED 2026-12-06; T036 phần tay còn mở; `make godot-test` toàn bộ chưa chạy lại trong lượt này (các suite liên quan exam/learning/core: 421 ca, 1 fail có sẵn `test_outline_style::test_tokens_hold_the_confirmed_values` không liên quan)
- [x] Constitution Check trong plan.md vẫn đạt; không mock trong đường chạy thật (R17) — mock chỉ ở `tests/fakes/` (TEST-ONLY) và Prism MOCK có nhãn
- [x] Tài liệu sở hữu, CHANGELOG cập nhật nếu có thay đổi — GODOT_ARCHITECTURE §4 (autoload #13), `src/game/README.md`, contracts §6, spec Clarifications 2026-11-20
- [x] Trạng thái feature trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật — `In progress` (chờ backend thật, thiết bị lab)
