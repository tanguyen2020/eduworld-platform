# Tasks: F149 — Ví dụ mẫu giải từng bước tới tay học sinh: `getLesson` trả khối `worked_example` an toàn hiển thị và overlay Godot từng bước

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md) · **Prerequisites**: F024, F027, F030, F031, F063 · ADR-0043, ADR-0044, ADR-0055

Quy ước: test của mỗi story viết trước phần code của story và phải FAIL trên code hiện tại (constitution điều IX), ghi lần FAIL đầu vào bảng Bằng chứng; read model/FakeHttp giả gắn nhãn TEST FAKE (R17); không sửa `src/cms/**`; client Godot chỉ bắt đầu khi không có agent khác đang sửa `src/game/scenes/learning/` (rebase lên `main` mới nhất trước T011).

## Phase 1: Setup

- [x] T001 Worktree riêng, `npm ci --prefix scripts`, Godot `--import` hai lần; xác nhận hiện trạng: `Lesson` không có khối, `AnswerFeedback` không có `block_id`, overlay chỉ tiêu đề + `summary`; chạy quickstart bước 1 (đếm câu trỏ learning material) — file: `specs/149-worked-example-steps/quickstart.md` — ✅ 2026-12-07 (rà soát): setup xong cùng 10816287 (backend) và 5e829fac (client Godot, đã `--import`); hiện trạng xác nhận như bảng bằng chứng; đếm câu trỏ learning material trên DB thật chuyển sang T023

## Phase 2: Foundational (chặn mọi user story)

