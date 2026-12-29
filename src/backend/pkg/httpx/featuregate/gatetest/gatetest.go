// Package gatetest generates the feature gate test cases from the merged OpenAPI spec (F012 T051, F012-AC-40): one per
// operation and portal action, shared by the unit test (fake Source) and by the integration test of module identity (real
// Source). Test helper, never imported by a binary.
package gatetest

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/featuregate"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/tenancy"
)

// Case is a request of an operation of the spec; Action is the portal action it needs ("" for x-portal-shell).
type Case struct {
	OpID, Method, URL, Action string
}

var pathParamRe = regexp.MustCompile(`\{([^}]+)\}`)

// Register registers on srv every operation of the spec that has x-portal-action or x-portal-shell, served by h, and
// returns the cases of the first (one per value of a mapped parameter) and of the second, sorted. The registration also
// proves that every x-portal-action is in the catalog of the gate.
func Register(t testing.TB, srv *httpx.Server, doc *openapi3.T, h http.Handler) (actions, shell []Case) {
	t.Helper()
	for path, item := range doc.Paths.Map() {
		for method, o := range item.Operations() {
			xa, has := o.Extensions[featuregate.ExtAction]
			isShell, _ := o.Extensions[featuregate.ExtShell].(bool)
			if !has && !isShell {
				continue
			}
			op := httpx.Operation{ID: o.OperationID, Method: method, Pattern: path, Tenant: httpx.TenantOptional}
			if ext, ok := o.Extensions[httpx.ExtCrossTenantReason].(string); ok { // F012 T058 (ADR-0108): chat only
				op.Module, op.CrossTenantReason = "chat", tenancy.BypassReason(ext)
			}
			if err := srv.Handle(op, h); err != nil {
				t.Fatalf("register %s: %v", o.OperationID, err)
			}
			fill := func(param, value string) string {
				return httpx.BasePath + pathParamRe.ReplaceAllStringFunc(path, func(m string) string {
					if m[1:len(m)-1] == param {
						return value
					}
					return uuid.NewString()
				})
			}
			switch v := xa.(type) {
			case nil:
				shell = append(shell, Case{OpID: o.OperationID, Method: method, URL: fill("", "")})
			case string:
				actions = append(actions, Case{o.OperationID, method, fill("", ""), v})
			case map[string]any:
				param, _ := v["param"].(string)
				m, _ := v["map"].(map[string]any)
				for val, a := range m {
					s, _ := a.(string)
					u := fill(param, val)
					if !strings.Contains(path, "{"+param+"}") {
						u += "?" + param + "=" + val
					}
					actions = append(actions, Case{o.OperationID + "[" + param + "=" + val + "]", method, u, s})
				}
			default:
				t.Fatalf("%s: x-portal-action has type %T", o.OperationID, xa)
			}
		}
	}
	if len(actions) == 0 || len(shell) == 0 {
		t.Fatalf("merged spec: %d portal actions, %d shell operations", len(actions), len(shell))
	}
	byID := func(a, b Case) int { return strings.Compare(a.OpID, b.OpID) }
	slices.SortFunc(actions, byID)
	slices.SortFunc(shell, byID)
	return actions, shell
}
