package static

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz"
)

// T002 / F121-AC-06, AGENTS R27, ADR-0072: tenancy.Bypass(moderation_case) is used only by the moderation use cases of
// module chat (the Safety Team queue, case reads and the tenant check of a write); no other file lifts the tenant filter
// for that reason. The route declarations of presentation/http may only name it as the CrossTenantReason of a Safety Team
// operation (x-cross-tenant-reason, F012 T058) — a declaration, never a bypass.
func TestModerationBypassOnlyInModeration(t *testing.T) {
	root := moduleDir(t)
	for path, src := range goFiles(t, root) {
		rel, _ := filepath.Rel(root, path)
		if moderationReasonMisused(filepath.ToSlash(rel), src) {
			t.Errorf("%s uses tenancy.ReasonModerationCase outside the moderation use cases", rel)
		}
	}
}

// crossTenantDeclaration is the only form in which presentation/http may name the reason (F012 T058, ADR-0108).
const crossTenantDeclaration = "o.CrossTenantReason = tenancy.ReasonModerationCase"

// moderationReasonMisused reports a file naming tenancy.ReasonModerationCase outside the moderation use cases; a route
// file of presentation/http is accepted only when every mention is the CrossTenantReason declaration.
func moderationReasonMisused(rel, src string) bool {
	if !strings.Contains(src, "ReasonModerationCase") {
		return false
	}
	if slices.Contains([]string{"internal/application/query/safety.go", "internal/application/command/safety.go"}, rel) {
		return false
	}
	return !strings.HasPrefix(rel, "internal/presentation/http/") ||
		strings.Contains(strings.ReplaceAll(src, crossTenantDeclaration, ""), "ReasonModerationCase")
}

// The exception stays narrow: a real bypass in a route file is still flagged, even next to a declaration; the declaration
// outside presentation/http is flagged too.
func TestModerationReasonMisusedNegative(t *testing.T) {
	for _, c := range []struct {
		rel, src string
		want     bool
	}{
		{"internal/presentation/http/safety.go", "if x { " + crossTenantDeclaration + " }", false},
		{"internal/presentation/http/safety.go", "ctx, err := tenancy.Bypass(ctx, tenancy.ReasonModerationCase)", true},
		{"internal/presentation/http/safety.go", crossTenantDeclaration + "; ctx, _ = tenancy.Bypass(ctx, tenancy.ReasonModerationCase)", true},
		{"internal/presentation/http/catalog.go", "r := tenancy.ReasonModerationCase", true},
		{"internal/application/command/clubs.go", crossTenantDeclaration, true},
		{"internal/application/query/safety.go", "tenancy.Bypass(ctx, tenancy.ReasonModerationCase)", false},
		{"internal/infrastructure/persistence/x.go", "no reason here", false},
	} {
		if got := moderationReasonMisused(c.rel, c.src); got != c.want {
			t.Errorf("%s %q: misused = %v, want %v", c.rel, c.src, got, c.want)
		}
	}
}

// T038 / F121-AC-22: the alert ModerationP1Unclaimed fires when the oldest unassigned p1 case is older than
// p1_unclaimed_alert_minutes (15 minutes) — rule of deploy/observability/prometheus/rules/chat.yaml on the gauge the
// job moderation-sla-escalator publishes (promtool is not available locally: the rule text is checked here).
func TestModerationAlertRules(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(moduleDir(t), "..", "..", "..", "..", "deploy", "observability", "prometheus", "rules", "chat.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Groups []struct {
			Name  string `yaml:"name"`
			Rules []struct {
				Alert       string            `yaml:"alert"`
				Expr        string            `yaml:"expr"`
				Labels      map[string]string `yaml:"labels"`
				Annotations map[string]string `yaml:"annotations"`
			} `yaml:"rules"`
		} `yaml:"groups"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	found := map[string]string{}
	for _, g := range doc.Groups {
		for _, r := range g.Rules {
			found[r.Alert] = r.Expr
			if strings.HasPrefix(r.Alert, "Moderation") && r.Annotations["runbook_url"] == "" && r.Alert != "ModerationSchoolNotificationsOverdue" {
				t.Errorf("%s: runbook_url", r.Alert)
			}
		}
	}
	if e := found["ModerationP1Unclaimed"]; !strings.Contains(e, `eduworld_moderation_case_unclaimed_age_seconds{severity="p1"}`) || !strings.Contains(e, "> 900") {
		t.Errorf("ModerationP1Unclaimed: %q", e)
	}
	if found["ModerationSlaBreached"] == "" {
		t.Error("ModerationSlaBreached missing")
	}
}

// F121-AC-09 (AC-MOD-006, AGENTS R20): the role safety_moderator holds only the moderation permissions and the tenant
// term/category operations of the Safety Team — nothing of LMS, content, student profiles, login events or chat search,
// so every other module refuses it with 403 (each use case requires its own permission, R7).
func TestSafetyModeratorPermissions(t *testing.T) {
	allowed := func(p string) bool {
		return strings.HasPrefix(p, "moderation.") || slices.Contains([]string{"chat.sensitive_terms.read", "chat.tenant_terms.write",
			"chat.tenant_category.toggle"}, p)
	}
	for _, r := range authz.SystemRoles() {
		if r.Name != "safety_moderator" {
			continue
		}
		if r.ScopeKind != authz.RoleScopePlatform {
			t.Fatal("safety_moderator is a platform role")
		}
		for _, p := range r.Permissions {
			if !allowed(string(p)) {
				t.Errorf("safety_moderator holds %s outside moderation", p)
			}
			if p == authz.PermPlatformCrossTenantRead || p == authz.PermModerationCaseLead {
				t.Errorf("safety_moderator holds %s by default", p)
			}
		}
		return
	}
	t.Fatal("no role safety_moderator")
}

// F012 T060 (F121 lead operations, AGENTS R20): the shift lead role safety_lead is a platform role with the permissions of
// safety_moderator plus moderation.case.lead — still nothing outside moderation and no platform.cross_tenant.read.
func TestSafetyLeadPermissions(t *testing.T) {
	for _, r := range authz.SystemRoles() {
		if r.Name != "safety_lead" {
			continue
		}
		if r.ScopeKind != authz.RoleScopePlatform || !r.Has(authz.PermModerationCaseLead) || r.Has(authz.PermPlatformCrossTenantRead) {
			t.Fatalf("safety_lead = %s %v", r.ScopeKind, r.Permissions)
		}
		for _, p := range r.Permissions {
			if !strings.HasPrefix(string(p), "moderation.") && !slices.Contains([]authz.Permission{authz.PermChatSensitiveTermsRead,
				authz.PermChatTenantTermsWrite, authz.PermChatTenantCategoryToggle}, p) {
				t.Errorf("safety_lead holds %s outside moderation", p)
			}
		}
		return
	}
	t.Fatal("no role safety_lead")
}
