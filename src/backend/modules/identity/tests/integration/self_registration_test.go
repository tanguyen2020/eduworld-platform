//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	portwrite "github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/query"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/gamelogin"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/selfreg"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/tenant"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/read"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/persistence/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/regterms"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/selfregcfg"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/selfregcrypto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/infrastructure/settingscfg"
	identityhttp "github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/presentation/http"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/config"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/idempotency"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/page"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/testkit"
)

// kcSelfReg is a TEST DOUBLE of port.KeycloakSelfRegistration (F135): users with their password, attributes, roles,
// Organization members, enabled flag; a password "weak" is refused like the realm password policy (nothing created).
type kcSelfReg struct {
	mu        sync.Mutex
	byName    map[string]string            // username → id
	attrs     map[string]map[string]string // id → attributes
	passwords map[string]string            // id → password
	enabled   map[string]bool
	roles     map[string][]string
	members   map[string]bool
	logouts   map[string]int
}

func newKCSelfReg() *kcSelfReg {
	return &kcSelfReg{byName: map[string]string{}, attrs: map[string]map[string]string{}, passwords: map[string]string{},
		enabled: map[string]bool{}, roles: map[string][]string{}, members: map[string]bool{}, logouts: map[string]int{}}
}

func (k *kcSelfReg) CreateUserWithPassword(_ context.Context, u port.KCNewUser, pw []byte) (string, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if _, ok := k.byName[u.Username]; ok {
		return "", port.ErrKCConflict
	}
	if string(pw) == "weak" {
		return "", port.ErrKCPasswordPolicy
	}
	id := uuid.NewString()
	k.byName[u.Username], k.passwords[id], k.enabled[id] = id, string(pw), u.Enabled
	k.attrs[id] = map[string]string{}
	for n, v := range u.Attributes {
		k.attrs[id][n] = v[0]
	}
	return id, nil
}
func (k *kcSelfReg) ResetPassword(_ context.Context, id string, pw []byte) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if string(pw) == "weak" {
		return port.ErrKCPasswordPolicy
	}
	k.passwords[id] = string(pw)
	return nil
}
func (k *kcSelfReg) AddRealmRoles(_ context.Context, id string, roles ...string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.roles[id] = append(k.roles[id], roles...)
	return nil
}
func (k *kcSelfReg) AddOrganizationMember(_ context.Context, _, id string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.members[id] = true
	return nil
}
func (k *kcSelfReg) FindUserByAttribute(_ context.Context, name, value string) (port.KCUser, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	for un, id := range k.byName {
		if k.attrs[id][name] == value {
			return port.KCUser{ID: id, Username: un, Enabled: k.enabled[id]}, nil
		}
	}
	return port.KCUser{}, port.ErrKCNotFound
}
func (k *kcSelfReg) UserAttribute(_ context.Context, id, name string) (string, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.attrs[id][name], nil
}
func (k *kcSelfReg) EnableUser(_ context.Context, id string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.enabled[id] = true
	return nil
}
func (k *kcSelfReg) DisableUser(_ context.Context, id string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.enabled[id] = false
	return nil
}
func (k *kcSelfReg) LogoutUser(_ context.Context, id string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.logouts[id]++
	return nil
}

// failingAccounts is a TEST DOUBLE of the account repository that fails CreateStudent n times (compensation, F135-AC-05).
type failingAccounts struct {
	write.AccountRepo
	mu    sync.Mutex
	fails int
}

func (f *failingAccounts) CreateStudent(ctx context.Context, a portwrite.NewStudentAccount) error {
	f.mu.Lock()
	if f.fails > 0 {
		f.fails--
		f.mu.Unlock()
		return errors.New("test double: database down")
	}
	f.mu.Unlock()
	return f.AccountRepo.CreateStudent(ctx, a)
}

// mailbox is a TEST DOUBLE of port.StaffMailer: it keeps the parent emails (address + link) the job would send.
type mailbox struct {
	mu   sync.Mutex
	sent []port.StaffMail
}

func (m *mailbox) SendStaffMail(_ context.Context, s port.StaffMail) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, s)
	return nil
}

// fixedCurfew is a TEST DOUBLE of port.CurfewSource.
type fixedCurfew struct{ c gamelogin.Curfew }

func (f fixedCurfew) EffectiveCurfew(context.Context, uuid.UUID, *uuid.UUID) (gamelogin.Curfew, error) {
	return f.c, nil
}

type selfRegEnv struct {
	*httpEnv
	kc       *kcSelfReg
	accounts *failingAccounts
	revoker  *revokeRecorder
	cmd      command.SelfRegistration
	mail     *mailbox
	staff    command.StaffMail
	settings command.Settings
	saTok    string
	tenTok   string
}

func testKey(b byte) string { return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{b}, 32)) }

