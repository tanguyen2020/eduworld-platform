package query

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/contentmodel"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/resourceassignment"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/domain/trash"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/audit"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// previewWorld is a TEST DOUBLE (R17) of the learning content seen by the preview: owners and dependencies by id.
type previewWorld struct {
	owners   map[uuid.UUID]contentmodel.Owner
	deps     map[uuid.UUID][]port.CloneDependency
	assigned map[uuid.UUID]uuid.UUID // platform resource → tenant it is assigned to
	listed   []uuid.UUID             // ids whose dependencies were listed
	bypassed bool                    // every read ran under tenancy.Bypass(tenant_clone)
	reads    int
}

func (w *previewWorld) owned(ctx context.Context, ids []uuid.UUID) map[uuid.UUID]contentmodel.Owner {
	if r, ok := tenancy.Bypassed(ctx); !ok || r != tenancy.ReasonTenantClone {
		w.bypassed = false
	}
	out := map[uuid.UUID]contentmodel.Owner{}
	for _, id := range ids {
		if o, ok := w.owners[id]; ok {
			out[id] = o
		}
	}
	return out
}

// previewHandler is one resource type of the world; lists dependencies when deps is true.
type previewHandler struct {
	w    *previewWorld
	rt   contentmodel.ResourceType
	deps bool
}

func (h previewHandler) ResourceType() contentmodel.ResourceType { return h.rt }
func (previewHandler) WritePermission() authz.Permission         { return authz.PermLearningContentWrite }
func (h previewHandler) Owners(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]contentmodel.Owner, error) {
	return h.w.owned(ctx, ids), nil
}
func (previewHandler) SoftDelete(context.Context, uuid.UUID, string) (port.Deleted, error) {
	return port.Deleted{}, errors.New("not used")
}
func (previewHandler) ListDeleted(context.Context, port.TrashFilter) ([]trash.Entry, error) {
	return nil, errors.New("not used")
}
func (previewHandler) Restore(context.Context, uuid.UUID) (trash.Entry, error) {
	return trash.Entry{}, errors.New("not used")
}
func (previewHandler) Clone(context.Context, port.CloneInput) (uuid.UUID, error) {
	return uuid.Nil, errors.New("the preview never clones")
}

// listingHandler adds port.CloneDependencyLister.
type listingHandler struct{ previewHandler }

func (h listingHandler) CloneDependencies(_ context.Context, id uuid.UUID) ([]port.CloneDependency, error) {
	h.w.listed = append(h.w.listed, id)
	return h.w.deps[id], nil
}

type previewMedia struct{ w *previewWorld }

func (previewMedia) ResourceType() contentmodel.ResourceType { return contentmodel.ResourceMedia }
func (m previewMedia) Owners(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]contentmodel.Owner, error) {
	return m.w.owned(ctx, ids), nil
}

type previewAssignments struct{ w *previewWorld }

func (previewAssignments) ByResource(context.Context, contentmodel.ResourceType, uuid.UUID, uuid.UUID, int) ([]resourceassignment.Assignment, error) {
	return nil, errors.New("not used")
}
func (a previewAssignments) Assigned(_ context.Context, _ contentmodel.ResourceType, id, tenant uuid.UUID) (bool, error) {
	return a.w.assigned[id] == tenant, nil
}

type previewSession struct{ w *previewWorld }

func (s previewSession) Read(ctx context.Context, fn func(ctx context.Context) error) error {
	s.w.reads++
	return fn(ctx)
}

type previewTenants struct{ active []uuid.UUID }

func (t previewTenants) ActiveTenants(_ context.Context, ids []uuid.UUID) ([]uuid.UUID, error) {
	var out []uuid.UUID
	for _, id := range ids {
		for _, a := range t.active {
			if a == id {
				out = append(out, id)
			}
		}
	}
	return out, nil
}

func tenantOwner(t uuid.UUID) contentmodel.Owner {
	return contentmodel.Owner{Scope: contentmodel.OwnerTenant, TenantID: &t}
}

var platformOwner = contentmodel.Owner{Scope: contentmodel.OwnerPlatform}

