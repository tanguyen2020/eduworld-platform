package contract

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/platformadmin"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/modules"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/modcall"
)

// F146-AC-09 (caller side, regression): module identity routes the assignments of learning_material and activity to the
// learning facade (applyTenantAssignments, revokeTenantAssignments, listResourceAssignments) through pkg/modcall with
// caller identity, the original Principal and the Idempotency-Key, and keeps the resource_type as given. The learning
// facade is the TEST DOUBLE fakeLearning (R17); the real one is tested by module learning (tests/integration).
func TestOwnerGatewayLearningAssignments(t *testing.T) {
	sa := authztest.Platform("system_admin")
	key := uuid.NewString()
	ctx := modcall.WithIdempotencyKey(authztest.Ctx(context.Background(), sa), key)
	for _, rt := range []string{"learning_material", "activity"} {
		t.Run(rt, func(t *testing.T) {
			owner, err := platformadmin.Owner(rt)
			if err != nil || owner != platformadmin.ModuleLearning || !platformadmin.Assignable(rt) {
				t.Fatalf("routing: %q %v", owner, err)
			}
			tn := uuid.New()
			fake := &fakeLearning{tenantID: tn}
			g := modules.Gateway{Learning: fake}
			id := uuid.New()

			got, err := g.ApplyAssignments(ctx, owner, rt, id, []uuid.UUID{tn})
			if err != nil || len(got) != 1 || got[0].ResourceType != rt || got[0].ResourceID != id || got[0].TenantID != tn || !got[0].Active {
				t.Fatalf("apply: %+v %v", got, err)
			}
			rev, err := g.RevokeAssignments(ctx, owner, rt, id, []uuid.UUID{tn}, "Hết hợp đồng nội dung")
			if err != nil || len(rev) != 1 || rev[0].ResourceType != rt || rev[0].TenantID != tn {
				t.Fatalf("revoke: %+v %v", rev, err)
			}
			page, err := g.ListAssignments(ctx, owner, rt, id, "", 10)
			if err != nil || len(page.Data) != 1 || page.Data[0].ResourceType != rt || page.Data[0].TenantID != tn {
				t.Fatalf("list: %+v %v", page, err)
			}

			ops := []string{"applyTenantAssignments", "revokeTenantAssignments", "listResourceAssignments"}
			if len(fake.seen) != len(ops) {
				t.Fatalf("calls %+v", fake.seen)
			}
			for i, c := range fake.seen {
				if c.op != ops[i] || c.caller != "identity" || c.principal.UserID != sa.UserID {
					t.Fatalf("call %d context %+v", i, c)
				}
			}
			// the writes carry the Idempotency-Key of the request
			if fake.seen[0].key != key || fake.seen[1].key != key {
				t.Fatalf("idempotency key: %q %q", fake.seen[0].key, fake.seen[1].key)
			}
		})
	}
}
