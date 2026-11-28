package query

import (
	"context"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/dto"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/settings"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/tenant"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/observability"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// RegistrationTerms implements getRegistrationTerms (public, F135-AC-01, AC-10, AC-15): the terms in force for the
// locale and whether self-registration is open (keys configured and self_registration_enabled on). Read only.
type RegistrationTerms struct {
	Terms    port.RegistrationTermsSource
	Crypto   port.SelfRegistrationCrypto
	Settings Settings
}

// Get returns the terms.
func (q RegistrationTerms) Get(ctx context.Context, locale string) (out dto.RegistrationTerms, err error) {
	ctx, done := observability.UseCase(ctx, "identity.query.GetRegistrationTerms")
	defer func() { done(err) }()
	t := q.Terms.Current(locale)
	out = dto.RegistrationTerms{TermsVersion: t.Version, Locale: t.Locale, Text: t.Text,
		MaxLengths: dto.TermsMaxLengs{Username: 32, Password: 128, ParentEmail: 254}}
	if q.Crypto == nil || !q.Crypto.Ready() {
		return out, nil
	}
	sc, err := authz.EventScope(tenant.CommonTenantID) // fixed by the server, never from the request
	if err != nil {
		return out, err
	}
	ctx = tenancy.WithScope(ctx, sc)
	out.Enabled, err = q.Settings.SelfRegistrationEnabled(ctx)
	return out, err
}

// SelfRegistrationEnabled reads self_registration_enabled (platform setting, CONFIG_DEFAULTS default) for the public
// routes: no principal needed, the platform settings are global.
func (q Settings) SelfRegistrationEnabled(ctx context.Context) (bool, error) {
	s, err := q.Reader.PlatformSetting(ctx, settings.KeySelfRegistration)
	if err != nil {
		return false, err
	}
	v, err := dto.SelfRegistrationOf(q.Defaults, s.Value, s.Version, s.UpdatedAt)
	return v.Enabled, err
}

// SelfRegistration is getSelfRegistrationSettings (platform.settings.write, F135-AC-25).
func (q Settings) SelfRegistration(ctx context.Context) (out dto.SelfRegistrationSettings, err error) {
	ctx, done := observability.UseCase(ctx, "identity.query.GetSelfRegistrationSettings")
	defer func() { done(err) }()
	if ctx, err = platformReader(ctx); err != nil {
		return out, err
	}
	s, err := q.Reader.PlatformSetting(ctx, settings.KeySelfRegistration)
	if err != nil {
		return out, err
	}
	return dto.SelfRegistrationOf(q.Defaults, s.Value, s.Version, s.UpdatedAt)
}
