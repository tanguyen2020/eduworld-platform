package chatjoin

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/chatid"
	rt "github.com/tanguyen2020/eduworld-platform/src/backend/pkg/realtime"
)

var (
	tenant = uuid.MustParse("0193a5f4-6c1e-7b2a-9d1f-000000000001")
	party  = uuid.MustParse("0193a5f4-6c1e-7b2a-9d1f-0000000000a1")
	match  = uuid.MustParse("0193a5f4-6c1e-7b2a-9d1f-0000000000c1")
	an     = uuid.MustParse("0193a5f4-6c1e-7b2a-9d1f-000000000005")
	binh   = uuid.MustParse("0193a5f4-6c1e-7b2a-9d1f-000000000006")
)

// event builds the outbox envelope of module chat (pkg/outbox Envelope fields read by the gateway).
func event(t *testing.T, typ string, envTenant *uuid.UUID, payload map[string]any) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{"event_id": uuid.NewString(), "event_type": typ, "schema_version": 1,
		"producer": "chat/gameplay", "tenant_id": envTenant, "payload": payload})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func opened(channel uuid.UUID, typ string, scope map[string]string, members ...uuid.UUID) map[string]any {
	if members == nil {
		members = []uuid.UUID{} // module chat always sends an array (possibly empty)
	}
	return map[string]any{"channel_id": channel, "channel_type": typ, "tenant_id": tenant, "scope_ref": scope,
		"member_ids": members, "opened_at": "2026-11-21T03:00:01Z"}
}

// The example of the schema (party) and the match/team ids parse; members are deduplicated.
func TestParseValid(t *testing.T) {
	for _, c := range []struct {
		name  string
		data  map[string]any
		event string
		id    uuid.UUID
	}{
		{"party", opened(chatid.Party(party), "party", map[string]string{"party_id": party.String()}, an, binh, an), EventOpened, chatid.Party(party)},
		{"match", opened(chatid.Match(match), "match", map[string]string{"match_id": match.String()}, an), EventOpened, chatid.Match(match)},
		{"team1", opened(chatid.Team(match, 1), "team", map[string]string{"match_id": match.String(), "team_no": "1"}), EventOpened, chatid.Team(match, 1)},
		{"closed", map[string]any{"channel_id": chatid.Match(match), "channel_type": "match", "tenant_id": tenant,
			"scope_ref": map[string]string{"match_id": match.String()}, "closed_at": "2026-11-21T08:04:10Z",
			"purge_after": "2026-11-28T08:04:10Z"}, EventClosed, chatid.Match(match)},
	} {
		t.Run(c.name, func(t *testing.T) {
			ch, err := Parse(event(t, c.event, &tenant, c.data))
			if err != nil {
				t.Fatal(err)
			}
			if ch.ChannelID != c.id || ch.TenantID != tenant || ch.Event() != c.event || ch.Topic() != rt.ChatFanoutChannel(c.id.String()) {
				t.Fatalf("%+v", ch)
			}
			if c.name == "party" && (len(ch.Members) != 2 || !ch.Joins(tenant, an) || !ch.Joins(tenant, binh)) {
				t.Fatalf("members %v", ch.Members)
			}
			if c.event == EventClosed && (ch.Opened || ch.Joins(tenant, an)) {
				t.Fatal("a closed channel joins nobody")
			}
		})
	}
}

// Joins needs the tenant of the event: a member id under another tenant's ticket is never joined (R8).
func TestJoinsTenantScope(t *testing.T) {
	ch, err := Parse(event(t, EventOpened, &tenant, opened(chatid.Party(party), "party", map[string]string{"party_id": party.String()}, an)))
	if err != nil {
		t.Fatal(err)
	}
	if !ch.Joins(tenant, an) || ch.Joins(uuid.New(), an) || ch.Joins(tenant, binh) {
		t.Fatal("Joins must hold only for a listed member of the event tenant")
	}
}

// Everything the gateway cannot trust is refused before any subscription.
func TestParseInvalid(t *testing.T) {
	other := uuid.New()
	members := make([]uuid.UUID, MaxMembers+1)
	for i := range members {
		members[i] = uuid.New()
	}
	partyScope := map[string]string{"party_id": party.String()}
	cases := map[string][]byte{
		"not json":       []byte("{"),
		"other event":    event(t, "chat.message_created", &tenant, opened(chatid.Party(party), "party", partyScope, an)),
		"no env tenant":  event(t, EventOpened, nil, opened(chatid.Party(party), "party", partyScope, an)),
		"tenant differs": event(t, EventOpened, &other, opened(chatid.Party(party), "party", partyScope, an)),
		// a direct/world channel id (or any id not derived from the scope) is never auto-joined
		"foreign channel": event(t, EventOpened, &tenant, opened(uuid.New(), "party", partyScope, an)),
		"scope mismatch":  event(t, EventOpened, &tenant, opened(chatid.Party(party), "match", map[string]string{"match_id": party.String()}, an)),
		"unknown type":    event(t, EventOpened, &tenant, opened(chatid.Party(party), "direct", partyScope, an)),
		"team no":         event(t, EventOpened, &tenant, opened(chatid.Team(match, 0), "team", map[string]string{"match_id": match.String(), "team_no": "00"}, an)),
		"team 2":          event(t, EventOpened, &tenant, opened(chatid.Team(match, 2), "team", map[string]string{"match_id": match.String(), "team_no": "2"}, an)),
		"extra scope":     event(t, EventOpened, &tenant, opened(chatid.Party(party), "party", map[string]string{"party_id": party.String(), "match_id": match.String()}, an)),
		"nil member":      event(t, EventOpened, &tenant, opened(chatid.Party(party), "party", partyScope, uuid.Nil)),
		"too many":        event(t, EventOpened, &tenant, opened(chatid.Party(party), "party", partyScope, members...)),
		"no members":      event(t, EventOpened, &tenant, map[string]any{"channel_id": chatid.Party(party), "channel_type": "party", "tenant_id": tenant, "scope_ref": partyScope}),
	}
	for name, data := range cases {
		if _, err := Parse(data); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err = %v, want ErrInvalid", name, err)
		}
	}
}

// The consumer reads exactly the two subjects of the outbox relay of module chat in EVT_CHAT.
func TestSubjects(t *testing.T) {
	if Stream != "EVT_CHAT" || len(Subjects) != 2 || Subjects[0] != "ew.evt.chat.chat.channel_opened" ||
		Subjects[1] != "ew.evt.chat.chat.channel_closed" {
		t.Fatalf("%s %v", Stream, Subjects)
	}
}
