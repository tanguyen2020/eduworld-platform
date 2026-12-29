package contract

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/gamecatalog"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/presentation/consumer"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// fakeCatalog is a TEST DOUBLE of command.ProjectGameCatalogHandler (R17): it records what the consumers derive from the
// event payloads.
type fakeCatalog struct {
	entries []gamecatalog.Entry
	assigns []gamecatalog.Assignment
}

func (f *fakeCatalog) Release(_ context.Context, e gamecatalog.Entry, _ time.Time) (bool, error) {
	if _, err := gamecatalog.Normalize(e); err != nil {
		return false, err
	}
	f.entries = append(f.entries, e)
	return true, nil
}

func (f *fakeCatalog) Assign(_ context.Context, a gamecatalog.Assignment, _ time.Time) (bool, error) {
	f.assigns = append(f.assigns, a)
	return true, nil
}

// F041 T049: content.published / content.rolled_back of a quest or mini-game carry the catalog block (F078-AC-22) into
// the projection; content.unpublished withdraws it; areas and challenges are ignored; a tenant event is refused.
func TestGameActivityCatalogEventContract(t *testing.T) {
	ctx := context.Background()
	f := &fakeCatalog{}
	c := consumer.GameActivityCatalog{Project: f}
	quest, v, lo := uuid.New(), uuid.New(), uuid.New()
	now := time.Date(2026, 12, 29, 1, 0, 0, 0, time.UTC)
	pub := map[string]any{"item_type": "quest", "item_id": quest.String(), "from_version_id": nil, "to_version_id": v.String(), "to_version": 1,
		"release_id": uuid.NewString(), "owner_scope": "platform", "tenant_id": nil, "scheduled": false, "published_by": uuid.NewString(),
		"released_at": now.Format(time.RFC3339), "config_id": quest.String(),
		"catalog": map[string]any{"title": map[string]any{"vi": "Rừng phép nhân", "en": "Times forest"}, "grade_levels": []int{3},
			"subject_id": nil, "objective_ids": []string{lo.String()}, "estimated_minutes": 12, "thumbnail_url": "https://cdn.example.test/t.png"}}
	if err := c.Handle(ctx, validEnvelope(t, eventSchema(t, "game", "content.published"), "content.published", pub, now)); err != nil {
		t.Fatal(err)
	}
	rb := map[string]any{"item_type": "minigame_config", "item_id": quest.String(), "release_id": uuid.NewString(), "owner_scope": "platform",
		"tenant_id": nil, "from_version_id": uuid.NewString(), "to_version_id": v.String(), "to_version": 1, "reason": "Sửa lỗi",
		"released_by": uuid.NewString(), "released_at": now.Format(time.RFC3339), "catalog": map[string]any{"title": map[string]any{"vi": "Ghép số"},
			"grade_levels": []int{2}}}
	if err := c.Handle(ctx, validEnvelope(t, eventSchema(t, "game", "content.rolled_back"), "content.rolled_back", rb, now)); err != nil {
		t.Fatal(err)
	}
	un := map[string]any{"item_type": "quest", "item_id": quest.String(), "release_id": uuid.NewString(), "owner_scope": "platform", "tenant_id": nil,
		"from_version_id": v.String(), "to_version_id": nil, "reason": "Gỡ", "released_by": uuid.NewString(), "released_at": now.Format(time.RFC3339)}
	if err := c.Handle(ctx, validEnvelope(t, eventSchema(t, "game", "content.unpublished"), "content.unpublished", un, now)); err != nil {
		t.Fatal(err)
	}
	if len(f.entries) != 3 {
		t.Fatalf("entries: %d", len(f.entries))
	}
	p, r, u := f.entries[0], f.entries[1], f.entries[2]
	if !p.Published || p.ItemType != gamecatalog.TypeQuest || *p.VersionID != v || p.TitleVi != "Rừng phép nhân" || p.TitleEn != "Times forest" ||
		len(p.ObjectiveIDs) != 1 || p.ObjectiveIDs[0] != lo || *p.Minutes != 12 || p.ThumbnailURL == "" {
		t.Fatalf("published: %+v", p)
	}
	if !r.Published || r.ItemType != gamecatalog.TypeMinigame || r.TitleVi != "Ghép số" {
		t.Fatalf("rolled back: %+v", r)
	}
	if u.Published || u.VersionID != nil {
		t.Fatalf("unpublished: %+v", u)
	}
	for _, it := range []string{"world_area", "challenge"} {
		other := map[string]any{"item_type": it, "item_id": "main_hub", "released_at": now}
		if err := c.Handle(ctx, outbox.Envelope{EventType: "content.published", Payload: mustJSON(t, other)}); err != nil || len(f.entries) != 3 {
			t.Fatalf("%s: %v", it, err)
		}
	}
	tenant := uuid.New()
	if err := c.Handle(ctx, outbox.Envelope{EventType: "content.published", TenantID: &tenant, Payload: mustJSON(t, pub)}); !errors.Is(err, outbox.ErrPermanent) {
		t.Fatalf("tenant event: %v", err)
	}
	noCatalog := map[string]any{"item_type": "quest", "item_id": quest.String(), "to_version_id": v.String(), "released_at": now}
	if err := c.Handle(ctx, outbox.Envelope{EventType: "content.published", Payload: mustJSON(t, noCatalog)}); !errors.Is(err, outbox.ErrPermanent) {
		t.Fatalf("quest without catalog: %v", err)
	}
}

// F041 T049: tenant_data.assigned / unassigned of a game quest or mini-game (owner_module game) become an assignment of the
// envelope tenant; other resources are ignored; a payload naming another tenant is refused (F003-AC-20).
func TestGameActivityAssignmentsEventContract(t *testing.T) {
	ctx := context.Background()
	f := &fakeCatalog{}
	c := consumer.GameActivityAssignments{Project: f}
	tenant, quest := uuid.New(), uuid.New()
	now := time.Date(2026, 12, 29, 1, 0, 0, 0, time.UTC)
	env := func(typ string, payload map[string]any) outbox.Envelope {
		e := validEnvelope(t, eventSchema(t, "identity", typ), typ, payload, now)
		e.TenantID = &tenant
		return e
	}
	body := func(owner, rt string) map[string]any {
		return map[string]any{"resource_type": rt, "resource_id": quest.String(), "tenant_id": tenant.String(), "assignment_id": uuid.NewString(),
			"owner_module": owner}
	}
	for _, e := range []outbox.Envelope{env("tenant_data.assigned", body("game", "quest")), env("tenant_data.unassigned", body("game", "minigame_config")),
		env("tenant_data.assigned", body("learning", "question_set")), env("tenant_data.assigned", body("game", "item"))} {
		if err := c.Handle(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.assigns) != 2 || f.assigns[0].ItemType != gamecatalog.TypeQuest || !f.assigns[0].Assigned || f.assigns[1].Assigned ||
		f.assigns[1].ItemType != gamecatalog.TypeMinigame {
		t.Fatalf("assignments: %+v", f.assigns)
	}
	other := uuid.New()
	e := env("tenant_data.assigned", body("game", "quest"))
	e.TenantID = &other
	if err := c.Handle(ctx, e); !errors.Is(err, outbox.ErrPermanent) {
		t.Fatalf("tenant mismatch: %v", err)
	}
}
