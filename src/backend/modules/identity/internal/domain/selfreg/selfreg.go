// Package selfreg holds the rules of student self-registration in the game (F135, ADR-0104, ACCOUNT_PROVISIONING §3.5):
// birth date plausible for the grade, username of the registration screen, recovery code, parent consent and email.
// Pure rules: no I/O, no clock of its own (callers pass now and the platform time zone). Hashing of recovery codes,
// HMAC of device ids and column encryption live in infrastructure.
package selfreg

import (
	"crypto/rand"
	"errors"
	"math/big"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/domain/user"
)

// Rule violations (422 VALIDATION_FAILED on the matching field).
var (
	ErrDateInvalid      = errors.New("selfreg: date_of_birth is not a valid YYYY-MM-DD date")
	ErrDateFuture       = errors.New("selfreg: date_of_birth is in the future")
	ErrAgeGrade         = errors.New("selfreg: date_of_birth is not plausible for the grade")
	ErrUsername         = errors.New("selfreg: username must match ^[a-z0-9._-]{3,32}$")
	ErrUsernameReserved = errors.New("selfreg: username starts with a reserved prefix")
	ErrConsentMissing   = errors.New("selfreg: parent consent not given")
	ErrTermsVersion     = errors.New("selfreg: terms version is not the one in force")
	ErrEmail            = errors.New("selfreg: parent_email is not a valid address")
)

// AgeMargin is self_registration_age_margin (CONFIG_DEFAULTS): the age by school year must lie in
// [grade + 5 − Below, grade + 5 + Above] and in [MinAge, MaxAge].
type AgeMargin struct{ Below, Above, MinAge, MaxAge int }

// DefaultAgeMargin is the CONFIG_DEFAULTS value (−1/+2 years, 5–16) [Confirmed — owner "chốt hết"].
func DefaultAgeMargin() AgeMargin { return AgeMargin{Below: 1, Above: 2, MinAge: 5, MaxAge: 16} }

// SchoolYear returns Y, the calendar year in which the current school year started (5 September, local time).
func SchoolYear(now time.Time, loc *time.Location) int {
	n := now.In(loc)
	if n.Before(time.Date(n.Year(), time.September, 5, 0, 0, 0, 0, loc)) {
		return n.Year() - 1
	}
	return n.Year()
}

var dateRe = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)

// CheckBirthDate parses dob (YYYY-MM-DD) and checks it against the grade (F135-AC-07): an existing date, not after today
// (local), and an age by school year inside the margin.
func CheckBirthDate(dob string, grade int, now time.Time, loc *time.Location, m AgeMargin) (time.Time, error) {
	if !dateRe.MatchString(dob) {
		return time.Time{}, ErrDateInvalid
	}
	d, err := time.ParseInLocation("2006-01-02", dob, loc)
	if err != nil {
		return time.Time{}, ErrDateInvalid
	}
	n := now.In(loc)
	if d.After(time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, loc)) {
		return time.Time{}, ErrDateFuture
	}
	age := SchoolYear(now, loc) - d.Year()
	if age < grade+5-m.Below || age > grade+5+m.Above || age < m.MinAge || age > m.MaxAge {
		return time.Time{}, ErrAgeGrade
	}
	return d, nil
}

var selfUsernameRe = regexp.MustCompile(`^[a-z0-9._-]{3,32}$`)

// CheckUsername normalizes a username like every account (trim, NFC, lower case — ADR-0067) and applies the stricter
// pattern of the registration screen and the reserved prefixes (self_registration_reserved_username_prefixes).
func CheckUsername(raw string, reserved []string) (string, error) {
	u, err := user.NormalizeUsername(raw)
	if err != nil || !selfUsernameRe.MatchString(u) {
		return "", ErrUsername
	}
	for _, p := range reserved {
		if p = strings.ToLower(strings.TrimSpace(p)); p != "" && strings.HasPrefix(u, p) {
			return "", ErrUsernameReserved
		}
	}
	return u, nil
}

// CheckConsent requires the parent box ticked on the terms version in force.
func CheckConsent(accepted bool, version, current string) error {
	if !accepted {
		return ErrConsentMissing
	}
	if version == "" || version != current {
		return ErrTermsVersion
	}
	return nil
}

// crockford is the Crockford base32 alphabet (no I, L, O, U).
const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// RecoveryCodeLen is the number of characters of a recovery code (60 bits).
const RecoveryCodeLen = 12

// NewRecoveryCode returns a random recovery code of RecoveryCodeLen Crockford characters (crypto/rand).
func NewRecoveryCode() (string, error) {
	b := make([]byte, RecoveryCodeLen)
	max := big.NewInt(int64(len(crockford)))
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = crockford[n.Int64()]
	}
	return string(b), nil
}

// FormatRecoveryCode shows a code in groups of four (ABCD-EFGH-JKMN).
func FormatRecoveryCode(c string) string {
	var sb strings.Builder
	for i, r := range c {
		if i > 0 && i%4 == 0 {
			sb.WriteByte('-')
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

// NormalizeRecoveryCode reads what a parent typed: upper case, without dashes and spaces, I/L read as 1 and O as 0
// (Crockford decoding). False when the result is not RecoveryCodeLen alphabet characters.
func NormalizeRecoveryCode(raw string) (string, bool) {
	r := strings.NewReplacer("-", "", " ", "", "I", "1", "L", "1", "O", "0").Replace(strings.ToUpper(raw))
	if len(r) != RecoveryCodeLen {
		return "", false
	}
	for _, c := range r {
		if !strings.ContainsRune(crockford, c) {
			return "", false
		}
	}
	return r, true
}

// EmailMax is the maxLength of parent_email (RFC 5321 path limit).
const EmailMax = 254

// NormalizeEmail checks a parent email (a bare address with a dotted domain, ≤ EmailMax) and lower-cases it, the form
// that is encrypted and keyed by HMAC.
func NormalizeEmail(raw string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" || len(s) > EmailMax || strings.ContainsAny(s, " <>\"") {
		return "", ErrEmail
	}
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || a.Name != "" {
		return "", ErrEmail
	}
	local, domain, ok := strings.Cut(s, "@")
	if !ok || local == "" || !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "", ErrEmail
	}
	return s, nil
}

// MaskEmail shows a normalized address to the System Admin as a***@g***.com: first letter of the local part, first
// letter of the domain and its last label (F135-AC-32).
func MaskEmail(e string) string {
	local, domain, ok := strings.Cut(e, "@")
	if !ok || local == "" || domain == "" {
		return "***"
	}
	tld := ""
	if i := strings.LastIndexByte(domain, '.'); i > 0 {
		tld = domain[i:]
	}
	return local[:1] + "***@" + domain[:1] + "***" + tld
}

// DeviceDay returns the local calendar day of now: its start and the next midnight (retry_after of
// REGISTRATION_LIMIT_REACHED, F135-AC-22).
func DeviceDay(now time.Time, loc *time.Location) (time.Time, time.Time) {
	n := now.In(loc)
	start := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, loc)
	return start, start.AddDate(0, 0, 1)
}
