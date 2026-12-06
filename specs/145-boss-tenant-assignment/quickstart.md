# Quickstart: F145 — Gán boss cho tenant qua API System Admin (ADR-0029)

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F045, F057, F078, F103, F110
- Lệnh: `make up`, `make migrate`, `make seed`, `make seed-content`, `make seed-game`, `EW_SEED_PASSWORD=… make seed-game-content`, `make dev` (3 binary; theo [LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md))
- Tài khoản demo: `sa.admin` (System Admin), `ad.truong.a` (School Admin TH Demo A), `hs.an.3a` (TH Demo A), một học sinh khối 6 của trường THCS Demo B thuộc tenant `pgd-demo` (`hs.giang.6a` hoặc `hs.hoa.6a`); `gd.thietke`, `cm.duyet`, `lo.vanhanh` (quy trình Game Operations Console)
- Boss seed: `0193a5f4-6c1e-7b2a-9d1f-000000110101` ("[DEV] Hộ Vệ Đèn Lồng", khối 3). `listBosses` chỉ trả boss có đúng khối của học sinh (F103-AC-01), mà tenant `pgd-demo` không có học sinh khối 3, nên kịch bản 5 và 6 dùng thêm một boss `[E2E]` khối 6, tạo và publish qua Game Operations Console (`gd.thietke` soạn → `cm.duyet` duyệt → `lo.vanhanh` publish)

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | Sau seed: `sa.admin` `GET /admin/tenant-assignments?resource_type=boss&resource_id=<boss>` | `200`, có `th-demo-a`; NATS có `tenant_data.assigned` `resource_type = boss` của lần seed | F145-AC-06, F145-AC-13 |
| 2 | Chạy lại `make seed-game-content` | Không có `POST /admin/tenant-assignments` cho boss; không event mới | F145-AC-13 |
| 3 | `sa.admin` `POST /admin/tenant-assignments` `{resource_type: boss, resource_id, tenant_ids: [<pgd-demo>]}` (tenant `pgd-demo`, có trường THCS Demo B) + `Idempotency-Key` | `200`; dòng gán mới; `tenant_data.assigned` (`owner_module = game`); audit | F145-AC-02 |
| 4 | Gửi lại bước 3 cùng key; rồi cùng key khác `tenant_ids` | Kết quả cũ, không event; `409 IDEMPOTENCY_KEY_REUSED` | F145-AC-08 |
| 5 | Học sinh khối 6 trường THCS Demo B (tenant `pgd-demo`) `GET /game/bosses` trước và sau khi gán boss `[E2E]` khối 6 cho `pgd-demo` | Trước khi gán: không có boss; sau khi gán: có boss. Boss seed khối 3 không hiện với học sinh khối 6 dù đã gán (lọc khối của F103) | F145-AC-04 |
| 6 | `DELETE /admin/tenant-assignments` boss cho tenant `pgd-demo` | `tenant_data.unassigned`; `listBosses` của B không còn; `createBossEncounter` → `404` | F145-AC-05 |
| 7 | Tạo boss mới ở Game Operations Console (chưa publish), gán | `409 CONTENT_NOT_PUBLISHED` | F145-AC-03 |
| 8 | `ad.truong.a` gọi `POST /admin/tenant-assignments` boss | `403 PERMISSION_DENIED`, audit `authz.denied` | F145-AC-09 |
| 9 | `sa.admin` `POST /admin/tenant-clones` với `resource_type = boss` | `422 VALIDATION_FAILED` | F145-AC-10 |
| 10 | Portal workspace D → "Dữ liệu tenant" → loại "Boss" + mã boss → "Gán cho tenant" | Danh sách tenant được gán cập nhật | F145-AC-11, F145-AC-12 |

## 3. Lệnh test tự động

```bash
make gen-check MOD=identity && make gen-check MOD=game
make test MOD=identity && make test MOD=game
make test-integration MOD=identity && make test-integration MOD=game
make test-contract && make arch-check
pnpm --filter @eduworld/portal test -- tenantData
```

## 4. Bằng chứng cần nộp

