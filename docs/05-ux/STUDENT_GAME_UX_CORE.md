# UX màn hình học sinh — Core (S01–S07)

> Trạng thái: Draft · Phiên bản: 1.7 · Owner: UX/UI Designer + Game Director · Cập nhật: 2026-12-06 (S03: QuestTracker trên điện thoại nằm trên vùng nhân vật; hộp thông báo rỗng không nhắc bài giao khi F141 tắt) · 2026-12-03 (S03: toast tránh cột trái/thanh trên/cột phải) · 2026-11-29 (F141: S03 ẩn mọi lối vào "Nhà trường giao" khi cờ tenant tắt) · 2026-11-29 (F135/F136 phone polish: S01c/S01d/S01e hai cột, một "Đọc to" mỗi bước, "Đọc mã", lỗi ở đầu bước, nhãn cạnh ô trên điện thoại) · 2026-11-28 (F135: S01 nút "Tạo tài khoản", S01c đăng ký, S01d mã khôi phục, S01e quên mật khẩu — ADR-0104; F136: S02 bước Tên có ô gõ nickname + gợi ý — ADR-0105) · 2026-11-28 (F110: S06 §6b màn boss trong client — thẻ boss, arena 2D, đóng góp chỉ ✓/đồng hồ, kết quả) · 2026-11-27 (F102: S03 `PartyChip` = PartyHud, lời mời party dùng `InvitationToast`) · 2026-11-27 (F123: S03 §6c chuông có số chưa đọc, toast thông báo, hộp thông báo) · 2026-11-26 (F069: S03 §6b bảng XP + chip Xu + menu "Thêm", S06 §6a thử thách solo, S07 §6a thẻ ăn mừng gộp cấp) · 2026-11-26 (F097: S02 §6a sân khấu xem trước lớn + bàn xoay, mẫu là ô hình, màu là chấm tròn) · 2026-11-26 (F096 student UX pass 1: màn chờ/thông báo trước thế giới mang nhận diện EduWorld, S01 nút "Hủy" sau 10 s + thông điệp 503, S03 camera, nút HUD icon + chữ, Mây hướng dẫn lần đầu, thẻ "Việc tiếp theo", S04 bảng hình có icon + tên) · 2026-11-24 (S01: bố cục ba cột cụ thể của form, kích thước theo token, ngôn ngữ dạng chip VI/EN, hiện/ẩn mật khẩu bằng icon, thông báo có icon, Mây chào — owner báo giao diện vỡ) · 2026-11-24 (ADR-0101: bỏ Windows, client chỉ Web/Android/iOS) · 2026-11-17 (S01: màn "Tiếp tục là <nickname>?" khi tự vào lại, máy dùng chung, màn giờ giới nghiêm ADR-0078; bỏ đăng nhập QR/PIN — ADR-0076 Rejected) · 2026-11-16 (ADR-0083, ADR-0086)
> Liên quan: [STUDENT_GAME_UX (quy ước chung)](STUDENT_GAME_UX.md) · [ADR-0083](../adr/ADR-0083-dang-nhap-game-va-tao-game-session-tach-biet.md) · [ADR-0086](../adr/ADR-0086-giu-phien-game-bang-refresh-token.md) · [DESIGN_SYSTEM §5](DESIGN_SYSTEM.md#5-game-design-system-godot-3d) · [ADR-0056](../adr/ADR-0056-game-song-ngu-viet-anh.md) · [ADR-0057](../adr/ADR-0057-chay-tren-may-tam-trung-hang-thiet-bi-va-ngan-sach-hieu-nang.md) · [PERFORMANCE_BUDGET](../08-game-client/PERFORMANCE_BUDGET.md)

## Mục đích và phạm vi

Đặc tả UX chi tiết 7 màn cốt lõi của học sinh: S01 Đăng nhập, S02 Tạo avatar lần đầu, S03 Main Hub HUD, S04 World map, S05 Quest journal, S06 Challenge/Boss, S07 Level-up. Mọi màn tuân theo quy ước chung (nền tảng, HUD, điều khiển, song ngữ, hiệu năng, trạng thái, trợ năng, mẫu đặc tả) trong [STUDENT_GAME_UX](STUDENT_GAME_UX.md); tài liệu này không lặp lại các quy ước đó. Nghiệp vụ (quy tắc, tham số) thuộc tài liệu nghiệp vụ được link ở từng màn.

Ký hiệu grade band: `g1_3`, `g4_5`, `g6_9` (`g6_7`, `g8_9` dùng chung bố cục, khác mật độ theo [DESIGN_SYSTEM §5.2](DESIGN_SYSTEM.md#52-mật-độ-theo-grade-band)).

---

## S01 — Đăng nhập

**1. Mục đích.** Đưa học sinh vào game bằng **username + password** do EduWorld cấp (ADR-0063), chọn ngôn ngữ (ADR-0056), xác nhận khi tài khoản đang dùng trên thiết bị khác (ADR-0031). **Trên thiết bị cá nhân, phiên đăng nhập được giữ** (refresh token trong kho bảo mật của hệ điều hành, [ADR-0086](../adr/ADR-0086-giu-phien-game-bang-refresh-token.md)): mở lại game khi phiên còn hạn (idle 7 ngày, tối đa 30 ngày) thì hiện màn **"Tiếp tục là <nickname>?"** rồi vào game, **không hiện form** (mọi nền tảng, [Confirmed — Technical Architect 2026-11-17]); phiên hết hạn/bị thu hồi, học sinh đã bấm Đăng xuất hoặc "Không phải tôi", bản Web hoặc máy dùng chung (`shared_device`) → hiện form và nhập mật khẩu. PC phòng máy chơi bản Web nên luôn hiện form khi mở lại (không có bản Windows, [ADR-0101](../adr/ADR-0101-bo-windows-khoi-nen-tang-client-release-1-0.md)). Không có checkbox "Ghi nhớ đăng nhập" — việc giữ phiên do loại thiết bị quyết định; vẫn có "Nhớ tên đăng nhập". **Học sinh không chọn trường**: sau khi đăng nhập thành công, backend tự xác định tenant theo membership (ADR-0063 mục 3) — 1 tenant → vào thẳng; nhiều tenant → chọn **sau** đăng nhập; không thuộc tenant chung và không thuộc tenant SIS nào → không cho đăng nhập (`ACCOUNT_NOT_PROVISIONED`).

QR lớp + PIN, thẻ QR, mật khẩu hình ảnh **không làm** (ADR-0076 Rejected 2026-11-17); học sinh lớp 1–3 dùng username/mật khẩu ngắn do trường in phát và màn "Tiếp tục là…" trên thiết bị cá nhân để giảm số lần gõ. Mã thiết bị, SSO Google/Microsoft qua email trường và ô "Nhập mã trường" ngoài Release 1.0 (ADR-0063 mục 1) — không hiển thị trên UI; thiết kế giữ ở mục "Mở rộng sau" của [KEYCLOAK_SSO §8](../09-identity/KEYCLOAK_SSO.md).

**2. Người dùng & khối.** Mọi học sinh; nhân sự nhà trường và vận hành bị chặn bằng thông điệp `GAME_ACCESS_STUDENT_ONLY`.

**3. Điểm vào / ra.** Vào: mở ứng dụng khi không có phiên đã lưu (lần đầu, Web, máy dùng chung), sau khi bấm **Đăng xuất** (Cài đặt → Tài khoản, [STUDENT_GAME_UX_SOCIAL §10](STUDENT_GAME_UX_SOCIAL.md#10-cài-đặt)), phiên hết hạn/bị thu hồi (kể cả khi tự vào lại thất bại), bị đăng xuất do thiết bị khác. Mở ứng dụng khi còn phiên đã lưu → màn chờ "Đang vào lớp…" → màn **S01b "Tiếp tục là <nickname>?"** → S02/S03, không qua form. Ra: S02 (chưa có avatar) hoặc S03.

Màn là **một form vẽ bằng Godot** (ADR-0068): logo, chọn ngôn ngữ, ô tên đăng nhập, ô mật khẩu (ẩn ký tự, nút hiện/ẩn), nút "Đăng nhập", ô "Nhớ tên đăng nhập trên máy này", dòng "Quên mật khẩu?" (mở lựa chọn: "Dùng mã khôi phục", "Gửi link cho phụ huynh" — cho tài khoản tự đăng ký; "Học sinh của trường: liên hệ nhà trường để đặt lại") và nút phụ **"Tạo tài khoản"** (chỉ khi `getRegistrationTerms.enabled`, [ADR-0104](../adr/ADR-0104-hoc-sinh-tu-dang-ky-trong-game-vao-tenant-chung.md)). Game gửi username/password tới `POST /api/v1/auth/game/login` của module identity (TLS); module identity xác thực với Keycloak. **Không** mở trình duyệt hệ thống, Custom Tabs, `ASWebAuthenticationSession`, WebView hay chuyển ứng dụng; không có trang Keycloak cho học sinh.

Trạng thái con (khớp [GODOT_ARCHITECTURE §5](../08-game-client/GODOT_ARCHITECTURE.md#5-vòng-đời-ứng-dụng)): `CheckVersion` → `ResumingSession` (**chỉ khi** có phiên đã lưu: splash "Đang vào lớp…", gọi `refreshGameToken` `mode=resume`; thành công → `ResumeConfirm` (S01b "Tiếp tục là <nickname>?": "Tiếp tục" → `CreatingSession`; "Không phải tôi" → đăng xuất, xóa phiên đã lưu → `LoginForm`), thất bại xác định → `LoginForm` kèm thông báo, giờ giới nghiêm → `Curfew`) → `LoginForm` → `SigningIn` (đang gọi `/auth/game/login`, có thể xếp hàng) → `TenantChoice` (**chỉ khi** `TENANT_NOT_SELECTED`) → `CreatingSession` (gọi `createGameSession` ngay sau khi có token — đăng nhập không tự tạo phiên chơi, [ADR-0083](../adr/ADR-0083-dang-nhap-game-va-tao-game-session-tach-biet.md)) → `ConfirmTakeover` (chỉ khi `createGameSession` trả 409) → vào game.

**4. Bố cục Web/PC**

```text
Tự vào lại khi còn phiên (thiết bị cá nhân, không có form)
┌───────────────────────────────────────────────────────────────────────────┐
│ (Ảnh minh họa Quảng trường Tia Sáng)                                      │
│                         [Logo EduWorld]                                   │
│                      Đang vào lớp… ◌                                      │
│                                                                           │
│          (sau 5 s chưa xong) [Đăng nhập bằng tài khoản khác]              │
└───────────────────────────────────────────────────────────────────────────┘

S01b — Tiếp tục là <nickname>? (sau khi tự vào lại thành công, mọi nền tảng)
┌───────────────────────────────────────────────────────────────────────────┐
│ (Ảnh minh họa Quảng trường Tia Sáng)                                      │
│                    [Avatar 3D nhỏ của học sinh]                           │
│                  Tiếp tục là MèoXanh42?                                   │
│        [      Tiếp tục      ] (chính)     [ Không phải tôi ]              │
└───────────────────────────────────────────────────────────────────────────┘

Giờ giới nghiêm (21:30–06:30 hoặc khung chặt hơn của trường)
┌───────────────────────────────────────────────────────────────────────────┐
│                [Mây ngủ dưới trăng]                                       │
│      Đã đến giờ nghỉ rồi! EduWorld mở lại lúc 06:30.                     │
│                         [ Đóng ]                                          │
└───────────────────────────────────────────────────────────────────────────┘

Form đăng nhập trong game (một màn duy nhất)
┌───────────────────────────────────────────────────────────────────────────┐
│ (Ảnh minh họa Quảng trường Tia Sáng, tĩnh, có lớp parallax nhẹ)    [VI|EN] │
│                  ┌───────────────────────────────────────┐                │
│                  │          [Logo EduWorld]              │                │
│                  │ Tên đăng nhập                         │                │
│                  │ [ hs.thdemo.000123        ] (điền sẵn) │               │
│                  │ Mật khẩu                              │                │
│                  │ [ ••••••••                     👁 ]   │                │
│                  │ [          Đăng nhập          ] (chính)│               │
│                  │ [✓] Nhớ tên đăng nhập trên máy này    │                │
│                  │ Quên mật khẩu? Liên hệ nhà trường     │                │
│                  │ để đặt lại                            │                │
│                  └───────────────────────────────────────┘                │
│ Phiên bản 1.0.3 · Trợ giúp                                   Mây (NPC) 👋 │
└───────────────────────────────────────────────────────────────────────────┘

Phiên đã hết (sau khi tự vào lại thất bại) — thông báo trên form
│ ⓘ Phiên đăng nhập đã hết, em đăng nhập lại nhé.                        │

Lỗi (ngay dưới ô mật khẩu, ô mật khẩu được xóa)
│ ⚠ Tên đăng nhập hoặc mật khẩu chưa đúng. Nếu nhập sai nhiều lần,      │
│   hãy đợi vài phút rồi thử lại.                                       │

Sau đăng nhập — chỉ khi thuộc nhiều tenant      Hộp xác nhận thiết bị khác
┌──────────────────────────────────┐           ┌──────────────────────────────────┐
│ Em muốn vào trường nào hôm nay?  │           │ Tài khoản đang dùng trên          │
│ ( ) THCS Demo B — Hà Nội  [logo] │           │ "Tablet Android" (lúc 07:42).    │
│ ( ) TH Demo A — Huế       [logo] │           │ Tiếp tục ở đây sẽ đăng xuất máy kia.│
│ (chọn trong 2 phút)              │           │                                  │
│ [Đăng xuất]          [Vào game]  │           │ [Ở lại máy kia]  [Tiếp tục ở đây] │
└──────────────────────────────────┘           └──────────────────────────────────┘
```

**5. Bố cục Mobile** (điện thoại ngang; tablet: cùng bố cục, thẻ rộng 50% màn)

```text
┌──────────────────────────────────────────────────────────────┐
│(minh họa tĩnh)  [Logo]                                [VI|EN]│
│  Mây: "Chào em!"   Tên đăng nhập [ hs.thdemo.000123     ]    │
│                    Mật khẩu      [ ••••••          👁 ]      │
│                    [            Đăng nhập            ]       │
│                    [✓] Nhớ tên đăng nhập · Quên mật khẩu?    │
└──────────────────────────────────────────────────────────────┘
Khi bàn phím ảo mở: form cuộn lên, ẩn minh họa và Mây, nút Đăng nhập luôn thấy.
```

Ô nhập cao ≥ 48 dp (lớp 1–3 ≥ 64 dp); ô mật khẩu dùng `LineEdit` với `secret = true`, bàn phím ảo kiểu mật khẩu (không gợi ý, không tự sửa), tắt sao chép từ ô mật khẩu. Hộp chọn trường sau đăng nhập dùng danh sách thẻ lớn.

**5a. Quy tắc bố cục form (Godot, [Confirmed — owner báo lỗi 2026-11-24, F061 Clarifications Session 2026-11-24]).**

- **Mật độ trước đăng nhập:** chưa biết khối nên form dùng Theme `g1_3` (`eduworld/ui/pre_bootstrap_density`): chữ 24 px, mọi ô nhập, nút, chip ngôn ngữ, ô "Nhớ tên đăng nhập" và nút "Quên mật khẩu?" cao ≥ 64 px ([DESIGN_SYSTEM §5.2](DESIGN_SYSTEM.md#52-mật-độ-theo-grade-band)).
- **Ba cột trong lề màn hình:** trái — logo (Tia Sáng + wordmark "EduWorld"), Mây với bong bóng lời chào (`ui.login.title` + `ui.login.mascot_greeting`, đồng thời là hướng dẫn cho lớp 1–3), phiên bản ở góc dưới; giữa — `LoginCard` căn giữa; phải — chọn ngôn ngữ ở góc trên. Độ rộng thẻ và hai cột lấy từ token `component.form_card.width`/`side_width`; stretch `canvas_items` + `expand` giữ chiều rộng logic ≥ 1280 px nên ba cột luôn vừa (1280×720, 1366×768, 1920×1080, 1024×600, cửa sổ dọc).
- **Thẻ không có tiêu đề riêng** (logo và lời chào của Mây thay); thứ tự: `InfoBanner` (ẩn khi không có), tên đăng nhập, mật khẩu + nút hiện/ẩn, `InlineError` (ẩn khi không có), Đăng nhập, Nhớ tên đăng nhập, Quên mật khẩu? (mở hộp hướng dẫn ngay dưới).
- **Vừa màn hình:** ở 1280×720 logic, thẻ đầy đủ kể cả lỗi dài nhất (sai mật khẩu + gợi ý đợi) không cần cuộn; chỉ khi chữ dài hơn nhiều (pseudo-locale, phóng chữ) thẻ mới cuộn dọc và Mây được ẩn để cột trái không bị cắt. Không có nút/ô nào bị kéo giãn: nút chỉ có icon là hình vuông, ô nhập cao đúng một dòng.
- **Chọn ngôn ngữ:** icon quả địa cầu + hai chip `VI` | `EN` (`ui.login.language_*_short`); chip đang chọn tô nền và có dấu ✓ (không chỉ dựa vào màu), tên đầy đủ "Tiếng Việt"/"English" là tooltip và nhãn trình đọc màn hình.
- **Hiện/ẩn mật khẩu:** nút icon con mắt (vuông, cao bằng ô nhập) bật/tắt; icon đổi mắt ↔ mắt gạch, nhãn trình đọc màn hình và tooltip `ui.login.show_password`/`hide_password`.
- **Thông báo:** `InlineError` nền đỏ nhạt, viền đỏ, icon tam giác "!" và chữ màu chữ chính; `InfoBanner` nền xanh nhạt, icon "i"; cả hai được đọc ngay khi xuất hiện (`accessibility_live`).
- **Đang đăng nhập:** nút Đăng nhập tắt, chữ "Đang vào…" + vòng xoay nhỏ ở đầu nút (đứng yên khi bật giảm chuyển động), hai ô nhập chỉ đọc.
- **Hình nền và nhân vật:** trời ấm, mặt trời, mây, đảo nổi, Tia Sáng và đồi vẽ bằng hình vector từ token `component.backdrop.*`/`component.mascot.*` (không ảnh tải về, tĩnh, nét ở mọi cỡ cửa sổ, [WORLD_DESIGN §11](../01-game-design/WORLD_DESIGN.md#11-art-direction)).

**6. Thành phần.** `ResumeSplash` ("Đang vào lớp…", nút phụ "Đăng nhập bằng tài khoản khác"), `ResumeConfirmCard` (avatar, "Tiếp tục là <nickname>?", nút "Tiếp tục" và "Không phải tôi"), `CurfewNotice` (giờ mở lại), `InfoBanner` (phiên hết), `LoginCard`, `TextField` (username), `PasswordField` (nút hiện/ẩn), `PrimaryButton`, `Checkbox` (nhớ tên), `LanguageToggle`, `InlineError`, `QueueIndicator` ("Đang vào lớp…"), `TenantChoiceList` (sau đăng nhập), `SchoolBadge` (chỉ trong `TenantChoiceList`), `ModalDialog` (takeover, lỗi), `NpcHint` (Mây). Tất cả là UI Godot ([GODOT_ARCHITECTURE](../08-game-client/GODOT_ARCHITECTURE.md)).

**7. Dữ liệu & API.** `getClientConfig` (phiên bản, bảo trì); khi có phiên đã lưu: `refreshGameToken` (`POST /auth/game/token:refresh` `{refresh_token, device_id, client_version, mode: "resume"}`, `X-Tenant-Id` đã lưu) → `200` token mới + `bootstrap` / `401 REFRESH_TOKEN_INVALID` · `REFRESH_TOKEN_REUSED` · `REFRESH_TOKEN_DEVICE_MISMATCH` hoặc `403` tài khoản/tenant → xóa phiên đã lưu, hiện form (ADR-0086); `200` → S01b, "Không phải tôi" gọi `POST /auth/game/logout` và xóa phiên đã lưu; lỗi giờ giới nghiêm → `CurfewNotice`, giữ phiên đã lưu ([CHILD_SAFETY §4.1](../10-security/CHILD_SAFETY.md#41-giờ-giới-nghiêm-cấp-platform-adr-0078)); `POST /auth/game/login` `{username, password, device_id, client_version, locale}` → `200` `tokens.*` + `bootstrap` (`PlayerBootstrap`; `tenant_id` → header `X-Tenant-Id` cho mọi request sau, ADR-0065; không có `game_session_id`) / `403 TENANT_NOT_SELECTED` kèm `choices[]` + `login_ticket` → `TenantChoice` → `POST /auth/game/tenant:select` (không nhập lại mật khẩu, ticket 2 phút) / `401 INVALID_CREDENTIALS` / `403 ACCOUNT_NOT_PROVISIONED` / `403 GAME_ACCESS_STUDENT_ONLY` / `426 CLIENT_VERSION_UNSUPPORTED` / `429 RATE_LIMITED` hoặc `LOGIN_QUEUE_BUSY` (`Retry-After`); `createGameSession` gọi ngay sau đăng nhập/chọn trường (header `X-Device-Id`, `X-Tenant-Id`, `Idempotency-Key`; 409 `ACTIVE_SESSION_ON_OTHER_DEVICE` kèm `other_device` → hộp takeover → gọi lại với `takeover=true` và `Idempotency-Key` mới, **không** nhập lại mật khẩu — ADR-0083); `createRealtimeTicket`; thoát game trên thiết bị cá nhân: `endGameSession` (`:end`), giữ phiên đã lưu; **Đăng xuất** (và thoát game trên máy dùng chung): `endGameSession` rồi `POST /auth/game/logout` rồi xóa phiên đã lưu. Message WS `session.session.replaced` dẫn về màn này với thông báo. Chi tiết: [API_DESIGN §9.1](../07-backend/API_DESIGN.md#91-auth--profile--apiv1auth-apiv1students).

**8. Trạng thái.**

| Trạng thái | Hiển thị |
|---|---|
| Đang kiểm tra phiên bản | Màn splash EduWorld: nền trời S01, logo Tia Sáng + chữ "EduWorld", Mây nói "Đang tải…" trong bong bóng (cùng bố cục boot splash, F096); có phiên đã lưu → `ResumeSplash`, không có → form. `ResumeSplash`, `CurfewNotice` và `QueueIndicator` dùng cùng bố cục (nền trời, logo, Mây nói nội dung, nút bên dưới) |
| Đang tự vào lại (`ResumingSession`, ADR-0086) | `ResumeSplash` "Đang vào lớp…"; không hiện form; sau 5 s hiện nút phụ "Đăng nhập bằng tài khoản khác" (= Đăng xuất rồi về form) |
| Tự vào lại thành công (S01b) | "Tiếp tục là <nickname>?" với avatar; focus mặc định ở "Tiếp tục"; không tự chuyển sau thời gian chờ; "Không phải tôi" → đăng xuất, xóa phiên đã lưu, về form trống (không điền sẵn tên của người trước) |
| Giờ giới nghiêm (đăng nhập hoặc tự vào lại) | `CurfewNotice` "Đã đến giờ nghỉ rồi! EduWorld mở lại lúc {giờ}."; không hiện form; phiên đã lưu được giữ. Đang chơi: cảnh báo trước 10 phút "Còn 10 phút nữa là giờ nghỉ", tới giờ lưu tiến độ và về màn này |
| Tự vào lại thất bại do phiên hết/bị thu hồi (`401 REFRESH_TOKEN_*`) | Form với `InfoBanner` "Phiên đăng nhập đã hết, em đăng nhập lại nhé."; tên đăng nhập điền sẵn nếu đã bật nhớ |
| Tự vào lại gặp lỗi tài khoản (`403 ACCOUNT_LOCKED`, `NO_ACTIVE_ENROLLMENT`, `TENANT_ACCESS_DISABLED`…) | Thông điệp theo mã như khi đăng nhập, rồi về form |
| Tự vào lại mất mạng/máy chủ bận | Giữ `ResumeSplash` với "Đang kết nối…", tự thử lại; không xóa phiên đã lưu |
| Form trống / điền sẵn tên | Ô mật khẩu luôn trống; nút Đăng nhập tắt khi một trong hai ô trống |
| Đang đăng nhập | Nút chuyển "Đang vào…" + spinner, khóa form; sau **10 s** hiện nút phụ "Hủy" (vùng chạm theo khối) → bỏ yêu cầu đang chờ, xóa mật khẩu khỏi bộ nhớ, form dùng lại được (F096-AC-16) |
| Máy chủ bận (`503 UNAVAILABLE`, hoặc HTTP 502/503/504 không có Problem) | `InlineError` "Hệ thống đang bận, em thử lại sau ít phút nhé." (`ui.error.UNAVAILABLE`, F096-AC-17); ô mật khẩu được xóa, nút Đăng nhập dùng lại được |
| Hàng chờ (`429 LOGIN_QUEUE_BUSY`) | `QueueIndicator` "Đang vào lớp… nhiều bạn đang vào cùng lúc", tự thử lại theo `Retry-After` + jitter, nút "Hủy" |
| Thử quá nhiều (`429 RATE_LIMITED`) | "Em thử nhiều lần quá. Hãy đợi 1 phút rồi thử lại nhé." + đếm ngược |
| Sai username/password hoặc khóa tạm (`401 INVALID_CREDENTIALS`) | `InlineError` "Tên đăng nhập hoặc mật khẩu chưa đúng" (+ "Nếu nhập sai nhiều lần, hãy đợi vài phút" từ lần sai thứ 3 trên thiết bị); không tiết lộ tài khoản có tồn tại hay đang bị khóa; xóa ô mật khẩu, focus về ô mật khẩu |
| Đang xác định trường | "Đang vào thế giới…", không có bước chọn trường |
| Đang tạo phiên chơi (`createGameSession`) | Vẫn "Đang vào thế giới…"; lỗi mạng → "Thử lại" (gọi lại `createGameSession`, không đăng nhập lại) |
| Thuộc nhiều trường | `TenantChoiceList`; **không** chọn sẵn lựa chọn của lần trước, không lưu lựa chọn xuống `user://`; khi tự vào lại bằng phiên đã lưu, game dùng trường của phiên đó (đăng xuất để đổi trường) (ADR-0086); quá 2 phút (`401 LOGIN_TICKET_INVALID`) → "Phiên chọn trường đã hết, em đăng nhập lại nhé" và về form |
| Tài khoản chưa được cấp (`ACCOUNT_NOT_PROVISIONED`) | "Tài khoản của em chưa được kích hoạt trong EduWorld. Em hãy báo nhà trường kiểm tra nhé." + nút "Đăng nhập tài khoản khác"; không vào game |
| Tài khoản nhân sự (`GAME_ACCESS_STUDENT_ONLY`) | "Tài khoản này không dùng để vào game. Cán bộ nhà trường vui lòng dùng trang quản trị." |
| Cần cập nhật (`426 CLIENT_VERSION_UNSUPPORTED` hoặc client-config) | Hộp "Có phiên bản mới" + nút cập nhật; không cho vào game |
| Bảo trì | Minh họa + giờ dự kiến; tự kiểm tra lại mỗi 60 s |
| Lỗi tài khoản khác | Thông điệp theo `ProblemCode` ([GODOT_ARCHITECTURE §9](../08-game-client/GODOT_ARCHITECTURE.md#9-error-handling--offline)): `ACCOUNT_LOCKED`, `NO_ACTIVE_ENROLLMENT`, `TENANT_ACCESS_DISABLED` |
| Mất mạng | "Chưa có kết nối Internet" + "Thử lại" |
| Đăng nhập thành công | Chuyển cảnh mờ sang S02/S03 (≤ 1 s) |

**9. Tương tác & phản hồi.** Enter ở ô tên đăng nhập → chuyển sang ô mật khẩu; Enter ở ô mật khẩu = Đăng nhập. Tab/D-pad đi theo thứ tự: tên → mật khẩu → nút hiện/ẩn → Đăng nhập → Nhớ tên → Quên mật khẩu. Hộp takeover không tự đóng, nút an toàn ("Ở lại máy kia") đặt bên trái. Ô "Nhớ tên đăng nhập trên máy này" mặc định bật; khi bật, tên đăng nhập lần trước được điền sẵn (chỉ lưu tên đăng nhập trong `user://`), mật khẩu luôn phải nhập khi form hiện. Không có checkbox "Ghi nhớ đăng nhập". Bấm "Quên mật khẩu?" mở hộp hướng dẫn trong game (không mở web). Hộp takeover (cả khi tự vào lại): "Tiếp tục ở đây" gọi lại `createGameSession` với `takeover=true`, không hỏi lại mật khẩu; "Ở lại máy kia" → đăng xuất (`/auth/game/logout`, xóa phiên đã lưu), về form. **Thoát game** trên thiết bị cá nhân → `:end` game session, giữ phiên để lần sau tự vào. **Đăng xuất** ở Cài đặt → Tài khoản ([STUDENT_GAME_UX_SOCIAL §10](STUDENT_GAME_UX_SOCIAL.md#10-cài-đặt)), hỏi xác nhận "Em muốn đăng xuất? Lần sau em sẽ cần nhập mật khẩu." → `:end`, `POST /auth/game/logout`, xóa phiên đã lưu, về form (ADR-0083, ADR-0086). Máy dùng chung (`device.cfg` `shared_device: true` nếu có; bản Web luôn xử lý như máy dùng chung — ADR-0101): không lưu phiên, ẩn ô nhớ tên, không nhớ tên đăng nhập, thoát game = đăng xuất, tự đăng xuất sau 30 phút không hoạt động; mở lại luôn hiện form.

**10. Khác biệt theo grade band.** `g1_3`: chữ và nút lớn, có nút loa đọc hướng dẫn "Em nhập tên đăng nhập và mật khẩu nhà trường đưa", cho phép hiện mật khẩu mặc định; `g4_5`, `g6_9`: như mặc định. Cùng một phương thức đăng nhập cho mọi khối (ADR-0063). Trước khi đăng nhập game chưa biết khối, nên form luôn dùng cỡ `g1_3` cho mọi học sinh; hướng dẫn hiện bằng chữ trong bong bóng của Mây, mật khẩu mặc định ẩn (máy dùng chung) và hiện bằng nút con mắt; nút loa chờ có tệp lồng tiếng ([F061 Clarifications Session 2026-11-24](../../specs/061-godot-api-client-login/spec.md#session-2026-11-24-giao-diện-s01)) [Confirmed].

**11. Song ngữ.** Khóa trong game: `ui.login.title` (lời chào của Mây — vi "Chào em!" / en "Hi there!"), `ui.login.mascot_greeting`, `ui.login.wordmark`, `ui.login.language_vi_short`, `ui.login.language_en_short`, `ui.login.language_label`, `ui.login.hide_password`, `ui.login.username_label`, `ui.login.password_label`, `ui.login.show_password`, `ui.login.button_sign_in`, `ui.login.signing_in`, `ui.login.forgot_password_hint`, `ui.login.forgot_password_dialog`, `ui.login.remember_username`, `ui.login.invalid_credentials`, `ui.login.wait_hint`, `ui.login.rate_limited`, `ui.login.queue_busy`, `ui.login.staff_account`, `ui.login.ticket_expired`, `ui.login.resolving_tenant`, `ui.login.not_provisioned`, `ui.login.tenant_choice.title`, `ui.login.tenant_choice.enter`, `ui.login.takeover.title`, `ui.login.takeover.body`, `ui.login.takeover.stay`, `ui.login.takeover.continue`, `ui.login.update_required`, `ui.login.maintenance`, `ui.login.resuming`, `ui.login.use_other_account`, `ui.login.session_expired`, `ui.login.resume_confirm.title` (vi "Tiếp tục là {nickname}?" / en "Continue as {nickname}?"), `ui.login.resume_confirm.continue`, `ui.login.resume_confirm.not_me` (vi "Không phải tôi" / en "Not me"), `ui.login.curfew` (vi "Đã đến giờ nghỉ rồi! EduWorld mở lại lúc {time}."), `ui.login.curfew_warning`, `ui.settings.logout_confirm`. Thông điệp lỗi chọn theo `code` của Problem, không hiển thị `detail` từ server.
Ví dụ: `ui.login.forgot_password_hint` — vi "Quên mật khẩu? Liên hệ nhà trường để đặt lại" / en "Forgot your password? Contact your school to reset it"; `ui.login.invalid_credentials` — vi "Tên đăng nhập hoặc mật khẩu chưa đúng" / en "Username or password is not correct"; `ui.login.tenant_choice.title` — vi "Em muốn vào trường nào hôm nay?" / en "Which school are you playing in today?". Chuỗi dài nhất để kiểm: `ui.login.takeover.body` (vi ~120 ký tự).

**12. Trợ năng.** Focus mặc định ở ô tên đăng nhập (hoặc ô mật khẩu nếu tên đã điền sẵn); mọi ô có nhãn hiển thị (không chỉ placeholder) và nhãn cho trình đọc màn hình; lỗi được đọc ngay khi xuất hiện; nút hiện/ẩn có nhãn; hỗ trợ phóng chữ theo cài đặt game; danh sách chọn trường đọc được bằng trình đọc màn hình.

**13. Hiệu năng máy tầm trung.** Form là ảnh 2D tĩnh + Control; tải trước gói Hub trong nền khi người dùng đang nhập. Mục tiêu: từ mở app tới form ≤ 3 s; từ bấm Đăng nhập tới phản hồi p95 ≤ 1 s khi không xếp hàng; từ đăng nhập xong tới S03 theo [PERFORMANCE_BUDGET](../08-game-client/PERFORMANCE_BUDGET.md).

**14. An toàn/riêng tư.** Mật khẩu chỉ nằm trong ô nhập và bộ nhớ request; sau khi gửi (thành công hay lỗi) ô mật khẩu bị xóa, không ghi mật khẩu vào log/telemetry/crash report, không lưu `user://` (ADR-0068). Chỉ gửi qua HTTPS tới tên miền API (certificate pinning [Confirmed]); không bao giờ gửi tới Keycloak trực tiếp. Access token chỉ nằm trong RAM; refresh token (kèm trường của phiên) chỉ lưu trong kho bảo mật của hệ điều hành trên thiết bị cá nhân (Android Keystore, iOS Keychain), chỉ RAM trên Web và máy dùng chung (ADR-0086, ADR-0101); màn S01b chỉ hiện nickname + avatar (không tên thật) để bạn khác dùng chung máy nhận ra không phải tài khoản của mình; mật khẩu không bao giờ được lưu; không hiển thị tên học sinh trước khi đăng nhập xong; thông điệp lỗi không tiết lộ tài khoản tồn tại, bị khóa hay thuộc trường nào; danh sách chọn trường chỉ hiển thị sau xác thực và chỉ gồm trường của chính người dùng; quên mật khẩu không reset qua email — School Admin đặt lại trên Admin Portal.

**15. AC.**

| Mã | Tiêu chí |
|---|---|
| AC-UX-0101 | Thiết bị cá nhân: thoát game rồi mở lại khi phiên còn hạn → "Đang vào lớp…" → S01b "Tiếp tục là <nickname>?" → "Tiếp tục" vào S02/S03, không hiện form; phiên hết hạn/bị thu hồi → form với thông báo "Phiên đăng nhập đã hết", tên đăng nhập điền sẵn nếu đã bật nhớ; Web và máy dùng chung luôn hiện form (ADR-0086) |
| AC-UX-0102 | Form đăng nhập là UI trong game, chỉ có username/password + Đăng nhập (+ chọn ngôn ngữ, nhớ tên, hướng dẫn quên mật khẩu); **không** mở trình duyệt/WebView, **không** có bước chọn trường, ô mã trường hay nút đăng nhập nhanh (ADR-0068) |
| AC-UX-0103 | `createGameSession` trả 409 `ACTIVE_SESSION_ON_OTHER_DEVICE` → hộp xác nhận; chọn "Tiếp tục ở đây" vào game mà không nhập lại mật khẩu; chọn "Ở lại máy kia" về form |
| AC-UX-0104 | Đổi ngôn ngữ trên form áp dụng ngay cho form, thông điệp lỗi và toàn bộ màn sau khi vào game |
| AC-UX-0105 | Tài khoản nhân sự (School Admin, Academic Manager, vận hành) đăng nhập game → thông điệp hướng dẫn dùng Admin Portal, không vào game |
| AC-UX-0106 | Học sinh thuộc đúng 1 tenant (SIS hoặc tenant chung) vào thẳng game; thuộc nhiều tenant thấy `TenantChoiceList` chỉ sau xác thực, không có lựa chọn nào được chọn sẵn từ lần mở game trước, chọn xong vào game không nhập lại mật khẩu |
| AC-UX-0107 | Tài khoản không thuộc tenant chung và không thuộc tenant SIS nào → thông điệp "chưa được kích hoạt", không vào game, không tự đưa vào tenant chung |
| AC-UX-0108 | Sai mật khẩu, tài khoản không tồn tại, tài khoản khóa tạm: cùng một thông điệp; ô mật khẩu bị xóa sau mỗi lần gửi |
| AC-UX-0109 | Quá tải đăng nhập → "Đang vào lớp…" và tự vào khi đến lượt, không cần bấm lại |
| AC-UX-0110 | Để màn chọn trường quá 2 phút rồi chọn → thông báo hết phiên chọn trường, quay về form |
| AC-UX-0111 | Bấm Đăng xuất (Cài đặt → Tài khoản), xác nhận → về form; mở lại game → form, không tự vào (ADR-0086) |
| AC-UX-0112 | Tự vào lại khi mất mạng → giữ màn "Đang kết nối…" và tự thử lại, không xóa phiên; nút "Đăng nhập bằng tài khoản khác" đưa về form |
| AC-UX-0113 | S01b: bấm "Không phải tôi" → phiên Keycloak bị thu hồi, phiên đã lưu bị xóa, form trống không điền sẵn tên; mở lại game → form (TC-AUTH-091) |
| AC-UX-0114 | ~~Game Windows cài mặc định: đăng nhập, thoát, mở lại → luôn hiện form; cài với "Máy cá nhân" → S01b (TC-AUTH-090)~~ — **không làm** (ADR-0101, 2026-11-24: bỏ bản Windows; Web luôn hiện form khi mở lại theo FR-AUTH-008); mã giữ để truy vết, không tái sử dụng |
| AC-UX-0115 | Mở game trong giờ giới nghiêm → `CurfewNotice` với giờ mở lại, không hiện form; đang chơi lúc 21:20 → cảnh báo, 21:30 lưu tiến độ và về `CurfewNotice` (TC-AUTH-092) |
| AC-UX-0116 | Bấm "Tạo tài khoản" → S01c: 5 bước có thanh tiến độ (khối bằng 9 ô hình lớn → ngày sinh bằng bánh xe ngày/tháng/năm → tên đăng nhập + mật khẩu + nhập lại, dòng "Đừng dùng tên thật của em" → bước phụ huynh: điều khoản, "Đọc to", ô "Tôi là phụ huynh và đồng ý" không đánh dấu sẵn, ô email phụ huynh **tùy chọn** → "Tạo tài khoản"); không có ô họ tên, trường, số điện thoại; ✕ Đóng đỏ về form và xóa mọi ô (F135). Mỗi bước **một** nút "Đọc to" (ở chân cửa sổ); ở bước phụ huynh nút đó đọc hướng dẫn rồi đọc điều khoản (không có nút thứ hai cạnh điều khoản); bước tài khoản và phụ huynh xếp **hai cột** (tài khoản: tên đăng nhập trái, mật khẩu phải; phụ huynh: điều khoản cuộn riêng cao hết cột trái — luôn thấy nhiều dòng — ô đồng ý + email phải), bước phụ huynh và bước mã không có Mây để lấy hết bề rộng (2026-11-29, phone polish) |
| AC-UX-0117 | Tạo xong → S01d "Mã khôi phục của em": mã nhóm 4 ký tự cỡ lớn, "Phụ huynh hãy ghi lại hoặc chụp màn hình mã này", "Đọc mã" (nút đọc to **duy nhất** của bước, cạnh mã — chân cửa sổ không có "Đọc to" thứ hai), ô "Đã ghi lại mã" bắt buộc trước "Vào game", câu hướng dẫn chép/chụp chạy hết bề rộng dưới mã — cả thẻ thấy trọn khi mở trên điện thoại 740×360; rồi tự đăng nhập và vào S02 (F135) |
| AC-UX-0118 | S01e "Quên mật khẩu?": "Dùng mã khôi phục" (tên đăng nhập + mã + mật khẩu mới ×2 → mã mới hiện một lần như S01d), "Gửi link cho phụ huynh" (luôn báo "Nếu tài khoản có email phụ huynh đã xác nhận, phụ huynh sẽ nhận thư"); mọi lỗi là một câu chung; ô mật khẩu/mã xóa sau mỗi lần gửi (F135) |
| AC-UX-0119 | Lỗi đăng ký thân thiện, cạnh ô, có icon + chữ: trùng tên "Tên đăng nhập đã có người dùng, em chọn tên khác nhé"; ngày sinh lệch khối "Ngày sinh chưa khớp với khối em chọn, em nhờ bố mẹ kiểm tra giúp nhé"; giới hạn thiết bị "Máy này đã tạo đủ tài khoản hôm nay"; bận "Nhiều bạn đang đăng ký, em thử lại sau ít phút nhé"; giờ giới nghiêm → `CurfewNotice` (F135). Client (2026-11-29, F135 Clarifications): trên điện thoại Mây và bong bóng ẩn, "Đọc to" ở chân cửa sổ; ô "Tôi là phụ huynh và đồng ý" cạnh ô điều khoản cuộn riêng; "Đã ghi lại mã" cạnh mã; thông điệp lỗi luôn ở **đầu** bước (thấy ngay, không nằm dưới nút chân); trên điện thoại nhãn ô đứng **cạnh** ô (một hàng), màn lớn thì trên ô; nút chính bị mờ vẫn hiện icon (→, ✓, ▶) màu xám như chữ — không còn ô icon trống đẩy chữ lệch; `Idempotency-Key` giữ nguyên khi gửi lại cùng nội dung; "Quên mật khẩu?" luôn có ba lựa chọn |

---

## S02 — Tạo avatar lần đầu

**1. Mục đích.** Học sinh tạo nhân vật của mình trong ≤ 2 phút, cảm thấy nhân vật "là của mình", không lộ thông tin cá nhân ([CHARACTER_SYSTEM §5.0](../01-game-design/CHARACTER_SYSTEM.md#50-tạo-avatar-lần-đầu), §5.3).

**2. Người dùng & khối.** Học sinh chưa có `avatar_config`. `g1_3` dùng luồng rút gọn.

**3. Điểm vào / ra.** Vào: sau S01 khi bootstrap báo chưa có avatar. Ra: S03 (Chương 0 "Lời mời" — quest hướng dẫn đầu tiên với Mây).

Các bước: (1) Chọn nhân vật mẫu → (2) Tùy chỉnh (dáng, màu da, tóc, màu tóc, trang phục mặc định) → (3) Gõ nickname hoặc chạm một gợi ý → (4) Xem trước và xác nhận. `g1_3`: (1) → màu tóc → (3) → (4).

**4. Bố cục Web/PC**

```text
┌───────────────────────────────────────────────────────────────────────────┐
│ Tạo nhân vật của em             ● Chọn mẫu ─ ○ Tùy chỉnh ─ ○ Tên ─ ○ Xong   │
├──────────────────────────────┬────────────────────────────────────────────┤
│                              │ Nhân vật mẫu                               │
│                              │ [M1] [M2] [M3]                             │
│     (Xem trước 3D,           │ [M4] [M5] [M6]                             │
│      xoay bằng kéo chuột,    │ ─────────────────────────────              │
│      nhân vật vẫy tay)       │ Dáng người   (●)(○)(○)(○)                  │
│                              │ Màu da       ■ ■ ■ ■ ■ ■                   │
│      [⟲ Xoay]  [🔍 Zoom]     │ Kiểu tóc     [◀ Tóc 03 ▶]                  │
│                              │ Màu tóc      ■ ■ ■ ■ ■ ■ ■ ■               │
│                              │ Trang phục   [◀ Mặc định ▶]                │
├──────────────────────────────┴────────────────────────────────────────────┤
│ [Quay lại]                                     [Bỏ qua tùy chỉnh] [Tiếp ▶] │
└───────────────────────────────────────────────────────────────────────────┘

Bước Tên:  Tên của em  [ Siêu Nhân Sao Băng            ] 18/32
           Đừng dùng tên thật của em
           Gợi ý: ( Cú Mèo Chăm Chỉ 27 )( Rồng Xanh Vui Vẻ 08 )( Mèo Mây 15 )  [↻ Gợi ý khác]
```

**5. Bố cục Mobile** (điện thoại ngang; tablet: panel phải rộng hơn, mẫu hiển thị 3×2)

```text
┌──────────────────────────────────────────────────────────────┐
│ Tạo nhân vật   ●─○─○─○                                         │
├────────────────────────┬─────────────────────────────────────┤
│                        │ [Mẫu] [Dáng] [Da] [Tóc] [Đồ]  (tab)  │
│  (Xem trước 3D,        │ ┌───┐┌───┐┌───┐                      │
│   vuốt để xoay)        │ │M1 ││M2 ││M3 │  ◀ cuộn ngang ▶       │
│                        │ └───┘└───┘└───┘                      │
├────────────────────────┴─────────────────────────────────────┤
│ [Quay lại]                              [Bỏ qua] [ Tiếp ▶ ]   │
└──────────────────────────────────────────────────────────────┘
```

**6. Thành phần.** `StepIndicator`, `AvatarPreview3D` (SubViewport), `PresetGrid`, `SwatchPicker`, `OptionCarousel`, `TabBar` (mobile), `NicknameChoiceChips`, `NicknameInput` (ô gõ, bộ đếm 32, dòng nhắc "Đừng dùng tên thật của em", thông báo lỗi), `PrimaryButton`.

**6a. Bố cục đã chốt (F097, đóng F096-1) [Confirmed — owner "chốt hết", 2026-11-26].** Màn là một bảng (`ActivityBoard`) trên nền trời S01. **Sân khấu xem trước** (`Stage`: thẻ trắng bo tròn, nền trời `SkyBackdrop` sau nhân vật, SubViewport trong suốt, camera gần — nhân vật chibi chiếm gần hết khung) rộng hơn cột lựa chọn (≈ 55%) và cao hơn nửa màn. **Bàn xoay**: nhân vật tự quay chậm ở mọi bước (0,3 rad/s; bước xem lại 0,6 rad/s), dừng 3 s sau khi học sinh tự xoay (kéo hoặc nút "Xoay trái/phải" có icon), đứng yên khi "Giảm chuyển động". **Mẫu nhân vật** là ô hình (`PictureTile`): chân dung chibi vẽ vector theo màu da, màu tóc (token `avatar.*`) và màu trang phục (tint item; trang phục trắng dùng màu nhấn của ô) của mẫu, tên bên dưới; ô đang chọn = nền nhấn + dấu ✓ trên chân dung. **Màu da/tóc** là chấm tròn viền mực (`ColorDot`), có vòng trắng + ✓ khi chọn (dùng cả ở Tủ đồ). Dáng người, gợi ý tên là chip (`ChoiceChip`); ‹ › của kiểu tóc/trang phục là nút icon mũi tên. Mọi lựa chọn ≥ vùng chạm của khối; ô hình cao ≥ 1,5 × vùng chạm. Ảnh mẫu từ server (`thumbnail_asset_id`) là việc sau (F097 Ngoài phạm vi).

**7. Dữ liệu & API.** Danh mục preset/màu/tóc/trang phục mặc định lấy từ content manifest (`getContentManifest`, item cosmetic mặc định) — không cần mạng cho từng lần đổi; danh sách nickname gợi ý: **đề xuất** `GET /api/v1/game/profile/nickname-suggestions` (`suggestNicknames`, trả 3–5 gợi ý theo ngôn ngữ hiện tại, server đảm bảo duy nhất trong tenant); xác nhận: `updateAvatar` (`PUT /game/profile/avatar`) + `updateGameProfile` (`nickname` tự gõ hoặc `nickname_option_id` của gợi ý — [ADR-0105](../adr/ADR-0105-nickname-tu-go-qua-kiem-duyet.md)). Event `avatar.created`.

**8. Trạng thái.** Đang tải mẫu: khung xám + nhân vật bóng mờ. Lỗi lưu: giữ lựa chọn, nút "Thử lại". Nickname vừa bị người khác chọn (409): tự làm mới gợi ý, thông báo nhẹ. Nickname tự gõ bị từ chối (`422 NICKNAME_NOT_ALLOWED`): một câu chung "Tên này chưa dùng được, em thử tên khác hoặc chọn tên gợi ý nhé", giữ chuỗi để sửa, nổi nút "Gợi ý khác" — không nêu từ bị chặn; `503`: "Chưa kiểm tra được tên lúc này, em thử lại hoặc chọn tên gợi ý"; `429`: "Em nghỉ một chút rồi thử lại nhé" (nút khóa tới `Retry-After`). Gợi ý khi gõ (icon + chữ, không gọi API): ít nhất 3 chữ, tối đa 32, chỉ chữ/số/dấu cách, ≤ 4 chữ số, có ít nhất một chữ cái — server luôn quyết định. Sau khi nickname bị đặt lại (avatar còn, nickname `null`): chỉ bước Tên với "Tên của em chưa phù hợp, em chọn tên mới nhé"; người khác thấy "Bạn mới" (`ui.player.unnamed`). Mất mạng ở bước xác nhận: giữ lựa chọn cục bộ, gửi lại khi có mạng (idempotency key).

**9. Tương tác & phản hồi.** Mỗi lựa chọn đổi xem trước ngay (≤ 100 ms, không gọi API). Hoàn tất: nhân vật vẫy tay, Mây chào bằng nickname mới, chuyển cảnh vào Quảng trường Tia Sáng. Âm thanh nhẹ khi đổi lựa chọn (tắt được).

**10. Khác biệt theo grade band.** `g1_3`: 3 bước, nút ≥ 64 dp, đọc to hướng dẫn, nickname gợi ý kèm hình con vật (chạm là xong; ô gõ tùy chọn, cùng quy tắc mọi khối); `g4_5`: đủ bước, có nút "Bỏ qua tùy chỉnh"; `g6_9`: đủ bước, thêm thanh trượt màu tóc trong bảng màu cố định.

**11. Song ngữ.** Khóa: `ui.avatar.title`, `ui.avatar.step_preset`, `ui.avatar.step_customize`, `ui.avatar.step_name`, `ui.avatar.step_done`, `ui.avatar.body_type`, `ui.avatar.skin_tone`, `ui.avatar.hair_style`, `ui.avatar.hair_color`, `ui.avatar.outfit`, `ui.avatar.skip_customize`, `ui.avatar.more_names`, `ui.avatar.confirm`, `ui.avatar.nickname.input`, `ui.avatar.nickname.hint_real_name`, `ui.avatar.nickname.not_allowed`, `ui.avatar.nickname.taken`, `ui.avatar.nickname.try_later`, `ui.avatar.nickname.unavailable`, `ui.avatar.nickname.reset_notice`. Nickname gợi ý sinh theo ngôn ngữ đang chọn (vi: "Cú Mèo Chăm Chỉ 27", en: "Busy Owl 27") và **giữ nguyên** khi đổi ngôn ngữ sau này (nickname là tên riêng). Chuỗi dài nhất: nickname tự gõ (tối đa 32 ký tự); gợi ý vi tối đa 24 ký tự [Confirmed].

**12. Trợ năng.** Mỗi lựa chọn màu có tên đọc được ("Màu tóc nâu sẫm"); điều hướng bàn phím trên lưới; giảm chuyển động tắt xoay tự động.

**13. Hiệu năng máy tầm trung.** Xem trước 3D dùng `SubViewport` 512×512 (preset Trung bình), 384×384 (Thấp), 30 FPS, một đèn, không bóng động; chỉ nạp mesh/texture của lựa chọn đang xem, nạp trước lựa chọn kế tiếp; thumbnail lựa chọn là ảnh 2D render sẵn (ADR-0047), không render 3D cho từng ô.

**14. An toàn/riêng tư.** Nickname tự gõ chỉ được lưu sau kiểm duyệt server ([CHARACTER_SYSTEM §5.3](../01-game-design/CHARACTER_SYSTEM.md#53-nickname)), có dòng nhắc "Đừng dùng tên thật của em", hiển thị văn bản thuần; không tải ảnh; không có tùy chọn ngoại hình người lớn, biểu tượng chính trị/tôn giáo.

**15. AC.**

| Mã | Tiêu chí |
|---|---|
| AC-UX-0201 | Học sinh `g1_3` hoàn tất tạo avatar trong ≤ 3 bước, không cần gõ phím |
| AC-UX-0202 | Đổi bất kỳ lựa chọn nào cập nhật xem trước ≤ 100 ms trên máy tầm trung, không gọi API |
| AC-UX-0203 | Có ô gõ nickname (bộ đếm 32, dòng nhắc "Đừng dùng tên thật của em") và chip gợi ý; "Gợi ý khác" trả nickname chưa dùng trong tenant; nickname bị từ chối chỉ hiện một câu chung, không nêu từ bị chặn (ADR-0105) |
| AC-UX-0204 | Xác nhận xong vào Quảng trường Tia Sáng và bắt đầu quest hướng dẫn Chương 0 |

---

## S03 — Main Hub HUD

**1. Mục đích.** Lớp giao diện thường trực khi học sinh ở trong thế giới: cho biết đang ở đâu, nên làm gì tiếp, tiến độ của mình, và mở nhanh các chức năng — nhưng nhường phần lớn màn hình cho thế giới 3D ([GAME_DESIGN](../01-game-design/GAME_DESIGN.md), [WORLD_DESIGN](../01-game-design/WORLD_DESIGN.md)).

**2. Người dùng & khối.** Mọi học sinh, mọi vùng đất (trừ màn toàn phần như S16–S18, S06 khi đang trong phase).

**3. Điểm vào / ra.** Vào: sau S02/S01, sau khi đóng bất kỳ panel nào, sau chuyển vùng. Ra: mọi màn khác theo sơ đồ điều hướng ([STUDENT_GAME_UX §11](STUDENT_GAME_UX.md#11-sơ-đồ-điều-hướng)).

**4. Bố cục Web/PC.** Theo khung chuẩn [STUDENT_GAME_UX §3](STUDENT_GAME_UX.md#3-khung-hud-chuẩn), chi tiết:

```text
┌───────────────────────────────────────────────────────────────────────────┐
│[Av] Cú Mèo 27 · Nhà thám hiểm   Lv12 [██████░░░ 340/500]   [Xu 340][🔔3][⚙]│
│ Vương quốc Số › Cầu Đá  (tên khu)                    [☀ Lễ hội Trung thu ▸]│
│┌ Nhiệm vụ đang theo dõi ─┐                                 ┌Minimap─┐     │
││★ Sửa cây cầu (Chương 1)  │                                 │ ·  ▲   │     │
││  ○ Gặp Ông Số            │                                 │   ◎    │     │
││  ○ Giải 5 câu đo độ dài  │                                 └────────┘     │
││☐ Nhà trường giao (2)     │                                                │
│└──────────────[J] Tất cả┘                                                │
│                                (thế giới 3D)                              │
│                                    [E] Nói chuyện ▸ Ông Số                │
│┌Chat · Party ▾──────────┐                                                 │
││Mèo Vàng: đi boss nhé   │  [👥 Party 3/4]                 [😊 T] [🗺 M] [🏠]│
│└────────────────────────┘                                                 │
└───────────────────────────────────────────────────────────────────────────┘
```

**5. Bố cục Mobile.** (điện thoại ngang; tablet: theo dõi quest mở sẵn, chat dạng khung nhỏ như PC)

```text
┌──────────────────────────────────────────────────────────────┐
│[Av]Lv12[███░]  Vương quốc Số          [☀▸] [Xu 340][🔔3][☰]   │
│[★ Sửa cây cầu · Gặp Ông Số ▾]                      ┌──────┐   │
│                                                    │minimap│  │
│                                                    └──────┘   │
│                    (thế giới 3D)            [🗺] [📜] [🏠]     │
│[💬3] [👥3/4]                                                  │
│  ╭───╮                                        (Nói ▸Ông Số)   │
│  │ ◉ │                                       (⤒)  (😊)        │
│  ╰───╯                                                        │
└──────────────────────────────────────────────────────────────┘
```

**6. Thành phần.** `PlayerBadge` (avatar, nickname, danh hiệu, level — nickname **không bao giờ bị cắt** "…": thẻ rộng ra theo chỗ trống cạnh các nút trên cùng để tên nằm một dòng, thiếu chỗ thì xuống dòng giữa hai từ (hai dòng cân nhau, vd. 740×360), không thu nhỏ chữ dưới sàn của khối — F109 lượt delta 2026-11-27 theo quy tắc F125), `XpBar`, `CurrencyChip`, `NotificationBell`, `QuestTracker` (≤ 3 quest; rộng tối thiểu `size_layout_280` nên tên quest nằm một dòng, bước tối đa hai dòng, đặt lại khi thanh nút trên cùng/cột phải đổi cỡ và không đè nút HUD — lỗi co thành cột một ký tự tìm thấy khi chạy client nối stack 2026-12-06; **không bao giờ che nhân vật của em**: vùng nhân vật với camera ban đầu là giữa màn, từ 48 % tới 68 % chiều cao, rộng 20 % chiều cao (`QuestTracker.player_zone`); trên canvas `compact` (điện thoại, F125) thẻ nằm ở dải trên giữa cột trái (bảng XP, "Việc tiếp theo") và cột phải, rộng đủ để tên quest và bước cùng số đếm mỗi thứ một dòng, dải nhóm F110 đưa dấu phần của em (đồng hồ/✓) về cuối hàng thanh nhóm — câu "Em góp thêm phần của mình nhé" thành tooltip —, nên thẻ thấp và nằm trên vùng nhân vật ở mọi khối, 844×390 và 740×360 — sửa 2026-12-06 sau khi thẻ 280 px che nhân vật), `AreaTitle`, `EventChip`, `Minimap` (ảnh 2D + marker), `ContextActionButton`, `Joystick` (mobile), `ChatDock`, `PartyChip`, `HomeButton`, `ToastStack` (≤ 3 toast), `NextStepCard`, `OnboardingHint`.

**6a. Nút, "Việc tiếp theo", hướng dẫn lần đầu, camera (F096, [Confirmed — owner 2026-11-26 "thiết kế game thật dễ dùng và thu hút học sinh", F096 Clarifications Session 2026-11-26]).**

- **Nút HUD:** mỗi nút có **icon SVG kèm chữ** ([DESIGN_SYSTEM §5.1](DESIGN_SYSTEM.md#51-token-ui)): Nhà trường giao, Nhiệm vụ, chuông (chỉ số khi có), Cài đặt, Tủ đồ, Bản đồ, Về Quảng trường, Biểu cảm. Nhãn không chứa phím PC — phím tắt nằm trong tooltip ("Mở Nhật ký nhiệm vụ (phím J)"). Toast hiện đúng nội dung chữ.
- **Cờ "Nhà trường giao" (F141, [SCHOOL_LMS §4.6](../04-admin-portal/SCHOOL_LMS.md#46-hiện-bài-giao-trong-game-theo-tenant-f141)):** khi `feature_flags["learning.school_assignments_in_game"]` của bootstrap khác `true` (mặc định ở mọi tenant), HUD không có nút "Nhà trường giao" và các nút còn lại dồn gọn (không ô trống); "Việc tiếp theo" luôn "Mở Bản đồ để khám phá"; hướng dẫn lần đầu còn 2 bước (bỏ "Bài nhà trường giao ở đây"); không toast/thông báo bài giao; S05 không có tab "Nhà trường giao" (mở tab "Đang làm"); Quảng trường không có "Bảng Nhà trường giao"; client không gọi `listMyAssignments`. Tenant `common` dùng biến thể trung tính cho mọi chữ "trường" ([MULTITENANCY §8.3](../06-architecture/MULTITENANCY.md#83-tenant-chung)).
- **Thẻ "Việc tiếp theo"** (`NextStepCard`, trái, dưới `PlayerBadge`): luôn hiện trong thế giới, một gợi ý duy nhất — có bài nhà trường giao → "Làm bài nhà trường giao (n)" mở S05 tab Nhà trường giao; không có → "Mở Bản đồ để khám phá" mở S04. Chọn gợi ý bằng model thuần `NextStepHint` (số bài lấy từ `listMyAssignments` đã có; không gọi mạng thêm, không quyết định nghiệp vụ).
- **Hướng dẫn lần đầu của Mây** (`OnboardingHint`): hiện khi học sinh vừa tạo nhân vật S02 trong phiên này **hoặc** thiết bị chưa từng hiện hướng dẫn (cờ cục bộ `onboarding_hub_seen` trong `user://settings.cfg` — không phải dữ liệu nghiệp vụ). Tối đa **3 bước**, mỗi bước một câu ngắn + icon: (1) chào và giới thiệu Quảng trường Tia Sáng, (2) "Bài nhà trường giao ở đây" (vòng sáng quanh nút Nhà trường giao), (3) "Mở Bản đồ hoặc đi qua cổng gió" (vòng sáng quanh nút Bản đồ). Có "Bỏ qua" ở mọi bước trừ bước cuối, "Tiếp" / "Bắt đầu chơi"; vòng sáng nhấp nháy nhẹ, đứng yên khi "Giảm chuyển động". Đóng → không hiện lại trên thiết bị đó; mở lại bằng Cài đặt → Thông tin → "Xem lại hướng dẫn của Mây". Lồng tiếng cho `g1_3` khi có asset (F096-2).
- **Chip tên nơi** (`PlaceHintChip`, khung thông tin tối `HudPanel` + chữ `HudLabel` như cột trái, 2026-12-10) [Confirmed — owner "chốt hết", 2026-12-10]: khi em đứng cạnh một bảng/nơi có tên ([WORLD_DESIGN §4.1](../01-game-design/WORLD_DESIGN.md#41-thị-trấn-trung-tâm-a-c-f) — quy tắc hiện/ẩn, nơi gần nhất thắng), chip icon + tên nơi (cỡ chữ thân của khối, một dòng, không cắt) hiện **cạnh `ContextActionButton`**: ưu tiên cùng hàng, bên trái hàng nút dưới phải (chat, hành động, "Về Quảng trường"); không đủ chỗ thì ngay trên hàng đó (giữa nút hành động, rồi canh phải), trượt sang trái nếu vướng nút — chỗ đầu tiên nằm trong vùng an toàn của màn (trừ tai thỏ/góc bo trên điện thoại, cách mép 8 px) và **không đè** cần điều khiển, thanh trên, cột phải, hàng nút dưới phải, cột trái, theo dõi quest và nút Biểu cảm, ở mọi khối và mọi cỡ điện thoại (640×360, 740×360, 844×390, 1280×720). Chip là **thông tin, không phải nút**: dùng đúng khung xanh đậm của thẻ tên, bảng XP và "Việc tiếp theo" (không nền sáng, không cạnh nổi như nút — học sinh nhỏ không bấm nhầm), icon nằm trên ô trắng nhỏ `TitleIconBadge`; không nhận chạm, không lấy focus (cần điều khiển và các nút giữ mọi lần chạm); hiện lên bằng hiệu ứng phóng nhẹ của cửa sổ (tắt khi "Giảm chuyển động").
- **Camera khi vào thế giới:** camera góc ba đặt sau lưng và cao hơn nhân vật, nhìn xuống (góc nghiêng ban đầu −20°, trong khoảng xoay của `CameraRig`) — học sinh thấy nhân vật của mình và Quảng trường ngay khi vào.

**6b. Tiến trình và ví trên HUD (F069, [Confirmed — F069 Clarifications 2026-11-26]).** Bảng `XpPanel` ngay dưới `PlayerBadge`: "Cấp 3", danh hiệu một dòng (chuỗi dài có "…" + tooltip), thanh XP + "40/120 XP", biểu tượng mặt trăng + tooltip `ui.hub.daily_cap_reached` khi chạm trần ngày, "Cấp tối đa" khi `xp_to_next = null`; số XP vừa nhận bay lên ≤ 0,8 s (tắt khi giảm chuyển động). Thẻ "Việc tiếp theo" nằm dưới bảng. Cột phải (đối xứng thẻ tiếp theo): chip Xu (icon đồng Xu + "150 Xu", định dạng số theo ngôn ngữ) mở tab Cửa hàng của S08, nút "Thêm" (icon lưới + chữ) mở menu bốn ô lớn: Cửa hàng, Thành tựu & Bộ sưu tập, Núi Thử Thách, Hành trình của tôi. Mọi giá trị lấy từ server (`getProgression`, `getWallet`, `balance_after`, message realtime), cập nhật theo signal, không polling, không bảng ngưỡng/đường cong/danh hiệu trong client. Trong lúc chạy thử thách solo, HUD lùi lại (ẩn thanh trên, cột phải, bảng XP, thẻ tiếp theo) nhường dải S06.

**6c. Thông báo trong game (F123, [Confirmed — F123 spec US4]; quy tắc nguồn/kênh ở [SOCIAL_SYSTEM §8](../03-social-multiplayer/SOCIAL_SYSTEM.md#8-thông-báo-xã-hội), cơ chế ở [CHAT_SYSTEM §10](../03-social-multiplayer/CHAT_SYSTEM.md#10-notifications)).**
- **Chuông** (`NotificationBell`, nút tầng 1): icon chuông; khi có thông báo chưa đọc, số chưa đọc nằm trong viên thuốc `CountBadge` bên phải icon (nút rộng ra, không đè lên icon; "99+" khi quá 99) — số là trạng thái, không chỉ màu; tên cho trình đọc "Em có {n} thông báo mới". Số = `unread_count` của server (tải `listNotifications?unread=true` khi vào thế giới, khi resume thất bại hoặc `system.service.degraded` có `notification`), tăng ngay khi nhận `notification.item.created`. Bấm chuông → hộp thông báo.
- **Toast** (`NotificationToast` trong `ToastStack`, tầng 2 `HudPanel`): icon chuông trắng + câu theo `ui.notification.<message_code>` + mũi tên "chạm để xem", cao ≥ vùng chạm của khối, nằm ở dải giữa (¼–¾ bề ngang, từ ⅕ chiều cao) nhưng luôn tránh cột trái (thẻ tên, bảng XP, "Việc tiếp theo"), thanh trên và cột phải — không che chữ nào của HUD ở mọi khối và cửa sổ (sửa 2026-12-03: 740×360 khối 8–9 từng che "40/120 XP"), tối đa 3, tự ẩn sau 6 s, không chặn thao tác (vùng ngoài toast không nhận chạm), không âm thanh (âm thanh thông báo tắt — chưa có tùy chọn bật). Chỉ cho lời mời kết bạn, bài mới được giao, kết quả bài giao (lời mời party bật `InvitationToast` có "Vào nhóm"/"Lần sau nhé" thay cho toast chung — F102, [STUDENT_GAME_UX_SOCIAL §5](STUDENT_GAME_UX_SOCIAL.md#5-party-lobby)); lên cấp, thành tựu, kết quả xử lý báo cáo chỉ vào hộp + số trên chuông. Không toast khi em tắt "Hiện thông báo nhỏ khi đang chơi" (Cài đặt → Thông báo, [STUDENT_GAME_UX_SOCIAL §10](STUDENT_GAME_UX_SOCIAL.md#10-cài-đặt)) hoặc đang làm bài kiểm tra có giờ/thử thách solo; thông báo cũ khi vào game không bật toast hàng loạt. Chạm toast → đánh dấu đã đọc và mở màn đích; màn đích chưa có trong client (lời mời kết bạn F095, lời mời party F102) → mở hộp thông báo. Toast gộp "Em có n bài nhà trường giao chưa làm" của lần làm mới đầu phiên (F064-AC-21) giữ nguyên, không đổi số trên chuông; toast từng bài mới của F064-AC-20 nay là thông báo `assignment_new` của server.
- **Hộp thông báo** (`NotificationInbox`, cửa sổ giữa màn như Cài đặt: lớp phủ, khung tầng 1, thanh tiêu đề xanh "THÔNG BÁO", nút Đóng đỏ ✕): thông báo mới nhất trước, mỗi dòng là thẻ có icon theo loại (tim = kết bạn, nhóm = party, cặp sách = bài giao, ✓ = kết quả, sao = lên cấp, huy chương = thành tựu, "i" = báo cáo), câu theo ngôn ngữ đang chọn (thiếu khóa dịch → `title`/`body` của server), ngày + giờ, nhãn "MỚI" (`CountBadge`) cho mục chưa đọc lúc mở và nút "Xem" (icon →) khi client có màn đích (bài giao/kết quả → tab "Nhà trường giao"; lên cấp → "Hành trình của tôi"; thành tựu → S09; lời mời party → màn Nhóm ở mục lời mời — F102). Mở hộp = đánh dấu đã đọc các dòng của trang đã tải (WS `notification.item.mark_read` ≤ 100 id, mất kết nối → REST `markNotificationRead`); "Xem thêm" theo cursor; "Đã xem hết" (`markAllNotificationsRead`) chỉ hiện khi còn mục chưa đọc ở trang sau. Rỗng: Mây + "Chưa có thông báo nào. Khi bạn bè mời em hoặc nhà trường giao bài, thông báo sẽ hiện ở đây." — khi cờ F141 tắt (không hiện bài giao) câu không nhắc bài giao: "Chưa có thông báo nào. Khi bạn bè mời em hoặc có tin mới, thông báo sẽ hiện ở đây." (`ui.notification.inbox.empty.no_assignments`); lỗi: câu nhẹ nhàng + "Thử lại". Chỉ nickname và tên nội dung (R16). Ảnh: [F123 screenshots](../../specs/123-in-game-notifications/screenshots/).

**7. Dữ liệu & API.** Khi vào: `getGameProfile`, `getProgression`, `listQuests?status=active`, `listWorldAreas`, `getWorldExploration`, ví Xu (`getWallet`). Cập nhật realtime (không polling): `progression.xp.updated`, `progression.level.reached` (mở S07), `quest.progress.updated`, `world.area.unlocked`, `notification.item.created`, `hub.instance.assigned`, chat theo [CHAT_SYSTEM](../03-social-multiplayer/CHAT_SYSTEM.md). Vào vùng: `enterWorldArea`. Bài nhà trường giao: `listMyAssignments` (`GET /api/v1/learning/my-assignments`, đã có trong OpenAPI; [SCHOOL_LMS §11](../04-admin-portal/SCHOOL_LMS.md#11-api)) hoặc quest nguồn `assignment` trong `listQuests` [Confirmed].

**8. Trạng thái.**

| Trạng thái | Hiển thị |
|---|---|
| Đang vào vùng | Màn chuyển vùng (ảnh vùng + mẹo học tập), HUD ẩn |
| Không có quest | Theo dõi quest hiện "Nói chuyện với Mây để nhận nhiệm vụ" |
| Mất kết nối realtime | Banner "Đang kết nối lại…"; nhân vật dừng; nút tương tác mờ |
| Đạt trần XP ngày | Thanh XP có biểu tượng mặt trăng + tooltip "Hôm nay em đã nhận đủ XP, phần học vẫn được ghi nhận" |
| Nhắc nghỉ | Hộp nhẹ của Mây theo [CHILD_SAFETY](../10-security/CHILD_SAFETY.md) |
| Đang trong party/boss | `PartyChip` (F102 `PartyHud`, cột phải dưới "Thêm": nút "Nhóm" + dải chân dung từng thành viên — vương miện, huy hiệu ✓ khi sẵn sàng, khung xám + wifi gạch khi mất kết nối — và băng "Trưởng nhóm đang kết nối lại…"); vào boss thì HUD chuyển sang bố cục S06 |

**9. Tương tác & phản hồi.** XP tăng: số bay từ nguồn lên thanh XP (≤ 0,8 s). Quest bước hoàn thành: dấu ✓ + âm nhỏ. `ContextActionButton` đổi nhãn khi lại gần đối tượng; cạnh nó là chip tên nơi (§6a). Nút 🏠 "Về Quảng trường" ≤ 1 thao tác (xác nhận nếu đang trong hoạt động).

**10. Khác biệt theo grade band.** `g1_3`: ẩn minimap, theo dõi 1 quest với hình NPC lớn, bấm-để-đi bật, chat chỉ hiện nút; `g4_5`: theo dõi 2 quest, minimap; `g6_9`: theo dõi 3 quest, minimap, khung chat mở trên PC.

**11. Song ngữ.** Khóa: `ui.hub.level_title`, `ui.hub.xp_label`, `ui.hub.quest_tracker.title`, `ui.hub.quest_tracker.empty`, `ui.hub.quest_tracker.view_all`, `ui.hub.assignments_count`, `ui.hub.action.<verb>` (`talk`, `pick_up`, `enter`, `read`), `ui.hub.home`, `ui.hub.daily_cap_reached`, `ui.hub.party_chip`. Tên vùng/khu/NPC lấy từ dữ liệu `i18nText`; chế độ hiển thị song song: "Vương quốc Số · Math Kingdom". Chuỗi dài nhất: tên khu + chương ở `AreaTitle` (giới hạn 1 dòng, xuống dòng không được — dùng dấu "…" và tooltip).

**12. Trợ năng.** Phím tắt hiện trên nút (PC); chế độ tương phản cao viền chữ HUD; giảm chuyển động tắt số bay và rung camera; mọi thông báo có thể mở lại trong 🔔.

**13. Hiệu năng máy tầm trung.** HUD ≤ 60 Control; cập nhật theo event; minimap là ảnh 2D vẽ sẵn của khu + marker (không camera thứ hai); tối đa 3 toast, gộp toast cùng loại; tên người chơi khác dùng `Label3D` chỉ trong bán kính hiển thị (≤ 20 nhân vật, [ADR-0057](../adr/ADR-0057-chay-tren-may-tam-trung-hang-thiet-bi-va-ngan-sach-hieu-nang.md)); HUD không gây thêm > 10 draw call.

**14. An toàn/riêng tư.** Nhân vật khác chỉ hiện nickname + danh hiệu; chạm vào nhân vật khác mở thẻ nhỏ có "Kết bạn", "Mời party", "Chặn", "Báo cáo" (≤ 2 chạm).

**15. AC.**

| Mã | Tiêu chí |
|---|---|
| AC-UX-0301 | Mọi chức năng chính (bản đồ, nhiệm vụ, túi đồ, bạn bè, party, chat, cài đặt, về Quảng trường) mở được trong ≤ 2 thao tác từ HUD trên cả PC và mobile |
| AC-UX-0302 | XP/Xu/quest cập nhật trên HUD trong ≤ 1 s sau message realtime, không polling |
| AC-UX-0303 | Trên máy tầm trung, HUD không làm FPS cảnh Hub giảm quá 5% so với khi ẩn HUD |
| AC-UX-0304 | Vùng giữa màn không có panel cố định; HUD không che safe area trên điện thoại có notch |

---

## S04 — World map

**1. Mục đích.** Cho học sinh thấy toàn bộ thế giới 8 vùng đất, vùng nào đã mở và cần gì để mở, tiến độ khám phá, và dịch chuyển nhanh bằng cổng gió ([WORLD_DESIGN §3, §6–§8](../01-game-design/WORLD_DESIGN.md)).

**2. Người dùng & khối.** Mọi học sinh. Vùng môn học bị trường tắt không hiển thị.

**3. Điểm vào / ra.** Vào: phím M / nút 🗺, NPC dẫn đường, thông báo "Vùng mới đã mở". Ra: đóng (về S03) hoặc dịch chuyển (màn chuyển vùng → S03 ở vùng đích).

**4. Bố cục Web/PC**

```text
┌───────────────────────────────────────────────────────────────────────────┐
│ Bản đồ thế giới                               Đã khám phá 37%   [✕ Esc]     │
├───────────────────────────────────────────────────┬───────────────────────┤
│        (Bản đồ minh họa 2D vẽ tay, zoom/pan)      │ Vương quốc Số          │
│   [Rừng Ngôn Ngữ 42%]      [Núi Thử Thách 🔒]     │ Math Kingdom           │
│            ╲                 ╱                    │ Chương 1 · đang làm    │
│      [Thị trấn Trung Tâm ★ bạn đang ở đây]        │ Khám phá: 60% ████░░   │
│            ╱       │        ╲                     │ • Điểm khám phá 6/10   │
│ [Vương quốc Số 60%] [Đảo Khoa Học 15%] [Đấu trường]│ • Vật sưu tầm 3/8      │
│                    │                              │ • Quest khu vực 4/7    │
│     [Vương quốc Lịch Sử 0%]  [Đại dương Khám Phá 🔒]│ [Dịch chuyển (cổng gió)]│
│  Chú thích: ◎ cổng gió đã kích hoạt  🔒 chưa mở   │ Bạn bè ở đây: 2        │
└───────────────────────────────────────────────────┴───────────────────────┘
Vùng khóa → panel phải: "Mở khi: hoàn thành ≥ 1 chương môn học (0/1)" + nút "Xem nhiệm vụ gợi ý"
```

**5. Bố cục Mobile** (điện thoại ngang: panel chi tiết thành bảng trượt từ phải 40% màn; tablet: như PC)

```text
┌──────────────────────────────────────────────────────────────┐
│ Bản đồ thế giới     Khám phá 37%                       [✕]   │
│  (bản đồ 2D, kéo/chụm để zoom)        ┌──────────────────────┐│
│   [Rừng 42%]   [Núi 🔒]               │ Vương quốc Số  60%    ││
│      [Thị trấn ★]                     │ Chương 1 · đang làm   ││
│ [V.q.Số 60%] [Đảo 15%] [Đấu trường]   │ [ Dịch chuyển ]       ││
│                                       └──────────────────────┘│
└──────────────────────────────────────────────────────────────┘
```

**6. Thành phần.** `WorldMapCanvas` (ảnh 2D + vùng bấm được), `RegionPin` (trạng thái: hiện tại/mở/khóa/có sự kiện), `ProgressRing`, `RegionDetailPanel`, `UnlockRequirementList`, `TeleportButton`, `Legend`.

**7. Dữ liệu & API.** `listWorldAreas` (trạng thái mở/khóa + điều kiện còn thiếu), `getWorldExploration` (%, điểm khám phá, vật sưu tầm, chương), `enterWorldArea` (dịch chuyển qua cổng gió; 403 `AREA_LOCKED` hiển thị điều kiện), WS `world.area.unlocked` (hiệu ứng mở khóa khi đang mở bản đồ). Vị trí bạn bè trên bản đồ: chỉ số lượng bạn ở vùng, theo presence ([SOCIAL_SYSTEM](../03-social-multiplayer/SOCIAL_SYSTEM.md)).

**8. Trạng thái.** Đang tải: ảnh bản đồ hiện ngay (đóng gói sẵn), số liệu hiện skeleton. Vùng khóa: tô xám nhẹ + 🔒 + điều kiện bằng lời. Vùng có sự kiện: biểu tượng lấp lánh. Lỗi tải số liệu: bản đồ vẫn dùng được, chỉ ẩn %. Mất mạng: nút Dịch chuyển mờ.

**9. Tương tác & phản hồi.** Chạm/nhấp vùng → panel chi tiết; nhấp đúp → dịch chuyển (PC). Mở khóa vùng mới: đám mây tan dần trên vùng + âm thanh, Mây giới thiệu một câu. Không có hiệu ứng mất tiến độ.

**10. Khác biệt theo grade band.** `g1_3`: bản đồ dạng "bảng chọn hình" — mỗi vùng đã mở là một thẻ lớn có **icon vùng** (`area_<icon_key>`, DESIGN_SYSTEM §5.1) **phía trên tên ngắn** của vùng (F096: thẻ trống không chữ không dùng được), chạm là dịch chuyển (không cần đi bộ, theo WORLD_DESIGN §6), không hiện %; vùng đang đứng hiện nhưng không chọn được; danh sách cho khối lớn hơn: icon, tên trên tiến độ/điều kiện (xuống dòng trong cột riêng), nút "Đến đây" có chữ; `g4_5`: bản đồ + % khám phá; `g6_9`: thêm chi tiết điểm khám phá/vật sưu tầm.

**11. Song ngữ.** Khóa: `ui.worldmap.title`, `ui.worldmap.explored_percent`, `ui.worldmap.you_are_here`, `ui.worldmap.locked`, `ui.worldmap.unlock_when`, `ui.worldmap.teleport`, `ui.worldmap.friends_here`, `ui.worldmap.legend.*`. Tên vùng là dữ liệu `i18nText` theo [ADR-0056](../adr/ADR-0056-game-song-ngu-viet-anh.md) (vi "Đại dương Khám Phá" / en "Discovery Ocean"); bật hiển thị song song thì `RegionPin` hiện tên phụ cỡ nhỏ. Ảnh bản đồ **không chứa chữ** (chữ vẽ bằng UI để dịch được). Chuỗi dài nhất: điều kiện mở khóa.

**12. Trợ năng.** Điều hướng bàn phím giữa các vùng (mũi tên), đọc to tên vùng + trạng thái; màu khóa/mở kèm biểu tượng.

**13. Hiệu năng máy tầm trung.** Bản đồ là **ảnh 2D** (2048×1152, nén theo nền tảng) + ≤ 30 marker, không render 3D; zoom/pan bằng transform của Control; số liệu tải một lần khi mở, cache 60 s.

**14. An toàn/riêng tư.** Chỉ hiện số bạn bè ở mỗi vùng, không hiện vị trí chính xác hay người lạ.

**15. AC.**

| Mã | Tiêu chí |
|---|---|
| AC-UX-0401 | Vùng khóa luôn hiện điều kiện mở bằng lời và tiến độ (ví dụ 0/1 chương); không có lựa chọn mở bằng Xu |
| AC-UX-0402 | Dịch chuyển tới vùng đã mở hoàn tất (gồm màn chuyển vùng) trong ngân sách chuyển vùng của ADR-0057 |
| AC-UX-0403 | `g1_3` dịch chuyển tới vùng bất kỳ đã mở bằng 1 chạm |
| AC-UX-0404 | Mở bản đồ trên máy tầm trung ≤ 200 ms (ảnh đã nạp sẵn) |

---

## S05 — Quest journal

**1. Mục đích.** Nơi học sinh xem và quản lý mọi nhiệm vụ: chính (theo chương), phụ, ngày/tuần, học tập, khám phá, party, thử thách, sự kiện — và **bài nhà trường giao** — với bước tiếp theo rõ ràng ([QUEST_SYSTEM](../01-game-design/QUEST_SYSTEM.md), [SCHOOL_LMS](../04-admin-portal/SCHOOL_LMS.md) FR-LMS-006).

**2. Người dùng & khối.** Mọi học sinh.

**3. Điểm vào / ra.** Vào: phím J / nút 📜, "Tất cả" trong theo dõi quest, NPC Bưu tá Nhím (bài giao). Ra: đóng; "Theo dõi"; "Đi tới" (đặt điểm đến trên minimap hoặc dịch chuyển); "Bắt đầu" bước học tập (S16).

**4. Bố cục Web/PC**

```text
┌───────────────────────────────────────────────────────────────────────────┐
│ Nhật ký nhiệm vụ                                                 [✕ Esc]   │
├───────────────┬───────────────────────────────┬───────────────────────────┤
│ Đang làm (5)  │ ★ Sửa cây cầu        Chương 1 │ Sửa cây cầu                │
│ Nhà trường(2) │ ☐ Bài: Phép nhân bảng 3  Hạn T6│ Vương quốc Số · Ông Số     │
│ Ngày (3)  ⟳4h │ ○ Daily: 3 bài Toán    1/3    │ "Cây cầu đá bị gãy…"       │
│ Tuần (3)      │ ○ Khám phá bờ biển     2/5    │ Bước:                      │
│ Sự kiện       │ ○ Party: Rồng Phân Số  (nhóm) │ ✓ 1 Gặp Ông Số             │
│ Đã xong       │                               │ ▶ 2 Giải 5 câu đo độ dài   │
│               │                               │ ○ 3 Mang đá về cầu         │
│ [Lọc môn ▾]   │                               │ Phần thưởng: 120 XP, 30 Xu │
│               │                               │ [Theo dõi] [Đi tới] [Bắt đầu]│
└───────────────┴───────────────────────────────┴───────────────────────────┘
```

**5. Bố cục Mobile** (điện thoại ngang: hai cột — danh sách và chi tiết; nhóm thành tab trên đầu; tablet: ba cột như PC)

```text
┌──────────────────────────────────────────────────────────────┐
│ Nhiệm vụ [Đang làm][Nhà trường giao 2][Ngày][Tuần][Sự kiện][Xong] [✕]│
├──────────────────────────┬───────────────────────────────────┤
│ ★ Sửa cây cầu      C.1   │ Sửa cây cầu · Ông Số               │
│ ☐ Phép nhân bảng 3 T6    │ ✓ Gặp Ông Số                       │
│ ○ Daily 3 bài Toán 1/3   │ ▶ Giải 5 câu đo độ dài             │
│ ○ Khám phá bờ biển 2/5   │ 120 XP · 30 Xu                     │
│                          │ [Theo dõi] [Đi tới] [ Bắt đầu ]     │
└──────────────────────────┴───────────────────────────────────┘
```

**6. Thành phần.** `FilterTabs`, `QuestList` (ảo hóa), `QuestRow` (loại, tên, tiến độ, hạn), `QuestDetail` (NPC, mô tả, danh sách bước, phần thưởng), `StepList`, `RewardChips`, `DeadlineBadge`, `ResetCountdown` (ngày/tuần), `ActionBar`.

**7. Dữ liệu & API.** `listQuests` (lọc trạng thái/loại), `getQuest`, `acceptQuest`, `abandonQuest`, `startQuestActivity` (bước học tập → S16), `reportQuestStep` (bước không học tập, do server xác nhận), WS `quest.progress.updated`. Bài nhà trường giao: `listMyAssignments` (xem S03). Phiên bản nội dung đã ghim theo quest đang làm ([CONTENT_MODEL](../02-learning/CONTENT_MODEL.md), ADR-0043): journal hiển thị theo version đã ghim.

**8. Trạng thái.** Rỗng (tab Đang làm): "Hãy tìm NPC có dấu ! để nhận nhiệm vụ" + nút "Hỏi Mây". Bài giao quá hạn: nhãn "Đã quá hạn — vẫn làm được nếu bài cho phép nộp muộn" (`late_policy`) (màu trung tính). Quest thất bại (theo điều kiện thất bại): "Thử lại" không phạt, không mất phần đã xong. Hết hạn daily/weekly: mờ và chuyển vào "Đã xong/hết hạn". Đang tải: skeleton 5 hàng.

**9. Tương tác & phản hồi.** "Theo dõi" ghim lên HUD (tối đa theo grade band). "Đi tới": đặt điểm đến + đường dẫn sáng trên mặt đất trong vùng hiện tại; khác vùng thì đề xuất dịch chuyển. Hủy quest có hộp xác nhận. Hoàn thành quest: hộp phần thưởng ngắn rồi về danh sách.

**10. Khác biệt theo grade band.** `g1_3`: chỉ 3 tab (Đang làm, Nhà trường giao, Đã xong); thẻ quest và hướng dẫn bước có lồng tiếng + phụ đề kèm icon, mỗi quest một thẻ lớn có hình NPC, bước hiển thị bằng biểu tượng; `g4_5`: đủ tab, ẩn bộ lọc môn; `g6_9`: đủ tab + lọc môn + sắp xếp theo hạn.

**11. Song ngữ.** Khóa: `ui.quest.title`, `ui.quest.tab.active|assigned|daily|weekly|event|done`, `ui.quest.track`, `ui.quest.untrack`, `ui.quest.go_to`, `ui.quest.start`, `ui.quest.abandon`, `ui.quest.abandon_confirm`, `ui.quest.reward`, `ui.quest.due`, `ui.quest.overdue`, `ui.quest.resets_in`, `ui.quest.empty`. Tên/mô tả/bước quest là `i18nText`; bài giao do nhà trường đặt tên chỉ có ngôn ngữ người tạo nhập (hiển thị nguyên văn). Chuỗi dài nhất: mô tả quest (cuộn trong panel).

**12. Trợ năng.** Danh sách đọc theo thứ tự hàng; trạng thái bước bằng biểu tượng + chữ; bàn phím ↑/↓ chọn quest, Enter mở hành động chính.

**13. Hiệu năng máy tầm trung.** Danh sách ảo hóa (≤ 12 hàng tạo cùng lúc); chi tiết tải khi chọn; ảnh NPC là thumbnail 2D (ADR-0047); không xem trước 3D trong journal.

**14. An toàn/riêng tư.** Quest party chỉ hiện nickname thành viên; bài giao không hiện điểm của bạn khác.

**15. AC.**

| Mã | Tiêu chí |
|---|---|
| AC-UX-0501 | Bài nhà trường vừa publish xuất hiện ở tab "Nhà trường giao" và có thông báo 🔔 mà không cần khởi động lại game |
| AC-UX-0502 | "Bắt đầu" ở bước học tập mở S16 đúng hoạt động và version đã ghim |
| AC-UX-0503 | Quest thất bại/hết giờ không hiển thị thông điệp tiêu cực và giữ phần tiến độ hợp lệ theo QUEST_SYSTEM |
| AC-UX-0504 | Danh sách 100 quest cuộn mượt ≥ 30 FPS trên điện thoại tầm trung |

---

## S06 — Challenge / Boss

**1. Mục đích.** Chọn và chơi thử thách (11 loại, 5 mức độ khó) và boss nhiều phase, solo hoặc party; thấy rõ tiến độ boss, phase, thời gian và đóng góp — không tạo áp lực tiêu cực ([CHALLENGE_BOSS_SYSTEM](../01-game-design/CHALLENGE_BOSS_SYSTEM.md)).

**2. Người dùng & khối.** Mọi học sinh; `g1_3` chỉ mở easy–hard theo mặc định. Party vào boss khi mọi thành viên đủ điều kiện khối.

**3. Điểm vào / ra.** Vào: cổng thử thách/NPC ở vùng, Núi Thử Thách, quest bước `challenge`/`boss`, Party lobby (S10). Ra: kết quả thử thách/boss → S18 (phần học tập) → S03; "Rời" giữa chừng.

Gồm 3 trạng thái màn: **(a) Chọn** (thông tin + độ khó) → **(b) Đang chơi** (HUD boss/challenge phủ lên thế giới, câu hỏi qua S16/S17) → **(c) Kết thúc** (tóm tắt + phần thưởng).

**4. Bố cục Web/PC**

```text
(a) Chọn
┌───────────────────────────────────────────────────────────────────────────┐
│ Rồng Phân Số · Boss Chương 1                                   [✕ Esc]     │
├──────────────────────────────┬────────────────────────────────────────────┤
│ (thumbnail boss render sẵn)   │ Chủ đề: Phân số (Toán 4) · 3 hiệp          │
│                              │ Độ khó: (Dễ)(●Thường)(Khó)(Chuyên gia🔒)    │
│                              │ Thời gian mỗi câu: 30 s · Lượt hôm nay 3/5  │
│                              │ Phần thưởng: Huy hiệu Rồng, 200 XP, 50 Xu  │
│                              │ Party: 3/4 sẵn sàng  [Mời thêm]            │
│                              │ [Chơi một mình]          [ Vào trận ]      │
└──────────────────────────────┴────────────────────────────────────────────┘

(b) Đang chơi — HUD boss
┌───────────────────────────────────────────────────────────────────────────┐
│ Rồng Phân Số  [██████████░░░░░░░░░ năng lượng 52%]   Hiệp 2/3  ⏱ 01:45     │
│ Party: Cú ✓ · Mèo ✓ · Rồng … · cần mỗi bạn đạt phần đóng góp [Rời]          │
│                         (thế giới 3D: boss + nhân vật)                     │
│         ┌──────────── Câu hỏi (S16/S17, panel giữa-dưới) ─────────┐        │
│         │ 3/4 + 1/8 = ?    (A) 7/8   (B) 4/12   (C) 1   (D) 5/8   │        │
│         └─────────────────────────────────────────────────────────┘        │
└───────────────────────────────────────────────────────────────────────────┘

(c) Kết thúc: "Hạ Rồng Phân Số!" hoặc "Em đã tới hiệp 2/3" + phần thưởng + [Xem kết quả học tập] [Về vùng]
```

**5. Bố cục Mobile** (điện thoại ngang; tablet: như PC)

```text
(b) Đang chơi
┌──────────────────────────────────────────────────────────────┐
│ Rồng Phân Số [███████░░░░ 52%] Hiệp 2/3 ⏱01:45        [Rời]  │
│ Cú ✓  Mèo ✓  Rồng ✓ (đã đạt phần đóng góp)                    │
│               (boss 3D, camera cố định)                       │
│ ┌──────────────────────────────────────────────────────────┐ │
│ │ 3/4 + 1/8 = ?                                             │ │
│ │ [ 7/8 ] [ 4/12 ] [ 1 ] [ 5/8 ]     (nút ≥ 48/64 dp)        │ │
│ └──────────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────────┘
(a) Chọn: thumbnail trên-trái, thông tin + độ khó dạng danh sách cuộn bên phải, nút "Vào trận" cố định dưới-phải.
```

Trong lúc chơi trên mobile **ẩn joystick** (camera cố định kiểu sân khấu) để vùng câu hỏi đủ rộng.

**6. Thành phần.** `ChallengeInfoCard`, `DifficultySelector` (khóa kèm điều kiện), `AttemptCounter`, `RewardPreview`, `PartyReadyList`, `BossEnergyBar`, `PhaseIndicator`, `PhaseTimer`, `ContributionList` (tiến độ cá nhân so với `min_contribution`, không xếp hạng), `QuestionPanelHost` (nhúng renderer S16/S17), `ResultSummary`.

**6a. Thử thách solo trong client (F069, [Confirmed — F069 Clarifications 2026-11-26]).** (a) Chọn: cửa sổ "Núi Thử Thách" — chip loại (từ dữ liệu), danh sách thẻ (tên, loại, "Còn n lượt hôm nay"), thẻ thông tin (mô tả, luật, thời gian, sức bền bằng tim, thưởng lần đầu); phần "Chọn độ khó" + nút "Vào" luôn hiện dưới phần chi tiết (không phải cuộn). Chỉ hiện mức server trả; mức khóa chỉ hiện khi có lý do của server (icon khóa + "Chuyên gia: Dành cho các anh chị lớp lớn hơn"); thử thách cần nhóm không có nút chơi một mình. Hết lượt: lời hết lượt + nút "Luyện tập" (Bản đồ); nghỉ chờ: "Nghỉ một chút nhé, thử lại sau mm:ss" theo đồng hồ server, "Vào" khóa. (b) Đang chơi: dải ngang trên cùng (`ChallengeHud`: tên, thanh thời gian — `g1_3` không số giây, lớp 4–9 thêm mm:ss — tim sức bền, "Đã làm n · Điểm", "Tiếp tục", "Dừng lại"); màn làm bài (S16) nằm dưới dải; "Dừng lại" luôn qua hộp xác nhận có Mây. (c) Kết thúc: Mây + "Hoàn thành thử thách!" hoặc "Em đã hoàn thành n hoạt động" + "Ôn lại một chút rồi thử lại nhé, em làm được mà!" (không chữ "Thất bại"), chip phần thưởng server đã cấp, nút "Núi Thử Thách" và "Tuyệt!". Boss (S06 boss) thuộc F110.

**6b. Boss trong client (F110, [Confirmed — F110 Clarifications 2026-11-28]).** (a) Chọn: cửa sổ "Boss của vùng đất" (cổng/NPC `open_ui` `boss_info`): mỗi boss một thẻ — hình boss, tên, "n hiệp · Nhóm 2–4 bạn · Chơi một mình hoặc cùng bạn", nút "Chơi một mình" (chỉ khi server cho `solo`) và "Rủ bạn" (mở Nhóm S10); boss chỉ party chỉ có "Rủ bạn". (b) Đang chơi: màn `BossArena` 2D phủ thế giới tạm dừng (sân khấu cố định, không joystick/camera): dải HUD xanh đậm — tên boss, "Hiệp n/total", đồng hồ phase (lớp 1–3 chỉ thanh, lớp 4–9 thêm mm:ss), "Chat nhóm" (boss party), "Rời" (qua hộp xác nhận); hàng thanh năng lượng + "Năng lượng 52%"; hàng thẻ thành viên: trong lobby ✓ "Sẵn sàng"/đồng hồ "Đang chờ", trong phase ✓ "Đã đạt phần"/đồng hồ "Đang cố gắng" (không số, không xếp hạng), thẻ của em thêm "n câu đúng", bạn mất kết nối thẻ mờ + "Đang kết nối lại", câu yêu cầu đóng góp bằng lời. Dưới: boss 3D bên trái ([CHARACTER_SYSTEM §4.3](../01-game-design/CHARACTER_SYSTEM.md#43-nhân-vật-sống-idle-npc-boss-xem-trước); câu thoại ≤ 2 s; trên điện thoại nói qua băng thông báo), bảng câu hỏi bên phải (renderer S16, chạm là trả lời). Đúng: tia sáng bay vào boss + "Tia sáng trúng boss rồi!"; sai: boss lắc lư "phản đòn" + giải thích, không chữ "Sai". (c) Kết thúc: cửa sổ kết quả có Mây — "Hạ {boss}!" + chip phần thưởng của em, hoặc "Em đã tới hiệp n/total" + gợi ý ôn; nút "Về vùng đất"/"Về nhóm". (d) **Điện thoại (chế độ compact F125, cạnh ngắn < 500 dp) [Confirmed — F110 Clarifications 2026-11-28 (polish)]:** HUD chỉ hai hàng ngắn — hàng 1: tên boss · "Hiệp n/total" · đồng hồ · thanh năng lượng chỉ ghi "52%" (chữ "Năng lượng 52%" trong tooltip, biểu tượng lửa) · "Chat nhóm" · "Rời"; hàng 2: thẻ thành viên gọn = biểu tượng ✓/đồng hồ + nickname in đậm (+ "n câu đúng" trong viên riêng của em), chữ trạng thái nằm trong tooltip, riêng bạn mất kết nối luôn ghi "Đang kết nối lại". Câu yêu cầu đóng góp nói trong lobby nhóm (bảng câu hỏi đang trống), không chiếm chỗ trong hiệp; boss solo không bao giờ hiện câu này. Dải thông báo (câu thoại boss, "Thử lại hiệp này…", "Đang kết nối lại…") và phản hồi đúng/sai (thay chỗ câu thoại boss) nằm cạnh các thẻ ở hàng 2 của HUD, không thành dải riêng trên câu hỏi; câu thoại mở hiệp bỏ qua trên điện thoại (câu hỏi tới cùng lúc), câu thoại khi qua hiệp vẫn nói; nên mọi ô đáp án luôn nằm trọn trong màn hình, không phải cuộn (vi/en; kiểm bởi `F110Matrix.answers_cut`). Thuật ngữ hiển thị tiếng Việt của "phase" là **"hiệp"** ("Hiệp 1/2", "Thử lại hiệp này với câu hỏi mới", "Em đã tới hiệp n/total"); tiếng Anh "Round".

**7. Dữ liệu & API.** Thử thách: `listGameChallenges`, `getGameChallenge`, `startGameChallenge`, `nextChallengeActivity`, `getGameChallengeAttempt`, `abandonGameChallengeAttempt`, WS `challenge.attempt.updated`. Boss: `listBosses`, `createBossEncounter`, `getBossEncounter`, `leaveBossEncounter`; WS lệnh `boss.encounter.ready`, `boss.answer.submit`; WS sự kiện `boss.encounter.updated`, `boss.phase.started`, `boss.phase.completed`, `boss.encounter.ended`. Chấm điểm do server ([ADR-0016](../adr/ADR-0016-server-authoritative-scoring-answer-key-khong-bao-gio-roi-se.md)); timer hiển thị theo `deadline_at` của server.

**8. Trạng thái.**

| Trạng thái | Hiển thị |
|---|---|
| Hết lượt hôm nay | "Em đã dùng hết lượt hôm nay, quay lại vào ngày mai nhé" + gợi ý luyện tập không giới hạn |
| Cooldown sau thất bại (mức khó) | Đồng hồ đếm ngược nhẹ + gợi ý ôn LO |
| Chờ party | Danh sách sẵn sàng; người chưa sẵn sàng có biểu tượng đồng hồ |
| Trả lời sai | Boss "phản đòn" vui, giải thích ngắn; thanh năng lượng **không** tăng lại |
| Hết giờ phase | "Thử lại hiệp này với câu hỏi mới", giữ phase trước |
| Mất kết nối | "Đang kết nối lại…" trong thời gian grace của boss ([MULTIPLAYER_GAMEPLAY](../03-social-multiplayer/MULTIPLAYER_GAMEPLAY.md)); về lại đúng phase |
| Kết thúc chưa hạ boss | "Em đã tới hiệp 2/3" + LO nên ôn, không chữ "Thất bại" |

**9. Tương tác & phản hồi.** Đúng: hiệu ứng tia sáng bắn vào boss, thanh năng lượng giảm, rung nhẹ (mobile). Chuyển phase: boss đổi hình dạng ≤ 2 s, câu thoại song ngữ. Hạ boss: pháo hoa ngắn + phần thưởng. Không hiển thị bảng "ai kém nhất" trong party.

**10. Khác biệt theo grade band.** `g1_3`: chỉ easy–hard, thời gian/câu ×1,5 (giá trị thuộc CHALLENGE_BOSS_SYSTEM), timer dạng thanh màu không có số giây, đọc to câu hỏi; `g4_5`: timer có số; `g6_9`: hiện thêm hệ số thưởng theo độ khó.

**11. Song ngữ.** Khóa: `ui.challenge.difficulty.easy|normal|hard|expert|legendary`, `ui.challenge.attempts_left`, `ui.challenge.time_per_question`, `ui.challenge.solo`, `ui.challenge.enter`, `ui.challenge.no_attempts`, `ui.boss.energy`, `ui.boss.phase`, `ui.boss.need_contribution`, `ui.boss.leave`, `ui.boss.leave_confirm`, `ui.boss.defeated`, `ui.boss.reached_phase`, `ui.boss.retry_phase`. Tên boss, câu thoại boss (`presentation`) là `i18nText`. Câu hỏi hiển thị theo ngôn ngữ nội dung ([ADR-0056](../adr/ADR-0056-game-song-ngu-viet-anh.md) §3). Chuỗi dài nhất: `ui.boss.need_contribution`.

**12. Trợ năng.** Timer có tùy chọn "thêm thời gian" nếu trường bật cho học sinh cần hỗ trợ [Confirmed]; thanh năng lượng có số %; âm thanh không phải là tín hiệu duy nhất.

**13. Hiệu năng máy tầm trung.** Cảnh boss là arena riêng nhẹ (ngân sách cảnh trong [PERFORMANCE_BUDGET](../08-game-client/PERFORMANCE_BUDGET.md)); tối đa 8 nhân vật; hiệu ứng tấn công dùng particle ≤ 200 hạt (preset Trung bình), tắt ở preset Thấp; camera cố định trên mobile; panel câu hỏi là Control 2D (không SubViewport 3D).

**14. An toàn/riêng tư.** Danh sách đóng góp chỉ hiện dấu ✓ khi từng bạn đã đạt phần đóng góp tối thiểu (`contribution_met` từ server — [CHALLENGE_BOSS_SYSTEM §3.5](../01-game-design/CHALLENGE_BOSS_SYSTEM.md)), **không** hiện số câu đúng của bạn khác; kết quả học tập riêng từng người.

**15. AC.**

| Mã | Tiêu chí |
|---|---|
| AC-UX-0601 | Mức độ khó bị khóa hiển thị điều kiện mở; `g1_3` không thấy expert/legendary khi chưa được trường bật |
| AC-UX-0602 | Timer phase khớp `deadline_at` của server (lệch hiển thị ≤ 1 s) |
| AC-UX-0603 | Trả lời sai không làm tăng lại năng lượng boss và không có từ ngữ tiêu cực |
| AC-UX-0604 | Mất kết nối trong grace rồi vào lại: về đúng phase, tiến độ không mất |
| AC-UX-0605 | Boss party 4 người ≥ 30 FPS trên điện thoại tầm trung ở preset Trung bình |

---

## S07 — Level-up

**1. Mục đích.** Ăn mừng khi học sinh lên cấp, cho thấy danh hiệu/phần thưởng mới và mục tiêu tiếp theo, rồi trả lại quyền điều khiển nhanh ([PROGRESSION_SYSTEM §4.3–§4.6](../01-game-design/PROGRESSION_SYSTEM.md#4-level-và-đường-cong-xp)).

**2. Người dùng & khối.** Mọi học sinh.

**3. Điểm vào / ra.** Vào: WS `progression.level.reached` (thường sau S18 hoặc hoàn thành quest). Nếu đang trong hoạt động có giờ (S06 phase, S16 bài kiểm tra), **hoãn** đến khi kết thúc. Ra: "Tuyệt!" về màn trước; "Trang bị ngay" mở S08 đúng vật phẩm; "Hành trình của tôi" mở lịch sử.

**4. Bố cục Web/PC**

```text
┌───────────────────────────────────────────────────────────────────────────┐
│                        (thế giới mờ phía sau — lớp tối 40%)                │
│                ┌─────────────────────────────────────────┐                │
│                │        ✦  LÊN CẤP 20!  ✦                 │                │
│                │   Danh hiệu mới: Người phiêu lưu         │                │
│                │   (nhân vật ăn mừng — xem trước 3D)       │                │
│                │   Phần thưởng: [🎩 Mũ thám hiểm][😊 Emote][Xu 50] │        │
│                │   Còn 640 XP nữa tới cấp 21               │                │
│                │ [Hành trình của tôi] [Trang bị ngay] [ Tuyệt! ]│          │
│                └─────────────────────────────────────────┘                │
└───────────────────────────────────────────────────────────────────────────┘
```

**5. Bố cục Mobile** (điện thoại ngang: thẻ chiếm 70% chiều cao, phần thưởng cuộn ngang; tablet: như PC)

```text
┌──────────────────────────────────────────────────────────────┐
│        ┌────────────────────────────────────────────┐        │
│        │ ✦ LÊN CẤP 20! ✦   Người phiêu lưu           │        │
│        │ (ăn mừng)   [🎩][😊][Xu 50]  ◀ ▶            │        │
│        │ [Trang bị ngay]              [ Tuyệt! ]      │        │
│        └────────────────────────────────────────────┘        │
└──────────────────────────────────────────────────────────────┘
```

**6. Thành phần.** `CelebrationModal`, `LevelBadgeLarge`, `TitleReveal`, `RewardCarousel` (độ hiếm theo màu `rarity.*` + biểu tượng), `AvatarPreview3D` (dùng lại của S02), `NextLevelHint`, `ActionBar`.

**6a. Lát cắt F069 [Confirmed — F069 Clarifications 2026-11-26].** Thẻ ăn mừng trên nền tối 40 %: Mây (vui) + bong bóng "Lên cấp 4!" / "Lên 2 cấp!" và "Danh hiệu mới: …", chip phần thưởng (Xu/XP cùng loại cộng gộp), không xem trước 3D (một viewport trên máy tầm trung). Cấp mới đến khi thẻ đang mở → thẻ đổi ngay thành "Lên n cấp!". Hoãn trong thử thách (tới khi đóng màn kết quả) và bài kiểm tra có giờ.

**7. Dữ liệu & API.** Payload `progression.level.reached` (level mới, danh hiệu, phần thưởng đã cấp); chi tiết: `getProgression`, `listProgressionLevels`; lịch sử: `listXpHistory` ("Hành trình của tôi"). Phần thưởng đã được server cấp idempotent trước khi hiển thị (không có nút "Nhận" phải bấm mới được).

**8. Trạng thái.** Nhiều level cùng lúc: hiển thị level cao nhất, gộp phần thưởng, ghi "Lên 2 cấp!". Phần thưởng chưa tải được ảnh: biểu tượng chung + tên. Mất mạng: modal vẫn hiển thị từ payload đã nhận. Đang trong hoạt động có giờ: xếp hàng, hiện sau.

**9. Tương tác & phản hồi.** Hiệu ứng ≤ 2,5 s (tia sáng + chữ lớn), âm thanh fanfare ngắn, rung nhẹ; bấm bất kỳ đâu ngoài nút để bỏ qua hiệu ứng; tự đóng sau 10 s nếu không thao tác (phần thưởng vẫn nằm trong túi đồ).

**10. Khác biệt theo grade band.** `g1_3`: chỉ một nút lớn "Tuyệt!", đọc to "Em đã lên cấp 20!", phần thưởng dạng hình lớn; `g4_5`: thêm "Trang bị ngay"; `g6_9`: thêm XP còn lại và "Hành trình của tôi".

**11. Song ngữ.** Khóa: `ui.levelup.title` (có tham số `{level}`), `ui.levelup.multi` (`{count}`), `ui.levelup.new_title`, `ui.levelup.rewards`, `ui.levelup.xp_to_next` (`{xp}`, `{next}`), `ui.levelup.equip_now`, `ui.levelup.journey`, `ui.levelup.ok`. Danh hiệu là `i18nText` (vi "Người phiêu lưu" / en "Adventurer"). Dùng định dạng số theo ngôn ngữ (vi "1.250", en "1,250"). Chuỗi dài nhất: `ui.levelup.xp_to_next`.

**12. Trợ năng.** Giảm chuyển động: thay hiệu ứng bằng thẻ tĩnh; thông báo cho trình đọc màn hình đọc level + danh hiệu; focus mặc định ở "Tuyệt!".

**13. Hiệu năng máy tầm trung.** Hiệu ứng là particle 2D ≤ 64 hạt + tween; xem trước 3D dùng lại `SubViewport` của S02 (nạp khi cần, giải phóng khi đóng); không dừng thế giới 3D nhưng giảm render scale nền 30% trong lúc modal mở.

**14. An toàn/riêng tư.** Không thông báo level-up của mình cho người lạ; bạn bè chỉ thấy level mới trên thẻ nickname.

**15. AC.**

| Mã | Tiêu chí |
|---|---|
| AC-UX-0701 | Level-up trong lúc làm bài có giới hạn thời gian không ngắt bài; modal hiện ngay sau khi kết thúc |
| AC-UX-0702 | Phần thưởng đã có trong túi đồ trước khi modal hiện; không có thao tác "nhận" bắt buộc |
| AC-UX-0703 | Hiệu ứng có thể bỏ qua bằng 1 thao tác; giảm chuyển động thay bằng thẻ tĩnh |
| AC-UX-0704 | Lên nhiều cấp cùng lúc chỉ hiện một modal gộp |

---

## Tổng hợp đề xuất phát sinh

| Loại | Nội dung | Nhãn |
|---|---|---|
| Endpoint | `GET /api/v1/game/profile/nickname-suggestions` (`suggestNicknames`) — gợi ý nickname duy nhất trong tenant theo ngôn ngữ | [Confirmed] |
| Endpoint | `GET /api/v1/learning/my-assignments` (`listMyAssignments`, đã có trong OpenAPI) — bài nhà trường giao cho học sinh hiện hành; gộp vào `listQuests` nguồn `assignment` | [Confirmed] |
| Quy ước | Ảnh minh họa bản đồ/nền không chứa chữ (để dịch) | [Confirmed] |
| Quy ước | Level-up hoãn khi đang trong hoạt động có giới hạn thời gian | [Confirmed] |
| Giới hạn | Nickname tối đa 24 ký tự | [Confirmed] |
