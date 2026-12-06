# Feature Specification: F145 — Gán boss cho tenant qua API System Admin (ADR-0029)

**Feature Branch**: `145-boss-tenant-assignment` · **Created**: 2026-12-06 · **Status**: Ready · **Module**: module `identity` (định tuyến gán) + module `game` (facade gán có sẵn) + `src/cms/frontend/apps/portal` (workspace D) + seed dev của module `game` · **Mốc**: M4a · **Phụ thuộc**: F045 (API/saga gán tenant), F078 (facade `applyTenantAssignments` của module game), F103 (nội dung boss, `listBosses`/`createBossEncounter`), F057 (màn "Dữ liệu tenant" của workspace D), F110 (seed boss khối 3)
**Input**: Khi nạp stack dev, agent phát hiện boss **không gán được** qua `POST /api/v1/admin/tenant-assignments`: enum `ResourceType` (contract public của module identity và thư viện facade `internal-common`) và bảng định tuyến `platformadmin` của module identity không có `boss`, nên seed dev phải gán boss bằng use case seed của module game (`make seed-game`, ghi thẳng `infra.tenant_resource_assignments` `resource_type = boss`, không qua module identity, không có event `tenant_data.assigned`). Yêu cầu đã có: System Admin gán dữ liệu platform cho tenant (FR-CMS-015, FR-ORG-012, [ADR-0029](../../docs/adr/ADR-0029-system-admin-gan-du-lieu-cho-tenant-va-clone-du-lieu-giua-te.md)); F103 Clarifications 2026-11-24 đã chốt boss "gán tenant `resource_type = boss` (ADR-0029)"; [DATABASE_DESIGN](../../docs/07-backend/DATABASE_DESIGN.md) ghi `boss_definitions` "gán tenant qua `infra.tenant_resource_assignments` `resource_type = boss`". Phía module game đã sẵn (`gameconfig` type `bosses` có `Assignable: "boss"`, CHECK `tra_resource_type_ck` gồm `boss` từ migration F103). Đây là khoảng trống hiện thực của feature đã có, không phải phạm vi mới.

## Clarifications

### Session 2026-12-06 (speckit.clarify — [Confirmed — owner "chốt hết"]: phương án an toàn nhất)

