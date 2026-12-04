package command_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/placement"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/tenant"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// kcAccount is one user of fakeCommonKC.
type kcAccount struct {
	id, username, password, email string
	enabled, member               bool
	attrs                         map[string][]string
	roles                         []string
}

// fakeCommonKC is a TEST DOUBLE (R17) of the Keycloak Admin user endpoints used by createCommonTenantStudents; a
// step listed in fail returns a transient error that many times (a cold Keycloak answering UNAVAILABLE).
type fakeCommonKC struct {
	port.KeycloakAdmin
	users   map[string]*kcAccount // id → user
	fail    map[string]int
	creates int
}

func newCommonKC() *fakeCommonKC {
	return &fakeCommonKC{users: map[string]*kcAccount{}, fail: map[string]int{}}
}

var errKCDown = errors.New("keycloak: status 503: unavailable")

func (k *fakeCommonKC) step(name string) error {
	if k.fail[name] > 0 {
		k.fail[name]--
		return errKCDown
	}
	return nil
}

func (k *fakeCommonKC) byName(username string) *kcAccount {
	for _, u := range k.users {
		if strings.EqualFold(u.username, username) {
			return u
		}
	}
	return nil
}

func (k *fakeCommonKC) seed(u *kcAccount) *kcAccount {
	if u.attrs == nil {
		u.attrs = map[string][]string{}
	}
	k.users[u.id] = u
	return u
}

func (k *fakeCommonKC) CreateUser(_ context.Context, u port.KCNewUser) (string, error) {
	if err := k.step("create"); err != nil {
		return "", err
	}
	if k.byName(u.Username) != nil {
		return "", port.ErrKCConflict
	}
	k.creates++
	id := uuid.NewString()
	attrs := map[string][]string{}
	for n, v := range u.Attributes {
		attrs[n] = append([]string(nil), v...)
	}
	k.users[id] = &kcAccount{id: id, username: u.Username, email: u.Email, enabled: u.Enabled, attrs: attrs}
	return id, nil
}

func (k *fakeCommonKC) FindUserByUsername(_ context.Context, username string) (port.KCUser, error) {
	if err := k.step("find"); err != nil {
		return port.KCUser{}, err
	}
	u := k.byName(username)
	if u == nil {
		return port.KCUser{}, port.ErrKCNotFound
	}
	return port.KCUser{ID: u.id, Username: u.username, Enabled: u.enabled, Email: u.email}, nil
}

func (k *fakeCommonKC) UserAttribute(_ context.Context, id, name string) (string, error) {
	u, ok := k.users[id]
	if !ok {
		return "", port.ErrKCNotFound
	}
	if v := u.attrs[name]; len(v) > 0 {
		return v[0], nil
	}
	return "", nil
}

func (k *fakeCommonKC) SetPassword(_ context.Context, id, password string, _ bool) error {
	if err := k.step("password"); err != nil {
		return err
	}
	k.users[id].password = password
	return nil
}

func (k *fakeCommonKC) AddRealmRoles(_ context.Context, id string, roles ...string) error {
	if err := k.step("roles"); err != nil {
		return err
	}
	k.users[id].roles = append(k.users[id].roles, roles...)
	return nil
}

func (k *fakeCommonKC) AddOrganizationMember(_ context.Context, _, id string) error {
	if err := k.step("member"); err != nil {
		return err
	}
	k.users[id].member = true
	return nil
}

func (k *fakeCommonKC) DisableUser(_ context.Context, id string) error {
	if err := k.step("disable"); err != nil {
		return err
	}
	k.users[id].enabled = false
	return nil
}

func (k *fakeCommonKC) EnableUser(_ context.Context, id string) error {
	if err := k.step("enable"); err != nil {
		return err
	}
	k.users[id].enabled = true
	return nil
}

