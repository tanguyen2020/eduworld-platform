// Package facade holds the receiving-side facade tests of module game (AGENTS R29, ADR-0074): each operation answers the
// examples of specs/openapi/modules/game.internal.v1.yaml, refuses a module outside x-allowed-callers and reads the tenant
// of the call only.
package facade

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	gameapi "github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/game/internal/presentation/facade"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/modcall"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit/contract"
)

const op = "getMatchVoidCompensation"

type key struct{ tenant, void uuid.UUID }

// compensations is a TEST DOUBLE (R17) of query.MatchVoidCompensation: summaries keyed by (tenant, void) as the SQL filters
// them (tenant_id = the tenant of the call); a missing key is the zero summary (no row).
type compensations struct {
	rows  map[key]read.MatchVoidSummary
	asked []uuid.UUID
}

func (c *compensations) Get(_ context.Context, tenant, void uuid.UUID) (read.MatchVoidSummary, error) {
	c.asked = append(c.asked, tenant)
	return c.rows[key{tenant, void}], nil
}

func scoped(t *testing.T, tenant uuid.UUID) context.Context {
	t.Helper()
	p := authz.NewPrincipal(authz.PrincipalData{UserID: uuid.New(), UserType: authz.UserTypeStaff, TenantID: &tenant})
	sc, err := authz.ScopeFor(p)
	if err != nil {
		t.Fatal(err)
	}
	return tenancy.WithScope(authz.WithPrincipal(context.Background(), p), sc)
}

// call runs the operation through pkg/modcall as caller does (in-process facade call).
func call(ctx context.Context, caller string, f facade.MatchVoid, void uuid.UUID) (bool, gameapi.GetMatchVoidCompensationResponseObject, error) {
	reached := false
	out, err := modcall.Call(ctx, modcall.Op{Caller: caller, Callee: "game", Operation: op, Kind: modcall.Read,
		AllowedCallers: gameapi.AllowedCallers[op], ContextRequired: gameapi.ContextRequired[op]},
		func(ctx context.Context) (gameapi.GetMatchVoidCompensationResponseObject, error) {
			reached = true
			return f.GetMatchVoidCompensation(ctx, gameapi.GetMatchVoidCompensationRequestObject{VoidId: void})
		})
	return reached, out, err
}

// F142-AC-23: the examples of the internal spec (done, pending) are what the facade answers for the same rows, and every
// answer validates against the response schema.
func TestMatchVoidCompensationExamples(t *testing.T) {
	spec, err := contract.LoadFacade("game")
	if err != nil {
		t.Fatal(err)
	}
	_, responses, err := spec.Examples(op)
	if err != nil {
		t.Fatal(err)
	}
	if len(responses[200]) < 2 {
		t.Fatalf("the spec declares the done and pending examples: %d", len(responses[200]))
	}
	tenant := uuid.New()
	for _, ex := range responses[200] {
		raw, _ := json.Marshal(ex)
		var want gameapi.MatchVoidCompensation
		if err := json.Unmarshal(raw, &want); err != nil {
			t.Fatal(err)
		}
		fake := &compensations{rows: map[key]read.MatchVoidSummary{}}
		if want.Status == gameapi.MatchVoidCompensationStatusDone {
			fake.rows[key{tenant, want.VoidId}] = read.MatchVoidSummary{Students: want.StudentsProcessed, XPEntries: want.XpEntries,
				SeasonPointEntries: want.SeasonPointEntries, EventPointEntries: want.EventPointEntries, ProcessedAt: want.ProcessedAt}
		}
		reached, out, err := call(scoped(t, tenant), "competition", facade.MatchVoid{Compensations: fake}, want.VoidId)
		if !reached || err != nil {
			t.Fatalf("%s: reached=%v err=%v", want.Status, reached, err)
		}
		got, ok := out.(gameapi.GetMatchVoidCompensation200JSONResponse)
		if !ok {
			t.Fatalf("response %T", out)
		}
		if !reflect.DeepEqual(normalize(t, got), normalize(t, want)) {
			t.Fatalf("example %s: got %+v, want %+v", want.Status, got, want)
		}
		if err := spec.CheckResponse(op, 200, got); err != nil {
			t.Fatalf("schema: %v", err)
		}
	}
}