- Kết quả test (số pass/fail), trace_id của kịch bản 3, ảnh màn hình "Dữ liệu tenant" với loại "Boss".

## 5. Kết quả chạy (2026-12-06)

Stack compose local, `core-api` + `worker` ở `bd992c90`, gateway public `:9080`, gateway nội bộ `:9180`, chạy lúc 03:09–03:44 UTC. Mỗi request gửi `traceparent` riêng; server nối tiếp trace đó, nên `trace_id` dưới đây trùng với `trace_id` trong Problem Details, audit và envelope NATS. Bằng chứng event đọc read-only từ stream `EVT_IDENTITY`, subject `ew.evt.identity.tenant_data.*`, bằng một ordered consumer tạm.

Dữ liệu kiểm thử: boss `[E2E] F145 Boss khối 6` (`01a24954-c5cf-7922-8da1-6dbaeaae8d77`, `grade_levels = [6]`) đi qua đủ quy trình console: tạo `00056f09552db5345dcdba3f2f1b455b` → `submit_review` (`gd.thietke`) `f6c99e60e3f5ad055f19d9a4b0fed9a4` → `approve` (`cm.duyet`) `a46b9860b15b1e9f8acde097f19288a7` → `publish` (`lo.vanhanh`) `23449de802ba3d5cddb44fc856443b70`. Boss `[E2E] F145 Boss chưa publish` (`01a24954-c5cf-7f00-a658-16658e15cbe8`) dừng ở bản nháp. Cả hai boss vẫn còn trên stack và hiện không gán cho tenant nào. Tenant: `th-demo-a` = `01a1fc6d-7d54-7c7c-9bd9-78dc67bb21f0`, `pgd-demo` = `01a1fc6d-7d92-7097-8db4-6cfb6c559397`.

