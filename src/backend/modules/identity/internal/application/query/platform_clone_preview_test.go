package query_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/platformadmin"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// activeTenantsModel serves ActiveTenantIDs only.
type activeTenantsModel struct {
	read.PlatformAdminReadModel
	active []uuid.UUID
	calls  int
}

func (m *activeTenantsModel) ActiveTenantIDs(context.Context) ([]uuid.UUID, error) {
	m.calls++
	return m.active, nil
}

// fakePreviews is a TEST DOUBLE of port.ClonePreviewGateway: one graph per module, the requests and the principal seen.
type fakePreviews struct {
	graphs   map[string]port.ClonePreview
	asked    []port.ClonePreviewRequest
	platform bool // the principal reaching the gateway is a platform principal (no session tenant)
}

func (f *fakePreviews) PreviewClone(ctx context.Context, module string, req port.ClonePreviewRequest) (port.ClonePreview, error) {
	p, _ := authz.PrincipalFrom(ctx)
	f.platform = p.TenantID == nil && p.IsPlatform()
	f.asked = append(f.asked, req)
	g, ok := f.graphs[module]
	if !ok {
		return port.ClonePreview{}, problem.New(problem.Unavailable, "")
	}
	return g, nil
}

func probCode(err error) problem.Code {
	var pe *problem.Error
	if errors.As(err, &pe) {
		return pe.Code
	}
	return ""
}

