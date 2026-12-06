# SIS qua API — `contract_v1`, webhook, đồng bộ theo lịch, đồng bộ khi đăng nhập (hoãn)

> Trạng thái: Draft · Phiên bản: 0.4 · Owner: Backend Architect + Identity & Security Engineer · Cập nhật: 2026-12-06 (tách từ SIS_INTEGRATION v0.4 theo ADR-0110)
> Liên quan: [ADR-0110](../adr/ADR-0110-hoan-tich-hop-sis-khoi-phien-ban-nay-giu-nhap-csv.md) · [ADR-0021](../adr/ADR-0021-sis-integration-theo-contract-do-eduworld-so-huu.md) · [ADR-0046](../adr/ADR-0046-nhan-biet-sis-nguon-cua-hoc-sinh-khi-dang-nhap.md) · [ADR-0061](../adr/ADR-0061-dong-bo-du-lieu-hoc-sinh-tu-sis-khi-dang-nhap.md) · [SIS_INTEGRATION](../09-identity/SIS_INTEGRATION.md) (nhập CSV, pipeline dùng chung) · [EduWorld SIS Contract v1](../../specs/sis/eduworld-sis-contract.v1.yaml)

> [!WARNING]
> **Deferred — không triển khai thêm ([ADR-0110](../adr/ADR-0110-hoan-tich-hop-sis-khoi-phien-ban-nay-giu-nhap-csv.md), owner 2026-12-06).** Version này chỉ nhập CSV trường và học sinh. Thiết kế dưới đây (pull API `contract_v1`, webhook, đồng bộ theo lịch, conformance kit/`sis-mock`, tra cứu và đồng bộ SIS khi đăng nhập) giữ làm tham khảo cho phiên bản sau. Code F017 đã có nằm nguyên trong repo, **tắt mặc định** bằng `EW_SIS_CONTRACT_ENABLED = false` (backend) và khóa runtime `sisContractEnabled` (portal); `sis-mock` chỉ chạy với profile compose `sis`. AI coding agent không đọc tài liệu này để triển khai; mở lại cần ADR mới (ADR-0082 mục 3).

Pipeline dùng chung (validator, staging, reconciliation, apply, audit) và nhập CSV ở [SIS_INTEGRATION](../09-identity/SIS_INTEGRATION.md); số mục "§" trong phần dưới là số mục của tài liệu đó trước khi tách.

## 1. Endpoint trường phải cung cấp

| Endpoint | Bắt buộc | Capability |
|---|---|---|
| `GET /health` (trả `contract_version`, `capabilities`) | Có | — |
| `GET /schools` | Có | `full_sync` |
| `GET /schools/{school_external_id}/academic-years` | Có | `full_sync` |
| `GET /schools/{id}/classes?academic_year=` | Có | `full_sync` |
| `GET /schools/{id}/students` | Có | `full_sync` |
| `GET /schools/{id}/enrollments?academic_year=` | Có | `full_sync` |
| `GET /changes?since=` | Tùy chọn | `delta` |
| `GET /schools/{id}/students/lookup?login_username=` | Tùy chọn | `student_lookup` |
| Gửi `POST` webhook tới EduWorld | Tùy chọn | `webhook` |

Quy ước chung: JSON `snake_case`, phân trang cursor (`data` + `page.next_cursor/has_more`, `limit` ≤ 1000), ngày ISO-8601, lỗi theo RFC 9457, tôn trọng `Retry-After` khi 429. Xác thực: OAuth2 client credentials (khuyến nghị), API key + IP allowlist, mTLS (tùy chọn kết hợp).

## 2. Onboarding một trường

1. EduWorld cung cấp cho trường: file spec, tài liệu này, **bộ conformance test** và mock server sinh từ spec: Postman collection sinh từ contract (`specs/postman/sis-conformance/`, hướng dẫn trong `README.md` cùng thư mục, chạy bằng Postman CLI) và `sis-mock` (Prism static mock, dữ liệu demo TH Demo A trong `examples` của contract). CI chạy cùng bộ test vào `sis-mock` ở mọi thay đổi `specs/sis/` (F017).
2. Trường/nhà cung cấp SIS dựng facade theo contract trên môi trường test, chạy conformance test đến khi pass.
3. Platform Admin tạo `sis_connection` (base URL, phương thức auth, `secret_ref`, `contract_version`, lịch sync), chạy `HealthCheck` + full sync **dry-run**, rồi School Admin duyệt diff.
4. Bật lịch đồng bộ. Chưa có facade thì dùng `csv_import` song song.