- Q: Thêm operation gán riêng cho boss hay thêm `boss` vào enum chung? → A: Thêm `boss` vào enum `ResourceType` chung (contract public + `internal-common`) và bảng định tuyến `platformadmin` (`boss` → `game`), dùng nguyên `assignToTenants`/`unassignFromTenants`/`listTenantAssignments` của F045 và facade `applyTenantAssignments`/`revokeTenantAssignments`/`listResourceAssignments` của F078 — như F078 Clarifications đã làm cho `shop_item`, `event_template` (không thêm operation trùng, R33). [Confirmed — owner "chốt hết"]
- Q: Boss có được clone sang tenant không? → A: **Không.** Nội dung game không bao giờ thuộc tenant (F078, AGENTS R22); `boss` không vào danh sách clone (`cloneAllowlist`), `createTenantClone` với `boss` trả `422 VALIDATION_FAILED` như các loại game khác. [Confirmed — owner "chốt hết"]
- Q: Gán boss chưa publish? → A: Như mọi nội dung game (F078-AC-21): `409 CONTENT_NOT_PUBLISHED`, không ghi dòng gán. [Confirmed — owner "chốt hết"]
- Q: Gỡ gán khi đang có encounter chạy? → A: Encounter đã tạo chạy tiếp tới khi kết thúc theo version ghim (R31, F103); chỉ chặn tạo encounter **mới** (`404 NOT_FOUND`, không lộ tồn tại); encounter đã xong, phần thưởng và learning record giữ nguyên (gỡ gán là soft-delete, R21). [Confirmed — owner "chốt hết"]
- Q: Màn gán đặt ở đâu? → A: Workspace D → "Dữ liệu tenant" (F057) như quest/mini-game ([ADMIN_PORTAL §3.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#37-gán-dữ-liệu-cho-tenant-và-clone-giữa-tenant-adr-0029--chỉ-system-admin-workspace-d)): thêm "Boss" vào bộ chọn loại dữ liệu; **không** thêm menu/action mới (dùng `action.platform_admin.tenant_data.view`/`assign` có sẵn) và **không** thêm nút gán vào editor boss của workspace A. [Confirmed — owner "chốt hết"]
- Q: Seed dev gán boss thế nào sau feature này? → A: `make seed-game-content` gán `boss_assignments` qua `/api/v1/admin/tenant-assignments` bằng tài khoản System Admin như `quest_assignments` (chỉ tenant chưa được gán theo `listTenantAssignments`); `make seed-game` **bỏ** nhánh gán boss bằng use case seed. Dòng gán cũ do seed trước đây ghi được giữ nguyên (seed mới thấy qua `listTenantAssignments` và bỏ qua); không viết migration dữ liệu (chỉ dữ liệu dev). [Confirmed — owner "chốt hết"]
- Q: (lúc triển khai) F145-AC-03 ghi "boss không tồn tại → `404 NOT_FOUND`", nhưng facade `applyTenantAssignments` của module game (F078) và mọi module sở hữu (learning, competition, chat) trả `422 VALIDATION_FAILED` trên `resource_id` cho tài nguyên không tồn tại/đã xóa, contract facade không có `404`. → A: Giữ quy tắc chung của bên sở hữu: boss không tồn tại hoặc đã soft-delete → `422 VALIDATION_FAILED` (`resource_id`), không ghi gì; không đổi contract facade cho một loại tài nguyên. [Proposed — agent triển khai, chờ owner xác nhận; phương án an toàn: không đổi hành vi đã có của mọi loại game]
- Q: Thùng rác với `boss`? → A: Ngoài phạm vi F145 (không có tiêu chí). Enum dùng chung nên `listTrash`/`restoreTrashItem` với `boss` được module identity định tuyến tới module game như mọi loại game; danh sách loại ở UI Thùng rác không đổi. [Confirmed — owner "chốt hết"]

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — System Admin gán và gỡ gán boss cho tenant qua API (Priority: P1) 🎯 MVP

Boss "[DEV] Hộ Vệ Đèn Lồng" khối 3 (seed F110) đã publish ở Game Operations Console; `sa.admin` gán boss cho `th-demo-a` qua `POST /api/v1/admin/tenant-assignments` (`resource_type = boss`). Học sinh `hs.an.3a` (TH Demo A) thấy boss trong `listBosses` và vào trận được; học sinh THCS Demo B không thấy. Gỡ gán → boss biến mất khỏi TH Demo A, lịch sử trận cũ vẫn còn.

**Why this priority**: Không có đường gán thì boss chỉ đến được tenant bằng thao tác ngoài API (seed dev), không có event `tenant_data.assigned`, không audit của module identity — trái ADR-0029 và FR-CMS-015; vận hành thật không phân phối được boss.

**Independent Test**: Integration module identity + game (testcontainers): publish boss → `assignToTenants` `boss` cho tenant A với `Idempotency-Key` → `200`, một dòng `infra.tenant_resource_assignments` (`boss`), event `tenant_data.assigned` (`owner_module = game`), audit; `listBosses` của học sinh A có boss, của B không; `unassignFromTenants` → dòng soft-delete, `tenant_data.unassigned`, học sinh A không còn thấy.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F145-AC-01 | HỆ THỐNG PHẢI có giá trị `boss` trong enum `ResourceType` của contract public (`assignToTenants`, `unassignFromTenants`, `listTenantAssignments`) và của thư viện facade `internal-common`, và bảng định tuyến `platformadmin` của module identity PHẢI ánh xạ `boss` → module `game` với `Assignable(boss) = true`, `Clonable(boss) = false` | FR-CMS-015 · ADR-0029 · [DATABASE_DESIGN §2.17](../../docs/07-backend/DATABASE_DESIGN.md#217-projection-ref-và-bảng-hạ-tầng-infra-mọi-database) | — |
| F145-AC-02 | KHI System Admin gọi `assignToTenants` `{resource_type: boss, resource_id, tenant_ids[]}` với `Idempotency-Key` cho boss đã publish, module identity PHẢI gọi facade `applyTenantAssignments` của module game; module game PHẢI tạo đúng một dòng `infra.tenant_resource_assignments` active (`resource_type = boss`) cho mỗi tenant chưa được gán và ghi audit `tenant_data.assigned`; module identity PHẢI phát `tenant_data.assigned` (`owner_module = game`) cho mỗi tenant mới được gán | FR-CMS-015 · FR-ORG-012 · [MULTITENANCY §10](../../docs/06-architecture/MULTITENANCY.md#10-gán-và-clone-dữ-liệu-giữa-tenant-adr-0029) | TC-TEN-019 |
| F145-AC-03 | NẾU boss chưa có version publish (không có con trỏ hiện hành), THÌ HỆ THỐNG PHẢI trả `409 CONTENT_NOT_PUBLISHED` và không ghi dòng gán; NẾU boss không tồn tại hoặc đã soft-delete, THÌ HỆ THỐNG PHẢI trả `422 VALIDATION_FAILED` trên `resource_id` như mọi tài nguyên game (F078; Clarifications 2026-12-06 [Proposed]) và không ghi gì | FR-CMS-015 · ADR-0029 · AGENTS R31 | — |
| F145-AC-04 | TRONG KHI boss được gán active cho tenant A và không gán cho tenant B, `listBosses` của học sinh tenant A PHẢI có boss và `createBossEncounter` với boss đó PHẢI chạy theo F103; học sinh tenant B PHẢI không thấy boss trong `listBosses` và `createBossEncounter` với boss đó PHẢI trả `404 NOT_FOUND` (không lộ tồn tại) | FR-ORG-012 · FR-CHL-002 · AGENTS R8 | TC-TEN-019, TC-TEN-001 |
| F145-AC-05 | KHI System Admin gọi `unassignFromTenants` với boss, module game PHẢI soft-delete dòng gán (`deleted_at`, `deleted_by`) và module identity PHẢI phát `tenant_data.unassigned` kèm audit; sau đó boss PHẢI không còn trong `listBosses` của tenant đó và `createBossEncounter` PHẢI trả `404 NOT_FOUND`, còn encounter đã tạo PHẢI chạy tiếp theo version ghim và encounter đã xong, phần thưởng, learning record PHẢI giữ nguyên | FR-CMS-015 · AGENTS R21 · AGENTS R31 | TC-TEN-019 |
| F145-AC-06 | KHI System Admin gọi `listTenantAssignments` với `resource_type = boss` và `resource_id`, HỆ THỐNG PHẢI trả các tenant đang được gán boss đó (phân trang cursor trong SQL của module game), không gồm dòng đã gỡ | FR-CMS-015 · [ADMIN_PORTAL §3.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#37-gán-dữ-liệu-cho-tenant-và-clone-giữa-tenant-adr-0029--chỉ-system-admin-workspace-d) | TC-TEN-019 |
| F145-AC-07 | Ở NƠI System Admin gán boss với `apply_to_new_tenants = true`, module identity PHẢI lưu gán mặc định (`tenant_default_assignments`, `owner_module = game`) và PHẢI gán boss cho mỗi tenant mới khi nhận `tenant.created`, phát `tenant_data.assigned` (`via = default_for_new_tenant`) | FR-ORG-012 · ADR-0029 | — |
| F145-AC-08 | KHI gửi lại `assignToTenants`/`unassignFromTenants` với boss cùng `Idempotency-Key` và cùng payload, HỆ THỐNG PHẢI trả kết quả cũ, không thêm dòng gán hay event; NẾU cùng key khác payload, THÌ HỆ THỐNG PHẢI trả `409 IDEMPOTENCY_KEY_REUSED` | AGENTS R10 · FR-CMS-015 | — |
| F145-AC-09 | HỆ THỐNG PHẢI chỉ cho System Admin (`platform.tenant_data.assign`, gateway nội bộ, `azp = eduworld-portal`) gán/gỡ gán/xem gán boss; NẾU người gọi là role tenant (Tenant Admin, School Admin, Academic Manager) hoặc role platform khác (Content Admin, Game Designer, Safety Moderator), THÌ HỆ THỐNG PHẢI trả `403 PERMISSION_DENIED`, ghi audit `authz.denied` và không ghi gì | FR-CMS-015 · AGENTS R7 · AGENTS R20 | TC-TEN-004 |
| F145-AC-10 | NẾU System Admin gọi `createTenantClone` với `resource_type = boss`, THÌ module identity PHẢI trả `422 VALIDATION_FAILED` và không tạo job clone | AGENTS R22 · ADR-0029 | — |

---

### User Story 2 — Gán boss trên màn "Dữ liệu tenant" của workspace D (Priority: P2)

`sa.admin` vào workspace D → "Dữ liệu tenant", chọn loại "Boss", nhập mã boss, mở tab "Tenant được gán", bấm "Gán cho tenant", chọn TH Demo A, xác nhận; danh sách hiện TH Demo A. Gỡ gán có hộp xác nhận như các loại khác.

**Why this priority**: API đủ cho vận hành bằng script, nhưng System Admin làm việc hằng ngày trên portal; màn gán đã có cho quest/mini-game nên chỉ cần thêm loại.

**Independent Test**: Vitest portal: bộ chọn loại dữ liệu có "Boss" (vi/en); chọn `boss` + UUID → gọi `listTenantAssignments` với `resource_type = boss`; hộp "Gán cho tenant" gửi `assignToTenants` `boss` với `Idempotency-Key`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F145-AC-11 | KHI System Admin mở "Dữ liệu tenant" của workspace D, bộ chọn loại dữ liệu PHẢI có mục `boss` với nhãn dịch "Boss" (vi) / "Boss" (en) từ file dịch, và chọn `boss` + mã boss PHẢI hiện tab "Tenant được gán" (`listTenantAssignments`, "Tải thêm" theo cursor) cùng nút "Gán cho tenant"/"Gỡ gán" như các loại game khác | FR-CMS-015 · [ADMIN_PORTAL §3.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#37-gán-dữ-liệu-cho-tenant-và-clone-giữa-tenant-adr-0029--chỉ-system-admin-workspace-d) | — |
| F145-AC-12 | Portal PHẢI chỉ hiện nút gán/gỡ gán boss cho người có `action.platform_admin.tenant_data.assign` (ẩn với người khác) và PHẢI hiện lỗi backend (`409 CONTENT_NOT_PUBLISHED`, `403`) bằng thông báo dịch, không tự quyết định boss nào gán được (backend kiểm lại — AGENTS R1, R7) | FR-CMS-015 · AGENTS R1 · ADR-0027 | — |

---

### User Story 3 — Seed dev gán boss qua API như mọi nội dung game (Priority: P3)

Developer chạy `make seed-game` rồi `EW_SEED_PASSWORD=… make seed-game-content`: boss khối 3 của F110 được publish và gán cho `th-demo-a` qua `/api/v1/admin/tenant-assignments` bằng `sa.admin`, cùng đường với quest; chạy lại không gán thêm, không phát thêm event.

**Why this priority**: Gỡ đường tắt duy nhất ghi dòng gán ngoài module identity; seed dev đi đúng đường production nên lỗi gán lộ ra sớm.

**Independent Test**: Test của `cmd/seed-content` với stack giả (TEST DOUBLE): `boss_assignments` sinh `POST /admin/tenant-assignments` `resource_type = boss` cho tenant chưa gán, không gửi gì cho tenant đã gán; test `cmd/seed` không còn gọi gán boss.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F145-AC-13 | KHI chạy `make seed-game-content` với `boss_assignments` trong `seed/console/assignments.v1.json`, seed PHẢI gán mỗi boss cho các tenant trong file qua `assignToTenants` (`resource_type = boss`, tài khoản System Admin, `Idempotency-Key`) chỉ với tenant chưa có trong `listTenantAssignments`; chạy lại PHẢI không gửi yêu cầu gán nào và không phát thêm `tenant_data.assigned` | FR-CMS-015 · [LOCAL_DEVELOPMENT §5](../../docs/11-operations/LOCAL_DEVELOPMENT.md#5-dữ-liệu-seed) · AGENTS R17 | — |
| F145-AC-14 | `make seed-game` PHẢI không còn tạo dòng gán boss (bỏ nhánh `AssignSeedQuests` với `ItemBoss`); file seed và lệnh seed PHẢI giữ nhãn DEV SEED và mô tả gán boss đi qua API System Admin | AGENTS R17 · ADR-0029 | — |

---

### Edge Cases

- NẾU gán boss cho tenant `common`, THÌ HỆ THỐNG PHẢI xử lý như mọi tenant (học sinh tenant chung chỉ thấy nội dung platform được gán cho `common` — AC-ORG-007) (F145-AC-02, F145-AC-04).
- NẾU boss đang được gán bị gỡ xuất bản (unpublish), THÌ dòng gán PHẢI giữ nguyên và `listBosses` PHẢI không hiện boss vì không có version hiện hành (hành vi F103/F078, không đổi).
- NẾU `tenant_ids` có tenant `disabled` hoặc không tồn tại, THÌ HỆ THỐNG PHẢI xử lý như F045 cho mọi loại tài nguyên (không có quy tắc riêng cho boss).
- NẾU gửi `resource_type` dài hơn `maxLength` hoặc ngoài enum, THÌ HỆ THỐNG PHẢI trả `422 VALIDATION_FAILED` (F145-AC-01, ADR-0041).

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-CMS-015 | System Admin gán boss (dữ liệu platform) cho tenant, chỉ đọc với tenant; boss không clone | [ADMIN_PORTAL §3.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#37-gán-dữ-liệu-cho-tenant-và-clone-giữa-tenant-adr-0029--chỉ-system-admin-workspace-d) · ADR-0029 |
| FR-ORG-012 | Tenant chỉ thấy boss platform khi được gán (gán mặc định cho tenant mới) | [MULTITENANCY §10](../../docs/06-architecture/MULTITENANCY.md#10-gán-và-clone-dữ-liệu-giữa-tenant-adr-0029) |
| FR-CHL-002 | Boss battle chỉ mở với boss được gán cho tenant của học sinh (không đổi luật trận) | [CHALLENGE_BOSS_SYSTEM §6](../../docs/01-game-design/CHALLENGE_BOSS_SYSTEM.md) |

### Key Entities

- **TenantResourceAssignment** (`resource_type = boss`): boss platform được gán cho một tenant; gỡ gán là soft-delete.
- **TenantDefaultAssignment**: quy tắc "gán cho mọi tenant mới" của một boss (module identity).
- **BossDefinition**: nội dung boss platform (F103), chỉ đọc với tenant.

### Tham số

| Tham số (CONFIG_DEFAULTS) | Dùng để |
|---|---|
| — | Không có tham số mới; giới hạn trang theo `PageInfo`/`Limit` có sẵn của F045 |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Chỉ System Admin gán; route `/admin/*` chỉ gateway nội bộ; backend kiểm quyền, portal chỉ ẩn/hiện | AGENTS R7 · AGENTS R20 · ADR-0027 · ADR-0094 |
| Gán/gỡ gán idempotent (`Idempotency-Key`) và có audit | AGENTS R10 |
| Dòng gán lọc `tenant_id` + `deleted_at IS NULL`; gỡ gán là soft-delete | AGENTS R8 · AGENTS R21 · AGENTS R27 |
| Không clone nội dung game sang tenant | AGENTS R22 · ADR-0029 |
| Module identity chỉ gọi module game qua facade có `x-allowed-callers: [identity]` | AGENTS R13 · AGENTS R29 · ADR-0074 |
| Enum có giới hạn (không thêm chuỗi tự do) | AGENTS R28 · ADR-0041 |
| Seed dev gắn nhãn DEV SEED, không ghi dòng gán ngoài API | AGENTS R17 |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: 100% dòng gán boss trên stack dev sau `make seed-game` + `make seed-game-content` được tạo qua `/api/v1/admin/tenant-assignments` và có event `tenant_data.assigned` tương ứng.
- **SC-002**: 0 boss xuất hiện trong `listBosses` của tenant chưa được gán (test tenant A/B).
- **SC-003**: System Admin gán một boss cho một tenant trên portal trong ≤ 5 thao tác từ màn "Dữ liệu tenant".

## Ngoài phạm vi

- Thùng rác cho boss (UI Thùng rác không thêm loại `boss`; xem Clarifications).
- Clone boss giữa tenant (không bao giờ — R22).
- Nút gán trong editor boss của workspace A (gán ở workspace D như quest).
- Bộ chọn loại của "Dữ liệu tenant" còn thiếu các loại backend đã gán được (`learning_material`, `activity`, `shop_item`, `event_template`; `sticker_pack` gán ở workspace A) — ghi nhận khi rà F145, không thuộc phạm vi feature này.
- Luật trận boss, phần thưởng, encounter: F103 (không đổi).

## Assumptions

- [Confirmed] Module game không cần sửa logic gán: `gameconfig.ByAssignable("boss")` đã có (F103), CHECK `tra_resource_type_ck` đã gồm `boss`; F145 chỉ cần mã sinh lại từ `internal-common` nhận giá trị `boss` và test chứng minh.
- [Confirmed] Event `tenant_data.assigned`/`tenant_data.unassigned` (owner F045) không đổi schema: `resource_type` là chuỗi có `pattern`/`maxLength`, nhận `boss`.
- [Confirmed] Tài khoản demo `sa.admin` (System Admin) có `platform.tenant_data.assign` trên stack dev ([LOCAL_DEVELOPMENT §5](../../docs/11-operations/LOCAL_DEVELOPMENT.md#5-dữ-liệu-seed)).
