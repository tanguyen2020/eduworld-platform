//go:build integration

package integration

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/observability"
)

// F030 T049 (ACTIVITY_ENGINE §11, ANTI_CHEAT §10) and F031 T061 (ACTIVITY_ENGINE §11.1): an attempt of 10 questions all
// correct in 11 s on the server clock (< 1.5 s per question) gets one integrity signal suspicious_speed on the attempt,
// eduworld_attempt_suspicious_speed_total +1 and activity.graded.rapid_guess_flagged = true (schema-valid payload); the
// score stays 10/10 (never a penalty). The same activity answered at a reading pace (5 s per question) gets no signal,
// no metric and rapid_guess_flagged = false.
func TestAttemptSuspiciousSpeed(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	s := c.attemptSetup(ctx, t, nil)
	qvs := make([]string, 10)
	for i := range qvs {
		qvs[i] = c.published(ctx, t, qlcmA, s.qc, nil)
	}
	act := c.createActivity(t, qlcmA, activityBody(s.qc, "quiz", quizConfig(qvs...)))
	c.publishActivity(ctx, t, act, 1)
	right, _ := correctOption()
	quiz := map[string]string{"activity_type": "quiz", "mode": "practice"}

	run := func(sub string, pace time.Duration) (string, resp) {
		t.Helper()
		id := must(t, c.start(t, sub, act, nil, nil), http.StatusCreated, "start "+sub).str("attempt_id")
		for pos := 1; pos <= len(qvs); pos++ {
			if r := must(t, c.answerAfter(t, pace, sub, id, pos, right), http.StatusOK, "answer"); r.str("is_correct") != "true" {
				t.Fatalf("answer %d: %s", pos, r.raw)
			}
		}
		c.clk.Advance(pace)
		return id, must(t, c.submit(t, sub, id), http.StatusOK, "submit "+sub)
	}
	signals := func(id string) int {
		// tenancyguard:ok TEST assertion under learning_platform (append-only table, one attempt)
		return count(ctx, t, c.platform, `SELECT count(*) FROM assessment.integrity_signals WHERE attempt_id = $1 AND signal_type = 'suspicious_speed'
			AND (evidence->>'threshold_ms')::int = 15000 AND (evidence->>'item_count')::int = 10 AND (evidence->>'duration_ms')::int < 15000`, id)
	}

	before := metricSum(t, observability.AttemptSuspiciousSpeed(), quiz)
	fast, sub := run(hsAn, 1100*time.Millisecond)
	if sub.str("evaluation", "score") != "10" || sub.str("evaluation", "max_score") != "10" {
		t.Fatalf("the flag never changes the score: %s", sub.raw)
	}
	if n := signals(fast); n != 1 {
		t.Fatalf("suspicious_speed signals of the fast attempt: %d", n)
	}
	if d := metricSum(t, observability.AttemptSuspiciousSpeed(), quiz) - before; d != 1 {
		t.Fatalf("eduworld_attempt_suspicious_speed_total delta %v", d)
	}
	if g := c.outboxPayloads(ctx, t, "activity.graded", "attempt_id", fast); len(g) != 1 || g[0]["rapid_guess_flagged"] != true {
		t.Fatalf("activity.graded of the fast attempt: %v", g)
	}

	slow, sub := run(hsBinh, 5*time.Second)
	if sub.str("evaluation", "score") != "10" {
		t.Fatalf("slow score: %s", sub.raw)
	}
	if n := signals(slow); n != 0 {
		t.Fatalf("suspicious_speed signals of the slow attempt: %d", n)
	}
	if d := metricSum(t, observability.AttemptSuspiciousSpeed(), quiz) - before; d != 1 {
		t.Fatalf("the slow attempt moved the metric: delta %v", d)
	}
	if g := c.outboxPayloads(ctx, t, "activity.graded", "attempt_id", slow); len(g) != 1 || g[0]["rapid_guess_flagged"] != false {
		t.Fatalf("activity.graded of the slow attempt: %v", g)
	}
}
