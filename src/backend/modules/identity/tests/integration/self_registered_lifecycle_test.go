//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/saga"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/tenant"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/settingscfg"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/config"
)

// F135 T035, open question F135-2 — F135-AC-29 (TC-AUTH-107): the account-merge saga of F045 (mergeUsers → user_merge)
// is checked with a self-registered student of the common tenant as the source and a student of a real school tenant as
// the target, in both directions of X-Tenant-Id. F045 merges inside ONE tenant only (F045 Clarifications: "Hai user phải
// cùng tenant đích", OQ F045-6; MergeAccount requires a membership of both users in the target tenant) and every module
// step (mergeUserData) runs in the scope of that tenant, so the progress of the common tenant (XP ledger, profile,
// inventory, quests, attempts with tenant_id = common) can never reach the school account through it. What this test
// pins is that the saga REFUSES the cross-tenant merge safely — 404 before anything is written: no user_merges row, no
// saga run, the source account, its student row and its consent evidence untouched — instead of half-merging. Keeping the
// XP/progress across tenants needs a cross-tenant variant of the saga in identity, learning, game, competition and chat
// (new ADR: data movement between tenants, ADR-0089 bypass reason), which is outside the scope of F135 (spec "Ngoài phạm
// vi": "Thay đổi saga gộp tài khoản (F045)"); recorded as the remaining part of F135-2.
func TestSelfRegisteredMergeAcrossTenantsRefused(t *testing.T) {
	ctx := context.Background()
	s := newSelfRegEnv(ctx, t, nil, nil)
	owners := &mergeOwners{status: map[string]string{}, calls: map[string]int{}, keys: map[string][]string{}, scoped: map[string]bool{}}
	p := platformHTTP(ctx, t, s.env, func(g port.OwnerServiceGateway) port.OwnerServiceGateway {
		owners.OwnerServiceGateway = g
		return owners
	})
	school := seedTenant(ctx, t, s.platform, "th-mg-selfreg")
	platformUsers(ctx, t, p, school, "msr")
	sa := p.token("sa.msr")

	body := regBody("lan.gop", 4, dobFor(4), uuid.Must(uuid.NewV7()))
	body["parent_email"] = "me.lan.gop@example.vn"
	reg := s.do(t, "POST", "/auth/game/register", "", idem(), body)
	if reg.status != 201 {
		t.Fatalf("register: %d %s", reg.status, reg.raw)
	}
	self := uuid.MustParse(reg.body["user_id"].(string))
	target := enrolled(ctx, t, s.platform, school, "hs.lan.truong")
	merge := "merge_requested"
	issue := mergeIssue(ctx, t, s.env, school, &merge)
	before := count(ctx, t, s.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type <> 'audit.recorded'`)

	for _, into := range []struct{ name, tenant string }{{"school tenant", school.tenant}, {"common tenant", tenant.CommonTenantID.String()}} {
		r := p.do(t, "POST", "/admin/users:merge", sa, map[string]string{"X-Tenant-Id": into.tenant, "Idempotency-Key": newKey()},
			map[string]any{"from_user_id": self, "into_user_id": target, "reconciliation_issue_id": issue,
				"reason": "Học sinh tự đăng ký nay học ở trường"})
		if r.status != 404 || r.body["code"] != "NOT_FOUND" {
			t.Fatalf("merge in the %s: %d %s (F045 merges inside one tenant only)", into.name, r.status, r.raw)
		}
	}
	if n := count(ctx, t, s.platform, `SELECT count(*) FROM identity.user_merges WHERE from_user_id = $1 OR into_user_id = $1`, self); n != 0 {
		t.Fatalf("%d user_merges rows written by a refused merge", n)
	}
	if n := count(ctx, t, s.platform, `SELECT count(*) FROM platform.saga_runs WHERE saga_type = 'user_merge'`); n != 0 {
		t.Fatalf("%d user_merge saga runs enqueued by a refused merge", n)
	}
	for m, c := range owners.calls {
		if c != 0 {
			t.Fatalf("mergeUserData of %s called %d times", m, c)
		}
	}
	if count(ctx, t, s.platform, `SELECT count(*) FROM identity.users u JOIN org.students st ON st.student_id = u.user_id
		JOIN identity.self_registrations sr ON sr.user_id = u.user_id
		WHERE u.user_id = $1 AND u.deleted_at IS NULL AND st.deleted_at IS NULL AND sr.deleted_at IS NULL AND st.tenant_id = $2
		AND sr.parent_email_enc IS NOT NULL`, self, tenant.CommonTenantID) != 1 {
		t.Fatal("the source account, its student row or its consent evidence changed")
	}
	if count(ctx, t, s.platform, `SELECT count(*) FROM sis.reconciliation_issues WHERE issue_id = $1 AND status = 'open'
		AND resolution = 'merge_requested'`, issue) != 1 {
		t.Fatal("the reconciliation issue changed")
	}
	// Only audit rows (the refusals) may be added: no merge, placement or membership event, nothing for the modules.
	if after := count(ctx, t, s.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type <> 'audit.recorded'`); after != before {
		t.Fatalf("%d domain events written by the refused merges", after-before)
	}
}

