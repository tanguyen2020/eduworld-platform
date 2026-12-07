package command

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/gamelogin"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/selfreg"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/user"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/audit"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/idempotency"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// StudentPasswordResetResult is StudentPasswordResetResult; InitialPassword is only in the first answer.
type StudentPasswordResetResult struct {
	StudentID         uuid.UUID `json:"student_id"`
	Username          string    `json:"username"`
	InitialPassword   string    `json:"initial_password,omitempty"`
	PasswordTemporary bool      `json:"password_temporary"`
	PasswordRedacted  bool      `json:"password_redacted"`
	ResetAt           time.Time `json:"reset_at"`
	// RecoveryCode is the new recovery code of a self-registered student (F135-AC-33), first answer only.
	RecoveryCode string `json:"recovery_code,omitempty"`
}

// ResetStudentPassword implements resetStudentPassword (F016-AC-25..AC-27, ACCOUNT_PROVISIONING §6d): School
// Admin of the student's school, Tenant Admin, or System Admin with the target tenant; a random password is
// set on Keycloak (temporary for grades 6–9), returned once, never stored or logged; the game sessions are
// revoked (password_changed) and user.access_revoked (password_changed) is published — the user stays enabled.
type ResetStudentPassword struct {
	UoW      write.UnitOfWork
	Repo     write.LifecycleRepository
	KC       port.KeycloakPasswordAdmin
	Sessions GameAuthSessionRevoker
	Events   write.EventPublisher
	Audit    write.Auditor
	Issuers  []string
	Clock    func() time.Time
	// SelfReg and Crypto rotate the recovery code of a self-registered student (F135-AC-33); nil: no rotation.
	SelfReg write.SelfRegistrationRepository
	Crypto  port.SelfRegistrationCrypto
}

// Handle resets the password of studentID.
func (h ResetStudentPassword) Handle(ctx context.Context, studentID uuid.UUID, reason string) (out StudentPasswordResetResult, err error) {
	ctx, done := observability.UseCase(ctx, "identity.command.ResetStudentPassword")
	defer func() { done(err) }()
	p, err := principal(ctx)
	if err != nil {
		return out, err
	}
	if p.TenantID == nil || p.UserType != authz.UserTypeStaff {
		return out, problem.New(problem.PermissionDenied, "")
	}
	if !p.IsSystemAdmin && !p.Has(authz.PermLmsStudentPasswordReset) {
		// no grant at all: 403 before the input is checked (R26); the school of the student is checked below
		return out, authz.Require(ctx, p, authz.PermLmsStudentPasswordReset, authz.Resource{TenantID: p.TenantID})
	}
	if n := len(strings.TrimSpace(reason)); n < 3 || n > 500 {
		return out, problem.Invalid("reason", problem.SubInvalid, "3..500 characters")
	}
	sc, err := authz.ScopeFor(p)
	if err != nil {
		return out, problem.New(problem.PermissionDenied, "").Wrap(err)
	}
	ctx = tenancy.WithScope(ctx, sc)
	var target *write.LifecycleTarget
	var sub string
	if err := h.UoW.Do(ctx, func(ctx context.Context) error {
		if target, err = h.Repo.Target(ctx, studentID); err != nil {
			return err
		}
		if target == nil || target.UserType != string(authz.UserTypeStudent) || target.StudentTenantID == nil || *target.StudentTenantID != *p.TenantID {
			return problem.New(problem.NotFound, "")
		}
		if !p.IsSystemAdmin {
			if err := authz.Require(ctx, p, authz.PermLmsStudentPasswordReset, authz.Resource{TenantID: p.TenantID, SchoolID: target.StudentSchoolID}); err != nil {
				return err
			}
		}
		sub, err = h.Repo.KeycloakSubject(ctx, studentID, h.Issuers)
		return err
	}); err != nil {
		return out, err
	}
	if sub == "" {
		return out, problem.New(problem.Conflict, "the student has no login account yet")
	}
	password, err := user.GeneratePassword(target.Username)
	if err != nil {
		return out, unavailable(err)
	}
	temporary := user.TemporaryPassword(target.GradeLevel)
	if err := h.KC.SetPassword(ctx, sub, password, temporary); err != nil {
		if errors.Is(err, port.ErrKCPasswordPolicy) {
			// The realm policy refused the generated password: 422, not a transient 503 (the password is never echoed).
			return out, problem.Invalid("password", SubPasswordPolicy, "the generated password does not meet the realm password policy")
		}
		return out, unavailable(err)
	}
	if h.Sessions != nil {
		if _, err := h.Sessions.RevokeSessions(ctx, write.SessionFilter{UserID: studentID}, gamelogin.RevokePasswordChanged); err != nil {
			return out, unavailable(err)
		}
	}
	now := time.Now().UTC()
	if h.Clock != nil {
		now = h.Clock().UTC()
	}
	out = StudentPasswordResetResult{StudentID: studentID, Username: target.Username, InitialPassword: password,
		PasswordTemporary: temporary, ResetAt: now}
	tenant := *p.TenantID
	var code, codeHash string
	if h.SelfReg != nil && h.Crypto != nil && h.Crypto.Ready() {
		if code, err = selfreg.NewRecoveryCode(); err == nil {
			codeHash, err = h.Crypto.HashRecoveryCode(code)
		}
		if err != nil {
			return out, unavailable(err)
		}
	}
	err = h.UoW.Do(ctx, func(ctx context.Context) error {
		if codeHash != "" {
			reg, err := h.SelfReg.ByUser(ctx, studentID)
			if err != nil {
				return err
			}
			if reg != nil { // self-registered: the old code is revoked, a new one is returned once
				if _, err := h.SelfReg.RevokeRecoveryCodes(ctx, studentID, write.RecoveryRevokeAdminReset, now); err != nil {
					return err
				}
				if err := h.SelfReg.InsertRecoveryCode(ctx, studentID, codeHash); err != nil {
					return err
				}
				out.RecoveryCode = selfreg.FormatRecoveryCode(code)
			}
		}
		if err := h.Events.Publish(ctx, write.Event{Type: "user.access_revoked", SubjectType: "user", SubjectID: studentID.String(),
			TenantID: &tenant, Payload: map[string]any{"user_id": studentID, "reason": "password_changed", "tenant_id": tenant}}); err != nil {
			return err
		}
		ev := audit.Event{Action: "lms.student.password_reset", TargetType: "user", TargetID: studentID.String(), Result: audit.ResultSuccess,
			Reason: reason, Metadata: map[string]any{"password_temporary": temporary}}
		if target.StudentSchoolID != nil {
			ev.SchoolID = target.StudentSchoolID.String()
		}
		if err := h.Audit.Record(ctx, ev); err != nil {
			return err
		}
		red := out
		red.InitialPassword, red.PasswordRedacted, red.RecoveryCode = "", true, ""
		return idempotency.SetResult(ctx, red) // a replay never carries the password
	})
	if err != nil {
		return StudentPasswordResetResult{}, err
	}
	return out, nil
}
