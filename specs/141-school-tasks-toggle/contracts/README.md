# Contracts: F141 — Ẩn/hiện mục "Nhà trường giao" trong game theo tenant; tenant `common` không hiện như một "Trường"

**Spec**: [../spec.md](../spec.md) · **Plan**: [../plan.md](../plan.md)

## 1. API (OpenAPI)

| operationId | Method + path | Dùng cho | Trạng thái |
|---|---|---|---|
| `gameLogin`, `selectGameLoginTenant`, `refreshGameToken` (`mode = resume`) (`createAuthSession` đã gỡ — ADR-0112) | (có sẵn) → `PlayerBootstrap` | `PlayerBootstrap.feature_flags` **luôn có** `learning.school_assignments_in_game` (mặc định `false`) cùng `social.friends_enabled` | Có sẵn (F013/F015) — **Sửa mô tả** (không đổi schema) |
| `getMyPermissions` | `GET /api/v1/me/permissions` → `PermissionSet` | Thêm thuộc tính tùy chọn `feature_flags`: object, `additionalProperties: boolean`, `maxProperties: 200`, `propertyNames` `maxLength: 128` + `pattern: ^[a-z0-9_.]{3,128}$`; giá trị hiệu lực của mọi flag `feature` cho phạm vi phiên, luôn có hai khóa có mặc định code | Có sẵn (F012/F015) — **Sửa** (additive) |
| `listFeatureFlags` | `GET /api/v1/admin/feature-flags` (gateway nội bộ) | Thẻ "Nhà trường giao trong game" đọc dòng `learning.school_assignments_in_game` (`flag_kind = feature`, `tenant_id` của tenant đã chọn) | Có sẵn (F015) — **Sửa mô tả** (flag có dòng seed `default_enabled = false`) |
| `putFeatureFlag` | `PUT /api/v1/admin/feature-flags/{flag_key}` (gateway nội bộ, `If-Match`, `reason`) | Bật/tắt mặc định platform hoặc ghi đè cho tenant đích (`X-Tenant-Id`) — chỉ System Admin; audit `feature_flag.updated` | Có sẵn (F015) — không đổi |

Không có endpoint mới. Không có route người chơi mới; `listMyAssignments` của module learning không đổi.

## 2. Internal API

| operationId | Gọi từ → tới | Spec | `x-allowed-callers` | Trạng thái |
|---|---|---|---|---|
| — | Không có facade mới hay sửa | — | — | — |

## 3. Realtime (AsyncAPI)

| Message | Hướng | Trạng thái |
|---|---|---|
| — | Không có message mới; cờ đến game qua bootstrap | — |

## 4. Event (NATS)

| Event | Producer → Consumer | Schema | Trạng thái |
|---|---|---|---|
| `platform_settings.changed` | Tiêu thụ — identity phát (owner F015, scope `feature_flag`) → `featuregate`/cache `getMyPermissions` | `specs/events/payloads/identity/platform_settings.changed.v1.schema.json` | Có sẵn — không đổi |

## 5. JSON Schema nội dung

| Schema | Thay đổi |
|---|---|
| — | Không có |

## 6. Delta cần thực hiện

| # | File | Thay đổi | Task |
|---|---|---|---|
| D1 | `specs/openapi/eduworld-api.v1.yaml` (→ split `modules/identity.v1.yaml`) | `PermissionSet.feature_flags` (additive, `maxProperties`, `propertyNames.maxLength`); mô tả `PlayerBootstrap.feature_flags` thêm khóa `learning.school_assignments_in_game` (mặc định `false`, F141); mô tả `listFeatureFlags`: flag F141 có dòng seed `default_enabled = false` | T001 |
| D2 | `src/backend/modules/identity/migrations/` | Migration seed dòng flag + `atlas.sum` | T004 |
| D3 | Sinh lại: `split-public.mjs`, `sync-platform-ops.mjs --check`, `src/cms/frontend` `gen:api` (schema.gen.d.ts); kiểm `check-maxlength`, Spectral, oasdiff `tufin/oasdiff:v1.11.7` 0 breaking | T002, T003 |
