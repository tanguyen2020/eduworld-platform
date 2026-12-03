package unit

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/ranking"
)

// T024 — F142-AC-14, F142-AC-16, F142-AC-18: ranking.Replay is the Glicko-2 run again of the chain without the voided
// matches (opponents and rules recorded at each match, RD "no games" steps of the weekly job between matches).

// match is one generated match of a chain.
type match struct {
	at    time.Time
	opp   ranking.Rating
	score float64
}

// forward is the reference: the chain played from start as F106 does it (RD steps of the weekly job between two matches,
// then ApplyMatchRating), skipping the indexes in skip, then the RD steps of the tail up to now. It returns the final
// state and the state recorded before each match (rating_changes.before) of the full chain.
func forward(rules ranking.Rules, start ranking.State, ms []match, skip map[int]bool, now time.Time) (ranking.State, []ranking.State) {
	s := start
	var prev *time.Time
	befores := make([]ranking.State, len(ms))
	for i, m := range ms {
		if skip[i] {
			continue
		}
		if prev != nil {
			for range ranking.IdleSteps(*prev, m.at, ranking.Week) {
				s.Rating = ranking.NoGames(rules.Glicko2, s.Rating)
			}
		}
		befores[i] = s
		s = ranking.Apply(rules, s, m.opp, m.score)
		at := m.at
		prev = &at
	}
	if prev != nil {
		for range ranking.IdleSteps(*prev, now, ranking.Week) {
			s.Rating = ranking.NoGames(rules.Glicko2, s.Rating)
		}
	}
	return s, befores
}

// chain generates n matches: gaps from minutes to five weeks (idle weeks), opponents across the tiers, every outcome.
func chain(r *rand.Rand, n int, from time.Time) []match {
	ms := make([]match, n)
	at := from
	for i := range ms {
		switch r.IntN(4) {
		case 0:
			at = at.Add(time.Duration(5+r.IntN(120)) * time.Minute)
		case 1:
			at = at.Add(time.Duration(1+r.IntN(6)) * 24 * time.Hour)
		default:
			at = at.Add(time.Duration(r.IntN(36*24)) * time.Hour)
		}
		ms[i] = match{at: at, opp: ranking.Rating{R: 900 + r.Float64()*1400, RD: 50 + r.Float64()*300, Sigma: 0.06},
			score: []float64{0, 0.5, 1}[r.IntN(3)]}
	}
	return ms
}

func near(a, b ranking.State) bool {
	return math.Abs(a.Rating.R-b.Rating.R) < 0.01 && math.Abs(a.Rating.RD-b.Rating.RD) < 0.01 &&
		math.Abs(a.Rating.Sigma-b.Rating.Sigma) < 0.0001 && a.Games == b.Games && a.Tier == b.Tier && a.Peak == b.Peak
}

// TestF142ReplayProperty: 200 random chains of 3–40 matches with 1–3 voided matches and idle weeks — the replay from
// the state recorded before the earliest voided match equals Glicko-2 run again from the start without them (error
// < 0.01), games played, tier (hysteresis) and peak tier included.
func TestF142ReplayProperty(t *testing.T) {
	rules := seedRules(t)
	r := rand.New(rand.NewPCG(142, 2026))
	from := time.Date(2026, 9, 1, 8, 0, 0, 0, time.UTC)
	for c := range 200 {
		n := 3 + r.IntN(38)
		ms := chain(r, n, from)
		now := ms[n-1].at.Add(time.Duration(r.IntN(30*24)) * time.Hour)
		start := ranking.State{Rating: rules.Glicko2.Initial()}
		if r.IntN(3) == 0 { // a soft-reset start (second season)
			start.Rating = rules.SeasonReset(ranking.Rating{R: 1200 + r.Float64()*900, RD: 80, Sigma: 0.06})
		}
		_, befores := forward(rules, start, ms, nil, now)
		voided := map[int]bool{}
		for len(voided) < 1+r.IntN(3) && len(voided) < n {
			voided[r.IntN(n)] = true
		}
		want, _ := forward(rules, start, ms, voided, now)

		k := slices.Min(keys(voided))
		in := ranking.Chain{Start: befores[k], Now: now, Tail: rules}
		if k > 0 {
			a := ms[k-1].at
			in.Anchor, in.Applied = &a, ranking.IdleSteps(a, ms[k].at, ranking.Week)
		}
		for i := k + 1; i < n; i++ {
			if !voided[i] {
				in.Steps = append(in.Steps, ranking.Step{MatchKey: fmt.Sprint(i), EndedAt: ms[i].at, Opponent: ms[i].opp, Score: ms[i].score, Rules: rules})
			}
		}
		got, steps := ranking.Replay(in)
		if !near(got, want) {
			t.Fatalf("chain %d (n=%d, voided=%v): replay %+v, Glicko-2 again %+v", c, n, keys(voided), got, want)
		}
		if len(steps) != len(in.Steps) {
			t.Fatalf("chain %d: %d steps for %d kept matches", c, len(steps), len(in.Steps))
		}
		if len(steps) > 0 && got.Games != befores[k].Games+len(steps) {
			t.Fatalf("chain %d: games %d, want %d", c, got.Games, befores[k].Games+len(steps))
		}
	}
}

