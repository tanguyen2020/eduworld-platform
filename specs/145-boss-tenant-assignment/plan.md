# Implementation Plan: F145 — Gán boss cho tenant qua API System Admin (ADR-0029)

**Branch**: `145-boss-tenant-assignment` · **Date**: 2026-12-06 · **Spec**: [spec.md](spec.md)

## Summary

Thêm `boss` vào enum `ResourceType` ở contract public (`specs/openapi/eduworld-api.v1.yaml` → split `identity.v1.yaml`) và thư viện facade `specs/openapi/modules/common/internal-common.v1.yaml`, sinh lại mã (facade mọi module dùng `internal-common`, `schema.gen.d.ts` của portal), thêm `"boss": ModuleGame` vào bảng định tuyến `platformadmin.owners` của module identity (không thêm vào `cloneAllowlist`). Module game đã sẵn (`gameconfig` type `bosses` `Assignable: "boss"`, CHECK `tra_resource_type_ck` có `boss`, `BossAssigned`/`listBosses` lọc theo dòng gán) — chỉ thêm test. Portal thêm `boss` vào `ASSIGNABLE_TYPES` của "Dữ liệu tenant" + nhãn dịch. Seed dev chuyển gán boss từ `cmd/seed` (use case seed) sang `cmd/seed-content` (API System Admin) như quest. Cập nhật tài liệu sở hữu liệt kê loại gán được.

## Technical Context

| Mục | Giá trị |
|---|---|
| Language/Version | Go ≥ 1.24 / TypeScript (React 18, Vite) |
| Primary Dependencies | chi, oapi-codegen (strict server + facade), `src/backend/pkg/modcall` / Ant Design 5, TanStack Query, openapi-fetch |
| Storage | PostgreSQL `eduworld_game` (`infra.tenant_resource_assignments`, có sẵn), `eduworld_identity` (`platform.tenant_default_assignments`, `saga_runs`, có sẵn) — không migration |
| Testing | go test + testcontainers (integration identity + game), facade test (`make test-contract`), `make arch-check` / Vitest (portal) |
| Target Platform | Linux container (`core-api`, `worker` profile `jobs` cho consumer `tenant.created`) / trình duyệt |
| Project Type | backend module `identity` + `game` (binary `core-api`), web app `src/cms/frontend/apps/portal`, lệnh seed `src/backend/modules/game/cmd/{seed,seed-content}` |
| Performance Goals | Không đổi: gán đi qua đường F045/F078 hiện có |
| Constraints | AGENTS R7, R8, R10, R13, R17, R20, R21, R22, R28, R29, R33 · ADR-0029, ADR-0074 |
| Scale/Scope | Một giá trị enum; số boss và tenant theo dữ liệu vận hành |

## Constitution Check

*GATE: phải đạt trước Phase 0 và kiểm lại sau Phase 1.* Câu hỏi gate ở [constitution](../../.specify/memory/constitution.md).

| Điều | Kết quả | Ghi chú |
|---|---|---|
| I Spec trước, code sau | ✅ | spec Ready; delta contract (D1–D2) là task Phase 2 trước code; không chạm nội dung deferred |
| II Ranh giới module, Clean Architecture + CQRS | ✅ | Module identity gọi module game chỉ qua facade `applyTenantAssignments`/`revokeTenantAssignments`/`listResourceAssignments` có sẵn (`x-allowed-callers: [identity]`); bảng định tuyến ở domain `platformadmin` (thuần); không import chéo, không đọc DB module khác |
| III Cô lập tenant, an toàn dữ liệu | ✅ | Dòng gán có `tenant_id`, lọc `deleted_at IS NULL`; test tenant A/B (F145-AC-04); gỡ gán soft-delete; boss không clone (R22); không migration xóa dữ liệu |
| IV Server-authoritative | ✅ | Server quyết định boss nào gán được (publish, tồn tại); portal chỉ hiện lỗi; encounter giữ version ghim |
| V Xác thực, phân quyền | ✅ | `platform.tenant_data.assign` (chỉ System Admin, gateway nội bộ) có sẵn; test `403` role tenant + role platform khác (F145-AC-09) |
| VI An toàn trẻ em | ✅ | Không dữ liệu học sinh/chat mới; học sinh chỉ thấy boss được gán cho tenant của mình |
| VII Một nguồn sự thật, cấu hình | ✅ | Enum một nơi mỗi contract, bảng định tuyến một nơi trong code (`TestRoutingCoversResourceTypeEnum`); tài liệu sở hữu liệt kê loại gán được cập nhật cùng MR; không tham số mới |
| VIII UI tách logic, token | ✅ | Portal chỉ thêm lựa chọn và nhãn dịch; không hardcode chuỗi/màu |
| IX Test có bằng chứng | ✅ | Test viết trước (domain routing, integration identity+game, facade, Vitest, test seed); mỗi AC có task test |

## Project Structure

### Documentation (feature này)

