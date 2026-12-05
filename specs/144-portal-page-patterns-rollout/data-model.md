# Data Model: F144 — Áp mẫu trang và trạng thái của F143 cho các màn còn lại của workspace A, B, D, E

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · Nguồn sự thật bảng: [DATABASE_DESIGN](../../docs/07-backend/DATABASE_DESIGN.md)

## 1. Entity

Không áp dụng — feature không thêm hay sửa bảng, cột, event hay dữ liệu bền vững. Chỉ có chuỗi dịch của portal:

### pageDescription — `apps/portal/src/i18n/page-descriptions.{vi,en}.json` (Mới)

| Trường | Kiểu | Ràng buộc | Ghi chú |
|---|---|---|---|
| `pageDescription.<workspace>.<menu>` | chuỗi dịch | có ở vi + en cho mọi menu của A, B, D, E trong danh mục | một câu, tiếng Việt dễ hiểu (F144-AC-02) |

## 2. Vòng đời / trạng thái

Không có.

## 3. Quy tắc kiểm tra dữ liệu

- Mẫu trang và trạng thái sở hữu ở [DESIGN_SYSTEM §4.3](../../docs/05-ux/DESIGN_SYSTEM.md#43-mẫu-màn-hình).
