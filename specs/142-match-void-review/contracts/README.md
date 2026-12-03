# Contracts: F142 — Xử lý vi phạm thi đấu: hàng đợi xem xét, vô hiệu trận, tính lại chuỗi rating

**Spec**: [../spec.md](../spec.md) · **Plan**: [../plan.md](../plan.md)

Contract nguồn vẫn ở `specs/openapi`, `specs/asyncapi`, `specs/schemas`, `specs/events`. Thư mục này giữ **bản nháp delta** đã lint được (mọi string có `maxLength` — R28) để review trước khi áp ở Phase 2 của [tasks.md](../tasks.md):

| File nháp | Áp vào (task) |
|---|---|
| [game-admin.openapi.yaml](game-admin.openapi.yaml) | `specs/openapi/eduworld-api.v1.yaml` → `competition.v1.yaml` (split), T005 |
| [game.internal.openapi.yaml](game.internal.openapi.yaml) | `specs/openapi/modules/game.internal.v1.yaml`, T006 |
| [events/match.voided.v1.schema.json](events/match.voided.v1.schema.json), [events/rating.recomputed.v1.schema.json](events/rating.recomputed.v1.schema.json) | `specs/events/payloads/competition/`, T007 |

## 1. API (OpenAPI)

Spec: `specs/openapi/eduworld-api.v1.yaml` (tag `game-admin`, `x-service: competition`, `x-internal: true`, security `keycloakAdminBearer`, chỉ gateway nội bộ). Mọi operation dưới `/game-admin` có `x-portal-action` (ADR-0090).

| operationId | Method + path | Spec | Permission | Trạng thái |
|---|---|---|---|---|
| `listIntegrityReviews` | `GET /api/v1/game-admin/integrity-reviews?tenant_ids=&status=&mode=&limit=&cursor=` | nháp `game-admin.openapi.yaml` | `competition.integrity.read` · `action.game_ops.integrity.view` | Cần thêm |
| `createIntegrityReview` | `POST /api/v1/game-admin/integrity-reviews` (`X-Tenant-Id`, `Idempotency-Key`) | nháp | `competition.match.void` · `action.game_ops.integrity.void` | Cần thêm |
| `getIntegrityReview` | `GET /api/v1/game-admin/integrity-reviews/{review_id}` (`X-Tenant-Id`) | nháp | `competition.integrity.read` · `action.game_ops.integrity.view` | Cần thêm |
| `dismissIntegrityReview` | `POST /api/v1/game-admin/integrity-reviews/{review_id}:dismiss` | nháp | `competition.match.void` · `action.game_ops.integrity.void` | Cần thêm |
| `listMatchVoids` | `GET /api/v1/game-admin/match-voids?tenant_ids=&status=&match_id=&limit=&cursor=` | nháp | `competition.integrity.read` · `action.game_ops.integrity.view` | Cần thêm |
| `createMatchVoid` | `POST /api/v1/game-admin/match-voids` (`202 pending_approval`) | nháp | `competition.match.void` · `action.game_ops.integrity.void` | Cần thêm |
| `getMatchVoid` | `GET /api/v1/game-admin/match-voids/{void_id}` | nháp | `competition.integrity.read` · `action.game_ops.integrity.view` | Cần thêm |
| `approveMatchVoid` | `POST /api/v1/game-admin/match-voids/{void_id}:approve` (người thứ hai) | nháp | `competition.match.void` · `action.game_ops.integrity.void` | Cần thêm |
| `rejectMatchVoid` | `POST /api/v1/game-admin/match-voids/{void_id}:reject` (người thứ hai) | nháp | `competition.match.void` · `action.game_ops.integrity.void` | Cần thêm |
| `listMyMatches`, `getMatch` | `GET /api/v1/competition/matches?student=me`, `/matches/{match_id}` | `competition.v1.yaml` | học sinh (`game_player`) | Cần sửa — thêm `result_adjusted` (schema `MatchSummaryDelta` trong nháp) |
| `getTournamentBracket` | `GET /api/v1/competition/tournaments/{id}/bracket` | `competition.v1.yaml` | người tổ chức / System Admin / học sinh | Cần sửa — `annotations[]` (`BracketNodeAnnotation`) chỉ cho portal, học sinh không có |

Mã lỗi mới (đăng ký ở [API_DESIGN §4.1](../../../docs/07-backend/API_DESIGN.md) và enum `ProblemCode`, T005): `409 MATCH_VOID_EXISTS`, `422 MATCH_NOT_VOIDABLE`, `422 MATCH_VOID_WINDOW_CLOSED`. Dùng lại: `403 PERMISSION_DENIED`, `404 NOT_FOUND`, `409 CONFLICT`, `409 IDEMPOTENCY_KEY_REUSED`, `422 INVALID_STATE_TRANSITION`, `422 VALIDATION_FAILED`.

## 2. Facade giữa module (spec internal)

| operationId | Module gọi → module nhận | Spec | `x-allowed-callers` · `x-context-required` | Trạng thái |
|---|---|---|---|---|
| `getMatchVoidCompensation` | competition → game (đọc trạng thái bút toán bù cho `getMatchVoid`) | nháp `game.internal.openapi.yaml` → `game.internal.v1.yaml` | `[competition]` · `[tenant_scope]` | Cần thêm |
| — | competition → learning | — | — | Không có (cố ý: learning record không đổi, ADR-0109 mục 10) |

