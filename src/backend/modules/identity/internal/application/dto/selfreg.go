package dto

import (
	"encoding/json"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/settings"
)

// SelfRegistrationSettings is the SelfRegistrationSettings schema (self_registration_enabled, ADR-0104).
type SelfRegistrationSettings struct {
	Enabled   bool       `json:"enabled"`
	IsDefault bool       `json:"is_default"`
	UpdatedAt *time.Time `json:"updated_at"`
	Version   int64      `json:"-"`
}

// SelfRegistrationOf decodes self_registration (CONFIG_DEFAULTS value with is_default when not configured).
func SelfRegistrationOf(d settings.Defaults, value []byte, version int64, updatedAt *time.Time) (SelfRegistrationSettings, error) {
	v := d.SelfRegistration
	if version > 0 {
		if err := json.Unmarshal(value, &v); err != nil {
			return SelfRegistrationSettings{}, err
		}
	}
	return SelfRegistrationSettings{Enabled: v.Enabled, IsDefault: version == 0, UpdatedAt: updatedAt, Version: version}, nil
}

// RegistrationTerms is the RegistrationTerms schema (getRegistrationTerms, F135-AC-01, AC-10).
type RegistrationTerms struct {
	Enabled      bool          `json:"enabled"`
	TermsVersion string        `json:"terms_version"`
	Locale       string        `json:"locale"`
	Text         string        `json:"text"`
	MaxLengths   TermsMaxLengs `json:"max_lengths"`
}

// TermsMaxLengs are the input limits of the registration screen (contract maxLength).
type TermsMaxLengs struct {
	Username    int `json:"username"`
	Password    int `json:"password"`
	ParentEmail int `json:"parent_email"`
}

// SelfRegistrationEvidence is the SelfRegistrationEvidence schema (F135-AC-32): never the device HMAC or the clear email.
type SelfRegistrationEvidence struct {
	StudentID              string     `json:"student_id"`
	TermsVersion           string     `json:"terms_version"`
	TermsLocale            string     `json:"terms_locale"`
	ConsentedAt            time.Time  `json:"consented_at"`
	Platform               string     `json:"platform"`
	ClientVersion          string     `json:"client_version"`
	ParentEmailMasked      *string    `json:"parent_email_masked"`
	ParentEmailConfirmedAt *time.Time `json:"parent_email_confirmed_at"`
}
