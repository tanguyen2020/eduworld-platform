package observability

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"

	pkgobs "github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
)

// F080, MONITORING §3/§5 (RollupLagHigh, LateEventsHigh): module game writes eduworld_rollup_lag_seconds{module="game"}
// and eduworld_rollup_late_events_total{module="game", bucket} on the families shared with learning, so the series are
// gathered whichever module of the binary registers first.
func TestAnalyticsRollupMetrics(t *testing.T) {
	reg := prometheus.NewRegistry()
	pkgobs.RegisterRollups(reg) // learning registered first in the same binary
	RegisterAnalytics(reg)
	m := AnalyticsMetrics{}
	m.RollupLag("game_daily", 95)
	if got := testutil.ToFloat64(pkgobs.RollupLagGauge().WithLabelValues("game", "game_daily")); got != 95 {
		t.Fatalf("rollup lag = %v", got)
	}
	before := testutil.ToFloat64(pkgobs.RollupLateEvents().WithLabelValues("game", ">48h"))
	m.LateEvent(">48h")
	if got := testutil.ToFloat64(pkgobs.RollupLateEvents().WithLabelValues("game", ">48h")) - before; got != 1 {
		t.Fatalf("late events >48h = %v", got)
	}
	if n, err := testutil.GatherAndCount(reg, "eduworld_rollup_lag_seconds", "eduworld_rollup_late_events_total"); err != nil || n < 2 {
		t.Fatalf("gathered %d series: %v", n, err)
	}
}
