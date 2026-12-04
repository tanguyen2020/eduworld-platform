package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port/read"
)

// IntegrityRead implements read.IntegrityReader (READ ONLY transaction of ctx, F142). The lists run either in the
// CrossTenantScope of System Admin or under the audited bypass system_admin_cross_tenant (platform pool): the tenant
// filter is then explicit in SQL ($1 every tenant, or tenant_id = ANY($2)). The other reads run in the TenantScope of
// X-Tenant-Id (RLS + infra.current_tenant_id()).
type IntegrityRead struct{}

var _ read.IntegrityReader = IntegrityRead{}

const reviewReadCols = `r.review_id, r.tenant_id, r.match_id, r.mode, r.ranked, r.tournament_id, r.subject_id, r.season_id, r.grade_level,
	r.match_ended_at, r.status, r.source, r.score_total::float8, r.void_id, r.resolution_note, r.resolved_by, r.resolved_at, s.ends_at,
	COALESCE(s.status = 'active', false), r.created_at, r.updated_at`

const reviewReadFrom = ` FROM competition.integrity_reviews r LEFT JOIN competition.seasons s ON s.season_id = r.season_id AND s.deleted_at IS NULL`

func scanReviewRecord(s interface{ Scan(...any) error }) (read.ReviewRecord, error) {
	var r read.ReviewRecord
	var trn, void, resolvedBy uuid.NullUUID
	var resolvedAt, ends sql.NullTime
	var note sql.NullString
	if err := s.Scan(&r.ID, &r.TenantID, &r.MatchID, &r.Mode, &r.Ranked, &trn, &r.SubjectID, &r.SeasonID, &r.Grade, &r.EndedAt, &r.Status,
		&r.Source, &r.ScoreTotal, &void, &note, &resolvedBy, &resolvedAt, &ends, &r.SeasonActive, &r.CreatedAt, &r.UpdatedAt); err != nil {
		return r, err
	}
	r.TournamentID, r.VoidID, r.ResolvedBy = nullUUID(trn), nullUUID(void), nullUUID(resolvedBy)
	r.ResolutionNote, r.ResolvedAt, r.SeasonEndsAt = nullStrPtr(note), nullTime(resolvedAt), nullTime(ends)
	r.EndedAt, r.CreatedAt, r.UpdatedAt = r.EndedAt.UTC(), r.CreatedAt.UTC(), r.UpdatedAt.UTC()
	return r, nil
}

func keysetArgs(k *read.IntegrityKeyset) (bool, time.Time, uuid.UUID) {
	if k == nil {
		return false, time.Time{}, uuid.Nil
	}
	return true, k.At, k.ID
}

