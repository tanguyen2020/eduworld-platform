//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/test/e2e/stack"
)

const (
	memberStatus = "party.member.status_changed"
	leaderMoved  = "party.leader.transferred"
	snapshot     = "party.state.snapshot"
	// sweep is how long a change of presence may take to reach the party: a cycle of the party sweeper (5 s) and the way.
	sweep = 15 * time.Second
	// leaderGrace is party_leader_grace (PARTY_SYSTEM §9), the default of the product.
	leaderGrace = 60 * time.Second
)

// connectParty opens the WebSocket of each member, alternating between the two nodes, and waits until the party sees all
// of them connected.
func connectParty(t *testing.T, party string, p []*stack.Device) []*stack.Conn {
	t.Helper()
	out := make([]*stack.Conn, len(p))
	for i, d := range p {
		out[i] = d.Connect(t, env.Realtime[i%2], memberStatus, leaderMoved, snapshot, "party.session.started")
	}
	if !stack.Until(sweep, 200*time.Millisecond, func() bool {
		for _, d := range p {
			if s := statusOf(getParty(t, p[0], party), d); s != "online" {
				return false
			}
		}
		return true
	}) {
		t.Fatalf("the party does not see its members online: %s", getParty(t, p[0], party).Raw)
	}
	return out
}

// statusOf is the presence of a member in the answer of getParty ("" when not a member).
func statusOf(r stack.Response, d *stack.Device) string {
	members, _ := r.Body["members"].([]any)
	for _, m := range members {
		mm, _ := m.(map[string]any)
		if mm["student_id"] == d.ID.String() {
			s, _ := mm["presence"].(string)
			return s
		}
	}
	return ""
}

func gone(d *stack.Device) func(map[string]any) bool {
	return func(p map[string]any) bool { return p["user_id"] == d.ID.String() && p["status"] == "disconnected" }
}

// takeNickname types a nickname (it goes through the moderation) and waits until module competition knows it.
func takeNickname(t *testing.T, d *stack.Device, name string) {
	t.Helper()
	d.Call(t, http.MethodPatch, "/game/profile", map[string]any{"nickname": name}).Want(t, "updateGameProfile", http.StatusOK)
	if !stack.Until(time.Minute, 100*time.Millisecond, func() bool {
		return env.Count(t, "competition", `SELECT count(*) FROM ref.player_profiles WHERE student_id = $1 AND nickname <> ''`, d.ID) == 1
	}) {
		t.Fatal("nickname not projected into module competition")
	}
}

// enter goes to an area (hub.instance.join) and returns the room the server chose.
func enter(t *testing.T, c *stack.Conn, area string) any {
	t.Helper()
	ack, _, err := c.Request(context.Background(), "hub.instance.join", map[string]any{"area_id": area}, 10*time.Second)
	if err != nil {
		t.Fatalf("hub.instance.join: %v", err)
	}
	var p struct {
		Result map[string]any `json:"result"`
	}
	if err := json.Unmarshal(ack.Payload, &p); err != nil {
		t.Fatal(err)
	}
	return p.Result["room_id"]
}

// startActivity takes a party through its lobby: the leader p[0] selects the activity, everybody is ready, the leader
// starts.
func startActivity(t *testing.T, party string, p []*stack.Device, kind, ref string) {
	t.Helper()
	version := func() any { return getParty(t, p[0], party).Body["state_version"] }
	p[0].Call(t, http.MethodPut, "/multiplayer/parties/"+party+"/activity",
		map[string]any{"activity_type": kind, "activity_ref": ref, "expected_version": version()}).Want(t, "selectPartyActivity", http.StatusOK)
	for _, d := range p {
		if r := d.Call(t, http.MethodPut, "/multiplayer/parties/"+party+"/members/me/ready", map[string]any{"ready": true}); r.Status >= 300 {
			t.Fatalf("setPartyReady: %d %s", r.Status, r.Raw)
		}
	}
	if r := p[0].Call(t, http.MethodPost, "/multiplayer/parties/"+party+":start", map[string]any{"expected_version": version()}); r.Status >= 300 {
		t.Fatalf("startPartySession: %d %s", r.Status, r.Raw)
	}
}

