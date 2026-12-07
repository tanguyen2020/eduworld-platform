package contract

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/hub"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/presentation/consumer"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// fakeRefs is a TEST DOUBLE of port.ProjectionWriter (R17): it records which projection each event reached.
type fakeRefs struct{ calls []string }

func (f *fakeRefs) OwnerTenant(context.Context, string, uuid.UUID) (*uuid.UUID, error) {
	return nil, nil
}
func (f *fakeRefs) Tenant(context.Context, uuid.UUID, *string, string, string, *bool, []byte, int64) (bool, error) {
	f.calls = append(f.calls, "tenant")
	return true, nil
}
func (f *fakeRefs) Student(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, *int, *string, int64) (bool, error) {
	f.calls = append(f.calls, "student")
	return true, nil
}
func (f *fakeRefs) StudentStatus(context.Context, uuid.UUID, *uuid.UUID, string) (bool, error) {
	f.calls = append(f.calls, "status")
	return true, nil
}
func (f *fakeRefs) StudentDeleted(context.Context, uuid.UUID, uuid.UUID, bool, time.Time) (bool, error) {
	f.calls = append(f.calls, "deleted")
	return true, nil
}
func (f *fakeRefs) PlayerProfile(context.Context, uuid.UUID, uuid.UUID, *string, int, []byte, int64) (bool, error) {
	f.calls = append(f.calls, "profile")
	return true, nil
}
func (f *fakeRefs) PlayerLevel(context.Context, uuid.UUID, uuid.UUID, int) (bool, error) {
	f.calls = append(f.calls, "level")
	return true, nil
}

func (f *fakeRefs) Friendship(_ context.Context, _, _, _ uuid.UUID, active bool, _ int64) (bool, error) {
	f.calls = append(f.calls, map[bool]string{true: "friend+", false: "friend-"}[active])
	return true, nil
}
func (f *fakeRefs) Block(_ context.Context, _, _, _ uuid.UUID, active bool, _ int64) (bool, error) {
	f.calls = append(f.calls, map[bool]string{true: "block+", false: "block-"}[active])
	return true, nil
}

func (f *fakeRefs) Placement(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, int, bool, int64) (bool, error) {
	f.calls = append(f.calls, "placement")
	return true, nil
}

func (f *fakeRefs) School(context.Context, uuid.UUID, uuid.UUID, string, []byte, int64) (bool, error) {
	f.calls = append(f.calls, "school")
	return true, nil
}

// fakeHub is a TEST DOUBLE of the hub side of the consumers (R17).
type fakeHub struct{ removed []uuid.UUID }

func (h *fakeHub) ProfileChanged(context.Context, uuid.UUID, hub.PublicPlayer) error { return nil }
func (h *fakeHub) RemoveStudent(_ context.Context, user uuid.UUID, _ string) error {
	h.removed = append(h.removed, user)
	return nil
}

// example returns the first example of an event payload schema (owner modules) and its tenant.
func example(t *testing.T, producer, event string) (json.RawMessage, *uuid.UUID) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "..", "specs", "events", "payloads", producer, event+".v1.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Examples []json.RawMessage `json:"examples"`
	}
	if err := json.Unmarshal(b, &s); err != nil || len(s.Examples) == 0 {
		t.Fatalf("%s: no example", event)
	}
	var p struct {
		TenantID *uuid.UUID `json:"tenant_id"`
	}
	_ = json.Unmarshal(s.Examples[0], &p)
	if p.TenantID == nil {
		id := uuid.New()
		p.TenantID = &id
	}
	return s.Examples[0], p.TenantID
}

