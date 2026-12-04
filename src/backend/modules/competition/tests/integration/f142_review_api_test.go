//go:build integration

package integration

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// TestF142ReviewAPI covers F142-AC-03 (queue: keyset pages, tenant_ids filter, audited cross-tenant read), F142-AC-04
// (detail: timeline from the result summary, signal counts, an evidence summary without raw data, nicknames only) and
// F142-AC-05 (manual open with a note, dismiss with a note, a closed review cannot be closed again).
func TestF142ReviewAPI(t *testing.T) {
	v := setupVoid(t)
	a, b := v.kidA(), v.kidA()
	c, d := v.kid(v.tenantB, v.schoolB, 6), v.kid(v.tenantB, v.schoolB, 6)
	m1, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 5}, {b, 1, "loss", 2}}, ranked())
	v.signal(v.tenantA, m1, []kid{a, b}, "fast_answer", 2)
	m2, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 4}, {b, 1, "loss", 3}}, ranked())
	v.signal(v.tenantA, m2, []kid{a, b}, "answer_before_shown", 1)
	m3, _ := v.playedMatch(v.tenantB, []line{{c, 0, "win", 4}, {d, 1, "loss", 1}}, ranked())
	v.signal(v.tenantB, m3, []kid{c, d}, "fast_answer", 1)

	t.Run("AC-03 queue", func(t *testing.T) {
		before := len(v.audits("cross_tenant.accessed"))
		p1 := v.sa(v.sa1, uuid.Nil, http.MethodGet, "/game-admin/integrity-reviews?limit=2", "", nil)
		if p1.status != http.StatusOK || len(p1.data()) != 2 {
			t.Fatalf("page 1: %d %s", p1.status, p1.raw)
		}
		page, _ := p1.body["page"].(map[string]any)
		cursor, _ := page["next_cursor"].(string)
		if page["has_more"] != true || cursor == "" {
			t.Fatalf("page 1 has no next cursor: %v", page)
		}
		p2 := v.sa(v.sa1, uuid.Nil, http.MethodGet, "/game-admin/integrity-reviews?limit=2&cursor="+cursor, "", nil)
		if p2.status != http.StatusOK || len(p2.data()) != 1 {
			t.Fatalf("page 2: %d %s", p2.status, p2.raw)
		}
		seen := map[string]bool{}
		for _, r := range append(p1.data(), p2.data()...) {
			if seen[r["review_id"].(string)] {
				t.Fatalf("review listed twice: %v", r["review_id"])
			}
			seen[r["review_id"].(string)] = true
		}
		onlyA := v.sa(v.sa1, uuid.Nil, http.MethodGet, "/game-admin/integrity-reviews?tenant_ids="+v.tenantA.String(), "", nil)
		if onlyA.status != http.StatusOK || len(onlyA.data()) != 2 {
			t.Fatalf("tenant filter: %d %s", onlyA.status, onlyA.raw)
		}
		for _, r := range onlyA.data() {
			if r["tenant_id"] != v.tenantA.String() {
				t.Fatalf("another tenant in the filtered queue: %v", r)
			}
		}
		filtered := v.sa(v.sa1, uuid.Nil, http.MethodGet, "/game-admin/integrity-reviews?status=dismissed", "", nil)
		if filtered.status != http.StatusOK || len(filtered.data()) != 0 {
			t.Fatalf("status filter: %d %s", filtered.status, filtered.raw)
		}
		if len(v.audits("cross_tenant.accessed")) <= before {
			t.Fatal("the cross-tenant read of the queue is not audited")
		}
	})

	var reviewID string
	t.Run("AC-04 detail", func(t *testing.T) {
		list := v.sa(v.sa1, uuid.Nil, http.MethodGet, "/game-admin/integrity-reviews?tenant_ids="+v.tenantA.String(), "", nil)
		for _, r := range list.data() {
			if r["match_id"] == m1.String() {
				reviewID = r["review_id"].(string)
			}
		}
		if reviewID == "" {
			t.Fatalf("no review of m1: %s", list.raw)
		}
		r := v.sa(v.sa1, v.tenantA, http.MethodGet, "/game-admin/integrity-reviews/"+reviewID, "", nil)
		if r.status != http.StatusOK {
			t.Fatalf("detail: %d %s", r.status, r.raw)
		}
		if strings.Contains(r.raw, "raw text never shown") || strings.Contains(r.raw, "note_raw") {
			t.Fatalf("raw evidence in the detail: %s", r.raw)
		}
		timeline, _ := r.body["timeline"].([]any)
		if len(timeline) != 2 {
			t.Fatalf("timeline: %s", r.raw)
		}
		q0, _ := timeline[0].(map[string]any)
		answers, _ := q0["answers"].([]any)
		if q0["shown_at"] == nil || len(answers) != 2 {
			t.Fatalf("question 0: %v", q0)
		}
		if lat := answers[0].(map[string]any)["latency_ms"]; lat != float64(150) {
			t.Fatalf("latency of question 0: %v", lat)
		}
		signals, _ := r.body["signals"].([]any)
		if len(signals) != 2 {
			t.Fatalf("signals: %v", signals)
		}
		sum, _ := signals[0].(map[string]any)["evidence_summary"].(string)
		if !strings.Contains(sum, "latency_ms") || strings.Contains(sum, "note_raw") {
			t.Fatalf("evidence summary: %q", sum)
		}
		counts, _ := r.body["signal_counts"].([]any)
		if len(counts) != 1 || counts[0].(map[string]any)["count"] != float64(2) {
			t.Fatalf("signal counts: %v", counts)
		}
		parts, _ := r.body["participants"].([]any)
		if len(parts) != 2 {
			t.Fatalf("participants: %v", parts)
		}
		for _, p := range parts {
			pm := p.(map[string]any)
			if pm["nickname"] != a.nickname && pm["nickname"] != b.nickname {
				t.Fatalf("participant without its nickname: %v", pm)
			}
		}
		if r.body["voidable_until"] == nil {
			t.Fatal("no voidable_until")
		}
		// Another tenant in X-Tenant-Id does not see the review (404, no existence leak).
		if o := v.sa(v.sa1, v.tenantB, http.MethodGet, "/game-admin/integrity-reviews/"+reviewID, "", nil); o.status != http.StatusNotFound {
			t.Fatalf("review of A read in B: %d %s", o.status, o.raw)
		}
	})

	t.Run("AC-05 manual and dismiss", func(t *testing.T) {
		m4, _ := v.playedMatch(v.tenantA, []line{{a, 0, "win", 3}, {b, 1, "loss", 3}}, ranked())
		short := v.sa(v.sa1, v.tenantA, http.MethodPost, "/game-admin/integrity-reviews", key(), map[string]any{"match_id": m4, "note": "ngắn"})
		if short.status < 400 || short.code() != "VALIDATION_FAILED" {
			t.Fatalf("short note: %d %s", short.status, short.raw)
		}
		open := v.sa(v.sa1, v.tenantA, http.MethodPost, "/game-admin/integrity-reviews", key(), map[string]any{"match_id": m4,
			"note": "Phụ huynh báo chơi hộ, cần xem lại"})
		if open.status != http.StatusCreated || open.str("source") != "manual" || open.str("status") != "open" {
			t.Fatalf("manual open: %d %s", open.status, open.raw)
		}
		again := v.sa(v.sa1, v.tenantA, http.MethodPost, "/game-admin/integrity-reviews", key(), map[string]any{"match_id": m4,
			"note": "Mở lần hai cho cùng trận này"})
		id := open.str("review_id")
		// Contract: a match with an open review answers 409 CONFLICT with the open review_id in detail.
		if again.status != http.StatusConflict || again.code() != "CONFLICT" || !strings.Contains(again.str("detail"), id) {
			t.Fatalf("second open: %d %s", again.status, again.raw)
		}
		dis := v.sa(v.sa2, v.tenantA, http.MethodPost, "/game-admin/integrity-reviews/"+id+":dismiss", key(), map[string]any{
			"note": "Đã xem dòng thời gian, không có bất thường"})
		if dis.status != http.StatusOK || dis.str("status") != "dismissed" {
			t.Fatalf("dismiss: %d %s", dis.status, dis.raw)
		}
		res, _ := dis.body["resolution"].(map[string]any)
		if res == nil || res["resolved_by"] != v.sa2ID.String() {
			t.Fatalf("resolution: %v", dis.body["resolution"])
		}
		re := v.sa(v.sa2, v.tenantA, http.MethodPost, "/game-admin/integrity-reviews/"+id+":dismiss", key(), map[string]any{
			"note": "Đóng lại lần nữa cho chắc chắn"})
		if re.status != http.StatusUnprocessableEntity || re.code() != "INVALID_STATE_TRANSITION" {
			t.Fatalf("dismiss again: %d %s", re.status, re.raw)
		}
		if len(v.audits("integrity_review.opened")) != 1 || len(v.audits("integrity_review.dismissed")) != 1 {
			t.Fatal("audit of the manual open/dismiss missing")
		}
		// Dismissing changes nothing else.
		if n := v.count(`SELECT count(*) FROM competition.match_voids WHERE match_id = $1`, m4); n != 0 {
			t.Fatalf("dismiss created %d voids", n)
		}
	})
}
