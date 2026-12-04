# Implementation Plan: F143 — Admin Portal dễ dùng kiểu SaaS giáo dục: shell có nhóm menu, tìm nhanh, trang chủ theo vai trò, trạng thái và mẫu trang thống nhất

**Branch**: `143-portal-saas-ux` · **Date**: 2026-12-04 · **Spec**: [spec.md](spec.md)

## Summary

Chỉ frontend + token: không đổi API, danh mục menu, backend hay DB. Ba phase đẩy lên `main` lần lượt khi gate xanh:

- **Phase A — token + shell**: token mới trong `design/admin-tokens` (nền nhấn thương hiệu nhạt, nền nhóm menu sidebar, bề rộng sidebar mở/thu); `shell/navigation.ts` (nhóm + icon, test phủ đúng một lần mọi menu); sidebar `Menu` inline có nhóm thu gọn được + mục "Trang chủ" + nút thu thành dải icon (tùy chọn `siderCollapsed`); bộ đổi workspace có icon/mô tả; ô "Tìm nhanh" + `CommandPalette` (Ctrl+K) trên danh mục đã lọc quyền; menu Trợ giúp + hộp "Phím tắt"; breadcrumb mới; topbar một hàng từ 768 px; đổi chữ tiếng Việt ở file dịch.
- **Phase B — trang chủ + trạng thái**: route gốc của workspace → `WorkspaceHome` (lời chào, mô tả, lối tắt theo nhóm); "Bắt đầu" cho C và B (model thuần `onboarding.ts` + hook gọi API `limit=1`); 4 số liệu của C từ `useSchoolDashboard`; `ops-ui` `EmptyState`, `ErrorState`, `PageSkeleton`; `renderEmpty` mặc định trong `OpsThemeProvider`; `Loading` của shell → skeleton.
- **Phase C — mẫu trang**: `ops-ui` `PageHeader`, `ListToolbar`; `PageTitle` của workspace C ủy quyền cho `PageHeader` (mọi màn C); áp trên Học sinh theo khối, Bài tập/đề, Ngân hàng câu hỏi, Tenant; trạng thái rỗng có một hành động theo action.

Ảnh trước/sau: suite Playwright `apps/portal/tests/mock-ui` chạy portal thật trong trình duyệt với MOCK backend (R17) qua entry `src/test/mock-main.tsx` — không cần stack, không đăng nhập Keycloak.

## Technical Context

| Mục | Giá trị |
|---|---|
| Language/Version | TypeScript 5.9 (React 18, Vite 6) |
| Primary Dependencies | Ant Design 5.29 + `@ant-design/icons`, TanStack Query 5, react-router 6, i18next; Style Dictionary (pipeline `design/`) |
| Storage | Không có (tùy chọn hiển thị trong `localStorage` theo người xem, F050) |
| Testing | Vitest + Testing Library (portal, ops-ui), Storybook 8 (+ test-runner axe), Playwright (`tests/mock-ui` với MOCK, `tests/visual` Storybook) |
| Target Platform | Trình duyệt desktop/tablet (≥ 768 px), điện thoại theo F051 |
| Project Type | web app (`src/cms/frontend/apps/portal`, `packages/ops-ui`) |
| Performance Goals | Không tăng bundle khởi đầu quá phần shell (palette, nav, skeleton nằm trong shell; trang chủ của workspace nằm trong chunk workspace); `check-chunks` xanh |
| Constraints | AGENTS R1, R17, R19, R20, R32, R33 · ADR-0027, ADR-0047, ADR-0090, ADR-0098 |
| Scale/Scope | 5 workspace, 72 menu của danh mục `2026.11.24.1` |

## Constitution Check

*GATE: phải đạt trước Phase 0 và kiểm lại sau Phase 1.* Câu hỏi gate ở [constitution](../../.specify/memory/constitution.md).

| Điều | Kết quả | Ghi chú |
|---|---|---|
| I Spec trước, code sau | ✅ | spec.md Ready (In progress khi code), clarify bằng "chốt hết" |
| II Ranh giới module, Clean Architecture + CQRS | ✅ | Không chạm backend; portal giữ quy tắc không import chéo workspace (`ew/no-cross-workspace-import`): `shell/` không import workspace, trang chủ mỗi workspace nằm trong chunk của nó, phần chung ở `shell/home` + `ops-ui` |
| III Cô lập tenant, an toàn dữ liệu | ✅ | Gọi API qua `apiClient` + scope tenant có sẵn (`useSchoolLmsScope`, `TenantIdHeaderOptional`); System Admin liên tenant không có "Bắt đầu"/số liệu trường; không cache chéo tenant (query key có `scope.key`) |
| IV Server-authoritative | ✅ | Trạng thái "Bắt đầu" và số liệu chỉ từ API; không tính toán nghiệp vụ trên trình duyệt |
| V Xác thực, phân quyền | ✅ | Ẩn/hiện theo `getMyPermissions` (menu/action); backend vẫn chặn (R7, R20) |
| VI An toàn trẻ em | ✅ | Không hiển thị thêm dữ liệu học sinh; số liệu nhóm < 5 qua `SuppressedCell`; không log nội dung |
| VII Một nguồn sự thật, cấu hình | ✅ | Danh mục ADR-0090 là nguồn menu; nhóm điều hướng là trình bày, bảng nhóm ở ADMIN_PORTAL §1.3; token ở `design/admin-tokens`; không tham số mới |
| VIII UI tách logic, token | ✅ | Model thuần (`navigation.ts`, `commandPalette.ts`, `onboarding.ts`) + hook; component chỉ hiển thị; mọi giá trị qua token, ESLint/stylelint chặn hardcode |
| IX Test có bằng chứng | ✅ | Vitest viết trước theo AC, story Storybook, axe, ảnh trước/sau, gate mỗi phase |

