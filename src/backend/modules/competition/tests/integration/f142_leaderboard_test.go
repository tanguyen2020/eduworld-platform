//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/messaging"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/presentation/consumer"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// TestF142LeaderboardCompensation covers F142-AC-19 (the compensating Points entry: minus what the match gave, clamped so
// the season never goes below 0, day_key of the match, event source_type match_void) and F142-AC-20 (the open period of a
// board drops by the same amount and a board rebuilt from the ledger after FLUSHALL gives the same values; a closed
// period snapshot is untouched; the friends XP board applies an xp.awarded match_void as xp_void).
func TestF142LeaderboardCompensation(t *testing.T) {
	v := setupVoid(t)
	a, b, c := v.kid(v.tenantA, v.schoolA, 7), v.kid(v.tenantA, v.schoolA, 7), v.kid(v.tenantA, v.schoolA, 7)
	v.friends(a, c)
	// A closed period snapshot of last week (append-only rows of the period close).
	v.snapshotFixture([]kid{a, b}, "2026-W46", v.clock.Now().Add(-6*24*time.Hour))
	snapshot := v.count(`SELECT COALESCE(SUM(value), 0)::int FROM competition.leaderboard_snapshots WHERE period_key = '2026-W46'`)

	m, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 5}, {b, 1, "loss", 1}}, ranked())
	v.playedMatch(v.tenantA, []line{{c, 0, "win", 3}, {a, 1, "loss", 2}}, ranked())
	if _, err := v.boards.RebuildQueued(jobCtx()); err != nil {
		t.Fatal(err)
	}
	before := map[string]float64{}
	for _, e := range entriesOf(v.board(lbArenaWeekly, a, "")) {
		before[nickOf(e)] = e["value"].(float64)
	}
	gotA := v.count(`SELECT COALESCE(SUM(amount), 0)::int FROM competition.competition_point_ledger WHERE source_type = 'match' AND source_id = $1
		AND student_id = $2`, m, a.id)
	gotB := v.count(`SELECT COALESCE(SUM(amount), 0)::int FROM competition.competition_point_ledger WHERE source_type = 'match' AND source_id = $1
		AND student_id = $2`, m, b.id)
	if gotA <= 0 || gotB <= 1 {
		t.Fatalf("fixture: the match gave a %d, b %d", gotA, gotB)
	}
	// b already lost a point in an abandoned match: its season balance is below what the match gave → clamped at 0.
	v.exec(`INSERT INTO competition.competition_point_ledger (entry_id, tenant_id, school_id, student_id, grade_level, season_id, subject_id,
		mode, amount, source_type, source_id, reason, breakdown, rule_version_id, day_key, occurred_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'battle_1v1', -1, 'match', $8, 'abandon', '{}', $9, $10::date, $11)`, uuid.New(), b.tenant,
		b.school, b.id, b.grade, preSeason, v.subject, uuid.New(), rankingRulesV1ID, v.clock.Now().Format("2006-01-02"), v.clock.Now())
	balanceB := v.seasonPoints(b)
	balanceA := v.seasonPoints(a)

	v.clock.Add(time.Hour)
	void := uuid.MustParse(v.propose(v.tenantA, m))
	v.approve(v.tenantA, void.String())

	var amountA, amountB int
	var dayA, dayM string
	if err := v.su.QueryRowContext(context.Background(), `SELECT amount, day_key::text FROM competition.competition_point_ledger
		WHERE source_type = 'match_void' AND source_id = $1 AND student_id = $2`, void, a.id).Scan(&amountA, &dayA); err != nil {
		t.Fatal(err)
	}
	if err := v.su.QueryRowContext(context.Background(), `SELECT min(day_key)::text FROM competition.competition_point_ledger
		WHERE source_type = 'match' AND source_id = $1`, m).Scan(&dayM); err != nil {
		t.Fatal(err)
	}
	if amountA != -gotA || dayA != dayM {
		t.Fatalf("compensation of a: %d on %s (want %d on %s)", amountA, dayA, -gotA, dayM)
	}
	if err := v.su.QueryRowContext(context.Background(), `SELECT amount FROM competition.competition_point_ledger
		WHERE source_type = 'match_void' AND source_id = $1 AND student_id = $2`, void, b.id).Scan(&amountB); err != nil {
		t.Fatal(err)
	}
	if amountB != -balanceB || v.seasonPoints(b) != 0 {
		t.Fatalf("clamped compensation of b: %d (balance %d), season %d", amountB, balanceB, v.seasonPoints(b))
	}
	if v.seasonPoints(a) != balanceA-gotA {
		t.Fatalf("season of a: %d (want %d)", v.seasonPoints(a), balanceA-gotA)
	}
	ev := 0
	for _, e := range v.events("competition_points.awarded") {
		if e["source_type"] == "match_void" && e["source_id"] == void.String() {
			ev++
		}
	}
	if ev != 2 {
		t.Fatalf("competition_points.awarded match_void: %d", ev)
	}
	// Open period: the board dropped by the compensation; FLUSHALL + rebuild from the ledger gives the same values.
	after := map[string]float64{}
	for _, e := range entriesOf(v.board(lbArenaWeekly, a, "")) {
		after[nickOf(e)] = e["value"].(float64)
	}
	if after[a.nickname] != before[a.nickname]-float64(gotA) {
		t.Fatalf("open board of a: %v → %v (match gave %d)", before[a.nickname], after[a.nickname], gotA)
	}
	if err := v.vk.Do(context.Background(), v.vk.B().Flushall().Build()).Error(); err != nil {
		t.Fatal(err)
	}
	if _, err := v.boards.RebuildQueued(jobCtx()); err != nil {
		t.Fatal(err)
	}
	v.board(lbArenaWeekly, a, "") // queue the rebuild of the lost board
	if _, err := v.boards.RebuildQueued(jobCtx()); err != nil {
		t.Fatal(err)
	}
	rebuilt := map[string]float64{}
	for _, e := range entriesOf(v.board(lbArenaWeekly, a, "")) {
		rebuilt[nickOf(e)] = e["value"].(float64)
	}
	// The fixture row of b (-1) went to the ledger only (no event), so the rebuild from the ledger shows it, the live
	// board does not.
	after[b.nickname]--
	for k, val := range after {
		if rebuilt[k] != val {
			t.Fatalf("rebuilt board %v vs %v", rebuilt, after)
		}
	}
	for k, val := range rebuilt {
		if after[k] != val {
			t.Fatalf("rebuilt board %v vs %v", rebuilt, after)
		}
	}
	// Closed period: untouched.
	if n := v.count(`SELECT COALESCE(SUM(value), 0)::int FROM competition.leaderboard_snapshots WHERE period_key = '2026-W46'`); n != snapshot {
		t.Fatalf("closed snapshot changed: %d → %d", snapshot, n)
	}

	// Friends XP board: an xp.awarded match_void of module game is applied (xp_void), an adjustment is not.
	v.xpAwarded(a, uuid.New(), 120, "reward")
	v.voidXP(a, void, -50)
	v.voidXP(a, void, -50) // the same compensation redelivered under a new event id
	var xp float64
	for _, e := range entriesOf(v.board(lbFriendsXPWeekly, a, "")) {
		if nickOf(e) == a.nickname {
			xp = e["value"].(float64)
		}
	}
	if xp != 70 {
		t.Fatalf("friends XP of a after xp_void: %v (want 70)", xp)
	}
	if n := v.count(`SELECT count(*) FROM competition.leaderboard_contributions WHERE source_type = 'xp_void'`); n != 1 {
		t.Fatalf("xp_void contributions: %d", n)
	}
}

// voidXP delivers the compensating xp.awarded of module game for a void (source_type match_void, reason adjustment).
func (v *venv) voidXP(k kid, void uuid.UUID, amount int) {
	v.t.Helper()
	p := map[string]any{"xp_entry_id": uuid.NewSHA1(void, k.id[:]), "student_id": k.id, "amount": amount, "reason_code": "adjustment",
		"source_type": "match_void", "source_code": "match_void", "source_id": void, "capped": false, "xp_total": 1000, "level": 3,
		"awarded_at": v.clock.Now()}
	b, _ := json.Marshal(p)
	t := k.tenant
	env := outbox.Envelope{EventID: uuid.New(), EventType: "xp.awarded", OccurredAt: v.clock.Now(), TenantID: &t, Payload: b}
	v.consume(messaging.LeaderboardXPName, consumer.LeaderboardXP{H: v.ranks.RecordXP}.Handle, env)
}
