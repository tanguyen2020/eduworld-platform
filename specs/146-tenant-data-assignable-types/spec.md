# Feature Specification: F146 — Đủ loại dữ liệu gán được ở "Dữ liệu tenant" của workspace D (ADR-0029)

**Feature Branch**: `146-tenant-data-assignable-types` · **Created**: 2026-12-06 · **Status**: Ready · **Module**: `src/cms/frontend/apps/portal` (workspace D) — backend chỉ thêm test hồi quy, không đổi contract/hành vi · **Mốc**: M4a · **Phụ thuộc**: F045 (API/saga gán tenant), F057 (màn "Dữ liệu tenant"), F020 + F024 + F030 (facade gán của module learning: `learning_material`, `activity`), F078 (facade gán của module game: `shop_item`, `event_template`), F082 (facade gán của module chat: `sticker_pack`), F145 (cùng file `ASSIGNABLE_TYPES` và test `limits.test.ts`; đang In progress)
**Input**: Khi rà F145, agent ghi nhận bộ chọn loại dữ liệu của màn "Dữ liệu tenant" (workspace D, `ASSIGNABLE_TYPES` trong `src/cms/frontend/apps/portal/src/workspaces/platform-admin/api/assignments.ts`) thiếu những loại mà backend đã gán được: bảng định tuyến `platformadmin.owners` của module identity có `learning_material`, `activity` (→ module learning), `shop_item`, `event_template` (→ module game), `sticker_pack` (→ module chat) với `Assignable = true`; enum `ResourceType` của contract public và `internal-common` có đủ cả năm; facade `applyTenantAssignments`/`revokeTenantAssignments`/`listResourceAssignments` của ba module nhận cả năm (learning: `DocResources` gồm `learning_material`, `activity`; game: `gameconfig` `Assignable: "shop_item"`, `"event_template"`; chat: `ResourceStickerPack`); nhãn dịch `platform.resourceType.*` vi/en đã có. Hậu quả: System Admin không xem/gỡ gán được năm loại này trên portal (sticker pack chỉ có nút "Gán tenant" ở workspace A, không có danh sách tenant được gán và không gỡ gán được). Yêu cầu đã có: FR-CMS-015, FR-ORG-012, [ADMIN_PORTAL §3.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#37-gán-dữ-liệu-cho-tenant-và-clone-giữa-tenant-adr-0029--chỉ-system-admin-workspace-d). Đây là khoảng trống hiện thực của F057, không phải phạm vi mới.

## Clarifications

### Session 2026-12-06 (speckit.clarify — owner "chốt hết": phương án an toàn nhất)

- Q: Thêm những loại nào vào bộ chọn? → A: Đúng các loại mà module identity coi là gán được (`platformadmin.Assignable`) nhưng portal chưa chọn được, và có cùng hình dạng với loại đã có (tài nguyên platform định danh bằng UUID, facade bên sở hữu nhận loại đó, có nhãn dịch, gán/gỡ/xem qua đúng ba operation `assignToTenants`/`unassignFromTenants`/`listTenantAssignments`): `learning_material`, `activity`, `shop_item`, `event_template`, `sticker_pack`. Sau F146 danh sách bằng enum `ResourceType` trừ bốn loại do module identity sở hữu (`school_settings`, `tenant_settings`, `user`, `student` — không phải dữ liệu platform). [Confirmed — owner "chốt hết"] (ADR-0029, ADMIN_PORTAL §3.7, quy tắc định tuyến của F045)
- Q: `sticker_pack` đã có nút "Gán tenant" ở editor sticker pack (workspace A, F082-AC-04) — có thêm vào workspace D không? → A: Có. Workspace A chỉ mở hộp gán; xem tenant được gán và gỡ gán nằm ở workspace D (như template thi đấu, F108-AC-10: "Assigning and unassigning live in workspace D"). Nút ở workspace A giữ nguyên. [Confirmed — owner "chốt hết"] (ADMIN_PORTAL §3.7, F108)
- Q: Có thêm ô tìm bản ghi theo tên (gọi `listCmsLearningMaterials`, `listCmsActivities`, `listGameConfigs`) thay cho nhập UUID không? → A: Không. Mọi loại hiện chọn bản ghi bằng loại + UUID hoặc link sâu `?resource_type=&resource_id=` (F057); đổi cách chọn cho mọi loại là phạm vi khác (R34). Năm loại mới dùng đúng cách chọn hiện có. [Proposed]
- Q: Thứ tự mục trong bộ chọn? → A: Theo thứ tự enum `ResourceType` của contract (bộ chọn có tìm kiếm). [Proposed]
- Q: Thùng rác có thêm `boss` không (F145 Clarifications để ngoài phạm vi)? → A: **Không, ở ngoài F146.** Lý do kiểm được trong mã hiện tại: (1) module game chỉ phục vụ Thùng rác cho `challenge`, `quest`, `minigame_config`, `item`, `shop_item`, `event_template` (`gameconfig.trashTypes`), nên `listTrash` với `boss` được module identity định tuyến tới module game nhưng bị module game trả `422 VALIDATION_FAILED` ("is not a resource type of module game") — câu "định tuyến tới module game như mọi loại game" của F145 Clarifications chỉ đúng ở bước định tuyến; (2) contract public không có operation xóa (soft-delete) mục cấu hình game (`/game-admin/{config_type}/{config_id}` không có `DELETE`), nên một boss không bao giờ vào Thùng rác; (3) thêm `boss` vào Thùng rác cần sửa module game và một đường xóa mục cấu hình game mà chưa FR/spec nào định nghĩa (R34). Bộ lọc loại của Thùng rác giữ nguyên (mọi `ResourceType` trừ `boss`, test có sẵn của F145). [Confirmed — owner "chốt hết"] (AGENTS R34, F145 Clarifications)
- Q: Bộ chọn đang có `assignment` (bài giao mẫu) nhưng module learning không đăng ký `assignment` là loại gán được (`Registry.Assignable` → `422 VALIDATION_FAILED` "resource type cannot be assigned yet") dù module identity coi là gán được — gỡ khỏi bộ chọn không? → A: Ngoài F146 (chiều ngược lại: portal cho chọn loại mà bên sở hữu từ chối). Giữ nguyên hành vi hiện tại (backend từ chối, portal hiện lỗi dịch, không ghi gì); việc quyết định bài giao mẫu platform có gán được hay không thuộc một spec sau của module learning/identity. [Proposed] → Đã quyết ở [F147](../147-assignment-not-tenant-assignable/spec.md): bài giao là dữ liệu tenant, không gán được; F147 (sau F146) bỏ `assignment` khỏi bộ chọn và module identity trả `422`.

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — System Admin gán, xem và gỡ gán mọi loại dữ liệu platform trên "Dữ liệu tenant" (Priority: P1) 🎯 MVP

Content Admin publish học liệu "Ví dụ mẫu phép cộng có nhớ" (platform); Game Designer publish mặt hàng Shop "Mũ sao" và template sự kiện "Tuần lễ đọc sách". `sa.admin` vào workspace D → "Dữ liệu tenant", chọn loại "Học liệu", dán mã bản ghi, bấm "Xem": tab "Tenant được gán" hiện danh sách (trống), bấm "Gán cho tenant", chọn TH Demo A, xác nhận. Làm tương tự với "Mặt hàng Shop", "Template sự kiện", "Hoạt động học tập". Với sticker pack đã gán từ workspace A, `sa.admin` chọn loại "Sticker pack" để thấy TH Demo A trong danh sách và gỡ gán.

**Why this priority**: Không chọn được loại thì System Admin không thấy tenant nào đang dùng tài nguyên và không gỡ gán được trên portal (chỉ còn gọi API bằng script) — trái ADMIN_PORTAL §3.7 và FR-CMS-015.

**Independent Test**: Vitest portal với MOCK backend (nhãn MOCK): bộ chọn có đủ năm loại với nhãn vi/en; chọn từng loại + UUID → gọi `listTenantAssignments` đúng `resource_type`; hộp gán gửi `assignToTenants` + `Idempotency-Key`; gỡ gán gửi `unassignFromTenants` sau hộp xác nhận; test bảo vệ so `ASSIGNABLE_TYPES` với enum `ResourceType` của contract.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F146-AC-01 | Bộ chọn loại dữ liệu của tab "Gán cho tenant" PHẢI có `learning_material`, `activity`, `shop_item`, `event_template`, `sticker_pack` với nhãn từ file dịch `platform.resourceType.*` (vi "Học liệu", "Hoạt động học tập", "Mặt hàng Shop", "Template sự kiện", "Sticker pack"; en tương ứng), và tập `ASSIGNABLE_TYPES` PHẢI bằng enum `ResourceType` của `specs/openapi/eduworld-api.v1.yaml` trừ `school_settings`, `tenant_settings`, `user`, `student` (test bảo vệ, không trùng lặp, theo thứ tự enum; F147-AC-07 sau đó trừ thêm `assignment`) | FR-CMS-015 · [ADMIN_PORTAL §3.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#37-gán-dữ-liệu-cho-tenant-và-clone-giữa-tenant-adr-0029--chỉ-system-admin-workspace-d) · AGENTS R33 | — |
| F146-AC-02 | KHI System Admin chọn một trong năm loại của F146-AC-01, nhập UUID hợp lệ và bấm "Xem", portal PHẢI gọi `listTenantAssignments` với đúng `resource_type` và `resource_id`, hiện tab "Tenant được gán" (phân trang cursor "Tải thêm") cùng nút "Gán cho tenant"/"Gỡ gán" như các loại đã có | FR-CMS-015 · [ADMIN_PORTAL §3.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#37-gán-dữ-liệu-cho-tenant-và-clone-giữa-tenant-adr-0029--chỉ-system-admin-workspace-d) | TC-TEN-019 |
| F146-AC-03 | KHI mở `/platform-admin/tenant-data?resource_type=<một trong năm loại>&resource_id=<UUID>`, portal PHẢI điền sẵn loại và mã rồi hiện tab "Tenant được gán" của bản ghi đó; NẾU `resource_type` không thuộc `ASSIGNABLE_TYPES` hoặc `resource_id` không phải UUID, THÌ portal PHẢI không gọi API và không hiện tab (hành vi F057 không đổi) | FR-CMS-015 · AGENTS R1 | — |
| F146-AC-04 | KHI System Admin xác nhận "Gán cho tenant" với một trong năm loại, portal PHẢI gửi `assignToTenants` `{resource_type, resource_id, tenant_ids[]}` (hoặc "Mọi tenant hiện tại và tenant mới") kèm `Idempotency-Key` một lần cho mỗi ý định; KHI xác nhận "Gỡ gán", portal PHẢI gửi `unassignFromTenants` kèm `Idempotency-Key` sau hộp xác nhận, rồi làm mới danh sách | FR-CMS-015 · FR-ORG-012 · AGENTS R10 | TC-TEN-019 |
| F146-AC-05 | NẾU backend từ chối (`409 CONTENT_NOT_PUBLISHED` cho mặt hàng Shop/template sự kiện/sticker pack chưa publish, `422 VALIDATION_FAILED` trên `resource_id` cho bản ghi không tồn tại, không phải dữ liệu platform hoặc là công cụ nghiên cứu hiệu quả, `403 PERMISSION_DENIED`), THÌ portal PHẢI hiện thông báo dịch của lỗi đó và PHẢI không tự lọc hay tự quyết định bản ghi nào gán được (backend kiểm lại) | FR-CMS-015 · AGENTS R1 · AGENTS R7 | — |
| F146-AC-06 | Portal PHẢI chỉ hiện tab "Gán cho tenant" cho người có `action.platform_admin.tenant_data.view` và nút gán/gỡ gán cho người có `action.platform_admin.tenant_data.assign`, với cả năm loại mới (ẩn với người khác; backend vẫn kiểm quyền) | FR-CMS-015 · AGENTS R20 · ADR-0027 | TC-TEN-004 |
| F146-AC-07 | Bộ lọc loại của Thùng rác (workspace D) PHẢI giữ nguyên: mọi giá trị enum `ResourceType` trừ `boss` (Clarifications 2026-12-06); F146 PHẢI không thêm, bớt loại nào ở Thùng rác hay ở bộ chọn loại của "Clone giữa tenant" | AGENTS R34 · ADR-0028 · [ADMIN_PORTAL §3.8](../../docs/04-admin-portal/ADMIN_PORTAL.md#38-thùng-rác-adr-0028) | — |

---

### User Story 2 — Backend gán năm loại qua đúng module sở hữu (hồi quy, không đổi hành vi) (Priority: P2)

Màn portal của US1 chỉ đúng khi đường backend cho từng loại đã đúng. Story này khóa bằng test rằng module identity định tuyến năm loại tới đúng module sở hữu và facade của module đó gán/gỡ/liệt kê được — không sửa code backend.

**Why this priority**: Portal không tự quyết định (R1); nếu một loại bị định tuyến sai thì nút mới trên portal luôn lỗi. Hiện test có sẵn phủ `shop_item`, `event_template`, `sticker_pack` ở phía gọi (identity) nhưng `learning_material`, `activity` chỉ được phủ ở phía nhận (learning).

**Independent Test**: Unit `platformadmin` table-driven cho năm loại; facade test bên gọi (module identity, fake facade TEST DOUBLE) cho `learning_material`, `activity` qua `OwnerServiceGateway`; chạy lại test có sẵn của game/chat/learning.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F146-AC-08 | Bảng định tuyến `platformadmin` của module identity PHẢI trả `Owner(learning_material) = Owner(activity) = learning`, `Owner(shop_item) = Owner(event_template) = game`, `Owner(sticker_pack) = chat` và `Assignable = true` cho cả năm; `Clonable` PHẢI giữ như hiện tại (`learning_material` có, bốn loại còn lại không — AGENTS R22) | FR-CMS-015 · ADR-0029 · [DATABASE_DESIGN §2.17](../../docs/07-backend/DATABASE_DESIGN.md#217-projection-ref-và-bảng-hạ-tầng-infra-mọi-database) | — |
| F146-AC-09 | KHI System Admin gọi `assignToTenants`/`unassignFromTenants`/`listTenantAssignments` với `learning_material` hoặc `activity`, module identity PHẢI gọi facade `applyTenantAssignments`/`revokeTenantAssignments`/`listResourceAssignments` của module learning (qua `pkg/modcall`, caller `identity`, Principal gốc, `Idempotency-Key`) và module learning PHẢI ghi/soft-delete dòng gán `infra.tenant_resource_assignments` với đúng `resource_type`; module identity PHẢI phát `tenant_data.assigned`/`tenant_data.unassigned` (`owner_module = learning`) | FR-CMS-015 · FR-ORG-012 · AGENTS R29 | TC-TEN-019 |
| F146-AC-10 | KHI System Admin gán/gỡ/liệt kê `shop_item`, `event_template` (module game) hoặc `sticker_pack` (module chat), HỆ THỐNG PHẢI đi đúng facade của module sở hữu như F078/F082 (chưa publish → `409 CONTENT_NOT_PUBLISHED`, không ghi dòng gán) — test có sẵn chạy lại xanh, không sửa mã | FR-CMS-015 · AGENTS R31 | TC-TEN-019 |
| F146-AC-11 | NẾU người gọi không phải System Admin (role tenant hoặc role platform khác như Content Admin, Game Designer, Safety Moderator) gán/gỡ/xem gán một trong năm loại, THÌ HỆ THỐNG PHẢI trả `403 PERMISSION_DENIED`, ghi audit `authz.denied` và không ghi gì (quy tắc F045 áp cho mọi loại) | FR-CMS-015 · AGENTS R7 · AGENTS R20 | TC-TEN-004 |

---

### Edge Cases

- NẾU gán học liệu hoặc hoạt động platform dùng media platform, THÌ portal PHẢI không tự gán media kèm theo; System Admin gán media riêng như hiện tại ([CONTENT_MODEL §7](../../docs/02-learning/CONTENT_MODEL.md#7-media-asset-pipeline-adr-0044), ADMIN_PORTAL §3.7) (F146-AC-04).
- NẾU gán mặt hàng Shop mà vật phẩm (`item`) của nó chưa gán cho tenant, THÌ quy tắc của module game (F078) áp dụng như hiện tại; portal không thêm kiểm tra phụ thuộc (F146-AC-05).
- NẾU chọn `event_template`, THÌ chỉ template được gán; lượt chạy sự kiện (`events`) không phải `ResourceType` và không có trong bộ chọn (F146-AC-01).
- NẾU màn hình nhỏ hơn ngưỡng màn lớn của ADMIN_PORTAL §1.5, THÌ tab gán chỉ xem như mọi loại (hành vi F057 không đổi) (F146-AC-02).
- NẾU một tenant trong `tenant_ids` đã được gán, THÌ không tạo dòng trùng và không phát event (quy tắc F045/bên sở hữu, không đổi) (F146-AC-09, F146-AC-10).

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-CMS-015 | System Admin gán/gỡ gán/xem gán học liệu, hoạt động học tập, mặt hàng Shop, template sự kiện, sticker pack trên portal (không clone thêm loại nào) | [ADMIN_PORTAL §3.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#37-gán-dữ-liệu-cho-tenant-và-clone-giữa-tenant-adr-0029--chỉ-system-admin-workspace-d) · ADR-0029 |
| FR-ORG-012 | Tenant chỉ thấy năm loại dữ liệu platform này khi được gán (quy tắc bên sở hữu, không đổi) | [MULTITENANCY §10](../../docs/06-architecture/MULTITENANCY.md#10-gán-và-clone-dữ-liệu-giữa-tenant-adr-0029) |

### Key Entities

- **TenantResourceAssignment** (`resource_type` ∈ `learning_material`, `activity`, `shop_item`, `event_template`, `sticker_pack`): có sẵn ở database của module sở hữu; gỡ gán là soft-delete.
- **ResourceType**: enum có sẵn của contract (không đổi).

### Tham số

| Tham số (CONFIG_DEFAULTS) | Dùng để |
|---|---|
| — | Không có tham số mới; kích thước trang dùng `PAGE_SIZE`/`Limit` có sẵn của workspace D (F057) |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Portal chỉ hiển thị; backend quyết định loại/bản ghi nào gán được | AGENTS R1 · AGENTS R7 |
| Chỉ System Admin gán; route `/admin/*` chỉ gateway nội bộ | AGENTS R20 · ADR-0027 · ADR-0094 |
| Gán/gỡ gán idempotent (`Idempotency-Key`) và có audit | AGENTS R10 |
| Danh sách loại là một bản suy ra từ enum contract, có test chống lệch | AGENTS R33 |
| Chuỗi UI chỉ qua file dịch, không hardcode màu/cỡ chữ | AGENTS R32 · §7 AGENTS |
| Không mở rộng sang Thùng rác, clone, cách chọn bản ghi | AGENTS R34 |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: 100% loại `ResourceType` mà module identity định tuyến là gán được (`Assignable = true`) chọn được ở "Dữ liệu tenant" (19/19 sau F146; trước F146 là 14/19).
- **SC-002**: 0 lệch giữa `ASSIGNABLE_TYPES` và enum `ResourceType` (trừ bốn loại identity) — test bảo vệ đỏ ngay khi enum thêm loại mà portal chưa theo.
- **SC-003**: System Admin xem tenant được gán của một sticker pack và gỡ gán trong ≤ 5 thao tác từ màn "Dữ liệu tenant".

## Ngoài phạm vi

- `boss` trong Thùng rác (Clarifications 2026-12-06: module game không phục vụ Thùng rác cho `boss`, không có đường xóa mục cấu hình game).
- Loại `assignment` trong bộ chọn bị module learning từ chối (`422`) — quyết định ở [F147](../147-assignment-not-tenant-assignable/spec.md) (không gán được, bỏ khỏi bộ chọn sau F146).
- Ô tìm bản ghi theo tên thay cho UUID cho mọi loại; link "Gán cho tenant" từ danh sách nội dung của workspace A/B.
- Thay đổi danh sách clone (`CLONABLE_TYPES`, `cloneAllowlist`), quy tắc gán của module sở hữu, contract hoặc event.
- Nút gán trong editor mặt hàng Shop/template sự kiện ở workspace A (gán ở workspace D như quest).

## Assumptions

- [Confirmed] Enum `ResourceType` (public, `identity.v1.yaml`, `internal-common`) đã có cả năm loại; `schema.gen.d.ts` của portal đã sinh từ enum đó — không cần `make gen`.
- [Confirmed] Nhãn `platform.resourceType.{learning_material,activity,shop_item,event_template,sticker_pack}` đã có trong `src/cms/frontend/apps/portal/src/i18n/platform/{vi,en}.json` (test F057 "every resource type has a label" chạy trên `TRASH_TYPES` chứa cả năm).
- [Confirmed] Module learning không yêu cầu bản ghi đã publish khi gán (khác module game/chat); portal không thêm quy tắc này.
- [Confirmed] F145 đã gộp `boss` vào `ASSIGNABLE_TYPES` và test `limits.test.ts`; F146 sửa sau F145 để không xung đột cùng file.
