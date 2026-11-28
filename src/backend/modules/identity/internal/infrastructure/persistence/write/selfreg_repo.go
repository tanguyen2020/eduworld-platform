package write

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/ent"
	entplt "github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/ent/parentlinktoken"
	entrc "github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/ent/recoverycode"
	entsr "github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/ent/selfregistration"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port/write"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/staffmail"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/entx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// SelfRegistrationRepo implements write.SelfRegistrationRepository (F135) on identity.self_registrations,
// identity.recovery_codes, identity.recovery_attempts and identity.parent_link_tokens. Reads and writes go through ent
// (tenant + soft-delete interceptors) under the scope of the common tenant; the explicit SQL statements carry their own
// tenant and deleted_at conditions.
type SelfRegistrationRepo struct{}

var _ write.SelfRegistrationRepository = SelfRegistrationRepo{}

// scopeTenant returns the single tenant of the scope (the common tenant).
func scopeTenant(ctx context.Context) (uuid.UUID, error) {
	s, ok := tenancy.ScopeFrom(ctx)
	if !ok || len(s.TenantIDs()) != 1 {
		return uuid.Nil, errors.New("selfreg repo: needs the TenantScope of the common tenant")
	}
	return s.TenantIDs()[0], nil
}

func isNotFound(err error) bool { return ent.IsNotFound(err) }

