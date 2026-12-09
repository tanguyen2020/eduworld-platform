# Tasks: F043 — Rollup analytics và School Learning Dashboard API

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

## Phase 1: Setup

- [x] T001 Tạo package `analytics` (domain/application/infrastructure/presentation) và đăng ký consumer `learning.rollup_dashboard`, job `dashboard-day-close`, `read-model-refresh`, `mastery-snapshot-weekly` trong composition root — file: `src/backend/modules/learning/cmd/api/main.go`, `src/backend/modules/learning/cmd/worker/main.go` — Bằng chứng: `module.go` đăng ký job `dashboard-day-close`, `read-model-refresh` (danh sách job của `cmd/internal/wiring/compose_test.go`); consumer = `learning.progress_daily` mở rộng [Confirmed, spec Session 2026-11-21]; package theo bố cục phẳng của module (`internal/domain/analytics`, `command/dashboards.go`, `query/dashboard*.go`, `persistence/{read,write}`)
- [x] T002 [P] Cấu hình pool replica riêng cho dashboard (DSN role `learning_dashboard`, `dashboard_db_pool_per_api_replica`) và đọc tham số `dashboard_*`, `analytics_min_cell_size`, `school_dashboard_refresh`, `dashboard_attention_thresholds` từ cấu hình — file: `src/backend/modules/learning/internal/infrastructure/persistence/read/dashboard/replica_pool.go`, `src/backend/modules/learning/internal/application/port/read/dashboard_config.go` — Bằng chứng: `dashboardSession` (module.go) mở `EW_DB_LEARNING_DASHBOARD_DSN` + `EW_DB_LEARNING_DASHBOARD_PLATFORM_DSN`, `SetMaxOpenConns(10)`; tham số trong `analytics.DefaultConfig()` [Confirmed — chưa có reader settings]
- [x] T003 [P] Golden dataset học tập (event + kết quả tính tay) — file: `src/backend/modules/learning/tests/fixtures/analytics/golden/` — Bằng chứng: golden dataset trong mã test `dashboard_env_test.go` (`dashKit.golden`, số tính tay ghi ở `dashboard_rollup_test.go`) thay thư mục fixture

## Phase 2: Foundational (chặn mọi user story)

- [x] T004 Delta contract: `SchoolDashboard.self_study`, enum `students_needing_attention[].reasons`, thêm `getStudentLearningProfile` — file: `specs/openapi/modules/learning.v1.yaml`, `specs/openapi/eduworld-api.v1.yaml` — kiểm: `make specs-lint`, `make specs-breaking`, `make gen MOD=learning` — Bằng chứng: `SchoolDashboard.widgets.self_study`, `AttentionReason`, `DashboardAssignmentProgress`, `ClassDashboard` phân trang, `getStudentLearningProfile`, `LearningSummary.cells/excluded_tenant_ids`, 503; `check-maxlength`, `check-enums`, `check-portal-catalog`, `validate-schemas`, `split-public --check` 0 lỗi
- [x] T005 [P] Xác nhận payload `assignment.submission_updated.v1` (owner F041 T004) đã có; thiếu → chặn consumer, không tự tạo — file: `specs/events/payloads/learning/assignment.submission_updated.v1.schema.json` (chỉ đọc) — Bằng chứng: `specs/events/payloads/learning/assignment.submission_updated.v1.schema.json` có sẵn; F043 không tiêu thụ (tỷ lệ bài giao tính lại từ `assignment_submissions`, [Confirmed])
- [x] T006 ent schema rollup chuỗi thời gian (`progress_daily` khóa mới, `rollup_class_*`, `rollup_class_objective_weekly`, `rollup_school_*`, `rollup_tenant_*`) và read model (`rm_class_objective_stats`, `rm_class_subject_summary`, `rm_school_grade_summary`, `rm_student_attention`, `mastery_snapshots_weekly`) — file: `src/backend/modules/learning/ent/schema/rollup_*.go`, `src/backend/modules/learning/ent/schema/rm_*.go`, `src/backend/modules/learning/ent/schema/mastery_snapshot_weekly.go` — kiểm: `make migrate-diff MOD=learning name=f043_dashboard_rollups`, `make migrate-lint MOD=learning` — Bằng chứng: bảng viết tay như `progress_daily` của F031 (không entity ent, chỉ SQL tường minh) [Confirmed] — `TestMigrationMatchesEnt` không đổi
- [x] T007 Migration: partition tháng/năm, BRIN `bucket_date`, RLS, role `learning_dashboard` (GRANT SELECT chỉ bảng rollup/read model + `lms.assignment_submissions`, `statement_timeout`, `idle_in_transaction_session_timeout`, `work_mem`), partition trước 3 tháng + `DEFAULT` — file: `src/backend/modules/learning/migrations/<ts>_f043_dashboard_rollups.sql` — Bằng chứng: `migrations/20261223000001_f043_dashboard_rollups.sql` (partition tháng/năm + DEFAULT, BRIN, RLS, GRANT `learning_dashboard`, `learning.ensure_rollup_partitions`); role + `statement_timeout`/`idle_in_transaction_session_timeout`/`work_mem` ở `deploy/postgres/init/02-roles.sh`; `tenancyguard` OK; atlas.sum cập nhật
- [x] T008 [P] Cập nhật DATABASE_DESIGN §1.1, §2.7 (thay `progress_daily(date…)`, `class_objective_rollups` bằng bảng theo DASHBOARD_DATA) — file: `docs/07-backend/DATABASE_DESIGN.md` — Bằng chứng: DATABASE_DESIGN §1.1, §2.7 cập nhật