func keys(m map[int]bool) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// F142-AC-16: a team battle step plays the virtual opponent of the other team recorded at the match — the same update
// as ApplyMatchRating.
func TestF142ReplayTeamVirtualOpponent(t *testing.T) {
	rules := seedRules(t)
	team := []ranking.Rating{{R: 1400, RD: 100, Sigma: 0.06}, {R: 1650, RD: 220, Sigma: 0.06}}
	start := ranking.State{Rating: ranking.Rating{R: 1500, RD: 120, Sigma: 0.06}, Games: 12, Tier: "T3", Peak: "T3"}
	at := time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	got, steps := ranking.Replay(ranking.Chain{Start: start, Steps: []ranking.Step{{MatchKey: "m", EndedAt: at, Opponent: ranking.Virtual(team),
		Score: 1, Rules: rules}}, Now: at, Tail: rules})
	v := ranking.Virtual(team)
	want := ranking.Update(rules.Glicko2, start.Rating, []ranking.Opponent{{R: v.R, RD: v.RD, Score: 1}})
	if math.Abs(got.Rating.R-want.R) >= 0.01 || math.Abs(got.Rating.RD-want.RD) >= 0.01 || got.Games != 13 || len(steps) != 1 {
		t.Fatalf("team step %+v, want %+v", got, want)
	}
}

// F142-AC-18: IdleSteps counts the full weeks of the gap (the weekly RD job), never negative; the tail after the last
// kept match applies them up to now; a voided first match with nothing after it gives the start back (no rating).
func TestF142IdleSteps(t *testing.T) {
	t0 := time.Date(2026, 9, 1, 8, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		gap  time.Duration
		want int
	}{{0, 0}, {-time.Hour, 0}, {6 * 24 * time.Hour, 0}, {7 * 24 * time.Hour, 1}, {20 * 24 * time.Hour, 2}, {35 * 24 * time.Hour, 5}} {
		if got := ranking.IdleSteps(t0, t0.Add(c.gap), ranking.Week); got != c.want {
			t.Errorf("gap %s: %d steps, want %d", c.gap, got, c.want)
		}
	}
	rules := seedRules(t)
	start := ranking.State{Rating: ranking.Rating{R: 1600, RD: 60, Sigma: 0.06}, Games: 30, Tier: "T4", Peak: "T5"}
	got, _ := ranking.Replay(ranking.Chain{Start: start, Now: t0.Add(30 * 24 * time.Hour), Tail: rules})
	if got != start {
		t.Fatalf("first match voided, nothing after: %+v, want the start %+v", got, start)
	}
	a := t0
	got, _ = ranking.Replay(ranking.Chain{Start: start, Anchor: &a, Applied: 1, Now: t0.Add(21 * 24 * time.Hour), Tail: rules})
	want := start.Rating
	for range 2 {
		want = ranking.NoGames(rules.Glicko2, want)
	}
	if math.Abs(got.Rating.RD-want.RD) >= 0.01 || got.Rating.R != start.Rating.R || got.Games != start.Games {
		t.Fatalf("tail RD steps: %+v, want RD %.2f", got, want.RD)
	}
}