// T033: the consumers of module competition accept the examples of the payload schemas owned by identity (F010,
// F011, F016) and game (F070), and refuse a payload that breaks them (DLQ at once).
func TestConsumersAcceptOwnerExamples(t *testing.T) {
	refs := &fakeRefs{}
	h := &fakeHub{}
	id := consumer.IdentityProjection{P: command.Projection{Refs: refs}}
	game := consumer.GameProjection{P: command.Projection{Refs: refs}}
	socialP := consumer.SocialProjection{P: command.Projection{Refs: refs}}
	revoked := consumer.HubAccessRevoked{Hub: h}
	cases := []struct {
		producer, event, want string
		handle                func(context.Context, outbox.Envelope) error
	}{
		{"identity", "tenant.created", "tenant", id.Handle},
		{"identity", "tenant.updated", "tenant", id.Handle},
		{"identity", "student.synced", "student", id.Handle},
		{"identity", "user.status_changed", "status", id.Handle},
		{"identity", "student.cleaned_up", "deleted", id.Handle},
		{"identity", "student.restored", "deleted", id.Handle},
		// ADR-0095: student.placement_changed carries school and grade level (owner F010).
		{"identity", "student.placement_changed", "placement", id.Handle},
		{"game", "game_profile.updated", "profile", game.Handle},
		// Delta F102: level.reached (owner F074) keeps ref.player_profiles.level (PartyMember.level).
		{"game", "level.reached", "level", game.Handle},
		// F095 T021: the relation events of module chat (spec F091 A-1).
		{"chat", "friend.added", "friend+", socialP.Handle},
		{"chat", "friend.removed", "friend-", socialP.Handle},
		{"chat", "user.blocked", "block+", socialP.Handle},
		{"chat", "user.unblocked", "block-", socialP.Handle},
	}
	for _, c := range cases {
		payload, tenant := example(t, c.producer, c.event)
		refs.calls = nil
		e := outbox.Envelope{EventID: uuid.New(), EventType: c.event, OccurredAt: time.Now(), TenantID: tenant, Payload: payload}
		if err := c.handle(context.Background(), e); err != nil {
			t.Errorf("%s: %v", c.event, err)
			continue
		}
		if c.want == "" && len(refs.calls) == 0 {
			continue
		}
		if len(refs.calls) != 1 || refs.calls[0] != c.want {
			t.Errorf("%s reached %v, want %s", c.event, refs.calls, c.want)
		}
	}
	payload, tenant := example(t, "identity", "user.access_revoked")
	if err := revoked.Handle(context.Background(), outbox.Envelope{EventType: "user.access_revoked", TenantID: tenant, Payload: payload}); err != nil ||
		len(h.removed) != 1 {
		t.Fatalf("access_revoked: %v %v", err, h.removed)
	}
	bad := outbox.Envelope{EventType: "game_profile.updated", TenantID: tenant, Payload: json.RawMessage(`{"student_id":"x"}`)}
	if err := game.Handle(context.Background(), bad); err == nil || !errors.Is(err, outbox.ErrPermanent) {
		t.Fatalf("invalid payload not refused: %v", err)
	}
	badLevel := outbox.Envelope{EventType: "level.reached", TenantID: tenant, Payload: json.RawMessage(`{"student_id":"` + uuid.NewString() + `","to_level":1}`)}
	if err := game.Handle(context.Background(), badLevel); err == nil || !errors.Is(err, outbox.ErrPermanent) {
		t.Fatalf("invalid level.reached not refused: %v", err)
	}
}

