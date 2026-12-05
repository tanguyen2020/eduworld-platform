//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"
)

// sendAsync sends a request as user sub from another goroutine (no *testing.T inside): the answer, or status 0 with
// the transport error in raw.
func (c *curEnv) sendAsync(method, path, sub string, h hdr, body any) <-chan resp {
	out := make(chan resp, 1)
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	token, tenant := c.tokens[sub], c.users[sub].TenantID
	go func() {
		req, err := http.NewRequest(method, c.srv.URL+"/api/v1"+path, bytes.NewReader(b))
		if err != nil {
			out <- resp{raw: err.Error()}
			return
		}
		req.Header.Set("Authorization", "Bearer "+token)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if tenant != nil {
			req.Header.Set("X-Tenant-Id", tenant.String())
		}
		for k, v := range h {
			req.Header.Set(k, v)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			out <- resp{raw: err.Error()}
			return
		}
		defer func() { _ = res.Body.Close() }()
		raw, _ := io.ReadAll(res.Body)
		r := resp{status: res.StatusCode, header: res.Header, raw: string(raw)}
		_ = json.Unmarshal(raw, &r.body)
		out <- r
	}()
	return out
}

// waitLockWaiters waits until n statements wait on a lock (pg_locks is visible to every role; the container serves this
// test only, and a row lock wait is a transactionid lock without database).
func (c *curEnv) waitLockWaiters(ctx context.Context, t *testing.T, n int) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		var got int
		if err := c.platform.QueryRowContext(ctx, `SELECT count(*) FROM pg_locks WHERE NOT granted`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got >= n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("waited 20 s for %d lock waiters, got %d", n, got)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// raceAttempt starts a video lesson attempt of hsAn, watches 10 s and answers its required cue: ready to submit.
func (c *curEnv) raceAttempt(t *testing.T, activityID string) string {
	t.Helper()
	id := must(t, c.start(t, hsAn, activityID, nil, nil), http.StatusCreated, "start").str("attempt_id")
	c.clk.Advance(10 * time.Second)
	must(t, c.heartbeat(t, hsAn, id, 1, 10000, [][2]int64{{0, 10000}}), http.StatusOK, "heartbeat 1")
	right, _ := correctOption()
	must(t, c.do(t, http.MethodPost, "/learning/activity-attempts/"+id+"/responses", hsAn, idem(),
		map[string]any{"kind": "cue_answer", "cue_id": "q1", "response": map[string]string{"option_id": right}}), http.StatusOK, "cue")
	c.clk.Advance(5 * time.Second)
	return id
}

// Live Godot run (trace c9708d672d87c4bc874fe2eaed4ad201): the final heartbeat and :submit of a student race on the row
// version of the attempt. Reproduced on PostgreSQL with a row lock held by a third transaction, so both requests are
// in flight at once and their order is fixed:
//
//   - live trace: the heartbeat saves the attempt (new row version) and waits on the progress row; the submit loads the
//     old row version meanwhile; the heartbeat commits, the submit's conditional UPDATE matches no row. The attempt is
//     still in_progress, so the submit must reload and grade it (was 409 ATTEMPT_ALREADY_SUBMITTED);
//   - both queue on the attempt row, heartbeat first: the submit must neither deadlock (it locked the progress row before
//     the attempt row: was 500 after deadlock_timeout) nor answer ATTEMPT_ALREADY_SUBMITTED;
//   - both queue on the attempt row, submit first: the heartbeat reloads the graded attempt and is accepted as watching
//     again (was 412 VERSION_MISMATCH).
//
// Every time the attempt is graded exactly once (one evaluation, one activity.submitted).
func TestAttemptWriteRaceHeartbeatSubmit(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	s := c.videoSetup(ctx, t, nil)

	const lockAttempt = `SELECT 1 FROM assessment.attempts WHERE attempt_id = $1 FOR UPDATE`
	const lockProgress = `SELECT 1 FROM assessment.video_progress WHERE attempt_id = $1 FOR UPDATE`
	race := func(t *testing.T, lock string, heartbeatFirst bool) (hb, sub resp, id string) {
		t.Helper()
		id = c.raceAttempt(t, s.activityID)
		hold, err := c.platform.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = hold.Rollback() }()
		// tenancyguard:ok TEST lock under learning_platform on the attempt of this test only
		if _, err := hold.ExecContext(ctx, lock, id); err != nil {
			t.Fatal(err)
		}
		heartbeat := func() <-chan resp {
			return c.sendAsync(http.MethodPost, "/learning/activity-attempts/"+id+"/progress", hsAn, nil,
				map[string]any{"client_seq": 2, "position_ms": 15000, "watched_ranges": []any{map[string]int64{"start_ms": 0, "end_ms": 15000}},
					"playback_rate": 1})
		}
		submit := func() <-chan resp {
			return c.sendAsync(http.MethodPost, "/learning/activity-attempts/"+id+":submit", hsAn, idem(), nil)
		}
		var hbc, subc <-chan resp
		if heartbeatFirst {
			hbc = heartbeat()
			c.waitLockWaiters(ctx, t, 1)
			subc = submit()
		} else {
			subc = submit()
			c.waitLockWaiters(ctx, t, 1)
			hbc = heartbeat()
		}
		c.waitLockWaiters(ctx, t, 2)
		if err := hold.Commit(); err != nil {
			t.Fatal(err)
		}
		return <-hbc, <-subc, id
	}
	check := func(t *testing.T, hb, sub resp, id string) {
		t.Helper()
		if hb.status != http.StatusOK {
			t.Fatalf("heartbeat: %d %s", hb.status, hb.raw)
		}
		if sub.status != http.StatusOK || sub.str("status") != "graded" {
			t.Fatalf("submit of an in_progress attempt: %d %s", sub.status, sub.raw)
		}
		if n := count(ctx, t, c.platform, `SELECT count(*) FROM assessment.attempts WHERE attempt_id = $1 AND status = 'graded'`, id); n != 1 {
			t.Fatalf("attempt not graded: %d", n)
		}
		if n := count(ctx, t, c.platform, `SELECT count(*) FROM assessment.evaluations WHERE attempt_id = $1`, id); n != 1 {
			t.Fatalf("evaluations: %d", n)
		}
		if n := count(ctx, t, c.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'activity.submitted'
			AND envelope->'payload'->>'attempt_id' = $1`, id); n != 1 {
			t.Fatalf("outbox activity.submitted: %d", n)
		}
	}

	t.Run("live trace heartbeat commits between load and save of submit", func(t *testing.T) {
		hb, sub, id := race(t, lockProgress, true)
		check(t, hb, sub, id)
	})
	t.Run("attempt row heartbeat first", func(t *testing.T) {
		hb, sub, id := race(t, lockAttempt, true)
		check(t, hb, sub, id)
	})
	t.Run("attempt row submit first", func(t *testing.T) {
		hb, sub, id := race(t, lockAttempt, false)
		check(t, hb, sub, id)
	})
}
