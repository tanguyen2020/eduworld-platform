//go:build e2e

package e2e

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/tanguyen2020/eduworld-platform/src/backend/test/e2e/stack"
)

const (
	ended = "session.session.ended"
	// lifecycleBudget is the limit of F016-AC-24 for the whole chain.
	lifecycleBudget = time.Minute
)

func endReason(t *testing.T, d *stack.Device) string {
	t.Helper()
	var r string
	if err := env.DB("game").QueryRowContext(context.Background(), `SELECT coalesce(end_reason, '') FROM game.game_sessions WHERE game_session_id = $1`,
		d.GameSessionID).Scan(&r); err != nil {
		t.Fatal(err)
	}
	return r
}

// refused checks that the refresh token of a device no longer works (F013-AC-29).
func refused(t *testing.T, d *stack.Device) {
	t.Helper()
	if r := d.Refresh(t); r.Status != http.StatusUnauthorized || r.Str("code") != "REFRESH_TOKEN_INVALID" {
		t.Fatalf("refresh: %d %s, want 401 REFRESH_TOKEN_INVALID", r.Status, r.Str("code"))
	}
}

// F016 T036 — F016-AC-24 (TC-AUTH-006), account lock: the System Admin locks a student who is playing. Within one minute
// the game session ends with account_locked, the connection is told and closed with 4403, the login session is revoked and
// its refresh token refused, and Keycloak has the account disabled without session. Another student plays on.
func TestLockEndsSessions(t *testing.T) {
	t.Parallel()
	p := players(t, 2)
	locked, other := p[0], p[1]
	conn, connOther := locked.Connect(t, env.Realtime[0], ended), other.Connect(t, env.Realtime[0], ended)

	began := time.Now()
	env.Admin(t, http.MethodPost, "/admin/users/"+locked.ID.String()+":lock", env.Common, map[string]any{"reason": "e2e lock"}).
		Want(t, "lockUser", http.StatusNoContent)
	select {
	case <-conn.Done():
	case <-time.After(lifecycleBudget):
		t.Fatal("connection not closed within 1 minute of the lock")
	}
	t.Logf("connection closed %s after the lock", time.Since(began).Round(time.Millisecond))
	if code := websocket.CloseStatus(conn.Err()); code != 4403 {
		t.Fatalf("closed with %d (%v), want 4403", code, conn.Err())
	}
	if m := conn.Messages(ended); len(m) != 1 || m[0].Payload["reason"] != "account_locked" || m[0].Payload["game_session_id"] != locked.GameSessionID {
		t.Fatalf("%s: %v", ended, m)
	}
	awaitRevoked(t, locked, "account_locked")
	refused(t, locked)
	if !stack.Until(lifecycleBudget-time.Since(began), 100*time.Millisecond, func() bool {
		return !env.KC.Enabled(locked.Username) && env.KC.Sessions(locked.Username) == 0
	}) {
		t.Fatalf("Keycloak: enabled %v, %d sessions", env.KC.Enabled(locked.Username), env.KC.Sessions(locked.Username))
	}
	if r := endReason(t, locked); r != "account_locked" {
		t.Fatalf("game session ended with %q", r)
	}
	if took := time.Since(began); took > lifecycleBudget {
		t.Fatalf("the chain took %s", took)
	} else {
		t.Logf("lock → game session, login session, refresh and Keycloak in %s", took.Round(time.Millisecond))
	}
	if r := locked.TryLogin(t, locked.DeviceID()); r.Status == http.StatusOK {
		t.Fatal("a locked student signed in")
	}

	if !connOther.Open() || len(connOther.Messages(ended)) != 0 || endReason(t, other) != "" {
		t.Fatalf("the other student was touched: %v, %v, %q", connOther.Err(), connOther.Messages(ended), endReason(t, other))
	}
	other.Refresh(t).Want(t, "refresh of the other student", http.StatusOK)
}

// F016 T036 — F016-AC-24, inactive cleanup (job student-inactive-cleanup of the worker binary): a student past
// inactive_student_cleanup_days who is in the game is skipped and plays on (ADR-0032: active_game_session blocks the
// cleanup). Once out of the game, still signed in on the device, the next run cleans the account and within one minute the
// login session is revoked with cleanup and its refresh token refused.
func TestCleanupEndsSessions(t *testing.T) {
	t.Parallel()
	p := players(t, 2)
	idle, other := p[0], p[1]
	conn := idle.Connect(t, env.Realtime[0], ended)
	if !stack.Until(time.Minute, 100*time.Millisecond, func() bool { // written by a consumer of the start of the session
		return env.Count(t, "identity", `SELECT count(*) FROM identity.users WHERE user_id = $1 AND last_login_at IS NOT NULL`, idle.ID) == 1
	}) {
		t.Fatal("last_login_at not written")
	}
	// TEST FIXTURE: nothing in the product moves a login into the past.
	if _, err := env.DB("identity").ExecContext(context.Background(), `UPDATE identity.users SET last_login_at = now() - interval '400 days',
		provisioned_at = now() - interval '500 days' WHERE user_id = $1`, idle.ID); err != nil {
		t.Fatal(err)
	}
	cleaned := func() bool {
		return env.Count(t, "identity", `SELECT count(*) FROM identity.users WHERE user_id = $1 AND deleted_at IS NOT NULL`, idle.ID) == 1
	}

	env.RunJob(t, "student-inactive-cleanup")
	if cleaned() || !conn.Open() || endReason(t, idle) != "" {
		t.Fatalf("a student in the game was cleaned up: connection %v, session %q", conn.Err(), endReason(t, idle))
	}
	if n := env.Count(t, "identity", `SELECT count(*) FROM platform.student_cleanup_runs WHERE tenant_id = $1 AND status = 'completed'
		AND candidates = 1 AND cleaned = 0 AND skipped_active = 1`, env.Common); n != 1 {
		t.Fatalf("%d runs with the student skipped, want 1", n)
	}
	idle.Refresh(t).Want(t, "refresh of the student in the game", http.StatusOK)

	conn.Abort()
	idle.Call(t, http.MethodPost, "/game/sessions/"+idle.GameSessionID+":end", nil).Want(t, "endGameSession", http.StatusNoContent)
	if r := idle.Refresh(t); r.Status != http.StatusOK {
		t.Fatalf("the device must stay signed in after the end of the game session: %d %s", r.Status, r.Raw)
	}
	began := time.Now()
	env.RunJob(t, "student-inactive-cleanup")
	if !cleaned() {
		t.Fatal("the inactive student was not cleaned up")
	}
	awaitRevoked(t, idle, "cleanup")
	refused(t, idle)
	if took := time.Since(began); took > lifecycleBudget {
		t.Fatalf("the chain took %s", took)
	} else {
		t.Logf("cleanup → login session and refresh in %s (job included)", took.Round(time.Millisecond))
	}
	other.Refresh(t).Want(t, "refresh of the other student", http.StatusOK)
}
