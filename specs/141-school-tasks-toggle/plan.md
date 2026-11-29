# Implementation Plan: F141 — Ẩn/hiện mục "Nhà trường giao" trong game theo tenant; tenant `common` không hiện như một "Trường"

**Branch**: `141-school-tasks-toggle` · **Date**: 2026-11-29 · **Spec**: [spec.md](spec.md)

## Summary

Dùng lại feature flag của module identity (F015, ADR-0090 — cùng chỗ với `social.friends_enabled`): khóa mới `learning.school_assignments_in_game`, migration identity tạo dòng `default_enabled = false` (không ghi đè tenant). Domain `settings` có bảng mặc định của các flag `feature` có ý nghĩa với client (`social.friends_enabled` = `true`, `learning.school_assignments_in_game` = `false`); bootstrap (`BootstrapReader`) và `getMyPermissions` (trường mới `feature_flags`, additive) cùng áp bảng đó, nên vắng dòng vẫn ra giá trị an toàn. System Admin đổi bằng `putFeatureFlag` sẵn có (audit, `If-Match`, `platform_settings.changed`); portal thêm thẻ "Nhà trường giao trong game" ở Cấu hình hệ thống và thông báo ở trình tạo/chi tiết bài giao. Client Godot (slot riêng) đọc cờ trong bootstrap để ẩn mọi lối vào "Nhà trường giao" và dùng nhãn trung tính cho tenant `common`. Module learning không đổi.

## Technical Context

| Mục | Giá trị |
|---|---|
| Language/Version | Go ≥ 1.24 / TypeScript (React 18, Vite) / GDScript (Godot 4.x) |
| Primary Dependencies | chi, oapi-codegen, valkey-go (cache `featuretoggle`) / Ant Design 5, TanStack Query, openapi-fetch / GdUnit4 |
| Storage | PostgreSQL `eduworld_identity` (`platform.feature_flags`, có sẵn); Valkey `ew:fg:*` (cache có sẵn, không phải nguồn sự thật — R9) |
| Testing | go test + testcontainers (integration identity) / Vitest (portal) / GdUnit4 (client — slot Godot) |
| Target Platform | Linux container (`core-api`) / trình duyệt / Web, Android, iOS |
| Project Type | backend module `identity` (binary `core-api`), web app `src/cms/frontend/apps/portal`, game client `src/game/` |
| Performance Goals | Bootstrap không thêm truy vấn (flag đã đọc trong cùng session READ ONLY); `getMyPermissions` dùng cache sẵn có |
| Constraints | AGENTS R1, R7, R8, R10, R20, R28, R33 · ADR-0090, ADR-0063, ADR-0104 |
| Scale/Scope | Một khóa flag; số tenant theo [CONFIG_DEFAULTS](../../docs/00-overview/CONFIG_DEFAULTS.md) |

## Constitution Check

*GATE: phải đạt trước Phase 0 và kiểm lại sau Phase 1.* Câu hỏi gate ở [constitution](../../.specify/memory/constitution.md).

| Điều | Kết quả | Ghi chú |
|---|---|---|
| I Spec trước, code sau | ✅ | spec Ready; delta contract (D1–D3) là task Phase 1 trước code; không chạm nội dung deferred |
| II Ranh giới module, Clean Architecture + CQRS | ✅ | Chỉ module identity (chủ `platform.feature_flags`); không facade/event mới; domain `settings` thuần (bảng mặc định); query `GetMyPermissions` chỉ đọc qua port; ghi dùng command `FeatureFlags.Put` sẵn có (`UnitOfWork` + outbox) |
| III Cô lập tenant, an toàn dữ liệu | ✅ | `platform.feature_flags` là bảng global (G), ghi đè theo `tenant_id` trong JSON; bootstrap lấy tenant từ `TenantScope`; test tenant A/B (F141-AC-12); migration chỉ `INSERT … ON CONFLICT DO NOTHING`, không xóa |
| IV Server-authoritative | ✅ | Server quyết định giá trị cờ; client chỉ ẩn/hiện; không đổi chấm điểm hay dữ liệu bài giao |
| V Xác thực, phân quyền | ✅ | `putFeatureFlag` đã yêu cầu `platform.feature_flag.write` (chỉ System Admin, gateway nội bộ); test `403` cho role tenant (F141-AC-10); `getMyPermissions` giữ authn sẵn có |
| VI An toàn trẻ em | ✅ | Không dữ liệu/chat mới; tenant `common` bớt chữ "trường" gây hiểu nhầm; không lộ tên trường ảo (R16) |
| VII Một nguồn sự thật, cấu hình | ✅ | Khóa đăng ký ở CONFIG_DEFAULTS, quy tắc ở SCHOOL_LMS §4.6 + MULTITENANCY §8.3; mặc định code ở một bảng domain; `feature_flags` có `maxProperties`, khóa `maxLength: 128`; FR mới cấp trong PRD |
| VIII UI tách logic, token | ✅ | Portal chỉ đọc giá trị và gọi API; Ant Design + token; chuỗi qua i18n. Client Godot ẩn theo cờ ở service/state, chuỗi qua `.po` |
| IX Test có bằng chứng | ✅ | Test viết trước (domain, integration bootstrap/authz/tenant, vitest); mỗi AC có task test |

