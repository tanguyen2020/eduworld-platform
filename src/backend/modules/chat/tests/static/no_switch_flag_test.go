package static

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// moderationFlag matches every identifier that could act as an off-switch of a moderation step: an EW_* env name
// that carries a moderation word (MODERATION, FILTER, PIPELINE, SENSITIVE, PROFANITY, PII) anywhere, or a
// disable/skip/bypass/no prefix in front of one of those words.
var moderationFlag = regexp.MustCompile(`(?i)(EW_[A-Z0-9_]*(MODERATION|FILTER|PIPELINE|SENSITIVE|PROFANITY|PII)[A-Z0-9_]*|` +
	`(disable|skip|bypass|no)_?(moderation|filter|pipeline|pii|sensitive_terms))`)

// notModerationSwitches is the closed list of exact env names that match moderationFlag only because they carry
// "PII" but are no moderation switch. Each entry is an encryption key, not a toggle: adding one needs review.
//   - EW_IDENTITY_PII_KEY(_FILE): AES-256-GCM key of module identity for the birth date and parent email of
//     self-registered players (F135, ACCOUNT_PROVISIONING); a missing key turns self-registration off, never a
//     chat moderation step.
var notModerationSwitches = map[string]bool{
	"EW_IDENTITY_PII_KEY":      true,
	"EW_IDENTITY_PII_KEY_FILE": true,
}

// moderationSwitches returns every moderation off-switch candidate in b. The allow list compares the whole matched
// identifier case-sensitively, so a longer name (EW_IDENTITY_PII_KEY_DISABLED) or a chat name still counts, and an
// allowed name earlier in a file never hides a later switch.
func moderationSwitches(b []byte) []string {
	var out []string
	for _, m := range moderationFlag.FindAll(b, -1) {
		if !notModerationSwitches[string(m)] {
			out = append(out, string(m))
		}
	}
	return out
}

// The matcher still catches a real off-switch and lets only the exact identity key names through.
func TestModerationSwitchMatcher(t *testing.T) {
	caught := []string{
		`EW_CHAT_PII_FILTER_ENABLED: "false"`,
		`os.Getenv("EW_CHAT_PII_STEP_ENABLED")`,
		`EW_PII_CHECK: off`,
		`EW_MODERATION_ENABLED=false`,
		`EW_CHAT_SENSITIVE_TERMS_OFF=1`,
		`EW_IDENTITY_PII_KEY_DISABLED: "true"`,
		`ew_identity_pii_key: x`,
		`skip_moderation := true`,
		`bypassPII`,
		"EW_IDENTITY_PII_KEY: k\nEW_CHAT_PII_FILTER_ENABLED: \"false\"",
	}
	for _, c := range caught {
		if len(moderationSwitches([]byte(c))) == 0 {
			t.Errorf("off-switch not caught: %q", c)
		}
	}
	allowed := []string{
		`EW_IDENTITY_PII_KEY: ${EW_IDENTITY_PII_KEY:-1:text:change-me}`,
		`EW_IDENTITY_PII_KEY_FILE: /run/secrets/identity_pii_key`,
		`env["EW_IDENTITY_PII_KEY"] = key`,
	}
	for _, a := range allowed {
		if got := moderationSwitches([]byte(a)); len(got) != 0 {
			t.Errorf("identity key flagged as moderation switch: %q → %q", a, got)
		}
	}
}

// T029 / F116-AC-26: no off-switch of moderation in code, environment or deployment configuration — the switches are
// read only from the effective configuration in eduworld_chat.
func TestNoModerationOffSwitch(t *testing.T) {
	root := moduleDir(t)
	repo := filepath.Join(root, "..", "..", "..", "..")
	scan := func(dir string, exts ...string) {
		walk(t, dir, func(p string, b []byte) {
			ok := false
			for _, e := range exts {
				ok = ok || strings.HasSuffix(p, e)
			}
			if !ok || strings.HasSuffix(p, "no_switch_flag_test.go") || strings.Contains(p, "node_modules") {
				return
			}
			for _, m := range moderationSwitches(b) {
				t.Errorf("%s: moderation flag %q (R15: only the switches of System Admin turn a step off)", p, m)
			}
		})
	}
	scan(filepath.Join(root, "internal"), ".go")
	scan(filepath.Join(root, "module.go"), ".go")
	scan(filepath.Join(repo, "deploy"), ".yml", ".yaml", ".env.example", ".json")
	scan(filepath.Join(repo, "src", "backend", "cmd"), ".go")
	// The env config of module chat exposes no moderation key.
	cfg, err := os.ReadFile(filepath.Join(root, "internal", "infrastructure", "config", "chat.go"))
	if err != nil {
		t.Fatal(err)
	}
	if regexp.MustCompile(`(?i)moderation|EW_[A-Z_]*SWITCH|filter`).Match(cfg) {
		t.Fatal("chat config reads a moderation setting from the environment")
	}
}
