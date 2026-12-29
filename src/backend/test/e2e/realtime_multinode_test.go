//go:build e2e

package e2e

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/tanguyen2020/eduworld-platform/src/backend/test/e2e/stack"
)

// F090 T033 — F090-AC-28 (TC-PERF-014): two gateway nodes without sticky sessions. Each student gets its own messages on
// whatever node holds the connection, and a second connection of the same game session on the other node replaces the first
// one (4409, no session.session.replaced: it is the same session), after which the messages follow the new node.
func TestRealtimeTwoNodes(t *testing.T) {
	t.Parallel()
	const received = "party.invitation.received"
	p := players(t, 4)
	leader, guests, stranger := p[0], p[1:3], p[3]
	leader.Connect(t, env.Realtime[0], received)
	conns := []*stack.Conn{guests[0].Connect(t, env.Realtime[0], received, replaced), guests[1].Connect(t, env.Realtime[1], received, replaced)}
	connStranger := stranger.Connect(t, env.Realtime[1], received)

	party := createParty(t, leader)
	want := make([]string, len(guests))
	for i, g := range guests {
		befriend(t, leader, g)
		want[i] = invite(t, party, leader, g)
	}
	for i, c := range conns {
		c.Await(t, received, 5*time.Second, nil)
		if m := c.Messages(received); len(m) != 1 || m[0].Payload["invitation_id"] != want[i] {
			t.Fatalf("guest %d on node %d got %v, want only invitation %s", i, i+1, m, want[i])
		}
	}
	if m := connStranger.Messages(received); len(m) != 0 {
		t.Fatalf("a student without invitation got %v", m)
	}

	// The first guest moves to node 2 with the same game session.
	moved := guests[0].Connect(t, env.Realtime[1], received, "party.invitation.updated", replaced)
	select {
	case <-conns[0].Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the connection on node 1 is not replaced within 5 s")
	}
	if code := websocket.CloseStatus(conns[0].Err()); code != 4409 {
		t.Fatalf("replaced across nodes: closed with %d (%v), want 4409", code, conns[0].Err())
	}
	if m := conns[0].Messages(replaced); len(m) != 0 {
		t.Fatalf("a reconnection of the same session must not say it was replaced by another device: %v", m)
	}
	if r := leader.Call(t, http.MethodPost, "/multiplayer/invitations/"+want[0]+":cancel", nil); r.Status != http.StatusNoContent {
		t.Fatalf("cancelPartyInvitation: %d %s", r.Status, r.Raw)
	}
	moved.Await(t, "party.invitation.updated", 5*time.Second, func(p map[string]any) bool { return p["invitation_id"] == want[0] })
	for name, c := range map[string]*stack.Conn{"moved guest": moved, "second guest": conns[1], "stranger": connStranger} {
		if !c.Open() {
			t.Fatalf("%s closed: %v", name, c.Err())
		}
	}
}

// F090 T033 — F090-AC-29 (TC-PERF-014): over ws_accept_rate or ws_per_gateway_node a new connection is closed with 4429 and
// a time to wait; the open connections stay, and the refused student gets in after that time or on another node.
func TestRealtimeNodeLimits(t *testing.T) {
	t.Parallel()
	p := players(t, 4)
	// refused dials until a connection is refused and returns the wait it was told.
	refused := func(url string, d *stack.Device) time.Duration {
		t.Helper()
		c, err := d.Dial(t, url)
		if err == nil {
			t.Fatalf("%s was accepted over the limit (open %v)", d.Username, c.Open())
		}
		var ce websocket.CloseError
		if !errors.As(err, &ce) || ce.Code != 4429 {
			t.Fatalf("refused with %v, want 4429", err)
		}
		ms, ok := strings.CutPrefix(ce.Reason, "retry_after_ms=")
		n, convErr := strconv.Atoi(ms)
		if !ok || convErr != nil || n <= 0 {
			t.Fatalf("no time to wait in the close reason %q", ce.Reason)
		}
		return time.Duration(n) * time.Millisecond
	}

	full := env.RealtimeNode(t, "e2e-rt-full", map[string]string{"EW_WS_MAX_CONNECTIONS": "2"})
	open := []*stack.Conn{p[0].Connect(t, full), p[1].Connect(t, full)}
	refused(full, p[2])
	other := p[2].Connect(t, env.Realtime[0]) // no sticky session: the next node takes it
	open[0].Abort()
	if !stack.Until(5*time.Second, 200*time.Millisecond, func() bool { // the place is free again
		c, err := p[3].Dial(t, full)
		if err == nil {
			open[0] = c
		}
		return err == nil
	}) {
		t.Fatal("no connection accepted after one left")
	}
	for i, c := range append(open, other) {
		if !c.Open() {
			t.Fatalf("connection %d closed: %v", i, c.Err())
		}
	}

	slow := env.RealtimeNode(t, "e2e-rt-slow", map[string]string{"EW_WS_ACCEPT_RATE": "1"})
	first := p[0].Connect(t, slow)
	wait := refused(slow, p[2])
	time.Sleep(wait)
	p[2].Connect(t, slow)
	if !first.Open() {
		t.Fatalf("the first connection closed: %v", first.Err())
	}
}
