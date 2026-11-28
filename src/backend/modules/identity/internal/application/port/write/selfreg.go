package write

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Kinds of parent link tokens (identity.parent_link_tokens.kind).
const (
	ParentLinkEmailConfirm  = "email_confirm"
	ParentLinkPasswordReset = "password_reset"
)

// Revoke reasons of identity.recovery_codes.
const (
	RecoveryRevokeUsed       = "used"
	RecoveryRevokeRotated    = "rotated"
	RecoveryRevokeAdminReset = "admin_reset"
	RecoveryRevokeAnonymized = "anonymized"
)

// SelfRegistrationRow is the evidence of one self-registration (identity.self_registrations, F135).
type SelfRegistrationRow struct {
	ID                     uuid.UUID
	UserID                 uuid.UUID
	TermsVersion           string
	TermsLocale            string
	ConsentedAt            time.Time
	DeviceIDHash           string
	DeviceHashKeyVersion   int16
	Platform               string
	ClientVersion          string
	ParentEmailEnc         []byte // nil: no parent email
	ParentEmailHash        *string
	ParentEmailConfirmedAt *time.Time
}

// SelfRegisteredAccount is a live self-registered account found by username (recovery).
type SelfRegisteredAccount struct {
	UserID   uuid.UUID
	Username string
	Status   string
	Subject  string // Keycloak user id ("" when the identity is missing)
	Reg      SelfRegistrationRow
}

// SelfRegistrationRepository stores the evidence, the recovery codes, the attempts and the parent link tokens of
// self-registration. Every method runs in the current transaction under the scope of the common tenant.
type SelfRegistrationRepository interface {
	// LockDevice takes a transaction advisory lock on the device hash (the device limit is re-counted under it).
	LockDevice(ctx context.Context, deviceHash string) error
	// CountDevice counts registrations of any of the device hashes created at or after since.
	CountDevice(ctx context.Context, deviceHashes []string, since time.Time) (int, error)
	// CountSince counts every registration created at or after since (global hourly ceiling).
	CountSince(ctx context.Context, since time.Time) (int, error)
	// Create inserts the evidence.
	Create(ctx context.Context, r SelfRegistrationRow) error
	// ByUser returns the evidence of a user (nil when the user did not self-register).
	ByUser(ctx context.Context, userID uuid.UUID) (*SelfRegistrationRow, error)
	// ByUsername returns the live self-registered account of a normalized username (nil otherwise).
	ByUsername(ctx context.Context, username string, issuers []string) (*SelfRegisteredAccount, error)
	// ByUserID returns the live self-registered account of a user id (nil otherwise).
	ByUserID(ctx context.Context, userID uuid.UUID, issuers []string) (*SelfRegisteredAccount, error)
	// ConfirmEmail sets parent_email_confirmed_at (no-op when already confirmed).
	ConfirmEmail(ctx context.Context, userID uuid.UUID, at time.Time) error
	// CountParentMails counts the parent emails queued since `since` to every account sharing the email hash.
	CountParentMails(ctx context.Context, emailHash string, since time.Time) (int, error)
	// ClearPII clears the parent email of a user (anonymization).
	ClearPII(ctx context.Context, userID uuid.UUID) error

	// ActiveRecoveryCode returns the id and hash of the active code of a user, locked FOR UPDATE ("" when none).
	ActiveRecoveryCode(ctx context.Context, userID uuid.UUID) (uuid.UUID, string, error)
	// RevokeRecoveryCodes revokes the active code of a user (reason, at); returns the number revoked.
	RevokeRecoveryCodes(ctx context.Context, userID uuid.UUID, reason string, at time.Time) (int, error)
	// InsertRecoveryCode stores the hash of the new active code.
	InsertRecoveryCode(ctx context.Context, userID uuid.UUID, hash string) error

	// RecordAttempt appends one recovery attempt (kind code | parent_link, result ok | invalid | limited).
	RecordAttempt(ctx context.Context, usernameHash, deviceHash, kind, result string, at time.Time) error
	// CountFailedAttempts counts failed attempts by username hash and by device hash since `since`.
	CountFailedAttempts(ctx context.Context, usernameHash, deviceHash string, since time.Time) (byUser, byDevice int, err error)

	// IssueToken stores the SHA-256 of a new one-time token, superseding the unused token of the same kind.
	IssueToken(ctx context.Context, userID uuid.UUID, kind, tokenHash string, expiresAt time.Time) error
	// PeekToken returns the user of a live token of kind without consuming it.
	PeekToken(ctx context.Context, kind, tokenHash string, now time.Time) (uuid.UUID, bool, error)
	// UseToken consumes a live token of kind (used_at, atomic); false when unknown, expired or used.
	UseToken(ctx context.Context, kind, tokenHash string, now time.Time) (uuid.UUID, bool, error)
}