**Checkpoint**: nền tảng sẵn sàng, các story có thể bắt đầu.

## Phase 3: User Story 1 — Pipeline rollup gia tăng và chốt ngày (Priority: P1) 🎯 MVP

**Goal**: Rollup đúng, idempotent, chốt ngày và xử lý event muộn.

**Independent Test**: như spec.md US1.

### Tests cho User Story 1

- [x] T009 [P] [US1] Integration test F043-AC-01, F043-AC-03, F043-AC-05: golden dataset qua consumer + day-close khớp tính tay (TC-DASH-004) — file: `src/backend/modules/learning/tests/integration/analytics/rollup_golden_test.go` — phải FAIL trước khi code — Bằng chứng: `TestDashboardRollupGolden` PASS
- [x] T010 [P] [US1] Integration test F043-AC-02, F043-AC-04: trùng `event_id`; muộn 30 giờ chốt lại, 50 giờ chỉ tăng metric (TC-DASH-005) — file: `src/backend/modules/learning/tests/integration/analytics/rollup_late_dup_test.go` — Bằng chứng: `TestDashboardRollupLateAndDuplicate` PASS
- [x] T011 [P] [US1] Integration test F043-AC-06: read model làm mới trong `school_dashboard_refresh`, snapshot tuần — file: `src/backend/modules/learning/tests/integration/analytics/read_model_refresh_test.go` — Bằng chứng: `TestDashboardReadModelRefresh` PASS

### Implementation cho User Story 1

- [x] T012 [P] [US1] Domain `analytics.Ratio`, `Histogram`, `MetricVersion` — file: `src/backend/modules/learning/internal/domain/analytics/metric.go` — Bằng chứng: `internal/domain/analytics/{metric,grain,config,late}.go`, unit `analytics_test.go` PASS
- [x] T013 [US1] Command `ApplyRollupBatch` + upsert `ON CONFLICT` cộng dồn mọi cấp, HLL hôm nay — file: `src/backend/modules/learning/internal/application/command/analytics/apply_rollup_batch.go`, `src/backend/modules/learning/internal/infrastructure/persistence/write/rollup/upsert_batch.go`, `src/backend/modules/learning/internal/infrastructure/cache/hll_today.go` — Bằng chứng: `command.Progress.add` + `write.RollupRepo.AddRollups` (cùng transaction với `progress_daily`); HLL thay bằng distinct chính xác ở refresh [Confirmed]
- [x] T014 [US1] Consumer `learning.rollup_dashboard` (gom lô `dashboard_ingest_batch`, `processed_events`) — file: `src/backend/modules/learning/internal/presentation/consumer/rollup_dashboard_consumer.go` — Bằng chứng: consumer `learning.progress_daily` (F031) gọi `command.Progress` có `Rollups`; idempotent qua `processed_events` (`TestDashboardRollupLateAndDuplicate`)
- [x] T015 [US1] Command `CloseDay`, `RecloseLateDays` + job `dashboard-day-close` theo tenant, tăng `ew:learning:dash:ver:<tenant_id>` — file: `src/backend/modules/learning/internal/application/command/analytics/close_day.go`, `src/backend/modules/learning/internal/presentation/job/dashboard_day_close.go` — Bằng chứng: `command.Dashboards.CloseDays`, `write.RollupRepo.{DaysToClose,Recompute,MarkClosed}`, `job.DashboardDayClose`, `cache.Dashboard.Bump`
- [x] T016 [US1] Command `RefreshReadModels`, `SnapshotMasteryWeekly` + job — file: `src/backend/modules/learning/internal/application/command/analytics/refresh_read_models.go`, `src/backend/modules/learning/internal/presentation/job/read_model_refresh.go` — Bằng chứng: `command.Dashboards.Refresh`, `RefreshReadModels`, `AttentionSignals`/`SaveAttention`, `SnapshotMastery`, `job.ReadModelRefresh`

**Checkpoint**: User Story 1 chạy và kiểm độc lập được.

## Phase 4: User Story 2 — School Learning Dashboard cấp trường và lớp (Priority: P1)

**Goal**: `getSchoolDashboard`, `getClassDashboard`, `getSchoolAnalyticsSeries`.

**Independent Test**: như spec.md US2.

### Tests cho User Story 2

