package projection

import (
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// lag is the shared eduworld_projection_lag_seconds{module, projection} of every module (MONITORING, alert
// ProjectionLagHigh, F003 T079, OQ F014-6): one gauge per projection table, set to the delay of the last applied
// event. A gauge (not a histogram) because the alert and the dashboards read the series itself
// (max by (module, projection) (eduworld_projection_lag_seconds)).
var lag = prometheus.NewGaugeVec(prometheus.GaugeOpts{
	Name: "eduworld_projection_lag_seconds",
	Help: "Delay between a source event and its projection into ref.* of the receiving module, as of the last applied event.",
}, []string{"module", "projection"})

// RegisterLag adds eduworld_projection_lag_seconds to r; registering it again (several modules in one binary) is
// ignored.
func RegisterLag(r prometheus.Registerer) {
	if r != nil {
		_ = r.Register(lag)
	}
}

// LagGauge is eduworld_projection_lag_seconds{module, projection} (tests).
func LagGauge() *prometheus.GaugeVec { return lag }

// LagLabel is the projection label of the ref.* table: "ref_<table>" (table given with or without the schema).
func LagLabel(table string) string {
	return "ref_" + strings.TrimPrefix(strings.TrimPrefix(table, "ref."), "ref_")
}

// ObserveLag records the delay d of the last event applied by module to its projection ref.<table>.
func ObserveLag(module, table string, d time.Duration) {
	if module == "" || table == "" {
		return
	}
	lag.WithLabelValues(module, LagLabel(table)).Set(d.Seconds())
}
