package selfreg

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var ict = time.FixedZone("ICT", 7*3600)

func at(y int, m time.Month, d, h int) time.Time { return time.Date(y, m, d, h, 0, 0, 0, ict) }

// F135-AC-07: the school year starts on 5 September (ICT).
func TestSchoolYear(t *testing.T) {
	cases := []struct {
		now  time.Time
		want int
	}{
		{at(2026, time.September, 4, 23), 2025},
		{at(2026, time.September, 5, 0), 2026},
		{at(2027, time.January, 10, 9), 2026},
		{at(2026, time.November, 28, 9), 2026},
	}
	for _, c := range cases {
		if got := SchoolYear(c.now, ict); got != c.want {
			t.Errorf("SchoolYear(%v) = %d, want %d", c.now, got, c.want)
		}
	}
}

// F135-AC-07: age by school year Y − birth year within [grade+4, grade+7] and 5..16; future / impossible dates refused.
func TestCheckBirthDate(t *testing.T) {
	now := at(2026, time.November, 28, 10) // school year 2026
	m := DefaultAgeMargin()
	ok := []struct {
		dob   string
		grade int
	}{
		{"2017-03-01", 4}, // 9 = 4+5
		{"2018-12-31", 4}, // 8 = 4+4 (one year younger)
		{"2015-01-01", 4}, // 11 = 4+7 (two years older)
		{"2021-06-01", 1}, // 5 (minimum age)
		{"2010-06-01", 9}, // 16 (maximum age, 9+7)
		{"2020-02-29", 1}, // leap day exists
	}
	for _, c := range ok {
		if _, err := CheckBirthDate(c.dob, c.grade, now, ict, m); err != nil {
			t.Errorf("CheckBirthDate(%s, %d) = %v, want ok", c.dob, c.grade, err)
		}
	}
	bad := []struct {
		dob   string
		grade int
		want  error
	}{
		{"2019-01-01", 4, ErrAgeGrade},   // 7 < 8
		{"2014-12-31", 4, ErrAgeGrade},   // 12 > 11
		{"2014-01-01", 1, ErrAgeGrade},   // a 12-year-old in grade 1 (quickstart #3)
		{"2022-01-01", 1, ErrAgeGrade},   // 4 < 5 minimum
		{"2009-01-01", 9, ErrAgeGrade},   // 17 > 16 maximum
		{"2027-01-01", 1, ErrDateFuture}, // future
		{"2026-11-29", 1, ErrDateFuture}, // tomorrow
		{"2019-02-29", 2, ErrDateInvalid},
		{"2019-13-01", 2, ErrDateInvalid},
		{"19-01-01", 2, ErrDateInvalid},
		{"", 2, ErrDateInvalid},
		{"2017-03-01T00:00:00Z", 4, ErrDateInvalid},
	}
	for _, c := range bad {
		if _, err := CheckBirthDate(c.dob, c.grade, now, ict, m); !errors.Is(err, c.want) {
			t.Errorf("CheckBirthDate(%s, %d) = %v, want %v", c.dob, c.grade, err, c.want)
		}
	}
}

// F135-AC-07, AC-08: username normalized (trim, NFC, lower), ^[a-z0-9._-]{3,32}$, no reserved prefix.
func TestCheckUsername(t *testing.T) {
	prefixes := []string{"hs.", "ad.", "qlcm.", "admin", "eduworld", "system", "support"}
	got, err := CheckUsername("  Lan.Choi ", prefixes)
	if err != nil || got != "lan.choi" {
		t.Fatalf("CheckUsername = %q, %v", got, err)
	}
	for _, u := range []string{"ab", strings.Repeat("a", 33), "lan@choi", "lan choi", "lân", "hs.abc", "HS.abc", "admin2",
		"Eduworld.x", "system", "support_1", "ad.truong"} {
		if _, err := CheckUsername(u, prefixes); err == nil {
			t.Errorf("CheckUsername(%q) accepted", u)
		}
	}
	if _, err := CheckUsername("hs.abc", prefixes); !errors.Is(err, ErrUsernameReserved) {
		t.Errorf("reserved prefix error = %v", err)
	}
	if _, err := CheckUsername("hsabc", prefixes); err != nil {
		t.Errorf("hsabc refused: %v (prefix hs. needs the dot)", err)
	}
}