## 3. `contract_v1`: pull qua HTTP

- Cấu hình connection: `base_url`, `auth_type` (`oauth2_client_credentials` | `api_key` | `mtls`), `token_url` (nếu OAuth2), `secret_ref`, `contract_version`, `schools[]` (danh sách `school_external_id` thuộc connection).
- Client giới hạn tốc độ `sis_client_rate`: 10 req/s mỗi connection, timeout 15 s/request, tôn trọng `Retry-After` [Confirmed — Technical Architect 2026-11-16].
- Mỗi response được validate theo JSON Schema trích từ spec trước khi vào staging (§2.5).
- Credential theo `auth_type` [Confirmed, F017]: `api_key` = giá trị khóa (header `X-Api-Key`); `oauth2_client_credentials` = JSON `{client_id, client_secret}`, token lấy lại một lần khi hết hạn giữa run; `mtls` = một file PEM chứng chỉ + khóa. Ánh xạ trường: `config.schools[]` = `{school_external_id, school_id}` (chỉ dùng trường đang active trên connection). Webhook dùng `webhook_secret_ref` riêng.

## 4. Nhận biết SIS nguồn khi đăng nhập (ADR-0046)

- Mỗi connection gắn **một tenant** và **một tập trường** (`sis_connection_schools`); mỗi trường chỉ một connection active. Do đó từ trường của học sinh luôn suy ra đúng một SIS nguồn.
- Mỗi bản ghi học sinh đồng bộ mang khóa nguồn `(sis_connection_id, student_external_id)` và các khóa đăng nhập lấy từ trường `login` của DTO contract (`username`, `idp_alias` + `idp_subject`) lưu ở `student_login_keys`.
- Provisioning ghi `identity.sis_identity_links` (nguồn quyết định) và thuộc tính Keycloak `ew_tenant`/`ew_sis_connection`/`ew_external_id` (chỉ gợi ý) — [ACCOUNT_PROVISIONING §2](../09-identity/ACCOUNT_PROVISIONING.md).
- Verify khi đăng nhập dựa trên dữ liệu đã đồng bộ; SIS chỉ được gọi theo các nhánh của **login sync** (§4.5, ADR-0061). Thuật toán nhận diện: [IDENTITY_MAPPING §3.2](../09-identity/IDENTITY_MAPPING.md).
- Sync phát hiện học sinh `inactive/suspended/transferred_out` → cập nhật trạng thái → phiên sau bị chặn và phiên hiện tại bị thu hồi (event `user.access_revoked`).

## 5. Đồng bộ khi đăng nhập — login sync (ADR-0061)

Mục tiêu: học sinh thuộc SIS luôn có trong database EduWorld đủ dữ liệu game cần hiển thị (trường, lớp, khối, thông tin theo DTO contract) ngay khi vào game, mà không biến SIS thành điểm nghẽn ở giờ cao điểm (ADR-0045). Login sync **bổ sung** cho full/delta/webhook (§5), không thay thế.

| Nhánh | Điều kiện (tại `POST /api/v1/auth/game/login`, sau khi Keycloak xác thực) | Hành vi | Đăng nhập |
|---|---|---|---|
| **A. Đủ & mới** | Có `synced_students` + enrollment active + trường + lớp; `last_synced_at` trong `sis_login_refresh_after_hours` (mặc định 24 giờ) | Không gọi SIS | Tiếp tục ngay |
| **B. Thiếu dữ liệu bắt buộc** | Lần đầu đăng nhập, hoặc chưa có trường/khối hiệu lực (ADR-0095) | **Blocking lookup**: `GET /schools/{school_external_id}/students/lookup` của đúng connection (ADR-0046), timeout `sis_login_sync_timeout_ms` (3.000 ms) → contract validator → reconciliation → apply (cùng pipeline §6) | Có lớp → tiếp tục; vẫn thiếu lớp → `NO_ACTIVE_ENROLLMENT` + `reconciliation_issue` `missing_class`; SIS lỗi/timeout/không có capability `student_lookup` → dùng dữ liệu đồng bộ gần nhất, nếu vẫn thiếu → `NO_ACTIVE_ENROLLMENT` |
| **C. Có nhưng cũ** | Đủ dữ liệu nhưng `last_synced_at` cũ hơn ngưỡng | **Refresh nền**: đặt job `login_refresh` vào JetStream work-queue `IDENTITY_SIS_JOBS` (khóa gộp trùng `student:<sis_connection_id>:<student_external_id>`, `Nats-Msg-Id` chống trùng trong 10 phút) | Tiếp tục ngay bằng dữ liệu hiện có |

