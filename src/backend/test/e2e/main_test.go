//go:build e2e

// Package e2e holds the end-to-end tests of the backend on the real binaries (make test-e2e, harness in ./stack): HTTP to
// core-api, WebSocket to two realtime nodes, relays, consumers and jobs in worker. Keycloak and the token issuer are test
// doubles (R17).
package e2e

import (
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/test/e2e/stack"
)

var env *stack.Stack

func TestMain(m *testing.M) { os.Exit(stack.Main(m, &env)) }

// grade of the students of the tests: above the same-grade rule of the parties of grades 1–3.
const grade = 6

// player is a student signed in on one device with a game session.
func player(t *testing.T, st *stack.Student) *stack.Device {
	t.Helper()
	d := st.Login(t)
	d.StartSession(t, false).Want(t, "createGameSession", http.StatusCreated)
	return d
}

func players(t *testing.T, n int) []*stack.Device {
	t.Helper()
	out := make([]*stack.Device, n)
	for i, st := range env.Students(t, n, grade) {
		out[i] = player(t, st)
	}
	return out
}

// createParty opens a friend party led by d.
func createParty(t *testing.T, d *stack.Device) string {
	t.Helper()
	return d.Call(t, http.MethodPost, "/multiplayer/parties", map[string]any{"name": "Nhóm thử", "party_type": "friend"}).
		Want(t, "createParty", http.StatusCreated).Str("party_id")
}

// befriend makes a and b friends (request, accept) and waits until module competition knows it.
func befriend(t *testing.T, a, b *stack.Device) {
	t.Helper()
	id := a.Call(t, http.MethodPost, "/social/friend-requests", map[string]any{"addressee_id": b.ID}).
		Want(t, "sendFriendRequest", http.StatusCreated).Str("request_id")
	if r := b.Call(t, http.MethodPost, "/social/friend-requests/"+id+":accept", nil); r.Status >= 300 {
		t.Fatalf("acceptFriendRequest: %d %s", r.Status, r.Raw)
	}
	if !stack.Until(time.Minute, 100*time.Millisecond, func() bool {
		return env.Count(t, "competition", `SELECT count(*) FROM ref.friendships WHERE active
			AND user_low_id = least($1::uuid, $2::uuid) AND user_high_id = greatest($1::uuid, $2::uuid)`, a.ID, b.ID) > 0
	}) {
		t.Fatal("friendship not projected into module competition")
	}
}

func invite(t *testing.T, party string, from, to *stack.Device) string {
	t.Helper()
	return from.Call(t, http.MethodPost, "/multiplayer/parties/"+party+"/invitations", map[string]any{"invitee_id": to.ID}).
		Want(t, "inviteToParty", http.StatusCreated).Str("invitation_id")
}

// formParty makes a party of leader and members through friend requests and invitations.
func formParty(t *testing.T, leader *stack.Device, members ...*stack.Device) string {
	t.Helper()
	id := createParty(t, leader)
	for _, m := range members {
		befriend(t, leader, m)
		inv := invite(t, id, leader, m)
		m.Call(t, http.MethodPost, "/multiplayer/invitations/"+inv+":accept", nil).Want(t, "acceptPartyInvitation", http.StatusOK)
	}
	return id
}

func getParty(t *testing.T, d *stack.Device, id string) stack.Response {
	t.Helper()
	return d.Call(t, http.MethodGet, "/multiplayer/parties/"+id, nil).Want(t, "getParty", http.StatusOK)
}

// is matches a payload whose field is the id.
func is(field string, id uuid.UUID) func(map[string]any) bool {
	return func(p map[string]any) bool { return p[field] == id.String() }
}

func mustID(t *testing.T, s string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// awaitRevoked waits until identity revoked the login session of a device with a reason (F013-AC-29).
func awaitRevoked(t *testing.T, d *stack.Device, reason string) {
	t.Helper()
	if !stack.Until(time.Minute, 100*time.Millisecond, func() bool {
		return env.Count(t, "identity", `SELECT count(*) FROM identity.game_auth_sessions WHERE user_id = $1 AND device_id = $2
			AND revoked_at IS NOT NULL AND revoke_reason = $3`, d.ID, d.DeviceID(), reason) == 1
	}) {
		t.Fatalf("login session of %s not revoked with %s within 1 minute", d.Username, reason)
	}
}
