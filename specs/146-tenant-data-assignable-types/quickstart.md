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

Phần tự động và kiểm portal với MOCK backend: bằng chứng ở [tasks.md](tasks.md#bằng-chứng). **Chạy trên stack local** (2026-12-06, 07:07–07:16 UTC): `core-api`/`worker` build tại `7bb1282a` (có `tenant_name` của `listTenantAssignments`), portal Vite dev từ nhánh này ở `:5173` với `EW_PORTAL_DEV_INTERNAL_GATEWAY=http://localhost:9180`, đăng nhập qua form portal; event đọc từ JetStream `EVT_IDENTITY` (chỉ đọc), audit qua `GET /admin/audit-logs`. Tài nguyên thử: học liệu `[E2E] F146 học liệu` (`01a24a2d-64de-73b4-91ca-44aaae951ea0`, tạo và publish qua API CMS — hai học liệu platform có sẵn đều đã gán TH Demo A), hoạt động `[DEV] Video bảng nhân (3:20)` (`01a2206b-f0e4-7f20-8502-d0b7d81b04c9`), mặt hàng Shop seed `0193a5f4-…-0000000f7501`, template sự kiện `[E2E] F146 template sự kiện` (`01a24a28-2402-7cea-9541-ce28fb2d8025`), mặt hàng Shop nháp `[E2E] F146 mặt hàng nháp` (`01a24a28-24ae-7ce0-b2af-96f99afefb60`), sticker pack `[E2E] F146 sticker pack` (`01a24a28-8893-7821-b403-7ef922cbc4ee`, 1 sticker PNG). Mọi gán thêm đã gỡ lại qua API sau khi chạy; gán seed có từ trước không đổi.

| # | Trạng thái | Bằng chứng trên stack (trace_id = phần trace của `traceparent`) |
|---|---|---|
| 1 | ✅ | `sa.admin` → "Gán và clone dữ liệu tenant": bộ chọn "Loại dữ liệu" có 19 mục, gồm "Học liệu", "Hoạt động học tập", "Mặt hàng Shop", "Template sự kiện", "Sticker pack"; đổi sang en → "Data type" có "Learning material", "Learning activity", "Shop item", "Event template", "Sticker pack" |
| 2 | ✅ | Chọn "Học liệu" + mã → "Xem tenant được gán": `GET /admin/tenant-assignments?resource_type=learning_material&resource_id=01a24a2d-…` `200` (`7e87a222c2cf7316e03fa4c8800f0f81`), tab "Tenant được gán" rỗng |
| 3 | ✅ | "Gán cho tenant" → TH Demo A → "Xác nhận": `POST` `200` có `Idempotency-Key` (**`06b58c11a4f0b38daba18b2c094f378e`**), danh sách tự tải lại có dòng "TH Demo A" (tên tenant, không còn UUID); NATS seq 79302 `tenant_data.assigned` `owner_module = learning`, `resource_type = learning_material`, cùng trace; audit `tenant_data.assigned` của tenant TH Demo A cùng trace |
| 4 | ✅ | "Hoạt động học tập": `GET` `ec9342993d4e3277d5be5e059eb4cb0c` → `POST` `200` `a58a656074a7b9c54df1ddd5514d0bf6`; NATS seq 79305 `owner_module = learning`, `resource_type = activity` |
| 5 | ✅ | Mặt hàng Shop đã publish: `POST` `200` `5d02bbeb49d0ffa23886118f112732ff`, NATS seq 79309 `owner_module = game`; template sự kiện đã publish: `POST` `200` `3eb61c1bad97d94faca88e221dbfaf3e`, NATS seq 79311 `owner_module = game` |
| 6 | ✅ | Mặt hàng Shop nháp: `POST` `409` (`77af4620b65b2f68942e6c3100fe81fd`) → hộp gán hiện "Nội dung chưa được xuất bản." kèm mã truy vết; "Hủy" → danh sách vẫn "Dữ liệu này chưa gán cho tenant nào"; không có event |
| 7 | ✅ | Workspace A, editor sticker pack đã publish → "Gán tenant" → TH Demo A → "Xác nhận": "Đã gán cho 1 tenant." (`POST` `bb0ff171db5fdc2912ca6042d0d14ebe`, NATS seq 79320 `tenant_data.assigned` `owner_module = chat`); workspace D "Sticker pack" + mã → dòng "TH Demo A" (`GET` `e9dd385a534da61f313322a592e553c5`) → "Gỡ gán" (lý do) → "Xác nhận": `DELETE` `204` (**`515154677aaa2fe43ea419b9f17a9c89`**), danh sách rỗng; NATS seq 79325 `tenant_data.unassigned` `owner_module = chat`; audit `tenant_data.assigned`/`unassigned` cùng trace |
| 8 | ✅ | Link sâu `resource_type=event_template&resource_id=01a24a28-…`: loại "Template sự kiện" và mã điền sẵn, tab hiện ngay, một `GET` đúng `resource_type`; `resource_type=user` → không request `/admin/tenant-assignments` nào, không có tab |
| 9 | ✅ | Không role nào có `.view` mà thiếu `.assign` (cả hai cần `platform.tenant_data.assign`). `lo.vanhanh` (liveops): `/platform-admin/tenant-data` → "Không có quyền truy cập", không tab, không nút; editor sticker pack đã publish (xem được) → không có nút "Gán tenant" |
| 10 | ✅ | `ad.truong.a` → gateway nội bộ: `POST` `shop_item` `403 PERMISSION_DENIED` (`ac14c4d7777ad6de1e4fa0d29ab7c1fe`); thêm 4 loại còn lại `403` (`61e8121b…`, `6716490a…`, `353173c5…`, `252b0a9d…`), `DELETE` `403` (`a801bbc3…`); 6 audit `authz.denied` (`operation = assignToTenants`/`unassignFromTenants`, `why = platform_role`) cùng trace; gateway public không có route `/admin/tenant-assignments` (`404`) |
| 11 | ✅ | "Thùng rác" → bộ lọc "Loại dữ liệu": 22 mục (enum trừ `boss` + 4 loại identity), không có "Boss" |

Ghi chú khi chạy:

- **Bucket `ew-chat-assets` thiếu ở stack local** (không thuộc F146): `s3-init` chưa tạo bucket mặc định của thư viện sticker/GIF (`EW_CHAT_ASSET_BUCKET`, module chat), nên `PUT` presigned trả `404 NoSuchBucket` và không publish được sticker pack nào ở local. Đã thêm bucket vào `s3-init` (`deploy/compose/docker-compose.yml`, [LOCAL_DEVELOPMENT §3.1](../../docs/11-operations/LOCAL_DEVELOPMENT.md)); stack đang chạy được tạo bucket bằng một `CreateBucket` ký với credential local `test`/`test` (như `s3-init`, không khởi động lại container).
- URL presigned của thư viện sticker trỏ `http://floci:4566` (tên host trong mạng compose), trình duyệt trên máy dev không phân giải được — tệp sticker được tải lên bằng script với header `Host` đúng. Ghi nhận, không sửa ở F146.
- Với loại của module learning, audit của tenant có hai dòng cho mỗi gán/gỡ gán cùng trace: dòng của module identity (`owner_module`, `via`) và dòng của module learning (`assignment_id`, `tenant_id`) — hành vi có từ trước (F045), không do F146.
