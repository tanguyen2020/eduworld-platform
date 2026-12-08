//go:build integration

package integration

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	learningapi "github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/api"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/persistence/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/presentation/facade"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/modcall"
)

func previewClone(ctx context.Context, f facade.Facade, source, target uuid.UUID, rt string, items ...uuid.UUID) (learningapi.PreviewTenantDataClone200JSONResponse, error) {
	res, err := modcall.Call(ctx, modcall.Op{Caller: "identity", Callee: "learning", Operation: "previewTenantDataClone", Kind: modcall.Read,
		AllowedCallers: learningapi.AllowedCallers["previewTenantDataClone"], ContextRequired: learningapi.ContextRequired["previewTenantDataClone"]},
		func(ctx context.Context) (learningapi.PreviewTenantDataCloneResponseObject, error) {
			return f.PreviewTenantDataClone(ctx, learningapi.PreviewTenantDataCloneRequestObject{Body: &learningapi.PreviewTenantDataCloneJSONRequestBody{
				SourceTenantId: source, TargetTenantId: target, ResourceType: learningapi.CommonInternalCommonV1ResourceType(rt), ResourceIds: items}})
		})
	if err != nil {
		return learningapi.PreviewTenantDataClone200JSONResponse{}, err
	}
	return res.(learningapi.PreviewTenantDataClone200JSONResponse), nil
}

