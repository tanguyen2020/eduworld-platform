package command

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/appscope"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/gamelogin"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/placement"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/selfreg"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/staffmail"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/tenant"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/audit"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/idempotency"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/ids"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// Audit actions of self-registration (F135-AC-04, AC-24): never a password, recovery code, email or birth date.
const (
	AuditSelfRegistered            = "user.self_registered"
	AuditSelfRegistrationRejected  = "user.self_registration_rejected"
	AuditPasswordRecovered         = "user.password_recovered"
	AuditParentEmailConfirmed      = "parent_email.confirmed"
	AuditParentResetRequested      = "parent_password_reset.requested"
	AuditSelfRegEvidenceViewed     = "self_registration.evidence_viewed"
	SourceSelfRegistration         = "self_registration"
	kcSelfRegRequestAttribute      = "ew_selfreg_request"
	recoveryKindCode               = "code"
	recoveryKindParentLink         = "parent_link"
	attemptOK, attemptInvalid      = "ok", "invalid"
	attemptLimited, attemptRequest = "limited", "requested"
)

// SelfRegistrationConfig holds the parameters of ACCOUNT_PROVISIONING §3.5 (CONFIG_DEFAULTS; read from configuration in
// infrastructure, never constants of the code path — AGENTS R33).
type SelfRegistrationConfig struct {
	DeviceDailyLimit    int // self_registration_device_daily_limit (3)
	GlobalHourlyLimit   int // self_registration_global_hourly_limit (300)
	AgeMargin           selfreg.AgeMargin
	ReservedPrefixes    []string      // self_registration_reserved_username_prefixes
	ConfirmTTL          time.Duration // parent_email_confirm_ttl (72h)
	ResetTTL            time.Duration // parent_reset_link_ttl (60m)
	DailySendLimit      int           // parent_email_daily_send_limit (5)
	RecoveryUserLimit   int           // recovery_attempt_limit per username per hour (5)
	RecoveryDeviceLimit int           // recovery_attempt_limit per device per hour (20)
	Location            *time.Location
}

// SelfRegistrationMetrics observes eduworld_self_registration_total{result}, eduworld_password_recovery_total{method,result}
// and eduworld_parent_email_total{kind,result} (no label with a name or a device).
type SelfRegistrationMetrics interface {
	Registration(result string)
	Recovery(method, result string)
	ParentEmail(kind, result string)
}

// SelfRegistrationSwitch reads self_registration_enabled (platform setting, CONFIG_DEFAULTS default).
type SelfRegistrationSwitch interface {
	SelfRegistrationEnabled(ctx context.Context) (bool, error)
}

// RegisterStudentInput is the body of registerStudent (F135). Password is zeroed after use.
type RegisterStudentInput struct {
	Username       string
	Password       []byte
	GradeLevel     int
	DateOfBirth    string
	DeviceID       uuid.UUID
	Platform       string
	ClientVersion  string
	ConsentGiven   bool
	TermsVersion   string
	ParentEmail    *string
	Locale         string
	IdempotencyKey string // Idempotency-Key of the request (resume of a compensated Keycloak user, F135-AC-05)
}

// SelfRegistrationResult is SelfRegistrationResult; RecoveryCode is only in the first answer.
type SelfRegistrationResult struct {
	UserID               uuid.UUID `json:"user_id"`
	Username             string    `json:"username"`
	RecoveryCode         string    `json:"recovery_code,omitempty"`
	RecoveryCodeRedacted bool      `json:"recovery_code_redacted"`
}

// PasswordRecoveryResult is PasswordRecoveryResult (recoverStudentPassword, resetPasswordByParentLink).
type PasswordRecoveryResult struct {
	Username             string `json:"username"`
	RecoveryCode         string `json:"recovery_code,omitempty"`
	RecoveryCodeRedacted bool   `json:"recovery_code_redacted"`
}

// SelfRegistration implements the public use cases of F135: registerStudent, recoverStudentPassword,
// requestParentPasswordReset, confirmParentEmail and resetPasswordByParentLink. The tenant is always the common tenant,
// fixed by the server (never from the request, AGENTS R8). Bodies are never logged (R14).
type SelfRegistration struct {
	UoW         write.UnitOfWork
	Tenants     write.TenantRepository
	Accounts    write.AccountRepository
	Students    write.StudentRepository
	Repo        write.SelfRegistrationRepository
	Deliveries  write.EmailDeliveryRepository
	KC          port.KeycloakSelfRegistration
	Sessions    GameAuthSessionRevoker
	Crypto      port.SelfRegistrationCrypto
	Terms       port.RegistrationTermsSource
	Switch      SelfRegistrationSwitch
	Curfew      port.CurfewSource
	Events      write.EventPublisher
	Audit       write.Auditor
	Metrics     SelfRegistrationMetrics // nil: none
	LocalIssuer string                  // issuer of realm eduworld (first of EW_OIDC_ISSUERS)
	Issuers     []string
	Cfg         SelfRegistrationConfig
	Clock       func() time.Time
}

func (h SelfRegistration) now() time.Time {
	if h.Clock != nil {
		return h.Clock().UTC()
	}
	return time.Now().UTC()
}

func (h SelfRegistration) loc() *time.Location {
	if h.Cfg.Location != nil {
		return h.Cfg.Location
	}
	return time.FixedZone("ICT", 7*3600)
}

func (h SelfRegistration) metric(result string) {
	if h.Metrics != nil {
		h.Metrics.Registration(result)
	}
}

