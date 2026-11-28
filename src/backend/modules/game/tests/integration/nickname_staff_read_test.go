//go:build integration

package integration

import (
	"context"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/authz/authztest"
	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/problem"
)

// nicknamesOf calls listTenantStudentNicknames (X-Tenant-Id tenant) for ids.
func (e *env) nicknamesOf(t *testing.T, token, tenant string, ids ...string) resp {
	t.Helper()
	q := url.Values{}
	for _, id := range ids {
		q.Add("student_id", id)
	}
	path := "/tenant/students/game-nicknames"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	return e.do(t, http.MethodGet, path, token, map[string]string{"X-Tenant-Id": tenant}, nil)
}

// nicknameRows returns data of a listTenantStudentNicknames response as student_id → nickname (nil for null), failing on
// any field other than student_id and nickname (R16: no name, username or school) or on rows out of student_id order.
func nicknameRows(t *testing.T, r resp) map[string]any {
	t.Helper()
	if r.status != http.StatusOK {
		t.Fatalf("nicknames: %d %s", r.status, r.raw)
	}
	data, ok := r.body["data"].([]any)
	if !ok {
		t.Fatalf("nicknames: no data array: %s", r.raw)
	}
	out := map[string]any{}
	var order []string
	for _, row := range data {
		m, _ := row.(map[string]any)
		if len(m) != 2 {
			t.Fatalf("nickname row carries other fields: %v", m)
		}
		id, _ := m["student_id"].(string)
		nick, present := m["nickname"]
		if id == "" || !present {
			t.Fatalf("nickname row: %v", m)
		}
		out[id] = nick
		order = append(order, id)
	}
	if !sort.StringsAreSorted(order) {
		t.Fatalf("rows not ordered by student_id: %v", order)
	}
	return out
}

// F136-1 / F136-AC-22 (TC-GAM-014, TC-TEN-001): listTenantStudentNicknames — the current nickname for the "Đặt lại
// nickname" dialog of the portal. Same permission as resetStudentNickname (lms.student.nickname_reset): school_admin sees
// the students of its school only, tenant_admin the whole tenant; ids of another school, another tenant, a deleted
// student or an unknown id are left out (indistinguishable); a student without a profile and a reset nickname are null;
// a student, a role without the permission and the safety_moderator are 403; 0 or more than 100 ids are 422.
func TestListTenantStudentNicknamesAuthz(t *testing.T) {
	authztest.Cover(t, "listTenantStudentNicknames", authztest.CrossTenant, authztest.RoleDenied)
	ctx := context.Background()
	e := setup(ctx, t, envOpts{})
	an := e.newStudent(ctx, t, e.tenantA, e.schoolA, "active")
	fresh := e.newStudent(ctx, t, e.tenantA, e.schoolA, "active") // no game profile yet
	gone := e.newStudent(ctx, t, e.tenantA, e.schoolA, "active")
	other := e.newStudent(ctx, t, e.tenantA, e.schoolA2, "active")
	dung := e.newStudent(ctx, t, e.tenantB, e.schoolB, "active")
	e.ready(t, an, "Cú Mèo Chăm Chỉ 27")
	e.ready(t, gone, "Rồng Xanh Bay Cao")
	e.ready(t, other, "Sóc Nâu Ham Học 42")
	e.ready(t, dung, "Cú Mèo Chăm Chỉ 27")
	if _, err := e.migrator.ExecContext(ctx, `UPDATE ref.students SET deleted_at = now() WHERE student_id = $1`, gone.id); err != nil {
		t.Fatal(err)
	}
	tok := func(sub string) string { return e.portalToken(sub) }
	adA := tok(e.staff(e.tenantA, "school_admin", authztest.AtSchool(e.schoolA)))
	adB := tok(e.staff(e.tenantB, "school_admin", authztest.AtSchool(e.schoolB)))
	all := []string{an.id.String(), fresh.id.String(), gone.id.String(), other.id.String(), dung.id.String(), uuid.NewString()}

	rows := nicknameRows(t, e.nicknamesOf(t, adA, e.tenantA.String(), all...))
	if len(rows) != 2 || rows[an.id.String()] != "Cú Mèo Chăm Chỉ 27" || rows[fresh.id.String()] != nil {
		t.Fatalf("school admin A: %v", rows)
	}
	if _, ok := rows[fresh.id.String()]; !ok {
		t.Fatalf("student without a profile left out: %v", rows)
	}
	// tenant B → students of tenant A are left out; its own student is visible.
	if rows := nicknameRows(t, e.nicknamesOf(t, adB, e.tenantB.String(), all...)); len(rows) != 1 || rows[dung.id.String()] != "Cú Mèo Chăm Chỉ 27" {
		t.Fatalf("school admin B: %v", rows)
	}
	// tenant admin of A: every school of the tenant, never tenant B.
	ta := tok(e.staff(e.tenantA, "tenant_admin"))
	if rows := nicknameRows(t, e.nicknamesOf(t, ta, e.tenantA.String(), all...)); len(rows) != 3 || rows[other.id.String()] != "Sóc Nâu Ham Học 42" {
		t.Fatalf("tenant admin A: %v", rows)
	}
	// After a reset the dialog sees null (the reset is the same permission).
	if r := e.do(t, http.MethodPost, "/tenant/students/"+an.id.String()+"/game-profile/nickname:reset", adA,
		map[string]string{"X-Tenant-Id": e.tenantA.String(), "Idempotency-Key": newKey()}, map[string]any{"reason": "Tên không phù hợp"}); r.status != http.StatusOK {
		t.Fatalf("reset: %d %s", r.status, r.raw)
	}
	if rows := nicknameRows(t, e.nicknamesOf(t, adA, e.tenantA.String(), an.id.String())); len(rows) != 1 || rows[an.id.String()] != nil {
		t.Fatalf("after reset: %v", rows)
	}
	// 403: a student (even for itself), a role without lms.student.nickname_reset, the safety_moderator (platform role).
	if r := e.nicknamesOf(t, e.gtoken(an), e.tenantA.String(), an.id.String()); r.status != http.StatusForbidden {
		t.Fatalf("student: %d %s", r.status, r.raw)
	}
	if r := e.nicknamesOf(t, tok(e.staff(e.tenantA, "tenant_content_editor")), e.tenantA.String(), an.id.String()); r.status != http.StatusForbidden ||
		r.code() != string(problem.PermissionDenied) {
		t.Fatalf("role without permission: %d %s", r.status, r.raw)
	}
	if r := e.nicknamesOf(t, tok(e.platformStaff("safety_moderator")), e.tenantA.String(), an.id.String()); r.status != http.StatusForbidden {
		t.Fatalf("safety_moderator on the tenant route: %d %s", r.status, r.raw)
	}
	// 422: no id, more than 100 ids, an id that is not a uuid.
	if r := e.nicknamesOf(t, adA, e.tenantA.String()); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("no id: %d %s", r.status, r.raw)
	}
	many := make([]string, 101)
	for i := range many {
		many[i] = uuid.NewString()
	}
	if r := e.nicknamesOf(t, adA, e.tenantA.String(), many...); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("101 ids: %d %s", r.status, r.raw)
	}
	if r := e.nicknamesOf(t, adA, e.tenantA.String(), "not-a-uuid"); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("bad id: %d %s", r.status, r.raw)
	}
	if r := e.nicknamesOf(t, adA, e.tenantA.String(), strings.Repeat(an.id.String()+",", 2)); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("comma list is not the contract form: %d %s", r.status, r.raw)
	}
}
