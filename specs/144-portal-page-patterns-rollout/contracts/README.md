# Contracts: F144 — Áp mẫu trang và trạng thái của F143 cho các màn còn lại của workspace A, B, D, E

**Spec**: [../spec.md](../spec.md) · **Plan**: [../plan.md](../plan.md)

## 1. API (OpenAPI)

Không có operation mới hay sửa; màn giữ nguyên các operation đang gọi (danh sách, phân trang, header tenant).

| operationId | Method + path | Dùng cho | Trạng thái |
|---|---|---|---|
| `getMyPermissions` | `GET /api/v1/me/permissions` | Hiện/ẩn nút chính và hành động của trạng thái trống | Có sẵn (F012/F051) |

## 2. Internal API

| operationId | Gọi từ → tới | Spec | `x-allowed-callers` | Trạng thái |
|---|---|---|---|---|
| — | Không có | — | — | — |

## 3. Realtime (AsyncAPI)

| Message | Hướng | Trạng thái |
|---|---|---|
| — | Không có | — |

## 4. Event (NATS)

| Event | Producer → Consumer | Schema | Trạng thái |
|---|---|---|---|
| — | Không có | — | — |

## 5. Danh mục menu/action (ADR-0090)

`specs/portal/menu-catalog.yaml` **không đổi**; chỉ chuỗi dịch nhãn (`catalog.vi.json`) đổi chữ theo GLOSSARY, khóa giữ nguyên. `check-portal-catalog` phải xanh.

## 6. Delta cần thực hiện

| # | Delta | File | Trạng thái |
|---|---|---|---|
| D1 | Không có delta contract | — | — |
