# Quickstart: F011 — Đồng bộ SIS bằng CSV và provisioning tài khoản

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F010.
- Lệnh: `make up`, `make seed`, `make run-core-api`, `make run-worker PROFILE=jobs` (job SIS), `make run-worker PROFILE=events` ([LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)).
- Tài khoản demo: `ad.truong.a` (School Admin TH Demo A), `ad.truong.b`, `sa.admin`; học sinh `hs.an.3a`, `hs.chi.3b`.
- Bộ CSV mẫu theo [SIS_INTEGRATION §4.3](../../docs/09-identity/SIS_INTEGRATION.md) đặt ở `src/backend/modules/identity/tests/fixtures/sis/th-demo-a/`.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `ad.truong.a` gọi `createSisImport` với `dry_run=true` | Diff create/update/noop; không có thay đổi DB nghiệp vụ | F011-AC-01 |
| 2 | Thêm dòng sai enum + cột lạ vào `students.csv`, import | Dòng sai `SIS_CONTRACT_VIOLATION` (dòng, cột), file không áp; cột lạ bị bỏ qua, metric tăng | F011-AC-02, F011-AC-03 |
| 3 | Import CSV đúng (không dry-run) với `Idempotency-Key` | `sync_run` `succeeded`; event `school.synced`, `class.synced`, `student.synced`, `enrollment.changed`; audit | F011-AC-04, F011-AC-06 |
| 4 | Import lại cùng file | 0 update | F011-AC-05 |
| 5 | `ad.truong.b` gọi `getSisImport` của TH Demo A | `404` | F011-AC-07 |
| 6 | Kiểm Keycloak user học sinh mới | User local, role `student`, member Organization `th-demo-a`, `external_identities` + `sis_identity_links` active, `user.provisioned` | F011-AC-08, F011-AC-12 |
| 7 | Import học sinh có username trùng (khác hoa thường) với học sinh khác ở `pgd-demo` | Không tạo; issue `duplicate_identifier` | F011-AC-10 |
| 8 | Resolve issue với `resolution = same_person` | Thêm membership vào tài khoản sẵn có | F011-AC-11 |
| 9 | Import học sinh không có enrollment | Issue `missing_class` | F011-AC-15 |
| 10 | Đăng nhập `hs.an.3a` (qua F013 hoặc gọi `LoginSync` trong test) với dữ liệu mới / thiếu lớp / cũ > ngưỡng | 0 lời gọi lookup / connection `csv_import` không gọi lookup, dùng dữ liệu gần nhất hoặc `NO_ACTIVE_ENROLLMENT` / một job `login_refresh` | F011-AC-18, F011-AC-20, F011-AC-21 |
| 11 | Import `status=suspended` cho `hs.chi.3b` | `locked`, `user.status_changed` + `user.access_revoked` | F011-AC-23 |
| 12 | `sa.admin` tạo connection `csv_import` cho `th-demo-a`, gán TH Demo A; tạo connection thứ hai gán lại TH Demo A | Lần đầu OK + audit; lần hai `409 SIS_SCHOOL_ALREADY_CONNECTED`; response không có `secret_ref` | F011-AC-26, F011-AC-27 |

## 3. Lệnh test tự động

```bash
make test MOD=identity
make test-integration MOD=identity
make api-test   # Postman CLI
```

## 4. Bằng chứng cần nộp

- Kết quả test (pass/fail), trace_id của import ở bước 3, số lời gọi lookup (fake) ở bước 10, ảnh danh sách issue.

## 5. Bằng chứng (2026-11-18, local)

Chạy tự động trên PostgreSQL thật (testcontainers, `TESTCONTAINERS_RYUK_DISABLED=true go test -tags integration ./modules/identity/tests/integration/`) và unit test; các bước gọi binary (`make run-core-api`, `make run-worker`) chưa chạy được vì composition root của `cmd/core-api`/`cmd/worker` chưa gắn handler/consumer/job của identity (OQ F010-2). Keycloak, object storage, clamd và lookup SIS dùng test double có nhãn trong test (adapter HTTP/TCP có test riêng).

