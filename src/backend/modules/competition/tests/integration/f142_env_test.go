//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/battle"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/messaging"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/persistence"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/presentation/consumer"
	competitionhttp "github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/presentation/http"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// battleRulesetID is the seeded battle ruleset of the F105 migration (matches.ruleset_version_id).
const battleRulesetID = "01936a00-0000-7000-8000-000000001041"

// voidMetrics records the F142 metrics (eduworld_matches_voided_total, the open reviews gauge, the recompute metrics).
type voidMetrics struct {
	mu       sync.Mutex
	voided   map[string]int
	open     map[string]int
	failed   int
	duration int
}

func (m *voidMetrics) MatchVoided(mode string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.voided[mode]++
}

func (m *voidMetrics) ReviewsOpen(byMode map[string]int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.open = byMode
}

func (m *voidMetrics) RecomputeDuration(time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.duration++
}

func (m *voidMetrics) RecomputeFailed() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failed++
}

func (m *voidMetrics) voidedOf(mode string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.voided[mode]
}

// fakeGameComp is module game behind getMatchVoidCompensation (test double of the facade port, F142-AC-23).
type fakeGameComp struct {
	mu   sync.Mutex
	err  error
	comp port.MatchVoidCompensation
}

func (g *fakeGameComp) Compensation(context.Context, uuid.UUID) (port.MatchVoidCompensation, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.err != nil {
		return port.MatchVoidCompensation{}, g.err
	}
	return g.comp, nil
}

// venv is the F142 environment: the F106 environment (ratings, points, boards in Valkey) with the integrity use cases
// on the same server (game-admin routes), the battle signal path wired to OpenReviewFromSignals, the recompute of the
// rating chains and two System Admins (four-eyes).
type venv struct {
	*renv
	integ    command.Integrity
	iq       query.Integrity
	recomp   command.Recompute
	battles  command.Battles
	game     *fakeGameComp
	metrics  *voidMetrics
	sa1, sa2 string
	sa1ID    uuid.UUID
	sa2ID    uuid.UUID
}

func setupVoid(t *testing.T) *venv {
	t.Helper()
	v := &venv{game: &fakeGameComp{comp: port.MatchVoidCompensation{Status: "pending"}}, metrics: &voidMetrics{voided: map[string]int{}}}
	v.renv = setupRankWith(t, func(e *penv, h *competitionhttp.Handlers) {
		h.Battles = query.Battles{Read: e.read, Reader: persistence.BattleRead{}}
	}, func(r *renv, e *penv, s *httpx.Server) {
		repo := persistence.RankingStore{}
		r.ranks.Voids = persistence.IntegrityStore{}
		boards := command.Boards{Store: r.store, Repo: repo, Metrics: observability.Ranking{}, Now: e.clock.Now}
		v.iq = query.Integrity{Read: e.read, Reader: persistence.IntegrityRead{}, Rules: persistence.RankingRead{}, Game: v.game, Now: e.clock.Now}
		v.integ = command.Integrity{UoW: e.uow, Repo: persistence.IntegrityStore{}, Ranking: repo, Boards: boards, Events: e.parties.Events,
			Audit: e.parties.Audit, Metrics: v.metrics, Present: v.iq, AfterCommit: entx.AfterCommit, Now: e.clock.Now}
		v.recomp = command.Recompute{UoW: e.uow, Repo: persistence.IntegrityStore{}, Ranking: repo, Boards: boards, Events: e.parties.Events,
			Audit: e.parties.Audit, Push: e.push, Metrics: v.metrics, AfterCommit: entx.AfterCommit, Now: e.clock.Now}
		v.battles = command.Battles{UoW: e.uow, Repo: persistence.Battle{}, Cards: persistence.PartyDirectory{}, Events: e.parties.Events,
			Audit: e.parties.Audit, Reviews: v.integ}
		if err := competitionhttp.RegisterIntegrity(s, competitionhttp.IntegrityHandlers{Commands: v.integ, Queries: v.iq}); err != nil {
			t.Fatal(err)
		}
	})
	v.sa1, v.sa1ID = v.admin("system_admin")
	v.sa2, v.sa2ID = v.admin("system_admin")
	return v
}

