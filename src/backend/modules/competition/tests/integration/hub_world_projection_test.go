//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/messaging"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/infrastructure/persistence"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/competition/internal/presentation/consumer"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/outbox"
)

// commonTenant projects the tenant common and its virtual school "EduWorld chung" from the identity system events
// (F010 migration) and returns their ids.
func (e *env) commonTenant(ctx context.Context) (tenant, school uuid.UUID) {
	e.t.Helper()
	h := consumer.IdentityProjection{P: command.Projection{Refs: persistence.Refs{}}}
	for _, env := range e.cl.IdentitySystemEvents(ctx, e.t) {
		if !slices.Contains(messaging.ProjectionIdentityEvents, env.EventType) || env.TenantID == nil {
			continue
		}
		scope, err := authz.EventScope(*env.TenantID)
		if err != nil {
			e.t.Fatal(err)
		}
		if err := e.uow.InTenantTx(ctx, scope, func(ctx context.Context) error { return h.Handle(ctx, env) }); err != nil {
			e.t.Fatalf("%s: %v", env.EventType, err)
		}
	}
	if err := e.su.QueryRowContext(ctx, `SELECT t.tenant_id, s.school_id FROM ref.tenants t JOIN ref.schools s ON s.tenant_id = t.tenant_id
		WHERE t.tenant_type = 'common'`).Scan(&tenant, &school); err != nil {
		e.t.Fatalf("common tenant not projected: %v", err)
	}
	return tenant, school
}

// worldArea is the world_area block of a game content.published (specs/events/payloads/game/content.published.v1).
func worldArea(id string, capacity int, bands []string, unlock bool) map[string]any {
	return map[string]any{"area_id": id, "capacity": capacity, "max_speed_mps": 7,
		"bounds":              map[string]any{"min": []float64{-30, -5, -30}, "max": []float64{30, 25, 30}},
		"spawn_points":        map[string]any{id + ".default": []float64{1, 0.1, 2}, id + ".from_hub": []float64{-3, 0.1, 4}},
		"allowed_grade_bands": bands, "requires_unlock": unlock, "status": "active"}
}

