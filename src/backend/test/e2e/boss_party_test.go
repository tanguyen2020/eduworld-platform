//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/test/e2e/stack"
	"github.com/tanguyen2020/eduworld-platform/src/backend/tools/gameclient/wsclient"
)

// The two bosses of testdata/game: phase 1 needs 3 correct answers of the party and 1 of each member; phase 2 ends with the
// first member who passes (any) or when both did (all).
const (
	bossAny = "math.boss.e2e_any"
	bossAll = "math.boss.e2e_all"
)

// bossMessages are the server messages of an encounter.
var bossMessages = []string{"boss.encounter.updated", "boss.phase.started", "boss.phase.completed", "boss.question.assigned",
	"boss.answer.evaluated", "boss.encounter.ended", "party.session.ended", memberStatus, leaderMoved, snapshot}

// fighter is a member of an encounter on its current connection.
type fighter struct {
	*stack.Device
	conn *stack.Conn
	enc  string
	last time.Time // the last answer, or when the questions came
}

// ready sends boss.encounter.ready and returns the state of the encounter in the acknowledgement.
func (f *fighter) ready(t *testing.T) map[string]any {
	t.Helper()
	return f.command(t, "boss.encounter.ready", map[string]any{"encounter_id": f.enc, "ready": true})
}

func (f *fighter) command(t *testing.T, typ string, payload map[string]any) map[string]any {
	t.Helper()
	ack, _, err := f.conn.Request(context.Background(), typ, payload, 10*time.Second)
	if err != nil {
		t.Fatalf("%s of %s: %v", typ, f.Username, err)
	}
	var p struct {
		Result map[string]any `json:"result"`
	}
	if err := json.Unmarshal(ack.Payload, &p); err != nil {
		t.Fatal(err)
	}
	return p.Result
}

// asked is one question a member received.
type asked struct {
	phase, requirement, id string
	correct, wrong         map[string]any
}

// questions waits for the questions of a phase; what the client receives must not tell the answer (ADR-0016).
func (f *fighter) questions(t *testing.T, phase string) []asked {
	t.Helper()
	m := f.conn.Await(t, "boss.question.assigned", sweep, func(p map[string]any) bool { return p["phase_id"] == phase && p["encounter_id"] == f.enc })
	f.last = m.At
	return f.asked(t, phase, m.Payload["requirement_id"], m.Payload["questions"])
}

func (f *fighter) asked(t *testing.T, phase string, requirement any, list any) []asked {
	t.Helper()
	raw, err := json.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"answer_key", "correct_option", "feedback", "scoring_rule", "tolerance"} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("%s in the questions sent to a client: %s", secret, raw)
		}
	}
	qs, _ := list.([]any)
	if len(qs) < 3 {
		t.Fatalf("%d questions in %s: %s", len(qs), phase, raw)
	}
	out := make([]asked, len(qs))
	for i, q := range qs {
		m, _ := q.(map[string]any)
		id, _ := m["question_instance_id"].(string)
		req, _ := requirement.(string)
		render := any(m)
		if r, ok := m["render"]; ok { // BossQuestion of getBossEncounter
			render = r
			req, _ = m["requirement_id"].(string)
		}
		right := env.CorrectResponse(t, render)
		wrong := map[string]any{"value": 1}
		if o, ok := right["option_id"]; ok {
			r, _ := render.(map[string]any)
			options, _ := r["options"].([]any)
			for _, x := range options {
				if x, _ := x.(map[string]any); x["id"] != o {
					wrong = map[string]any{"option_id": x["id"]}
				}
			}
		}
		out[i] = asked{phase: phase, requirement: req, id: id, correct: right, wrong: wrong}
	}
	return out
}

// answer thinks for a while, then sends boss.answer.submit.
func (f *fighter) answer(t *testing.T, q asked, response map[string]any) map[string]any {
	t.Helper()
	time.Sleep(time.Until(f.last.Add(stack.ThinkTime)))
	defer func() { f.last = time.Now() }()
	return f.send(t, q, response)
}

func (f *fighter) send(t *testing.T, q asked, response map[string]any) map[string]any {
	t.Helper()
	return f.command(t, "boss.answer.submit", map[string]any{"encounter_id": f.enc, "phase_id": q.phase, "requirement_id": q.requirement,
		"question_instance_id": q.id, "response": response})
}

func (f *fighter) hit(t *testing.T, q asked) {
	t.Helper()
	if r := f.answer(t, q, q.correct); r["is_correct"] != true || r["counted"] != true {
		t.Fatalf("correct answer of %s: %v", f.Username, r)
	}
}

