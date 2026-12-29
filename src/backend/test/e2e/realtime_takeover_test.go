//go:build e2e

package e2e

import (
	"net/http"
	"testing"
	"time"

	"github.com/coder/websocket"
)

const replaced = "session.session.replaced"

// F090 T030 — F090-AC-25, F090-AC-26 (TC-AUTH-015): a student plays on device A (node 1) and signs in on device B; after
// the confirmed takeover A receives session.session.replaced for its game session and is closed with 4409, B plays on (node
// 2) and is not closed by a replaced message aimed at the old session, and another student on the node of A keeps the
// connection.
func TestRealtimeTakeover(t *testing.T) {
	t.Parallel()
	st := env.Students(t, 2, grade)
	a, other := player(t, st[0]), player(t, st[1])
	connA := a.Connect(t, env.Realtime[0], replaced)
	connOther := other.Connect(t, env.Realtime[0], replaced)

	b := st[0].Login(t)
	if r := b.StartSession(t, false).Want(t, "second device without takeover", http.StatusConflict); r.Str("code") != "ACTIVE_SESSION_ON_OTHER_DEVICE" {
		t.Fatalf("code %s", r.Raw)
	}
	time.Sleep(500 * time.Millisecond) // the question alone changes nothing: A plays on
	if !connA.Open() || len(connA.Messages(replaced)) != 0 {
		t.Fatalf("A before the confirmation: open %v, %v", connA.Open(), connA.Messages(replaced))
	}
	began := time.Now()
	if r := b.StartSession(t, true).Want(t, "takeover", http.StatusCreated); r.Str("replaced_session_id") != a.GameSessionID {
		t.Fatalf("replaced_session_id: %s, want %s", r.Str("replaced_session_id"), a.GameSessionID)
	}
	connB := b.Connect(t, env.Realtime[1], replaced)

	select {
	case <-connA.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("A not closed within 5 s of the takeover")
	}
	t.Logf("A closed %s after the takeover request", time.Since(began).Round(time.Millisecond))
	if code := websocket.CloseStatus(connA.Err()); code != 4409 {
		t.Fatalf("A closed with %d (%v), want 4409", code, connA.Err())
	}
	msgs := connA.Messages(replaced)
	if len(msgs) != 1 || msgs[0].Payload["game_session_id"] != a.GameSessionID {
		t.Fatalf("A must get one %s of its session before the close: %v", replaced, msgs)
	}

	// The same message again, late: it names the old session, so the connection of B stays (F090-AC-26).
	env.Publish(t, a.ID, replaced, msgs[0].Payload)
	time.Sleep(time.Second)
	if !connB.Open() || len(connB.Messages(replaced)) != 0 {
		t.Fatalf("B: open %v (%v), %v", connB.Open(), connB.Err(), connB.Messages(replaced))
	}
	if !connOther.Open() || len(connOther.Messages(replaced)) != 0 {
		t.Fatalf("the other student: open %v (%v), %v", connOther.Open(), connOther.Err(), connOther.Messages(replaced))
	}
	if n := env.Count(t, "game", `SELECT count(*) FROM game.game_sessions WHERE student_id = $1 AND ended_at IS NULL AND game_session_id = $2`,
		a.ID, b.GameSessionID); n != 1 {
		t.Fatal("the session of B is not the active one")
	}
	if n := env.Count(t, "game", `SELECT count(*) FROM game.game_sessions WHERE student_id = $1 AND ended_at IS NULL`, a.ID); n != 1 {
		t.Fatalf("active sessions of the student: %d", n)
	}
	// TC-AUTH-015: identity revokes the login session of A (consumer of game_session.replaced) and its refresh token no longer
	// works, while B stays signed in.
	awaitRevoked(t, a, "takeover")
	if r := a.Refresh(t); r.Status != http.StatusUnauthorized || r.Str("code") != "REFRESH_TOKEN_INVALID" {
		t.Fatalf("refresh of A: %d %s", r.Status, r.Str("code"))
	}
	b.Refresh(t).Want(t, "refresh of B", http.StatusOK)
}
