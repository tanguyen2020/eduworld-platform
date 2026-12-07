package command

import (
	"context"
	"encoding/json"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/attempt"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
)

// defaultRapidGuessAttemptRatio is rapid_guess_attempt_flag_ratio (CONFIG_DEFAULTS, owner ACTIVITY_ENGINE §11.1): the
// share of the scored answers flagged rapid_guess from which a whole attempt is flagged.
const defaultRapidGuessAttemptRatio = 0.5

func (h Attempts) suspiciousSpeedSec() float64 {
	if h.SuspiciousSpeedSec <= 0 {
		return defaultSuspiciousSpeedSec
	}
	return h.SuspiciousSpeedSec
}

func (h Attempts) rapidGuessAttemptRatio() float64 {
	if h.RapidGuessAttemptRatio <= 0 || h.RapidGuessAttemptRatio > 1 {
		return defaultRapidGuessAttemptRatio
	}
	return h.RapidGuessAttemptRatio
}

// suspiciousSpeed is suspicious_speed_flag (ACTIVITY_ENGINE §11, F030 T049, F042-AC-25): every item of an attempt of at
// least suspiciousSpeedMinItems items correct in less than perItemSec seconds per item on average. durationMS is the
// server-measured duration of the attempt (server submit − server start − pauses measured by the server, R5: no client
// time). It returns the threshold of the attempt in ms for the evidence.
func suspiciousSpeed(items, correct int, durationMS *int64, perItemSec float64) (bool, int64) {
	if items < suspiciousSpeedMinItems || correct != items || durationMS == nil || perItemSec <= 0 {
		return false, 0
	}
	limit := perItemSec * 1000 * float64(items)
	return float64(*durationMS) < limit, int64(limit)
}

// rapidGuessFlagged is activity.graded.rapid_guess_flagged (ACTIVITY_ENGINE §11.1): the attempt is suspicious_speed, or
// at least ratio of its scored answers are flagged rapid_guess. Consumers drop a flagged attempt from effort_points
// (F106), community goals (F077) and first-try XP (F074); the score of the attempt never changes.
func rapidGuessFlagged(scored, rapid int, suspicious bool, ratio float64) bool {
	if suspicious {
		return true
	}
	return scored > 0 && float64(rapid) >= ratio*float64(scored)
}

// speedFlag evaluates suspicious_speed_flag on a graded attempt (F030 T049): a flagged attempt gets one integrity
// signal suspicious_speed for ANTI_CHEAT (never a penalty, the score stays) and counts
// eduworld_attempt_suspicious_speed_total once the transaction committed. The exam engine records the signal of its own
// attempts (Exams.speedSignal), so an exam attempt only counts the metric.
func (h Attempts) speedFlag(ctx context.Context, a attempt.Attempt, correct int) (bool, error) {
	flagged, limit := suspiciousSpeed(len(a.Items), correct, a.DurationMS, h.suspiciousSpeedSec())
	if !flagged {
		return false, nil
	}
	if h.Metrics != nil {
		count := func(context.Context) { h.Metrics.SuspiciousSpeed(a.ActivityType, string(a.Mode)) }
		if err := entx.AfterCommit(ctx, count); err != nil {
			count(ctx) // no entx transaction in ctx (unit tests with a test UoW): count now
		}
	}
	if a.ContextType == examContextType || h.Progress == nil {
		return true, nil
	}
	ev, err := json.Marshal(map[string]any{"duration_ms": *a.DurationMS, "item_count": len(a.Items), "threshold_ms": limit})
	if err != nil {
		return false, err
	}
	return true, h.Progress.InsertIntegritySignal(ctx, write.IntegritySignal{ID: ids.New(), TenantID: a.TenantID, SchoolID: a.SchoolID,
		StudentID: a.StudentID, AttemptID: a.ID, SignalType: write.SignalSuspiciousSpeed, Score: float64(*a.DurationMS), Evidence: ev,
		CreatedAt: h.now()})
}