// LockDevice implements write.SelfRegistrationRepository (pg_advisory_xact_lock on the device hash).
func (SelfRegistrationRepo) LockDevice(ctx context.Context, deviceHash string) error {
	tx, ok := entx.Tx(ctx)
	if !ok {
		return entx.ErrNoTransaction
	}
	// tenancyguard:ok advisory lock only, reads no table
	_, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('selfreg:' || $1, 0))`, deviceHash)
	return err
}

// CountDevice implements write.SelfRegistrationRepository.
func (SelfRegistrationRepo) CountDevice(ctx context.Context, hashes []string, since time.Time) (int, error) {
	if len(hashes) == 0 {
		return 0, nil
	}
	return client(ctx).SelfRegistration.Query().Where(entsr.DeviceIDHashIn(hashes...), entsr.CreatedAtGTE(since.UTC())).Count(ctx)
}

// CountSince implements write.SelfRegistrationRepository.
func (SelfRegistrationRepo) CountSince(ctx context.Context, since time.Time) (int, error) {
	return client(ctx).SelfRegistration.Query().Where(entsr.CreatedAtGTE(since.UTC())).Count(ctx)
}

// Create implements write.SelfRegistrationRepository.
func (SelfRegistrationRepo) Create(ctx context.Context, r write.SelfRegistrationRow) error {
	tid, err := scopeTenant(ctx)
	if err != nil {
		return err
	}
	c := client(ctx).SelfRegistration.Create().SetID(r.ID).SetTenantID(tid).SetUserID(r.UserID).SetTermsVersion(r.TermsVersion).
		SetTermsLocale(r.TermsLocale).SetConsentedAt(r.ConsentedAt.UTC()).SetDeviceIDHash(r.DeviceIDHash).
		SetDeviceHashKeyVersion(r.DeviceHashKeyVersion).SetPlatform(r.Platform).SetClientVersion(r.ClientVersion).
		SetCreatedAt(r.ConsentedAt.UTC())
	if r.ParentEmailEnc != nil {
		c.SetParentEmailEnc(r.ParentEmailEnc).SetNillableParentEmailHash(r.ParentEmailHash)
	}
	_, err = c.Save(ctx)
	return err
}

// ByUser implements write.SelfRegistrationRepository.
func (SelfRegistrationRepo) ByUser(ctx context.Context, userID uuid.UUID) (*write.SelfRegistrationRow, error) {
	e, err := client(ctx).SelfRegistration.Query().Where(entsr.UserID(userID)).Only(ctx)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	var enc []byte
	if e.ParentEmailEnc != nil {
		enc = *e.ParentEmailEnc
	}
	return &write.SelfRegistrationRow{ID: e.ID, UserID: e.UserID, TermsVersion: e.TermsVersion, TermsLocale: e.TermsLocale,
		ConsentedAt: e.ConsentedAt, DeviceIDHash: e.DeviceIDHash, DeviceHashKeyVersion: e.DeviceHashKeyVersion, Platform: e.Platform,
		ClientVersion: e.ClientVersion, ParentEmailEnc: enc, ParentEmailHash: e.ParentEmailHash,
		ParentEmailConfirmedAt: e.ParentEmailConfirmedAt}, nil
}

// account loads the live account (identity.users is global) and its Keycloak subject; nil when the user is not a live
// self-registered account of the scope tenant.
func (r SelfRegistrationRepo) account(ctx context.Context, where string, arg any, issuers []string) (*write.SelfRegisteredAccount, error) {
	tx, ok := entx.Tx(ctx)
	if !ok {
		return nil, entx.ErrNoTransaction
	}
	tid, err := scopeTenant(ctx)
	if err != nil {
		return nil, err
	}
	var a write.SelfRegisteredAccount
	var sub sql.NullString
	// tenancyguard:ok identity.users and identity.external_identities are global (G); identity.self_registrations has the explicit
	// tenant condition; deleted_at filtered on every table
	err = tx.QueryRowContext(ctx, `SELECT u.user_id, u.username, u.status,
			(SELECT e.subject FROM identity.external_identities e WHERE e.user_id = u.user_id AND e.issuer = ANY($3::text[])
				AND e.status = 'active' AND e.deleted_at IS NULL LIMIT 1)
		FROM identity.users u
		JOIN identity.self_registrations s ON s.user_id = u.user_id AND s.tenant_id = $2 AND s.deleted_at IS NULL
		WHERE `+where+` AND u.deleted_at IS NULL AND u.user_type = 'student'`, arg, tid, issuers).Scan(&a.UserID, &a.Username, &a.Status, &sub)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("selfreg account: %w", err)
	}
	a.Subject = sub.String
	reg, err := r.ByUser(ctx, a.UserID)
	if err != nil || reg == nil {
		return nil, err
	}
	a.Reg = *reg
	return &a, nil
}

// ByUsername implements write.SelfRegistrationRepository.
func (r SelfRegistrationRepo) ByUsername(ctx context.Context, username string, issuers []string) (*write.SelfRegisteredAccount, error) {
	if username == "" {
		return nil, nil
	}
	return r.account(ctx, "lower(u.username) = lower($1)", username, issuers)
}

// ByUserID implements write.SelfRegistrationRepository.
func (r SelfRegistrationRepo) ByUserID(ctx context.Context, userID uuid.UUID, issuers []string) (*write.SelfRegisteredAccount, error) {
	return r.account(ctx, "u.user_id = $1", userID, issuers)
}

// ConfirmEmail implements write.SelfRegistrationRepository.
func (SelfRegistrationRepo) ConfirmEmail(ctx context.Context, userID uuid.UUID, at time.Time) error {
	_, err := client(ctx).SelfRegistration.Update().Where(entsr.UserID(userID), entsr.ParentEmailConfirmedAtIsNil(), entsr.ParentEmailEncNotNil()).
		SetParentEmailConfirmedAt(at.UTC()).Save(ctx)
	return err
}

// CountParentMails implements write.SelfRegistrationRepository: deliveries of the parent templates queued since `since`
// to every account whose parent email has the same HMAC (siblings sharing an address count together).
func (SelfRegistrationRepo) CountParentMails(ctx context.Context, emailHash string, since time.Time) (int, error) {
	tx, ok := entx.Tx(ctx)
	if !ok {
		return 0, entx.ErrNoTransaction
	}
	tid, err := scopeTenant(ctx)
	if err != nil {
		return 0, err
	}
	var n int
	// tenancyguard:ok explicit tenant condition on both tables; deleted_at filtered (email_deliveries rows are never deleted)
	err = tx.QueryRowContext(ctx, `SELECT count(*) FROM identity.email_deliveries d
		JOIN identity.self_registrations s ON s.user_id = d.recipient_user_id AND s.tenant_id = $1 AND s.deleted_at IS NULL
		WHERE d.tenant_id = $1 AND d.deleted_at IS NULL AND s.parent_email_hash = $2 AND d.template_code = ANY($3::text[]) AND d.created_at >= $4`,
		tid, emailHash, []string{staffmail.TemplateParentEmailConfirm, staffmail.TemplateParentPasswordReset}, since.UTC()).Scan(&n)
	return n, err
}

// ClearPII implements write.SelfRegistrationRepository (anonymization keeps terms_version/consented_at, F135-AC-30).
func (SelfRegistrationRepo) ClearPII(ctx context.Context, userID uuid.UUID) error {
	_, err := client(ctx).SelfRegistration.Update().Where(entsr.UserID(userID)).ClearParentEmailEnc().ClearParentEmailHash().Save(ctx)
	return err
}

// ActiveRecoveryCode implements write.SelfRegistrationRepository (FOR UPDATE: one verification at a time per account).
func (SelfRegistrationRepo) ActiveRecoveryCode(ctx context.Context, userID uuid.UUID) (uuid.UUID, string, error) {
	tx, ok := entx.Tx(ctx)
	if !ok {
		return uuid.Nil, "", entx.ErrNoTransaction
	}
	tid, err := scopeTenant(ctx)
	if err != nil {
		return uuid.Nil, "", err
	}
	var id uuid.UUID
	var hash string
	// tenancyguard:ok explicit tenant condition; deleted_at filtered
	err = tx.QueryRowContext(ctx, `SELECT recovery_code_id, code_hash FROM identity.recovery_codes
		WHERE tenant_id = $1 AND user_id = $2 AND used_at IS NULL AND revoked_at IS NULL AND deleted_at IS NULL FOR UPDATE`, tid, userID).
		Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, "", nil
	}
	return id, hash, err
}

// RevokeRecoveryCodes implements write.SelfRegistrationRepository (used_at as well when the reason is used).
func (SelfRegistrationRepo) RevokeRecoveryCodes(ctx context.Context, userID uuid.UUID, reason string, at time.Time) (int, error) {
	u := client(ctx).RecoveryCode.Update().Where(entrc.UserID(userID), entrc.UsedAtIsNil(), entrc.RevokedAtIsNil()).
		SetRevokedAt(at.UTC()).SetRevokeReason(reason)
	if reason == write.RecoveryRevokeUsed {
		u.SetUsedAt(at.UTC())
	}
	return u.Save(ctx)
}

// InsertRecoveryCode implements write.SelfRegistrationRepository.
func (SelfRegistrationRepo) InsertRecoveryCode(ctx context.Context, userID uuid.UUID, hash string) error {
	tid, err := scopeTenant(ctx)
	if err != nil {
		return err
	}
	_, err = client(ctx).RecoveryCode.Create().SetTenantID(tid).SetUserID(userID).SetCodeHash(hash).Save(ctx)
	return err
}

// RecordAttempt implements write.SelfRegistrationRepository.
func (SelfRegistrationRepo) RecordAttempt(ctx context.Context, usernameHash, deviceHash, kind, result string, at time.Time) error {
	tid, err := scopeTenant(ctx)
	if err != nil {
		return err
	}
	c := client(ctx).RecoveryAttempt.Create().SetTenantID(tid).SetAttemptedAt(at.UTC()).SetKind(kind).SetResult(result)
	if usernameHash != "" {
		c.SetUsernameNormHash(usernameHash)
	}
	if deviceHash != "" {
		c.SetDeviceIDHash(deviceHash)
	}
	_, err = c.Save(ctx)
	return err
}

// CountFailedAttempts implements write.SelfRegistrationRepository (every attempt except ok counts).
func (SelfRegistrationRepo) CountFailedAttempts(ctx context.Context, usernameHash, deviceHash string, since time.Time) (int, int, error) {
	tx, ok := entx.Tx(ctx)
	if !ok {
		return 0, 0, entx.ErrNoTransaction
	}
	tid, err := scopeTenant(ctx)
	if err != nil {
		return 0, 0, err
	}
	var byUser, byDevice int
	// tenancyguard:ok explicit tenant condition; identity.recovery_attempts is append-only (no deleted_at)
	err = tx.QueryRowContext(ctx, `SELECT count(*) FILTER (WHERE username_norm_hash = $2), count(*) FILTER (WHERE device_id_hash = $3)
		FROM identity.recovery_attempts
		WHERE tenant_id = $1 AND attempted_at >= $4 AND result <> 'ok' AND (username_norm_hash = $2 OR device_id_hash = $3)`,
		tid, usernameHash, deviceHash, since.UTC()).Scan(&byUser, &byDevice)
	return byUser, byDevice, err
}

// IssueToken implements write.SelfRegistrationRepository (the unused token of the kind is soft-deleted as superseded).
func (SelfRegistrationRepo) IssueToken(ctx context.Context, userID uuid.UUID, kind, tokenHash string, expiresAt time.Time) error {
	tid, err := scopeTenant(ctx)
	if err != nil {
		return err
	}
	c := client(ctx)
	if _, err := c.ParentLinkToken.Delete().Where(entplt.UserID(userID), entplt.Kind(kind), entplt.UsedAtIsNil()).
		Exec(entx.WithDeleteReason(ctx, ReasonSuperseded)); err != nil {
		return fmt.Errorf("parent link token: supersede: %w", err)
	}
	_, err = c.ParentLinkToken.Create().SetTenantID(tid).SetUserID(userID).SetKind(kind).SetTokenHash(tokenHash).
		SetExpiresAt(expiresAt.UTC()).Save(ctx)
	return err
}

// PeekToken implements write.SelfRegistrationRepository.
func (SelfRegistrationRepo) PeekToken(ctx context.Context, kind, tokenHash string, now time.Time) (uuid.UUID, bool, error) {
	t, err := client(ctx).ParentLinkToken.Query().Where(entplt.TokenHash(tokenHash), entplt.Kind(kind), entplt.UsedAtIsNil(),
		entplt.ExpiresAtGT(now.UTC())).Only(ctx)
	if err != nil {
		if isNotFound(err) {
			return uuid.Nil, false, nil
		}
		return uuid.Nil, false, err
	}
	return t.UserID, true, nil
}

// UseToken implements write.SelfRegistrationRepository: one UPDATE … RETURNING (two concurrent uses cannot both succeed).
func (SelfRegistrationRepo) UseToken(ctx context.Context, kind, tokenHash string, now time.Time) (uuid.UUID, bool, error) {
	tx, ok := entx.Tx(ctx)
	if !ok {
		return uuid.Nil, false, entx.ErrNoTransaction
	}
	tid, err := scopeTenant(ctx)
	if err != nil {
		return uuid.Nil, false, err
	}
	var userID uuid.UUID
	// tenancyguard:ok explicit tenant condition; deleted_at filtered
	err = tx.QueryRowContext(ctx, `UPDATE identity.parent_link_tokens SET used_at = $3, updated_at = $3, version = version + 1
		WHERE tenant_id = $1 AND token_hash = $2 AND kind = $4 AND used_at IS NULL AND expires_at > $3 AND deleted_at IS NULL
		RETURNING user_id`, tid, tokenHash, now.UTC(), kind).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("parent link token: use: %w", err)
	}
	return userID, true, nil
}
