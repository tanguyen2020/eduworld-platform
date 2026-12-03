# Tasks: F142 — Xử lý vi phạm thi đấu: hàng đợi xem xét, vô hiệu trận, tính lại chuỗi rating

**Input**: [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/](contracts/README.md), [quickstart.md](quickstart.md)

## Phase 1: Setup

- [ ] T001 Seed tài khoản `sa.admin2` (System Admin thứ hai) và học sinh `hs.em.7a` nếu thiếu; fixture đồng hồ giả + dựng chuỗi trận rated nhiều tuần cho test — file: `seed/identity/`, `src/backend/modules/competition/tests/integration/f142_env_test.go`
- [ ] T002 [P] Khung thư mục package `internal/domain/integrity`, `internal/presentation/http/gameadmin_integrity.go` (rỗng, có build tag test) và route portal `/game-ops/integrity` (placeholder lazy chunk) — file: `src/backend/modules/competition/internal/`, `src/cms/frontend/apps/portal/src/workspaces/game-ops/integrity/`

## Phase 2: Foundational (chặn mọi user story)

- [ ] T003 Permission `competition.integrity.read`, `competition.match.void` vào catalog (platform-only qua `platformOnlyCodes`), seed role `system_admin`, trigger DB chặn role tenant; ADMIN_PORTAL §2.2/§2.3 cùng MR (`TestCatalogMatchesAdminPortalDoc`) — file: `src/backend/pkg/authz/catalog.go`, `src/backend/modules/identity/migrations/`, `docs/04-admin-portal/ADMIN_PORTAL.md` — kiểm: `make test MOD=identity`, `go test ./src/backend/pkg/authz/...`
- [ ] T004 Portal catalog: menu `menu.game_ops.integrity`, action `action.game_ops.integrity.view` / `.void` theo [contracts §6](contracts/README.md#6-delta-cần-thực-hiện) — file: `specs/portal/menu-catalog.yaml` — kiểm: `node scripts/specs/check-portal-catalog.mjs`
- [ ] T005 Áp nháp [game-admin.openapi.yaml](contracts/game-admin.openapi.yaml) vào bundle (9 operation, `x-portal-action`), thêm `result_adjusted` vào `MatchSummary`/`MatchDetail`, `annotations[]` portal-only vào bracket, 3 mã lỗi vào `ProblemCode` + API_DESIGN §4.1 và route vào API_DESIGN §9.13; split — file: `specs/openapi/eduworld-api.v1.yaml`, `specs/openapi/modules/competition.v1.yaml`, `docs/07-backend/API_DESIGN.md` — kiểm: `make specs-lint`, `node scripts/openapi/split-public.mjs --check`, `make gen MOD=competition`
- [ ] T006 Áp nháp [game.internal.openapi.yaml](contracts/game.internal.openapi.yaml) (`getMatchVoidCompensation`, `x-allowed-callers: [competition]`) — file: `specs/openapi/modules/game.internal.v1.yaml` — kiểm: `make gen MOD=game`, `make arch-check`
- [ ] T007 Event: chép [match.voided](contracts/events/match.voided.v1.schema.json), [rating.recomputed](contracts/events/rating.recomputed.v1.schema.json) vào `specs/events/payloads/competition/`; `competition_points.awarded.source_type` + `match_void`; `xp.awarded.source_type` + `match_void`; `NotificationKind` + `match_result_adjusted` (enums, chat.v1, AsyncAPI); `ranking-rules.schema.json` khóa `integrity` — file: `specs/events/payloads/`, `specs/schemas/` — kiểm: `node scripts/specs/validate-schemas.mjs`, `node scripts/specs/check-enums.mjs`, `node scripts/specs/check-cross-features.mjs`
- [ ] T008 ent schema + migration competition (5 bảng mới, CHECK `competition_point_ledger`, `leaderboard_contributions`, RLS, GRANT) và cập nhật DATABASE_DESIGN — file: `src/backend/modules/competition/ent/schema/`, `src/backend/modules/competition/migrations/`, `docs/07-backend/DATABASE_DESIGN.md` — kiểm: `make migrate-diff MOD=competition name=f142_match_void`, `make migrate-lint MOD=competition`
- [ ] T009 [P] Migration game (`match_void_compensations`, CHECK `xp_ledger.source_type`, nguồn điểm `match.voided`) và chat (CHECK `notifications.kind`) — file: `src/backend/modules/game/migrations/`, `src/backend/modules/chat/migrations/` — kiểm: `make migrate-lint MOD=game`, `make migrate-lint MOD=chat`

**Checkpoint**: contract, quyền, bảng sẵn sàng; các story có thể bắt đầu.

## Phase 3: User Story 1 — Tín hiệu tự động chỉ mở hàng đợi xem xét (Priority: P1) 🎯 MVP

**Goal**: mọi tín hiệu thành mục xem xét, không hệ quả tự động.

**Independent Test**: như spec.md User Story 1.

### Tests cho User Story 1

- [ ] T010 [P] [US1] Test F142-AC-01: tín hiệu đạt `integrity_review_min_score` mở một mục; tín hiệu sau gắn vào; replay `RecordResult` không tạo mục thứ hai; rating/points/XP/bracket không đổi — file: `src/backend/modules/competition/tests/integration/f142_review_test.go` (`TestF142ReviewFromSignals`) — phải FAIL trước khi code
- [ ] T011 [P] [US1] Test kiến trúc F142-AC-02: chỉ `ApproveMatchVoid` ghi `match_voids.approved`, bút toán `match_void`, `rating_recomputes` (phân tích lời gọi repository write) — file: `src/backend/modules/competition/tests/arch/f142_void_paths_test.go`
- [ ] T012 [P] [US1] Test F142-AC-03, F142-AC-04, F142-AC-05: list keyset + `tenant_ids` + audit liên tenant; chi tiết không dữ liệu thô; mở thủ công, đóng có ghi chú, đóng lại `422` — file: `src/backend/modules/competition/tests/integration/f142_review_api_test.go` (`TestF142ReviewAPI`)

### Implementation cho User Story 1

- [ ] T013 [P] [US1] Domain `integrity.Review` (mở, gắn tín hiệu, đóng, trạng thái) + unit test — file: `src/backend/modules/competition/internal/domain/integrity/review.go`
- [ ] T014 [US1] Command `OpenReviewFromSignals` gọi trong transaction `RecordResult` và `InsertSignal` (trận đã có kết quả); `CreateIntegrityReview`, `DismissIntegrityReview` (idempotency, audit) — file: `src/backend/modules/competition/internal/application/command/integrity.go`
- [ ] T015 [US1] Query `ListIntegrityReviews` (keyset `(created_at, review_id)`, `CrossTenantScope`), `GetIntegrityReview` (dòng thời gian từ `match_results`/room log, tóm tắt evidence) — file: `src/backend/modules/competition/internal/application/query/integrity.go`, `internal/infrastructure/persistence/read/integrity.go`
- [ ] T016 [US1] Handler HTTP 4 operation review; đăng ký route trong `module.go` — file: `src/backend/modules/competition/internal/presentation/http/gameadmin_integrity.go`, `src/backend/modules/competition/module.go`

**Checkpoint**: hàng đợi chạy và kiểm độc lập được.

## Phase 4: User Story 2 — Vô hiệu trận thủ công, hai người duyệt (Priority: P1)

**Goal**: đề xuất/duyệt/từ chối an toàn, idempotent, có audit và metric.

**Independent Test**: như spec.md User Story 2.

### Tests cho User Story 2

- [ ] T017 [P] [US2] Test F142-AC-06, F142-AC-07: tạo đề xuất `202`, `409 MATCH_VOID_EXISTS`, `422 MATCH_NOT_VOIDABLE` (bot, duel, unranked, cancelled), `422 MATCH_VOID_WINDOW_CLOSED` (đồng hồ giả, mùa ended) — file: `src/backend/modules/competition/tests/integration/f142_void_test.go` (`TestF142CreateVoid`)
- [ ] T018 [P] [US2] Test F142-AC-08, F142-AC-09, F142-AC-13: duyệt một transaction (ledger bù, `rating_recomputes`, ghi chú bracket, outbox, audit), tự duyệt/tự từ chối `403`, đã xử lý `422`, từ chối không hệ quả, metric chỉ tăng khi duyệt — file: `src/backend/modules/competition/tests/integration/f142_void_test.go` (`TestF142ApproveReject`)
- [ ] T019 [P] [US2] Test F142-AC-10: replay cùng key/body, khác body `409`, hai duyệt song song — file: `src/backend/modules/competition/tests/integration/f142_void_test.go` (`TestF142VoidIdempotency`)
- [ ] T020 [P] [US2] Test F142-AC-11, F142-AC-12: authz-matrix cho 9 operation (role tenant, `competition_admin`, `liveops`, `safety_moderator`, token game, gateway public), role tùy biến `422`, `X-Tenant-Id` lệch `404`, RLS repository — file: `src/backend/modules/competition/tests/integration/f142_authz_test.go` (`TestF142AuthzIsolation`), `src/backend/test/authzmatrix/`

### Implementation cho User Story 2

- [ ] T021 [P] [US2] Domain `integrity.MatchVoid` (`Voidable`, `Approve(by)`, `Reject(by, note)`, four-eyes) + unit test — file: `src/backend/modules/competition/internal/domain/integrity/match_void.go`
- [ ] T022 [US2] Command `CreateMatchVoid`, `ApproveMatchVoid` (một `UnitOfWork`: trạng thái, bút toán bù Points kẹp không âm với `day_key` trận gốc, `rating_recomputes` `pending`/`not_applicable`, `bracket_node_annotations`, outbox `match.voided` + `competition_points.awarded`, audit; metric sau commit), `RejectMatchVoid` — file: `src/backend/modules/competition/internal/application/command/matchvoid.go`
- [ ] T023 [US2] Query `ListMatchVoids`, `GetMatchVoid` (trạng thái hệ quả) + handler 5 operation; đọc tham số `integrity.*` từ Ranking Rules version hiệu lực — file: `src/backend/modules/competition/internal/application/query/integrity.go`, `internal/presentation/http/gameadmin_integrity.go`

**Checkpoint**: vô hiệu thủ công chạy end-to-end (chưa tính lại rating).

## Phase 5: User Story 3 — Tính lại chuỗi Game Rating (Priority: P1)

**Goal**: rating sau vô hiệu đúng Glicko-2, không lan truyền, không mất cập nhật.

**Independent Test**: như spec.md User Story 3.

### Tests cho User Story 3

- [ ] T024 [P] [US3] Unit + property test F142-AC-14, F142-AC-16, F142-AC-18: `ranking.Replay` = Glicko-2 chạy lại (200 chuỗi ngẫu nhiên 3–40 trận, 1–3 trận vô hiệu, tuần nghỉ; sai số < 0.01), Team Battle đối thủ ảo, `IdleSteps` — file: `src/backend/modules/competition/internal/domain/ranking/replay_test.go`
- [ ] T025 [P] [US3] Integration F142-AC-14…18: chuỗi 5 trận vô hiệu trận 2 (giá trị, `games_played`, tier, `peak_tier_code`), `rating_changes` gốc không đổi, đối thủ không đổi, race với `match.completed`, giao lại event + job quét lại không ghi thêm, trận giải `not_applicable`, `rating.recomputed` một lần + `competition.tier.updated` chỉ tier — file: `src/backend/modules/competition/tests/integration/f142_recompute_test.go` (`TestF142RecomputeChain`)

### Implementation cho User Story 3

- [ ] T026 [P] [US3] Hàm thuần `ranking.Replay(start, steps, rules)` và `ranking.IdleSteps(prevEnd, nextStart, schedule)` dùng lại `glicko2.Update` — file: `src/backend/modules/competition/internal/domain/ranking/replay.go`
- [ ] T027 [US3] Command `RecomputeRatingChain` (khóa dòng `ratings`, đọc chuỗi qua `port/write`, ghi `rating_recompute_steps`, cập nhật `ratings`, outbox `rating.recomputed`); consumer `competition.match_void_effects` (worker-events, DLQ theo module); job `rating-recompute-retry` (worker-jobs, lùi dần, tối đa 10 lần) — file: `src/backend/modules/competition/internal/application/command/recompute.go`, `internal/presentation/consumer/match_void_effects.go`, `internal/presentation/job/rating_recompute_retry.go`
- [ ] T028 [US3] Realtime: consumer RT đẩy `competition.tier.updated` khi nhận `rating.recomputed` (dùng đường của `rating.updated`) — file: `src/backend/modules/competition/internal/presentation/consumer/tier_push.go`

**Checkpoint**: rating tính lại đúng, kiểm độc lập được.

## Phase 6: User Story 4 — Bút toán bù điểm, XP và bảng xếp hạng (Priority: P2)

**Goal**: điểm/XP/điểm mùa bù đúng, kỳ đóng giữ nguyên, learning không đổi.

**Independent Test**: như spec.md User Story 4.

### Tests cho User Story 4

- [ ] T029 [P] [US4] Test F142-AC-19, F142-AC-20: bút toán bù Points (âm tổng, kẹp 0, không hoàn trần, event `match_void`), kỳ mở đổi + `FLUSHALL` dựng lại cùng giá trị, snapshot kỳ đóng không đổi, bảng XP bạn bè áp `xp_void` — file: `src/backend/modules/competition/tests/integration/f142_leaderboard_test.go` (`TestF142LeaderboardCompensation`)
- [ ] T030 [P] [US4] Test F142-AC-21: consumer game bù XP/điểm mùa/điểm sự kiện, idempotent, level/bậc/mốc giữ, thưởng còn, không âm, `xp.awarded` âm — file: `src/backend/modules/game/tests/integration/f142_compensation_test.go` (`TestF142MatchVoidCompensation`)
- [ ] T031 [P] [US4] Test F142-AC-22: dữ liệu learning của trận trước/sau giống hệt; learning không có consumer `match.voided` (test kiến trúc đăng ký consumer) — file: `src/backend/modules/learning/tests/arch/f142_no_void_consumer_test.go`
- [ ] T032 [P] [US4] Facade test F142-AC-23: bên nhận (ví dụ trong spec internal, `CALLER_NOT_ALLOWED` cho module khác), bên gọi với fake facade (`unavailable` khi lỗi) — file: `src/backend/modules/game/tests/facade/match_void_test.go`, `src/backend/modules/competition/tests/facade/game_compensation_test.go`

### Implementation cho User Story 4

- [ ] T033 [US4] Leaderboard: consumer `competition_points.awarded` áp bút toán `match_void` vào kỳ của `day_key` còn mở; consumer `competition.leaderboard_xp` áp `xp.awarded` `source_type = match_void` (`xp_void`); rebuild đọc ledger theo `day_key` — file: `src/backend/modules/competition/internal/presentation/consumer/leaderboard.go`, `internal/application/command/leaderboard.go`
- [ ] T034 [US4] Module game: command + consumer `game.match_void_compensation` (XP `reason_code = adjustment`, điểm mùa/sự kiện theo `completed_event_id`, `match_void_compensations`, không giảm level/bậc) và facade `getMatchVoidCompensation` — file: `src/backend/modules/game/internal/application/command/match_void_compensation.go`, `internal/presentation/consumer/match_void_compensation.go`, `internal/presentation/facade/match_void.go`
- [ ] T035 [US4] Adapter facade game ở competition qua `pkg/modcall` (timeout, không retry) cho `getMatchVoid` — file: `src/backend/modules/competition/internal/infrastructure/modules/game_compensation.go`

**Checkpoint**: hệ quả điểm/XP hoàn chỉnh.

## Phase 7: User Story 5 — Bracket giữ nguyên, chỉ ghi chú (Priority: P2)

**Goal**: không đảo ngược vòng đã qua.

**Independent Test**: như spec.md User Story 5.

### Tests cho User Story 5

- [ ] T036 [P] [US5] Test F142-AC-24, F142-AC-25: giải `rewarded`, vô hiệu bán kết → `bracket_nodes`/`tournament_results`/thưởng không đổi, ghi chú có; bracket học sinh không có ghi chú — file: `src/backend/modules/competition/tests/integration/f142_bracket_test.go` (`TestF142BracketAnnotation`)

### Implementation cho User Story 5

- [ ] T037 [US5] `getTournamentBracket` trả `annotations[]` chỉ khi principal là người tổ chức/System Admin qua portal — file: `src/backend/modules/competition/internal/application/query/tournament.go`

**Checkpoint**: bracket kiểm độc lập được.

## Phase 8: User Story 6 — Thông báo cho học sinh, không bêu tên (Priority: P2)

**Goal**: mọi người tham gia nhận cùng một thông báo trung tính.

**Independent Test**: như spec.md User Story 6.

### Tests cho User Story 6

- [ ] T038 [P] [US6] Test F142-AC-26: consumer chat tạo một `match_result_adjusted` mỗi người, giống nhau, không tên/lý do, idempotent, không push — file: `src/backend/modules/chat/tests/integration/f142_notify_test.go` (`TestF142NotifyMatchVoid`)
- [ ] T039 [P] [US6] Test F142-AC-27: `listMyMatches`/`getMatch` trả `result_adjusted`; GdUnit4: khóa dịch vi/en tồn tại, nhãn "Đã điều chỉnh" hiện từ trường server, không chuỗi hardcode — file: `src/backend/modules/competition/tests/integration/f142_match_history_test.go`, `src/game/tests/unit/test_match_history_adjusted.gd`

### Implementation cho User Story 6

- [ ] T040 [US6] Consumer `chat.notify_match_void` (worker-events, DLQ_CHAT), deep link `open_match_history` — file: `src/backend/modules/chat/internal/presentation/consumer/notify_match_void.go`
- [ ] T041 [US6] Trường `result_adjusted` trong query lịch sử trận; client Godot: khóa dịch `ui.notification.match_result_adjusted` (câu ở ANTI_CHEAT §9.1, vi/en), nhãn lịch sử trận, mở `open_match_history` — file: `src/backend/modules/competition/internal/application/query/match.go`, `src/game/locale/`, `src/game/scripts/competition/`

**Checkpoint**: thông báo kiểm độc lập được.

## Phase 9: User Story 7 — Màn "Vi phạm thi đấu" trong Game Operations Console (Priority: P3)

**Goal**: System Admin xem xét và quyết định trên portal.

**Independent Test**: như spec.md User Story 7.

### Tests cho User Story 7

- [ ] T042 [P] [US7] Vitest F142-AC-28, F142-AC-29, F142-AC-30 (MOCK backend **test-only**, gắn nhãn — R17): bảng keyset + bộ lọc + dropdown tenant tải đủ trang, form đề xuất (bộ đếm 10–1000, `Idempotency-Key` một lần mỗi lần bấm), nút duyệt ẩn với người đề xuất, lỗi theo mã + `trace_id`, chi tiết hệ quả, trang 403 không tải chunk — file: `src/cms/frontend/apps/portal/src/workspaces/game-ops/integrity/__tests__/Integrity.test.tsx`
- [ ] T043 [P] [US7] Playwright + axe trên backend thật khi có compose (kịch bản quickstart #26) — file: `src/cms/frontend/apps/portal/e2e/game-ops-integrity.spec.ts`

### Implementation cho User Story 7

- [ ] T044 [US7] Màn danh sách + ngăn chi tiết mục xem xét, tab "Đề xuất vô hiệu", form đề xuất/duyệt/từ chối/đóng; ActionGate theo `action.game_ops.integrity.*`; Ant Design + token Admin/Ops; chuỗi vi/en qua file dịch — file: `src/cms/frontend/apps/portal/src/workspaces/game-ops/integrity/`, `src/cms/frontend/apps/portal/src/i18n/`

**Checkpoint**: UI kiểm độc lập được.

## Phase 10: Polish & Cross-Cutting

- [ ] T045 [P] Metric `eduworld_integrity_reviews_open`, `eduworld_rating_recompute_duration_seconds`, `eduworld_rating_recompute_failed_total` + alert `CompetitionRatingRecomputeFailed` (MONITORING §3/§5, promtool test); `eduworld_matches_voided_total` tăng ở `ApproveMatchVoid` — file: `src/backend/modules/competition/internal/infrastructure/observability/`, `deploy/observability/`, `docs/11-operations/MONITORING.md`
- [ ] T046 [P] Cập nhật tài liệu khi áp: ADMIN_PORTAL §3.4 + sitemap §10, SOCIAL_SYSTEM §8, CHAT_SYSTEM §10, EVENT_DESIGN §3.2 (consumer), DATABASE_DESIGN, CHANGELOG — file: `docs/`
- [ ] T047 Chạy [quickstart.md](quickstart.md), ghi bằng chứng (số test, `trace_id`, ảnh màn hình) và bảng AC → test dưới đây; cập nhật trạng thái F142 trong CODE_PLAN — file: `specs/142-match-void-review/tasks.md`, `docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md`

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
| F142-AC-28, F142-AC-29, F142-AC-30 | T042 `Integrity.test.tsx`, T043 Playwright + axe |

## Dependencies & Execution Order

- Setup → Foundational (T003–T009; T005–T007 trước `make gen`, T008 trước mọi repository) → US1 → US2 → US3 (cần T022 tạo `rating_recomputes`) → US4/US5/US6 song song (cần `match.voided` từ T022) → US7 (cần operation của US1–US2) → Polish.
- Module nhận trước module gọi (AGENTS §3 bước 3): T006 + T034 (facade game) trước T035 (adapter competition).
- T009 (migration game/chat) trước T034, T040.

## Definition of Done

- [ ] Mọi tiêu chí F142-AC-* có test pass (bảng AC → test ở trên)
- [ ] `make gen-check`, `make lint`, `make test`, `make test-integration` cho competition, game, chat; `make test-contract`, `make arch-check`, `make specs-lint`, `make web-test`, `make godot-test` xanh
- [ ] Constitution Check trong plan.md vẫn đạt; không mock trong đường chạy thật (R17)
- [ ] Tài liệu sở hữu (ANTI_CHEAT, COMPETITION_SYSTEM, ADMIN_PORTAL, API_DESIGN, DATABASE_DESIGN, EVENT_DESIGN, MONITORING), CONFIG_DEFAULTS, CHANGELOG cập nhật nếu có thay đổi
- [ ] Trạng thái feature trong [CODE_PLAN](../../docs/12-project/CODE_PLAN_CMS_LMS_FIRST.md) cập nhật