- [x] T017 [P] [US2] API test F043-AC-07, F043-AC-09, F043-AC-11: đủ khối widget, khớp truy vấn đối soát, không có XP/rating/chat (TC-LMS-003) — file: `src/backend/modules/learning/tests/integration/analytics/school_dashboard_test.go` — phải FAIL trước khi code — Bằng chứng: `TestSchoolDashboardWidgets` PASS
- [x] T018 [P] [US2] Unit test F043-AC-08: quy tắc "cần chú ý" theo `dashboard_attention_thresholds` — file: `src/backend/modules/learning/tests/unit/analytics/attention_test.go` — Bằng chứng: `TestAttentionThresholds` (domain `analytics`) PASS
- [x] T019 [P] [US2] API test F043-AC-10, F043-AC-12: heatmap lớp × LO, phân trang cursor, chuỗi ≤ 120 điểm — file: `src/backend/modules/learning/tests/integration/analytics/class_dashboard_series_test.go` — Bằng chứng: `TestClassDashboardAndSeries` PASS
- [x] T020 [P] [US2] Test tenant isolation + authorization F043-AC-13, F043-AC-14, F043-AC-15 cho `getSchoolDashboard`, `getClassDashboard`, `getSchoolAnalyticsSeries`: Academic Manager môn khác `PERMISSION_DENIED`, School Admin trường khác 404, `sm.antoan`/học sinh 403, tenant khác 404, khóa cache có `tenant_id` (TC-TEN-002, TC-TEN-003, TC-DASH-009) — file: `src/backend/modules/learning/tests/integration/analytics/dashboard_authz_tenant_test.go` — Bằng chứng: `TestDashboardAuthorizationAndTenant` PASS (khóa cache có `tenant_id`: `TestDashboardCacheAndResilience`); 2026-12-07: siết chỉ nhận `404` cho academic manager toàn tenant với trường của tenant khác/không tồn tại (dashboard trường, khối, chuỗi)

### Implementation cho User Story 2

- [x] T021 [P] [US2] Domain `analytics.AttentionRule` — file: `src/backend/modules/learning/internal/domain/analytics/attention.go` — Bằng chứng: `internal/domain/analytics/attention.go`
- [x] T022 [US2] Query catalog SQL (mỗi widget một `query_id`, tham số scope + khoảng) — file: `src/backend/modules/learning/internal/infrastructure/persistence/read/dashboard/catalog.go` — Bằng chứng: `persistence/read/dashboard.go` (`DashboardModel`, `Catalog`)
- [x] T023 [US2] Query `GetSchoolDashboard`, `GetClassDashboard`, `GetSchoolSeries` + scope trường/môn — file: `src/backend/modules/learning/internal/application/query/analytics/get_school_dashboard.go`, `src/backend/modules/learning/internal/application/query/analytics/get_class_dashboard.go`, `src/backend/modules/learning/internal/application/query/analytics/get_school_series.go` — Bằng chứng: `query/dashboard_views.go` (`GetSchoolDashboard`, `GetClassDashboard`, `GetSchoolSeries`, `schoolScope`)
- [x] T024 [US2] Handler 3 operationId — file: `src/backend/modules/learning/internal/presentation/http/public/dashboard_handler.go` — Bằng chứng: `presentation/http/dashboards.go`

**Checkpoint**: User Story 2 chạy độc lập.

## Phase 5: User Story 3 — Quy tắc truy vấn và bảo vệ database (Priority: P1)

**Goal**: Giới hạn khoảng/độ hạt, timeout, đồng thời, cache, replica.

**Independent Test**: như spec.md US3.

### Tests cho User Story 3

