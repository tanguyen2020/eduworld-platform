# Feature Specification: F147 — Bài giao (`assignment`) không phải dữ liệu platform gán được cho tenant (ADR-0029)

**Feature Branch**: `147-assignment-not-tenant-assignable` · **Created**: 2026-12-06 · **Status**: In progress · **Module**: module `identity` (bảng định tuyến `platformadmin`) + `src/cms/frontend/apps/portal` (workspace D) — module `learning` chỉ thêm test khóa hành vi · **Mốc**: M4a · **Phụ thuộc**: F041 (bài giao của nhà trường `lms.assignments`), F045 (API/saga gán tenant, bảng định tuyến `platformadmin`), F057 (màn "Dữ liệu tenant"), F146 (cùng hằng `ASSIGNABLE_TYPES` và test chống lệch `limits.test.ts`; Ready)
**Input**: Khi viết F146, agent ghi nhận loại `assignment` (bài giao) có trong bộ chọn loại của màn "Dữ liệu tenant" (workspace D, `ASSIGNABLE_TYPES` trong `src/cms/frontend/apps/portal/src/workspaces/platform-admin/api/assignments.ts`) và được module identity coi là gán được (`platformadmin.Assignable` trả `true` cho mọi loại không thuộc identity, `src/backend/modules/identity/internal/domain/platformadmin/routing.go`), nhưng module learning không đăng ký `assignment` trong `Registry.Assignable` nên mọi lần gán trả `422 VALIDATION_FAILED` ("resource type cannot be assigned yet"). System Admin thấy một lựa chọn không bao giờ dùng được. Spec này quyết định bài giao có phải dữ liệu platform gán được cho tenant hay không và đồng bộ ba nơi (module identity, portal, module learning) theo quyết định đó. Yêu cầu gốc: FR-CMS-015, FR-ORG-012 (gán dữ liệu platform, ADR-0029), FR-LMS-002 (bài giao do nhà trường tạo).

## Clarifications

### Session 2026-12-06 (owner "chốt hết": phương án an toàn nhất có tài liệu)

