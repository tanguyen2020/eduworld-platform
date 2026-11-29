# Feature Specification: F141 — Ẩn/hiện mục "Nhà trường giao" trong game theo tenant; tenant `common` không hiện như một "Trường"

**Feature Branch**: `141-school-tasks-toggle` · **Created**: 2026-11-29 · **Status**: Ready · **Module**: module `identity` (+ `src/cms/frontend/apps/portal`, `src/game/`) · **Mốc**: M5 · **Phụ thuộc**: F015 (feature flag + bootstrap), F055 (bài giao trên portal), F057 (Cấu hình hệ thống), F062/F064 (tab "Nhà trường giao", thông báo bài giao), F096 ("Việc tiếp theo", hướng dẫn lần đầu), F112 (tab chat), F135 (tenant `common` có học sinh tự đăng ký)
**Input**: Owner (2026-11-29): chưa có trường nào tích hợp qua SIS, nên mục "Nhà trường giao" trong game phải **ẩn** từ bây giờ, có cấu hình bật lại theo từng tenant khi trường tích hợp; mặc định **tắt** ở mọi tenant (cả hai trường demo và tenant `common`). Tenant `common` không bao giờ được trình bày như một "Trường": không có chữ "Trường"/"Cả trường"/"Nhà trường" với học sinh tenant chung, không hiện trường ảo "EduWorld chung" như tên trường. FR nguồn: FR-LMS-014, FR-ORG-019 (mới), FR-LMS-006, FR-ORG-007. Quy tắc sở hữu: [SCHOOL_LMS §4.6](../../docs/04-admin-portal/SCHOOL_LMS.md#46-hiện-bài-giao-trong-game-theo-tenant-f141), [MULTITENANCY §8.3](../../docs/06-architecture/MULTITENANCY.md#83-tenant-chung).

## Clarifications

### Session 2026-11-29 (quyết định owner — [Confirmed — owner 2026-11-29])

- Q: Có hiện "Nhà trường giao" trong game lúc này? → A: Không. Chưa có trường nào tích hợp SIS nên mục này **ẩn**; có cấu hình bật lại **theo từng tenant** khi trường tích hợp. [Confirmed — owner 2026-11-29]
- Q: Giá trị mặc định? → A: **Tắt** ở mọi tenant, gồm hai trường demo (`th-demo-a`, `thcs-demo-b`) và tenant `common`. [Confirmed — owner 2026-11-29]
- Q: Tenant `common` hiển thị thế nào? → A: Không bao giờ như một "Trường": không có chữ "Trường"/"Cả trường"/"Nhà trường" với học sinh tenant chung (vd. tab chat "Cả trường" đổi thành nhãn trung tính), trường ảo "EduWorld chung" không bao giờ hiện như tên trường. [Confirmed — owner 2026-11-29]

### Session 2026-11-29 (speckit.clarify — [Confirmed — owner "chốt hết"]: phương án an toàn nhất)

- Q: Ai bật/tắt? → A: Chỉ **System Admin** (`platform.feature_flag.write`), qua mặc định platform + **ghi đè theo tenant**; có lý do bắt buộc, `If-Match`, audit `feature_flag.updated`. Role tenant (Tenant Admin, School Admin…) không bật được cho chính mình. [Confirmed — owner "chốt hết"]
- Q: Lưu ở đâu? → A: Dùng lại **feature flag** của module identity (`platform.feature_flags`, `flag_kind = feature`, F015/ADR-0090) — cùng nơi với `social.friends_enabled`; khóa **`learning.school_assignments_in_game`**. Migration identity tạo sẵn dòng với `default_enabled = false`, không ghi đè tenant nào (vì quy ước "không có dòng = bật" của `listFeatureFlags`). Không thêm bảng, không thêm permission, không thêm endpoint ghi mới. [Confirmed — owner "chốt hết"]
- Q: Màn bật/tắt ở đâu? → A: Thẻ **"Nhà trường giao trong game"** trong Workspace D → **Cấu hình hệ thống** (cùng màn với "Học sinh tự đăng ký trong game"): hiện mặc định platform, chọn tenant (dropdown tìm kiếm tải đủ mọi trang), trạng thái của tenant đó (Bật / Tắt / Theo mặc định platform), lý do bắt buộc, hộp xác nhận; gọi `listFeatureFlags`/`putFeatureFlag` sẵn có. Flag cũng hiện ở tab "Feature flag game" của màn Bật/tắt menu & action (F059) như mọi flag `feature`. [Confirmed — owner "chốt hết"]
- Q: Game nhận cờ thế nào? → A: Trong bootstrap đăng nhập như `social.friends_enabled`: `PlayerBootstrap.feature_flags["learning.school_assignments_in_game"]`, **luôn có** trong mọi bootstrap (`gameLogin`, `selectGameLoginTenant`, `refreshGameToken` `mode = resume`, `createAuthSession`); giá trị = ghi đè của tenant, nếu không thì mặc định platform, không có dòng → `false`. Server quyết định; client vắng khóa (server cũ) → coi là `false`. [Confirmed — owner "chốt hết"]
- Q: Tắt thì game ẩn gì? → A: Nút HUD "Nhà trường giao" (HUD dồn lại gọn, không chừa ô trống), toast "Em có N bài nhà trường giao chưa làm", thông báo `assignment_new`/`assignment_results_released` (toast và hộp thông báo), gợi ý "Việc tiếp theo: Làm bài nhà trường giao", tab "Nhà trường giao" của Nhật ký nhiệm vụ (mở mặc định tab "Đang làm"), bảng "Bảng Nhà trường giao" ở Quảng trường Tia Sáng, bước hướng dẫn lần đầu "Bài nhà trường giao ở đây"; client không gọi `listMyAssignments`. [Confirmed — owner "chốt hết"]
- Q: Backend LMS khi tắt? → A: **Chạy bình thường**: nhà trường vẫn tạo/công bố bài, attempt, kết quả, thông báo vẫn được tạo và lưu; flag chỉ quyết định game có hiện hay không, không xóa hay ẩn dữ liệu. Bật lên → học sinh thấy ngay các bài đã giao ở lần nhận bootstrap kế tiếp (đăng nhập, mở lại ứng dụng). [Confirmed — owner "chốt hết"]
- Q: Nhà trường biết bài chưa hiện trong game thế nào? → A: Trình tạo bài giao và trang chi tiết bài giao của portal hiện thông báo **"Học sinh chưa thấy bài trong game vì tính năng đang tắt"** khi cờ tắt cho tenant đang làm việc; không chặn thao tác. Portal đọc giá trị hiệu lực từ `getMyPermissions.feature_flags` (trường mới, additive). [Confirmed — owner "chốt hết"]
- Q: Nhãn tab chat thế giới của tenant `common`? → A: **"Cộng đồng"** (vi) / **"Community"** (en), khóa dịch `ui.chat.hub.tab.community`; tenant khác giữ "Cả trường"/"Whole school" (`ui.chat.hub.tab.world`). [Confirmed — owner "chốt hết"]
- Q: Các chữ "trường" khác với học sinh tenant `common`? → A: Mọi chuỗi hiện sau đăng nhập có "Trường"/"Cả trường"/"Nhà trường" phải có biến thể trung tính cho `is_common_tenant = true` hoặc bị ẩn (vd. "Club của trường" → "Club cộng đồng", "Mục tiêu cả trường" → "Mục tiêu cộng đồng", câu nhắc "báo nhà trường" → "báo người lớn hoặc đội hỗ trợ EduWorld"); trường ảo (`school.is_virtual = true`) không bao giờ hiện tên. Chuỗi trước đăng nhập (S01, chọn tenant) chưa biết tenant nên giữ nguyên. Danh sách khóa do client Godot kiểm bằng test quét file dịch (F141-AC-20). [Confirmed — owner "chốt hết"]
- Q: "Phòng thi" (`board.exam_sessions`, khu thi) có ẩn theo cờ? → A: Không — owner chỉ nêu "Nhà trường giao"; phòng thi giữ nguyên hành vi (rỗng khi không có ca thi). Ghi ở Ngoài phạm vi. [Confirmed — owner "chốt hết"]

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — Game ẩn "Nhà trường giao" khi tính năng tắt cho tenant (Priority: P1) 🎯 MVP

An (lớp 3, TH Demo A) và Lan (tự đăng ký, tenant `common`) vào Quảng trường Tia Sáng: không thấy nút "Nhà trường giao", không có toast "bài nhà trường giao", thẻ "Việc tiếp theo" mời mở Bản đồ; Nhật ký nhiệm vụ mở tab "Đang làm". HUD gọn, không có ô trống.

**Why this priority**: Yêu cầu chính của owner — không trường nào tích hợp SIS nên mục này rỗng/vô nghĩa, dễ làm trẻ bối rối (FR-LMS-014, FR-LMS-006).

**Independent Test**: Đăng nhập `hs.an.3a` sau migration → bootstrap có `feature_flags["learning.school_assignments_in_game"] = false`; client Godot với bootstrap đó không có nút/tab/toast/bảng "Nhà trường giao" và không gọi `listMyAssignments`; bootstrap `true` → hiện như F062/F064.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F141-AC-01 | Module identity PHẢI trả khóa `learning.school_assignments_in_game` trong `PlayerBootstrap.feature_flags` ở mọi bootstrap (`gameLogin`, `selectGameLoginTenant`, `refreshGameToken` `mode = resume`, `createAuthSession`), với giá trị = ghi đè của tenant của phiên nếu có, nếu không thì mặc định platform, và `false` khi không có dòng flag | FR-LMS-014 · [SCHOOL_LMS §4.6](../../docs/04-admin-portal/SCHOOL_LMS.md#46-hiện-bài-giao-trong-game-theo-tenant-f141) | TC-LMS-002 |
| F141-AC-02 | Sau migration của feature này, HỆ THỐNG PHẢI có dòng flag `learning.school_assignments_in_game` (`flag_kind = feature`, `default_enabled = false`, không ghi đè tenant nào), nên bootstrap của mọi tenant — `th-demo-a`, `thcs-demo-b`, `common` và tenant tạo sau — PHẢI có giá trị `false` tới khi System Admin bật | FR-LMS-014 · `learning.school_assignments_in_game` (CONFIG_DEFAULTS) | TC-LMS-002 |
| F141-AC-03 | TRONG KHI cờ `false` (hoặc vắng trong bootstrap), game client PHẢI ẩn nút HUD "Nhà trường giao" và PHẢI dồn các nút còn lại của hàng HUD (không chừa ô trống, vùng chạm và sàn chữ của khối giữ nguyên) | FR-LMS-014 · [STUDENT_GAME_UX_CORE §S03](../../docs/05-ux/STUDENT_GAME_UX_CORE.md#s03--main-hub-hud) | TC-LMS-002 |
| F141-AC-04 | TRONG KHI cờ `false`, game client PHẢI không hiện toast "Em có N bài nhà trường giao chưa làm" (`assignments_pending`) và PHẢI không hiện thông báo loại `assignment_new`/`assignment_results_released` ở toast lẫn hộp thông báo (chuông không đếm chúng) | FR-LMS-014 · FR-NTF-001 | TC-LMS-002 |
| F141-AC-05 | TRONG KHI cờ `false`, thẻ "Việc tiếp theo" (`NextStepHint`) PHẢI không bao giờ gợi ý "Làm bài nhà trường giao" (luôn "Mở Bản đồ để khám phá") và hướng dẫn lần đầu của Mây PHẢI bỏ bước "Bài nhà trường giao ở đây" (còn 2 bước) | FR-LMS-014 · [STUDENT_GAME_UX_CORE](../../docs/05-ux/STUDENT_GAME_UX_CORE.md) | — |
| F141-AC-06 | TRONG KHI cờ `false`, Nhật ký nhiệm vụ PHẢI không có tab "Nhà trường giao", PHẢI mở mặc định tab "Đang làm", và mọi yêu cầu mở tab `assigned` (thông báo cũ, bảng, lối tắt) PHẢI mở tab "Đang làm" | FR-LMS-014 · FR-LMS-006 | TC-LMS-002 |
| F141-AC-07 | TRONG KHI cờ `false`, bảng "Bảng Nhà trường giao" (`board.school_assignments`) ở Quảng trường Tia Sáng PHẢI không hiện và không tương tác được, và game client PHẢI không gọi `listMyAssignments` (không gọi mạng cho dữ liệu sẽ không hiện) | FR-LMS-014 · AGENTS R1 | — |
| F141-AC-08 | KHI cờ `true`, game client PHẢI hiện mọi mục trên đúng như F062/F064/F096 (kể cả bài đã giao lúc cờ còn tắt) ngay sau lần nhận bootstrap đó, không cần cài lại hay xóa dữ liệu | FR-LMS-006 · FR-LMS-014 | TC-LMS-002 |
| F141-AC-09 | Cờ PHẢI chỉ quyết định game có hiện mục "Nhà trường giao" hay không: module learning PHẢI vẫn cho tạo, công bố, nhắc, gia hạn, công bố kết quả bài giao và vẫn trả `listMyAssignments` như cũ; bật/tắt cờ PHẢI không sửa, ẩn hay xóa dữ liệu bài giao, attempt hay thông báo nào | FR-LMS-014 · FR-LMS-002 · AGENTS R21 | TC-LMS-002 |

---

### User Story 2 — System Admin bật lại cho tenant đã tích hợp SIS (Priority: P1)

Khi THCS Demo B tích hợp SIS xong, `sa.admin` vào Cấu hình hệ thống → "Nhà trường giao trong game", chọn tenant THCS Demo B, đặt **Bật**, ghi lý do "Trường đã tích hợp SIS", xác nhận. Học sinh của THCS Demo B đăng nhập lại thấy tab "Nhà trường giao" với các bài đã giao; TH Demo A vẫn tắt.

**Why this priority**: Không có đường bật lại thì feature chặn vĩnh viễn FR-LMS-006; chỉ System Admin để không trường nào tự mở trước khi tích hợp xong.

**Independent Test**: `sa.admin` `putFeatureFlag` `learning.school_assignments_in_game` `scope = tenant` cho THCS Demo B (`If-Match`, `reason`) → `200`, audit `feature_flag.updated`; bootstrap học sinh THCS Demo B `true`, TH Demo A `false`; `ad.donvi.a` (Tenant Admin) gọi cùng API → `403`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F141-AC-10 | Module identity PHẢI chỉ cho người có `platform.feature_flag.write` (System Admin, gateway nội bộ) đặt mặc định platform hoặc ghi đè theo tenant của `learning.school_assignments_in_game` qua `putFeatureFlag`; NẾU người gọi là role tenant (Tenant Admin, School Admin, Academic Manager) hay role platform khác, THÌ PHẢI trả `403` và không đổi gì | FR-LMS-014 · AGENTS R7 · AGENTS R20 | TC-TEN-004 |
| F141-AC-11 | KHI System Admin đổi cờ, module identity PHẢI bắt buộc `reason` và `If-Match` (thiếu → `428`, cũ → `412`), ghi audit `feature_flag.updated` (trước/sau, lý do, tenant đích) và phát `platform_settings.changed` (scope `feature_flag`) như F015 | FR-LMS-014 · FR-AUD-001 · AGENTS R10 | TC-TEN-004 |
| F141-AC-12 | KHI System Admin ghi đè cho tenant A, bootstrap của học sinh tenant B PHẢI giữ giá trị của B (mặc định platform hoặc ghi đè riêng của B); `state = inherit` PHẢI gỡ ghi đè của tenant đích về mặc định platform | FR-LMS-014 · AGENTS R8 | TC-TEN-001 |
| F141-AC-13 | KHI cờ đổi, bootstrap kế tiếp của tenant bị ảnh hưởng PHẢI mang giá trị mới (bootstrap đọc trực tiếp PostgreSQL, không cache dài hơn một request) và `getMyPermissions.feature_flags` PHẢI mang giá trị mới trong ≤ `feature_toggle_cache_ttl` | FR-LMS-014 · ADR-0090 | — |
| F141-AC-14 | KHI System Admin mở Cấu hình hệ thống, portal PHẢI hiện thẻ "Nhà trường giao trong game" với mặc định platform (Bật/Tắt), dropdown tenant có tìm kiếm tải đủ mọi trang, giá trị hiệu lực và ghi đè của tenant đã chọn (Bật / Tắt / Theo mặc định platform), ô lý do bắt buộc (3–500 ký tự) và hộp xác nhận trước khi gọi `putFeatureFlag`; `412` PHẢI tải lại và báo "Đã có người sửa"; người không có `action.platform_admin.feature_toggles.update` PHẢI chỉ xem | FR-LMS-014 · FR-ORG-008 · [ADMIN_PORTAL §3.10](../../docs/04-admin-portal/ADMIN_PORTAL.md#310-hoạt-động-đăng-nhập-game-và-dọn-học-sinh-adr-0031-adr-0032-adr-0033) | — |

---

### User Story 3 — Nhà trường biết bài chưa hiện trong game (Priority: P2)

`ad.truong.a` tạo bài giao cho khối 3: trình tạo bài và trang chi tiết bài có dòng "Học sinh chưa thấy bài trong game vì tính năng đang tắt". Bài vẫn lưu và công bố được.

**Why this priority**: Backend LMS vẫn chạy nên nhân sự trường có thể tưởng học sinh đã nhận bài; thông báo tránh hiểu nhầm nhưng không chặn công việc.

**Independent Test**: Vitest portal: `getMyPermissions` trả `feature_flags["learning.school_assignments_in_game"] = false` → thông báo ở trình tạo bài và trang chi tiết, nút tạo/công bố vẫn dùng được; `true` → không có thông báo.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F141-AC-15 | Module identity PHẢI trả `feature_flags` trong `getMyPermissions` (trường mới, additive): giá trị hiệu lực của mọi flag `feature` cho tenant của phiên (System Admin không gửi `X-Tenant-Id` → mặc định platform), luôn có `learning.school_assignments_in_game` (vắng dòng → `false`) và `social.friends_enabled` (vắng dòng → `true`), cùng cache `feature_toggle_cache_ttl` của `disabled_menus` | FR-LMS-014 · ADR-0090 | — |
| F141-AC-16 | TRONG KHI `getMyPermissions.feature_flags["learning.school_assignments_in_game"]` khác `true` cho tenant đang làm việc, trình tạo bài giao và trang chi tiết bài giao của portal PHẢI hiện thông báo "Học sinh chưa thấy bài trong game vì tính năng đang tắt" (en "Students do not see this work in the game because the feature is off") kèm giải thích bài vẫn được lưu và học sinh sẽ thấy khi System Admin bật | FR-LMS-014 · [SCHOOL_LMS §4.6](../../docs/04-admin-portal/SCHOOL_LMS.md#46-hiện-bài-giao-trong-game-theo-tenant-f141) | — |
| F141-AC-17 | Thông báo của F141-AC-16 PHẢI chỉ để hiển thị: PHẢI không chặn tạo, sửa, công bố bài; PHẢI không hiện khi giá trị là `true` hoặc khi quyền của phiên chưa tải xong | FR-LMS-014 · AGENTS R1 | — |

---

### User Story 4 — Tenant `common` không hiện như một "Trường" (Priority: P1)

Lan (tự đăng ký, tenant `common`) mở chat: tab là "Khu vực", "Cộng đồng", "Bạn bè" — không có "Cả trường"; hồ sơ và thẻ của em không có dòng "Trường: EduWorld chung".

**Why this priority**: Owner yêu cầu; học sinh tenant chung không có trường, chữ "trường" làm các em và phụ huynh hiểu nhầm (FR-ORG-019, R16 tinh thần không gây hiểu lầm về danh tính).

**Independent Test**: GdUnit4 với bootstrap `is_common_tenant = true` (fixture `hs.lan.common`): tab chat thế giới hiện "Cộng đồng"/"Community"; quét file dịch: mọi khóa sau đăng nhập có "trường" có biến thể `common` hoặc bị ẩn; bootstrap `is_common_tenant = false` giữ "Cả trường".

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F141-AC-18 | TRONG KHI bootstrap có `is_common_tenant = true`, game client PHẢI hiện tab chat thế giới với nhãn "Cộng đồng" (vi) / "Community" (en) (khóa `ui.chat.hub.tab.community`, nhãn trợ năng cùng chữ) thay cho "Cả trường"; tenant khác PHẢI giữ `ui.chat.hub.tab.world` | FR-ORG-019 · [MULTITENANCY §8.3](../../docs/06-architecture/MULTITENANCY.md#83-tenant-chung) | — |
| F141-AC-19 | TRONG KHI `is_common_tenant = true` hoặc `school.is_virtual = true`, game client PHẢI không hiện tên trường (kể cả "EduWorld chung"/"EduWorld Common") ở bất kỳ màn nào sau đăng nhập (hồ sơ, thẻ người chơi, Cài đặt, thông báo) | FR-ORG-019 · AGENTS R16 | — |
| F141-AC-20 | TRONG KHI `is_common_tenant = true`, mọi chuỗi hiện sau đăng nhập có chữ "Trường", "Cả trường" hoặc "Nhà trường" (vi) / "school" (en) PHẢI được thay bằng biến thể trung tính (khóa `<key>.common`) hoặc phần tử chứa chuỗi đó bị ẩn (như mục "Nhà trường giao" khi cờ tắt); test quét `locale/*.po` PHẢI liệt kê đủ các khóa đó và fail khi có khóa mới không có biến thể/không có trong danh sách ẩn | FR-ORG-019 · NFR-I18N-001 | — |
| F141-AC-21 | Module identity PHẢI giữ nguyên bootstrap của tenant `common` (`is_common_tenant = true`, `school.is_virtual = true`): việc không hiện chữ "trường" là quy tắc hiển thị của client; backend PHẢI không đổi tên trường ảo trong dữ liệu (ADR-0063) | FR-ORG-019 · FR-ORG-017 | — |

### Edge Cases

- NẾU System Admin bật cờ khi học sinh đang trong game, THÌ mục "Nhà trường giao" hiện ở lần nhận bootstrap kế tiếp (đăng nhập lại hoặc mở lại ứng dụng — `refreshGameToken` `mode = resume`); không đẩy realtime giữa phiên (F141-AC-13).
- NẾU System Admin tắt cờ khi học sinh đang làm dở một bài giao, THÌ lượt làm bài đang mở vẫn nộp được (attempt đã ghim, module learning không đổi); lần vào sau không còn mục "Nhà trường giao".
- NẾU nhà trường nhắc học sinh (`:remind`) khi cờ tắt, THÌ thông báo vẫn được tạo ở server nhưng game không hiện (F141-AC-04); trình tạo/chi tiết bài có thông báo F141-AC-16 để nhân sự hiểu.
- NẾU có ai tạo dòng flag cùng khóa trước migration (không có trong thực tế), THÌ migration giữ dòng đó (không ghi đè) và bootstrap theo dòng đó.
- NẾU System Admin đặt ghi đè `true` cho tenant `common`, THÌ hệ thống cho phép (chỉ System Admin, có audit); chữ "Nhà trường giao" của tenant `common` khi đó dùng biến thể trung tính "Bài được giao" (F141-AC-20).
- NẾU bootstrap không có khóa (server cũ, client mới), THÌ client coi là `false` (F141-AC-03).

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-LMS-014 | Cờ theo tenant `learning.school_assignments_in_game` (mặc định tắt, chỉ System Admin, audit), bootstrap mang cờ, game ẩn mọi lối vào "Nhà trường giao", portal báo nhà trường | [SCHOOL_LMS §4.6](../../docs/04-admin-portal/SCHOOL_LMS.md#46-hiện-bài-giao-trong-game-theo-tenant-f141) |
| FR-LMS-006 | Bài giao hiện trong game — nay có điều kiện cờ bật | [SCHOOL_LMS §4.1](../../docs/04-admin-portal/SCHOOL_LMS.md#41-tạo-và-giao-bài) |
| FR-ORG-019 | Tenant `common` không hiện như một trường trong game (nhãn "Cộng đồng", không tên trường ảo) | [MULTITENANCY §8.3](../../docs/06-architecture/MULTITENANCY.md#83-tenant-chung) |
| FR-ORG-007 | Thêm một cấu hình theo tenant do System Admin đặt | [ADMIN_PORTAL §3.18](../../docs/04-admin-portal/ADMIN_PORTAL.md#318-feature-flag--bậttắt-menu--action-workspace-d-adr-0090) |

NFR: NFR-I18N-001, NFR-A11Y-001.

### Key Entities

- **FeatureFlag `learning.school_assignments_in_game`** (có sẵn mô hình F015): mặc định platform + ghi đè theo tenant; quyết định game có hiện "Nhà trường giao".
- **PlayerBootstrap.feature_flags** (có sẵn): thêm khóa luôn có.
- **PermissionSet.feature_flags** (mới, additive): giá trị hiệu lực cho portal.

### Tham số

| Tham số (CONFIG_DEFAULTS) | Dùng để |
|---|---|
| `learning.school_assignments_in_game` | Hiện "Nhà trường giao" trong game (mặc định `false`, platform + ghi đè tenant, chỉ System Admin) |
| `feature_toggle_cache_ttl` | Hạn cache của `getMyPermissions` (có sẵn) |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Server quyết định giá trị cờ; client chỉ ẩn/hiện, không có logic nghiệp vụ | AGENTS R1, R5 |
| Chỉ System Admin; backend chặn quyền, portal chỉ hiển thị | AGENTS R7, R20 · ADR-0027 |
| Ghi có lý do, `If-Match`, audit | AGENTS R10 · ADR-0090 |
| Không xóa/ẩn dữ liệu bài giao; chỉ soft-delete | AGENTS R21 |
| Contract additive, mọi chuỗi có `maxLength` | AGENTS R28 · ADR-0041 |
| Chuỗi UI qua file dịch, giao diện theo token | AGENTS R32 · §7 |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: Sau khi triển khai, 100% học sinh của mọi tenant hiện có không thấy lối vào "Nhà trường giao" nào trong game.
- **SC-002**: System Admin bật cờ cho một tenant trong ≤ 4 thao tác trên portal; học sinh tenant đó thấy bài đã giao ở lần đăng nhập kế tiếp.
- **SC-003**: 0 chuỗi "Trường"/"Cả trường"/"Nhà trường" hiện với học sinh tenant `common` sau đăng nhập (test quét file dịch + ảnh ma trận khối).
- **SC-004**: 0 thay đổi hành vi của API LMS (bộ test learning hiện có vẫn xanh).

## Ngoài phạm vi

- "Phòng thi" (`board.exam_sessions`, khu thi) và ca thi — giữ nguyên (owner chỉ nêu "Nhà trường giao").
- Đẩy cờ realtime giữa phiên (game nhận ở bootstrap kế tiếp).
- Tự bật cờ khi tenant tích hợp SIS xong (System Admin bật tay; tự động hóa cần feature riêng).
- Chặn ở server việc tạo bài giao hay thông báo khi cờ tắt (owner: LMS vẫn chạy).
- Chuỗi trước đăng nhập (S01, chọn tenant) — chưa biết tenant.

## Assumptions

- F015 (feature flag, `putFeatureFlag`, bootstrap `feature_flags`), F059 (màn feature flag), F057 (Cấu hình hệ thống), F055 (trình tạo/chi tiết bài giao), F062/F064/F096/F112 (client) đã có; F141 mở rộng, không viết lại.
- Client Godot của F141 làm ở slot Godot riêng (tasks Phase 6), dùng đúng tên khóa `feature_flags["learning.school_assignments_in_game"]` và `is_common_tenant`, `school.is_virtual` sẵn có của bootstrap.
