# Contracts: F143 — Admin Portal dễ dùng kiểu SaaS giáo dục: shell có nhóm menu, tìm nhanh, trang chủ theo vai trò, trạng thái và mẫu trang thống nhất

**Spec**: [../spec.md](../spec.md) · **Plan**: [../plan.md](../plan.md)

## 1. API (OpenAPI)

Không có operation mới hay sửa. Portal gọi thêm các operation **có sẵn** (chỉ đọc):

| operationId | Method + path | Dùng cho | Action xem (ADR-0090) | Trạng thái |
|---|---|---|---|---|
| `listTenantSchools` | `GET /api/v1/tenant/schools?limit=1[&status=pending]` | Bước "kiểm tra trường" (F143-AC-09) | `action.school_lms.schools.view` | Có sẵn (F052) |
| `listTenantUsers` | `GET /api/v1/tenant/users?user_type=student\|staff&limit=1\|2` | Bước "đưa học sinh vào", "thêm người cùng quản lý" | `action.school_lms.access_control.view_users` | Có sẵn (F052) |
| `listAssignments` | `GET /api/v1/lms/assignments?limit=1` | Bước "giao bài đầu tiên" | `action.school_lms.assignments.view` | Có sẵn (F055) |
| `getSchoolDashboard` | `GET /api/v1/lms/dashboards/school` | 4 số liệu chính (F143-AC-13) | `action.school_lms.school_dashboard.view` | Có sẵn (F056) |
| `listCmsCurricula` | `GET /api/v1/cms/learning/curricula?limit=1` | Bước "tạo chương trình học" (F143-AC-10) | `action.content_studio.curriculum.view` | Có sẵn (F053) |
| `searchQuestions` | `GET /api/v1/cms/learning/questions?limit=1[&status=published]` | Bước "soạn câu hỏi", "xuất bản câu hỏi" | `action.content_studio.question_bank.view` | Có sẵn (F053) |
| `listCmsLessons` | `GET /api/v1/cms/learning/lessons?limit=1` | Bước "tạo bài học" | `action.content_studio.lessons.view` | Có sẵn (F053) |
| `getMyPermissions` | `GET /api/v1/me/permissions` | Nhóm menu, tìm nhanh, lối tắt, bước hiện/ẩn | — | Có sẵn (F012/F051) |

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

`specs/portal/menu-catalog.yaml` **không đổi** (catalog_version giữ `2026.11.24.1`). Nhóm điều hướng là trình bày ở portal; `check-portal-catalog` phải xanh.

## 6. Delta cần thực hiện

| # | Delta | File | Trạng thái |
|---|---|---|---|
| D1 | Không có delta contract | — | — |
