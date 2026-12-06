# Contracts: F149 — Ví dụ mẫu giải từng bước tới tay học sinh: `getLesson` trả khối `worked_example` an toàn hiển thị và overlay Godot từng bước

**Spec**: [../spec.md](../spec.md) · **Plan**: [../plan.md](../plan.md)

## 1. API (OpenAPI)

| operationId | Method + path | Spec | Permission | Trạng thái |
|---|---|---|---|---|
| `getLesson` | `GET /api/v1/learning/lessons/{lesson_id}` (route người chơi, `game_player`) | `specs/openapi/eduworld-api.v1.yaml` → `modules/learning.v1.yaml` | học sinh (F031, R23) | Có sẵn (F031) — response `Lesson` **thêm** `worked_examples[]` tùy chọn (F149-AC-01…AC-05) |
| `submitActivityResponse`, `getActivityAttemptReview`, kết quả/phân tích bài thi (mọi response chứa `AnswerFeedback`) | có sẵn | như trên | có sẵn | Có sẵn (F030, F042) — `AnswerFeedback` **thêm** `worked_example_block_id` tùy chọn (F149-AC-06) |

Không có endpoint, permission, menu/action hay `x-portal-action` mới (danh mục portal ADR-0090 không đổi).

## 2. Facade giữa module (spec internal)

| operationId | Module gọi → module nhận | Spec | `x-allowed-callers` · `x-context-required` | Trạng thái |
|---|---|---|---|---|
| — | Không có facade mới hay đổi | — | — | — |

## 3. Realtime (AsyncAPI)

| Message | Hướng | Trạng thái |
|---|---|---|
| — | Không có message mới | — |

## 4. Event (NATS)

| Event | Phát / Tiêu thụ | Payload schema | Trạng thái |
|---|---|---|---|
| — | Không có event mới (xem ví dụ không phải evidence, CONTENT_MODEL §9.2) | — | — |

## 5. JSON Schema nội dung

| Schema | Dùng để | Trạng thái |
|---|---|---|
| `specs/schemas/lesson.schema.json#/$defs/workedExample` | Nguồn hình dạng khối khi soạn (F024) | Không đổi |
| `specs/schemas/question.schema.json#/$defs/richContent` | Hình dạng rich content | Không đổi |

## 6. Delta cần thực hiện

Mọi thay đổi là **cộng thêm thuộc tính tùy chọn vào response** — không breaking (oasdiff). Sửa nguồn `specs/openapi/eduworld-api.v1.yaml`, rồi `node scripts/openapi/split-public.mjs`.

1. `components.schemas.Lesson.properties.worked_examples`:

   ```yaml
   worked_examples:
     type: array
     maxItems: 100
     description: Ví dụ mẫu từng bước của version bài trả về (khối worked_example theo thứ tự; CONTENT_MODEL §9.2, F149) — an toàn hiển thị, không LaTeX, không objective_ids; vắng khi version không có ví dụ
     items:
       $ref: '#/components/schemas/WorkedExampleView'
   ```

   (`maxItems` 100 = `LessonAuthoringInput.blocks.maxItems`.)
2. `components.schemas.WorkedExampleView` (mới): `required: [id, problem, steps]`; `id` (`type: string`, `maxLength: 64`, `pattern: ^we_[a-z0-9_]{1,40}$`), `title` (i18nText như nguồn `lesson.schema.json`: `oneOf` chuỗi `maxLength: 1000` hoặc `{vi, en}` mỗi bản `maxLength: 1000` — khi hiện thực thay cho `$ref LearningName` vì `LearningName` chỉ cho 255 ký tự và không nhận chuỗi thuần mà khối đã lưu có thể có), `problem` (`$ref DisplayRichContent`), `steps` (`type: array`, `minItems: 1`, `maxItems: 8`, items `{required: [content], properties: {content: $ref DisplayRichContent, audio_ref: $ref Uuid}}`), `self_explain_prompt` (`$ref DisplayRichContent`), `media` (`maxItems: 50`, items như `QuestionRender.media`, `required: [asset_id, url, kind]`: `asset_id` Uuid, `url` `maxLength: 2048` `format: uri`, `kind` enum `image|audio|video`).
3. `components.schemas.DisplayRichContent` (mới, cùng hình dạng `AttemptItem.stem`): `type: object`, `additionalProperties: true`, `maxProperties: 4`, `required: [blocks]`, `blocks` (`type: array`, `minItems: 1`, `maxItems: 100`, items object mở), `audio_ref` (Uuid); mô tả: khối `math` là `{type: math, math_ref, speech_text}`, không `latex`. Không đổi `AttemptItem.stem` trong F149 (tránh đổi kiểu sinh ngoài phạm vi).
4. `components.schemas.AnswerFeedback.properties.worked_example_block_id`: `type: string`, `maxLength: 64`, `pattern: ^we_[a-z0-9_]{1,40}$`, mô tả "id khối worked_example mà câu hỏi tham chiếu (QUESTION_BANK §2, F149); chỉ có khi có worked_example_ref".
5. Example: `getLesson` `200` có một `worked_examples` (đề bài, 3 bước, một bước có khối `math` `math_ref` + `speech_text`, một `audio_ref` với mục `media`) và `ActivityResponseResult` example có `worked_example_block_id`.
6. Mã sinh: `make gen MOD=learning`; `make gen-check`. Game: `node src/game/tools/gen_fixtures.mjs` thêm `openapi/Lesson.json` (+ cập nhật `ActivityResponseResult.json`, `AttemptReview.json`), `manifest.json` khớp.
7. Kiểm: `make specs-lint` (Spectral + rule `maxLength`), `node scripts/openapi/split-public.mjs --check`, `node scripts/specs/check-enums.mjs`, `make specs-breaking` (0 breaking).
8. Tài liệu sở hữu: [CONTENT_MODEL §9.2](../../../docs/02-learning/CONTENT_MODEL.md#92-khối-worked_example-confirmed) (học sinh nhận ví dụ qua `getLesson.worked_examples`, công thức như render payload), [STUDENT_GAME_UX_LEARNING §4.8](../../../docs/05-ux/STUDENT_GAME_UX_LEARNING.md#48-phản-hồi-theo-phương-án-sau-khi-chấm-ped-04) (overlay từng bước, trạng thái chưa xem được).