// Reviews implements read.IntegrityReader: newest first, keyset (created_at, review_id).
func (IntegrityRead) Reviews(ctx context.Context, f read.ReviewFilter) ([]read.ReviewRecord, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	has, at, id := keysetArgs(f.After)
	// tenancyguard:ok cross-tenant list of System Admin: explicit tenant filter ($1 audited bypass, or tenant_id = ANY($2) of the
	// CrossTenantScope), live rows; seasons is a G table
	rows, err := t.QueryContext(ctx, `SELECT `+reviewReadCols+reviewReadFrom+`
		WHERE ($1 OR r.tenant_id = ANY($2::uuid[])) AND r.deleted_at IS NULL
			AND ($3 = '' OR r.status = $3) AND ($4 = '' OR r.mode = $4)
			AND (NOT $5 OR (r.created_at, r.review_id) < ($6, $7))
		ORDER BY r.created_at DESC, r.review_id DESC LIMIT $8`, f.AllTenants, uuidArray(f.TenantIDs), f.Status, f.Mode, has, at, id, f.Limit)
	if err != nil {
		return nil, fmt.Errorf("integrity reviews: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []read.ReviewRecord{}
	for rows.Next() {
		r, err := scanReviewRecord(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Review implements read.IntegrityReader (TenantScope of X-Tenant-Id: a review of another tenant is not found).
func (IntegrityRead) Review(ctx context.Context, id uuid.UUID) (*read.ReviewRecord, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok integrity_reviews of the session tenant (RLS + infra.current_tenant_id()), live row; seasons is a G table
	r, err := scanReviewRecord(t.QueryRowContext(ctx, `SELECT `+reviewReadCols+reviewReadFrom+`
		WHERE r.review_id = $1 AND r.tenant_id = infra.current_tenant_id() AND r.deleted_at IS NULL`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("integrity review: %w", err)
	}
	return &r, nil
}

// SignalCounts implements read.IntegrityReader.
func (IntegrityRead) SignalCounts(ctx context.Context, tenant uuid.UUID, matches []uuid.UUID) (map[uuid.UUID][]read.SignalCount, error) {
	out := map[uuid.UUID][]read.SignalCount{}
	if len(matches) == 0 {
		return out, nil
	}
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok append-only integrity_signals (TA, no deleted_at) of one explicit tenant of the rows already listed
	rows, err := t.QueryContext(ctx, `SELECT match_id, signal_type, count(*) FROM competition.integrity_signals
		WHERE tenant_id = $1 AND match_id = ANY($2::uuid[]) GROUP BY match_id, signal_type ORDER BY match_id, signal_type`,
		tenant, uuidArray(matches))
	if err != nil {
		return nil, fmt.Errorf("integrity signal counts: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var m uuid.UUID
		var c read.SignalCount
		if err := rows.Scan(&m, &c.Type, &c.Count); err != nil {
			return nil, err
		}
		out[m] = append(out[m], c)
	}
	return out, rows.Err()
}

// Participants implements read.IntegrityReader: ids, nickname and school only (R16).
func (IntegrityRead) Participants(ctx context.Context, tenant uuid.UUID, matches []uuid.UUID) (map[uuid.UUID][]read.ParticipantRecord, error) {
	out := map[uuid.UUID][]read.ParticipantRecord{}
	if len(matches) == 0 {
		return out, nil
	}
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok participant rows of one explicit tenant of the rows already listed, live rows; ref.player_profiles of the same
	// tenant (nickname only)
	rows, err := t.QueryContext(ctx, `SELECT p.match_id, p.student_id, p.tenant_id, p.school_id, p.team_no, COALESCE(pp.nickname, '')
		FROM competition.match_participants p
		LEFT JOIN ref.player_profiles pp ON pp.student_id = p.student_id AND pp.tenant_id = p.tenant_id
		WHERE p.tenant_id = $1 AND p.match_id = ANY($2::uuid[]) AND p.deleted_at IS NULL ORDER BY p.match_id, p.team_no, p.student_id`,
		tenant, uuidArray(matches))
	if err != nil {
		return nil, fmt.Errorf("integrity participants: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var m uuid.UUID
		var p read.ParticipantRecord
		if err := rows.Scan(&m, &p.StudentID, &p.TenantID, &p.SchoolID, &p.Team, &p.Nickname); err != nil {
			return nil, err
		}
		out[m] = append(out[m], p)
	}
	return out, rows.Err()
}

// Signals implements read.IntegrityReader (TenantScope of X-Tenant-Id).
func (IntegrityRead) Signals(ctx context.Context, match uuid.UUID) ([]read.SignalRecord, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok append-only integrity_signals (TA, no deleted_at) of the session tenant (RLS + infra.current_tenant_id())
	rows, err := t.QueryContext(ctx, `SELECT signal_id, student_id, signal_type, score::float8, evidence::text, created_at
		FROM competition.integrity_signals WHERE match_id = $1 AND tenant_id = infra.current_tenant_id()
		ORDER BY created_at, signal_id LIMIT 200`, match)
	if err != nil {
		return nil, fmt.Errorf("integrity signals: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []read.SignalRecord{}
	for rows.Next() {
		var s read.SignalRecord
		var ev []byte
		if err := rows.Scan(&s.ID, &s.StudentID, &s.Type, &s.Score, &ev, &s.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(ev, &s.Evidence)
		out = append(out, s)
	}
	return out, rows.Err()
}

// summaryQuestions is the part of match_results.summary the timeline reads (never a response or an answer key).
type summaryQuestions struct {
	Questions []struct {
		Index   int       `json:"index"`
		ShownAt time.Time `json:"shown_at"`
		Answers []struct {
			Student    uuid.UUID `json:"student_id"`
			Answered   bool      `json:"answered"`
			Correct    bool      `json:"is_correct"`
			ReceivedMS int64     `json:"received_ms"`
		} `json:"per_student"`
	} `json:"questions"`
}

// Timeline implements read.IntegrityReader: the closed questions of match_results.summary with a shown_at (server clock),
// the answers of the students of the session tenant only.
func (IntegrityRead) Timeline(ctx context.Context, match uuid.UUID) ([]read.TimelineRecord, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	var raw []byte
	// tenancyguard:ok match_results is G*: the result of a match with a participant row of the session tenant, live rows
	err = t.QueryRowContext(ctx, `SELECT r.summary::text FROM competition.match_results r WHERE r.match_id = $1 AND r.deleted_at IS NULL
		AND EXISTS (SELECT 1 FROM competition.match_participants p WHERE p.match_id = r.match_id
			AND p.tenant_id = infra.current_tenant_id() AND p.deleted_at IS NULL)`, match).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return []read.TimelineRecord{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("integrity timeline: %w", err)
	}
	var s summaryQuestions
	if err := json.Unmarshal(raw, &s); err != nil {
		return []read.TimelineRecord{}, nil //nolint:nilerr // a summary of another shape has no timeline
	}
	// tenancyguard:ok participant rows of the session tenant (RLS T + infra.current_tenant_id()), live rows
	rows, err := t.QueryContext(ctx, `SELECT student_id FROM competition.match_participants WHERE match_id = $1
		AND tenant_id = infra.current_tenant_id() AND deleted_at IS NULL`, match)
	if err != nil {
		return nil, fmt.Errorf("integrity timeline participants: %w", err)
	}
	defer func() { _ = rows.Close() }()
	mine := map[uuid.UUID]bool{}
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		mine[id] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := []read.TimelineRecord{}
	for _, q := range s.Questions {
		if q.ShownAt.IsZero() {
			continue
		}
		for _, a := range q.Answers {
			if !a.Answered || !mine[a.Student] {
				continue
			}
			lat := max(0, min(a.ReceivedMS, 600000))
			out = append(out, read.TimelineRecord{Index: q.Index, ShownAt: q.ShownAt, StudentID: a.Student,
				Answered: q.ShownAt.Add(time.Duration(a.ReceivedMS) * time.Millisecond), Correct: a.Correct, LatencyMS: int(lat)})
		}
	}
	return out, nil
}

const voidReadCols = `void_id, tenant_id, match_id, review_id, mode, rated, season_id, tournament_id, tournament_node_id, match_ended_at, reason_code,
	reason_note, status, requested_by, requested_at, decided_by, decided_at, decision_note, points_entries, bracket_annotated`

func scanVoidRecord(s interface{ Scan(...any) error }) (read.VoidRecord, error) {
	var v read.VoidRecord
	var review, trn, node, decidedBy uuid.NullUUID
	var decidedAt sql.NullTime
	var note sql.NullString
	if err := s.Scan(&v.ID, &v.TenantID, &v.MatchID, &review, &v.Mode, &v.Rated, &v.SeasonID, &trn, &node, &v.EndedAt, &v.ReasonCode, &v.ReasonNote,
		&v.Status, &v.RequestedBy, &v.RequestedAt, &decidedBy, &decidedAt, &note, &v.PointsEntries, &v.BracketAnnotated); err != nil {
		return v, err
	}
	v.ReviewID, v.TournamentID, v.TournamentNodeID, v.DecidedBy = nullUUID(review), nullUUID(trn), nullUUID(node), nullUUID(decidedBy)
	v.DecidedAt, v.DecisionNote = nullTime(decidedAt), nullStrPtr(note)
	v.EndedAt, v.RequestedAt = v.EndedAt.UTC(), v.RequestedAt.UTC()
	return v, nil
}

// Voids implements read.IntegrityReader: newest first, keyset (requested_at, void_id).
func (IntegrityRead) Voids(ctx context.Context, f read.VoidFilter) ([]read.VoidRecord, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	has, at, id := keysetArgs(f.After)
	var match uuid.NullUUID
	if f.MatchID != nil {
		match = uuid.NullUUID{UUID: *f.MatchID, Valid: true}
	}
	// tenancyguard:ok cross-tenant list of System Admin: explicit tenant filter ($1 audited bypass, or tenant_id = ANY($2) of the
	// CrossTenantScope), live rows
	rows, err := t.QueryContext(ctx, `SELECT `+voidReadCols+` FROM competition.match_voids
		WHERE ($1 OR tenant_id = ANY($2::uuid[])) AND deleted_at IS NULL AND ($3 = '' OR status = $3)
			AND ($4::uuid IS NULL OR match_id = $4) AND (NOT $5 OR (requested_at, void_id) < ($6, $7))
		ORDER BY requested_at DESC, void_id DESC LIMIT $8`, f.AllTenants, uuidArray(f.TenantIDs), f.Status, match, has, at, id, f.Limit)
	if err != nil {
		return nil, fmt.Errorf("match voids: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []read.VoidRecord{}
	for rows.Next() {
		v, err := scanVoidRecord(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// Void implements read.IntegrityReader (TenantScope of X-Tenant-Id).
func (IntegrityRead) Void(ctx context.Context, id uuid.UUID) (*read.VoidRecord, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok match_voids of the session tenant (RLS + infra.current_tenant_id()), live row
	v, err := scanVoidRecord(t.QueryRowContext(ctx, `SELECT `+voidReadCols+` FROM competition.match_voids
		WHERE void_id = $1 AND tenant_id = infra.current_tenant_id() AND deleted_at IS NULL`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("match void: %w", err)
	}
	return &v, nil
}

// Recomputes implements read.IntegrityReader (TenantScope of X-Tenant-Id).
func (IntegrityRead) Recomputes(ctx context.Context, void uuid.UUID) ([]read.RecomputeRecord, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok rating_recomputes of the session tenant (RLS + infra.current_tenant_id()), live rows; ref.player_profiles of
	// the same tenant (nickname only, R16)
	rows, err := t.QueryContext(ctx, `SELECT r.student_id, COALESCE(pp.nickname, ''), r.mode, r.subject_id, r.status, r.matches_replayed,
		r.last_error, r.completed_at
		FROM competition.rating_recomputes r
		LEFT JOIN ref.player_profiles pp ON pp.student_id = r.student_id AND pp.tenant_id = r.tenant_id
		WHERE r.void_id = $1 AND r.tenant_id = infra.current_tenant_id() AND r.deleted_at IS NULL
		ORDER BY r.student_id, r.mode, r.subject_id LIMIT 40`, void)
	if err != nil {
		return nil, fmt.Errorf("rating recomputes: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []read.RecomputeRecord{}
	for rows.Next() {
		var r read.RecomputeRecord
		var lastErr sql.NullString
		var done sql.NullTime
		if err := rows.Scan(&r.StudentID, &r.Nickname, &r.Mode, &r.SubjectID, &r.Status, &r.Replayed, &lastErr, &done); err != nil {
			return nil, err
		}
		r.LastError, r.CompletedAt = nullStrPtr(lastErr), nullTime(done)
		out = append(out, r)
	}
	return out, rows.Err()
}

// Annotations implements read.AnnotationReader (organizer and System Admin view of a bracket).
func (IntegrityRead) Annotations(ctx context.Context, tenant, tournament uuid.UUID) ([]read.AnnotationRecord, error) {
	t, err := tx(ctx)
	if err != nil {
		return nil, err
	}
	// tenancyguard:ok append-only bracket_node_annotations (TA, no deleted_at) of the explicit tenant of the viewer (RLS + tenant_id)
	rows, err := t.QueryContext(ctx, `SELECT node_id, void_id, reason_code, created_at FROM competition.bracket_node_annotations
		WHERE tenant_id = $1 AND tournament_id = $2 ORDER BY created_at, node_id`, tenant, tournament)
	if err != nil {
		return nil, fmt.Errorf("bracket annotations: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []read.AnnotationRecord{}
	for rows.Next() {
		var a read.AnnotationRecord
		if err := rows.Scan(&a.NodeID, &a.VoidID, &a.ReasonCode, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