func (k *fakeCommonKC) UserRealmRoles(_ context.Context, id string) ([]string, error) {
	if err := k.step("realm_roles"); err != nil {
		return nil, err
	}
	return append([]string(nil), k.users[id].roles...), nil
}

// ExecuteActionsEmail records the UPDATE_PASSWORD email of a staff account (attrs "sent").
func (k *fakeCommonKC) ExecuteActionsEmail(_ context.Context, id string, _ ...string) error {
	k.users[id].attrs["sent"] = append(k.users[id].attrs["sent"], "1")
	return nil
}

// fakeCommonAccounts is an in-memory identity.users + identity.external_identities (soft-deleted rows included).
type fakeCommonAccounts struct {
	byUsername map[string]write.NewStudentAccount
	subjects   map[string]bool // issuer|subject of every identity, soft-deleted included
	failCreate int
	onCreate   func(a write.NewStudentAccount) error // replaces the insert when set
}

func newCommonAccounts() *fakeCommonAccounts {
	return &fakeCommonAccounts{byUsername: map[string]write.NewStudentAccount{}, subjects: map[string]bool{}}
}

func (f *fakeCommonAccounts) UsernameTaken(_ context.Context, username string) (bool, error) {
	_, ok := f.byUsername[strings.ToLower(username)]
	return ok, nil
}

func (f *fakeCommonAccounts) ExternalRefTaken(_ context.Context, issuer, subject string) (bool, error) {
	return f.subjects[issuer+"|"+subject], nil
}

func (f *fakeCommonAccounts) IdentityLinked(_ context.Context, issuer, subject string) (bool, error) {
	return f.subjects[issuer+"|"+subject], nil
}

func (f *fakeCommonAccounts) CreateStudent(_ context.Context, a write.NewStudentAccount) error {
	if f.onCreate != nil {
		return f.onCreate(a)
	}
	if f.failCreate > 0 {
		f.failCreate--
		return errors.New("db: connection reset")
	}
	if _, ok := f.byUsername[a.Username]; ok {
		return problem.New(problem.UsernameTaken, "")
	}
	f.byUsername[a.Username] = a
	f.subjects[a.Issuer+"|"+a.Subject] = true
	return nil
}

// commonStudents answers Placement for the accounts of fakeCommonAccounts.
type commonStudents struct{ accounts *fakeCommonAccounts }

func (s commonStudents) Placement(_ context.Context, id uuid.UUID) (*placement.Record, error) {
	for _, a := range s.accounts.byUsername {
		if a.UserID == id {
			return &placement.Record{Placement: placement.Placement{TenantID: a.TenantID, SchoolID: a.SchoolID, Grade: a.Grade, Active: true}}, nil
		}
	}
	return nil, nil
}

func (commonStudents) Move(context.Context, uuid.UUID, placement.Placement) error { return nil }
func (commonStudents) SetStatus(context.Context, uuid.UUID, string) error         { return nil }

const commonIssuer = "http://kc/realms/eduworld"

func commonHandler() (command.CreateCommonStudents, *fakeCommonKC, *fakeCommonAccounts) {
	tenants := newTenants()
	org := uuid.New()
	tenants.rows[tenant.CommonTenantID] = &tenant.Tenant{ID: tenant.CommonTenantID, Type: tenant.TypeCommon, Name: "Common",
		Status: tenant.StatusActive, OrgID: &org}
	kc, acc := newCommonKC(), newCommonAccounts()
	return command.CreateCommonStudents{UoW: &fakeUoW{}, Tenants: tenants, Accounts: acc, Students: commonStudents{accounts: acc}, KC: kc,
		Events: &fakeEvents{}, Audit: &fakeAudit{}, LocalIssuer: commonIssuer}, kc, acc
}

