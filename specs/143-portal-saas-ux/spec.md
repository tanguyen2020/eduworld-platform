# Feature Specification: F143 — Admin Portal dễ dùng kiểu SaaS giáo dục: shell có nhóm menu, tìm nhanh, trang chủ theo vai trò, trạng thái và mẫu trang thống nhất

**Feature Branch**: `143-portal-saas-ux` · **Created**: 2026-12-04 · **Status**: Done · **Module**: `src/cms/frontend` (`apps/portal`, `packages/ops-ui`) + `design/admin-tokens` · **Mốc**: M5 · **Phụ thuộc**: F050 (khung portal, ops-ui), F051 (shell, danh mục menu), F052, F055, F056 (màn workspace C), F053 (Content Studio), F057/F059 (workspace D)
**Input**: Owner (2026-12-04): "làm giao diện CMS/LMS làm theo hướng thương mại, mô hình SaaS dành cho giáo dục dễ sử dụng"; owner giao quyết định ("chốt hết"). FR nguồn: FR-CMS-009, FR-CMS-010, FR-CMS-012, FR-CMS-018, FR-LMS-011, NFR-A11Y-003, NFR-I18N-003, NFR-MAINT-007. Quy tắc sở hữu: [ADMIN_PORTAL §1.3, §1.5](../../docs/04-admin-portal/ADMIN_PORTAL.md#13-information-architecture-bố-cục-chung) (bố cục, nhóm menu, trang chủ workspace), [DESIGN_SYSTEM §4](../../docs/05-ux/DESIGN_SYSTEM.md#4-adminops-design-system-cmslmsadmin) (token, mẫu trang, trạng thái).

## Clarifications

### Session 2026-12-04 (speckit.clarify — [Confirmed — owner "chốt hết"]: phương án an toàn nhất)

- Q: Có đổi hướng thị giác đã chốt (ADR-0047, hướng B "Sổ tay giáo viên", sidebar xanh thương hiệu đậm — owner 2026-11-21/22)? → A: **Không.** Giữ Ant Design 5, một portal 5 workspace, sidebar tông xanh đậm; "thương mại hóa" là tinh chỉnh qua token (nền nhấn thương hiệu nhạt, nền nhóm menu sidebar, bề rộng sidebar thu/mở; lớp nổi dùng `boxShadow*` của Ant Design) + shell + mẫu trang. Không cần ADR mới; tài liệu sở hữu là DESIGN_SYSTEM §4 và ADMIN_PORTAL §1.3. [Confirmed — owner "chốt hết"]
- Q: Nhóm menu và icon khai báo ở đâu? → A: Ở **portal** (`apps/portal/src/shell/navigation.ts`), là cách trình bày, không phải contract: danh mục `specs/portal/menu-catalog.yaml` (ADR-0090) **không đổi**, không chạm backend/DB. Mỗi menu của danh mục thuộc **đúng một** nhóm (test chặn thiếu/trùng); bảng nhóm nằm ở ADMIN_PORTAL §1.3. Nhóm thu gọn được, mặc định mở hết (không giấu menu). [Confirmed — owner "chốt hết"]
- Q: Tìm nhanh (Ctrl+K) tìm những gì? → A: **Chức năng** (workspace và menu người dùng đang thấy, theo nhãn danh mục, không phân biệt dấu/hoa thường) + "Trang chủ" của workspace. Tìm **dữ liệu** (học sinh, câu hỏi, tenant…) cần API tìm kiếm chưa có → ngoài phạm vi, ADMIN_PORTAL §1.3 giữ mô tả đích. Phím tắt `G W` không làm ở feature này. [Confirmed — owner "chốt hết"]
- Q: Vào một workspace thì thấy gì? → A: **Trang chủ workspace** (route gốc `/school-lms`, `/content-studio`, `/game-ops`, `/live-ops`, `/platform-admin`) thay cho chuyển thẳng tới menu đầu tiên: lời chào theo buổi, mô tả ngắn workspace, ô "Tìm nhanh", lối tắt theo nhóm (chỉ menu đang thấy), danh sách "Bắt đầu" (C, B) và số liệu chính (C). Trang chủ không phải menu của danh mục (không đổi ADR-0090), luôn thấy được khi workspace thấy được. [Confirmed — owner "chốt hết"]
- Q: "Bắt đầu" lấy tiến độ từ đâu? → A: **Chỉ từ dữ liệu thật** qua API danh sách có sẵn (`limit=1`, kiểm có/không có), không lưu tiến độ riêng, không số giả. Mỗi bước chỉ hiện khi action xem tương ứng đang bật cho người dùng (ADR-0090); lỗi gọi API → bước hiện "Chưa kiểm tra được" (không tính xong). Workspace C chỉ hiện khi phiên có tenant làm việc (System Admin không có danh sách này). Người dùng ẩn được danh sách (lưu theo người xem trên trình duyệt) và mở lại từ menu Trợ giúp. [Confirmed — owner "chốt hết"]
- Q: Số liệu chính trên trang chủ? → A: Workspace C: 4 số của `getSchoolDashboard` (bài đang mở, sắp hạn, tỉ lệ nộp, thông báo an toàn chưa xem) cho trường đầu tiên của tenant, khoảng mặc định của dashboard (`defaultRange`), chỉ khi menu "Tổng quan học tập" thấy được; ô bị ẩn theo nhóm < 5 dùng `SuppressedCell`. Workspace khác không có số liệu riêng ở trang chủ (đã có dashboard riêng). Không tự cộng dồn danh sách nghiệp vụ trên trình duyệt. [Confirmed — owner "chốt hết"]
- Q: Trợ giúp có liên kết ngoài (tài liệu hướng dẫn, hotline)? → A: Chưa — không có URL cấu hình (R3). Menu Trợ giúp gồm "Tìm nhanh", "Phím tắt", "Hướng dẫn bắt đầu". Liên kết tài liệu người dùng thêm khi owner cung cấp (khóa runtime config tùy chọn, feature sau). [Confirmed — owner "chốt hết"]
- Q: Đổi chữ trên giao diện tới đâu? → A: Nhãn tiếng Việt còn tiếng Anh/thuật ngữ ở các màn nhà trường thấy (workspace B, C) đổi sang tiếng Việt dễ hiểu (vd. "School Learning Dashboard" → "Tổng quan học tập", "Learning Content Studio" → "Soạn nội dung học tập"); tên workspace A, E (chỉ đội platform) giữ nguyên. Bản tiếng Anh giữ nguyên. Chỉ sửa file dịch, khóa không đổi. [Confirmed — owner "chốt hết"]
- Q: Responsive? → A: Giữ quy tắc F051-AC-19 (< 1280 px sidebar thành drawer, < 768 px bộ chọn tenant vào drawer); thêm: topbar một hàng từ 768 px (nút tài khoản chỉ icon dưới 1280 px), bảng/lưới trang chủ xếp lại ở 820–1279 px, không cuộn ngang trang. [Confirmed — owner "chốt hết"]
- Q: Có billing, gói giá, nâng cấp gói, thanh toán? → A: **Không** — quyết định riêng của owner, không làm ở đây (không nút, không banner, không màn). [Confirmed — owner 2026-12-04]

### Session 2026-12-05 (điều phối viên rà ảnh F122/F142 — [Confirmed — owner "chốt hết"])

- Q: Bảng còn id thô (chip mono bị ngắt dòng, vd. cột "Người xử lý" của hàng đợi kiểm duyệt), mã enum tiếng Anh ("insult", "spam"), thông báo cookie tiếng Anh che header, tiêu đề/giá trị ngắn bị xuống dòng ở 1440 px — có sửa trong F143? → A: **Có, như mẫu chung của portal (US4, F143-AC-23):** thay id thô bằng tên/biệt danh khi API có, nếu không thì nhãn ngắn một dòng ("Học sinh #a1b2c3", id đầy đủ trong tooltip); mã nhóm vi phạm có nhãn vi/en (mã lạ hiện chính mã); thông báo cookie bị chặn theo ngôn ngữ của portal và hiện ở góc dưới; cột ngắn không xuống dòng.

### Session 2026-12-05 (điều phối viên duyệt ảnh sau — [Confirmed — owner "chốt hết"])

- Q: Sidebar mở mọi nhóm nên rất dài; nhãn dài bị cắt? → A: Accordion — chỉ nhóm của trang hiện tại mở, nhóm người dùng tự mở/đóng được nhớ theo người dùng + workspace; nhãn quá dài có "…" và tooltip tên đủ (không đổi nhãn danh mục). Thuộc F143-AC-01.
- Q: Danh sách trống chung chung ("Chưa có dữ liệu")? → A: Mọi màn áp mẫu có tiêu đề nói rõ điều gì chưa có + một hành động tiếp theo theo quyền (Học sinh/Trường → "Đồng bộ SIS/CSV"; Bài tập → "Giao bài"). Thuộc F143-AC-15.
- Q: Tổng quan học tập có hai tiêu đề (h1 + lời chào h2)? → A: Một h1; lời chào là dòng chữ. Thẻ "LO cần củng cố": hợp đồng chỉ có mã + YCCĐ, nên dòng chính là kết luận ("55% học sinh dưới mức thành thạo · Khối 3"), mã là dòng nhỏ một dòng có "…" + tooltip; tên LO cần trường mới trong `getSchoolDashboard` — [Proposed] cho F056, ngoài phạm vi F143. **Cập nhật 2026-12-05:** contract đã có `weak_objectives[].lo_title` (F043 T049, F056 T058): dòng chính là tên LO một dòng có "…" + tooltip, mã + YCCĐ là dòng phụ nhỏ, kết luận tỉ lệ ở dòng dưới; không có `lo_title` thì mã là dòng chính.

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — Shell rõ ràng: menu theo nhóm có icon, đổi workspace dễ, tìm nhanh chức năng (Priority: P1) 🎯 MVP

Cô Lan (quản trị trường TH Demo A) mở portal: sidebar chia nhóm "Tổng quan", "Học sinh & trường", "Giao bài & theo dõi", "An toàn & cộng đồng", "Thiết lập" có icon; nhãn không bị cắt ở bề rộng thường; cô thu sidebar thành dải icon khi cần chỗ. Bấm Ctrl+K (hoặc ô "Tìm nhanh") gõ "bao cao" → chọn "Báo cáo & phân tích" bằng Enter. Breadcrumb cho biết đang ở đâu; menu "?" có phím tắt và hướng dẫn bắt đầu.

**Why this priority**: Điều hướng là thứ người dùng không rành công nghệ gặp đầu tiên; 19 mục phẳng, nhãn bị cắt là rào cản lớn nhất (FR-CMS-009, FR-CMS-012).

**Independent Test**: Vitest portal (MOCK backend R17): sidebar có nhóm + icon, mọi menu thấy được nằm trong đúng một nhóm, ẩn menu không quyền vẫn đúng; Ctrl+K mở hộp tìm, gõ không dấu tìm được menu, Enter điều hướng; thu/mở sidebar giữ sau tải lại; axe 0 lỗi serious/critical ở shell sáng/tối.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F143-AC-01 | Portal PHẢI hiện sidebar của workspace hiện tại theo nhóm (nhãn nhóm + icon) với mỗi menu đang thấy nằm trong đúng một nhóm theo bảng nhóm của ADMIN_PORTAL §1.3; nhóm không còn menu nào thấy được PHẢI không hiện; thứ tự menu trong nhóm theo `order` của danh mục | FR-CMS-012 · FR-CMS-018 · [ADMIN_PORTAL §1.3](../../docs/04-admin-portal/ADMIN_PORTAL.md#13-information-architecture-bố-cục-chung) | TC-CMS-MENU-06 |
| F143-AC-02 | Mỗi menu của danh mục (ADR-0090) PHẢI thuộc đúng một nhóm điều hướng; NẾU danh mục có menu chưa được xếp nhóm hoặc xếp hai nhóm, THÌ test của portal PHẢI fail | FR-CMS-018 · ADR-0090 | TC-CMS-MENU-06 |
| F143-AC-03 | KHI người dùng bấm nút thu/mở sidebar (màn ≥ 1280 px), Portal PHẢI chuyển giữa sidebar đầy đủ và dải icon (tên menu hiện ở tooltip/menu bật ra, vẫn dùng được bằng bàn phím) và PHẢI nhớ lựa chọn trong tùy chọn người dùng của trình duyệt | [ADMIN_PORTAL §1.3](../../docs/04-admin-portal/ADMIN_PORTAL.md#13-information-architecture-bố-cục-chung) · NFR-A11Y-003 | TC-UI-006 |
| F143-AC-04 | KHI người dùng nhấn Ctrl+K (⌘K trên macOS) hoặc bấm ô "Tìm nhanh" trên topbar, Portal PHẢI mở hộp tìm chức năng liệt kê trang chủ và menu thấy được của mọi workspace người dùng có, lọc theo chuỗi gõ không phân biệt dấu/hoa thường, chọn bằng phím mũi tên + Enter hoặc chuột, điều hướng tới đường dẫn của mục và đóng hộp; Esc đóng hộp và trả focus về chỗ cũ | FR-CMS-012 · [ADMIN_PORTAL §1.3](../../docs/04-admin-portal/ADMIN_PORTAL.md#13-information-architecture-bố-cục-chung) | TC-UI-006 |
| F143-AC-05 | Hộp tìm nhanh PHẢI chỉ chứa mục mà `getMyPermissions` cho thấy (menu `visible`, workspace trong `workspaces[]`); menu thiếu quyền hoặc đang tắt PHẢI không xuất hiện; không có kết quả PHẢI hiện trạng thái rỗng có gợi ý | FR-CMS-012 · AGENTS R20 | TC-CMS-AUTHZ-06 |
| F143-AC-06 | Topbar PHẢI có: logo + tên sản phẩm, bộ đổi workspace (icon + tên + mô tả ngắn mỗi workspace), bộ chọn/lọc tenant như F051, ô "Tìm nhanh" có gợi ý phím tắt, nút ngôn ngữ, nút sáng/tối, menu Trợ giúp ("Tìm nhanh", "Phím tắt", "Hướng dẫn bắt đầu") và menu tài khoản; breadcrumb PHẢI có dạng Workspace › Menu (› mục con khi màn tự khai báo) với mục đầu dẫn về trang chủ workspace | FR-CMS-009 · [ADMIN_PORTAL §1.3](../../docs/04-admin-portal/ADMIN_PORTAL.md#13-information-architecture-bố-cục-chung) | TC-UI-006 |
| F143-AC-07 | Ở NƠI độ rộng ≥ 768 px, topbar PHẢI nằm trên một hàng (nút tài khoản chỉ còn icon có tên truy cập dưới 1280 px) và trang PHẢI không cuộn ngang ở 820, 1024, 1280, 1440 px; quy tắc drawer của F051-AC-19 giữ nguyên | [ADMIN_PORTAL §1.5](../../docs/04-admin-portal/ADMIN_PORTAL.md#15-bố-cục-responsive-webmobile-của-portal-confirmed) · NFR-I18N-003 | TC-UI-004 |

---

### User Story 2 — Trang chủ theo vai trò với "Bắt đầu" từ dữ liệu thật (Priority: P1)

Cô Lan vào `/school-lms`: "Chào buổi sáng, thầy cô", 4 số liệu chính của trường (bài đang mở, sắp hạn, tỉ lệ nộp, thông báo an toàn chưa xem), danh sách "Bắt đầu" (kiểm tra thông tin trường ✓, đưa học sinh vào hệ thống ✓, thêm người cùng quản lý, giao bài đầu tiên) — bước nào xong là vì dữ liệu đã có thật — và lối tắt theo nhóm. Anh Minh (biên tập nội dung) vào `/content-studio`: "Bắt đầu" (tạo chương trình học, soạn câu hỏi đầu tiên, tạo bài học, xuất bản câu hỏi đầu tiên). System Admin vào workspace D: lối tắt theo nhóm, không có danh sách "Bắt đầu" của trường.

**Why this priority**: Trang chủ có việc tiếp theo rõ ràng là cách SaaS giúp người mới tự làm được mà không cần tập huấn (FR-CMS-010, FR-LMS-011).

**Independent Test**: Vitest portal với MOCK: `/school-lms` hiện trang chủ (không chuyển tới "Trường"); MOCK trả có/không có dữ liệu cho từng API → bước tương ứng xong/chưa; API lỗi → "Chưa kiểm tra được"; thiếu action xem → bước không hiện; ẩn danh sách → giữ sau tải lại, mở lại từ Trợ giúp; số liệu = đúng số MOCK của `getSchoolDashboard`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F143-AC-08 | KHI người dùng mở route gốc của một workspace thấy được, Portal PHẢI hiện trang chủ workspace (lời chào theo buổi theo giờ máy, mô tả ngắn, lối tắt tới mọi menu thấy được theo nhóm điều hướng) thay vì chuyển tới menu đầu tiên; `/` PHẢI vẫn dẫn tới workspace gần nhất (hoặc đầu tiên) của người dùng | FR-CMS-009 · FR-CMS-010 · [ADMIN_PORTAL §1.3](../../docs/04-admin-portal/ADMIN_PORTAL.md#13-information-architecture-bố-cục-chung) | TC-CMS-WS-01 |
| F143-AC-09 | TRONG KHI phiên có tenant làm việc, trang chủ workspace C PHẢI hiện "Bắt đầu" gồm các bước: kiểm tra trường (`listTenantSchools`: có ≥ 1 trường và không trường nào `pending`), đưa học sinh vào hệ thống (`listTenantUsers` `user_type=student`: có ≥ 1), thêm người cùng quản lý (`listTenantUsers` `user_type=staff`: có ≥ 2), giao bài đầu tiên (`listAssignments`: có ≥ 1); mỗi bước kèm một nút dẫn tới menu làm bước đó | FR-CMS-010 · FR-LMS-002 · [ADMIN_PORTAL §1.3](../../docs/04-admin-portal/ADMIN_PORTAL.md#13-information-architecture-bố-cục-chung) | — |
| F143-AC-10 | Trang chủ workspace B PHẢI hiện "Bắt đầu" gồm: tạo chương trình học (`listCmsCurricula`: có ≥ 1), soạn câu hỏi đầu tiên (`searchQuestions`: có ≥ 1), tạo bài học (`listCmsLessons`: có ≥ 1), xuất bản câu hỏi đầu tiên (`searchQuestions` `status=published`: có ≥ 1) | FR-CMS-003 · [ADMIN_PORTAL §1.3](../../docs/04-admin-portal/ADMIN_PORTAL.md#13-information-architecture-bố-cục-chung) | — |
| F143-AC-11 | Mỗi bước "Bắt đầu" PHẢI chỉ hiện khi action xem của operation nó gọi đang `enabled` cho người dùng (ADR-0090) và PHẢI lấy trạng thái chỉ từ câu trả lời thật của API (`limit=1`, không lưu tiến độ, không cộng dồn danh sách); NẾU API lỗi, THÌ bước PHẢI hiện "Chưa kiểm tra được" và không tính là xong; danh sách PHẢI hiện "x/y bước" đúng theo các bước đang hiện | FR-CMS-012 · AGENTS R1 · AGENTS R17 | — |
| F143-AC-12 | KHI người dùng bấm "Ẩn hướng dẫn", Portal PHẢI ẩn danh sách "Bắt đầu" của workspace đó cho người xem này (lưu trên trình duyệt theo người dùng) và PHẢI cho mở lại bằng "Hướng dẫn bắt đầu" ở menu Trợ giúp | [ADMIN_PORTAL §1.3](../../docs/04-admin-portal/ADMIN_PORTAL.md#13-information-architecture-bố-cục-chung) | — |
| F143-AC-13 | TRONG KHI menu "Tổng quan học tập" (`menu.school_lms.school_dashboard`) thấy được và phiên có tenant làm việc, trang chủ workspace C PHẢI hiện 4 số liệu từ `getSchoolDashboard` (trường đầu tiên của tenant, khoảng mặc định của dashboard): bài đang mở, sắp hạn, tỉ lệ nộp, thông báo an toàn chưa xem — đúng giá trị API, ô bị ẩn hiện bằng `SuppressedCell`, kèm thời điểm dữ liệu và lối vào màn tổng quan | FR-LMS-011 · [SCHOOL_LMS §8](../../docs/04-admin-portal/SCHOOL_LMS.md#8-school-learning-dashboard) · [DESIGN_SYSTEM §4.4](../../docs/05-ux/DESIGN_SYSTEM.md#44-quy-tắc-trực-quan-hóa-dữ-liệu) | — |

---

### User Story 3 — Trạng thái rỗng, đang tải, lỗi thân thiện với một việc tiếp theo (Priority: P2)

Khi bảng chưa có dữ liệu, thầy cô thấy hình minh họa nhẹ, câu giải thích bằng lời thường và (nếu có quyền) một nút làm việc tiếp theo ("Tạo bài giao"); khi đang tải thấy khung xương (skeleton) thay cho vòng quay trơ trọi; khi lỗi thấy thông báo dễ hiểu và nút "Thử lại".

**Why this priority**: Màn trống/lỗi là nơi người mới bỏ cuộc; một việc tiếp theo rõ ràng giảm hỏi hỗ trợ.

**Independent Test**: Vitest ops-ui cho `EmptyState`, `ErrorState`, `PageSkeleton` (nhãn, vai trò, nút); story Storybook sáng/tối; Vitest portal: bảng rỗng của màn đã áp dụng hiện `EmptyState` có nút chỉ khi action tạo bật; route đang tải hiện skeleton có `aria-busy`.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F143-AC-14 | `ops-ui` PHẢI có `EmptyState` (minh họa trang trí ẩn với trình đọc màn hình, tiêu đề, mô tả, tối đa một hành động chính) và mọi bảng/danh sách Ant Design không có dữ liệu PHẢI hiện trạng thái rỗng thân thiện mặc định qua `ConfigProvider` thay cho chữ "Trống" | [DESIGN_SYSTEM §4.3](../../docs/05-ux/DESIGN_SYSTEM.md#43-mẫu-màn-hình) · NFR-A11Y-003 | TC-UI-005 |
| F143-AC-15 | Ở NƠI màn đã áp dụng mẫu (US4), trạng thái rỗng PHẢI có đúng một hành động tiếp theo khi action tương ứng đang `enabled`, và không có nút đó khi action bị cấm/tắt | FR-CMS-012 · ADR-0090 | — |
| F143-AC-16 | TRONG KHI shell, workspace chunk hoặc màn đang tải lần đầu, Portal PHẢI hiện khung xương (`PageSkeleton`) có `aria-busy="true"` và tên truy cập "Đang tải" thay cho vòng quay đơn | NFR-A11Y-003 · [DESIGN_SYSTEM §4.3](../../docs/05-ux/DESIGN_SYSTEM.md#43-mẫu-màn-hình) | TC-UI-006 |
| F143-AC-17 | `ops-ui` PHẢI có `ErrorState` (tiêu đề, mô tả lời thường, mã theo dõi nếu có, nút "Thử lại" gọi lại truy vấn) dùng cho lỗi tải trang của shell; thông điệp PHẢI không lộ chi tiết kỹ thuật ngoài mã theo dõi | [DESIGN_SYSTEM §4.3](../../docs/05-ux/DESIGN_SYSTEM.md#43-mẫu-màn-hình) · AGENTS R14 | — |

---

### User Story 4 — Mẫu trang thống nhất trên các màn dùng nhiều (Priority: P2)

Mọi màn có cùng đầu trang (tiêu đề, câu mô tả ngắn, nút chính bên phải), cùng thanh lọc/hành động phía trên bảng, cùng khoảng cách. Áp trước cho màn dùng nhiều: Trường, Học sinh theo khối, Bài tập/đề (workspace C), Ngân hàng câu hỏi (B), Tenant (D), và mọi màn của workspace C qua tiêu đề dùng chung.

**Why this priority**: Nhất quán giúp học một lần dùng mọi nơi; làm sau shell và trang chủ.

**Independent Test**: Vitest ops-ui cho `PageHeader`, `ListToolbar`; Vitest portal: các màn áp dụng có một `h1`, mô tả, nút chính đúng quyền; selector E2E (role/label) giữ nguyên; axe 0 lỗi serious/critical.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F143-AC-18 | `ops-ui` PHẢI có `PageHeader` (một `h1`, mô tả tùy chọn, vùng hành động chính/phụ bên phải, xuống dòng gọn ở màn hẹp) và `ListToolbar` (bộ lọc bên trái, hành động bên phải, xuống dòng không cuộn ngang); mọi giá trị qua token | [DESIGN_SYSTEM §4.3](../../docs/05-ux/DESIGN_SYSTEM.md#43-mẫu-màn-hình) · NFR-MAINT-007 | TC-UI-003, TC-UI-005 |
| F143-AC-19 | Các màn Trường, Học sinh theo khối, Bài tập/đề, Ngân hàng câu hỏi, Tenant và mọi màn workspace C dùng tiêu đề chung PHẢI dùng `PageHeader`; tên truy cập, vai trò và nhãn mà test E2E hiện có dùng PHẢI giữ nguyên (hoặc test được sửa cùng thay đổi) | FR-CMS-009 · NFR-A11Y-003 | TC-UI-004, TC-UI-006 |

---

### User Story 5 — Token tinh chỉnh, chữ tiếng Việt dễ hiểu, đạt AA sáng/tối (Priority: P3)

Giao diện có lớp nổi nhẹ cho thẻ/khung bật ra, nền nhấn thương hiệu nhạt cho khối hướng dẫn, nhóm menu sidebar cùng tông nền; chữ trên menu nhà trường là tiếng Việt thông dụng.

**Why this priority**: Hoàn thiện cảm giác sản phẩm thương mại; rủi ro thấp, làm cùng shell.

**Independent Test**: `make design-tokens-check` 0 lỗi (mọi cặp `contrastWith` mới đạt AA sáng/tối); test khóa dịch vi/en đủ; test nhãn menu B/C không còn chuỗi tiếng Anh trong danh sách đã đổi.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F143-AC-20 | `design/admin-tokens` PHẢI có token nền nhấn thương hiệu nhạt + chữ trên nó, nền nhóm menu con và khung bật ra của sidebar, bề rộng sidebar mở/thu ở cả sáng và tối (lớp nổi dùng `boxShadow*` do thuật toán Ant Design dẫn xuất, không literal); mọi cặp chữ/nền mới PHẢI khai báo `contrastWith` và đạt WCAG 2.1 AA trong `make design-tokens-check`; token cũ (gồm thay đổi tag lỗi AA của F122) PHẢI giữ nguyên giá trị | NFR-A11Y-003 · NFR-MAINT-007 · ADR-0047 | TC-UI-001, TC-UI-002 |
| F143-AC-21 | Mọi chuỗi mới PHẢI qua i18n `vi`/`en` (khóa đủ hai ngôn ngữ) và mọi màu/cỡ/khoảng cách mới PHẢI lấy từ token (ESLint/stylelint 0 vi phạm); nhãn tiếng Việt của workspace B và các menu B/C trong danh sách đổi chữ (Clarifications) PHẢI là tiếng Việt thông dụng, bản tiếng Anh giữ nguyên | NFR-I18N-001 · NFR-MAINT-007 · AGENTS R32 | TC-UI-003 |
| F143-AC-22 | Shell, trang chủ, hộp tìm nhanh và các trạng thái mới PHẢI đạt WCAG 2.1 AA (axe 0 lỗi serious/critical ở sáng và tối, điều hướng bàn phím đầy đủ, focus thấy rõ, landmark có tên) | NFR-A11Y-003 | TC-UI-006 |
| F143-AC-23 | Ở NƠI bảng hiện người, tenant hoặc nhóm vi phạm, Portal PHẢI hiện tên/biệt danh khi API trả về, nếu không thì nhãn ngắn một dòng có id đầy đủ trong tooltip (không chip id mono bị ngắt dòng), mã nhóm vi phạm PHẢI có nhãn vi/en, tiêu đề và giá trị ngắn PHẢI không xuống dòng; thông báo "trình duyệt chặn cookie" PHẢI theo ngôn ngữ portal và không che header | NFR-I18N-001 · NFR-A11Y-003 · AGENTS R16 | TC-UI-003 |

### Edge Cases

- NẾU người dùng chỉ có một workspace, THÌ bộ đổi workspace vẫn hiện tên workspace (không có mục khác) và hộp tìm nhanh chỉ có mục của workspace đó (F143-AC-05).
- NẾU System Admin mở trang chủ workspace C (chế độ liên tenant), THÌ không có "Bắt đầu" và số liệu của trường (F143-AC-09, F143-AC-13); vẫn có lối tắt.
- NẾU tenant chưa có trường nào, THÌ số liệu chính không hiện (không có `school_id`) và bước "kiểm tra trường" chưa xong (F143-AC-09, F143-AC-13).
- NẾU mọi bước "Bắt đầu" đã xong, THÌ danh sách hiện "Đã hoàn tất các bước đầu" và thu gọn (F143-AC-11).
- NẾU menu bị tắt trong lúc trang chủ đang mở (`disabled_menus` mới), THÌ lối tắt và bước tương ứng biến mất ở lần đọc `getMyPermissions` kế tiếp (F143-AC-05, F143-AC-11).
- NẾU màn của feature khác chưa áp dụng mẫu, THÌ vẫn hiện đúng như trước (thay đổi chỉ cộng thêm).

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-CMS-009 | Một portal 5 workspace: shell có nhóm menu, đổi workspace, tìm nhanh, trang chủ workspace, mẫu trang chung | [ADMIN_PORTAL §1.3](../../docs/04-admin-portal/ADMIN_PORTAL.md#13-information-architecture-bố-cục-chung) |
| FR-CMS-010 | Trang chủ workspace C cho vận hành tenant trong đúng một tenant ("Bắt đầu", số liệu của tenant làm việc) | [ADMIN_PORTAL §1.3](../../docs/04-admin-portal/ADMIN_PORTAL.md#13-information-architecture-bố-cục-chung) |
| FR-CMS-012 | Menu, lối tắt, tìm nhanh và bước "Bắt đầu" chỉ hiện theo `getMyPermissions` | [ADMIN_PORTAL §2.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#27-danh-mục-menuaction-và-bậttắt-adr-0090) |
| FR-CMS-018 | Nhóm điều hướng phủ đúng một lần mọi menu của danh mục; danh mục không đổi | [ADMIN_PORTAL §2.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#27-danh-mục-menuaction-và-bậttắt-adr-0090) |
| FR-CMS-003 | "Bắt đầu" của Content Studio dẫn tới soạn chương trình, câu hỏi, bài học | [ADMIN_PORTAL §3.2](../../docs/04-admin-portal/ADMIN_PORTAL.md#32-content-management-82) |
| FR-LMS-002 | Bước "giao bài đầu tiên" dẫn tới trình giao bài có sẵn | [SCHOOL_LMS](../../docs/04-admin-portal/SCHOOL_LMS.md) |
| FR-LMS-011 | 4 số liệu chính của School Learning Dashboard trên trang chủ workspace C | [SCHOOL_LMS §8](../../docs/04-admin-portal/SCHOOL_LMS.md#8-school-learning-dashboard) |

### Key Entities

- **Nhóm điều hướng (NavGroup)**: khóa, nhãn i18n, icon, danh sách khóa menu của danh mục theo workspace — trình bày ở portal, không lưu server.
- **Tùy chọn người dùng (UserPreference, F050)**: thêm `siderCollapsed` (sidebar thu gọn); danh sách "Bắt đầu" đã ẩn lưu theo người xem (`ew.portal.onboarding.<user>.<workspace>`), không có dữ liệu nghiệp vụ, không token.
- **Bước bắt đầu (OnboardingStep)**: khóa, nhãn, action xem cần bật, menu đích, trạng thái `done` / `todo` / `unknown` suy ra từ API — không lưu.

### Tham số

| Tham số (CONFIG_DEFAULTS) | Dùng để |
|---|---|
| — | Không có tham số CONFIG_DEFAULTS mới; khoảng thời gian của 4 số liệu chính dùng mặc định sẵn có của dashboard (`defaultRange`, F056: 7 ngày gần nhất) |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Không business logic trong component: trạng thái "Bắt đầu" suy ra trong hook/model thuần, component chỉ hiển thị | AGENTS R1 |
| Chỉ Ant Design 5 + token `design/admin-tokens`; không hardcode màu/font/cỡ/khoảng cách; không dùng phong cách/component game | AGENTS R32 · ADR-0047 · NFR-MAINT-007 |
| Một portal, workspace chunk lazy-load giữ nguyên; bundle khởi đầu không chứa mã workspace (`check-chunks`) | ADR-0027 · FR-CMS-011 |
| Ẩn menu/bước/lối tắt chỉ là tiện ích hiển thị; backend vẫn phân quyền mọi request | AGENTS R7 · AGENTS R20 |
| Không số giả, không tiến độ giả; MOCK chỉ trong test/story, gắn nhãn | AGENTS R17 |
| Không dark pattern: không đếm ngược, không ép hoàn thành, ẩn hướng dẫn được bất cứ lúc nào | AGENTS R19 |
| WCAG 2.1 AA, bàn phím, phóng to 200% không vỡ | NFR-A11Y-003 · [DESIGN_SYSTEM §4.5](../../docs/05-ux/DESIGN_SYSTEM.md#45-accessibility) |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: Từ trang chủ workspace C, người dùng mới tới được màn "Giao bài" trong ≤ 2 lần bấm (lối tắt hoặc bước "Bắt đầu"), hoặc 1 lần Ctrl+K + gõ + Enter.
- **SC-002**: Không nhãn menu nào bị cắt chữ ở sidebar đầy đủ (bề rộng ≥ 1280 px) trong 5 workspace với nhãn tiếng Việt.
- **SC-003**: axe 0 lỗi serious/critical trên shell, trang chủ 5 workspace, hộp tìm nhanh ở sáng và tối; `make design-tokens-check` 0 cặp dưới AA.
- **SC-004**: Ảnh trước/sau cùng màn (MOCK) cho 14 màn chính, owner duyệt.

## Ngoài phạm vi

- Billing, gói giá, nâng cấp gói, thanh toán, bất kỳ luồng tiền nào (quyết định riêng của owner).
- Tìm kiếm dữ liệu toàn portal (học sinh, câu hỏi, tenant…) và phím `G W` — cần API tìm kiếm; ADMIN_PORTAL §1.3 giữ mô tả đích.
- Liên kết tài liệu hướng dẫn/hotline ngoài portal (chờ owner cung cấp URL).
- Đổi danh mục menu (ADR-0090), đổi backend/API, đổi màn đăng nhập (F051), đổi giao diện game.
- Áp mẫu trang cho mọi màn còn lại của workspace A, B, D, E — làm dần ở feature của từng màn.
- Nội dung đã hoãn của version này (deferred — ADR-0082).

## Assumptions

- `listTenantUsers` hỗ trợ lọc `user_type` (`student`/`staff`) như spec OpenAPI hiện hành; tenant có học sinh từ SIS/CSV được tính là "đã đưa học sinh vào".
- Màn hình đích của các bước đã tồn tại (F052, F055, F053) — feature này không thêm màn nghiệp vụ.
- Ảnh trước/sau chụp trên portal chạy với MOCK backend trong trình duyệt (R17), không cần stack thật; baseline visual E2E trên stack thật (F055/F056 @visual) cập nhật khi chạy stack ở lượt kế tiếp [Proposed].
