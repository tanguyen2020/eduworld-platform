# Quickstart: F024 — Question set, lesson, assessment blueprint, worked example, import hàng loạt, tìm kiếm

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F020, F021 (`GDPT2018_SAMPLE` published, gán `th-demo-a`), F022 (câu hỏi Toán 3). F045 cho bước 12–13 qua portal (hoặc facade test). F027 để import qua portal (file upload); trước đó chạy import bằng integration test.
- Lệnh: `make up`, `make migrate`, `make seed`, `make run-core-api`, `make run-worker PROFILE=events`.
- Tài khoản demo: `cm.noidung` (content_admin), `qlcm.truong.a` (academic_manager `th-demo-a`), `ad.truong.a` (school_admin `th-demo-a`), `ad.truong.b` (`pgd-demo`), `sa.admin`.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `ad.truong.a` tạo set tĩnh 5 câu của `th-demo-a` | `201`, version 1 `draft` | F024-AC-01 |
| 2 | Set tham chiếu câu của `pgd-demo`; câu platform chưa gán; `cm.noidung` tạo set platform tham chiếu câu tenant | `404`/`422` / `403 RESOURCE_NOT_ASSIGNED` / `422` | F024-AC-02 |
| 3 | Set theo luật có `distribution` tổng 9 cho `count = 10` | `422` | F024-AC-03 |
| 4 | `GET …/question-sets/{id}/versions/1:pool-stats` với luật cần 10 câu khi pool 12 | `available = 12`, `warning = true`, `insufficient = false` | F024-AC-04 |
| 5 | PATCH set không `If-Match`; PATCH version đã khóa | `428`; `409 CONTENT_NOT_EDITABLE` | F024-AC-05 |
| 6 | `qlcm.truong.a` tạo lesson có `worked_example` 9 bước; có khối `activity` | `422` (steps); `422 BLOCK_KIND_NOT_ENABLED` | F024-AC-06, F024-AC-07 |
| 7 | Tạo lesson hợp lệ có `we_mul7`; câu hỏi đặt `worked_example_ref` tới `we_mul7` (cùng LO) và tới `we_khong_co` | Lưu được / `422` | F024-AC-08 |
| 8 | CRUD learning material (`/cms/learning/learning-materials`) | Tạo, xem, version mới, sửa nháp, xóa | F024-AC-09 |
| 9 | `cm.noidung` tạo blueprint theo EXAM_ENGINE §3; bản tổng 9,5 điểm; bản `feedback_timing = immediate` | `201` / `422` / `422` | F024-AC-10 |
| 10 | `:pool-stats` của blueprint `independent_draw` 4 biến thể; blueprint không khai `max_mean_p_diff` | Cờ thiếu đúng luật; giá trị mặc định lấy từ cấu hình | F024-AC-11, F024-AC-12 |
| 11 | Import 100 dòng CSV (5 dòng lỗi, 1 dòng công thức thiếu `math_assets`) dry-run rồi thật; import `lessons_docx`; file quá cỡ | Dry-run không ghi; thật tạo 95 draft, `errors` có số dòng; `MATH_RENDER_FAILED`; `docx`/quá cỡ bị từ chối; audit import | F024-AC-13, F024-AC-14, F024-AC-15, F024-AC-16 |
| 12 | `searchQuestions?q=nhan vat`, `listCmsLessons?q=nhan vat&grade_level=3`; `q` 201 ký tự | Ra nội dung "nhân vật" của tenant; không ra của `pgd-demo`; `422` | F024-AC-17, F024-AC-18, F024-AC-19 |
| 13 | `sa.admin` gán set platform cho `th-demo-a` | `ad.truong.a` thấy (chỉ đọc), `ad.truong.b` không thấy | F024-AC-21 |
| 14 | Clone set của `th-demo-a` sang `pgd-demo` (saga F045) | Bản sao draft, câu tenant được sao, câu platform giữ tham chiếu, `id_map`, không có attempt nào bị sao | F024-AC-22 |
| 15 | Xóa lesson draft; `ad.truong.b` GET lesson của `th-demo-a`; `ad.truong.a` không có `learning_content.import` gọi import | Vào Thùng rác / `404` / `403` (nếu role thiếu quyền) | F024-AC-23, F024-AC-20 |

## 3. Lệnh test tự động

```bash
make gen-check MOD=learning
make test MOD=learning
make test-integration MOD=learning
make test-contract
make migrate-lint MOD=learning
make specs-lint
```

## 4. Bằng chứng cần nộp

- Kết quả test theo mã F024-AC-*, báo cáo job import (số tạo/từ chối), EXPLAIN truy vấn tìm kiếm, trace_id bước 11 và 14.

## 5. Bằng chứng (2026-11-19, local, worktree `f027-learning`)

Môi trường: Windows + Docker Desktop; PostgreSQL/NATS qua testcontainers (`TESTCONTAINERS_RYUK_DISABLED=true`, `GOMAXPROCS=4`, `-p 1`).

