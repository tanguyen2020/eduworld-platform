# Implementation Plan: F149 — Ví dụ mẫu giải từng bước tới tay học sinh: `getLesson` trả khối `worked_example` an toàn hiển thị và overlay Godot từng bước

**Branch**: `149-worked-example-steps` · **Date**: 2026-12-06 · **Spec**: [spec.md](spec.md)

## Summary

`getLesson` (route người chơi, middleware `game_player`, F031) thêm trường tùy chọn `worked_examples[]`: query `Lessons.Get` gọi hàm domain thuần `lesson.WorkedExamples(body)` trên đúng version đã chọn (ghim theo session/phát hành), biến khối `math` thành `{type: math, math_ref, speech_text}` bằng `mathx.Transform(…, withLatex=false)` với `math_assets` của version, ký URL cho `audio_ref`/`media_ref` qua `port.URLSigner` (TTL `media_signed_url_ttl`) và bỏ mọi trường không hiển thị (`objective_ids`). `attemptview.AnswerFeedback` điền thêm `worked_example_block_id` từ `question.WorkedExampleRef.BlockID`. Contract chỉ cộng thêm (không breaking). Client Godot: model `WorkedExample`, `WorkedExampleOverlay` dựng lại thành đề bài + các bước cộng dồn + "Tiếp"/"Đóng" + `self_explain_prompt`, dùng lại `RichContentView`, `MathSvgCache`, `MediaLoader`, `VoiceOverPlayer`; trạng thái "chưa xem được" khi `getLesson` lỗi. Seed dev "worked-mul7" thêm một công thức để chạy thật.

## Technical Context

| Mục | Giá trị |
|---|---|
| Language/Version | Go ≥ 1.24 (module `learning`) · GDScript Godot 4.7.2 (static typing) |
| Primary Dependencies | `internal/domain/lesson`, `internal/domain/mathx` (`Transform`), `port.URLSigner`, read model `read.LessonModel` (có sẵn) · Godot: `RichContentView`, `MathSvgCache`, `MediaLoader`, `VoiceOverPlayer`, `LearningService.get_lesson` (có sẵn) · GdUnit4 |
| Storage | Không đổi, không migration. Đọc: `content.lesson_versions` (thân `blocks`, `math_assets`) và bảng media của `eduworld_learning` (trạng thái asset để ký URL) |
| Testing | go test unit (domain `lesson`, query `Lessons`, `attemptview`) · integration testcontainers (`TestStudentLessonWorkedExamples` mới, `TestDevSeedContent`, `TestDevSeedConverges`; một tiến trình mỗi lần qua `tc-lock.sh`, ≤ 6 core) · GdUnit4 headless (FakeHttp + fixture sinh từ example OpenAPI, nhãn TEST FAKE) · ảnh `capture_screens.gd` |
| Target Platform | `core-api` (Linux container) · client Godot Web/Windows/Android (Compatibility) |
| Project Type | modular monolith backend + game client |
| Performance Goals | `getLesson` giữ ngân sách đọc hiện có (một lần đọc version đã có; ký URL trong bộ nhớ, không gọi mạng); overlay không cấp phát mỗi khung |
| Constraints | AGENTS R1, R5, R6, R8, R14, R23, R26, R28, R31, R32, R34 · ADR-0029, ADR-0041, ADR-0043, ADR-0044, ADR-0047, ADR-0055, ADR-0056 |
| Scale/Scope | 1 operation đổi response (cộng thêm), 1 schema cộng thêm trường; 1 hàm domain, 1 query, 1 view; 1 scene + 1 model Godot; 4 khóa dịch mới |

## Constitution Check

*GATE: phải đạt trước Phase 0 và kiểm lại sau Phase 1.* Câu hỏi gate ở [constitution](../../.specify/memory/constitution.md).

