package port

import (
	"context"

	"github.com/google/uuid"
)

// SelfRegistrationCrypto holds the secrets of self-registration (F135): HMAC of device ids, usernames and parent emails
// (versioned key), column encryption of the birth date and the parent email, argon2id of recovery codes. Ready is false
// when a key is missing: self-registration then answers disabled.
type SelfRegistrationCrypto interface {
	Ready() bool
	DeviceHash(id uuid.UUID) (hash string, keyVersion int16)
	DeviceHashes(id uuid.UUID) []string
	KeyedHash(purpose, value string) string
	Seal(plain []byte) ([]byte, error)
	Open(sealed []byte) ([]byte, error)
	HashRecoveryCode(code string) (string, error)
	VerifyRecoveryCode(code, hash string) bool
	DummyVerify(code string)
}

// RegistrationTerms is one version of the parent terms of the registration screen (seed of module identity).
type RegistrationTerms struct {
	Version string
	Locale  string
	Text    string
}

// RegistrationTermsSource serves the terms in force (immutable versions: a new text is a new version).
type RegistrationTermsSource interface {
	// Current returns the terms in force for locale ("vi" when the locale has no text).
	Current(locale string) RegistrationTerms
}

// KeycloakSelfRegistration creates the Keycloak user of a self-registration with its password in one call, so a password
// refused by the realm policy creates nothing (ErrKCPasswordPolicy; ErrKCConflict when the username is taken).
type KeycloakSelfRegistration interface {
	CreateUserWithPassword(ctx context.Context, u KCNewUser, password []byte) (string, error)
	ResetPassword(ctx context.Context, userID string, password []byte) error
	AddRealmRoles(ctx context.Context, userID string, roles ...string) error
	AddOrganizationMember(ctx context.Context, orgID, userID string) error
	FindUserByAttribute(ctx context.Context, name, value string) (KCUser, error)
	UserAttribute(ctx context.Context, userID, name string) (string, error)
	EnableUser(ctx context.Context, userID string) error
	DisableUser(ctx context.Context, userID string) error
	LogoutUser(ctx context.Context, userID string) error
}
