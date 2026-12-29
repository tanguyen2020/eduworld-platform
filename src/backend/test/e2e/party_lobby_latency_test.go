//go:build e2e

package e2e

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/test/e2e/stack"
)

// F101 T015 — F101-AC-01, SC-001 (TC-PTY-004): a party of four with a WebSocket each, two on every gateway node. Every
// Ready change goes in as the command party.member.ready_set and comes out as party.member.ready_changed on the four
// connections; the time from the send of the command to each receipt has a p95 ≤ 1 s.
//
// Not parallel: it runs before the parallel tests of the package, so the measure is the one of the path.
func TestPartyReadyLatency(t *testing.T) {
	const (
		rounds  = 12
		changed = "party.member.ready_changed"
	)
	p := players(t, 4)
	party := formParty(t, p[0], p[1:]...)
	conns := make([]*stack.Conn, len(p))
	for i, d := range p {
		conns[i] = d.Connect(t, env.Realtime[i%2], changed)
	}
	var samples []time.Duration
	for n := 0; n < rounds*len(p); n++ {
		i, ready := n%len(p), (n/len(p))%2 == 0
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		began := time.Now()
		if _, err := conns[i].Send(ctx, "party.member.ready_set", map[string]any{"party_id": party, "ready": ready}); err != nil {
			t.Fatal(err)
		}
		cancel()
		for k, c := range conns {
			c.Await(t, changed, 5*time.Second, func(m map[string]any) bool {
				return len(c.Messages(changed)) > n && m["user_id"] == p[i].ID.String() && m["ready"] == ready
			})
			// Await returns the oldest match: the message of this change is the last one.
			all := c.Messages(changed)
			m := all[len(all)-1]
			if m.Payload["user_id"] != p[i].ID.String() || m.Payload["ready"] != ready || m.Payload["party_id"] != party {
				t.Fatalf("change %d on connection %d: %v", n, k, m.Payload)
			}
			if want := ready && i == len(p)-1; m.Payload["all_ready"] != want {
				t.Fatalf("change %d: all_ready %v, want %v", n, m.Payload["all_ready"], want)
			}
			samples = append(samples, m.At.Sub(began))
		}
		time.Sleep(60 * time.Millisecond) // party_lobby_cmd_rate: 5 commands per second and student
	}
	slices.Sort(samples)
	at := func(q float64) time.Duration { return samples[int(float64(len(samples))*q)-1] }
	t.Logf("Ready command → ready_changed: p50 %s, p95 %s, max %s (%d changes, %d receipts)", at(.5), at(.95), samples[len(samples)-1],
		rounds*len(p), len(samples))
	if at(.95) > time.Second {
		t.Fatalf("p95 %s > 1 s", at(.95))
	}
}
