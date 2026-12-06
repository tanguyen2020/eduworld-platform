# ADR-0110 — Hoãn tích hợp SIS khỏi phiên bản này, giữ nhập CSV

> **Trạng thái:** Accepted · một phần supersedes ADR-0021, ADR-0046, ADR-0061 (hoãn, không bỏ) · **Ngày:** 2026-12-06 · **OQ:** OQ-01 · **Tài liệu:** [SIS_INTEGRATION](../09-identity/SIS_INTEGRATION.md) (nhập CSV) · [SIS_CONTRACT_SYNC](../99-deferred/SIS_CONTRACT_SYNC.md) (phần hoãn) · [CODE_PLAN](../12-project/CODE_PLAN_CMS_LMS_FIRST.md) (F011, F017) · [Chỉ mục ADR](README.md)

## Bối cảnh

ADR-0021, ADR-0046 và ADR-0061 thiết kế tích hợp SIS đầy đủ: trường dựng facade theo EduWorld SIS Contract (`contract_v1`), EduWorld kéo dữ liệu theo lịch (full/delta), nhận webhook, tra cứu SIS khi học sinh đăng nhập (login sync, on-demand lookup), bộ conformance test và `sis-mock` cho trường tự kiểm. F011 (`csv_import`) và F017 (`contract_v1`) đã hiện thực các phần này.

Ngày 2026-12-06 owner quyết định: **phiên bản này không làm tích hợp SIS, trừ nhập CSV trường và học sinh.** Chưa có trường pilot nào có API theo contract (OQ-01); vận hành kết nối SIS (credential, egress IP tĩnh, lịch đồng bộ, conformance của từng trường) là chi phí không cần cho pilot; đường đăng nhập không nên phụ thuộc hệ thống ngoài khi chưa có trường cần.

## Quyết định

1. **Giữ trong phiên bản này — nhập CSV (F011 `csv_import`).** Upload `schools.csv`, `students.csv` (School Admin qua `/api/v1/schools/{school_id}/sis-imports`, System Admin qua `/api/v1/sis/imports` trên gateway nội bộ), dry-run, validator theo tên trường DTO của EduWorld SIS Contract, staging, reconciliation và màn "Xung đột đồng bộ", provisioning tài khoản học sinh, trạng thái tài khoản từ file CSV. File `specs/sis/eduworld-sis-contract.v1.yaml` giữ nguyên vì là nguồn tên cột CSV và JSON Schema của validator. Nhập CSV là **cách duy nhất** tạo học sinh trong tenant trường; tenant chung dùng học sinh tự đăng ký trong game (ADR-0104).
2. **Hoãn khỏi phiên bản này:**
   - provider `contract_v1` (pull HTTP theo contract), full sync và delta sync **theo lịch** (job `sis-scheduler`), webhook push (`/internal/sis/webhooks/{connection_id}`), đồng bộ ngay (`triggerSisSync`) và sync run của `contract_v1`;
   - quản trị SIS connection `contract_v1` (health check, ánh xạ trường, credential) và các màn portal tương ứng: tab "SIS" của menu "Tích hợp", số connection theo trạng thái, action `action.platform_admin.tenants.sis_connections` trên giao diện;
   - bộ conformance test (`specs/postman/sis-conformance/`) và `sis-mock` cho trường tự kiểm facade;
   - **tra cứu và đồng bộ SIS khi đăng nhập**: login sync của ADR-0061 (nhánh B tra cứu chặn, nhánh C làm mới nền `login_refresh`) và on-demand lookup của ADR-0046 mục 4 (hàng "Không có trong dữ liệu đã đồng bộ").
   - Trong PRD: FR-SIS-004, FR-SIS-009, FR-ORG-018 hoãn; FR-SIS-001 và FR-SIS-003 hoãn phần API/`contract_v1`, giữ phần contract làm tên cột CSV và `csv_import`.