## 3. Realtime (AsyncAPI)

| Message | Hướng | Trạng thái |
|---|---|---|
| `competition.tier.updated` (chỉ tier, không số rating) | server → client, sau `rating.recomputed` | Có sẵn (F106) — dùng lại |
| `notification.item.created` (`kind = match_result_adjusted`) | server → client | Cần sửa — thêm giá trị enum `NotificationKind` (§5) |

## 4. Event (NATS)

| Event | Phát / Tiêu thụ | Payload schema | Trạng thái |
|---|---|---|---|
| `match.voided` | Phát (module competition, cùng transaction duyệt) | `specs/events/payloads/competition/match.voided.v1.schema.json` (nháp `events/match.voided.v1.schema.json`) | Cần thêm |
| `rating.recomputed` | Phát (module competition, consumer `competition.match_void_effects`) | `specs/events/payloads/competition/rating.recomputed.v1.schema.json` (nháp `events/rating.recomputed.v1.schema.json`) | Cần thêm |
| `competition_points.awarded` | Phát (module competition; owner F106) — bút toán bù | `specs/events/payloads/competition/competition_points.awarded.v1.schema.json` | Cần sửa — `source_type` thêm `match_void` (cộng thêm giá trị, consumer LDB/ANA chấp nhận) |
| `xp.awarded` | Phát (module game; owner F074) — bút toán bù XP âm | `specs/events/payloads/game/xp.awarded.v1.schema.json` | Cần sửa — `source_type` thêm `match_void`; consumer `competition.leaderboard_xp` áp bút toán bù `match_void` (hiện bỏ mọi bút toán bù) |
| `match.completed` | Tiêu thụ (F105) — chỉ đọc `event_id` lưu lại để điền `completed_event_id` | `specs/events/payloads/competition/match.completed.v1.schema.json` | Có sẵn |

## 5. JSON Schema nội dung

| Schema | Dùng để | Trạng thái |
|---|---|---|
| `specs/schemas/ranking-rules.schema.json` | Khóa `integrity.review_min_score` (`integrity_review_min_score`), `integrity.void_window_days` (`match_void_window_days`, 1–90) — vắng thì dùng mặc định CONFIG_DEFAULTS | Cần sửa (F108 sở hữu schema; F142 thêm khóa, seed `seed/competition` cập nhật) |
| `specs/schemas/common/enums.schema.json` (`NotificationKind`) + `chat.v1.yaml`, `eduworld-realtime.v1.yaml` | Thêm `match_result_adjusted`; `NotificationAction.kind` mô tả thêm `open_match_history` (id = `match_id`) | Cần sửa (`check-enums`) |

## 6. Delta cần thực hiện

- **OpenAPI public (bundle):** 9 operation `/game-admin/integrity-reviews*`, `/game-admin/match-voids*` theo nháp; `MatchSummary`/`MatchDetail` thêm `result_adjusted` (boolean, bắt buộc, mặc định `false`); `BracketNode.annotations[]` chỉ trong response portal; 3 mã lỗi mới vào `ProblemCode` + API_DESIGN §4.1. Request body không có trường `score`/`xp`/`is_correct`/`rating` (`check-client-authoritative`).
- **Portal catalog** (`specs/portal/menu-catalog.yaml`, ADR-0090): menu `menu.game_ops.integrity` (path `/game-ops/integrity`, nhãn "Vi phạm thi đấu", `can_disable: true`, quyền `competition.integrity.read`, `competition.match.void`); action `action.game_ops.integrity.view` (`listIntegrityReviews`, `getIntegrityReview`, `listMatchVoids`, `getMatchVoid`; quyền `competition.integrity.read`) và `action.game_ops.integrity.void` (`createIntegrityReview`, `dismissIntegrityReview`, `createMatchVoid`, `approveMatchVoid`, `rejectMatchVoid`; quyền `competition.match.void`); `check-portal-catalog` xanh.
- **Permission catalog** (ADMIN_PORTAL §2.2/§2.3 + `src/backend/pkg/authz/catalog.go` cùng MR, `TestCatalogMatchesAdminPortalDoc`): `competition.integrity.read`, `competition.match.void` — `platformOnlyCodes`, seed vào role `system_admin`; trigger DB chặn gán cho role tenant.
- **Spec internal game:** `getMatchVoidCompensation` theo nháp (`x-allowed-callers: [competition]`, `x-context-required: [tenant_scope]`), có ví dụ cho facade test bên nhận.
- **Event:** hai schema mới theo nháp; `competition_points.awarded.source_type` + `match_void`; `xp.awarded.source_type` + `match_void`; catalog EVENT_DESIGN §4.8 đã có dòng `match.voided`, `rating.recomputed` (2026-12-03).
- **JSON Schema:** `ranking-rules.schema.json` khóa `integrity`; `NotificationKind` + `match_result_adjusted`.
- **Tài liệu khi áp:** DATABASE_DESIGN §2.10/§2.16 (bảng mới, CHECK mới — data-model §1), API_DESIGN §9.13 (route game-admin) và §4.1, ADMIN_PORTAL §2.2/§2.3/§3.4 + sitemap §10, SOCIAL_SYSTEM §8 (loại thông báo), CHAT_SYSTEM §10 (consumer `chat.notify_match_void`), MONITORING §5 (alert `CompetitionRatingRecomputeFailed`).
