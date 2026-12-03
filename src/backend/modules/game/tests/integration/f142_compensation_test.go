//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/infrastructure/persistence/liveopssql"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/infrastructure/persistence/read"
	writerepo "github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/presentation/consumer"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/presentation/facade"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit/contract"
)

// matchVoidUC is the compensation use case wired as module.go does.
func (e *env) matchVoidUC() command.MatchVoidCompensation {
	return command.MatchVoidCompensation{XP: writerepo.ProgressionRepo{}, LiveOps: liveopssql.Store{}, Store: writerepo.MatchVoidRepo{},
		Events: writerepo.Publisher{W: e.writer}, Now: e.clock.Now}
}

// voidDeliver hands match.voided to the consumer game.match_void_compensation in a transaction of the envelope tenant.
func (e *env) voidDeliver(ctx context.Context, t *testing.T, env outbox.Envelope) {
	t.Helper()
	c := consumer.MatchVoidCompensation{Compensator: e.matchVoidUC()}
	if err := e.inTenant(ctx, t, *env.TenantID, func(ctx context.Context) error { return c.Handle(ctx, env) }); err != nil {
		t.Fatalf("match.voided: %v", err)
	}
}

// matchXP posts an XP reward entry whose source is match (source_id = match_id) and raises the cache by amount.
// TEST ONLY (R17): no published Reward Engine rule credits match.completed yet; the entry stands for one that would.
func (e *env) matchXP(ctx context.Context, t *testing.T, s student, match uuid.UUID, amount int) {
	t.Helper()
	repo := writerepo.ProgressionRepo{}
	err := e.inTenant(ctx, t, s.tenant, func(ctx context.Context) error {
		st, err := repo.Progress(ctx, s.tenant, s.id)
		if err != nil || st == nil {
			t.Fatalf("progress of %s: %v", s.id, err)
		}
		school, rule, v := st.SchoolID, uuid.MustParse(ruleQuestSide), 1
		if _, err := repo.InsertEntry(ctx, write.XpEntry{ID: uuid.Must(uuid.NewV7()), TenantID: s.tenant, StudentID: s.id, SchoolID: &school,
			Amount: amount, ReasonCode: write.ReasonReward, SourceType: "quest", SourceCode: "match.completed", SourceID: match, RuleID: &rule,
			RuleVersion: &v, IdempotencyKey: command.Key("test_match_xp", s.id.String(), match.String()), At: e.clock.Now()}); err != nil {
			return err
		}
		st.XPTotal += int64(amount)
		return repo.SaveProgress(ctx, s.tenant, s.id, *st)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// matchVoided is match.voided of module competition (envelope tenant = tenant of the match).
func (e *env) matchVoided(tenant, void, match uuid.UUID, completed *uuid.UUID, season uuid.UUID, ps ...student) outbox.Envelope {
	parts := []any{}
	for _, s := range ps {
		parts = append(parts, map[string]any{"student_id": s.id, "tenant_id": s.tenant, "school_id": s.school})
	}
	var ce any
	if completed != nil {
		ce = completed.String()
	}
	now := e.clock.Now()
	return e.envelope("match.voided", "competition", tenant, map[string]any{"void_id": void, "match_id": match, "completed_event_id": ce,
		"mode": "battle_1v1", "ranked": true, "rated": true, "subject_id": uuid.New(), "season_id": season, "grade_level": 3,
		"match_ended_at": now.Add(-time.Hour), "reason_code": "answer_timing", "participants": parts, "requested_by": uuid.New(),
		"approved_by": uuid.New(), "voided_at": now})
}

func (e *env) seasonProgressOf(ctx context.Context, t *testing.T, s student, season uuid.UUID) (points, tier int, claimed string) {
	t.Helper()
	if err := e.platform.QueryRowContext(ctx, `SELECT points, tier, claimed_tiers::text FROM game.season_track_progress
		WHERE season_id = $1 AND student_id = $2 AND deleted_at IS NULL`, season, s.id).Scan(&points, &tier, &claimed); err != nil {
		t.Fatal(err)
	}
	return points, tier, claimed
}

func (e *env) participationOf(ctx context.Context, t *testing.T, s student, run uuid.UUID) (points int, reached, claimed string) {
	t.Helper()
	if err := e.platform.QueryRowContext(ctx, `SELECT event_points, reached_milestones::text, claimed_milestones::text FROM game.event_participation
		WHERE event_run_id = $1 AND student_id = $2 AND deleted_at IS NULL`, run, s.id).Scan(&points, &reached, &claimed); err != nil {
		t.Fatal(err)
	}
	return points, reached, claimed
}

// F142-AC-21, AC-23 (T030, ADR-0109 §8): match.voided compensates every XP entry whose source is the match and the season
// track / event points credited from match.completed (completed_event_id) of each participant of the envelope tenant —
// reason adjustment, source_type match_void, one entry per original, never below 0; level, season-track tier, reached and
// claimed milestones and the granted rewards stay; each XP compensation publishes xp.awarded (negative, match_void); one
// match_void_compensations row per student; a redelivery writes nothing more; getMatchVoidCompensation reads the tenant
// of the call only (tenant B sees pending).
func TestF142MatchVoidCompensation(t *testing.T) {
	ctx := context.Background()
	e := setupEconomy(ctx, t)
	season := uuid.New()
	e.publishEvent(ctx, t, trackItem(t, season, func(m map[string]any) {
		m["points"] = map[string]any{"per_tier": 50, "daily_cap": 1000, "sources": []any{
			map[string]any{"source_code": "match.completed", "points": 60}, map[string]any{"source_code": "daily_quest.completed", "points": 20}}}
	}))
	now := e.clock.Now()
	e.seasonEvent(ctx, t, "season.started", season, 1, map[string]any{"name": "Mùa F142", "starts_at": now.Add(-time.Hour),
		"ends_at": now.Add(56 * 24 * time.Hour)})
	ev := uuid.New()
	e.publishEvent(ctx, t, e.festival(ev, func(m map[string]any) {
		m["event_points"] = map[string]any{"enabled": true, "daily_cap": 200, "sources": []any{
			map[string]any{"source_code": "quest.completed", "points": 20}, map[string]any{"source_code": "match.completed", "points": 30}}}
	}))
	run, _ := e.runOf(ctx, t, ev)
	e.clock.Add(time.Hour)
	e.tick(ctx, t)

	an := e.newStudent(ctx, t, e.tenantA, e.schoolA, "active")
	binh := e.newStudent(ctx, t, e.tenantA, e.schoolA, "active")
	dung := e.newStudent(ctx, t, e.tenantB, e.schoolB, "active")
	q := e.questEvent(an, "side")
	e.ecoDeliver(ctx, t, q)
	e.liveDeliver(ctx, t, q) // 20 event points
	e.ecoDeliver(ctx, t, e.questEvent(binh, "side"))
	match := uuid.New()
	e.matchXP(ctx, t, an, match, 50)
	e.matchXP(ctx, t, binh, match, 50)
	completed := e.envelope("match.completed", "competition", e.tenantA, map[string]any{"match_id": match, "mode": "battle_1v1",
		"results": []any{map[string]any{"student_id": an.id}, map[string]any{"student_id": binh.id}}})
	e.liveDeliver(ctx, t, completed) // event +30 each (an 50: m1 reached), season +60 each (tier 1)
	if r := e.do(t, http.MethodPost, "/game/events/"+ev.String()+"/milestones/m1:claim", e.gtoken(an), withTenant(idem(), an.tenant), nil); r.status != http.StatusOK {
		t.Fatalf("claim m1: %d %s", r.status, r.raw)
	}
	if r := e.do(t, http.MethodPost, "/game/season-track/tiers/1:claim", e.gtoken(an), withTenant(idem(), an.tenant), nil); r.status != http.StatusOK {
		t.Fatalf("claim tier 1: %d %s", r.status, r.raw)
	}
	// binh spent most of the balance before the void: XP 10 left (economy adjustment), 25 season points left (TEST ONLY:
	// stands for an earlier deduction) — the compensation stops at 0.
	_, bxp := e.xpOf(ctx, t, binh)
	if err := e.inTenant(ctx, t, binh.tenant, func(ctx context.Context) error {
		_, err := e.progressionUC().AdjustXP(ctx, binh.tenant, binh.id, uuid.New(), -(bxp - 10))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if res, err := e.platform.ExecContext(ctx, `UPDATE game.season_track_progress SET points = 25 WHERE season_id = $1 AND student_id = $2`,
		season, binh.id); err != nil {
		t.Fatal(err)
	} else if n, _ := res.RowsAffected(); n != 1 {
		t.Fatalf("season progress of binh: %d rows updated", n)
	}
	anLevel, anXP := e.xpOf(ctx, t, an)
	binhLevel, _ := e.xpOf(ctx, t, binh)
	if p, tier, _ := e.seasonProgressOf(ctx, t, an, season); p != 60 || tier != 1 {
		t.Fatalf("setup season: %d tier %d", p, tier)
	}
	if p, reached, _ := e.participationOf(ctx, t, an, run); p != 50 || reached != `["m1"]` {
		t.Fatalf("setup event: %d %s", p, reached)
	}
	grants := e.grantsOf(ctx, t, an, write.GrantEventMilestone) + e.grantsOf(ctx, t, an, write.GrantSeasonTier)
	xu := e.balanceOf(ctx, t, an)

	void := uuid.New()
	voided := e.matchVoided(e.tenantA, void, match, &completed.EventID, season, an, binh, dung)
	e.voidDeliver(ctx, t, voided)
	e.voidDeliver(ctx, t, voided) // redelivery: idempotent

	if lvl, xp := e.xpOf(ctx, t, an); lvl != anLevel || xp != anXP-50 {
		t.Fatalf("an XP: level %d (want %d), xp %d (want %d)", lvl, anLevel, xp, anXP-50)
	}
	if lvl, xp := e.xpOf(ctx, t, binh); lvl != binhLevel || xp != 0 {
		t.Fatalf("binh XP: level %d (want %d), xp %d (want 0)", lvl, binhLevel, xp)
	}
	comp := func(s student) []ledgerRow {
		var out []ledgerRow
		for _, r := range e.ledger(ctx, t, s) {
			if r.sourceType == "match_void" {
				out = append(out, r)
			}
		}
		return out
	}
	if rs := comp(an); len(rs) != 1 || rs[0].amount != -50 || rs[0].sourceID != void || rs[0].ruleID.Valid {
		t.Fatalf("an XP compensation: %+v", rs)
	}
	if rs := comp(binh); len(rs) != 1 || rs[0].amount != -10 {
		t.Fatalf("binh XP compensation stops at 0: %+v", rs)
	}
	if n := count(ctx, t, e.platform, `SELECT count(*) FROM gamification.xp_ledger WHERE source_type = 'match_void' AND reason_code <> 'adjustment'`); n != 0 {
		t.Fatal("compensation entries are adjustments")
	}
	if p, tier, claimed := e.seasonProgressOf(ctx, t, an, season); p != 0 || tier != 1 || claimed != "[1]" {
		t.Fatalf("an season: %d tier %d claimed %s", p, tier, claimed)
	}
	if p, _, _ := e.seasonProgressOf(ctx, t, binh, season); p != 0 {
		t.Fatalf("binh season: %d", p)
	}
	if p, reached, claimed := e.participationOf(ctx, t, an, run); p != 20 || reached != `["m1"]` || claimed != `["m1"]` {
		t.Fatalf("an event: %d %s %s", p, reached, claimed)
	}
	if p, _, _ := e.participationOf(ctx, t, binh, run); p != 0 {
		t.Fatalf("binh event: %d", p)
	}
	ledgerOf := func(table string, s student) []int {
		rows, err := e.platform.QueryContext(ctx, `SELECT delta FROM game.`+table+` WHERE student_id = $1 AND source_code = 'match.voided'
			AND source_event_id = $2 ORDER BY delta`, s.id, voided.EventID)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		var out []int
		for rows.Next() {
			var d int
			if err := rows.Scan(&d); err != nil {
				t.Fatal(err)
			}
			out = append(out, d)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}
	if d := ledgerOf("season_point_ledger", an); !slices.Equal(d, []int{-60}) {
		t.Fatalf("an season ledger: %v", d)
	}
	if d := ledgerOf("season_point_ledger", binh); !slices.Equal(d, []int{-25}) {
		t.Fatalf("binh season ledger: %v", d)
	}
	if d := ledgerOf("event_point_ledger", an); !slices.Equal(d, []int{-30}) {
		t.Fatalf("an event ledger: %v", d)
	}
	if d := ledgerOf("event_point_ledger", binh); !slices.Equal(d, []int{-30}) {
		t.Fatalf("binh event ledger: %v", d)
	}
	if g := e.grantsOf(ctx, t, an, write.GrantEventMilestone) + e.grantsOf(ctx, t, an, write.GrantSeasonTier); g != grants || e.balanceOf(ctx, t, an) != xu {
		t.Fatalf("rewards kept: grants %d→%d, xu %d→%d", grants, g, xu, e.balanceOf(ctx, t, an))
	}
	var awarded []map[string]any
	for _, p := range e.payloads(ctx, t, "xp.awarded") {
		if p["source_type"] == "match_void" {
			awarded = append(awarded, p)
			if err := contract.CheckPayload("game", "xp.awarded", 1, p); err != nil {
				t.Fatalf("xp.awarded schema: %v", err)
			}
		}
	}
	if len(awarded) != 2 || awarded[0]["amount"].(float64) >= 0 || awarded[1]["amount"].(float64) >= 0 {
		t.Fatalf("negative xp.awarded per XP compensation: %v", awarded)
	}
	rows := count(ctx, t, e.platform, `SELECT count(*) FROM game.match_void_compensations WHERE void_id = $1 AND deleted_at IS NULL`, void)
	if rows != 2 || count(ctx, t, e.platform, `SELECT count(*) FROM game.match_void_compensations WHERE student_id = $1`, dung.id) != 0 {
		t.Fatalf("one row per participant of the envelope tenant: %d", rows)
	}

	// completed_event_id null (no match.completed recorded): only the XP whose source is the match.
	match2, void2 := uuid.New(), uuid.New()
	e.matchXP(ctx, t, an, match2, 30)
	e.voidDeliver(ctx, t, e.matchVoided(e.tenantA, void2, match2, nil, season, an))
	if rs := comp(an); len(rs) != 2 {
		t.Fatalf("void without completed_event_id: %+v", rs)
	}

	f := facade.MatchVoid{Compensations: query.MatchVoidCompensation{Read: e.read, Model: read.MatchVoids{}}}
	get := func(tenant, id uuid.UUID) api.MatchVoidCompensation {
		t.Helper()
		out, err := f.GetMatchVoidCompensation(tenancy.WithScope(ctx, scopeOf(t, tenant)), api.GetMatchVoidCompensationRequestObject{VoidId: id})
		if err != nil {
			t.Fatal(err)
		}
		v, ok := out.(api.GetMatchVoidCompensation200JSONResponse)
		if !ok {
			t.Fatalf("response %T", out)
		}
		return api.MatchVoidCompensation(v)
	}
	if got := get(e.tenantA, void); got.Status != api.MatchVoidCompensationStatusDone || got.StudentsProcessed != 2 || got.XpEntries != 2 ||
		got.SeasonPointEntries != 2 || got.EventPointEntries != 2 || got.ProcessedAt == nil || got.VoidId != void {
		t.Fatalf("tenant A: %+v", got)
	}
	if got := get(e.tenantA, void2); got.Status != api.MatchVoidCompensationStatusDone || got.XpEntries != 1 || got.SeasonPointEntries != 0 {
		t.Fatalf("void2: %+v", got)
	}
	if got := get(e.tenantB, void); got.Status != api.MatchVoidCompensationStatusPending || got.StudentsProcessed != 0 || got.ProcessedAt != nil {
		t.Fatalf("tenant B sees no row of tenant A: %+v", got)
	}
	if err := contract.CheckPayload("competition", "match.voided", 1, mustMap(t, voided.Payload)); err != nil {
		t.Fatalf("fixture match.voided: %v", err)
	}
}

func mustMap(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}
