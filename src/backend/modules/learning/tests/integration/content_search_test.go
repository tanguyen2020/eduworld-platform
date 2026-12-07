//go:build integration

package integration

import (
	"context"
	"database/sql"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// F024-AC-17, AC-18, AC-19 (TC-CMS-TEN-01, TC-TEN-024): "nhan vat" finds "nhân vật" in the five lists, combined with
// filters, inside the tenant scope only, without deleted rows; System Admin reads tenant_ids; q over 200 is 422.
func TestContentSearch(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	qc := c.qbSetup(ctx, t)
	c.assign(ctx, t, qc.cur, c.tenantB)
	stem := map[string]any{"stem": rich("Nhân vật Mèo có 7 con cá")}
	_, qv := c.question(t, qlcmA, qc, stem)
	c.question(t, qlcmA, qc, nil)
	c.question(t, qlcmB, qc, stem)
	set := setBody(qc, staticDef(qv))
	set["title"] = map[string]any{"vi": "Bộ câu Nhân Vật"}
	must(t, c.do(t, http.MethodPost, setsPath, qlcmA, idem(), set), http.StatusCreated, "set")
	l := must(t, c.do(t, http.MethodPost, lessonsPath, qlcmA, idem(), lessonBody(qc, map[string]any{"kind": "rich_text", "content": rich("Bài về loài mèo")})),
		http.StatusCreated, "lesson")
	gone := must(t, c.do(t, http.MethodPost, lessonsPath, qlcmA, idem(), lessonBody(qc, map[string]any{"kind": "rich_text", "content": rich("nhân vật đã xóa")})),
		http.StatusCreated, "lesson to delete")
	must(t, c.do(t, http.MethodDelete, lessonsPath+"/"+gone.str("content_id"), qlcmA, ifm(gone.header.Get("ETag")), nil), http.StatusNoContent, "delete")
	mb := lessonBody(qc, map[string]any{"kind": "rich_text", "content": rich("Học liệu nhân vật")})
	delete(mb, "completion_rule")
	mb["material_kind"] = "rich_text"
	must(t, c.do(t, http.MethodPost, materialsPath, qlcmA, idem(), mb), http.StatusCreated, "material")
	bp := blueprintBody(qc, 1, []any{map[string]any{"objective_ids": []string{qc.lo}, "count": 1, "points_each": 1}}, nil)
	bp["title"] = map[string]any{"vi": "Đề kiểm tra nhân vật"}
	must(t, c.do(t, http.MethodPost, blueprintsPath, qlcmA, idem(), bp), http.StatusCreated, "blueprint")
	q := "?q=" + url.QueryEscape("nhan vat")
	n := func(r resp) int { return len(r.items("data")) }
	for path, want := range map[string]int{"/cms/learning/questions": 1, setsPath: 1, lessonsPath: 1, materialsPath: 1, blueprintsPath: 1} {
		r := must(t, c.do(t, http.MethodGet, path+q, qlcmA, nil, nil), http.StatusOK, "search "+path)
		if n(r) != want {
			t.Errorf("%s: %d hits, want %d: %s", path, n(r), want, r.raw)
		}
	}
	lessons := must(t, c.do(t, http.MethodGet, lessonsPath+"?q=meo&grade_level=3&topic_id="+qc.topic+"&objective_id="+qc.lo, qlcmA, nil, nil),
		http.StatusOK, "lesson filters")
	if n(lessons) != 1 || lessons.items("data")[0]["content_id"] != l.str("content_id") {
		t.Fatalf("lesson filters %s", lessons.raw)
	}
	if r := must(t, c.do(t, http.MethodGet, lessonsPath+"?q=meo&grade_level=4", qlcmA, nil, nil), http.StatusOK, "grade 4"); n(r) != 0 {
		t.Fatalf("grade filter %s", r.raw)
	}
	// AC-18: tenant B sees only its own question; System Admin with tenant_ids sees both.
	if r := must(t, c.do(t, http.MethodGet, "/cms/learning/questions"+q, qlcmB, nil, nil), http.StatusOK, "B"); n(r) != 1 {
		t.Fatalf("tenant B %s", r.raw)
	}
	if r := must(t, c.do(t, http.MethodGet, setsPath+q, qlcmB, nil, nil), http.StatusOK, "B sets"); n(r) != 0 {
		t.Fatalf("tenant B sets %s", r.raw)
	}
	sa := must(t, c.do(t, http.MethodGet, "/cms/learning/questions"+q+"&tenant_ids="+c.tenantA.String()+","+c.tenantB.String(), saAdmin, nil, nil),
		http.StatusOK, "SA")
	if n(sa) != 2 {
		t.Fatalf("System Admin %s", sa.raw)
	}
	// AC-19.
	long := "?q=" + strings.Repeat("a", 201)
	for _, path := range []string{"/cms/learning/questions", setsPath, lessonsPath, materialsPath, blueprintsPath} {
		must(t, c.do(t, http.MethodGet, path+long, qlcmA, nil, nil), http.StatusUnprocessableEntity, "long q "+path)
	}
}

// ADR-0113 (F024 T042): the full-text candidates of content.search_version_ids never cross tenants. Tenants A and B hold
// the same words in the five lists: under the RLS of each tenant every list returns that tenant's row only (never a
// deleted one); learning_app calling the function directly gets only live ids of its session tenant, none without a
// session tenant (fail-closed), an error for any other table, and no other role may execute it.
func TestContentSearchRLSCandidates(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	qc := c.qbSetup(ctx, t)
	c.assign(ctx, t, qc.cur, c.tenantB)
	created := map[string]map[string]bool{qlcmA: {}, qlcmB: {}} // subject → content ids
	add := func(sub string, r resp) { created[sub][r.str("content_id")] = true }
	for _, sub := range []string{qlcmA, qlcmB} {
		qid, qv := c.question(t, sub, qc, map[string]any{"stem": rich("Kỳ lân xanh có 7 con cá")})
		created[sub][qid] = true
		set := setBody(qc, staticDef(qv))
		set["title"] = map[string]any{"vi": "Bộ câu kỳ lân"}
		add(sub, must(t, c.do(t, http.MethodPost, setsPath, sub, idem(), set), http.StatusCreated, "set"))
		add(sub, must(t, c.do(t, http.MethodPost, lessonsPath, sub, idem(), lessonBody(qc, map[string]any{"kind": "rich_text", "content": rich("Bài về kỳ lân")})),
			http.StatusCreated, "lesson"))
		gone := must(t, c.do(t, http.MethodPost, lessonsPath, sub, idem(), lessonBody(qc, map[string]any{"kind": "rich_text", "content": rich("kỳ lân đã xóa")})),
			http.StatusCreated, "lesson to delete")
		must(t, c.do(t, http.MethodDelete, lessonsPath+"/"+gone.str("content_id"), sub, ifm(gone.header.Get("ETag")), nil), http.StatusNoContent, "delete")
		mb := lessonBody(qc, map[string]any{"kind": "rich_text", "content": rich("Học liệu kỳ lân")})
		delete(mb, "completion_rule")
		mb["material_kind"] = "rich_text"
		add(sub, must(t, c.do(t, http.MethodPost, materialsPath, sub, idem(), mb), http.StatusCreated, "material"))
		bp := blueprintBody(qc, 1, []any{map[string]any{"objective_ids": []string{qc.lo}, "count": 1, "points_each": 1}}, nil)
		bp["title"] = map[string]any{"vi": "Đề kiểm tra kỳ lân"}
		add(sub, must(t, c.do(t, http.MethodPost, blueprintsPath, sub, idem(), bp), http.StatusCreated, "blueprint"))
	}
	q := "?q=" + url.QueryEscape("ky lan")
	for _, sub := range []string{qlcmA, qlcmB} {
		for _, path := range []string{"/cms/learning/questions", setsPath, lessonsPath, materialsPath, blueprintsPath} {
			r := must(t, c.do(t, http.MethodGet, path+q, sub, nil, nil), http.StatusOK, "search "+path)
			items := r.items("data")
			if len(items) != 1 {
				t.Errorf("%s %s: %d hits, want 1: %s", sub, path, len(items), r.raw)
			}
			for _, it := range items {
				if id, _ := it["content_id"].(string); !created[sub][id] {
					t.Errorf("%s %s: content %s is not of this tenant", sub, path, id)
				}
			}
		}
	}
	// The function itself, as learning_app (the only role allowed to execute it).
	candidates := func(tenant, table string) ([]string, error) {
		tx, err := c.app.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback() }()
		if tenant != "" {
			if _, err := tx.ExecContext(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenant); err != nil {
				t.Fatal(err)
			}
		}
		rows, err := tx.QueryContext(ctx, `SELECT id::text FROM content.search_version_ids($1, websearch_to_tsquery('simple', content.f_unaccent(lower('ky lan')))) id`, table)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rows.Close() }()
		var out []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			out = append(out, id)
		}
		return out, rows.Err()
	}
	tables := map[string]string{"question_versions": "question_version_id", "question_set_versions": "question_set_version_id",
		"lesson_versions": "lesson_version_id", "learning_material_versions": "learning_material_version_id",
		"assessment_blueprint_versions": "assessment_blueprint_version_id"}
	for table, idCol := range tables {
		for _, tenant := range []string{c.tenantA.String(), c.tenantB.String()} {
			ids, err := candidates(tenant, table)
			if err != nil {
				t.Fatalf("%s: %v", table, err)
			}
			// Deleting a lesson soft-deletes the item, its version row stays live: a candidate that the outer query
			// drops (newest version of a live item), as the one-hit lists above show.
			want := 1
			if table == "lesson_versions" {
				want = 2
			}
			if len(ids) != want {
				t.Errorf("%s tenant %s: %d candidates, want %d (the live version rows of the tenant)", table, tenant, len(ids), want)
			}
			// tenancyguard:ok TEST check under learning_platform: the owner tenant and liveness of each candidate
			foreign := count(ctx, t, c.platform, `SELECT count(*) FROM content.`+table+` WHERE `+idCol+` = ANY($1::uuid[])
				AND (tenant_id IS DISTINCT FROM $2::uuid OR deleted_at IS NOT NULL)`, "{"+strings.Join(ids, ",")+"}", tenant)
			if foreign != 0 {
				t.Errorf("%s tenant %s: %d candidates of another tenant or deleted", table, tenant, foreign)
			}
		}
		if ids, err := candidates("", table); err != nil || len(ids) != 0 {
			t.Errorf("%s without a session tenant: %v %v, want no candidate", table, ids, err)
		}
	}
	for _, bad := range []string{"questions", "question_versions; SELECT 1", "attempts"} {
		if _, err := candidates(c.tenantA.String(), bad); err == nil {
			t.Errorf("table %q accepted", bad)
		}
	}
	for role, want := range map[string]bool{"learning_app": true, "learning_platform": false, "learning_readonly": false, "learning_dashboard": false} {
		var got bool
		if err := c.platform.QueryRowContext(ctx, `SELECT has_function_privilege($1, 'content.search_version_ids(text, tsquery)', 'EXECUTE')`, role).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("EXECUTE of %s: %v, want %v", role, got, want)
		}
	}
}
