//go:build integration

package integration

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

const voidNote = "Thời gian trả lời bất thường ở nhiều câu"

func voidBody(match uuid.UUID) map[string]any {
	return map[string]any{"match_id": match, "reason_code": "answer_timing", "reason_note": voidNote}
}

// TestF142CreateVoid covers F142-AC-06 (a proposal is 202 pending and applies nothing; a second one is 409
// MATCH_VOID_EXISTS) and F142-AC-07 (bot, friend duel, unranked or cancelled match → 422 MATCH_NOT_VOIDABLE; past the
// window or out of the active season → 422 MATCH_VOID_WINDOW_CLOSED).
func TestF142CreateVoid(t *testing.T) {
	v := setupVoid(t)
	a, b := v.kidA(), v.kidA()
	m, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 5}, {b, 1, "loss", 2}}, ranked())
	v.signal(v.tenantA, m, []kid{a, b}, "fast_answer", 1)
	pa := v.seasonPoints(a)
	ra, _, _, _ := v.rating(a, "battle_1v1", preSeason)

	r := v.sa(v.sa1, v.tenantA, http.MethodPost, "/game-admin/match-voids", key(), voidBody(m))
	if r.status != http.StatusAccepted || r.str("status") != "pending_approval" || r.str("requested_by") != v.sa1ID.String() {
		t.Fatalf("propose: %d %s", r.status, r.raw)
	}
	if r.body["review_id"] == nil {
		t.Fatalf("the open review is not attached: %s", r.raw)
	}
	if n := v.count(`SELECT count(*) FROM competition.integrity_reviews WHERE match_id = $1 AND status = 'void_requested'`, m); n != 1 {
		t.Fatalf("review not void_requested: %d", n)
	}
	ra2, _, _, _ := v.rating(a, "battle_1v1", preSeason)
	if v.seasonPoints(a) != pa || ra2 != ra || len(v.events("match.voided")) != 0 {
		t.Fatal("a proposal applied consequences")
	}
	if len(v.audits("match_void.requested")) != 1 {
		t.Fatal("proposal not audited")
	}
	dup := v.sa(v.sa2, v.tenantA, http.MethodPost, "/game-admin/match-voids", key(), voidBody(m))
	if dup.status != http.StatusConflict || dup.code() != "MATCH_VOID_EXISTS" {
		t.Fatalf("second proposal: %d %s", dup.status, dup.raw)
	}

	notVoidable := map[string]mopts{
		"bot":       {mode: "battle_1v1", mmType: "bot", status: "completed", isBot: true},
		"duel":      {mode: "battle_1v1", mmType: "friend", status: "completed"},
		"unranked":  {mode: "battle_1v1", mmType: "skill", status: "completed"},
		"cancelled": {mode: "battle_1v1", mmType: "skill", status: "cancelled", ranked: true},
	}
	for name, o := range notVoidable {
		id, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 1}, {b, 1, "loss", 0}}, o)
		res := v.sa(v.sa1, v.tenantA, http.MethodPost, "/game-admin/match-voids", key(), voidBody(id))
		if res.status != http.StatusUnprocessableEntity || res.code() != "MATCH_NOT_VOIDABLE" {
			t.Fatalf("%s: %d %s", name, res.status, res.raw)
		}
	}
	bad := voidBody(m)
	bad["reason_code"] = "made_up"
	if res := v.sa(v.sa1, v.tenantA, http.MethodPost, "/game-admin/match-voids", key(), bad); res.status < 400 || res.code() != "VALIDATION_FAILED" {
		t.Fatalf("unknown reason: %d %s", res.status, res.raw)
	}
	// Unknown match (or a match of another tenant): 404.
	if res := v.sa(v.sa1, v.tenantB, http.MethodPost, "/game-admin/match-voids", key(), voidBody(m)); res.status != http.StatusNotFound {
		t.Fatalf("match of A voided in B: %d %s", res.status, res.raw)
	}

	old, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 2}, {b, 1, "loss", 1}}, ranked())
	v.clock.Add(31 * 24 * time.Hour)
	late := v.sa(v.sa1, v.tenantA, http.MethodPost, "/game-admin/match-voids", key(), voidBody(old))
	if late.status != http.StatusUnprocessableEntity || late.code() != "MATCH_VOID_WINDOW_CLOSED" {
		t.Fatalf("past the window: %d %s", late.status, late.raw)
	}
	recent, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 2}, {b, 1, "loss", 1}}, ranked())
	v.exec(`UPDATE competition.seasons SET status = 'ended' WHERE season_id = $1`, preSeason)
	ended := v.sa(v.sa1, v.tenantA, http.MethodPost, "/game-admin/match-voids", key(), voidBody(recent))
	if ended.status != http.StatusUnprocessableEntity || ended.code() != "MATCH_VOID_WINDOW_CLOSED" {
		t.Fatalf("season ended: %d %s", ended.status, ended.raw)
	}
}

