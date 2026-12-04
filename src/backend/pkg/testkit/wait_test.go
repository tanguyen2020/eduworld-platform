//go:build integration

package testkit

import (
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/wait"
)

// Every inner strategy gets the startup timeout itself: ForAll(...).WithStartupTimeoutDefault only bounds the context,
// and a log strategy without its own timeout still gave up after testcontainers' 60 s default — Postgres runs failed
// with "matched 1 times, expected 2" on a loaded machine although the default said 2 minutes. No container needed.
func TestWaitAllTimeout(t *testing.T) {
	for _, s := range []wait.Strategy{postgresWait(), waitAll(time.Minute, wait.ForLog("ready"))} {
		ms, ok := s.(*wait.MultiStrategy)
		if !ok {
			t.Fatalf("%T is not a MultiStrategy", s)
		}
		for _, inner := range ms.Strategies {
			st, ok := inner.(wait.StrategyTimeout)
			if !ok || st.Timeout() == nil {
				t.Fatalf("%s has no timeout of its own", inner)
			}
			if *st.Timeout() < time.Minute {
				t.Fatalf("%s: timeout %s", inner, *st.Timeout())
			}
		}
	}
	ms := postgresWait().(*wait.MultiStrategy)
	if got := *ms.Strategies[0].(wait.StrategyTimeout).Timeout(); got != postgresStartup {
		t.Fatalf("postgres log wait %s, want %s", got, postgresStartup)
	}
}