// F095 T021: a relation event breaking the chat schema (pair not normalized, no source_version) goes to the DLQ at once.
func TestSocialProjectionRefusesInvalidPayloads(t *testing.T) {
	refs := &fakeRefs{}
	h := consumer.SocialProjection{P: command.Projection{Refs: refs}}
	tenant := uuid.New()
	lo, hi := "00000000-0000-7000-8000-000000000001", "00000000-0000-7000-8000-000000000002"
	for _, c := range []struct{ typ, payload string }{
		{"friend.added", `{"tenant_id":"` + tenant.String() + `","user_low_id":"` + hi + `","user_high_id":"` + lo + `","source_version":1}`},
		{"user.blocked", `{"tenant_id":"` + tenant.String() + `","blocker_id":"` + lo + `","blocked_id":"` + lo + `","source_version":1}`},
		{"friend.removed", `{"tenant_id":"` + tenant.String() + `","user_low_id":"` + lo + `","user_high_id":"` + hi + `"}`},
		{"user.unblocked", `{"tenant_id":"` + uuid.NewString() + `","blocker_id":"` + lo + `","blocked_id":"` + hi + `","source_version":1}`},
	} {
		e := outbox.Envelope{EventType: c.typ, TenantID: &tenant, OccurredAt: time.Now(), Payload: json.RawMessage(c.payload)}
		if err := h.Handle(context.Background(), e); err == nil || !errors.Is(err, outbox.ErrPermanent) {
			t.Errorf("%s %s: %v", c.typ, c.payload, err)
		}
	}
	if len(refs.calls) != 0 {
		t.Fatalf("invalid payloads reached the projection: %v", refs.calls)
	}
}

// fakeSafety is a TEST DOUBLE of consumer.PartySafety (R17): it records which safety change each event reached.
type fakeSafety struct{ calls []string }

