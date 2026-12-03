# CompetitionRatingRecomputeFailed

> Runbook của alert `CompetitionRatingRecomputeFailed` (F142). Ngưỡng và điều kiện thuộc [MONITORING §5](../MONITORING.md#5-alert-rules--confirmed) — runbook không định nghĩa ngưỡng. Rule: `deploy/observability/prometheus/rules/competition.yaml` · Mức: **warning**.

## Triệu chứng

- Thông báo: _Rating recomputes after a match void failed 10 times in 24 h_
- Điều kiện (MONITORING §5): `eduworld_rating_recompute_failed_total` tăng ≥ 10 trong 24 giờ

## Tác động

Sau khi một vô hiệu trận được duyệt ([ANTI_CHEAT §9.1](../../10-security/ANTI_CHEAT.md), ADR-0109), một hoặc nhiều khóa rating chưa được tính lại: rating, tier và bảng metric `rating` của học sinh liên quan vẫn là giá trị cũ. Điểm thi đấu, bracket và thông báo không bị ảnh hưởng (đã áp trong transaction duyệt hoặc consumer khác).

## Chẩn đoán

1. Trang "Vi phạm thi đấu" (Game Operations Console) → tab "Đề xuất vô hiệu" → chi tiết vô hiệu: dòng tính lại `failed` và mã lỗi ngắn.
2. Đọc `competition.rating_recomputes` (`status = 'failed'`, `attempts`, `last_error`, `next_attempt_at`) bằng role đọc vận hành — không có PII trong `last_error`.
3. `timeout`: kiểm tra độ trễ PostgreSQL và khóa dòng `ratings` (trận đang ghi kết quả cùng khóa).
4. `recompute_error`: kiểm tra Ranking Rules version của các trận trong chuỗi (`rule_version_id` của `rating_changes`) còn đọc được.

## Xử lý

1. Sửa nguyên nhân (cấu hình Ranking Rules, kết nối DB); job `rating-recompute-retry` tự quét lại các dòng `failed` còn dưới 10 lần.
2. Dòng đã đủ 10 lần: đặt lại `attempts`/`next_attempt_at` qua migration dữ liệu có review (không sửa tay trên production), job sẽ tính lại; không sửa `rating_changes` hay `ratings` bằng tay.

Silence trong lúc xử lý phải có người tạo và lý do (Alertmanager `createdBy` + `comment`), thời hạn ngắn nhất cần thiết.

## Leo thang

Không gọi ngoài giờ.

## Liên quan

- [COMPETITION_SYSTEM](../../01-game-design/COMPETITION_SYSTEM.md)
- [MONITORING §5](../MONITORING.md#5-alert-rules--confirmed)
- [runbooks/README](README.md)
