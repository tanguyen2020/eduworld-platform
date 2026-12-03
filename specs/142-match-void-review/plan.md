# Implementation Plan: F142 — Xử lý vi phạm thi đấu: hàng đợi xem xét, vô hiệu trận, tính lại chuỗi rating

**Branch**: `142-match-void-review` · **Date**: 2026-12-03 · **Spec**: [spec.md](spec.md)

## Summary

Module `competition` thêm aggregate `IntegrityReview` và `MatchVoid`. Command `OpenReviewFromSignals` gom `competition.integrity_signals` thành mục hàng đợi theo `integrity_review_min_score`, chạy trong cùng transaction ghi kết quả trận (`RecordResult` của F105) và trong transaction ghi tín hiệu đến sau khi trận đã có kết quả; không đường nào khác ngoài `ApproveMatchVoid` áp hệ quả. Bốn command `CreateMatchVoid`, `ApproveMatchVoid` (người thứ hai), `RejectMatchVoid`, `DismissIntegrityReview` chạy dưới `/api/v1/game-admin/*` với quyền platform-only, `Idempotency-Key`, audit. `ApproveMatchVoid` trong một transaction ghi bút toán bù Competition Points, tạo `rating_recomputes`, ghi chú bracket, outbox `match.voided`. Consumer `competition.match_void_effects` tính lại chuỗi Glicko-2 bằng hàm thuần `ranking.Replay` (dùng lại `glicko2.Update` của F106), khóa dòng `ratings`, phát `rating.recomputed`, và cập nhật leaderboard kỳ còn mở. Module game (consumer `game.match_void_compensation`) ghi bút toán bù XP/điểm mùa/điểm sự kiện và cung cấp facade đọc `getMatchVoidCompensation`; module chat (consumer `chat.notify_match_void`) tạo thông báo trung tính. Portal thêm màn "Vi phạm thi đấu" ở workspace A.

## Technical Context

