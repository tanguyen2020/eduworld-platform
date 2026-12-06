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
- **Stack local (2026-12-06, 10:17–10:29 UTC)**: `core-api`/`worker` build tại `d5d4272d` (có F147 `552d09c3`), portal Vite dev từ `main` `670bd189` ở `:5173` với `EW_PORTAL_DEV_INTERNAL_GATEWAY=http://localhost:9180`; API gọi bằng phiên portal (`POST /auth/portal/login`, mỗi tài khoản một lần, token tái dùng qua `token:refresh`), `traceparent` do client sinh (trace_id = phần trace); màn portal chạy Playwright headless với cookie của chính phiên đó (không đăng nhập lại). Đọc DB chỉ bằng `SELECT` trong `BEGIN READ ONLY` (role `identity_platform`, `learning_app`); `owner_module` của event đọc qua audit `GET /admin/audit-logs` (role không đọc được cột `envelope` của outbox). Tài nguyên: bài giao `[DEV] Công thức, gợi ý và phản hồi (bản mới nhất)` của TH Demo A (`01a24a09-fb65-7501-84a9-8c3e663fd353`, lấy bằng `ad.truong.a` `GET /lms/assignments`); học liệu platform `[E2E] F146 học liệu` (`01a24a2d-64de-73b4-91ca-44aaae951ea0`, `cm.noidung` `GET /cms/learning/learning-materials`). Stack chỉ có 3 tenant (`common`, PGD Demo, TH Demo A) — **không có "TH Demo B"**, nên tenant đích của bước 1, 2, 5 là **PGD Demo** (`01a1fc6d-7d92-7097-8db4-6cfb6c559397`). Gán đối chứng ở bước 5 đã gỡ lại; không tạo tenant (bước 9 không áp dụng).

**Bước chuẩn bị**: `SELECT count(*) FROM platform.tenant_default_assignments WHERE resource_type = 'assignment' AND deleted_at IS NULL` → **0** (cả bảng 0 dòng, kể cả đã xóa mềm; bảng không bật RLS) — không có quy tắc mặc định `assignment` còn sót, không cần "Câu hỏi mở".