| Lệnh | Kết quả |
|---|---|
| `go test ./modules/learning/...` (unit + contract) | ok — `TestRules`, `TestStats` (set, blueprint), `TestBlocks`, `TestValidate`, `TestWithDefaults`, `TestDocSchemas`, `TestQuestionParsers`, `TestQTILite`, `TestMigrationMatchesEnt` |
| `go test -tags integration -run 'TestQuestionSet|TestLessons|TestAssessmentBlueprints|TestQuestionImport|TestContent'` | 7/7 PASS: `TestQuestionSetAuthoring`, `TestQuestionSetPoolStats`, `TestLessonsMaterialsWorkedExamples`, `TestAssessmentBlueprints`, `TestQuestionImport`, `TestContentAssignCloneTrash`, `TestContentSearch` |
| Hồi quy F022/F027 (`TestQuestion`, `TestMedia`, `TestMath`, `TestPreview`) | PASS |
| `routematrix check` · `archgen --check` · `tenancyguard` · `entlint` · `ewlint` · golangci-lint | 0 lỗi |
| `check-maxlength` · `check-enums` · `validate-schemas` · `check-cross-features` · `check-portal-catalog` · `check-features` | 0 lỗi |

Ánh xạ: AC-01/02/03/05 `TestQuestionSetAuthoring`; AC-04 `TestQuestionSetPoolStats`; AC-06/07/08/09 `TestLessonsMaterialsWorkedExamples` + `TestBlocks`; AC-10/11/12 `TestAssessmentBlueprints` + `TestValidate`/`TestWithDefaults`; AC-13/14/15/16 `TestQuestionImport` + `TestQuestionParsers`/`TestQTILite`; AC-17/18/19 `TestContentSearch`; AC-20 `authztest.Cover` + kiểm 403/404 trong các test trên; AC-21/22/23 `TestContentAssignCloneTrash`.

Chưa làm: tìm kiếm đạt p95 ≤ 500 ms ở 100.000 version (T042 — benchmark T038 ở §6 không đạt), trace_id bước 11, 14 (binary chưa nối), clone qua saga F045 (gọi thẳng facade `executeTenantCloneStep`).

## 6. Benchmark T038 (2026-12-08, local, worktree `lrnflags`)

`go test -tags 'integration searchbench' -run TestContentSearchBench100k -v -timeout 60m ./modules/learning/tests/integration/` (qua `tc-lock`, PostgreSQL testcontainers). Dữ liệu tổng hợp R17: 100.000 version câu hỏi + 100.000 version lesson đã xuất bản ở tenant A, 10.000 mỗi loại ở tenant B (GIN chứa tenant khác), nhân bản bằng SQL từ một câu hỏi và một lesson tạo qua API; văn bản sinh: 4 cụm từ trong 60 cụm (≈ 6,5 % dòng có một cụm), "nhân vật" ở 1 %, "kỳ lân" ở 1 dòng/tenant. Seed 3 phút 9 giây. Mỗi truy vấn 3 lần làm nóng + 20 lần đo qua HTTP handler (xác thực, TenantScope, ent, JSON). Máy dev i7-1165G7 dùng chung với agent khác (CPU bận) — số tuyệt đối là cận trên, nhưng kế hoạch truy vấn mới là vấn đề.

| Truy vấn | Kết quả trang | p50 | p95 | max |
|---|---|---|---|---|
| questions, 1 % (nhan vat) | 20 | 1,62 s | 2,32 s | 2,37 s |
| questions, 1 dòng (ky lan) | 1 | 1,82 s | 2,74 s | 3,65 s |
| questions, ≈ 6,5 % (phep cong) | 20 | 1,45 s | 1,91 s | 1,95 s |
| questions, không có kết quả | 0 | 1,33 s | 1,40 s | 1,47 s |
| questions, 1 % + khối 3 + chủ đề | 20 | 1,37 s | 1,63 s | 1,68 s |
| questions, 1 % + limit 100 | 100 | 1,36 s | 1,67 s | 1,82 s |
| lessons, 1 % (nhan vat) | 20 | 1,33 s | 1,61 s | 2,08 s |
| lessons, 1 dòng (ky lan) | 1 | 1,30 s | 1,72 s | 1,85 s |
| lessons, ≈ 6,5 % (phep cong) | 20 | 1,48 s | 1,87 s | 1,97 s |
| lessons, không có kết quả | 0 | 1,46 s | 2,05 s | 2,30 s |

EXPLAIN ANALYZE của tìm kiếm câu hỏi chạy như `learning_app` (RLS bật, `app.tenant_id` = A, điều kiện tenant lai của interceptor ent): **Seq Scan on question_versions** đọc toàn bộ ≈ 110.000 dòng (`Rows Removed by Filter` 108.336–110.001), `search_tsv @@ …` nằm trong Filter cùng policy `content_read`/`efficacy_instrument_read`, GIN `search_tsv` không được dùng; Execution Time 1,28–3,23 s (cả truy vấn 1 dòng).