func createCommon(t *testing.T, h command.CreateCommonStudents, username string) command.CommonStudentResult {
	t.Helper()
	sa := authztest.Ctx(context.Background(), authztest.Platform("system_admin"))
	out, err := h.Handle(sa, command.CreateCommonStudentsInput{TenantID: tenant.CommonTenantID,
		Students: []command.CommonStudentInput{{Username: username, DisplayName: "Bot", GradeLevel: 4}}})
	if err != nil {
		t.Fatalf("Handle(%s) = %v", username, err)
	}
	if len(out.Results) != 1 {
		t.Fatalf("results = %+v", out.Results)
	}
	return out.Results[0]
}

// A Keycloak or database step after CreateUser fails (cold Keycloak answering UNAVAILABLE): the row fails with
// UNAVAILABLE, the Keycloak user it created is disabled, and the next request for the same username adopts that user
// instead of answering USERNAME_TAKEN forever (live run 2026-12-04, bot lb.f142.001).
func TestCreateCommonStudentLaterStepFailureIsRecoverable(t *testing.T) {
	for _, step := range []string{"password", "roles", "member", "db"} {
		t.Run(step, func(t *testing.T) {
			h, kc, acc := commonHandler()
			want := problem.Unavailable
			if step == "db" {
				acc.failCreate, want = 1, problem.Internal // a database error that is not a problem stays INTERNAL
			} else {
				kc.fail[step] = 1
			}
			first := createCommon(t, h, "lb.f142.001")
			if first.Status != "failed" || first.ErrorCode != string(want) {
				t.Fatalf("first attempt = %+v, want failed %s", first, want)
			}
			orphan := kc.byName("lb.f142.001")
			if orphan == nil || orphan.enabled {
				t.Fatalf("the Keycloak user of the failed attempt must stay disabled: %+v", orphan)
			}
			if len(acc.byUsername) != 0 {
				t.Fatalf("no EduWorld row after the failure: %+v", acc.byUsername)
			}

			retry := createCommon(t, h, "lb.f142.001")
			if retry.Status != "created" || retry.ErrorCode != "" || retry.InitialPassword == "" {
				t.Fatalf("retry = %+v, want created (the orphan is adopted, not USERNAME_TAKEN)", retry)
			}
			if kc.creates != 1 || len(kc.users) != 1 {
				t.Fatalf("one Keycloak user only: creates=%d users=%d", kc.creates, len(kc.users))
			}
			got := acc.byUsername["lb.f142.001"]
			if got.Subject != orphan.id || !acc.subjects[commonIssuer+"|"+orphan.id] {
				t.Fatalf("the account must link the adopted Keycloak user %s: %+v", orphan.id, got)
			}
			if retry.UserID == nil || *retry.UserID != got.UserID || orphan.attrs["eduworld_user_id"][0] != got.UserID.String() {
				t.Fatalf("user id = %v, row %s, attribute %v", retry.UserID, got.UserID, orphan.attrs["eduworld_user_id"])
			}
			if !orphan.enabled || orphan.password != retry.InitialPassword || !orphan.member || !hasRole(orphan.roles, "student") {
				t.Fatalf("adopted user not completed: %+v", orphan)
			}
		})
	}
}

func hasRole(roles []string, want string) bool {
	for _, r := range roles {
		if r == want {
			return true
		}
	}
	return false
}

