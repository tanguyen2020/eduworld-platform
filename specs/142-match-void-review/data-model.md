# Data Model: F142 — Xử lý vi phạm thi đấu: hàng đợi xem xét, vô hiệu trận, tính lại chuỗi rating

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · Nguồn sự thật bảng: [DATABASE_DESIGN](../../docs/07-backend/DATABASE_DESIGN.md)

Database `eduworld_competition` (schema `competition`) trừ khi ghi khác. T = mixin `Base` + RLS (`tenant_id`, soft-delete); TA = tenant append-only (mixin `TenantAppendOnly`, RLS, không `deleted_at`). Mọi string có `MaxLen` (ADR-0041); không `DELETE`/`UPDATE` trên bảng TA (R21). DATABASE_DESIGN cập nhật cùng migration (T008).

## 1. Entity

### IntegrityReview — `competition.integrity_reviews` (Mới, T)

| Trường | Kiểu (ent / SQL) | Ràng buộc | Ghi chú |
|---|---|---|---|
| `review_id` | UUIDv7 | PK | |
| `tenant_id` | uuid | NOT NULL, RLS | tenant của trận (`matches.tenant_id`) |
| `match_id` | uuid | NOT NULL | **UNIQUE partial `(match_id) WHERE status IN ('open','void_requested') AND deleted_at IS NULL`** — một mục mở mỗi trận |
| `mode` | `varchar(64)` (`MaxLen(64)`) | CHECK như `matches.mode` | sao chép để lọc |
| `ranked` | boolean | NOT NULL | |
| `tournament_id` | uuid | NULL | |
| `subject_id`, `season_id` | uuid | NOT NULL | |
| `grade_level` | smallint | CHECK 1–9 | |
| `match_ended_at` | timestamptz | NOT NULL | tính `voidable_until` |
| `source` | `varchar(16)` (`MaxLen(16)`) | CHECK `IN ('signals','manual')` | |
| `status` | `varchar(32)` (`MaxLen(32)`) | CHECK `IN ('open','void_requested','voided','dismissed')` | |
| `signal_count` | int | ≥ 0 | |
| `score_total` | numeric(7,2) | ≥ 0 | tổng `integrity_signals.score` của trận |
| `signal_types` | `varchar(64)[]` | CHECK `cardinality ≤ 20` | loại tín hiệu đã gặp |
| `last_signal_at` | timestamptz | NULL | |
| `void_id` | uuid | NULL | đề xuất/vô hiệu đang gắn |
| `opened_by` | uuid | NULL | NULL khi `source = signals` |
| `resolution_note` | `varchar(1000)` (`MaxLen(1000)`) | NULL | chỉ khi `dismissed`; không log ở INFO (R14) |
| `resolved_by`, `resolved_at` | uuid, timestamptz | NULL | |
| `created_at`, `updated_at`, `version`, `deleted_at`, `deleted_by` | | | mixin `Base` |

**Index**: `(tenant_id, status, created_at DESC, review_id)` (keyset hàng đợi) · `(tenant_id, match_id)`.

### MatchVoid — `competition.match_voids` (Mới, T)

| Trường | Kiểu (ent / SQL) | Ràng buộc | Ghi chú |
|---|---|---|---|
| `void_id` | UUIDv7 | PK | |
| `tenant_id` | uuid | NOT NULL, RLS | |
| `match_id` | uuid | NOT NULL | **UNIQUE partial `(match_id) WHERE status IN ('pending_approval','approved') AND deleted_at IS NULL`** — một đề xuất mở / một vô hiệu duyệt mỗi trận |
| `review_id` | uuid | NULL | |
| `mode` | `varchar(64)` | | |
| `rated` | boolean | NOT NULL | sao từ `match_results.rated` |
| `season_id`, `subject_id` | uuid | NOT NULL | |
| `tournament_id`, `tournament_node_id` | uuid | NULL | |
| `match_ended_at` | timestamptz | NOT NULL | |
| `completed_event_id` | uuid | NOT NULL | `event_id` của `match.completed` gốc (outbox F105) |
| `reason_code` | `varchar(64)` (`MaxLen(64)`) | CHECK `IN ('answer_timing','account_sharing','win_trading','tampered_client','other')` | |
| `reason_note` | `varchar(1000)` (`MaxLen(1000)`) | CHECK `char_length ≥ 10` | không đưa vào event, không log INFO |
| `status` | `varchar(32)` | CHECK `IN ('pending_approval','approved','rejected')` | |
| `requested_by`, `requested_at` | uuid, timestamptz | NOT NULL | |
| `decided_by`, `decided_at` | uuid, timestamptz | NULL; CHECK `decided_by <> requested_by` | four-eyes cả ở DB |
| `decision_note` | `varchar(1000)` | NULL | bắt buộc khi `rejected` |
| `points_entries` | int | ≥ 0 | số bút toán bù Points đã ghi |
| `bracket_annotated` | boolean | NOT NULL default false | |
| `created_at`, `updated_at`, `version`, `deleted_at`, `deleted_by` | | | mixin `Base` |