// F045 T058 (OQ F057-1): previewTenantClone is System Admin only (also in a tenant session, like createTenantClone),
// applies the checks of the clone plan and the active tenants before reaching the owning module, calls the module with
// the platform principal and merges its graph with the conflict count; identity settings need no module; a module
// without the operation is 503.
func TestPreviewTenantClone(t *testing.T) {
	ctx := context.Background()
	src, dst, off := authztest.TenantA, authztest.TenantB, uuid.New()
	set, q := uuid.New(), uuid.New()
	model := &activeTenantsModel{active: []uuid.UUID{src, dst}}
	previews := &fakePreviews{graphs: map[string]port.ClonePreview{"learning": {
		Nodes: []port.ClonePreviewNode{{ResourceType: "question_set", ResourceID: set, Action: "clone", Root: true},
			{ResourceType: "question", ResourceID: q, Action: "conflict", Reason: "platform_not_assigned"}},
		Edges: []port.ClonePreviewEdge{{FromType: "question_set", FromID: set, ToType: "question", ToID: q}}}}}
	pa := query.PlatformAdmin{Model: model, Previews: previews}
	in := query.ClonePreviewInput{Source: src, Target: dst, ResourceType: "question_set", ResourceIDs: []uuid.UUID{set}}

	for name, p := range map[string]authz.Principal{
		"tenant admin":     authztest.Staff(src, "tenant_admin"),
		"school admin":     authztest.Staff(src, "school_admin"),
		"content admin":    authztest.Platform("content_admin"),
		"safety moderator": authztest.Platform("safety_moderator"),
	} {
		if _, err := pa.PreviewTenantClone(authztest.Ctx(ctx, p), in); probCode(err) != problem.PermissionDenied {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if _, err := pa.PreviewTenantClone(ctx, in); probCode(err) != problem.Unauthenticated {
		t.Fatalf("anonymous: %v", err)
	}
	if model.calls != 0 || len(previews.asked) != 0 {
		t.Fatal("a refused request read tenants or reached the module")
	}

	sa := authztest.Ctx(ctx, authztest.Platform("system_admin"))
	out, err := pa.PreviewTenantClone(sa, in)
	if err != nil {
		t.Fatal(err)
	}
	if out.Source != src || out.Target != dst || out.ResourceType != "question_set" || len(out.Nodes) != 2 || len(out.Edges) != 1 ||
		out.ConflictCount != 1 || out.Truncated || !previews.platform {
		t.Fatalf("preview: %+v (platform principal %v)", out, previews.platform)
	}
	if a := previews.asked[0]; a.Source != src || a.Target != dst || a.ResourceType != "question_set" || len(a.ResourceIDs) != 1 || a.ResourceIDs[0] != set {
		t.Fatalf("module request: %+v", a)
	}
	// System Admin in a tenant session: the module is called with its platform form.
	inTenant := authztest.Platform("system_admin")
	inTenant.TenantID = &src
	previews.platform = false
	if _, err := pa.PreviewTenantClone(authztest.Ctx(ctx, inTenant), in); err != nil || !previews.platform {
		t.Fatalf("system admin in a tenant: %v (platform principal %v)", err, previews.platform)
	}

	asked := len(previews.asked)
	for name, bad := range map[string]query.ClonePreviewInput{
		"same tenant":     {Source: src, Target: src, ResourceType: "question_set", ResourceIDs: []uuid.UUID{set}},
		"not clonable":    {Source: src, Target: dst, ResourceType: "quest", ResourceIDs: []uuid.UUID{set}},
		"student":         {Source: src, Target: dst, ResourceType: "student", ResourceIDs: []uuid.UUID{set}},
		"no ids":          {Source: src, Target: dst, ResourceType: "question_set"},
		"duplicates":      {Source: src, Target: dst, ResourceType: "question_set", ResourceIDs: []uuid.UUID{set, set}},
		"inactive target": {Source: src, Target: off, ResourceType: "question_set", ResourceIDs: []uuid.UUID{set}},
		"inactive source": {Source: off, Target: dst, ResourceType: "question_set", ResourceIDs: []uuid.UUID{set}},
	} {
		if _, err := pa.PreviewTenantClone(sa, bad); probCode(err) != problem.ValidationFailed {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if len(previews.asked) != asked {
		t.Fatal("an invalid request reached the module")
	}

	// identity's settings: the settings themselves, no module call.
	out, err = pa.PreviewTenantClone(sa, query.ClonePreviewInput{Source: src, Target: dst, ResourceType: "tenant_settings", ResourceIDs: []uuid.UUID{src}})
	if err != nil || len(out.Nodes) != 1 || out.Nodes[0] != (port.ClonePreviewNode{ResourceType: "tenant_settings", ResourceID: src, Action: "clone", Root: true}) ||
		out.ConflictCount != 0 || len(previews.asked) != asked {
		t.Fatalf("tenant_settings: %+v %v", out, err)
	}
	// F045 T065 [Confirmed — owner "chốt hết", 2026-12-08]: competition has no clone step (challenge_template) → 422 on
	// resource_type before any module call, like createTenantClone; no gateway at all → 503.
	_, err = pa.PreviewTenantClone(sa, query.ClonePreviewInput{Source: src, Target: dst, ResourceType: "challenge_template",
		ResourceIDs: []uuid.UUID{set}})
	var pe *problem.Error
	if probCode(err) != problem.ValidationFailed || !errors.As(err, &pe) || len(pe.Fields) != 1 || pe.Fields[0].Field != "resource_type" ||
		pe.Fields[0].Message != platformadmin.CloneNotImplementedMessage || len(previews.asked) != asked {
		t.Fatalf("competition: %v", err)
	}
	if _, err := (query.PlatformAdmin{Model: model}).PreviewTenantClone(sa, in); probCode(err) != problem.Unavailable {
		t.Fatalf("no gateway: %v", err)
	}
}

// F045 T058: merging the graphs of the steps keeps one node per resource (a conflict wins), distinct edges, counts the
// conflicts and keeps truncated.
func TestMergeClonePreviews(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	e := port.ClonePreviewEdge{FromType: "question_set", FromID: a, ToType: "question", ToID: b}
	out := query.MergeClonePreviews(
		port.ClonePreview{Nodes: []port.ClonePreviewNode{{ResourceType: "question_set", ResourceID: a, Action: "clone", Root: true},
			{ResourceType: "question", ResourceID: b, Action: "clone"}}, Edges: []port.ClonePreviewEdge{e}},
		port.ClonePreview{Nodes: []port.ClonePreviewNode{{ResourceType: "question", ResourceID: b, Action: "conflict", Reason: "not_found"},
			{ResourceType: "media", ResourceID: c, Action: "keep_reference"}}, Edges: []port.ClonePreviewEdge{e}, Truncated: true},
	)
	if len(out.Nodes) != 3 || out.Nodes[1] != (port.ClonePreviewNode{ResourceType: "question", ResourceID: b, Action: "conflict", Reason: "not_found"}) ||
		len(out.Edges) != 1 || out.ConflictCount != 1 || !out.Truncated {
		t.Fatalf("merge: %+v", out)
	}
	empty := query.MergeClonePreviews()
	if empty.Nodes == nil || empty.Edges == nil || empty.ConflictCount != 0 {
		t.Fatalf("empty: %+v", empty)
	}
}