- Q: Bài giao platform (bài giao/bài giao mẫu do tenant platform sở hữu) có được gán cho tenant không? → A: **Không.** Bài giao là dữ liệu tenant của nhà trường, không bao giờ là dữ liệu platform, nên không có gì để gán. Bằng chứng: (1) ADR-0029 mục 1 — chỉ "dữ liệu dùng chung do System Admin tạo có `tenant_id = NULL`, `owner_scope = platform`" mới gán được; (2) bảng `lms.assignments` là bảng loại T, `tenant_id uuid NOT NULL` ([DATABASE_DESIGN §2.14](../../docs/07-backend/DATABASE_DESIGN.md#214-lms-t--db-eduworld_learning) "`lms` (T)", [data-model F041](../041-school-assignments/data-model.md) "`tenant_id` … NOT NULL, RLS", migration `20261216000001_f041_assignments.sql`), nên không tồn tại dòng bài giao platform nào; (3) [SCHOOL_LMS §4.1](../../docs/04-admin-portal/SCHOOL_LMS.md#41-tạo-và-giao-bài) — "Người tạo: **School Admin** (trường mình) hoặc **Academic Manager** … System Admin thao tác thay trên **tenant đích**" và FR-LMS-002 (`school_admin`/`academic_manager` giao bài cho khối/học sinh của một trường, ADR-0095 mục 3); (4) danh sách dữ liệu gán được của [ADMIN_PORTAL §3.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#37-gán-dữ-liệu-cho-tenant-và-clone-giữa-tenant-adr-0029--chỉ-system-admin-workspace-d) (curriculum, lesson, question/question set, blueprint, activity, media, template thử thách/giải, quest/mini-game, boss, item sự kiện) và danh sách tài nguyên gán được của module learning ở [DATABASE_DESIGN §2.17](../../docs/07-backend/DATABASE_DESIGN.md#217-projection-ref-và-bảng-hạ-tầng-infra-mọi-database) đều **không** có bài giao; "giao bài mẫu" chỉ xuất hiện ở bước **Clone** của ADMIN_PORTAL §3.7 (tenant → tenant). [Confirmed — owner "chốt hết"] (ADR-0029, DATABASE_DESIGN §2.14, §2.17, SCHOOL_LMS §4.1, ADMIN_PORTAL §3.7)
- Q: Bỏ `assignment` khỏi enum `ResourceType` không? → A: **Không.** Enum dùng chung cho Thùng rác (`listTrash`/`restoreTrashItem`, portal `TRASH_TYPES`, `TENANT_TRASH_TYPES` của workspace B), clone (`cloneAllowlist`, portal `CLONABLE_TYPES`, "giao bài mẫu" của ADMIN_PORTAL §3.7) và CHECK `tra_resource_type_ck` của learning; bỏ giá trị là breaking change của contract public/internal mà không có lý do mạnh. Chỉ thu hẹp **ý nghĩa "gán được"**: enum, định tuyến `Owner(assignment) = learning`, `Clonable(assignment)` giữ nguyên. [Confirmed — owner "chốt hết"] (AGENTS R12, ADR-0029 mục 2, ADMIN_PORTAL §3.7–§3.8)
- Q: Chặn ở đâu? → A: Ở **module identity** (điểm vào duy nhất của `/admin/tenant-assignments`, bảng định tuyến là một nguồn sự thật — constitution VII): `platformadmin.Assignable("assignment") = false`, nên `assignToTenants`/`unassignFromTenants`/`listTenantAssignments` trả `422 VALIDATION_FAILED` trên `resource_type` **trước** khi gọi facade và trước mọi ghi (kể cả quy tắc `apply_to_new_tenants` — hiện quy tắc này được ghi mà không qua module learning khi `tenant_ids` rỗng). Module learning giữ lớp bảo vệ thứ hai (`Registry.Assignable` không có `assignment`, có test khóa). Portal bỏ `assignment` khỏi bộ chọn (R1: chỉ hiển thị lựa chọn backend nhận). Mã lỗi quan sát được không đổi (`422 VALIDATION_FAILED`, trường `resource_type`) nên không đổi contract. [Confirmed — owner "chốt hết"] (AGENTS R1, R7, R33, constitution VII)
- Q: Quy tắc gán mặc định (`platform.tenant_default_assignments`) có `resource_type = assignment` còn sót (ghi trước F147 qua `apply_to_new_tenants` với `tenant_ids` rỗng) xử lý thế nào? → A: Consumer `tenant.created` bỏ qua quy tắc đó (như mọi quy tắc bên sở hữu từ chối `4xx` — hành vi có sẵn của F045) và vẫn áp các quy tắc khác; không viết migration dữ liệu trong F147 (R12, R21). Quickstart đếm số quy tắc như vậy trên stack; NẾU > 0 thì ghi bằng chứng và mở câu hỏi cho owner (soft-delete bằng `unassignFromTenants … remove_default` không còn dùng được cho loại này). [Proposed]
- Q: Clone `assignment` ("giao bài mẫu") và Thùng rác `assignment` hiện module learning chưa phục vụ (`Registry.Get` không có `assignment`) — làm trong F147 không? → A: **Không** (R34). F147 chỉ quyết định "gán"; clone và Thùng rác của bài giao giữ nguyên hành vi hiện tại và để spec sau (ghi ở "Ngoài phạm vi"). [Proposed]
- Q: F146 (Ready) khóa `ASSIGNABLE_TYPES` = enum trừ bốn loại identity — có xung đột không? → A: F147 làm **sau** F146 (chờ F146 Done) và đổi tập của test chống lệch thành enum trừ bốn loại identity **và** `assignment` (F147-AC-07); F146-AC-01 được ghi chú trỏ tới F147-AC-07. [Confirmed — owner "chốt hết"] (AGENTS R33)

### Session 2026-12-06 (triển khai — sai khác phát hiện khi đọc mã, xử lý theo phương án an toàn nhất)

- Q: F147-AC-05 bản đầu yêu cầu module learning trả `422` cho cả `revokeTenantAssignments` và `listResourceAssignments` với `assignment` "như hiện có", nhưng mã hiện tại chỉ `applyTenantAssignments` trả `422` (`Registry.Assignable` không có `assignment`); `revoke`/`list` nhận `assignment` (loại của Thùng rác/clone trong `contentmodel.ParseResourceType`) và trả danh sách rỗng vì không có dòng gán nào. → A: **Không sửa mã module learning** (plan "không đổi mã learning", R34): F147-AC-05 khóa đúng hành vi hiện có — `apply` trả `422` trên `resource_type`, cả ba facade không ghi và không trả dòng `assignment` nào; module identity (điểm vào duy nhất) đã chặn cả ba thao tác trước khi gọi learning (F147-AC-02, F147-AC-03). Câu edge case về `listTenantAssignments` sửa theo hành vi thật (trước F147 là `200` rỗng). [Proposed]
- Q: Contract: `listTenantAssignments` chưa khai báo response `422` (chỉ `200`/`403`/`503`) dù module identity đã trả `422` cho loại không gán được (vd. `user`) từ F045 và F147 dựa vào hành vi này. → A: Khai báo thêm `422 ValidationFailed` cho `listTenantAssignments` (ghi đúng hành vi có sẵn; `specs-breaking` 0 breaking); `assignToTenants`/`unassignFromTenants` đã khai báo. [Proposed]
- Q: Clarification đầu nói danh sách gán của ADMIN_PORTAL §3.7 không có bài giao, nhưng sau F146 bảng bước "Chọn dữ liệu platform" có "bài giao mẫu". → A: F147 bỏ "bài giao mẫu" khỏi danh sách gán của §3.7 và thêm câu "bài giao không gán được, dùng Clone". [Confirmed — cùng quyết định của owner]

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — Backend từ chối gán bài giao trước khi ghi gì (Priority: P1) 🎯 MVP

`sa.admin` (hoặc một script vận hành) gọi `POST /api/v1/admin/tenant-assignments` với `resource_type = assignment` và mã một bài giao của TH Demo A, có hoặc không có "Mọi tenant hiện tại và tenant mới". Module identity trả ngay `422 VALIDATION_FAILED` trên `resource_type` ("không phải loại dữ liệu platform gán được"); không có quy tắc gán mặc định nào được lưu, không dòng gán, không event, không gọi module learning. Khi một tenant mới được tạo, các quy tắc gán mặc định khác vẫn được áp.

**Why this priority**: Đây là nơi quyết định có hiệu lực (R7: backend quyết định, portal chỉ hiển thị). Hiện `apply_to_new_tenants` với `tenant_ids` rỗng lưu được một quy tắc mặc định cho `assignment` mà không qua module learning — một quy tắc không bao giờ áp được.

**Independent Test**: Unit `platformadmin` (bảng `Assignable` cho toàn enum); unit/integration identity `AssignToTenants`/`UnassignFromTenants`/`ListTenantAssignments` với `assignment` → `422`, fake facade learning (TEST DOUBLE) không bị gọi, không dòng `tenant_default_assignments`, không outbox; integration learning `applyTenantAssignments` với `assignment` → `422`; integration consumer `tenant.created` với một quy tắc `assignment` cũ.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F147-AC-01 | Bảng định tuyến `platformadmin` của module identity PHẢI trả `Assignable(assignment) = false` trong khi giữ `Owner(assignment) = learning` và `Clonable(assignment) = true`; với mọi giá trị khác của enum `ResourceType` (`specs/openapi/eduworld-api.v1.yaml`), `Assignable` PHẢI đúng khi và chỉ khi giá trị không thuộc `school_settings`, `tenant_settings`, `user`, `student`, `assignment` (test bảng đọc enum từ contract) | FR-CMS-015 · ADR-0029 · [DATABASE_DESIGN §2.17](../../docs/07-backend/DATABASE_DESIGN.md#217-projection-ref-và-bảng-hạ-tầng-infra-mọi-database) | — |
| F147-AC-02 | KHI System Admin gọi `assignToTenants` với `resource_type = assignment` (với `tenant_ids`, `apply_to_all_tenants` hoặc `apply_to_new_tenants`), HỆ THỐNG PHẢI trả `422 VALIDATION_FAILED` có lỗi trường `resource_type`, PHẢI không gọi facade `applyTenantAssignments` của module learning, và PHẢI không ghi `platform.tenant_default_assignments`, dòng gán, outbox `tenant_data.assigned` hay audit `tenant_data.default_assignment_added` | FR-CMS-015 · FR-ORG-012 · AGENTS R7 · AGENTS R10 | TC-TEN-019 |
| F147-AC-03 | KHI System Admin gọi `unassignFromTenants` hoặc `listTenantAssignments` với `resource_type = assignment`, HỆ THỐNG PHẢI trả `422 VALIDATION_FAILED` trên `resource_type` và PHẢI không gọi facade `revokeTenantAssignments`/`listResourceAssignments` của module learning, không phát `tenant_data.unassigned` | FR-CMS-015 · AGENTS R7 | TC-TEN-019 |
| F147-AC-04 | NẾU người gọi không phải System Admin (role tenant như `school_admin`, hoặc role platform khác như Content Admin, Game Designer) gọi `assignToTenants`/`unassignFromTenants`/`listTenantAssignments` với `resource_type = assignment`, THÌ HỆ THỐNG PHẢI trả `403 PERMISSION_DENIED`, ghi audit `authz.denied` và không ghi gì (kiểm quyền trước kiểm loại — không lộ loại nào gán được) | FR-CMS-015 · AGENTS R7 · AGENTS R20 | TC-TEN-004 |
| F147-AC-05 | KHI module identity (caller hợp lệ) gọi facade `applyTenantAssignments` của module learning với `resource_type = assignment`, module learning PHẢI tiếp tục trả `422 VALIDATION_FAILED` trên `resource_type`; và với cả ba facade `applyTenantAssignments`, `revokeTenantAssignments`, `listResourceAssignments`, module learning PHẢI không ghi và không trả dòng `infra.tenant_resource_assignments` nào có `resource_type = assignment` (lớp bảo vệ thứ hai, test khóa hành vi hiện có — xem Clarifications phiên triển khai) | FR-CMS-015 · AGENTS R29 · ADR-0029 | TC-TEN-019 |
| F147-AC-06 | NẾU `platform.tenant_default_assignments` còn quy tắc sống có `resource_type = assignment` (dữ liệu ghi trước F147), THÌ KHI xử lý `tenant.created`, consumer gán mặc định PHẢI không tạo dòng gán nào cho quy tắc đó, PHẢI ghi log WARN không có PII (chỉ `resource_type` và mã lỗi), PHẢI vẫn áp mọi quy tắc khác cho tenant mới, và PHẢI không đưa event vào dead letter | FR-ORG-012 · AGENTS R14 · AGENTS R18 | TC-TEN-019 |

---

### User Story 2 — Portal không còn cho chọn "Bài giao" ở "Dữ liệu tenant" (Priority: P2)

`sa.admin` mở workspace D → "Dữ liệu tenant", mở bộ chọn loại: không còn mục "Bài giao" (chỉ còn các loại backend nhận). Link sâu cũ `/platform-admin/tenant-data?resource_type=assignment&resource_id=<uuid>` mở trang trống như mọi loại không gán được. Thùng rác và Clone giữa tenant vẫn có "Bài giao" như trước.

**Why this priority**: Gỡ lựa chọn luôn lỗi khỏi giao diện (R1: portal chỉ hiển thị điều backend cho phép); phụ thuộc quyết định của US1.

**Independent Test**: Vitest portal (MOCK backend, nhãn MOCK): test chống lệch `ASSIGNABLE_TYPES`; màn "Dữ liệu tenant" với link sâu `assignment` không gọi API; `TRASH_TYPES`, `TENANT_TRASH_TYPES`, `CLONABLE_TYPES` vẫn có `assignment`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F147-AC-07 | Bộ chọn loại dữ liệu của tab "Gán cho tenant" (workspace D) PHẢI không có `assignment`, và tập `ASSIGNABLE_TYPES` PHẢI bằng enum `ResourceType` của `specs/openapi/eduworld-api.v1.yaml` trừ `school_settings`, `tenant_settings`, `user`, `student`, `assignment` (theo thứ tự enum, không trùng — thay tập của F146-AC-01; test chống lệch) | FR-CMS-015 · [ADMIN_PORTAL §3.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#37-gán-dữ-liệu-cho-tenant-và-clone-giữa-tenant-adr-0029--chỉ-system-admin-workspace-d) · AGENTS R1 · AGENTS R33 | — |
| F147-AC-08 | KHI mở `/platform-admin/tenant-data?resource_type=assignment&resource_id=<UUID>`, portal PHẢI không điền sẵn loại, PHẢI không gọi `listTenantAssignments` và PHẢI không hiện tab "Tenant được gán" (hành vi F057 cho loại không gán được) | FR-CMS-015 · AGENTS R1 | — |
| F147-AC-09 | Portal PHẢI giữ `assignment` trong bộ lọc loại của Thùng rác workspace D (`TRASH_TYPES`) và workspace B (`TENANT_TRASH_TYPES`) và trong bộ chọn loại của "Clone giữa tenant" (`CLONABLE_TYPES`); enum `ResourceType` (public, `identity.v1.yaml`, `internal-common`) PHẢI giữ nguyên tập giá trị (kiểm bằng `make specs-breaking` không báo breaking) | AGENTS R34 · ADR-0028 · ADR-0029 · [ADMIN_PORTAL §3.8](../../docs/04-admin-portal/ADMIN_PORTAL.md#38-thùng-rác-adr-0028) | — |

---

### Edge Cases

- NẾU System Admin gửi `assignToTenants` với `resource_type = assignment` và một `resource_id` không tồn tại, THÌ vẫn là `422` trên `resource_type` (kiểm loại trước kiểm bản ghi), không gọi module learning (F147-AC-02).
- NẾU yêu cầu `assignment` bị từ chối được gửi lại (cùng hoặc khác `Idempotency-Key`), THÌ lần nào cũng `422` và không ghi gì (F147-AC-02).
- NẾU một script cũ gọi `listTenantAssignments?resource_type=assignment`, THÌ nhận `422 VALIDATION_FAILED` trên `resource_type` do module identity trả (trước F147: `200` danh sách rỗng do module learning trả — không có dòng gán `assignment` nào); `unassignFromTenants` với `assignment` cũng đổi từ `204` (không gỡ gì) sang `422` (F147-AC-03).
- NẾU người dùng có link sâu đã lưu tới bài giao ở "Dữ liệu tenant", THÌ trang mở ở trạng thái chọn loại trống, không báo lỗi mạng (F147-AC-08).
- NẾU System Admin muốn nhiều tenant dùng cùng một bài giao, THÌ dùng "Clone giữa tenant" (giao bài mẫu, ADMIN_PORTAL §3.7) hoặc giao lại từ nội dung platform đã gán — không gán bài giao (F147-AC-09).
- NẾU dashboard/báo cáo đọc `lms.assignments` hoặc `infra.tenant_resource_assignments`, THÌ không đổi: không có dòng gán `assignment` nào được tạo trước hay sau F147 (F147-AC-05).

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-CMS-015 | Thu hẹp "gán dữ liệu platform cho tenant" về đúng dữ liệu platform: `assignment` bị từ chối ở module identity, không còn trong bộ chọn của portal; clone/Thùng rác không đổi | [ADMIN_PORTAL §3.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#37-gán-dữ-liệu-cho-tenant-và-clone-giữa-tenant-adr-0029--chỉ-system-admin-workspace-d) · ADR-0029 |
| FR-ORG-012 | Chỉ dữ liệu `tenant_id = NULL` (`owner_scope = platform`) mới gán được; bài giao luôn là dữ liệu tenant | [MULTITENANCY §10](../../docs/06-architecture/MULTITENANCY.md#10-gán-và-clone-dữ-liệu-giữa-tenant-adr-0029) |
| FR-LMS-002 | Bài giao do `school_admin`/`academic_manager` tạo trong một trường (System Admin thao tác thay trên tenant đích) — căn cứ quyết định, không đổi hành vi | [SCHOOL_LMS §4.1](../../docs/04-admin-portal/SCHOOL_LMS.md#41-tạo-và-giao-bài) |

### Key Entities

- **ResourceType** (enum contract, có sẵn): không đổi giá trị; `assignment` = bài giao của nhà trường (`lms.assignments`, loại T), dùng cho Thùng rác và clone, không cho gán.
- **TenantDefaultAssignment** (`platform.tenant_default_assignments`, có sẵn): không nhận quy tắc mới có `resource_type = assignment`.
- **TenantResourceAssignment** (`infra.tenant_resource_assignments` của `eduworld_learning`, có sẵn): không bao giờ có dòng `assignment`; CHECK `tra_resource_type_ck` giữ nguyên (không thu hẹp trong F147).

### Tham số

| Tham số (CONFIG_DEFAULTS) | Dùng để |
|---|---|
| — | Không có tham số mới |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Quyết định "gán được" nằm ở một bảng định tuyến của module identity; portal và test chống lệch suy ra từ đó | AGENTS R33 · constitution VII |
| Backend từ chối trước mọi ghi và mọi lời gọi facade; kiểm quyền trước kiểm loại | AGENTS R7 · AGENTS R20 |
| Không đổi contract (enum, mã lỗi); mô tả `ResourceType` cập nhật là thay đổi không breaking | AGENTS R12 · `make specs-breaking` |
| Không migration dữ liệu, không xóa quy tắc cũ | AGENTS R12 · AGENTS R21 |
| Log không có PII | AGENTS R14 |
| Không mở rộng sang clone/Thùng rác bài giao | AGENTS R34 |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: 0 loại trong bộ chọn "Gán cho tenant" mà backend luôn từ chối (trước F147: 1 — `assignment`).
- **SC-002**: 0 lời gọi facade module learning và 0 dòng ghi (dòng gán, quy tắc mặc định, outbox) cho mọi yêu cầu gán/gỡ/xem gán `assignment`.
- **SC-003**: 0 lệch giữa `platformadmin.Assignable`, `ASSIGNABLE_TYPES` và enum `ResourceType` — test chống lệch ở cả Go và Vitest đỏ ngay khi một nơi đổi mà nơi kia chưa theo.

## Ngoài phạm vi

- Clone bài giao ("giao bài mẫu" của ADMIN_PORTAL §3.7): module learning chưa đăng ký `assignment` trong `Registry.Get`; quyết định và hiện thực (kể cả loại bỏ danh sách học sinh đích — R22) thuộc spec sau.
- Thùng rác bài giao (`listTrash`/`restoreTrashItem` với `assignment` ở module learning).
- Thu hẹp CHECK `tra_resource_type_ck` của `eduworld_learning` (migration contract, chỉ khi cần — R12).
- Bỏ `assignment` khỏi enum `ResourceType` hay khỏi `TRASH_TYPES`/`TENANT_TRASH_TYPES`/`CLONABLE_TYPES`.
- Soft-delete quy tắc gán mặc định `assignment` còn sót (nếu quickstart tìm thấy — mở câu hỏi cho owner).

## Assumptions

- [Confirmed] Không có dòng `lms.assignments` với `tenant_id` NULL (cột `NOT NULL` từ migration F041) và không có dòng `infra.tenant_resource_assignments` `resource_type = assignment` (module learning chưa bao giờ nhận loại này).
- [Confirmed] Không seed, test hay script nào gán `assignment` qua `/admin/tenant-assignments` (rà `src/backend/**/seed*`, `devseed`, `tests/integration`, `src/cms/frontend/apps/portal/src/test/platform-backend.ts` ngày 2026-12-06).
- [Confirmed] Kiểm quyền (`systemAdmin`/`platformRead`) đứng trước kiểm `Assignable` trong ba use case của module identity (`AssignToTenants`, `UnassignFromTenants`, `ListTenantAssignments`).
- [Proposed] Quy tắc gán mặc định `assignment` còn sót xử lý như Clarifications (bỏ qua, mở câu hỏi nếu có).
- [Confirmed] F146 Done trước F147 (cùng file `assignments.ts`, `limits.test.ts`).
