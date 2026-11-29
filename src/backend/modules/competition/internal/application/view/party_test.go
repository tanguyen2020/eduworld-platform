package view_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/view"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/party"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/chatid"
)

// F101 T040 (F117-AC-01, F119): the Party of getMyParty/getParty and the party.state.snapshot payload carry chat_channel_id —
// the deterministic id of the party channel the chat module opens (pkg/chatid: UUIDv5 of "party:<party_id>"), so the client
// opens the party chat without asking module chat (R13, R29).
func TestPartyChatChannelID(t *testing.T) {
	id := uuid.MustParse("0193b0a0-0000-7000-8000-000000000101")
	now := time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)
	p := party.Party{ID: id, Name: "Nhom", LeaderID: uuid.New(), Type: "friend", Visibility: "private", InvitationPolicy: "leader_only",
		MaxMembers: 4, Status: "open", CreatedAt: now, UpdatedAt: now}
	want := uuid.NewSHA1(chatid.Namespace, []byte("party:"+id.String())) // same vector as the chat module (pkg/chatid test)
	v := view.NewParty(p, nil, nil)
	if got, ok := v.Body()["chat_channel_id"].(uuid.UUID); !ok || got != want || got != chatid.Party(id) {
		t.Fatalf("Party.chat_channel_id = %v, want %s", v.Body()["chat_channel_id"], want)
	}
	if got, ok := v.Snapshot()["chat_channel_id"].(string); !ok || got != want.String() {
		t.Fatalf("party.state.snapshot chat_channel_id = %v, want %s", v.Snapshot()["chat_channel_id"], want)
	}
}