| Mục | Giá trị |
|---|---|
| Language/Version | Go ≥ 1.24 / TypeScript (React 18, Vite) / GDScript (Godot 4.x, chỉ khóa dịch + đọc trường) |
| Primary Dependencies | chi, ent, Atlas, oapi-codegen, nats.go, go-redis; `src/backend/pkg/{entx,authz,tenancy,outbox,idempotency,modcall,clock,httpx}` · Ant Design 5 + Pro, TanStack Query, `packages/ops-ui` · GdUnit4 |
| Storage | PostgreSQL `eduworld_competition` (bảng mới data-model §1), `eduworld_game` (`match_void_compensations`, CHECK ledger), `eduworld_chat` (CHECK `notifications.kind`); Valkey sorted set leaderboard (tạm, dựng lại được — ADR-0004) |
| Testing | go test (unit `ranking.Replay` + property test 200 chuỗi ngẫu nhiên so với Glicko-2 chạy lại), testcontainers (PostgreSQL, NATS, Valkey; đồng hồ giả), facade test game ↔ competition, test kiến trúc; Vitest + MOCK backend test-only, Playwright + axe khi có compose; GdUnit4 cho khóa dịch/nhãn |
| Target Platform | Linux container: module competition trong `core-api` (HTTP) + `worker-events` (consumer) + `worker-jobs` (job quét lại); module game, chat trong `worker-events`; trình duyệt (portal) |
| Project Type | backend module (3 module) + web app (portal workspace A) |
| Performance Goals | Duyệt ≤ 400 ms p95 ([SYSTEM_ARCHITECTURE §7](../../docs/06-architecture/SYSTEM_ARCHITECTURE.md#7-non-functional-baseline), REST ghi); mọi khóa rating của một vô hiệu tính lại ≤ 60 s p95 (chuỗi ≤ 500 trận/mùa/khóa: replay < 50 ms) |
| Constraints | AGENTS R5, R7, R8, R10, R14, R16, R20, R21, R26–R29, R32 · ADR-0018, ADR-0027, ADR-0028, ADR-0049, ADR-0074, ADR-0089, ADR-0109 |
| Scale/Scope | Pilot: vài mục/tuần; mỗi trận ≤ 40 người tham gia (Timed Quiz — không rated); team battle ≤ 8 |

## Constitution Check

*GATE: phải đạt trước Phase 0 và kiểm lại sau Phase 1.* Câu hỏi gate ở [constitution](../../.specify/memory/constitution.md).

| Điều | Kết quả | Ghi chú |
|---|---|---|
| I Spec trước, code sau | ✅ | Spec Ready từ OQ-26 Answered + ADR-0109; delta contract nháp ở [contracts/](contracts/README.md), áp ở Phase 2 trước code |
| II Ranh giới module, Clean Architecture + CQRS | ✅ | Module competition sở hữu; game/chat chỉ phản ứng qua event `match.voided` (R29); facade đọc `game.getMatchVoidCompensation` (`x-allowed-callers: [competition]`); learning không liên quan. Command trong `application/command` dùng `UnitOfWork` + outbox; query trong `application/query` đọc qua `port/read`; không mediator |
| III Cô lập tenant, an toàn dữ liệu | ✅ | Bảng mới T/TA có `tenant_id` + RLS; liên tenant chỉ list của System Admin qua `CrossTenantScope` `system_admin_cross_tenant` (không reason mới — ADR-0089); job quét lại dùng `platform_job` rồi chạy từng việc trong `TenantScope` của nó; chỉ append (R21), không sửa `rating_changes`/ledger/snapshot/bracket |
| IV Server-authoritative | ✅ | Tín hiệu, kết quả, rating, điểm do server; client portal không gửi số nào; không trường `score`/`xp`/`rating` trong request (R5); tính lại dùng dữ liệu đã ghi lúc trận |
| V Xác thực, phân quyền | ✅ | Gateway nội bộ + `azp = eduworld-portal` + role platform (guard `platform_role`); `authz.Require(competition.integrity.read / competition.match.void)` đầu mỗi use case; quyền platform-only (`platformOnlyCodes`, trigger DB); four-eyes ở use case + CHECK DB |
| VI An toàn trẻ em | ✅ | Không phạt bằng thuật toán; thông báo trung tính giống nhau cho mọi người tham gia, không từ "gian lận", không tên, không push; bracket học sinh không có dấu hiệu; không giảm level/bậc, không thu hồi thưởng (R16, R19) |
| VII Một nguồn sự thật, cấu hình | ✅ | Quy trình ở ANTI_CHEAT §9.1, hệ quả ở COMPETITION_SYSTEM §7.5; tham số `integrity_review_min_score`, `match_void_window_days` đọc từ Ranking Rules version (khóa `integrity.*`), mặc định ở CONFIG_DEFAULTS |
| VIII UI tách logic, token | ✅ | Portal chỉ hiển thị và gọi API; quyết định ở backend; Ant Design + token `design/admin-tokens`; chuỗi qua file dịch; Godot chỉ đọc `result_adjusted` và khóa dịch |
| IX Test có bằng chứng | ✅ | Mỗi `F142-AC-*` có task test viết trước (bảng ở tasks.md); property test thuật toán; test tenant isolation + authorization cho 9 operation và facade |

## Project Structure

### Documentation (feature này)

```text
specs/142-match-void-review/
├── spec.md
├── plan.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── README.md
│   ├── game-admin.openapi.yaml        # nháp delta /game-admin/*
│   ├── game.internal.openapi.yaml     # nháp delta facade game
│   └── events/{match.voided,rating.recomputed}.v1.schema.json
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository)

```text
src/backend/modules/competition/
├── module.go                                   # đăng ký route game-admin, consumer, job
├── ent/schema/integrity_review.go, match_void.go, rating_recompute.go,
│   rating_recompute_step.go, bracket_node_annotation.go
├── migrations/<ts>_f142_match_void.sql         # bảng mới, CHECK ledger/contributions, RLS, GRANT
├── internal/domain/integrity/                  # IntegrityReview, MatchVoid (invariant four-eyes, cửa sổ, trạng thái)
├── internal/domain/ranking/replay.go           # Replay(start, steps, rules) thuần, dùng glicko2.Update
├── internal/application/command/matchvoid.go   # CreateMatchVoid, ApproveMatchVoid, RejectMatchVoid,
│                                               # CreateIntegrityReview, DismissIntegrityReview, OpenReviewFromSignals,
│                                               # RecomputeRatingChain
├── internal/application/query/integrity.go     # ListIntegrityReviews, GetIntegrityReview, ListMatchVoids, GetMatchVoid
├── internal/application/port/{write,read}/integrity.go
├── internal/infrastructure/persistence/{write,read}/integrity.go
├── internal/infrastructure/modules/game_compensation.go   # adapter facade game qua pkg/modcall
├── internal/presentation/http/gameadmin_integrity.go
├── internal/presentation/consumer/{integrity_review.go, match_void_effects.go}
├── internal/presentation/job/rating_recompute_retry.go
└── tests/{unit,integration,facade}/
src/backend/modules/game/
├── internal/presentation/consumer/match_void_compensation.go
├── internal/application/command/match_void_compensation.go
├── internal/presentation/facade/match_void.go  # getMatchVoidCompensation
└── migrations/<ts>_f142_match_void_compensation.sql
src/backend/modules/chat/
├── internal/presentation/consumer/notify_match_void.go
└── migrations/<ts>_f142_notification_kind.sql
src/backend/pkg/authz/catalog.go                # 2 permission platform-only + seed system_admin
src/cms/frontend/apps/portal/src/workspaces/game-ops/integrity/   # màn "Vi phạm thi đấu" (lazy chunk game-ops)
src/game/                                       # khóa dịch ui.notification.match_result_adjusted, nhãn lịch sử trận
```

**Structure Decision**: Một feature chạm 3 module vì hệ quả là phản ứng của từng module trên dữ liệu của chính nó (R13: không ghi DB module khác). Competition giữ mọi quyết định và trạng thái; game/chat chỉ có consumer idempotent + một facade đọc. Thứ tự triển khai theo AGENTS §3 bước 3: module nhận (game facade + consumer, chat consumer) sau contract, rồi competition.

## Phase 0: Research

Không cần `research.md`: quyết định đã ở ADR-0109 (thủ công, four-eyes, replay không lan truyền, bút toán bù, kỳ đóng giữ nguyên, bracket chỉ ghi chú). Điểm kỹ thuật chốt trong plan:

- **Replay xác định:** chuỗi lấy từ `rating_changes` của học sinh trong khóa, sắp theo `match_results.ended_at` rồi `match_id`; đối thủ từ `rating_changes.before` của đối thủ cùng trận (đã ghi lúc trận). Số bước "no games" giữa hai trận = số lần job RD hằng tuần (F106, lịch cố định ICT) chạy trong khoảng mà học sinh không có trận — hàm `ranking.IdleSteps(prevEnd, nextStart, schedule)`; sau trận cuối áp tới `now`.
- **Đồng thời:** `RecomputeRatingChain` mở transaction, `SELECT … FOR UPDATE` dòng `ratings` của khóa (cùng khóa mà `ApplyMatchRating` của F106 lấy), đọc chuỗi, replay, ghi steps + `ratings` + outbox `rating.recomputed`. Trận mới đến chờ khóa rồi áp lên giá trị mới.
- **Không hoàn trần ngày:** bút toán bù Points không đụng counter trần ngày (F106).
- **Kỳ bảng:** bút toán bù mang `day_key` của trận gốc; consumer leaderboard dùng lại đường `competition_points.awarded` → `ZINCRBY` âm chỉ cho key kỳ còn tồn tại và chưa đóng; job rebuild đọc ledger theo `day_key` nên tự khớp.

## Phase 1: Design & Contracts

- **Data model** → [data-model.md](data-model.md)
- **Contracts** → [contracts/README.md](contracts/README.md)
- **Quickstart** (cách chạy và kiểm) → [quickstart.md](quickstart.md)

### Module và tầng

| Tầng | Thành phần | Ghi chú |
|---|---|---|
| domain | `integrity.Review` (mở/gắn tín hiệu/đóng), `integrity.MatchVoid` (đề xuất, `Approve(by)` từ chối khi `by == requested_by`, kiểm cửa sổ `Voidable(now, endedAt, seasonActive, window)`), `ranking.Replay`, `ranking.IdleSteps` | Thuần, chỉ thư viện chuẩn + `pkg` thuần |
| application | Command `OpenReviewFromSignals`, `CreateIntegrityReview`, `DismissIntegrityReview`, `CreateMatchVoid`, `ApproveMatchVoid`, `RejectMatchVoid`, `RecomputeRatingChain`, `ApplyVoidToLeaderboards` · Query `ListIntegrityReviews`, `GetIntegrityReview`, `ListMatchVoids`, `GetMatchVoid` | Permission `competition.integrity.read` (query), `competition.match.void` (command HTTP); command từ consumer chạy với principal hệ thống |
| infrastructure | Repo ent (write/read), adapter facade game (`modcall`, timeout 2 s, không retry vì chỉ đọc lỗi → `unavailable`), publisher outbox, đọc Ranking Rules version (F108) | |
| presentation | Handler 9 operation `game-admin` · hook `OpenReviewFromSignals` gọi từ `RecordResult` và `InsertSignal` (cùng transaction, cùng module) · consumer `competition.match_void_effects` (`match.voided`) · job `rating-recompute-retry` (mỗi phút, `worker-jobs`) · facade game `getMatchVoidCompensation` · consumer game `game.match_void_compensation`, chat `chat.notify_match_void` | `core-api` / `worker-events` / `worker-jobs` |

### Tích hợp và phụ thuộc

- Feature phụ thuộc: F105 (`matches`, `match_results`, `integrity_signals`, outbox `match.completed`), F106 (`ratings`, `rating_changes`, `glicko2.Update`, ledger Points, leaderboard, job RD), F107 (`bracket_nodes`, `getTournamentBracket`), F074 (`xp_ledger`, `xp.awarded`); dùng thêm F077 (ledger điểm mùa/sự kiện), F108 (Ranking Rules schema), F123 (hộp thông báo), F078/F079 (khung workspace A).
- Facade gọi: `game.getMatchVoidCompensation` (R29). Event phát: `match.voided`, `rating.recomputed`, `competition_points.awarded` (bù), `xp.awarded` (bù, module game). Event tiêu thụ: `match.voided` (competition, game, chat).

### Bảo mật, tenant, idempotency, audit

- Permission `competition.integrity.read`, `competition.match.void` (platform-only, chỉ seed cho `system_admin`); guard `platform_role` của route `/game-admin/*`.
- List: `CrossTenantScope` (`tenant_ids` hoặc mọi tenant, lý do `system_admin_cross_tenant`, audit `cross_tenant.accessed`, metric bypass). Detail/ghi: `TenantScope` = `X-Tenant-Id`; tài nguyên khác tenant → 404.
- `Idempotency-Key` cho 5 lệnh ghi (`pkg/idempotency`); unique partial index bảo đảm một đề xuất mở / một vô hiệu duyệt mỗi trận.
- Audit action: `integrity_review.opened` (thủ công), `integrity_review.dismissed`, `match_void.requested`, `match_void.approved`, `match_void.rejected`, `rating.recomputed` (hệ thống) — `reason_note`/`decision_note` chỉ trong audit (không log INFO, R14).

### Quan sát

- Log: chỉ id (`void_id`, `match_id`, `review_id`), không ghi chú, không câu trả lời.
- Metric: `eduworld_matches_voided_total{mode}` (tăng ở `ApproveMatchVoid` sau commit), `eduworld_integrity_reviews_open` (gauge theo `mode`), `eduworld_rating_recompute_duration_seconds`, `eduworld_rating_recompute_failed_total` — đăng ký ở MONITORING §3 cùng MR; alert `CompetitionRatingRecomputeFailed` (có việc `failed` sau 10 lần) ở MONITORING §5.
- Span: `competition.command.ApproveMatchVoid`, `competition.command.RecomputeRatingChain`, `modcall game.getMatchVoidCompensation`, consumer span theo event.

## Complexity Tracking

> Không có vi phạm Constitution Check.

| Vi phạm | Vì sao cần | Phương án đơn giản hơn bị loại vì |
|---|---|---|
| — | — | — |