// F045 T058 (OQ F057-1, ADMIN_PORTAL §3.7 step 3): the preview of a question set clone lists what the clone step does —
// tenant questions cloned with their media, platform questions kept when assigned to the target, anything the target
// could not read as a conflict with its reason — under tenancy.Bypass(tenant_clone) (audited, mode read), never cloning.
func TestPreviewCloneQuestionSet(t *testing.T) {
	var events []audit.Event
	tenancy.Configure(tenancy.Hooks{Recorder: audit.RecorderFunc(func(_ context.Context, e audit.Event) error {
		events = append(events, e)
		return nil
	})})
	t.Cleanup(func() { tenancy.Configure(tenancy.Hooks{}) })
	src, dst, other := authztest.TenantA, authztest.TenantB, uuid.New()
	set, platformSet, foreignSet := uuid.New(), uuid.New(), uuid.New()
	qTenant, qPlatform, qUnassigned, qOther, qGone := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	mTenant, mPlatform := uuid.New(), uuid.New()
	w := &previewWorld{bypassed: true,
		owners: map[uuid.UUID]contentmodel.Owner{set: tenantOwner(src), platformSet: platformOwner, foreignSet: tenantOwner(other),
			qTenant: tenantOwner(src), qPlatform: platformOwner, qUnassigned: platformOwner, qOther: tenantOwner(other),
			mTenant: tenantOwner(src), mPlatform: platformOwner},
		deps: map[uuid.UUID][]port.CloneDependency{
			set: {{ResourceType: contentmodel.ResourceQuestion, ID: qTenant, Follow: true}, {ResourceType: contentmodel.ResourceQuestion, ID: qPlatform, Follow: true},
				{ResourceType: contentmodel.ResourceQuestion, ID: qUnassigned, Follow: true}, {ResourceType: contentmodel.ResourceQuestion, ID: qOther, Follow: true},
				{ResourceType: contentmodel.ResourceQuestion, ID: qGone, Follow: true}, {ResourceType: contentmodel.ResourceQuestion, ID: qTenant, Follow: true}},
			qTenant: {{ResourceType: contentmodel.ResourceMedia, ID: mTenant}, {ResourceType: contentmodel.ResourceMedia, ID: mPlatform}},
		},
		assigned: map[uuid.UUID]uuid.UUID{qPlatform: dst, qUnassigned: src, mPlatform: dst},
	}
	reg, err := port.NewRegistry(listingHandler{previewHandler{w: w, rt: contentmodel.ResourceQuestionSet}},
		listingHandler{previewHandler{w: w, rt: contentmodel.ResourceQuestion}})
	if err != nil {
		t.Fatal(err)
	}
	if err := reg.RegisterAssignable(previewMedia{w: w}); err != nil {
		t.Fatal(err)
	}
	h := PreviewClone{Session: previewSession{w: w}, Resources: reg, Assignments: previewAssignments{w: w}, Tenants: previewTenants{active: []uuid.UUID{src, dst}}}
	ctx := authztest.Ctx(context.Background(), authztest.Platform("system_admin"))
	out, err := h.Handle(ctx, ClonePreviewInput{SourceTenant: src, TargetTenant: dst, ResourceType: "question_set",
		ResourceIDs: []uuid.UUID{set, platformSet, foreignSet}})
	if err != nil {
		t.Fatal(err)
	}
	want := []PreviewNode{
		{ResourceType: "question_set", ID: set, Action: NodeClone, Root: true},
		{ResourceType: "question_set", ID: platformSet, Action: NodeConflict, Root: true, Reason: ReasonNotInSourceTenant},
		{ResourceType: "question_set", ID: foreignSet, Action: NodeConflict, Root: true, Reason: ReasonNotInSourceTenant},
		{ResourceType: "question", ID: qTenant, Action: NodeClone},
		{ResourceType: "question", ID: qPlatform, Action: NodeKeepReference},
		{ResourceType: "question", ID: qUnassigned, Action: NodeConflict, Reason: ReasonPlatformNotAssigned},
		{ResourceType: "question", ID: qOther, Action: NodeConflict, Reason: ReasonOtherTenantReference},
		{ResourceType: "question", ID: qGone, Action: NodeConflict, Reason: ReasonNotFound},
		{ResourceType: "media", ID: mTenant, Action: NodeConflict, Reason: ReasonSourceTenantReference},
		{ResourceType: "media", ID: mPlatform, Action: NodeKeepReference},
	}
	if len(out.Nodes) != len(want) {
		t.Fatalf("nodes: %+v", out.Nodes)
	}
	for i := range want {
		if out.Nodes[i] != want[i] {
			t.Fatalf("node %d: %+v, want %+v", i, out.Nodes[i], want[i])
		}
	}
	// Edges: set → its 5 distinct questions (a question referenced twice keeps one node and one edge), qTenant → 2 media.
	if len(out.Edges) != 7 || out.Edges[0] != (PreviewEdge{FromType: "question_set", FromID: set, ToType: "question", ToID: qTenant}) ||
		out.Edges[6] != (PreviewEdge{FromType: "question", FromID: qTenant, ToType: "media", ToID: mPlatform}) || out.Truncated {
		t.Fatalf("edges: %+v truncated %v", out.Edges, out.Truncated)
	}
	// Only cloned nodes are expanded: the set and its tenant question, never a kept or conflicting reference.
	if len(w.listed) != 2 || w.listed[0] != set || w.listed[1] != qTenant {
		t.Fatalf("expanded: %v", w.listed)
	}
	if !w.bypassed || w.reads != 1 {
		t.Fatalf("reads outside the tenant_clone bypass (%v) or %d sessions", w.bypassed, w.reads)
	}
	if len(events) != 1 || events[0].Action != audit.ActionCrossTenantAccessed || events[0].Metadata["mode"] != string(tenancy.ModeRead) ||
		events[0].Metadata["reason"] != string(tenancy.ReasonTenantClone) {
		t.Fatalf("audit: %+v", events)
	}
}

