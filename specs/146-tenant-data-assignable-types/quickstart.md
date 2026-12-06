# Quickstart: F146 — Đủ loại dữ liệu gán được ở "Dữ liệu tenant" của workspace D (ADR-0029)

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F020, F024, F030, F045, F057, F078, F082; F145 đã gộp vào `main` (cùng file `ASSIGNABLE_TYPES`).
- Lệnh: `make up`, `make migrate`, `make seed`, `make seed-content`, `make seed-game`, `EW_SEED_PASSWORD=… make seed-game-content`, `make dev` (3 binary), portal `pnpm --filter @eduworld/portal dev` (theo [LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md)).
- Tài khoản demo: `sa.admin` (System Admin), `ad.truong.a` (School Admin TH Demo A), một tài khoản Content Admin và một Game Designer của dữ liệu seed.
- Lấy mã bản ghi platform (không cố định trong tài liệu này — đọc từ API trên stack): học liệu `GET /api/v1/cms/learning/learning-materials`, hoạt động `GET /api/v1/cms/learning/activities` (Content Admin, dữ liệu platform); mặt hàng Shop, template sự kiện, sticker pack `GET /api/v1/game-admin/{shop-items|event-templates|sticker-packs}` (Game Designer) — chọn một bản đã publish và một bản nháp.

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | `sa.admin` mở workspace D → "Dữ liệu tenant", mở bộ chọn loại | Có "Học liệu", "Hoạt động học tập", "Mặt hàng Shop", "Template sự kiện", "Sticker pack" (vi); đổi ngôn ngữ en thấy nhãn en | F146-AC-01 |
| 2 | Chọn "Học liệu" + mã học liệu platform → "Xem" | Gọi `GET /admin/tenant-assignments?resource_type=learning_material&resource_id=…` → tab "Tenant được gán" | F146-AC-02 |
| 3 | "Gán cho tenant" → TH Demo A → xác nhận | `POST /admin/tenant-assignments` có `Idempotency-Key`; danh sách có TH Demo A; NATS có `tenant_data.assigned` `owner_module = learning` | F146-AC-04, F146-AC-09 |
| 4 | Lặp bước 2–3 với "Hoạt động học tập" | Như bước 3 (`resource_type = activity`) | F146-AC-02, F146-AC-09 |
| 5 | Lặp với mặt hàng Shop và template sự kiện đã publish | `tenant_data.assigned` `owner_module = game` | F146-AC-04, F146-AC-10 |
| 6 | Gán mặt hàng Shop **nháp** | Thông báo dịch của `409 CONTENT_NOT_PUBLISHED`, danh sách không đổi | F146-AC-05, F146-AC-10 |
| 7 | Gán từ workspace A ("Gán tenant" trên editor sticker pack đã publish) cho TH Demo A; sang workspace D chọn "Sticker pack" + mã → "Xem" → "Gỡ gán" TH Demo A → xác nhận | Danh sách có TH Demo A rồi mất sau gỡ; `tenant_data.unassigned` `owner_module = chat` | F146-AC-02, F146-AC-04, F146-AC-10 |
| 8 | Mở `/platform-admin/tenant-data?resource_type=event_template&resource_id=<mã>` | Loại và mã điền sẵn, tab hiện ngay; với `resource_type=user` thì không gọi API, không hiện tab | F146-AC-03 |
| 9 | Đăng nhập một tài khoản không có `action.platform_admin.tenant_data.assign` (nếu có tab xem) | Không thấy nút gán/gỡ gán | F146-AC-06 |
| 10 | `ad.truong.a` gọi `POST /admin/tenant-assignments` `resource_type = shop_item` | `403 PERMISSION_DENIED`, audit `authz.denied` | F146-AC-11 |
| 11 | Workspace D → "Thùng rác", mở bộ lọc loại | Không có "Boss"; các loại khác như trước F146 | F146-AC-07 |

## 3. Lệnh test tự động

```bash
pnpm --filter @eduworld/portal test -- limits TenantDataAssignableTypes TenantDataBoss TrashPage AssignToTenantsDialog
make web-lint
go test ./modules/identity/internal/domain/platformadmin/ ./modules/identity/tests/contract/   # trong src/backend
make test-contract && make arch-check
```

Chạy lại (một tiến trình testcontainers mỗi lần): integration gán của module identity (`TestPlatformAdminAssignments`), learning (`media_assignment_test.go`, `assignment_create_test.go`, `question_plan_boss_test.go`), game (`TestOwnerGatewayGameAssignments` phía identity, facade gán game), chat (`TestOwnerGatewayChatAssignments`).

## 4. Bằng chứng cần nộp

- Số pass/fail của Vitest và go test; trace_id của bước 3 và bước 7; ảnh màn hình bộ chọn loại (vi) và tab "Tenant được gán" của sticker pack.

## 5. Kết quả chạy (2026-12-06)

Phần tự động và kiểm portal với MOCK backend đã chạy (bằng chứng ở [tasks.md](tasks.md#bằng-chứng)); các bước cần stack local (đăng nhập Keycloak, NATS, trace_id) chưa chạy — chờ build lại image.

| # | Trạng thái | Bằng chứng |
|---|---|---|
| 1 | ✅ MOCK (Vitest + ảnh vi/en) · ⏳ chờ chạy trên stack | `TenantDataAssignableTypes` "the picker offers …", `limits.test.ts` F146-AC-01; ảnh bộ chọn |
| 2 | ✅ MOCK · ⏳ chờ chạy trên stack | `TenantDataAssignableTypes` (`GET /admin/tenant-assignments` đúng `resource_type`) |
| 3 | ✅ MOCK + integration identity (`TestF146LearningTypesAssignments`: `tenant_data.assigned` `owner_module = learning`) · ⏳ chờ chạy trên stack (trace_id, NATS) | |
| 4 | ✅ như bước 3 (`activity`) · ⏳ chờ chạy trên stack | |
| 5 | ✅ MOCK + `TestOwnerGatewayGameAssignments`, `TestGameAdminReleases` · ⏳ chờ chạy trên stack | |
| 6 | ✅ MOCK (`409 CONTENT_NOT_PUBLISHED` → thông báo dịch) · ⏳ chờ chạy trên stack | |
| 7 | ✅ MOCK (gán/gỡ gán sticker pack, ảnh tab) + `TestOwnerGatewayChatAssignments`, `TestChatAssignmentsFacade` · ⏳ chờ chạy trên stack (trace_id, `tenant_data.unassigned` `owner_module = chat`) | |
| 8 | ✅ MOCK (link sâu `event_template` điền sẵn; `user` và mã không phải UUID không gọi API) · ⏳ chờ chạy trên stack | |
| 9 | ✅ MOCK (thiếu `action.platform_admin.tenant_data.assign` → không nút; thiếu `.view` → không tab) | |
| 10 | ✅ integration identity `TestF146TenantDataTypesDenied` (6 role × 5 loại × 3 thao tác → `403`, audit `authz.denied`) · ⏳ chờ chạy trên stack | |
| 11 | ✅ `limits.test.ts` (Thùng rác = enum trừ `boss`, Clone không đổi), `TrashPage` xanh · ⏳ chờ chạy trên stack | |
