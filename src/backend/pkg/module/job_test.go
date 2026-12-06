package module_test

import (
	"context"
	"errors"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/audit"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/module"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// F003 T077 (OQ F010-3): a job tick that bypasses with platform_job but handles no row writes no cross_tenant.accessed;
// a tick that handles rows writes exactly one, with the row count; a failed audit fails the tick.
func TestRunJobOnceAuditsPlatformJobOnlyWithRows(t *testing.T) {
	var events []audit.Event
	fail := false
	tenancy.Configure(tenancy.Hooks{Recorder: audit.RecorderFunc(func(_ context.Context, e audit.Event) error {
		if fail {
			return errors.New("outbox down")
		}
		events = append(events, e)
		return nil
	})})
	t.Cleanup(func() { tenancy.Configure(tenancy.Hooks{}) })
	job := func(rows int) module.JobFunc {
		return func(ctx context.Context) (int, error) {
			for range 3 { // several bypasses in one run
				if _, err := tenancy.Bypass(ctx, tenancy.ReasonPlatformJob); err != nil {
					return 0, err
				}
			}
			return rows, nil
		}
	}
	ctx := tenancy.WithModule(context.Background(), "learning")
	if n, err := module.RunJobOnce(ctx, "learning", "empty", job(0)); err != nil || n != 0 {
		t.Fatalf("empty run: %d, %v", n, err)
	}
	if len(events) != 0 {
		t.Fatalf("empty run audited: %+v", events)
	}
	if _, err := module.RunJobOnce(ctx, "learning", "busy", job(4)); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Metadata["rows"] != 4 || events[0].Reason != string(tenancy.ReasonPlatformJob) {
		t.Fatalf("events = %+v", events)
	}
	fail = true
	if _, err := module.RunJobOnce(ctx, "learning", "busy", job(1)); err == nil {
		t.Fatal("a run whose audit failed must fail")
	}
}
