# Implementation Plan: F146 — Đủ loại dữ liệu gán được ở "Dữ liệu tenant" của workspace D (ADR-0029)

**Branch**: `146-tenant-data-assignable-types` · **Date**: 2026-12-06 · **Spec**: [spec.md](spec.md)

## Summary

Portal: thêm `learning_material`, `activity`, `shop_item`, `event_template`, `sticker_pack` vào `ASSIGNABLE_TYPES` (bộ chọn loại của tab "Gán cho tenant", workspace D), sắp theo thứ tự enum `ResourceType`; đổi test `limits.test.ts` để `ASSIGNABLE_TYPES` phải bằng enum trừ bốn loại do module identity sở hữu (chống lệch về sau), giữ nguyên khẳng định Thùng rác = enum trừ `boss`. Không cần nhãn dịch mới (đã có), không cần sinh lại mã (enum đã có), không đổi contract. Backend: không sửa mã; thêm test hồi quy ở module identity (unit bảng định tuyến cho năm loại, facade test bên gọi cho `learning_material`/`activity`) và chạy lại test có sẵn của learning/game/chat. Cập nhật ADMIN_PORTAL §3.7 (danh sách dữ liệu gán được) và §3.8 (vì sao `boss` không có ở Thùng rác).

## Technical Context

| Mục | Giá trị |
|---|---|
| Language/Version | TypeScript (React 18, Vite) · Go ≥ 1.24 (chỉ test) |
| Primary Dependencies | Ant Design 5, `@eduworld/ops-ui` (`SearchSelect`), TanStack Query, openapi-fetch, react-i18next · `src/backend/pkg/modcall` (test bên gọi) |
| Storage | Không đổi — `infra.tenant_resource_assignments` có sẵn ở `eduworld_learning`, `eduworld_game`, `eduworld_chat`; không migration |
| Testing | Vitest (portal, MOCK backend có nhãn) · go test (unit `platformadmin`, contract `modules/identity/tests/contract`) · chạy lại integration có sẵn (testcontainers, một tiến trình mỗi lần) |
| Target Platform | Trình duyệt (portal) · Linux container `core-api` (không đổi) |
| Project Type | web app `src/cms/frontend/apps/portal` + test của module `identity` |
| Performance Goals | Không đổi (cùng `listTenantAssignments` phân trang cursor) |
| Constraints | AGENTS R1, R7, R10, R20, R22, R29, R32, R33, R34 · ADR-0027, ADR-0028, ADR-0029 |
| Scale/Scope | 5 giá trị trong một hằng của portal; 19 loại gán được sau F146 |

## Constitution Check

*GATE: phải đạt trước Phase 0 và kiểm lại sau Phase 1.* Câu hỏi gate ở [constitution](../../.specify/memory/constitution.md).

| Điều | Kết quả | Ghi chú |
|---|---|---|
| I Spec trước, code sau | ✅ | spec Ready, mọi câu hỏi chốt trong Clarifications; không chạm nội dung deferred; không mở rộng sang Thùng rác/clone/ô tìm bản ghi (R34) |
| II Ranh giới module, Clean Architecture + CQRS | ✅ | Không sửa backend; test bên gọi chỉ dùng facade sinh (`learning/api`) qua `OwnerServiceGateway` + `pkg/modcall`; không import chéo `internal` |
| III Cô lập tenant, an toàn dữ liệu | ✅ | Dòng gán của bên sở hữu có `tenant_id`, gỡ gán soft-delete (không đổi); không clone thêm loại (R22) |
| IV Server-authoritative | ✅ | Portal không tự quyết bản ghi nào gán được; hiện lỗi `409`/`422`/`403` của backend (F146-AC-05) |
| V Xác thực, phân quyền | ✅ | Tab/nút theo action có sẵn `action.platform_admin.tenant_data.view`/`assign`; backend kiểm `platform.tenant_data.assign` (F146-AC-06, F146-AC-11) |
| VI An toàn trẻ em | ✅ | Không dữ liệu học sinh/chat mới; sticker pack chỉ đổi nơi xem/gỡ gán, pipeline chat không đổi |
| VII Một nguồn sự thật, cấu hình | ✅ | Danh sách loại suy ra từ enum contract, test chống lệch (F146-AC-01); tài liệu sở hữu ADMIN_PORTAL cập nhật cùng MR; không tham số mới |
| VIII UI tách logic, token | ✅ | Chỉ đổi hằng lựa chọn; nhãn qua file dịch có sẵn; không hardcode màu/chuỗi |
| IX Test có bằng chứng | ✅ | Test viết trước (Vitest bảo vệ + màn, unit/contract Go); mỗi AC có task test; bằng chứng ghi trong tasks.md |

## Project Structure

### Documentation (feature này)