// F045 T058 (OQ F057-1, ADMIN_PORTAL §3.7 step 3) on the real handlers of F022/F024 and the database: the preview of a
// question set of tenant A to tenant B says what executeTenantCloneStep does — the set and its tenant question cloned,
// the platform question assigned to B kept, the platform question assigned to A only a conflict platform_not_assigned —
// and a set that is not of the source tenant (a platform set) is not_in_source_tenant. It reads under tenancy.Bypass(tenant_clone) (audit
// cross_tenant.accessed) and writes nothing in the content tables; a tenant user is refused. F045 T066: the curricula
// the copies keep (platform not assigned to B, assigned to B, owned by A) are curriculum nodes with their action.
func TestClonePreview(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	qc := c.qbSetup(ctx, t)
	// The registry of module.go: the curriculum handler classifies the curriculum nodes (F045 T066).
	reg, err := port.NewRegistry(append([]port.ResourceHandler{command.CurriculumResource{Store: write.CurriculumRepo{}, Trash: write.CurriculumTrash{}},
		command.QuestionResource{Store: write.QuestionRepo{}, Curricula: write.CurriculumRepo{}, Docs: write.DocRepo{}}},
		command.DocResources(write.DocRepo{}, write.QuestionRepo{}, write.CurriculumRepo{})...)...)
	if err != nil {
		t.Fatal(err)
	}
	f := facade.Facade{Preview: query.PreviewClone{Session: c.read, Resources: reg, Assignments: read.AssignmentReadModel{}, Tenants: read.TenantDirectory{}}}
	sa, _ := systemAdmin(ctx)

	onlyA, onlyAv := c.question(t, cmNoidung, qc, map[string]any{"owner_scope": "platform"})
	both, bothV := c.question(t, cmNoidung, qc, map[string]any{"owner_scope": "platform"})
	c.assignResource(ctx, t, "question", onlyA, c.tenantA)
	c.assignResource(ctx, t, "question", both, c.tenantA)
	c.assignResource(ctx, t, "question", both, c.tenantB)
	aq, aqv := c.question(t, qlcmA, qc, nil)
	set := must(t, c.do(t, http.MethodPost, setsPath, qlcmA, idem(), setBody(qc, staticDef(aqv, onlyAv, bothV))), http.StatusCreated, "set A").str("content_id")
	platformSet := must(t, c.do(t, http.MethodPost, setsPath, cmNoidung, idem(), setBody(qc, staticDef(bothV))), http.StatusCreated, "platform set").str("content_id")
	before := count(ctx, t, c.platform, `SELECT count(*) FROM content.questions`) + count(ctx, t, c.platform, `SELECT count(*) FROM content.question_sets`)
	bypasses := c.audits(ctx, t, "cross_tenant.accessed", nil)

	res, err := previewClone(sa, f, c.tenantA, c.tenantB, "question_set", uuid.MustParse(set), uuid.MustParse(platformSet))
	if err != nil {
		t.Fatal(err)
	}
	type node struct{ rt, id, action, reason string }
	check := func(name string, res learningapi.PreviewTenantDataClone200JSONResponse, want []node) {
		t.Helper()
		var got []node
		for _, n := range res.Nodes {
			r := ""
			if n.ReasonCode != nil {
				r = string(*n.ReasonCode)
			}
			got = append(got, node{string(n.ResourceType), n.ResourceId.String(), string(n.Action), r})
		}
		if len(got) != len(want) {
			t.Fatalf("%s: nodes %+v, want %+v", name, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s: node %d = %+v, want %+v", name, i, got[i], want[i])
			}
		}
	}
	// F045 T066: the platform curriculum of the set and of its tenant question (qc, assigned to tenant A only) is one
	// curriculum node, a conflict platform_not_assigned — the copies would keep a reference tenant B cannot read.
	check("question set", res, []node{{"question_set", set, "clone", ""}, {"question_set", platformSet, "conflict", "not_in_source_tenant"},
		{"question", aq, "clone", ""}, {"question", onlyA, "conflict", "platform_not_assigned"}, {"question", both, "keep_reference", ""},
		{"curriculum", qc.cur, "conflict", "platform_not_assigned"}})
	edge := func(i int, from, to string) bool {
		return res.Edges[i].FromId.String() == from && res.Edges[i].ToId.String() == to
	}
	if len(res.Edges) != 5 || !edge(0, set, aq) || !edge(3, set, qc.cur) || !edge(4, aq, qc.cur) ||
		res.Edges[4].ToResourceType != "curriculum" || res.Truncated {
		t.Fatalf("edges %+v", res.Edges)
	}
	// Read-only: nothing written in the content tables; the bypass is audited.
	if after := count(ctx, t, c.platform, `SELECT count(*) FROM content.questions`) + count(ctx, t, c.platform, `SELECT count(*) FROM content.question_sets`); after != before {
		t.Fatalf("the preview wrote content: %d → %d rows", before, after)
	}
	if c.audits(ctx, t, "cross_tenant.accessed", nil) <= bypasses {
		t.Fatal("the tenant_clone bypass was not audited")
	}
	// A tenant user (even through modcall) is refused.
	editorA := authztest.Ctx(ctx, authztest.Staff(c.tenantA, "tenant_content_editor"))
	if _, err := previewClone(editorA, f, c.tenantA, c.tenantB, "question_set", uuid.MustParse(set)); err == nil {
		t.Fatal("a tenant user previewed a clone")
	}

	// F045 T066: once the platform curriculum is assigned to tenant B, the reference is kept.
	c.assign(ctx, t, qc.cur, c.tenantB)
	if res, err = previewClone(sa, f, c.tenantA, c.tenantB, "question", uuid.MustParse(aq)); err != nil {
		t.Fatal(err)
	}
	check("assigned curriculum", res, []node{{"question", aq, "clone", ""}, {"curriculum", qc.cur, "keep_reference", ""}})
	// F045 T066: a curriculum of tenant A (version, topic, LO of the question) is kept as it is by the clone step — a
	// reference to the source tenant that tenant B cannot read: conflict source_tenant_reference.
	curA, verA := c.curriculum(t, qlcmA, "CLONE_PREVIEW_A")
	topicA := c.topic(t, qlcmA, verA, qc.subject, "CP.G3.T01", 3, "")
	loA := must(t, c.objective(t, qlcmA, topicA, "MATH.G3.NUM.ADD", nil), http.StatusCreated, "LO A").str("objective_id")
	qT, _ := c.question(t, qlcmA, qbCurriculum{subject: qc.subject, cur: curA, version: verA, topic: topicA, lo: loA}, nil)
	if res, err = previewClone(sa, f, c.tenantA, c.tenantB, "question", uuid.MustParse(qT)); err != nil {
		t.Fatal(err)
	}
	check("tenant curriculum", res, []node{{"question", qT, "clone", ""}, {"curriculum", curA, "conflict", "source_tenant_reference"}})

	// F045 worked_example_ref [Confirmed — owner "chốt hết", 2026-12-08]: the clone step keeps the lesson or learning
	// material of worked_example_ref as it is, so the preview shows it like the other kept references — a lesson of
	// tenant A → source_tenant_reference, a platform learning material assigned to B → keep_reference (typed by the
	// item, not assumed a lesson), a platform lesson assigned to A only → platform_not_assigned, a deleted lesson →
	// not_found.
	weRef := func(item, block string) map[string]any {
		return map[string]any{"worked_example_ref": map[string]any{"content_item_id": item, "block_id": block}}
	}
	lessonA := must(t, c.do(t, http.MethodPost, lessonsPath, qlcmA, idem(), lessonBody(qc, workedExample("we_cp_a", 2, qc.lo))),
		http.StatusCreated, "lesson A").str("content_id")
	mb := lessonBody(qc, workedExample("we_cp_m", 2, qc.lo))
	delete(mb, "completion_rule")
	mb["material_kind"] = "worked_example"
	material := must(t, c.do(t, http.MethodPost, materialsPath, cmNoidung, idem(), mb), http.StatusCreated, "platform material").str("content_id")
	c.publishDoc(ctx, t, "learning_materials", "learning_material_versions", "learning_material_id", material, 1)
	c.assignResource(ctx, t, "learning_material", material, c.tenantA)
	c.assignResource(ctx, t, "learning_material", material, c.tenantB)
	platLesson := must(t, c.do(t, http.MethodPost, lessonsPath, cmNoidung, idem(), lessonBody(qc, workedExample("we_cp_p", 2, qc.lo))),
		http.StatusCreated, "platform lesson").str("content_id")
	c.publishDoc(ctx, t, "lessons", "lesson_versions", "lesson_id", platLesson, 1)
	c.assignResource(ctx, t, "lesson", platLesson, c.tenantA)
	gone := must(t, c.do(t, http.MethodPost, lessonsPath, qlcmA, idem(), lessonBody(qc, workedExample("we_cp_g", 2, qc.lo))),
		http.StatusCreated, "lesson to delete")

	qLesson, _ := c.question(t, qlcmA, qc, weRef(lessonA, "we_cp_a"))
	qMaterial, _ := c.question(t, qlcmA, qc, weRef(material, "we_cp_m"))
	qPlatform, _ := c.question(t, qlcmA, qc, weRef(platLesson, "we_cp_p"))
	qGone, _ := c.question(t, qlcmA, qc, weRef(gone.str("content_id"), "we_cp_g"))
	must(t, c.do(t, http.MethodDelete, lessonsPath+"/"+gone.str("content_id"), qlcmA, ifm(gone.header.Get("ETag")), nil), http.StatusNoContent,
		"delete lesson")
	if res, err = previewClone(sa, f, c.tenantA, c.tenantB, "question", uuid.MustParse(qLesson), uuid.MustParse(qMaterial),
		uuid.MustParse(qPlatform), uuid.MustParse(qGone)); err != nil {
		t.Fatal(err)
	}
	check("worked example refs", res, []node{{"question", qLesson, "clone", ""}, {"question", qMaterial, "clone", ""},
		{"question", qPlatform, "clone", ""}, {"question", qGone, "clone", ""},
		{"lesson", lessonA, "conflict", "source_tenant_reference"}, {"curriculum", qc.cur, "keep_reference", ""},
		{"learning_material", material, "keep_reference", ""}, {"lesson", platLesson, "conflict", "platform_not_assigned"},
		{"lesson", gone.str("content_id"), "conflict", "not_found"}})
}