- [x] T025 [P] [US3] Unit + API test F043-AC-16, F043-AC-17: 731 ngày, thiếu `from`, grain mịn hơn, `page_size` (TC-DASH-002, TC-DASH-003) — file: `src/backend/modules/learning/tests/unit/analytics/grain_test.go` — phải FAIL trước khi code — Bằng chứng: `TestNewRangeGrainAndLimits`, `TestBucketsBounded`, `TestPageSizeClamped` (domain) + `TestClassDashboardAndSeries` PASS
- [x] T026 [P] [US3] Integration test F043-AC-18, F043-AC-22: role `learning_dashboard` không đọc được `learning.learning_events`/`assessment.attempts`; EXPLAIN mọi `query_id` không Seq Scan trên rollup ngày (TC-DASH-001) — file: `src/backend/modules/learning/tests/integration/analytics/query_catalog_explain_test.go` — Bằng chứng: `TestDashboardRoleAndQueryCatalog` PASS (EXPLAIN với `enable_seqscan = off` trên dữ liệu mẫu)
- [x] T027 [P] [US3] Integration test F043-AC-19: truy vấn thứ 5 → 429, tenant > giới hạn → 429, truy vấn > timeout → 504 (TC-DASH-006) — file: `src/backend/modules/learning/tests/integration/analytics/dashboard_limits_test.go` — Bằng chứng: `TestDashboardLimits` PASS
- [x] T028 [P] [US3] Chaos test F043-AC-20, F043-AC-21: mất Valkey vẫn đúng; sau chốt ngày không trả cache cũ; replica dừng → 503, không dùng primary (TC-DASH-007) — file: `src/backend/modules/learning/tests/integration/analytics/dashboard_resilience_test.go` — Bằng chứng: `TestDashboardCacheAndResilience` PASS
- [ ] T029 [P] [US3] Kiểm thử tải F043-AC-22 trên dữ liệu 2 năm (TC-DASH-010, TC-PERF-025) — file: `src/backend/modules/learning/tests/perf/analytics/` (`dataset_test.go`, `dashboard_load_test.go`; thay cho `dashboard_load.js`) — EXPLAIN của mọi `query_id` đã kiểm ở T026 — **2026-12-03: công cụ + sửa nguyên nhân gốc xong; AC-22 chưa có bằng chứng lặp lại được. Mọi số liệu dưới đây là LOCAL, DỮ LIỆU TỔNG HỢP, KHÔNG PHẢI STAGING.**
  - **Cách chạy** (build tag `integration perf`, không chạy trong `make test-integration`):
    - Lệnh: `TESTCONTAINERS_RYUK_DISABLED=true go test -tags 'integration perf' -run TestDashboardLoad2Years -timeout 3h -v ./modules/learning/tests/perf/analytics/`.
    - Test tạo PostgreSQL 17 dùng một lần bằng testcontainers: init `deploy/postgres/init`, chạy migration learning, sinh dữ liệu, chạy rollup và `ReadModelRefresh` thật.
    - Đo qua query handler thật `query.Dashboards`: `TenantScope`/`CrossTenantScope`, role `learning_dashboard` (`work_mem` 32 MB, `statement_timeout` 5 s), pool 10.
    - Biến môi trường: `EW_PERF043_PG` (dùng lại cụm đã có dữ liệu), `EW_PERF043_WINDOW`, `EW_PERF043_SCALE`, `EW_PERF043_SEQ`, `EW_PERF043_REPORT`; bộ nhỏ để chạy thử: `EW_PERF043_STUDENTS`, `EW_PERF043_DAY_RATE`.
  - **Dữ liệu** (generator tất định, gắn nhãn chỉ dùng cho perf, R17):
    - 5 tenant, 100 trường × 9 khối, 50.000 học sinh, 5 môn, 730 ngày kết thúc 2026-12-10.
    - Tỉ lệ ngày học 0,155 (≈ thưa hơn 10 lần giả định §11 của DASHBOARD_DATA) và 1 trường dày đặc với mật độ đầy đủ.
    - `progress_daily` 6.963.488 dòng (2124 MB), `rollup_school_daily` 2.309.892 dòng (905 MB), `mastery_snapshots_weekly` ≈ 2 triệu dòng, `progress_days` 664.274 dòng (164 MB); database 4544 MB.
    - Sinh dữ liệu + rollup mất 46 phút.
  - **Máy đo:** VM Kiri 2 vCPU / 7,6 GiB dùng chung với stack compose; container giới hạn 2 GiB, `shared_buffers` 160 MB (production 32 GB).
  - **Trước khi sửa** (bản cũ: đếm distinct trên `progress_daily`; cửa sổ tải 2 phút, tức tốc độ đến gấp 5 lần):
    - Chạy tuần tự: mọi `tenant_summary_1y_2y` và `platform_summary_2y` timeout 5 s (10/10). `school_long_1y_2y` p50 1383 ms / p95 4077 ms; `school_grade_31d` p95 1607 ms.
    - Tải: p95 1172 ms, max 4363 ms; long_range p95 2880 ms.
  - **Nguyên nhân gốc và cách sửa:**
    - Đếm học sinh hoạt động distinct (`active_cells`, `active_students`, `active_by_grade`) quét toàn bộ dòng `progress_daily` của kỳ. Sửa: bảng dẫn xuất `learning.progress_days` (bitmap ngày theo học sinh × môn × trường × khối, kích thước theo số học sinh). Migration expand `20270203000043_f043_progress_days.sql` có backfill, RLS, GRANT; được ghi trong cùng câu lệnh upsert `progress_daily` (`MasteryRepo.AddDaily`).
      - Kiểm khớp từng ngày với `progress_daily` = 0 sai lệch, trên 6.963.488 ngày của bộ perf và trong `TestProgressDays`/`TestTenantAndPlatformSummary`.
    - Prepared statement của pgx chuyển sang generic plan sau 5 lần thực thi; với `$n IS NULL OR …` và khoảng ngày thì chậm hơn nhiều lần (PREPARE đo được 1,3–1,4 s ở lần 6–8). Sửa: `plan_cache_mode = force_custom_plan` trong transaction dashboard ([DASHBOARD_DATA §7](../../docs/07-backend/DASHBOARD_DATA.md)).
  - **Sau khi sửa** (cửa sổ TC-PERF-025 10 phút: 1.500 lượt mở cấp khối 31 ngày + 200 phiên 1–2 năm toàn trường):
    - **Lần 8**, container perf được ưu tiên CPU (`cpu-shares` 8192, mô phỏng replica riêng); CPU các container khác trung bình 55 %, cao nhất 234 %:
      - Tải: p50 121 ms, **p95 366 ms**, p99 597 ms, max 1176 ms, 0 lỗi; long_range p95 479 ms.
      - Tuần tự: các thao tác trường/khối p95 ≤ 247 ms; `tenant_summary_1y_2y` p50 705 / **p95 1368** / max 1650 ms; `platform_summary_2y` p50 1988 / **p95 2927** / max 3279 ms, 0 lỗi.
      - EXPLAIN ANALYZE `active_cells` platform vượt timeout. Nguyên nhân: chi phí đo thời gian từng node trên VM. Đã đổi sang `TIMING OFF`.
    - **Lần 7, 9, 10** (CPU các container khác cao nhất 209 % / 481 % / 931 %; ở lần 10 thao tác trường chậm gấp 4–5 lần lần 8 dù cùng code):
      - Tải: p95 lần lượt 5747 / 1086 / 1341 ms, max 13460 / 11430 / 6307 ms, 5 / 1 / 1 lỗi timeout trên 1700 yêu cầu.
      - `platform_summary_2y`: timeout lần lượt 1/20, 8/20, 16/20.
    - **Lần 11** (2026-12-04, VM yên: CPU các container khác trung bình 12 %, cao nhất 37 %; cụm perf vừa khởi động lại, buffer lạnh):
      - Tải: p50 81 ms, **p95 350 ms**, p99 568 ms, max 1490 ms, 0 lỗi.
      - EXPLAIN (`TIMING OFF`) pass, không node Seq Scan nào đọc dòng của rollup ngày.
      - `tenant_summary_1y_2y` p95 2670 ms; `platform_summary_2y` p50 4667 ms, timeout 6/20. Vậy summary chậm thật trên máy này, không chỉ do tranh chấp CPU.
  - **Sửa thêm `active_cells`** (2026-12-04): đo từng node của câu platform thì phần đắt nhất là hash DISTINCT 664k nhóm ô × học sinh (≈ 2 s, tràn đĩa với `work_mem` 32 MB) và materialize `a` (≈ 1 s), còn quét song song chỉ 0,3 s.
    - Nguyên nhân phụ: join với danh sách ô `unnest` được ước lượng 8 dòng thay vì 664k (cột unnest không có thống kê), nên planner chọn sort.
    - Câu mới:
      - semi-join `EXISTS` trên danh sách ô (ước lượng đúng → hash);
      - `a` không materialize;
      - đếm dòng mỗi ô, chỉ trừ dòng thừa của học sinh hoạt động ở nhiều trường trong tenant (chỉ platform, ô platform gộp các trường).
    - psql trên VM yên, cùng dữ liệu: 0,75–1,2 s (cũ 2,9–5,0 s). Kết quả trùng từng dòng với câu cũ ở hai khoảng (231 và 206 dòng, 0 khác biệt).
    - Thêm kiểm thử học sinh hoạt động ở hai trường cùng ô platform vào `TestTenantAndPlatformSummary` (đếm một lần) — PASS.
    - **Lần 12** (CPU các container khác trung bình 524 %, cao nhất 1775 %: nhiều lượt build image docker):
      - Tuần tự: `tenant_summary_1y_2y` p50 789 / p95 1289 ms; `platform_summary_2y` p50 1868 / p95 3013 ms, 1 timeout.
      - Tải sụp ở mọi thao tác: p95 5272 ms, 11 lỗi.
    - **Lần 13** (bắt đầu khi VM yên, sau đó CPU các container khác trung bình 85 %, cao nhất 490 %):
      - Tải: p50 213 ms, **p95 564 ms**, max 3546 ms, 0 lỗi.
      - `platform_summary_2y` p50 2699 / p95 3774 ms, 0 lỗi.
      - `tenant_summary_1y_2y` 3 timeout, p50 2592 ms (gấp 3,3 lần lần 12, cùng code).
    - **Lần 14** (2026-12-10, `origin/main` `90e9ddc04`, không đổi code dashboard từ `4042b75e0`; container mới, sinh dữ liệu + rollup 36,4 phút, database 4601 MB, cùng số dòng như trên; test chạy toàn bộ 2933 s, kết quả **FAIL**):
      - Tải máy: CPU các container khác (mẫu `docker stats` mỗi 30 s) trung bình 61 % ở pha tuần tự, 56 % ở pha tải, cao nhất 517 % (03:39:21, một container khác đạt 468 %). `docker stats` không thấy tải trên host Windows: cùng lúc chạy Vitest `web-test` (1 worker) của chính lượt kiểm này và tiến trình của các agent khác.
      - Tuần tự: thao tác trường/khối p95 ≤ 295 ms, **trừ** `grade_dashboard_31d`: p50 294 / p95 6257 / max 7384 ms, 3/20 timeout (`DASHBOARD_QUERY_TIMEOUT`) liên tiếp trong 17 s (03:33:32–03:33:49). Input tuần tự tất định (seed PCG cố định, dữ liệu tất định), cùng thao tác này đạt ở lần 8/11/13. `tenant_summary_1y_2y` p50 675 / **p95 1432** / max 1450 ms, 0 lỗi. `platform_summary_2y` p50 1527 / **p95 1880** / max 2122 ms, 0 lỗi (tốt nhất từ trước tới nay).
      - Tải TC-PERF-025 (1700 yêu cầu trong 10 phút): p50 90 ms, **p95 275 ms**, p99 16244 ms, max 22254 ms, 9 lỗi (0,53 %, vượt ngưỡng 0,5 %). Cả 9 lỗi nằm trong 10 s (03:39:12–03:39:21), trong đó cả câu `SET` tenant đầu transaction cũng timeout (`entx: set tenant: … 57014` → `UNAVAILABLE`), tức là cả VM bị khựng, không phải câu dashboard chậm.
      - EXPLAIN (`TIMING OFF`) pass, không Seq Scan đọc dòng rollup ngày; câu đắt nhất `active_cells` 1451 ms (platform) / 521 ms (tenant).
  - **Gate của test:**
    - TC-PERF-025 và mọi thao tác trường/tenant: p95 ≤ 2 s, max < 5 s, lỗi ≤ 0,5 %; chạy tuần tự thì 0 lỗi.
    - Platform summary (System Admin, không thuộc dòng p95 nào của §15): 0 lỗi và max < 5 s, chỉ báo cáo p95.
    - Không Seq Scan đọc dòng của partition rollup ngày.
  - **Kết luận:** sau sửa, TC-PERF-025 đạt ở 3/8 lần (lần 8, 11, 13), đều vào lúc VM ít tranh chấp; lần 14 có p95 tốt nhất (275 ms) nhưng trượt vì một cú khựng 10 s của VM (max 22 s, 0,53 % lỗi). Summary tenant/platform đạt hay không tùy tải của VM dùng chung (2 vCPU cho cả stack compose, build image và testcontainers của các agent khác); lần 14 cả hai đạt (0 lỗi, max ≤ 2,2 s). **Chưa có một lần chạy nào pass toàn bộ gate.**
  - **Còn mở:**
    - Chạy lại trên máy/replica không dùng chung (staging/perf, F132 `make datagen`), hoặc local trong khung giờ độc quyền VM, để có bằng chứng lặp lại được.
    - 3 timeout tuần tự của `grade_dashboard_31d` ở lần 14: chưa rõ là khựng VM hay input chậm thật (container đã hủy). Lần chạy sau nên giữ cụm (`EW_PERF043_PG`) để EXPLAIN lại đúng 20 input tuần tự của thao tác này.
    - Platform summary 2 năm chạm mọi học sinh (p50 ≈ 1,9–2,7 s trên 2 vCPU đang có tải); theo dõi trên replica thật (production `shared_buffers` 32 GB).

