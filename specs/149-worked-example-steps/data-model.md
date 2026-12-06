# Data Model: F149 — Ví dụ mẫu giải từng bước tới tay học sinh: `getLesson` trả khối `worked_example` an toàn hiển thị và overlay Godot từng bước

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · Nguồn sự thật bảng: [DATABASE_DESIGN](../../docs/07-backend/DATABASE_DESIGN.md) · Khối nội dung: [lesson.schema.json](../../specs/schemas/lesson.schema.json), [CONTENT_MODEL §9.2](../../docs/02-learning/CONTENT_MODEL.md#92-khối-worked_example-confirmed)

Feature **không** thêm hay sửa bảng, cột, index, ent schema hay migration. Mọi dữ liệu đã có trong version lesson (thân `blocks`, `math_assets`) và bảng media; F149 chỉ thêm **view chỉ đọc** (DTO) và một trường của `AnswerFeedback`.

## 1. Entity

### LessonVersion — `content.lesson_versions` (Có sẵn, `eduworld_learning`, loại H)

| Trường | Kiểu | Ghi chú |
|---|---|---|
| `body.blocks[]` | jsonb | Khối `worked_example` theo `lesson.schema.json#/$defs/workedExample` (F024) — nguồn của `WorkedExampleView` |
| `body.math_assets[]` | jsonb | `{latex, svg_asset, speech_text}` đã sanitize khi lưu (F027, ADR-0055) — dùng để biến khối `math` |
| `title`, `summary` | jsonb (`LearningName`/`LearningText`) | Không đổi |

Đọc qua read model `read.LessonModel` có sẵn (RLS tenant + gán ADR-0029, `deleted_at IS NULL`); version chọn theo lesson session (`learning.lesson_sessions`, F031) hoặc con trỏ phát hành.

### MediaAsset (Có sẵn, `eduworld_learning`)

Chỉ đọc trạng thái + khóa object để ký URL cho `audio_ref`/`media_ref` của ví dụ; asset không `ready` hoặc đã xóa mềm bị bỏ qua.

## 2. View chỉ đọc (DTO, không lưu)

### WorkedExampleView — phần tử của `Lesson.worked_examples[]`

| Trường | Kiểu | Ràng buộc | Nguồn |
|---|---|---|---|
| `id` | string | `maxLength` 64, `^we_[a-z0-9_]{1,40}$` | khối `id` |
| `title` | i18nText (chuỗi ≤ 1000 hoặc `{vi, en}`) | tùy chọn | khối `title` (giữ nguyên dạng đã lưu) |
| `problem` | `DisplayRichContent` | bắt buộc | khối `problem` sau Transform |
| `steps[]` | `WorkedExampleStepView` | 1–8, giữ thứ tự | khối `steps` |
| `self_explain_prompt` | `DisplayRichContent` | tùy chọn | khối `self_explain_prompt` sau Transform |
| `media[]` | `{asset_id: Uuid, url: uri ≤ 2048, kind: image\|audio\|video}` | ≤ 50, mỗi asset một mục, như `QuestionRender.media`; biến thể: audio `ogg`, ảnh `webp_1024` (rồi `png_1024`…), video Theora đầu tiên | `audio_ref`/`media_ref` trong ví dụ, URL có chữ ký TTL `media_signed_url_ttl` |

Không có: `objective_ids`, `latex`, SVG gốc, khối khác của lesson.

### WorkedExampleStepView

| Trường | Kiểu | Ràng buộc |
|---|---|---|
| `content` | `DisplayRichContent` | bắt buộc |
| `audio_ref` | Uuid | tùy chọn; URL ở `media[]` |

### DisplayRichContent

Cùng hình dạng richContent của render payload câu hỏi (`AttemptItem.stem`): object `{blocks[≥1], audio_ref?}`, khối mở (`additionalProperties: true`) như `paragraph`, `image` (`media_ref`), `math` đã biến thành `{type: math, math_ref: "math/<sha256>.svg", speech_text}`.

### AnswerFeedback (Có sẵn, cộng thêm)

| Trường | Kiểu | Ràng buộc | Ghi chú |
|---|---|---|---|
| `worked_example_block_id` | string | `maxLength` 64, `^we_[a-z0-9_]{1,40}$`, tùy chọn | Chỉ khi có `worked_example_ref`; = `question.WorkedExampleRef.BlockID` của version câu hỏi đã ghim |

## 3. Client (Godot, không lưu)

- `WorkedExample` (`scripts/learning/models/worked_example.gd`): `id`, `title`, `problem`, `steps: Array[Dictionary]`, `self_explain_prompt`, `media`; `static func pick(list, block_id) -> WorkedExample` (khớp `id`, không thì phần tử đầu, rỗng thì `null`); `media_url(asset_id)`.
- Trạng thái overlay: `step_index` (0…N−1) trong bộ nhớ, mở lại bắt đầu từ 0; không lưu, không gửi server.
