//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/presentation/devtool"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/chatid"
)

// T038 (F115 quickstart §1): the dev party of cmd/devtool goes through the gameplay channel use case — deterministic
// channel id, only projected students become members (a staff id is refused with ErrMissingMembers), the members chat
// through the normal send path, opening again changes nothing, closing makes the channel read-only with purge_after.
// Nothing of it writes the chat tables by hand.
func TestDevtoolParty(t *testing.T) {
	c := setupChat(t, chatOpts{})
	ctx := context.Background()
	an, binh := c.student(c.tenantA, c.schoolA), c.student(c.tenantA, c.schoolA2)
	p := devtool.Party{H: c.gameplay().H, Now: c.clock.Now}
	party := uuid.New()
	ch := chatid.Party(party)

	o, err := p.Open(ctx, c.tenantA, nil, party, []uuid.UUID{an.id, binh.id, an.id})
	if err != nil || o.ChannelID != ch || len(o.Members) != 2 {
		t.Fatalf("open: %+v, %v", o, err)
	}
	if n := c.count(`SELECT count(*) FROM chat.channels WHERE channel_id = $1 AND channel_type = 'party' AND is_gameplay AND status = 'open'`, ch); n != 1 {
		t.Fatalf("party channel: %d", n)
	}
	if r := c.sendWS(an, "conn-an", ch, "xin chao"); !r.OK {
		t.Fatalf("send of a member: %+v", r.Problem)
	}
	// Idempotent: opening the same party again adds nobody twice.
	if _, err := p.Open(ctx, c.tenantA, nil, party, []uuid.UUID{an.id, binh.id}); err != nil || c.activeMembers(ch) != 2 {
		t.Fatalf("reopen: %v, %d active", err, c.activeMembers(ch))
	}
	// A non-student (no ref.students row: staff, other tenant) never becomes a member.
	other := uuid.New()
	o2, err := p.Open(ctx, c.tenantA, nil, uuid.New(), []uuid.UUID{an.id, other})
	if !errors.Is(err, devtool.ErrMissingMembers) || len(o2.Members) != 1 {
		t.Fatalf("staff member: %+v, %v", o2, err)
	}
	if _, err := p.Open(ctx, c.tenantA, nil, uuid.New(), []uuid.UUID{an.id}); err == nil {
		t.Fatal("a party of one accepted")
	}
	if err := p.Close(ctx, c.tenantA, party); err != nil {
		t.Fatalf("close: %v", err)
	}
	if n := c.count(`SELECT count(*) FROM chat.channels WHERE channel_id = $1 AND status = 'closed' AND purge_after IS NOT NULL`, ch); n != 1 {
		t.Fatalf("closed channel: %d", n)
	}
	if r := c.sendWS(binh, "conn-binh", ch, "con o day"); r.OK {
		t.Fatal("send in a closed party accepted")
	}
}