func newSelfRegEnv(ctx context.Context, t *testing.T, tune func(*command.SelfRegistrationConfig), curfew port.CurfewSource) *selfRegEnv {
	t.Helper()
	e := setup(ctx, t)
	if _, err := e.platform.ExecContext(ctx, `UPDATE platform.tenants SET keycloak_org_id = $1 WHERE tenant_id = $2 AND deleted_at IS NULL`,
		uuid.New(), tenant.CommonTenantID); err != nil {
		t.Fatal(err)
	}
	idp := httpxtest.NewIDP(t)
	res := &httpxtest.Resolver{}
	spec, err := httpx.LoadSpec(ctx, filepath.Join(testkit.RepoRoot(t), "specs", "openapi", "eduworld-api.v1.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	srv, err := httpx.NewServer(httpx.Deps{Auth: idp.AuthConfig(), Keys: idp.JWKS(t), Resolver: res, Spec: spec,
		Idempotency: idempotency.NewStore(e.app, 0, nil)})
	if err != nil {
		t.Fatal(err)
	}
	defaults, err := settingscfg.DefaultsFrom(config.Load())
	if err != nil {
		t.Fatal(err)
	}
	crypto, err := selfregcrypto.New(testKey(1), testKey(2), selfregcrypto.Argon2Params{MemoryKiB: 64, Time: 1, Threads: 1})
	if err != nil {
		t.Fatal(err)
	}
	terms, err := regterms.Load()
	if err != nil {
		t.Fatal(err)
	}
	loc := time.FixedZone("ICT", 7*3600)
	cfg, err := selfregcfg.ConfigFrom(config.Load(), loc)
	if err != nil {
		t.Fatal(err)
	}
	if tune != nil {
		tune(&cfg)
	}
	metrics, _ := selfregcfg.NewMetrics(nil)
	settingsGet := query.Settings{Reader: read.SettingsModel{Session: e.read}, Defaults: defaults}
	s := &selfRegEnv{kc: newKCSelfReg(), accounts: &failingAccounts{}, revoker: &revokeRecorder{}, mail: &mailbox{}}
	s.cmd = command.SelfRegistration{UoW: e.uow, Tenants: write.TenantRepo{}, Accounts: s.accounts, Students: write.StudentRepo{},
		Repo: write.SelfRegistrationRepo{}, Deliveries: write.EmailDeliveryRepo{}, KC: s.kc, Sessions: s.revoker, Crypto: crypto,
		Terms: terms, Switch: settingsGet, Curfew: curfew, Events: e.deps.Events, Audit: e.deps.Audit, Metrics: metrics,
		LocalIssuer: localIssuer, Issuers: []string{localIssuer}, Cfg: cfg}
	s.settings = command.Settings{UoW: e.uow, Repo: write.SettingsRepo{}, Events: e.deps.Events, Audit: e.deps.Audit, Defaults: defaults}
	if err := identityhttp.RegisterSelfRegistration(srv, identityhttp.SelfRegistrationHandlers{Register: s.cmd,
		Evidence: command.SelfRegistrationEvidence{UoW: e.uow, Repo: write.SelfRegistrationRepo{}, Crypto: crypto, Audit: e.deps.Audit},
		Terms:    query.RegistrationTerms{Terms: terms, Crypto: crypto, Settings: settingsGet}}); err != nil {
		t.Fatal(err)
	}
	if err := identityhttp.RegisterSettings(srv, identityhttp.SettingsHandlers{Settings: s.settings, SettingsGet: settingsGet}); err != nil {
		t.Fatal(err)
	}
	codec, _ := page.NewCodec([]byte(strings.Repeat("k", 32)))
	if err := identityhttp.Register(srv, identityhttp.Handlers{Org: query.Org{Model: read.OrgModel{Session: e.read}, Cursors: codec}}); err != nil {
		t.Fatal(err)
	}
	if err := identityhttp.RegisterLifecycle(srv, identityhttp.LifecycleHandlers{
		ResetPassword: command.ResetStudentPassword{UoW: e.uow, Repo: write.LifecycleRepo{}, KC: kcPasswordOf{s.kc}, Sessions: s.revoker,
			Events: e.deps.Events, Audit: e.deps.Audit, Issuers: []string{localIssuer}, SelfReg: write.SelfRegistrationRepo{}, Crypto: crypto}}); err != nil {
		t.Fatal(err)
	}
	s.staff = command.StaffMail{UoW: e.uow, Deliveries: write.EmailDeliveryRepo{}, Directory: write.StaffDirectoryRepo{}, Mailer: s.mail,
		Audit: e.deps.Audit, Parents: &command.ParentMail{Repo: write.SelfRegistrationRepo{}, Crypto: crypto, PortalBase: "https://portal.test",
			ConfirmTTL: cfg.ConfirmTTL, ResetTTL: cfg.ResetTTL}}
	hs := httptest.NewServer(srv)
	t.Cleanup(hs.Close)
	s.httpEnv = &httpEnv{env: e, srv: hs, idp: idp, res: res}
	now := time.Now()
	sa := authztest.Platform("system_admin").PrincipalData
	sa.UserID = uuid.New()
	res.Set("kc-sa", sa)
	s.saTok = idp.Token("kc-sa", httpxtest.PortalClient, now)
	other := authztest.Staff(uuid.New(), "tenant_admin").PrincipalData // a tenant role of another tenant
	other.UserID = uuid.New()
	res.Set("kc-ten", other)
	s.tenTok = idp.Token("kc-ten", httpxtest.PortalClient, now)
	return s
}

// kcPasswordOf adapts the self-registration double to port.KeycloakPasswordAdmin (resetStudentPassword).
type kcPasswordOf struct{ k *kcSelfReg }

func (a kcPasswordOf) SetPassword(ctx context.Context, id, pw string, _ bool) error {
	return a.k.ResetPassword(ctx, id, []byte(pw))
}