// The retry path adopts only a disabled Keycloak user that this command created (marker attribute ew_provisioned_by =
// platform_common, a valid eduworld_user_id) and that no EduWorld identity links, soft-deleted ones included; any other
// holder of the username stays untouched and the row answers USERNAME_TAKEN.
func TestCreateCommonStudentRetryDoesNotAdoptForeignUsers(t *testing.T) {
	marker := map[string][]string{"ew_provisioned_by": {"platform_common"}, "eduworld_user_id": {uuid.NewString()}}
	cases := []struct {
		name   string
		user   kcAccount
		linked bool
	}{
		{name: "enabled user (live account or a request in flight)", user: kcAccount{enabled: true, attrs: marker}},
		{name: "disabled user without the marker (staff, legacy orphan)", user: kcAccount{attrs: map[string][]string{"eduworld_user_id": {uuid.NewString()}}}},
		{name: "disabled user with another source", user: kcAccount{attrs: map[string][]string{"ew_provisioned_by": {"self_registration"}, "eduworld_user_id": {uuid.NewString()}}}},
		{name: "disabled user without a valid eduworld_user_id", user: kcAccount{attrs: map[string][]string{"ew_provisioned_by": {"platform_common"}, "eduworld_user_id": {"x"}}}},
		{name: "disabled user already linked (locked, deactivated or anonymized account)", user: kcAccount{attrs: marker}, linked: true},
		{name: "disabled user holding the platform_staff realm role", user: kcAccount{attrs: marker, roles: []string{command.KCRealmRolePlatformStaff}}},
		{name: "disabled user with an email (staff)", user: kcAccount{attrs: marker, email: "nv@eduworld.test"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h, kc, acc := commonHandler()
			u := c.user
			u.id, u.username = uuid.NewString(), "hs.taken"
			held := kc.seed(&u)
			if c.linked {
				acc.subjects[commonIssuer+"|"+held.id] = true
			}
			res := createCommon(t, h, "hs.taken")
			if res.Status != "failed" || res.ErrorCode != string(problem.UsernameTaken) {
				t.Fatalf("result = %+v, want failed USERNAME_TAKEN", res)
			}
			if held.enabled != c.user.enabled || held.password != "" || len(held.roles) != len(c.user.roles) || held.member {
				t.Fatalf("a foreign Keycloak user must stay untouched: %+v", held)
			}
			if len(acc.byUsername) != 0 {
				t.Fatalf("no account: %+v", acc.byUsername)
			}
		})
	}
}

// A retry that adopts the orphan and fails again leaves it disabled (still adoptable); a Keycloak lookup failure on the
// retry is UNAVAILABLE, never USERNAME_TAKEN.
func TestCreateCommonStudentRetryFailsAgain(t *testing.T) {
	h, kc, acc := commonHandler()
	kc.fail["password"] = 2
	_ = createCommon(t, h, "hs.retry")
	again := createCommon(t, h, "hs.retry")
	if again.Status != "failed" || again.ErrorCode != string(problem.Unavailable) {
		t.Fatalf("second attempt = %+v, want UNAVAILABLE", again)
	}
	if u := kc.byName("hs.retry"); u == nil || u.enabled {
		t.Fatalf("the orphan must stay disabled after a failed adoption: %+v", u)
	}
	kc.fail["find"] = 1
	if r := createCommon(t, h, "hs.retry"); r.ErrorCode != string(problem.Unavailable) {
		t.Fatalf("lookup failure = %+v, want UNAVAILABLE", r)
	}
	if r := createCommon(t, h, "hs.retry"); r.Status != "created" || kc.creates != 1 || len(acc.byUsername) != 1 {
		t.Fatalf("final retry = %+v creates=%d", r, kc.creates)
	}
}

// Two requests adopt the same orphan and the other one commits first: the loser's database insert answers
// USERNAME_TAKEN and its compensation must not disable the Keycloak user the winner now links.
func TestCreateCommonStudentCompensationSparesLinkedUser(t *testing.T) {
	h, kc, acc := commonHandler()
	acc.onCreate = func(a write.NewStudentAccount) error {
		acc.subjects[a.Issuer+"|"+a.Subject] = true // the winner committed an account on the same Keycloak user
		return problem.New(problem.UsernameTaken, "")
	}
	res := createCommon(t, h, "hs.race")
	if res.ErrorCode != string(problem.UsernameTaken) {
		t.Fatalf("result = %+v, want USERNAME_TAKEN", res)
	}
	if u := kc.byName("hs.race"); u == nil || !u.enabled {
		t.Fatalf("a Keycloak user linked by a committed account must stay enabled: %+v", u)
	}
}