## Project Structure

### Documentation (feature này)

```text
specs/143-portal-saas-ux/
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
design/admin-tokens/{seed,semantic}.json, modes/{light,dark}.json      # token mới (Phase A)
src/cms/frontend/packages/ops-ui/src/
├── theme/{antd-theme.ts,tokens.css}                                   # sinh lại (make design-tokens)
├── theme/OpsThemeProvider.tsx                                         # renderEmpty mặc định (Phase B)
├── states/{EmptyState,ErrorState,PageSkeleton}.tsx (+ stories, tests) # Phase B
├── layout/{PageHeader,ListToolbar}.tsx (+ stories, tests)             # Phase C
└── i18n (chuỗi mặc định vi/en)
src/cms/frontend/apps/portal/src/
├── shell/navigation.ts (+ test)                                       # nhóm + icon (Phase A)
├── shell/commandPalette.ts, shell/CommandPalette.tsx (+ test)         # Ctrl+K
├── shell/HelpMenu.tsx, shell/SideNav.tsx, shell/PortalLayout.tsx      # shell
├── shell/home/{WorkspaceHome.tsx,onboarding.ts,OnboardingChecklist.tsx} # khung trang chủ chung (Phase B)
├── permissions/RequirePermission.tsx                                  # index route → trang chủ; Loading → skeleton
├── app/preferences.ts                                                 # siderCollapsed
├── workspaces/school-lms/home/                                        # bước + số liệu C (Phase B)
├── workspaces/content-studio/home/                                    # bước B (Phase B)
├── workspaces/school-lms/common/ui.tsx                                # PageTitle → PageHeader (Phase C)
├── i18n/{vi,en,catalog.vi}.json                                       # chuỗi mới, đổi chữ
├── test/mock-main.tsx                                                 # MOCK entry trình duyệt (R17)
└── tests/mock-ui/                                                     # Playwright MOCK: ảnh, axe
```

**Structure Decision**: phần dùng chung giữa workspace (khung trang chủ, model "Bắt đầu") ở `shell/home` vì `shell/` đã là lớp chung không import workspace; mỗi workspace cung cấp danh sách bước của mình qua prop (`HomeConfig`) từ chunk của nó, nên trang chủ C không kéo mã B và ngược lại.

## Phase 0: Research

Không cần research.md — quyết định đã chốt ở Clarifications của spec:

- Nhóm menu ở portal, không đổi danh mục (đổi `menu-catalog.yaml` kéo theo schema, loader Go và bảng `platform.portal_menu_catalog` — không đáng cho thay đổi trình bày).
- Lớp nổi dùng `boxShadow*` dẫn xuất của Ant Design: pipeline token không xuất kiểu `shadow` ra CSS (`css-vars.mjs`), thêm định dạng mới không cần cho mục tiêu.
- Ảnh trước/sau bằng MOCK trong trình duyệt (entry riêng, không vào bản build) thay vì stack thật: không cần Keycloak, chạy được trên máy tải nặng.

## Phase 1: Design & Contracts

- **Data model** → [data-model.md](data-model.md) (chỉ tùy chọn hiển thị phía trình duyệt)
- **Contracts** → [contracts/README.md](contracts/README.md) (không có delta; liệt kê operation có sẵn được gọi)
- **Quickstart** → [quickstart.md](quickstart.md)

### Module và tầng

| Tầng | Thành phần | Ghi chú |
|---|---|---|
| model thuần | `navigation.ts` (nhóm, icon, `navTree(view)`), `commandPalette.ts` (`paletteEntries(view, t)`, `filterEntries`), `onboarding.ts` (`stepState`, `progress`) | Test đơn vị không cần React |
| hook | `useOnboardingSteps(config)` (TanStack Query, `limit=1`, lỗi → `unknown`), `useSchoolHomeMetrics()` (bọc `useSchoolDashboard`) | Gọi API duy nhất ở đây (R1) |
| component | `SideNav`, `CommandPalette`, `HelpMenu`, `WorkspaceSwitcher`, `WorkspaceHome`, `OnboardingChecklist`; ops-ui `EmptyState`, `ErrorState`, `PageSkeleton`, `PageHeader`, `ListToolbar` | Chỉ hiển thị, nhãn i18n, token |

### Tích hợp và phụ thuộc

- Feature phụ thuộc: F050, F051 (shell, danh mục), F052/F055/F056 (màn và API workspace C), F053 (Content Studio).
- Operation gọi thêm (có sẵn, không đổi): `listTenantSchools`, `listTenantUsers`, `listAssignments`, `getSchoolDashboard`, `listCmsCurricula`, `searchQuestions`, `listCmsLessons`.

### Bảo mật, tenant, idempotency, audit

- Chỉ đọc; không thao tác ghi mới → không Idempotency-Key, không audit mới.
- Mỗi bước chỉ gọi API khi action xem của nó `enabled` (tránh 403 thừa); header tenant theo scope của workspace.

### Quan sát

- Không log mới phía trình duyệt; lỗi API hiển thị qua `ProblemMessage`/`ErrorState` với `trace_id`.

## Complexity Tracking

Không có vi phạm.
