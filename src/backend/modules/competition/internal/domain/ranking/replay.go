package ranking

import "time"

// Replay of a rating chain after a voided match (F142, ADR-0109 §5, COMPETITION_SYSTEM §7.5): the Glicko-2 updates of
// the student are run again from the state recorded just before the earliest voided match of the chain, skipping every
// voided match, with the opponents and the Ranking Rules recorded at each match (no propagation: an opponent keeps its
// rating). Between two matches the "no games" steps of the weekly RD job (F106) are replayed as IdleSteps of the gap.
// Pure: no I/O, no clock (now is an argument).

// Week is the period of the RD inflation job of F106 (a rating idle for a full week gets one "no games" step).
const Week = 7 * 24 * time.Hour

// State is a rating with what a step changes besides Glicko-2: games played, tier and peak tier ("" = none:
// provisional or never rated).
type State struct {
	Rating Rating
	Games  int
	Tier   string
	Peak   string
}

// Step is one match of the chain that is replayed: the end of the match, the opponent recorded at that match (the
// virtual opponent of the other team in a team battle), the score of the student and the Ranking Rules version of the
// match.
type Step struct {
	MatchKey string // opaque id of the match (reported back in StepResult)
	EndedAt  time.Time
	Opponent Rating
	Score    float64
	Rules    Rules
}

// Chain is the input of Replay.
type Chain struct {
	// Start is the state recorded just before the earliest voided match (rating_changes.before), Peak the highest tier
	// reached before it.
	Start State
	// Anchor is the end of the last match kept before the earliest voided match (nil: the voided match was the first
	// match of the season key — the rating did not exist, so no RD step ran before the next match).
	Anchor *time.Time
	// Applied is the number of "no games" steps already in Start (IdleSteps(Anchor, end of the voided match)).
	Applied int
	// Steps are the kept matches after the earliest voided match, in chain order (ended_at, match id).
	Steps []Step
	// Now ends the tail: the RD steps after the last kept match up to now, with Tail rules (in effect now).
	Now  time.Time
	Tail Rules
	// Period of the RD steps (0 = Week).
	Period time.Duration
}

// StepResult is one replayed match: the RD steps applied before it and the state before and after it.
type StepResult struct {
	MatchKey  string
	IdleSteps int
	Opponent  Rating
	Score     float64
	Before    State
	After     State
}

// IdleSteps is the number of "no games" steps the weekly RD job applies to a rating idle from prevEnd to next: one per
// full period (F106: a rating not played and not inflated for a week gets one step). Never negative.
func IdleSteps(prevEnd, next time.Time, period time.Duration) int {
	if period <= 0 {
		period = Week
	}
	if !next.After(prevEnd) {
		return 0
	}
	return int(next.Sub(prevEnd) / period)
}

// idle applies n "no games" steps.
func idle(p Glicko2Params, r Rating, n int) Rating {
	for range n {
		r = NoGames(p, r)
	}
	return r
}

// Apply is one rated match of a state under rules: Glicko-2 against the opponent, one more game, the tier with its
// hysteresis (none while provisional) and the peak (never lowered) — the same step as ApplyMatchRating (F106).
func Apply(rules Rules, s State, opp Rating, score float64) State {
	a := State{Rating: Update(rules.Glicko2, s.Rating, []Opponent{{R: opp.R, RD: opp.RD, Score: score}}), Games: s.Games + 1, Peak: s.Peak}
	if !rules.IsProvisional(a.Games, a.Rating.RD) {
		a.Tier = rules.Tiers.TierOf(a.Rating.R, s.Tier)
		a.Peak = rules.Tiers.Peak(s.Peak, a.Tier)
	}
	return a
}

// Replay runs the chain again and returns the final state (after the tail RD steps up to Now) and every replayed step.
// With no kept step the result is Start plus the RD steps from Anchor to Now (a first match voided with nothing after it
// gives Start back unchanged: the rating never existed before it).
func Replay(c Chain) (State, []StepResult) {
	period := c.Period
	if period <= 0 {
		period = Week
	}
	s := c.Start
	prev := c.Anchor
	applied := c.Applied
	out := make([]StepResult, 0, len(c.Steps))
	for _, st := range c.Steps {
		n := 0
		if prev != nil {
			n = max(IdleSteps(*prev, st.EndedAt, period)-applied, 0)
		}
		applied = 0
		before := s
		before.Rating = idle(st.Rules.Glicko2, s.Rating, n)
		after := Apply(st.Rules, before, st.Opponent, st.Score)
		out = append(out, StepResult{MatchKey: st.MatchKey, IdleSteps: n, Opponent: st.Opponent, Score: st.Score, Before: before, After: after})
		s = after
		end := st.EndedAt
		prev = &end
	}
	if prev != nil {
		s.Rating = idle(c.Tail.Glicko2, s.Rating, max(IdleSteps(*prev, c.Now, period)-applied, 0))
	}
	return s, out
}
