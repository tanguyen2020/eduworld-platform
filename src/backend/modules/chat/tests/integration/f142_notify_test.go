//go:build integration

package integration

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	rt "github.com/tanguyen2020/eduworld-platform/src/backend/pkg/realtime"
)

// T038 / F142-AC-26: match.voided (competition, F142) becomes, through chat.notify_match_void, exactly one in-game
// notification kind match_result_adjusted per participant of the envelope tenant who is still an active student — the
// same message_code and params for everybody (no nickname, no reason, nothing about cheating: the text lives in the
// client translation file), deep link {kind: open_match_history, id: match_id}, pushed only as notification.item.created
// on the realtime connection (no push outside the game, FR-NTF-003). A redelivered event and a second envelope of the same
// void create nothing more (idempotent by void_id + student); a removed or deactivated student and a participant of
// another tenant receive nothing.
func TestF142NotifyMatchVoid(t *testing.T) {
	n := setupNotify(t, notifyOpts{})
	an, binh := n.student(n.tenantA, n.schoolA), n.student(n.tenantA, n.schoolA)
	removed, deactivated := n.student(n.tenantA, n.schoolA), n.student(n.tenantA, n.schoolA)
	foreign := n.student(n.tenantB, n.schoolB)
	n.exec(`UPDATE ref.students SET deleted_at = now() WHERE student_id = $1`, removed.id)
	n.exec(`UPDATE ref.students SET status = 'deactivated' WHERE student_id = $1`, deactivated.id)
	boxAn, boxBinh := inbox(t, n.vk, an.id), inbox(t, n.vk, binh.id)

	voidID, matchID := uuid.New(), uuid.New()
	at := n.clock.Now().Format(time.RFC3339Nano)
	participant := func(s student) map[string]any {
		return map[string]any{"student_id": s.id, "tenant_id": s.tenant, "school_id": s.school}
	}
	payload := map[string]any{"void_id": voidID, "match_id": matchID, "completed_event_id": uuid.New(), "mode": "team_battle",
		"ranked": true, "rated": true, "subject_id": uuid.New(), "season_id": uuid.New(), "grade_level": 3, "tournament_id": nil,
		"tournament_node_id": nil, "match_ended_at": at, "reason_code": "answer_timing",
		"participants": []map[string]any{participant(an), participant(binh), participant(removed), participant(deactivated), participant(foreign)},
		"requested_by": uuid.New(), "approved_by": uuid.New(), "voided_at": at}

	ev := uuid.New()
	n.publish("competition", "match.voided", n.tenantA, ev, payload)
	n.waitNotifications(an.id, 1)
	n.waitNotifications(binh.id, 1)
	n.waitProcessed("chat.notify_match_void", ev)

	type row struct{ kind, code, params, action, refType, refID string }
	read := func(s student) row {
		var r row
		if err := n.su.QueryRow(`SELECT kind, message_code, params::text, action::text, ref_type, ref_id::text FROM social.notifications
			WHERE recipient_id = $1`, s.id).Scan(&r.kind, &r.code, &r.params, &r.action, &r.refType, &r.refID); err != nil {
			t.Fatal(err)
		}
		return r
	}
	want := row{kind: "match_result_adjusted", code: "match_result_adjusted", params: "{}",
		action: `{"id": "` + matchID.String() + `", "kind": "open_match_history"}`, refType: "match", refID: matchID.String()}
	for name, s := range map[string]student{"an": an, "binh": binh} {
		if got := read(s); got != want {
			t.Errorf("%s: %+v, want %+v", name, got, want)
		}
	}
	// Neutral for everybody: nothing of another participant, of the reason or of the decision is stored.
	var text string
	_ = n.su.QueryRow(`SELECT string_agg(coalesce(title::text, '') || coalesce(body::text, '') || params::text, '|') FROM social.notifications
		WHERE source_event_id = $1`, voidID).Scan(&text)
	for _, banned := range []string{an.nickname, binh.nickname, "answer_timing", "gian lận", "cheat"} {
		if strings.Contains(strings.ToLower(text), strings.ToLower(banned)) {
			t.Errorf("notification text carries %q: %s", banned, text)
		}
	}
	// In game only: one notification.item.created on the realtime channel of each recipient.
	for name, box := range map[string]<-chan rt.Envelope{"an": boxAn, "binh": boxBinh} {
		env := next(box, "notification.item.created", 5*time.Second)
		if env == nil {
			t.Fatalf("%s: no notification.item.created", name)
		}
		p := payloadOf(env)
		if p["kind"] != "match_result_adjusted" || p["message_code"] != "match_result_adjusted" || p["ref_id"] != matchID.String() {
			t.Fatalf("%s push: %v", name, p)
		}
	}
	for name, s := range map[string]student{"removed": removed, "deactivated": deactivated, "tenant B": foreign} {
		if got := n.notifications(s.id); got != 0 {
			t.Errorf("%s got %d notifications", name, got)
		}
	}

	// Redelivery (same event_id) and a second envelope of the same void (new event_id, later occurred_at) → nothing more.
	n.publish("competition", "match.voided", n.tenantA, ev, payload)
	n.clock.Add(time.Minute)
	ev2 := uuid.New()
	n.publish("competition", "match.voided", n.tenantA, ev2, payload)
	n.waitProcessed("chat.notify_match_void", ev2)
	time.Sleep(500 * time.Millisecond)
	for name, s := range map[string]student{"an": an, "binh": binh} {
		if got := n.notifications(s.id); got != 1 {
			t.Errorf("%s after redelivery: %d notifications", name, got)
		}
	}
	for name, box := range map[string]<-chan rt.Envelope{"an": boxAn, "binh": boxBinh} {
		if extra := next(box, "notification.item.created", 300*time.Millisecond); extra != nil {
			t.Errorf("%s: second push %v", name, payloadOf(extra))
		}
	}

	// Tenant isolation: the envelope of tenant B for a match of tenant B never reaches the students of tenant A listed in
	// it, and its own participant gets exactly one.
	evB := uuid.New()
	payloadB := map[string]any{}
	for k, v := range payload {
		payloadB[k] = v
	}
	payloadB["void_id"], payloadB["match_id"] = uuid.New(), uuid.New()
	n.publish("competition", "match.voided", n.tenantB, evB, payloadB)
	n.waitProcessed("chat.notify_match_void", evB)
	if got := n.waitNotifications(foreign.id, 1); got != 1 {
		t.Fatalf("tenant B participant: %d", got)
	}
	for name, s := range map[string]student{"an": an, "binh": binh} {
		if got := n.notifications(s.id); got != 1 {
			t.Errorf("%s got a notification of tenant B: %d", name, got)
		}
	}
}
