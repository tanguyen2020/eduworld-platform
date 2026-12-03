package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/integrity"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/ranking"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
)

// IntegrityStore implements write.IntegrityRepository and write.RecomputeRepository on eduworld_competition (F142). Every
// statement runs in the transaction of ctx: the TenantScope of the match or of the student (RLS + infra.current_tenant_id()),
// or SystemPlatformScope for the retry job listing ids across tenants.
type IntegrityStore struct{}

var (
	_ write.IntegrityRepository = IntegrityStore{}
	_ write.RecomputeRepository = IntegrityStore{}
)

func nullUUID(v uuid.NullUUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}
	x := v.UUID
	return &x
}

func nullTime(v sql.NullTime) *time.Time {
	if !v.Valid {
		return nil
	}
	x := v.Time.UTC()
	return &x
}

func nullStrPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	x := v.String
	return &x
}

// Match implements write.IntegrityRepository.
func (IntegrityStore) Match(ctx context.Context, id uuid.UUID) (*write.IntegrityMatch, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	var m write.IntegrityMatch
	var trn, node, completed uuid.NullUUID
	var ended sql.NullTime
	// tenancyguard:ok competition.matches/match_results are G*: the match of a participant row of the session tenant, live rows
	err = t.QueryRowContext(ctx, `SELECT m.match_id, m.mode, m.matchmaking_type, m.status, m.ranked, m.is_bot, m.subject_id, m.grade_level,
			m.tournament_id, m.tournament_node_id, COALESCE(m.ended_at, r.verified_at), r.match_id IS NOT NULL, COALESCE(r.rated, false),
			r.completed_event_id
		FROM competition.matches m LEFT JOIN competition.match_results r ON r.match_id = m.match_id AND r.deleted_at IS NULL
		WHERE m.match_id = $1 AND m.deleted_at IS NULL AND EXISTS (SELECT 1 FROM competition.match_participants p
			WHERE p.match_id = m.match_id AND p.tenant_id = infra.current_tenant_id() AND p.deleted_at IS NULL)`, id).Scan(&m.ID, &m.Mode, &m.Type,
		&m.Status, &m.Ranked, &m.IsBot, &m.SubjectID, &m.Grade, &trn, &node, &ended, &m.HasResult, &m.Rated, &completed)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("integrity match: %w", err)
	}
	m.TournamentID, m.TournamentNodeID, m.CompletedEventID = nullUUID(trn), nullUUID(node), nullUUID(completed)
	if ended.Valid {
		m.EndedAt = ended.Time.UTC()
	}
	// tenancyguard:ok participant rows of the session tenant (RLS T + infra.current_tenant_id()), live rows
	rows, err := t.QueryContext(ctx, `SELECT student_id, tenant_id, school_id, team_no, COALESCE(outcome, '') FROM competition.match_participants
		WHERE match_id = $1 AND tenant_id = infra.current_tenant_id() AND deleted_at IS NULL ORDER BY team_no, student_id`, id)
	if err != nil {
		return nil, fmt.Errorf("integrity participants: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var p write.IntegrityParticipant
		if err := rows.Scan(&p.StudentID, &p.TenantID, &p.SchoolID, &p.Team, &p.Outcome); err != nil {
			return nil, err
		}
		m.Participants = append(m.Participants, p)
	}
	return &m, rows.Err()
}

// Signals implements write.IntegrityRepository.
func (IntegrityStore) Signals(ctx context.Context, match uuid.UUID) (write.SignalTotals, error) {
	t, err := tx(ctx)
	if err != nil {
		return write.SignalTotals{}, err
	}
	var s write.SignalTotals
	var types []byte
	var last sql.NullTime
	// tenancyguard:ok append-only integrity_signals of the session tenant (RLS + infra.current_tenant_id()), no deleted_at (TA)
	err = t.QueryRowContext(ctx, `SELECT count(*), COALESCE(sum(score), 0)::float8,
			COALESCE(jsonb_agg(DISTINCT signal_type) FILTER (WHERE signal_type IS NOT NULL), '[]'::jsonb)::text, max(created_at)
		FROM competition.integrity_signals WHERE match_id = $1 AND tenant_id = infra.current_tenant_id()`, match).Scan(&s.Count, &s.Score,
		&types, &last)
	if err != nil {
		return s, fmt.Errorf("integrity signals: %w", err)
	}
	if err := json.Unmarshal(types, &s.Types); err != nil {
		return s, err
	}
	s.Last = nullTime(last)
	return s, nil
}