| Điều | Kết quả | Ghi chú |
|---|---|---|
| I Spec trước, code sau | ✅ | spec Ready; delta contract (`Lesson.worked_examples`, `AnswerFeedback.worked_example_block_id`) là T002 trước mọi code, `make gen` + fixture game ngay sau; không chạm nội dung deferred; learning material, NPC trước bài mới để ngoài (R34) |
| II Ranh giới module, Clean Architecture + CQRS | ✅ | Toàn bộ trong module `learning` + client; trích ví dụ là hàm domain thuần (`lesson`, `mathx` chỉ thư viện chuẩn); `Lessons.Get` là query: chỉ đọc read model qua `port/read`, ký URL qua port, không ghi DB/không event/không `UnitOfWork`; không facade/event mới; không gọi module khác |
| III Cô lập tenant, an toàn dữ liệu | ✅ | Không bảng/truy vấn mới ngoài read model hiện có (đã lọc `tenant_id` + gán ADR-0029 + `deleted_at IS NULL`); asset media đọc qua repo có global filter; test tenant B → `404` (F149-AC-04) |
| IV Server-authoritative | ✅ | Ví dụ chỉ đọc, không chấm, không evidence; quét không có khóa đáp án/LaTeX (F149-AC-02, AC-04); đọc đúng version ghim (R31, F149-AC-05); overlay không gửi request ghi (F149-AC-09) |
| V Xác thực, phân quyền | ✅ | Route `getLesson` giữ middleware `game_player` (R23) và kiểm học sinh trong query (`student(ctx)`); không permission/route mới; test nhân sự/học sinh tenant khác |
| VI An toàn trẻ em | ✅ | Không dữ liệu học sinh mới, không log nội dung bài ở INFO (R14); không dark pattern — không đếm/không thưởng khi xem |
| VII Một nguồn sự thật, cấu hình | ✅ | TTL URL đọc từ cấu hình `media_signed_url_ttl` hiện có; số bước/`id` theo CONTENT_MODEL §9.2 + lesson.schema.json; mọi chuỗi mới có `maxLength`/`pattern` (R28); không mã FR mới |
| VIII UI tách logic, token | ✅ | Overlay chỉ hiển thị model đã parse; chọn ví dụ là hàm thuần trong model (test unit); style chỉ từ Theme/token; chuỗi qua `locale/*.po` |
| IX Test có bằng chứng | ✅ | Test mỗi story viết trước và phải FAIL; mỗi F149-AC có task test; FakeHttp/fixture gắn nhãn TEST FAKE; không mock trên đường chạy thật |

## Project Structure

### Documentation (feature này)

```text
specs/149-worked-example-steps/
├── spec.md
├── plan.md              # file này
├── data-model.md
├── quickstart.md
├── contracts/README.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository)

```text
specs/openapi/eduworld-api.v1.yaml                         # Lesson.worked_examples, WorkedExampleView, AnswerFeedback.worked_example_block_id + example (nguồn)
specs/openapi/modules/learning.v1.yaml                     # sinh bằng split-public.mjs
src/backend/modules/learning/
├── internal/domain/lesson/worked_examples.go              # mới: WorkedExamples(body) → []WorkedExample (thuần), MediaKeys
├── internal/domain/lesson/worked_examples_test.go         # F149-AC-01, AC-02, AC-04
├── internal/application/dto/lesson.go                     # LessonView.WorkedExamples, WorkedExampleView, StepView
├── internal/application/query/lessons.go                  # Lessons.Get: trích + Transform + ký media (Media, Signer)
├── internal/application/query/lessons_test.go             # F149-AC-01…AC-05 (read model giả, nhãn TEST FAKE)
├── internal/application/attemptview/view.go               # AnswerFeedback: WorkedExampleBlockID
├── internal/application/attemptview/view_test.go          # F149-AC-06
├── module.go                                              # nối Media + Signer vào query.Lessons
├── seed/content/player_g3.dev.json                        # bước có công thức + math_assets (F149-AC-14)
└── tests/integration/
    ├── lesson_worked_examples_test.go                     # mới: TestStudentLessonWorkedExamples (F149-AC-01…AC-06)
    ├── devseed_player_test.go                             # worked_examples của "worked-mul7" tới getLesson
    └── devseed_converge_test.go                           # hội tụ khi thêm công thức (F149-AC-14)