| # | Kết quả | Bằng chứng (trace_id) |
|---|---|---|
| 1 | ⚠️ Đạt một phần. `GET` trả `200` và có `th-demo-a` (`92ccdee8a9ddc85dbd6e2fcdfd096ed7`). Nhưng dòng gán này do `seed-game` **trước F145** ghi thẳng DB (`assigned_by = 00000000-…`, `assigned_at = 2026-12-05T02:39:07Z`); stream không có `tenant_data.assigned` nào cho boss seed kể từ 2026-12-04. Muốn thấy event của lần seed đi đường API thì phải gỡ dòng gán `th-demo-a` rồi chạy lại seed. Bước đó bị chặn trong lượt chạy này vì boss của `th-demo-a` đang được agent Godot dùng, nên chờ owner quyết | Đường API của seed: `TestBossAssignmentsThroughSystemAdminAPI`, `TestConsoleSeedLoad` ([tasks.md](tasks.md#bằng-chứng)) |
| 2 | ✅ Chạy lại `seed-game-content` (03:26:44): log `published_now=0 … assignments=5 assigned_now=0`; không có `tenant_data.*` mới trên stream và không có audit `tenant_data.*` (chỉ có 5 dòng `auth.portal_login`); danh sách gán của boss không đổi (`a55679660c936d0f2833fb446c2b4739`) | log seed, stream `EVT_IDENTITY`, audit |
| 3 | ✅ `POST` boss seed → `pgd-demo`, `Idempotency-Key 01a24955-791f-79a5-969c-d08c870cd3d6` → `200` với dòng gán mới (`assigned_by` = `sa.admin`) | **`9d2221773b11a6a763004cf30a2ccfef`**: NATS seq 77847 `tenant_data.assigned` `{resource_type: boss, owner_module: game, via: request}`; audit `tenant_data.assigned` cùng trace |
| 4 | ✅ Gửi lại cùng key → `200`, `Idempotent-Replayed: true`, cùng `assigned_at`, không có event mới (`de84f66c426de31b4c5c2ed193c8768e`). Cùng key nhưng `tenant_ids` khác → `409 IDEMPOTENCY_KEY_REUSED` (`31d9cfc55d68a4c234a62d20d2c498c0`) | stream: chỉ một event cho kịch bản 3 |
| 5 | ✅ `hs.giang.6a` (khối 6, `pgd-demo`): trước khi gán boss `[E2E]`, danh sách rỗng (`4d0573df7557253fed1696d04e6fda38`) và `createBossEncounter` → `404` (`9b72d05e9b20dc2367eba077d5bef1f1`); gán boss `[E2E]` cho `pgd-demo` (`f0b13f57ee9a09a43093841f07bf7502`, NATS seq 77850) → danh sách có `math.boss.e2e_f145_g6` (`b963ad4a53cef1a6d4acbf2e83edacd1`). Ghi chú: boss seed khối 3 đã gán cho `pgd-demo` ở kịch bản 3 nhưng không hiện với học sinh khối 6 (`eb4c473cd98c148438b61b4d142ec00f`, danh sách rỗng do lọc khối F103) — đây không phải bằng chứng của AC-04 | — |
| 6 | ✅ `DELETE` boss `[E2E]` khỏi `pgd-demo` → `204` (`bd5b758f1bb68c5e4160e7c590962bb5`, NATS seq 77852 `tenant_data.unassigned` `owner_module = game`); sau đó danh sách của học sinh rỗng (`76a3a4e62404eae94f783f7ba3f0ec05`) và `createBossEncounter` → `404 NOT_FOUND` (`c4b852b66acc0f4cb815ae3bf5c76851`). Boss seed cũng được gỡ khỏi `pgd-demo` (`10fed85e10ae5857701ce8d5bfe96f0e`, seq 77854); `th-demo-a` vẫn còn | audit `tenant_data.unassigned` kèm lý do `[E2E]` |
| 7 | ✅ Gán boss chưa publish → `409 CONTENT_NOT_PUBLISHED` (`6bed16b06b8d9977ed7ff11288f2fb7b`). Boss không tồn tại → `422 VALIDATION_FAILED` `resource_id` "is not a live platform resource of module game" (`9bce02bf232d1bd62fe1b1db8af975fe`), khớp Clarification [Confirmed] | — |
| 8 | ✅ `ad.truong.a`: `POST` → `403 PERMISSION_DENIED` (`cbb10a673ea8797debe78c50036f4598`), `DELETE` → `403` (`ef007da7065234853678709e14278144`), `GET` → `403` (`1eaba62430ace1f3cf283493581bda61`); mỗi lần có một audit `authz.denied` `why = platform_role` với operation `assignToTenants`/`unassignFromTenants`/`listTenantAssignments`; không có event và không có dòng gán | audit (2 dòng ghi theo tenant `th-demo-a` của phiên) |
| 9 | ✅ `POST /admin/tenant-clones` `resource_type = boss` → `422 VALIDATION_FAILED` "this resource type cannot be cloned" (`b352b170ace77edab821b612a2cf8d96`) | — |
| 10 | ✅ Portal dev (Vite `:5173`, `EW_PORTAL_DEV_INTERNAL_GATEWAY=http://localhost:9180`) trên stack thật, `sa.admin` đăng nhập qua form. "Gán và clone dữ liệu tenant" → loại "Boss" + mã boss `[E2E]` → danh sách rỗng (`GET` `30c5c5b8831e6aa3551fdee9d3da10b6`) → "Gán cho tenant" chọn "PGD Demo (pgd-demo)" → "Xác nhận" (`POST` `efb08e58a8bea5b3dac3a79ad5ca2736`, NATS seq 78084) → danh sách tự tải lại và có một dòng (`5a294e544304aa244981bea42680c379`). Dọn dữ liệu qua API (`9ee855c9125f03ae8e5dffe23dbf73e0`, seq 78091). Ghi chú: cột Tenant hiện UUID chứ không hiện tên, vì backend không trả `tenant_name` (trường tùy chọn của `TenantAssignment`, có từ F057, mọi loại dữ liệu đều vậy; MOCK của Vitest có trả) | 3 ảnh: trước khi gán, hộp gán, sau khi gán (không commit) |
| Tự động | Xem bảng bằng chứng trong [tasks.md](tasks.md#bằng-chứng) | test unit/contract/integration/Vitest |
