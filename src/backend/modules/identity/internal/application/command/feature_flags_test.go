package command_test

import (
	"context"
	"maps"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/settings"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
)

// fakeFlags keeps one row per key like the database: every read returns its own copy (map included).
type fakeFlags struct{ rows map[string]settings.Flag }

func (f *fakeFlags) Flag(_ context.Context, key string) (*settings.Flag, error) {
	r, ok := f.rows[key]
	if !ok {
		return nil, nil
	}
	r.Overrides = maps.Clone(r.Overrides)
	return &r, nil
}

func (f *fakeFlags) CatalogItem(context.Context, string) (*settings.CatalogItem, error) {
	return nil, nil
}

func (f *fakeFlags) Save(_ context.Context, fl settings.Flag, _ int64, _ uuid.UUID) (int64, error) {
	fl.Version++
	fl.Overrides = maps.Clone(fl.Overrides)
	f.rows[fl.Key] = fl
	return fl.Version, nil
}

// F015-AC-25 / F141-AC-11 (quickstart F141 bước 5, T026 on the stack: before == after): the audit and the
// platform_settings.changed event of a tenant override carry the state BEFORE the write and the state after it — the
// override map of the row read is not shared with the value written.
func TestPutFeatureFlagTenantOverrideAuditsBeforeAndAfter(t *testing.T) {
	const key = "learning.school_assignments_in_game"
	tenant := uuid.New()
	repo := &fakeFlags{rows: map[string]settings.Flag{key: {Key: key, Kind: "feature", Default: false, Overrides: map[string]bool{}, Version: 1}}}
	ev, au := &fakeEvents{}, &fakeAudit{}
	h := command.FeatureFlags{UoW: &fakeUoW{}, Repo: repo, Events: ev, Audit: au}
	sa := authztest.Ctx(context.Background(), authztest.Platform("system_admin"))

	if _, _, err := h.Put(sa, key, command.FeatureFlagWrite{Scope: "tenant", State: "enabled", Reason: "Trường đã tích hợp SIS", TenantID: &tenant}, 1); err != nil {
		t.Fatal(err)
	}
	if _, _, err := h.Put(sa, key, command.FeatureFlagWrite{Scope: "tenant", State: "inherit", Reason: "Khôi phục", TenantID: &tenant}, 2); err != nil {
		t.Fatal(err)
	}
	if len(au.events) != 2 || len(ev.events) != 2 {
		t.Fatalf("audit %d, events %d", len(au.events), len(ev.events))
	}
	want := []struct{ before, after string }{
		{`{"default_enabled":false}`, `{"default_enabled":false,"tenant_override":true}`},
		{`{"default_enabled":false,"tenant_override":true}`, `{"default_enabled":false}`},
	}
	for i, w := range want {
		m := au.events[i].Metadata
		if m["before"] != w.before || m["after"] != w.after {
			t.Errorf("audit %d before=%v after=%v, want %s → %s", i, m["before"], m["after"], w.before, w.after)
		}
		if m["tenant_id"] != tenant.String() {
			t.Errorf("audit %d tenant_id=%v", i, m["tenant_id"])
		}
		p := ev.events[i].Payload.(map[string]any)
		b, a := p["before"].(map[string]any), p["after"].(map[string]any)
		if _, has := b["tenant_override"]; has == (i == 0) {
			t.Errorf("event %d before=%v", i, b)
		}
		if _, has := a["tenant_override"]; has != (i == 0) {
			t.Errorf("event %d after=%v", i, a)
		}
	}
}