**Index**: `(tenant_id, status, requested_at DESC, void_id)`.

### RatingRecompute — `competition.rating_recomputes` (Mới, T)

| Trường | Kiểu | Ràng buộc | Ghi chú |
|---|---|---|---|
| `recompute_id` | UUIDv7 | PK | |
| `tenant_id`, `school_id` | uuid | NOT NULL, RLS | tenant của học sinh |
| `void_id` | uuid | NOT NULL | |
| `student_id`, `subject_id`, `season_id` | uuid | NOT NULL | |
| `mode` | `varchar(64)` | CHECK `IN ('battle_1v1','team_battle','timed_quiz')` | |
| — | | **UNIQUE `(void_id, student_id, mode, subject_id, season_id)`** | idempotent |
| `status` | `varchar(32)` | CHECK `IN ('pending','done','not_applicable','failed')` | |
| `from_match_id` | uuid | NULL | trận vô hiệu sớm nhất của chuỗi |
| `matches_replayed` | int | ≥ 0 | |
| `before`, `after` | jsonb | ≤ 2048 byte (`{rating, rd, volatility, games_played, tier_code, peak_tier_code}`) | |
| `attempts` | smallint | ≥ 0 | job quét lại, lùi dần |
| `next_attempt_at` | timestamptz | NULL | |
| `last_error` | `varchar(255)` | NULL | mã lỗi ngắn, không PII |
| `completed_at` | timestamptz | NULL | |
| `created_at`, `updated_at`, `version`, `deleted_at`, `deleted_by` | | | mixin `Base` |

**Index**: `(status, next_attempt_at)` (job quét lại, đọc bằng `platform_job` theo từng tenant).

### RatingRecomputeStep — `competition.rating_recompute_steps` (Mới, TA)

`recompute_id`, `seq int` PK `(recompute_id, seq)` · `tenant_id` · `student_id` · `match_id` · `rd_idle_steps smallint` (số bước "no games" áp trước trận) · `opponent jsonb` (≤ 1024 byte: `{rating, rd}` đã ghi hoặc đối thủ ảo) · `outcome numeric(2,1)` CHECK `IN (0, 0.5, 1)` · `rule_version_id` · `before jsonb`, `after jsonb` (≤ 2048 byte) · `created_at`. Chỉ INSERT; lần chạy lại của cùng `recompute_id` không ghi thêm (đã `done` thì bỏ qua).

### BracketNodeAnnotation — `competition.bracket_node_annotations` (Mới, TA)

`annotation_id` UUIDv7 PK · `tenant_id` · `tournament_id` · `node_id` · `kind varchar(32)` CHECK `IN ('match_voided')` · `void_id` · `reason_code varchar(64)` · `created_by uuid` · `created_at`. UNIQUE `(node_id, void_id)`. `bracket_nodes` **không** sửa.

### Bảng có sẵn — thêm giá trị CHECK / cột

