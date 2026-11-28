package regterms

import (
	"strings"
	"testing"
)

// F135-AC-15: the terms in force exist in vi and en, are plain text, state the data collected, that no real name is
// collected and that parents can ask support to lock the account.
func TestTermsInForce(t *testing.T) {
	terms, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	vi := terms.Current("vi-VN")
	en := terms.Current("en-US")
	if vi.Version != "2026-11-28" || vi.Version != en.Version || vi.Locale != "vi" || en.Locale != "en" {
		t.Fatalf("versions %+v %+v", vi, en)
	}
	if d := terms.Current("fr"); d.Locale != "vi" {
		t.Fatalf("default locale = %s", d.Locale)
	}
	for _, want := range []string{"ngày sinh", "KHÔNG thu họ tên thật", "khóa tài khoản", "tùy chọn"} {
		if !strings.Contains(vi.Text, want) {
			t.Errorf("vi terms miss %q", want)
		}
	}
	for _, want := range []string{"date of birth", "does NOT collect", "locked", "optional"} {
		if !strings.Contains(en.Text, want) {
			t.Errorf("en terms miss %q", want)
		}
	}
	for _, s := range []string{vi.Text, en.Text} {
		if strings.ContainsAny(s, "<>*#`") {
			t.Errorf("terms are not plain text: %.40q", s)
		}
	}
}