- [x] T002 Contract (cộng thêm, không breaking) theo [contracts §6](contracts/README.md#6-delta-cần-thực-hiện): `Lesson.worked_examples`, `WorkedExampleView`, `DisplayRichContent`, `AnswerFeedback.worked_example_block_id`, example `getLesson` + `ActivityResponseResult`; `node scripts/openapi/split-public.mjs`; kiểm `make specs-lint`, `node scripts/specs/check-enums.mjs`, `make specs-breaking` (0 breaking) — file: `specs/openapi/eduworld-api.v1.yaml`, `specs/openapi/modules/learning.v1.yaml` — F149-AC-07
- [x] T003 `make gen MOD=learning`, `make gen-check MOD=learning`; thêm `'Lesson'` vào danh sách của `src/game/tools/gen_fixtures.mjs`, chạy lại (sinh `openapi/Lesson.json`, cập nhật `ActivityResponseResult.json`, `AttemptReview.json`, `manifest.json`), `--check` sạch — file: `src/backend/modules/learning/api/`, `src/game/tools/gen_fixtures.mjs`, `src/game/tests/fixtures/contract/` — F149-AC-07

**Checkpoint**: contract và mã sinh khớp; fixture game có `Lesson` với ví dụ mẫu.

## Phase 3: User Story 1 — Server giao ví dụ mẫu từng bước, không lộ đáp án (Priority: P1) 🎯 MVP

**Goal**: `getLesson` trả `worked_examples[]` an toàn hiển thị; `AnswerFeedback` có `worked_example_block_id`.

**Independent Test**: như spec.md.

### Tests cho User Story 1

- [x] T004 [P] [US1] Unit domain F149-AC-01, F149-AC-02, F149-AC-04: `TestWorkedExamples` — body mẫu (rich_text, worked_example ×2 có `objective_ids`, `audio_ref`, `math`, khối activity) → đúng 2 ví dụ theo thứ tự, bước giữ thứ tự, không `objective_ids`/khối khác; body không có ví dụ → rỗng; body hỏng → lỗi; `MediaKeys` gom `audio_ref`/`media_ref` không trùng — file: `src/backend/modules/learning/internal/domain/lesson/worked_examples_test.go` — phải FAIL
- [x] T005 [P] [US1] Unit query F149-AC-01, F149-AC-02, F149-AC-03, F149-AC-04, F149-AC-05: `Lessons.Get` với read model giả (TEST FAKE): ví dụ của version ghim (session) khác version phát hành; khối `math` thành `math_ref` + `speech_text`, không `latex`; asset `ready` có URL ký (signer giả ghi TTL), asset chưa sẵn sàng bị bỏ; quét JSON không có khóa cấm; lesson không có ví dụ → không trường `worked_examples` — file: `src/backend/modules/learning/internal/application/query/lessons_test.go` — phải FAIL
- [x] T006 [P] [US1] Unit view F149-AC-06: `AnswerFeedback` sai + ref → `WorkedExampleBlockID = we_…`; đúng hoặc không ref → trống — file: `src/backend/modules/learning/internal/application/attemptview/view_test.go` — phải FAIL
- [x] T007 [US1] Integration F149-AC-01, F149-AC-03, F149-AC-04, F149-AC-05, F149-AC-06 (TC-LRN-001, TC-LRN-007, TC-TEN-001): `TestStudentLessonWorkedExamples` — publish lesson có 2 ví dụ (một có công thức + `math_assets`, một có `audio_ref` media `ready`) và câu hỏi trỏ ví dụ thứ hai; học sinh tenant A đọc (`worked_examples` đúng, URL có chữ ký), tenant B `404`, nhân sự bị từ chối; publish version 2 khi học sinh đã có lesson session → vẫn thấy ví dụ của version 1; trả lời sai → `worked_example_block_id`; xem lại activity cũng có — file: `src/backend/modules/learning/tests/integration/lesson_worked_examples_test.go` (mới) — phải FAIL

### Implementation cho User Story 1

- [x] T008 [US1] Domain `lesson.WorkedExamples`, kiểu `WorkedExample`/`Step`, `MediaKeys` (Go thuần, comment nguồn CONTENT_MODEL §9.2) — file: `src/backend/modules/learning/internal/domain/lesson/worked_examples.go`
- [x] T009 [US1] DTO `LessonView.WorkedExamples`, `WorkedExampleView`, `WorkedExampleStepView`; `query.Lessons.Get` trích → `mathx.Transform(…, false)` với `math_assets` của version → đọc asset qua port + `Signer` (TTL `media_signed_url_ttl` từ cấu hình) → view; thuộc tính span `worked_examples.count`; nối port trong `module.go` — file: `src/backend/modules/learning/internal/application/dto/lesson.go`, `src/backend/modules/learning/internal/application/query/lessons.go`, `src/backend/modules/learning/module.go`
- [x] T010 [US1] `attemptview.AnswerFeedback` điền `WorkedExampleBlockID`; DTO `AnswerFeedbackView` thêm trường — file: `src/backend/modules/learning/internal/application/attemptview/view.go`, `src/backend/modules/learning/internal/application/dto/attempt.go`
- [x] T011 [US1] Seed dev F149-AC-14: bước 1 của "worked-mul7" thêm khối `math` `7 \times 8` + `math_assets` (SVG đơn sắc đã có của quiz `formula-quiz`); `TestPlayerSeedFilesValid` kiểm công thức bước (dùng `checkFormulas`); `checkPlayerSeed` kiểm `worked_examples` tới `getLesson`; `TestDevSeedConverges` kiểm lần chạy lại chỉ thêm đúng một version lesson — file: `src/backend/modules/learning/seed/content/player_g3.dev.json`, `src/backend/modules/learning/internal/presentation/devseed/player_test.go`, `src/backend/modules/learning/tests/integration/devseed_player_test.go`, `src/backend/modules/learning/tests/integration/devseed_converge_test.go`
- [x] T012 [US1] Chạy lại: `go test ./modules/learning/...` (unit), integration T007 + `TestDevSeedContent` + `TestDevSeedConverges` (một tiến trình testcontainers, ≤ 6 core), `make lint MOD=learning`, `go vet -tags integration`, `make arch-check`; `go clean -cache` — file: `src/backend/modules/learning/`

**Checkpoint**: backend giao ví dụ đúng version, không lộ đáp án; test US1 xanh.

## Phase 4: User Story 2 — Overlay Godot hiện ví dụ từng bước (Priority: P1)

**Goal**: overlay mở đúng ví dụ, từng bước với "Tiếp"/"Đóng", công thức SVG, lồng tiếng `g1_3`, trạng thái chưa xem được.

### Tests cho User Story 2

- [x] T013 [P] [US2] Unit model F149-AC-08: parse fixture `Lesson.json`; `WorkedExample.pick` khớp `id`, không khớp → đầu tiên, danh sách rỗng → `null`; `media_url` — file: `src/game/tests/unit/learning/test_worked_example_model.gd` — phải FAIL
- [x] T014 [P] [US2] Scene F149-AC-08, F149-AC-09, F149-AC-10, F149-AC-12: mở theo `worked_example_block_id`; "Bước 1/3", "Tiếp" ×2 cộng dồn + cuộn, hết "Tiếp", hiện `self_explain_prompt`, "Đóng" phát `closed`; khối `math` vẽ bằng `MathSvgCache` (FakeHttp SVG); lesson không ví dụ → tiêu đề + `summary`; `getLesson` `404` → `ui.worked_example.unavailable`, 0 request thử lại; FakeHttp ghi nhận chỉ một request `getLesson` — file: `src/game/tests/scene/learning/test_worked_example.gd` — phải FAIL
- [x] T015 [P] [US2] Scene F149-AC-11: khối `g1_3` tự phát audio bước mới (VoiceOverPlayer, stream giả TEST FAKE), bước mới dừng audio cũ, đóng dừng audio; `g8_9` không tự phát, nút loa có khi có audio; tắt tiếng → chữ + icon — file: `src/game/tests/scene/learning/test_worked_example_voice.gd` — phải FAIL

### Implementation cho User Story 2

- [x] T016 [US2] Model `WorkedExample` + `response_result.gd` đọc `worked_example_block_id`; `feedback_strip.gd` phát signal kèm block id — file: `src/game/scripts/learning/models/worked_example.gd`, `src/game/scripts/learning/models/response_result.gd`, `src/game/scenes/learning/feedback_strip.gd`
- [x] T017 [US2] `WorkedExampleOverlay.tscn` + `worked_example_overlay.gd`: đề bài (`RichContentView`), danh sách bước, nhãn bước, "Tiếp" (`ui.activity_player.next`), "Đóng" (`ui.common.close`), `self_explain_prompt`, `VoiceOverPlayer`; trạng thái chưa xem được; `activity_host.gd` truyền block id, mở trạng thái lỗi khi `get_lesson` rỗng; chỉ Theme/token (theme type variation có sẵn), không chuỗi cứng — file: `src/game/scenes/learning/WorkedExampleOverlay.tscn`, `src/game/scenes/learning/worked_example_overlay.gd`, `src/game/scenes/learning/activity_host.gd`
- [x] T018 [US2] Khóa dịch `ui.worked_example.problem` ("Đề bài"), `ui.worked_example.step` ("Bước {n}/{total}"), `ui.worked_example.think` ("Em thử nghĩ:"), `ui.worked_example.unavailable` ("Ví dụ này chưa xem được. Em quay lại sau nhé!") bản `vi`, `en`, `xx_PS` + `messages.pot` — file: `src/game/locale/vi.po`, `src/game/locale/en.po`, `src/game/locale/xx_PS.po`, `src/game/locale/messages.pot` — F149-AC-13
- [x] T019 [US2] Chạy lại: `make godot-lint`, `make godot-test` (F063 + F149) — file: `src/game/`

**Checkpoint**: overlay từng bước kiểm độc lập được với FakeHttp + fixture hợp đồng.

## Phase 5: Polish & Cross-Cutting

- [x] T020 [P] Tài liệu sở hữu: CONTENT_MODEL §9.2 (giao cho học sinh qua `getLesson.worked_examples`, công thức như render payload, không `objective_ids`; [Proposed] ghi nhãn), STUDENT_GAME_UX_LEARNING §4.8 (overlay từng bước, cộng dồn, "Em thử nghĩ:", chưa xem được), GODOT_ARCHITECTURE §6.2 nếu liệt kê thành phần player; ngày cập nhật đầu file — file: `docs/02-learning/CONTENT_MODEL.md`, `docs/05-ux/STUDENT_GAME_UX_LEARNING.md`, `docs/08-game-client/GODOT_ARCHITECTURE.md`
- [x] T021 [P] CHANGELOG (một dòng `### Added` của `[Unreleased]`) + trạng thái F149 trong CODE_PLAN; F063 quickstart kịch bản 5 trỏ F149 — file: `CHANGELOG.md`, `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`, `specs/063-activity-player/quickstart.md`
- [x] T022 Ảnh F149-AC-15 (`tools/capture_screens.gd`, màn overlay bước 1/bước cuối/chưa xem được, 844×390 + 1280×720, `g1_3`/`g6_7`/`g8_9`, `vi`/`en`/`xx_PS`), tự xem và sửa lỗi hiển thị; ảnh chọn lọc vào `specs/149-worked-example-steps/screenshots/` — file: `src/game/tools/capture_screens.gd`
- [x] T023 Chạy [quickstart.md](quickstart.md) trên stack local (9 kịch bản, F149-AC-16), ghi bằng chứng (trace_id, số câu trỏ learning material) — file: `specs/149-worked-example-steps/quickstart.md` — ✅ 2026-12-06 lượt 2 (stack `2d6bb18e`): 9/9 kịch bản, công thức SVG hiện từ `/ew-media-public/math/`, 0 câu trỏ learning material ([quickstart §4](quickstart.md#4-bằng-chứng-cần-nộp))
- [x] T024 Kiểm toàn bộ: `node scripts/specs/check-features.mjs`, `node scripts/specs/check-cross-features.mjs`, `node scripts/docs/check-links.mjs`, `node scripts/docs/build-rtm.mjs --check`, `make specs-breaking` — file: `specs/149-worked-example-steps/tasks.md` — ✅ 2026-12-06: check-features 0 lỗi, check-cross-features 0 lỗi, check-links 0 hỏng, build-rtm `--check` khớp, `specs-breaking.sh 9b3c7a0d` 0 breaking

## Dependencies & Execution Order

- Setup (T001) → Foundational (T002 → T003) → US1 (T004–T012) → US2 (T013–T019) → Polish (T020–T024).
- Trong US1: T004–T007 đỏ trước T008–T010; T011 sau T009 (cần `worked_examples` để kiểm seed). US2 cần fixture của T003 và trường `worked_example_block_id` của T010 (client chạy được với fixture trước khi backend xong).
- Không facade/event nên không có thứ tự module nhận → module gọi.

## Definition of Done

- [x] Mọi tiêu chí F149-AC-01…F149-AC-16 có test/bằng chứng pass (ghi mã test/TC) — ✅ 2026-12-06: AC-01…AC-15 bằng test T004–T019, T022; AC-16 chạy thật T023 lượt 2
- [x] `go test` learning (unit + integration liên quan), `make gen-check`, `make specs-lint`, `make specs-breaking`, `make godot-lint`, `make godot-test` xanh — ✅ theo bảng bằng chứng T002, T003, T007, T011, T012, T019, T024
- [x] Constitution Check trong plan.md vẫn đạt; không mock trong đường chạy thật (R17) — ✅ chạy thật T023 trên stack thật; bước `step_f149` là driver TEST-ONLY trong `tools/` (không vào bản build)
- [x] Tài liệu sở hữu (CONTENT_MODEL §9.2, STUDENT_GAME_UX_LEARNING §4.8), CHANGELOG cập nhật — ✅ 2026-12-07 (rà soát): CONTENT_MODEL §9.2, STUDENT_GAME_UX_LEARNING §4.8, CHANGELOG (2026-12-06)
- [x] Trạng thái feature trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật — ✅ 2026-12-06 Done

## Bằng chứng

| Task | Lệnh | Kết quả |
|---|---|---|
| T001 | worktree `feat/f149-worked-example-steps`, `npm ci --prefix scripts`, `pnpm install` (frontend, chỉ để sinh `schema.gen.d.ts`) | Hiện trạng xác nhận: `Lesson` không có khối, `AnswerFeedback` không có `block_id`. **Chưa làm** (lượt backend 2026-12-06, không chạy stack): Godot `--import` (client), quickstart bước 1 (đếm câu trỏ learning material cần DB thật) — để T023 |
| T002 | `split-public.mjs` + `--check`, `check-maxlength` (0 vi phạm), `check-enums` (0 lỗi), `validate-schemas` (0 lỗi), `check-client-authoritative`, `node --test specs/spectral-functions/` (6/6), `bash scripts/ci/specs-breaking.sh origin/main` | xanh; **0 breaking**. Khác contracts §6 (ghi lại ở contracts/README, data-model): `title` là i18nText (`oneOf` chuỗi/`{vi,en}` ≤ 1000) thay `LearningName` (255, không nhận chuỗi thuần), `media` `maxItems: 50`, `DisplayRichContent.blocks` `maxItems: 100` |
| T003 | `gen-op-meta.mjs` (+ `--check` của portal 4 bước), Postman `specs/postman/video-lesson/generate.mjs` (+ `--check`), `gen_fixtures.mjs` thêm `'Lesson'` (+ `--check`: 294 file); facadegen/allowedcallers/archgen/routematrix không đổi (không spec internal mới) | xanh; sinh mới `openapi/Lesson.json`, cập nhật `ActivityResponseResult.json`, `AttemptReview.json`, `manifest.json`, `schema.gen.d.ts`, collection Postman |
| T004 | `go test ./modules/learning/internal/domain/lesson/` | đỏ: `undefined: DisplayExamples` (build failed) → xanh. Hàm tên `DisplayExamples` (plan ghi `WorkedExamples`: trùng tên kiểu `WorkedExample` có sẵn) |
| T005 | `go test ./modules/learning/internal/application/query/ -run Lesson` | đỏ: `unknown field Media in struct literal of type Lessons` → xanh 4/4 (`TestGetLessonWorkedExamples`, `…OfThePinnedVersion`, `…WithoutWorkedExamples`, `TestGetLessonRefusesStaff`) |
| T006 | `go test ./modules/learning/internal/application/attemptview/` | đỏ: `got.WorkedExampleBlockID undefined` → xanh |
| T007 | `tc-lock.sh run f149 -- go test -tags integration -run TestStudentLessonWorkedExamples` | xanh (48.9 s) sau các lần sửa test: media chưa ready bị submit_review chặn → asset xóa mềm sau publish; lesson khối 4 (khối 1–3 đòi audio mọi bước); env `withMedia` để `math_assets` lưu `svg_asset`; câu hỏi tạo khi v1 còn hiện hành. Lần đỏ đầu không ghi riêng (code đã viết trước khi test integration chạy được) |
| T011 | `go test ./modules/learning/internal/presentation/devseed/` với seed cũ / mới; integration `TestDevSeedContent`, `TestDevSeedConverges` | seed cũ: đỏ `worked example we_mul7_add: 3 steps and a self_explain_prompt` → seed mới xanh; integration xanh (45.3 s, 118.6 s): lần chạy lại trên stack giả lập cũ tạo đúng 1 version lesson (cùng câu hỏi + quiz: 15 lệnh ghi như trước), lần ba 0 ghi |
| T012 | `go test ./modules/learning/...` (unit), integration `TestAttemptWorkedExampleRef` + `TestLessonCompletion` + 3 test trên, `go vet -tags integration ./modules/learning/...`, golangci-lint (2 config), ewlint, arch | xanh: unit 63 gói `ok`, 0 FAIL; integration `TestAttemptWorkedExampleRef` 14.6 s, `TestLessonCompletion` 110.7 s; golangci-lint 2 config 0 issue; ewlint, `go vet -tags integration` sạch; archgen 0 vi phạm, routematrix 0 lỗi |
| T013–T015 (đỏ) | GdUnit `test_worked_example_model.gd`, `test_worked_example.gd`, `test_worked_example_voice.gd` trên code cũ | đỏ: model `Parse Error: Could not find type "WorkedExample"`; scene 7/8 FAILED (chỉ `test_no_reference_hides_the_button` qua), voice 5/5 FAILED |
| T013–T018 | Godot 4.7.2 `--import` (worktree `feat/f149-client`), GdUnit 3 suite F149 | xanh 19/19 (model 6, scene 8, voice 5). Ghi chú: `LearningFixtures.lesson_with_examples()` (TEST FAKE) trỏ `math_ref` của fixture hợp đồng (hash giả) sang SVG test đã commit để `MathSvgCache` kiểm sha256; `get_lesson` lỗi `404` không còn xóa attempt đang làm (trước đây `_failed` xóa) |
| T019 | GdUnit `tests/unit/learning`, `tests/scene/learning`, `tests/contract/learning`, `tests/integration/learning`, `tests/unit/minigames`; `tests/tools`; `check_typed`, `lint_layers`, `lint_signals`, `lint_theme_overrides`, `lint_physics_layers`, `extract_pot --check`, `pseudo_locale --check` | 290 test, 0 lỗi, 0 fail, 2 skipped (có sẵn); tools 11/11; mọi lint exit 0 (gdlint không cài trên máy này) |
| T020 | STUDENT_GAME_UX_LEARNING §4.8 + bảng khóa dịch, GODOT_ARCHITECTURE §6.2 + cây thư mục (CONTENT_MODEL §9.2 đã làm ở lượt backend) | xong |
| T022 | `capture_screens.gd` màn `worked_example_step1`, `worked_example_last`, `worked_example_unavailable` × 844×390, 740×360, 1280×720 × `g1_3`, `g8_9` + `g6_7` (844×390, 1280×720) (`vi`; thử thêm `en`, `xx_PS` ở 844×390), Compatibility/OpenGL3 | 24 ảnh trong `screenshots/`, tự xem từng ảnh. Sửa sau khi xem: "chưa xem được" lúc đầu là thẻ lớn trống → thẻ nhỏ giữa màn có Mây động viên; ở 740×360 thẻ nhỏ cắt chữ → thẻ nhỏ không cuộn, cao theo nội dung; chữ bước nhỏ, mảnh → `InstructionLabel` (đậm); icon "Tiếp" không thấy → `next_light.svg`. Ghi nhận: SVG công thức trong ảnh là SVG test (phân số 3/4 không chữ số) — công thức thật xem ở chạy thật T023; `xx_PS` trong ảnh rơi về `en` (capture không bật pseudo-locale), khóa `xx_PS` có và `pseudo_locale --check` xanh |
| T023 (một phần) | `live_world.gd --steps=hub,f149` (bước TEST-ONLY `step_f149`) trên stack local 2026-12-06 11:47–11:51 UTC, `hs.an.3a` (mật khẩu 1 lần 11:47:58, sau đó refresh token) | lượt 2: 6/8 `LIVE_CHECK ok`; 2 FAIL: công thức SVG `404` ở `http://localhost:8090/math/<sha>.svg` (lỗi backend/CDN F063 #3, tệp có ở `/ew-media-public/`) và yêu cầu ngoài `getLesson` là `POST /game/telemetry` báo SVG lỗi (bước chạy nay bỏ qua telemetry). Chi tiết + trace_id: [quickstart §4](quickstart.md#4-bằng-chứng-cần-nộp). T023 còn mở: công thức SVG trên stack, bước 1, 3, 6, 8 |
| T023 (lượt 2) | `live_world.gd --steps=f149,f071_etag,balance` (1280×720), `--steps=f149 --opt.window=844x390`, `hs.dung.7a` `--steps=f149_other_tenant`, `cm.noidung` portalLogin + getLesson, SQL chỉ đọc, `seed-content` chạy lại (stack `2d6bb18e`, 2026-12-06 23:30–23:51 UTC) | `LIVE_CHECK` 8/8 + 8/8 + 1/1 ok; staff `403`/`400`; 0 câu trỏ learning material; seed `published_now=0`, `created_now=0` → 9/9 kịch bản ([quickstart §4](quickstart.md#4-bằng-chứng-cần-nộp)) |
| T024 | `node scripts/specs/check-features.mjs`, `check-cross-features.mjs`, `node scripts/docs/check-links.mjs`, `build-rtm.mjs --check`, `bash scripts/ci/specs-breaking.sh 9b3c7a0d` (qua `tc-lock.sh`) | xanh: 0 lỗi (11 + 1 cảnh báo có sẵn), 0 link hỏng, RTM khớp, 0 breaking so với trước F149 |
