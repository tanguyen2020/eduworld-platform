package observability

import (
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

// F043 T039, DASHBOARD_DATA §13: eduworld_rollup_lag_seconds{module, rollup} is the gauge of alert RollupLagHigh
// (deploy/observability/prometheus/rules/dashboard.yaml); the last event sets it.
func TestRollupLagGauge(t *testing.T) {
	reg := prometheus.NewRegistry()
	RegisterDashboards(reg)
	DashboardCounter{}.RollupLag("progress_daily", 1200)
	DashboardCounter{}.RollupLag("progress_daily", 42)
	want := `
# HELP eduworld_rollup_lag_seconds Time from an event to its entry in the rollup of a day still open, by module and rollup.
# TYPE eduworld_rollup_lag_seconds gauge
eduworld_rollup_lag_seconds{module="learning",rollup="progress_daily"} 42
`
	if err := testutil.GatherAndCompare(reg, strings.NewReader(want), "eduworld_rollup_lag_seconds"); err != nil {
		t.Fatal(err)
	}
}