// F135 T035 — F135-AC-30 (TC-AUTH-107), ADR-0032: the inactive-student cleanup applies to a self-registered student exactly
// like to a platform_common student of the same tenant (same days, same batch threshold, same soft-delete, same events);
// the job never reads account_source.
func TestSelfRegisteredCleanupLikeCommon(t *testing.T) {
	ctx := context.Background()
	s := newSelfRegEnv(ctx, t, nil, nil)
	reg := s.do(t, "POST", "/auth/game/register", "", idem(), regBody("lan.don", 4, dobFor(4), uuid.Must(uuid.NewV7())))
	if reg.status != 201 {
		t.Fatalf("register: %d %s", reg.status, reg.raw)
	}
	self := uuid.MustParse(reg.body["user_id"].(string))
	common := fixture{tenant: tenant.CommonTenantID.String(), school: tenant.CommonSchoolID.String()}
	ctl := enrolled(ctx, t, s.platform, common, "binh.don")
	// Both last played 400 days ago; the control is a platform_common account of the same grade.
	for _, id := range []uuid.UUID{self, ctl} {
		if _, err := s.platform.ExecContext(ctx, `UPDATE identity.users SET status = 'active', provisioned_at = now() - interval '500 days',
			last_login_at = now() - interval '400 days', account_source = CASE WHEN user_id = $2 THEN 'platform_common' ELSE account_source END
			WHERE user_id = $1`, id, ctl); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.platform.ExecContext(ctx, `UPDATE org.students SET grade_level = 4 WHERE student_id = $1`, ctl); err != nil {
		t.Fatal(err)
	}
	defaults, err := settingscfg.DefaultsFrom(config.Load())
	if err != nil {
		t.Fatal(err)
	}
	game, learning := newFakeParticipant("game"), newFakeParticipant("learning")
	cleanup := command.StudentCleanup{UoW: s.uow, Repo: write.CleanupRepo{}, Settings: write.SettingsRepo{}, Defaults: defaults,
		Saga: saga.Engine{UoW: s.uow, Repo: write.SagaRepo{}}, Participants: []port.StudentDataParticipant{game, learning},
		Lifecycle: write.LifecycleRepo{}, Events: s.deps.Events, Audit: s.deps.Audit}

	// Two due students out of two is above the batch threshold → awaiting approval with both as candidates.
	run, err := cleanup.RunTenant(ctx, tenant.CommonTenantID)
	if err != nil || run == nil || run.Status != "awaiting_approval" || run.Candidates != 2 {
		t.Fatalf("cleanup run: %+v %v", run, err)
	}
	if _, err := cleanup.Approve(authztest.Ctx(ctx, authztest.Platform("system_admin")), run.ID); err != nil {
		t.Fatalf("approve: %v", err)
	}
	run, err = cleanup.RunTenant(ctx, tenant.CommonTenantID)
	if err != nil || run.Status != "completed" || run.Cleaned != 2 {
		t.Fatalf("apply: %+v %v", run, err)
	}
	for _, id := range []uuid.UUID{self, ctl} {
		if count(ctx, t, s.platform, `SELECT count(*) FROM identity.users u JOIN org.students st ON st.student_id = u.user_id
			WHERE u.user_id = $1 AND u.delete_reason = 'inactive_cleanup' AND st.delete_reason = 'inactive_cleanup'`, id) != 1 {
			t.Fatalf("%s not cleaned like the other", id)
		}
		if count(ctx, t, s.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'student.cleaned_up'
			AND envelope::text LIKE '%' || $1 || '%'`, id.String()) != 1 {
			t.Fatalf("student.cleaned_up of %s", id)
		}
		if game.cleaned[id] != 1 || learning.cleaned[id] != 1 {
			t.Fatalf("participants of %s: game %d learning %d", id, game.cleaned[id], learning.cleaned[id])
		}
	}
	// The evidence of the self-registered student stays (soft-delete only, R21): terms_version/consented_at kept.
	if count(ctx, t, s.platform, `SELECT count(*) FROM identity.self_registrations WHERE user_id = $1 AND terms_version = '2026-11-28'
		AND consented_at IS NOT NULL`, self) != 1 {
		t.Fatal("consent evidence lost by the cleanup")
	}
}
