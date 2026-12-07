# SIS Integration

> Trạng thái: Draft · Phiên bản: 0.5 · Owner: Backend Architect + Identity & Security Engineer · Cập nhật: 2026-12-07 (§4.3: `importSchools` bất đồng bộ qua job `school_import`; §9: khóa hash `national_student_id` có `kid`, `EW_SIS_ID_HASH_KEYS`) · 2026-12-06 (ADR-0110: phiên bản này chỉ nhập CSV; phần `contract_v1`, webhook, đồng bộ theo lịch, login sync chuyển sang [SIS_CONTRACT_SYNC](../99-deferred/SIS_CONTRACT_SYNC.md)) · 2026-11-15
> Liên quan: [ADR-0021](../adr/ADR-0021-sis-integration-theo-contract-do-eduworld-so-huu.md) · [EduWorld SIS Contract v1](../../specs/sis/eduworld-sis-contract.v1.yaml) · [ACCOUNT_PROVISIONING](ACCOUNT_PROVISIONING.md) · [IDENTITY_MAPPING](IDENTITY_MAPPING.md) · [DATA_PRIVACY](../10-security/DATA_PRIVACY.md) · OQ-01, OQ-12

> [!IMPORTANT]
> **Phiên bản này chỉ nhập CSV — [ADR-0110](../adr/ADR-0110-hoan-tich-hop-sis-khoi-phien-ban-nay-giu-nhap-csv.md) (owner 2026-12-06).** Nhập CSV (`csv_import`: `schools.csv`, `students.csv`) là cách duy nhất tạo học sinh trong tenant trường; tenant chung dùng học sinh tự đăng ký trong game (ADR-0104). Pull API `contract_v1`, webhook, đồng bộ theo lịch, conformance kit/`sis-mock`, màn SIS connection/sync run và tra cứu/đồng bộ SIS khi đăng nhập **hoãn**; thiết kế ở [SIS_CONTRACT_SYNC](../99-deferred/SIS_CONTRACT_SYNC.md). Code đã có giữ trong repo, tắt mặc định (`EW_SIS_CONTRACT_ENABLED`, mặc định `false`). Contract `specs/sis/` vẫn là nguồn tên cột CSV và JSON Schema của validator.