3. **Code đã có giữ trong repo, tắt mặc định, đảo được.** Không xóa code, không migration, không đổi contract OpenAPI/SIS:
   - Backend đọc biến môi trường `EW_SIS_CONTRACT_ENABLED` (mặc định `false`, tham số `sis_contract_enabled` ở CONFIG_DEFAULTS). Khi `false`: không đăng ký job `sis-scheduler`; không mount webhook SIS; login sync **không gọi SIS** (không tra cứu chặn, không xếp `login_refresh`) nhưng vẫn kiểm học sinh có trường/khối hiệu lực (`NO_ACTIVE_ENROLLMENT`, ADR-0095) và vẫn ghi `sis_connection_id` vào `login_events` (ADR-0046 mục 8).
   - API `/api/v1/sis/connections*` giữ nguyên quyền (`platform.sis_connection.manage`, chỉ System Admin, gateway nội bộ): nhập CSV cần một connection `csv_import` đang hoạt động phục vụ trường, do System Admin tạo và gán trường qua API (portal chưa bao giờ có màn tạo connection); nhập CSV của System Admin và xung đột liên tenant cũng nằm trong nhóm operation này. Portal không hiển thị màn connection/sync run. Gọi trực tiếp API đồng bộ ngay của `contract_v1` chỉ còn là thao tác vận hành thủ công, không có lịch.
   - Portal đọc khóa runtime tùy chọn `sisContractEnabled` (`/config.json`, dev `VITE_SIS_CONTRACT_ENABLED`); vắng = `false` = ẩn màn SIS connection và sync run. Menu "Nhập CSV" (`menu.school_lms.sis_sync`) và các action của nó không đổi khóa, chỉ đổi nhãn.
   - Compose local: `sis-mock` chỉ chạy khi bật profile `sis` (`docker compose --profile sis up sis-mock`); không service nào phụ thuộc nó.
   - Cảnh báo Prometheus và runbook SIS giữ nguyên (không có metric thì không kích hoạt).
4. **Tài liệu.** Thiết kế phần hoãn chuyển sang [docs/99-deferred/SIS_CONTRACT_SYNC.md](../99-deferred/SIS_CONTRACT_SYNC.md); [SIS_INTEGRATION](../09-identity/SIS_INTEGRATION.md) chỉ còn sở hữu nhập CSV và pipeline dùng chung (validator, staging, reconciliation, audit). Feature F017 chuyển `Deferred` trong CODE_PLAN; F011 ghi "chỉ `csv_import` trong phiên bản này". AGENTS.md R34 thêm SIS vào danh sách không triển khai.
5. **Mở lại** cần ADR mới: bật `EW_SIS_CONTRACT_ENABLED` và `sisContractEnabled`, chuyển tài liệu về cây chính, kiểm lại F017 (test, quickstart, conformance) trên stack trước khi đánh dấu lại `Done`.

## Hệ quả

(+) Pilot không phụ thuộc SIS bên ngoài; đường đăng nhập không gọi hệ thống ngoài; bớt bề mặt vận hành và bảo mật (credential SIS, egress, webhook). Code và test của F017 còn nguyên nên mở lại nhanh.
(−) Dữ liệu học sinh của trường chỉ cập nhật khi trường tải file CSV mới; trạng thái nghỉ học từ SIS không tự lan trong một chu kỳ đồng bộ (FR-SIS-008 chỉ theo lần nhập CSV). Code `contract_v1` không chạy trong môi trường thật nên có thể lệch dần với phần còn lại; test unit/integration của F017 vẫn chạy trong CI để giảm rủi ro này.

## Phương án đã loại

- **Xóa code `contract_v1`**: trái yêu cầu owner (giữ code, đảo được) và mất công đã làm.
- **Chỉ ẩn trên portal, để job và login sync chạy**: vẫn gọi SIS trên đường đăng nhập và theo lịch nếu có connection `contract_v1`, trái phạm vi đã chốt.

## Lịch sử thay đổi

| Ngày | Thay đổi | Nguồn |
|---|---|---|
| 2026-12-06 | Tạo ADR, Accepted | Owner |
