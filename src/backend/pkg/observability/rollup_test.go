package observability

import (
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

// DASHBOARD_DATA §13, MONITORING §3: learning and game write eduworld_rollup_lag_seconds{module, rollup} and
// eduworld_rollup_late_events_total{module, bucket} in the same binary (one registry), so both families are one shared
// collector; a second registration (the other module) is not an error and loses no series (alerts RollupLagHigh,
// LateEventsHigh).
func TestRollupCollectorsShared(t *testing.T) {
	reg := prometheus.NewRegistry()
	RegisterRollups(reg)
	RegisterRollups(reg) // the second module of the binary
	RollupLag("learning", "progress_daily", 42)
	RollupLag("game", "game_daily", 1200)
	RollupLag("game", "game_daily", 7)
	before := testutil.ToFloat64(RollupLateEvents().WithLabelValues("game", ">48h"))
	RollupLateEvent("game", ">48h")
	if got := testutil.ToFloat64(RollupLateEvents().WithLabelValues("game", ">48h")) - before; got != 1 {
		t.Fatalf("late events game >48h: %v", got)
	}
	want := `
# HELP eduworld_rollup_lag_seconds Time from an event to its entry in the rollup of a day still open, by module and rollup.
# TYPE eduworld_rollup_lag_seconds gauge
eduworld_rollup_lag_seconds{module="game",rollup="game_daily"} 7
eduworld_rollup_lag_seconds{module="learning",rollup="progress_daily"} 42
`
	if err := testutil.GatherAndCompare(reg, strings.NewReader(want), "eduworld_rollup_lag_seconds"); err != nil {
		t.Fatal(err)
	}
	if n, err := testutil.GatherAndCount(reg, "eduworld_rollup_late_events_total"); err != nil || n == 0 {
		t.Fatalf("late events not gathered: %d %v", n, err)
	}
	// A negative lag (clock behind the event) is reported as 0.
	RollupLag("game", "game_daily", -3)
	if got := testutil.ToFloat64(RollupLagGauge().WithLabelValues("game", "game_daily")); got != 0 {
		t.Fatalf("negative lag: %v", got)
	}
}
