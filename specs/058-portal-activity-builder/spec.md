# Feature Specification: F058 — Workspace B — Learning Activity Builder (quiz, interactive_exercise, video_lesson), UI re-evaluate

**Feature Branch**: `058-portal-activity-builder` · **Created**: 2026-11-16 · **Status**: Ready · **Module**: `src/cms/frontend/apps/portal` (workspace `content-studio`) + `src/cms/frontend/packages/ops-ui` · **Mốc**: M-C3 · **Phụ thuộc**: F030, F031, F053, F065
**Input**: Learning Activity Builder của Learning Content Studio cho `quiz`, `interactive_exercise` (nguồn câu hỏi, chấm, phản hồi, hoàn thành) và Video Manager cho `video_lesson` (video, chương, phụ đề, câu hỏi chèn, nhánh, quy tắc hoàn thành), preview "như học sinh thấy", thao tác workflow trên một activity, và màn **Chấm lại hệ thống** (re-evaluate) từ trang version câu hỏi/activity. FR nguồn: FR-CNT-013, FR-EXR-008, FR-CMS-003, FR-CMS-006, FR-CNT-014, FR-CNT-010, FR-QB-003.

## Clarifications

### Session 2026-11-16

- Q: Permission của builder là `learning_content.write` (ADMIN_PORTAL §3.13) hay `learning_content.activity.write`? → A: Theo [ACTIVITY_ENGINE §13](../../docs/02-learning/ACTIVITY_ENGINE.md) và OpenAPI `createCmsActivity`: `learning_content.activity.write`; duyệt `learning_content.activity.review`; xuất bản `learning_content.publish`. Lệch ở ADMIN_PORTAL §3.13 ghi vào báo cáo.
- Q: Editor video thuộc F054 (theo Ngoài phạm vi của F065) hay F058? → A: F058 theo danh mục CODE_PLAN §4.
- Q: "Tạo bản nháp từ v{n}" cho activity dùng API nào? → A: Chưa có; thêm `createCmsActivityVersion` (delta, owner F030), cùng mẫu `createQuestionVersion`.
- Q: Xem số attempt bị ảnh hưởng trước khi chấm lại, theo dõi và lịch sử yêu cầu? → A: Chỉ có `createRegradeRequest`; thêm `previewRegradeRequest`, `getRegradeRequest` (đã ghi ở F031), `listRegradeRequests` (delta, owner F031).
- Q: Upload phụ đề WebVTT dùng `MediaKind` nào? → A: `MediaKind` chưa có loại phụ đề; [Confirmed] thêm `subtitle` (delta, owner F027).
- Q: Chấm lại đề (`scope = exam_session`) có trong F058? → A: F058 làm hộp thoại dùng chung nhận `scope`; chỉ gắn vào trang version câu hỏi/activity. Gắn vào màn đề/kết quả đề ngoài phạm vi (xem Ngoài phạm vi).

### Session 2026-11-17

- Q: Mã lỗi khi vượt phạm vi trường/môn của UserRole? → A: `403 PERMISSION_DENIED`; `FORBIDDEN_SCOPE` không phát và sẽ bị gỡ khỏi `ProblemCode` ([API_DESIGN §4.1](../../docs/07-backend/API_DESIGN.md), RB-113).

### Session 2026-11-20 (triển khai — điểm chưa chốt, mặc định [Confirmed])

