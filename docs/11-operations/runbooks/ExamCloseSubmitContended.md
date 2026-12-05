# ExamCloseSubmitContended

> Runbook của alert `ExamCloseSubmitContended` (F131). Ngưỡng và điều kiện thuộc [MONITORING §5](../MONITORING.md#5-alert-rules--confirmed) — runbook không định nghĩa ngưỡng. Rule: `deploy/observability/prometheus/rules/learning.yaml` · Mức: **warning**.

## Triệu chứng

- Thông báo: _Exam window close left contended attempts to exam.autosubmit_
- Điều kiện (MONITORING §5): Lúc đóng cửa sổ thi có attempt không nộp được sau 3 lượt thử lại tại chỗ (`increase(eduworld_exam_close_submit_contended_total[15m]) > 0`)

## Tác động

Attempt không bị mất: job `exam.autosubmit` nộp sau, với reason `auto_timeout` thay vì `window_closed` ([EXAM_ENGINE §7.2](../../02-learning/EXAM_ENGINE.md#72-tự-động-nộp-khi-hết-giờ)). Học sinh có thể thấy kết quả muộn hơn vài chục giây; báo cáo session ghi lý do nộp khác.

## Chẩn đoán

1. Tìm log WARN `exam close: attempt left to exam.autosubmit after contended submits` (trường `attempt_id`, `exam_session_id`) quanh thời điểm alert.
2. Kiểm tra attempt đã được nộp: `status = submitted`, `submit_reason = auto_timeout` sau deadline + grace.
3. Nếu counter tăng liên tục: xem có client gửi lưu đáp án/heartbeat dồn dập (vòng lặp retry) vào đúng lúc đóng cửa sổ, và độ trễ ghi của database `eduworld_learning`.

## Xử lý

1. Xác nhận job `exam.autosubmit` (worker `jobs`) đang chạy; nếu không, khởi động lại để các attempt còn lại được nộp.
2. Nếu một client gây tranh chấp lặp lại, báo đội game client kiểm tra single-flight của lưu đáp án.

Silence trong lúc xử lý phải có người tạo và lý do (Alertmanager `createdBy` + `comment`), thời hạn ngắn nhất cần thiết.

## Leo thang

Không gọi ngoài giờ. Leo thang lên đội backend learning nếu attempt vẫn `in_progress` sau deadline + grace.

## Liên quan

- [EXAM_ENGINE §7.2](../../02-learning/EXAM_ENGINE.md#72-tự-động-nộp-khi-hết-giờ)
- [MONITORING §5](../MONITORING.md#5-alert-rules--confirmed)
- [runbooks/README](README.md)