| # | Test |
|---|---|
| 1 | `TestSisImportFlow` (dry-run qua import), `TestSisImportRun` (diff, không đổi DB) |
| 2 | `TestSisImportFlow` (file vi phạm `failed`, lỗi theo dòng/cột), `TestSisImportRun` (cột `teacher_name` không lưu), `csvreader` unit test (metric) |
| 3 | `TestSisImportRun` (thứ tự, event outbox, audit `student.synced`), `TestSisHTTP` (`Idempotency-Key` 428, 202) |
| 4 | `TestSisImportRun` (import lại: `update = 0`) |
| 5 | `TestSisImportFlow`, `TestSisHTTP` (tenant khác/trường khác `404`) |
| 6 | `TestProvisionStudentAccount` (user Keycloak không email, role `student`, `external_identities`, `user.provisioned`, `tenant_membership.changed`; issuer ngoài allowlist bị từ chối), `domain/user` `TestExternalIdentityKey` |
| 7 | `TestSisImportRun` (AC-10), `TestProvisionStudentAccount` (409 Keycloak) |
| 8 | `TestSisIssues` (`same_person` → link tài khoản sẵn có, import sau cập nhật) |
| 9 | `TestSisImportRun`, `TestSisConflictMatrix` (`missing_class` và các loại khác) |
| 10 | `loginsync` unit test (0 lookup / không lookup với `csv_import` / timeout / 200 đồng thời), `TestLoginSync` (NATS: một job `login_refresh` cho 3 lần đăng nhập) |
| 11 | `TestSisImportRun` (`suspended` → `locked`, `graduated` → `deactivated` + enrollment `ended`) |
| 12 | `TestSisConnections`, `TestSisHTTP` (`409 SIS_SCHOOL_ALREADY_CONNECTED`, không `secret_ref`), `deploy/apisix/scripts/check-routes.mjs` (`/api/v1/sis/*` chỉ gateway nội bộ) |

## 6. Chạy trên stack (T038) — chờ owner chạy (2026-12-07)

Agent không chạm stack compose dùng chung, nên T038 để owner chạy theo các bước dưới đây. Kịch bản 1–12 ở §2 giữ nguyên; 13–17 thêm cho việc bổ sung F010/F011 ngày 2026-12-07.

**Chuẩn bị**

1. Lấy `main` mới nhất rồi `make migrate`. Lệnh này áp dụng hai migration identity `20270206000001_f011_id_hash_kid.sql` và `20270206000002_f011_school_imports.sql`.
2. Thêm khóa hash có `kid` vào `.env` của máy (không commit): `EW_SIS_ID_HASH_KEYS=k2026:<secret ≥ 16 byte>`. Giữ `EW_SIS_ID_HASH_KEY` cũ nếu đã có; khóa này vẫn được dùng để so khớp với `kid default`.
3. `make up-app`, hoặc khởi động lại `core-api` và `worker` (profile `all`). Kiểm tra `curl http://localhost:9100/readyz`: module identity phải `ok`. Cũng cần `clamd` và object storage (bucket `ew-sis-imports`) đang chạy.

**Kịch bản**

