package devseed

import (
	"context"
	"testing"
	"time"
)

// MOCK (TEST FAKE) login: a seed run signs each account in once while its portal token is young (Keycloak brute-force
// protection and portal_login_rate count every login; a portal access token lives 5 minutes). The same user is served
// from the cache, another user is a new login, an old token is replaced, and Fresh always signs in again (401 retry).
func TestLoginsSignsEachUserInOncePerMaxAge(t *testing.T) {
	now := time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC)
	calls := map[string]int{}
	l := &Logins{MaxAge: 4 * time.Minute, Now: func() time.Time { return now },
		Login: func(_ context.Context, u string) (string, error) { calls[u]++; return "tok-" + u, nil }}
	ctx := context.Background()
	for range 3 {
		if tok, err := l.Token(ctx, "sa.admin"); err != nil || tok != "tok-sa.admin" {
			t.Fatalf("token %q, %v", tok, err)
		}
	}
	if _, err := l.Token(ctx, "qlcm.truong.a"); err != nil {
		t.Fatal(err)
	}
	if calls["sa.admin"] != 1 || calls["qlcm.truong.a"] != 1 {
		t.Fatalf("one login per user expected, got %v", calls)
	}
	now = now.Add(4*time.Minute + time.Second)
	if _, err := l.Token(ctx, "sa.admin"); err != nil || calls["sa.admin"] != 2 {
		t.Fatalf("a token older than MaxAge is replaced: %v %v", calls, err)
	}
	if _, err := l.Fresh(ctx, "sa.admin"); err != nil || calls["sa.admin"] != 3 {
		t.Fatalf("Fresh signs in again: %v %v", calls, err)
	}
	if _, err := l.Token(ctx, "sa.admin"); err != nil || calls["sa.admin"] != 3 {
		t.Fatalf("Fresh refreshes the cache: %v %v", calls, err)
	}
}