// startBoss starts a boss from the lobby and returns its members when everybody was told the encounter.
func startBoss(t *testing.T, party string, p []*stack.Device, conns []*stack.Conn, ref string) []*fighter {
	t.Helper()
	old := map[any]bool{}
	for _, m := range conns[0].Messages("boss.encounter.updated") {
		old[m.Payload["encounter_id"]] = true
	}
	startActivity(t, party, p, "boss", ref)
	out := make([]*fighter, len(p))
	for i, d := range p {
		m := conns[i].Await(t, "boss.encounter.updated", sweep, func(p map[string]any) bool { return !old[p["encounter_id"]] })
		enc, _ := m.Payload["encounter_id"].(string)
		out[i] = &fighter{Device: d, conn: conns[i], enc: enc}
	}
	if out[0].enc == "" || out[0].enc != out[1].enc {
		t.Fatalf("encounters %q and %q", out[0].enc, out[1].enc)
	}
	return out
}

// member is the state of a member in boss.encounter.updated or getBossEncounter.
func member(state map[string]any, d *stack.Device) map[string]any {
	list, _ := state["members"].([]any)
	for _, m := range list {
		if m, _ := m.(map[string]any); m["student_id"] == d.ID.String() {
			return m
		}
	}
	return nil
}

func bossXP(t *testing.T, d *stack.Device, enc string) (rows, amount int) {
	t.Helper()
	const q = ` FROM gamification.xp_ledger WHERE student_id = $1 AND source_type = 'boss' AND source_id = $2`
	return env.Count(t, "game", `SELECT count(*)`+q, d.ID, enc), env.Count(t, "game", `SELECT coalesce(sum(amount), 0)`+q, d.ID, enc)
}

func (f *fighter) ended(t *testing.T) map[string]any {
	t.Helper()
	return f.conn.Await(t, "boss.encounter.ended", sweep, func(p map[string]any) bool { return p["encounter_id"] == f.enc }).Payload
}