> [!IMPORTANT]
> **Bỏ khái niệm lớp — [ADR-0095](../adr/ADR-0095-bo-khai-niem-lop-hoc-sinh-theo-khoi.md) (owner chốt 2026-11-21).** EduWorld SIS Contract **1.3.0** bỏ `Class`, `Enrollment`, `ClassPage`, `EnrollmentPage`, op `listClasses`, `listEnrollments`, `Change.entity_kind` `class`/`enrollment`; trường/khối của học sinh lấy từ `Student.school_external_id` + `grade_level`. CSV: `classes.csv`, `enrollments.csv` bị bỏ qua kèm cảnh báo. Issue đối soát `missing_class`, `class_school_mismatch`, `orphan_enrollment`, `multi_school_enrollment`, `grade_mismatch` bị bỏ; login sync dùng `missing_placement` (thiếu trường/khối). Nội dung bên dưới còn nhắc lớp/enrollment/course/learning path/lịch/nhóm học tập sẽ được viết lại ở WP-I1 ([CODE_PLAN §4.2](../12-project/CODE_PLAN_CMS_LMS_FIRST.md#42-kế-hoạch-bỏ-khái-niệm-lớp-adr-0095)); khi mâu thuẫn, ADR-0095 và đoạn này thắng.

**Mục đích & phạm vi.** Nguồn chuẩn cho tích hợp SIS trong phiên bản này: contract do EduWorld sở hữu (làm tên cột CSV), nhập CSV, staging/reconciliation, lỗi, audit. Cách dùng dữ liệu đã nhập khi đăng nhập ở IDENTITY_MAPPING §3.2.

## 1. Nguyên tắc

| # | Nguyên tắc | Nhãn |
|---|---|---|
| 1 | **EduWorld sở hữu contract tích hợp (DTO + API).** Mỗi trường cung cấp endpoint triển khai đúng [EduWorld SIS Contract v1](../../specs/sis/eduworld-sis-contract.v1.yaml). EduWorld **không** nhận DTO riêng của từng SIS và **không** viết adapter ánh xạ theo cấu trúc SIS, vì làm vậy sẽ phá vỡ cấu trúc domain | [Confirmed] |
| 2 | Không giả định SIS cụ thể. Trường dùng SIS nào thì trường (hoặc nhà cung cấp SIS) tự dựng lớp facade theo contract; phần này nằm ngoài EduWorld | [Confirmed] |
| 3 | Godot và CMS SPA **không bao giờ** gọi SIS. Chỉ adapter SIS của module identity gọi (job `sis-sync` trong profile `worker-jobs`, lookup lúc đăng nhập trong `core-api`; ADR-0074) — cả hai **hoãn** theo ADR-0110, phiên bản này không gọi SIS | [Confirmed] |
| 4 | SIS là nguồn sự thật cho học sinh, trường, lớp, enrollment và trạng thái tài khoản học sinh (các trường dữ liệu có trong contract). SIS **không** cung cấp giáo viên hay phân công giảng dạy; nhân sự nhà trường được tạo thủ công trên Admin Portal kèm UserRole (ADR-0072) | [Confirmed] / [Confirmed] ADR-0072 |
| 5 | Contract chỉ chứa trường dữ liệu EduWorld cần (data minimization): không địa chỉ, số điện thoại, phụ huynh, ảnh, điểm SIS | [Confirmed] |
| 6 | Mọi dữ liệu từ SIS đi qua validate contract → staging → reconciliation → apply, có audit | [Confirmed] |
| 7 | Credential SIS nằm trong secret manager, không lưu plaintext trong DB, không đi qua public gateway | [Confirmed] |
| 8 | Trường chưa có API dùng `csv_import`. File CSV có cùng tên trường với DTO của contract | [Confirmed] |

## 2. Contract do EduWorld sở hữu

### 2.1. Thành phần

| Thành phần | Ai triển khai | Ai gọi | Đặc tả |
|---|---|---|---|
| **Pull API** (hoãn — ADR-0110) (`/eduworld/v1/...` trên hạ tầng của trường) | Trường / nhà cung cấp SIS | Module identity (binary `worker`) | `paths` trong `specs/sis/eduworld-sis-contract.v1.yaml` |
| **Push webhook** (tùy chọn; hoãn — ADR-0110) | EduWorld (`POST /internal/sis/webhooks/{connection_id}`) | SIS của trường | `webhooks.sisChanges` trong cùng file |
| **CSV import** | EduWorld (upload qua CMS) | School Admin | §4.3, cột = tên trường DTO |

### 2.2. Endpoint trường phải cung cấp

> **Hoãn ([ADR-0110](../adr/ADR-0110-hoan-tich-hop-sis-khoi-phien-ban-nay-giu-nhap-csv.md)).** Pull API theo contract không dùng trong phiên bản này. Thiết kế: [SIS_CONTRACT_SYNC](../99-deferred/SIS_CONTRACT_SYNC.md).

### 2.3. DTO chính (tóm tắt, chuẩn nằm trong spec)

| DTO | Trường bắt buộc | Trường tùy chọn |
|---|---|---|
| `School` | `school_external_id`, `school_code`, `name`, `status`, `updated_at` | `organization_external_id` |
| `AcademicYear` | `academic_year` (YYYY-YYYY), `start_date`, `end_date`, `is_current` | — |
| `Class` | `class_external_id`, `school_external_id`, `academic_year`, `grade_level` (1–9), `name`, `updated_at` | — |
| `Student` | `student_external_id`, `school_external_id`, `student_code`, `full_name`, `grade_level`, `status`, `updated_at` | `date_of_birth`, `national_student_id` (EduWorld chỉ lưu hash), `login{username, idp_alias, idp_subject}` |
| `Enrollment` | `student_external_id`, `class_external_id`, `start_date`, `status`, `updated_at` | `end_date` |
| `Change` / `ChangeBatch` | `sequence`, `entity_kind`, `operation` (upsert/delete), `external_id`, `occurred_at` (+ `record` khi upsert) | — |

EduWorld SIS Contract v1 **không có** thực thể `Teacher`, `TeachingAssignment` và trường `Class.homeroom_teacher_external_id` (ADR-0072). Facade gửi kèm các trường/thực thể này bị bỏ qua, không lỗi.

`School.organization_external_id` là **mã đơn vị** phía SIS. EduWorld **không** suy ra tenant từ trường này: System Admin cấu hình mỗi `sis_connection` thuộc một tenant và ánh xạ `school_external_id` → trường trong tenant đó. Trường lạ (chưa ánh xạ) xuất hiện trong dữ liệu → reconciliation issue `unmapped_school`, không tự tạo tenant/trường. Học sinh không thuộc trường nào đã ánh xạ sẽ không được đồng bộ (khi đăng nhập sẽ vào tenant chung, ADR-0026).

Enum (`status`, `role`, `subject_code`…) dùng **giá trị của EduWorld**. Trường có mã nội bộ khác (ví dụ mã môn riêng) thì tự chuyển đổi trong facade của mình.

### 2.4. Quản lý phiên bản contract

- EduWorld là bên duy nhất được sửa contract. Thay đổi đi qua merge request vào `specs/sis/` và phải có ghi chú phát hành gửi các trường.
- Trong `v1` chỉ thêm trường **tùy chọn** hoặc giá trị enum mới, báo trước tối thiểu 1 học kỳ [Confirmed]. Breaking change → `/v2` chạy song song, mỗi connection khai báo `contract_version` đang dùng.
- `GET /health` trả `contract_version`. Worker từ chối đồng bộ nếu major version khác version connection đã đăng ký.

### 2.5. Khi dữ liệu không đúng contract

| Tình huống | Xử lý |
|---|---|
| Bản ghi thiếu trường bắt buộc, sai kiểu, sai enum | Từ chối bản ghi, ghi `sis.sync_record_errors` với mã `SIS_CONTRACT_VIOLATION`, tiếp tục bản ghi khác |
| Có trường lạ ngoài contract | Bỏ qua, **không lưu**; tăng metric `eduworld_sis_contract_unknown_fields_total` để báo trường sửa facade |
| > 10% bản ghi của một run vi phạm contract (`sis_contract_violation_threshold`) | Dừng run, connection chuyển `status=contract_error`, cảnh báo School Admin + ops |
| `contract_version` major không khớp | Không chạy, `status=contract_error` |

### 2.6. Onboarding một trường

1. System Admin tạo connection `csv_import` cho tenant của trường và gán trường vào connection (`createSisConnection`, `setSisConnectionSchools` — API gateway nội bộ; connection `csv_import` không có `config`, không có secret).
2. School Admin (hoặc System Admin) nhập `schools.csv` rồi `students.csv` với **dry-run** trước, xem diff, rồi nhập thật (§4.3).
3. Xử lý xung đột ở màn "Xung đột đồng bộ" (§6.3). Dữ liệu thay đổi → tải file mới.

> **Hoãn ([ADR-0110](../adr/ADR-0110-hoan-tich-hop-sis-khoi-phien-ban-nay-giu-nhap-csv.md)).** Onboarding trường có facade `contract_v1` (conformance kit, `sis-mock`, health check, bật lịch đồng bộ). Thiết kế: [SIS_CONTRACT_SYNC](../99-deferred/SIS_CONTRACT_SYNC.md).

## 3. Kiến trúc

```mermaid
flowchart LR
  subgraph school[Hạ tầng của trường — ngoài EduWorld]
    sis[(SIS bất kỳ)] --> facade[Facade theo\nEduWorld SIS Contract v1]
  end
  subgraph worker[module identity: worker / sis]
    sch[Scheduler] --> run[SyncRun orchestrator]
    wh[Webhook receiver\n/internal/sis/webhooks/:conn] --> q[(NATS JetStream work-queue\nIDENTITY_SIS_JOBS)]
    q --> run
    run --> port{{SISProvider port}}
    port --> cc[contract_v1 client]
    port --> csv[csv_import reader]
    run --> val[Contract validator\nJSON Schema từ spec]
    val --> stg[(sis.staging_records)]
    stg --> rec[Reconciler]
    rec --> apply[Apply via ports:\norganization / identity]
    rec --> iss[(sis.reconciliation_issues)]
    apply --> ob[(outbox_events → NATS EVT_IDENTITY\nprojection ở module khác)]
  end
  cms[CMS: upload CSV / xem lỗi đồng bộ] --> api[module identity api]
  api --> obj[(Object storage)]
  api --> q
  csv --> obj
  cc -- HTTPS pull --> facade
  facade -. webhook push (HMAC) .-> wh
  apply --> kc[Keycloak Admin API\nuser + membership Organization = Tenant\nACCOUNT_PROVISIONING §2.1]
```

Trong phiên bản này chỉ nhánh `csv_import` chạy: không Scheduler, không webhook receiver, không client `contract_v1` (ADR-0110; bật lại bằng `EW_SIS_CONTRACT_ENABLED`).

## 4. Port `SISProvider` và hai cách nhận dữ liệu

### 4.1. Port

Port dùng trực tiếp DTO của contract (sinh từ `specs/sis/eduworld-sis-contract.v1.yaml` bằng `oapi-codegen` client mode). Không có kiểu `Ext*` riêng cho từng SIS.

```go
package sis

import contract "eduworld/modules/identity/internal/infrastructure/sis/contractv1" // sinh từ specs/sis

type Capability string

const (
    CapFullSync            Capability = "full_sync"
    CapDelta               Capability = "delta"
    CapWebhook             Capability = "webhook"
    CapStudentLookup       Capability = "student_lookup"
)

type Cursor string

type Page[T any] struct {
    Items      []T
    NextCursor Cursor // rỗng = hết
}

// SISProvider có đúng hai implementation: contractV1Client (HTTP) và csvImportReader.
type SISProvider interface {
    Kind() string // "contract_v1" | "csv_import"
    Health(ctx context.Context) (contract.Health, error)

    ListSchools(ctx context.Context, cur Cursor) (Page[contract.School], error)
    ListAcademicYears(ctx context.Context, schoolExtID string) ([]contract.AcademicYear, error)
    ListClasses(ctx context.Context, schoolExtID, year string, cur Cursor) (Page[contract.Class], error)
    ListStudents(ctx context.Context, schoolExtID string, cur Cursor) (Page[contract.Student], error)
    ListEnrollments(ctx context.Context, schoolExtID, year string, cur Cursor) (Page[contract.Enrollment], error)

    // Tùy chọn theo capability; không hỗ trợ trả ErrUnsupported.
    ListChanges(ctx context.Context, since Cursor) (Page[contract.Change], error)
    LookupStudent(ctx context.Context, schoolExtID, loginUsername string) (*contract.Student, error)
}

// Webhook không thuộc provider: receiver xác thực HMAC rồi validate ChangeBatch theo cùng spec.
func VerifyAndParseWebhook(secret []byte, h http.Header, body []byte, now time.Time) (contract.ChangeBatch, error)
```

Bước `mapping` chỉ chuyển DTO contract → entity domain (`org`, `identity`) theo một bảng ánh xạ cố định do EduWorld viết. Không có mapping cấu hình theo từng SIS (không JSONPath, không field-mapping trong `sis_connections.config`).

### 4.2. `contract_v1`: pull qua HTTP

> **Hoãn ([ADR-0110](../adr/ADR-0110-hoan-tich-hop-sis-khoi-phien-ban-nay-giu-nhap-csv.md)).** Provider `contract_v1` không chạy trong phiên bản này. Thiết kế: [SIS_CONTRACT_SYNC](../99-deferred/SIS_CONTRACT_SYNC.md).

### 4.3. `csv_import`: cho trường chưa có API [Confirmed, Phase 1]

School Admin upload qua CMS (`POST /api/v1/schools/{school_id}/sis-imports`; System Admin dùng `/api/v1/sis/imports` trên gateway nội bộ), ≤ 10 MB/file, có quét malware. Một import gồm một hoặc nhiều file UTF-8 (chấp nhận BOM), phân cách `,`, header bắt buộc. **Tên cột trùng tên trường DTO của contract**. Riêng `login` tách thành `login_username`, `login_idp_alias`, `login_idp_subject`.

`schools.csv`
```csv
school_external_id,school_code,name,organization_external_id,status
TH-DEMO-001,THDEMO,Trường Tiểu học Demo,ORG-DEMO,active
```

`students.csv`
```csv
student_external_id,school_external_id,student_code,full_name,date_of_birth,grade_level,status,login_username
HS-000123,TH-DEMO-001,2026000123,Nguyễn Văn An,2018-03-14,3,active,hs.thdemo.000123
```

`students.csv` xếp học sinh vào trường (`school_external_id`) và khối (`grade_level`) (ADR-0095). Từ SIS contract 1.3.0 không còn `classes.csv`, `enrollments.csv`: file cũ gửi kèm bị **bỏ qua kèm cảnh báo** (đếm `class_ignored`/`enrollment_ignored` trong stats của lần chạy), không lỗi.

Validate bằng cùng contract validator với `contract_v1`. Lỗi từng dòng ghi `sis.sync_record_errors` (số dòng, cột, mã lỗi). Import theo chế độ **all-or-nothing theo file** [Confirmed] để tránh trạng thái nửa vời. Có **dry-run** hiển thị diff trước khi áp dụng.

Luồng (F011): tạo import (`dry_run` mặc định `true`) → presigned PUT ký cả `Content-Length` (`sis_import_upload_ttl`) vào bucket private `ew-sis-imports` → job watcher HEAD object mỗi `sis_import_watch_interval` và xếp job `csv_import` vào `IDENTITY_SIS_JOBS` (`Nats-Msg-Id import:<id>:<attempt>`) → worker kiểm kích thước, quét clamd, đọc theo contract, chạy pipeline §6 với actor `system:sis-sync:<connection_id>`; quá hạn upload → `expired`. Mỗi import một file một loại bản ghi [Confirmed].

**Import trường của System Admin (`importSchools`, F011 T039 — OQ F010-1) [Confirmed — owner "chốt hết", 2026-12-07]:** `POST /api/v1/admin/schools:import` (gateway nội bộ, `platform.catalog.write`, `X-Tenant-Id` = tenant đích, Idempotency-Key) nhận `multipart/form-data` (`file`, `dry_run` mặc định `true`), CSV UTF-8 (chấp nhận BOM) với cột `code, name_vi, school_level, grade_min, grade_max` (bắt buộc) và `name_en, province_code, moet_code, address` (tùy chọn; cột lạ bỏ qua), ≤ 10 MB (`413 MEDIA_TOO_LARGE`), ≤ `school_import_max_rows` (20 000) dòng dữ liệu. API ghi file vào bucket private `ew-sis-imports` (`school-imports/<tenant>/<import_id>.csv`), ghi job `platform.school_imports` (bảng platform, chỉ `identity_platform` đọc/ghi) + audit `school_import.requested` ở tenant đích + bản ghi idempotency trong một transaction, trả `202` `SchoolImportJob` (`Location: /api/v1/admin/school-imports/{import_id}`), rồi xếp job `school_import` vào `IDENTITY_SIS_JOBS` (`Nats-Msg-Id school-import:<id>:<attempt>`). Worker nhận job (đổi `queued → running` có kiểm version, giao lặp hoặc tin của lần chạy khác không làm gì), quét clamd, đọc CSV rồi chạy cùng use case import trường (F010-AC-08: tỉnh cũ → kế thừa, thiếu tỉnh → `pending_review`, tỉnh lạ/trùng mã → lỗi dòng) trong **một transaction** ở tenant đích (dry-run rollback); kết quả `succeeded` (kể cả khi có lỗi dòng) hoặc `failed` (`malware_detected`, `unreadable_csv`, `missing_column`, `too_many_rows`, `scanner_unavailable`, `temporarily_unavailable`, `timeout` — báo bằng một lỗi ở dòng 1, dòng header); lỗi dòng đánh số theo dòng của file (dòng 1 = header), tối đa 1000; audit `school_import.processed` (chỉ số đếm và mã). Lỗi tạm thời (storage, clamd, DB) xử lý theo đoạn "Thử lại job import" bên dưới; job `school-import-watch` (`sis_import_watch_interval`) xếp lại (cùng `Nats-Msg-Id`) job `queued` mà tin bị mất quá `school_import_requeue_after` (1 phút), đánh `failed/timeout` job `queued` quá `school_import_queued_ttl` (1 giờ) hoặc `running` quá `school_import_run_timeout` (30 phút). `GET /api/v1/admin/school-imports/{import_id}` (`getSchoolImport`, không cần `X-Tenant-Id`) đọc job trong platform scope.

**Thử lại job import (`csv_import`, `school_import`) [Confirmed — owner "chốt hết", 2026-12-07]:** mỗi import lưu số lần chạy hiện tại (`attempt`, bắt đầu 1) và mỗi lần chạy là **một tin riêng** trong `IDENTITY_SIS_JOBS` (`Nats-Msg-Id import:<id>:<attempt>` / `school-import:<id>:<attempt>`): JetStream bỏ tin trùng của cùng một lần chạy trong cửa sổ chống trùng (10 phút), còn lần chạy mới luôn được nhận — trước đây watcher đẩy lại cùng `Nats-Msg-Id` nên lần thử lại bị coi là trùng (live run 2026-12-07, [quickstart F011 §6](../../specs/011-sis-sync-provisioning/quickstart.md)). Handler chỉ xử lý tin có `attempt` bằng `attempt` đang lưu (tin cũ/trùng không làm gì; tin không có `attempt`, xếp trước bản sửa, = lần 1) và nhận job bằng cập nhật có kiểm version. Khi một bước lỗi tạm (object storage, clamd, DB): import về `queued` với `attempt + 1`, tin hiện tại được ack, watcher (`sis-import-watch` / `school-import-watch`) đăng tin của lần mới sau `import_job_retry_backoff` (30 s, 1, 2, 4 phút); lỗi ở lần thứ `import_job_max_attempts` (5) → `failed` với mã `scanner_unavailable` (clamd không quét được) hoặc `temporarily_unavailable`, không chờ `school_import_queued_ttl`. Pipeline import trả lỗi nghiệp vụ không đổi được khi chạy lại (connection/trường không còn hợp lệ) → `failed` `run_rejected` ngay. **Fail closed:** không có kết quả quét clamd thì file không bao giờ được đọc hay import. **Đẩy lại cũng fail closed:** watcher không đăng được tin (NATS lỗi) thì import giữ nguyên trạng thái (vẫn thấy qua `getSisImport`/`getSchoolImport`), lỗi được trả cho job runner, các import khác trong lô vẫn được xử lý, lần chạy sau đăng lại; import vẫn `queued` quá `school_import_queued_ttl` (1 giờ, tính từ lúc tạo) hoặc đã được worker nhận (`running` / `validating` / `applying`) mà không xong quá `school_import_run_timeout` (30 phút: worker chết, tin mất) → `failed` mã `timeout` — áp dụng cho cả import trường lẫn import học sinh, không import nào bị mất lặng lẽ. Import học sinh: mã lỗi nằm trong audit `sis_import.processed` (`metadata.failure`); import trường: một lỗi ở dòng 1.

## 4.4. Nhận biết SIS nguồn khi đăng nhập (ADR-0046)

- Học sinh nhập từ CSV mang khóa nguồn `(sis_connection_id, student_external_id)` của connection `csv_import` phục vụ trường; provisioning ghi `identity.sis_identity_links` ([ACCOUNT_PROVISIONING §2](ACCOUNT_PROVISIONING.md)). Thuật toán nhận diện: [IDENTITY_MAPPING §3.2](IDENTITY_MAPPING.md).
- Verify khi đăng nhập chỉ dựa trên dữ liệu **đã nhập**; phiên bản này không gọi SIS lúc đăng nhập.
- File CSV đổi trạng thái học sinh sang `inactive/suspended/transferred_out` → phiên sau bị chặn và phiên hiện tại bị thu hồi (event `user.access_revoked`).

> **Hoãn ([ADR-0110](../adr/ADR-0110-hoan-tich-hop-sis-khoi-phien-ban-nay-giu-nhap-csv.md)).** On-demand lookup (ADR-0046 mục 4) không chạy. Thiết kế: [SIS_CONTRACT_SYNC](../99-deferred/SIS_CONTRACT_SYNC.md).

## 4.5. Đồng bộ khi đăng nhập — login sync (ADR-0061)

Trong phiên bản này (`EW_SIS_CONTRACT_ENABLED = false`) đăng nhập game **không gọi SIS**: học sinh có trường/khối hiệu lực từ dữ liệu đã nhập → tiếp tục; thiếu → `403 NO_ACTIVE_ENROLLMENT` (`missing_placement`, ADR-0095). Không tra cứu chặn, không xếp job `login_refresh`. `login_events.sis_connection_id` vẫn được ghi (ADR-0046 mục 8). Bootstrap trả trường, khối, tỉnh/thành từ module identity.

> **Hoãn ([ADR-0110](../adr/ADR-0110-hoan-tich-hop-sis-khoi-phien-ban-nay-giu-nhap-csv.md)).** Tra cứu chặn (nhánh B), làm mới nền (nhánh C), giới hạn đồng thời và circuit breaker của login sync. Thiết kế: [SIS_CONTRACT_SYNC](../99-deferred/SIS_CONTRACT_SYNC.md).

### 4.6. Ánh xạ trường SIS vào danh mục trường và tỉnh/thành (ADR-0060)

- DTO `School` của contract **v1.1** có thêm trường tùy chọn `province_code` (mã tỉnh theo danh mục EduWorld, ví dụ `vn.ha-noi`), `moet_code`, `school_level` — thay đổi bổ sung, tương thích ngược ([spec](../../specs/sis/eduworld-sis-contract.v1.yaml)).
- `province_code` là mã **đơn vị cũ** (`vn.old.*`) → tự ánh xạ sang đơn vị hiện hành qua `catalog.province_successions`, ghi cảnh báo `province_outdated`.
- Thiếu `province_code` hoặc mã không có trong danh mục → trường vào trạng thái `pending_review`; Tenant Admin chọn tỉnh/thành khi duyệt (Admin Portal) — `reconciliation_issue` `school_province_missing`. Học sinh của trường vẫn đăng nhập được (tỉnh/thành chỉ dùng hiển thị và báo cáo).
- `moet_code` trùng với trường khác → không tự gộp, tạo `reconciliation_issue` `school_duplicate`.

## 5. Chế độ đồng bộ

| Chế độ | Khi nào | Phạm vi | Ghi chú |
|---|---|---|---|
| CSV import | Thủ công | File | Như §4.3. File học sinh được coi là full của trường: bản ghi biến mất → `missing_in_source`, **không xóa ngay**; sau 2 lần nhập liên tiếp vẫn thiếu → đề xuất deactivate (`deactivation_review`); vượt `sis_missing_review_ratio` (5%) hai lần liên tiếp → một issue `deactivation_review` cấp trường |

Một connection chỉ có một run chạy tại một thời điểm (Valkey lock `ew:identity:sis:lock:<connection_id>`, TTL 10 phút, gia hạn heartbeat).

> **Hoãn ([ADR-0110](../adr/ADR-0110-hoan-tich-hop-sis-khoi-phien-ban-nay-giu-nhap-csv.md)).** Full sync theo lịch, delta sync, webhook, on-demand lookup và login sync. Thiết kế: [SIS_CONTRACT_SYNC](../99-deferred/SIS_CONTRACT_SYNC.md).

## 6. Staging & reconciliation

### 6.1. Bảng

| Bảng (schema `sis`) | Mục đích |
|---|---|
| `sis_connections` | `connection_id`, `tenant_id` (connection thuộc một tenant; tenant `unit` có thể dùng một connection cho nhiều trường, hoặc mỗi trường một SIS khác nhau), danh sách trường ở bảng `sis_connection_schools` (không dùng mảng), `provider_kind` (`contract_v1` | `csv_import`), `contract_version`, `config` (base_url, auth_type, token_url, schools[] — không secret, không field-mapping), `secret_ref`, `status` (active/auth_error/contract_error/paused), `delta_watermark`, `schedule` |
| `sync_runs` | `run_id`, `connection_id`, `mode` (`full`/`delta`/`webhook`/`csv_import`), `status` (`queued`/`running`/`succeeded`/`partially_failed`/`failed`), `started_at`, `finished_at`, `stats` (jsonb: fetched/created/updated/unchanged/errors) |
| `staging_records` | `run_id`, `entity_kind`, `external_id`, `payload` (jsonb, đã chuẩn hóa), `raw_hash`, `action` (create/update/noop/deactivate), `status` |
| `sis_connection_schools` | `(sis_connection_id, school_id)`, `active_from`, `active_to`; **một trường chỉ có một connection active** (unique partial index `school_id WHERE active_to IS NULL AND deleted_at IS NULL`) — ADR-0046 |
| `sis_links` | Ánh xạ bản ghi SIS ↔ entity nội bộ. **Khóa nguồn học sinh `(sis_connection_id, student_external_id)`** là unique; `student_external_id` chỉ duy nhất trong một SIS (hai SIS trùng mã không bị nhầm); `last_hash` |
| `student_login_keys` | `(sis_connection_id, login_type ∈ {username, idp}, login_key, student_external_id)`; `login_key` = `login.username` hoặc `login.idp_alias + ":" + login.idp_subject` từ DTO contract; unique `(sis_connection_id, login_type, login_key)`. Dùng để xác định SIS nguồn khi đăng nhập lần đầu qua IdP ([IDENTITY_MAPPING §3.2](IDENTITY_MAPPING.md)) |
| `sync_record_errors` | Lỗi validate/apply theo bản ghi |
| `reconciliation_issues` | Xung đột cần người xử lý: `issue_type`, `entity refs`, `suggested_action`, `status`, `resolved_by` |

Staging giữ `sis_staging_retention` (30 ngày) rồi **ẩn danh hóa** payload (chứa PII) và bị loại khỏi truy vấn; ứng dụng không hard-delete (ADR-0028), partition cũ giữ lại, không gỡ trong Release 1.0 (ADR-0070).

### 6.2. Luồng

```mermaid
sequenceDiagram
  participant R as SyncRun
  participant P as SISProvider
  participant S as staging_records
  participant C as Reconciler
  participant O as organization/identity ports
  R->>P: List*/ChangesSince (phân trang)
  P-->>R: ExtRecords
  R->>R: Chuẩn hóa (trim, Unicode NFC, tên, enum) + validate
  R->>S: Ghi staging (raw_hash)
  R->>C: Reconcile(run_id)
  C->>C: So sánh với sis_links.last_hash → create/update/noop
  C->>C: Áp quy tắc xung đột (§6.3)
  alt Không xung đột
    C->>O: Apply theo thứ tự: school → class → student → enrollment
    O-->>C: ok (+ outbox events)
  else Xung đột
    C->>C: Tạo reconciliation_issue, bỏ qua bản ghi
  end
  C->>R: stats
```

Apply trong transaction theo **lô 500 bản ghi**, mỗi lô idempotent (dựa trên `raw_hash`). Event sinh ra: `student.synced`, `student.placement_changed` (ADR-0095), `user.status_changed`, `school.synced` (không còn `class.synced`, `enrollment.changed`).

**UserRole không đến từ SIS (ADR-0066, ADR-0072):** Release 1.0 SIS không đồng bộ nhân sự, nên mọi UserRole của nhân sự nhà trường là `source = manual` do Tenant Admin/School Admin gán trên Admin Portal; enum `source` không có giá trị `sis`. Học sinh không bao giờ nhận role portal.

**SIS quyết định tenant của người dùng (ADR-0026).** Các event trên được consumer `keycloak-membership` dùng để đồng bộ membership Keycloak Organization (mỗi **Tenant** là một Organization, ADR-0026): học sinh là member đúng tenant chứa trường có enrollment active (membership nhân sự theo UserRole, không theo SIS); chuyển sang trường thuộc tenant khác → gỡ org cũ, thêm org mới, thu hồi phiên cũ; chuyển trường trong cùng tenant `unit` không đổi membership ([ACCOUNT_PROVISIONING §2.1](ACCOUNT_PROVISIONING.md)). Vì vậy dữ liệu SIS sai trường có thể khiến học sinh vào sai tenant hoặc rơi vào tenant chung: lỗi `school_external_id` của học sinh/enrollment phải được xử lý ở reconciliation trước khi apply.

### 6.3. Conflict matrix

| Tình huống | Phát hiện | Xử lý tự động | Cần người |
|---|---|---|---|
| Bản ghi mới, chưa có link | Không có `sis_links` | Tạo entity + link | — |
| Bản ghi đổi nội dung | `raw_hash` khác | Update trường do SIS sở hữu | — |
| `external_id` mới nhưng trùng `student_code` + ngày sinh với HS khác trong cùng trường | Rule trùng lặp | Không | `possible_duplicate` |
| HS xuất hiện ở trường mới, có `national_student_id` hash trùng HS trường khác | Rule chuyển trường | Link vào user cũ nếu chính sách cho phép auto-transfer [Confirmed: tự động khi trong cùng tenant `unit`] | Khác tenant → `transfer_confirmation` |
| **Chuyển trường giữa hai SIS** (trường mới dùng connection khác), `national_student_id` hash trùng | Rule chuyển SIS (ADR-0046 mục 6) | Chuyển `identity.sis_identity_links` sang `(connection mới, external_id mới)`, link cũ `status = superseded`; cập nhật thuộc tính Keycloak `ew_sis_connection`/`ew_external_id`; User và dữ liệu học tập/game giữ nguyên. Tự động trong cùng tenant `unit` theo policy | Khác tenant → `transfer_confirmation` |
| **Username hoặc email trùng** (không phân biệt hoa thường) với tài khoản khác trên toàn hệ thống, kể cả tenant khác hoặc tài khoản soft-delete chưa ẩn danh hóa (ADR-0067, [ADR-0069](../adr/ADR-0069-username-email-duy-nhat-theo-tenant-va-dang-nhap-khong-chon-tenant.md)) | Unique `lower(username)`/`lower(email)` ở `identity.users` + Keycloak `duplicateEmailsAllowed=false` | Không tạo, không ghi đè tài khoản kia; bản ghi chờ `pending_identifier` | `duplicate_identifier` — **cùng một người** (liên kết định danh SIS hoặc Tenant Admin xác nhận) → thêm membership vào tài khoản sẵn có (nhân sự làm nhiều trường: thêm UserRole; học sinh: enrollment tenant mới); **người khác** → trường đổi username theo mẫu có mã trường |
| Khóa đăng nhập (`student_login_keys`) trùng giữa hai bản ghi | Unique theo connection; trùng **giữa hai connection** → phát hiện khi đăng nhập | Không tự chọn | `ambiguous_login` → `IDENTITY_CONFLICT` khi đăng nhập |
| Bản ghi biến mất trong full sync | Thiếu trong run | `missing_in_source` | Sau 2 lần → `deactivation_review` nếu vượt ngưỡng |
| Bản ghi/Change loại `class`/`enrollment` hoặc file `classes.csv`/`enrollments.csv` (SIS contract < 1.3.0) | `entity_kind` đã gỡ (ADR-0095 D6) | **Bỏ qua kèm cảnh báo**, không lưu, không từ chối | — |
| Lên khối / đổi khối | `grade_level` của bản ghi học sinh đổi | Cập nhật `org.students.grade_level`, phát `student.placement_changed` | — |
| Trường thiếu/không khớp tỉnh/thành | `province_code` thiếu hoặc không có trong danh mục; mã cũ | Mã cũ → ánh xạ qua kế thừa; thiếu → trường `pending_review` | `school_province_missing` (§4.6) |
| Trường do EduWorld sở hữu (nickname, avatar, settings game) | — | **Không bao giờ ghi đè từ SIS** | — |
| Admin sửa tay trường do SIS sở hữu | `override` flag | Lần sync sau ghi đè + cảnh báo trong CMS | — |
| Status `inactive` / `graduated` / `transferred_out` | Status | `user.status=deactivated` (trừ `transferred_out`), học sinh không còn hiệu lực (`org.students.status=inactive`), `student.placement_changed` | — |
| Status `suspended` | Status | `user.status=locked` | — |
| Học sinh **đã bị dọn do không đăng nhập** (`delete_reason = 'inactive_cleanup'`, ADR-0032) xuất hiện lại trong sync | `sis_links` trỏ tới user đã soft-delete | **Không tự khôi phục**; cập nhật trường do SIS sở hữu trên bản ghi đã xóa; khôi phục chỉ khi học sinh đăng nhập lại hoặc School Admin khôi phục | `cleaned_up_student_in_sis` (thông tin) |
| Học sinh có enrollment active ở **hai trường** cùng lúc | Rule tenant duy nhất | Không apply enrollment thứ hai; giữ membership tenant hiện tại | `multi_school_enrollment` (học sinh chỉ thuộc một tenant, ADR-0026) |

Quyền sở hữu trường: SIS sở hữu `full_name`, `student_code`, `date_of_birth`, `grade_level`, `status`, enrollment; EduWorld sở hữu mọi dữ liệu game/học tập.

## 7. Error handling & retry

| Lỗi | Phân loại | Xử lý |
|---|---|---|
| Payload sai schema | Data | Ghi `sync_record_errors`, tiếp tục bản ghi khác |
| Lỗi apply DB | Bug/ràng buộc | Rollback lô, ghi lỗi, tiếp tục lô sau; > 10% lô lỗi → dừng run (`sis_contract_violation_threshold`) |

> **Hoãn ([ADR-0110](../adr/ADR-0110-hoan-tich-hop-sis-khoi-phien-ban-nay-giu-nhap-csv.md)).** Lỗi và retry của client `contract_v1` (timeout, 429, 401/403, 410, phân trang) và webhook, circuit breaker theo connection. Thiết kế: [SIS_CONTRACT_SYNC](../99-deferred/SIS_CONTRACT_SYNC.md).

## 8. Audit & quan sát

- Mỗi SyncRun và mọi thay đổi apply ghi `audit.audit_logs` (`actor = system:sis-sync:<connection_id>`, `action`, `entity`, diff trường thay đổi — **không** ghi full PII payload).
- Metrics (Prometheus):
  - `eduworld_sis_sync_runs_total{connection,mode,status}`
  - `eduworld_sis_sync_duration_seconds{connection,mode}`
  - `eduworld_sis_records_total{connection,entity,action}`
  - `eduworld_sis_record_errors_total{connection,entity,code}`
  - `eduworld_sis_reconciliation_issues_open{connection,type}`
  - `eduworld_sis_last_success_timestamp{connection}` → alert nếu > 26 giờ
  - `eduworld_sis_contract_unknown_fields_total{connection,entity}` (trường lạ bị bỏ, §2.5)
  - `eduworld_sis_http_requests_total{connection,operation,status}` (client `contract_v1`, `status` = `2xx`/`4xx`/`429`/`5xx`/`error`)
  - `eduworld_sis_webhook_total{result}` (`accepted`/`replay`/`unauthorized`/`not_found`/`invalid`/`unavailable`)
  - `eduworld_sis_sync_runs_skipped_total{connection,reason}` (`locked`/`not_active`/`circuit_open`)
  - Metric của client `contract_v1`, webhook và lịch (`eduworld_sis_http_requests_total`, `eduworld_sis_webhook_total`, `eduworld_sis_sync_runs_skipped_total`) không phát sinh khi phần này hoãn (ADR-0110).
- Dashboard CMS cho School Admin: lần đồng bộ gần nhất, số lỗi, danh sách issue cần xử lý.

## 9. Bảo mật

- Credential (API key, client secret, cert) lưu secret manager; `sis_connections.secret_ref` chỉ là tham chiếu. Worker đọc lúc chạy, không log.
- Outbound tới SIS qua egress cố định (IP tĩnh để SIS allowlist), TLS 1.2+, kiểm tra cert; mTLS nếu SIS hỗ trợ.
- Endpoint `/api/v1/sis/*` (API quản trị cho người, **chỉ trên APISIX internal**/VPN quản trị — ADR-0009, [API_DESIGN §9.15](../07-backend/API_DESIGN.md)) chỉ cho School Admin/Platform Admin: xem run, quản trị kết nối (danh sách và quản trị kết nối chỉ System Admin, `platform.sis_connection.manage`) — không bao giờ trả credential. School Admin dùng gateway public theo trường cho upload CSV (`/api/v1/schools/{school_id}/sis-imports`) và xung đột đồng bộ (`/api/v1/schools/{school_id}/reconciliation-issues`, F052). Endpoint machine-to-machine (webhook SIS, trigger nội bộ) ở `/internal/sis/*`, không publish ra public gateway.
- **Khóa hash `national_student_id` có `kid` (OQ F011-2, F011 T042) [Confirmed — owner "chốt hết", 2026-12-07]:** `EW_SIS_ID_HASH_KEYS = "kid:secret,kid:secret…"` (khóa hiện hành đứng đầu; `kid` khớp `^[a-z0-9][a-z0-9_-]{0,31}$`, không trùng; secret ≥ `sis_id_hash_secret_min_bytes` (16) byte; danh sách sai → binary không khởi động, thông báo lỗi không chứa secret). Khóa đơn cũ `EW_SIS_ID_HASH_KEY` vẫn hiệu lực với `kid = default` (trừ khi danh sách đã có `default`). Hash mới dùng khóa hiện hành và lưu `sis.synced_students.national_student_id_hash_kid` (NULL = hash trước khi có `kid`, tức khóa `default`); so khớp chuyển trường thử hash của **mọi** khóa còn hiệu lực, nên xoay khóa không làm gãy so khớp. Gỡ khóa cũ khi không còn dòng mang `kid` đó (lần nhập đầy đủ ghi lại hash bằng khóa mới). Không log khóa hay hash.
- File CSV upload: mã hóa at-rest, xóa sau 30 ngày, quét malware, giới hạn kích thước, chống CSV injection khi xuất lại (prefix `'` cho ô bắt đầu bằng `=+-@`).

## 10. API

| Method | Path | Quyền |
|---|---|---|
| GET | `/api/v1/sis/connections` | system_admin (`platform.sis_connection.manage`, lọc `tenant_ids`); role tenant → `403` |
| POST | `/api/v1/schools/{school_id}/sis-imports` (+ `dry_run`) | school_admin (scope trường) |
| GET | `/api/v1/schools/{school_id}/sis-imports/{import_id}` | school_admin |
| POST | `/api/v1/sis/imports` | system_admin (`X-Tenant-Id` tenant đích) |
| POST | `/api/v1/admin/schools:import` (`importSchools`, multipart, `202`) · GET `/api/v1/admin/school-imports/{import_id}` (`getSchoolImport`) | system_admin (`platform.catalog.write`; POST: `X-Tenant-Id` tenant đích, Idempotency-Key) — §4.3 |
| POST | `/api/v1/sis/connections` | system_admin (`X-Tenant-Id`, Idempotency-Key; `csv_import` hoặc `contract_v1`) |
| PATCH | `/api/v1/sis/connections/{connection_id}` | system_admin (JSON Merge Patch, If-Match; kích hoạt lại chạy health check) |
| POST | `/api/v1/sis/connections/{connection_id}:health-check` | system_admin — hoãn (ADR-0110, health check của `contract_v1`) |
| POST | `/api/v1/sis/connections/{connection_id}/sync-runs` (hoãn — ADR-0110, đồng bộ ngay của `contract_v1`) | school_admin (scope trường, `school_id` bắt buộc), system_admin (Idempotency-Key; `dry_run`) |
| GET | `/api/v1/sis/connections/{connection_id}/sync-runs` · `/api/v1/sis/runs/{run_id}` · `/errors` | school_admin |
| PUT | `/api/v1/admin/sis/connections/{connection_id}/schools` | system_admin (bảng nối `sis_connection_schools`) |
| GET | `/api/v1/schools/{school_id}/reconciliation-issues` (gateway public, `listSchoolReconciliationIssues`) | school_admin, tenant_admin (scope trường; `tenant.sis.read`) |
| POST | `/api/v1/schools/{school_id}/reconciliation-issues/{issue_id}:resolve` (gateway public, `resolveSchoolReconciliationIssue`; `fixed_in_source`/`ignore`, `reason` bắt buộc, Idempotency-Key) | school_admin (scope trường; `tenant.sis.import`, audit `sis.reconciliation_issue.resolved`) |
| GET | `/api/v1/sis/reconciliation-issues` (gateway nội bộ) | system_admin (`platform.sis_connection.manage`, lọc `tenant_ids`) |
| POST | `/api/v1/sis/reconciliation-issues/{id}:resolve` (gateway nội bộ) | system_admin (audit) |
| POST | `/internal/sis/webhooks/{connection_id}` | SIS (HMAC), chỉ mạng nội bộ/allowlist — hoãn (ADR-0110): không mount khi `EW_SIS_CONTRACT_ENABLED = false` |

## 11. Kiểm thử

- Contract validator: fixture hợp lệ và vi phạm cho từng DTO (thiếu trường bắt buộc, sai enum, trường lạ), CSV mẫu cùng tên cột với DTO.
- Kịch bản: import lần đầu; import lại không đổi (0 update); đổi lớp; chuyển trường cùng org/khác org; học sinh biến mất; dữ liệu lỗi một dòng; webhook replay bị chặn.
- Hiệu năng: full sync 50.000 học sinh trong < 15 phút [Confirmed].
- Phần hoãn (mock/fake SIS server, nhận biết SIS nguồn qua lookup): [SIS_CONTRACT_SYNC](../99-deferred/SIS_CONTRACT_SYNC.md) §8.