func (h SelfRegistration) recoveryMetric(method, result string) {
	if h.Metrics != nil {
		h.Metrics.Recovery(method, result)
	}
}

// commonScope is the TenantScope of the common tenant: fixed by the server, never from user input.
func commonScope(ctx context.Context) (context.Context, error) {
	sc, err := authz.EventScope(tenant.CommonTenantID)
	if err != nil {
		return ctx, err
	}
	return tenancy.WithScope(ctx, sc), nil
}

// Open reports whether self-registration is open (getRegistrationTerms.enabled): keys configured and the platform switch
// self_registration_enabled on. A disabled common tenant is refused by Register (REGISTRATION_DISABLED).
func Open(ctx context.Context, c port.SelfRegistrationCrypto, sw SelfRegistrationSwitch) (bool, error) {
	if c == nil || !c.Ready() {
		return false, nil
	}
	if sw == nil {
		return true, nil
	}
	return sw.SelfRegistrationEnabled(ctx)
}

type validRegistration struct {
	username string
	dob      time.Time
	email    string
	terms    port.RegistrationTerms
}

func (h SelfRegistration) validate(in RegisterStudentInput, now time.Time) (validRegistration, error) {
	var v validRegistration
	pe := problem.New(problem.ValidationFailed, "")
	if gradeOK := in.GradeLevel >= 1 && in.GradeLevel <= 9; !gradeOK {
		pe.AddField("grade_level", problem.SubInvalid, "must be 1–9")
	} else if d, err := selfreg.CheckBirthDate(in.DateOfBirth, in.GradeLevel, now, h.loc(), h.Cfg.AgeMargin); err != nil {
		pe.AddField("date_of_birth", problem.SubInvalid, "not a plausible date of birth for the grade")
	} else {
		v.dob = d
	}
	switch u, err := selfreg.CheckUsername(in.Username, h.Cfg.ReservedPrefixes); {
	case errors.Is(err, selfreg.ErrUsernameReserved):
		pe.AddField("username", problem.SubInvalid, "this username cannot be used")
	case err != nil:
		pe.AddField("username", problem.SubInvalid, "must match ^[a-z0-9._-]{3,32}$")
	default:
		v.username = u
	}
	if n := len(in.Password); n < 1 || n > 128 {
		pe.AddField("password", problem.SubInvalid, "1–128 characters")
	}
	v.terms = h.Terms.Current(in.Locale)
	switch err := selfreg.CheckConsent(in.ConsentGiven, in.TermsVersion, v.terms.Version); {
	case errors.Is(err, selfreg.ErrConsentMissing):
		pe.AddField("parent_consent.accepted", problem.SubInvalid, "the parent must agree")
	case err != nil:
		pe.AddField("parent_consent.terms_version", problem.SubInvalid, "not the terms version in force")
	}
	if in.ParentEmail != nil && *in.ParentEmail != "" {
		e, err := selfreg.NormalizeEmail(*in.ParentEmail)
		if err != nil {
			pe.AddField("parent_email", problem.SubInvalid, "not a valid email address")
		}
		v.email = e
	}
	if in.DeviceID == uuid.Nil {
		pe.AddField("device_id", problem.SubInvalid, "required")
	}
	if len(pe.Fields) > 0 {
		return v, pe
	}
	return v, nil
}

// limitError is 429 REGISTRATION_LIMIT_REACHED (retry_after = next local midnight) or REGISTRATION_BUSY (Retry-After).
func (h SelfRegistration) deviceLimited(now time.Time) error {
	_, next := selfreg.DeviceDay(now, h.loc())
	return &RetryAfter{After: next.Sub(now), Err: problem.New(problem.RegistrationLimitReached, "").
		With("retry_after", next.UTC().Format(time.RFC3339))}
}

func busy() error {
	return &RetryAfter{After: 5 * time.Minute, Err: problem.New(problem.RegistrationBusy, "")}
}