src/game/
├── scripts/learning/models/worked_example.gd              # mới: parse WorkedExampleView, pick(block_id)
├── scenes/learning/WorkedExampleOverlay.tscn              # đề bài, danh sách bước, Tiếp/Đóng, nhãn bước, self-explain
├── scenes/learning/worked_example_overlay.gd              # hiển thị, không logic nghiệp vụ
├── scenes/learning/activity_host.gd                       # truyền worked_example_block_id; mở trạng thái lỗi
├── scenes/learning/feedback_strip.gd                      # signal mang block id
├── scripts/learning/models/response_result.gd             # đọc worked_example_block_id
├── locale/{vi,en,xx_PS}.po, locale/messages.pot           # ui.worked_example.step/think/unavailable/problem
├── tests/fixtures/contract/openapi/Lesson.json            # sinh bằng tools/gen_fixtures.mjs
├── tests/unit/learning/test_worked_example_model.gd       # F149-AC-08
├── tests/scene/learning/test_worked_example.gd            # F149-AC-08, AC-09, AC-10, AC-12
└── tests/scene/learning/test_worked_example_voice.gd      # F149-AC-11
docs/02-learning/CONTENT_MODEL.md                          # §9.2: cách giao cho học sinh (getLesson.worked_examples)
docs/05-ux/STUDENT_GAME_UX_LEARNING.md                     # §4.8: overlay từng bước
docs/08-game-client/GODOT_ARCHITECTURE.md                  # §6.2: WorkedExampleOverlay (nếu mục liệt kê thành phần player)
```

**Structure Decision**: Mở rộng read có sẵn thay vì operation mới (spec Clarifications) — ít xáo trộn nhất, dùng lại kiểm tenant/gán/ghim version của F031. Tên file test mới là đề xuất; nếu đã có file test cùng use case thì thêm case vào đó.

## Phase 0: Research

Không cần `research.md`. Kiểm mã và tài liệu trên `main` `7bb1282a`:

| Nơi | Hiện trạng | Sau F149 |
|---|---|---|
| `Lesson` (OpenAPI) | `title`, `summary`, `activities`, … — không khối | Thêm `worked_examples[]` tùy chọn |
| `query.Lessons.Get` | Đọc version (ghim/phát hành), `lesson.ParseBody`, activities | Thêm trích ví dụ + Transform + ký media |
| `lesson.schema.json` `workedExample` | `id`, `title?`, `problem`, `steps` 1–8 (`content`, `audio_ref?`), `objective_ids`, `self_explain_prompt?` | Không đổi (nguồn) |
| `LessonAuthoringInput.math_assets` | Lưu `{latex, svg_asset, speech_text}` cho khối `rich_text`/`worked_example` | Không đổi; dùng khi đọc |
| `mathx.Transform` | Biến khối `math` cho render payload câu hỏi, `withLatex=false` bỏ LaTeX | Dùng lại |
| `attemptview.AnswerFeedback` | `worked_example_ref` = `content_item_id` sau câu sai (ab489467) | Thêm `worked_example_block_id` |
| `port.URLSigner` + `attemptview.MediaRefs` (F065) | Ký URL media của activity | Dùng lại cho media của ví dụ |
| Godot `WorkedExampleOverlay` | Tiêu đề + `summary` | Từng bước |
| Seed "worked-mul7" | 3 bước chữ, `summary` (bản vá 2026-12-06) | Thêm công thức trong một bước |

## Phase 1: Design & Contracts

- **Data model** → [data-model.md](data-model.md)
- **Contracts** → [contracts/README.md](contracts/README.md)
- **Quickstart** (cách chạy và kiểm) → [quickstart.md](quickstart.md)

### Module và tầng

| Tầng | Thành phần | Ghi chú |
|---|---|---|
| domain | `lesson.WorkedExamples(body json.RawMessage) ([]WorkedExample, error)`: duyệt `blocks`, giữ khối `kind = worked_example` theo thứ tự, chép `id`, `title`, `problem`, `steps` (`content`, `audio_ref`), `self_explain_prompt`; bỏ `objective_ids` và mọi khóa khác; `MediaKeys()` gom `audio_ref`/`media_ref` | Go thuần; khối lạ bỏ qua; body hỏng → lỗi (query trả `500` như `ParseBody` hiện có) |
| domain | `mathx.Transform(v, rendered, false)` | Có sẵn |
| application | `query.Lessons.Get`: sau khi chọn version, `WorkedExamples` → Transform với `math_assets` của version → `Media.Assets(ids)` (port đọc, chỉ asset `ready`) → `Signer.Sign` → `dto.WorkedExampleView` | Thêm trường `Media` (port đọc asset trong `port/read`; dùng lại port mà attempt media F065 đang dùng nếu có, không thì thêm port đọc mới hiện thực bằng repo media có sẵn) và `Signer port.URLSigner`; nil (test cũ) = không ký, bỏ `media[]` |
| application | `attemptview.AnswerFeedback`: `WorkedExampleBlockID = fb.WorkedExample.BlockID` khi đã điền ref | Mọi nơi gọi tự có (respond, review, exam result/analysis) |
| infrastructure | Repo media có sẵn (global filter), signer có sẵn | Không đổi |
| presentation | `getLesson` handler, JSON DTO | Chỉ thêm trường (sinh từ spec qua `make gen`) |
| client | `WorkedExample.from_dict`, `WorkedExample.pick(list, block_id)`; overlay: `open_example(example, ctx)`, `open_lesson(lesson, ctx, block_id)`, `show_unavailable()`, `next_step()` | Logic chọn/parse trong model (R1), scene chỉ vẽ |

### Tích hợp và phụ thuộc

- Feature phụ thuộc: F024 (khối `worked_example`, `worked_example_ref`), F027 (math SVG, media pipeline), F030 (`AnswerFeedback`), F031 (`getLesson`, lesson session), F063 (nút + overlay) — F063 In progress, các feature còn lại Done.
- Không facade, không event, không AsyncAPI. Thứ tự: contract → `make gen` + fixture → backend (domain → query → view) → seed → client → tài liệu.

### Bảo mật, tenant, idempotency, audit

- Đường đọc: không `Idempotency-Key`, không audit (read). Kiểm học sinh + tenant + gán giữ nguyên; test tenant B và nhân sự (F149-AC-04).
- Không lộ: test quét response có/không các khóa cấm (R6); LaTeX bị bỏ (ADR-0055).
- URL media có chữ ký, hết hạn theo `media_signed_url_ttl`; không đưa media private lên CDN công khai (R31).

### Quan sát

- Span có sẵn `learning.query.GetLesson`; thêm thuộc tính số ví dụ (`worked_examples.count`), không nội dung (R14). Không metric mới.

## Complexity Tracking

> Không có ⚠️.

| Vi phạm | Vì sao cần | Phương án đơn giản hơn bị loại vì |
|---|---|---|
| — | — | — |
