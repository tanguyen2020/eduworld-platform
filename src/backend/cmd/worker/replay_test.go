package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// F003-AC-40: `worker replay` refuses bad arguments before composing anything (exit 1) and maps composition failures.
func TestReplayArguments(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	composed := 0
	d := replayDeps{Now: func() time.Time { return now }, Compose: func(string, string) (replayTarget, func(), error) {
		composed++
		return replayTarget{}, nil, errors.New("database down")
	}}
	bad := [][]string{
		{},
		{"--module=billing", "--consumer=billing.x", "--from=2026-11-28T00:00:00Z"},
		{"--module=identity", "--consumer=learning.audit_sink", "--from=2026-11-28T00:00:00Z"},
		{"--module=identity", "--consumer=identity.audit_sink"},
		{"--module=identity", "--consumer=identity.audit_sink", "--from=yesterday"},
		{"--module=identity", "--consumer=identity.audit_sink", "--from=2026-11-29T13:00:00Z"},
		{"--module=identity", "--consumer=identity.audit_sink", "--from=2026-10-01T00:00:00Z"}, // older than outbox_retention
		{"--module=identity", "--consumer=identity.audit_sink", "--from=2026-11-28T00:00:00Z", "--event-type=Audit Recorded"},
		{"--module=identity", "--consumer=identity.audit_sink", "--from=2026-11-28T00:00:00Z", "--error=" + strings.Repeat("x", 1001)},
		{"--module=identity", "--consumer=identity.audit_sink", "--from=2026-11-28T00:00:00Z", "--batch=0"},
		{"--module=identity", "--consumer=identity.audit_sink", "--from=2026-11-28T00:00:00Z", "--unknown"},
	}
	for _, args := range bad {
		var out, errb bytes.Buffer
		if code := runReplay(context.Background(), args, d, &out, &errb); code != replayExitBadArgs {
			t.Errorf("%v: exit %d, want %d (%s)", args, code, replayExitBadArgs, errb.String())
		}
	}
	if composed != 0 {
		t.Fatalf("modules composed %d times for bad arguments", composed)
	}
	var out, errb bytes.Buffer
	ok := []string{"--module=identity", "--consumer=identity.audit_sink", "--from=2026-11-20T00:00:00Z", "--event-type=audit.recorded",
		"--error=permission denied"}
	if code := runReplay(context.Background(), ok, d, &out, &errb); code != replayExitIncomplete || composed != 1 {
		t.Fatalf("composition failure: exit %d (composed %d)", code, composed)
	}
	d.Compose = func(string, string) (replayTarget, func(), error) {
		return replayTarget{}, nil, errUnknownConsumer
	}
	if code := runReplay(context.Background(), ok, d, &out, &errb); code != replayExitBadArgs {
		t.Fatalf("undeclared consumer: exit %d", code)
	}
}

// The filter keeps the window, the event types and the error text; --to defaults to now.
func TestReplayFilter(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	f, err := replayFilter("identity", "identity.audit_sink", "2026-11-20T00:00:00+07:00", "", "audit.recorded, user.created", "permission denied", now)
	if err != nil {
		t.Fatal(err)
	}
	if f.Consumer != "identity.audit_sink" || !f.From.Equal(time.Date(2026, 11, 19, 17, 0, 0, 0, time.UTC)) || !f.To.Equal(now) ||
		len(f.EventTypes) != 2 || f.EventTypes[1] != "user.created" || f.ErrorContains != "permission denied" {
		t.Fatalf("filter = %+v", f)
	}
}