var codeRe = regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}$`)

func regBody(username string, grade int, dob string, device uuid.UUID) map[string]any {
	return map[string]any{"username": username, "password": "Mat-khau-2026", "grade_level": grade, "date_of_birth": dob,
		"device_id": device.String(), "platform": "android", "client_version": "0.9.0",
		"parent_consent": map[string]any{"accepted": true, "terms_version": "2026-11-28"}}
}

func idem() map[string]string { return map[string]string{"Idempotency-Key": ids.New().String()} }

// dobFor returns a birth date that fits the grade in the current school year.
func dobFor(grade int) string {
	y := selfreg.SchoolYear(time.Now(), time.FixedZone("ICT", 7*3600)) - (grade + 5)
	return fmt.Sprintf("%04d-03-01", y)
}

func outboxText(ctx context.Context, t *testing.T, e *env) string {
	t.Helper()
	var s string
	if err := e.relay.QueryRowContext(ctx, `SELECT coalesce(string_agg(envelope::text, ' '), '') FROM infra.outbox_events`).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

// F135-AC-03, AC-04, AC-11, AC-12, AC-17, AC-24: one registration creates the Keycloak user (role student, member of the
// common Organization), the user (no name), the student of the virtual school, the evidence, the hashed recovery code, the
// parent email delivery, audit and outbox events without PII; a replay has no recovery code; another body is 409.
func TestRegisterStudentCreates(t *testing.T) {
	ctx := context.Background()
	s := newSelfRegEnv(ctx, t, nil, nil)
	dev := uuid.Must(uuid.NewV7())
	body := regBody(" Lan.Choi ", 4, dobFor(4), dev)
	body["parent_email"] = "Me.Cua.Lan@Gmail.com"
	k := idem()

	terms := s.do(t, "GET", "/auth/game/registration-terms", "", map[string]string{"Accept-Language": "vi-VN"}, nil)
	if terms.status != 200 || terms.body["enabled"] != true || terms.body["terms_version"] != "2026-11-28" || terms.body["locale"] != "vi" {
		t.Fatalf("terms: %d %s", terms.status, terms.raw)
	}
	if r := s.do(t, "POST", "/auth/game/register", "", nil, body); r.status != 428 {
		t.Fatalf("no Idempotency-Key: %d %s", r.status, r.raw)
	}
	r := s.do(t, "POST", "/auth/game/register", "", k, body)
	if r.status != 201 || r.header.Get("Cache-Control") != "no-store" || r.body["username"] != "lan.choi" || r.body["recovery_code_redacted"] != false {
		t.Fatalf("register: %d %s %v", r.status, r.raw, r.header)
	}
	code, _ := r.body["recovery_code"].(string)
	if !codeRe.MatchString(code) {
		t.Fatalf("recovery code %q", code)
	}
	uid := r.body["user_id"].(string)
	kcID := s.kc.byName["lan.choi"]
	if kcID == "" || !s.kc.enabled[kcID] || s.kc.roles[kcID][0] != "student" || !s.kc.members[kcID] || s.kc.attrs[kcID]["eduworld_user_id"] != uid {
		t.Fatal("Keycloak user, role, Organization member or eduworld_user_id missing")
	}
	// Rows: no name, common tenant, virtual school, grade 4, account_source, encrypted birth date.
	if n := count(ctx, t, s.platform, `SELECT count(*) FROM identity.users u JOIN org.students st ON st.student_id = u.user_id
		WHERE u.user_id = $1 AND u.user_type = 'student' AND u.primary_tenant_id = $2 AND u.display_name IS NULL
		AND u.account_source = 'self_registration' AND st.school_id = $3 AND st.grade_level = 4 AND st.full_name = ''
		AND st.date_of_birth_enc IS NOT NULL AND position(convert_to($4, 'UTF8') in st.date_of_birth_enc) = 0`,
		uid, tenant.CommonTenantID, tenant.CommonSchoolID, dobFor(4)); n != 1 {
		t.Fatal("user/student rows (no name, encrypted birth date) missing")
	}
	if n := count(ctx, t, s.platform, `SELECT count(*) FROM identity.external_identities WHERE user_id = $1 AND issuer = $2 AND subject = $3`,
		uid, localIssuer, kcID); n != 1 {
		t.Fatal("external identity missing")
	}
	// AC-11: evidence with server time, terms version, HMAC of the device (not the raw id), platform, client version.
	if n := count(ctx, t, s.platform, `SELECT count(*) FROM identity.self_registrations WHERE user_id = $1 AND tenant_id = $2
		AND terms_version = '2026-11-28' AND terms_locale = 'vi' AND consented_at > now() - interval '5 minutes'
		AND device_id_hash ~ '^[0-9a-f]{64}$' AND device_id_hash <> $3 AND platform = 'android' AND client_version = '0.9.0'
		AND parent_email_enc IS NOT NULL AND parent_email_hash IS NOT NULL AND parent_email_confirmed_at IS NULL
		AND position(convert_to('gmail', 'UTF8') in parent_email_enc) = 0`, uid, tenant.CommonTenantID, dev.String()); n != 1 {
		t.Fatal("consent evidence missing or not hashed/encrypted")
	}
	if n := count(ctx, t, s.platform, `SELECT count(*) FROM identity.recovery_codes WHERE user_id = $1 AND code_hash LIKE '$argon2id$%'
		AND position($2 in code_hash) = 0 AND used_at IS NULL AND revoked_at IS NULL`, uid, strings.ReplaceAll(code, "-", "")); n != 1 {
		t.Fatal("argon2id recovery code hash missing")
	}
	// AC-12: one parent email queued, recipient = the student id, no address in the delivery.
	if n := count(ctx, t, s.platform, `SELECT count(*) FROM identity.email_deliveries WHERE recipient_user_id = $1 AND tenant_id = $2
		AND template_code = 'parent_email_confirm' AND status = 'pending' AND params::text NOT LIKE '%gmail%'`, uid, tenant.CommonTenantID); n != 1 {
		t.Fatal("parent email delivery missing")
	}
	// AC-04: outbox user.provisioned (self_registration), placement, membership; no birth date, email, device id, code, password.
	if n := count(ctx, t, s.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'user.provisioned'
		AND envelope->'payload'->>'user_id' = $1 AND envelope->'payload'->>'source' = 'self_registration'`, uid); n != 1 {
		t.Fatal("user.provisioned source self_registration missing")
	}
	if n := count(ctx, t, s.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'student.placement_changed'
		AND envelope->'payload'->>'student_id' = $1 AND envelope->'payload'->>'grade_level' = '4'`, uid); n != 1 {
		t.Fatal("student.placement_changed missing")
	}
	if n := count(ctx, t, s.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'audit.recorded'
		AND envelope->'payload'->>'action' = 'user.self_registered' AND envelope->'payload'->>'target_id' = $1`, uid); n != 1 {
		t.Fatal("audit user.self_registered missing")
	}
	all := outboxText(ctx, t, s.env)
	for _, secret := range []string{dobFor(4), "gmail", "Gmail", dev.String(), code, strings.ReplaceAll(code, "-", ""), "Mat-khau-2026"} {
		if strings.Contains(all, secret) {
			t.Fatalf("outbox carries %q", secret)
		}
	}
	// AC-17, AC-24: replay → same result without the code; another body with the key → 409.
	rp := s.do(t, "POST", "/auth/game/register", "", k, body)
	if rp.status != 201 || rp.header.Get("Idempotent-Replayed") != "true" || rp.body["recovery_code"] != nil || rp.body["recovery_code_redacted"] != true ||
		rp.body["user_id"] != uid {
		t.Fatalf("replay: %d %s", rp.status, rp.raw)
	}
	other := regBody("lan.choi2", 4, dobFor(4), dev)
	if r := s.do(t, "POST", "/auth/game/register", "", k, other); r.status != 409 || r.body["code"] != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("key reused: %d %s", r.status, r.raw)
	}
	// AC-08: the same name in another case → 409 USERNAME_TAKEN, generic message.
	r2 := s.do(t, "POST", "/auth/game/register", "", idem(), regBody("LAN.choi", 4, dobFor(4), uuid.Must(uuid.NewV7())))
	if r2.status != 409 || r2.body["code"] != "USERNAME_TAKEN" || strings.Contains(r2.raw, "common") {
		t.Fatalf("taken: %d %s", r2.status, r2.raw)
	}
}