```text
specs/146-tenant-data-assignable-types/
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
src/cms/frontend/apps/portal/src/
├── workspaces/platform-admin/api/assignments.ts                      # ASSIGNABLE_TYPES += 5 loại, thứ tự enum
├── workspaces/platform-admin/limits.test.ts                          # ASSIGNABLE_TYPES = enum − {school_settings, tenant_settings, user, student}
└── workspaces/platform-admin/__tests__/TenantDataAssignableTypes.test.tsx   # mới: F146-AC-02…06 (MOCK backend)
src/backend/modules/identity/
├── internal/domain/platformadmin/platformadmin_test.go               # bảng Owner/Assignable/Clonable cho 5 loại (F146-AC-08)
└── tests/contract/owner_gateway_learning_assign_test.go              # mới: learning_material, activity qua facade learning (F146-AC-09)
docs/04-admin-portal/ADMIN_PORTAL.md                                  # §3.7 danh sách dữ liệu gán được; §3.8 boss không ở Thùng rác
```

**Structure Decision**: Không thêm operation, bảng, permission, menu, action hay nhãn dịch. Toàn bộ thay đổi chạy được nằm ở một hằng của portal; phần còn lại là test và tài liệu. Không sửa `specs/145-*` (F145 đang In progress); điều chỉnh về Thùng rác `boss` ghi ở spec này và ADMIN_PORTAL §3.8.

## Phase 0: Research

Không cần `research.md`. Đã kiểm mã hiện tại (main `67f10777`):

| Loại | Enum public + `internal-common` | Định tuyến identity | Facade bên sở hữu nhận | Nhãn vi/en | Danh sách để lấy mã |
|---|---|---|---|---|---|
| `learning_material` | có | `learning`, gán được, clone được | có (`DocResources` → `DocTypes`) | "Học liệu" / "Learning material" | `listCmsLearningMaterials` |
| `activity` | có | `learning`, gán được | có (`DocResources` + `TypeActivity`) | "Hoạt động học tập" | `listCmsActivities` |
| `shop_item` | có | `game`, gán được | có (`gameconfig` `Assignable: "shop_item"`, cần publish) | "Mặt hàng Shop" / "Shop item" | `listGameConfigs` (`shop-items`) |
| `event_template` | có | `game`, gán được | có (`Assignable: "event_template"`, cần publish) | "Template sự kiện" / "Event template" | `listGameConfigs` (`event-templates`) |
| `sticker_pack` | có | `chat`, gán được | có (`ResourceStickerPack`, cần publish) | "Sticker pack" | `listGameConfigs` (`sticker-packs`, module chat) |

Phát hiện thêm (không thuộc phạm vi, ghi ở Clarifications): `assignment` có trong bộ chọn nhưng module learning không đăng ký là loại gán được (`422`); module game `trashTypes` không có `boss` và contract không có `DELETE` cho mục cấu hình game.

## Phase 1: Design & Contracts

- **Data model** → [data-model.md](data-model.md)
- **Contracts** → [contracts/README.md](contracts/README.md)
- **Quickstart** (cách chạy và kiểm) → [quickstart.md](quickstart.md)

### Module và tầng

| Tầng | Thành phần | Ghi chú |
|---|---|---|
| domain | identity `platformadmin.owners`, `Assignable`, `Clonable` | Không đổi; thêm test bảng |
| application | identity `AssignToTenants`, `UnassignFromTenants`, `ListTenantAssignments` · learning `ApplyTenantAssignments` · game `GameAssignments` · chat `ChatAssignments` | Không đổi |
| infrastructure | identity `OwnerServiceGateway` (adapter facade) | Không đổi; thêm facade test bên gọi cho learning |
| presentation | portal `TenantDataPage` → `AssignPanel` (bộ chọn), `AssignedTenantsTab`, `AssignToTenantsDialog` | Chỉ đổi `ASSIGNABLE_TYPES` |

### Tích hợp và phụ thuộc

- Feature phụ thuộc: F020, F024, F030, F045, F057, F078, F082, F145 · Facade gọi (có sẵn): identity → learning/game/chat `applyTenantAssignments`, `revokeTenantAssignments`, `listResourceAssignments` · Event (có sẵn, owner F045): `tenant_data.assigned`, `tenant_data.unassigned`.

### Bảo mật, tenant, idempotency, audit

- Không đổi: permission `platform.tenant_data.assign`, route `/admin/*` chỉ gateway nội bộ, `Idempotency-Key` cho gán/gỡ, audit `tenant_data.assigned`/`unassigned` ở bên sở hữu và `authz.denied`. Portal chỉ ẩn/hiện theo action.

### Quan sát

- Không log, metric hay span mới.

## Complexity Tracking

> Không có ⚠️.

| Vi phạm | Vì sao cần | Phương án đơn giản hơn bị loại vì |
|---|---|---|
| — | — | — |
