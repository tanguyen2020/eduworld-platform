package observability

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/application/port"
)

// Metrics of chat-moderation-async (F121 T050, MONITORING §3): no tenant, user, channel or content label (R14).
var (
	asyncOnce     sync.Once
	asyncAnalyzed = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "eduworld_chat_async_analysis_total",
		Help: "Acked chat messages handled by chat-moderation-async by result (analyzed, skipped, retry, dead_letter)."}, []string{"result"})
	asyncSignals = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "eduworld_chat_async_signals_total",
		Help: "Risk signals of chat-moderation-async that opened a case (bullying_repeat, bullying_gang, grooming, self_harm)."},
		[]string{"signal"})
	asyncLag = prometheus.NewHistogram(prometheus.HistogramOpts{Name: "eduworld_chat_async_analysis_lag_seconds",
		Help:    "created_at of a chat message to the end of its asynchronous analysis.",
		Buckets: []float64{0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 300, 900}})
)

// RegisterAsync registers the chat-moderation-async metrics once.
func RegisterAsync(reg prometheus.Registerer) {
	asyncOnce.Do(func() {
		if reg == nil {
			return
		}
		for _, c := range []prometheus.Collector{asyncAnalyzed, asyncSignals, asyncLag} {
			_ = reg.Register(c)
		}
	})
}

// Async implements port.AsyncMetrics.
type Async struct{}

var _ port.AsyncMetrics = Async{}

// Analyzed counts one message by result.
func (Async) Analyzed(result string) { asyncAnalyzed.WithLabelValues(result).Inc() }

// Signal counts one signal that opened a case.
func (Async) Signal(signal string) { asyncSignals.WithLabelValues(signal).Inc() }

// Lag observes created_at → analysed (negative clock skew counts as 0).
func (Async) Lag(d time.Duration) { asyncLag.Observe(max(d, 0).Seconds()) }