```mermaid
sequenceDiagram
  autonumber
  participant G as Godot
  participant ID as module identity
  participant DB as eduworld_identity
  participant Q as NATS IDENTITY_SIS_JOBS
  participant SIS as SIS của trường
  participant SVC as game/learning/competition/chat
  G->>ID: POST /auth/game/login
  ID->>DB: synced_students + enrollment + school + class
  alt A. Đủ và mới
    ID-->>G: bootstrap (trường, khối)
  else B. Thiếu dữ liệu bắt buộc
    ID->>SIS: students/lookup (timeout 3 s, giới hạn đồng thời theo connection)
    alt Có kết quả hợp lệ
      SIS-->>ID: Student DTO
      ID->>DB: validate → reconcile → apply (+ outbox)
      ID-->>G: bootstrap
    else Lỗi, timeout hoặc vẫn chưa có trường/khối hiệu lực
      ID-->>G: 403 NO_ACTIVE_ENROLLMENT (missing_placement)
    end
  else C. Có nhưng cũ
    ID->>Q: job login_refresh (gộp trùng)
    ID-->>G: bootstrap (dữ liệu hiện có)
    Q->>ID: worker xử lý job
    ID->>SIS: students/lookup
    ID->>DB: validate → reconcile → apply (+ outbox)
  end
  DB-->>SVC: student.synced / student.placement_changed / school.synced qua NATS → ref.*
```

- **Bootstrap trả về trường, khối, tỉnh/thành từ module identity** (không còn lớp — ADR-0095), nên lần đăng nhập đầu hiển thị đúng ngay; các module khác cập nhật projection `ref.students`, `ref.schools` qua event ([DATABASE_DESIGN §2.17](../07-backend/DATABASE_DESIGN.md)).
- **Bảo vệ khi tải cao:** tối đa `sis_login_sync_concurrency` (20) lookup đồng thời mỗi connection; vượt giới hạn hoặc circuit breaker connection đang mở → nhánh B dùng dữ liệu đồng bộ gần nhất (nếu đủ) hoặc trả `NO_ACTIVE_ENROLLMENT` kèm thông điệp "thử lại sau ít phút"; nhánh C chỉ xếp job. Không có retry đồng bộ trên đường đăng nhập.
- **Circuit breaker theo connection** (`sis_login_sync_breaker`): 5 lookup lỗi liên tiếp mở mạch 30 giây [Confirmed]; khi mở, nhánh B xử lý như vượt giới hạn.
- **Quan sát:** metric `eduworld_sis_login_sync_total{branch,result}` (`branch` = `fresh`/`blocking`/`background`; `result` = `ok`/`timeout`/`error`/`missing_placement`/`throttled`), `eduworld_sis_login_sync_duration_seconds`; cảnh báo khi tỷ lệ `timeout` nhánh B > 5% trong 10 phút ([MONITORING](../11-operations/MONITORING.md)).
- `login_events.sis_connection_id` và kết quả sync được ghi lại (ADR-0046 mục 8).
- Phạm vi dữ liệu đúng DTO contract (ADR-0021); không lấy trường ngoài contract.

## 6. Chế độ đồng bộ