Kết luận T038: **không đạt** mục tiêu plan (p95 ≤ 500 ms). Nguyên nhân nghi: dưới RLS, PostgreSQL chỉ đẩy điều kiện `LEAKPROOF` thành index cond, `@@` (`ts_match_vq`) không leakproof nên full-text bị lọc sau policy trên từng dòng. Việc sửa (ảnh hưởng thiết kế RLS) tách thành T042; test benchmark giữ assertion p95 làm cổng cho T042 — **đạt sau T042, §6.1**.

### 6.1 Sau T042 (2026-12-08, local, worktree `searchrls`, [ADR-0113](../../docs/adr/ADR-0113-tim-kiem-toan-van-cms-duoi-rls-qua-ham-ung-vien-security-definer.md))

**Xác nhận nguyên nhân** (cùng bộ dữ liệu T038, tenant A, truy vấn câu hỏi "nhan vat" như API, `psql` trong container testcontainers):

| Biến thể | Kế hoạch | Thời gian |
|---|---|---|
| `learning_app`, RLS bật (trước T042) | đọc cả 110.000 dòng (Bitmap Heap Scan chỉ theo `deleted_at IS NULL` của `question_versions_grades_gin`, hoặc Seq Scan sau `VACUUM`), `search_tsv @@` trong Filter; chi phí ước tính ≈ 5,5 triệu → JIT | 3,3 s (sau `VACUUM ANALYZE`: 1,38 s, trong đó ≈ 1,2 s JIT) |
| `learning_app`, `ALTER TABLE … DISABLE ROW LEVEL SECURITY` trong transaction rollback | Bitmap Index Scan `question_versions_search_gin` (1.100 dòng) | 16 ms |
| `learning_platform` (`BYPASSRLS`) | Bitmap Index Scan `question_versions_search_gin` | 7,6 ms |
| `learning_app`, RLS bật + `btree_gin (tenant_id, search_tsv)` (rollback) | chỉ `tenant_id` thành Index Cond (100.001 dòng), `@@` vẫn Filter | 0,9–1,2 s |
| `learning_app`, RLS bật + `<id> IN (SELECT content.search_version_ids(…))` | nested loop theo khóa chính, nhưng chi phí ước tính vượt ngưỡng JIT | ≈ 1,1 s |
| `learning_app`, RLS bật + `<id> = ANY(ARRAY(SELECT content.search_version_ids(…)))` (chọn) | InitPlan một lần → Index Scan `question_versions_pkey`, không JIT | 0,3–26 ms |

`EXPLAIN (COSTS OFF)` của T038 không in mục JIT, nên khoảng cách Limit ↔ Sort (1–2 s) trong log T038 chính là biên dịch JIT; PostgreSQL 17 của image mặc định `jit = on`.

**Benchmark** `TestContentSearchBench100k` (sau seed: `VACUUM ANALYZE` bằng owner — trạng thái autovacuum để lại sau insert hàng loạt; EXPLAIN của API: `Index Cond: (question_version_id = ANY ((InitPlan 12).col1))`, 0,8–104 ms, không JIT) — **PASS**, 10/10 truy vấn p95 < 500 ms:

| Truy vấn | Kết quả trang | p50 | p95 | max |
|---|---|---|---|---|
| questions, 1 % (nhan vat) | 20 | 98,6 ms | 140,2 ms | 146,9 ms |
| questions, 1 dòng (ky lan) | 1 | 15,1 ms | 24,5 ms | 92,9 ms |
| questions, ≈ 6,5 % (phep cong) | 20 | 151,4 ms | 205,2 ms | 280,4 ms |
| questions, không có kết quả | 0 | 12,3 ms | 30,1 ms | 46,8 ms |
| questions, 1 % + khối 3 + chủ đề | 20 | 55,9 ms | 71,2 ms | 75,9 ms |
| questions, 1 % + limit 100 | 100 | 104,6 ms | 179,9 ms | 397,2 ms |
| lessons, 1 % (nhan vat) | 20 | 50,3 ms | 84,3 ms | 90,1 ms |
| lessons, 1 dòng (ky lan) | 1 | 6,6 ms | 16,1 ms | 20 ms |
| lessons, ≈ 6,5 % (phep cong) | 20 | 60,7 ms | 92,6 ms | 97,7 ms |
| lessons, không có kết quả | 0 | 8,1 ms | 12,6 ms | 16,8 ms |

Bộ câu hỏi, học liệu, blueprint (và activity) đi cùng đường `docFilters` với lesson: unit `TestDocFiltersSearchCandidates` kiểm 6 bảng nhận điều kiện ứng viên dưới RLS và giữ `@@`; benchmark không seed riêng các loại này. Cô lập tenant: `TestContentSearchRLSCandidates` (tenant A/B cùng từ khóa ở 5 danh sách, hàm gọi trực tiếp như `learning_app`: chỉ id sống của tenant phiên, không gì khi thiếu tenant, từ chối bảng ngoài danh sách; `EXECUTE` chỉ `learning_app`).
