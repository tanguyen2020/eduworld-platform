# ChatMembershipSyncLagHigh

> Runbook của alert `ChatMembershipSyncLagHigh` (F120 T052). Ngưỡng và điều kiện thuộc [MONITORING §5](../MONITORING.md#5-alert-rules--confirmed) — runbook không định nghĩa ngưỡng. Rule: `deploy/observability/prometheus/rules/chat.yaml` · Mức: **warning**.

## Triệu chứng

- Thông báo: _chat.membership is behind (p95 lag above 30 s or more than 1000 pending): blocks freeze direct channels late_
- Điều kiện (MONITORING §5): `histogram_quantile(0.95, eduworld_chat_membership_sync_lag_seconds) > 30` trong 10' hoặc `eduworld_consumer_pending{consumer="chat.membership"} > 1000` trong 10'

## Tác động

Consumer `chat.membership` (profile `worker-events`) áp `user.blocked`/`user.unblocked` vào channel `direct` của cặp học sinh (đóng băng/mở lại, F120-AC-15). Khi chậm, channel trực tiếp của cặp đã chặn nhau hiển thị trạng thái mở lâu hơn bình thường; đường gửi vẫn từ chối tin của cặp có block (facts `Blocks`, kiểm tra đồng bộ trước khi đóng băng) và fan-out vẫn lọc block hai chiều (T061), nên đây là mức warning chứ không phải sự cố an toàn. Thành viên club đồng bộ cùng transaction, không đi qua consumer này.

## Chẩn đoán

1. Dashboard consumer: `eduworld_consumer_pending{consumer="chat.membership"}`, `eduworld_events_consumed_total{consumer="chat.membership",result=~"retry|dlq"}`.
2. `worker-events` còn chạy và scrape được (`up`), log `chat.membership` (chỉ id, không nội dung — R14).
3. PostgreSQL `eduworld_chat` (pool, khóa) và stream `EVT_CHAT` của NATS (`nats_consumer_num_pending{stream="EVT_CHAT"}`).
4. `DLQ_CHAT` có event `user.blocked`/`user.unblocked` không (`ChatDLQNotEmpty`).

## Xử lý

1. Scale hoặc khởi động lại `worker-events`; sửa nguyên nhân DB/NATS.
2. Event trong DLQ: sửa nguyên nhân rồi replay (`worker replay --execute`, idempotent theo `processed_events`).
3. Theo dõi `eduworld_chat_membership_sync_lag_seconds` về dưới ngưỡng; alert tự hết.

Silence trong lúc xử lý phải có người tạo và lý do (Alertmanager `createdBy` + `comment`), thời hạn ngắn nhất cần thiết.

## Leo thang

Không cần gọi ngoài giờ: tạo ticket cho đội sở hữu (thẻ `module`/`service`) và theo dõi trong giờ làm việc; leo thang như critical nếu alert critical liên quan cùng bắn.

## Liên quan

- [CHAT_SYSTEM](../../03-social-multiplayer/CHAT_SYSTEM.md)
- [MONITORING §5](../MONITORING.md#5-alert-rules--confirmed)
- [runbooks/README](README.md)