// F135-AC-07, AC-08: invalid data → 422 with the field and nothing created; a username of another tenant or of a
// soft-deleted account → 409; a password refused by the realm policy creates nothing in Keycloak.
func TestRegisterStudentValidation(t *testing.T) {
	ctx := context.Background()
	s := newSelfRegEnv(ctx, t, nil, nil)
	if _, err := s.platform.ExecContext(ctx, `INSERT INTO identity.users (user_id, created_at, updated_at, user_type, username, display_name, email, provisioned_at, deleted_at)
		VALUES ($1, now(), now(), 'staff', 'da.xoa', 'Đã xóa', 'da.xoa@example.vn', now(), now())`, uuid.New()); err != nil {
		t.Fatal(err)
	}
	dev := uuid.Must(uuid.NewV7())
	cases := []struct {
		name  string
		edit  func(map[string]any)
		field string
	}{
		{"grade", func(b map[string]any) { b["grade_level"] = 10 }, "grade_level"},
		{"age", func(b map[string]any) { b["grade_level"] = 1; b["date_of_birth"] = dobFor(7) }, "date_of_birth"},
		{"future", func(b map[string]any) { b["date_of_birth"] = time.Now().AddDate(0, 1, 0).Format("2006-01-02") }, "date_of_birth"},
		{"prefix", func(b map[string]any) { b["username"] = "hs.abc" }, "username"},
		{"pattern", func(b map[string]any) { b["username"] = "lan@choi" }, "username"},
		{"consent", func(b map[string]any) {
			b["parent_consent"] = map[string]any{"accepted": false, "terms_version": "2026-11-28"}
		}, "parent_consent.accepted"},
		{"old terms", func(b map[string]any) {
			b["parent_consent"] = map[string]any{"accepted": true, "terms_version": "2025-01-01"}
		}, "parent_consent.terms_version"},
		{"full_name", func(b map[string]any) { b["full_name"] = "Nguyễn Văn A" }, "body"}, // additionalProperties: false (contract validator names the body)
		{"email", func(b map[string]any) { b["parent_email"] = "not-an-email" }, "parent_email"},
	}
	for _, c := range cases {
		b := regBody("hop.le", 3, dobFor(3), dev)
		c.edit(b)
		r := s.do(t, "POST", "/auth/game/register", "", idem(), b)
		if r.status != 422 || !strings.Contains(r.raw, c.field) {
			t.Errorf("%s: %d %s", c.name, r.status, r.raw)
		}
	}
	// AC-07: a password refused by the realm policy → 422, nothing in Keycloak or in the database.
	weak := regBody("hop.le", 3, dobFor(3), dev)
	weak["password"] = "weak"
	if r := s.do(t, "POST", "/auth/game/register", "", idem(), weak); r.status != 422 || !strings.Contains(r.raw, "PASSWORD_POLICY_VIOLATION") {
		t.Fatalf("weak password: %d %s", r.status, r.raw)
	}
	if len(s.kc.byName) != 0 || count(ctx, t, s.platform, `SELECT count(*) FROM identity.self_registrations`) != 0 {
		t.Fatal("invalid registrations left something in Keycloak or the database")
	}
	// AC-08: a soft-deleted account keeps its username (ADR-0069).
	if r := s.do(t, "POST", "/auth/game/register", "", idem(), regBody("Da.Xoa", 3, dobFor(3), dev)); r.status != 409 || r.body["code"] != "USERNAME_TAKEN" {
		t.Fatalf("soft-deleted username: %d %s", r.status, r.raw)
	}
}

// F135-AC-05: a database failure after the Keycloak user was created disables it and answers 503; a retry with the same
// Idempotency-Key resumes that user and completes.
func TestRegisterStudentCompensates(t *testing.T) {
	ctx := context.Background()
	s := newSelfRegEnv(ctx, t, nil, nil)
	s.accounts.fails = 1
	k := idem()
	body := regBody("minh.ok", 2, dobFor(2), uuid.Must(uuid.NewV7()))
	r := s.do(t, "POST", "/auth/game/register", "", k, body)
	kcID := s.kc.byName["minh.ok"]
	if r.status != 503 || kcID == "" || s.kc.enabled[kcID] {
		t.Fatalf("compensation: %d %s enabled=%v", r.status, r.raw, s.kc.enabled[kcID])
	}
	if count(ctx, t, s.platform, `SELECT count(*) FROM identity.users WHERE username = 'minh.ok'`) != 0 {
		t.Fatal("a user row was committed")
	}
	r = s.do(t, "POST", "/auth/game/register", "", k, body)
	if r.status != 201 || !s.kc.enabled[kcID] || r.body["user_id"] != s.kc.attrs[kcID]["eduworld_user_id"] || !codeRe.MatchString(fmt.Sprint(r.body["recovery_code"])) {
		t.Fatalf("resume: %d %s", r.status, r.raw)
	}
	// Another request (other key) for the same username is refused: the Keycloak user is no longer an orphan of it.
	if r := s.do(t, "POST", "/auth/game/register", "", idem(), body); r.status != 409 {
		t.Fatalf("other key: %d %s", r.status, r.raw)
	}
}

