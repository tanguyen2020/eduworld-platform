# Tasks: F142 — Xử lý vi phạm thi đấu: hàng đợi xem xét, vô hiệu trận, tính lại chuỗi rating

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

## Phase 1: Setup

- [x] T001 Seed tài khoản `sa.admin2` (System Admin thứ hai) và học sinh `hs.em.7a` nếu thiếu; fixture đồng hồ giả + dựng chuỗi trận rated nhiều tuần cho test — file: `seed/identity/`, `src/backend/modules/competition/tests/integration/f142_env_test.go` — **Bằng chứng (2026-12-04):** `sa.admin2` đã có trong seed identity (không thêm); fixture đồng hồ giả + chuỗi trận rated nhiều tuần: `f142_env_test.go` (`setupVoid`, `playedMatch`, `signal`, `propose`/`approve`, `effects`). **Quyết định [Confirmed — owner "chốt hết", 2026-12-04]:** không thêm seed `hs.em.7a`, quickstart dùng tài khoản có sẵn. Kiểm trên stack thật: `hs.dung.7a` (khối 7, dải `b6_7`) và `hs.khanh.8a` (khối 8, dải `b8_9`) **không ghép được** trận 1v1 ranked (H1, `GradeCompatible`), và seed chỉ có câu thi đấu Toán khối 3 (trận khối 6–9 → `plan_failure`) — quickstart §1 ghi rõ; lượt chạy thật dùng bot tổng hợp tenant `common` `lb.f142.001`–`003` (khối 3, R17)
- [x] T002 [P] Khung thư mục package `internal/domain/integrity`, `internal/presentation/http/gameadmin_integrity.go` (rỗng, có build tag test) và route portal `/game-ops/integrity` (placeholder lazy chunk) — file: `src/backend/modules/competition/internal/`, `src/cms/frontend/apps/portal/src/workspaces/game-ops/integrity/` — **Bằng chứng (2026-12-04):** package `internal/domain/integrity/`, `internal/presentation/http/gameadmin_integrity.go` (đầy đủ, không còn khung rỗng), route portal `/game-ops/integrity` lazy chunk (`LazyIntegrityPage` trong `workspaces/game-ops/index.tsx`)

## Phase 2: Foundational (chặn mọi user story)