// Register implements registerStudent (F135-AC-03…AC-09, AC-11, AC-12, AC-17, AC-22…AC-25): checks, limits from
// PostgreSQL, the Keycloak user (with its password, before the transaction), then one transaction with the user, the
// student, the identities, the evidence, the recovery code hash, the parent email, audit and outbox; a failure after
// Keycloak disables the Keycloak user (compensation) and answers 503.
func (h SelfRegistration) Register(ctx context.Context, in RegisterStudentInput) (out SelfRegistrationResult, err error) {
	ctx, done := observability.UseCase(ctx, "identity.command.RegisterStudent")
	defer func() { done(err) }()
	defer clear(in.Password)
	result := "error"
	defer func() { h.metric(result) }()
	now := h.now()
	if ctx, err = commonScope(ctx); err != nil {
		return out, err
	}
	on, err := Open(ctx, h.Crypto, h.Switch)
	if err != nil {
		return out, unavailable(err)
	}
	if !on {
		result = "disabled"
		return out, h.reject(ctx, problem.New(problem.RegistrationDisabled, ""), "disabled")
	}
	if h.Curfew != nil {
		school := tenant.CommonSchoolID
		cf, err := h.Curfew.EffectiveCurfew(ctx, tenant.CommonTenantID, &school)
		if err != nil {
			return out, unavailable(err)
		}
		if active, reopen := cf.Active(now); !cf.Zero() && active {
			result = "curfew"
			return out, h.reject(ctx, problem.New(problem.CurfewActive, "").With("reopen_at", reopen.UTC().Format(time.RFC3339)), "curfew")
		}
	}
	v, err := h.validate(in, now)
	if err != nil {
		result = "invalid"
		return out, h.reject(ctx, err, "invalid")
	}
	devHash, devVer := h.Crypto.DeviceHash(in.DeviceID)
	devHashes := h.Crypto.DeviceHashes(in.DeviceID)
	dayStart, _ := selfreg.DeviceDay(now, h.loc())
	var taken bool
	var orgID string
	if err := h.UoW.Do(ctx, func(ctx context.Context) error {
		n, err := h.Repo.CountDevice(ctx, devHashes, dayStart)
		if err != nil {
			return err
		}
		if n >= h.Cfg.DeviceDailyLimit {
			result = "device_limit"
			return h.deviceLimited(now)
		}
		if n, err = h.Repo.CountSince(ctx, now.Add(-time.Hour)); err != nil {
			return err
		}
		if n >= h.Cfg.GlobalHourlyLimit {
			result = "busy"
			return busy()
		}
		t, err := h.Tenants.Get(ctx, tenant.CommonTenantID)
		if err != nil {
			return err
		}
		if t.Status != tenant.StatusActive {
			result = "disabled"
			return problem.New(problem.RegistrationDisabled, "")
		}
		if t.OrgID == nil {
			return problem.New(problem.Unavailable, "the common tenant has no Keycloak Organization yet").Retry()
		}
		orgID = t.OrgID.String()
		taken, err = h.Accounts.UsernameTaken(ctx, v.username)
		return err
	}); err != nil {
		if result == "device_limit" || result == "busy" || result == "disabled" {
			return out, h.reject(ctx, err, result)
		}
		return out, unavailable(err)
	}
	if taken {
		result = "username_taken"
		return out, h.reject(ctx, problem.New(problem.UsernameTaken, ""), "username_taken")
	}
	userID, kcID, err := h.createKeycloakUser(ctx, v.username, in, orgID)
	if err != nil {
		switch problem.From(err, "").Code {
		case problem.UsernameTaken:
			result = "username_taken"
		case problem.ValidationFailed:
			result = "invalid"
		}
		return out, h.reject(ctx, err, result)
	}
	code, err := selfreg.NewRecoveryCode()
	var codeHash string
	if err == nil {
		codeHash, err = h.Crypto.HashRecoveryCode(code)
	}
	var dobEnc, emailEnc []byte
	if err == nil {
		dobEnc, err = h.Crypto.Seal([]byte(v.dob.Format("2006-01-02")))
	}
	if err == nil && v.email != "" {
		emailEnc, err = h.Crypto.Seal([]byte(v.email))
	}
	if err != nil {
		h.compensate(ctx, kcID)
		return out, unavailable(err)
	}
	out = SelfRegistrationResult{UserID: userID, Username: v.username, RecoveryCode: selfreg.FormatRecoveryCode(code)}
	err = h.UoW.Do(ctx, func(ctx context.Context) error {
		if err := h.Repo.LockDevice(ctx, devHash); err != nil {
			return err
		}
		n, err := h.Repo.CountDevice(ctx, devHashes, dayStart)
		if err != nil {
			return err
		}
		if n >= h.Cfg.DeviceDailyLimit { // a concurrent registration of the same device took the last slot
			result = "device_limit"
			return h.deviceLimited(now)
		}
		acc := write.NewStudentAccount{UserID: userID, Username: v.username, TenantID: tenant.CommonTenantID, SchoolID: tenant.CommonSchoolID,
			Grade: in.GradeLevel, Issuer: h.LocalIssuer, Subject: kcID, AccountSource: SourceSelfRegistration, DateOfBirthEnc: dobEnc}
		if err := h.Accounts.CreateStudent(ctx, acc); err != nil {
			return err
		}
		row := write.SelfRegistrationRow{ID: ids.New(), UserID: userID, TermsVersion: v.terms.Version, TermsLocale: v.terms.Locale,
			ConsentedAt: now, DeviceIDHash: devHash, DeviceHashKeyVersion: devVer, Platform: in.Platform, ClientVersion: in.ClientVersion}
		if v.email != "" {
			eh := h.Crypto.KeyedHash("email", v.email)
			row.ParentEmailEnc, row.ParentEmailHash = emailEnc, &eh
		}
		if err := h.Repo.Create(ctx, row); err != nil {
			return err
		}
		if err := h.Repo.InsertRecoveryCode(ctx, userID, codeHash); err != nil {
			return err
		}
		queued := false
		if row.ParentEmailHash != nil {
			if queued, err = h.queueParentMail(ctx, userID, *row.ParentEmailHash, staffmail.TemplateParentEmailConfirm, v.terms.Locale, now); err != nil {
				return err
			}
		}
		if err := h.provisioned(ctx, acc, in.GradeLevel); err != nil {
			return err
		}
		if err := h.Audit.Record(ctx, audit.Event{Action: AuditSelfRegistered, TargetType: "user", TargetID: userID.String(),
			Result: audit.ResultSuccess, Metadata: map[string]any{"grade_level": in.GradeLevel, "terms_version": v.terms.Version,
				"platform": in.Platform, "has_parent_email": v.email != "", "parent_email_queued": queued}}); err != nil {
			return err
		}
		red := out
		red.RecoveryCode, red.RecoveryCodeRedacted = "", true
		return idempotency.SetResult(ctx, red) // a replay never carries the recovery code (F135-AC-17)
	})
	if err != nil {
		h.compensate(ctx, kcID)
		var pe *problem.Error
		if errors.As(err, &pe) && (pe.Code == problem.UsernameTaken || pe.Code == problem.RegistrationLimitReached) {
			if pe.Code == problem.UsernameTaken {
				result = "username_taken"
			}
			return SelfRegistrationResult{}, h.reject(ctx, err, result)
		}
		return SelfRegistrationResult{}, unavailable(err)
	}
	result = "created"
	return out, nil
}