| # | Trạng thái | Bằng chứng trên stack |
|---|---|---|
| 1 | ✅ | `sa.admin` → gateway nội bộ `POST /admin/tenant-assignments` `{assignment, 01a24a09-…, tenant_ids:[PGD Demo]}` + `Idempotency-Key` (UUIDv7): `422 VALIDATION_FAILED`, `errors[0] = {field: resource_type, code: INVALID, "is not a platform resource type that can be assigned"}`, trace **`4dcf89b33021d873013d069a5a4f8833`**; log `core-api` của trace chỉ có `identity.command.AssignToTenants` `client_error` (0,058 ms) + `http request` 422 — **không** có use case facade `learning.command.ApplyTenantAssignments` (đối chứng bước 5 có) |
| 2 | ✅ | `{apply_to_new_tenants: true}` không `tenant_ids`: `422` cùng lỗi `resource_type` (`334ea62d1d11dc23d8a4ea057bc761b5`); đếm lại quy tắc mặc định `assignment` → **0** (không tăng); outbox `infra.outbox_events` của `eduworld_identity` từ 10:18 tới hết bước 4 chỉ có `audit.recorded` — **0** `tenant_data.assigned` |
| 3 | ✅ | `DELETE /admin/tenant-assignments` `422` `resource_type` (**`eddaeae28b952442fd5334c9d6bf3de0`**), log chỉ `identity.command.UnassignFromTenants` `client_error`; `GET /admin/tenant-assignments?resource_type=assignment&resource_id=01a24a09-…` `422` `resource_type` (**`52b2cd0ff718833479bae9a03a6e72a3`**), log chỉ `identity.query.ListTenantAssignments` `client_error`; không use case facade learning; outbox **0** `tenant_data.unassigned` trước bước 5 |
| 4 | ✅ | `ad.truong.a` (School Admin TH Demo A, `X-Tenant-Id` TH Demo A) → gateway nội bộ `POST` `assignment`: `403 PERMISSION_DENIED` (`bd859c6f0e90c51f2366a23121652829`), audit `authz.denied` tenant TH Demo A cùng trace (`operation = assignToTenants`, `why = platform_role`); qua gateway public: `404` (không có route `/admin/*`). `cm.noidung` (Content Admin): `403 PERMISSION_DENIED` (`ecba68b44d576bb4d80d70e69f36cb46`), audit `authz.denied` platform cùng trace (`permission = platform.tenant_data.assign`, `why = missing_permission`) |
| 5 | ✅ | Đối chứng học liệu platform → PGD Demo: `POST` `200` (`4c8530696d1908f479b3ce2344a3af6e`, log có `learning.command.ApplyTenantAssignments` `ok`), `GET` `200` có dòng `tenant_name = PGD Demo` (`44b9365bfc202c849ff88ddbe8294283`); `DELETE` `204` (`73293db4841915f3a34060358c9ad047`, log `learning.command.RevokeTenantAssignments` `ok`), `GET` lại rỗng (`e63cf3ca8d4085a69aa4cdbccf98e4e0`). Outbox identity: đúng 1 `tenant_data.assigned` (10:21:19) + 1 `tenant_data.unassigned` (10:21:21); audit `tenant_data.assigned`/`unassigned` cùng trace có `owner_module = learning` (`assignment_id 01a24adf-5449-…`) |
| 6 | ✅ | `sa.admin` → "Gán và clone dữ liệu tenant", tab "Gán cho tenant", bộ chọn "Loại dữ liệu": **18** mục (19 của F146 trừ "Bài giao mẫu"): Chương trình học, Bài học, Học liệu, Câu hỏi, Bộ câu hỏi, Ma trận đề, Media, Hoạt động học tập, Thử thách, Boss, Mẫu thử thách, Mẫu giải đấu, Quest, Cấu hình mini-game, Vật phẩm, Mặt hàng Shop, Template sự kiện, Sticker pack; gõ "Bài giao" → "Không có mục phù hợp" (ảnh vi tự duyệt) |
| 7 | ✅ | `/platform-admin/tenant-data?resource_type=assignment&resource_id=01a24a09-…`: "Loại dữ liệu" trống, "Mã bản ghi (UUID)" trống (`0 / 36`), không có vùng "Tenant được gán" (chỉ nút "Xem tenant được gán"); **0** request `/admin/tenant-assignments` trong cả lượt bước 6–8 (bắt request của trình duyệt) |
| 8 | ✅ | Workspace D "Thùng rác": bộ lọc 22 mục, có "Bài giao mẫu" (`GET /admin/trash` `098f1abd126c75b49bcbdccfdc53b814`); tab "Clone giữa tenant": "Loại dữ liệu" 10 mục, có "Bài giao mẫu"; workspace B "Thùng rác": `ad.truong.a` (School Admin) bị "Không có quyền truy cập" nên dùng Tenant Admin `ad.donvi` (PGD Demo) — bộ lọc "Loại" 10 mục, có "Bài giao" (`GET /tenant/trash` `c313b765fd21e63608b3828dc49a7435`) |
| 9 | ➖ Không áp dụng | Bước chuẩn bị đếm **0** (điều kiện "NẾU > 0" không thỏa) — không tạo tenant; F147-AC-06 đã có test xanh `TestF147LegacyAssignmentDefaultRule` (integration identity, T005) |

Ghi chú khi chạy:

- Module learning (`learning_app`, chỉ đọc): `infra.tenant_resource_assignments` không có dòng `resource_type = assignment` (có activity, assessment_blueprint, curriculum, learning_material, lesson, media, question, question_set) — khớp F147-AC-05.
- Bộ lọc "Loại dữ liệu" của "Thùng rác" workspace D hẹp nên nhãn dài bị cắt ("Bài gia…") khi tìm — hiển thị có từ trước, không thuộc F147; ghi nhận, không sửa.
