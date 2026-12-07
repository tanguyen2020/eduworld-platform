package command

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/activity"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/attempt"
)

// suspicious_speed_flag (CONFIG_DEFAULTS, ACTIVITY_ENGINE §11): every item correct on ≥ 10 items in less than 1.5 s per
// item on average, on the server-measured duration.
func TestSuspiciousSpeedRule(t *testing.T) {
	ms := func(v int64) *int64 { return &v }
	for _, c := range []struct {
		name           string
		items, correct int
		duration       *int64
		want           bool
	}{
		{"10 correct in 14.999 s", 10, 10, ms(14_999), true},
		{"10 correct in exactly 15 s", 10, 10, ms(15_000), false},
		{"20 correct in 20 s", 20, 20, ms(20_000), true},
		{"9 items only", 9, 9, ms(1_000), false},
		{"one wrong", 10, 9, ms(1_000), false},
		{"no duration", 10, 10, nil, false},
	} {
		got, limit := suspiciousSpeed(c.items, c.correct, c.duration, defaultSuspiciousSpeedSec)
		if got != c.want {
			t.Errorf("%s: flagged %v, want %v", c.name, got, c.want)
		}
		if got && limit != int64(c.items)*1500 {
			t.Errorf("%s: threshold %d ms", c.name, limit)
		}
	}
}

// activity.graded.rapid_guess_flagged (ACTIVITY_ENGINE §11.1): suspicious_speed, or at least half of the scored answers
// flagged rapid_guess; no scored answer and no suspicious speed = not flagged.
func TestRapidGuessFlaggedRule(t *testing.T) {
	for _, c := range []struct {
		scored, rapid int
		suspicious    bool
		want          bool
	}{
		{3, 1, false, false},
		{4, 2, false, true},
		{1, 1, false, true},
		{10, 4, false, false},
		{10, 0, true, true},
		{0, 0, false, false},
	} {
		if got := rapidGuessFlagged(c.scored, c.rapid, c.suspicious, defaultRapidGuessAttemptRatio); got != c.want {
			t.Errorf("scored %d rapid %d suspicious %v: %v, want %v", c.scored, c.rapid, c.suspicious, got, c.want)
		}
	}
}

// signalFake is a TEST DOUBLE (R17) of write.MediaProgressStore: only InsertIntegritySignal is implemented.
type signalFake struct {
	write.MediaProgressStore
	signals []write.IntegritySignal
}

func (f *signalFake) InsertIntegritySignal(_ context.Context, s write.IntegritySignal) error {
	f.signals = append(f.signals, s)
	return nil
}

// eventsFake is a TEST DOUBLE (R17) of write.EventPublisher keeping the published events.
type eventsFake struct{ events []write.Event }

func (f *eventsFake) Publish(_ context.Context, e write.Event) error {
	f.events = append(f.events, e)
	return nil
}

func (f *eventsFake) payload(t *testing.T, typ string) map[string]any {
	t.Helper()
	for _, e := range f.events {
		if e.Type == typ {
			return e.Payload.(map[string]any)
		}
	}
	t.Fatalf("no %s published", typ)
	return nil
}

// speedMetricsFake is a TEST DOUBLE (R17) of AttemptMetrics counting suspicious_speed only.
type speedMetricsFake struct{ suspicious []string }

func (*speedMetricsFake) Started(string, string)                   {}
func (*speedMetricsFake) Submitted(string, string)                 {}
func (*speedMetricsFake) Completed(string, string, string, string) {}
func (*speedMetricsFake) Expired(string)                           {}
func (*speedMetricsFake) TooFastRatio(string, float64)             {}
func (m *speedMetricsFake) SuspiciousSpeed(activityType, mode string) {
	m.suspicious = append(m.suspicious, activityType+"/"+mode)
}