- Q: `getCmsActivity` thiếu các trường builder phải sửa lại (mô tả, hướng dẫn, chủ đề, giới hạn giờ, công thức, tác giả, cờ được gán), autosave PATCH gửi lại toàn bộ `ActivityDefinitionInput` sẽ làm mất chúng? → A: [Confirmed] Delta (owner F030): `ActivityDefinition` thêm `description`, `instructions`, `topic_id`, `time_limit_seconds`, `reward_rule_id`, `math_assets`, `author_id`, `assigned` (nội dung platform với phiên tenant). Thuần bổ sung.
- Q: Dạng của `previewRegradeRequest` / `listRegradeRequests` (T006)? → A: [Confirmed] `POST /cms/learning/regrade-requests:preview` nhận đúng `RegradeRequestCreate`, trả `RegradeImpact {affected_attempts}`, không ghi gì (yêu cầu platform đếm mọi tenant qua `tenancy.Bypass(re_evaluation)`); `GET /cms/learning/regrade-requests?question_version_id|activity_version_id` (bắt buộc đúng một), mới nhất trước, ≤ 100, trong phạm vi người gọi. Thêm vào action `action.content_studio.regrade.request` của danh mục portal. Chưa thêm "trường version" vào `RegradeRequest` (đã có `question_version_id`/`activity_version_id`).
- Q: Component editor đặt ở `packages/ops-ui/src/activity-editor` (plan) hay trong portal? → A: [Confirmed] Trong `apps/portal/src/workspaces/content-studio/activities/` (cạnh `DocMetaFields`, `MediaPicker`, `QuestionPicker` của F053/F054 mà editor dùng lại); điểm cắm cho F066 là `editorRegistry.registerActivityEditor` thay vì package riêng. Form cấu hình là editor riêng theo loại + kiểm ajv bằng bản sinh của `specs/schemas/activities/*.schema.json` (`pnpm gen:schemas`), không phải form sinh hoàn toàn từ schema.
- Q: Preview video bằng HLS (`hls.js`)? → A: ~~[Confirmed] Bản này phát biến thể MP4 (đường "MP4 dự phòng" của F058-AC-21) … HLS chờ pipeline F027 sinh biến thể HLS (chưa có) — không thêm phụ thuộc.~~ **Thay bằng Session 2026-11-29 (T039):** pipeline F027 đã sinh `hls_360`/`hls_720` và CDN ký HLS private theo thư mục (2026-11-28), nên preview phát HLS; MP4 chỉ còn là đường dự phòng.
- Q: Cờ "video có lời" lưu ở đâu? → A: [Confirmed ở Assumptions] trạng thái form (không lưu); trang giữ cờ và chặn Gửi duyệt khi thiếu phụ đề `vi`.
- Q: Audio đọc hướng dẫn lớp 1–3 lưu ở đâu khi `ActivityDefinitionInput` chưa có trường (guard đọc `/instructions_audio_ref` của body)? → A: [Confirmed] Delta (owner F030): `ActivityDefinitionInput`/`ActivityDefinition` thêm `instructions_audio_ref` (Uuid, media audio) và `audio_exempt_reason` (≤ 255, chuỗi rỗng xóa); backend lưu `instructions_audio_ref` trong body activity và tính là media ref (kiểm `ready`/phạm vi như media khác). Portal chỉ khóa Gửi duyệt (không khóa lưu nháp) khi thiếu cả hai. Gỡ audio đã chọn chưa hỗ trợ (merge patch không nhận `null` cho Uuid) — chọn audio khác để thay.
- Q: Công thức trong activity? → A: [Confirmed] Như Lesson Builder (F054): công thức `\( … \)` trong mô tả, hướng dẫn và chuỗi của config được render bằng MathJax trong trình duyệt khi lưu, gửi `math_assets` (`math_id` = sha256 của `inline:` + LaTeX); chưa có MathText preview riêng trong trang.
- Q: Màn `menu.content_studio.regrade`? → A: [Confirmed] Màn tra cứu lịch sử theo mã version (câu hỏi/hoạt động) + trạng thái từng yêu cầu; tạo yêu cầu chỉ từ trang version (nút "Chấm lại hệ thống" trên trang câu hỏi/hoạt động đã xuất bản).

### Session 2026-11-28 (dev seed cho T047 — [Confirmed — owner "chốt hết"])

