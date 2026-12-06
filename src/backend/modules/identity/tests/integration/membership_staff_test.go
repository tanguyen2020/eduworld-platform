//go:build integration

package integration

import (
	"context"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/seed"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

func (k *kcMembers) UserRealmRoles(_ context.Context, id string) ([]string, error) {
	return slices.Clone(k.roles[id]), nil
}

func (k *kcMembers) RemoveRealmRoles(_ context.Context, id string, roles ...string) error {
	for _, r := range roles {
		k.calls = append(k.calls, "remove_role:"+r)
	}
	k.roles[id] = slices.DeleteFunc(k.roles[id], func(r string) bool { return slices.Contains(roles, r) })
	return nil
}

func (k *kcMembers) AddRealmRoles(_ context.Context, id string, roles ...string) error {
	for _, r := range roles {
		k.calls = append(k.calls, "add_role:"+r)
	}
	return k.kcUsers.AddRealmRoles(context.Background(), id, roles...)
}

// F010-AC-21: on user_role.changed the worker adds the staff to the Organization of every tenant with a valid
// UserRole and maps the realm roles tenant_staff/platform_staff from the valid UserRoles (DB wins, KEYCLOAK_SSO §4);
// revoking them removes the roles and revokes the sessions; a student never gets a staff role.
func TestMembershipSyncStaffRealmRoles(t *testing.T) {
	ctx := context.Background()
	e := setup(ctx, t)
	issuer := "http://kc/realms/eduworld" // issuer of staffUser
	b := seedTenant(ctx, t, e.platform, "pgd-staff-kc")
	bOrg := uuid.New()
	if _, err := e.platform.ExecContext(ctx, `UPDATE platform.tenants SET keycloak_org_id = $1 WHERE tenant_id = $2 AND deleted_at IS NULL`, bOrg, b.tenant); err != nil {
		t.Fatal(err)
	}
	kc := &kcMembers{kcUsers: newKCUsers(), orgsOf: map[string]map[string]bool{}, attrs: map[string]map[string][]string{bOrg.String(): {"tenant_id": {b.tenant}}}}
	sync := command.SyncUserMembership{Reader: read.MembershipModel{Session: e.read, LocalIssuer: issuer}, KC: kc, Events: e.deps.Events, Audit: e.deps.Audit}
	scopeB, _ := authz.EventScope(uuid.MustParse(b.tenant))
	scopePlatform, _ := authz.SystemPlatformScope("membership-sync")
	runIn := func(sc tenancy.Scope, user uuid.UUID) []string {
		t.Helper()
		kc.calls = nil
		if err := e.uow.InTenantTx(ctx, sc, func(ctx context.Context) error { return sync.Handle(ctx, user) }); err != nil {
			t.Fatal(err)
		}
		return kc.calls
	}
	run := func(user uuid.UUID) []string { t.Helper(); return runIn(scopeB, user) }

	staff := staffUser(ctx, t, e, "ad.kc.staff", &b.tenant)
	kcID := "kc-ad.kc.staff"
	kc.roles[kcID] = []string{"default-roles-eduworld"}

	// A first tenant role: Organization of B + tenant_staff.
	grantRole(ctx, t, e, staff, "school_admin", &b.tenant, "tenant", nil, "NULL")
	if calls := run(staff); !slices.Equal(calls, []string{"add:" + bOrg.String(), "add_role:tenant_staff"}) {
		t.Fatalf("tenant grant calls = %v", calls)
	}
	// Redelivery: nothing to do.
	if calls := run(staff); len(calls) != 0 {
		t.Fatalf("redelivery calls = %v", calls)
	}
	// Every tenant UserRole revoked (soft-delete): Organization and tenant_staff removed, sessions revoked; the default
	// realm role stays.
	if _, err := e.platform.ExecContext(ctx, `UPDATE identity.user_roles SET deleted_at = now(), delete_reason = 'revoked' WHERE user_id = $1`, staff); err != nil {
		t.Fatal(err)
	}
	if calls, want := run(staff), []string{"remove:" + bOrg.String(), "remove_role:tenant_staff", "logout"}; !slices.Equal(calls, want) {
		t.Fatalf("revoke calls = %v, want %v", calls, want)
	}
	if !slices.Equal(kc.roles[kcID], []string{"default-roles-eduworld"}) {
		t.Fatalf("realm roles = %v", kc.roles[kcID])
	}

	// Platform staff (no home tenant, a platform UserRole): platform_staff added, then removed with a logout when the
	// role expires.
	ops := staffUser(ctx, t, e, "sa.kc.staff", nil)
	kc.roles["kc-sa.kc.staff"] = []string{"default-roles-eduworld"}
	grantRole(ctx, t, e, ops, "system_admin", nil, "platform", nil, "NULL")
	if calls := runIn(scopePlatform, ops); !slices.Equal(calls, []string{"add_role:platform_staff"}) {
		t.Fatalf("platform grant calls = %v", calls)
	}
	if _, err := e.platform.ExecContext(ctx, `UPDATE identity.user_roles SET valid_to = now() - interval '1 minute' WHERE user_id = $1`, ops); err != nil {
		t.Fatal(err)
	}
	if calls, want := runIn(scopePlatform, ops), []string{"remove_role:platform_staff", "logout"}; !slices.Equal(calls, want) {
		t.Fatalf("platform revoke calls = %v, want %v", calls, want)
	}
	for user, want := range map[uuid.UUID]int{staff: 2, ops: 2} {
		if n := count(ctx, t, e.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'audit.recorded'
			AND envelope->'payload'->>'action' = 'tenant_membership.synced' AND envelope->'payload'->>'target_id' = $1`, user.String()); n != want {
			t.Fatalf("tenant_membership.synced audits of %s = %d, want %d (grant, revoke)", user, n, want)
		}
	}

	// A student never gets tenant_staff: the database refuses a portal UserRole for a student (the reader also requires
	// user_type = staff, unit test TestSyncUserMembershipStaffRealmRoles), and a sync of the student adds no staff role.
	stu := uuid.New()
	if _, err := e.platform.ExecContext(ctx, `INSERT INTO identity.users (user_id, created_at, updated_at, provisioned_at, status, user_type, username, display_name,
		primary_tenant_id) VALUES ($1, now(), now(), now(), 'active', 'student', 'hs.kc.role', 'HS', $2)`, stu, b.tenant); err != nil {
		t.Fatal(err)
	}
	if _, err := e.platform.ExecContext(ctx, `INSERT INTO identity.external_identities (external_identity_id, created_at, updated_at, issuer, subject, user_id)
		VALUES ($1, now(), now(), $2, 'kc-hs.kc.role', $3)`, uuid.New(), issuer, stu); err != nil {
		t.Fatal(err)
	}
	kc.roles["kc-hs.kc.role"] = []string{"student"}
	if _, err := e.platform.ExecContext(ctx, `INSERT INTO identity.user_roles (user_role_id, tenant_id, created_at, updated_at, user_id, role_id, scope_type,
		valid_from, granted_by, source) VALUES ($1, $2::uuid, now(), now(), $3, $4, 'tenant', now(), $3, 'manual')`,
		uuid.New(), b.tenant, stu, seed.RoleID("school_admin")); err == nil {
		t.Fatal("a student was granted a portal role")
	}
	for _, c := range run(stu) {
		if c == "add_role:tenant_staff" {
			t.Fatalf("student got tenant_staff: %v", kc.calls)
		}
	}
	if !slices.Equal(kc.roles["kc-hs.kc.role"], []string{"student"}) {
		t.Fatalf("student realm roles = %v", kc.roles["kc-hs.kc.role"])
	}
}
