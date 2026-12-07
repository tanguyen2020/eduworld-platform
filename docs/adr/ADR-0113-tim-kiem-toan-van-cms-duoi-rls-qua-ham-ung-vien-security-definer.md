# ADR-0113 — Tìm kiếm toàn văn CMS dưới RLS: lấy ứng viên qua GIN bằng hàm `SECURITY DEFINER`, RLS vẫn là lớp quyết định

> **Trạng thái:** Accepted · bổ sung ADR-0089 (mục 1, 6) · **Ngày:** 2026-12-08 · **OQ:** F024-11 · **Tài liệu:** [DATABASE_DESIGN §4](../07-backend/DATABASE_DESIGN.md#4-row-level-security) · [MULTITENANCY](../06-architecture/MULTITENANCY.md) · [F024 quickstart §6](../../specs/024-question-set-lesson-blueprint/quickstart.md) · [Chỉ mục ADR](README.md)

## Bối cảnh

Tìm kiếm CMS (`searchQuestions` và 4 danh sách F024: bộ câu hỏi, bài học, học liệu, blueprint) lọc `search_tsv @@ websearch_to_tsquery(...)` trên bảng version có GIN `search_tsv` (F024 research R1). Benchmark T038 (100.000 version/tenant) đo p95 1,4–2,7 s, mục tiêu 500 ms.

EXPLAIN chạy như `learning_app` (phiên `TenantScope`, RLS bật) cho thấy cả 110.000 dòng bị đọc (Seq Scan, hoặc Bitmap Heap Scan chỉ theo vị từ `deleted_at IS NULL` của một chỉ mục từng phần), `search_tsv @@ …` nằm trong Filter cùng policy `content_read`: 3,3 s. Cùng truy vấn, cùng `learning_app`, khi bảng tạm `DISABLE ROW LEVEL SECURITY` (transaction rollback) dùng Bitmap Index Scan trên GIN `question_versions_search_gin`: 16 ms; `learning_platform` (`BYPASSRLS`): 7,6 ms. Nguyên nhân (đã xác nhận, số liệu ở [F024 quickstart §6](../../specs/024-question-set-lesson-blueprint/quickstart.md)): planner PostgreSQL chỉ cho một điều kiện của người dùng thành index condition "dưới" security qual của RLS khi hàm của nó `LEAKPROOF`; `@@` (`ts_match_vq`) không leakproof, nên full-text chỉ được lọc sau policy trên từng dòng. Hệ quả thứ hai: chi phí ước tính của kế hoạch đọc toàn bảng (≈ 5,5 triệu) vượt ngưỡng JIT mặc định của PostgreSQL 17 (`jit = on`), nên 1–2 s của mỗi truy vấn là biên dịch JIT, chỉ ≈ 150–470 ms là đọc bảng (`EXPLAIN (COSTS OFF)` của T038 không in mục JIT). Chỉ mục ghép `btree_gin (tenant_id, search_tsv)` không đổi điều này: dưới RLS chỉ `tenant_id` thành index condition (100.001 dòng của tenant), `@@` vẫn lọc từng dòng (0,9–1,2 s).

## Quyết định

1. **Hàm ứng viên** `content.search_version_ids(p_table text, p_query tsquery) RETURNS SETOF uuid` (`SECURITY DEFINER`, `STABLE`, `SET search_path = pg_catalog, pg_temp`), viết tay trong migration learning `20270208000001_f024_search_candidates.sql`, review như migration (ADR-0089 mục 6):
   - `p_table` chỉ chọn một trong danh sách đóng 6 bảng version có `search_tsv` (câu hỏi, bộ câu hỏi, bài học, học liệu, blueprint, activity); tên khác → lỗi. Không ghép chuỗi từ tham số.
   - Trả **chỉ id** của dòng `search_tsv @@ p_query AND deleted_at IS NULL AND (tenant_id = infra.current_tenant_id() OR tenant_id IS NULL)`. Tenant lấy từ GUC `app.tenant_id` mà RLS dùng — **không** nhận tenant qua tham số. Không có tenant phiên → chỉ dòng platform (fail-closed).
   - Owner là role `learning_search_reader` (`NOLOGIN`, `BYPASSRLS`, tạo ở `deploy/postgres/init/02-roles.sh` như `identity_membership_reader`), chỉ có `SELECT` trên 4 cột `<id>`, `tenant_id`, `deleted_at`, `search_tsv` của 6 bảng đó, `USAGE` schema `content`/`infra` và `EXECUTE` `infra.current_tenant_id()`. `REVOKE ALL … FROM PUBLIC`; `EXECUTE` chỉ cấp cho `learning_app`.
2. **Truy vấn gọi** (read model `persistence/read/doc.go`): chỉ trong transaction `TenantScope` (`entx.TenantRLS(ctx)`: `learning_app` + `app.tenant_id`), thêm `<id> = ANY(ARRAY(SELECT content.search_version_ids('<bảng>', <tsquery>)))` **bên cạnh** điều kiện `search_tsv @@ …` cũ. Truy vấn vẫn qua RLS của `learning_app`, interceptor ent (tenant + `deleted_at IS NULL`) và điều kiện full-text: ứng viên chỉ thu hẹp tập dòng, không bao giờ thêm dòng. Phiên `learning_platform` (System Admin liên tenant, Platform) không có RLS nên GIN dùng được trực tiếp, không gọi hàm.
3. **Không** tắt RLS, **không** đánh dấu hàm có sẵn `LEAKPROOF`, **không** thêm `tenancy.BypassReason` (hàm không đi qua `tenancy.Bypass`: phiên vẫn là `TenantScope`, không đọc dữ liệu của tenant khác). Đây là hàm `SECURITY DEFINER` thứ hai được ADR cho phép đọc bảng FORCE RLS (sau `identity.memberships_for_user`, ADR-0089 mục 3).
4. **Triển khai:** cụm đã có dữ liệu chạy lại `02-roles.sh` (idempotent) trước khi migrate learning qua version `20270208000001`; thiếu role thì migration dừng ở `GRANT` (fail-closed).
5. **Kiểm thử bắt buộc:** `TestContentSearchRLSCandidates` (tenant A/B cùng từ khóa: mỗi danh sách chỉ trả dòng của tenant phiên, không dòng đã xóa; hàm gọi trực tiếp chỉ trả id sống của tenant phiên, không gì khi thiếu tenant, từ chối bảng ngoài danh sách; chỉ `learning_app` có `EXECUTE`); `TestContentSearchBench100k` (p95 ≤ 500 ms, EXPLAIN không Seq Scan bảng version).

Lựa chọn do owner giao chốt ("chốt hết", 2026-12-08) theo phương án an toàn nhất.

## Vì sao không làm yếu cô lập tenant

- RLS (policy `content_read`, `efficacy_instrument_read`) vẫn áp cho **mọi dòng trả về**; hàm chỉ đưa vào truy vấn một danh sách id, mỗi id phải qua lại RLS + interceptor + `@@`. Dù hàm có lỗi trả id của tenant khác, truy vấn ngoài vẫn loại bỏ.
- Hàm chỉ trả `uuid`, không nội dung; chỉ đọc 4 cột; tenant cố định theo GUC của phiên; danh sách bảng đóng; `search_path` cố định; không role nào ngoài `learning_app` gọi được.
- Phạm vi `BYPASSRLS` gói trong một role `NOLOGIN` không đăng nhập được, không sở hữu bảng.

## Hệ quả

(+) Tìm kiếm dưới RLS dùng GIN rồi đọc theo khóa chính (Index Scan `question_versions_pkey`, 0,3–26 ms trong EXPLAIN), không còn JIT: p95 ≤ 500 ms với 100.000 version/tenant (số liệu ở F024 quickstart §6). Không đổi bảng, index, policy, contract API.
(−) Thêm một role cụm và một hàm `SECURITY DEFINER` phải giữ đồng bộ danh sách bảng với read model (Go `searchIDColumn` ↔ hàm). Từ khóa rất phổ biến (khớp phần lớn bảng) trả mảng id lớn; vẫn đọc theo khóa chính thay vì toàn bảng.

## Phương án đã loại

- **Chỉ mục ghép `btree_gin (tenant_id, search_tsv)`:** `@@` vẫn không leakproof nên dưới RLS chỉ phần `tenant_id` thành index condition, full-text vẫn lọc từng dòng của cả tenant (100.000 dòng).
- **Đánh dấu `ts_match_vq`/hàm bọc `LEAKPROOF`:** cần superuser và là khẳng định sai (hàm có thể báo lỗi theo dữ liệu), mở đường rò rỉ qua mọi bảng RLS.
- **Tắt/nới RLS hoặc chạy tìm kiếm bằng `learning_platform`:** bỏ lớp cô lập thứ hai cho phiên tenant; cần reason `Bypass` mới (cấm).
- **Viết lại truy vấn mà vẫn chạy như `learning_app` (CTE, subquery, `security_barrier` view):** mọi lần quét bảng của `learning_app` đều mang security qual, planner xử lý như nhau.
- **Chỉ mục btree `tenant_id` để RLS dùng index:** vẫn lọc `@@` trên toàn bộ dòng của tenant, không đạt mục tiêu ở 100.000 version.
- **Gọi hàm dạng `<id> IN (SELECT content.search_version_ids(…))` (semi-join):** planner ước 1.000 dòng/hàm, kế hoạch nested loop đúng nhưng chi phí ước tính vượt ngưỡng JIT nên mỗi truy vấn vẫn tốn ≈ 1,1 s biên dịch. Dạng `= ANY(ARRAY(SELECT …))` (InitPlan chạy một lần) cho Index Scan khóa chính, không JIT.
- **Hàm trả `uuid[]` gọi trực tiếp trong `= ANY(fn(…))`:** nếu planner đặt điều kiện vào Filter thay vì index condition, hàm (quét GIN) chạy lại cho từng dòng; InitPlan bảo đảm chạy một lần.
- **Tắt JIT cho role ứng dụng:** chỉ bỏ phần biên dịch, vẫn đọc toàn bảng (≈ 150–470 ms ở 110.000 dòng, tăng theo kích thước bảng); có thể xem xét riêng cho OLTP, ngoài phạm vi ADR này.

## Lịch sử thay đổi

| Ngày | Thay đổi | Nguồn |
|---|---|---|
| 2026-12-08 | Tạo ADR (Accepted — owner "chốt hết"), F024 T042 | Owner, Solution Architect |
