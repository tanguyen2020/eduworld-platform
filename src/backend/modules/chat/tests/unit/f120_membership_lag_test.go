package unit

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/chat/internal/presentation/consumer"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// fakeFreezer is a TEST DOUBLE of consumer.DirectFreezer (R17).
type fakeFreezer struct{ err error }

func (f fakeFreezer) SetDirectFrozen(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, bool) (bool, error) {
	return true, f.err
}

// F120 T052: chat.membership observes occurred_at → applied (eduworld_chat_membership_sync_lag_seconds) for each event
// applied, never for a failed one (the redelivery observes it).
func TestMembershipSyncLag(t *testing.T) {
	tenant := uuid.New()
	now := time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC)
	payload, _ := json.Marshal(map[string]any{"tenant_id": tenant, "blocker_id": uuid.New(), "blocked_id": uuid.New()})
	e := outbox.Envelope{EventID: uuid.New(), EventType: "user.blocked", OccurredAt: now.Add(-3 * time.Second), TenantID: &tenant,
		Payload: payload}
	var got []time.Duration
	m := consumer.Membership{H: fakeFreezer{}, Lag: func(d time.Duration) { got = append(got, d) }, Now: func() time.Time { return now }}
	if err := m.Handle(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != 3*time.Second {
		t.Fatalf("lag: %v", got)
	}
	m.H = fakeFreezer{err: errors.New("db down")}
	if err := m.Handle(context.Background(), e); err == nil {
		t.Fatal("error swallowed")
	}
	if len(got) != 1 {
		t.Fatalf("lag observed for a failed event: %v", got)
	}
}
