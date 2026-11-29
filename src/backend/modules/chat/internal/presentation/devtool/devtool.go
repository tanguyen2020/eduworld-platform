// Package devtool holds the developer commands of module chat used by the quickstarts on a local compose stack
// (F115 quickstart §1, T038): open a party channel for given students and close it again. It is not a public API and
// is never served by a binary: only cmd/devtool calls it, after Guard accepted EW_ENV=local.
//
// The party channel goes through the real use case of the always-on gameplay channels (command.Gameplay.ApplyParty,
// F117) exactly as the consumer chat.gameplay_channels applies party.created / party.member_joined /
// party.disbanded: deterministic channel id (pkg/chatid), only active projected students of the tenant become members
// (staff never, ADR-0031), audit and chat.channel_opened / chat.channel_closed in the outbox, purge_after fixed at
// closing. Nothing writes the chat tables directly, nothing sends a message and the moderation pipeline is untouched
// (AGENTS R15, R25): messages are sent afterwards by real game clients through the gateway.
package devtool

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/chatid"
)

// ErrNotLocal: the tool refuses any environment but a developer stack.
var ErrNotLocal = errors.New("devtool: refused, EW_ENV must be local")

// ErrMissingMembers: some students were not added (not an active projected student of the tenant yet, or staff).
var ErrMissingMembers = errors.New("devtool: some students are not members")

// Guard accepts only EW_ENV=local (case and blanks ignored); dev, staging and production are refused.
func Guard(env string) error {
	if strings.ToLower(strings.TrimSpace(env)) != "local" {
		return fmt.Errorf("%w (got %q)", ErrNotLocal, env)
	}
	return nil
}

// Distinct drops repeated and nil ids, keeping the first occurrence order.
func Distinct(ids []uuid.UUID) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if id != uuid.Nil && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// Groups splits members into parties of size (≤ 0: one party); a single leftover joins the previous party, and fewer
// than two members make no party.
func Groups(members []uuid.UUID, size int) [][]uuid.UUID {
	if len(members) < 2 {
		return nil
	}
	if size <= 1 || size >= len(members) {
		return [][]uuid.UUID{members}
	}
	var out [][]uuid.UUID
	for i := 0; i < len(members); i += size {
		out = append(out, members[i:min(i+size, len(members))])
	}
	if last := out[len(out)-1]; len(last) == 1 {
		out = out[:len(out)-1]
		out[len(out)-1] = members[len(members)-size-1:]
	}
	return out
}

// Party opens and closes dev party channels through the gameplay channel use case.
type Party struct {
	H   command.Gameplay
	Now func() time.Time
}

func (p Party) now() time.Time {
	if p.Now != nil {
		return p.Now().UTC()
	}
	return time.Now().UTC()
}

// Opened is the result of Open.
type Opened struct {
	PartyID   uuid.UUID   `json:"party_id"`
	ChannelID uuid.UUID   `json:"channel_id"`
	Members   []uuid.UUID `json:"member_ids"`
}

// Open applies party.created (first member, leader) then party.member_joined for the others to party, in tenant
// (school: the leader's school, nil for a party across schools), and returns the active members read back. Students
// that did not become members (not projected yet, staff, another tenant) make ErrMissingMembers.
func (p Party) Open(ctx context.Context, tenant uuid.UUID, school *uuid.UUID, party uuid.UUID, members []uuid.UUID) (Opened, error) {
	members = Distinct(members)
	if tenant == uuid.Nil || party == uuid.Nil || len(members) < 2 {
		return Opened{}, errors.New("devtool: a party needs a tenant, an id and at least two students")
	}
	at := p.now()
	for i, m := range members {
		c := command.PartyChange{TenantID: tenant, PartyID: party, SchoolID: school, StudentID: m, Join: true, Version: int64(i), At: at,
			Leader: i == 0}
		if err := p.H.ApplyParty(ctx, c); err != nil {
			return Opened{}, fmt.Errorf("devtool: party member %d: %w", i+1, err)
		}
	}
	ch := chatid.Party(party)
	active, err := p.active(ctx, tenant, ch)
	if err != nil {
		return Opened{}, err
	}
	out := Opened{PartyID: party, ChannelID: ch, Members: active}
	for _, m := range members {
		if !slices.Contains(active, m) {
			return out, fmt.Errorf("%w: %d of %d added (run make seed-check / wait for the projection)", ErrMissingMembers, len(active), len(members))
		}
	}
	return out, nil
}

// Close applies party.disbanded: the channel becomes read-only with purge_after from the tenant retention.
func (p Party) Close(ctx context.Context, tenant, party uuid.UUID) error {
	if tenant == uuid.Nil || party == uuid.Nil {
		return errors.New("devtool: closing needs a tenant and a party id")
	}
	return p.H.ApplyParty(ctx, command.PartyChange{TenantID: tenant, PartyID: party, Disband: true, Version: 1 << 30, At: p.now()})
}

func (p Party) active(ctx context.Context, tenant, ch uuid.UUID) ([]uuid.UUID, error) {
	sc, err := authz.EventScope(tenant)
	if err != nil {
		return nil, err
	}
	var out []uuid.UUID
	err = p.H.UoW.InTenantTx(ctx, sc, func(ctx context.Context) error {
		var err error
		out, err = p.H.Gameplay.ActiveMembers(ctx, tenant, ch)
		return err
	})
	return out, err
}