// F091 T035 (Clarifications 2026-11-29, bug "hub.instance.join INTERNAL for tenant common"): the areas exist only in
// module game; ref.world_areas of competition was never fed, so every join answered NOT_FOUND (logged INTERNAL). The
// consumer competition.projection_world projects content.published / content.rolled_back / content.unpublished
// (item_type = world_area, platform events written with competition_platform) and world.area_unlocked (tenant event):
// a student of the common tenant — virtual school "EduWorld chung", like the self-registered students of F135 — then
// enters the area at its F071 default spawn; an older release is ignored, a rollback applies its block, an unpublished
// area is refused again, other item types change nothing, an invalid block is dead-lettered at once.
func TestWorldProjectionLetsCommonStudentJoin(t *testing.T) {
	e := setup(t, envOpts{})
	e.node("core-1")
	ctx := context.Background()
	common, virtual := e.commonTenant(ctx)
	st := e.student(common, virtual, 3)

	// Before the game event: the area is unknown to competition (the local stack).
	if _, r := e.join(st, "gw-1", map[string]any{"area_id": "learning_zone.english"}); r.OK || r.Problem.Code != "NOT_FOUND" {
		t.Fatalf("join before projection: %+v", r.Problem)
	}

	w := consumer.WorldProjection{P: command.WorldProjection{Refs: persistence.WorldRefs{}}}
	o := consumer.WorldProjectionOptions(w, e.uow, e.app, nil)
	if !o.Platform || o.Stream != messaging.GameStream {
		t.Fatalf("options %+v: platform events of the game stream", o)
	}
	t0 := time.Now().UTC().Truncate(time.Microsecond)
	deliver := func(typ string, tenant *uuid.UUID, payload map[string]any) error {
		t.Helper()
		b, _ := json.Marshal(payload)
		env := outbox.Envelope{EventID: uuid.New(), EventType: typ, OccurredAt: time.Now(), TenantID: tenant, Payload: b}
		return outbox.Replay(ctx, o, tenant, []outbox.Envelope{env}) // the scope the consumer opens (platform for nil)
	}
	release := func(typ, item string, version int, at time.Time, extra map[string]any) map[string]any {
		p := map[string]any{"item_type": "world_area", "item_id": item, "to_version_id": uuid.NewString(), "to_version": version,
			"release_id": uuid.NewString(), "owner_scope": "platform", "tenant_id": nil, "published_by": uuid.NewString(),
			"released_by": uuid.NewString(), "released_at": at.Format(time.RFC3339Nano), "scheduled": false,
			"from_version_id": nil, "reason": "test"}
		if typ == "content.published" {
			delete(p, "released_by")
			delete(p, "reason")
		}
		for k, v := range extra {
			p[k] = v
		}
		return p
	}
	v2 := release("content.published", "learning_zone.english", 2, t0, map[string]any{
		"world_area": worldArea("learning_zone.english", 40, []string{"g1_3", "g4_5"}, false)})
	if err := deliver("content.published", nil, v2); err != nil {
		t.Fatalf("content.published: %v", err)
	}
	if n := e.count(`SELECT count(*) FROM ref.world_areas WHERE area_id = 'learning_zone.english' AND capacity = 40 AND max_speed_mps = 7
		AND allowed_grade_bands = ARRAY['g1_3','g4_5']::varchar(64)[] AND NOT requires_unlock AND status = 'active'
		AND spawn_points ? 'learning_zone.english.default' AND source_version = $1`, t0.UnixMicro()); n != 1 {
		t.Fatal("world area not projected")
	}
	a := e.mustJoin(st, "learning_zone.english")
	if a.Spawn != [3]float64{1, 0.1, 2} || a.MaxSpeed != 7 {
		t.Fatalf("assigned %+v: F071 default spawn and max speed of the area", a)
	}
	if n := e.count(`SELECT count(*) FROM multiplayer.rooms WHERE room_id = $1 AND tenant_id = $2 AND school_id = $3 AND grade_band = 'g1_3'`,
		a.RoomID, common, virtual); n != 1 {
		t.Fatal("room of the common tenant partition not written")
	}

	// An older release delivered late changes nothing; a rollback (newer release) applies the block it carries.
	v1 := release("content.published", "learning_zone.english", 1, t0.Add(-time.Hour), map[string]any{
		"world_area": worldArea("learning_zone.english", 10, []string{"g1_3"}, false)})
	if err := deliver("content.published", nil, v1); err != nil {
		t.Fatal(err)
	}
	if e.count(`SELECT capacity FROM ref.world_areas WHERE area_id = 'learning_zone.english'`) != 40 {
		t.Fatal("an older release overwrote the projection")
	}
	rb := release("content.rolled_back", "learning_zone.english", 1, t0.Add(time.Minute), map[string]any{
		"world_area": worldArea("learning_zone.english", 30, []string{"g1_3", "g4_5"}, false)})
	if err := deliver("content.rolled_back", nil, rb); err != nil {
		t.Fatal(err)
	}
	if e.count(`SELECT capacity FROM ref.world_areas WHERE area_id = 'learning_zone.english'`) != 30 {
		t.Fatal("rollback not applied")
	}

	// Other game content is not a world area: nothing written, no error.
	if err := deliver("content.published", nil, release("content.published", "daily.hub.lanterns", 1, t0, map[string]any{"item_type": "quest"})); err != nil {
		t.Fatalf("quest: %v", err)
	}
	if n := e.count(`SELECT count(*) FROM ref.world_areas`); n != 2 { // main_hub of setup + learning_zone.english
		t.Fatalf("%d world areas", n)
	}

	// An invalid block goes to the DLQ at once (permanent), nothing written.
	bad := worldArea("arena", 0, []string{"g1_3"}, false)
	if err := deliver("content.published", nil, release("content.published", "arena", 1, t0, map[string]any{"world_area": bad})); !errors.Is(err, outbox.ErrPermanent) {
		t.Fatalf("invalid capacity: %v, want permanent", err)
	}
	mismatch := release("content.published", "arena", 1, t0, map[string]any{"world_area": worldArea("social_zone", 40, []string{"g1_3"}, false)})
	if err := deliver("content.published", nil, mismatch); !errors.Is(err, outbox.ErrPermanent) {
		t.Fatalf("item_id ≠ area_id: %v, want permanent", err)
	}
	if err := deliver("content.published", &common, v2); err == nil {
		t.Fatal("a world area event of a tenant was accepted (game content is platform content)")
	}

	// world.area_unlocked (tenant event) opens an area that requires an unlock.
	locked := release("content.published", "quest_zone.discovery_ocean", 1, t0, map[string]any{
		"world_area": worldArea("quest_zone.discovery_ocean", 40, []string{"g1_3"}, true)})
	if err := deliver("content.published", nil, locked); err != nil {
		t.Fatal(err)
	}
	if _, r := e.join(st, "gw-1", map[string]any{"area_id": "quest_zone.discovery_ocean"}); r.OK || r.Problem.Code != "PERMISSION_DENIED" {
		t.Fatalf("locked area: %+v", r.Problem)
	}
	unlock := map[string]any{"student_id": st.id, "area_id": "quest_zone.discovery_ocean", "rule_version": 1, "unlocked_by": "level",
		"unlocked_at": t0.Format(time.RFC3339Nano)}
	for range 2 { // a re-delivery changes nothing
		if err := deliver("world.area_unlocked", &common, unlock); err != nil {
			t.Fatalf("world.area_unlocked: %v", err)
		}
	}
	if n := e.count(`SELECT count(*) FROM ref.area_unlocks WHERE tenant_id = $1 AND student_id = $2`, common, st.id); n != 1 {
		t.Fatalf("%d unlock rows", n)
	}
	if q := e.mustJoin(st, "quest_zone.discovery_ocean"); q.RoomID == "" {
		t.Fatal("unlocked area refused")
	}

	// content.unpublished withdraws the area: inactive (never deleted), joins refused like an unknown area.
	un := release("content.unpublished", "learning_zone.english", 0, t0.Add(2*time.Minute), nil)
	delete(un, "to_version")
	if err := deliver("content.unpublished", nil, un); err != nil {
		t.Fatalf("content.unpublished: %v", err)
	}
	if n := e.count(`SELECT count(*) FROM ref.world_areas WHERE area_id = 'learning_zone.english' AND status = 'inactive'`); n != 1 {
		t.Fatal("unpublished area still active")
	}
	other := e.student(common, virtual, 2)
	if _, r := e.join(other, "gw-1", map[string]any{"area_id": "learning_zone.english"}); r.OK || r.Problem.Code != "NOT_FOUND" {
		t.Fatalf("unpublished area: %+v", r.Problem)
	}
}
