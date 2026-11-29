# Collection Postman — bài học video (F065)

Request của một lượt học video (`video_lesson`, [VIDEO_LEARNING](../../../docs/02-learning/VIDEO_LEARNING.md), feature
[F065](../../065-video-lesson/spec.md)) theo đúng thứ tự client game gọi: bắt đầu attempt, heartbeat tiến độ, resume,
trả lời câu chèn, nộp. Method, path và JSON Schema response lấy từ
[eduworld-api.v1.yaml](../../openapi/eduworld-api.v1.yaml) theo `operationId` — không định nghĩa lại contract ở đây.

| File | Nội dung |
|---|---|
| `video-lesson.postman_collection.json` | Collection **sinh từ OpenAPI** (không sửa tay) — `node specs/postman/video-lesson/generate.mjs` |
| `env.template.postman_environment.json` | Môi trường mẫu (stack compose local qua APISIX) |
| `generate.mjs` | Bộ sinh collection; `--check` báo lỗi khi collection lệch OpenAPI |

## Request

| # | Request | operationId | Kiểm |
|---|---|---|---|
| 1 | `POST /learning/activities/{activity_id}/attempts` | `startActivityAttempt` | `201` + JSON Schema `Attempt`, `render.activity_type = video_lesson`, không có khóa đáp án/`target_segment_id` (R6); lưu `attempt_id`, `cue_id`, option đầu của câu chèn |
| 2 | `POST /learning/activity-attempts/{attempt_id}/progress` | `reportActivityProgress` | `200` + `ActivityProgressState`, `watched_ratio` ∈ [0, 1]; `client_seq` tự tăng |
| 3 | `GET /learning/activity-attempts/{attempt_id}` | `getActivityAttempt` | `200` + `Attempt` (resume), không có khóa đáp án |
| 4 | `POST /learning/activity-attempts/{attempt_id}/responses` | `submitActivityResponse` | `200` + `ActivityResponseResult` (`kind = cue_answer`), `is_correct` do server chấm |
| 5 | `POST /learning/activity-attempts/{attempt_id}:submit` | `submitActivityAttempt` | `200` + `Attempt`, `status` ∈ {`submitted`, `graded`} |
| 6 | như 5, cùng `Idempotency-Key` | `submitActivityAttempt` | `Idempotent-Replayed: true` (R10) |
| 7 | như 5, key mới | `submitActivityAttempt` | `409` `application/problem+json` `ATTEMPT_ALREADY_SUBMITTED` |

`Idempotency-Key` là UUIDv7 sinh trong pre-request script (ADR-0089 §4).

## Biến môi trường

| Biến | Ý nghĩa |
|---|---|
| `base_url` | Gateway public đến `/api/v1` (local: `http://localhost:9080/api/v1`, [LOCAL_DEVELOPMENT](../../../docs/11-operations/LOCAL_DEVELOPMENT.md)) |
| `access_token` | Access token của **học sinh** qua client game (`azp = eduworld-game-backend`, R23) — đánh dấu secret, không commit |
| `tenant_id` | `X-Tenant-Id` của phiên (`PlayerBootstrap.tenant_id`) |
| `activity_id` | Activity `video_lesson` đã publish, giao cho học sinh (seed `make seed-media`) |
| `accept_language` | `vi` (mặc định) |
| `progress_position_ms` | Vị trí gửi ở heartbeat; server cắt phần tua không hợp lý (F065-AC-05/06), nên để `0` hoặc tăng dần theo thời gian thực giữa các request (`--delay-request`) |
| `cue_option_id` | Để trống = chọn option đầu của câu chèn; điền để thử đáp án cụ thể |

## Chạy

```bash
postman collection run specs/postman/video-lesson/video-lesson.postman_collection.json \
  -e specs/postman/video-lesson/env.template.postman_environment.json \
  --env-var "access_token=<token học sinh>" --env-var "tenant_id=<tenant>" --env-var "activity_id=<activity>"
```

Nộp khi chưa trả lời câu chèn bắt buộc trả `422 CUE_ANSWER_REQUIRED`; chưa xem đủ `min_watched_ratio` thì attempt vẫn
nộp được nhưng không hoàn thành (`completion_rule`, VIDEO_LEARNING). Mỗi lần chạy tạo hoặc tiếp tục một attempt của học
sinh: dùng tài khoản thử, không dùng tài khoản thật.
