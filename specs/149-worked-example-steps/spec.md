# Feature Specification: F149 — Ví dụ mẫu giải từng bước tới tay học sinh: `getLesson` trả khối `worked_example` an toàn hiển thị và overlay Godot từng bước

**Feature Branch**: `149-worked-example-steps` · **Created**: 2026-12-06 · **Status**: Ready · **Module**: module `learning` + `src/game/` · **Mốc**: M-C2 · **Phụ thuộc**: F024, F027, F030, F031, F063
**Input**: Chạy thật F063 trên stack (2026-12-06): sau câu sai, nút "Xem ví dụ giải từng bước" (`ui.feedback.worked_example`, [STUDENT_GAME_UX_LEARNING §4.8](../../docs/05-ux/STUDENT_GAME_UX_LEARNING.md#48-phản-hồi-theo-phương-án-sau-khi-chấm-ped-04)) mở overlay chỉ đọc từ `getLesson` (F063-AC-17), nhưng overlay chỉ có tiêu đề: schema `Lesson` của học sinh không có khối nào (chỉ `title`, `summary`, `activities`…), nên đề bài và các bước của khối `worked_example` ([CONTENT_MODEL §9.2](../../docs/02-learning/CONTENT_MODEL.md#92-khối-worked_example-confirmed)) không bao giờ tới client. Bản vá seed dev (CHANGELOG 2026-12-06, `summary` của lesson "worked-mul7") chỉ nêu các bước bằng chữ. Tài liệu sở hữu yêu cầu các bước thật: [LEARNING_EXPERIENCE §2.2, §5](../../docs/02-learning/LEARNING_EXPERIENCE.md#22-gắn-định-dạng-học-tập-vào-trải-nghiệm-game-confirmed) ("NPC trình bày 1 ví dụ mẫu từng bước", lớp 1–3 mỗi bước có lồng tiếng), [QUESTION_BANK §2](../../docs/02-learning/QUESTION_BANK.md#2-cấu-trúc-một-question-version) (`worked_example_ref`). FR nguồn: FR-CNT-020 (chính), FR-EXR-003, FR-CNT-017, FR-CNT-019, FR-QB-013; NFR-A11Y-001.

## Clarifications

### Session 2026-12-06

Điểm tài liệu sở hữu/ADR đã định nghĩa ghi [Confirmed — owner "chốt hết"] kèm nguồn. Điểm chưa định nghĩa được chốt bằng lựa chọn an toàn nhất, ít xáo trộn nhất và ghi [Proposed] (AGENTS §1 mục 5); khi hiện thực, mỗi điểm [Proposed] được ghi vào tài liệu sở hữu kèm nhãn (task T020).

- Q: Giao các bước bằng đường nào — mở rộng `Lesson` hay một read riêng? → A: [Proposed] **Mở rộng `Lesson` (`getLesson`) bằng trường tùy chọn `worked_examples[]`.** Client đã gọi `getLesson` khi bấm nút (F063-AC-17); `getLesson` đã có kiểm tenant, gán nội dung (ADR-0029), quyền học sinh và ghim version theo lesson session (ADR-0043, F031) — read riêng phải lặp lại đủ các kiểm đó. Thêm thuộc tính tùy chọn vào response là thay đổi không breaking (oasdiff); client cũ bỏ qua trường lạ.
- Q: Overlay mở ví dụ nào khi lesson có nhiều khối `worked_example`? → A: [Confirmed — QUESTION_BANK §2, CONTENT_MODEL §9.2] Câu hỏi tham chiếu `{content_item_id, block_id}`. Hiện `AnswerFeedback` chỉ trả `worked_example_ref` = `content_item_id`. [Proposed] Thêm trường tùy chọn `AnswerFeedback.worked_example_block_id` (= `block_id`) ở mọi chỗ đã điền `worked_example_ref`; client chọn ví dụ có `id` đó, không có/không thấy thì ví dụ đầu tiên, lesson không có ví dụ thì giữ tiêu đề + `summary` như hôm nay.
- Q: Biểu diễn "an toàn hiển thị" gồm gì? → A: [Confirmed — CONTENT_MODEL §9.2, §9.1; ADR-0055] Chỉ các trường §9.2 định nghĩa cho người học: `id`, `title` (lesson.schema.json), `problem`, `steps[]` (`content`, `audio_ref`), `self_explain_prompt`. Công thức dùng đúng biến đổi render payload của câu hỏi: khối `math` thành `{type: math, math_ref, speech_text}` từ `math_assets` đã lưu của version, **không** có `latex`/SVG gốc (F027-AC-14). [Proposed] Không trả `objective_ids` (không cần để hiển thị), không trả khối khác (`rich_text`, `media`, `activity`) — ngoài phạm vi. Kèm `media[]` `{asset_id, url, kind}` có chữ ký cho mọi `audio_ref`/`media_ref` trong ví dụ, như `AttemptItem.media`.
- Q: Có thể lộ đáp án không (R6)? → A: [Confirmed — CONTENT_MODEL §9.2] Ví dụ mẫu không chứa câu hỏi đang dùng trong đề, không phải evidence mastery, không có khóa đáp án. F149 vẫn kiểm: response không có `answer_key`, `correct_option_id(s)`, `explanation`, `hints`, `feedback`, `latex`; và overlay không gửi gì lên server (không attempt, không evidence).
- Q: Version nào? → A: [Confirmed — ADR-0043, F031] Cùng version mà `getLesson` trả (ghim theo lesson session của học sinh, chưa có session thì version phát hành). Nếu version đó không có khối `block_id` (lesson session ghim version cũ) → ví dụ đầu tiên hoặc tiêu đề + `summary` (quy tắc chọn ở trên).
- Q: Lồng tiếng lớp 1–3? → A: [Confirmed — CONTENT_MODEL §8.1, §9.2; LEARNING_EXPERIENCE §5.1] Mỗi bước có thể kèm `audio_ref`, văn bản luôn hiện như phụ đề. [Proposed] Overlay dùng lại `VoiceOverPlayer` của F063 (F063-AC-04): khối `g1_3` (hoặc cài đặt tự đọc của học sinh) tự phát audio của bước vừa hiện, nút loa nghe lại ở mọi khối; không có file hoặc tắt tiếng → chỉ chữ + icon tắt tiếng như câu hỏi (không thêm đường TTS mới trong F149); bước mới hoặc đóng overlay dừng audio đang phát.
- Q: Đích là learning material thì sao? → A: [Confirmed — CONTENT_MODEL §9.2] `content_item_id` có thể là learning material, nhưng học sinh chưa có read nào cho learning material. [Proposed] Ngoài phạm vi F149 (Câu hỏi mở F149-1); overlay hiện lời thân thiện `ui.worked_example.unavailable` + "Đóng" khi `getLesson` trả `404` hay lỗi, không thử lại vô hạn, không để nút "chết".
- Q: Trình bày các bước thế nào? → A: [Confirmed — CONTENT_MODEL §9.2] Lần lượt, học sinh bấm "Tiếp". [Proposed] Bước đã xem vẫn hiện phía trên (cộng dồn, cuộn tới bước mới) để học sinh nhìn lại cả lời giải; nhãn "Bước n/N"; sau bước cuối hiện `self_explain_prompt` (nếu có) dưới nhãn "Em thử nghĩ:" không có ô nhập; nút "Đóng" luôn có. Không có nút "Quay lại"/tua (giữ đơn giản cho lớp 1–3).
- Q: Công thức của ví dụ có `svg_url` không (chạy thật 2026-12-06: client tải `<cdn_base_url>/math/<sha>.svg` bị `404`, tệp nằm ở `/ew-media-public/math/…`)? → A: [Confirmed — ADR-0055 §5, ADR-0044 §2, F063-AC-18] Có: khối `math` của `problem`, `steps[].content`, `self_explain_prompt` mang thêm `svg_url` = URL CDN tuyệt đối của SVG trong bucket công khai `ew-media-public`, dựng bằng cùng `URLSigner` của AttemptItem; client tải theo `svg_url`.

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — Server giao ví dụ mẫu từng bước, không lộ đáp án (Priority: P1) 🎯

Học sinh lớp 3 chọn sai 54 cho 7 × 8. Game gọi `getLesson` của bài ví dụ mẫu; server trả đề bài "Tính 7 × 8 khi em đã nhớ 7 × 7 = 49" và ba bước theo đúng thứ tự, công thức là ảnh SVG kèm lời đọc, audio của từng bước có link xem được — không có LaTeX, không có đáp án của câu hỏi.

**Why this priority**: Không có dữ liệu thì client không thể hiện các bước; đây là phần còn thiếu của F063-AC-17 và FR-CNT-020.

**Independent Test**: unit domain `lesson` (trích ví dụ an toàn), unit query `Lessons.Get`, unit `attemptview.AnswerFeedback`; integration `TestStudentLessonWorkedExamples` (học sinh tenant A, tenant B, nhân sự), `TestDevSeedContent` (seed "worked-mul7").

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F149-AC-01 | KHI version lesson mà `getLesson` trả có khối `worked_example`, response PHẢI có `worked_examples[]` theo thứ tự khối, mỗi phần tử gồm `id`, `title` (nếu có), `problem`, `steps[]` (1–8, giữ thứ tự, mỗi bước `content` và `audio_ref` nếu có), `self_explain_prompt` (nếu có); version không có khối `worked_example` thì KHÔNG ĐƯỢC có trường này; các trường khác của `Lesson` không đổi | FR-CNT-020 · `CONTENT_MODEL` §9.2 · F031 | TC-LRN-001 |
| F149-AC-02 | Mọi khối `math` trong `problem`, `steps[].content`, `self_explain_prompt` PHẢI được trả dạng `{type: math, math_ref, svg_url, speech_text}` (`svg_url` = URL CDN của SVG, như AttemptItem, F063-AC-18) từ `math_assets` đã lưu của version (cùng biến đổi render payload của câu hỏi) và KHÔNG ĐƯỢC chứa `latex` hay SVG gốc | FR-CNT-017 · `CONTENT_MODEL` §9.1 · ADR-0055 | — |
| F149-AC-03 | Mỗi `audio_ref`/`media_ref` trong một ví dụ PHẢI có mục `{asset_id, url, kind}` trong `worked_examples[].media[]` với URL có chữ ký hết hạn sau `media_signed_url_ttl`; asset chưa sẵn sàng hoặc đã xóa KHÔNG ĐƯỢC có mục (client coi như không có file) | FR-CNT-019 · `CONTENT_MODEL` §7, §8.1 · ADR-0044 | — |
| F149-AC-04 | Response `getLesson` KHÔNG ĐƯỢC chứa `answer_key`, `correct_option_id`, `correct_option_ids`, `explanation`, `hints`, `feedback`, `latex`, `objective_ids` của khối, hay khối `rich_text`/`media`/`activity`; học sinh tenant khác hoặc nội dung chưa gán cho tenant PHẢI nhận `404` như hiện nay, người không phải học sinh PHẢI bị từ chối như hiện nay | AGENTS R6, R8 · ADR-0029 · F031 | TC-LRN-007, TC-TEN-001 |
| F149-AC-05 | `worked_examples[]` PHẢI lấy từ đúng version mà response `getLesson` trả (ghim theo lesson session, chưa có session thì version phát hành); KHI lesson có version mới, học sinh đã có session PHẢI vẫn thấy ví dụ của version đã ghim | ADR-0043 · `CONTENT_MODEL` §5.2 · AGENTS R31 | TC-LRN-006 |
| F149-AC-06 | KHI `AnswerFeedback` có `worked_example_ref`, nó PHẢI có thêm `worked_example_block_id` bằng `block_id` của `worked_example_ref` trong version câu hỏi đã ghim, ở mọi chỗ đang điền `worked_example_ref` (trả lời `immediate`, xem lại activity, kết quả/phân tích bài thi); câu trả lời đúng hoặc câu không có tham chiếu KHÔNG ĐƯỢC có trường này | FR-QB-013 · FR-EXR-003 · `QUESTION_BANK` §2 | TC-LRN-012 |
| F149-AC-07 | Delta contract PHẢI không breaking (`make specs-breaking`), mọi chuỗi mới có `maxLength`/`pattern` (R28), có example cho `Lesson` có ví dụ mẫu, `split-public --check`, `make gen-check` và fixture hợp đồng của game (`gen_fixtures.mjs`) khớp spec | AGENTS R28, R34 · ADR-0041 | TC-LRN-017 |

---

### User Story 2 — Overlay Godot hiện ví dụ từng bước, dễ theo cho lớp 1–9 (Priority: P1)

Em lớp 3 bấm "Xem ví dụ giải từng bước". Overlay hiện đề bài và "Bước 1/3" với lời đọc tự phát; em bấm "Tiếp" để thấy bước 2 rồi bước 3 (bước trước vẫn còn), công thức là hình rõ nét cùng màu chữ; cuối cùng là câu "Em thử nghĩ: Vì sao lại cộng thêm 7?" và nút "Đóng". Em lớp 8 thấy cùng nội dung, chữ nhỏ hơn, không tự đọc.

**Why this priority**: Đây là trải nghiệm học sinh mà STUDENT_GAME_UX_LEARNING §4.8 và LEARNING_EXPERIENCE §2.2 mô tả; thiếu nó thì nút "Xem ví dụ giải từng bước" không giúp gì.

**Independent Test**: `tests/scene/learning/test_worked_example.gd` (mở theo `worked_example_block_id`, chọn dự phòng, Tiếp/Đóng, lỗi 404), `tests/unit/learning/test_worked_example_model.gd` (parse fixture), `tests/scene/learning/test_worked_example_voice.gd`; `make godot-lint`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F149-AC-08 | KHI học sinh bấm nút ví dụ mẫu, client PHẢI mở ví dụ có `id` = `feedback.worked_example_block_id`; KHI trường đó trống hoặc không có ví dụ khớp, PHẢI mở ví dụ đầu tiên; KHI lesson không có `worked_examples`, PHẢI hiện tiêu đề + `summary` như F063-AC-17 | FR-CNT-020 · `QUESTION_BANK` §2 · F063-AC-17 | — |
| F149-AC-09 | Overlay PHẢI hiện đề bài và bước 1 cùng nhãn `ui.worked_example.step` ("Bước n/N"); KHI học sinh bấm "Tiếp", PHẢI hiện bước kế tiếp dưới các bước đã xem và cuộn tới nó; sau bước cuối PHẢI ẩn "Tiếp" và hiện `self_explain_prompt` (nếu có) dưới nhãn `ui.worked_example.think`, không có ô nhập; nút "Đóng" PHẢI luôn có; overlay KHÔNG ĐƯỢC gửi request nào ngoài `getLesson` (không attempt, không evidence) | FR-CNT-020 · `CONTENT_MODEL` §9.2 · `STUDENT_GAME_UX_LEARNING` §4.8 · AGENTS R1, R5 | — |
| F149-AC-10 | Công thức trong ví dụ PHẢI hiển thị SVG của `math_ref` qua `MathSvgCache` tô theo Theme (như F063-AC-19), ảnh qua `media[].url`; client KHÔNG ĐƯỢC cần LaTeX hay MathJax | FR-CNT-017 · ADR-0055 | — |
| F149-AC-11 | TRONG KHI khối là `g1_3` (hoặc cài đặt tự đọc của học sinh bật), KHI một bước (hoặc đề bài) hiện và có audio trong `media[]`, overlay PHẢI tự phát audio đó qua `VoiceOverPlayer`; mọi khối PHẢI có nút loa nghe lại khi có audio; văn bản PHẢI luôn hiện; bước mới hoặc đóng overlay PHẢI dừng audio đang phát; không có file hoặc tắt tiếng PHẢI chỉ hiện chữ + icon tắt tiếng (như F063-AC-04) | FR-CNT-019 · `CONTENT_MODEL` §8.1 · `LEARNING_EXPERIENCE` §5.1 · NFR-A11Y-001 | — |
| F149-AC-12 | KHI `getLesson` trả `404` hoặc lỗi khác, overlay PHẢI mở với lời `ui.worked_example.unavailable` và nút "Đóng", KHÔNG ĐƯỢC tự thử lại lặp; nút ví dụ mẫu PHẢI dùng lại được sau khi đóng | `STUDENT_GAME_UX_LEARNING` §3.5 · AGENTS R18 | — |
| F149-AC-13 | Mọi chuỗi giao diện mới PHẢI là khóa dịch có bản `vi`, `en`, `xx_PS`; màu, cỡ chữ, khoảng cách chỉ từ Theme/token (cỡ chữ `g1_3` theo theme khối, ≥ 24 px ở 1080p); `make godot-lint` (hardcode style/chuỗi, tầng R1) PHẢI sạch | AGENTS R32 · `DESIGN_SYSTEM` · NFR-A11Y-001 | — |

---

### User Story 3 — Bằng chứng trên stack và màn thật (Priority: P2)

**Independent Test**: seed dev "worked-mul7" có công thức trong bước; ảnh `tools/capture_screens.gd`; chạy thật quickstart kịch bản ví dụ mẫu.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F149-AC-14 | Seed dev lesson "worked-mul7" PHẢI có ít nhất một bước chứa khối `math` có `math_assets` (SVG MathJax 4 đơn sắc đã commit, như quiz `formula-quiz`); chạy lại seed trên stack cũ PHẢI tạo đúng một version lesson mới và lần sau không ghi gì (seed hội tụ) | LOCAL_DEVELOPMENT §5 · AGENTS R11 | — |
| F149-AC-15 | HỆ THỐNG PHẢI có ảnh overlay ở bước 1, bước cuối (có `self_explain_prompt`) và trạng thái không xem được, cửa sổ 844×390 và 1280×720, khối `g1_3`, `g6_7`, `g8_9`, ngôn ngữ `vi`, `en`, `xx_PS`; lỗi thấy khi xem ảnh PHẢI được sửa hoặc ghi ở Câu hỏi mở | `DESIGN_SYSTEM` §9 · NFR-A11Y-001 | TC-UI-007 |
| F149-AC-16 | KHI chạy thật client Godot với stack local (học sinh `hs.an.3a`, quiz `formula-quiz`, chọn 54 ở câu 1), overlay PHẢI hiện đề bài, 3 bước theo thứ tự với công thức SVG và "Đóng" trở về câu hỏi; GdUnit4 hiện có của F063 PHẢI xanh | FR-CNT-020 · F063 | — |

### Edge Cases

- NẾU câu hỏi tham chiếu learning material (không phải lesson), THÌ `getLesson` `404` → overlay "chưa xem được" (F149-AC-12), Câu hỏi mở F149-1.
- NẾU học sinh có lesson session ghim version cũ không có `block_id`, THÌ mở ví dụ đầu tiên của version đó; không có ví dụ nào thì tiêu đề + `summary` (F149-AC-05, F149-AC-08).
- NẾU `math_assets` thiếu một công thức (dữ liệu cũ), THÌ khối math mất `latex` và không có `math_ref` như render payload câu hỏi (F022-AC-05 chặn khi lưu); client bỏ qua khối đó, không vỡ overlay.
- NẾU audio chưa sẵn sàng hoặc thiết bị tắt tiếng, THÌ chỉ chữ + icon tắt tiếng; không báo lỗi (F149-AC-03, F149-AC-11).
- NẾU URL media hết hạn khi overlay mở lâu, THÌ phát lỗi im lặng như `MediaLoader` hiện có; mở lại overlay gọi lại `getLesson` và nhận URL mới.
- NẾU học sinh đóng overlay giữa chừng rồi mở lại, THÌ bắt đầu lại từ bước 1 (không lưu tiến độ — không phải evidence).
- NẾU đang làm bài thi có giờ, THÌ nút ví dụ mẫu chỉ có khi FeedbackTiming cho hiện phản hồi (F063 không đổi); F149 không mở đường mới trong lúc thi.

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-CNT-020 | Ví dụ mẫu từng bước tới học sinh: `Lesson.worked_examples[]`, overlay từng bước | `CONTENT_MODEL` §9.2 · `LEARNING_EXPERIENCE` §2.2, §5 |
| FR-QB-013 | `AnswerFeedback.worked_example_block_id` cạnh `worked_example_ref` | `QUESTION_BANK` §2 |
| FR-EXR-003 | Sau câu sai trong practice: phản hồi + ví dụ mẫu xem ngay | `LEARNING_EXPERIENCE` §4.1 · `STUDENT_GAME_UX_LEARNING` §4.8 |
| FR-CNT-017 | Công thức trong ví dụ là SVG render sẵn, không LaTeX tới game | `CONTENT_MODEL` §9.1 |
| FR-CNT-019 | Lồng tiếng từng bước cho `g1_3`, văn bản luôn là phụ đề | `CONTENT_MODEL` §8.1 · `LEARNING_EXPERIENCE` §5.1 |

### Key Entities

- **`Lesson.worked_examples[]`** (`WorkedExampleView`, chỉ đọc, sinh từ khối `worked_example` của version lesson): `id`, `title?`, `problem`, `steps[]` (`content`, `audio_ref?`), `self_explain_prompt?`, `media[]`.
- **`AnswerFeedback.worked_example_block_id`**: `id` khối ví dụ mà câu hỏi tham chiếu.
- **`WorkedExampleOverlay`** (Godot, `scenes/learning/`): hiển thị từng bước, không logic nghiệp vụ.

### Tham số

| Tham số | Dùng để |
|---|---|
| `media_signed_url_ttl` 10 phút (CONFIG_DEFAULTS, CONTENT_MODEL §7) [Confirmed] | F149-AC-03 |
| Số bước 1–8, `id` `^we_[a-z0-9_]{1,40}$` (CONTENT_MODEL §9.2, lesson.schema.json) [Confirmed] | F149-AC-01, F149-AC-07 |
| Cỡ chữ tối thiểu `g1_3` 24 px ở 1080p (NFR-A11Y-001) [Confirmed] | F149-AC-13 |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Không đáp án/LaTeX tới client; ví dụ không phải evidence | AGENTS R5, R6 · ADR-0055 |
| Đọc theo version đã ghim | AGENTS R31 · ADR-0043 |
| Query không ghi DB, không phát event | AGENTS R26 |
| Thay đổi contract cộng thêm, không breaking | AGENTS R34 · `make specs-breaking` |
| Giao diện chỉ từ token, chuỗi qua file dịch, không logic trong scene | AGENTS R1, R32 |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: 100% khối `worked_example` của version lesson trả về đủ bước, đúng thứ tự (test domain + integration).
- **SC-002**: 0 khóa đáp án, 0 `latex` trong response `getLesson` của mọi fixture/seed (quét tự động).
- **SC-003**: Học sinh xem hết một ví dụ 3 bước bằng đúng 2 lần bấm "Tiếp" và 1 lần "Đóng"; 0 request ngoài `getLesson`.
- **SC-004**: `make specs-breaking` 0 thay đổi breaking; GdUnit4 F063 + F149 xanh.

## Ngoài phạm vi

- Read cho học sinh của learning material (đích `worked_example_ref` là learning material) — Câu hỏi mở F149-1.
- NPC trình bày ví dụ mẫu trước bài mới (LEARNING_EXPERIENCE §2.2 dòng "trước bài mới") và trình phát lesson đầy đủ khối (`rich_text`, `media`, `activity`) trong game.
- Đọc to bằng TTS của hệ điều hành khi thiếu file audio (giữ như F063).
- Lưu tiến độ xem ví dụ, đếm lượt xem, evidence/mastery từ ví dụ mẫu.
- Sửa Content Studio/portal (soạn ví dụ mẫu đã có ở F024/F053).

## Assumptions

- Version lesson đã lưu `math_assets` `{latex, svg_asset, speech_text}` khi publish (F027, F053); khối `worked_example` đã được validator F024 kiểm (1–8 bước, `id`, LO chung với câu hỏi).
- `AnswerFeedback` đã được điền `worked_example_ref` sau câu sai (commit ab489467) và câu hỏi lưu `worked_example_ref.block_id`.
- Client F063 đã có `RichContentView`, `MathSvgCache`, `MediaLoader`, `VoiceOverPlayer`; F149 dùng lại, không thêm thành phần nền mới.
- Kích thước response `getLesson` tăng không đáng kể (≤ 100 khối/lesson, ví dụ ≤ 8 bước); không cần tham số `include`.

## Câu hỏi mở

- F149-1 [Proposed — ngoài phạm vi]: `worked_example_ref` trỏ learning material hợp lệ theo CONTENT_MODEL §9.2 nhưng học sinh chưa có read cho learning material. F149 hiện "chưa xem được"; owner quyết feature sau (read học sinh cho learning material, hoặc portal chỉ cho chọn lesson). Đếm số câu hỏi đang trỏ learning material ở quickstart bước 1.