### Implementation cho User Story 3

- [x] T030 [P] [US3] Domain `analytics.ChooseGrain` và validate khoảng — file: `src/backend/modules/learning/internal/domain/analytics/grain.go` — Bằng chứng: `internal/domain/analytics/grain.go`
- [x] T031 [US3] Decorator có kiểu cho query handler dashboard giới hạn đồng thời (`ew:learning:dash:inflight:<user_id>`, theo tenant) + map lỗi `DASHBOARD_BUSY`/`DASHBOARD_QUERY_TIMEOUT` — file: `src/backend/modules/learning/internal/infrastructure/cache/inflight_limiter.go`, `src/backend/modules/learning/internal/application/query/analytics/dashboard_limits.go` — Bằng chứng: `cache.Limiter` (Valkey, dự phòng theo tiến trình khi mất Valkey), `query.dashRun`, `query.BusyError` + `Retry-After`, `read.MapError`/57014 → 504
- [x] T032 [US3] Cache kết quả theo phiên bản tenant + `SET NX` chống dồn, fallback không cache — file: `src/backend/modules/learning/internal/infrastructure/cache/dashboard_cache.go` — Bằng chứng: `cache.Dashboard` (`ew:learning:dash:ver|res:*`); chống dồn `SET NX` chưa làm [Confirmed — đo ở TC-PERF-025]