// F103 T040 — F103-AC-04, 05, 07, 09, 10, 11 (TC-CHL-004, TC-CHL-007): two members fight a boss of two phases started from
// the lobby. B loses its network in phase 1, is held for reconnect_grace_seconds, takes over from another device on the
// other node and finds the state, its questions and what it answered. A alone ends phase 2: both took part, only A reached
// min_contribution everywhere and is rewarded; a second delivery of the result gives nothing more. In a second fight both
// contribute and each is rewarded once.
func TestBossParty(t *testing.T) {
	t.Parallel()
	env.Content(t)
	students := env.Students(t, 2, 3)
	p := []*stack.Device{player(t, students[0]), player(t, students[1])}
	for i, d := range p {
		takeNickname(t, d, []string{"Sóc Nâu", "Gấu Bông"}[i])
	}
	party := formParty(t, p[0], p[1])
	conns := []*stack.Conn{p[0].Connect(t, env.Realtime[0], bossMessages...), p[1].Connect(t, env.Realtime[1], bossMessages...)}

	f := startBoss(t, party, p, conns, bossAny)
	a, b := f[0], f[1]
	if s := a.ready(t); s["status"] != "lobby" {
		t.Fatalf("one of two ready: %v", s)
	}
	if s := b.ready(t); s["status"] != "phase_active" {
		t.Fatalf("both ready: %v", s)
	}
	qa, qb := a.questions(t, "p1"), b.questions(t, "p1")
	if qa[0].id == qb[0].id {
		t.Fatal("the members must get questions of their own")
	}
	if r := b.answer(t, qb[0], qb[0].wrong); r["is_correct"] != false {
		t.Fatalf("wrong answer: %v", r)
	}
	a.hit(t, qa[0])
	if r := a.send(t, qa[0], qa[0].correct); r["duplicate"] != true { // the same question again counts once
		t.Fatalf("the same answer twice: %v", r)
	}
	a.hit(t, qa[1])
	a.hit(t, qa[2])
	if n := len(conns[0].Messages("boss.phase.completed")); n != 0 {
		t.Fatal("phase 1 ended although B contributed nothing")
	}
	if n := len(a.conn.Messages("boss.answer.evaluated")); n > 4 {
		t.Fatalf("A got %d results, more than its own", n)
	}

	// B loses its network and comes back from another device.
	began := time.Now()
	b.conn.Abort()
	lost := a.conn.Await(t, "boss.encounter.updated", 75*time.Second, func(p map[string]any) bool {
		m := member(p, b.Device)
		return p["encounter_id"] == a.enc && m != nil && m["connected"] == false
	})
	t.Logf("A learned that B is disconnected after %s", lost.At.Sub(began).Round(time.Millisecond))
	if lost.Payload["status"] != "phase_active" {
		t.Fatalf("the encounter must go on: %v", lost.Payload)
	}
	other := students[1].Login(t)
	r := other.StartSession(t, false)
	if r.Status == http.StatusConflict {
		r = other.StartSession(t, true)
	}
	r.Want(t, "createGameSession on the other device", http.StatusCreated)
	b = &fighter{Device: other, enc: a.enc, last: time.Now(), conn: other.Connect(t, env.Realtime[0], bossMessages...)}
	state := b.Call(t, http.MethodGet, "/game/boss-encounters/"+b.enc, nil).Want(t, "getBossEncounter", http.StatusOK)
	if state.Str("status") != "phase_active" || state.Str("phase_id") != "p1" || member(state.Body, b.Device)["contribution_met"] == true ||
		member(state.Body, a.Device)["contribution_met"] != true {
		t.Fatalf("state of the encounter on the other device: %s", state.Raw)
	}
	mine, _ := state.Body["my_questions"].([]any)
	again := b.asked(t, "p1", nil, mine)
	done := 0
	for i, q := range mine {
		if q.(map[string]any)["answered"] == true {
			done++
			if again[i].id != qb[0].id {
				t.Fatalf("answered question %s, want %s", again[i].id, qb[0].id)
			}
		}
	}
	if done != 1 || len(again) != len(qb) {
		t.Fatalf("questions on the other device: %d of %d answered: %s", done, len(again), state.Raw)
	}
	if s := b.ready(t); s["status"] != "phase_active" {
		t.Fatalf("ready after the return: %v", s)
	}
	b.hit(t, qb[1])
	for _, x := range []*fighter{a, b} {
		if m := x.conn.Await(t, "boss.phase.completed", sweep, nil); m.Payload["phase_id"] != "p1" || m.Payload["energy_remaining_pct"] != 50.0 {
			t.Fatalf("end of phase 1: %v", m.Payload)
		}
	}

	// Phase 2: A alone.
	late := asked{phase: "p1", requirement: qb[2].requirement, id: qb[2].id}
	var failed *wsclient.FailedError
	if _, _, err := b.conn.Request(context.Background(), "boss.answer.submit", map[string]any{"encounter_id": b.enc, "phase_id": late.phase,
		"requirement_id": late.requirement, "question_instance_id": late.id, "response": qb[2].correct}, 10*time.Second); !errors.As(err, &failed) || failed.Code != "BOSS_PHASE_CLOSED" {
		t.Fatalf("answer for the closed phase: %v", err)
	}
	a.hit(t, a.questions(t, "p2")[0])
	if m := a.ended(t); m["outcome"] != "defeated" || m["eligible"] != true || m["phases_cleared"] != 2.0 {
		t.Fatalf("result of A: %v", m)
	}
	if m := b.ended(t); m["outcome"] != "defeated" || m["eligible"] != false {
		t.Fatalf("result of B: %v", m)
	}
	rewarded(t, a, 80) // defeat 50 + first defeat 30
	env.Replay(t, "game", "boss.encounter_completed", a.enc)
	rewarded(t, a, 80)
	if n, _ := bossXP(t, b.Device, b.enc); n != 0 {
		t.Fatalf("B did not reach min_contribution in phase 2 but has %d rewards", n)
	}
	for _, x := range []*fighter{a, b} { // each has a learning record of its own
		want := map[bool]int{true: 4, false: 2}[x == a]
		if n := env.Count(t, "learning", `SELECT count(*) FROM assessment.attempt_answers r JOIN assessment.attempts t USING (attempt_id) WHERE t.student_id = $1`, x.ID); n != want {
			t.Fatalf("answers recorded for %s: %d, want %d", x.Username, n, want)
		}
	}

	// The party is back in its lobby and fights again: both contribute.
	for _, x := range []*fighter{a, b} {
		x.conn.Await(t, "party.session.ended", sweep, nil)
	}
	p = []*stack.Device{a.Device, b.Device}
	f = startBoss(t, party, p, []*stack.Conn{a.conn, b.conn}, bossAll)
	a, b = f[0], f[1]
	a.ready(t)
	b.ready(t)
	qa, qb = a.questions(t, "p1"), b.questions(t, "p1")
	a.hit(t, qa[0])
	a.hit(t, qa[1])
	b.hit(t, qb[0])
	qa, qb = a.questions(t, "p2"), b.questions(t, "p2")
	a.hit(t, qa[0])
	b.hit(t, qb[0])
	for _, x := range []*fighter{a, b} {
		if m := x.ended(t); m["outcome"] != "defeated" || m["eligible"] != true {
			t.Fatalf("second fight of %s: %v", x.Username, m)
		}
		rewarded(t, x, 80)
	}
	env.Replay(t, "game", "boss.encounter_completed", a.enc)
	rewarded(t, a, 80)
	rewarded(t, b, 80)
}

// rewarded waits until the Reward Engine granted the XP of the encounter to a member and checks that nothing was granted
// twice.
func rewarded(t *testing.T, f *fighter, want int) {
	t.Helper()
	if !stack.Until(time.Minute, 100*time.Millisecond, func() bool { _, xp := bossXP(t, f.Device, f.enc); return xp >= want }) {
		_, xp := bossXP(t, f.Device, f.enc)
		t.Fatalf("XP of %s for the boss: %d, want %d", f.Username, xp, want)
	}
	if n, xp := bossXP(t, f.Device, f.enc); xp != want || n != 2 {
		t.Fatalf("XP of %s for the boss: %d in %d entries, want %d in 2", f.Username, xp, n, want)
	}
}
