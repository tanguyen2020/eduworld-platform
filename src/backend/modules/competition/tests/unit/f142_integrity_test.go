package unit

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/integrity"
)

// T013 / T021 — the review and the void aggregates of F142 (F142-AC-01, AC-05…AC-09).

func TestF142ReviewLifecycle(t *testing.T) {
	at := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	admin := uuid.New()
	r := integrity.Review{ID: uuid.New(), Status: integrity.ReviewOpen}
	if err := r.Dismiss(admin, "ngắn", at); !errors.Is(err, integrity.ErrNote) {
		t.Fatalf("short note: %v", err)
	}
	if err := r.Dismiss(admin, strings.Repeat("a", 1001), at); !errors.Is(err, integrity.ErrNote) {
		t.Fatalf("long note: %v", err)
	}
	void := uuid.New()
	if err := r.RequestVoid(void); err != nil || r.Status != integrity.ReviewVoidRequested || *r.VoidID != void {
		t.Fatalf("request void: %v %+v", err, r)
	}
	if err := r.Dismiss(admin, "Không đủ bằng chứng.", at); !errors.Is(err, integrity.ErrTransition) {
		t.Fatalf("dismiss a void_requested review: %v", err)
	}
	if err := r.Reopen(); err != nil || r.Status != integrity.ReviewOpen || r.VoidID != nil {
		t.Fatalf("reopen: %v %+v", err, r)
	}
	if err := r.Dismiss(admin, "Không đủ bằng chứng.", at); err != nil || r.Status != integrity.ReviewDismissed || *r.ResolvedBy != admin {
		t.Fatalf("dismiss: %v %+v", err, r)
	}
	// F142-AC-05: a closed review cannot be closed again.
	if err := r.Dismiss(admin, "Không đủ bằng chứng.", at); !errors.Is(err, integrity.ErrTransition) {
		t.Fatalf("dismiss twice: %v", err)
	}
	if err := r.RequestVoid(uuid.New()); !errors.Is(err, integrity.ErrTransition) {
		t.Fatalf("void a dismissed review: %v", err)
	}
}

func TestF142VoidFourEyes(t *testing.T) {
	at := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	a, b := uuid.New(), uuid.New()
	v := integrity.MatchVoid{Status: integrity.VoidPending, RequestedBy: a}
	if err := v.Approve(a, at); !errors.Is(err, integrity.ErrFourEyes) {
		t.Fatalf("self approval: %v", err)
	}
	if err := v.Reject(a, "Tự từ chối không được.", at); !errors.Is(err, integrity.ErrFourEyes) {
		t.Fatalf("self rejection: %v", err)
	}
	if err := v.Reject(b, "ngắn", at); !errors.Is(err, integrity.ErrNote) {
		t.Fatalf("short decision note: %v", err)
	}
	if err := v.Approve(b, at); err != nil || v.Status != integrity.VoidApproved || *v.DecidedBy != b {
		t.Fatalf("approve: %v %+v", err, v)
	}
	if err := v.Approve(uuid.New(), at); !errors.Is(err, integrity.ErrTransition) {
		t.Fatalf("approve twice: %v", err)
	}
	if err := v.Reject(uuid.New(), "Đã duyệt rồi thì không từ chối.", at); !errors.Is(err, integrity.ErrTransition) {
		t.Fatalf("reject an approved void: %v", err)
	}
	r := integrity.MatchVoid{Status: integrity.VoidPending, RequestedBy: a}
	if err := r.Reject(b, "Bằng chứng chưa thuyết phục.", at); err != nil || r.Status != integrity.VoidRejected || *r.DecisionNote == "" {
		t.Fatalf("reject: %v %+v", err, r)
	}
}

// F142-AC-07: voidable only for a completed ranked or tournament result, not a bot match nor a friend duel, inside the
// window, season active.
func TestF142Voidable(t *testing.T) {
	ended := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	ok := integrity.Match{Status: "completed", HasResult: true, Ranked: true, MatchmakingType: "ranked", EndedAt: ended, SeasonActive: true}
	p := integrity.Params{}
	if err := integrity.Voidable(ok, ended.Add(time.Hour), p); err != nil {
		t.Fatalf("ranked match: %v", err)
	}
	trn := ok
	trn.Ranked, trn.Tournament = false, true
	if err := integrity.Voidable(trn, ended.Add(time.Hour), p); err != nil {
		t.Fatalf("tournament match: %v", err)
	}
	for name, m := range map[string]func(integrity.Match) integrity.Match{
		"no result": func(m integrity.Match) integrity.Match { m.HasResult = false; return m },
		"cancelled": func(m integrity.Match) integrity.Match { m.Status = "cancelled"; return m },
		"aborted":   func(m integrity.Match) integrity.Match { m.Status = "aborted"; return m },
		"bot":       func(m integrity.Match) integrity.Match { m.IsBot = true; return m },
		"duel":      func(m integrity.Match) integrity.Match { m.MatchmakingType = "friend"; return m },
		"unranked":  func(m integrity.Match) integrity.Match { m.Ranked = false; return m },
	} {
		if err := integrity.Voidable(m(ok), ended.Add(time.Hour), p); !errors.Is(err, integrity.ErrNotVoidable) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := integrity.Voidable(ok, ended.Add(30*24*time.Hour+time.Second), p); !errors.Is(err, integrity.ErrWindowClosed) {
		t.Fatalf("after the default 30 days: %v", err)
	}
	if err := integrity.Voidable(ok, ended.Add(8*24*time.Hour), integrity.Params{VoidWindowDays: 7}); !errors.Is(err, integrity.ErrWindowClosed) {
		t.Fatalf("after a 7-day window: %v", err)
	}
	ended2 := ok
	ended2.SeasonActive = false
	if err := integrity.Voidable(ended2, ended.Add(time.Hour), p); !errors.Is(err, integrity.ErrWindowClosed) {
		t.Fatalf("season ended: %v", err)
	}
}

// F142-AC-01: the threshold integrity_review_min_score (default 1) opens a review; a bot or unranked friendly match never.
func TestF142ShouldOpen(t *testing.T) {
	if integrity.ShouldOpen(0, integrity.Params{}) || !integrity.ShouldOpen(1, integrity.Params{}) {
		t.Fatal("default threshold 1")
	}
	if integrity.ShouldOpen(2, integrity.Params{ReviewMinScore: 3}) || !integrity.ShouldOpen(3, integrity.Params{ReviewMinScore: 3}) {
		t.Fatal("threshold 3")
	}
	m := integrity.Match{Status: "completed", HasResult: true, Ranked: true}
	if !m.Reviewable() {
		t.Fatal("ranked match reviewable")
	}
	m.IsBot = true
	if m.Reviewable() {
		t.Fatal("bot match reviewable")
	}
	if err := integrity.CheckReason("cheating"); !errors.Is(err, integrity.ErrReason) || integrity.CheckReason("win_trading") != nil {
		t.Fatal("closed reason list")
	}
}
