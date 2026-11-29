# EventDLQNotEmpty

> Runbook của alert `EventDLQNotEmpty` (F131). Ngưỡng và điều kiện thuộc [MONITORING §5](../MONITORING.md#5-alert-rules--confirmed) — runbook không định nghĩa ngưỡng. Rule: `deploy/observability/prometheus/rules/async.yaml` · Mức: **warning**.

## Triệu chứng

- Thông báo: _Dead letter stream <stream> holds messages_
- Điều kiện (MONITORING §5): `nats_stream_total_messages{stream=~"DLQ_.*"} > 0`

## Tác động

Có event không xử lý được sau MaxDeliver.

## Chẩn đoán

1. Xem message trong stream `DLQ_<SERVICE>` (nats-box qua `make ops-job`), không chép payload chứa dữ liệu cá nhân ra ngoài
2. Đếm dead letter chưa xử lý theo consumer và lớp lỗi trong database của module nhận (chỉ cột metadata, không đọc `payload`): `SELECT consumer, left(error, 80), count(*), min(created_at) FROM infra.dead_letters WHERE resolved_at IS NULL GROUP BY 1, 2`
3. Dry run lệnh replay cho consumer lỗi để biết bao nhiêu event sẽ chạy lại, bao nhiêu đã xử lý, bao nhiêu không hợp lệ/quá hạn (bước 2 của Xử lý, không có `--execute`)

## Xử lý

1. Sửa nguyên nhân (deploy bản sửa) và kiểm event mới không còn vào DLQ
2. Replay theo [EVENT_DESIGN §7](../../07-backend/EVENT_DESIGN.md) — job một lần sao chép môi trường của `worker-jobs` (DSN `<module>_platform`), **dry run trước**:
   `scripts/ops/run-ops-job.sh --env=<staging|production> --like=worker-jobs -- replay --module=<module nhận> --consumer=<module>.<handler> --from=<RFC 3339> [--to=…] [--error="<lớp lỗi>"] [--event-type=…]`
   Đọc báo cáo JSON (stdout của job): `outcomes.replay` (sẽ chạy lại), `already_processed`, `invalid`, `expired`; rồi chạy lại cùng lệnh thêm `--execute` (đặt `EW_ACTOR=<người chạy>` để ghi vào audit)
3. Kiểm kết quả: exit 0; `dead_letters_resolved` khớp số dòng của bước Chẩn đoán 2; audit `ops.dead_letters.replayed` có `run_id`. Exit 2: còn event `failed`/`invalid`/`expired` — xem `failures` (đã che), sửa tiếp rồi chạy lại (idempotent nhờ `processed_events`); `invalid`/`expired` quyết định bằng tay, không xóa dòng
4. Message trong stream `DLQ_<SERVICE>` không bị xóa (hết hạn theo retention của stream, EVENT_DESIGN §8), nên alert còn bật tới khi hết hạn: silence theo dòng dưới, `comment` ghi `run_id` của lần replay

Silence trong lúc xử lý phải có người tạo và lý do (Alertmanager `createdBy` + `comment`), thời hạn ngắn nhất cần thiết.

## Leo thang

Không gọi ngoài giờ.

## Liên quan

- [EVENT_DESIGN](../../07-backend/EVENT_DESIGN.md)
- [MONITORING §5](../MONITORING.md#5-alert-rules--confirmed)
- [runbooks/README](README.md)