// F135-AC-17: 12 Crockford base32 characters, groups of four, normalization of what a parent typed.
func TestRecoveryCode(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		c, err := NewRecoveryCode()
		if err != nil {
			t.Fatal(err)
		}
		if len(c) != RecoveryCodeLen {
			t.Fatalf("len(%q) = %d", c, len(c))
		}
		for _, r := range c {
			if !strings.ContainsRune(crockford, r) {
				t.Fatalf("%q has %q outside the Crockford alphabet", c, r)
			}
		}
		if strings.ContainsAny(c, "ILOU") {
			t.Fatalf("%q has an ambiguous character", c)
		}
		seen[c] = true
	}
	if len(seen) < 199 {
		t.Fatalf("codes repeat: %d distinct of 200", len(seen))
	}
	if f := FormatRecoveryCode("ABCDEFGHJKMN"); f != "ABCD-EFGH-JKMN" {
		t.Fatalf("FormatRecoveryCode = %q", f)
	}
	n, ok := NormalizeRecoveryCode(" abcd-efgh jkmn ")
	if !ok || n != "ABCDEFGHJKMN" {
		t.Fatalf("NormalizeRecoveryCode = %q, %v", n, ok)
	}
	if n, ok := NormalizeRecoveryCode("ABCD-EFGH-JKMo"); !ok || n != "ABCDEFGHJKM0" { // O read as 0
		t.Fatalf("O → 0: %q %v", n, ok)
	}
	if n, ok := NormalizeRecoveryCode("iBCD-EFGH-JKMl"); !ok || n != "1BCDEFGHJKM1" { // I, L read as 1
		t.Fatalf("I/L → 1: %q %v", n, ok)
	}
	for _, s := range []string{"", "ABCD", "ABCD-EFGH-JKMN-P", "ABCD-EFGH-JKM!", "ABCD-EFGH-JKMU"} {
		if _, ok := NormalizeRecoveryCode(s); ok {
			t.Errorf("NormalizeRecoveryCode(%q) accepted", s)
		}
	}
}

// F135-AC-12, AC-32: parent email optional, normalized to lower case, ≤ 254, masked for the System Admin.
func TestParentEmail(t *testing.T) {
	e, err := NormalizeEmail("  Me.Cua.Lan@Gmail.COM ")
	if err != nil || e != "me.cua.lan@gmail.com" {
		t.Fatalf("NormalizeEmail = %q, %v", e, err)
	}
	for _, s := range []string{"no-at", "a@", "@b.c", "a b@c.d", "a@b", strings.Repeat("a", 250) + "@b.cd", "A <a@b.cd>"} {
		if _, err := NormalizeEmail(s); err == nil {
			t.Errorf("NormalizeEmail(%q) accepted", s)
		}
	}
	cases := map[string]string{
		"me.cua.lan@gmail.com": "m***@g***.com",
		"a@b.vn":               "a***@b***.vn",
		"x@mail.edu.vn":        "x***@m***.vn",
	}
	for in, want := range cases {
		if got := MaskEmail(in); got != want {
			t.Errorf("MaskEmail(%q) = %q, want %q", in, got, want)
		}
	}
}

// F135-AC-22: the device day is the ICT calendar day; retry_after is 00:00 ICT the next day.
func TestDeviceDay(t *testing.T) {
	now := at(2026, time.November, 28, 23)
	start, next := DeviceDay(now, ict)
	if !start.Equal(at(2026, time.November, 28, 0)) || !next.Equal(at(2026, time.November, 29, 0)) {
		t.Fatalf("DeviceDay = %v, %v", start, next)
	}
}

// F135-AC-07: consent must be accepted on the version in force.
func TestCheckConsent(t *testing.T) {
	if err := CheckConsent(true, "2026-11-28", "2026-11-28"); err != nil {
		t.Fatal(err)
	}
	if err := CheckConsent(false, "2026-11-28", "2026-11-28"); !errors.Is(err, ErrConsentMissing) {
		t.Fatalf("not accepted = %v", err)
	}
	if err := CheckConsent(true, "2026-01-01", "2026-11-28"); !errors.Is(err, ErrTermsVersion) {
		t.Fatalf("old version = %v", err)
	}
}