// requestMark is the Keycloak attribute of the request that created a user (hash of the Idempotency-Key and the device):
// a retry with the same key finds the user it created and compensated, instead of a username conflict (F135-AC-05).
func (h SelfRegistration) requestMark(in RegisterStudentInput) string {
	if in.IdempotencyKey == "" {
		return ""
	}
	return h.Crypto.KeyedHash("selfreg_request", in.IdempotencyKey+"|"+in.DeviceID.String())
}

// createKeycloakUser creates the Keycloak user with its password (policy checked by Keycloak in the same call), the
// role student and the membership of the Organization of the common tenant. On a username conflict it resumes the user
// that this same request created before (same request mark, no identity.users row yet).
func (h SelfRegistration) createKeycloakUser(ctx context.Context, username string, in RegisterStudentInput, orgID string) (uuid.UUID, string, error) {
	userID := ids.New()
	mark := h.requestMark(in)
	attrs := map[string][]string{"eduworld_user_id": {userID.String()}}
	if mark != "" {
		attrs[kcSelfRegRequestAttribute] = []string{mark}
	}
	kcID, err := h.KC.CreateUserWithPassword(ctx, port.KCNewUser{Username: username, Enabled: true, Attributes: attrs}, in.Password)
	switch {
	case errors.Is(err, port.ErrKCPasswordPolicy):
		return uuid.Nil, "", problem.Invalid("password", SubPasswordPolicy, "the password does not meet the password policy")
	case errors.Is(err, port.ErrKCConflict):
		resumed, rid, rerr := h.resume(ctx, username, mark, in.Password)
		if rerr != nil {
			return uuid.Nil, "", rerr
		}
		if resumed == "" {
			return uuid.Nil, "", problem.New(problem.UsernameTaken, "")
		}
		userID, kcID = rid, resumed
	case err != nil:
		return uuid.Nil, "", unavailable(err)
	}
	if err := h.KC.AddRealmRoles(ctx, kcID, "student"); err != nil {
		h.compensate(ctx, kcID)
		return uuid.Nil, "", unavailable(err)
	}
	if err := h.KC.AddOrganizationMember(ctx, orgID, kcID); err != nil && !errors.Is(err, port.ErrKCConflict) {
		h.compensate(ctx, kcID)
		return uuid.Nil, "", unavailable(err)
	}
	return userID, kcID, nil
}

// resume finds the Keycloak user of an earlier attempt of the same request; it sets the password again and enables it.
// "" when the username belongs to someone else.
func (h SelfRegistration) resume(ctx context.Context, username, mark string, password []byte) (string, uuid.UUID, error) {
	if mark == "" {
		return "", uuid.Nil, nil
	}
	u, err := h.KC.FindUserByAttribute(ctx, kcSelfRegRequestAttribute, mark)
	if errors.Is(err, port.ErrKCNotFound) {
		return "", uuid.Nil, nil
	}
	if err != nil {
		return "", uuid.Nil, unavailable(err)
	}
	if u.Username != username {
		return "", uuid.Nil, nil
	}
	raw, err := h.KC.UserAttribute(ctx, u.ID, "eduworld_user_id")
	if err != nil {
		return "", uuid.Nil, unavailable(err)
	}
	userID, ok := parseUserID(raw)
	if !ok { // not a user of this request (no valid eduworld_user_id): the username stays taken
		return "", uuid.Nil, nil
	}
	if err := h.KC.ResetPassword(ctx, u.ID, password); err != nil {
		if errors.Is(err, port.ErrKCPasswordPolicy) {
			return "", uuid.Nil, problem.Invalid("password", SubPasswordPolicy, "the password does not meet the password policy")
		}
		return "", uuid.Nil, unavailable(err)
	}
	if err := h.KC.EnableUser(ctx, u.ID); err != nil {
		return "", uuid.Nil, unavailable(err)
	}
	return u.ID, userID, nil
}

// parseUserID parses the eduworld_user_id attribute (false when absent or malformed).
func parseUserID(raw string) (uuid.UUID, bool) {
	id, err := uuid.Parse(raw)
	return id, err == nil && id != uuid.Nil
}

// compensate disables a Keycloak user whose database rows were not committed (no account can log in without its
// identity.users row, F135-AC-05). A failure is logged by id only (the reconciliation job finds the orphan).
func (h SelfRegistration) compensate(ctx context.Context, kcID string) {
	if err := h.KC.DisableUser(context.WithoutCancel(ctx), kcID); err != nil {
		slog.ErrorContext(ctx, "identity: self-registration compensation failed", "keycloak_user_id", kcID, "error", err)
	}
}

// reject records the audit of a refused registration (reason code only, F135-AC-24) and returns err. The audit is
// best effort: a refused request is answered even if its audit cannot be written.
func (h SelfRegistration) reject(ctx context.Context, err error, reason string) error {
	if aerr := h.UoW.Do(ctx, func(ctx context.Context) error {
		return h.Audit.Record(ctx, audit.Event{Action: AuditSelfRegistrationRejected, TargetType: "self_registration",
			Result: audit.ResultFailure, Reason: reason})
	}); aerr != nil {
		slog.WarnContext(ctx, "identity: self-registration rejection not audited", "reason", reason, "error", aerr)
	}
	return err
}