| # | Bước | Kết quả mong đợi | Task |
|---|---|---|---|
| 13 | `sa.admin` vào portal → Platform Administration → Danh mục → **Import trường**. Chọn tenant `pgd-demo`, tải file dưới đây với dry-run, đợi job xong. Sau đó tải lại với "áp dụng". | Dry-run cho `succeeded`, `total_rows = 3`, `created_rows = 1`, `error_rows = 2`. Lỗi gồm dòng 3 `province_unknown` và dòng 4 `VALIDATION_FAILED` ở cột `grade_min`; chưa có trường mới. Lần áp dụng tạo trường `qs-sij-1` trong `pgd-demo`. Audit có `school_import.requested` và `school_import.processed` ở tenant `pgd-demo`. | F011 T039 |
| 13b | Tải một file chứa chuỗi kiểm thử EICAR | Job `failed`, một lỗi ở dòng 1 với mã `malware_detected` | F011 T039 |
| 14 | Trong Keycloak admin console, thêm tay một user bất kỳ vào Organization `th-demo-a` mà DB không có membership. Sau đó chạy `go -C src/backend run ./cmd/worker --job=org-membership-reconcile --once` với cùng env như `make run-worker`. | Lệnh in `job identity.org-membership-reconcile done: count=1` và thoát với mã 0. Member đó bị gỡ khỏi Organization. `sis.reconciliation_issues` có một dòng `unexpected_org_member`, dòng này hiện ở màn "Xung đột đồng bộ" của System Admin. | F010 T034, T046 |
| 15 | `ad.truong.a` gán UserRole `school_admin` cho một nhân sự chưa có role. Sau đó thu hồi UserRole đó. | Khi gán: user Keycloak có realm role `tenant_staff` và là member của Organization. Khi thu hồi: role bị gỡ, user bị gỡ khỏi Organization, phiên portal của user bị đăng xuất (lần gọi sau trả 401). | F010 T031 |
| 16 | `ad.truong.a` mở hồ sơ một học sinh (`getStudentProfile`); sau đó mở id của trường khác | Màn Audit có đúng một `student_profile.viewed` cho lần mở hợp lệ; lần mở trả 404 không sinh audit | F010 T045 |
| 17 | Import `students.csv` có `national_student_id` vào TH Demo A. Đổi thành `EW_SIS_ID_HASH_KEYS=k2027:<secret mới>,k2026:<secret cũ>`, khởi động lại `worker`, rồi import cùng học sinh vào một trường khác của cùng tenant `unit`. | Liên kết SIS chuyển sang trường mới, không tạo tài khoản thứ hai. `SELECT national_student_id_hash_kid FROM sis.synced_students` cho `k2026` ở bản ghi cũ và `k2027` ở bản ghi mới. Không log nào chứa khóa hay mã định danh. | F011 T042 |

CSV của kịch bản 13:

```csv
code,name_vi,school_level,grade_min,grade_max,province_code
qs-sij-1,TH Quickstart Một,primary,1,5,vn.ha-noi
qs-sij-2,TH Quickstart Hai,primary,1,5,vn.nowhere
qs-sij-3,TH Quickstart Ba,primary,x,5,vn.ha-noi
```

**Lượt kiểm 2026-12-06 23:55 UTC (agent chạy thật):** stack local đang dựng ở `main` `2d6bb18e`, **chưa có** `1c4e2556`/`f2fb4ad4` và hai migration `20270206000001_f011_id_hash_kid.sql`, `20270206000002_f011_school_imports.sql` — kịch bản 13, 13b (`importSchools`/`getSchoolImport`, job `school_import`), 14 (`worker --job … --once`, `unexpected_org_member`), 15 (đồng bộ realm role `tenant_staff`), 16 (audit `student_profile.viewed`), 17 (`EW_SIS_ID_HASH_KEYS`, cột `national_student_id_hash_kid`) đều cần code của hai commit đó nên **không chạy được trên build này** → cần build lại `core-api`/`worker` + `make migrate` rồi chạy lại; kịch bản 14 còn cần thao tác tay trong Keycloak admin console (owner). Chưa đăng nhập tài khoản nhân sự nào cho F011.

**Lượt kiểm 2026-12-07 13:05–13:09 UTC (agent chạy thật, stack `main` `1f38ec48` đã có `1c4e2556`/`f2fb4ad4` + migration; `/readyz` của `core-api` `ok`).** Đăng nhập mật khẩu portal: `sa.admin` 13:05:12, `ad.truong.a` 13:05:15 UTC (một lần mỗi tài khoản; sau đó làm mới bằng cookie, cuối lượt `logout` 204). CSV chỉ là dữ liệu tổng hợp (R17).