const reviewCols = `review_id, tenant_id, match_id, mode, ranked, tournament_id, subject_id, season_id, grade_level, match_ended_at, source,
	status, signal_count, score_total::float8, to_jsonb(signal_types)::text, last_signal_at, void_id, opened_by, resolution_note, resolved_by,
	resolved_at, created_at, version`

func scanReview(s scanner) (write.ReviewRow, error) {
	var r write.ReviewRow
	var trn, void, opened, resolvedBy uuid.NullUUID
	var last, resolvedAt sql.NullTime
	var note sql.NullString
	var types []byte
	if err := s.Scan(&r.ID, &r.Tenant, &r.MatchID, &r.Mode, &r.Ranked, &trn, &r.SubjectID, &r.SeasonID, &r.Grade, &r.EndedAt, &r.Source,
		&r.Status, &r.SignalCount, &r.ScoreTotal, &types, &last, &void, &opened, &note, &resolvedBy, &resolvedAt, &r.CreatedAt, &r.Version); err != nil {
		return r, err
	}
	_ = json.Unmarshal(types, &r.SignalTypes)
	r.TournamentID, r.VoidID, r.OpenedBy, r.ResolvedBy = nullUUID(trn), nullUUID(void), nullUUID(opened), nullUUID(resolvedBy)
	r.LastSignalAt, r.ResolvedAt, r.ResolutionNote = nullTime(last), nullTime(resolvedAt), nullStrPtr(note)
	r.EndedAt, r.CreatedAt = r.EndedAt.UTC(), r.CreatedAt.UTC()
	return r, nil
}

