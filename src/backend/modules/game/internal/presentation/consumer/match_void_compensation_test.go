package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// compensator is a TEST DOUBLE of command.MatchVoidCompensation (R17): it records the inputs.
type compensator struct {
	calls []command.MatchVoided
}

func (c *compensator) Compensate(_ context.Context, _ uuid.UUID, in command.MatchVoided) error {
	c.calls = append(c.calls, in)
	return nil
}

func voidedEnvelope(t *testing.T, tenant *uuid.UUID, payload map[string]any) outbox.Envelope {
	t.Helper()
	b, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return outbox.Envelope{EventID: uuid.New(), EventType: "match.voided", SchemaVersion: 1, Producer: "competition", TenantID: tenant, Payload: b}
}

// F142-AC-21: only the participants of the envelope tenant are compensated, each once; a null completed_event_id stays
// nil (no point compensation); a platform event or a payload without participants is rejected (DLQ, never retried).
func TestMatchVoidCompensationConsumer(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	s1, s2, s3 := uuid.New(), uuid.New(), uuid.New()
	completed := uuid.New()
	payload := map[string]any{"void_id": uuid.New(), "match_id": uuid.New(), "completed_event_id": completed, "participants": []any{
		map[string]any{"student_id": s1, "tenant_id": a, "school_id": uuid.New()},
		map[string]any{"student_id": s2, "tenant_id": b, "school_id": uuid.New()},
		map[string]any{"student_id": s3, "tenant_id": a, "school_id": uuid.New()},
		map[string]any{"student_id": s1, "tenant_id": a, "school_id": uuid.New()}}}
	fake := &compensator{}
	c := MatchVoidCompensation{Compensator: fake}
	env := voidedEnvelope(t, &a, payload)
	if err := c.Handle(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(fake.calls) != 1 || !slices.Equal(fake.calls[0].Students, []uuid.UUID{s1, s3}) || fake.calls[0].EventID != env.EventID ||
		fake.calls[0].CompletedEventID == nil || *fake.calls[0].CompletedEventID != completed {
		t.Fatalf("input: %+v", fake.calls)
	}
	payload["completed_event_id"] = nil
	if err := c.Handle(context.Background(), voidedEnvelope(t, &b, payload)); err != nil {
		t.Fatal(err)
	}
	if len(fake.calls) != 2 || !slices.Equal(fake.calls[1].Students, []uuid.UUID{s2}) || fake.calls[1].CompletedEventID != nil {
		t.Fatalf("tenant B input: %+v", fake.calls[1:])
	}
	if err := c.Handle(context.Background(), voidedEnvelope(t, nil, payload)); err == nil || !errors.Is(err, outbox.ErrPermanent) {
		t.Fatalf("platform event: %v", err)
	}
	payload["participants"] = []any{}
	if err := c.Handle(context.Background(), voidedEnvelope(t, &a, payload)); err == nil || !errors.Is(err, outbox.ErrPermanent) {
		t.Fatalf("no participants: %v", err)
	}
	other := uuid.New()
	payload["participants"] = []any{map[string]any{"student_id": s2, "tenant_id": b, "school_id": uuid.New()}}
	if err := c.Handle(context.Background(), voidedEnvelope(t, &other, payload)); err != nil || len(fake.calls) != 2 {
		t.Fatalf("no participant of the tenant: %v %d", err, len(fake.calls))
	}
}
