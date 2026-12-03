package observability

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/port"
)

// Metrics of the match integrity review and the void of match results (F142, MONITORING §3): labels are the match mode
// only — never a tenant, school, student or match (R14, cardinality).
var (
	igOnce = sync.Once{}

	igOpen = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "eduworld_integrity_reviews_open",
		Help: "Open integrity reviews (open, void_requested) by mode, set from the database every minute."}, []string{"mode"})
	igDuration = prometheus.NewHistogram(prometheus.HistogramOpts{Name: "eduworld_rating_recompute_duration_seconds",
		Help: "Duration of the recompute of one rating chain after a void.", Buckets: []float64{.01, .05, .1, .25, .5, 1, 2.5, 5, 10}})
	igFailed = prometheus.NewCounter(prometheus.CounterOpts{Name: "eduworld_rating_recompute_failed_total",
		Help: "Failed attempts of the recompute of a rating chain (retried by rating-recompute-retry)."})
)

// MatchModes are the modes of the gauge (a mode without open reviews is set to 0).
var MatchModes = []string{"battle_1v1", "team_battle", "coop_challenge", "timed_quiz", "tournament"}

// RegisterIntegrity registers the F142 metrics once.
func RegisterIntegrity(reg prometheus.Registerer) {
	igOnce.Do(func() {
		if reg == nil {
			return
		}
		for _, c := range []prometheus.Collector{btVoided, igOpen, igDuration, igFailed} {
			_ = reg.Register(c)
		}
	})
}

// Integrity implements port.IntegrityMetrics.
type Integrity struct{}

var _ port.IntegrityMetrics = Integrity{}

// MatchVoided implements port.IntegrityMetrics: eduworld_matches_voided_total is the counter of the battle metrics
// (one series per mode from RegisterBattle), incremented after the commit of an approval only.
func (Integrity) MatchVoided(mode string) { btVoided.WithLabelValues(mode).Inc() }

// ReviewsOpen implements port.IntegrityMetrics.
func (Integrity) ReviewsOpen(byMode map[string]int) {
	for _, m := range MatchModes {
		igOpen.WithLabelValues(m).Set(float64(byMode[m]))
	}
	for m, n := range byMode {
		igOpen.WithLabelValues(m).Set(float64(n))
	}
}

// RecomputeDuration implements port.IntegrityMetrics.
func (Integrity) RecomputeDuration(d time.Duration) { igDuration.Observe(d.Seconds()) }

// RecomputeFailed implements port.IntegrityMetrics.
func (Integrity) RecomputeFailed() { igFailed.Inc() }