// TestF142ApproveReject covers F142-AC-08 (approval applies everything in one transaction: void approved, review voided,
// compensating Points, one recompute per rating key, outbox, audit), F142-AC-09 (the requester can neither approve nor
// reject its own proposal: 403; a decided void is 422) and F142-AC-13 (a rejection changes nothing; the metric counts
// approvals only).
func TestF142ApproveReject(t *testing.T) {
	v := setupVoid(t)
	a, b := v.kidA(), v.kidA()
	m, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 5}, {b, 1, "loss", 2}}, ranked())
	pa, pb := v.seasonPoints(a), v.seasonPoints(b)
	if pa <= 0 {
		t.Fatalf("fixture: the winner has %d points", pa)
	}
	void := v.propose(v.tenantA, m)

	own := v.sa(v.sa1, v.tenantA, http.MethodPost, "/game-admin/match-voids/"+void+":approve", key(), nil)
	if own.status != http.StatusForbidden || own.code() != "PERMISSION_DENIED" {
		t.Fatalf("self approval: %d %s", own.status, own.raw)
	}
	ownReject := v.sa(v.sa1, v.tenantA, http.MethodPost, "/game-admin/match-voids/"+void+":reject", key(), map[string]any{"note": "Tự từ chối đề xuất của mình"})
	if ownReject.status != http.StatusForbidden {
		t.Fatalf("self rejection: %d %s", ownReject.status, ownReject.raw)
	}
	if n := v.count(`SELECT count(*) FROM competition.match_voids WHERE void_id = $1 AND status = 'pending_approval'`, uuid.MustParse(void)); n != 1 {
		t.Fatal("the four-eyes refusal changed the void")
	}
	if v.metrics.voidedOf("battle_1v1") != 0 {
		t.Fatal("metric before approval")
	}

	r := v.approve(v.tenantA, void)
	if r.str("status") != "approved" || r.str("decided_by") != v.sa2ID.String() {
		t.Fatalf("approve: %s", r.raw)
	}
	// The only match of the season is void: every Points it gave is taken back.
	if v.seasonPoints(a) != 0 || v.seasonPoints(b) != 0 {
		t.Fatalf("points after void: %d (had %d), %d (had %d)", v.seasonPoints(a), pa, v.seasonPoints(b), pb)
	}
	if n := v.count(`SELECT count(*) FROM competition.competition_point_ledger WHERE source_type = 'match_void' AND source_id = $1 AND amount < 0`,
		uuid.MustParse(void)); n < 1 {
		t.Fatalf("compensating entries: %d", n)
	}
	if n := v.count(`SELECT count(*) FROM competition.rating_recomputes WHERE void_id = $1 AND status = 'pending'`, uuid.MustParse(void)); n != 2 {
		t.Fatalf("recompute rows: %d", n)
	}
	// each recompute row names its player by the in-game nickname (ref.player_profiles), never a real name (R16)
	approvedEff, _ := r.body["effects"].(map[string]any)
	rcs, _ := approvedEff["rating_recomputes"].([]any)
	nicks := map[string]string{}
	for _, x := range rcs {
		rc, _ := x.(map[string]any)
		sid, _ := rc["student_id"].(string)
		nick, _ := rc["nickname"].(string)
		nicks[sid] = nick
	}
	if len(rcs) != 2 || nicks[a.id.String()] != a.nickname || nicks[b.id.String()] != b.nickname {
		t.Fatalf("recompute nicknames: %v (want %s, %s)", approvedEff["rating_recomputes"], a.nickname, b.nickname)
	}
	if n := v.count(`SELECT count(*) FROM competition.integrity_reviews WHERE match_id = $1 AND status = 'voided'`, m); n != 0 {
		// no review existed: none voided
		t.Fatalf("unexpected voided review: %d", n)
	}
	evs := v.events("match.voided")
	if len(evs) != 1 || evs[0]["void_id"] != void || evs[0]["approved_by"] != v.sa2ID.String() {
		t.Fatalf("match.voided: %v", evs)
	}
	compensations := 0
	for _, e := range v.events("competition_points.awarded") {
		if e["source_type"] == "match_void" {
			compensations++
		}
	}
	if compensations < 1 || len(v.audits("match_void.approved")) != 1 {
		t.Fatalf("outbox/audit: %d compensations, %d audits", compensations, len(v.audits("match_void.approved")))
	}
	if v.metrics.voidedOf("battle_1v1") != 1 {
		t.Fatalf("metric after approval: %d", v.metrics.voidedOf("battle_1v1"))
	}
	again := v.sa(v.sa2, v.tenantA, http.MethodPost, "/game-admin/match-voids/"+void+":approve", key(), nil)
	if again.status != http.StatusUnprocessableEntity || again.code() != "INVALID_STATE_TRANSITION" {
		t.Fatalf("approve again: %d %s", again.status, again.raw)
	}
	got := v.sa(v.sa1, v.tenantA, http.MethodGet, "/game-admin/match-voids/"+void, "", nil)
	eff, _ := got.body["effects"].(map[string]any)
	if got.status != http.StatusOK || eff == nil || eff["event_published"] != true {
		t.Fatalf("void detail: %d %s", got.status, got.raw)
	}

	// Rejection: nothing applied, metric unchanged, review back to open.
	m2, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 4}, {b, 1, "loss", 1}}, ranked())
	v.signal(v.tenantA, m2, []kid{a, b}, "fast_answer", 1)
	pa2 := v.seasonPoints(a)
	void2 := v.propose(v.tenantA, m2)
	rej := v.sa(v.sa2, v.tenantA, http.MethodPost, "/game-admin/match-voids/"+void2+":reject", key(), map[string]any{"note": "Bằng chứng chưa đủ để vô hiệu"})
	if rej.status != http.StatusOK || rej.str("status") != "rejected" {
		t.Fatalf("reject: %d %s", rej.status, rej.raw)
	}
	if v.seasonPoints(a) != pa2 || len(v.events("match.voided")) != 1 || v.metrics.voidedOf("battle_1v1") != 1 {
		t.Fatal("a rejection applied consequences")
	}
	if n := v.count(`SELECT count(*) FROM competition.rating_recomputes WHERE void_id = $1`, uuid.MustParse(void2)); n != 0 {
		t.Fatalf("rejection wrote %d recomputes", n)
	}
	if n := v.count(`SELECT count(*) FROM competition.integrity_reviews WHERE match_id = $1 AND status = 'open'`, m2); n != 1 {
		t.Fatalf("review after rejection: %d open", n)
	}
	if len(v.audits("match_void.rejected")) != 1 {
		t.Fatal("rejection not audited")
	}
	rejAgain := v.sa(v.sa2, v.tenantA, http.MethodPost, "/game-admin/match-voids/"+void2+":approve", key(), nil)
	if rejAgain.status != http.StatusUnprocessableEntity {
		t.Fatalf("approve a rejected void: %d %s", rejAgain.status, rejAgain.raw)
	}
}

