# Account Provisioning

> Trạng thái: Draft · Phiên bản: 0.5 · Owner: Identity & Security Engineer · Cập nhật: 2026-12-07 (§2.1: đồng bộ realm role `tenant_staff`/`platform_staff` theo `user_role.changed`, gỡ role thu hồi phiên; reconciliation ghi issue `unexpected_org_member` vào `sis.reconciliation_issues`, lệnh `--once`) · 2026-12-04 (§3.4: cùng cơ chế nhận lại user Keycloak mồ côi cho tạo nhân sự `createTenantUser`/`createPlatformUser`, thêm điều kiện email, tenant và realm role) · 2026-12-04 (§3.4: lỗi giữa chừng → bù `enabled = false`, lần tạo sau nhận lại user Keycloak mồ côi có dấu `ew_provisioned_by = platform_common` thay vì `USERNAME_TAKEN` mãi — owner "chốt hết") · 2026-12-03 (§6d: timeout riêng `keycloak_password_write_timeout` cho request băm mật khẩu) · 2026-12-03 (§6d: realm policy từ chối mật khẩu sinh → 422 `PASSWORD_POLICY_VIOLATION`; gửi lại sau lỗi không chắc chắn, tuần tự hóa theo user) · 2026-11-28 (ADR-0104: học sinh tự đăng ký trong game vào tenant `common` — §1, §3.5 mới, §6d) · 2026-11-20 (owner chốt OQ F016-10: ẩn danh hóa giữ username Keycloak, `identity.users.username` = `anon.<user_id>`; username không chứa tên thật) · 2026-11-17 (§6d đặt lại mật khẩu học sinh; §3.4 `external_ref` = ExternalIdentity `platform_common` — quyết định Technical Architect · §3.4: quy tắc tạo học sinh tenant chung — username bắt buộc, mật khẩu sinh và trả một lần, lô `common_student_batch_max`, thành công một phần, replay không có mật khẩu; quyết định Technical Architect · 2026-11-17 (ADR-0074: saga gọi facade platform của module trong tiến trình thay internal HTTP; job chạy trong binary `worker`) · 2026-11-16 (§6: thu hồi phiên game giữ bằng refresh token — ADR-0086; §6b: dọn học sinh giữ user Keycloak enabled — quyết định Technical Architect)
> Liên quan: [KEYCLOAK_SSO](KEYCLOAK_SSO.md) · [IDENTITY_MAPPING](IDENTITY_MAPPING.md) · [SIS_INTEGRATION](SIS_INTEGRATION.md) · [EVENT_DESIGN](../07-backend/EVENT_DESIGN.md) · [MULTITENANCY §8](../06-architecture/MULTITENANCY.md) · ADR-0026 · OQ-01, OQ-02

> [!IMPORTANT]
> **Bỏ khái niệm lớp — [ADR-0095](../adr/ADR-0095-bo-khai-niem-lop-hoc-sinh-theo-khoi.md) (owner chốt 2026-11-21).** Provisioning tạo hồ sơ học sinh gắn trực tiếp một trường + một khối, không tạo enrollment; học sinh tenant chung do System Admin tạo với School ảo + khối (không lớp ảo); chuyển trường/lên khối cập nhật hồ sơ học sinh, phát `student.placement_changed`; dọn học sinh (ADR-0085) không còn cột lớp. Nội dung bên dưới còn nhắc lớp/enrollment/course/learning path/lịch/nhóm học tập sẽ được viết lại ở WP-I1 ([CODE_PLAN §4.2](../12-project/CODE_PLAN_CMS_LMS_FIRST.md#42-kế-hoạch-bỏ-khái-niệm-lớp-adr-0095)); khi mâu thuẫn, ADR-0095 và đoạn này thắng.

**Mục đích & phạm vi.** Nguồn chuẩn cho vòng đời tài khoản: tạo tài khoản (tự động từ SIS, tài khoản tenant chung do platform tạo; JIT là mở rộng sau — ADR-0063), đồng bộ membership Keycloak, chuyển trường ở phía tài khoản, khóa/vô hiệu hóa, dọn học sinh không đăng nhập và khôi phục, credential đăng nhập nhanh, saga platform.

## 1. Các con đường tạo tài khoản

| Con đường | Khi nào | Tạo Keycloak user? | Tạo EduWorld user? | Nhãn |
|---|---|---|---|---|
| **Automatic provisioning từ SIS** | SIS sync có học sinh mới (SIS không đồng bộ nhân sự, ADR-0072) | Có — nếu trường **không** có IdP (local user) | Có (`status=pending`) | [Confirmed] mặc định |
| **Pre-link với IdP** | Trường có IdP (Google/Microsoft/SIS SSO) | Không tạo trước; Keycloak tạo user khi first broker login và chỉ link nếu khớp | Có (`pending`) từ SIS | [Confirmed] |
| **JIT provisioning** | Đăng nhập lần đầu qua IdP trường, chưa có ExternalIdentity | Đã có (Keycloak) | Tạo/link nếu khớp bản ghi SIS và policy cho phép | **Ngoài Release 1.0** (ADR-0063), mở rộng sau |
| **Platform tạo tài khoản tenant chung** | System Admin tạo/import học sinh vào tenant `common` có chủ đích (§3.4) | Có (local user) | Có, kèm khối + lớp ảo theo khối, có audit | [Confirmed] ADR-0063 |
| **Học sinh tự đăng ký trong game** | Học sinh (cùng phụ huynh) tạo tài khoản trên màn "Tạo tài khoản" của game, chỉ vào tenant `common` (§3.5) | Có (local user, module identity gọi Admin API; realm vẫn `registrationAllowed = false`) | Có, kèm khối + bằng chứng đồng ý của phụ huynh, có audit | [Confirmed — owner 2026-11-28] ([ADR-0104](../adr/ADR-0104-hoc-sinh-tu-dang-ky-trong-game-vao-tenant-chung.md)) |
| **Thủ công** | Mọi nhân sự: nhà trường (School Admin, Academic Manager, Tenant Admin, Tenant Content Editor/Reviewer), đội platform (content team, Safety Team…) | Có — qua Admin Portal (`POST /tenant/users`, `/admin/user-roles`), module identity gọi Admin API; **email bắt buộc**, username/email kiểm tra trùng trên SSO và trong tenant (`409 USERNAME_TAKEN`/`EMAIL_TAKEN`, ADR-0069); kèm ít nhất một UserRole (`source = manual`) | Có, có audit | [Confirmed] |

Không có self-registration cho nhân sự và trên portal/Keycloak; học sinh chỉ tự đăng ký trong game vào tenant `common` theo §3.5 ([ADR-0104](../adr/ADR-0104-hoc-sinh-tu-dang-ky-trong-game-vao-tenant-chung.md), thay câu "Không có self-registration" cũ) [Confirmed — owner 2026-11-28].

**Định danh đăng nhập duy nhất (ADR-0067, [ADR-0069](../adr/ADR-0069-username-email-duy-nhat-theo-tenant-va-dang-nhap-khong-chon-tenant.md)) [Confirmed]:** một người một tài khoản SSO; mọi con đường trên đều kiểm tra `lower(username)` và `lower(email)` (nếu có) trên **SSO và `identity.users`** trước khi tạo/sửa (DB unique index + Keycloak `duplicateEmailsAllowed=false`). Dữ liệu theo tenant có `tenant_id NOT NULL` và mỗi `(tenant_id, user_id)` đúng một membership, nên username/email **không bao giờ trùng trong cùng tenant**. Chuẩn hóa: trim, Unicode NFC, chữ thường. Nhân sự bắt buộc có email; học sinh không bắt buộc (provisioning không gửi email học sinh lên Keycloak). **Một người, một tài khoản:** nhân sự làm việc ở nhiều trường/tenant dùng một User với nhiều membership và UserRole — SIS/import gặp người đã có tài khoản (khớp liên kết định danh SIS, email, hoặc mã nhân sự + xác nhận của Tenant Admin) thì thêm membership (enrollment hoặc UserRole) vào tài khoản sẵn có, không tạo tài khoản thứ hai. Soft-delete không giải phóng username/email đến khi ẩn danh hóa [Confirmed].

**Kết quả sau đăng nhập theo membership (ADR-0063)** — Release 1.0 học sinh chỉ đăng nhập username + password; tài khoản chỉ đến từ tenant SIS hoặc tenant chung do platform tạo:

| Membership của user (DB) | Kết quả |
|---|---|
| Đúng 1 tenant (tenant SIS hoặc tenant chung) | Vào thẳng tenant đó |
| Nhiều tenant (hiếm) | `403 TENANT_NOT_SELECTED` kèm danh sách; game chọn **sau** đăng nhập bằng `login_ticket` (`POST /auth/game/tenant:select`, ADR-0068); portal chọn sau đăng nhập và gửi `X-Tenant-Id` (membership kiểm tra ở backend, không token mới — ADR-0091). Không nhập lại mật khẩu |
| Không thuộc tenant chung và không thuộc tenant SIS nào | **Không cho đăng nhập**: `403 ACCOUNT_NOT_PROVISIONED`, ghi audit, `keycloak-provisioner` thu hồi phiên Keycloak vừa tạo (theo `sid`); không tạo user/membership, **không** tự đưa vào tenant chung |

Thuật toán đầy đủ: [IDENTITY_MAPPING §3](IDENTITY_MAPPING.md#3-thuật-toán-resolve).

## 2. Automatic provisioning (trường không có IdP)

```mermaid
sequenceDiagram
  participant W as worker (sis)
  participant DB as PostgreSQL
  participant KC as Keycloak Admin API
  participant O as outbox
  W->>DB: Apply student mới (identity.users pending, org.students, enrollment)
  W->>O: student.provisioning_requested
  O-->>W: consumer keycloak-provisioner
  W->>KC: POST /users (username = login_username từ SIS hoặc sinh theo mẫu, enabled=true,\nattributes: eduworld_user_id, ew_tenant, ew_sis_connection, ew_external_id, KHÔNG email cho học sinh)
  KC-->>W: 201 Location: users/{kc_id}
  W->>KC: Gán realm role student, thêm làm member của Organization = Tenant của học sinh (§2.1)
  W->>KC: Đặt mật khẩu tạm (temporary=true) — hoặc để trống chờ nhà trường in thẻ đăng nhập
  W->>DB: INSERT external_identities(iss, sub=kc_id, user_id)
  W->>DB: INSERT identity.sis_identity_links(user_id, tenant_id, school_id, sis_connection_id, student_external_id, status=active)
  W->>O: user.provisioned
```

- **Liên kết SIS nguồn (ADR-0046):** provisioning luôn ghi `identity.sis_identity_links` với khóa nguồn `(sis_connection_id, student_external_id)` — `student_external_id` chỉ duy nhất trong một SIS. Thuộc tính Keycloak `ew_tenant`, `ew_sis_connection`, `ew_external_id` chỉ là **gợi ý tra cứu nhanh**; database của module identity là nguồn quyết định, khi lệch thì DB thắng và job reconciliation ghi đè thuộc tính Keycloak.
- **Username không chứa tên thật** [Confirmed — owner 2026-11-20, F016]: username Keycloak được giữ nguyên khi ẩn danh hóa (§7, realm `editUsernameAllowed = false`), nên học sinh đặt theo mã (`hs.<school_code>.<student_code>` hoặc username SIS), nhân sự theo mã/viết tắt.
- Username mẫu [Confirmed]: `hs.<school_code>.<student_code>` (chữ thường, không dấu); nhân sự nhà trường tạo thủ công theo mã/viết tắt, quy ước `<vai trò>.<school_code>` (ví dụ demo: `ad.truong.a` School Admin, `qlcm.truong.a` Academic Manager — [LOCAL_DEVELOPMENT](../11-operations/LOCAL_DEVELOPMENT.md)).
- Mật khẩu ban đầu: sinh ngẫu nhiên, hiển thị **một lần** cho School Admin trong Admin Portal để in "thẻ đăng nhập" (lớp 1–5) hoặc gửi theo kênh của trường. EduWorld **không lưu** mật khẩu (Master Prompt §10.1). Bắt buộc đổi mật khẩu lần đầu với lớp 6–9 và mọi nhân sự; lớp 1–3 tùy trường [Confirmed].
- Idempotent: nếu `POST /users` trả 409 (username đã tồn tại) → tìm user theo attribute `eduworld_user_id`; khớp thì link, không khớp → `reconciliation_issue: duplicate_identifier` (thay `keycloak_username_conflict`).
- **Trùng định danh khi đồng bộ SIS/import (ADR-0067, [ADR-0069](../adr/ADR-0069-username-email-duy-nhat-theo-tenant-va-dang-nhap-khong-chon-tenant.md)):** username hoặc email của bản ghi mới trùng (không phân biệt hoa thường) với tài khoản khác — kể cả ở tenant khác hoặc đã soft-delete chưa ẩn danh hóa → **không tạo, không ghi đè**, bản ghi ở trạng thái `pending_identifier`, tạo `reconciliation_issue` loại `duplicate_identifier` (`field = username|email`, `conflicting_user_id` chỉ hiển thị cho System Admin; Tenant Admin chỉ thấy "định danh đã được dùng"). Xử lý: nếu xác định là **cùng một người** (liên kết định danh SIS hoặc Tenant Admin xác nhận) → thêm membership vào tài khoản sẵn có (hoặc gộp tài khoản bằng `POST /admin/users:merge` nếu đã lỡ tạo hai tài khoản); nếu là **người khác** → trường đổi username theo mẫu có mã trường.
- Service account `eduworld-sis-sync` chỉ có quyền tối thiểu (fine-grained admin permissions: manage users và manage organization members).

### 2.1. Đồng bộ membership Keycloak Organization (ADR-0026)

Mỗi **Tenant** (trường độc lập, đơn vị nhiều trường, hoặc tenant chung) là một Keycloak Organization; membership là điều kiện để đăng nhập khi chọn tenant đó, nên **chỉ dữ liệu EduWorld (SIS + UserRole, qua worker) quyết định membership**. Consumer `keycloak-membership` trong worker xử lý các event:

| Event | Hành động trên Keycloak | Ghi chú |
|---|---|---|
| `tenant.created` / `tenant.updated` (System Admin tạo/bật/tắt tenant) | Tạo/cập nhật Organization (alias = `keycloak_org_alias`, attribute `tenant_id`, `tenant_type`, `display_name`, `logo_url`, `login_code`); lưu `keycloak_org_id` | Tenant tắt → Organization `enabled=false`. Trường mới đồng bộ vào tenant `unit` không tạo Organization |
| `user.provisioned` / `student.synced` (học sinh mới hoặc có enrollment active) | Thêm member vào Organization của `students.tenant_id` | Học sinh chỉ là member **đúng một** tenant |
| `user_role.changed` (nhân sự) | Thêm vào mọi tenant-Organization nơi có UserRole còn hiệu lực; gỡ khỏi tenant không còn; gán/gỡ realm role `tenant_staff` (nhân sự có UserRole tenant hiệu lực) và `platform_staff` (có UserRole platform hiệu lực) qua adapter Keycloak Admin; chỉ chạm hai role này, so với role hiện có của user (redelivery không gọi lại); gỡ trước, gán sau; **gỡ role hoặc gỡ khỏi org → `POST users/{id}/logout`** (phiên cũ mang role đã mất bị thu hồi) rồi `user.access_revoked` cho mỗi org bị gỡ; audit `tenant_membership.synced` kèm `realm_roles_added`/`realm_roles_removed` [Confirmed — owner "chốt hết", 2026-12-07] (F010 T031; logout khi gỡ role là phương án an toàn nhất) | Một nhân sự có thể là member nhiều tenant (một tài khoản, ADR-0067). Học sinh không bao giờ nhận `tenant_staff`, kể cả khi có dòng UserRole lỗi) |
| `tenant_membership.changed` (chuyển sang trường thuộc tenant khác) | Gỡ khỏi org cũ → thêm vào org mới → `POST users/{id}/logout` (thu hồi phiên, refresh token đang gắn org cũ) → phát `user.access_revoked` cho realtime | Thứ tự bắt buộc: gỡ trước, thêm sau |
| `user.status_changed` → `deactivated` | Gỡ khỏi mọi org + `enabled=false` | |
| Chuyển trường **trong cùng tenant `unit`** | Không thay đổi membership | Chỉ cập nhật attribute `school_code` |
| Platform tạo/import học sinh tenant chung (§3.4) | Thêm member Organization `common` | Khi sau này khớp SIS của một tenant → gỡ `common`, thêm tenant đó |

Job reconciliation (§4) so sánh membership Keycloak với DB hằng đêm: member thừa → gỡ + issue `unexpected_org_member` (cảnh báo bảo mật vì có thể bị thêm tay); member thiếu → thêm. Mọi thay đổi membership ghi audit. Job `org-membership-reconcile` (24 h; chạy một lần bằng `worker --job=org-membership-reconcile --once`, mã thoát 0 xong, 1 sai tham số/không có job, 2 job lỗi): mỗi member thừa được gỡ rồi ghi **một dòng `sis.reconciliation_issues`** (`issue_type = unexpected_org_member`, không `school_id`/`sis_connection_id`, `refs = {organization_id, keycloak_user_id}`), event `sis.reconciliation_issue_raised` và audit `org_member.removed` + `reconciliation_issue.raised` trong cùng transaction — issue hiện ở màn "Xung đột đồng bộ" của System Admin như issue CSV khác [Confirmed — owner "chốt hết", 2026-12-07] (F010 T034, T046).

## 3. JIT provisioning

> **Ngoài Release 1.0 (ADR-0063):** Release 1.0 không JIT — tài khoản học sinh chỉ đến từ SIS provisioning (§2) hoặc do platform tạo trong tenant chung (§3.4); Keycloak user không có ExternalIdentity → `403 ACCOUNT_NOT_PROVISIONED`. §3.1–§3.3 giữ làm thiết kế mở rộng cho nhánh IdP trường (ADR-0046), bật bằng ADR mới.

### 3.1. Điều kiện cho phép

JIT chỉ chạy khi **tất cả** điều kiện đúng:

1. Token hợp lệ (IDENTITY_MAPPING §3) và `(iss, sub)` chưa có ExternalIdentity.
2. `iss` thuộc allowlist; client `azp` ∈ {`eduworld-game-backend`, `eduworld-portal`}. Với `azp = eduworld-game-backend`, bản ghi SIS khớp phải là **học sinh**; nhân sự qua client game → `403 GAME_ACCESS_STUDENT_ONLY`, không JIT (ADR-0031). Nếu token có claim `organization` thì JIT **chỉ** được tạo/link user vào tenant đó; nếu không có claim thì tìm bản ghi SIS khớp trong mọi tenant (khớp đúng một tenant → tenant đó; không khớp → `ACCOUNT_NOT_PROVISIONED`, không vào tenant chung) (ADR-0026, ADR-0063).
3. Policy `jit_enabled = true` ở cấp tenant/school tương ứng [Confirmed: mặc định bật cho trường có IdP, tắt cho trường local-only vì local user đã được tạo kèm link].
4. Tìm được **đúng một** bản ghi SIS khớp, xác định SIS nguồn theo [IDENTITY_MAPPING §3.2](IDENTITY_MAPPING.md) (ADR-0046):
   - Phạm vi tìm = các `sis_connection` của các trường thuộc tenant (tenant trong claim, hoặc tenant của Organization gắn IdP); không có tenant nào xác định được → tìm trên mọi connection.
   - Khóa theo thứ tự: `(idp_alias, idp_subject)` trong `sis.student_login_keys` (Keycloak IdP mapper giữ `idp_subject`, [KEYCLOAK_SSO §2.2](KEYCLOAK_SSO.md)) → `username` (`login_type = username`) → on-demand lookup `GET /schools/{id}/students/lookup` của **đúng các SIS** có capability `student_lookup`, song song, timeout 3 s mỗi connection; kết quả qua contract validator + reconciliation.
   - **Không bao giờ** đoán SIS từ định dạng username/email/mã.
5. Bản ghi SIS ở trạng thái `active`, có enrollment active (học sinh); nhân sự không đi qua JIT (tạo thủ công kèm UserRole, ADR-0072).
6. User EduWorld tìm được chưa liên kết với ExternalIdentity khác **cùng issuer** (tránh chiếm tài khoản).

### 3.2. Từ chối khi

| Tình huống | Kết quả | Ghi nhận |
|---|---|---|
| Token có claim tenant nhưng không có bản ghi SIS của tenant đó | 403 `ACCOUNT_NOT_PROVISIONED` | `audit` + metric `eduworld_auth_jit_rejected_total{reason="no_sis_record"}` |
| Nhiều bản ghi khớp (cùng khóa đăng nhập ở nhiều bản ghi/SIS) | 409 `IDENTITY_CONFLICT`, không tự liên kết (ADR-0046) | `reconciliation_issue: ambiguous_login` cho School Admin/System Admin + audit |
| Người dùng **đã chọn tenant** nhưng không có bản ghi SIS khớp trong tenant đó (kể cả sau lookup) | 403 `ACCOUNT_NOT_PROVISIONED` — **không** âm thầm đẩy sang tenant chung (ADR-0046 mục 5) | audit + metric `eduworld_auth_jit_rejected_total{reason="no_sis_record"}` |
| Lookup SIS timeout/lỗi ở mọi connection | 503 `UNAVAILABLE` (client thử lại sau), không tạo user | metric `eduworld_sis_lookup_total{result}` |
| Bản ghi SIS inactive/graduated | 403 `ACCOUNT_DEACTIVATED` | audit |
| Bản ghi suspended | 403 `ACCOUNT_LOCKED` | audit |
| Không có trường/khối hiệu lực sau login sync nhánh B (ADR-0095, ADR-0061) | 403 `NO_ACTIVE_ENROLLMENT` (mã giữ nguyên); không tạo Student "trống", không tự xếp trường/khối | audit đăng nhập; metric `eduworld_sis_login_sync_total{result="missing_placement"}` (không còn issue `missing_class`) |
| User đã link với subject khác cùng issuer | 409 `IDENTITY_CONFLICT` | `reconciliation_issue: identity_conflict` + cảnh báo bảo mật |
| Tenant không bật EduWorld | 403 `TENANT_ACCESS_DISABLED` | — |
| Bản ghi SIS khớp nhưng thuộc **tenant khác** với tenant trong token | 403 `TENANT_MISMATCH` (không tạo user, không link) | audit + security event `tenant_mismatch` |

JIT vào tenant thường không bao giờ tạo Student "trống" không có trường/lớp: mọi học sinh có đúng một enrollment active (một trường, một lớp — ADR-0060). Dữ liệu trường/lớp/thông tin học sinh được đảm bảo có trong database EduWorld ngay ở lần đăng nhập nhờ **login sync** ([SIS_INTEGRATION §4.5](SIS_INTEGRATION.md), ADR-0061); các lần đăng nhập sau làm mới nền khi dữ liệu cũ hơn 24 giờ. Không có claim và không khớp SIS tenant nào → `403 ACCOUNT_NOT_PROVISIONED` (ADR-0063), không vào tenant chung.

### 3.4. Tài khoản tenant chung do platform tạo (ADR-0063)

Thay cho "JIT vào tenant chung" của ADR-0026 mục 4 (đã bỏ): **không** có cơ chế tự đưa người dùng không khớp tenant nào vào tenant chung.

| Bước | Hành động | Nhãn |
|---|---|---|
| 1 | System Admin tạo/import học sinh vào tenant `common` có chủ đích (form hoặc CSV trong Admin Portal), bắt buộc khai báo **khối** (1–9); API `createCommonTenantStudents` nhận một hoặc lô ≤ `common_student_batch_max` dòng (`username`, `display_name`, `grade_level`, `external_ref` tùy chọn) | [Confirmed] ADR-0063 · lô [Confirmed] |
| 2 | Tạo Keycloak local user (username + mật khẩu ban đầu theo quy tắc dưới bảng), `identity.users` (`user_type=student`, `primary_tenant_id = common`), `org.students` (`tenant_id = common`, School ảo), ExternalIdentity; thêm member Organization `common` | [Confirmed] |
| 3 | Enrollment vào lớp ảo `common-g<n>` ("Khối n – chung", `is_virtual = true`) theo khối đã khai báo — mọi học sinh có một trường và một lớp (ADR-0060); không có màn chọn khối trong game | [Confirmed] |
| 4 | Ghi audit `user.provisioned{source=platform_common}`; metric `eduworld_auth_common_tenant_total` | [Confirmed] |
| 5 | Khi SIS của một tenant sau này đồng bộ bản ghi khớp user (qua reconciliation) → chuyển `tenant_id`, đổi membership, lịch sử ở `common` giữ `tenant_id = common` | [Confirmed] |

Quy tắc tạo tài khoản tenant chung (quyết định Technical Architect 2026-11-17, như provisioning từ SIS ở §2):

| Mục | Quy tắc | Nhãn |
|---|---|---|
| Username | Bắt buộc, do System Admin nhập; chuẩn hóa trim, Unicode NFC, chữ thường (ADR-0067) trước khi kiểm trùng; cùng mẫu với username khác (`^[A-Za-z0-9._-]{3,128}$`, không có `@`); không chứa tên thật (§2) | [Confirmed] |
| Mật khẩu ban đầu | Module identity sinh ngẫu nhiên cho từng học sinh, đặt trong Keycloak và trả **một lần** trong response (`initial_password`) để System Admin in thẻ đăng nhập; không lưu, không log (AGENTS R14), response `Cache-Control: no-store` | [Confirmed] |
| Đổi mật khẩu lần đầu | Khối 6–9: `temporary = true` (đổi khi đăng nhập lần đầu); khối 1–5: `temporary = false` | [Confirmed] |
| Lô và thành công một phần | Tối đa `common_student_batch_max` dòng mỗi request; mỗi dòng xử lý độc lập, response `200` có `results[]` (`row_no`, `status` `created`/`failed`, `user_id`, `username`, `initial_password`, `error_code`) và số đếm. Request vi phạm schema (thiếu/ngoài khoảng khối, quá số dòng) → `422` cho cả request | [Confirmed] · số dòng [Confirmed] |
| Trùng username | Dòng trùng username của tài khoản khác (kể cả tenant khác, soft-delete chưa ẩn danh hóa — ADR-0069) → dòng `failed`, `error_code = USERNAME_TAKEN`; không tạo `reconciliation_issue` (tài khoản do platform tạo, không phải dữ liệu SIS) | [Confirmed] |
| Idempotency | Bắt buộc `Idempotency-Key`; replay trả kết quả đã lưu **không có** `initial_password` (`password_redacted = true`) vì mật khẩu không được lưu; muốn cấp lại thì đặt lại mật khẩu (§6d) | [Confirmed] |
| Lỗi giữa chừng và tạo lại | User Keycloak được tạo **trước** transaction, kèm `eduworld_user_id` và dấu nguồn `ew_provisioned_by = platform_common`. Một bước sau đó lỗi (đặt mật khẩu, role `student`, membership Organization, transaction DB — vd. Keycloak nguội trả `503`) → bù bằng `enabled = false` như §3.5 (không xóa user Keycloak, ADR-0070), dòng `failed`, `error_code = UNAVAILABLE` (`INTERNAL` khi transaction DB lỗi); bù **không** tắt user mà một ExternalIdentity đã trỏ tới (request khác vừa commit trên cùng user). Lần tạo sau cho cùng username (request mới: bản ghi idempotency của request cũ trả lại kết quả cũ) gặp `409` trên Keycloak thì **nhận lại** user đó khi đủ cả bốn điều kiện: user đang `enabled = false`; `ew_provisioned_by = platform_common`; `eduworld_user_id` là UUID hợp lệ; không ExternalIdentity nào (kể cả đã soft-delete) trỏ tới user. Khi nhận lại: đặt mật khẩu mới, role, membership, bật user rồi chạy transaction như tạo mới, `user_id` lấy từ `eduworld_user_id`; lỗi lần nữa → bù lại, vẫn nhận lại được ở lần sau. Thiếu một điều kiện → `USERNAME_TAKEN`, không chạm user đó. **Tạo nhân sự thủ công (§1) dùng cùng cơ chế:** `createTenantUser` đánh dấu `ew_provisioned_by = tenant_staff`, `createPlatformUser` đánh dấu `platform_staff` (lỗi gán realm role `platform_staff` hoặc transaction → bù như trên, lỗi trả `503` có thể thử lại); điều kiện nhận lại thêm: email của user Keycloak trùng email yêu cầu (học sinh: user không có email); nhân sự tenant: `ew_tenant` = tenant của phiên và user không có realm role `platform_staff`/`student`; nhân sự platform: user không có realm role `student`; học sinh tenant chung: user không có realm role `platform_staff`. Dấu của lệnh khác không bao giờ khớp (học sinh, nhân sự tenant và nhân sự platform không nhận lại user của nhau). Email đặt mật khẩu (`UPDATE_PASSWORD`) chỉ gửi sau khi transaction thành công, nên user được nhận lại cũng chỉ nhận một email. Không tự nhận lại: user mồ côi tạo trước 2026-12-04 (không có dấu nguồn) và user còn `enabled` vì bước bù cũng lỗi (log `keycloak_user_id`) — vận hành xử lý tay | [Confirmed — owner "chốt hết"] (phương án an toàn nhất, cùng mẫu bù §3.5) |
| Mỗi học sinh tạo được | Enrollment lớp ảo `common-g<n>`, audit, event `user.provisioned` (`source = platform_common`) | [Confirmed] |
| `external_ref` | Lưu thành một dòng `identity.external_identities` (`issuer = platform_common`, `subject` = `external_ref`, `idp_alias = NULL`), không thêm cột ở `org.students`; duy nhất theo `(issuer, subject)` trong các bản ghi chưa xóa (ADR-0028); trùng với học sinh khác → dòng `failed`, `error_code = IDENTITY_CONFLICT`. `platform_common` không nằm trong allowlist issuer đăng nhập nên dòng này không bao giờ dùng để xác thực | [Confirmed] |
| Lấy lại mật khẩu | Đặt lại mật khẩu học sinh theo §6d | [Confirmed] |

### 3.5. Học sinh tự đăng ký trong game (ADR-0104)

Nguồn quy tắc duy nhất của tự đăng ký ([ADR-0104](../adr/ADR-0104-hoc-sinh-tu-dang-ky-trong-game-vao-tenant-chung.md); triển khai [F135](../../specs/135-game-self-registration/spec.md)). Khác §3.4 ở chỗ người tạo là học sinh + phụ huynh; mọi bước còn lại dùng chung bộ điều hợp Keycloak Admin và thứ tự bước của `createCommonTenantStudents`.

| Mục | Quy tắc | Nhãn |
|---|---|---|
| Ai, ở đâu | Chỉ học sinh, chỉ trong game (`registerStudent`, public như `gameLogin`); chỉ vào tenant `common`, School ảo "EduWorld chung", khối học sinh chọn. Không có trên portal, không có trang Keycloak (`registrationAllowed = false`) | [Confirmed — owner 2026-11-28] |
| Dữ liệu | Bắt buộc: tên đăng nhập, mật khẩu (password policy của realm, `temporary = false`), khối 1–9, ngày sinh. **Không** thu họ tên (`display_name`, `full_name` = NULL). Ngày sinh lưu `org.students.date_of_birth_enc`, không hiển thị cho người chơi khác (R16) | [Confirmed — owner 2026-11-28] |
| Ngày sinh hợp lý | Tuổi theo năm học `Y − năm sinh` (năm học bắt đầu 5/9 ICT) trong `[khối + 5 − 1, khối + 5 + 2]` (`self_registration_age_margin`) và 5–16; ngày tương lai/không tồn tại → `422` | [Confirmed — owner "chốt hết"] |
| Tên đăng nhập | Chuẩn hóa trim, NFC, chữ thường; `^[a-z0-9._-]{3,32}$`; không bắt đầu bằng `self_registration_reserved_username_prefixes`; trùng (SSO + `identity.users`, mọi tenant, kể cả soft-delete chưa ẩn danh — ADR-0069) → `409 USERNAME_TAKEN` ("Tên đăng nhập đã có người dùng"); màn nhắc "Đừng dùng tên thật của em" | [Confirmed — owner "chốt hết"] |
| Xác nhận phụ huynh | Điều khoản có version (seed module identity, `getRegistrationTerms`), đọc to, ô "Tôi là phụ huynh và đồng ý" bắt buộc, không đánh dấu sẵn. Bằng chứng `identity.self_registrations`: `terms_version`, `consented_at` (server), HMAC `device_id`, nền tảng, `client_version`; không IP thô/user-agent thô (R23) | [Confirmed — owner 2026-11-28] |
| Email phụ huynh | Tùy chọn; mã hóa cột + HMAC; link xác nhận một lần (`parent_email_confirm_ttl`) qua hàng đợi email của module identity; tối đa `parent_email_daily_send_limit` thư/địa chỉ/ngày; không bắt buộc để chơi | [Confirmed — owner 2026-11-28] · tham số [Confirmed — owner "chốt hết"] |
| Mã khôi phục | 12 ký tự Crockford base32, hiện **một lần** cuối đăng ký; băm argon2id, một mã hiệu lực; "Quên mật khẩu" (`recoverStudentPassword`): tên + mã đúng → mật khẩu mới, mã mới (một lần), thu hồi mọi phiên như §6d; sai → `401 RECOVERY_INVALID` chung; quá `recovery_attempt_limit` → `429` (không khóa đăng nhập). Có email đã xác nhận: `requestParentPasswordReset` luôn `202`, link một lần `parent_reset_link_ttl` | [Confirmed — owner 2026-11-28] · chi tiết [Confirmed — owner "chốt hết"] |
| Chống lạm dụng | `self_registration_device_daily_limit` theo HMAC `device_id`/ngày ICT và `self_registration_global_hourly_limit`, đếm trong PostgreSQL; **không** theo IP (R30), không CAPTCHA; chặn trong giờ giới nghiêm (`CURFEW_ACTIVE`); công tắc platform `self_registration_enabled` (System Admin, audit) | [Confirmed — owner 2026-11-28] · tham số [Confirmed — owner "chốt hết"] |
| Thực thi | Kiểm dữ liệu + giới hạn → tạo user Keycloak (role `student`, member Organization `common`) **trước** transaction → transaction: `identity.users` (`account_source = self_registration`), `org.students`, ExternalIdentity, membership, bằng chứng, băm mã, audit, outbox `user.provisioned` (`source = self_registration`) + `student.placement_changed`; lỗi → bù `enabled = false` user Keycloak, `503`. `Idempotency-Key` bắt buộc; replay không trả mã. Không trả token: client gọi `gameLogin` | [Confirmed — owner "chốt hết"] |
| Tính năng | Như mọi học sinh tenant chung (§3.4, [CHILD_SAFETY §3.6](../10-security/CHILD_SAFETY.md#36-tenant-common-adr-0078)); không điều kiện nào theo `account_source` ngoài màn quản trị | [Confirmed — owner 2026-11-28] |
| Quản trị | System Admin: nhãn/bộ lọc "Tự đăng ký" ở danh sách tenant `common`, `getSelfRegistrationEvidence` (email che, audit mỗi lần xem), khóa (§6), đặt lại mật khẩu (§6d, kèm mã khôi phục mới). Phụ huynh muốn dừng: liên hệ hỗ trợ → System Admin khóa | [Confirmed — owner 2026-11-28] |
| Khóa, lưu trữ, giới hạn kỹ thuật | HMAC `device_id`/tên đăng nhập/email phụ huynh dưới khóa có version `EW_IDENTITY_DEVICE_HASH_KEY` (chuỗi `v:base64[,v:base64]`, khóa mới nhất hiệu lực, giới hạn thiết bị đếm theo mọi version còn cấu hình); mã hóa cột ngày sinh và email phụ huynh AES-256-GCM `EW_IDENTITY_PII_KEY` (Docker secret `identity_device_hash_key`, `identity_pii_key` cho `core-api` và `worker-jobs`); thiếu khóa → tự đăng ký tắt (`getRegistrationTerms.enabled = false`). Văn bản điều khoản: `internal/infrastructure/regterms/text/<version>.<locale>.txt` (nhúng vào binary, review như mã). Link email phụ huynh (token một lần) sinh **lúc gửi** bởi job `email-sender` (token chỉ lưu SHA-256, không bao giờ nằm trong hàng đợi). `org.students.full_name` = chuỗi rỗng (cột NOT NULL từ F010, không đổi cấu trúc), `identity.users.display_name` NULL. Bản ghi idempotency của route công khai dùng chủ thể UUIDv5 của `device_id`. Lần gửi lại cùng `Idempotency-Key` sau khi bù tìm lại user Keycloak của chính request đó (thuộc tính `ew_selfreg_request`), bật lại và hoàn tất | [Confirmed — owner "chốt hết"] (phương án an toàn nhất, F135) |
| Vòng đời | Dọn học sinh không đăng nhập (§6b) áp nguyên; gộp vào tài khoản trường bằng saga gộp ([IDENTITY_MAPPING §7](IDENTITY_MAPPING.md#7-liên-kết-tài-khoản-account-linking)) giữ XP/tiến độ — **chưa hỗ trợ** (2026-11-29, F135-2): saga F045 chỉ gộp trong một tenant nên từ chối gộp `common` → tenant trường (`404`, không ghi gì); cần saga gộp chéo tenant (ADR + feature riêng), tới lúc đó tài khoản `common` giữ nguyên lịch sử của nó (§3.4 bước 5); ẩn danh hóa (§7) xóa ngày sinh, email phụ huynh, mã khôi phục, giữ `terms_version`/`consented_at` | [Confirmed — owner 2026-11-28] |

### 3.3. Thực thi

Trong một transaction: insert `external_identities`, **`sis_identity_links`** (khóa nguồn `(sis_connection_id, student_external_id)`, ADR-0046), `users.status: pending → active`, ghi `audit`, outbox `user.activated`; sau commit, cập nhật thuộc tính Keycloak `ew_tenant`/`ew_sis_connection`/`ew_external_id` (gợi ý). Concurrency: unique `(issuer, subject)` + `SELECT ... FOR UPDATE` trên user → hai request đồng thời chỉ một tạo được, request kia đọc lại.

## 4. Account reconciliation

Job định kỳ (hằng ngày, worker) đối soát 3 nguồn:

| Kiểm tra | Phát hiện | Hành động |
|---|---|---|
| Keycloak user có attribute `eduworld_user_id` nhưng không có ExternalIdentity | Link thiếu | Tạo link (auto) |
| ExternalIdentity trỏ Keycloak user đã bị xóa | Orphan | Đánh dấu, issue |
| EduWorld user `deactivated` nhưng Keycloak `enabled=true` | Lệch trạng thái | Disable trong Keycloak (auto) |
| EduWorld user `active` nhưng Keycloak `enabled=false` không do EduWorld | Lệch | Issue cho admin (có thể IdP/ops chủ động khóa) |
| User `pending` > 60 ngày | Chưa kích hoạt | Báo cáo cho School Admin |
| Trùng lặp nghi ngờ (cùng trường, tên + ngày sinh) | Duplicate | Issue `possible_duplicate` |
| Username/email trùng (không phân biệt hoa thường) giữa DB và Keycloak hoặc giữa hai user (ADR-0067, [ADR-0069](../adr/ADR-0069-username-email-duy-nhat-theo-tenant-va-dang-nhap-khong-chon-tenant.md)) | Định danh trùng | Issue `duplicate_identifier`; không tự gộp; cùng người → thêm membership sau khi xác nhận |
| Nhân sự không có email | Thiếu định danh bắt buộc | Issue `missing_email`; tài khoản không đăng nhập portal được đến khi bổ sung [Confirmed] |

## 5. Chuyển lớp / chuyển trường

Chi tiết nghiệp vụ: [IDENTITY_MAPPING §6](IDENTITY_MAPPING.md). Phần provisioning:

- Chuyển lớp: không đụng Keycloak.
- Chuyển trường trong cùng tenant `unit`: không đổi membership, phiên giữ nguyên; cập nhật `school_id` và attribute `school_code`.
- Chuyển sang trường thuộc tenant khác: Keycloak user giữ nguyên nếu tenant mới cũng dùng local user; **membership chuyển từ Organization của tenant cũ sang tenant mới** theo §2.1, phiên cũ bị thu hồi; cập nhật attribute `school_code`; username **không đổi** (tránh gãy đăng nhập; username không dùng để suy ra tenant) [Confirmed].
- Trường mới dùng IdP khác: thêm ExternalIdentity mới cho IdP mới (user mới trong Keycloak nếu cần), giữ cùng `user_id` sau khi reconciliation xác nhận; ExternalIdentity cũ bị đánh dấu `superseded`.
- Trong khoảng giữa "rời trường cũ" và "vào trường mới", học sinh không còn membership tenant nào: đăng nhập nhận `403 ACCOUNT_NOT_PROVISIONED` ("Em đang được chuyển trường, hãy hỏi nhà trường"), phiên Keycloak bị thu hồi; **không** tự vào tenant chung (ADR-0063). Token còn mang tenant cũ → `TENANT_MISMATCH`. Ngay khi SIS của trường mới đồng bộ (sync định kỳ hoặc login sync nhánh B, ADR-0061), membership và enrollment ở trường mới được mở; lần đăng nhập sau vào thẳng tenant mới.

## 6. Khóa / vô hiệu hóa và lan truyền

```mermaid
sequenceDiagram
  participant Src as Nguồn (SIS sync / School Admin / Moderator)
  participant API as module identity
  participant DB as PostgreSQL
  participant O as outbox → NATS EVT_IDENTITY
  participant KCp as worker-events: keycloak-provisioner (module identity)
  participant KC as Keycloak
  participant RT as realtime + các module
  participant Cache as Principal cache
  Src->>API: LockUser / DeactivateUser(reason)
  API->>DB: users.status = locked|deactivated + audit (cùng transaction)
  API->>O: user.status_changed, user.access_revoked {user_id, reason, at}
  O-->>Cache: consumer của mỗi module xóa ew:<module>:principal:<user_id>:* + pub/sub L1
  O-->>RT: user.access_revoked
  RT->>RT: realtime đóng mọi WS (close 4403 "access_revoked"),\nmodule competition rời party/room, gỡ ticket,\nmodule game kết thúc game session
  O-->>KCp: user.access_revoked
  KCp->>KC: PUT users/{id} enabled=false
  KCp->>KC: POST users/{id}/logout (thu hồi mọi phiên & refresh token)
  KCp->>DB: game_auth_sessions.revoked_at (reason account_locked/access_revoked)
```

**Thu hồi phiên game giữ bằng refresh token (ADR-0086):** vì refresh token game được lưu trên thiết bị cá nhân tới 30 ngày, module identity đánh dấu `identity.game_auth_sessions.revoked_at` (kèm `revoke_reason`) và thu hồi phiên Keycloak theo `sid` khi: khóa/vô hiệu hóa hoặc xử phạt cấm vào game, thu hồi quyền truy cập (rời tenant, chuyển trường sang tenant khác, tenant tắt — `user.access_revoked`), **đổi hoặc đặt lại mật khẩu** (School Admin reset qua portal — `password_changed`), dọn học sinh (`student.cleaned_up`, §6b), takeover sang thiết bị khác (`game_session.replaced`) và đăng xuất chủ động. Lần mở game kế tiếp, `POST /auth/game/token:refresh` (`mode=resume`) trả `401 REFRESH_TOKEN_INVALID` và game hiện form đăng nhập. Cơ chế refresh, rotation, gắn thiết bị: [KEYCLOAK_SSO](KEYCLOAK_SSO.md).

| Thời điểm | Hiệu lực |
|---|---|
| Ngay sau commit | Request REST mới bị 403 sau khi cache invalidated (thường < 1s, tối đa 60s) |
| < 5s | Realtime ngắt kết nối |
| < 1 phút | Keycloak disable + logout (retry với backoff nếu Keycloak lỗi; job reconciliation đảm bảo hội tụ) |

**Khóa nhiều nguồn:** mỗi lần khóa là một dòng `identity.account_locks` có `source` ∈ `school_admin`, `platform_admin`, `sis`, `moderation_sanction` (tham chiếu `sanction_id`/`case_id` khi do Safety Team xử phạt — [MODERATION §7](../03-social-multiplayer/MODERATION.md)); `users.status = locked` khi và chỉ khi còn ít nhất một khóa chưa giải phóng. Khóa từ xử phạt được tạo/giải phóng khi module identity tiêu thụ `sanction.applied`/`sanction.lifted` (`sanction_type = account_lock`, idempotent). Mở khóa chỉ giải phóng khóa thuộc nguồn của người mở: nhà trường hay System Admin mở khóa khi còn khóa `moderation_sanction` thì tài khoản vẫn `locked` và nhận `409 ACCOUNT_LOCK_HELD_BY_SAFETY`; khóa kiểm duyệt chỉ gỡ khi sanction bị thu hồi hoặc hết hạn. Hiện thực F124 (2026-11-24) [Confirmed]: route tenant (`lockTenantUser`/`unlockTenantUser`) khóa/mở nguồn `school_admin`, route platform (`lockUser`/`unlockUser`) nguồn `platform_admin`; mở khóa khi còn khóa của **nguồn khác** (không phải kiểm duyệt) cũng giữ `locked` và trả `409 CONFLICT`; SIS `suspended` thêm khóa `sis`, SIS `active` chỉ gỡ khóa `sis` (còn khóa khác thì giữ `locked`); `listTenantUsers` trả `lock_sources` cho nhân sự trong scope. Migration F124 backfill một khóa cho mỗi tài khoản đang `locked` (nguồn suy từ lịch sử trạng thái).

Mở khóa: khi không còn khóa nào (`user.access_restored`), Keycloak `enabled=true`; người dùng đăng nhập lại.

Lý do khóa hiển thị cho học sinh ở dạng trung tính (`403 ACCOUNT_LOCKED`), không mang tính bêu riếu; School Admin/Tenant Admin trong phạm vi xem được nguồn khóa, riêng khóa `moderation_sanction` không thấy `case_id`, lý do nội bộ hay nội dung case.

## 6b. Dọn học sinh không đăng nhập game (ADR-0032)

| Bước | Thực hiện |
|---|---|
| Cấu hình | `inactive_student_cleanup_days`: platform (`platform.platform_settings.student_cleanup.default_days`, mặc định 180 [Confirmed]) và tenant (`platform.tenants.settings`, khi `allow_tenant_override`); `null`/`0` = tắt. Portal cảnh báo khi đặt dưới `inactive_student_cleanup_low_days_warning` = 60 ngày (dễ dọn nhầm qua kỳ nghỉ hè) [Confirmed — Technical Architect 2026-11-16] |
| Báo trước | Worker `student-inactive-cleanup` chạy hằng ngày 02:00 ICT; học sinh có `COALESCE(last_login_at, provisioned_at) + cleanup_days − notice_days < now()` → `student.cleanup_scheduled`, hiện trong CMS "Học sinh sắp bị dọn" (`GET /tenant/student-cleanup/preview`) |
| Loại trừ | Tenant Admin/School Admin loại trừ hoặc gia hạn (`platform.cleanup_exclusions`) |
| Điều kiện dọn | `COALESCE(last_login_at, provisioned_at) + cleanup_days < now()`, không bị loại trừ, không có game session active, không đang trong bài kiểm tra/giải đấu chưa kết thúc, không có moderation case mở |
| Ngưỡng an toàn | Một lần chạy dọn > 10% học sinh của tenant → dừng, `awaiting_approval`, System Admin xác nhận (`POST /admin/student-cleanup/runs/{id}:approve`) hoặc hủy có lý do (`POST /admin/student-cleanup/runs/{id}:cancel` → `cancelled`, không dọn ai; lần chạy job sau tạo lần dọn mới) [Confirmed] |
| Hành động | **Soft-delete** (ADR-0028) theo **saga** của module identity (job `student-inactive-cleanup` trong profile `worker-jobs`, ADR-0074), các module tham gia chạy **trước** identity vì identity không đọc được database của module khác: (1) gọi facade `platform/students/{id}:cleanup` (§7b, trong tiến trình qua `src/backend/pkg/modcall`, `Idempotency-Key = <run_id>:<student_id>`) của module game (GameProfile, game session), module learning (ẩn khỏi danh sách lớp/báo cáo đang mở, bài kiểm tra đang mở), module competition (rời party, gỡ ticket, trận/giải chưa kết thúc), module chat (rời channel, case moderation mở) — chỉ các module có trong cấu hình saga; module trả `blocked` kèm `blocked_reason` (`active_game_session`, `active_match`, `open_exam_attempt`, `open_moderation_case`) → saga bù các bước đã `done` bằng `:restore`, giữ học sinh nguyên trạng và tính vào `skipped_active`; (2) khi mọi bước `done`/`nothing_to_do`: identity đặt `deleted_at`, `delete_reason = 'inactive_cleanup'` cho User, Student, membership; (3) phát `student.cleaned_up` → `keycloak-provisioner` gỡ Organization membership + logout mọi session Keycloak (thu hồi refresh token, đánh dấu `game_auth_sessions` thu hồi với `cleanup` — ADR-0086); **giữ user Keycloak `enabled`** để học sinh đăng nhập lại được và module identity khôi phục theo §6b.1 (FR-AUTH-024; quyết định Technical Architect 2026-11-16); realtime đóng kết nối. Token cũ không dùng được: phiên đã bị thu hồi và Principal resolver từ chối User đã soft-delete. Bước lỗi được thử lại; saga kẹt quá 30 phút → alert `SagaStuck` |
| Không làm | Không xóa vật lý, không xóa learning records/attempt (giữ, ẩn khỏi truy vấn thường); không ẩn danh hóa ngay (ẩn danh hóa theo retention DATA_PRIVACY; không xóa vật lý, ADR-0070) |
| Quay lại | Đăng nhập lại và vẫn hợp lệ trong SIS → khôi phục (§6b.1); SIS sync **không** tự khôi phục ([SIS_INTEGRATION §6.3](SIS_INTEGRATION.md)) |
| Quan sát | Metric `eduworld_student_cleanup_total{tenant,result}`, `student_cleanup_runs`, audit từng học sinh (`actor = system:student-cleanup`) |

### 6b.1. Học sinh bị dọn quay lại

Khi `(iss, sub)` trỏ tới User đã soft-delete với `delete_reason = 'inactive_cleanup'`:
1. Resolver **không** coi là `ACCOUNT_NOT_PROVISIONED`; kiểm tra học sinh vẫn hợp lệ trong SIS của tenant (bản ghi `active` + enrollment active; tenant chung không cần SIS).
2. Hợp lệ → khôi phục bằng **saga** của module identity: bỏ `deleted_at` của User, Student, membership trong `eduworld_identity`; thêm lại Keycloak Organization membership (user Keycloak vẫn `enabled` từ lúc dọn); gọi facade `platform/students/{id}:restore` của module game (GameProfile), module learning, module competition, module chat (idempotent); phát `student.restored`; ghi audit. Dữ liệu học tập/game cũ dùng lại nguyên vẹn. Nếu một bước lỗi (vd. database của module đó tạm không sẵn sàng), saga thử lại; đăng nhập vẫn thành công và module đó tự khôi phục khi nhận event `student.restored`.
3. Không hợp lệ → `403 ACCOUNT_DEACTIVATED`.
4. Vì dọn **không** disable user Keycloak, học sinh tài khoản local và học sinh đăng nhập qua IdP của trường (brokering) đều tự đăng nhập lại được và đi vào bước 1–3. Tenant Admin vẫn có thể khôi phục chủ động ở Thùng rác tenant (`/tenant/trash`, [ADMIN_PORTAL](../04-admin-portal/ADMIN_PORTAL.md)) bằng cùng saga khôi phục. Khóa/vô hiệu hóa tài khoản (§6) mới là thao tác đặt `enabled=false`; dọn học sinh không đăng nhập không phải khóa.

## 6c. Credential đăng nhập nhanh (ADR-0045) [Confirmed]

> **Ngoài Release 1.0 (ADR-0063):** không triển khai bảng `identity.login_credentials`, mã QR lớp, thẻ QR, PIN, mật khẩu hình ảnh và endpoint liên quan trong Release 1.0; giữ thiết kế làm điểm mở rộng. Riêng ghi chú rehash mật khẩu ở cuối mục vẫn áp dụng.

module identity quản lý các credential phụ trợ cho học sinh, tách khỏi mật khẩu Keycloak:

| Credential | Lưu ở | Cấp / đặt lại | Thu hồi |
|---|---|---|---|
| Mã QR lớp (một lần, TTL 60 s, xoay vòng) | Valkey `ew:identity:class_login_code:<code_hash>` → `{tenant_id, class_id, expires_at}` | Nhân sự nhà trường mở trong portal (`POST /api/v1/lms/classes/{class_id}/login-codes`), tự đóng sau 15 phút hoặc khi đóng tay (cơ chế mở rộng sau; người mở xác định khi bật lại — ADR-0072) | Đóng mã / hết hạn |
| PIN 4 số cá nhân (dùng kèm mã QR lớp) | `identity.login_credentials` (băm argon2id) | Lần đầu do School Admin đặt, in phiếu cho học sinh | Đặt lại trong CMS |
| Thẻ QR cá nhân (bí mật 32 byte ngẫu nhiên) | `identity.login_credentials` (băm SHA-256 + pepper) | In từ CMS (`POST /api/v1/tenant/students/{id}/login-card`) | Cấp lại thẻ (thẻ cũ vô hiệu), khóa tài khoản, dọn học sinh |
| Mật khẩu hình ảnh (lớp 1–3) | `identity.login_credentials` (băm chuỗi chỉ số hình + salt) | Đặt trong CMS | Đặt lại |

- **(Mở rộng sau, ngoài Release 1.0 — ADR-0063)** Authenticator Keycloak (`ew-class-qr`, `ew-card-qr`, `ew-picture-password`) gọi `POST /internal/v1/login-credentials:verify` bằng client `svc-keycloak-authn`; module identity trả `user_id` khi hợp lệ, đếm thử sai **theo tài khoản** và đồng bộ với brute-force của Keycloak.
- Mọi lần cấp/đặt lại/thu hồi ghi audit. Credential bị thu hồi cùng lúc khi tài khoản bị khóa, bị dọn (ADR-0032) hoặc chuyển sang tenant khác.
- Rehash mật khẩu: khi đổi thuật toán/tham số băm, Keycloak băm lại mật khẩu ở lần đăng nhập thành công tiếp theo (rehash on login); không cần chiến dịch đổi mật khẩu hàng loạt.

## 6d. Đặt lại mật khẩu học sinh

Nguồn quy tắc duy nhất (quyết định Technical Architect 2026-11-17; owner F016). Học sinh của trường và học sinh tenant chung do platform tạo không có tự đặt lại mật khẩu (game chỉ hướng dẫn "Quên mật khẩu? Liên hệ nhà trường để đặt lại", [KEYCLOAK_SSO §4](KEYCLOAK_SSO.md)); học sinh tự đăng ký có thêm mã khôi phục và link email phụ huynh (§3.5); với tài khoản tự đăng ký, `resetStudentPassword` trả thêm mã khôi phục mới (một lần) và vô hiệu mã cũ; nhân sự dùng luồng quên mật khẩu của portal (ADR-0091).

| Mục | Quy tắc | Nhãn |
|---|---|---|
| Ai gọi | `POST /tenant/students/{student_id}/password:reset` (`resetStudentPassword`), permission `lms.student.password_reset`: School Admin trường của học sinh, Tenant Admin của tenant, System Admin (tenant đích qua `X-Tenant-Id`, gồm tenant `common` qua gateway nội bộ). Học sinh ngoài scope → `404`; học sinh tự gọi → `403` | [Confirmed] |
| Đầu vào | `Idempotency-Key` và `reason` bắt buộc | [Confirmed] |
| Mật khẩu mới | Module identity sinh ngẫu nhiên, đặt qua Keycloak Admin API với `temporary` theo khối như §3.4 (khối 6–9 `true`, khối 1–5 `false` [Confirmed]); trả **một lần** (`initial_password`, `Cache-Control: no-store`); không lưu, không log (AGENTS R14) | [Confirmed] · khối [Confirmed] |
| Thu hồi phiên | Mọi `game_auth_sessions` của học sinh `revoked_at` với `revoke_reason = password_changed` + phiên Keycloak theo `sid` (ADR-0086); phát `user.access_revoked` (`reason = password_changed`) — consumer thu hồi phiên/đóng WS (close `4403`)/kết thúc game session nhưng **không** đặt Keycloak `enabled=false` và không đổi `users.status` | [Confirmed] |
| Replay | Cùng `Idempotency-Key` trả kết quả đã lưu **không có** `initial_password` (`password_redacted = true`) | [Confirmed] |
| Keycloak từ chối / lỗi giữa chừng | Realm policy từ chối mật khẩu sinh ra (`400 invalidPassword*Message`, kể cả `invalidPasswordHistoryMessage` ở lần gửi đầu) → `422 VALIDATION_FAILED`, `errors[].code = PASSWORD_POLICY_VIOLATION`, không thu hồi phiên, không echo mật khẩu (trước 2026-12-03 trả `503`). Adapter gửi lại cùng giá trị khi lần trước không có câu trả lời chắc chắn (lỗi mạng, timeout, `5xx` như "Batch update returned unexpected row count"); nếu lần gửi lại bị `invalidPasswordHistoryMessage` thì lần trước đã lưu đúng giá trị đó → coi là thành công. Các lần đặt mật khẩu của cùng một user Keycloak được tuần tự hóa trong tiến trình (hai cập nhật credential song song là nguyên nhân lỗi row count). Mỗi lần gửi request có băm mật khẩu (PUT `reset-password`, tạo user kèm mật khẩu) dùng timeout riêng `keycloak_password_write_timeout` (`EW_KC_PASSWORD_TIMEOUT`, không ngắn hơn `EW_EXT_CLIENT_TIMEOUT`): Keycloak băm giá trị mới và so với `passwordHistory`, lúc nguội/bận lâu hơn timeout chung 2 s; cắt lần gửi khi Keycloak còn đang băm thì lần gửi lại chồng lên lần cũ và cả lời gọi thành `503` (thấy trên stack local 2026-12-03) | [Confirmed — owner "chốt hết"] · timeout [Proposed] |
| Audit | Ghi audit (không có mật khẩu) | [Confirmed] |

## 7. Deprovisioning & retention

- Học sinh ra trường/nghỉ học → `deactivated`; Keycloak user disabled.
- Hết thời gian retention ([DATA_PRIVACY](../10-security/DATA_PRIVACY.md)) → saga anonymize của module identity: vô hiệu hóa (`enabled=false`) và xóa email/họ tên/thuộc tính của user Keycloak (không xóa vật lý, ADR-0070; ExternalIdentity giữ dòng, chỉ chứa UUID); **username Keycloak giữ nguyên** vì realm đặt `editUsernameAllowed = false` (KEYCLOAK_SSO, ADR-0067) — username không chứa tên thật (§2) [Confirmed — owner 2026-11-20, F016]; `identity.users.username` = `anon.<user_id>`, ẩn danh PII trong `org.students`/`identity.users`, gọi facade `platform/users/{id}:anonymize` của các module còn lại để ẩn danh projection `ref_*` và dữ liệu cá nhân của họ (nickname, tin nhắn theo chính sách), giữ learning record ẩn danh (`user_id` giữ nguyên nhưng không còn liên kết người thật), audit.

## 7b. Facade platform mà mỗi module phải cung cấp (saga, ADR-0074)

Module identity là bên điều phối duy nhất các thao tác vòng đời tài khoản và dữ liệu liên module. Mỗi module có dữ liệu liên quan (learning, game, competition, chat) **bắt buộc** khai báo nhóm operation chuẩn dưới đây trong spec internal của mình (`specs/openapi/modules/<module>.internal.v1.yaml`); `make gen` sinh interface facade vào `src/backend/modules/<module>/api/`, module identity gọi trong tiến trình qua `src/backend/pkg/modcall` (không HTTP, không token service). `x-allowed-callers`: chỉ `identity`. Cột Path là định danh operation trong spec internal.

| Method | Path | Ý nghĩa | Idempotency |
|---|---|---|---|
| POST | `/internal/v1/platform/students/{student_id}:cleanup` | Soft-delete dữ liệu của học sinh trong module (ADR-0032) | `Idempotency-Key` = `<run_id>:<student_id>` |
| POST | `/internal/v1/platform/students/{student_id}:restore` | Khôi phục sau khi học sinh quay lại hoặc khôi phục từ Thùng rác | `Idempotency-Key` |
| POST | `/internal/v1/platform/users/{user_id}:merge-into` | Chuyển dữ liệu sang user đích khi hợp nhất tài khoản | `merge_id` |
| POST | `/internal/v1/platform/users/{user_id}:anonymize` | Ẩn danh hóa theo retention/yêu cầu xóa | `request_id` |
| POST | `/internal/v1/platform/tenant-clones/{job_id}/steps` | Thực hiện phần clone thuộc module (ADR-0029), trả ánh xạ ID nguồn → đích | `job_id` + `step` |
| POST | `/internal/v1/platform/trash/{resource_type}/{resource_id}:restore` | Khôi phục tài nguyên đã soft-delete của module | `Idempotency-Key` |
| GET | `/internal/v1/platform/trash?resource_type=&tenant_ids=` | Liệt kê tài nguyên đã xóa để module identity gộp màn hình Thùng rác | — |

Mỗi operation trả trạng thái `done | blocked | nothing_to_do` kèm lý do (`blocked_reason` khi bị chặn; lỗi kỹ thuật trả lỗi Problem để saga thử lại); saga lưu tiến độ trong `platform.saga_runs`/`saga_steps` của `eduworld_identity`. Bước thất bại được thử lại với backoff; quá số lần → `SagaStuck` và xử lý thủ công. Không có bước nào xóa vật lý (ADR-0028).

## 8. Test cases bắt buộc (Master Prompt §22 — Authentication)

| ID | Kịch bản | Tiền điều kiện | Kỳ vọng |
|---|---|---|---|
| AC-AUTH-101 | Học sinh đăng nhập lần đầu bằng form trong game (`/auth/game/login`, local user) | SIS đã provisioning | 200 bootstrap, `users.status=active`, ExternalIdentity tồn tại |
| AC-AUTH-170 | SIS gửi học sinh mới có username trùng (khác hoa thường) với học sinh **khác** ở tenant khác | — | Không tạo tài khoản; issue `duplicate_identifier`; tài khoản cũ không đổi |
| AC-AUTH-171 | Tenant Admin tạo nhân sự với email đã dùng ở tenant khác | — | `409 EMAIL_TAKEN`; không tạo tài khoản thứ hai; gán role cho tài khoản sẵn có qua `/tenant/user-roles` |
| AC-AUTH-172 | Tạo nhân sự không có email | — | `422 VALIDATION_FAILED` (`email` REQUIRED) |
| AC-AUTH-173 | Tài khoản soft-delete (chưa ẩn danh hóa), tạo tài khoản mới cùng username | — | `409 USERNAME_TAKEN` |
| AC-AUTH-174 | SIS gửi bản ghi trùng username/email với tài khoản ở tenant khác và liên kết định danh SIS (hoặc Tenant Admin) xác nhận là cùng một người (ADR-0069) | — | Không tạo tài khoản thứ hai; thêm membership tenant mới vào tài khoản sẵn có; audit |
| AC-AUTH-102 | (Mở rộng sau) Học sinh đăng nhập lần đầu qua IdP trường (JIT) | Bản ghi SIS khớp `sis_external_id` | Link thành công; lần 2 không tạo bản ghi mới |
| AC-AUTH-103 | Token hết hạn | access token quá `exp` | 401 `TOKEN_EXPIRED`; client refresh rồi retry thành công |
| AC-AUTH-104 | Refresh token | refresh hợp lệ | Token mới; refresh cũ không dùng lại được |
| AC-AUTH-140 | Học sinh không đăng nhập quá `cleanup_days` | Tenant cấu hình 90 ngày, học sinh `last_login_at` 91 ngày trước, không loại trừ | Bị soft-delete, gỡ Keycloak Organization membership + thu hồi session (user Keycloak vẫn enabled), `student.cleaned_up`; không xuất hiện trong danh sách lớp |
| AC-AUTH-141 | Học sinh chưa từng đăng nhập | `last_login_at` NULL, `provisioned_at` quá hạn | Bị dọn như trên (dùng `provisioned_at`) |
| AC-AUTH-142 | Học sinh bị dọn đăng nhập lại bằng username/password, vẫn active trong SIS | — | Khôi phục cùng dữ liệu cũ, `student.restored` |
| AC-AUTH-143 | SIS full sync gửi lại học sinh đã bị dọn | Học sinh chưa đăng nhập lại | Không tự khôi phục; ghi issue `cleaned_up_student_in_sis` |
| AC-AUTH-144 | Nhân sự nhà trường (School Admin) đăng nhập game (username/password; IdP là mở rộng sau) | Có tài khoản nhân sự + UserRole | `403 GAME_ACCESS_STUDENT_ONLY`, không JIT |
| AC-AUTH-105 | Logout | đang chơi | Refresh bị revoke, WS đóng, game session `ended_at` set; token cũ dùng lại để refresh thất bại |
| AC-AUTH-106 | User không tồn tại trong SIS | Keycloak user hợp lệ, không có ExternalIdentity/bản ghi SIS | 403 `ACCOUNT_NOT_PROVISIONED`, không tạo user, có audit |
| AC-AUTH-107 | Student bị khóa | `status=locked` | 403 `ACCOUNT_LOCKED` ở REST; WS đang mở bị đóng < 5s; Keycloak disabled < 1 phút |
| AC-AUTH-108 | Student chuyển lớp | Enrollment đổi qua sync | Principal mới có `ClassIDs` mới ≤ 60s; mất quyền Class Chat cũ; lịch sử attempt giữ `class_id` cũ |
| AC-AUTH-109 | Student chuyển trường (cùng tenant `unit` / khác tenant) | Reconciliation khớp | Cùng `user_id`; cùng tenant: membership không đổi, phiên tiếp tục; khác tenant: membership chuyển, tenant cũ không thấy dữ liệu mới |
| AC-AUTH-110 | Student chuyển trường (khác org, không khớp) | — | Issue `transfer_confirmation`; không tự hợp nhất |
| AC-AUTH-111 | (Mở rộng sau) Hai request JIT đồng thời cùng `(iss, sub)` | — | Chỉ một ExternalIdentity |
| AC-AUTH-112 | Bản ghi SIS khớp mơ hồ (2 bản ghi) | — | 403 + issue `ambiguous_login` |
| AC-AUTH-113 | Học sinh deactivated cố đăng nhập | — | Keycloak từ chối (disabled); nếu token còn hạn → backend 403 |
| AC-AUTH-114 | Provisioning lặp (409 từ Keycloak) | Username tồn tại có `eduworld_user_id` đúng | Link, không lỗi |
| AC-AUTH-115 | Token của học sinh gọi `/api/v1/cms/*` | — | 403 |
| AC-AUTH-116 | (Mở rộng sau) Học sinh tenant A đăng nhập JIT với tenant B (bản ghi SIS chỉ có ở A) | — | 403 `TENANT_MISMATCH`, không tạo user/link |
| AC-AUTH-117 | SIS sync học sinh mới | — | Keycloak user là member đúng 1 Organization (tenant của học sinh) |
| AC-AUTH-118 | Ai đó thêm tay học sinh vào Organization tenant khác | — | Đăng nhập tenant đó vẫn bị backend chặn `TENANT_MISMATCH`; reconciliation gỡ member thừa + issue `unexpected_org_member` |
| AC-AUTH-125 | Đăng nhập không chọn tenant, không thuộc tenant chung và không thuộc tenant SIS nào | Keycloak user hợp lệ | `403 ACCOUNT_NOT_PROVISIONED`; không tạo user/membership trong `common`; phiên Keycloak (`sid`) bị thu hồi; audit `account_not_provisioned` (ADR-0063) |
| AC-AUTH-145 | Học sinh do System Admin tạo trong tenant chung đăng nhập | Tài khoản `common`, khối 4 | Vào thẳng `common`, lớp ảo `common-g4`, bootstrap `is_common_tenant = true` |

Tất cả có integration test với Keycloak container (realm import test) và được chạy trong CI ([TEST_STRATEGY](../12-project/TEST_STRATEGY.md)).
