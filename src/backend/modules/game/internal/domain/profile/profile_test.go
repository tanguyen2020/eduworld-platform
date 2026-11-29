package profile

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// F136-AC-33: NicknameResetPending is set by a reset and cleared when the student chooses a nickname again; a first
// nickname and a profile that never had one are not "reset".
func TestNicknameResetPending(t *testing.T) {
	p := New(uuid.New(), uuid.New(), uuid.New(), time.Now())
	if _, changed := p.ResetNickname(); changed || p.NicknameResetPending {
		t.Fatal("reset of a profile without nickname marked it pending")
	}
	if c := p.SetNickname("Cú Mèo"); c.Reason != ReasonInitial || p.NicknameResetPending {
		t.Fatalf("first nickname: %+v pending %v", c, p.NicknameResetPending)
	}
	if old, changed := p.ResetNickname(); !changed || *old != "Cú Mèo" || !p.NicknameResetPending || p.Nickname != nil || !p.NeedsSetup() {
		t.Fatalf("reset: pending %v nickname %v", p.NicknameResetPending, p.Nickname)
	}
	if c := p.SetNickname("Sao Băng"); c.Reason != ReasonInitial || p.NicknameResetPending {
		t.Fatalf("chosen again: %+v pending %v", c, p.NicknameResetPending)
	}
}