// F101 T032 — F101-AC-14, F101-AC-17 (TC-PTY-008): in an explore activity a member loses its network. The two others see it
// disconnected and play on in the same room; back within disconnect_grace, on the other node, it gets the state of the
// party with the room to return to, and it is still a member of the session.
func TestPartyMemberDisconnects(t *testing.T) {
	t.Parallel()
	// TEST FIXTURE: an area open to every grade band, as the projection of the world catalog stores it.
	const area = "e2e_meadow"
	if _, err := env.DB("competition").ExecContext(context.Background(), `INSERT INTO ref.world_areas (area_id, capacity, max_speed_mps, bounds, spawn_points,
		allowed_grade_bands, requires_unlock, status, source_version) VALUES ($1, 40, 6, '{"min":[-200,-10,-200],"max":[200,50,200]}',
		'{"default":[0,0,0]}', ARRAY['g1_3','g4_5','g6_7','g8_9']::varchar(64)[], false, 'active', 1)`, area); err != nil {
		t.Fatal(err)
	}
	p := players(t, 3)
	for i, d := range p {
		takeNickname(t, d, []string{"Mèo Nhỏ", "Thỏ Nhỏ", "Cá Nhỏ"}[i]) // nobody enters the world without a nickname
	}
	party := formParty(t, p[0], p[1:]...)
	conns := connectParty(t, party, p)

	startActivity(t, party, p, "explore", area)
	room := conns[2].Await(t, "party.session.started", sweep, nil).Payload["room_id"]
	if s, _ := room.(string); s == "" {
		t.Fatal("party.session.started without room_id")
	}

	for i, c := range conns {
		if got := enter(t, c, area); got != room {
			t.Fatalf("member %d is in room %v, want %v", i, got, room)
		}
	}

	began := time.Now()
	conns[2].Abort()
	for i, c := range conns[:2] {
		m := c.Await(t, memberStatus, sweep, gone(p[2]))
		t.Logf("member %d learned the disconnection after %s", i, m.At.Sub(began).Round(time.Millisecond))
	}
	during := getParty(t, p[1], party)
	if during.Str("status") != "in_activity" || during.Body["current_room_id"] != room || statusOf(during, p[2]) != "offline" {
		t.Fatalf("the activity must go on for the others with the place kept: %s", during.Raw)
	}
	if !conns[0].Open() || !conns[1].Open() {
		t.Fatal("the connections of the others must stay")
	}

	back := p[2].Connect(t, env.Realtime[1], memberStatus, snapshot)
	m := back.Await(t, snapshot, sweep, nil)
	if m.Payload["party_id"] != party || m.Payload["status"] != "in_activity" || m.Payload["room_id"] != room {
		t.Fatalf("snapshot of the member back: %v, want room %v", m.Payload, room)
	}
	if got := enter(t, back, area); got != room {
		t.Fatalf("the member back is in room %v, want %v", got, room)
	}
	if after := getParty(t, p[2], party); after.Body["current_room_id"] != room || statusOf(after, p[2]) != "in_activity" || after.Str("leader_id") != p[0].ID.String() {
		t.Fatalf("party after the return: %s", after.Raw)
	}
	if n := env.Count(t, "competition", `SELECT count(*) FROM multiplayer.session_memberships m JOIN multiplayer.party_activities a USING (party_activity_id)
		WHERE a.party_id = $1 AND a.ended_at IS NULL AND m.left_at IS NULL AND m.deleted_at IS NULL`, party); n != 3 {
		t.Fatalf("open session memberships: %d, want 3", n)
	}
}

// F101 T032 — F101-AC-15 (TC-PTY-009): the leader loses its network in the lobby. Back within party_leader_grace it stays
// the leader; gone for longer, the member who joined first takes over and everybody is told.
func TestPartyLeaderDisconnects(t *testing.T) {
	t.Parallel()
	p := players(t, 3)
	party := formParty(t, p[0], p[1:]...)
	conns := connectParty(t, party, p)
	reconnecting := func(want bool) {
		t.Helper()
		if !stack.Until(sweep, 200*time.Millisecond, func() bool {
			return getParty(t, p[1], party).Body["leader_reconnecting"] == want
		}) {
			t.Fatalf("leader_reconnecting is not %v: %s", want, getParty(t, p[1], party).Raw)
		}
	}
	leads := func(d *stack.Device) error {
		if r := getParty(t, p[1], party); r.Str("leader_id") != d.ID.String() {
			return fmt.Errorf("leader %s, want %s", r.Str("leader_id"), d.ID)
		}
		return nil
	}

	conns[0].Abort()
	reconnecting(true)
	conns[0] = p[0].Connect(t, env.Realtime[1], memberStatus, leaderMoved, snapshot)
	conns[0].Await(t, snapshot, sweep, is("party_id", mustID(t, party)))
	reconnecting(false)
	if err := leads(p[0]); err != nil {
		t.Fatal("back within the grace: ", err)
	}

	began := time.Now()
	conns[0].Abort()
	reconnecting(true)
	for time.Since(began) < leaderGrace-5*time.Second {
		if err := leads(p[0]); err != nil {
			t.Fatalf("%s after the disconnection, before the grace ended: %v", time.Since(began).Round(time.Second), err)
		}
		time.Sleep(time.Second)
	}
	for i, c := range conns[1:] {
		m := c.Await(t, leaderMoved, leaderGrace, nil)
		if m.Payload["to_user_id"] != p[1].ID.String() || m.Payload["from_user_id"] != p[0].ID.String() || m.Payload["reason"] != "leader_disconnected" {
			t.Fatalf("leader transfer: %v, want to %s (joined first)", m.Payload, p[1].ID)
		}
		t.Logf("member %d learned the new leader %s after the disconnection", i+1, m.At.Sub(began).Round(time.Millisecond))
		if n := len(c.Messages(leaderMoved)); n != 1 {
			t.Fatalf("%d leader transfers, want only the one after the grace", n)
		}
	}
	if err := leads(p[1]); err != nil {
		t.Fatal(err)
	}
	if statusOf(getParty(t, p[1], party), p[0]) != "offline" {
		t.Fatal("the former leader must stay a member, offline")
	}
}
