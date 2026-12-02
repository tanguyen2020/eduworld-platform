package observability

import (
	"errors"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
)

// Rollup metrics of DASHBOARD_DATA §13 and MONITORING §3 shared by the modules of a binary (learning F043, game F080): one
// collector per family with the label module, so a second module registering them loses no series (alerts RollupLagHigh,
// LateEventsHigh). Labels never carry ids or names (R14).
var (
	rollupLag = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "eduworld_rollup_lag_seconds",
		Help: "Time from an event to its entry in the rollup of a day still open, by module and rollup.",
	}, []string{"module", "rollup"})
	rollupLate = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "eduworld_rollup_late_events_total",
		Help: "Events that reached the rollups after their day was closed, by module (bucket <=48h reclosed, >48h dropped).",
	}, []string{"module", "bucket"})
)

// RegisterRollups registers the shared rollup families on r; an already registered collector is not an error.
func RegisterRollups(r prometheus.Registerer) {
	for _, c := range []prometheus.Collector{rollupLag, rollupLate} {
		if err := r.Register(c); err != nil {
			var are prometheus.AlreadyRegisteredError
			if !errors.As(err, &are) {
				slog.Error("observability: rollup metric not registered", "error", err)
			}
		}
	}
}

// RollupLag sets eduworld_rollup_lag_seconds{module, rollup} to the lag of the last event entering the rollup of a day still
// open (never negative).
func RollupLag(module, rollup string, seconds float64) {
	rollupLag.WithLabelValues(module, rollup).Set(max(seconds, 0))
}

// RollupLateEvent counts one late event in eduworld_rollup_late_events_total{module, bucket}.
func RollupLateEvent(module, bucket string) { rollupLate.WithLabelValues(module, bucket).Inc() }

// RollupLagGauge exposes eduworld_rollup_lag_seconds (tests).
func RollupLagGauge() *prometheus.GaugeVec { return rollupLag }

// RollupLateEvents exposes eduworld_rollup_late_events_total (tests).
func RollupLateEvents() *prometheus.CounterVec { return rollupLate }
