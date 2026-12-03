//go:build integration

package integration

import (
	"net/http"
	"strings"
	"testing"
)

// TestF142MatchHistoryAdjusted covers the backend part of F142-AC-27: listMyMatches and getMatch carry result_adjusted =
// true for a match with an approved void (false otherwise and while the void is only pending), with no reason, no name
// of the decider and no void id.
func TestF142MatchHistoryAdjusted(t *testing.T) {
	v := setupVoid(t)
	a, b := v.kidA(), v.kidA()
	voided, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 5}, {b, 1, "loss", 2}}, ranked())
	v.clock.Add(1e9)
	kept, _ := v.playedMatch(v.tenantA, []line{{a, 0, "loss", 1}, {b, 1, "win", 3}}, ranked())
	void := v.propose(v.tenantA, voided)

	adjusted := func(k kid) map[string]any {
		t.Helper()
		r := v.call(k, http.MethodGet, "/competition/matches", "", nil)
		if r.status != http.StatusOK {
			t.Fatalf("listMyMatches: %d %s", r.status, r.raw)
		}
		out := map[string]any{}
		for _, m := range r.data() {
			out[m["match_id"].(string)] = m["result_adjusted"]
		}
		return out
	}
	if got := adjusted(a); got[voided.String()] != false || got[kept.String()] != false {
		t.Fatalf("pending void shown as adjusted: %v", got)
	}
	v.approve(v.tenantA, void)
	for _, k := range []kid{a, b} {
		got := adjusted(k)
		if got[voided.String()] != true || got[kept.String()] != false {
			t.Fatalf("history of %s: %v", k.nickname, got)
		}
	}
	d := v.call(a, http.MethodGet, "/competition/matches/"+voided.String(), "", nil)
	if d.status != http.StatusOK || d.body["result_adjusted"] != true {
		t.Fatalf("getMatch: %d %s", d.status, d.raw)
	}
	for _, leak := range []string{"answer_timing", void, v.sa1ID.String(), v.sa2ID.String(), voidNote} {
		if strings.Contains(d.raw, leak) {
			t.Fatalf("getMatch leaks %q: %s", leak, d.raw)
		}
	}
	if k := v.call(a, http.MethodGet, "/competition/matches/"+kept.String(), "", nil); k.body["result_adjusted"] != false {
		t.Fatalf("kept match: %s", k.raw)
	}
}
