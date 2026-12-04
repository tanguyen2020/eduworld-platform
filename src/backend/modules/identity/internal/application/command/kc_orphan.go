package command

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// Keycloak attribute ew_provisioned_by marks the user a creation command made before its database transaction. With
// the other checks of adoptKCOrphan it proves that a disabled user is the orphan of an earlier failed attempt of the
// same command, which a retry may adopt (ACCOUNT_PROVISIONING §3.4).
const (
	kcProvisionedByAttribute     = "ew_provisioned_by"
	kcProvisionedByCommon        = "platform_common" // createCommonTenantStudents
	kcProvisionedByTenantStaff   = "tenant_staff"    // createTenantUser
	kcProvisionedByPlatformStaff = "platform_staff"  // createPlatformUser
)

// kcOrphanAdmin is the Keycloak part of adopting and compensating an orphan.
type kcOrphanAdmin interface {
	FindUserByUsername(ctx context.Context, username string) (port.KCUser, error)
	UserAttribute(ctx context.Context, userID, name string) (string, error)
	UserRealmRoles(ctx context.Context, userID string) ([]string, error)
	EnableUser(ctx context.Context, userID string) error
	DisableUser(ctx context.Context, userID string) error
}

// kcOrphan is what the Keycloak user holding a username must match before a retried creation adopts it.
type kcOrphan struct {
	username       string
	email          string // the user's email must equal it ("" = the user has no email: students)
	provisionedBy  string
	tenant         string // expected ew_tenant ("" = not checked)
	forbiddenRoles []string
}

// identityLinked reports whether an identity of the local issuer links a Keycloak user, soft-deleted included.
type identityLinked func(ctx context.Context, subject string) (bool, error)

// linkedIn runs check in its own transaction of uow.
func linkedIn(uow write.UnitOfWork, issuer string, check func(ctx context.Context, issuer, subject string) (bool, error)) identityLinked {
	return func(ctx context.Context, subject string) (bool, error) {
		var linked bool
		err := uow.Do(ctx, func(ctx context.Context) error {
			var err error
			linked, err = check(ctx, issuer, subject)
			return err
		})
		return linked, err
	}
}

// adoptKCOrphan returns the Keycloak user holding want.username and its eduworld_user_id when every condition holds:
// disabled, same email, ew_provisioned_by = want.provisionedBy, ew_tenant = want.tenant (when set), a valid
// eduworld_user_id, none of want.forbiddenRoles, and no identity linking it. Otherwise the code is USERNAME_TAKEN (the
// user is not touched), or UNAVAILABLE when a lookup fails.
func adoptKCOrphan(ctx context.Context, kc kcOrphanAdmin, linked identityLinked, want kcOrphan) (string, uuid.UUID, problem.Code) {
	u, err := kc.FindUserByUsername(ctx, want.username)
	if errors.Is(err, port.ErrKCNotFound) {
		return "", uuid.Nil, problem.UsernameTaken // the conflict is another account's email, or its holder is gone
	}
	if err != nil {
		return "", uuid.Nil, problem.Unavailable
	}
	if u.Enabled || !strings.EqualFold(u.Email, want.email) { // a live account, a request in flight, or someone else
		return "", uuid.Nil, problem.UsernameTaken
	}
	attr := func(name string) (string, problem.Code) {
		v, err := kc.UserAttribute(ctx, u.ID, name)
		if err != nil {
			return "", problem.Unavailable
		}
		return v, ""
	}
	source, code := attr(kcProvisionedByAttribute)
	if code != "" {
		return "", uuid.Nil, code
	}
	if source != want.provisionedBy {
		return "", uuid.Nil, problem.UsernameTaken
	}
	if want.tenant != "" {
		t, code := attr("ew_tenant")
		if code != "" {
			return "", uuid.Nil, code
		}
		if t != want.tenant {
			return "", uuid.Nil, problem.UsernameTaken
		}
	}
	raw, code := attr("eduworld_user_id")
	if code != "" {
		return "", uuid.Nil, code
	}
	userID, ok := parseUserID(raw)
	if !ok {
		return "", uuid.Nil, problem.UsernameTaken
	}
	if len(want.forbiddenRoles) > 0 {
		roles, err := kc.UserRealmRoles(ctx, u.ID)
		if err != nil {
			return "", uuid.Nil, problem.Unavailable
		}
		for _, r := range roles {
			for _, f := range want.forbiddenRoles {
				if r == f {
					return "", uuid.Nil, problem.UsernameTaken
				}
			}
		}
	}
	isLinked, err := linked(ctx, u.ID)
	if err != nil {
		return "", uuid.Nil, problem.Unavailable
	}
	if isLinked { // a locked, deactivated, cleaned-up or anonymized account keeps its Keycloak user
		return "", uuid.Nil, problem.UsernameTaken
	}
	slog.InfoContext(ctx, "identity: adopting the Keycloak user of a failed creation", "keycloak_user_id", u.ID, "provisioned_by", want.provisionedBy)
	return u.ID, userID, ""
}

// orphanProblem is the error of a staff creation whose username Keycloak holds and that adoptKCOrphan refused.
func orphanProblem(code problem.Code) error {
	if code == problem.Unavailable {
		return problem.New(problem.Unavailable, "").Retry()
	}
	return problem.New(code, "") // the account exists on the SSO (same username or email)
}

// compensateKC disables the Keycloak user of a creation whose database rows were not committed, unless an identity
// already links it (another request adopting the same orphan committed first: its account must stay usable). A failure
// is logged by id only; the user then stays enabled and is not adopted automatically (ACCOUNT_PROVISIONING §3.4).
func compensateKC(ctx context.Context, kc kcOrphanAdmin, linked identityLinked, kcID, what string) {
	ctx = context.WithoutCancel(ctx)
	if isLinked, err := linked(ctx, kcID); err == nil && isLinked {
		return
	}
	if err := kc.DisableUser(ctx, kcID); err != nil {
		slog.ErrorContext(ctx, "identity: creation compensation failed", "creation", what, "keycloak_user_id", kcID, "error", err)
	}
}
