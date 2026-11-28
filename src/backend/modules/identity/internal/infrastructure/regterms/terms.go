// Package regterms serves the parent terms of the self-registration screen (F135-AC-10, AC-15): plain-text files
// text/<version>.<locale>.txt embedded in the binary and reviewed like code. A version is immutable — a new text is a
// new file with a new version; the newest version present in every locale is the one in force.
package regterms

import (
	"embed"
	"fmt"
	"path"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/identity/internal/application/port"
)

//go:embed text/*.txt
var files embed.FS

// Locales of the terms; vi is the default.
var Locales = []string{"vi", "en"}

// MaxText is the maxLength of RegistrationTerms.text.
const MaxText = 8000

// Terms implements port.RegistrationTermsSource.
type Terms struct {
	current string
	texts   map[string]string // locale → text of the current version
}

var _ port.RegistrationTermsSource = Terms{}

// Load reads the embedded versions and picks the current one (newest version with a text in every locale).
func Load() (Terms, error) {
	entries, err := files.ReadDir("text")
	if err != nil {
		return Terms{}, err
	}
	byVersion := map[string]map[string]string{}
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".txt")
		dot := strings.LastIndexByte(name, '.')
		if dot <= 0 {
			return Terms{}, fmt.Errorf("regterms: %s is not <version>.<locale>.txt", e.Name())
		}
		ver, loc := name[:dot], name[dot+1:]
		b, err := files.ReadFile(path.Join("text", e.Name()))
		if err != nil {
			return Terms{}, err
		}
		if !utf8.Valid(b) || len(ver) > 32 || utf8.RuneCount(b) > MaxText {
			return Terms{}, fmt.Errorf("regterms: %s: UTF-8, version ≤ 32 and text ≤ %d characters", e.Name(), MaxText)
		}
		if byVersion[ver] == nil {
			byVersion[ver] = map[string]string{}
		}
		byVersion[ver][loc] = strings.TrimSpace(string(b))
	}
	versions := make([]string, 0, len(byVersion))
	for v, m := range byVersion {
		complete := true
		for _, l := range Locales {
			complete = complete && m[l] != ""
		}
		if complete {
			versions = append(versions, v)
		}
	}
	if len(versions) == 0 {
		return Terms{}, fmt.Errorf("regterms: no version has a text in every locale %v", Locales)
	}
	sort.Strings(versions)
	cur := versions[len(versions)-1]
	return Terms{current: cur, texts: byVersion[cur]}, nil
}

// Current implements port.RegistrationTermsSource.
func (t Terms) Current(locale string) port.RegistrationTerms {
	l := strings.ToLower(locale)
	if i := strings.IndexAny(l, "-_"); i > 0 {
		l = l[:i]
	}
	if _, ok := t.texts[l]; !ok {
		l = "vi"
	}
	return port.RegistrationTerms{Version: t.current, Locale: l, Text: t.texts[l]}
}