// F045 T058: authorization and validation — a tenant user or a platform role without platform.tenant_data.clone is
// refused before any read; same tenant, no id, an unknown type, an inactive target → 422; a type without a cloner
// answers every root as a conflict no_cloner (the clone step would skip them); the graph is bounded at 5000 nodes.
func TestPreviewCloneRulesAndBounds(t *testing.T) {
	tenancy.Configure(tenancy.Hooks{Recorder: audit.Discard})
	t.Cleanup(func() { tenancy.Configure(tenancy.Hooks{}) })
	src, dst := authztest.TenantA, authztest.TenantB
	w := &previewWorld{bypassed: true, owners: map[uuid.UUID]contentmodel.Owner{}, deps: map[uuid.UUID][]port.CloneDependency{}}
	reg, err := port.NewRegistry(listingHandler{previewHandler{w: w, rt: contentmodel.ResourceQuestionSet}},
		listingHandler{previewHandler{w: w, rt: contentmodel.ResourceQuestion}})
	if err != nil {
		t.Fatal(err)
	}
	h := PreviewClone{Session: previewSession{w: w}, Resources: reg, Assignments: previewAssignments{w: w}, Tenants: previewTenants{active: []uuid.UUID{src, dst}}}
	sa := authztest.Ctx(context.Background(), authztest.Platform("system_admin"))
	id := uuid.New()
	code := func(err error) problem.Code {
		var pe *problem.Error
		if errors.As(err, &pe) {
			return pe.Code
		}
		return ""
	}
	for name, ctx := range map[string]context.Context{
		"tenant admin":     authztest.Ctx(context.Background(), authztest.Staff(src, "tenant_admin")),
		"safety moderator": authztest.Ctx(context.Background(), authztest.Platform("safety_moderator")),
		"no principal":     context.Background(),
	} {
		if _, err := h.Handle(ctx, ClonePreviewInput{SourceTenant: src, TargetTenant: dst, ResourceType: "question_set", ResourceIDs: []uuid.UUID{id}}); err == nil {
			t.Fatalf("%s previewed a clone", name)
		}
	}
	if w.reads != 0 {
		t.Fatalf("a refused request read %d times", w.reads)
	}
	for name, in := range map[string]ClonePreviewInput{
		"same tenant":     {SourceTenant: src, TargetTenant: src, ResourceType: "question_set", ResourceIDs: []uuid.UUID{id}},
		"no ids":          {SourceTenant: src, TargetTenant: dst, ResourceType: "question_set"},
		"unknown type":    {SourceTenant: src, TargetTenant: dst, ResourceType: "quest", ResourceIDs: []uuid.UUID{id}},
		"inactive target": {SourceTenant: src, TargetTenant: uuid.New(), ResourceType: "question_set", ResourceIDs: []uuid.UUID{id}},
	} {
		if _, err := h.Handle(sa, in); code(err) != problem.ValidationFailed {
			t.Fatalf("%s: %v", name, err)
		}
	}
	out, err := h.Handle(sa, ClonePreviewInput{SourceTenant: src, TargetTenant: dst, ResourceType: "curriculum", ResourceIDs: []uuid.UUID{id}})
	if err != nil || len(out.Nodes) != 1 || out.Nodes[0].Action != NodeConflict || out.Nodes[0].Reason != ReasonNoCloner || !out.Nodes[0].Root {
		t.Fatalf("no cloner: %+v %v", out, err)
	}
	// 1 set referencing 6000 tenant questions: truncated at MaxPreviewNodes.
	set := uuid.New()
	w.owners[set] = tenantOwner(src)
	for i := 0; i < 6000; i++ {
		q := uuid.New()
		w.owners[q] = tenantOwner(src)
		w.deps[set] = append(w.deps[set], port.CloneDependency{ResourceType: contentmodel.ResourceQuestion, ID: q, Follow: true})
	}
	out, err = h.Handle(sa, ClonePreviewInput{SourceTenant: src, TargetTenant: dst, ResourceType: "question_set", ResourceIDs: []uuid.UUID{set}})
	if err != nil || !out.Truncated || len(out.Nodes) != MaxPreviewNodes || len(out.Edges) != MaxPreviewNodes-1 {
		t.Fatalf("bounds: %d nodes, %d edges, truncated %v, %v", len(out.Nodes), len(out.Edges), out.Truncated, err)
	}
}
