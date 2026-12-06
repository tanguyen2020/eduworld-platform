package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/buildinfo"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/health"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/module"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// F010 T046: `worker --job=<name> --once` runs one declared job once (short or full name) with the module in ctx,
// never starts the schedule, and refuses a missing --once or an unknown job.
func TestRunJobOnce(t *testing.T) {
	runs, mod := 0, ""
	var fail error
	compose := func() (*module.Registry, func(), error) {
		reg := module.NewRegistry("worker", jobOnceProfile, health.NewRegistry(buildinfo.Get("worker", jobOnceProfile)), func(string) string { return "" })
		reg.Job("identity", "org-membership-reconcile", time.Hour, func(ctx context.Context) (int, error) {
			runs++
			mod = tenancy.ModuleFrom(ctx)
			return 3, fail
		})
		reg.Job("identity", "audit-retention", time.Hour, func(context.Context) (int, error) { return 0, nil })
		reg.Job("learning", "audit-retention", time.Hour, func(context.Context) (int, error) { return 0, nil })
		return reg, nil, nil
	}
	d := jobOnceDeps{Compose: compose}
	ctx := context.Background()
	var out, errb bytes.Buffer
	if code := runJobOnce(ctx, "org-membership-reconcile", false, d, &out, &errb); code != jobOnceExitBadArgs || runs != 0 {
		t.Fatalf("without --once: exit %d runs %d", code, runs)
	}
	if code := runJobOnce(ctx, "", true, d, &out, &errb); code != jobOnceExitBadArgs {
		t.Fatalf("empty job: exit %d", code)
	}
	if code := runJobOnce(ctx, "nope", true, d, &out, &errb); code != jobOnceExitBadArgs || !strings.Contains(errb.String(), "identity.org-membership-reconcile") {
		t.Fatalf("unknown job: exit %d (%s)", code, errb.String())
	}
	if code := runJobOnce(ctx, "audit-retention", true, d, &out, &errb); code != jobOnceExitBadArgs {
		t.Fatalf("ambiguous short name: exit %d", code)
	}
	if code := runJobOnce(ctx, "learning.audit-retention", true, d, &out, &errb); code != jobOnceExitOK {
		t.Fatalf("full name: exit %d (%s)", code, errb.String())
	}
	out.Reset()
	if code := runJobOnce(ctx, "org-membership-reconcile", true, d, &out, &errb); code != jobOnceExitOK || runs != 1 || mod != "identity" ||
		!strings.Contains(out.String(), "count=3") {
		t.Fatalf("run: exit %d runs %d module %q out %q", code, runs, mod, out.String())
	}
	fail = errors.New("keycloak down")
	if code := runJobOnce(ctx, "identity.org-membership-reconcile", true, d, &out, &errb); code != jobOnceExitFailed {
		t.Fatalf("failed job: exit %d", code)
	}
	d.Compose = func() (*module.Registry, func(), error) { return nil, nil, errors.New("database down") }
	if code := runJobOnce(ctx, "org-membership-reconcile", true, d, &out, &errb); code != jobOnceExitBadArgs {
		t.Fatalf("compose failure: exit %d", code)
	}
}