// TestF142VoidIdempotency covers F142-AC-10: the same Idempotency-Key and body replays the first answer, another body
// is 409, two approvals at the same time apply the void once.
func TestF142VoidIdempotency(t *testing.T) {
	v := setupVoid(t)
	a, b := v.kidA(), v.kidA()
	m, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 5}, {b, 1, "loss", 2}}, ranked())
	k := key()
	first := v.sa(v.sa1, v.tenantA, http.MethodPost, "/game-admin/match-voids", k, voidBody(m))
	replay := v.sa(v.sa1, v.tenantA, http.MethodPost, "/game-admin/match-voids", k, voidBody(m))
	if first.status != http.StatusAccepted || replay.status != http.StatusAccepted || replay.str("void_id") != first.str("void_id") {
		t.Fatalf("replay: %d %s / %d %s", first.status, first.raw, replay.status, replay.raw)
	}
	other := voidBody(m)
	other["reason_code"] = "account_sharing"
	if r := v.sa(v.sa1, v.tenantA, http.MethodPost, "/game-admin/match-voids", k, other); r.status != http.StatusConflict ||
		r.code() != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("same key, other body: %d %s", r.status, r.raw)
	}
	if n := v.count(`SELECT count(*) FROM competition.match_voids WHERE match_id = $1`, m); n != 1 {
		t.Fatalf("voids: %d", n)
	}
	void := first.str("void_id")
	third, _ := v.admin("system_admin")
	var wg sync.WaitGroup
	res := make([]presp, 2)
	for i, tok := range []string{v.sa2, third} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res[i] = v.sa(tok, v.tenantA, http.MethodPost, "/game-admin/match-voids/"+void+":approve", key(), nil)
		}()
	}
	wg.Wait()
	ok := 0
	for _, r := range res {
		switch r.status {
		case http.StatusOK:
			ok++
		case http.StatusUnprocessableEntity, http.StatusConflict:
		default:
			t.Fatalf("parallel approve: %d %s", r.status, r.raw)
		}
	}
	if ok != 1 {
		t.Fatalf("parallel approvals succeeded %d times: %s / %s", ok, res[0].raw, res[1].raw)
	}
	if n := v.count(`SELECT count(*) FROM competition.competition_point_ledger WHERE source_type = 'match_void' AND student_id = $1`, a.id); n != 1 {
		t.Fatalf("compensations of the winner: %d", n)
	}
	if len(v.events("match.voided")) != 1 {
		t.Fatalf("match.voided published %d times", len(v.events("match.voided")))
	}
	// Replaying the approval with its own key returns the stored answer.
	k2 := key()
	m2, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 3}, {b, 1, "loss", 2}}, ranked())
	void2 := v.propose(v.tenantA, m2)
	r1 := v.sa(v.sa2, v.tenantA, http.MethodPost, "/game-admin/match-voids/"+void2+":approve", k2, nil)
	r2 := v.sa(v.sa2, v.tenantA, http.MethodPost, "/game-admin/match-voids/"+void2+":approve", k2, nil)
	if r1.status != http.StatusOK || r2.status != http.StatusOK || r2.str("decided_at") != r1.str("decided_at") {
		t.Fatalf("approve replay: %d %s / %d %s", r1.status, r1.raw, r2.status, r2.raw)
	}
}
