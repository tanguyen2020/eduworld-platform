package command

import (
	"context"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
)

// progressFake is a TEST DOUBLE (R17) of write.ProgressStore and write.RollupStore: counts the writes, the day is closed
// when final is set.
type progressFake struct {
	final          bool
	daily, rollups int
	reclose        int
}

func (f *progressFake) AddDaily(context.Context, write.ProgressDelta) error { f.daily++; return nil }
func (f *progressFake) DayFinal(context.Context, time.Time) (bool, error)   { return f.final, nil }
func (f *progressFake) AddRollups(context.Context, write.ProgressDelta) error {
	f.rollups++
	return nil
}
func (f *progressFake) MarkReclose(context.Context, time.Time) error { f.reclose++; return nil }

// lagFake is a TEST DOUBLE (R17) of LateMetrics + RollupLagMetrics.
type lagFake struct {
	late []string
	lags []float64
}

func (m *lagFake) LateEvent(bucket string)            { m.late = append(m.late, bucket) }
func (m *lagFake) RollupLag(rollup string, s float64) { m.lags = append(m.lags, s) }

// F043 T039 (DASHBOARD_DATA §13): eduworld_rollup_lag_seconds is the time from the event to its entry in the rollup of a
// day still open (alert RollupLagHigh); late events of a closed day only count in eduworld_rollup_late_events_total.
func TestProgressRollupLag(t *testing.T) {
	at := time.Date(2026, 12, 10, 5, 0, 0, 0, time.UTC)
	m := &lagFake{}
	open := &progressFake{}
	h := Progress{Store: open, Rollups: open, LateWindow: 48 * time.Hour, Late: m, Clock: func() time.Time { return at }}
	if err := h.add(context.Background(), write.ProgressDelta{Day: at}, at.Add(-90*time.Second)); err != nil {
		t.Fatal(err)
	}
	if len(m.lags) != 1 || m.lags[0] != 90 || open.rollups != 1 {
		t.Fatalf("open day: lags %v rollups %d", m.lags, open.rollups)
	}
	// A clock behind the event never reports a negative lag.
	if err := h.add(context.Background(), write.ProgressDelta{Day: at}, at.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if len(m.lags) != 2 || m.lags[1] != 0 {
		t.Fatalf("future event: lags %v", m.lags)
	}
	closed := &progressFake{final: true}
	h.Store, h.Rollups = closed, closed
	for _, late := range []time.Duration{30 * time.Hour, 50 * time.Hour} {
		if err := h.add(context.Background(), write.ProgressDelta{Day: at.Add(-late)}, at.Add(-late)); err != nil {
			t.Fatal(err)
		}
	}
	if len(m.lags) != 2 || len(m.late) != 2 || closed.rollups != 1 || closed.reclose != 1 {
		t.Fatalf("closed day: lags %v late %v rollups %d reclose %d", m.lags, m.late, closed.rollups, closed.reclose)
	}
}
