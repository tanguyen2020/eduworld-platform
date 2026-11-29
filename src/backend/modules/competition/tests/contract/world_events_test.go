package contract

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/domain/hub"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/presentation/consumer"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// fakeWorld is a TEST DOUBLE of port.WorldProjectionWriter (R17): it records the projected areas and unlocks.
type fakeWorld struct {
	calls []string
	area  hub.Area
}

func (f *fakeWorld) WorldArea(_ context.Context, a hub.Area, _ int64) (bool, error) {
	f.calls, f.area = append(f.calls, "area"), a
	return true, nil
}
func (f *fakeWorld) WorldAreaInactive(context.Context, string, int64) (bool, error) {
	f.calls = append(f.calls, "inactive")
	return true, nil
}
func (f *fakeWorld) AreaUnlocked(context.Context, uuid.UUID, uuid.UUID, string, time.Time) (bool, error) {
	f.calls = append(f.calls, "unlock")
	return true, nil
}

// F091 T035: competition.projection_world accepts the examples of the game payload schemas (owner F071): the
// world_area example of content.published reaches ref.world_areas with its runtime data, the quest examples of
// content.rolled_back/unpublished are ignored, world.area_unlocked reaches ref.area_unlocks; payloads breaking the
// schema (or a tenant on platform content) are dead-lettered at once.
func TestWorldProjectionAcceptsGameExamples(t *testing.T) {
	f := &fakeWorld{}
	h := consumer.WorldProjection{P: command.WorldProjection{Refs: f}}
	handle := func(typ string, tenant *uuid.UUID, payload json.RawMessage) error {
		return h.Handle(context.Background(), outbox.Envelope{EventID: uuid.New(), EventType: typ, OccurredAt: time.Now(), TenantID: tenant, Payload: payload})
	}
	for _, c := range []struct{ event, want string }{
		{"content.published", "area"}, {"content.rolled_back", ""}, {"content.unpublished", ""}, {"world.area_unlocked", "unlock"},
	} {
		payload, tenant := example(t, "game", c.event)
		if c.event != "world.area_unlocked" {
			tenant = nil // platform content: the example's tenant_id is null
		}
		f.calls = nil
		if err := handle(c.event, tenant, payload); err != nil {
			t.Errorf("%s: %v", c.event, err)
			continue
		}
		if (c.want == "" && len(f.calls) != 0) || (c.want != "" && (len(f.calls) != 1 || f.calls[0] != c.want)) {
			t.Errorf("%s reached %v, want %q", c.event, f.calls, c.want)
		}
	}
	payload, _ := example(t, "game", "content.published")
	f.calls = nil
	if err := handle("content.published", nil, payload); err != nil || f.area.ID != "main_hub" || f.area.Capacity != 40 ||
		f.area.MaxSpeedMPS != 7 || f.area.Spawn("") != (hub.Vec3{0, 0, 0}) || len(f.area.Bands) != 4 || !f.area.Active || f.area.Max != (hub.Vec3{50, 30, 50}) {
		t.Fatalf("main_hub example projected as %+v (%v)", f.area, err)
	}

	tenant := uuid.New()
	var m map[string]any
	_ = json.Unmarshal(payload, &m)
	with := func(edit func(w map[string]any)) json.RawMessage {
		c := map[string]any{}
		b, _ := json.Marshal(m)
		_ = json.Unmarshal(b, &c)
		edit(c)
		out, _ := json.Marshal(c)
		return out
	}
	f.calls = nil
	for name, c := range map[string]struct {
		tenant  *uuid.UUID
		payload json.RawMessage
	}{
		"tenant on platform content": {&tenant, payload},
		"no world_area block":        {nil, with(func(c map[string]any) { delete(c, "world_area") })},
		"area_id ≠ item_id":          {nil, with(func(c map[string]any) { c["item_id"] = "social_zone" })},
		"capacity 0":                 {nil, with(func(c map[string]any) { c["world_area"].(map[string]any)["capacity"] = 0 })},
		"bounds of 2 values": {nil, with(func(c map[string]any) {
			c["world_area"].(map[string]any)["bounds"] = map[string]any{"min": []int{0, 0}, "max": []int{1, 1}}
		})},
		"unknown grade band": {nil, with(func(c map[string]any) { c["world_area"].(map[string]any)["allowed_grade_bands"] = []string{"g10_12"} })},
		"status draft":       {nil, with(func(c map[string]any) { c["world_area"].(map[string]any)["status"] = "draft" })},
		"no released_at":     {nil, with(func(c map[string]any) { delete(c, "released_at") })},
	} {
		if err := handle("content.published", c.tenant, c.payload); !errors.Is(err, outbox.ErrPermanent) {
			t.Errorf("%s: %v, want permanent", name, err)
		}
	}
	if err := handle("world.area_unlocked", &tenant, json.RawMessage(`{"student_id":"`+uuid.NewString()+`","area_id":"Bad Area","unlocked_at":"2026-11-21T01:00:00Z"}`)); !errors.Is(err, outbox.ErrPermanent) {
		t.Errorf("invalid area_unlocked: %v", err)
	}
	if err := handle("world.area_unlocked", nil, json.RawMessage(`{"student_id":"`+uuid.NewString()+`","area_id":"arena","unlocked_at":"2026-11-21T01:00:00Z"}`)); !errors.Is(err, outbox.ErrPermanent) {
		t.Errorf("area_unlocked without tenant: %v", err)
	}
	if len(f.calls) != 0 {
		t.Fatalf("invalid payloads reached the projection: %v", f.calls)
	}
}