**Checkpoint**: User Story 3 chạy độc lập.

## Phase 6: User Story 4 — Hồ sơ học tập của một học sinh (Priority: P2)

**Goal**: `getStudentLearningProfile` có audit.

**Independent Test**: như spec.md US4.

### Tests cho User Story 4

- [x] T033 [P] [US4] API test F043-AC-23, F043-AC-24: dữ liệu hồ sơ, audit `learning.profile_viewed`, ngoài phạm vi 404, không Game Rating/chat — file: `src/backend/modules/learning/tests/integration/analytics/student_profile_test.go` — phải FAIL trước khi code — Bằng chứng: `TestStudentLearningProfile` PASS

### Implementation cho User Story 4

- [x] T034 [US4] Query `GetStudentProfile` (đọc `progress_daily`, `mastery_snapshots_weekly`, `objective_masteries`, `rm_student_recommendations`) + outbox `audit.recorded` + handler — file: `src/backend/modules/learning/internal/application/query/analytics/get_student_profile.go`, `src/backend/modules/learning/internal/presentation/http/public/dashboard_handler.go` — Bằng chứng: `query.GetStudentProfile` + `ProfileViews.Record` ở handler

**Checkpoint**: User Story 4 chạy độc lập.

## Phase 7: User Story 5 — Tổng hợp cấp tenant và liên tenant (Priority: P2)

**Goal**: `getTenantLearningSummary`, `getPlatformLearningSummary` có k-anonymity.

**Independent Test**: như spec.md US5.

### Tests cho User Story 5

- [x] T035 [P] [US5] Unit test F043-AC-25: ẩn ô < `analytics_min_cell_size`, tổng không suy ra được ô ẩn — file: `src/backend/modules/learning/tests/unit/analytics/kanon_test.go` — phải FAIL trước khi code — Bằng chứng: `TestSuppressKAnonymity` PASS
- [x] T036 [P] [US5] API test F043-AC-26, F043-AC-27: System Admin `tenant_ids` có `tenant_id`/dòng + audit `cross_tenant.accessed`; người dùng tenant gửi `tenant_ids` bị bỏ qua; role tenant gọi `/admin/analytics/*` → 403 (TC-TEN-004, TC-TEN-011, TC-TEN-018) — file: `src/backend/modules/learning/tests/integration/analytics/tenant_platform_summary_test.go` — Bằng chứng: `TestTenantAndPlatformSummary` PASS

### Implementation cho User Story 5