| Chế độ | Khi nào | Phạm vi | Ghi chú |
|---|---|---|---|
| Full sync | Hằng đêm 01:00 ICT [Confirmed]; đầu năm học; theo yêu cầu admin | Toàn bộ trường của connection | Phát hiện xóa (bản ghi biến mất) → đánh dấu `missing_in_source`, **không xóa ngay**; sau 2 lần full sync liên tiếp vẫn thiếu → đề xuất deactivate (`deactivation_review`); vượt `sis_missing_review_ratio` (5%) hai lần liên tiếp → một issue `deactivation_review` cấp trường. Import CSV có file học sinh được coi là full của trường |
| Delta sync | Mỗi 15 phút giờ hành chính [Confirmed], khi trường khai báo capability `delta` | `ListChanges(since)` (`GET /changes`); 410 → full sync | Watermark lưu `sis.sis_connections.delta_watermark` sau khi apply thành công |
| Webhook | Real-time khi SIS hỗ trợ | Thay đổi đơn lẻ | Endpoint `/internal/sis/webhooks/{connection_id}` chỉ trên gateway nội bộ/allowlist IP; payload `ChangeBatch` theo contract; xác thực HMAC + timestamp ±5 phút + chống replay theo `delivery_id` (`ew:identity:sis:wh:nonce:<id>` TTL 10 phút); đẩy vào JetStream work-queue `IDENTITY_SIS_JOBS`, xử lý như delta |
| CSV import | Thủ công | File | Như §4.3 |
| On-demand lookup | Lần đầu đăng nhập qua IdP mà không tìm thấy trong dữ liệu đã đồng bộ (ADR-0046) | 1 học sinh | Chỉ gọi **đúng các connection** của các trường thuộc tenant xác định được, có capability `student_lookup`; gọi **song song**, timeout 3 s mỗi connection; kết quả vẫn qua contract validator + reconciliation trước khi tạo link |

| Login sync | Mỗi lần học sinh đăng nhập (§4.5, ADR-0061) | 1 học sinh | Nhánh B blocking (thiếu dữ liệu) hoặc nhánh C nền (dữ liệu cũ > 24 giờ); không phải SyncRun, không giữ lock connection |

Một connection chỉ có một SyncRun chạy tại một thời điểm (Valkey lock `ew:identity:sis:lock:<connection_id>`, TTL 10 phút, gia hạn heartbeat).

## 7. Lỗi và retry của `contract_v1` và webhook

| Lỗi | Phân loại | Xử lý |
|---|---|---|
| Timeout, 5xx, network | Transient | Retry theo `sis_retry_backoff`: exponential backoff + jitter 1 s, 2 s, 4 s… tối đa 6 lần; tôn trọng `Retry-After` |
| 429 | Rate limit | Backoff theo header; giảm concurrency của client `contract_v1` |
| 401/403 | Credential | Dừng run, `status=failed`, cảnh báo ops + School Admin; connection `status=auth_error` |
| Webhook xử lý lỗi | — | Giữ trong JetStream work-queue `IDENTITY_SIS_JOBS` (ack sau khi xử lý xong), redeliver sau 5 phút, tối đa 5 lần → `DLQ_IDENTITY` (`ew.dlq.identity.sis_jobs`); job chờ lock của connection giao lại sau 30 giây, không tính vào DLQ |
| 410 khi delta | Watermark hết hạn | Run delta `failed` (`SIS_WATERMARK_EXPIRED`, không tính circuit breaker), watermark giữ nguyên, xếp một full sync `trigger = fallback_full` |
| `has_more` không kèm `next_cursor` mới | Contract | Dừng run `failed` (`SIS_PAGINATION_INVALID`), không lặp vô hạn |

Circuit breaker cho mỗi connection (`sis_circuit_breaker`): 5 run liên tiếp thất bại → tạm dừng lịch, chỉ chạy khi admin kích hoạt lại. Các giá trị trong mục này [Confirmed — Technical Architect 2026-11-16].

## 8. Kiểm thử

- Mock SIS server sinh từ `specs/sis/eduworld-sis-contract.v1.yaml` dùng làm môi trường test cho worker; cùng bộ conformance test được giao cho trường để kiểm tra facade của họ.
- Fake SIS server (httptest) mô phỏng phân trang, 429, 5xx, webhook có/không chữ ký hợp lệ.
- Nhận biết SIS nguồn (ADR-0046): hai SIS cùng gửi `student_external_id = HS-0001` cho hai học sinh khác nhau → hai bản ghi, hai link, không nhầm; đăng nhập IdP khớp 0/1/2 bản ghi; lookup timeout ở một connection không chặn connection khác; chuyển trường giữa hai SIS giữ nguyên User và dữ liệu (TC-AUTH-030…035 trong [TEST_STRATEGY](../12-project/TEST_STRATEGY.md)).
