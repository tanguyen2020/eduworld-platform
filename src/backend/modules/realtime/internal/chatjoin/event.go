// Package chatjoin subscribes the connected members of a gameplay chat channel (match, team, party) without a client
// command (F090 T043, F117-AC-04, ADR-0020 §6, REALTIME_ARCHITECTURE §5.0): module chat publishes chat.channel_opened
// (on creation and on every membership change, member_ids = the active members) and chat.channel_closed through its
// outbox into EVT_CHAT; every gateway node reads them with an ordered consumer (deliver-new), keeps a Valkey index
// (ew:gateway:rt:chat:*) so a member who connects later is joined at the handshake, and applies the change to its local
// connections. The gateway decides nothing about membership: the event of module chat (owner) is the grant, as a
// reply.subscribe is for chat.channel.join (F090-AC-19); the tenant of the connection (ticket) must be the tenant of the
// event (R8). No content, no nickname (R14, R16).
package chatjoin

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/chatid"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/natsx"
	rt "github.com/tanguyen2020/eduworld-platform/src/backend/pkg/realtime"
)

// Event types of module chat (specs/events/payloads/chat/chat.channel_{opened,closed}.v1.schema.json).
const (
	EventOpened = "chat.channel_opened"
	EventClosed = "chat.channel_closed"
	// MaxMembers is maxItems of member_ids (a match has at most 40 players).
	MaxMembers = 40
)

// Stream and subjects consumed by the gateway (EVENT_DESIGN §3.1: ew.evt.<module>.<event_type>).
var (
	Stream   = natsx.EventStream("chat")
	Subjects = []string{natsx.EventSubject("chat", EventOpened), natsx.EventSubject("chat", EventClosed)}
)

// ErrInvalid is returned for an event the gateway does not apply (malformed, unknown type, channel id that is not the
// deterministic id of its scope, tenant of the envelope different from the payload, too many members).
var ErrInvalid = errors.New("chatjoin: invalid event")

// Change is one validated channel event.
type Change struct {
	Opened    bool // chat.channel_opened; false: chat.channel_closed
	ChannelID uuid.UUID
	Type      string // match | team | party
	TenantID  uuid.UUID
	Members   []uuid.UUID // active members (opened only), without duplicates
}

// Event returns the event type of c.
func (c Change) Event() string {
	if c.Opened {
		return EventOpened
	}
	return EventClosed
}

// Topic is the fan-out channel of the chat channel (ew:chat:fanout:<channel_id>).
func (c Change) Topic() string { return rt.ChatFanoutChannel(c.ChannelID.String()) }

// Joins reports whether the connection of user in tenant must hold the topic after c.
func (c Change) Joins(tenant, user uuid.UUID) bool {
	return c.Opened && tenant == c.TenantID && slices.Contains(c.Members, user)
}

type envelope struct {
	EventType string          `json:"event_type"`
	TenantID  *uuid.UUID      `json:"tenant_id"`
	Payload   json.RawMessage `json:"payload"`
}

type payload struct {
	ChannelID   uuid.UUID   `json:"channel_id"`
	ChannelType string      `json:"channel_type"`
	TenantID    uuid.UUID   `json:"tenant_id"`
	MemberIDs   []uuid.UUID `json:"member_ids"`
	ScopeRef    struct {
		MatchID *uuid.UUID `json:"match_id"`
		PartyID *uuid.UUID `json:"party_id"`
		TeamNo  *string    `json:"team_no"`
	} `json:"scope_ref"`
}

// Parse validates the event envelope of module chat and returns the change.
func Parse(data []byte) (Change, error) {
	var e envelope
	if err := json.Unmarshal(data, &e); err != nil {
		return Change{}, ErrInvalid
	}
	if e.EventType != EventOpened && e.EventType != EventClosed {
		return Change{}, ErrInvalid
	}
	var p payload
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return Change{}, ErrInvalid
	}
	if p.TenantID == uuid.Nil || e.TenantID == nil || *e.TenantID != p.TenantID || p.ChannelID == uuid.Nil {
		return Change{}, ErrInvalid
	}
	want, ok := scopeID(p)
	if !ok || want != p.ChannelID { // only the deterministic id of a gameplay scope (pkg/chatid), never another channel
		return Change{}, ErrInvalid
	}
	c := Change{Opened: e.EventType == EventOpened, ChannelID: p.ChannelID, Type: p.ChannelType, TenantID: p.TenantID}
	if c.Opened {
		if p.MemberIDs == nil || len(p.MemberIDs) > MaxMembers {
			return Change{}, ErrInvalid
		}
		c.Members = make([]uuid.UUID, 0, len(p.MemberIDs))
		for _, m := range p.MemberIDs {
			if m == uuid.Nil {
				return Change{}, ErrInvalid
			}
			if !slices.Contains(c.Members, m) {
				c.Members = append(c.Members, m)
			}
		}
	}
	return c, nil
}

// scopeID recomputes the channel id from channel_type and scope_ref (F117 research R1).
func scopeID(p payload) (uuid.UUID, bool) {
	s := p.ScopeRef
	switch p.ChannelType {
	case chatid.KindParty:
		if s.PartyID == nil || s.MatchID != nil || s.TeamNo != nil {
			return uuid.Nil, false
		}
		return chatid.Party(*s.PartyID), true
	case chatid.KindMatch:
		if s.MatchID == nil || s.PartyID != nil || s.TeamNo != nil {
			return uuid.Nil, false
		}
		return chatid.Match(*s.MatchID), true
	case chatid.KindTeam:
		if s.MatchID == nil || s.PartyID != nil || s.TeamNo == nil {
			return uuid.Nil, false
		}
		n, err := strconv.Atoi(*s.TeamNo)
		if err != nil || (n != 0 && n != 1) || *s.TeamNo != strconv.Itoa(n) {
			return uuid.Nil, false
		}
		return chatid.Team(*s.MatchID, n), true
	}
	return uuid.Nil, false
}