// F135-AC-09: inside the curfew the registration is refused with reopen_at and nothing is created.
func TestRegisterStudentCurfew(t *testing.T) {
	ctx := context.Background()
	loc := time.FixedZone("ICT", 7*3600)
	n := time.Now().In(loc)
	cf, err := gamelogin.ParseCurfew(n.Add(-time.Hour).Format("15:04")+"-"+n.Add(time.Hour).Format("15:04"), loc)
	if err != nil {
		t.Fatal(err)
	}
	s := newSelfRegEnv(ctx, t, nil, fixedCurfew{cf})
	r := s.do(t, "POST", "/auth/game/register", "", idem(), regBody("dem.khuya", 5, dobFor(5), uuid.Must(uuid.NewV7())))
	if r.status != 403 || r.body["code"] != "CURFEW_ACTIVE" || r.body["reopen_at"] == nil || len(s.kc.byName) != 0 {
		t.Fatalf("curfew: %d %s", r.status, r.raw)
	}
}

// F135-AC-22, AC-23, AC-25, SC-005: device limit per ICT day counted in PostgreSQL (not by IP: 12 devices behind one
// address all succeed), the global hourly ceiling, the platform switch (System Admin only, audited).
func TestSelfRegistrationLimits(t *testing.T) {
	ctx := context.Background()
	s := newSelfRegEnv(ctx, t, nil, nil)
	dev := uuid.Must(uuid.NewV7())
	for i := 0; i < 3; i++ {
		if r := s.do(t, "POST", "/auth/game/register", "", idem(), regBody(fmt.Sprintf("may.mot.%d", i), 3, dobFor(3), dev)); r.status != 201 {
			t.Fatalf("registration %d: %d %s", i+1, r.status, r.raw)
		}
	}
	r := s.do(t, "POST", "/auth/game/register", "", idem(), regBody("may.mot.3", 3, dobFor(3), dev))
	if r.status != 429 || r.body["code"] != "REGISTRATION_LIMIT_REACHED" || r.body["retry_after"] == nil || r.header.Get("Retry-After") == "" {
		t.Fatalf("device limit: %d %s", r.status, r.raw)
	}
	if _, ok := s.kc.byName["may.mot.3"]; ok {
		t.Fatal("a refused registration created a Keycloak user")
	}
	for i := 0; i < 12; i++ { // one NAT address, distinct devices (SC-005, R30)
		if r := s.do(t, "POST", "/auth/game/register", "", idem(), regBody(fmt.Sprintf("phong.may.%d", i), 6, dobFor(6), uuid.Must(uuid.NewV7()))); r.status != 201 {
			t.Fatalf("lab device %d: %d %s", i, r.status, r.raw)
		}
	}
	if n := count(ctx, t, s.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'audit.recorded'
		AND envelope->'payload'->>'action' = 'user.self_registration_rejected' AND envelope->'payload'->>'reason' = 'device_limit'`); n != 1 {
		t.Fatalf("rejection audits = %d", n)
	}
	// AC-25: a tenant role cannot change the switch; the System Admin turns it off (reason, audit) → terms disabled, 403.
	off := map[string]any{"enabled": false, "reason": "Tạm dừng khi có đăng ký bất thường"}
	if r := s.do(t, "PUT", "/admin/settings/self-registration", s.tenTok, map[string]string{"If-Match": `W/"0"`}, off); r.status != 403 {
		t.Fatalf("tenant role: %d %s", r.status, r.raw)
	}
	if r := s.do(t, "PUT", "/admin/settings/self-registration", s.saTok, map[string]string{"If-Match": `W/"0"`}, off); r.status != 200 || r.body["enabled"] != false {
		t.Fatalf("switch off: %d %s", r.status, r.raw)
	}
	if r := s.do(t, "GET", "/auth/game/registration-terms", "", nil, nil); r.body["enabled"] != false {
		t.Fatalf("terms after switch off: %s", r.raw)
	}
	if r := s.do(t, "POST", "/auth/game/register", "", idem(), regBody("tat.roi", 3, dobFor(3), uuid.Must(uuid.NewV7()))); r.status != 403 || r.body["code"] != "REGISTRATION_DISABLED" {
		t.Fatalf("disabled: %d %s", r.status, r.raw)
	}
	if n := count(ctx, t, s.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'platform_settings.changed'
		AND envelope->'payload'->>'key' = 'self_registration'`); n != 1 {
		t.Fatal("platform_settings.changed of self_registration missing")
	}

	// AC-23: global hourly ceiling (2 for the test).
	g := newSelfRegEnv(ctx, t, func(c *command.SelfRegistrationConfig) { c.GlobalHourlyLimit = 2 }, nil)
	for i := 0; i < 2; i++ {
		if r := g.do(t, "POST", "/auth/game/register", "", idem(), regBody(fmt.Sprintf("tran.gio.%d", i), 3, dobFor(3), uuid.Must(uuid.NewV7()))); r.status != 201 {
			t.Fatalf("ceiling %d: %d %s", i, r.status, r.raw)
		}
	}
	if r := g.do(t, "POST", "/auth/game/register", "", idem(), regBody("tran.gio.2", 3, dobFor(3), uuid.Must(uuid.NewV7()))); r.status != 429 ||
		r.body["code"] != "REGISTRATION_BUSY" || r.header.Get("Retry-After") == "" {
		t.Fatalf("busy: %d %s", r.status, r.raw)
	}
}