// provisioned publishes user.provisioned (source self_registration), student.placement_changed and
// tenant_membership.changed — the payloads carry ids and the grade only (F135-AC-04).
func (h SelfRegistration) provisioned(ctx context.Context, a write.NewStudentAccount, grade int) error {
	t, uid := a.TenantID, a.UserID.String()
	if err := h.Events.Publish(ctx, write.Event{Type: "user.provisioned", SubjectType: "user", SubjectID: uid, TenantID: &t,
		Payload: map[string]any{"user_id": uid, "user_type": "student", "source": SourceSelfRegistration, "school_id": a.SchoolID.String(),
			"grade_level": grade}}); err != nil {
		return err
	}
	placed, err := h.Students.Placement(ctx, a.UserID)
	if err != nil {
		return err
	}
	if placed == nil {
		return problem.New(problem.Internal, "the new student has no row")
	}
	if err := publishPlacement(ctx, h.Events, a.UserID, nil, *placed, PlacementChange{Source: placement.SourcePlatformCommon}); err != nil {
		return err
	}
	return h.Events.Publish(ctx, write.Event{Type: "tenant_membership.changed", SubjectType: "tenant_membership", SubjectID: uid, TenantID: &t,
		Payload: MembershipPayload{UserID: uid, TenantID: t.String(), Op: "added", Source: SourceSelfRegistration, UserType: "student"}})
}

// queueParentMail enqueues one parent email (the link is issued when sending) unless the address reached
// parent_email_daily_send_limit today (the registration or request still succeeds, F135-AC-14).
func (h SelfRegistration) queueParentMail(ctx context.Context, userID uuid.UUID, emailHash, template, locale string, now time.Time) (bool, error) {
	dayStart, _ := selfreg.DeviceDay(now, h.loc())
	n, err := h.Repo.CountParentMails(ctx, emailHash, dayStart)
	if err != nil {
		return false, err
	}
	kind := "confirm"
	if template == staffmail.TemplateParentPasswordReset {
		kind = "reset"
	}
	if n >= h.Cfg.DailySendLimit {
		if h.Metrics != nil {
			h.Metrics.ParentEmail(kind, "limited")
		}
		return false, nil
	}
	tid := tenant.CommonTenantID
	if _, err := h.Deliveries.Enqueue(ctx, write.EmailDelivery{ID: ids.New(), TenantID: &tid, SourceEventID: ids.New(), Template: template,
		RecipientID: userID, Params: map[string]string{}, Locale: locale, Status: staffmail.StatusPending, CreatedAt: now}); err != nil {
		return false, err
	}
	if h.Metrics != nil {
		h.Metrics.ParentEmail(kind, "queued")
	}
	return true, nil
}

// PasswordRecoveryInput is the body of recoverStudentPassword. Secrets are zeroed after use.
type PasswordRecoveryInput struct {
	Username     string
	RecoveryCode string
	NewPassword  []byte
	DeviceID     uuid.UUID
}

func recoveryInvalid() error { return problem.New(problem.RecoveryInvalid, "") }

// Recover implements recoverStudentPassword (F135-AC-18, AC-19): the same 401 RECOVERY_INVALID for an unknown username,
// an account that did not self-register, a wrong or used code (one argon2id verification either way); attempts counted
// from PostgreSQL (recovery_attempt_limit per username and per device, 429 without locking the password login).
func (h SelfRegistration) Recover(ctx context.Context, in PasswordRecoveryInput) (out PasswordRecoveryResult, err error) {
	ctx, done := observability.UseCase(ctx, "identity.command.RecoverStudentPassword")
	defer func() { done(err) }()
	defer clear(in.NewPassword)
	result := "error"
	defer func() { h.recoveryMetric(recoveryKindCode, result) }()
	if h.Crypto == nil || !h.Crypto.Ready() {
		return out, unavailable(errors.New("self-registration keys are not configured"))
	}
	if n := len(in.NewPassword); n < 1 || n > 128 {
		result = "invalid"
		return out, problem.Invalid("new_password", problem.SubInvalid, "1–128 characters")
	}
	if ctx, err = commonScope(ctx); err != nil {
		return out, err
	}
	now := h.now()
	username, uerr := selfreg.CheckUsername(in.Username, nil)
	if uerr != nil {
		username = ""
	}
	code, codeOK := selfreg.NormalizeRecoveryCode(in.RecoveryCode)
	userHash := h.Crypto.KeyedHash("username", username)
	devHash, _ := h.Crypto.DeviceHash(in.DeviceID)
	if err := h.limitRecovery(ctx, userHash, devHash, recoveryKindCode, now); err != nil {
		result = "limited"
		return out, err
	}
	var acct *write.SelfRegisteredAccount
	valid := false
	err = h.UoW.Do(ctx, func(ctx context.Context) error {
		if username != "" {
			a, err := h.Repo.ByUsername(ctx, username, h.Issuers)
			if err != nil {
				return err
			}
			if a != nil && a.Status == "active" && a.Subject != "" {
				acct = a
			}
		}
		var hash string
		if acct != nil {
			_, hh, err := h.Repo.ActiveRecoveryCode(ctx, acct.UserID)
			if err != nil {
				return err
			}
			hash = hh
		}
		if hash != "" && codeOK {
			valid = h.Crypto.VerifyRecoveryCode(code, hash)
		} else {
			h.Crypto.DummyVerify(in.RecoveryCode) // same cost as a real verification (F135-AC-19)
		}
		if !valid {
			return h.Repo.RecordAttempt(ctx, userHash, devHash, recoveryKindCode, attemptInvalid, now)
		}
		return nil
	})
	if err != nil {
		return out, unavailable(err)
	}
	if !valid {
		result = "invalid"
		return out, recoveryInvalid()
	}
	out, err = h.setNewPassword(ctx, *acct, in.NewPassword, write.RecoveryRevokeUsed, "recovery_code", now, func(ctx context.Context) error {
		return h.Repo.RecordAttempt(ctx, userHash, devHash, recoveryKindCode, attemptOK, now)
	})
	if err == nil {
		result = "ok"
	} else if problem.From(err, "").Code == problem.ValidationFailed {
		result = "invalid"
	}
	return out, err
}

