//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestF142RecomputeChain covers F142-AC-14…AC-18 on the real store: a chain of rated matches with the second one void is
// replayed from the state before it (values, games_played, steps written), the recorded rating_changes are untouched,
// the opponents of the other matches keep their ratings, a match ending between the approval and the recompute is part
// of the replay, a redelivered event and the retry job write nothing more, and one rating.recomputed is published per
// rating key.
func TestF142RecomputeChain(t *testing.T) {
	v := setupVoid(t)
	a, b, c := v.kidA(), v.kidA(), v.kidA()
	step := func() { v.clock.Add(3 * 24 * time.Hour) }
	m1, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 5}, {b, 1, "loss", 2}}, ranked())
	step()
	m2, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 6}, {b, 1, "loss", 1}}, ranked())
	step()
	m3, _ := v.playedMatch(v.tenantA, []line{{a, 0, "loss", 2}, {c, 1, "win", 5}}, ranked())
	step()
	m4, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 4}, {b, 1, "loss", 3}}, ranked())
	step()
	m5, _ := v.playedMatch(v.tenantA, []line{{a, 0, "draw", 3}, {c, 1, "draw", 3}}, ranked())
	_ = m1
	ra, _, ga, _ := v.rating(a, "battle_1v1", preSeason)
	rb, _, gb, _ := v.rating(b, "battle_1v1", preSeason)
	rc, rdc, gc, _ := v.rating(c, "battle_1v1", preSeason)
	if ga != 5 || gb != 3 || gc != 2 {
		t.Fatalf("fixture games: %d %d %d", ga, gb, gc)
	}
	changes := v.count(`SELECT count(*) FROM competition.rating_changes`)
	var changesSum float64
	_ = v.su.QueryRowContext(context.Background(), `SELECT COALESCE(SUM((after->>'rating')::numeric), 0)::float8 FROM competition.rating_changes`).Scan(&changesSum)

	step()
	void := uuid.MustParse(v.propose(v.tenantA, m2))
	v.approve(v.tenantA, void.String())
	if n := v.count(`SELECT count(*) FROM competition.rating_recomputes WHERE void_id = $1 AND status = 'pending'`, void); n != 2 {
		t.Fatalf("pending recomputes: %d", n)
	}
	// A match ends between the approval and the recompute (race with match.completed): applied now, replayed later.
	m6, _ := v.playedMatch(v.tenantA, []line{{a, 0, "loss", 1}, {b, 1, "win", 4}}, ranked())

	v.effects()
	if n := v.count(`SELECT count(*) FROM competition.rating_recomputes WHERE void_id = $1 AND status = 'done'`, void); n != 2 {
		t.Fatalf("done recomputes: %d", n)
	}
	ra2, _, ga2, _ := v.rating(a, "battle_1v1", preSeason)
	rb2, _, gb2, _ := v.rating(b, "battle_1v1", preSeason)
	if ga2 != 5 || gb2 != 3 {
		t.Fatalf("games after void: a %d (want 5 = 6 played − 1), b %d (want 3)", ga2, gb2)
	}
	// The void took a win from a and a loss from b (match 6 counted for both sides in each value).
	if ra2 == ra || rb2 == rb {
		t.Fatalf("ratings not recomputed: a %v→%v, b %v→%v", ra, ra2, rb, rb2)
	}
	steps := v.count(`SELECT count(*) FROM competition.rating_recompute_steps s JOIN competition.rating_recomputes r ON r.recompute_id = s.recompute_id
		WHERE r.void_id = $1 AND r.student_id = $2`, void, a.id)
	if steps != 4 { // m3, m4, m5, m6
		t.Fatalf("steps of a: %d", steps)
	}
	var last float64
	if err := v.su.QueryRowContext(context.Background(), `SELECT (s.after->>'rating')::float8 FROM competition.rating_recompute_steps s
		JOIN competition.rating_recomputes r ON r.recompute_id = s.recompute_id WHERE r.void_id = $1 AND r.student_id = $2 ORDER BY s.seq DESC LIMIT 1`,
		void, a.id).Scan(&last); err != nil {
		t.Fatal(err)
	}
	if diff := last - ra2; diff > 0.01 || diff < -0.01 {
		t.Fatalf("last step %v vs rating %v", last, ra2)
	}
	for _, id := range []uuid.UUID{m3, m4, m5, m6} {
		if n := v.count(`SELECT count(*) FROM competition.rating_recompute_steps WHERE match_id = $1`, id); n < 1 {
			t.Fatalf("match %s not replayed", id)
		}
	}
	if n := v.count(`SELECT count(*) FROM competition.rating_recompute_steps WHERE match_id = $1`, m2); n != 0 {
		t.Fatal("the void match was replayed")
	}
	// rating_changes are never changed (only m6 was added).
	var sum2 float64
	_ = v.su.QueryRowContext(context.Background(), `SELECT COALESCE(SUM((after->>'rating')::numeric), 0)::float8 FROM competition.rating_changes
		WHERE match_id <> $1`, m6).Scan(&sum2)
	if n := v.count(`SELECT count(*) FROM competition.rating_changes WHERE match_id <> $1`, m6); n != changes || sum2-changesSum > 0.001 || changesSum-sum2 > 0.001 {
		t.Fatalf("rating_changes changed: %d→%d, %v→%v", changes, n, changesSum, sum2)
	}
	// The opponent of the other matches keeps its rating (no propagation).
	rc2, rdc2, gc2, _ := v.rating(c, "battle_1v1", preSeason)
	if rc2 != rc || rdc2 != rdc || gc2 != gc {
		t.Fatalf("opponent changed: %v/%v/%d → %v/%v/%d", rc, rdc, gc, rc2, rdc2, gc2)
	}
	evs := v.events("rating.recomputed")
	if len(evs) != 2 {
		t.Fatalf("rating.recomputed: %d", len(evs))
	}
	// Redelivery and the retry job write nothing more.
	n, err := v.recompVoid(void)
	if err != nil || n != 0 {
		t.Fatalf("redelivered: %d %v", n, err)
	}
	v.clock.Add(10 * time.Minute)
	if n, err := v.recomp.Retry(jobCtx()); err != nil || n != 0 {
		t.Fatalf("retry job: %d %v", n, err)
	}
	if len(v.events("rating.recomputed")) != 2 {
		t.Fatal("a redelivery published again")
	}
	if v.metrics.open == nil {
		t.Fatal("the retry job did not set the open reviews gauge")
	}
}

// recompVoid runs the consumer handler again for void in tenant A (an at-least-once redelivery with a new event id).
func (v *venv) recompVoid(void uuid.UUID) (int, error) {
	var n int
	err := v.tenantTx(v.tenantA, func(ctx context.Context) error {
		var err error
		n, err = v.recomp.Void(ctx, v.tenantA, void)
		return err
	})
	return n, err
}