| # | Kết quả | Bằng chứng |
|---|---|---|
| 13 | ❌ **chặn bởi môi trường**: `importSchools` (gateway nội bộ, `X-Tenant-Id` = `pgd-demo`, dry-run, CSV 3 dòng ở trên) → `202` `queued`, `import_id` `01a2509b-bb05-7b03-92fc-e3a333db502f`, trace `6fca696bf24a6b4954a7db30825107c7`; audit `school_import.requested` có ở tenant `pgd-demo` (đọc bằng `/tenant/audit-logs` của `sa.admin`). `getSchoolImport` sau 2 phút vẫn `queued`, `total_rows 0`. Gốc: worker log `sis job failed … subject ew.job.identity.sis.school_import error "clamav: dial tcp: lookup clamav … no such host"` ×3 rồi `sis job failed, dropped` (13:05:13 UTC) — service `clamav` của compose thuộc profile `media`, không chạy trên stack này (`EW_CLAMAV_ADDR = clamav:3310`). Lần "áp dụng" chưa chạy. | trace `6fca696bf24a6b4954a7db30825107c7` |
| 13b | ⏸ không chạy: cùng đường quét clamd như 13 (sẽ `queued` mãi, không ra `malware_detected`) | — |
| 14 | ⏸ bỏ qua: cần Keycloak admin console (thêm tay member Organization) và chạy `worker --job … --once` với env của worker (agent không đọc env container) | — |
| 15 | ⏸ bỏ qua: `th-demo-a` không có nhân sự nào chưa có role (`listTenantUsers user_type=staff` chỉ có `ad.truong.a`); kiểm realm role `tenant_staff`/Organization cần Keycloak admin console | — |
| 16 | ✅ `ad.truong.a` `getStudentProfile` học sinh khối 3 của DEMOA1 (`01a1fc6d-7eb7-7c6b-a290-2a1ca01057e1`) → `200`; id học sinh của THCS Demo B (`pgd-demo`, `01a1fc6d-8297-74b6-bd21-679d8137b1a1`) → `404 NOT_FOUND` (trace `365428b581bbacd13f2ac664e66c9af2`). `listTenantAuditLogs action=student_profile.viewed` 13:00–13:30 → **đúng 1** bản ghi (`audit_id` `01a2509c-7082-73be-a275-1c8d09f502bb`, `target_id` = học sinh DEMOA1, `result success`); lần 404 không sinh audit (cả audit platform cũng 0). Bằng API thay cho ảnh màn Audit. | trace 404 ở trên |
| 17 | ❌ **chặn bởi môi trường**: `createSisImport` (`students`, dry-run, 1 dòng tổng hợp `DEMOA1-SYN-LR2-01` có `national_student_id`) → `202`, PUT presigned `200`, `getSisImport` dừng ở `validating` (`import_id` `01a2509d-064d-7ce3-b139-56bbc8fdabf0`); worker `identity.command.ProcessSisImport result server_error` trace `7c07a5405eea6b67ec01184d3134e94e` cùng lỗi `clamav: … no such host`. Phần đổi `EW_SIS_ID_HASH_KEYS` + khởi động lại worker và `SELECT … national_student_id_hash_kid` agent không làm (không sửa env, không restart container). | trace `7c07a5405eea6b67ec01184d3134e94e` |

Để chạy 13, 13b, 17: bật `clamav` (`docker compose … --profile media up -d clamav`, chờ freshclam xong) rồi tạo lại import. Ghi nhận phụ: sau 3 lần lỗi job bị `dropped`; `school-import-watch` đẩy lại mỗi 15 s (`job done count=1`) nhưng handler không nhận lần giao mới nào tới 13:10:50 (không có log `sis job failed` mới) — tin đẩy lại dùng cùng `Nats-Msg-Id` `school-import:<import_id>` nên JetStream coi là trùng; import sẽ kết thúc `failed` (`timeout`) sau `SchoolImportQueuedTTL` = 1 giờ. Mở cho owner: lỗi tạm của clamd hiện không được thử lại thật trong cửa sổ chống trùng. **Đã sửa 2026-12-07 (agent impretry):** mỗi lần chạy một `Nats-Msg-Id` `…:<id>:<attempt>`, thử lại sau 30 s/1/2/4 phút, tối đa 5 lần rồi `failed` `scanner_unavailable` (không đọc file chưa quét); import học sinh không còn kẹt `validating` ([SIS_INTEGRATION §4.3](../../docs/09-identity/SIS_INTEGRATION.md), test `TestSchoolImportRetryOverJetStream`, `TestSisImportRetriesWhenTheScannerIsDown`). Kịch bản 13/13b/17 vẫn cần bật `clamav` để chạy lại. T038 **chưa tick**.

**Bằng chứng cần ghi** (ghi vào bảng này rồi tick T038): kết quả của từng kịch bản, `import_id` và `trace_id` của kịch bản 13, ảnh màn "Xung đột đồng bộ" ở kịch bản 14, ảnh Audit ở kịch bản 16.
