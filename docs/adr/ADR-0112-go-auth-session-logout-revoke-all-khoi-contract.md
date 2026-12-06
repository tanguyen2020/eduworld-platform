# ADR-0112 — Gỡ `createAuthSession`, `logout`, `revokeAllSessions` khỏi contract

> **Trạng thái:** Accepted · một phần supersedes ADR-0045 (đường dẫn trong SLO mục 2) · **Ngày:** 2026-12-07 · **OQ:** — (OQ F012-2) · **Tài liệu:** [API_DESIGN](../07-backend/API_DESIGN.md) · [KEYCLOAK_SSO](../09-identity/KEYCLOAK_SSO.md) · [MULTITENANCY](../06-architecture/MULTITENANCY.md) · [CODE_PLAN](../12-project/CODE_PLAN_CMS_LMS_FIRST.md) (D16) · [Chỉ mục ADR](README.md)

[Confirmed — owner "chốt hết", 2026-12-07]

## Bối cảnh

Spec public của module `identity` còn ba operation chưa bao giờ được hiện thực (không có handler trong `presentation`) và không client nào gọi:

- `createAuthSession` (`POST /api/v1/auth/session`) — bootstrap của luồng OIDC trình duyệt cũ (ADR-0007). Game đăng nhập bằng `/auth/game/*` từ ADR-0068 và lấy `PlayerBootstrap` từ `gameLogin`, `selectGameLoginTenant`, `refreshGameToken`; portal dựng phiên bằng `portalLogin` → `listMyTenants` → `getMyPermissions` → `getMe` (ADR-0091, F012-AC-08, RB-115). CODE_PLAN D16 đã ghi `/auth/session` là dấu vết OIDC cũ cần gỡ theo ADR-0068; F012 Clarifications chốt không làm (OQ F012-2).
- `logout` (`POST /api/v1/auth/logout`) — "đóng game session, thu hồi ticket" trái ADR-0083 mục 3: đăng xuất game là `endGameSession` (module game) rồi `gameLogout` (`POST /auth/game/logout`, module identity, ADR-0086 mục 6); portal dùng `portalLogout` (ADR-0091).
- `revokeAllSessions` (`POST /api/v1/auth/sessions:revoke-all`) — "đăng xuất trên mọi thiết bị". Không FR/AC nào trong PRD, KEYCLOAK_SSO, ACCOUNT_PROVISIONING hay SECURITY_ARCHITECTURE yêu cầu: học sinh chỉ có một game session (ADR-0031, takeover thu hồi phiên thiết bị cũ); đổi/đặt lại mật khẩu, khóa tài khoản, xử phạt và dọn học sinh đã thu hồi mọi phiên (KEYCLOAK_SSO §5.1, ADR-0085, ADR-0086); nhân sự đăng xuất bằng `portalLogout`. Mục "Đăng xuất trên mọi thiết bị" ở màn Cài đặt (STUDENT_GAME_UX_SOCIAL S15) chỉ là đề xuất chờ spec (F114-2 [Proposed]). Portal chỉ dùng operation này trong unit test middleware.

Giữ operation không có handler làm spec hứa một bề mặt API không tồn tại, gateway mở route chết (`/api/v1/auth/session`), ma trận authz phải mang dòng không bao giờ được test, và tài liệu tiếp tục mô tả luồng cũ.

## Quyết định

1. **Gỡ khỏi contract** `createAuthSession`, `logout`, `revokeAllSessions` (spec gộp `specs/openapi/eduworld-api.v1.yaml`, spec tách `identity.v1.yaml`, kiểu sinh của portal, ma trận route authz). Thay đổi breaking này được ghi trong `specs/breaking-allowlist.yaml` dẫn chiếu ADR này. Schema `PlayerBootstrap` giữ nguyên (dùng bởi `gameLogin`, `selectGameLoginTenant`, `refreshGameToken`).
2. **Gateway:** bỏ `/api/v1/auth/session` khỏi route public của APISIX; `GET /api/v1/me/tenants` giữ nguyên quy tắc cũ (không cần `X-Tenant-Id`).
3. **Route miễn `X-Tenant-Id`** (ADR-0065 mục 4, `tenant_header_required`): `/auth/game/login`, `/auth/game/tenant:select`, `/auth/portal/*`, `/me/tenants`, `/game/client-config`, health.
4. **Kiểm tra chéo tenant khi tạo phiên** (ADR-0026 mục 4, ADR-0031, ADR-0061) diễn ra ở `POST /auth/game/login`, `POST /auth/game/tenant:select`, `POST /auth/game/token:refresh` (game) và `POST /auth/portal/login` + `GET /me/tenants` (portal); `POST /game/sessions` vẫn kiểm `game_player` và quy tắc một thiết bị.
5. **SLO của ADR-0045 mục 2** đọc là: phần backend của `POST /auth/game/login` (không tính thời gian chờ Keycloak) + `POST /game/sessions` p95 ≤ 300 ms; refresh (`POST /auth/game/token:refresh`) p95 ≤ 200 ms. Mục tiêu từng bước ở [BACKEND_DESIGN](../07-backend/BACKEND_DESIGN.md) không đổi. AGENTS R30 nêu đường đăng nhập là `/auth/game/login`, `/auth/game/token:refresh`, `/game/sessions`.
6. **Mở lại "đăng xuất trên mọi thiết bị"** cần FR/AC trong PRD và một feature spec mới (operation mới có handler, test, ADR nếu đổi mô hình phiên); không khôi phục operation cũ.

## Hệ quả

(+) Contract chỉ còn operation có thật; gateway bớt một route chết; ma trận authz và tài liệu khớp luồng đăng nhập hiện hành (ADR-0068, ADR-0083, ADR-0086, ADR-0091). (−) Client bên ngoài nào dựa trên spec cũ sẽ không thấy ba operation (chưa từng chạy được nên không có lỗi runtime mới); nút "Đăng xuất trên mọi thiết bị" ở Cài đặt game không làm trong phiên bản này.

## Phương án đã loại

- **Hiện thực `createAuthSession`/`logout` theo spec cũ:** trùng `gameLogin`/`gameLogout`, trái ADR-0083 (logout của identity không đóng game session) và tăng bề mặt tấn công.
- **Giữ trong spec, đánh dấu `deprecated`:** vẫn phải giữ route gateway, dòng ma trận authz và tài liệu cho thứ không tồn tại.
- **Giữ `revokeAllSessions` chờ UX:** không có yêu cầu nào; khi có thì thiết kế lại theo mô hình phiên ADR-0086 (`game_auth_sessions`, phiên portal).

## Lịch sử thay đổi

| Ngày | Thay đổi | Nguồn |
|---|---|---|
| 2026-12-07 | Tạo ADR, Accepted | Owner ("chốt hết") |
| 2026-12-10 | Đánh số lại ADR-0111 → ADR-0112 khi đưa vào main (số 0111 đã dùng cho [ADR-0111](ADR-0111-cong-thuc-trong-van-ban-giao-hoc-sinh-bang-cho-giu-cho.md)); nội dung quyết định không đổi | Owner duyệt đưa vào main 2026-12-10 |