// F135-AC-18, AC-19: the right code sets the new password, rotates the code, revokes the sessions and publishes
// user.access_revoked; wrong codes and unknown names get the same 401; past recovery_attempt_limit → 429.
func TestRecoverStudentPassword(t *testing.T) {
	ctx := context.Background()
	s := newSelfRegEnv(ctx, t, nil, nil)
	dev := uuid.Must(uuid.NewV7())
	reg := s.do(t, "POST", "/auth/game/register", "", idem(), regBody("quen.mk", 4, dobFor(4), dev))
	if reg.status != 201 {
		t.Fatalf("register: %d %s", reg.status, reg.raw)
	}
	uid, code := reg.body["user_id"].(string), reg.body["recovery_code"].(string)
	kcID := s.kc.byName["quen.mk"]
	rec := func(name, c string, device uuid.UUID) httpResp {
		return s.do(t, "POST", "/auth/game/password:recover", "", idem(),
			map[string]any{"username": name, "recovery_code": c, "new_password": "Mat-khau-moi-1", "device_id": device.String()})
	}
	bad := rec("quen.mk", "AAAA-BBBB-CCCC", dev)
	unknown := rec("khong.co", code, dev)
	if bad.status != 401 || unknown.status != 401 || bad.body["code"] != "RECOVERY_INVALID" || bad.body["detail"] != unknown.body["detail"] {
		t.Fatalf("invalid: %d %s / %d %s", bad.status, bad.raw, unknown.status, unknown.raw)
	}
	ok := rec("QUEN.MK", strings.ToLower(code), dev)
	newCode, _ := ok.body["recovery_code"].(string)
	if ok.status != 200 || !codeRe.MatchString(newCode) || newCode == code || s.kc.passwords[kcID] != "Mat-khau-moi-1" || s.kc.logouts[kcID] != 1 {
		t.Fatalf("recover: %d %s", ok.status, ok.raw)
	}
	if len(s.revoker.calls) != 1 || s.revoker.calls[0] != uid+":password_changed" {
		t.Fatalf("sessions revoked = %v", s.revoker.calls)
	}
	if count(ctx, t, s.platform, `SELECT count(*) FROM identity.recovery_codes WHERE user_id = $1 AND revoke_reason = 'used' AND used_at IS NOT NULL`, uid) != 1 ||
		count(ctx, t, s.platform, `SELECT count(*) FROM identity.recovery_codes WHERE user_id = $1 AND used_at IS NULL AND revoked_at IS NULL`, uid) != 1 {
		t.Fatal("code rotation")
	}
	if count(ctx, t, s.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'user.access_revoked'
		AND envelope->'payload'->>'user_id' = $1 AND envelope->'payload'->>'reason' = 'password_changed'`, uid) != 1 {
		t.Fatal("user.access_revoked missing")
	}
	if strings.Contains(outboxText(ctx, t, s.env), newCode) || strings.Contains(outboxText(ctx, t, s.env), "Mat-khau-moi-1") {
		t.Fatal("outbox carries the code or the password")
	}
	if r := rec("quen.mk", code, dev); r.status != 401 { // the used code
		t.Fatalf("used code: %d %s", r.status, r.raw)
	}
	// AC-19: recovery_attempt_limit per username (5 failures in the hour; 3 so far) → 429, password login untouched.
	other := uuid.Must(uuid.NewV7())
	for i := 0; i < 3; i++ { // 2 failures so far by this username (wrong code, used code) → 5
		if r := rec("quen.mk", "ZZZZ-ZZZZ-ZZZZ", other); r.status != 401 {
			t.Fatalf("failure %d: %d", i, r.status)
		}
	}
	if r := rec("quen.mk", newCode, other); r.status != 429 || r.header.Get("Retry-After") == "" {
		t.Fatalf("limited: %d %s", r.status, r.raw)
	}
	if !s.kc.enabled[kcID] || s.kc.passwords[kcID] != "Mat-khau-moi-1" {
		t.Fatal("the recovery limit changed the account")
	}
}

// F135-AC-12, AC-13, AC-14, AC-20: the parent link of the confirmation email is one-time; a reset link goes only to a
// confirmed email, sets the password and a new code; at most parent_email_daily_send_limit emails per address per day.
func TestParentEmailFlow(t *testing.T) {
	ctx := context.Background()
	s := newSelfRegEnv(ctx, t, nil, nil)
	body := regBody("an.co.mail", 2, dobFor(2), uuid.Must(uuid.NewV7()))
	body["parent_email"] = "me.an@example.vn"
	reg := s.do(t, "POST", "/auth/game/register", "", idem(), body)
	if reg.status != 201 {
		t.Fatalf("register: %d %s", reg.status, reg.raw)
	}
	uid := reg.body["user_id"].(string)
	link := func() string {
		t.Helper()
		before := len(s.mail.sent)
		if _, err := s.staff.SendDue(ctx); err != nil {
			t.Fatal(err)
		}
		if len(s.mail.sent) != before+1 || s.mail.sent[before].To != "me.an@example.vn" {
			t.Fatalf("parent email not sent: %+v", s.mail.sent)
		}
		l := s.mail.sent[before].Link
		return l[strings.Index(l, "token=")+len("token="):]
	}
	confirm := link()
	if !strings.HasPrefix(s.mail.sent[0].Link, "https://portal.test/phu-huynh/xac-nhan?token=") {
		t.Fatalf("confirm link %s", s.mail.sent[0].Link)
	}
	// Not confirmed yet: no reset email.
	if r := s.do(t, "POST", "/auth/game/password:parent-link", "", nil, map[string]any{"username": "an.co.mail", "device_id": uuid.NewString()}); r.status != 202 {
		t.Fatalf("parent-link: %d", r.status)
	}
	if n, _ := s.staff.SendDue(ctx); n != 0 {
		t.Fatal("reset email sent to an unconfirmed address")
	}
	if r := s.do(t, "POST", "/auth/parent/email:confirm", "", nil, map[string]any{"token": confirm}); r.status != 204 {
		t.Fatalf("confirm: %d %s", r.status, r.raw)
	}
	if r := s.do(t, "POST", "/auth/parent/email:confirm", "", nil, map[string]any{"token": confirm}); r.status != 410 || r.body["code"] != "LINK_EXPIRED" {
		t.Fatalf("second confirm: %d %s", r.status, r.raw)
	}
	if count(ctx, t, s.platform, `SELECT count(*) FROM identity.self_registrations WHERE user_id = $1 AND parent_email_confirmed_at IS NOT NULL`, uid) != 1 {
		t.Fatal("parent_email_confirmed_at")
	}
	// Unknown username: 202 too (no disclosure).
	if r := s.do(t, "POST", "/auth/game/password:parent-link", "", nil, map[string]any{"username": "khong.co", "device_id": uuid.NewString()}); r.status != 202 {
		t.Fatalf("unknown parent-link: %d", r.status)
	}
	if r := s.do(t, "POST", "/auth/game/password:parent-link", "", nil, map[string]any{"username": "an.co.mail", "device_id": uuid.NewString()}); r.status != 202 {
		t.Fatalf("parent-link: %d", r.status)
	}
	reset := link()
	if !strings.Contains(s.mail.sent[len(s.mail.sent)-1].Link, "/phu-huynh/dat-lai-mat-khau?token=") {
		t.Fatal("reset link path")
	}
	weak := map[string]any{"token": reset, "new_password": "weak", "device_id": uuid.NewString()}
	if r := s.do(t, "POST", "/auth/parent/password:reset", "", idem(), weak); r.status != 422 {
		t.Fatalf("weak: %d %s", r.status, r.raw)
	}
	good := map[string]any{"token": reset, "new_password": "Bo-me-dat-lai-1", "device_id": uuid.NewString()}
	r := s.do(t, "POST", "/auth/parent/password:reset", "", idem(), good)
	if r.status != 200 || r.body["username"] != "an.co.mail" || !codeRe.MatchString(fmt.Sprint(r.body["recovery_code"])) ||
		s.kc.passwords[s.kc.byName["an.co.mail"]] != "Bo-me-dat-lai-1" {
		t.Fatalf("reset: %d %s", r.status, r.raw)
	}
	if r := s.do(t, "POST", "/auth/parent/password:reset", "", idem(), good); r.status != 410 {
		t.Fatalf("reused reset link: %d %s", r.status, r.raw)
	}
	// AC-14: siblings sharing the address — at most parent_email_daily_send_limit (5) emails per day; 3 used so far.
	for i := 0; i < 3; i++ {
		b := regBody(fmt.Sprintf("em.an.%d", i), 1, dobFor(1), uuid.Must(uuid.NewV7()))
		b["parent_email"] = "ME.AN@example.vn"
		if r := s.do(t, "POST", "/auth/game/register", "", idem(), b); r.status != 201 {
			t.Fatalf("sibling %d: %d %s", i, r.status, r.raw)
		}
	}
	if n := count(ctx, t, s.platform, `SELECT count(*) FROM identity.email_deliveries WHERE template_code LIKE 'parent_%'`); n != 5 {
		t.Fatalf("deliveries to one address = %d, want 5 (limit)", n)
	}
}

// F135-AC-31, AC-32, AC-33: account_source + filter for the System Admin (tenant roles see nothing of the common tenant),
// the evidence with the masked email (audited), resetStudentPassword issuing a new recovery code.
func TestSelfRegistrationAdmin(t *testing.T) {
	ctx := context.Background()
	s := newSelfRegEnv(ctx, t, nil, nil)
	body := regBody("quan.tri", 4, dobFor(4), uuid.Must(uuid.NewV7()))
	body["parent_email"] = "bo.quan@gmail.com"
	reg := s.do(t, "POST", "/auth/game/register", "", idem(), body)
	if reg.status != 201 {
		t.Fatalf("register: %d %s", reg.status, reg.raw)
	}
	uid := reg.body["user_id"].(string)
	// A common-tenant student created by the System Admin (backfilled/stored platform_common).
	platformID := uuid.New()
	if _, err := s.platform.ExecContext(ctx, `INSERT INTO identity.users (user_id, created_at, updated_at, user_type, status, username, display_name,
		primary_tenant_id, primary_school_id, provisioned_at, account_source) VALUES ($1, now(), now(), 'student', 'active', 'hs.chung', 'Học sinh chung',
		$2, $3, now(), 'platform_common')`, platformID, tenant.CommonTenantID, tenant.CommonSchoolID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.platform.ExecContext(ctx, `INSERT INTO org.students (student_id, tenant_id, school_id, grade_level, full_name, status, created_at, updated_at)
		VALUES ($1, $2, $3, 4, 'Học sinh chung', 'active', now(), now())`, platformID, tenant.CommonTenantID, tenant.CommonSchoolID); err != nil {
		t.Fatal(err)
	}
	hdr := map[string]string{"X-Tenant-Id": tenant.CommonTenantID.String()}
	list := s.do(t, "GET", "/tenant/schools/"+tenant.CommonSchoolID.String()+"/grades/4/students?account_source=self_registration", s.saTok, hdr, nil)
	items, _ := list.body["items"].([]any)
	if list.status != 200 || len(items) != 1 {
		t.Fatalf("filtered list: %d %s", list.status, list.raw)
	}
	it := items[0].(map[string]any)
	if it["student_id"] != uid || it["account_source"] != "self_registration" || it["display_name"] != "quan.tri" {
		t.Fatalf("item = %v", it)
	}
	all := s.do(t, "GET", "/tenant/schools/"+tenant.CommonSchoolID.String()+"/grades/4/students", s.saTok, hdr, nil)
	if items, _ := all.body["items"].([]any); all.status != 200 || len(items) != 2 || !strings.Contains(all.raw, `"account_source":"platform_common"`) {
		t.Fatalf("full list: %d %s", all.status, all.raw)
	}
	// Tenant isolation: a tenant role of another tenant gets nothing of the common tenant.
	if r := s.do(t, "GET", "/tenant/schools/"+tenant.CommonSchoolID.String()+"/grades/4/students", s.tenTok, hdr, nil); r.status != 403 && r.status != 404 {
		t.Fatalf("tenant role list: %d %s", r.status, r.raw)
	}
	// AC-32: evidence (masked email only, no device hash), audited; tenant role refused; a non-self-registered student 404.
	ev := s.do(t, "GET", "/admin/common-tenant/students/"+uid+"/self-registration", s.saTok, hdr, nil)
	if ev.status != 200 || ev.body["parent_email_masked"] != "b***@g***.com" || ev.body["terms_version"] != "2026-11-28" ||
		strings.Contains(ev.raw, "device") || strings.Contains(ev.raw, "bo.quan") {
		t.Fatalf("evidence: %d %s", ev.status, ev.raw)
	}
	if count(ctx, t, s.relay, `SELECT count(*) FROM infra.outbox_events WHERE event_type = 'audit.recorded'
		AND envelope->'payload'->>'action' = 'self_registration.evidence_viewed' AND envelope->'payload'->>'target_id' = $1`, uid) != 1 {
		t.Fatal("evidence view not audited")
	}
	if r := s.do(t, "GET", "/admin/common-tenant/students/"+uid+"/self-registration", s.tenTok, hdr, nil); r.status != 403 && r.status != 404 {
		t.Fatalf("tenant role evidence: %d %s", r.status, r.raw)
	}
	if r := s.do(t, "GET", "/admin/common-tenant/students/"+platformID.String()+"/self-registration", s.saTok, hdr, nil); r.status != 404 {
		t.Fatalf("not self-registered: %d %s", r.status, r.raw)
	}
	// Cross-tenant: another tenant in X-Tenant-Id (System Admin) → 404, never the evidence of the common tenant.
	if r := s.do(t, "GET", "/admin/common-tenant/students/"+uid+"/self-registration", s.saTok,
		map[string]string{"X-Tenant-Id": uuid.NewString()}, nil); r.status != 404 {
		t.Fatalf("other tenant: %d %s", r.status, r.raw)
	}
	authztest.Cover(t, "getSelfRegistrationEvidence", authztest.CrossTenant, authztest.RoleDenied)
	// AC-33: resetStudentPassword issues a new recovery code for a self-registered student (none for the other).
	hk := map[string]string{"X-Tenant-Id": tenant.CommonTenantID.String(), "Idempotency-Key": ids.New().String()}
	rs := s.do(t, "POST", "/tenant/students/"+uid+"/password:reset", s.saTok, hk, map[string]any{"reason": "Phụ huynh yêu cầu"})
	if rs.status != 200 || !codeRe.MatchString(fmt.Sprint(rs.body["recovery_code"])) || rs.body["initial_password"] == nil {
		t.Fatalf("reset: %d %s", rs.status, rs.raw)
	}
	if count(ctx, t, s.platform, `SELECT count(*) FROM identity.recovery_codes WHERE user_id = $1 AND revoke_reason = 'admin_reset'`, uid) != 1 {
		t.Fatal("old code not revoked by the admin reset")
	}
	rp := s.do(t, "POST", "/tenant/students/"+uid+"/password:reset", s.saTok, hk, map[string]any{"reason": "Phụ huynh yêu cầu"})
	if rp.status != 200 || rp.body["recovery_code"] != nil {
		t.Fatalf("replay carries the code: %s", rp.raw)
	}
}

// F135-AC-30: anonymization clears the parent email and the recovery code hashes, keeps terms_version/consented_at.
func TestSelfRegisteredAnonymize(t *testing.T) {
	ctx := context.Background()
	s := newSelfRegEnv(ctx, t, nil, nil)
	body := regBody("an.danh", 4, dobFor(4), uuid.Must(uuid.NewV7()))
	body["parent_email"] = "x@example.vn"
	reg := s.do(t, "POST", "/auth/game/register", "", idem(), body)
	if reg.status != 201 {
		t.Fatalf("register: %d %s", reg.status, reg.raw)
	}
	uid := uuid.MustParse(reg.body["user_id"].(string))
	ps, err := authz.SystemPlatformScope("retention-anonymizer")
	if err != nil {
		t.Fatal(err)
	}
	var done bool
	err = s.uow.Do(tenancy.WithScope(ctx, ps), func(ctx context.Context) error {
		var err error
		done, err = write.AnonymizeRepo{}.AnonymizeUser(ctx, uid, time.Now().UTC())
		return err
	})
	if err != nil || !done {
		t.Fatalf("anonymize: %v %v", done, err)
	}
	if count(ctx, t, s.platform, `SELECT count(*) FROM identity.self_registrations WHERE user_id = $1 AND parent_email_enc IS NULL
		AND parent_email_hash IS NULL AND terms_version = '2026-11-28' AND consented_at IS NOT NULL`, uid) != 1 {
		t.Fatal("evidence after anonymization")
	}
	if count(ctx, t, s.platform, `SELECT count(*) FROM identity.recovery_codes WHERE user_id = $1 AND code_hash <> 'anonymized'`, uid) != 0 ||
		count(ctx, t, s.platform, `SELECT count(*) FROM org.students WHERE student_id = $1 AND date_of_birth_enc IS NULL`, uid) != 1 {
		t.Fatal("recovery code hash or birth date kept")
	}
}
