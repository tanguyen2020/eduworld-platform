package contract

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/externalusage"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/presentation/consumer"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// fakeProjector is a TEST DOUBLE of command.ProjectExternalUsagesHandler (R17): it records the releases the consumers
// derive from the event payloads.
type fakeProjector struct {
	got []externalusage.Release
	at  []time.Time
}

func (f *fakeProjector) Apply(_ context.Context, r externalusage.Release, at time.Time) (bool, error) {
	if _, err := externalusage.Normalize(r); err != nil {
		return false, err
	}
	f.got, f.at = append(f.got, r), append(f.at, at)
	return true, nil
}

// eventSchema compiles the payload schema of one producer event (specs/events/payloads, the single source).
func eventSchema(t *testing.T, producer, event string) *jsonschema.Schema {
	t.Helper()
	path := filepath.Join("..", "..", "..", "..", "..", "..", "specs", "events", "payloads", producer, event+".v1.schema.json")
	sch, err := jsonschema.NewCompiler().Compile(path)
	if err != nil {
		t.Fatal(err)
	}
	return sch
}

func validEnvelope(t *testing.T, sch *jsonschema.Schema, typ string, payload map[string]any, at time.Time) outbox.Envelope {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if err := sch.Validate(inst); err != nil {
		t.Fatalf("%s payload does not match its schema: %v", typ, err)
	}
	return outbox.Envelope{EventID: uuid.New(), EventType: typ, SchemaVersion: 1, OccurredAt: at, Payload: raw}
}

// F078 T040 (learning side): the game release events of a quest carry content_refs[] (content.published) or only move
// the head (content.rolled_back, content.unpublished); other item types are ignored; a tenant event is refused.
func TestExternalUsagesGameEventContract(t *testing.T) {
	ctx := context.Background()
	f := &fakeProjector{}
	c := consumer.ExternalUsagesGame{Project: f}
	quest, v2, v1, act := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	now := time.Date(2026, 12, 10, 1, 0, 0, 0, time.UTC)
	base := func() map[string]any {
		return map[string]any{"item_type": "quest", "item_id": quest.String(), "from_version_id": v1.String(), "to_version_id": v2.String(),
			"to_version": 2, "release_id": uuid.NewString(), "owner_scope": "platform", "tenant_id": nil, "scheduled": false,
			"published_by": uuid.NewString(), "released_at": now.Format(time.RFC3339), "config_id": quest.String(),
			"catalog": map[string]any{"title": map[string]any{"vi": "Nhiệm vụ đếm sao", "en": "Count the stars"}, "grade_levels": []int{2}},
			"content_refs": []any{map[string]any{"content_type": "activity", "content_id": act.String(), "version": 3},
				map[string]any{"content_type": "lesson", "content_id": act.String(), "version": nil}}}
	}
	pub := validEnvelope(t, eventSchema(t, "game", "content.published"), "content.published", base(), now)
	if err := c.Handle(ctx, pub); err != nil {
		t.Fatal(err)
	}
	rb := base()
	delete(rb, "content_refs")
	delete(rb, "scheduled")
	delete(rb, "published_by")
	rb["to_version_id"], rb["to_version"], rb["from_version_id"], rb["reason"], rb["released_by"] = v1.String(), 1, v2.String(), "Sửa lỗi", uuid.NewString()
	if err := c.Handle(ctx, validEnvelope(t, eventSchema(t, "game", "content.rolled_back"), "content.rolled_back", rb, now)); err != nil {
		t.Fatal(err)
	}
	un := map[string]any{"item_type": "quest", "item_id": quest.String(), "release_id": uuid.NewString(), "owner_scope": "platform", "tenant_id": nil,
		"from_version_id": v1.String(), "to_version_id": nil, "reason": "Gỡ", "released_by": uuid.NewString(), "released_at": now.Format(time.RFC3339)}
	if err := c.Handle(ctx, validEnvelope(t, eventSchema(t, "game", "content.unpublished"), "content.unpublished", un, now)); err != nil {
		t.Fatal(err)
	}
	if len(f.got) != 3 {
		t.Fatalf("releases: %d", len(f.got))
	}
	p, r, u := f.got[0], f.got[1], f.got[2]
	if p.RefType != externalusage.RefQuest || p.RefID != quest || *p.VersionID != v2 || *p.Version != 2 || !p.HasRefs || len(p.Refs) != 2 ||
		p.Refs[0].ContentID != act || *p.Refs[0].Version != 3 || p.Refs[1].Version != nil || p.Title != "Nhiệm vụ đếm sao" {
		t.Fatalf("published: %+v", p)
	}
	if *r.VersionID != v1 || r.HasRefs || len(r.Refs) != 0 {
		t.Fatalf("rolled back: %+v", r)
	}
	if u.VersionID != nil || u.HasRefs {
		t.Fatalf("unpublished: %+v", u)
	}
	// An area (not a referrer) is ignored; a tenant event or a payload without released_at is dead-lettered.
	area := base()
	area["item_type"], area["item_id"] = "world_area", "main_hub"
	delete(area, "catalog")
	if err := c.Handle(ctx, outbox.Envelope{EventType: "content.published", Payload: mustJSON(t, area)}); err != nil || len(f.got) != 3 {
		t.Fatalf("area: %v %d", err, len(f.got))
	}
	tenant := uuid.New()
	if err := c.Handle(ctx, outbox.Envelope{EventType: "content.published", TenantID: &tenant, Payload: mustJSON(t, base())}); !errors.Is(err, outbox.ErrPermanent) {
		t.Fatalf("tenant event: %v", err)
	}
}