func gradedAttempt(items int, durationMS int64, contextType string) attempt.Attempt {
	now := time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)
	score, maxScore, reason := float64(items), float64(items), attempt.ReasonManual
	submitted := now.Add(-time.Second)
	a := attempt.Attempt{ID: uuid.New(), TenantID: uuid.New(), SchoolID: uuid.New(), StudentID: uuid.New(), Mode: attempt.ModePractice,
		ContextType: contextType, ContextID: uuid.New(), ActivityType: "quiz", SourceVersionID: uuid.New(), Status: attempt.StatusGraded,
		StartedAt: submitted.Add(-time.Duration(durationMS) * time.Millisecond), SubmittedAt: &submitted, GradedAt: &now,
		DurationMS: &durationMS, Score: &score, MaxScore: &maxScore, SubmitReason: &reason}
	for i := 1; i <= items; i++ {
		a.Items = append(a.Items, attempt.Item{ID: uuid.New(), Position: i, QuestionVersionID: uuid.New(), QuestionType: "single_choice"})
	}
	return a
}

// F030 T049, F031 T061: a 100 % attempt faster than suspicious_speed_flag gets one integrity signal suspicious_speed on the
// attempt (never a penalty: the score of the events stays), the metric and activity.graded.rapid_guess_flagged = true;
// the exam engine records the signal of its own attempts (no duplicate); a slow attempt is flagged only when at least
// half of its scored answers are rapid guesses.
func TestGradedSuspiciousSpeedAndRapidGuessFlag(t *testing.T) {
	for _, c := range []struct {
		name          string
		items         int
		duration      int64
		context       string
		scored, rapid int
		signal, flag  bool
		metric        int
	}{
		{"fast 100 %", 10, 12_000, "practice", 10, 0, true, true, 1},
		{"fast exam attempt", 10, 12_000, examContextType, 10, 0, false, true, 1},
		{"slow, mostly guessed", 10, 60_000, "practice", 10, 6, false, true, 0},
		{"slow, few guesses", 10, 60_000, "practice", 10, 4, false, false, 0},
		{"fast but short", 5, 2_000, "practice", 5, 0, false, false, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			sig, ev, met := &signalFake{}, &eventsFake{}, &speedMetricsFake{}
			h := Attempts{Store: &answerCountsFake{scored: c.scored, rapid: c.rapid}, Learning: &raceLearning{}, Events: ev, Progress: sig,
				Metrics: met, Clock: func() time.Time { return time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC) }}
			a := gradedAttempt(c.items, c.duration, c.context)
			if err := h.graded(context.Background(), a, activity.Result{CorrectCount: c.items, Strategies: []string{"auto"}}, uuid.New(), nil); err != nil {
				t.Fatal(err)
			}
			if got := len(sig.signals) == 1; got != c.signal || len(sig.signals) > 1 {
				t.Fatalf("integrity signals %d, want signal %v", len(sig.signals), c.signal)
			}
			if c.signal {
				s := sig.signals[0]
				var e map[string]any
				_ = json.Unmarshal(s.Evidence, &e)
				if s.SignalType != write.SignalSuspiciousSpeed || s.AttemptID != a.ID || s.StudentID != a.StudentID || s.TenantID != a.TenantID ||
					e["threshold_ms"] != float64(15_000) || e["duration_ms"] != float64(c.duration) || e["item_count"] != float64(10) {
					t.Fatalf("signal %+v evidence %v", s, e)
				}
			}
			if len(met.suspicious) != c.metric || (c.metric == 1 && met.suspicious[0] != "quiz/practice") {
				t.Fatalf("eduworld_attempt_suspicious_speed_total: %v", met.suspicious)
			}
			graded := ev.payload(t, EventActivityGraded)
			if graded["rapid_guess_flagged"] != c.flag || graded["score"] != float64(c.items) {
				t.Fatalf("activity.graded rapid_guess_flagged %v score %v, want %v and the score unchanged", graded["rapid_guess_flagged"], graded["score"], c.flag)
			}
			if sub := ev.payload(t, EventActivitySubmitted); sub["rapid_guess_count"] != c.rapid {
				t.Fatalf("activity.submitted rapid_guess_count %v", sub["rapid_guess_count"])
			}
		})
	}
}