- Q: Seed cho E2E chấm lại (T047, US4)? → A: [Confirmed — owner "chốt hết"] `make seed-attempts` ([LOCAL_DEVELOPMENT §5.2](../../docs/11-operations/LOCAL_DEVELOPMENT.md#52-seed-mở-rộng-media-golden-dataset-make-seed-media-make-seed-attempts)) nạp câu platform `devseed-rg-q1` "[DEV] Chu vi hình vuông cạnh 4 cm là?" (`MATH.G3.GEO.PERIMETER`, gán `th-demo-a`): **version 1 cố ý sai đáp án** (`o_r2` = 8 cm) và được quiz "[DEV] Quiz chu vi (đáp án lỗi v1 — chấm lại)" ghim; **version 2 đã sửa** (`o_r1` = 16 cm) publish sẵn sau quiz (R11). Ba học sinh `hs.an.3a`, `hs.binh.3a`, `hs.chi.3b` đã làm qua bài giao "[DEV] Chu vi hình vuông (chấm lại)" (3 attempt graded, server chấm theo v1). E2E: `qlcm.truong.a` (tenant `th-demo-a`) mở version 1 → "Chấm lại hệ thống" → `use_new_key` + version 2 → `affected_attempts` = 3 → `completed`, `re_evaluated_attempts` = 3; `ad.truong.a` không thấy nút. Seed **không** tự tạo RegradeRequest; chạy E2E lần nữa cũng được (chỉ `409` khi một yêu cầu cùng version đang `queued`/`running`). Kịch bản "tạo v3 rồi mở v2" của US4 tương đương với v1/v2 của seed.

### Session 2026-11-28 (preview activity ở module learning — [Confirmed — owner "chốt hết"])

- Q: `createLearningPreviewSession` `content_type = activity` trả `422` (chỉ có preview câu hỏi) — preview activity trả gì? → A: [Confirmed — owner "chốt hết"] Module learning (owner F027-AC-16…19) mở preview của mọi version activity trong scope (kể cả nháp): `render` = `ActivityRender` như học sinh nhận (không nguồn câu hỏi, chấm, ngưỡng đạt) theo `display_language`, `items` = `QuestionRender` không đáp án của các câu **cố định** của version theo thứ tự (nguồn `questions`, mục cố định của bộ câu hỏi — version ghim, không thì version mới nhất —, câu chèn của video/audio, câu kết luận của mô phỏng); câu rút ngẫu nhiên lúc bắt đầu (`selection`, luật của bộ câu hỏi, nguồn của mini-game) **không** rút trong preview (an toàn nhất: không đọc pool theo tenant của phiên preview). "Thử làm" chấm server-side theo câu của vị trí. Không tạo attempt, learning event, XP, game session, outbox (chỉ phiên Valkey + bản ghi idempotency, ADR-0031). Tenant khác → 404, thiếu `learning_content.read` → 403. Test: integration `TestPreviewActivity` (FAIL `422` → PASS), E2E quickstart kịch bản 9 bỏ `fixme`.

### Session 2026-11-29 (preview HLS — T039, [Confirmed — owner "chốt hết"])

- Q: Nguồn phát của preview video? → A: [Confirmed — owner "chốt hết"] `HlsPreviewPlayer` chọn biến thể HLS cao nhất (`hls_720`, rồi `hls_360`) và phát bằng **trình phát HLS của trình duyệt** khi `canPlayType('application/vnd.apple.mpegurl')` khác rỗng (Safari, Chromium mới — không XHR liên origin, không cần CORS của CDN); trình duyệt có MSE nhưng không có HLS gốc (Firefox) dùng **hls.js 1.7.4** (bản light, tải lười trong chunk riêng, `enableWorker: false`, không log URL vì có token); không có HLS hoặc lỗi nghiêm trọng (mạng, CORS, codec) → biến thể MP4 (`mp4_720`); hết nguồn → thông báo lỗi. An toàn nhất: đường mặc định không phụ thuộc CORS của CDN, mã hls.js chỉ tải khi cần.
- Q: Giấy phép của hls.js? → A: [Confirmed — owner "chốt hết"] hls.js là **Apache-2.0** (không phải MIT) — giấy phép dễ dãi như các phụ thuộc runtime đã có của portal/ops-ui (`@mathjax/src`, `echarts`: Apache-2.0); ghim chính xác `1.7.4` (phát hành 2026-10-28) trong `apps/portal/package.json` + `pnpm-lock.yaml`. Nếu owner chỉ nhận MIT thì gỡ được mà player vẫn chạy (HLS gốc + MP4 dự phòng).
- Q: Dừng ở cue khi tua? → A: [Confirmed — owner "chốt hết"] Cue dừng khi **phát đi qua** thời điểm của nó (bước playhead ≤ 3 s) hoặc khi tua **đúng vào** thời điểm đó (nút chương bắt đầu ở 01:30); tua nhảy qua cue không dừng (preview của tác giả; luật tua của học sinh do client game + server). Khi dừng: ghim playhead đúng thời điểm cue, focus vào "Tiếp tục"; Tiếp tục (hoặc nút play gốc) không dừng lại ở cùng cue.
- Q: Khung cue hiện gì? → A: [Confirmed — owner "chốt hết"] Mã cue, thời điểm, cờ bắt buộc / cho bỏ qua sau khi sai; nút "Hiện câu hỏi (không có đáp án)" (action `action.content_studio.reviews.preview`) tạo **một** phiên `createLearningPreviewSession` của version **đã lưu** (`QuestionRender` không đáp án, không attempt — ADR-0031) và hiện câu có `question_version_id` của cue; activity chưa lưu hoặc câu chưa có trong version đã lưu → gợi ý lưu. Không gửi gì của bản nháp.
- Q: Phụ đề bật/tắt? → A: [Confirmed — owner "chốt hết"] Một `<track kind="subtitles">` cho mỗi phụ đề có biến thể `vtt`; nút chọn "Tắt / vi / en" đặt `TextTrack.mode` (`showing`/`disabled`) và theo menu phụ đề gốc; mặc định là phụ đề `is_default`. **Câu hỏi mở F058-HLS-1:** CDN local không trả CORS cho origin portal, nên chữ phụ đề liên origin và đường hls.js (Firefox) chỉ chạy khi CDN thêm `Access-Control-Allow-Origin` cho origin portal ([DEPLOYMENT §9](../../docs/11-operations/DEPLOYMENT.md#9-cdn-và-phân-phối-godot-client)); ngoài phạm vi T039 (không đổi `deploy/cdn`, không khởi động lại compose) — tới lúc đó hls.js rơi về MP4. **Đã đóng 2026-11-29 [Confirmed — owner "chốt hết"]:** CDN trả CORS cho đúng origin portal/bản Web (DEPLOYMENT §9), `<video crossorigin="anonymous">`; Playwright `activity-video-hls.spec.ts` 2/2 — không HLS gốc → hls.js phát HLS (playlist + segment `200` có CORS, dừng ở 01:30), phụ đề vi liên origin tải xong và hiện chữ cue; cả trên `vite preview` có CSP, không vi phạm CSP.

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — Soạn activity `quiz` và `interactive_exercise` (Priority: P1) 🎯 MVP

`cm.noidung` chọn loại `quiz` từ Activity Registry, nhập metadata (khối, môn, chủ đề, LO, độ khó), chọn nguồn câu hỏi (danh sách câu, bộ câu hỏi hoặc quy tắc chọn), cấu hình chấm, `FeedbackTiming`, quy tắc hoàn thành; bản nháp tự lưu. Sửa activity đã xuất bản tạo bản nháp mới.

**Why this priority**: Quest, bài giao, thử thách chỉ tham chiếu `activity_id` + version (FR-CNT-013); không có builder thì nhà trường không có hoạt động để giao (exit M-C3).

**Independent Test**: Tạo quiz 5 câu `single_choice` đã xuất bản cho LO "Bảng nhân 3", lưu → `getCmsActivity` trả config đúng schema; thêm câu `numeric` → bị chặn.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F058-AC-01 | KHI người dùng tạo activity, Portal PHẢI liệt kê loại từ `listActivityTypes` chỉ gồm bản ghi `status` ≠ `disabled` có editor trong bản portal hiện hành (`quiz`, `interactive_exercise`, `video_lesson`); HỆ THỐNG PHẢI không bao giờ hiển thị `written_response`, `speaking`, `project` | FR-CNT-013 · AC-EXR-008 · [ACTIVITY_ENGINE §12](../../docs/02-learning/ACTIVITY_ENGINE.md) | — |
| F058-AC-02 | Portal PHẢI sinh form cấu hình từ JSON Schema của loại (`schema_url`, `specs/schemas/activities/<type>.schema.json`), validate tức thời `required`/`maxLength`/`enum`/`minimum`/`maximum`, bắt buộc metadata `title`, `grade_levels`, `subject_id`, `objective_ids` (1–20), `difficulty` (1–5), `content_language`, rồi tạo bằng `createCmsActivity` kèm `Idempotency-Key` | FR-CNT-002 · FR-CMS-003 · [ACTIVITY_ENGINE §4](../../docs/02-learning/ACTIVITY_ENGINE.md) | — |
| F058-AC-03 | KHI chọn nguồn câu hỏi, Portal PHẢI hỗ trợ đủ `questionSource.kind`: `questions` (chọn câu `published` qua `searchQuestions`, tối đa `maxItems`), `question_set` (`listCmsQuestionSets`, ghim version hoặc "version hiện hành"), `selection` (chủ đề, LO, khoảng độ khó, loại câu, `count`); và chặn chọn câu có loại ngoài `allowed_question_types` của loại activity | FR-CNT-013 · [ACTIVITY_ENGINE §3](../../docs/02-learning/ACTIVITY_ENGINE.md) | TC-ACT-003 |
| F058-AC-04 | Portal PHẢI cho chọn `evaluation.strategies` chỉ trong `ActivityTypeInfo.evaluation_strategies`, nhập `max_score`, `pass_threshold`, `feedback.timing` theo enum `FeedbackTiming`, `completion_rule` và hiển thị ghi chú "Hoàn thành khác Đạt"; quiz tính giờ PHẢI nằm trong khoảng `timed.total_seconds` của schema | FR-EXR-008 · [ACTIVITY_ENGINE §7, §8.1](../../docs/02-learning/ACTIVITY_ENGINE.md) | — |
| F058-AC-05 | TRONG KHI soạn bản nháp, Portal PHẢI autosave bằng `updateCmsActivityDraft` kèm `If-Match` theo chu kỳ của `ContentEditorShell` (F053); NẾU nhận `412`/`409 CONTENT_VERSION_CONFLICT`, THÌ Portal PHẢI dừng autosave, giữ thay đổi cục bộ và cho tải bản mới, không ghi đè | FR-CMS-006 · ADR-0043 | TC-CNT-003 |
| F058-AC-06 | NẾU server trả `422 ACTIVITY_CONFIG_INVALID` hoặc `VALIDATION_FAILED`, THÌ Portal PHẢI ánh xạ `errors[].field` (JSON Pointer) về đúng ô và khóa Gửi duyệt tới khi hết lỗi | FR-CNT-013 · ADR-0048 | TC-ACT-003 |
| F058-AC-07 | KHI mở activity có version `published`, Portal PHẢI hiển thị chỉ đọc, không có nút Sửa, chỉ có "Tạo bản nháp từ v{n}" gọi `createCmsActivityVersion` (delta); NẾU lưu nhận `CONTENT_NOT_EDITABLE`, THÌ Portal PHẢI chuyển sang chỉ đọc | FR-CNT-004 · ADR-0015 · ADR-0043 | TC-ACT-005 |
| F058-AC-08 | Portal PHẢI dùng `MathInput`/`MathText` (F053) cho `instructions`, `description` và nhãn có công thức, gửi SVG + speech text trong `math_assets`; NẾU nhận `422 MATH_RENDER_FAILED`, THÌ Portal PHẢI tô đỏ đúng công thức lỗi | FR-CNT-017 · ADR-0055 | TC-UI-013 |
| F058-AC-09 | Portal PHẢI soạn `title`, `instructions` bằng `BilingualField` theo `content_language`; Ở NƠI activity có khối lớp 1–3, Portal PHẢI bắt buộc audio đọc hướng dẫn, khóa Gửi duyệt khi thiếu và hiển thị `422 AUDIO_REQUIRED` liệt kê trường thiếu | FR-CNT-018 · [CONTENT_MODEL §8.1](../../docs/02-learning/CONTENT_MODEL.md) | TC-CNT-010 |

---

### User Story 2 — Preview và workflow trên một activity (Priority: P1)

`cm.noidung` xem trước activity như học sinh thấy (vi/en), gửi duyệt; `cm.duyet` duyệt và xuất bản ngay (US-CMS-002).

**Why this priority**: Không có preview và đường xuất bản thì activity không tới được học sinh.

**Independent Test**: Preview quiz → network không có `answer_key`/`scoring_rule`; `cm.noidung` không thấy nút Duyệt trên activity của mình; `cm.duyet` duyệt + xuất bản → `current_published_version` = 1.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F058-AC-10 | KHI người dùng bấm Xem trước, Portal PHẢI gọi `createLearningPreviewSession` (`content_type = activity`, `version`, `display_language`) và hiển thị `render` + `items` bằng renderer web "như học sinh thấy", có công tắc vi/en; preview PHẢI không tạo attempt, learning event hay XP | FR-CNT-010 · US-CMS-002 · [ADMIN_PORTAL §5](../../docs/04-admin-portal/ADMIN_PORTAL.md) | — |
| F058-AC-11 | Chế độ "như học sinh thấy" PHẢI chỉ dùng dữ liệu của `LearningPreviewSession` (không có đáp án); đáp án, `options[].feedback`, gợi ý chỉ hiển thị trong panel tác giả đọc từ `getCmsActivity`/câu hỏi, không trong khung học sinh | FR-QB-003 · ADR-0016 | TC-LRN-012 |
| F058-AC-12 | KHI người dùng bấm Gửi duyệt / Duyệt / Từ chối / Xuất bản ngay, Portal PHẢI gọi `transitionContentVersion` (`content_type = activity`, `If-Match`, `Idempotency-Key`; lý do bắt buộc khi từ chối) hoặc `publishContentVersion` (`Idempotency-Key`, `change_note`); Portal PHẢI ẩn Duyệt/Từ chối khi thiếu `learning_content.activity.review` hoặc người dùng là tác giả version | FR-CMS-006 · FR-CNT-003 · [CONTENT_MODEL §6](../../docs/02-learning/CONTENT_MODEL.md) | TC-CMS-001…004 |
| F058-AC-13 | TRONG KHI loại activity có `status = preview` trong registry, Portal PHẢI cho lưu bản nháp nhưng khóa Xuất bản kèm cảnh báo "Loại chưa có renderer trên client hiện hành" và hiển thị `min_client_version`; NẾU server trả `422 ACTIVITY_TYPE_NOT_SUPPORTED`, THÌ Portal PHẢI hiển thị theo `code` | FR-EXR-015 · [ACTIVITY_ENGINE §12](../../docs/02-learning/ACTIVITY_ENGINE.md) | TC-ACT-004 |
| F058-AC-14 | KHI xuất bản activity đã có version publish, hộp thoại PHẢI nêu "học sinh đang làm giữ version cũ tới khi xong lượt; lượt mới nhận version mới"; bấm lại không tạo release thứ hai | FR-CNT-011 · ADR-0043 | TC-ACT-005 |

---

### User Story 3 — Video Manager cho `video_lesson` (Priority: P2)

Biên tập viên upload video, chia chương, gắn phụ đề vi/en, chèn câu hỏi tại 01:30, cấu hình tua và quy tắc hoàn thành, xem trước bằng trình phát web.

**Why this priority**: FR-CNT-014 ở P4 trong PRD nhưng F065 (M-C3) cần nội dung video do portal soạn.

**Independent Test**: Tạo video 4 phút có 2 chương, phụ đề `vi`, câu chèn bắt buộc tại 90 000 ms; preview dừng đúng mốc; đặt câu chèn ở 300 000 ms → bị chặn.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F058-AC-15 | KHI chọn video, Portal PHẢI cho chọn asset `kind = video` qua `listMediaAssets` hoặc upload mới (`presignMediaUpload`, cần `media.upload`), theo dõi `getMediaAsset` tới `ready`/`rejected`, lấy `duration_ms` từ asset (chỉ đọc); TRONG KHI asset chưa `ready`, Portal PHẢI khóa Gửi duyệt và hiển thị `VIDEO_NOT_READY`/`MEDIA_NOT_READY` theo `code` | FR-CNT-014 · FR-CNT-006 · [VIDEO_LEARNING §3](../../docs/02-learning/VIDEO_LEARNING.md) | TC-CNT-008 |
| F058-AC-16 | Portal PHẢI cho soạn `chapters[]` (tối đa `maxItems`) trên timeline với `start_ms < end_ms ≤ duration_ms`, không chồng lấn, tiêu đề song ngữ trong `maxLength`, gắn LO tùy chọn | FR-CNT-014 · [VIDEO_LEARNING §3](../../docs/02-learning/VIDEO_LEARNING.md) | — |
| F058-AC-17 | Portal PHẢI cho gắn `subtitles[]` (WebVTT, `language` theo pattern schema, đúng một `is_default`); Ở NƠI video được đánh dấu "có lời", Portal PHẢI bắt buộc phụ đề `vi` trước khi Gửi duyệt [Confirmed] | FR-CNT-014 · [ADMIN_PORTAL §3.13](../../docs/04-admin-portal/ADMIN_PORTAL.md) | TC-VID-004 |
| F058-AC-18 | Portal PHẢI cho chèn `embedded_questions[]` (tối đa `maxItems`) với `cue_id` duy nhất, `at_ms` trong `[0, duration_ms]`, câu hỏi chọn từ câu `published` (`content_version_id`), cờ `required`, `allow_skip_after_wrong`; NẾU mốc ngoài thời lượng, THÌ Portal PHẢI chặn lưu và báo đúng cue | FR-CNT-014 · AC-CNT-006 · [VIDEO_LEARNING §5](../../docs/02-learning/VIDEO_LEARNING.md) | TC-VID-001 |
| F058-AC-19 | KHI soạn video có nhánh, Portal PHẢI yêu cầu mỗi `branches[].options[]` (2–4 lựa chọn) trỏ `target_segment_id` tồn tại trong `segments[]` và ít nhất một segment `is_ending`; segment PHẢI dùng asset video `ready` | FR-CNT-014 · [VIDEO_LEARNING §6](../../docs/02-learning/VIDEO_LEARNING.md) | — |
| F058-AC-20 | Portal PHẢI điền sẵn `interaction.allow_seek = watched_only` và `completion_rule` (`mode = min_watched_ratio`, `min_watched_ratio`, `require_required_cues`) theo tham số `video_completion`, và cảnh báo (không chặn) khi thời lượng vượt `video_recommended_length` theo khối | FR-CNT-014 · [VIDEO_LEARNING §7](../../docs/02-learning/VIDEO_LEARNING.md) | TC-VID-002 |
| F058-AC-21 | KHI xem trước video, Portal PHẢI phát biến thể HLS (MP4 dự phòng) với danh sách chương, phụ đề bật/tắt, điểm đánh dấu cue và tạm dừng tại cue hiển thị câu hỏi từ preview (không đáp án) | FR-CNT-010 · [VIDEO_LEARNING §2](../../docs/02-learning/VIDEO_LEARNING.md) | TC-VID-004 |

---

### User Story 4 — Chấm lại hệ thống khi nội dung lỗi (Priority: P2)

`qlcm.truong.a` phát hiện đáp án sai ở câu hỏi v2 đã có học sinh làm; tạo v3 đã sửa và xuất bản, mở v2 → "Chấm lại hệ thống", xem số bài bị ảnh hưởng, chọn "Dùng đáp án mới" + lý do, theo dõi tới khi hoàn tất (FR-EXR-008).

**Why this priority**: Bảo đảm điểm đúng sau khi sửa lỗi nội dung; không chặn vòng soạn → giao bài.

**Independent Test**: 3 attempt dùng question version lỗi → tạo yêu cầu `use_new_key` → trang trạng thái `completed`, `re_evaluated_attempts = 3`; `ad.truong.a` không thấy nút.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F058-AC-22 | TRONG KHI người dùng có `learning_content.re_evaluate` xem một version câu hỏi/activity đã xuất bản (hoặc đã thay thế), Portal PHẢI hiển thị "Chấm lại hệ thống"; hộp thoại PHẢI yêu cầu `action` (`accept_all`/`use_new_key`/`drop_item`), `corrected_version_id` (chọn version `published` của cùng item) khi `use_new_key`, `reason` 10–1.000 ký tự, hiển thị số attempt bị ảnh hưởng từ `previewRegradeRequest` (delta) trước khi xác nhận | FR-EXR-008 · [ACTIVITY_ENGINE §7.3](../../docs/02-learning/ACTIVITY_ENGINE.md) | TC-LRN-015 |
| F058-AC-23 | KHI xác nhận, Portal PHẢI gọi `createRegradeRequest` (`scope = question_version`/`activity_version`, `Idempotency-Key` giữ nguyên khi thử lại), nhận `202 RegradeRequest`, theo dõi `getRegradeRequest` (delta) tới `completed`/`failed` hiển thị `affected_attempts`/`re_evaluated_attempts`, và liệt kê lịch sử bằng `listRegradeRequests` (delta) | FR-EXR-008 · AGENTS R10 | TC-LRN-015 |
| F058-AC-24 | TRONG KHI người dùng thiếu `learning_content.re_evaluate` (ví dụ `school_admin`, `tenant_content_editor`), Portal PHẢI ẩn nút; NẾU server trả `403 PERMISSION_DENIED`, THÌ Portal PHẢI hiển thị thông điệp theo `code`; HỆ THỐNG PHẢI không có ô sửa điểm/evaluation thủ công ở bất kỳ màn nào | FR-EXR-008 · ADR-0072 | TC-LRN-015 |
| F058-AC-25 | Hộp thoại PHẢI nêu rõ "bài làm gốc và evaluation cũ được giữ (đánh dấu thay thế), điểm mới do hệ thống chấm, có ghi audit" | FR-CMS-007 · [ADMIN_PORTAL §9](../../docs/04-admin-portal/ADMIN_PORTAL.md) | — |

---

### User Story 5 — Phân quyền, tenant, idempotency, giới hạn nhập (Priority: P1)

**Why this priority**: Constitution điều III, V; nội dung tenant và platform tách biệt.

**Independent Test**: `ad.truong.a` mở builder; nội dung platform được gán chỉ đọc; `sa.admin` tạo activity không chọn tenant đích → bị chặn.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F058-AC-26 | TRONG KHI người dùng thiếu `learning_content.activity.write`, Portal PHẢI ẩn Tạo/Sửa activity và chỉ cho xem (khi có `learning_content.read`); NẾU server trả `403 PERMISSION_DENIED`, THÌ Portal PHẢI hiển thị trang/thông điệp không có quyền | AC-CMS-001 · [ACTIVITY_ENGINE §13](../../docs/02-learning/ACTIVITY_ENGINE.md) | — |
| F058-AC-27 | TRONG KHI activity là dữ liệu platform được gán (`source = assigned`), Portal PHẢI hiển thị nhãn "Từ EduWorld" và chỉ đọc; KHI System Admin tạo activity, Portal PHẢI bắt buộc chọn tenant đích (`tenant_id`, `X-Tenant-Id`) hoặc phạm vi Platform | FR-CNT-005 · AC-CMS-003 · ADR-0029 | TC-CMS-TEN-03 |
| F058-AC-28 | HỆ THỐNG PHẢI gửi `Idempotency-Key` cho mọi thao tác ghi của feature (tạo, tạo version, chuyển trạng thái, xuất bản, chấm lại), giữ nguyên khi thử lại; thông điệp lỗi theo `code` kèm `trace_id` | AGENTS R10 · ADR-0010 | TC-CNT-003 |
| F058-AC-29 | Portal PHẢI giới hạn mọi ô nhập (tiêu đề, hướng dẫn, tiêu đề chương, prompt nhánh, lý do, `change_note`) theo `maxLength` của OpenAPI/JSON Schema, có bộ đếm ký tự | ADR-0041 | TC-TEN-024 |
| F058-AC-30 | Ở NƠI độ rộng < 1024 px, Portal PHẢI hiển thị "Tác vụ này cần màn hình lớn hơn" cho builder và hộp thoại chấm lại, chỉ cho xem | [ADMIN_PORTAL §1.5](../../docs/04-admin-portal/ADMIN_PORTAL.md) | — |
| F058-AC-31 | KHI menu/action của feature (`menu.content_studio.activities` và action con) đang tắt cho phạm vi phiên (`disabled_menus`/`disabled_actions` của `getMyPermissions`), Portal PHẢI ẩn menu và ẩn/khóa nút tương ứng (`<ActionGate actionKey>`); NẾU API trả `403 FEATURE_DISABLED`, Portal PHẢI hiện thông báo tính năng tạm tắt và tải lại quyền | FR-CMS-018 · ADR-0090 | TC-CMS-MENU-02 |

### Edge Cases

- NẾU `listActivityTypes` trả loại có editor nhưng `schema_version` lớn hơn bản form đã sinh, THÌ Portal PHẢI dùng schema tải từ `schema_url` và cảnh báo "Form có thể thiếu trường mới".
- NẾU câu hỏi trong `questions` bị gỡ xuất bản sau khi chọn, THÌ Portal PHẢI đánh dấu câu đó và khóa Gửi duyệt (server vẫn quyết định).
- NẾU video được thay bằng asset ngắn hơn, THÌ Portal PHẢI đánh dấu mọi chương/cue/nhánh vượt `duration_ms` mới (F058-AC-16, F058-AC-18).
- NẾU `previewRegradeRequest` trả `affected_attempts = 0`, THÌ Portal PHẢI cảnh báo và vẫn cho gửi khi người dùng xác nhận.
- NẾU yêu cầu chấm lại `failed`, THÌ Portal PHẢI hiển thị trạng thái và không tự gửi lại (F058-AC-23).
- NẾU preview session hết hạn (`expires_at`), THÌ Portal PHẢI tạo phiên mới khi người dùng bấm Xem trước lại.

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-CNT-013 | Builder theo Activity Registry, form sinh từ schema của loại, chỉ loại trong Release | [ACTIVITY_ENGINE §3, §12](../../docs/02-learning/ACTIVITY_ENGINE.md) |
| FR-EXR-008 | UI chấm lại hệ thống, không chấm tay | [ACTIVITY_ENGINE §7](../../docs/02-learning/ACTIVITY_ENGINE.md) |
| FR-CMS-003 | Content Management: learning activity | [ADMIN_PORTAL §3.13](../../docs/04-admin-portal/ADMIN_PORTAL.md) |
| FR-CMS-006 | Workflow, preview, publish trên activity | [ADMIN_PORTAL §1.4, §3.11](../../docs/04-admin-portal/ADMIN_PORTAL.md) |
| FR-CNT-014 | Video Manager: chương, phụ đề, câu chèn, nhánh, hoàn thành | [VIDEO_LEARNING](../../docs/02-learning/VIDEO_LEARNING.md) |
| FR-CNT-010 | Preview activity như học sinh thấy | [ADMIN_PORTAL §5](../../docs/04-admin-portal/ADMIN_PORTAL.md) |
| FR-QB-003 | Khung học sinh không hiển thị đáp án/scoring | [QUESTION_BANK](../../docs/02-learning/QUESTION_BANK.md) |
| FR-CMS-018 | Menu/action của feature theo danh mục `specs/portal/menu-catalog.yaml`, ẩn khi tắt, xử lý `403 FEATURE_DISABLED` | [ADMIN_PORTAL §2.7](../../docs/04-admin-portal/ADMIN_PORTAL.md) |

### Key Entities

- **ActivityTypeInfo**: loại activity trong registry, schema cấu hình, chiến lược chấm hợp lệ, trạng thái, phiên bản client tối thiểu.
- **ActivityDefinition**: activity có version (metadata, `config` theo loại, trạng thái, version publish hiện hành).
- **QuestionSource**: nguồn câu hỏi của quiz/bài tập tương tác (danh sách, bộ câu hỏi, quy tắc chọn).
- **VideoLessonContent**: video, chương, phụ đề, câu chèn, nhánh/segment, tương tác, quy tắc hoàn thành.
- **LearningPreviewSession**: phiên xem trước ngắn hạn, render không đáp án.
- **RegradeRequest**: yêu cầu hệ thống chấm lại các attempt bị ảnh hưởng bởi version lỗi.

### Tham số

| Tham số (CONFIG_DEFAULTS) | Dùng để |
|---|---|
| `video_completion` | Giá trị điền sẵn của `completion_rule` video |
| `video_recommended_length` | Cảnh báo thời lượng video theo khối |
| `latex_max_length` / `latex_max_depth` / `math_svg_max` | Giới hạn công thức trong editor |
| `assets_per_version_max` | Số asset tối đa mỗi version (video, segment, phụ đề) |
| `learning_translation_required` | Bản dịch bắt buộc hay tùy chọn khi Gửi duyệt |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Không business logic chấm/validate nghiệp vụ trong UI; server quyết định | AGENTS R1, R5 · ADR-0016 |
| Không hiển thị đáp án trong khung học sinh | AGENTS R6 |
| UI theo Admin/Ops design system, style từ token | AGENTS R32 · ADR-0047 |
| Không hardcode URL API; cấu hình môi trường | AGENTS R3 |
| Chuỗi theo `maxLength` của contract | AGENTS R28 · ADR-0041 |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: Biên tập viên tạo một quiz 10 câu từ câu hỏi có sẵn và gửi duyệt trong ≤ 5 phút.
- **SC-002**: 100% activity được lưu từ builder qua validate schema phía server ở lần lưu đầu (không lỗi `ACTIVITY_CONFIG_INVALID` do form sinh sai) trong bộ E2E.
- **SC-003**: 0 phản hồi preview hiển thị trong khung học sinh chứa đáp án hoặc `feedback` theo phương án (quét network E2E).
- **SC-004**: Biên tập viên tạo video bài học có 3 câu chèn và phụ đề vi trong ≤ 10 phút (video đã `ready`).
- **SC-005**: Yêu cầu chấm lại được tạo trong ≤ 3 thao tác từ trang version; 0 yêu cầu trùng khi bấm lặp.

## Ngoài phạm vi

- Plugin/validate server `quiz`, `interactive_exercise`: F030; `video_lesson` và renderer Godot: F065; thực thi re-evaluate: F031 (đề: F042).
- Editor `audio_lesson`, `simulation`: F066; `minigame` (MiniGameConfig): F073/F079.
- Hàng đợi duyệt, hẹn giờ xuất bản, lịch sử/diff version, rollback, gỡ xuất bản, thư viện media, "Nơi sử dụng", thùng rác: F054 (dùng chung cho `content_type = activity`).
- Khung editor, trình soạn câu hỏi, công thức, song ngữ, `MediaPicker`: F053.
- Gắn hộp thoại chấm lại vào màn đề/kết quả đề (`scope = exam_session`): chưa có feature portal sở hữu (F055 không bao gồm) — ghi trong báo cáo.
- Upload/transcode video, sinh biến thể HLS/Theora: F027.
- Tự luận, rubric, bài nói, hàng đợi chấm: deferred (ADR-0082).

## Assumptions

- [Confirmed] Thư mục `src/cms/frontend/apps/portal/src/workspaces/content-studio/activities/`, route `/portal/content-studio/activities/*`; component editor tái sử dụng ở `src/cms/frontend/packages/ops-ui/src/activity-editor/`.
- [Confirmed] Phụ đề upload với `kind = subtitle` sau delta F027; trước delta, mục phụ đề hiển thị nhưng khóa upload mới (chọn asset có sẵn).
- [Confirmed] Cờ "video có lời" là trạng thái form (không lưu); điều kiện phụ đề `vi` bắt buộc theo ADMIN_PORTAL §3.13 [Confirmed], server vẫn quyết định.
- [Confirmed] Lồng tiếng hướng dẫn khối 1–3 theo PED-07 (OQ-23); bật/tắt theo kết quả OQ chỉ đổi điều kiện hiển thị.
- F054 cung cấp `VersionHistoryTab`/`PublishDialog` tổng quát theo `content_type`; nếu F054 chưa xong, F058 dùng thanh trạng thái của F053 cho thao tác trên một item.