func normalize(t *testing.T, v any) map[string]any {
	t.Helper()
	raw, _ := json.Marshal(v)
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if m["processed_at"] == nil {
		delete(m, "processed_at")
	}
	return m
}

// F142-AC-23, AGENTS R29: only module competition may call; any other module gets CALLER_NOT_ALLOWED before the facade
// runs; the TenantScope is required.
func TestMatchVoidCompensationCallers(t *testing.T) {
	if got := gameapi.AllowedCallers[op]; !slices.Equal(got, []string{"competition"}) {
		t.Fatalf("x-allowed-callers %v", got)
	}
	if got := gameapi.ContextRequired[op]; !slices.Contains(got, "tenant_scope") {
		t.Fatalf("x-context-required %v", got)
	}
	f := facade.MatchVoid{Compensations: &compensations{}}
	var pe *problem.Error
	for _, caller := range []string{"chat", "learning", "identity", "game"} {
		reached, _, err := call(scoped(t, uuid.New()), caller, f, uuid.New())
		if reached || !errors.As(err, &pe) || pe.Code != problem.CallerNotAllowed {
			t.Fatalf("module %s: reached=%v err=%v", caller, reached, err)
		}
	}
	if reached, _, err := call(context.Background(), "competition", f, uuid.New()); reached || err == nil {
		t.Fatalf("no tenant scope: reached=%v err=%v", reached, err)
	}
	if reached, _, err := call(scoped(t, uuid.New()), "competition", f, uuid.New()); !reached || err != nil {
		t.Fatalf("module competition: reached=%v err=%v", reached, err)
	}
}

// F142-AC-23, R8: the facade reads the tenant of the TenantScope only — the row of tenant B for a void is invisible to a
// call in tenant A (pending), visible to tenant B (done).
func TestMatchVoidCompensationTenantIsolation(t *testing.T) {
	a, b, void := uuid.New(), uuid.New(), uuid.New()
	at := time.Date(2026, 12, 3, 2, 0, 5, 0, time.UTC)
	fake := &compensations{rows: map[key]read.MatchVoidSummary{{b, void}: {Students: 1, XPEntries: 1, ProcessedAt: &at}}}
	f := facade.MatchVoid{Compensations: fake}
	_, out, err := call(scoped(t, a), "competition", f, void)
	if err != nil {
		t.Fatal(err)
	}
	if got := out.(gameapi.GetMatchVoidCompensation200JSONResponse); got.Status != gameapi.MatchVoidCompensationStatusPending ||
		got.StudentsProcessed != 0 || got.XpEntries != 0 || got.ProcessedAt != nil {
		t.Fatalf("tenant A sees the row of tenant B: %+v", got)
	}
	_, out, err = call(scoped(t, b), "competition", f, void)
	if err != nil {
		t.Fatal(err)
	}
	if got := out.(gameapi.GetMatchVoidCompensation200JSONResponse); got.Status != gameapi.MatchVoidCompensationStatusDone || got.XpEntries != 1 ||
		got.ProcessedAt == nil || !got.ProcessedAt.Equal(at) {
		t.Fatalf("tenant B: %+v", got)
	}
	if !slices.Equal(fake.asked, []uuid.UUID{a, b}) {
		t.Fatalf("the query is asked for the tenant of the call: %v", fake.asked)
	}
	if _, err := (facade.MatchVoid{}).GetMatchVoidCompensation(scoped(t, a), gameapi.GetMatchVoidCompensationRequestObject{VoidId: void}); err == nil {
		t.Fatal("not wired is 503")
	}
}
