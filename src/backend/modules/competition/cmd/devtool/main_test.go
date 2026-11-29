package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

// Outside EW_ENV=local nothing runs: no argument check, no connection.
func TestRunRefusesOutsideLocal(t *testing.T) {
	for _, e := range []string{"", "dev", "staging", "production"} {
		err := run(context.Background(), []string{"world-areas"}, env(map[string]string{"EW_ENV": e, "EW_DB_COMPETITION_DSN": "postgres://x"}), &bytes.Buffer{})
		if !errors.Is(err, ErrNotLocal) {
			t.Fatalf("EW_ENV=%q: %v", e, err)
		}
	}
}

func TestRunNeedsCommandAndDSN(t *testing.T) {
	local := map[string]string{"EW_ENV": "local"}
	for _, argv := range [][]string{nil, {"open-channel"}, {"world-areas", "extra"}} {
		if err := run(context.Background(), argv, env(local), &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), usage) {
			t.Fatalf("%v: %v", argv, err)
		}
	}
	if err := run(context.Background(), []string{"world-areas"}, env(local), &bytes.Buffer{}); err == nil ||
		!strings.Contains(err.Error(), "EW_DB_COMPETITION_DSN") {
		t.Fatalf("no DSN: %v", err)
	}
}