// F108 T034: competition_config.published always carries content_refs[] (empty for the config types of this release);
// publish and rollback move the head to their version, unpublish empties it; ref_type competition, title = code.
func TestExternalUsagesCompetitionEventContract(t *testing.T) {
	ctx := context.Background()
	f := &fakeProjector{}
	c := consumer.ExternalUsagesCompetition{Project: f}
	sch := eventSchema(t, "competition", "competition_config.published")
	cfg, v := uuid.New(), uuid.New()
	now := time.Date(2026, 12, 10, 2, 0, 0, 0, time.UTC)
	ev := func(action string, version any, refs []any) outbox.Envelope {
		return validEnvelope(t, sch, "competition_config.published", map[string]any{"config_type": "ranking-rules", "config_id": cfg.String(),
			"code": "default", "config_version_id": version, "version": map[bool]any{true: 2, false: nil}[version != nil],
			"previous_version_id": nil, "action": action, "effective_from": now.Format(time.RFC3339), "release_id": uuid.NewString(),
			"released_by": uuid.NewString(), "reason": nil, "content_refs": refs}, now)
	}
	act := uuid.New()
	for _, e := range []outbox.Envelope{ev("publish", v.String(), []any{}), ev("rollback", v.String(),
		[]any{map[string]any{"content_type": "question_set", "content_id": act.String(), "version": 4}}), ev("unpublish", nil, []any{})} {
		if err := c.Handle(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.got) != 3 {
		t.Fatalf("releases: %d", len(f.got))
	}
	p, r, u := f.got[0], f.got[1], f.got[2]
	if p.RefType != externalusage.RefCompetition || p.RefID != cfg || *p.VersionID != v || !p.HasRefs || len(p.Refs) != 0 || p.Title != "default" ||
		!f.at[0].Equal(now) {
		t.Fatalf("publish: %+v", p)
	}
	if len(r.Refs) != 1 || r.Refs[0].ContentType != externalusage.ContentQuestionSet {
		t.Fatalf("rollback: %+v", r)
	}
	if u.VersionID != nil {
		t.Fatalf("unpublish: %+v", u)
	}
	bad := map[string]any{"config_id": cfg.String(), "action": "publish", "config_version_id": nil, "content_refs": []any{}}
	if err := c.Handle(ctx, outbox.Envelope{EventType: "competition_config.published", Payload: mustJSON(t, bad)}); !errors.Is(err, outbox.ErrPermanent) {
		t.Fatalf("publish without version: %v", err)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