// admin is the portal token of a platform role (its user id returned).
func (v *venv) admin(role string) (string, uuid.UUID) {
	p := authztest.Platform(role)
	sub := "kc-platform-" + uuid.NewString()
	v.res.Set(sub, p.PrincipalData)
	return v.idp.Token(sub, httpxtest.PortalClient, time.Now()), p.UserID
}

// mopts shapes a match fixture.
type mopts struct {
	mode, mmType, status string
	ranked, rated, isBot bool
	tournament, node     *uuid.UUID
	noResult             bool
	deliver              bool // deliver match.completed to the rating and points consumers
}

func ranked() mopts {
	return mopts{mode: "battle_1v1", mmType: "skill", status: "completed", ranked: true, rated: true, deliver: true}
}

// played is a fixture match of the test subject ended now (test clock): matches, participants, match_results with a
// summary of two questions (shown_at, received_ms), then match.completed delivered to the rating and points consumers.
func (v *venv) playedMatch(tenant uuid.UUID, lines []line, o mopts) (uuid.UUID, outbox.Envelope) {
	v.t.Helper()
	id := uuid.New()
	now := v.clock.Now().UTC()
	env := v.matchOf(tenant, o.mode, lines, func(p map[string]any) {
		p["match_id"], p["room_id"], p["ranked"], p["rated"], p["is_bot"] = id, id, o.ranked, o.rated, o.isBot
		p["matchmaking_type"] = o.mmType
		if o.tournament != nil {
			p["tournament_id"], p["tournament_node_id"] = *o.tournament, *o.node
		}
	})
	tenants := map[uuid.UUID]bool{}
	for _, l := range lines {
		tenants[l.k.tenant] = true
	}
	ids := make([]uuid.UUID, 0, len(tenants))
	for t := range tenants {
		ids = append(ids, t)
	}
	scope := "school"
	if len(ids) > 1 {
		scope = "platform"
	}
	grade := lines[0].k.grade
	v.exec(`INSERT INTO competition.matches (match_id, mode, matchmaking_type, subject_id, grade_level, status, ranked, is_bot, scope_kind,
		tournament_id, tournament_node_id, ruleset_version_id, tenant_ids, started_at, ended_at, end_reason)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, 'finished')`, id, o.mode, o.mmType, v.subject, grade, o.status,
		o.ranked, o.isBot, scope, o.tournament, o.node, battleRulesetID, uuidArray(ids), now.Add(-5*time.Minute), now)
	type ans struct {
		Student    uuid.UUID `json:"student_id"`
		Answered   bool      `json:"answered"`
		Correct    bool      `json:"is_correct"`
		ReceivedMS int       `json:"received_ms"`
	}
	type q struct {
		Index   int       `json:"index"`
		ShownAt time.Time `json:"shown_at"`
		Closed  time.Time `json:"closed_at"`
		Answers []ans     `json:"per_student"`
	}
	sum := struct {
		Questions []q `json:"questions"`
	}{}
	for i := range 2 {
		shown := now.Add(time.Duration(i-2) * time.Minute)
		qq := q{Index: i, ShownAt: shown, Closed: shown.Add(20 * time.Second)}
		for _, l := range lines {
			qq.Answers = append(qq.Answers, ans{Student: l.k.id, Answered: true, Correct: l.outcome == "win", ReceivedMS: 150 + 1000*i})
		}
		sum.Questions = append(sum.Questions, qq)
	}
	for _, l := range lines {
		v.exec(`INSERT INTO competition.match_participants (participant_id, tenant_id, match_id, student_id, school_id, team_no, outcome)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, uuid.New(), l.k.tenant, id, l.k.id, l.k.school, l.team, l.outcome)
	}
	if !o.noResult {
		b, _ := json.Marshal(sum)
		resStatus := o.status
		if resStatus != "cancelled" {
			resStatus = "completed"
		}
		v.exec(`INSERT INTO competition.match_results (match_id, status, end_reason, winner_team, rated, rule_version_id, summary, verified_at,
			recorded_by, tenant_ids, completed_event_id) VALUES ($1, $2, 'finished', 0, $3, $4, $5, $6, 'test', $7, $8)`, id, resStatus,
			o.rated && resStatus == "completed", battleRulesetID, string(b), now, uuidArray(ids), env.EventID)
	}
	if o.deliver {
		v.played(env)
	}
	return id, env
}

func uuidArray(ids []uuid.UUID) string {
	s := "{"
	for i, id := range ids {
		if i > 0 {
			s += ","
		}
		s += id.String()
	}
	return s + "}"
}

// signal records integrity signals of a match through the battle engine path (Battles.Signals: one transaction with
// OpenReviewFromSignals).
func (v *venv) signal(tenant, match uuid.UUID, ks []kid, typ string, n int) {
	v.t.Helper()
	room := &battle.Room{}
	for _, k := range ks {
		room.Players = append(room.Players, &battle.Player{ID: k.id, School: k.school})
	}
	var ss []battle.Signal
	for i := range n {
		ss = append(ss, battle.Signal{Student: ks[0].id, Type: typ, Index: i, Evidence: map[string]any{"latency_ms": 90, "threshold_ms": 300,
			"note_raw": "raw text never shown"}})
	}
	info := command.BattleInfo{MatchID: match, Tenant: tenant, Mode: "battle_1v1", Type: "skill", SubjectID: v.subject, Grade: ks[0].grade,
		Ranked: true}
	if err := v.battles.Signals(jobCtx(), info, room, ss, v.clock.Now()); err != nil {
		v.t.Fatalf("signals: %v", err)
	}
}

// sa calls a game-admin route as a System Admin token in tenant (Idempotency-Key when idem is not empty).
func (v *venv) sa(token string, tenant uuid.UUID, method, path, idem string, body any) presp {
	v.t.Helper()
	h := map[string]string{}
	if tenant != uuid.Nil {
		h["X-Tenant-Id"] = tenant.String()
	}
	if idem != "" {
		h["Idempotency-Key"] = idem
	}
	return v.do(method, path, token, h, body, "")
}

// propose creates a pending void of match by sa1 (202 expected).
func (v *venv) propose(tenant, match uuid.UUID) string {
	v.t.Helper()
	r := v.sa(v.sa1, tenant, http.MethodPost, "/game-admin/match-voids", key(), map[string]any{"match_id": match, "reason_code": "answer_timing",
		"reason_note": "Thời gian trả lời bất thường ở nhiều câu"})
	if r.status != http.StatusAccepted {
		v.t.Fatalf("propose: %d %s", r.status, r.raw)
	}
	return r.str("void_id")
}

// approve approves a void by sa2 (200 expected).
func (v *venv) approve(tenant uuid.UUID, void string) presp {
	v.t.Helper()
	r := v.sa(v.sa2, tenant, http.MethodPost, "/game-admin/match-voids/"+void+":approve", key(), nil)
	if r.status != http.StatusOK {
		v.t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	return r
}

// effects delivers the match.voided events of the outbox to competition.match_void_effects (rating chains).
func (v *venv) effects() {
	v.t.Helper()
	rows, err := v.relay.QueryContext(context.Background(), `SELECT envelope FROM infra.outbox_events WHERE event_type = 'match.voided'
		ORDER BY created_at, event_id`)
	if err != nil {
		v.t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var envs []outbox.Envelope
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			v.t.Fatal(err)
		}
		var env outbox.Envelope
		if err := json.Unmarshal(raw, &env); err != nil {
			v.t.Fatal(err)
		}
		envs = append(envs, env)
	}
	if err := rows.Err(); err != nil {
		v.t.Fatal(err)
	}
	for _, env := range envs {
		v.consume(messaging.MatchVoidEffectsName, consumer.MatchVoidEffects{H: v.recomp.Void}.Handle, env)
	}
}

// seasonPoints is the season Points total of k (ledger of the active season).
func (v *venv) seasonPoints(k kid) int {
	v.t.Helper()
	return v.count(`SELECT COALESCE(SUM(amount), 0)::int FROM competition.competition_point_ledger WHERE student_id = $1 AND season_id = $2`,
		k.id, preSeason)
}

// tenantTx runs fn in a transaction with the event scope of tenant (as a consumer does).
func (v *venv) tenantTx(tenant uuid.UUID, fn func(ctx context.Context) error) error {
	sc, err := authz.EventScope(tenant)
	if err != nil {
		return err
	}
	return v.uow.InTenantTx(jobCtx(), sc, fn)
}
