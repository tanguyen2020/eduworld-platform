# ADR-0108 — Tenant đích của Platform Safety Team trên route moderation (`x-cross-tenant-reason`)

> **Trạng thái:** Accepted · **Ngày:** 2026-11-29 · **OQ:** — (F012 T058, [Confirmed — owner "chốt hết"]) · **Bổ sung:** [ADR-0089](ADR-0089-chot-tang-du-lieu-rls-mixin-outbox.md) mục 3 (mở rộng bề mặt API `pkg/authz`/`pkg/tenancy` bị khóa), [ADR-0072](ADR-0072-bo-vai-tro-giao-vien-hoc-sinh-tu-hoc-kiem-duyet-tap-trung.md) mục 4, [ADR-0065](ADR-0065-tenant-id-tren-header-moi-request.md) · **Tài liệu:** [MULTITENANCY](../06-architecture/MULTITENANCY.md) · [API_DESIGN §11](../07-backend/API_DESIGN.md#11-authorization-per-route--quy-tắc-chung) · [ADMIN_PORTAL §2.5b](../04-admin-portal/ADMIN_PORTAL.md) · [Chỉ mục ADR](README.md)

## Bối cảnh

ADR-0072 mục 4 và ADMIN_PORTAL §2.5b quy định Platform Safety Team (`safety_moderator`, role platform) đọc liên tenant chỉ trong module moderation qua `tenancy.Bypass(ctx, "moderation_case")`, còn **mọi thao tác ghi** (nhận/xử lý case, sanction, thông báo nhà trường, từ bổ sung/nhóm từ của tenant) gửi `X-Tenant-Id` = tenant của case/người bị áp/tenant được chọn. Nhưng middleware `principal` (ADR-0065) chỉ resolve tenant đích không cần membership cho System Admin: `safety_moderator` (không có membership ở tenant nào) nhận `403 TENANT_MISMATCH` ở mọi thao tác ghi — `sm.antoan` không nhận được case nên cũng không đọc được chi tiết (F121-AC-07), chặn F122 và F136-AC-19.

Muốn identity resolve được tenant đích cho đúng các route moderation, request resolve và Principal phải mang thêm thông tin, tức phải đổi bề mặt API bị ADR-0089 mục 3 khóa (golden `tools/lint/apisurface`): `authz.ResolveRequest`, `authz.PrincipalData`, và một hàm ghi audit trong `pkg/tenancy`.

## Quyết định

1. **Khai báo theo operation, đóng.** Operation public khai báo extension OpenAPI `x-cross-tenant-reason: moderation_case` khi Safety Team được nêu một tenant mình không là thành viên trong `X-Tenant-Id`. Danh sách hiện hành (module `chat`): `assignModerationCase`, `actOnModerationCase`, `notifySchoolForCase`, `createSanction`, `revokeSanction`, `listTenantSensitiveTerms`, `createTenantSensitiveTerm`, `updateTenantSensitiveTerm`, `deleteTenantSensitiveTerm`, `publishTenantSensitiveCatalog`, `toggleTenantSensitiveCategory`, `listTenantSensitiveCategories`. `httpx.Operation.CrossTenantReason` phải khớp extension (kiểm lúc đăng ký route); chỉ nhận reason `moderation_case`, chỉ cho module `chat`, chỉ trên operation đọc `X-Tenant-Id`. Thêm operation hoặc reason mới phải sửa ADR này.
2. **Bề mặt API bổ sung (additive):** `authz.ResolveRequest.TenantReason` (reason của operation, gửi cho facade `resolvePrincipal` dưới dạng `tenant_access_reason`); `authz.PrincipalData.TenantAccess` (Principal được resolve vào tenant không qua membership, không serialize); `tenancy.RecordTenantAccess(ctx, reason, tenantID, mode)` — ghi audit `cross_tenant.accessed` (tenant đích, `read`/`write`) và tăng `eduworld_tenant_filter_bypass_total{module,reason}` **mà không bỏ filter** (request giữ `TenantScope` của tenant đích); reason phải là hằng của danh sách đóng (analyzer `bypassreason` kiểm như `tenancy.Bypass`). Không thêm reason vào danh sách đóng.
3. **Identity:** chỉ nhận `tenant_access_reason = moderation_case` khi bên gọi là module `chat` (khác → `403 CALLER_NOT_ALLOWED`) và người dùng có grant **platform** chứa `moderation.case.read` (Safety Team, kể cả trưởng ca); tenant phải active; Principal mang grant platform của người đó và `tenant_access_reason`. Thành viên tenant và System Admin không đổi; role tenant, học sinh, role platform khác → `404` (bên gọi trả `403 TENANT_MISMATCH`).
4. **`pkg/httpx`:** gửi reason chỉ khi operation khai báo; Principal có `TenantAccess` ở operation không khai báo (hoặc khác reason) → `403 TENANT_MISMATCH`; mỗi request có `TenantAccess` gọi `tenancy.RecordTenantAccess` (audit lỗi → `503`, fail closed). `authz.CachedResolver` không cache Principal có `TenantAccess` và từ chối nó khi request không hỏi reason.
5. **Ngoài các operation trên**, `safety_moderator` nêu tenant ở bất kỳ route nào → `403` (R20, AC-ORG-025); authz-matrix (F132) khẳng định điều này cho mọi operation có `X-Tenant-Id` bắt buộc mà không khai báo extension. Module chat vẫn kiểm case/sanction thuộc đúng tenant đích (khác → `TENANT_MISMATCH`).

## Hệ quả

(+) Safety Team thao tác được trong tenant của case đúng như ADR-0072/ADMIN_PORTAL §2.5b; mọi lần vào tenant đều có audit + metric như đọc liên tenant; phạm vi khóa ở contract (extension) và ở code (đăng ký route), không theo user.
(+) Không thêm reason bypass, không thêm membership giả, không mở tenant đích cho route khác.
(−) Mỗi request moderation có tenant đích gọi identity (không cache) — chấp nhận vì lưu lượng Safety Team thấp.
(−) Golden `authz.api`/`tenancy.api` đổi (additive) — tham chiếu ADR này.

## Phương án đã loại

- Identity resolve tenant đích cho mọi request của `safety_moderator` có `X-Tenant-Id`: mở tenant cho cả route ngoài moderation, chỉ còn `authz.Require` chặn — trái R20.
- Ghi bằng `tenancy.Bypass` trong use case thay vì `TenantScope` tenant đích: ghi không có scope tenant, mất RLS khi ghi; phải sửa mọi command.
- Gọi `tenancy.Bypass` trong middleware và bỏ context trả về để chỉ lấy audit: dùng sai ý nghĩa của cổng bypass.

## Lịch sử thay đổi

| Ngày | Thay đổi | Nguồn |
|---|---|---|
| 2026-11-29 | Tạo ADR (Accepted) | F012 T058, [Confirmed — owner "chốt hết"] |