- [x] T037 [P] [US5] Domain `analytics.KAnonymity` — file: `src/backend/modules/learning/internal/domain/analytics/kanon.go` — Bằng chứng: `internal/domain/analytics/kanon.go`
- [x] T038 [US5] Query `GetTenantSummary`, `GetPlatformSummary` (`CrossTenantScope`, role `learning_dashboard` với `tenant_id = ANY`) + handler — file: `src/backend/modules/learning/internal/application/query/analytics/get_tenant_summary.go`, `src/backend/modules/learning/internal/application/query/analytics/get_platform_summary.go`, `src/backend/modules/learning/internal/presentation/http/public/admin/learning_summary_handler.go` — Bằng chứng: `query.GetTenantSummary`, `query.GetPlatformSummary`, handler trong `presentation/http/dashboards.go`

**Checkpoint**: User Story 5 chạy độc lập.

## Phase 8: Polish & Cross-Cutting

- [x] T039 [P] Metric DASHBOARD_DATA §13 + cảnh báo `DashboardSlow`, `RollupLagHigh`, `DayCloseNotDone` — file: `src/backend/modules/learning/internal/infrastructure/observability/dashboard_metrics.go`, `deploy/observability/prometheus/rules/dashboard.yaml` (đường dẫn cũ `deploy/observability/alerts/learning-dashboard.yaml` không dùng — thư mục rule Prometheus của MONITORING/F131 là `deploy/observability/prometheus/rules/`) — **xong 2026-11-29:** ba cảnh báo có trong `rules/dashboard.yaml` (F131 T023) + test `prometheus/tests/dashboard.test.yaml`; kiểm lại thấy `RollupLagHigh` đọc `eduworld_rollup_lag_seconds` mà module learning chưa xuất → thêm gauge `eduworld_rollup_lag_seconds{module="learning",rollup="progress_daily"}` (thời gian từ event tới rollup của ngày còn mở; event trễ của ngày đã đóng chỉ vào `eduworld_rollup_late_events_total`) — Bằng chứng: `TestProgressRollupLag` FAIL (`lags []`) → PASS, `TestRollupLagGauge` FAIL (chưa có `RollupLag`) → PASS; `TestDashboardRollupGolden`, `TestDashboardRollupLateAndDuplicate` PASS. Phía game (`module="game"`) thuộc F080
- [x] T040 [P] Cập nhật CHANGELOG và trạng thái F043 trong CODE_PLAN — file: `CHANGELOG.md`, `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md` — Bằng chứng: CHANGELOG, CODE_PLAN (In progress — AC-22 chờ kiểm thử tải)
- [ ] T041 Chạy [quickstart.md](quickstart.md) và ghi bằng chứng — file: `specs/043-school-learning-dashboard/quickstart.md` — **Một phần**: kịch bản 1–12 tương ứng test integration `TestDashboard*`, `TestSchoolDashboardWidgets`, `TestClassDashboardAndSeries`, `TestStudentLearningProfile`, `TestTenantAndPlatformSummary` (local, testcontainers); kịch bản 13 (tải): 2026-12-03 chạy local trên dữ liệu tổng hợp (T029); lặp lại 2026-12-10 (lần 14: p95 tải 275 ms nhưng 9/1700 lỗi trong một cú khựng VM 10 s, 3 timeout tuần tự `grade_dashboard_31d`) — chưa đạt lặp lại được, chờ staging/perf hoặc khung giờ độc quyền VM

## Nhận từ F056 (OQ F056-3, owner chốt 2026-11-21)

- [x] T042 `DashboardMeta` thêm `available_from` (date, ngày sớm nhất có số liệu của phạm vi) và `replica_lag_warning` (boolean, true khi độ trễ replica vượt ngưỡng trong CONFIG_DEFAULTS) — contract + query handler + test — file: `specs/openapi/eduworld-api.v1.yaml`, `src/backend/modules/learning/internal/application/query/` — kiểm: `make specs-lint`, `make test-integration MOD=learning` — cỡ S — ✅ 2026-11-21: `DashboardMeta.available_from` (ngày rollup ngày sớm nhất của trường/lớp của phạm vi, query `available_from` của catalog có index path) và `replica_lag_warning` (`dashboard_replica_lag_alert_seconds` = 60 s đã có ở CONFIG_DEFAULTS, `analytics.Config.ReplicaLagAlert`; đo trong savepoint; phản hồi có cờ không cache); test `TestDashboardMetaAvailableFromAndReplicaLag` FAIL (stub) → PASS, `TestDashboardRoleAndQueryCatalog` (EXPLAIN không Seq Scan) và các test dashboard F043 PASS

## Dependencies & Execution Order

- Setup → Foundational (T004–T008) → US1 → US2 và US3 (song song sau US1) → US4, US5 → Polish.
- T024, T034 cùng sửa `dashboard_handler.go`: làm tuần tự.
- Khối thông báo an toàn trả `null` tới khi F122 có operation facade (không mock, R17).

## Definition of Done

- [ ] Mọi tiêu chí F043-AC-* có test pass (ghi mã test/TC) — 26/27: F043-AC-22 có EXPLAIN pass và kiểm thử tải local trên dữ liệu tổng hợp (T029, 2026-12-03) nhưng chưa có lần đo lặp lại được trên máy không dùng chung (lặp lại lần 14 ngày 2026-12-10 vẫn FAIL, xem T029)
- [x] `make gen-check`, `make lint`, `make test`, `make test-integration` (và `make web-test`/`make godot-test` nếu có client) xanh — chạy lệnh nền tương đương (máy không có `make`)
- [x] Constitution Check trong plan.md vẫn đạt; không mock trong đường chạy thật (R17) — số thông báo an toàn trả `null` tới F122
- [x] Tài liệu sở hữu, CONFIG_DEFAULTS, CHANGELOG cập nhật nếu có thay đổi — DATABASE_DESIGN §1.1/§2.7, CHANGELOG; giá trị CONFIG_DEFAULTS không đổi
- [x] Trạng thái feature trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật

