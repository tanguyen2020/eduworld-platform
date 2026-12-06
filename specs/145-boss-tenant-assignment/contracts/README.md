# Contracts: F145 — Gán boss cho tenant qua API System Admin (ADR-0029)

**Spec**: [../spec.md](../spec.md) · **Plan**: [../plan.md](../plan.md)

## 1. API (OpenAPI)

| operationId | Method + path | Spec | Permission | Trạng thái |
|---|---|---|---|---|
| `assignToTenants` | `POST /api/v1/admin/tenant-assignments` (gateway nội bộ, `Idempotency-Key`) | `specs/openapi/eduworld-api.v1.yaml` → `modules/identity.v1.yaml` | `platform.tenant_data.assign` | Có sẵn (F045) — nhận `boss` qua enum `ResourceType` (D1) |
| `unassignFromTenants` | `DELETE /api/v1/admin/tenant-assignments` (`Idempotency-Key`) | như trên | `platform.tenant_data.assign` | Có sẵn (F045) — như trên |
| `listTenantAssignments` | `GET /api/v1/admin/tenant-assignments?resource_type=&resource_id=` | như trên | `platform.tenant_data.assign` (action `action.platform_admin.tenant_data.view`) | Có sẵn (F045) — như trên |
| `createTenantClone` | `POST /api/v1/admin/tenant-clones` | như trên | `platform.tenant_data.clone` | Có sẵn (F045) — `boss` → `422 VALIDATION_FAILED` (không clone) |
| `listBosses`, `createBossEncounter` | `/api/v1/game/bosses…` (route người chơi) | `modules/game.v1.yaml` | `game_player` | Có sẵn (F103) — không đổi, lọc theo dòng gán |

Không có endpoint mới, permission mới hay `x-portal-action` mới (danh mục menu/action portal không đổi).

## 2. Facade giữa module (spec internal)

| operationId | Module gọi → module nhận | Spec | `x-allowed-callers` · `x-context-required` | Trạng thái |
|---|---|---|---|---|
| `applyTenantAssignments` | identity → game | `specs/openapi/modules/game.internal.v1.yaml` (+ `common/internal-common.v1.yaml`) | `[identity]` | Có sẵn (F078) — `ResourceType` += `boss` (D2) |
| `revokeTenantAssignments` | identity → game | như trên | `[identity]` | Có sẵn (F078) — như trên |
| `listResourceAssignments` | identity → game | như trên | `[identity]` | Có sẵn (F078) — như trên |

## 3. Realtime (AsyncAPI)

| Message | Hướng | Trạng thái |
|---|---|---|
| — | Không có message mới | — |

## 4. Event (NATS)

| Event | Phát / Tiêu thụ | Payload schema | Trạng thái |
|---|---|---|---|
| `tenant_data.assigned` | identity phát | `specs/events/payloads/identity/tenant_data.assigned.v1.schema.json` | owner F045 — không đổi (`resource_type` là chuỗi có `pattern`) |
| `tenant_data.unassigned` | identity phát | `specs/events/payloads/identity/tenant_data.unassigned.v1.schema.json` | owner F045 — không đổi |
| `tenant.created` | identity tiêu thụ (gán mặc định) | `specs/events/payloads/identity/tenant.created.v1.schema.json` | Có sẵn — không đổi |

## 5. JSON Schema nội dung

| Schema | Dùng để | Trạng thái |
|---|---|---|
| `boss.schema.json` | Nội dung boss (F103) | Có sẵn — không đổi |

## 6. Delta cần thực hiện

- **D1** — `specs/openapi/eduworld-api.v1.yaml` `components.schemas.ResourceType`: thêm `boss` (sau `challenge`), mô tả nhắc F145; chạy `node scripts/openapi/split-public.mjs` → `modules/identity.v1.yaml`. Additive (mở rộng enum đầu vào) — chạy `make specs-breaking` (oasdiff), nếu oasdiff coi mở rộng enum của response (`TenantAssignment.resource_type`, `TrashItem.resource_type`) là breaking thì ghi vào `specs/breaking-allowlist.yaml` kèm lý do (portal là client duy nhất, sinh lại cùng MR).
- **D2** — `specs/openapi/modules/common/internal-common.v1.yaml` `ResourceType`: thêm `boss`; `make gen` cho mọi module dùng thư viện này (identity, learning, game, competition, chat) — `make gen-check` xanh.
- **D3** — Portal: `pnpm --filter @eduworld/portal gen:api` → `schema.gen.d.ts`.
- Kiểm: `make specs-lint`, `node scripts/specs/check-enums.mjs`, `node scripts/openapi/sync-platform-ops.mjs --check`, `node scripts/openapi/split-public.mjs --check`, `make arch-check`, `make test-contract`.
