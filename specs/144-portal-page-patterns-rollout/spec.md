# Feature Specification: F144 — Áp mẫu trang và trạng thái của F143 cho các màn còn lại của workspace A, B, D, E

**Feature Branch**: `144-portal-page-patterns-rollout` · **Created**: 2026-12-05 · **Status**: Done · **Module**: `src/cms/frontend` (`apps/portal`) · **Mốc**: M5 · **Phụ thuộc**: F143 (mẫu trang `PageHeader`/`ListToolbar`, `EmptyState`), F053/F054/F058/F066 (màn workspace B), F057/F059/F122/F035 (màn workspace D), F079/F082/F108/F142 (màn workspace A), F080/F122 (màn workspace E)
**Input**: Owner (2026-12-04/05): "làm giao diện CMS/LMS theo hướng thương mại, mô hình SaaS dành cho giáo dục dễ sử dụng"; F143 "Ngoài phạm vi": "Áp mẫu trang cho mọi màn còn lại của workspace A, B, D, E — làm dần ở feature của từng màn"; owner giao quyết định ("chốt hết"). FR nguồn (dùng lại của F143): FR-CMS-009, FR-CMS-012, FR-CMS-018, NFR-A11Y-003, NFR-I18N-001, NFR-I18N-003, NFR-MAINT-007. Quy tắc sở hữu: [DESIGN_SYSTEM §4.3](../../docs/05-ux/DESIGN_SYSTEM.md#43-mẫu-màn-hình) (mẫu trang, trạng thái), [ADMIN_PORTAL §1.3](../../docs/04-admin-portal/ADMIN_PORTAL.md#13-information-architecture-bố-cục-chung) (bố cục chung).

## Clarifications

### Session 2026-12-05 (speckit.clarify — [Confirmed — owner "chốt hết"]: phương án an toàn nhất)

- Q: Những màn nào thuộc phạm vi? → A: Mọi màn gắn với một menu của danh mục (ADR-0090) ở workspace A (Game Operations Console), B (Soạn nội dung học tập), D (Quản trị nền tảng), E (Game Live Operations) — kể cả menu còn màn chờ (Người chơi, Party & nhóm, Lịch trực, Sự cố) — và màn con mở từ chúng (tạo/sửa một mục, nhập tệp, lịch sự kiện, thư viện GIF, nhiệm vụ duyệt). Workspace C đã áp ở F143 nên không đổi, trừ khi một component dùng chung thay đổi. [Confirmed — owner "chốt hết"]
- Q: Câu mô tả ngắn dưới tiêu đề lấy ở đâu? → A: Mỗi menu của A, B, D, E có **một** câu mô tả vi/en trong một file dịch riêng của portal (`pageDescription.<workspace>.<menu>`), shell truyền xuống màn của menu đó; test so với danh mục nên menu mới thiếu mô tả thì test fail. Mô tả cũ nằm rải rác (Tenant, danh sách nội dung, Mô phỏng, Chấm lại) chuyển về file này, không lặp. Không đổi danh mục menu. [Confirmed — owner "chốt hết"]
- Q: Thao tác chính của trang đặt ở đâu? → A: Bên phải tiêu đề trong `PageHeader` (tối đa một nút chính, nút phụ đứng trước) — vd. "Tạo …" của màn cấu hình game, "Tạo hoạt động", "Tải lên", "Áp biện pháp", "Xuất tệp dịch". Thao tác của danh sách (duyệt hàng loạt) ở cuối `ListToolbar`. [Confirmed — owner "chốt hết"]
- Q: Danh sách trống hiện gì? → A: `EmptyState` gọn trong bảng: tiêu đề nói rõ điều gì chưa có (theo màn), một câu gợi ý, và **đúng một** hành động khi action tạo/tải lên tương ứng đang `enabled` (không có nút khi action bị cấm/tắt hoặc màn hình chỉ đọc). Chữ chung "Không có dữ liệu" không còn ở các bảng chính của A, B, D, E. [Confirmed — owner "chốt hết"]
- Q: Menu còn màn chờ hiện gì? → A: `PageHeader` + `EmptyState` không có nút: "Màn hình này chưa có trong bản phát hành" và câu mô tả chỉ nơi làm việc thay thế theo ADMIN_PORTAL §1.2 (vd. Người chơi → tra cứu tài khoản ở Quản trị nền tảng; Sự cố → cảnh báo + runbook). [Confirmed — owner "chốt hết"]
- Q: Đổi chữ tiếng Anh còn sót tới đâu? → A: Nhãn tiếng Việt còn tiếng Anh trên các màn A, B, D, E đổi sang tiếng Việt theo [GLOSSARY](../../docs/00-overview/GLOSSARY.md): menu "Game Dashboard" → "Tổng quan game", "Challenge Builder" → "Thử thách", "Achievement" → "Thành tựu", "Live dashboard" → "Giám sát trực tiếp", "Game Analytics" → "Phân tích game", "Sanction" → "Biện pháp xử lý", "Lịch trực on-call" → "Lịch trực vận hành"; nút/tiêu đề "Publish" của danh mục từ nhạy cảm → "Xuất bản", "Áp sanction" → "Áp biện pháp", "Event Builder — sự kiện mới" → "Tạo sự kiện mới", "Preview Godot Web" → "Xem trước Godot Web", "Challenge & boss" → "Thử thách & boss", "Import trường (CSV)" → "Nhập trường từ CSV", tab "Permission catalog" → "Danh mục quyền". Giữ nguyên tên workspace A, E (F143), thuật ngữ đã có trong GLOSSARY dùng nguyên dạng (Quest, Boss, Role, Template, Tenant, NPC…), bản tiếng Anh, khóa dịch và danh mục. Test và kịch bản E2E dùng nhãn cũ sửa cùng thay đổi. [Confirmed — owner "chốt hết"]
- Q: Màn chỉ đọc hoặc dạng bảng điều khiển (Tổng quan game, Giám sát trực tiếp, Phân tích game, Cấu hình hệ thống…) có cần `ListToolbar`? → A: Không; chỉ màn có bộ lọc/tìm kiếm phía trên một danh sách mới dùng `ListToolbar`. Mọi màn đều dùng `PageHeader`. [Confirmed — owner "chốt hết"]
- Q: Billing, gói giá, tìm dữ liệu toàn portal, đổi màn đăng nhập, đổi giao diện game? → A: Không — như F143. [Confirmed — owner "chốt hết"]

### Session 2026-12-06 (điều phối viên duyệt ảnh sau — [Confirmed — owner "chốt hết"])

- Q: Ảnh 390 px cho thấy bảng của workspace D làm cả trang cuộn ngang, form lọc nhiều trường (Nhật ký, Hoạt động đăng nhập, gán role) tràn ra ngoài, màn con cần màn hình lớn mất tiêu đề, chip id thô ở Thùng rác và lịch sử công tắc? → A: **Sửa trong F144** (thuộc F144-AC-04, F144-AC-05): mọi bảng của D cuộn ngang trong khung bảng (`scroll.x`), form lọc xếp dọc dưới 768 px, màn "Cần màn hình lớn hơn" vẫn có đầu trang một `h1`, người xóa/người đổi công tắc hiện nhãn ngắn `IdLabel` (F143-AC-23). Màn Giám sát trực tiếp, Phân tích game, Tích hợp không chụp được trên MOCK trình duyệt (MOCK chung trả trang rỗng cho API dạng đối tượng) — đầu trang của chúng kiểm bằng Vitest với MOCK riêng (R17).
- Q: Lượt duyệt ảnh thứ hai thấy: Ngân hàng câu hỏi chưa lọc gì đã hiện "Không có nội dung phù hợp bộ lọc." kèm nút "Tạo mới"; "Chưa có Chương truyện nào"/"Tạo Chương truyện" viết hoa tên loại giữa câu; nhãn nhóm sidebar "Tiến trình & phần thưởng" chạm mũi tên ở 1280 px? → A: **Sửa trong F144** (F144-AC-07, F144-AC-08): danh sách trống khi **chưa lọc** có tiêu đề "Chưa có … nào" + đúng một hành động (khi action bật); khi **đang lọc** có tiêu đề "Không có … phù hợp bộ lọc" và không nút (không thêm link "Xóa bộ lọc" — spec không có). "Đang lọc" = có bộ lọc người dùng chọn khác mặc định; giá trị mặc định ("Mọi tenant", "Mọi người xử lý", "Chỉ đang hiệu lực", danh sách chọn rỗng) không tính. Áp cho mọi danh sách A, B, D, E có bộ lọc (Ngân hàng câu hỏi/Bộ câu hỏi/Bài học/Ma trận đề, Tenant, Role, Người dùng, Gán role, Bật/tắt menu & action, Danh mục trường, Kết nối SIS, Hàng đợi case, Biện pháp xử lý, Thư viện GIF — thư viện GIF cũng chuyển bộ lọc vào `ListToolbar`, nút "Tải GIF lên" lên đầu trang). Tên loại đặt giữa câu dùng dạng trong câu của file dịch (`gameOps.typeInline`, `content_studio.activity.typesInline`, `content_studio.contentTypeInline`): viết thường chữ đầu trừ từ viết tắt (NPC, XP, GIF), tiếng Anh số ít — "Tạo chương truyện", "Chưa có hội thoại NPC nào", "Tạo bài trắc nghiệm"; nhãn tab/cột giữ dạng viết hoa. Nhãn nhóm sidebar co lại, cắt "…" + tooltip, cách mũi tên một khoảng token. [Confirmed — owner "chốt hết"]

## User Scenarios & Testing *(bắt buộc)*

### User Story 1 — Mọi màn có cùng đầu trang: tiêu đề, một câu mô tả, nút chính bên phải (Priority: P1) 🎯 MVP

Chị Hà (Game Designer) mở "Quest, chương truyện", "Thử thách", "Duyệt & publish": mỗi màn có cùng đầu trang — tên menu, một câu giải thích màn dùng để làm gì, nút "Tạo …" ở bên phải. Anh Tùng (System Admin) mở "Nhật ký toàn hệ thống", "Thùng rác", "Bật/tắt menu & action": cùng bố cục đó. Chị Mai (Safety Moderator) mở "Hàng đợi case kiểm duyệt", "Biện pháp xử lý": cùng bố cục, nút "Áp biện pháp" bên phải.

**Why this priority**: Học một lần dùng mọi nơi là lời hứa của F143; các màn platform hiện còn tiêu đề rời rạc, không mô tả (FR-CMS-009).

**Independent Test**: Vitest portal (MOCK backend R17) mở từng menu của A, B, D, E: đúng một `h1` (tên menu) trong `PageHeader`, có câu mô tả; nút chính đúng quyền. Test i18n: mọi menu của A, B, D, E trong danh mục có mô tả vi + en.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F144-AC-01 | KHI người dùng mở màn của một menu thuộc workspace A, B, D hoặc E, Portal PHẢI hiện `PageHeader` của `ops-ui` với đúng một `h1` là nhãn menu của danh mục và một câu mô tả ngắn bằng tiếng Việt dễ hiểu (tiếng Anh khi đổi ngôn ngữ) | FR-CMS-009 · [DESIGN_SYSTEM §4.3](../../docs/05-ux/DESIGN_SYSTEM.md#43-mẫu-màn-hình) | TC-UI-006 |
| F144-AC-02 | Mỗi menu của workspace A, B, D, E trong danh mục (ADR-0090) PHẢI có câu mô tả ở cả `vi` và `en`; NẾU danh mục có menu của các workspace này chưa có mô tả, THÌ test của portal PHẢI fail | FR-CMS-018 · NFR-I18N-001 | TC-UI-003 |
| F144-AC-03 | Ở NƠI màn có thao tác chính của trang (tạo, tải lên, áp biện pháp, xuất/nhập tệp dịch), nút đó PHẢI nằm ở vùng hành động bên phải của `PageHeader` (tối đa một nút chính) và PHẢI chỉ hiện khi action tương ứng đang `enabled` | FR-CMS-012 · ADR-0090 | — |
| F144-AC-04 | Màn con mở từ menu A, B, D, E (tạo cấu hình game, tạo sự kiện, lịch sự kiện, thư viện GIF, nhập câu hỏi, nhiệm vụ duyệt nội dung, chi tiết case) PHẢI dùng `PageHeader` với đúng một `h1` | FR-CMS-009 · NFR-A11Y-003 | TC-UI-006 |

---

### User Story 2 — Bộ lọc gọn trên một thanh (Priority: P2)

Trên "Video, audio, media", "Duyệt và xem trước", "Nhật ký toàn hệ thống", "Biện pháp xử lý", bộ lọc và ô tìm nằm trên một thanh phía trên bảng, thao tác của danh sách (duyệt hàng loạt) ở cuối thanh; màn hẹp thì thanh xuống dòng, không cuộn ngang.

**Why this priority**: Cùng vị trí bộ lọc giúp tìm nhanh; làm sau đầu trang.

**Independent Test**: Vitest: màn có bộ lọc có `role="toolbar"` với nhãn tiếng Việt chứa các bộ lọc; ảnh MOCK 390/1280 px không cuộn ngang.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F144-AC-05 | Ở NƠI màn của workspace A, B, D, E có bộ lọc hoặc ô tìm kiếm phía trên một danh sách, chúng PHẢI nằm trong `ListToolbar` (`role="toolbar"` có nhãn tiếng Việt), thao tác của danh sách PHẢI ở cuối thanh, và trang PHẢI không cuộn ngang ở 390, 1280 px | FR-CMS-009 · NFR-I18N-003 · [DESIGN_SYSTEM §4.3](../../docs/05-ux/DESIGN_SYSTEM.md#43-mẫu-màn-hình) | TC-UI-004 |
| F144-AC-06 | Danh sách áp mẫu PHẢI giữ quy tắc phân trang của ADMIN_PORTAL §1.6 (bảng đọc theo trang từ server, "Tải thêm"/"Xem thêm"; dropdown tải mọi trang và tìm được) — không đổi truy vấn, `limit` hay cách tải trang | [ADMIN_PORTAL §1.6](../../docs/04-admin-portal/ADMIN_PORTAL.md#16-danh-sách-bảng-và-dropdown-quy-tắc-phân-trang) | — |

---

### User Story 3 — Danh sách trống nói rõ điều gì chưa có và việc tiếp theo (Priority: P2)

Lần đầu mở "Quest, chương truyện" chưa có quest nào, chị Hà thấy "Chưa có quest nào" và nút "Tạo quest" (vì chị có quyền soạn); người chỉ có quyền xem thấy cùng câu nhưng không có nút. "Duyệt & publish" trống thì thấy "Không có bản nào chờ duyệt". Menu chưa có màn ("Người chơi") nói rõ chưa có trong bản phát hành và chỉ nơi làm thay.

**Why this priority**: Màn trống là nơi người mới bỏ cuộc (F143 US3); chữ chung "Không có dữ liệu" không chỉ việc tiếp theo.

**Independent Test**: Vitest với MOCK danh sách rỗng: `EmptyState` có tiêu đề riêng của màn; có đúng một nút khi action bật, không nút khi action tắt; menu màn chờ có `PageHeader` + `EmptyState` không nút.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F144-AC-07 | KHI danh sách chính của một màn workspace A, B, D, E không có dòng nào, Portal PHẢI hiện `EmptyState` với tiêu đề nói rõ điều gì chưa có ở màn đó và một câu gợi ý, thay cho chữ chung "Không có dữ liệu" | [DESIGN_SYSTEM §4.3](../../docs/05-ux/DESIGN_SYSTEM.md#43-mẫu-màn-hình) · NFR-A11Y-003 | TC-UI-006 |
| F144-AC-08 | Ở NƠI màn có thao tác tạo/tải lên/áp dụng cho danh sách đó, `EmptyState` PHẢI có đúng một hành động khi action tương ứng đang `enabled` và PHẢI không có nút khi action bị cấm hoặc tắt | FR-CMS-012 · ADR-0090 | — |
| F144-AC-09 | KHI người dùng mở menu chưa có màn trong bản phát hành (Người chơi, Party & nhóm, Lịch trực vận hành, Sự cố), Portal PHẢI hiện `PageHeader` (tên menu + mô tả nơi làm thay theo ADMIN_PORTAL §1.2) và `EmptyState` "Màn hình này chưa có trong bản phát hành" không có nút | [ADMIN_PORTAL §1.2](../../docs/04-admin-portal/ADMIN_PORTAL.md#12-admin-portal-5-workspace-adr-0027-mục-7-master-prompt-tái-cấu-trúc-16) | — |

---

### User Story 4 — Chữ tiếng Việt dễ hiểu, token, AA (Priority: P3)

Nhãn menu và nút trên các màn platform là tiếng Việt thông dụng ("Tổng quan game", "Biện pháp xử lý", "Xuất bản"); mọi màn đạt AA ở sáng/tối.

**Why this priority**: Hoàn thiện cảm giác sản phẩm thương mại; rủi ro thấp.

**Independent Test**: Test i18n: danh sách nhãn đổi chữ không còn chuỗi tiếng Anh, khóa đủ vi/en; ESLint/stylelint 0 vi phạm; axe mock-ui 0 serious/critical trên màn đại diện của A, B, D, E ở sáng/tối.

**Acceptance Criteria (EARS)**:

| Mã | Tiêu chí | Nguồn | TC |
|---|---|---|---|
| F144-AC-10 | Nhãn tiếng Việt trong danh sách đổi chữ (Clarifications) PHẢI là tiếng Việt theo GLOSSARY; tên workspace A, E, thuật ngữ GLOSSARY, bản tiếng Anh và khóa dịch PHẢI giữ nguyên | NFR-I18N-001 · [GLOSSARY](../../docs/00-overview/GLOSSARY.md) | TC-UI-003 |
| F144-AC-11 | Mọi chuỗi mới PHẢI qua i18n `vi`/`en` (khóa đủ hai ngôn ngữ) và mọi màu/cỡ/khoảng cách mới PHẢI lấy từ token (ESLint/stylelint 0 vi phạm) | NFR-MAINT-007 · AGENTS R32 | TC-UI-003 |
| F144-AC-12 | Các màn đã áp mẫu PHẢI đạt WCAG 2.1 AA: axe 0 lỗi serious/critical trên màn đại diện của A, B, D, E ở sáng và tối (MOCK), mỗi trang một `h1`, landmark/nhãn thanh lọc có tên | NFR-A11Y-003 | TC-UI-006 |

### Edge Cases

- NẾU màn có nhiều tab (Người dùng & phân quyền, Danh mục, Tích hợp, Gán và clone), THÌ chỉ trang có một `h1` + mô tả; bảng trong tab dùng `ListToolbar`/`EmptyState` như danh sách thường (F144-AC-01, F144-AC-05, F144-AC-07).
- NẾU loại cấu hình game chưa được module game phục vụ, THÌ màn vẫn hiện đầu trang + thông báo như cũ, không hiện bảng hay nút tạo (F144-AC-01).
- NẾU người dùng ở màn hình nhỏ chỉ đọc (Tenant, bảng D < 768 px), THÌ nút chính và hành động trong `EmptyState` không hiện (F144-AC-03, F144-AC-08).
- NẾU danh sách trống vì bộ lọc người dùng chọn (khác giá trị mặc định), THÌ tiêu đề `EmptyState` nói "Không có … phù hợp bộ lọc" và không có nút tạo; NẾU chưa lọc gì, THÌ tiêu đề "Chưa có … nào" + đúng một hành động khi action bật (F144-AC-07, F144-AC-08).
- NẾU feature khác thêm menu mới vào A, B, D, E, THÌ test mô tả (F144-AC-02) báo thiếu cho tới khi có mô tả vi/en.

## Requirements *(bắt buộc)*

### Functional Requirements

| FR (PRD) | Phần feature này làm | Tài liệu sở hữu quy tắc |
|---|---|---|
| FR-CMS-009 | Một portal 5 workspace: cùng mẫu đầu trang, thanh lọc, trạng thái trống ở mọi màn của A, B, D, E | [DESIGN_SYSTEM §4.3](../../docs/05-ux/DESIGN_SYSTEM.md#43-mẫu-màn-hình), [ADMIN_PORTAL §1.3](../../docs/04-admin-portal/ADMIN_PORTAL.md#13-information-architecture-bố-cục-chung) |
| FR-CMS-012 | Nút chính và hành động của trạng thái trống chỉ hiện theo `getMyPermissions` (action `enabled`) | [ADMIN_PORTAL §2.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#27-danh-mục-menuaction-và-bậttắt-adr-0090) |
| FR-CMS-018 | Mỗi menu của danh mục ở A, B, D, E có mô tả; danh mục không đổi | [ADMIN_PORTAL §2.7](../../docs/04-admin-portal/ADMIN_PORTAL.md#27-danh-mục-menuaction-và-bậttắt-adr-0090) |

### Key Entities

- **Mô tả trang (pageDescription)**: một câu vi/en theo khóa menu của danh mục (`pageDescription.<workspace>.<menu>`) — chuỗi dịch của portal, không lưu server, không phải contract.

### Tham số

| Tham số (CONFIG_DEFAULTS) | Dùng để |
|---|---|
| — | Không có tham số CONFIG_DEFAULTS mới |

### Ràng buộc phi chức năng

| Ràng buộc | Nguồn |
|---|---|
| Chỉ trình bày: không đổi API, backend, DB, danh mục menu (ADR-0090), màn đăng nhập, giao diện game | AGENTS R1 · ADR-0090 |
| Chỉ Ant Design 5 + token `design/admin-tokens`; không hardcode màu/font/cỡ/khoảng cách | AGENTS R32 · ADR-0047 · NFR-MAINT-007 |
| Ẩn nút chỉ là tiện ích hiển thị; backend vẫn phân quyền mọi request | AGENTS R7 · AGENTS R20 |
| Không số giả; MOCK chỉ trong test/ảnh, gắn nhãn | AGENTS R17 |
| Giữ quy tắc phân trang bảng/dropdown | [ADMIN_PORTAL §1.6](../../docs/04-admin-portal/ADMIN_PORTAL.md#16-danh-sách-bảng-và-dropdown-quy-tắc-phân-trang) |
| WCAG 2.1 AA, bàn phím, phóng to 200% không vỡ | NFR-A11Y-003 · [DESIGN_SYSTEM §4.5](../../docs/05-ux/DESIGN_SYSTEM.md#45-accessibility) |

## Success Criteria *(bắt buộc)*

### Measurable Outcomes

- **SC-001**: 100% menu của workspace A, B, D, E có `PageHeader` một `h1` + mô tả vi/en (test so với danh mục).
- **SC-002**: Không bảng chính nào của A, B, D, E còn chữ chung "Không có dữ liệu" khi trống.
- **SC-003**: axe 0 lỗi serious/critical trên màn đại diện của A, B, D, E ở sáng và tối (MOCK).
- **SC-004**: Ảnh trước/sau (MOCK) sáng/tối, 1280 px và điện thoại cho các màn đổi, điều phối viên duyệt thay owner.

## Ngoài phạm vi

- Billing, gói giá, nâng cấp gói, thanh toán.
- Tìm kiếm dữ liệu toàn portal; đổi danh mục menu (ADR-0090), đổi backend/API, màn đăng nhập, giao diện game.
- Workspace C (đã áp ở F143), trừ component dùng chung.
- Đổi bố cục bên trong trình soạn (editor câu hỏi, Activity Builder, builder game, wizard clone) — chỉ đầu trang.
- Nội dung đã hoãn của version này (deferred — ADR-0082).

## Assumptions

- Màn đích đã tồn tại (F053–F059, F066, F079, F080, F082, F108, F122, F142, F035); feature này không thêm màn nghiệp vụ.
- Ảnh trước/sau chụp trên portal chạy với MOCK backend trong trình duyệt (R17); baseline `@F122-mock` ghi lại có chủ đích sau khi xem ảnh; baseline `@visual` trên stack thật không đổi vì màn của C/Activity Builder không đổi [Proposed: kiểm lại ở lượt chạy stack kế tiếp].
