package keycloak

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
)

// historyKC is a TEST DOUBLE (R17) of the Keycloak 26 reset-password endpoint with the realm policy passwordHistory(3):
// the new value must differ from the current password and the previous ones (400 invalidPasswordHistoryMessage). It
// reproduces the two failures seen live on resetStudentPassword (bot lb.chat2.039): a credential update that is stored
// but answered 500 "Batch update returned unexpected row count" (applyThen500), or answered after the client timeout
// (applyThenSleep); and two updates of the same user in flight at once (the row-count error, counted in overlaps).
type historyKC struct {
	mu             sync.Mutex
	history        map[string][]string // user → current password first
	inflight       map[string]int
	overlaps       atomic.Int32
	puts           atomic.Int32
	applyThen500   atomic.Int32
	applyThenSleep time.Duration
	hold           time.Duration // time spent "hashing" each request (overlap window)
}

func newHistoryKC() *historyKC {
	return &historyKC{history: map[string][]string{}, inflight: map[string]int{}}
}

func (f *historyKC) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/realms/eduworld/protocol/openid-connect/token" {
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "expires_in": 300})
		return
	}
	p := strings.TrimPrefix(r.URL.Path, "/admin/realms/eduworld/users/")
	user, ok := strings.CutSuffix(p, "/reset-password")
	if r.Method != http.MethodPut || !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	f.puts.Add(1)
	var body struct {
		Value string `json:"value"`
	}
	b, _ := io.ReadAll(r.Body)
	_ = json.Unmarshal(b, &body)
	f.mu.Lock()
	f.inflight[user]++
	if f.inflight[user] > 1 {
		f.overlaps.Add(1)
	}
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		f.inflight[user]--
		f.mu.Unlock()
	}()
	time.Sleep(f.hold)
	f.mu.Lock()
	for _, old := range f.history[user] {
		if old == body.Value {
			f.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalidPasswordHistoryMessage","error_description":"Invalid password: must not be equal to any of last 3 passwords."}`))
			return
		}
	}
	f.history[user] = append([]string{body.Value}, f.history[user]...)
	if len(f.history[user]) > 3 {
		f.history[user] = f.history[user][:3]
	}
	f.mu.Unlock()
	if f.applyThen500.Load() > 0 {
		f.applyThen500.Add(-1)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"errorMessage":"Batch update returned unexpected row count from update [0]"}`))
		return
	}
	f.mu.Lock()
	d := f.applyThenSleep
	f.applyThenSleep = 0
	f.mu.Unlock()
	time.Sleep(d)
	w.WriteHeader(http.StatusNoContent)
}

func (f *historyKC) current(user string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.history[user]) == 0 {
		return ""
	}
	return f.history[user][0]
}

func newHistoryAdmin(t *testing.T, f *historyKC, timeout time.Duration) *Admin {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	a, err := New(Config{BaseURL: srv.URL + "/admin/realms/eduworld", ClientID: "svc-identity", ClientSecret: "s3cret",
		Timeout: timeout, MaxRetries: 2, FailureRatio: 0.99}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// F016-AC-25 (adapter, resetStudentPassword 503 of bot lb.chat2.039): Keycloak stored the new password but answered 500
// "Batch update returned unexpected row count"; the idempotent retry of the same value is then refused with 400
// invalidPasswordHistoryMessage. That refusal proves the earlier attempt set exactly this value: SetPassword succeeds.
func TestSetPasswordRetryAfterStoredAttempt(t *testing.T) {
	f := newHistoryKC()
	a := newHistoryAdmin(t, f, time.Second)
	ctx := context.Background()
	f.applyThen500.Store(1)
	if err := a.SetPassword(ctx, "kc-bot", "Pw-random-111", false); err != nil {
		t.Fatalf("retry after a stored attempt: %v", err)
	}
	if f.current("kc-bot") != "Pw-random-111" || f.puts.Load() != 2 {
		t.Fatalf("current %q after %d PUTs", f.current("kc-bot"), f.puts.Load())
	}
	// Same with the portal ResetPassword ([]byte payload) and an answer lost to the client timeout.
	f.mu.Lock()
	f.applyThenSleep = 400 * time.Millisecond
	f.mu.Unlock()
	b := newHistoryAdmin(t, f, 150*time.Millisecond)
	if err := b.ResetPassword(ctx, "kc-staff", []byte("Pw-chosen-222")); err != nil {
		t.Fatalf("retry after a timed-out attempt: %v", err)
	}
	if f.current("kc-staff") != "Pw-chosen-222" {
		t.Fatalf("current %q", f.current("kc-staff"))
	}
}

// A history refusal on the first attempt (no earlier attempt of this call) is the realm password policy, never a
// transient error (no 503): port.ErrKCPasswordPolicy, not retried, without the password in the error.
func TestSetPasswordHistoryPolicy(t *testing.T) {
	f := newHistoryKC()
	a := newHistoryAdmin(t, f, time.Second)
	ctx := context.Background()
	if err := a.SetPassword(ctx, "kc-bot", "Pw-reused-333", false); err != nil {
		t.Fatal(err)
	}
	f.puts.Store(0)
	err := a.SetPassword(ctx, "kc-bot", "Pw-reused-333", false)
	if !errors.Is(err, port.ErrKCPasswordPolicy) || f.puts.Load() != 1 {
		t.Fatalf("history on the first attempt: %v after %d PUTs", err, f.puts.Load())
	}
	if strings.Contains(err.Error(), "Pw-reused") {
		t.Fatal("the error carries the password")
	}
	if err := a.ResetPassword(ctx, "kc-bot", []byte("Pw-reused-333")); !errors.Is(err, port.ErrKCPasswordPolicy) {
		t.Fatalf("portal history: %v", err)
	}
}

// Concurrent resets of one Keycloak user are serialised by the adapter (the row-count error of Keycloak comes from two
// credential updates of the same user in flight); different users still run in parallel.
func TestSetPasswordSerialisedPerUser(t *testing.T) {
	f := newHistoryKC()
	f.hold = 30 * time.Millisecond
	a := newHistoryAdmin(t, f, time.Second)
	ctx := context.Background()
	var wg sync.WaitGroup
	errs := make(chan error, 12)
	for i := range 12 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			user := "kc-same"
			if i%3 == 0 {
				user = "kc-other-" + string(rune('a'+i))
			}
			errs <- a.SetPassword(ctx, user, "Pw-c-"+string(rune('a'+i)), false)
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if n := f.overlaps.Load(); n != 0 {
		t.Fatalf("%d concurrent credential updates of one user reached Keycloak", n)
	}
}
