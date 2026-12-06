# Quickstart: F147 — Bài giao (`assignment`) không phải dữ liệu platform gán được cho tenant (ADR-0029)

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F041, F045, F057, F146 (cùng file `ASSIGNABLE_TYPES`, `limits.test.ts`).
- Lệnh: `make up`, `make migrate`, `make seed`, `make seed-content`, `make dev` (3 binary), portal `pnpm --filter @eduworld/portal dev` (theo [LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)).
- Tài khoản demo: `sa.admin` (System Admin), `ad.truong.a` (School Admin TH Demo A), một tài khoản Content Admin của dữ liệu seed.
- Lấy mã một bài giao của TH Demo A (không cố định trong tài liệu này): `ad.truong.a` gọi `GET /api/v1/lms/assignments` hoặc mở menu "Giao bài" ở workspace B; lấy mã một học liệu platform (`GET /api/v1/cms/learning/learning-materials`, Content Admin) làm đối chứng.
- Trước khi chạy, đếm quy tắc gán mặc định `assignment` còn sót (đọc bằng role chỉ đọc của `eduworld_identity`): `SELECT count(*) FROM platform.tenant_default_assignments WHERE resource_type = 'assignment' AND deleted_at IS NULL;` — ghi kết quả vào bằng chứng; NẾU > 0 thì ghi "Câu hỏi mở" trong spec.md (không tự xóa — R12, R21).

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `sa.admin` gọi `POST /api/v1/admin/tenant-assignments` `{resource_type: assignment, resource_id: <bài giao>, tenant_ids: [<TH Demo B>]}` + `Idempotency-Key` | `422 VALIDATION_FAILED`, `errors[].field = resource_type`; trace không có span facade `applyTenantAssignments` của learning | F147-AC-02 |
| 2 | Như bước 1 nhưng `{apply_to_new_tenants: true}` không có `tenant_ids` | `422`; đếm lại `platform.tenant_default_assignments` `assignment` không tăng; không có outbox `tenant_data.assigned` | F147-AC-02 |
| 3 | `sa.admin` gọi `DELETE /api/v1/admin/tenant-assignments` và `GET /api/v1/admin/tenant-assignments?resource_type=assignment&resource_id=<bài giao>` | Cả hai `422` trên `resource_type`; không span facade learning; không `tenant_data.unassigned` | F147-AC-03 |
| 4 | `ad.truong.a` (và Content Admin) gọi `POST /api/v1/admin/tenant-assignments` `resource_type = assignment` | `403 PERMISSION_DENIED`, audit `authz.denied` (`ad.truong.a` qua gateway public không có route `/admin/*` — gọi trực tiếp `core-api` dev) | F147-AC-04 |
| 5 | Đối chứng: `sa.admin` gán học liệu platform cho TH Demo B rồi gỡ gán | `200`/`204` như F146; `tenant_data.assigned`/`unassigned` `owner_module = learning` | F147-AC-01 |
| 6 | `sa.admin` mở workspace D → "Dữ liệu tenant", mở bộ chọn loại | Không có "Bài giao"; các loại khác như sau F146 | F147-AC-07 |
| 7 | Mở `/platform-admin/tenant-data?resource_type=assignment&resource_id=<bài giao>` | Loại không điền sẵn, không có request `GET /admin/tenant-assignments`, không tab "Tenant được gán" | F147-AC-08 |
| 8 | Workspace D → "Thùng rác" và "Clone giữa tenant"; workspace B (`ad.truong.a` là Tenant Admin nếu có) → "Thùng rác" | Bộ lọc/bộ chọn loại vẫn có "Bài giao" | F147-AC-09 |
| 9 | NẾU bước chuẩn bị đếm > 0: tạo một tenant mới (`sa.admin`, workspace D → Tenant) | Tenant mới nhận các gán mặc định khác; log `worker` có WARN `default assignment skipped` `resource_type=assignment`; không dead letter | F147-AC-06 |

## 3. Lệnh test tự động

```bash
# trong src/backend (tối đa 6 core, một tiến trình testcontainers mỗi lần; go clean -cache sau khi chạy)
go test ./modules/identity/internal/domain/platformadmin/ ./modules/identity/internal/application/...
go test -tags integration ./modules/identity/tests/integration/ -run 'PlatformAdminAssign'
go test -tags integration ./modules/learning/tests/integration/ -run 'ApplyTenantAssignments'
make test-contract && make arch-check
# portal
pnpm --filter @eduworld/portal test -- limits TenantDataAssignmentType TenantDataAssignableTypes TenantDataBoss TrashPage CloneWizard
make web-lint
# contract
make specs-lint && node scripts/openapi/split-public.mjs --check && make specs-breaking
```

## 4. Bằng chứng cần nộp

- Số pass/fail của go test (unit, integration identity + learning) và Vitest; kết quả `make specs-breaking`.
- Số quy tắc gán mặc định `assignment` còn sót (bước chuẩn bị).
- trace_id của bước 1 và 3 (không có span facade learning); ảnh bộ chọn loại ở "Dữ liệu tenant" (vi) — tự duyệt ảnh.

## 5. Kết quả chạy

- **Tự động (2026-12-06, nhánh `feat/f147-assignment-not-assignable`)**: đủ — số liệu ở [tasks.md § Bằng chứng](tasks.md#bằng-chứng) (go test unit identity, integration identity 14/14 + learning 4/4, contract/arch, Vitest, `specs-breaking` 0 breaking). Ảnh MOCK backend (tự duyệt, không commit): bộ chọn loại không còn "Bài giao mẫu", link sâu `assignment` mở form trống.
- **Stack local (kịch bản 1–9 + bước chuẩn bị đếm quy tắc mặc định `assignment` còn sót)**: ⏳ chờ build lại `core-api` (thay đổi module identity) và `worker` (consumer `tenant.created`, kịch bản 9) — owner build lại image rồi chạy; F147 chỉ chuyển Done sau khi các kịch bản này đạt.