| Bảng | Thay đổi | Ghi chú |
|---|---|---|
| `competition.competition_point_ledger` (TA, F106) | `source_type` CHECK thêm `match_void`; `reason` CHECK thêm `void` | bút toán bù `source_id = void_id`, `day_key` = ngày ICT của `match_ended_at` (để vào đúng kỳ), unique `(source_type, source_id, student_id)` giữ idempotent |
| `competition.leaderboard_contributions` (TA, F106) | `source_type` thêm `xp_void`; CHECK `amount >= 0 OR source_type = 'xp_void'` | bù XP của bảng `friends_xp_weekly`, `day_key` = ngày trận gốc |
| `competition.integrity_signals` (T, F105) | Không đổi | consumer F142 chỉ đọc |
| `competition.rating_changes`, `ratings`, `bracket_nodes`, `match_results`, `leaderboard_snapshots` | Không đổi cấu trúc; `rating_changes`/`match_results`/`bracket_nodes`/`leaderboard_snapshots` không bao giờ bị sửa bởi F142 | `ratings` (read model) cập nhật giá trị khi tính lại |
| `game.xp_ledger` (DB `eduworld_game`, F074) | `source_type` CHECK (nếu có) thêm `match_void` | `reason_code = adjustment`, `idempotency_key = match_void:<void_id>:<xp_entry_id gốc>` |
| `game.season_point_ledger`, `game.event_point_ledger` (DB `eduworld_game`, F077) | `source_code` thêm `match.voided` (danh mục nguồn điểm của module game) | `delta` âm, `source_event_id` = `event_id` của `match.voided`; tìm bút toán gốc theo `source_code = 'match.completed'` và `source_event_id = completed_event_id` |
| `game.match_void_compensations` (DB `eduworld_game`) | **Mới**, T: `tenant_id`, `void_id`, `student_id` PK `(void_id, student_id)` · `xp_entries`, `season_point_entries`, `event_point_entries int` · `processed_at` | đánh dấu đã xử lý cho idempotency và facade `getMatchVoidCompensation` |
| `social.notifications` (DB `eduworld_chat`, F123) | `kind` CHECK thêm `match_result_adjusted` | idempotent theo `(kind, ref_id = void_id, user_id)` |

## 2. Vòng đời / trạng thái

```mermaid
stateDiagram-v2
  [*] --> open: tín hiệu đạt ngưỡng / mở thủ công
  open --> dismissed: đóng không xử lý (ghi chú)
  open --> void_requested: đề xuất vô hiệu
  void_requested --> open: người thứ hai từ chối
  void_requested --> voided: người thứ hai duyệt
  dismissed --> [*]
  voided --> [*]
```

`match_voids`: `pending_approval → approved | rejected` (không quay lại). `rating_recomputes`: `pending → done | not_applicable | failed`; `failed → pending` do job quét lại (lùi dần, tối đa 10 lần rồi giữ `failed` và bắn alert).

## 3. Quy tắc kiểm tra dữ liệu

- Điều kiện vô hiệu và cửa sổ: [ANTI_CHEAT §9.1](../../docs/10-security/ANTI_CHEAT.md#91-quy-trình-vô-hiệu-kết-quả-trận-confirmed--owner-chốt-hết-2026-12-03) (`match_void_window_days`, mùa `active`); ngưỡng mở mục `integrity_review_min_score`.
- Thuật toán tính lại chuỗi: [COMPETITION_SYSTEM §7.5](../../docs/01-game-design/COMPETITION_SYSTEM.md#75-trận-bị-vô-hiệu-tính-lại-chuỗi-rating-adr-0109) (ADR-0109 mục 5) — hàm thuần `ranking.Replay(start, steps, rules)` dùng lại `glicko2.Update`.
- Chuỗi của một khóa rating = các `rating_changes` của học sinh cùng `(mode, subject_id, season_id)` sắp theo `match_results.ended_at`, trừ trận có `match_voids.status = 'approved'`; đối thủ lấy từ `rating_changes.before` của đối thủ cùng `match_id` (Team Battle: trung bình của đội đối phương như §7.3).
- Bút toán bù Points: `amount = −Σ amount` của bút toán `(source_type='match', source_id=match_id, student_id)`, kẹp để `competition_points` của mùa không âm.
- `decided_by <> requested_by` (CHECK + use case); duyệt kiểm lại cửa sổ.
- Không dữ liệu thô: `integrity_reviews` không chép `evidence` hay câu trả lời; chi tiết đọc `integrity_signals.evidence` và tóm tắt khi trả (R14).

## 4. Event / outbox

| Event | Khi nào | Payload schema |
|---|---|---|
| `match.voided` phát | `ApproveMatchVoid` commit (cùng transaction) | `specs/events/payloads/competition/match.voided.v1.schema.json` (nháp [contracts/events](contracts/events/match.voided.v1.schema.json)) |
| `rating.recomputed` phát | Mỗi khóa rating tính lại xong (cùng transaction cập nhật `ratings`) | `specs/events/payloads/competition/rating.recomputed.v1.schema.json` (nháp [contracts/events](contracts/events/rating.recomputed.v1.schema.json)) |
| `competition_points.awarded` phát (owner F106) | Bút toán bù Points trong transaction duyệt | `specs/events/payloads/competition/competition_points.awarded.v1.schema.json` (`source_type = match_void`) |
| `xp.awarded` phát ở module game (owner F074) | Bút toán bù XP của consumer `game.match_void_compensation` | `specs/events/payloads/game/xp.awarded.v1.schema.json` (âm, `source_type = match_void`) |
