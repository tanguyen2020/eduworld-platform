# SelfRegistrationSpike

> Runbook của alert `SelfRegistrationSpike` (F135, ADR-0104). Ngưỡng và điều kiện thuộc [MONITORING §5](../MONITORING.md#5-alert-rules--confirmed) — runbook không định nghĩa ngưỡng. Rule: `deploy/observability/prometheus/rules/identity.yaml` · Mức: **warning**.

## Triệu chứng

- Thông báo: _Self-registrations in the last hour above 3x the 7-day hourly average_
- Điều kiện (MONITORING §5): `eduworld_self_registration_total{result="created"}` trong 1 giờ vượt ngưỡng tối thiểu và vượt 3× trung bình mỗi giờ của 7 ngày trước

## Tác động

Có thể có tạo tài khoản ảo hàng loạt trong tenant `common` (spam, chiếm tên đăng nhập), hoặc một đợt dùng thử hợp lệ (trường giới thiệu cho học sinh). Giới hạn theo thiết bị và trần toàn cục vẫn chặn phần vượt.

## Chẩn đoán

1. `eduworld_self_registration_total` theo `result`: tỉ lệ `device_limit` và `busy` cao là dấu hiệu lạm dụng.
2. Audit `user.self_registration_rejected` (lý do mã) và `user.self_registered` theo thời gian; danh sách học sinh tenant `common` lọc "Tự đăng ký" trên portal.
3. Không tra theo IP (không lưu IP thô, R23); HMAC thiết bị trong `identity.self_registrations.device_id_hash` cho biết có tập trung vào ít thiết bị không.

## Xử lý

1. Nếu là lạm dụng: System Admin tắt `self_registration_enabled` (Cấu hình hệ thống → "Học sinh tự đăng ký trong game", có lý do, audit); khôi phục mật khẩu vẫn chạy.
2. Khóa các tài khoản ảo bằng luồng khóa sẵn có (F016) có lý do; không xóa vật lý (R21).
3. Nếu là đợt dùng thử hợp lệ: ghi nhận, không cần thao tác; cân nhắc báo đội sản phẩm.

Silence trong lúc xử lý phải có người tạo và lý do (Alertmanager `createdBy` + `comment`), thời hạn ngắn nhất cần thiết.

## Leo thang

Không cần gọi ngoài giờ; ticket cho đội identity, báo Platform Safety Team nếu thấy tài khoản ảo gửi tin lạ.

## Liên quan

- [ACCOUNT_PROVISIONING §3.5](../../09-identity/ACCOUNT_PROVISIONING.md#35-học-sinh-tự-đăng-ký-trong-game-adr-0104)
- [ADR-0104](../../adr/ADR-0104-hoc-sinh-tu-dang-ky-trong-game-vao-tenant-chung.md)
- [MONITORING §5](../MONITORING.md#5-alert-rules--confirmed)
- [runbooks/README](README.md)