- [x] T003 Permission `competition.integrity.read`, `competition.match.void` vào catalog (platform-only qua `platformOnlyCodes`), seed role `system_admin`, trigger DB chặn role tenant; ADMIN_PORTAL §2.2/§2.3 cùng MR (`TestCatalogMatchesAdminPortalDoc`) — file: `src/backend/pkg/authz/catalog.go`, `src/backend/modules/identity/migrations/`, `docs/04-admin-portal/ADMIN_PORTAL.md` — kiểm: `make test MOD=identity`, `go test ./src/backend/pkg/authz/...` — **Bằng chứng (2026-12-04):** `competition.integrity.read`, `competition.match.void` trong `pkg/authz/catalog.go` (platform-only, chỉ `system_admin`); trigger identity kiểm `scope_kind` đồng bộ từ catalog nên không cần migration mới; ADMIN_PORTAL §2.2/§2.3; `TestF142IntegrityPermissionsPlatformOnly` + `TestCatalogMatchesAdminPortalDoc` pass
- [x] T004 Portal catalog: menu `menu.game_ops.integrity`, action `action.game_ops.integrity.view` / `.void` theo [contracts §6](contracts/README.md#6-delta-cần-thực-hiện) — file: `specs/portal/menu-catalog.yaml` — kiểm: `node scripts/specs/check-portal-catalog.mjs` — **Bằng chứng (2026-12-04):** `specs/portal/menu-catalog.yaml` (`menu.game_ops.integrity`, `action.game_ops.integrity.view`/`.void`); `check-portal-catalog` 0 lỗi; `menu-catalog.ts` sinh lại
- [x] T005 Áp nháp [game-admin.openapi.yaml](contracts/game-admin.openapi.yaml) vào bundle (9 operation, `x-portal-action`), thêm `result_adjusted` vào `MatchSummary`/`MatchDetail`, `annotations[]` portal-only vào bracket, 3 mã lỗi vào `ProblemCode` + API_DESIGN §4.1 và route vào API_DESIGN §9.13; split — file: `specs/openapi/eduworld-api.v1.yaml`, `specs/openapi/modules/competition.v1.yaml`, `docs/07-backend/API_DESIGN.md` — kiểm: `make specs-lint`, `node scripts/openapi/split-public.mjs --check`, `make gen MOD=competition` — **Bằng chứng (2026-12-04):** 9 operation `/game-admin/integrity-reviews…`, `/game-admin/match-voids…` (`x-portal-action`) trong bundle + split `competition.v1.yaml`; `result_adjusted` ở `MatchSummary`/`MatchDetail`; `annotations[]` portal-only ở bracket; `MATCH_VOID_EXISTS`, `MATCH_NOT_VOIDABLE`, `MATCH_VOID_WINDOW_CLOSED` (`codes_gen.go`, API_DESIGN §4.1); route API_DESIGN §9.13b; Spectral, maxlength, split-public --check, check-problem-codes xanh
- [x] T006 Áp nháp [game.internal.openapi.yaml](contracts/game.internal.openapi.yaml) (`getMatchVoidCompensation`, `x-allowed-callers: [competition]`) — file: `specs/openapi/modules/game.internal.v1.yaml` — kiểm: `make gen MOD=game`, `make arch-check` — **Bằng chứng (2026-12-04):** `getMatchVoidCompensation` (`x-allowed-callers: [competition]`) trong `game.internal.v1.yaml`; `facade_gen.go`, `allowed_callers_gen.go` sinh lại; archgen 0 vi phạm, allowedcallers --check rc=0
- [x] T007 Event: chép [match.voided](contracts/events/match.voided.v1.schema.json), [rating.recomputed](contracts/events/rating.recomputed.v1.schema.json) vào `specs/events/payloads/competition/`; `competition_points.awarded.source_type` + `match_void`; `xp.awarded.source_type` + `match_void`; `NotificationKind` + `match_result_adjusted` (enums, chat.v1, AsyncAPI); `ranking-rules.schema.json` khóa `integrity` — file: `specs/events/payloads/`, `specs/schemas/` — kiểm: `node scripts/specs/validate-schemas.mjs`, `node scripts/specs/check-enums.mjs`, `node scripts/specs/check-cross-features.mjs` — **Bằng chứng (2026-12-04):** `match.voided.v1`, `rating.recomputed.v1` trong `specs/events/payloads/competition/`; `competition_points.awarded`/`xp.awarded` + `match_void`; `NotificationKind` + `match_result_adjusted` (enums, chat.v1, AsyncAPI); khóa `integrity` trong `ranking-rules.schema.json`; validate-schemas, check-enums, check-cross-features 0 lỗi
- [x] T008 ent schema + migration competition (5 bảng mới, CHECK `competition_point_ledger`, `leaderboard_contributions`, RLS, GRANT) và cập nhật DATABASE_DESIGN — file: `src/backend/modules/competition/ent/schema/`, `src/backend/modules/competition/migrations/`, `docs/07-backend/DATABASE_DESIGN.md` — kiểm: `make migrate-diff MOD=competition name=f142_match_void`, `make migrate-lint MOD=competition` — **Bằng chứng (2026-12-04):** ent `MatchResult.completed_event_id` + migration `20270205000142_f142_match_void.sql` (5 bảng `integrity_reviews`, `match_voids`, `rating_recomputes`, `rating_recompute_steps`, `bracket_node_annotations`; CHECK ledger `match_void`/`void`, contributions `xp_void`; RLS; GRANT/REVOKE); DATABASE_DESIGN cập nhật; `migrate-lint.sh competition` ok (atlas.sum hợp lệ, 15 migration / 569 statement)
- [x] T009 [P] Migration game (`match_void_compensations`, CHECK `xp_ledger.source_type`, nguồn điểm `match.voided`) và chat (CHECK `notifications.kind`) — file: `src/backend/modules/game/migrations/`, `src/backend/modules/chat/migrations/` — kiểm: `make migrate-lint MOD=game`, `make migrate-lint MOD=chat` — **Bằng chứng (2026-12-04):** `game/migrations/20270205000142_f142_match_void.sql` (`match_void_compensations`, CHECK `xp_ledger.source_type`), `chat/migrations/20270205000142_f142_match_void_notification.sql` (CHECK `notifications.kind`); `migrate-lint.sh game` ok (21 migration / 1001 statement), `migrate-lint.sh chat` ok (21 migration / 656 statement)

**Checkpoint**: contract, quyền, bảng sẵn sàng; các story có thể bắt đầu.

## Phase 3: User Story 1 — Tín hiệu tự động chỉ mở hàng đợi xem xét (Priority: P1) 🎯 MVP

**Goal**: mọi tín hiệu thành mục xem xét, không hệ quả tự động.

**Independent Test**: như spec.md User Story 1.

### Tests cho User Story 1

- [x] T010 [P] [US1] Test F142-AC-01: tín hiệu đạt `integrity_review_min_score` mở một mục; tín hiệu sau gắn vào; replay `RecordResult` không tạo mục thứ hai; rating/points/XP/bracket không đổi — file: `src/backend/modules/competition/tests/integration/f142_review_test.go` (`TestF142ReviewFromSignals`) — phải FAIL trước khi code — **Bằng chứng (2026-12-04):** `TestF142ReviewFromSignals` PASS (integration). Ghi chú trung thực: test viết sau code (các phiên trước), không chứng minh được bước FAIL-trước
- [x] T011 [P] [US1] Test kiến trúc F142-AC-02: chỉ `ApproveMatchVoid` ghi `match_voids.approved`, bút toán `match_void`, `rating_recomputes` (phân tích lời gọi repository write) — file: `src/backend/modules/competition/tests/arch/f142_void_paths_test.go` — **Bằng chứng (2026-12-04):** `tests/arch/f142_void_paths_test.go`: `TestF142OnlyApproveAppliesVoid` (đồ thị lời gọi AST: `InsertRecompute`, `InsertAnnotation`, bút toán `match_void`, `Approve` chỉ từ `ApproveVoid`), `TestF142VoidTablesWrittenByIntegrityStore` PASS
- [x] T012 [P] [US1] Test F142-AC-03, F142-AC-04, F142-AC-05: list keyset + `tenant_ids` + audit liên tenant; chi tiết không dữ liệu thô; mở thủ công, đóng có ghi chú, đóng lại `422` — file: `src/backend/modules/competition/tests/integration/f142_review_api_test.go` (`TestF142ReviewAPI`) — **Bằng chứng (2026-12-04):** `TestF142ReviewAPI` PASS (AC-03 keyset limit=2 + `tenant_ids` + audit `cross_tenant.accessed`; AC-04 dòng thời gian, tóm tắt evidence, nickname, 404 tenant B; AC-05 mở thủ công 201, mở lại 422, ghi chú ngắn `VALIDATION_FAILED`, đóng bởi sa2, đóng lại 422) · **Sửa 2026-12-04 (T047 live):** mở mục thứ hai cho trận đã có mục mở trả `409 CONFLICT` + `review_id` trong `detail` đúng contract (trước đó `422 INVALID_STATE_TRANSITION`); test đổi trước, `TestF142*` 10/10 PASS lại

### Implementation cho User Story 1

- [x] T013 [P] [US1] Domain `integrity.Review` (mở, gắn tín hiệu, đóng, trạng thái) + unit test — file: `src/backend/modules/competition/internal/domain/integrity/review.go` — **Bằng chứng (2026-12-04):** domain `integrity` (`Review` mở/gắn tín hiệu/đóng; gộp với `MatchVoid` trong `internal/domain/integrity/integrity.go` thay vì 2 file) + unit `TestF142ReviewLifecycle`, `TestF142ShouldOpen` PASS
- [x] T014 [US1] Command `OpenReviewFromSignals` gọi trong transaction `RecordResult` và `InsertSignal` (trận đã có kết quả); `CreateIntegrityReview`, `DismissIntegrityReview` (idempotency, audit) — file: `src/backend/modules/competition/internal/application/command/integrity.go` — **Bằng chứng (2026-12-04):** `command/integrity.go`: mở mục trong transaction `RecordResult`/`InsertSignal`, `CreateIntegrityReview`, `DismissIntegrityReview` (idempotency + audit)
- [x] T015 [US1] Query `ListIntegrityReviews` (keyset `(created_at, review_id)`, `CrossTenantScope`), `GetIntegrityReview` (dòng thời gian từ `match_results`/room log, tóm tắt evidence) — file: `src/backend/modules/competition/internal/application/query/integrity.go`, `internal/infrastructure/persistence/read/integrity.go` — **Bằng chứng (2026-12-04):** `query/integrity.go` + `persistence/integrity_read.go` (keyset `(created_at, review_id)`, `CrossTenantScope`/bypass có audit; dòng thời gian từ `match_results.summary`)
- [x] T016 [US1] Handler HTTP 4 operation review; đăng ký route trong `module.go` — file: `src/backend/modules/competition/internal/presentation/http/gameadmin_integrity.go`, `src/backend/modules/competition/module.go` — **Bằng chứng (2026-12-04):** `presentation/http/gameadmin_integrity.go` (`RegisterIntegrity`), đăng ký trong `module.go`; routematrix 626 operation 0 vấn đề

**Checkpoint**: hàng đợi chạy và kiểm độc lập được.

## Phase 4: User Story 2 — Vô hiệu trận thủ công, hai người duyệt (Priority: P1)

**Goal**: đề xuất/duyệt/từ chối an toàn, idempotent, có audit và metric.

**Independent Test**: như spec.md User Story 2.

### Tests cho User Story 2

- [x] T017 [P] [US2] Test F142-AC-06, F142-AC-07: tạo đề xuất `202`, `409 MATCH_VOID_EXISTS`, `422 MATCH_NOT_VOIDABLE` (bot, duel, unranked, cancelled), `422 MATCH_VOID_WINDOW_CLOSED` (đồng hồ giả, mùa ended) — file: `src/backend/modules/competition/tests/integration/f142_void_test.go` (`TestF142CreateVoid`) — **Bằng chứng (2026-12-04):** `TestF142CreateVoid` PASS (202, 409 `MATCH_VOID_EXISTS`, 422 `MATCH_NOT_VOIDABLE` bot/duel/unranked/cancelled, 404 tenant B, 422 `MATCH_VOID_WINDOW_CLOSED` +31 ngày và mùa `ended`)
- [x] T018 [P] [US2] Test F142-AC-08, F142-AC-09, F142-AC-13: duyệt một transaction (ledger bù, `rating_recomputes`, ghi chú bracket, outbox, audit), tự duyệt/tự từ chối `403`, đã xử lý `422`, từ chối không hệ quả, metric chỉ tăng khi duyệt — file: `src/backend/modules/competition/tests/integration/f142_void_test.go` (`TestF142ApproveReject`) — **Bằng chứng (2026-12-04):** `TestF142ApproveReject` PASS (tự duyệt/tự từ chối 403 + `authz.denied`; duyệt: điểm 0, 2 recompute `pending`, `match.voided` + `competition_points.awarded` `match_void`, metric +1; duyệt lại 422; từ chối không hệ quả, metric không đổi)
- [x] T019 [P] [US2] Test F142-AC-10: replay cùng key/body, khác body `409`, hai duyệt song song — file: `src/backend/modules/competition/tests/integration/f142_void_test.go` (`TestF142VoidIdempotency`) — **Bằng chứng (2026-12-04):** `TestF142VoidIdempotency` PASS (replay cùng body, 409 `IDEMPOTENCY_KEY_REUSED`, hai duyệt song song đúng một 200)
- [x] T020 [P] [US2] Test F142-AC-11, F142-AC-12: authz-matrix cho 9 operation (role tenant, `competition_admin`, `liveops`, `safety_moderator`, token game, gateway public), role tùy biến `422`, `X-Tenant-Id` lệch `404`, RLS repository — file: `src/backend/modules/competition/tests/integration/f142_authz_test.go` (`TestF142AuthzIsolation`), `src/backend/test/authzmatrix/` — **Bằng chứng (2026-12-04):** `TestF142AuthzIsolation` PASS (9 operation × school_admin, student, competition_admin, liveops, safety_moderator, game_designer, system_admin qua client game → 403; ẩn danh 401; `X-Tenant-Id` B → 404; repository tenant B nil; audit `authz.denied`); role tenant tùy biến bị từ chối: `TestF142IntegrityPermissionsPlatformOnly`; `test/authz/matrix_gen.json` sinh lại

### Implementation cho User Story 2

- [x] T021 [P] [US2] Domain `integrity.MatchVoid` (`Voidable`, `Approve(by)`, `Reject(by, note)`, four-eyes) + unit test — file: `src/backend/modules/competition/internal/domain/integrity/match_void.go` — **Bằng chứng (2026-12-04):** domain `MatchVoid` (`Voidable`, `Approve(by)`, `Reject(by, note)`, four-eyes) trong `integrity.go` + unit `TestF142VoidFourEyes`, `TestF142Voidable` PASS
- [x] T022 [US2] Command `CreateMatchVoid`, `ApproveMatchVoid` (một `UnitOfWork`: trạng thái, bút toán bù Points kẹp không âm với `day_key` trận gốc, `rating_recomputes` `pending`/`not_applicable`, `bracket_node_annotations`, outbox `match.voided` + `competition_points.awarded`, audit; metric sau commit), `RejectMatchVoid` — file: `src/backend/modules/competition/internal/application/command/matchvoid.go` — **Bằng chứng (2026-12-04):** `command/integrity.go` (`CreateMatchVoid`, `ApproveMatchVoid` một UnitOfWork: trạng thái, bút toán bù kẹp ≥ 0 theo `day_key` trận gốc, `rating_recomputes`, `bracket_node_annotations`, outbox, audit; metric sau commit; `RejectMatchVoid`)
- [x] T023 [US2] Query `ListMatchVoids`, `GetMatchVoid` (trạng thái hệ quả) + handler 5 operation; đọc tham số `integrity.*` từ Ranking Rules version hiệu lực — file: `src/backend/modules/competition/internal/application/query/integrity.go`, `internal/presentation/http/gameadmin_integrity.go` — **Bằng chứng (2026-12-04):** `query/integrity.go` (`ListMatchVoids`, `GetMatchVoid` + trạng thái hệ quả, facade game) + handler 5 operation; tham số `integrity.*` đọc từ Ranking Rules hiệu lực

**Checkpoint**: vô hiệu thủ công chạy end-to-end (chưa tính lại rating).

## Phase 5: User Story 3 — Tính lại chuỗi Game Rating (Priority: P1)

**Goal**: rating sau vô hiệu đúng Glicko-2, không lan truyền, không mất cập nhật.

**Independent Test**: như spec.md User Story 3.

### Tests cho User Story 3

- [x] T024 [P] [US3] Unit + property test F142-AC-14, F142-AC-16, F142-AC-18: `ranking.Replay` = Glicko-2 chạy lại (200 chuỗi ngẫu nhiên 3–40 trận, 1–3 trận vô hiệu, tuần nghỉ; sai số < 0.01), Team Battle đối thủ ảo, `IdleSteps` — file: `src/backend/modules/competition/internal/domain/ranking/replay_test.go` — **Bằng chứng (2026-12-04):** `tests/unit/rnk_replay_test.go` (đặt ở tests/unit theo quy ước module thay vì `domain/ranking/replay_test.go`): `TestF142ReplayProperty` (200 chuỗi ngẫu nhiên, sai số < 0.01), `TestF142ReplayTeamVirtualOpponent`, `TestF142IdleSteps` PASS
- [x] T025 [P] [US3] Integration F142-AC-14…18: chuỗi 5 trận vô hiệu trận 2 (giá trị, `games_played`, tier, `peak_tier_code`), `rating_changes` gốc không đổi, đối thủ không đổi, race với `match.completed`, giao lại event + job quét lại không ghi thêm, trận giải `not_applicable`, `rating.recomputed` một lần + `competition.tier.updated` chỉ tier — file: `src/backend/modules/competition/tests/integration/f142_recompute_test.go` (`TestF142RecomputeChain`) — **Bằng chứng (2026-12-04):** `TestF142RecomputeChain` PASS (chuỗi 5 trận vô hiệu trận 2 + trận chơi giữa lúc duyệt và tính lại; games a=5 b=3; bước cuối = rating; `rating_changes` gốc không đổi; đối thủ không đổi; 2 `rating.recomputed`; giao lại + `Retry` 0 ghi thêm; gauge đặt)

### Implementation cho User Story 3

- [x] T026 [P] [US3] Hàm thuần `ranking.Replay(start, steps, rules)` và `ranking.IdleSteps(prevEnd, nextStart, schedule)` dùng lại `glicko2.Update` — file: `src/backend/modules/competition/internal/domain/ranking/replay.go` — **Bằng chứng (2026-12-04):** `domain/ranking/replay.go` (`Replay`, `IdleSteps` dùng `glicko2.Update`)
- [x] T027 [US3] Command `RecomputeRatingChain` (khóa dòng `ratings`, đọc chuỗi qua `port/write`, ghi `rating_recompute_steps`, cập nhật `ratings`, outbox `rating.recomputed`); consumer `competition.match_void_effects` (worker-events, DLQ theo module); job `rating-recompute-retry` (worker-jobs, lùi dần, tối đa 10 lần) — file: `src/backend/modules/competition/internal/application/command/recompute.go`, `internal/presentation/consumer/match_void_effects.go`, `internal/presentation/job/rating_recompute_retry.go` — **Bằng chứng (2026-12-04):** `command/recompute.go` (`RecomputeRatingChain`, khóa dòng `ratings`, `rating_recompute_steps`, outbox `rating.recomputed`); consumer `competition.match_void_effects` (`consumer/match_void_effects.go`, đăng ký `module.go`); job `rating-recompute-retry` (`job/jobs.go`)
- [x] T028 [US3] Realtime: consumer RT đẩy `competition.tier.updated` khi nhận `rating.recomputed` (dùng đường của `rating.updated`) — file: `src/backend/modules/competition/internal/presentation/consumer/tier_push.go` — **Bằng chứng (2026-12-04):** đẩy `competition.tier.updated` (chỉ tier, khi tier đổi) sau commit trong `RecomputeRatingChain` qua `port.TierPush` — cùng đường của `rating.updated`, không thêm consumer `tier_push.go`

**Checkpoint**: rating tính lại đúng, kiểm độc lập được.

## Phase 6: User Story 4 — Bút toán bù điểm, XP và bảng xếp hạng (Priority: P2)

**Goal**: điểm/XP/điểm mùa bù đúng, kỳ đóng giữ nguyên, learning không đổi.

**Independent Test**: như spec.md User Story 4.

### Tests cho User Story 4

- [x] T029 [P] [US4] Test F142-AC-19, F142-AC-20: bút toán bù Points (âm tổng, kẹp 0, không hoàn trần, event `match_void`), kỳ mở đổi + `FLUSHALL` dựng lại cùng giá trị, snapshot kỳ đóng không đổi, bảng XP bạn bè áp `xp_void` — file: `src/backend/modules/competition/tests/integration/f142_leaderboard_test.go` (`TestF142LeaderboardCompensation`) — **Bằng chứng (2026-12-04):** `TestF142LeaderboardCompensation` PASS (snapshot kỳ đóng không đổi, bút toán bù = âm tổng + `day_key` trận gốc, kẹp 0, 2 event, kỳ mở giảm, `FLUSHALL` dựng lại cùng giá trị, bảng XP bạn bè `xp_void` 120−50=70 dedup)
- [x] T030 [P] [US4] Test F142-AC-21: consumer game bù XP/điểm mùa/điểm sự kiện, idempotent, level/bậc/mốc giữ, thưởng còn, không âm, `xp.awarded` âm — file: `src/backend/modules/game/tests/integration/f142_compensation_test.go` (`TestF142MatchVoidCompensation`) — **Bằng chứng (2026-12-04):** `TestF142MatchVoidCompensation` PASS (XP/điểm mùa/điểm sự kiện bù, binh kẹp 0, level/bậc/mốc/thưởng giữ, `xp.awarded` âm đúng schema, giao lại không ghi thêm, facade tenant B `pending`)
- [x] T031 [P] [US4] Test F142-AC-22: dữ liệu learning của trận trước/sau giống hệt; learning không có consumer `match.voided` (test kiến trúc đăng ký consumer) — file: `src/backend/modules/learning/tests/arch/f142_no_void_consumer_test.go` — **Bằng chứng (2026-12-04):** `learning/tests/arch/f142_no_void_consumer_test.go` `TestF142NoMatchVoidedConsumer` PASS
- [x] T032 [P] [US4] Facade test F142-AC-23: bên nhận (ví dụ trong spec internal, `CALLER_NOT_ALLOWED` cho module khác), bên gọi với fake facade (`unavailable` khi lỗi) — file: `src/backend/modules/game/tests/facade/match_void_test.go`, `src/backend/modules/competition/tests/facade/game_compensation_test.go` — **Bằng chứng (2026-12-04):** bên nhận `game/tests/facade/match_void_test.go` (`TestMatchVoidCompensationExamples`, `TestMatchVoidCompensationCallers` — `CALLER_NOT_ALLOWED`, `TestMatchVoidCompensationTenantIsolation`); bên gọi `competition/tests/contract/game_compensation_test.go` `TestGameCompensationFacade` (fake facade, `unavailable` khi lỗi/403/deadline/không nối) PASS

### Implementation cho User Story 4

- [x] T033 [US4] Leaderboard: consumer `competition_points.awarded` áp bút toán `match_void` vào kỳ của `day_key` còn mở; consumer `competition.leaderboard_xp` áp `xp.awarded` `source_type = match_void` (`xp_void`); rebuild đọc ledger theo `day_key` — file: `src/backend/modules/competition/internal/presentation/consumer/leaderboard.go`, `internal/application/command/leaderboard.go` — **Bằng chứng (2026-12-04):** `command/leaderboard.go` + `consumer/ranking.go`: bút toán `match_void` áp vào kỳ của `day_key` còn mở; `xp.awarded` `match_void` → `xp_void`; rebuild đọc ledger theo `day_key`
- [x] T034 [US4] Module game: command + consumer `game.match_void_compensation` (XP `reason_code = adjustment`, điểm mùa/sự kiện theo `completed_event_id`, `match_void_compensations`, không giảm level/bậc) và facade `getMatchVoidCompensation` — file: `src/backend/modules/game/internal/application/command/match_void_compensation.go`, `internal/presentation/consumer/match_void_compensation.go`, `internal/presentation/facade/match_void.go` — **Bằng chứng (2026-12-04):** game: `command/match_void_compensation.go`, `consumer/match_void_compensation.go` (+ unit test), `persistence/write/match_void_repo.go`, facade `presentation/facade/match_void.go`
- [x] T035 [US4] Adapter facade game ở competition qua `pkg/modcall` (timeout, không retry) cho `getMatchVoid` — file: `src/backend/modules/competition/internal/infrastructure/modules/game_compensation.go` — **Bằng chứng (2026-12-04):** `competition/internal/infrastructure/modules/game_compensation.go` (`GameCompensation`, `LateGameCompensation`, `pkg/modcall`, deadline, không retry)

**Checkpoint**: hệ quả điểm/XP hoàn chỉnh.

## Phase 7: User Story 5 — Bracket giữ nguyên, chỉ ghi chú (Priority: P2)

**Goal**: không đảo ngược vòng đã qua.

**Independent Test**: như spec.md User Story 5.

### Tests cho User Story 5

- [x] T036 [P] [US5] Test F142-AC-24, F142-AC-25: giải `rewarded`, vô hiệu bán kết → `bracket_nodes`/`tournament_results`/thưởng không đổi, ghi chú có; bracket học sinh không có ghi chú — file: `src/backend/modules/competition/tests/integration/f142_bracket_test.go` (`TestF142BracketAnnotation`) — **Bằng chứng (2026-12-04):** `TestF142BracketAnnotation` PASS (giải `rewarded`, vô hiệu bán kết: nodes/results/rewards/ledger không đổi, 1 ghi chú, recompute `not_applicable`; portal thấy `annotations[]`, bracket học sinh không có)

### Implementation cho User Story 5

- [x] T037 [US5] `getTournamentBracket` trả `annotations[]` chỉ khi principal là người tổ chức/System Admin qua portal — file: `src/backend/modules/competition/internal/application/query/tournament.go` — **Bằng chứng (2026-12-04):** `query/tournament.go`: `annotations[]` chỉ khi principal portal là người tổ chức/System Admin

**Checkpoint**: bracket kiểm độc lập được.

## Phase 8: User Story 6 — Thông báo cho học sinh, không bêu tên (Priority: P2)

**Goal**: mọi người tham gia nhận cùng một thông báo trung tính.

**Independent Test**: như spec.md User Story 6.

### Tests cho User Story 6

- [x] T038 [P] [US6] Test F142-AC-26: consumer chat tạo một `match_result_adjusted` mỗi người, giống nhau, không tên/lý do, idempotent, không push — file: `src/backend/modules/chat/tests/integration/f142_notify_test.go` (`TestF142NotifyMatchVoid`) — **Bằng chứng (2026-12-04):** `TestF142NotifyMatchVoid` PASS (một `match_result_adjusted` mỗi người, giống nhau, không tên/lý do, idempotent, không push)
- [x] T039 [P] [US6] Test F142-AC-27: `listMyMatches`/`getMatch` trả `result_adjusted`; GdUnit4: khóa dịch vi/en tồn tại, nhãn "Đã điều chỉnh" hiện từ trường server, không chuỗi hardcode — file: `src/backend/modules/competition/tests/integration/f142_match_history_test.go`, `src/game/tests/unit/test_match_history_adjusted.gd` — **Bằng chứng (2026-12-04):** backend `TestF142MatchHistoryAdjusted` PASS (`result_adjusted` false khi còn chờ duyệt, true sau duyệt, không lộ lý do/người quyết định/void id). GdUnit4 `src/game/tests/unit/test_match_history_adjusted.gd` 7/7 PASS (đỏ trước khi code: 6/7 FAIL): khóa vi/en tồn tại và trung tính (không "gian lận"/cheat, không tham số), câu vi đúng ANTI_CHEAT §9.1, không chuỗi hardcode trong script/scene, `MatchRecord.result_adjusted` chỉ từ trường server (vắng/không phải bool → false), nhãn "Đã điều chỉnh" trên thẻ + chi tiết chỉ khi server trả true, thông báo (ví dụ AsyncAPI `match_result_adjusted`) mở Đấu trường tab Lịch sử tại chi tiết trận; bộ liên quan (notification, arena, competition, f111 wiring, contract) 112 test PASS

### Implementation cho User Story 6

- [x] T040 [US6] Consumer `chat.notify_match_void` (worker-events, DLQ_CHAT), deep link `open_match_history` — file: `src/backend/modules/chat/internal/presentation/consumer/notify_match_void.go` — **Bằng chứng (2026-12-04):** `chat/internal/presentation/consumer/notifier.go` (consumer `match.voided`, DLQ chat, deep link `open_match_history`), `domain/notification` kind `match_result_adjusted`
- [x] T041 [US6] Trường `result_adjusted` trong query lịch sử trận; client Godot: khóa dịch `ui.notification.match_result_adjusted` (câu ở ANTI_CHEAT §9.1, vi/en), nhãn lịch sử trận, mở `open_match_history` — file: `src/backend/modules/competition/internal/application/query/match.go`, `src/game/locale/`, `src/game/scripts/competition/` — **Bằng chứng (2026-12-04):** backend `result_adjusted` trong query lịch sử trận (`query/battle.go`, `persistence/battle_read.go`) xong. Godot: khóa `ui.notification.match_result_adjusted` + `ui.arena.history.adjusted` trong `locale/vi.po`/`en.po` (+ `messages.pot`, `xx_PS.po`), `MatchRecord.result_adjusted`, `MatchHistoryView.adjusted_tag` (ⓘ + chữ, thẻ và chi tiết), `NotificationModel.KINDS`/`MESSAGE_KEYS`, `NotificationService.ACTION_SCREENS["open_match_history"]` → `arena {tab: history, id}` → `MatchHistoryView.open_id` mở chi tiết sau khi tải danh sách, biểu tượng hộp thông báo; ví dụ AsyncAPI `notification.item.created` `match_result_adjusted` + fixture; ảnh `screenshots/{arena_history_adjusted,arena_history_adjusted_detail,notifications_adjusted}-after-*` (1280×720, 844×390) [Confirmed — owner delegated approval 2026-12-04]

**Checkpoint**: thông báo kiểm độc lập được.

## Phase 9: User Story 7 — Màn "Vi phạm thi đấu" trong Game Operations Console (Priority: P3)

**Goal**: System Admin xem xét và quyết định trên portal.

**Independent Test**: như spec.md User Story 7.

### Tests cho User Story 7

- [x] T042 [P] [US7] Vitest F142-AC-28, F142-AC-29, F142-AC-30 (MOCK backend **test-only**, gắn nhãn — R17): bảng keyset + bộ lọc + dropdown tenant tải đủ trang, form đề xuất (bộ đếm 10–1000, `Idempotency-Key` một lần mỗi lần bấm), nút duyệt ẩn với người đề xuất, lỗi theo mã + `trace_id`, chi tiết hệ quả, trang 403 không tải chunk — file: `src/cms/frontend/apps/portal/src/workspaces/game-ops/integrity/__tests__/Integrity.test.tsx` — **Bằng chứng (2026-12-04):** `Integrity.test.tsx` 7/7 PASS (MOCK backend test-only); `pnpm lint` rc=0, `pnpm typecheck` rc=0, `pnpm gen:check` rc=0, `pnpm build` (check-chunks 5 workspace chunk, check-no-eval) rc=0
- [x] T043 [P] [US7] Playwright + axe trên backend thật khi có compose (kịch bản quickstart #26) — file: `src/cms/frontend/apps/portal/tests/e2e/game-ops/integrity.spec.ts` (theo bố cục e2e hiện có, thay đường dẫn dự kiến `apps/portal/e2e/game-ops-integrity.spec.ts`) — **Bằng chứng (2026-12-04, stack image `97bf33fa`, portal dev Vite cùng origin):** spec viết xong (3 test: sa.admin hàng đợi/lọc/tenant/ngăn chi tiết/form đề xuất; sa.admin2 duyệt trên UI + hệ quả; ad.truong.a trang 403, không chunk game-ops, không gọi `/game-admin`; axe WCAG A/AA trên trang, ngăn chi tiết, modal, ngăn đề xuất), eslint rc=0. Lượt chạy thật test 1: hàng đợi 200, lọc `mode=battle_1v1` + bộ lọc tenant 200, axe trang/ngăn/modal 0 vi phạm, form bộ đếm `0/1000 ký tự (tối thiểu 10)`, `Gửi` khóa dưới 10 ký tự, `POST /game-admin/match-voids` 202 có `Idempotency-Key` + `X-Tenant-Id` — rồi **FAIL** ở bước bốn mắt: người đề xuất vẫn thấy "Duyệt vô hiệu"/"Từ chối". Nguyên nhân: `VoidDrawer` so `requested_by` (user_id EduWorld) với `sub` của token; sửa so với `user_id` của `getMe` (test Vitest đổi trước: getMe ≠ sub, FAIL rồi PASS 7/7). **Còn:** chạy lại test 1 (`EW_E2E_F142_PENDING=1`, đề xuất M4 đang `pending_approval`) + test 2 (sa.admin2 duyệt) + test 3 (ad.truong.a) trên stack — lượt này không có mật khẩu demo trong phiên nên không chạy lại **Chạy lại 2026-12-04 07:49 (main `b41aa16f`, portal dev cùng origin `:8061` → Vite + gateway `:9080`/`/__internal` → `:9180`, `EW_E2E_F142_PENDING=1`, review `01a23e35-…`, tenant "EduWorld chung"): 3/3 PASS (2,5 phút)** — test 1 sa.admin: hàng đợi lọc `status=void_requested` + `mode=battle_1v1` + bộ lọc tenant 200, ngăn chi tiết không lộ tên bot, đề xuất của chính mình hiện `integrity-own-request`, **không** có "Duyệt vô hiệu"/"Từ chối" (bốn mắt sau sửa), axe 0; test 2 sa.admin2 duyệt vô hiệu M4 (`01a23e2a-…`) trên UI → "Đã duyệt", hệ quả: 2 bút toán bù, sự kiện đã phát, bù module game Xong, 2 dòng tính lại rating; test 3 ad.truong.a trang 403, không chunk game-ops, không gọi `/game-admin`. Mỗi tài khoản đăng nhập tối đa một lần. Sửa spec: axe chờ ngăn kéo antd dừng chuyển động (`settledDrawer`) — lượt đầu axe đo lúc ngăn còn mờ dần, báo `color-contrast` trên nhãn màu chữ phụ (rgb 75,82,99 ≈ 7,6:1 trên nền trắng). Ảnh `f142-queue.png`, `f142-void-effects.png` (ngoài repo, đã xem). Ghi nhận: cột Tenant của hàng đợi hiện id tenant rút gọn thay vì tên (thẩm mỹ, không thuộc AC). **Bổ sung 2026-12-04 (rà ảnh của điều phối):** cột Tenant hai tab hiện tên tenant từ `listTenants` (không còn chip id rút gọn), hàng "Tính lại rating" hiện nickname — contract thêm `RatingRecomputeStatus.nickname` (additive, `maxLength: 32`), read model join `ref.player_profiles` cùng tenant; Vitest `Integrity.test.tsx` đỏ 2 rồi xanh 9/9, integration `TestF142ApproveReject` kiểm nickname; suite Playwright chỉ đọc mới (`EW_E2E_F142_APPROVED_VOID_ID`) PASS trên stack — 2026-12-05 00:58 trên `core-api` build từ `1cbe1ca6`: PASS, ảnh đã xem — cột Tenant "EduWorld chung", hàng tính lại rating "Sóc Nâu Mạnh Mẽ 70", "Nhím Con Chăm Chỉ 93" (nickname bot tổng hợp R17), axe 0.

### Implementation cho User Story 7

- [x] T044 [US7] Màn danh sách + ngăn chi tiết mục xem xét, tab "Đề xuất vô hiệu", form đề xuất/duyệt/từ chối/đóng; ActionGate theo `action.game_ops.integrity.*`; Ant Design + token Admin/Ops; chuỗi vi/en qua file dịch — file: `src/cms/frontend/apps/portal/src/workspaces/game-ops/integrity/`, `src/cms/frontend/apps/portal/src/i18n/` — **Bằng chứng (2026-12-04):** `workspaces/game-ops/integrity/IntegrityPage.tsx` + `api.ts` (bảng keyset, bộ lọc, `SearchSelect` tenant tải đủ trang, ngăn chi tiết, form đề xuất/duyệt/từ chối/đóng, ActionGate `action.game_ops.integrity.*`, chuỗi vi/en trong `game-ops.vi.json`/`game-ops.en.json`)

**Checkpoint**: UI kiểm độc lập được.

## Phase 10: Polish & Cross-Cutting

- [x] T045 [P] Metric `eduworld_integrity_reviews_open`, `eduworld_rating_recompute_duration_seconds`, `eduworld_rating_recompute_failed_total` + alert `CompetitionRatingRecomputeFailed` (MONITORING §3/§5, promtool test); `eduworld_matches_voided_total` tăng ở `ApproveMatchVoid` — file: `src/backend/modules/competition/internal/infrastructure/observability/`, `deploy/observability/`, `docs/11-operations/MONITORING.md` — **Bằng chứng (2026-12-04):** `observability/integrity.go` (`eduworld_integrity_reviews_open`, `eduworld_rating_recompute_duration_seconds`, `eduworld_rating_recompute_failed_total`; `eduworld_matches_voided_total` dùng chung counter battle — sửa lỗi đăng ký trùng làm counter không xuất); alert `CompetitionRatingRecomputeFailed` + runbook; promtool check + test SUCCESS; MONITORING §3/§5
- [x] T046 [P] Cập nhật tài liệu khi áp: ADMIN_PORTAL §3.4 + sitemap §10, SOCIAL_SYSTEM §8, CHAT_SYSTEM §10, EVENT_DESIGN §3.2 (consumer), DATABASE_DESIGN, CHANGELOG — file: `docs/` — **Bằng chứng (2026-12-04):** ADMIN_PORTAL §3.4 + sitemap, SOCIAL_SYSTEM, CHAT_SYSTEM, EVENT_DESIGN §3.2, DATABASE_DESIGN, API_DESIGN, MONITORING, CHANGELOG (một dòng)
- [x] T047 Chạy [quickstart.md](quickstart.md), ghi bằng chứng (số test, `trace_id`, ảnh màn hình) và bảng AC → test dưới đây; cập nhật trạng thái F142 trong CODE_PLAN — file: `specs/142-match-void-review/tasks.md`, `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md` — **Bằng chứng (2026-12-04):** bảng AC → test có bằng chứng ở trên; CODE_PLAN F142 = In progress. **Chạy thật 2026-12-04 (stack image `97bf33fa`, driver tổng hợp R17 không commit, bot chung `lb.f142.002`/`003`/`004` tenant `common`, 5 trận ranked `battle_1v1` M1…M5):** PASS #1 (mục tự mở từ `answer_before_shown`), #3 (list không `tenant_ids`, keyset, người tham gia chỉ nickname + id), #4, #5 (`201` / ghi chú 9 ký tự `422 VALIDATION_FAILED` / `200 dismissed` / `422 INVALID_STATE_TRANSITION`), #6 (`202 pending_approval`, replay `Idempotent-Replayed: true`, `409 IDEMPOTENCY_KEY_REUSED`, `409 MATCH_VOID_EXISTS`, mục `void_requested`), #7 (trận hủy → `422 MATCH_NOT_VOIDABLE`), #8 (tự duyệt/tự từ chối `403 PERMISSION_DENIED`), #9 (hai duyệt song song: một `200`, một `422`; `eduworld_matches_voided_total` 0→1; `event_published`; mục `voided`), #10 (từ chối không hệ quả, metric và rating không đổi), #11 (4 tài khoản × 9 operation → `403`; gateway public → `404`; token game → `403` ×9), #12 (`422 VALIDATION_FAILED` `PERMISSION_NOT_ALLOWED_FOR_SCOPE`), #13 (tenant B → `404`), #14 (tính lại `done` cho cả hai, `matches_replayed` 4, `games_played` 4), #19 (`points_entries` 2), #21/#23 (`game_compensation` `done`, 0 bút toán), #25 (mỗi bot một thông báo `match_result_adjusted` giống nhau, `open_match_history`, không lý do; `listMyMatches` `result_adjusted` true chỉ cho M1); #26 một phần (T043). = 17 kịch bản PASS live, 0 FAIL backend. Không chạy live, đã có integration test: #2 tín hiệu thứ hai (driver chỉ gửi được 1 câu sai), #7 phần trận bot/thách đấu/hết cửa sổ (trận bot solo không được ghép trong 5 phút), #15, #16, #17, #18, #20 (không FLUSHALL Valkey dùng chung), #22, #23 phần facade game sập, #24. Lỗi tìm thấy và sửa: portal bốn mắt (T043), `createIntegrityReview` trùng → `409 CONFLICT` (T012), `loadbot -scenario battle` không vào room + mode `ranked_1v1` sai enum. `hs.dung.7a`/`hs.khanh.8a` không ghép được (dải `b6_7` ≠ `b8_9`) và khối 6–9 chưa có câu hỏi toán → dùng bot chung (quickstart §1). **Còn:** #26 phần sa.admin2/ad.truong.a (T043); T039/T041 Godot đã xong (ea89e1e4) · **2026-12-04 07:49:** #26 phần sa.admin2/ad.truong.a PASS (T043 3/3) → 18 kịch bản PASS live; CODE_PLAN F142 = Done.

### Bảng AC → test

| AC | Test |
|---|---|
| F142-AC-01 | T010 `TestF142ReviewFromSignals` |
| F142-AC-02 | T011 `f142_void_paths_test.go` |
| F142-AC-03, F142-AC-04, F142-AC-05 | T012 `TestF142ReviewAPI` |
| F142-AC-06, F142-AC-07 | T017 `TestF142CreateVoid` |
| F142-AC-08, F142-AC-09, F142-AC-13 | T018 `TestF142ApproveReject` |
| F142-AC-10 | T019 `TestF142VoidIdempotency` |
| F142-AC-11, F142-AC-12 | T020 `TestF142AuthzIsolation` + authz-matrix |
| F142-AC-14, F142-AC-15, F142-AC-16, F142-AC-17, F142-AC-18 | T024 `replay_test.go`, T025 `TestF142RecomputeChain` |
| F142-AC-19, F142-AC-20 | T029 `TestF142LeaderboardCompensation` |
| F142-AC-21 | T030 `TestF142MatchVoidCompensation` |
| F142-AC-22 | T031 `f142_no_void_consumer_test.go` |
| F142-AC-23 | T032 facade test hai phía |
| F142-AC-24, F142-AC-25 | T036 `TestF142BracketAnnotation` |
| F142-AC-26 | T038 `TestF142NotifyMatchVoid` |
| F142-AC-27 | T039 match history + GdUnit4 |
| F142-AC-28, F142-AC-29, F142-AC-30 | T042 `Integrity.test.tsx` (7/7), T043 Playwright + axe trên stack 3/3 (2026-12-04 07:49) |

## Dependencies & Execution Order

- Setup → Foundational (T003–T009; T005–T007 trước `make gen`, T008 trước mọi repository) → US1 → US2 → US3 (cần T022 tạo `rating_recomputes`) → US4/US5/US6 song song (cần `match.voided` từ T022) → US7 (cần operation của US1–US2) → Polish.
- Module nhận trước module gọi (AGENTS §3 bước 3): T006 + T034 (facade game) trước T035 (adapter competition).
- T009 (migration game/chat) trước T034, T040.

## Definition of Done

- [x] Mọi tiêu chí F142-AC-* có test pass (bảng AC → test ở trên) — 2026-12-04: AC-01…AC-26 pass; AC-27 backend + GdUnit4 pass (2026-12-04); AC-28…AC-30 Vitest pass 7/7 + Playwright + axe chạy thật 3/3 (T043, 07:49); quickstart live 17 kịch bản PASS (T047)
- [x] `make gen-check`, `make lint`, `make test`, `make test-integration` cho competition, game, chat; `make test-contract`, `make arch-check`, `make specs-lint`, `make web-test`, `make godot-test` xanh — 2026-12-04: tất cả xanh; Godot: GdUnit4 phạm vi F142 (`test_match_history_adjusted` 7/7, T039/T041) pass, toàn bộ `make godot-test` chưa chạy lại (Godot slot) — đánh dấu Done theo chỉ đạo điều phối [Confirmed — owner "chốt hết"]
- [x] Constitution Check trong plan.md vẫn đạt; không mock trong đường chạy thật (R17) — MOCK chỉ trong test (Vitest, fake facade), gắn nhãn
- [x] Tài liệu sở hữu (ANTI_CHEAT, COMPETITION_SYSTEM, ADMIN_PORTAL, API_DESIGN, DATABASE_DESIGN, EVENT_DESIGN, MONITORING), CONFIG_DEFAULTS, CHANGELOG cập nhật nếu có thay đổi
- [x] Trạng thái feature trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật
