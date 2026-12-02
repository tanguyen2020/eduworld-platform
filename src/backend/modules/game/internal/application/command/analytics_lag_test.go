package command

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/domain/analytics"
)

// dayStateFake is a TEST DOUBLE (R17) of the closing state part of port.AnalyticsStore (other methods are not used and
// panic through the nil embedded interface).
type dayStateFake struct {
	port.AnalyticsStore
	final   bool
	reclose int
}

func (f *dayStateFake) DayFinal(context.Context, uuid.UUID, time.Time) (bool, error) {
	return f.final, nil
}
func (f *dayStateFake) MarkReclose(context.Context, uuid.UUID, time.Time) error {
	f.reclose++
	return nil
}

// anaMetricsFake is a TEST DOUBLE (R17) of port.AnalyticsMetrics recording the late buckets and the rollup lags.
type anaMetricsFake struct {
	port.AnalyticsMetrics
	late []string
	lags map[string][]float64
}

func (m *anaMetricsFake) LateEvent(bucket string) { m.late = append(m.late, bucket) }
func (m *anaMetricsFake) RollupLag(rollup string, s float64) {
	if m.lags == nil {
		m.lags = map[string][]float64{}
	}
	m.lags[rollup] = append(m.lags[rollup], s)
}

// F080, MONITORING §3/§5 (RollupLagHigh, like learning F043 T039): an analytics event of a day still open reports the time
// from the event to its entry in the analytics pipeline (eduworld_rollup_lag_seconds{module="game",rollup="game_daily"},
// never negative); late events of a closed day only count in eduworld_rollup_late_events_total{bucket} (<=48h reclosed,
// >48h dropped) and never move the lag.
func TestAnalyticsRollupLag(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, 12, 10, 5, 0, 0, 0, time.UTC)
	m := &anaMetricsFake{}
	open := &dayStateFake{}
	cfg := analytics.DefaultConfig()
	cfg.LateWindow = 48 * time.Hour
	h := AnalyticsIngest{Store: open, Metrics: m, Config: cfg, Clock: func() time.Time { return at }}
	tenant := uuid.New()

	act, err := h.late(ctx, tenant, at.Add(-90*time.Second), at)
	if err != nil || act != analytics.Apply {
		t.Fatalf("open day: %v %v", act, err)
	}
	h.openDayLag(act, at.Add(-90*time.Second), at)
	// A clock behind the event never reports a negative lag.
	h.openDayLag(analytics.Apply, at.Add(time.Second), at)
	if got := m.lags[RollupGameDaily]; len(got) != 2 || got[0] != 90 || got[1] != 0 {
		t.Fatalf("open day lags: %v", m.lags)
	}

	closed := &dayStateFake{final: true}
	h.Store = closed
	act, err = h.late(ctx, tenant, at.Add(-30*time.Hour), at)
	if err != nil || act != analytics.ApplyReclose || closed.reclose != 1 {
		t.Fatalf("closed day within the window: %v %v reclose %d", act, err, closed.reclose)
	}
	h.openDayLag(act, at.Add(-30*time.Hour), at)
	act, err = h.late(ctx, tenant, at.Add(-50*time.Hour), at)
	if !errors.Is(err, errLate) || act != analytics.Drop {
		t.Fatalf("closed day beyond the window: %v %v", act, err)
	}
	h.openDayLag(act, at.Add(-50*time.Hour), at)
	if got := m.lags[RollupGameDaily]; len(got) != 2 {
		t.Fatalf("late events moved the lag: %v", m.lags)
	}
	if len(m.late) != 2 || m.late[0] != "<=48h" || m.late[1] != ">48h" {
		t.Fatalf("late buckets: %v", m.late)
	}
}
