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
3. `make up-app`, hoặc khởi động lại `core-api` và `worker` (profile `all`). Kiểm tra `curl http://localhost:9100/readyz`: module identity phải `ok`. Cũng cần `clamd` và object storage (bucket `ew-sis-imports`) đang chạy (`clamav` thuộc compose profile `media`: `docker compose … --profile media up -d clamav`). Trên Windows, kịch bản 13b cần exclusion Microsoft Defender cho thư mục bind mount của floci (`data/floci`), nếu không Defender chặn đọc file EICAR trước khi tới clamd.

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

**Lượt kiểm 2026-12-07 19:58–20:45 UTC (agent f011live, chạy thật trên stack `main` `11d29de0` + `clamav` bật bằng `--profile media up -d clamav`, PONG sau 40 s; cuối lượt `stop clamav`).** Một lần đăng nhập mật khẩu portal (`sa.admin` 19:59:52 UTC; làm mới bằng cookie, cuối lượt `logout` 204); không đăng nhập học sinh. Dữ liệu tổng hợp (R17): tên `[DEV] …`, mã `qs-sij-*`, học sinh `F011LIVE-SYN-*`, số định danh và khóa hash sinh ngẫu nhiên chỉ trong env của tiến trình. Gọi API qua gateway nội bộ `:9180` với `X-Tenant-Id` = `pgd-demo`; đọc trạng thái/đếm trong DB bằng `psql` chỉ đọc.

| # | Kết quả | Bằng chứng |
|---|---|---|
| 13 | ✅ Dry-run: `importSchools` `202` → `getSchoolImport` `200` `succeeded` sau < 3 s, `total_rows 3`, `created_rows 1`, `updated_rows 0`, `error_rows 2`; lỗi dòng 3 `province_unknown`, dòng 4 `VALIDATION_FAILED` cột `grade_min`; `org.schools` có 0 trường `qs-sij-*`. Áp dụng (`dry_run=false`): `succeeded`, cùng số đếm; tạo `qs-sij-1` (`[DEV] TH Quickstart Một`) trong `pgd-demo`. Audit tenant `pgd-demo` (`listTenantAuditLogs`): `school_import.requested` ×2 và `school_import.processed` ×2 (`result success`) đúng hai import. | dry `01a25217-6b2e-7cef-85a6-cb5453800419`, apply `01a25217-8b40-76fd-92cc-c7c01b1769a3` |
| 13 (clamd tắt, `9da84cbb`) | ✅ X: `stop clamav` rồi import dry-run → worker thử lại `attempt` 1→5 sau 30 s / 1 / 2 / 4 phút (`school import attempt failed, retried later`, `failure scanner_unavailable`; lần 1 là `circuit breaker open` của S3 do import EICAR trước đó) → `failed` `scanner_unavailable` ở lần 5 (một lỗi dòng 1 `scanner_unavailable`), không đọc file chưa quét. Y: import khi clamd tắt, lần 1–2 lỗi (`no such host`, rồi `connection refused` lúc clamd đang khởi động), `start clamav` → `succeeded` ở `attempt 3` (`total 3`, lỗi dòng 2 `school_duplicate` vì `qs-sij-1` đã tạo ở trên). | X `01a2521c-5318-761e-9f8f-4d6c48685d9b`, Y `01a25226-82ec-7aa9-b23f-d677be900a2c` |
| 13b | ❌ **chặn bởi môi trường máy**: import file EICAR 68 byte (`importSchools` `202`) không tới bước quét — floci trả `500` khi đọc object vì **Microsoft Defender** của Windows chặn file trong bind mount `data/floci` (Defender ghi phát hiện EICAR ThreatID 2147519003 trên đúng file `…/school-imports/<tenant>/01a25218-….csv.s3data`, floci `FileSystemException: Invalid argument`). Worker fail closed: thử lại 5 lần (`temporarily_unavailable`, `s3: transient: status 500` / `circuit breaker open`) → `failed` `temporarily_unavailable` ở lần 5, không import gì. Riêng clamd đã kiểm trực tiếp (`zINSTREAM` từ host): EICAR → `Eicar-Test-Signature FOUND`, file thường → `OK`. Ánh xạ `FOUND` → `malware_detected` có test tự động (`TestProcessAndWatchSchoolImports`, `TestSchoolImportJob`, scanner giả có nhãn). Muốn chạy thật: owner thêm exclusion Defender cho `D:\game\eduworld-platform\data\floci` (agent không đổi cấu hình bảo mật máy). (Lần thử đầu `01a25217-ba42-…` dùng chuỗi EICAR hỏng 67 byte do lỗi script → clamd `OK`, `failed` `missing_column` — đúng hành vi, không tính.) | `01a25218-62ba-774b-b7a2-3a826abfc773` |
| 14 | ⏸ bỏ qua: cần Keycloak admin console (thêm tay member Organization) | — |
| 15 | ⏸ bỏ qua: cần Keycloak admin console; `th-demo-a` không có nhân sự chưa có role | — |
| 16 | ✅ (lượt 2026-12-07 13:05, không chạy lại) | bảng trên |
| 17 | ✅ sau khi sửa lỗi (xem dưới). Điều chỉnh so với bước gốc: `th-demo-a` là tenant `school` chỉ có một trường, nên chạy trong tenant `unit` `pgd-demo` (DEMOB1 → DEMOC1); vì `findTransfers` chỉ tìm ở **connection khác**, tạm tách connection `csv_import` của `pgd-demo` (giữ DEMOB1) và tạo connection thứ hai cho DEMOC1 (`createSisConnection` `201`, body không có `secret_ref`), cuối lượt trả DEMOC1 về connection cũ (connection thứ hai còn lại, không có trường). Worker khởi động lại với `EW_SIS_ID_HASH_KEYS=k2026:<s1>` → `createPlatformSisImport` DEMOB1 (`202`, PUT `200`) → `completed` lần 1, tạo `dev.f011live.rot2.b`, `synced_students` `kid k2026` (hash 64 ký tự). Đổi sang `k2027:<s2>,k2026:<s1>`, khởi động lại worker → import cùng số định danh vào DEMOC1 với `student_external_id`/username khác → `completed`, **0** tài khoản `dev.f011live.rot2.c`; liên kết của `rot2.b`: DEMOB1 `superseded`, DEMOC1 `active`; `primary_school_id` = DEMOC1; `synced_students`: bản ghi cũ `k2026`, bản ghi mới `k2027`; 0 dòng lưu số định danh dạng rõ. Log `worker` + `core-api` cả lượt: 0 dòng chứa số định danh hay khóa. Cuối lượt worker chạy lại cấu hình gốc (không khóa). | import `01a2523e-2f60-74c5-aaf3-b1dbb84ed63f`, `01a2523e-c2b7-7b4c-9b42-cb3747f00250` |