// limitRecovery refuses with 429 RATE_LIMITED + Retry-After when the failed attempts of the last hour reached
// recovery_attempt_limit by username or by device; the refusal is recorded (it never locks the password login).
func (h SelfRegistration) limitRecovery(ctx context.Context, userHash, devHash, kind string, now time.Time) error {
	limited := false
	err := h.UoW.Do(ctx, func(ctx context.Context) error {
		byUser, byDevice, err := h.Repo.CountFailedAttempts(ctx, userHash, devHash, now.Add(-time.Hour))
		if err != nil {
			return err
		}
		if byUser >= h.Cfg.RecoveryUserLimit || byDevice >= h.Cfg.RecoveryDeviceLimit {
			limited = true
			return h.Repo.RecordAttempt(ctx, userHash, devHash, kind, attemptLimited, now)
		}
		return nil
	})
	if err != nil {
		return unavailable(err)
	}
	if limited {
		return &RetryAfter{After: time.Hour, Err: problem.New(problem.RateLimited, "")}
	}
	return nil
}

// setNewPassword sets the password through the Admin API (realm policy → 422, nothing consumed), then in one
// transaction revokes the recovery code, stores a new one, revokes every game session, publishes user.access_revoked
// (password_changed) and records the audit; finally every Keycloak session ends (F135-AC-18, AC-20).
func (h SelfRegistration) setNewPassword(ctx context.Context, acct write.SelfRegisteredAccount, password []byte, revokeReason, method string,
	now time.Time, inTx func(ctx context.Context) error) (PasswordRecoveryResult, error) {
	if err := h.KC.ResetPassword(ctx, acct.Subject, password); err != nil {
		if errors.Is(err, port.ErrKCPasswordPolicy) {
			return PasswordRecoveryResult{}, problem.Invalid("new_password", SubPasswordPolicy, "the password does not meet the password policy")
		}
		return PasswordRecoveryResult{}, unavailable(err)
	}
	clear(password)
	code, err := selfreg.NewRecoveryCode()
	var hash string
	if err == nil {
		hash, err = h.Crypto.HashRecoveryCode(code)
	}
	if err != nil {
		return PasswordRecoveryResult{}, unavailable(err)
	}
	out := PasswordRecoveryResult{Username: acct.Username, RecoveryCode: selfreg.FormatRecoveryCode(code)}
	tid := tenant.CommonTenantID
	err = h.UoW.Do(ctx, func(ctx context.Context) error {
		if _, err := h.Repo.RevokeRecoveryCodes(ctx, acct.UserID, revokeReason, now); err != nil {
			return err
		}
		if err := h.Repo.InsertRecoveryCode(ctx, acct.UserID, hash); err != nil {
			return err
		}
		if inTx != nil {
			if err := inTx(ctx); err != nil {
				return err
			}
		}
		if h.Sessions != nil {
			if _, err := h.Sessions.RevokeSessions(ctx, write.SessionFilter{UserID: acct.UserID}, gamelogin.RevokePasswordChanged); err != nil {
				return err
			}
		}
		if err := h.Events.Publish(ctx, write.Event{Type: "user.access_revoked", SubjectType: "user", SubjectID: acct.UserID.String(),
			TenantID: &tid, Payload: map[string]any{"user_id": acct.UserID, "reason": "password_changed", "tenant_id": tid}}); err != nil {
			return err
		}
		if err := h.Audit.Record(ctx, audit.Event{Action: AuditPasswordRecovered, TargetType: "user", TargetID: acct.UserID.String(),
			Result: audit.ResultSuccess, Metadata: map[string]any{"method": method}}); err != nil {
			return err
		}
		red := out
		red.RecoveryCode, red.RecoveryCodeRedacted = "", true
		return idempotency.SetResult(ctx, red)
	})
	if err != nil {
		if problem.From(err, "").Code == problem.LinkExpired {
			return PasswordRecoveryResult{}, err
		}
		return PasswordRecoveryResult{}, unavailable(err)
	}
	if err := h.KC.LogoutUser(ctx, acct.Subject); err != nil {
		slog.WarnContext(ctx, "identity: Keycloak sessions not ended after a password recovery", "user_id", acct.UserID, "error", err)
	}
	return out, nil
}

