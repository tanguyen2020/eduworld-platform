# Quickstart: F145 — Gán boss cho tenant qua API System Admin (ADR-0029)

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

## 1. Chuẩn bị

- Phụ thuộc đã Done: F045, F057, F078, F103, F110
- Lệnh: `make up`, `make migrate`, `make seed`, `make seed-content`, `make seed-game`, `EW_SEED_PASSWORD=… make seed-game-content`, `make dev` (3 binary; theo [LOCAL_DEVELOPMENT](../../docs/11-operations/LOCAL_DEVELOPMENT.md))
- Tài khoản demo: `sa.admin` (System Admin), `ad.truong.a` (School Admin TH Demo A), `hs.an.3a` (TH Demo A), một học sinh THCS Demo B
- Boss seed: `0193a5f4-6c1e-7b2a-9d1f-000000110101` ("[DEV] Hộ Vệ Đèn Lồng", khối 3)

## 2. Kịch bản kiểm tra

| # | Bước | Kết quả mong đợi | Tiêu chí |
|---|---|---|---|
| 1 | Sau seed: `sa.admin` `GET /admin/tenant-assignments?resource_type=boss&resource_id=<boss>` | `200`, có `th-demo-a`; NATS có `tenant_data.assigned` `resource_type = boss` của lần seed | F145-AC-06, F145-AC-13 |
| 2 | Chạy lại `make seed-game-content` | Không có `POST /admin/tenant-assignments` cho boss; không event mới | F145-AC-13 |
| 3 | `sa.admin` `POST /admin/tenant-assignments` `{resource_type: boss, resource_id, tenant_ids: [thcs-demo-b]}` + `Idempotency-Key` | `200`; dòng gán mới; `tenant_data.assigned` (`owner_module = game`); audit | F145-AC-02 |
| 4 | Gửi lại bước 3 cùng key; rồi cùng key khác `tenant_ids` | Kết quả cũ, không event; `409 IDEMPOTENCY_KEY_REUSED` | F145-AC-08 |
| 5 | Học sinh THCS Demo B `GET /game/bosses` | Có boss (nếu khối phù hợp theo F103) | F145-AC-04 |
| 6 | `DELETE /admin/tenant-assignments` boss cho THCS Demo B | `tenant_data.unassigned`; `listBosses` của B không còn; `createBossEncounter` → `404` | F145-AC-05 |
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

| # | Kết quả | Bằng chứng |
|---|---|---|
| 1–10 (stack local) | ⏳ chờ dựng lại `core-api` (stack compose đang do agent khác dùng; image hiện tại chưa có enum `boss`) — owner chạy lại sau khi build image mới | — |
| Tự động | Xem bảng bằng chứng trong [tasks.md](tasks.md#bằng-chứng) | test unit/contract/integration/Vitest |
| Ảnh "Dữ liệu tenant" loại "Boss" | Chụp trên MOCK backend của portal (cổng 8067), không phải stack thật | `scratchpad/f145/` của phiên agent (không commit) |