**Lỗi tìm thấy và đã sửa (kịch bản 17):** lượt đầu (image `11d29de0`) cả hai import có khóa hash kẹt thử lại `tenancy: audit cross_tenant.accessed: module: no audit recorder for module "unknown"` rồi `failed` `temporarily_unavailable` — consumer `identity.sis_jobs` (`Registry.Background`) chạy không có module trong ctx nên audit của `tenancy.Bypass(platform_job)` trong `SisRun.findTransfers` không có recorder; import không có khóa hash không đi qua bước này nên không lỗi. Sửa: `Registry.Background` chạy với `tenancy.WithModule(ctx, module)` như `Job` (test `TestBackgroundRunsWithItsModule`, đỏ khi bỏ sửa); build lại image `worker` và chạy lại 17 → đạt. Phụ: khi worker trở lại cấu hình không khóa, lần 5 của import cũ `01a2522e-…` chạy xong qua connection gốc và tạo tài khoản tổng hợp `dev.f011live.rot.c` (`pending`, DEMOC1) — dữ liệu `[DEV]`, để lại. Compose (`docker-compose.app.yml`) trước đây không chuyển `EW_SIS_ID_HASH_KEYS`/`EW_SIS_ID_HASH_KEY` vào container nên bước chuẩn bị 2 không có tác dụng trên stack compose — nay đã chuyển (rỗng = không khóa).

T038 **chưa tick**: 13b còn chặn bởi Defender của máy (cần owner thêm exclusion rồi chạy lại 13b); 14, 15 cần Keycloak admin console.

**Bằng chứng cần ghi** (ghi vào bảng này rồi tick T038): kết quả của từng kịch bản, `import_id` và `trace_id` của kịch bản 13, ảnh màn "Xung đột đồng bộ" ở kịch bản 14, ảnh Audit ở kịch bản 16.