// RequestParentReset implements requestParentPasswordReset (F135-AC-20): always accepted; only a self-registered
// account with a confirmed parent email gets a queued email (one-time link issued when sending).
func (h SelfRegistration) RequestParentReset(ctx context.Context, usernameRaw string, deviceID uuid.UUID) (err error) {
	ctx, done := observability.UseCase(ctx, "identity.command.RequestParentPasswordReset")
	defer func() { done(err) }()
	if h.Crypto == nil || !h.Crypto.Ready() {
		return nil
	}
	if ctx, err = commonScope(ctx); err != nil {
		return err
	}
	now := h.now()
	username, uerr := selfreg.CheckUsername(usernameRaw, nil)
	if uerr != nil {
		username = ""
	}
	userHash := h.Crypto.KeyedHash("username", username)
	devHash, _ := h.Crypto.DeviceHash(deviceID)
	if err := h.limitRecovery(ctx, userHash, devHash, recoveryKindParentLink, now); err != nil {
		h.recoveryMetric(recoveryKindParentLink, "limited")
		return err
	}
	queued := false
	err = h.UoW.Do(ctx, func(ctx context.Context) error {
		// Each request counts as an attempt (requests are rate limited like failures).
		if err := h.Repo.RecordAttempt(ctx, userHash, devHash, recoveryKindParentLink, attemptInvalid, now); err != nil {
			return err
		}
		if username == "" {
			return nil
		}
		a, err := h.Repo.ByUsername(ctx, username, h.Issuers)
		if err != nil || a == nil || a.Status != "active" || a.Reg.ParentEmailHash == nil || a.Reg.ParentEmailConfirmedAt == nil {
			return err
		}
		if queued, err = h.queueParentMail(ctx, a.UserID, *a.Reg.ParentEmailHash, staffmail.TemplateParentPasswordReset, a.Reg.TermsLocale, now); err != nil {
			return err
		}
		return h.Audit.Record(ctx, audit.Event{Action: AuditParentResetRequested, TargetType: "user", TargetID: a.UserID.String(),
			Result: audit.ResultSuccess, Metadata: map[string]any{"queued": queued}})
	})
	if err != nil {
		slog.ErrorContext(ctx, "identity: parent password reset request failed", "error", err)
	}
	h.recoveryMetric(recoveryKindParentLink, attemptRequest)
	return nil // always 202 (no account disclosure)
}

// HashLinkToken is the stored form of a parent link token (SHA-256 hex).
func HashLinkToken(token string) string {
	s := sha256.Sum256([]byte(token))
	return hex.EncodeToString(s[:])
}

// NewLinkToken returns a random URL-safe token of 32 bytes.
func NewLinkToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func linkExpired() error { return problem.New(problem.LinkExpired, "") }

// ConfirmParentEmail implements confirmParentEmail (F135-AC-13): the one-time token sets parent_email_confirmed_at;
// unknown, expired or used → 410 LINK_EXPIRED.
func (h SelfRegistration) ConfirmParentEmail(ctx context.Context, token string) (err error) {
	ctx, done := observability.UseCase(ctx, "identity.command.ConfirmParentEmail")
	defer func() { done(err) }()
	if ctx, err = commonScope(ctx); err != nil {
		return err
	}
	now := h.now()
	ok := false
	err = h.UoW.Do(ctx, func(ctx context.Context) error {
		userID, found, err := h.Repo.UseToken(ctx, write.ParentLinkEmailConfirm, HashLinkToken(token), now)
		if err != nil || !found {
			return err
		}
		ok = true
		if err := h.Repo.ConfirmEmail(ctx, userID, now); err != nil {
			return err
		}
		return h.Audit.Record(ctx, audit.Event{Action: AuditParentEmailConfirmed, TargetType: "user", TargetID: userID.String(),
			Result: audit.ResultSuccess})
	})
	if err != nil {
		return unavailable(err)
	}
	if h.Metrics != nil {
		h.Metrics.ParentEmail("confirm", map[bool]string{true: "confirmed", false: "expired"}[ok])
	}
	if !ok {
		return linkExpired()
	}
	return nil
}

// ResetByParentLink implements resetPasswordByParentLink (F135-AC-20): the one-time token is consumed in the transaction
// that sets the password; a policy refusal rolls back (the token stays usable).
func (h SelfRegistration) ResetByParentLink(ctx context.Context, token string, newPassword []byte) (out PasswordRecoveryResult, err error) {
	ctx, done := observability.UseCase(ctx, "identity.command.ResetPasswordByParentLink")
	defer func() { done(err) }()
	defer clear(newPassword)
	result := "error"
	defer func() { h.recoveryMetric(recoveryKindParentLink, result) }()
	if h.Crypto == nil || !h.Crypto.Ready() {
		return out, unavailable(errors.New("self-registration keys are not configured"))
	}
	if n := len(newPassword); n < 1 || n > 128 {
		result = "invalid"
		return out, problem.Invalid("new_password", problem.SubInvalid, "1–128 characters")
	}
	if ctx, err = commonScope(ctx); err != nil {
		return out, err
	}
	now := h.now()
	// The token is checked first and consumed only with the new password (a policy refusal keeps it usable).
	var full *write.SelfRegisteredAccount
	err = h.UoW.Do(ctx, func(ctx context.Context) error {
		userID, found, err := h.Repo.PeekToken(ctx, write.ParentLinkPasswordReset, HashLinkToken(token), now)
		if err != nil || !found {
			return err
		}
		full, err = h.Repo.ByUserID(ctx, userID, h.Issuers)
		return err
	})
	if err != nil {
		return out, unavailable(err)
	}
	if full == nil || full.Status != "active" || full.Subject == "" {
		result = "expired"
		return out, linkExpired()
	}
	out, err = h.setNewPassword(ctx, *full, newPassword, write.RecoveryRevokeRotated, "parent_link", now, func(ctx context.Context) error {
		_, found, err := h.Repo.UseToken(ctx, write.ParentLinkPasswordReset, HashLinkToken(token), now)
		if err != nil {
			return err
		}
		if !found { // used concurrently
			return linkExpired()
		}
		return nil
	})
	switch {
	case err == nil:
		result = "ok"
	case problem.From(err, "").Code == problem.ValidationFailed:
		result = "invalid"
	}
	return out, err
}

