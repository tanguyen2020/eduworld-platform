//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
)

// TestF142ReviewFromSignals covers F142-AC-01: a signal score reaching integrity_review_min_score opens one review
// (source signals) of the match; later signals attach to it; running the hook again (a replayed result) never opens a
// second one; the rating, the Points and the boards are untouched.
func TestF142ReviewFromSignals(t *testing.T) {
	v := setupVoid(t)
	a, b := v.kidA(), v.kidA()
	match, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 5}, {b, 1, "loss", 2}}, ranked())
	ra, _, ga, _ := v.rating(a, "battle_1v1", preSeason)
	pa := v.seasonPoints(a)
	ratingChanges := v.count(`SELECT count(*) FROM competition.rating_changes WHERE match_id = $1`, match)

	// A match without a result yet: the signal is kept, no review.
	pending, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 1}, {b, 1, "loss", 0}}, mopts{mode: "battle_1v1", mmType: "skill",
		status: "running", ranked: true, noResult: true})
	v.signal(v.tenantA, pending, []kid{a, b}, "fast_answer", 3)
	if n := v.count(`SELECT count(*) FROM competition.integrity_reviews WHERE match_id = $1`, pending); n != 0 {
		t.Fatalf("a match without result has %d reviews", n)
	}

	v.signal(v.tenantA, match, []kid{a, b}, "fast_answer", 1)
	if n := v.count(`SELECT count(*) FROM competition.integrity_reviews WHERE match_id = $1 AND status = 'open' AND source = 'signals'
		AND signal_count = 1`, match); n != 1 {
		t.Fatalf("reviews after the first signal: %d", n)
	}
	v.signal(v.tenantA, match, []kid{a, b}, "answer_before_shown", 2)
	if n := v.count(`SELECT count(*) FROM competition.integrity_reviews WHERE match_id = $1 AND signal_count = 3 AND score_total = 3`, match); n != 1 {
		t.Fatalf("the later signals did not attach to the review: %d", n)
	}
	// The hook of a replayed RecordResult (same transaction shape): still one review.
	sc, err := authz.EventScope(v.tenantA)
	if err != nil {
		t.Fatal(err)
	}
	if err := v.uow.InTenantTx(jobCtx(), sc, func(ctx context.Context) error {
		return v.integ.OpenReviewFromSignals(ctx, v.tenantA, match)
	}); err != nil {
		t.Fatal(err)
	}
	if n := v.count(`SELECT count(*) FROM competition.integrity_reviews WHERE match_id = $1`, match); n != 1 {
		t.Fatalf("reviews after replay: %d", n)
	}
	// Nothing else changes (no automatic sanction).
	ra2, _, ga2, _ := v.rating(a, "battle_1v1", preSeason)
	if ra2 != ra || ga2 != ga || v.seasonPoints(a) != pa {
		t.Fatalf("a review changed the rating/points: %v/%d → %v/%d, points %d → %d", ra, ga, ra2, ga2, pa, v.seasonPoints(a))
	}
	if n := v.count(`SELECT count(*) FROM competition.rating_changes WHERE match_id = $1`, match); n != ratingChanges {
		t.Fatalf("rating_changes %d → %d", ratingChanges, n)
	}
	if n := v.count(`SELECT count(*) FROM competition.match_voids`); n != 0 {
		t.Fatalf("a review created %d voids", n)
	}
	if len(v.events("match.voided")) != 0 || len(v.events("rating.recomputed")) != 0 {
		t.Fatal("a review published consequences")
	}
}