## Project Structure

### Documentation (feature này)

```text
specs/141-school-tasks-toggle/
├── spec.md
├── plan.md              # file này
├── data-model.md
├── quickstart.md
├── contracts/README.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository)

```text
specs/openapi/eduworld-api.v1.yaml                      # nguồn sự thật; split → modules/identity.v1.yaml
src/backend/modules/identity/
├── migrations/20270205000141_f141_school_assignments_flag.sql   # dòng flag default false (+ atlas.sum)
├── internal/domain/settings/features.go (+ _test.go)  # bảng mặc định flag feature, EffectiveFeatures
├── internal/application/port/portal.go                 # port FeatureValues
├── internal/application/query/me.go                    # PermissionSet.feature_flags
├── internal/infrastructure/featuretoggle/source.go     # cache thêm giá trị feature
├── internal/infrastructure/persistence/read/bootstrap_reader.go # áp bảng mặc định
├── wire.go                                             # nối Features vào query.Me
└── tests/integration/{game_login,feature_flags,school_assignments_flag}_integration_test.go
src/cms/frontend/apps/portal/src/
├── permissions/useFeatureFlag.ts                       # đọc getMyPermissions.feature_flags
├── workspaces/platform-admin/settings/SchoolAssignmentsInGameCard.tsx
├── workspaces/school-lms/lms/assignments/GameVisibilityNotice.tsx (+ wizard, detail)
├── i18n/lms.{vi,en}.json · workspaces/platform-admin/i18n/{vi,en}.json
└── test/mock-backend.ts                                # MOCK: feature_flags
src/game/                                               # slot Godot (Phase 6)
├── scripts/core/feature_gate.gd (hoặc model tương đương) · scenes/ui/hud/main_hud.gd · scripts/core/next_step_hint.gd
├── scripts/notifications/notification_service.gd · scenes/quest/quest_journal.gd · scripts/world/zone_root.gd
├── scripts/chat/chat_hub_service.gd · locale/{vi,en,xx_PS}.po
└── tests/…
```

**Structure Decision**: Không tạo endpoint/bảng mới — feature flag của F015 đã có mặc định platform, ghi đè theo tenant, audit, `If-Match`, quyền System Admin và đường vào bootstrap. Thêm `PermissionSet.feature_flags` thay vì endpoint đọc riêng cho nhân sự trường vì portal đã gọi `getMyPermissions` cho mọi phiên và đã có cache.

## Phase 0: Research

Không có — ADR-0090 (feature flag) và F095-AC-23 (`social.friends_enabled` mặc định qua bootstrap) đã đủ. Quyết định "dòng seed `default_enabled = false`" thay vì đổi quy ước "không có dòng = bật" của `listFeatureFlags`: giữ quy ước cho menu/action, flag mới vẫn hiện đúng trong màn feature flag.

## Phase 1: Design & Contracts

- **Data model** → [data-model.md](data-model.md)
- **Contracts** → [contracts/README.md](contracts/README.md)
- **Quickstart** (cách chạy và kiểm) → [quickstart.md](quickstart.md)

### Module và tầng

| Tầng | Thành phần | Ghi chú |
|---|---|---|
| domain | `settings.FeatureDefaults`, `settings.EffectiveFeatures(flags, tenant)`, hằng `FeatureSchoolAssignmentsInGame`, `FeatureFriendsEnabled` | Thuần, test bảng |
| application | Query `Me.GetMyPermissions` (thêm `feature_flags` qua port `FeatureValues`) · Command `FeatureFlags.Put` (có sẵn) | Permission `platform.feature_flag.write` (ghi, có sẵn) |
| infrastructure | `featuretoggle.Source.Features` (cache Valkey chung khóa `ew:fg:*`, mục cũ thiếu giá trị feature coi như miss) · `BootstrapReader` áp mặc định · migration seed | |
| presentation | `getMyPermissions`, `putFeatureFlag`, `listFeatureFlags`, bootstrap (có sẵn) | Binary `core-api` |

### Tích hợp và phụ thuộc

- Feature phụ thuộc: F015, F055, F057, F059, F062, F064, F096, F112, F135 · Facade gọi: không · Event phát: `platform_settings.changed` (có sẵn, owner F015), `audit.recorded` (có sẵn) · tiêu thụ: không.

### Bảo mật, tenant, idempotency, audit

- Permission `platform.feature_flag.write` (ghi) · `TenantScope` của phiên cho bootstrap/`getMyPermissions` · `PUT` + `If-Match` (idempotent, không cần `Idempotency-Key` — F015) · audit `feature_flag.updated`.

### Quan sát

- Không log mới ở mức INFO; span có sẵn `identity.query.GetMyPermissions`, `identity.command.PutFeatureFlag`; lỗi cache ghi WARN như hiện tại.

## Complexity Tracking

> Không có ⚠️.

| Vi phạm | Vì sao cần | Phương án đơn giản hơn bị loại vì |
|---|---|---|
| — | — | — |