```text
specs/145-boss-tenant-assignment/
├── spec.md
├── plan.md              # file này
├── data-model.md
├── quickstart.md
├── contracts/README.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository)

```text
specs/openapi/eduworld-api.v1.yaml                      # ResourceType += boss; split → modules/identity.v1.yaml
specs/openapi/modules/common/internal-common.v1.yaml    # ResourceType += boss (facade gán/trash/clone dùng chung)
src/backend/modules/*/api/facade_gen.go                 # sinh lại (make gen) — mọi module dùng internal-common
src/backend/modules/identity/
├── internal/domain/platformadmin/routing.go (+ routing_test.go)   # owners["boss"] = ModuleGame; không vào cloneAllowlist
├── internal/presentation/http/public/…                 # mã sinh lại từ identity.v1.yaml (không sửa tay)
└── tests/integration/f145_boss_assignment_integration_test.go
src/backend/modules/game/
├── tests/integration/f145_boss_assignment_test.go      # facade applyTenantAssignments boss, listBosses/createBossEncounter A/B
├── cmd/seed/main.go                                    # bỏ nhánh gán boss (AssignSeedQuests ItemBoss)
├── cmd/seed-content/main.go (+ _test.go)               # boss_assignments qua /admin/tenant-assignments
├── internal/infrastructure/seedfiles/world.go          # bỏ BossAssignments (hoặc chuyển cho seed-content đọc)
└── seed/console/assignments.v1.json                    # $comment mới (DEV SEED, gán boss qua API)
src/cms/frontend/apps/portal/src/
├── workspaces/platform-admin/api/assignments.ts        # ASSIGNABLE_TYPES += 'boss'
├── i18n/platform/{vi,en}.json                          # platform.resourceType.boss
├── shared/api/schema.gen.d.ts                          # sinh lại (gen:api)
└── workspaces/platform-admin/__tests__/…               # Vitest F145-AC-11/12
```

**Structure Decision**: Không thêm operation, bảng, permission, menu hay action — đường gán F045/F078 đã đủ, chỉ thiếu một giá trị enum và một dòng định tuyến. Giữ quyết định của F078 (không operation trùng) và của F103 (`resource_type = boss`).

## Phase 0: Research

Không cần `research.md`: mọi quyết định đã có nguồn — ADR-0029 (gán/không clone), F078 Clarifications (enum chung + facade game, `409 CONTENT_NOT_PUBLISHED`), F103 Clarifications 2026-11-24 (`resource_type = boss`), F045 (saga, gán mặc định, idempotency). Đã kiểm mã hiện tại: `gameconfig.ByAssignable("boss")` có, CHECK `tra_resource_type_ck` có `boss` (migration `20270101000103_f103_boss_coop.sql`), `platformadmin.owners` thiếu `boss` (trả `422 VALIDATION_FAILED` hôm nay).

## Phase 1: Design & Contracts

- **Data model** → [data-model.md](data-model.md)
- **Contracts** → [contracts/README.md](contracts/README.md)
- **Quickstart** (cách chạy và kiểm) → [quickstart.md](quickstart.md)

### Module và tầng

| Tầng | Thành phần | Ghi chú |
|---|---|---|
| domain | identity `platformadmin.owners` (`boss` → `game`), `Assignable`, `Clonable` (không đổi logic) | Thuần, test bảng |
| application | identity command `AssignToTenants`, `UnassignFromTenants`, `ApplyDefaultAssignments`, `CreateTenantClone`, query `ListTenantAssignments` (có sẵn) · game command `GameAssign.Apply/Revoke`, query `ListResourceAssignments` (có sẵn) | Permission `platform.tenant_data.assign`, `platform.tenant_data.clone` (có sẵn) |
| infrastructure | adapter facade game của identity (`OwnerServiceGateway`, có sẵn) · repo `infra.tenant_resource_assignments` của game (có sẵn) | Không đổi |
| presentation | handler public `assignToTenants`, `unassignFromTenants`, `listTenantAssignments`, `createTenantClone` (mã sinh lại) · facade game `applyTenantAssignments`, `revokeTenantAssignments`, `listResourceAssignments` (mã sinh lại) · consumer `tenant.created` (profile `jobs`) | Binary `core-api`, `worker` |

### Tích hợp và phụ thuộc

- Feature phụ thuộc: F045, F078, F103, F057, F110 · Facade gọi: identity → game (`applyTenantAssignments`, `revokeTenantAssignments`, `listResourceAssignments`, có sẵn) · Event phát: `tenant_data.assigned`, `tenant_data.unassigned` (owner F045, có sẵn), `audit.recorded` · Event tiêu thụ: `tenant.created` (gán mặc định, có sẵn).

### Bảo mật, tenant, idempotency, audit

- Permission `platform.tenant_data.assign` (gán/gỡ/xem), `platform.tenant_data.clone` (clone → `422` cho `boss`) · route `/admin/*` chỉ gateway nội bộ, `azp = eduworld-portal`, role platform · `Idempotency-Key` bắt buộc cho `assignToTenants`/`unassignFromTenants`, mỗi bước saga gọi facade với key `<saga_id>:<step_no>` · audit `tenant_data.assigned`/`tenant_data.unassigned` (module game) và `authz.denied`.

### Quan sát

- Không log mới; span có sẵn `AssignToTenants`, `RunSagaStep(service, action)`; log INFO chỉ `resource_type`, số tenant (không tiêu đề boss).

## Complexity Tracking

> Không có ⚠️.

| Vi phạm | Vì sao cần | Phương án đơn giản hơn bị loại vì |
|---|---|---|
| — | — | — |
