# Data Model: F143 — Admin Portal dễ dùng kiểu SaaS giáo dục: shell có nhóm menu, tìm nhanh, trang chủ theo vai trò, trạng thái và mẫu trang thống nhất

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · Nguồn sự thật bảng: [DATABASE_DESIGN](../../docs/07-backend/DATABASE_DESIGN.md)

## 1. Entity

Không áp dụng — feature không thêm hay sửa bảng, cột, event hay dữ liệu bền vững phía server. Chỉ có cấu trúc trình bày trong portal và tùy chọn hiển thị trên trình duyệt:

### NavGroup — `apps/portal/src/shell/navigation.ts` (Mới, hằng số trong code)

| Trường | Kiểu | Ràng buộc | Ghi chú |
|---|---|---|---|
| `key` | string | duy nhất trong workspace | vd. `school_lms.people` |
| `labelKey` | khóa i18n | có ở vi + en | `shell.nav.group.<workspace>.<group>` |
| `icon` | component `@ant-design/icons` | — | trang trí, `aria-hidden` |
| `menus` | `MenuKey[]` | mỗi menu của danh mục thuộc đúng một nhóm | test F143-AC-02 |

### UserPreference — `localStorage ew.portal.prefs` (Thêm trường, F050)

| Trường | Kiểu | Ràng buộc | Ghi chú |
|---|---|---|---|
| `siderCollapsed` | boolean | tùy chọn, mặc định `false` | sidebar dải icon (F143-AC-03) |

### Onboarding hidden — `localStorage ew.portal.onboarding.<userKey>.<workspace>` (Mới)

| Trường | Kiểu | Ràng buộc | Ghi chú |
|---|---|---|---|
| giá trị | `"hidden"` | có = đã ẩn | theo người xem; không dữ liệu nghiệp vụ, không token (F143-AC-12) |

### OnboardingStep — trạng thái suy ra, không lưu

| Trường | Kiểu | Ghi chú |
|---|---|---|
| `key` | string | vd. `school_lms.assignment` |
| `action` | `ActionKey` | action xem phải `enabled` thì bước mới hiện |
| `menu` | `MenuKey` | đích của nút "Làm ngay" |
| `state` | `done` \| `todo` \| `unknown` | từ câu trả lời API (`limit=1`); lỗi → `unknown` |

## 2. Vòng đời / trạng thái

Bước "Bắt đầu": `unknown` (đang tải hoặc lỗi) → `todo` / `done` theo lần đọc API gần nhất; không có chuyển trạng thái lưu lại.

## 3. Quy tắc kiểm tra dữ liệu

- Quy tắc nhóm và bước sở hữu ở [ADMIN_PORTAL §1.3](../../docs/04-admin-portal/ADMIN_PORTAL.md#13-information-architecture-bố-cục-chung).
