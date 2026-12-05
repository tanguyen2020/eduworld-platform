# Implementation Plan: F144 — Áp mẫu trang và trạng thái của F143 cho các màn còn lại của workspace A, B, D, E

**Branch**: `144-portal-page-patterns-rollout` · **Date**: 2026-12-05 · **Spec**: [spec.md](spec.md)

## Summary

Chỉ frontend (`apps/portal`): không đổi API, danh mục menu, backend, DB hay token. Một lần đẩy `main`:

- **Mô tả trang**: file dịch `i18n/page-descriptions.{vi,en}.json` (`pageDescription.<workspace>.<menu>`, mọi menu của A, B, D, E); `WorkspaceRoutes` truyền `description` cho màn của menu (kiểu `MenuScreens` thêm prop tùy chọn); mô tả cũ rải rác (Tenant, danh sách nội dung, Mô phỏng, Chấm lại) chuyển về đây.
- **Đầu trang**: mọi màn menu + màn con của A, B, D, E dùng `PageHeader` (`PageTitle` của workspace E ủy quyền cho `PageHeader` như D/C); nút chính vào `extra`.
- **Thanh lọc**: bộ lọc/ô tìm phía trên danh sách vào `ListToolbar` có nhãn; thao tác danh sách ở `actions`.
- **Trạng thái trống**: bảng chính dùng `EmptyState` gọn (tiêu đề riêng, gợi ý, một hành động trong `ActionGate` khi có thao tác tạo); `MenuPlaceholder` của shell → `PageHeader` + `EmptyState`.
- **Chữ**: đổi nhãn tiếng Anh còn sót theo GLOSSARY (danh sách ở Clarifications), sửa test/E2E dùng nhãn cũ.

Ảnh trước/sau: suite Playwright `apps/portal/tests/mock-ui` (MOCK trong trình duyệt, F143 T002) thêm danh sách màn của F144; baseline `@F122-mock` ghi lại có chủ đích.

## Technical Context

| Mục | Giá trị |
|---|---|
| Language/Version | TypeScript 5.9 (React 18, Vite 6) |
| Primary Dependencies | Ant Design 5.29, `@eduworld/ops-ui` (`PageHeader`, `ListToolbar`, `EmptyState`), TanStack Query 5, react-router 6, i18next |
| Storage | Không có |
| Testing | Vitest + Testing Library (portal, MOCK backend R17), Playwright `tests/mock-ui` (ảnh, axe), `tests/e2e` `@F122-mock` (visual MOCK) |
| Target Platform | Trình duyệt desktop/tablet, điện thoại theo F051 |
| Project Type | web app (`src/cms/frontend/apps/portal`) |
| Performance Goals | Không đổi chunk: mô tả trang là chuỗi dịch trong bundle shell (cùng chỗ nhãn danh mục); `check-chunks` xanh |
| Constraints | AGENTS R1, R17, R20, R32, R33 · ADR-0027, ADR-0047, ADR-0090 · quy tắc phân trang ADMIN_PORTAL §1.6 |
| Scale/Scope | 53 menu của A (21), B (10), D (15), E (7) — mọi menu của bốn workspace trong danh mục `2026.11.24.1` |

## Constitution Check

*GATE: phải đạt trước Phase 0 và kiểm lại sau Phase 1.* Câu hỏi gate ở [constitution](../../.specify/memory/constitution.md).

| Điều | Kết quả | Ghi chú |
|---|---|---|
| I Spec trước, code sau | ✅ | spec.md có Clarifications "chốt hết"; code sau khi có tasks |
| II Ranh giới module, Clean Architecture + CQRS | ✅ | Không chạm backend; portal giữ `ew/no-cross-workspace-import` (mô tả trang ở `i18n/`, khung ở `permissions/` + `shell/`) |
| III Cô lập tenant, an toàn dữ liệu | ✅ | Không đổi truy vấn, header tenant hay scope |
| IV Server-authoritative | ✅ | Không tính toán nghiệp vụ mới |
| V Xác thực, phân quyền | ✅ | Nút chính/hành động trống trong `ActionGate` theo `getMyPermissions`; backend vẫn chặn (R7, R20) |
| VI An toàn trẻ em | ✅ | Không hiển thị thêm dữ liệu học sinh |
| VII Một nguồn sự thật, cấu hình | ✅ | Mô tả trang một file dịch duy nhất; mẫu trang sở hữu ở DESIGN_SYSTEM §4.3; không tham số mới |
| VIII UI tách logic, token | ✅ | Chỉ component trình bày + token; ESLint/stylelint chặn hardcode |
| IX Test có bằng chứng | ✅ | Vitest viết trước theo AC, axe mock-ui, ảnh trước/sau |

## Project Structure

### Documentation (feature này)

```text
specs/144-portal-page-patterns-rollout/
├── spec.md
├── plan.md
├── data-model.md
├── quickstart.md
├── contracts/README.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository)

```text
src/cms/frontend/apps/portal/src/
├── i18n/page-descriptions.{vi,en}.json, i18n/index.ts, i18n/pageDescriptions.test.ts   # mô tả theo menu (AC-02, AC-10)
├── permissions/RequirePermission.tsx                                                     # truyền description
├── shell/StatusPages.tsx                                                                 # MenuPlaceholder → PageHeader + EmptyState
├── workspaces/game-ops/**                                                                # A: dashboard, ConfigListPage, review, translations, media, integrity, màn con
├── workspaces/content-studio/**                                                          # B: curriculum, activities, simulations, regrade, media, reviews, list, import, review task
├── workspaces/platform-admin/**                                                          # D: mô tả, ListToolbar + EmptyState các bảng
├── workspaces/live-ops/**                                                                # E: PageTitle → PageHeader, moderation
├── workspaces/*/__tests__/PageTemplates*.test.tsx                                        # test AC theo workspace
└── tests/mock-ui/{screens,a11y}.spec.ts                                                  # ảnh + axe màn F144
```

**Structure Decision**: mô tả trang ở một file dịch của portal (không ở chunk workspace D) để test so được với danh mục và `WorkspaceRoutes` (lớp chung) truyền xuống mà không import workspace.

## Phase 0: Research

Không cần research.md — quyết định ở Clarifications của spec; component đã có từ F143.

## Phase 1: Design & Contracts

- **Data model** → [data-model.md](data-model.md) (không có entity)
- **Contracts** → [contracts/README.md](contracts/README.md) (không có delta)
- **Quickstart** → [quickstart.md](quickstart.md)

### Module và tầng

| Tầng | Thành phần | Ghi chú |
|---|---|---|
| i18n | `page-descriptions.{vi,en}.json`, nhãn đổi chữ ở `catalog.vi.json`, `game-ops.vi.json`, `live-ops.vi.json`, `chat-safety.vi.json`, `platform/vi.json` | Khóa không đổi (trừ khóa mô tả cũ chuyển chỗ) |
| khung | `WorkspaceRoutes` (`description`), `MenuPlaceholder` | Không import workspace |
| component | màn của A, B, D, E dùng `PageHeader`, `ListToolbar`, `EmptyState` của ops-ui | Chỉ hiển thị, nhãn i18n, token |

### Tích hợp và phụ thuộc

- Feature phụ thuộc: F143 (component), màn của F053/F054/F057/F058/F059/F066/F079/F080/F082/F108/F122/F142/F035.
- Không operation mới; truy vấn và phân trang giữ nguyên.

### Bảo mật, tenant, idempotency, audit

- Không thao tác ghi mới; không đổi header tenant/Idempotency-Key.

### Quan sát

- Không log mới phía trình duyệt.

## Complexity Tracking

Không có vi phạm.