func oneReview(ctx context.Context, q string, args ...any) (*write.ReviewRow, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	r, err := scanReview(t.QueryRowContext(ctx, q, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("integrity review: %w", err)
	}
	return &r, nil
}

// OpenReview implements write.IntegrityRepository.
func (IntegrityStore) OpenReview(ctx context.Context, match uuid.UUID) (*write.ReviewRow, error) {
	// tenancyguard:ok integrity_reviews of the session tenant (RLS + infra.current_tenant_id()), live rows, locked
	return oneReview(ctx, `SELECT `+reviewCols+` FROM competition.integrity_reviews WHERE match_id = $1 AND tenant_id = infra.current_tenant_id()
		AND status IN ('open','void_requested') AND deleted_at IS NULL FOR UPDATE`, match)
}

// Review implements write.IntegrityRepository.
func (IntegrityStore) Review(ctx context.Context, id uuid.UUID) (*write.ReviewRow, error) {
	// tenancyguard:ok integrity_reviews of the session tenant (RLS + infra.current_tenant_id()), live row, locked
	return oneReview(ctx, `SELECT `+reviewCols+` FROM competition.integrity_reviews WHERE review_id = $1 AND tenant_id = infra.current_tenant_id()
		AND deleted_at IS NULL FOR UPDATE`, id)
}

func typesJSON(ts []string) string {
	if ts == nil {
		ts = []string{}
	}
	b, _ := json.Marshal(ts)
	return string(b)
}

// InsertReview implements write.IntegrityRepository.
func (IntegrityStore) InsertReview(ctx context.Context, r write.ReviewRow) (bool, error) {
	// tenancyguard:ok insert of a review of the session tenant (RLS WITH CHECK); unique partial (match_id) of the open reviews
	return exec(ctx, `INSERT INTO competition.integrity_reviews (review_id, tenant_id, match_id, mode, ranked, tournament_id, subject_id, season_id,
			grade_level, match_ended_at, source, status, signal_count, score_total, signal_types, last_signal_at, opened_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14,
			ARRAY(SELECT jsonb_array_elements_text($15::jsonb))::varchar(64)[], $16, $17)
		ON CONFLICT DO NOTHING`, r.ID, r.Tenant, r.MatchID, r.Mode, r.Ranked, r.TournamentID, r.SubjectID, r.SeasonID, r.Grade, r.EndedAt,
		r.Source, r.Status, r.SignalCount, r.ScoreTotal, typesJSON(r.SignalTypes), r.LastSignalAt, r.OpenedBy)
}

// RefreshSignals implements write.IntegrityRepository.
func (IntegrityStore) RefreshSignals(ctx context.Context, id uuid.UUID, s write.SignalTotals) error {
	types := s.Types
	if len(types) > 20 {
		types = types[:20]
	}
	// tenancyguard:ok update of a locked review of the session tenant, live row
	_, err := exec(ctx, `UPDATE competition.integrity_reviews SET signal_count = $2, score_total = $3,
			signal_types = ARRAY(SELECT jsonb_array_elements_text($4::jsonb))::varchar(64)[], last_signal_at = $5, updated_at = now(),
			version = version + 1
		WHERE review_id = $1 AND tenant_id = infra.current_tenant_id() AND deleted_at IS NULL`, id, s.Count, s.Score, typesJSON(types), s.Last)
	return err
}

// SaveReview implements write.IntegrityRepository.
func (IntegrityStore) SaveReview(ctx context.Context, r write.ReviewRow) error {
	// tenancyguard:ok update of a locked review of the session tenant, live row, optimistic version
	ok, err := exec(ctx, `UPDATE competition.integrity_reviews SET status = $3, void_id = $4, resolution_note = $5, resolved_by = $6,
			resolved_at = $7, updated_at = now(), version = version + 1
		WHERE review_id = $1 AND tenant_id = infra.current_tenant_id() AND version = $2 AND deleted_at IS NULL`, r.ID, r.Version, r.Status, r.VoidID,
		r.ResolutionNote, r.ResolvedBy, r.ResolvedAt)
	if err != nil {
		return fmt.Errorf("save review: %w", err)
	}
	if !ok {
		return fmt.Errorf("save review %s: version conflict", r.ID)
	}
	return nil
}

const voidCols = `void_id, tenant_id, match_id, review_id, mode, ranked, rated, season_id, subject_id, grade_level, tournament_id,
	tournament_node_id, match_ended_at, completed_event_id, reason_code, reason_note, status, requested_by, requested_at, decided_by, decided_at,
	decision_note, points_entries, bracket_annotated, version`

func scanVoid(s scanner) (write.VoidRow, error) {
	var v write.VoidRow
	var review, trn, node, completed, decidedBy uuid.NullUUID
	var decidedAt sql.NullTime
	var note sql.NullString
	if err := s.Scan(&v.ID, &v.Tenant, &v.MatchID, &review, &v.Mode, &v.Ranked, &v.Rated, &v.SeasonID, &v.SubjectID, &v.Grade, &trn, &node,
		&v.EndedAt, &completed, &v.ReasonCode, &v.ReasonNote, &v.Status, &v.RequestedBy, &v.RequestedAt, &decidedBy, &decidedAt, &note,
		&v.PointsEntries, &v.BracketAnnotated, &v.Version); err != nil {
		return v, err
	}
	v.ReviewID, v.TournamentID, v.TournamentNodeID, v.CompletedEventID, v.DecidedBy = nullUUID(review), nullUUID(trn), nullUUID(node),
		nullUUID(completed), nullUUID(decidedBy)
	v.DecidedAt, v.DecisionNote = nullTime(decidedAt), nullStrPtr(note)
	v.EndedAt, v.RequestedAt = v.EndedAt.UTC(), v.RequestedAt.UTC()
	return v, nil
}

func oneVoid(ctx context.Context, q string, args ...any) (*write.VoidRow, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	v, err := scanVoid(t.QueryRowContext(ctx, q, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("match void: %w", err)
	}
	return &v, nil
}

// LiveVoid implements write.IntegrityRepository.
func (IntegrityStore) LiveVoid(ctx context.Context, match uuid.UUID) (*write.VoidRow, error) {
	// tenancyguard:ok match_voids of the session tenant (RLS + infra.current_tenant_id()), live rows
	return oneVoid(ctx, `SELECT `+voidCols+` FROM competition.match_voids WHERE match_id = $1 AND tenant_id = infra.current_tenant_id()
		AND status IN ('pending_approval','approved') AND deleted_at IS NULL`, match)
}

// Void implements write.IntegrityRepository.
func (IntegrityStore) Void(ctx context.Context, id uuid.UUID) (*write.VoidRow, error) {
	// tenancyguard:ok match_voids of the session tenant (RLS + infra.current_tenant_id()), live row, locked
	return oneVoid(ctx, `SELECT `+voidCols+` FROM competition.match_voids WHERE void_id = $1 AND tenant_id = infra.current_tenant_id()
		AND deleted_at IS NULL FOR UPDATE`, id)
}

// InsertVoid implements write.IntegrityRepository.
func (IntegrityStore) InsertVoid(ctx context.Context, v write.VoidRow) (bool, error) {
	// tenancyguard:ok insert of a void of the session tenant (RLS WITH CHECK); unique partial (match_id) of the live voids
	return exec(ctx, `INSERT INTO competition.match_voids (void_id, tenant_id, match_id, review_id, mode, ranked, rated, season_id, subject_id,
			grade_level, tournament_id, tournament_node_id, match_ended_at, completed_event_id, reason_code, reason_note, status, requested_by,
			requested_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
		ON CONFLICT DO NOTHING`, v.ID, v.Tenant, v.MatchID, v.ReviewID, v.Mode, v.Ranked, v.Rated, v.SeasonID, v.SubjectID, v.Grade, v.TournamentID,
		v.TournamentNodeID, v.EndedAt, v.CompletedEventID, v.ReasonCode, v.ReasonNote, v.Status, v.RequestedBy, v.RequestedAt)
}

// SaveVoid implements write.IntegrityRepository.
func (IntegrityStore) SaveVoid(ctx context.Context, v write.VoidRow) error {
	// tenancyguard:ok update of a locked void of the session tenant, live row, optimistic version
	ok, err := exec(ctx, `UPDATE competition.match_voids SET status = $3, review_id = $4, decided_by = $5, decided_at = $6, decision_note = $7,
			points_entries = $8, bracket_annotated = $9, updated_at = now(), version = version + 1
		WHERE void_id = $1 AND tenant_id = infra.current_tenant_id() AND version = $2 AND deleted_at IS NULL`, v.ID, v.Version, v.Status, v.ReviewID,
		v.DecidedBy, v.DecidedAt, v.DecisionNote, v.PointsEntries, v.BracketAnnotated)
	if err != nil {
		return fmt.Errorf("save void: %w", err)
	}
	if !ok {
		return fmt.Errorf("save void %s: version conflict", v.ID)
	}
	return nil
}

// MatchPoints implements write.IntegrityRepository.
func (IntegrityStore) MatchPoints(ctx context.Context, match uuid.UUID) ([]write.MatchPoints, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok append-only ledger of the session tenant (RLS + infra.current_tenant_id()), no deleted_at (TA)
	rows, err := t.QueryContext(ctx, `SELECT student_id, school_id, grade_level, season_id, subject_id, topic_id, mode, COALESCE(SUM(amount), 0),
			min(day_key)
		FROM competition.competition_point_ledger WHERE source_type = 'match' AND source_id = $1 AND tenant_id = infra.current_tenant_id()
		GROUP BY student_id, school_id, grade_level, season_id, subject_id, topic_id, mode ORDER BY student_id`, match)
	if err != nil {
		return nil, fmt.Errorf("match points: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []write.MatchPoints
	for rows.Next() {
		var p write.MatchPoints
		var subject, topic uuid.NullUUID
		var mode sql.NullString
		if err := rows.Scan(&p.StudentID, &p.SchoolID, &p.Grade, &p.SeasonID, &subject, &topic, &mode, &p.Amount, &p.Day); err != nil {
			return nil, err
		}
		p.SubjectID, p.TopicID, p.Mode = nullUUID(subject), nullUUID(topic), nullStrPtr(mode)
		out = append(out, p)
	}
	return out, rows.Err()
}

// RatedStudents implements write.IntegrityRepository.
func (IntegrityStore) RatedStudents(ctx context.Context, match uuid.UUID) (map[uuid.UUID]bool, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok append-only rating_changes of the session tenant (RLS + infra.current_tenant_id()), no deleted_at (TA)
	rows, err := t.QueryContext(ctx, `SELECT student_id FROM competition.rating_changes WHERE match_id = $1 AND tenant_id = infra.current_tenant_id()`,
		match)
	if err != nil {
		return nil, fmt.Errorf("rated students: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[uuid.UUID]bool{}
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func jsonOrNil(m map[string]any) any {
	if m == nil {
		return nil
	}
	b, _ := json.Marshal(m)
	return string(b)
}

// InsertRecompute implements write.IntegrityRepository.
func (IntegrityStore) InsertRecompute(ctx context.Context, r write.RecomputeRow) error {
	// tenancyguard:ok insert of a recompute of the session tenant (RLS WITH CHECK); unique (void, student, key)
	_, err := exec(ctx, `INSERT INTO competition.rating_recomputes (recompute_id, tenant_id, school_id, void_id, student_id, subject_id, season_id,
			mode, status, completed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT DO NOTHING`, r.ID, r.TenantID, r.SchoolID, r.VoidID, r.StudentID, r.SubjectID,
		r.SeasonID, r.Mode, r.Status, r.CompletedAt)
	return err
}

// InsertAnnotation implements write.IntegrityRepository.
func (IntegrityStore) InsertAnnotation(ctx context.Context, a write.Annotation) (bool, error) {
	// tenancyguard:ok append-only annotation of the session tenant (RLS WITH CHECK); unique (node_id, void_id)
	return exec(ctx, `INSERT INTO competition.bracket_node_annotations (annotation_id, tenant_id, created_by, tournament_id, node_id, kind, void_id,
			reason_code)
		VALUES ($1, $2, $3, $4, $5, 'match_voided', $6, $7) ON CONFLICT (node_id, void_id) DO NOTHING`, ids.New(), a.TenantID, a.CreatedBy,
		a.TournamentID, a.NodeID, a.VoidID, a.ReasonCode)
}

const recomputeCols = `recompute_id, tenant_id, school_id, void_id, student_id, subject_id, season_id, mode, status, from_match_id,
	matches_replayed, before::text, after::text, attempts, next_attempt_at, last_error, completed_at, version`

func scanRecompute(s scanner) (write.RecomputeRow, error) {
	var r write.RecomputeRow
	var from uuid.NullUUID
	var before, after, lastErr sql.NullString
	var next, completed sql.NullTime
	if err := s.Scan(&r.ID, &r.TenantID, &r.SchoolID, &r.VoidID, &r.StudentID, &r.SubjectID, &r.SeasonID, &r.Mode, &r.Status, &from, &r.Replayed,
		&before, &after, &r.Attempts, &next, &lastErr, &completed, &r.Version); err != nil {
		return r, err
	}
	r.FromMatchID, r.NextAttemptAt, r.LastError, r.CompletedAt = nullUUID(from), nullTime(next), nullStrPtr(lastErr), nullTime(completed)
	if before.Valid {
		_ = json.Unmarshal([]byte(before.String), &r.Before)
	}
	if after.Valid {
		_ = json.Unmarshal([]byte(after.String), &r.After)
	}
	return r, nil
}

// Recomputes implements write.RecomputeRepository.
func (IntegrityStore) Recomputes(ctx context.Context, void uuid.UUID, statuses []string) ([]write.RecomputeRow, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok rating_recomputes of the session tenant (RLS + infra.current_tenant_id()), live rows, locked
	rows, err := t.QueryContext(ctx, `SELECT `+recomputeCols+` FROM competition.rating_recomputes WHERE void_id = $1
		AND tenant_id = infra.current_tenant_id() AND status = ANY($2::text[]) AND deleted_at IS NULL ORDER BY student_id, mode FOR UPDATE`,
		void, statuses)
	if err != nil {
		return nil, fmt.Errorf("recomputes: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []write.RecomputeRow
	for rows.Next() {
		r, err := scanRecompute(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Recompute implements write.RecomputeRepository.
func (IntegrityStore) Recompute(ctx context.Context, id uuid.UUID) (*write.RecomputeRow, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok rating_recomputes of the session tenant (RLS + infra.current_tenant_id()), live row, locked
	r, err := scanRecompute(t.QueryRowContext(ctx, `SELECT `+recomputeCols+` FROM competition.rating_recomputes WHERE recompute_id = $1
		AND tenant_id = infra.current_tenant_id() AND deleted_at IS NULL FOR UPDATE`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("recompute: %w", err)
	}
	return &r, nil
}

// recorded is the JSON of rating_changes.before/after (F106 ratingJSON).
type recorded struct {
	Rating     float64 `json:"rating"`
	RD         float64 `json:"rd"`
	Volatility float64 `json:"volatility"`
	Tier       *string `json:"tier_code"`
	Games      int     `json:"games_played"`
}

func (r recorded) state() ranking.State {
	s := ranking.State{Rating: ranking.Rating{R: r.Rating, RD: r.RD, Sigma: r.Volatility}, Games: r.Games}
	if r.Tier != nil {
		s.Tier = *r.Tier
	}
	return s
}

// Chain implements write.RecomputeRepository.
func (IntegrityStore) Chain(ctx context.Context, student uuid.UUID, mode string, subject, season uuid.UUID) ([]write.ChainChange, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok append-only rating_changes of the session tenant (RLS + infra.current_tenant_id()); matches is G* reached by the
	// match id of the change; match_voids of the same tenant, live rows
	rows, err := t.QueryContext(ctx, `SELECT c.match_id, COALESCE(m.ended_at, c.created_at), c.before::text, c.rule_version_id,
			EXISTS (SELECT 1 FROM competition.match_voids v WHERE v.match_id = c.match_id AND v.tenant_id = c.tenant_id AND v.status = 'approved'
				AND v.deleted_at IS NULL)
		FROM competition.rating_changes c JOIN competition.matches m ON m.match_id = c.match_id
		WHERE c.tenant_id = infra.current_tenant_id() AND c.student_id = $1 AND c.mode = $2 AND c.subject_id = $3 AND c.season_id = $4
		ORDER BY COALESCE(m.ended_at, c.created_at), c.match_id`, student, mode, subject, season)
	if err != nil {
		return nil, fmt.Errorf("rating chain: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []write.ChainChange
	for rows.Next() {
		var c write.ChainChange
		var before string
		if err := rows.Scan(&c.MatchID, &c.EndedAt, &before, &c.RuleVersion, &c.Voided); err != nil {
			return nil, err
		}
		var r recorded
		if err := json.Unmarshal([]byte(before), &r); err != nil {
			return nil, err
		}
		c.Before, c.EndedAt = r.state(), c.EndedAt.UTC()
		out = append(out, c)
	}
	return out, rows.Err()
}

// Opponents implements write.RecomputeRepository.
func (IntegrityStore) Opponents(ctx context.Context, match, student uuid.UUID) (int, string, []write.ChainOpponent, error) {
	t, err := tx(ctx)
	if err != nil {
		return 0, "", nil, err
	}
	// tenancyguard:ok participant rows of the session tenant (RLS T + infra.current_tenant_id()), live rows; rating_changes TA of the
	// same tenant
	rows, err := t.QueryContext(ctx, `SELECT p.student_id, p.team_no, COALESCE(p.outcome, ''), c.before::text
		FROM competition.match_participants p LEFT JOIN competition.rating_changes c ON c.match_id = p.match_id AND c.student_id = p.student_id
			AND c.tenant_id = p.tenant_id
		WHERE p.match_id = $1 AND p.tenant_id = infra.current_tenant_id() AND p.deleted_at IS NULL ORDER BY p.student_id`, match)
	if err != nil {
		return 0, "", nil, fmt.Errorf("chain opponents: %w", err)
	}
	defer func() { _ = rows.Close() }()
	team, outcome := 0, ""
	var others []write.ChainOpponent
	for rows.Next() {
		var o write.ChainOpponent
		var before sql.NullString
		if err := rows.Scan(&o.StudentID, &o.Team, &o.Outcome, &before); err != nil {
			return 0, "", nil, err
		}
		if before.Valid {
			var r recorded
			if err := json.Unmarshal([]byte(before.String), &r); err != nil {
				return 0, "", nil, err
			}
			o.Rating, o.Rated = r.state().Rating, true
		}
		if o.StudentID == student {
			team, outcome = o.Team, o.Outcome
			continue
		}
		others = append(others, o)
	}
	return team, outcome, others, rows.Err()
}

// RulesVersion implements write.RecomputeRepository.
func (IntegrityStore) RulesVersion(ctx context.Context, id uuid.UUID) (ranking.Rules, error) {
	t, err := tx(ctx)
	if err != nil {
		return ranking.Rules{}, err
	}
	var payload []byte
	// tenancyguard:ok platform configuration (G table game_config_versions, no tenant), live row
	if err := t.QueryRowContext(ctx, `SELECT payload FROM competition.game_config_versions WHERE config_version_id = $1 AND deleted_at IS NULL`,
		id).Scan(&payload); err != nil {
		return ranking.Rules{}, fmt.Errorf("ranking rules %s: %w", id, err)
	}
	return ranking.ParseRules(payload)
}

// InsertStep implements write.RecomputeRepository.
func (IntegrityStore) InsertStep(ctx context.Context, s write.RecomputeStepRow) error {
	// tenancyguard:ok append-only step of the session tenant (RLS WITH CHECK); unique (recompute_id, seq)
	_, err := exec(ctx, `INSERT INTO competition.rating_recompute_steps (step_id, tenant_id, recompute_id, seq, student_id, match_id, rd_idle_steps,
			opponent, outcome, rule_version_id, before, after)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9, $10, $11::jsonb, $12::jsonb) ON CONFLICT (recompute_id, seq) DO NOTHING`, ids.New(),
		s.TenantID, s.RecomputeID, s.Seq, s.StudentID, s.MatchID, min(s.IdleSteps, 32767), jsonOrNil(s.Opponent), s.Outcome, s.RuleVersionID,
		jsonOrNil(s.Before), jsonOrNil(s.After))
	return err
}

// SaveRecompute implements write.RecomputeRepository.
func (IntegrityStore) SaveRecompute(ctx context.Context, r write.RecomputeRow) error {
	// tenancyguard:ok update of a locked recompute of the session tenant, live row, optimistic version
	ok, err := exec(ctx, `UPDATE competition.rating_recomputes SET status = $3, from_match_id = $4, matches_replayed = $5, before = $6::jsonb,
			after = $7::jsonb, attempts = $8, next_attempt_at = $9, last_error = $10, completed_at = $11, updated_at = now(), version = version + 1
		WHERE recompute_id = $1 AND tenant_id = infra.current_tenant_id() AND version = $2 AND deleted_at IS NULL`, r.ID, r.Version, r.Status,
		r.FromMatchID, r.Replayed, jsonOrNil(r.Before), jsonOrNil(r.After), min(r.Attempts, 32767), r.NextAttemptAt, r.LastError, r.CompletedAt)
	if err != nil {
		return fmt.Errorf("save recompute: %w", err)
	}
	if !ok {
		return fmt.Errorf("save recompute %s: version conflict", r.ID)
	}
	return nil
}

// Due implements write.RecomputeRepository: pending rows left by a consumer failure (older than two minutes) and failed
// rows whose next attempt is due, under the retry bound.
func (IntegrityStore) Due(ctx context.Context, at time.Time, maxAttempts, limit int) ([]write.RecomputeRef, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok platform job (SystemPlatformScope) listing ids across tenants; each recompute then runs in its TenantScope; live rows
	rows, err := t.QueryContext(ctx, `SELECT recompute_id, tenant_id, void_id FROM competition.rating_recomputes
		WHERE deleted_at IS NULL AND attempts < $2 AND ((status = 'pending' AND updated_at <= $1::timestamptz - interval '2 minutes')
			OR (status = 'failed' AND next_attempt_at <= $1))
		ORDER BY updated_at LIMIT $3`, at, maxAttempts, limit)
	if err != nil {
		return nil, fmt.Errorf("due recomputes: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []write.RecomputeRef
	for rows.Next() {
		var r write.RecomputeRef
		if err := rows.Scan(&r.ID, &r.TenantID, &r.VoidID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ReviewStatusOpen is used by the read side: the statuses counted as open.
var ReviewStatusOpen = []string{integrity.ReviewOpen, integrity.ReviewVoidRequested}

// OpenReviews implements write.RecomputeRepository (gauge eduworld_integrity_reviews_open by mode).
func (IntegrityStore) OpenReviews(ctx context.Context) (map[string]int, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok platform job (SystemPlatformScope) counting open reviews by mode across tenants (no tenant id leaves the query); live rows
	rows, err := t.QueryContext(ctx, `SELECT mode, count(*) FROM competition.integrity_reviews
		WHERE status IN ('open','void_requested') AND deleted_at IS NULL GROUP BY mode`)
	if err != nil {
		return nil, fmt.Errorf("open reviews: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]int{}
	for rows.Next() {
		var mode string
		var n int
		if err := rows.Scan(&mode, &n); err != nil {
			return nil, err
		}
		out[mode] = n
	}
	return out, rows.Err()
}

// VoidEndedAt implements command.VoidDays: the end of the match of an approved void of the session tenant.
func (IntegrityStore) VoidEndedAt(ctx context.Context, void uuid.UUID) (time.Time, bool, error) {
	t, err := tx(ctx)
	if err != nil {
		return time.Time{}, false, err
	}
	var at time.Time
	// tenancyguard:ok match_voids of the session tenant (RLS + infra.current_tenant_id()), live row
	err = t.QueryRowContext(ctx, `SELECT match_ended_at FROM competition.match_voids WHERE void_id = $1 AND status = 'approved'
		AND tenant_id = infra.current_tenant_id() AND deleted_at IS NULL`, void).Scan(&at)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("void ended at: %w", err)
	}
	return at.UTC(), true, nil
}
