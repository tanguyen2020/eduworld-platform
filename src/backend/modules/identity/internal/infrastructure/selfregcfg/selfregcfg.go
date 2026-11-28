// Package selfregcfg reads the parameters of student self-registration from configuration (F135, ACCOUNT_PROVISIONING
// §3.5): the CONFIG_DEFAULTS values apply when a variable is absent (AGENTS R33 — the fallbacks below are those values),
// and holds its Prometheus metrics (fixed label sets: never a name, a device or an address — R14).
package selfregcfg

import (
	"errors"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/command"
	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/selfreg"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/config"
)

// DefaultReservedPrefixes is self_registration_reserved_username_prefixes (CONFIG_DEFAULTS).
var DefaultReservedPrefixes = []string{"hs.", "ad.", "qlcm.", "admin", "eduworld", "system", "support"}

// ConfigFrom reads EW_SELF_REGISTRATION_DEVICE_DAILY_LIMIT (3), EW_SELF_REGISTRATION_GLOBAL_HOURLY_LIMIT (300),
// EW_SELF_REGISTRATION_RESERVED_PREFIXES, EW_PARENT_EMAIL_CONFIRM_TTL (72h), EW_PARENT_RESET_LINK_TTL (60m),
// EW_PARENT_EMAIL_DAILY_SEND_LIMIT (5), EW_RECOVERY_ATTEMPT_LIMIT_USERNAME (5 per hour) and
// EW_RECOVERY_ATTEMPT_LIMIT_DEVICE (20 per hour). loc is the platform time zone (days of the device limit).
func ConfigFrom(c *config.Config, loc *time.Location) (command.SelfRegistrationConfig, error) {
	out := command.SelfRegistrationConfig{
		DeviceDailyLimit:    c.Int("EW_SELF_REGISTRATION_DEVICE_DAILY_LIMIT", 3),
		GlobalHourlyLimit:   c.Int("EW_SELF_REGISTRATION_GLOBAL_HOURLY_LIMIT", 300),
		AgeMargin:           selfreg.DefaultAgeMargin(),
		ReservedPrefixes:    c.List("EW_SELF_REGISTRATION_RESERVED_PREFIXES"),
		ConfirmTTL:          c.Duration("EW_PARENT_EMAIL_CONFIRM_TTL", 72*time.Hour),
		ResetTTL:            c.Duration("EW_PARENT_RESET_LINK_TTL", 60*time.Minute),
		DailySendLimit:      c.Int("EW_PARENT_EMAIL_DAILY_SEND_LIMIT", 5),
		RecoveryUserLimit:   c.Int("EW_RECOVERY_ATTEMPT_LIMIT_USERNAME", 5),
		RecoveryDeviceLimit: c.Int("EW_RECOVERY_ATTEMPT_LIMIT_DEVICE", 20),
		Location:            loc,
	}
	if len(out.ReservedPrefixes) == 0 {
		out.ReservedPrefixes = DefaultReservedPrefixes
	}
	if out.DeviceDailyLimit < 1 || out.GlobalHourlyLimit < 1 || out.DailySendLimit < 0 || out.RecoveryUserLimit < 1 ||
		out.RecoveryDeviceLimit < 1 || out.ConfirmTTL <= 0 || out.ResetTTL <= 0 {
		return out, errors.New("selfregcfg: self-registration limits and link TTLs must be positive")
	}
	return out, nil
}

// Metrics implements command.SelfRegistrationMetrics.
type Metrics struct {
	registrations, recoveries, parentEmails *prometheus.CounterVec
}

var _ command.SelfRegistrationMetrics = (*Metrics)(nil)

// NewMetrics builds the collectors and registers them on reg (nil = unregistered, tests); an already registered
// collector is reused.
func NewMetrics(reg prometheus.Registerer) (*Metrics, error) {
	m := &Metrics{
		registrations: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "eduworld_self_registration_total",
			Help: "Student self-registrations by result (created, invalid, username_taken, device_limit, busy, disabled, curfew, error)."},
			[]string{"result"}),
		recoveries: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "eduworld_password_recovery_total",
			Help: "Password recoveries of self-registered students by method (code, parent_link) and result."}, []string{"method", "result"}),
		parentEmails: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "eduworld_parent_email_total",
			Help: "Parent emails of self-registration by kind (confirm, reset) and result (queued, limited, confirmed, expired)."},
			[]string{"kind", "result"}),
	}
	if reg == nil {
		return m, nil
	}
	for _, c := range []**prometheus.CounterVec{&m.registrations, &m.recoveries, &m.parentEmails} {
		if err := reg.Register(*c); err != nil {
			var are prometheus.AlreadyRegisteredError
			if !errors.As(err, &are) {
				return nil, err
			}
			existing, ok := are.ExistingCollector.(*prometheus.CounterVec)
			if !ok {
				return nil, err
			}
			*c = existing
		}
	}
	return m, nil
}

// Registration implements command.SelfRegistrationMetrics.
func (m *Metrics) Registration(result string) { m.registrations.WithLabelValues(result).Inc() }

// Recovery implements command.SelfRegistrationMetrics.
func (m *Metrics) Recovery(method, result string) { m.recoveries.WithLabelValues(method, result).Inc() }

// ParentEmail implements command.SelfRegistrationMetrics.
func (m *Metrics) ParentEmail(kind, result string) {
	m.parentEmails.WithLabelValues(kind, result).Inc()
}