## ADR-0095 — trường → khối → học sinh (WP-L2, 2026-11-21)

- [x] T043 Test trước: `analytics.SuppressGrades` (ô khối < `analytics_min_cell_size`, che bổ sung giữa các khối, khối 0 luôn che) — file: `src/backend/modules/learning/internal/domain/analytics/{kanon.go,analytics_test.go}` — Bằng chứng: `TestSuppressGrades` FAIL (chưa có hàm) → PASS
- [x] T044 Migration expand `20261229000005_adr0095_grade_dashboards.sql`: `rollup_grade_objective_weekly` (P năm), `rm_grade_objective_stats`, `rm_school_grade_summary.assignment_completion_*`, `ensure_rollup_partitions` bỏ bảng lớp, GRANT `lms.assignment_target_students` cho `learning_dashboard`; bảng/cột lớp ghi chú "dropped by WP-R" — Bằng chứng: `TestMigrationMatchesEnt`, `TestLearningPartitionsJob` (24 partition)
- [x] T045 Rollup/read model theo khối: consumer cộng `rollup_school/tenant_daily` theo `progress_daily.grade_level`; job bỏ `rollup_class_*`, `rm_class_*`; tỉ lệ nộp theo khối lúc được giao; `progress_daily`/`learning_events` không ghi `class_id`; `rm_student_attention.class_id = NULL` — file: `persistence/write/rollup_repo.go`, `learning_event_writer.go`, `mastery_repo.go` — Bằng chứng: `TestDashboardRollupGolden`, `TestDashboardRollupLateAndDuplicate`, `TestDashboardReadModelRefresh`
- [x] T046 Contract: xóa `getClassDashboard`, thêm `getGradeDashboard`; `SchoolDashboard` (`grades`, `grade_levels`, `by_grade`, `suppressed`, `grade_level` của học sinh cần chú ý), `GradeDashboard`; `split-public`; portal `pnpm gen:api` — Bằng chứng: `split-public --check`, `pnpm gen:check`
- [x] T047 Query/HTTP: `GetGradeDashboard`, che ô khối ở `GetSchoolDashboard`/`GetSchoolSeries`/tiến độ bài giao (F043-AC-28), catalog `grade_totals`, `grades`, `grade_students` — Bằng chứng: `TestSchoolDashboardWidgets`, `TestGradeDashboardAndSeries`, `TestDashboardAuthorizationAndTenant` (TC-DASH-009 viết lại), `TestDashboardMetaAvailableFromAndReplicaLag`, `TestDashboardRoleAndQueryCatalog` (EXPLAIN không Seq Scan)
- [x] T048 Portal dùng `getGradeDashboard` và các trường mới (WP-P1b — agent portal; WP-L2 chỉ sinh lại `schema.gen.d.ts`) — **xong (F056 T057):** `src/cms/frontend/apps/portal/src/workspaces/school-lms/dashboard/grade/GradeDashboardPage.tsx` gọi `useGradeDashboard` → `GET /lms/schools/{school_id}/grades/{grade_level}/dashboard` (`dashboard/api/dashboardApi.ts`), kiểm `dashboard/__tests__/grade-student.test.tsx` — chạy lại 2026-11-29: vitest 6/6 pass (F056-AC-08…11, AC-21, không URL lớp)

## Tên LO trên thẻ "LO cần củng cố" (2026-12-05, sau F143)

- [x] T049 `SchoolDashboard.widgets.weak_objectives[].lo_title` (additive, `maxLength: 255`, ví dụ trong spec): mô tả của learning objective, cắt 255 ký tự; vắng khi LO không còn đọc được (xóa mềm / không còn gán cho tenant). Đọc riêng bằng query `objective_titles` của catalog (khóa chính, ≤ 20 LO giữ lại, lọc tenant tường minh như policy `content_read` + `deleted_at IS NULL`, RLS ở trên) — **không** join curriculum vào `objective_stats` (heatmap, đường nóng giữ nguyên) — file: `specs/openapi/eduworld-api.v1.yaml` (+ `split-public`), `internal/application/{dto,port/read,query}/dashboard*.go`, `internal/infrastructure/persistence/read/dashboard.go` — Bằng chứng: unit `TestWeakObjectivesCarryTheLOTitle`, `TestWeakObjectivesWithoutRowsSkipTheTitles` FAIL (build, chưa có trường) → PASS; integration `TestSchoolDashboardWidgets` (`lo_title` = mô tả LO), `TestDashboardRoleAndQueryCatalog` (EXPLAIN `objective_titles` dùng Index Scan trên `learning_objectives`, không Seq Scan; tenant không được gán đọc 0 tên; LO xóa mềm không có tên), `TestGradeDashboardAndSeries`, `TestDashboardAuthorizationAndTenant` PASS (4/4, 169,6 s); `specs-breaking` 0 breaking change