func (f *fakeSafety) Blocked(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (bool, error) {
	f.calls = append(f.calls, "blocked")
	return true, nil
}
func (f *fakeSafety) Sanction(_ context.Context, c command.SanctionChange) (bool, error) {
	call := map[bool]string{true: "sanction+", false: "sanction-"}[c.Active] + c.Type
	if c.Reason != "" {
		call += "/" + c.Reason
	}
	if c.CaseLinked {
		call += "/case"
	}
	f.calls = append(f.calls, call)
	return true, nil
}
func (f *fakeSafety) StudentSynced(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, string) (bool, error) {
	f.calls = append(f.calls, "synced")
	return true, nil
}
func (f *fakeSafety) StatusChanged(context.Context, *uuid.UUID, uuid.UUID, string) (bool, error) {
	f.calls = append(f.calls, "status")
	return true, nil
}
func (f *fakeSafety) CleanedUp(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	f.calls = append(f.calls, "cleaned")
	return true, nil
}

// F100 T037: the party safety consumers accept the examples of the payload schemas of their owners (chat F095,
// identity F010/F016) and the sanction payload of EVENT_DESIGN §4 (schema owner F121, not written yet); invalid
// payloads go to the DLQ at once.
func TestPartySafetyConsumers(t *testing.T) {
	s := &fakeSafety{}
	chat, ident := consumer.PartySafetyChat{S: s}, consumer.PartySafetyIdentity{S: s}
	cases := []struct {
		producer, event, want string
		handle                func(context.Context, outbox.Envelope) error
	}{
		{"chat", "user.blocked", "blocked", chat.Handle},
		{"identity", "student.synced", "synced", ident.Handle},
		{"identity", "student.placement_changed", "synced", ident.Handle}, // ADR-0095
		{"identity", "user.status_changed", "status", ident.Handle},
		{"identity", "student.cleaned_up", "cleaned", ident.Handle},
	}
	for _, c := range cases {
		payload, tenant := example(t, c.producer, c.event)
		s.calls = nil
		e := outbox.Envelope{EventID: uuid.New(), EventType: c.event, OccurredAt: time.Now(), TenantID: tenant, Payload: payload}
		if err := c.handle(context.Background(), e); err != nil {
			t.Errorf("%s: %v", c.event, err)
			continue
		}
		if len(s.calls) != 1 || s.calls[0] != c.want {
			t.Errorf("%s reached %v, want %s", c.event, s.calls, c.want)
		}
	}
	tenant := uuid.New()
	sanction := `{"sanction_id":"` + uuid.NewString() + `","user_id":"` + uuid.NewString() + `","tenant_id":"` + tenant.String() +
		`","case_id":"` + uuid.NewString() + `","sanction_type":"restrict_multiplayer","until":"2026-11-28T03:00:00Z"}`
	for typ, want := range map[string]string{"sanction.applied": "sanction+restrict_multiplayer/case", "sanction.lifted": "sanction-restrict_multiplayer/case"} {
		s.calls = nil
		e := outbox.Envelope{EventID: uuid.New(), EventType: typ, OccurredAt: time.Now(), TenantID: &tenant, Payload: json.RawMessage(sanction)}
		if err := chat.Handle(context.Background(), e); err != nil || len(s.calls) != 1 || s.calls[0] != want {
			t.Errorf("%s: %v %v", typ, err, s.calls)
		}
	}
	for _, bad := range []struct{ typ, payload string }{
		{"user.blocked", `{"tenant_id":"` + tenant.String() + `","blocker_id":"` + tenant.String() + `","blocked_id":"` + tenant.String() + `"}`},
		{"sanction.applied", `{"tenant_id":"` + uuid.NewString() + `","sanction_id":"` + uuid.NewString() + `","user_id":"` + uuid.NewString() + `","sanction_type":"x"}`},
		{"sanction.applied", `{"tenant_id":"` + tenant.String() + `","user_id":"` + uuid.NewString() + `"}`},
	} {
		e := outbox.Envelope{EventType: bad.typ, TenantID: &tenant, OccurredAt: time.Now(), Payload: json.RawMessage(bad.payload)}
		if err := chat.Handle(context.Background(), e); err == nil || !errors.Is(err, outbox.ErrPermanent) {
			t.Errorf("%s %s: %v", bad.typ, bad.payload, err)
		}
	}
	// ADR-0095: a placement without status or of another tenant goes to the DLQ at once.
	for _, bad := range []string{
		`{"student_id":"` + uuid.NewString() + `","tenant_id":"` + tenant.String() + `","school_id":"` + uuid.NewString() + `","grade_level":3}`,
		`{"student_id":"` + uuid.NewString() + `","tenant_id":"` + uuid.NewString() + `","school_id":"` + uuid.NewString() + `","grade_level":3,"status":"active"}`,
	} {
		e := outbox.Envelope{EventType: "student.placement_changed", TenantID: &tenant, OccurredAt: time.Now(), Payload: json.RawMessage(bad)}
		if err := ident.Handle(context.Background(), e); err == nil || !errors.Is(err, outbox.ErrPermanent) {
			t.Errorf("placement %s: %v", bad, err)
		}
	}
}

// ADR-0095: a placement with a grade outside 1–9 or an unknown status goes to the DLQ at once without touching
// ref.students.
func TestIdentityProjectionWithoutClasses(t *testing.T) {
	refs := &fakeRefs{}
	id := consumer.IdentityProjection{P: command.Projection{Refs: refs}}
	tenant := uuid.New()
	for _, bad := range []string{
		`{"student_id":"` + uuid.NewString() + `","tenant_id":"` + tenant.String() + `","school_id":"` + uuid.NewString() + `","grade_level":10,"status":"active","source":"sis","source_version":1}`,
		`{"student_id":"` + uuid.NewString() + `","tenant_id":"` + tenant.String() + `","school_id":"` + uuid.NewString() + `","grade_level":3,"status":"locked","source":"sis","source_version":1}`,
	} {
		e := outbox.Envelope{EventType: "student.placement_changed", TenantID: &tenant, OccurredAt: time.Now(), Payload: json.RawMessage(bad)}
		if err := id.Handle(context.Background(), e); err == nil || !errors.Is(err, outbox.ErrPermanent) {
			t.Errorf("placement %s: %v", bad, err)
		}
	}
	if len(refs.calls) != 0 {
		t.Fatalf("reached the projection: %v", refs.calls)
	}
}

// T043 (F100 ← F121): competition.party_safety_chat reads reason_code of sanction.applied — the fixtures below are first
// validated against the payload schemas of the owner (specs/events/payloads/chat/sanction.*.v1.schema.json, EVENT_DESIGN
// §4.9): the schema examples, the case_hold of a p1 case (mute, scope all, no end, case_id) and its lift.
func TestPartySafetyCaseHold(t *testing.T) {
	root := filepath.Join("..", "..", "..", "..", "..", "..", "specs", "events", "payloads", "chat")
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	schemas := map[string]*jsonschema.Schema{}
	for _, ev := range []string{"sanction.applied", "sanction.lifted"} {
		sch, err := c.Compile(filepath.Join(root, ev+".v1.schema.json"))
		if err != nil {
			t.Fatal(err)
		}
		schemas[ev] = sch
	}
	tenant, user, sanction, caseID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	hold := map[string]any{"tenant_id": tenant, "sanction_id": sanction, "user_id": user, "case_id": caseID, "sanction_type": "mute",
		"scope": "all", "channel_id": nil, "reason_code": "case_hold", "issued_by_kind": "system", "issued_by": nil,
		"starts_at": "2026-12-07T08:30:12.345Z", "until": nil, "source_version": 1765096212345000}
	lift := map[string]any{"tenant_id": tenant, "sanction_id": sanction, "user_id": user, "case_id": caseID, "sanction_type": "mute",
		"lift_reason": "case_resolved", "until": nil, "lifted_at": "2026-12-07T09:30:00.000Z", "source_version": 1765099800000000}
	spam := map[string]any{"tenant_id": tenant, "sanction_id": uuid.New(), "user_id": user, "case_id": nil, "sanction_type": "mute",
		"scope": "all", "reason_code": "auto_spam", "issued_by_kind": "system", "starts_at": "2026-12-07T08:30:12.345Z",
		"until": "2026-12-07T08:40:12.345Z", "source_version": 1765096212345001}
	ex, _ := example(t, "chat", "sanction.applied")
	exLift, _ := example(t, "chat", "sanction.lifted")
	s := &fakeSafety{}
	h := consumer.PartySafetyChat{S: s}
	for _, tc := range []struct {
		event   string
		payload any
		want    string
	}{
		{"sanction.applied", ex, "sanction+restrict_multiplayer/moderation/case"},
		{"sanction.lifted", exLift, "sanction-restrict_multiplayer/case"},
		{"sanction.applied", hold, "sanction+mute/case_hold/case"},
		{"sanction.lifted", lift, "sanction-mute/case"},
		{"sanction.applied", spam, "sanction+mute/auto_spam"},
	} {
		b, err := json.Marshal(tc.payload)
		if err != nil {
			t.Fatal(err)
		}
		var doc any
		if err := json.Unmarshal(b, &doc); err != nil {
			t.Fatal(err)
		}
		if err := schemas[tc.event].Validate(doc); err != nil {
			t.Fatalf("%s fixture breaks the owner schema: %v", tc.event, err)
		}
		var p struct {
			TenantID uuid.UUID `json:"tenant_id"`
		}
		_ = json.Unmarshal(b, &p)
		s.calls = nil
		e := outbox.Envelope{EventID: uuid.New(), EventType: tc.event, OccurredAt: time.Now(), TenantID: &p.TenantID, Payload: b}
		if err := h.Handle(context.Background(), e); err != nil || len(s.calls) != 1 || s.calls[0] != tc.want {
			t.Errorf("%s: %v %v, want %s", tc.event, err, s.calls, tc.want)
		}
	}
	// A reason_code longer than the schema allows goes to the DLQ at once.
	bad := map[string]any{"tenant_id": tenant, "sanction_id": uuid.New(), "user_id": user, "sanction_type": "mute",
		"reason_code": strings.Repeat("x", 65)}
	b, _ := json.Marshal(bad)
	e := outbox.Envelope{EventID: uuid.New(), EventType: "sanction.applied", OccurredAt: time.Now(), TenantID: &tenant, Payload: b}
	if err := h.Handle(context.Background(), e); err == nil || !errors.Is(err, outbox.ErrPermanent) {
		t.Fatalf("long reason_code: %v", err)
	}
}
