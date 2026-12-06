package command_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/read"
)

// staffKC is a fake Keycloak with realm roles and Organization membership of one user (fake adapter: no live
// Keycloak call in tests).
type staffKC struct {
	port.KeycloakAdmin
	roles   map[string]bool
	orgs    map[string]bool
	calls   []string
	failGet error
}

func (k *staffKC) ListMemberOrganizations(context.Context, string) ([]port.KCOrganization, error) {
	var out []port.KCOrganization
	for o := range k.orgs {
		out = append(out, port.KCOrganization{ID: o})
	}
	return out, nil
}
func (k *staffKC) AddOrganizationMember(_ context.Context, org, _ string) error {
	k.calls = append(k.calls, "add_org")
	k.orgs[org] = true
	return nil
}
func (k *staffKC) RemoveOrganizationMember(_ context.Context, org, _ string) error {
	k.calls = append(k.calls, "remove_org")
	delete(k.orgs, org)
	return nil
}
func (k *staffKC) UserRealmRoles(context.Context, string) ([]string, error) {
	if k.failGet != nil {
		return nil, k.failGet
	}
	var out []string
	for r := range k.roles {
		out = append(out, r)
	}
	slices.Sort(out)
	return out, nil
}
func (k *staffKC) AddRealmRoles(_ context.Context, _ string, roles ...string) error {
	for _, r := range roles {
		k.calls = append(k.calls, "add_role:"+r)
		k.roles[r] = true
	}
	return nil
}
func (k *staffKC) RemoveRealmRoles(_ context.Context, _ string, roles ...string) error {
	for _, r := range roles {
		k.calls = append(k.calls, "remove_role:"+r)
		delete(k.roles, r)
	}
	return nil
}
func (k *staffKC) LogoutUser(context.Context, string) error {
	k.calls = append(k.calls, "logout")
	return nil
}

type fixedMembership struct{ m read.UserMembership }

func (f *fixedMembership) MembershipOf(context.Context, uuid.UUID) (read.UserMembership, error) {
	return f.m, nil
}

// F010-AC-21: user_role.changed → the realm roles tenant_staff/platform_staff follow the valid UserRoles; other
// realm roles are never touched; removing a staff role revokes the sessions; a redelivery changes nothing.
func TestSyncUserMembershipStaffRealmRoles(t *testing.T) {
	ctx := context.Background()
	org := uuid.New()
	reader := &fixedMembership{m: read.UserMembership{KeycloakUserID: "kc-1", Tenants: []read.TenantOrg{{TenantID: uuid.New(), OrgID: &org}},
		TenantStaff: true}}
	kc := &staffKC{roles: map[string]bool{"default-roles-eduworld": true}, orgs: map[string]bool{}}
	aud := &fakeAudit{}
	h := command.SyncUserMembership{Reader: reader, KC: kc, Events: &fakeEvents{}, Audit: aud}

	// Grant of a first tenant role: Organization + tenant_staff, no logout.
	if err := h.Handle(ctx, uuid.New()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(kc.calls, []string{"add_org", "add_role:tenant_staff"}) || !kc.roles["tenant_staff"] || kc.roles["platform_staff"] {
		t.Fatalf("grant: calls=%v roles=%v", kc.calls, kc.roles)
	}
	if len(aud.events) != 1 || !slices.Equal(aud.events[0].Metadata["realm_roles_added"].([]string), []string{"tenant_staff"}) {
		t.Fatalf("audit = %+v", aud.events)
	}
	// Redelivery: nothing changes, no audit.
	kc.calls, aud.events = nil, nil
	if err := h.Handle(ctx, uuid.New()); err != nil || len(kc.calls) != 0 || len(aud.events) != 0 {
		t.Fatalf("redelivery: %v calls=%v audit=%d", err, kc.calls, len(aud.events))
	}
	// A platform role is granted as well: platform_staff added, tenant_staff kept.
	reader.m.PlatformStaff = true
	if err := h.Handle(ctx, uuid.New()); err != nil || !slices.Equal(kc.calls, []string{"add_role:platform_staff"}) {
		t.Fatalf("platform grant: %v calls=%v", err, kc.calls)
	}
	// Every role revoked: both staff roles removed (default role kept), sessions revoked.
	kc.calls, aud.events = nil, nil
	reader.m.TenantStaff, reader.m.PlatformStaff, reader.m.Tenants = false, false, nil
	if err := h.Handle(ctx, uuid.New()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(kc.calls, []string{"remove_org", "remove_role:tenant_staff", "remove_role:platform_staff", "logout"}) {
		t.Fatalf("revoke: calls=%v", kc.calls)
	}
	if !kc.roles["default-roles-eduworld"] || len(kc.roles) != 1 {
		t.Fatalf("roles after revoke = %v", kc.roles)
	}
	if len(aud.events) != 1 || !slices.Equal(aud.events[0].Metadata["realm_roles_removed"].([]string), []string{"tenant_staff", "platform_staff"}) {
		t.Fatalf("audit = %+v", aud.events)
	}

	// A platform role revoked while the tenant role stays: only platform_staff removed, sessions revoked.
	kc.roles = map[string]bool{"tenant_staff": true, "platform_staff": true}
	kc.calls = nil
	reader.m.TenantStaff = true
	if err := h.Handle(ctx, uuid.New()); err != nil || !slices.Equal(kc.calls, []string{"remove_role:platform_staff", "logout"}) {
		t.Fatalf("platform revoke: %v calls=%v", err, kc.calls)
	}

	// A student (no staff flags) keeps its realm role student.
	kc.roles = map[string]bool{"student": true}
	kc.calls = nil
	reader.m.TenantStaff = false
	if err := h.Handle(ctx, uuid.New()); err != nil || len(kc.calls) != 0 || !kc.roles["student"] {
		t.Fatalf("student: %v calls=%v roles=%v", err, kc.calls, kc.roles)
	}

	// Keycloak error: returned so the consumer retries (F010-AC-23).
	kc.failGet = errors.New("keycloak down")
	if err := h.Handle(ctx, uuid.New()); err == nil {
		t.Fatal("keycloak error swallowed")
	}
}