// SelfRegistrationEvidence implements getSelfRegistrationEvidence (F135-AC-32): System Admin (platform.user.manage) with
// X-Tenant-Id = common; the masked parent email only (never the device HMAC or the clear address). Each view is
// audited, so it runs in the write context.
type SelfRegistrationEvidence struct {
	UoW    write.UnitOfWork
	Repo   write.SelfRegistrationRepository
	Crypto port.SelfRegistrationCrypto
	Audit  write.Auditor
}

// Handle returns the evidence of a self-registered student of the common tenant.
func (h SelfRegistrationEvidence) Handle(ctx context.Context, tenantID, studentID uuid.UUID) (out dto.SelfRegistrationEvidence, err error) {
	ctx, done := observability.UseCase(ctx, "identity.command.GetSelfRegistrationEvidence")
	defer func() { done(err) }()
	p, err := principal(ctx)
	if err != nil {
		return out, err
	}
	if err = authz.Require(ctx, p, authz.PermPlatformUserManage, authz.Resource{}); err != nil {
		return out, err
	}
	if tenantID != tenant.CommonTenantID {
		return out, problem.New(problem.NotFound, "")
	}
	sc, err := appscope.TargetTenant(p, tenant.CommonTenantID)
	if err != nil {
		return out, err
	}
	ctx = tenancy.WithScope(ctx, sc)
	err = h.UoW.Do(ctx, func(ctx context.Context) error {
		reg, err := h.Repo.ByUser(ctx, studentID)
		if err != nil {
			return err
		}
		if reg == nil {
			return problem.New(problem.NotFound, "")
		}
		out = dto.SelfRegistrationEvidence{StudentID: studentID.String(), TermsVersion: reg.TermsVersion, TermsLocale: reg.TermsLocale,
			ConsentedAt: reg.ConsentedAt.UTC(), Platform: reg.Platform, ClientVersion: reg.ClientVersion, ParentEmailConfirmedAt: reg.ParentEmailConfirmedAt}
		if reg.ParentEmailEnc != nil && h.Crypto != nil && h.Crypto.Ready() {
			plain, err := h.Crypto.Open(reg.ParentEmailEnc)
			if err != nil {
				return err
			}
			m := selfreg.MaskEmail(string(plain))
			clear(plain)
			out.ParentEmailMasked = &m
		}
		return h.Audit.Record(ctx, audit.Event{Action: AuditSelfRegEvidenceViewed, TargetType: "user", TargetID: studentID.String(),
			Result: audit.ResultSuccess})
	})
	return out, err
}

// ParentMail prepares the parent emails of the job email-sender (F124 queue, F135-AC-12, AC-20): the address is decrypted
// when sending and the one-time link issued then (only its SHA-256 is stored). A delivery whose account has no parent
// email (anonymized) or, for a reset, no confirmed email is skipped.
type ParentMail struct {
	Repo       write.SelfRegistrationRepository
	Crypto     port.SelfRegistrationCrypto
	PortalBase string // EW_PORTAL_BASE_URL
	ConfirmTTL time.Duration
	ResetTTL   time.Duration
	Now        func() time.Time
}

// Prepare returns the address, locale and link of a parent delivery; ok false = skip. It runs in the send transaction
// under the scope of the delivery tenant (the common tenant).
func (m ParentMail) Prepare(ctx context.Context, d write.EmailDelivery) (to, link string, ok bool, err error) {
	if m.Crypto == nil || !m.Crypto.Ready() {
		return "", "", false, nil
	}
	reg, err := m.Repo.ByUser(ctx, d.RecipientID)
	if err != nil || reg == nil || reg.ParentEmailEnc == nil {
		return "", "", false, err
	}
	kind, path, ttl := write.ParentLinkEmailConfirm, "/phu-huynh/xac-nhan", m.ConfirmTTL
	if d.Template == staffmail.TemplateParentPasswordReset {
		if reg.ParentEmailConfirmedAt == nil {
			return "", "", false, nil
		}
		kind, path, ttl = write.ParentLinkPasswordReset, "/phu-huynh/dat-lai-mat-khau", m.ResetTTL
	}
	plain, err := m.Crypto.Open(reg.ParentEmailEnc)
	if err != nil {
		return "", "", false, err
	}
	token, err := NewLinkToken()
	if err != nil {
		return "", "", false, err
	}
	now := time.Now().UTC()
	if m.Now != nil {
		now = m.Now().UTC()
	}
	if err := m.Repo.IssueToken(ctx, d.RecipientID, kind, HashLinkToken(token), now.Add(ttl)); err != nil {
		return "", "", false, err
	}
	return string(plain), strings.TrimRight(m.PortalBase, "/") + path + "?token=" + token, true, nil
}
