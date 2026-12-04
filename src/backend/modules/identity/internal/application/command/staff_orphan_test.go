package command_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/write"
	domainauthz "github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// fakeStaffRepo is an in-memory identity.users + local identities of staff (soft-deleted rows included).
type fakeStaffRepo struct {
	byUsername map[string]write.NewStaff
	subjects   map[string]bool // issuer|subject, soft-deleted included
	failCreate int
	onCreate   func(s write.NewStaff) error // replaces the insert when set
}

func newStaffRepo() *fakeStaffRepo {
	return &fakeStaffRepo{byUsername: map[string]write.NewStaff{}, subjects: map[string]bool{}}
}

func (f *fakeStaffRepo) UsernameTaken(_ context.Context, username string) (bool, error) {
	_, ok := f.byUsername[strings.ToLower(username)]
	return ok, nil
}

func (f *fakeStaffRepo) EmailTaken(_ context.Context, email string, _ *uuid.UUID) (bool, error) {
	for _, s := range f.byUsername {
		if strings.EqualFold(s.Email, email) {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeStaffRepo) IdentityLinked(_ context.Context, issuer, subject string) (bool, error) {
	return f.subjects[issuer+"|"+subject], nil
}

func (f *fakeStaffRepo) CreateStaff(_ context.Context, s write.NewStaff) error {
	if f.onCreate != nil {
		return f.onCreate(s)
	}
	if f.failCreate > 0 {
		f.failCreate--
		return errors.New("db: connection reset")
	}
	f.byUsername[s.Username] = s
	f.subjects[s.Issuer+"|"+s.Subject] = true
	return nil
}

func (f *fakeStaffRepo) row(userID uuid.UUID) (*write.StaffRow, error) {
	for _, s := range f.byUsername {
		if s.UserID == userID {
			email := s.Email
			return &write.StaffRow{UserID: s.UserID, Username: s.Username, Email: &email, DisplayName: s.DisplayName, Status: "active",
				PrimaryTenantID: s.TenantID, KeycloakID: s.Subject, Version: 1}, nil
		}
	}
	return nil, problem.New(problem.NotFound, "")
}

func (f *fakeStaffRepo) Staff(_ context.Context, userID, _ uuid.UUID, _ string) (*write.StaffRow, error) {
	return f.row(userID)
}

func (f *fakeStaffRepo) PlatformStaff(_ context.Context, userID uuid.UUID, _ string) (*write.StaffRow, error) {
	return f.row(userID)
}

func (f *fakeStaffRepo) UpdateStaff(context.Context, *write.StaffRow) error { return nil }

// fakeGrantRepo grants one known role to the staff of fakeStaffRepo.
type fakeGrantRepo struct {
	staff *fakeStaffRepo
	roles map[uuid.UUID]write.RoleInfo
}

func (g fakeGrantRepo) Role(_ context.Context, id uuid.UUID, _ *uuid.UUID) (*write.RoleInfo, error) {
	r, ok := g.roles[id]
	if !ok {
		return nil, nil
	}
	return &r, nil
}

func (g fakeGrantRepo) Target(_ context.Context, userID uuid.UUID) (*write.GrantTarget, error) {
	for _, s := range g.staff.byUsername {
		if s.UserID == userID {
			return &write.GrantTarget{UserType: "staff", PrimaryTenantID: s.TenantID}, nil
		}
	}
	return nil, nil // unknown user
}

func (fakeGrantRepo) SchoolInTenant(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return true, nil
}
func (fakeGrantRepo) Insert(context.Context, *write.UserRoleRow) error           { return nil }
func (fakeGrantRepo) Get(context.Context, uuid.UUID) (*write.UserRoleRow, error) { return nil, nil }
func (fakeGrantRepo) Revoke(context.Context, uuid.UUID, uuid.UUID, string) error { return nil }
func (fakeGrantRepo) BumpUserVersion(context.Context, uuid.UUID) error           { return nil }

const staffIssuer = "http://kc/realms/eduworld"

type staffFixture struct {
	kc       *fakeCommonKC
	repo     *fakeStaffRepo
	tenant   uuid.UUID
	tenantH  command.Staff
	platform command.PlatformStaff
	tenantIn command.CreateStaffInput
	platIn   command.CreatePlatformStaffInput
}

func newStaffFixture() *staffFixture {
	kc, repo := newCommonKC(), newStaffRepo()
	tenantRole, platformRole := uuid.New(), uuid.New()
	grants := fakeGrantRepo{staff: repo, roles: map[uuid.UUID]write.RoleInfo{
		tenantRole:   {ID: tenantRole, Code: "school_admin", ScopeKind: domainauthz.KindTenant},
		platformRole: {ID: platformRole, Code: "content_admin", ScopeKind: domainauthz.KindPlatform},
	}}
	uow, events, au := &fakeUoW{}, &fakeEvents{}, &fakeAudit{}
	roles := command.UserRoles{UoW: uow, Repo: grants, Events: events, Audit: au}
	f := &staffFixture{kc: kc, repo: repo, tenant: uuid.New()}
	f.tenantH = command.Staff{UoW: uow, Repo: repo, Roles: roles, KC: kc, Events: events, Audit: au, LocalIssuer: staffIssuer}
	f.platform = command.PlatformStaff{UoW: uow, Repo: repo, Roles: roles, KC: kc, Events: events, Audit: au, LocalIssuer: staffIssuer}
	f.tenantIn = command.CreateStaffInput{Username: "gv.an", Email: "gv.an@truong.test", DisplayName: "Giáo viên An",
		Roles: []command.InitialRole{{RoleID: tenantRole, ScopeType: domainauthz.ScopeTenant}}}
	f.platIn = command.CreatePlatformStaffInput{Username: "nv.binh", Email: "nv.binh@eduworld.test", DisplayName: "Nhân viên Bình",
		RoleIDs: []uuid.UUID{platformRole}, Reason: "pilot team"}
	return f
}

func (f *staffFixture) createTenant(in command.CreateStaffInput) (write.StaffRow, error) {
	return f.tenantH.Create(authztest.Ctx(context.Background(), authztest.Staff(f.tenant, "tenant_admin")), in)
}

func (f *staffFixture) createPlatform(in command.CreatePlatformStaffInput) (write.StaffRow, error) {
	return f.platform.Create(authztest.Ctx(context.Background(), authztest.Platform("system_admin")), in)
}

// createTenantUser: the database step after CreateUser fails; the retry adopts the disabled orphan instead
// of USERNAME_TAKEN forever, links it and sends the UPDATE_PASSWORD email once.
func TestCreateTenantStaffLaterStepFailureIsRecoverable(t *testing.T) {
	f := newStaffFixture()
	f.repo.failCreate = 1
	if _, err := f.createTenant(f.tenantIn); err == nil {
		t.Fatal("the first attempt must fail")
	}
	orphan := f.kc.byName("gv.an")
	if orphan == nil || orphan.enabled || len(f.repo.byUsername) != 0 || len(orphan.attrs["sent"]) != 0 {
		t.Fatalf("after the failure: orphan %+v, rows %d", orphan, len(f.repo.byUsername))
	}
	out, err := f.createTenant(f.tenantIn)
	if err != nil {
		t.Fatalf("retry = %v, want the orphan adopted (not USERNAME_TAKEN)", err)
	}
	if f.kc.creates != 1 || len(f.kc.users) != 1 || out.KeycloakID != orphan.id || !orphan.enabled {
		t.Fatalf("adoption: creates=%d users=%d out=%+v orphan=%+v", f.kc.creates, len(f.kc.users), out, orphan)
	}
	if out.UserID.String() != orphan.attrs["eduworld_user_id"][0] || !f.repo.subjects[staffIssuer+"|"+orphan.id] {
		t.Fatalf("user id %s, attribute %v", out.UserID, orphan.attrs["eduworld_user_id"])
	}
	if len(orphan.attrs["sent"]) != 1 {
		t.Fatalf("UPDATE_PASSWORD email sent %d times", len(orphan.attrs["sent"]))
	}
}

// createPlatformUser: the realm role step or the database fails; the retry adopts the orphan (its platform_staff role
// is expected) and completes it.
func TestCreatePlatformStaffLaterStepFailureIsRecoverable(t *testing.T) {
	for _, step := range []string{"roles", "db"} {
		t.Run(step, func(t *testing.T) {
			f := newStaffFixture()
			if step == "db" {
				f.repo.failCreate = 1
			} else {
				f.kc.fail["roles"] = 1
			}
			_, err := f.createPlatform(f.platIn)
			if code(err) != problem.Unavailable && step == "roles" {
				t.Fatalf("first attempt = %v, want UNAVAILABLE", err)
			}
			if err == nil {
				t.Fatal("the first attempt must fail")
			}
			orphan := f.kc.byName("nv.binh")
			if orphan == nil || orphan.enabled {
				t.Fatalf("the orphan must stay disabled: %+v", orphan)
			}
			out, err := f.createPlatform(f.platIn)
			if err != nil {
				t.Fatalf("retry = %v, want the orphan adopted (not USERNAME_TAKEN)", err)
			}
			if f.kc.creates != 1 || out.KeycloakID != orphan.id || !orphan.enabled || !hasRole(orphan.roles, command.KCRealmRolePlatformStaff) {
				t.Fatalf("adoption: creates=%d out=%+v orphan=%+v", f.kc.creates, out, orphan)
			}
			if out.PrimaryTenantID != nil || len(orphan.attrs["sent"]) != 1 {
				t.Fatalf("platform staff row %+v, emails %d", out, len(orphan.attrs["sent"]))
			}
		})
	}
}

// The retry adopts only an orphan of the same command with the same email (and, for tenant staff, the same tenant and no
// platform_staff realm role); any other holder of the username stays untouched and the request answers USERNAME_TAKEN.
func TestCreateStaffRetryDoesNotAdoptForeignUsers(t *testing.T) {
	type holder struct {
		email  string
		attrs  map[string][]string
		roles  []string
		on     bool
		linked bool
	}
	tenantOrphan := func(tenant string) map[string][]string {
		return map[string][]string{"ew_provisioned_by": {"tenant_staff"}, "eduworld_user_id": {uuid.NewString()}, "ew_tenant": {tenant}}
	}
	platformOrphan := func() map[string][]string {
		return map[string][]string{"ew_provisioned_by": {"platform_staff"}, "eduworld_user_id": {uuid.NewString()}}
	}
	cases := []struct {
		name     string
		platform bool
		h        func(f *staffFixture) holder
	}{
		{"tenant: enabled user", false, func(f *staffFixture) holder {
			return holder{email: "gv.an@truong.test", attrs: tenantOrphan(f.tenant.String()), on: true}
		}},
		{"tenant: another email", false, func(f *staffFixture) holder {
			return holder{email: "nguoi.khac@truong.test", attrs: tenantOrphan(f.tenant.String())}
		}},
		{"tenant: no email (student orphan)", false, func(f *staffFixture) holder {
			return holder{attrs: map[string][]string{"ew_provisioned_by": {"platform_common"}, "eduworld_user_id": {uuid.NewString()}}}
		}},
		{"tenant: another tenant", false, func(f *staffFixture) holder {
			return holder{email: "gv.an@truong.test", attrs: tenantOrphan(uuid.NewString())}
		}},
		{"tenant: platform_staff realm role", false, func(f *staffFixture) holder {
			return holder{email: "gv.an@truong.test", attrs: tenantOrphan(f.tenant.String()), roles: []string{command.KCRealmRolePlatformStaff}}
		}},
		{"tenant: platform staff orphan", false, func(f *staffFixture) holder {
			return holder{email: "gv.an@truong.test", attrs: platformOrphan()}
		}},
		{"tenant: no marker (legacy orphan)", false, func(f *staffFixture) holder {
			return holder{email: "gv.an@truong.test", attrs: map[string][]string{"eduworld_user_id": {uuid.NewString()}, "ew_tenant": {f.tenant.String()}}}
		}},
		{"tenant: already linked", false, func(f *staffFixture) holder {
			return holder{email: "gv.an@truong.test", attrs: tenantOrphan(f.tenant.String()), linked: true}
		}},
		{"platform: tenant staff orphan", true, func(f *staffFixture) holder {
			return holder{email: "nv.binh@eduworld.test", attrs: tenantOrphan(f.tenant.String())}
		}},
		{"platform: another email", true, func(f *staffFixture) holder {
			return holder{email: "khac@eduworld.test", attrs: platformOrphan()}
		}},
		{"platform: student realm role", true, func(f *staffFixture) holder {
			return holder{email: "nv.binh@eduworld.test", attrs: platformOrphan(), roles: []string{"student"}}
		}},
		{"platform: invalid eduworld_user_id", true, func(f *staffFixture) holder {
			return holder{email: "nv.binh@eduworld.test", attrs: map[string][]string{"ew_provisioned_by": {"platform_staff"}, "eduworld_user_id": {"x"}}}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newStaffFixture()
			h := c.h(f)
			username := "gv.an"
			if c.platform {
				username = "nv.binh"
			}
			held := f.kc.seed(&kcAccount{id: uuid.NewString(), username: username, email: h.email, enabled: h.on, attrs: h.attrs,
				roles: append([]string(nil), h.roles...)})
			if h.linked {
				f.repo.subjects[staffIssuer+"|"+held.id] = true
			}
			var err error
			if c.platform {
				_, err = f.createPlatform(f.platIn)
			} else {
				_, err = f.createTenant(f.tenantIn)
			}
			if code(err) != problem.UsernameTaken {
				t.Fatalf("err = %v, want USERNAME_TAKEN", err)
			}
			if held.enabled != h.on || len(held.roles) != len(h.roles) || len(held.attrs["sent"]) != 0 || len(f.repo.byUsername) != 0 {
				t.Fatalf("a foreign Keycloak user must stay untouched: %+v", held)
			}
		})
	}
}

// A lookup failure on the retry is UNAVAILABLE (retryable), never USERNAME_TAKEN; a failed adoption leaves the orphan
// disabled and still adoptable.
func TestCreateStaffRetryFailsAgain(t *testing.T) {
	f := newStaffFixture()
	f.repo.failCreate = 2
	_, _ = f.createTenant(f.tenantIn)
	if _, err := f.createTenant(f.tenantIn); code(err) == problem.UsernameTaken || err == nil {
		t.Fatalf("second attempt = %v, want the database error", err)
	}
	if u := f.kc.byName("gv.an"); u == nil || u.enabled {
		t.Fatalf("the orphan must stay disabled after a failed adoption: %+v", u)
	}
	f.kc.fail["realm_roles"] = 1
	if _, err := f.createTenant(f.tenantIn); code(err) != problem.Unavailable {
		t.Fatalf("lookup failure = %v, want UNAVAILABLE", err)
	}
	if _, err := f.createTenant(f.tenantIn); err != nil || f.kc.creates != 1 {
		t.Fatalf("final retry = %v creates=%d", err, f.kc.creates)
	}
}

// The other request committed an account on the same Keycloak user first: the compensation must not disable it.
func TestCreateStaffCompensationSparesLinkedUser(t *testing.T) {
	f := newStaffFixture()
	f.repo.onCreate = func(s write.NewStaff) error {
		f.repo.subjects[s.Issuer+"|"+s.Subject] = true
		return problem.New(problem.UsernameTaken, "")
	}
	if _, err := f.createTenant(f.tenantIn); code(err) != problem.UsernameTaken {
		t.Fatalf("err = %v, want USERNAME_TAKEN", err)
	}
	if u := f.kc.byName("gv.an"); u == nil || !u.enabled {
		t.Fatalf("a Keycloak user linked by a committed account must stay enabled: %+v", u)
	}
}
