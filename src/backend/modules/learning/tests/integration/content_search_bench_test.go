//go:build integration && searchbench

package integration

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/httpx/httpxtest"
)

// F024 T038 (plan F024 "Performance Goals", OQ F024-11): CMS search p95 ≤ 500 ms with 100.000 versions per tenant.
// Out of the default runs (build tag searchbench, on top of integration); run alone through tc-lock:
//
//	go test -tags 'integration searchbench' -run TestContentSearchBench100k -v -timeout 60m ./modules/learning/tests/integration/
//
// SYNTHETIC DATA (R17, TEST only): 100.000 published question versions and 100.000 published lesson versions in
// tenant A (10.000 of each in tenant B, so the GIN index holds other tenants too), cloned in SQL from one question and
// one lesson created through the API, with a generated Vietnamese text: four phrases of a 60-phrase bank
// (≈ 6,5 % of the rows hold a given phrase), "nhân vật" in 1 % of the rows, "kỳ lân" in one row per tenant and a unique
// "bài <n>". The EXPLAIN ANALYZE of the question search is logged first (as learning_app under RLS, the path of the
// API), then each query runs 3 times to warm up and 20 timed calls through the HTTP handler (auth, TenantScope, ent
// query, JSON) with a fresh test token per query; the test fails when a p95 is over 500 ms or when the EXPLAIN shows
// the question versions are not fetched by the candidates of content.search_version_ids (ADR-0113). The tables are
// VACUUM ANALYZEd after the bulk insert (the state autovacuum leaves).

const (
	searchBenchVersions = 100_000
	searchBenchOther    = 10_000
	searchBenchWarm     = 3
	searchBenchRuns     = 20
	searchBenchP95      = 500 * time.Millisecond
)

// searchBenchPhrases is the synthetic phrase bank (60 phrases, no word of "nhân vật", "kỳ lân" or "không tồn tại").
var searchBenchPhrases = []string{
	"phép cộng", "phép trừ", "bảng cửu chương", "bảng chia", "con mèo", "quả táo", "hình vuông", "hình tròn", "chu vi", "diện tích",
	"phân số", "số thập phân", "đoạn văn", "câu chuyện", "dòng sông", "ngọn núi", "mùa xuân", "mùa thu", "cây xanh", "bạn nhỏ",
	"trường học", "con đường", "bông hoa", "chú chim", "đồng hồ", "tờ lịch", "ki lô gam", "mét vuông", "góc vuông", "tam giác",
	"số chẵn", "số lẻ", "làm tròn", "so sánh", "ước lượng", "biểu đồ", "dãy số", "quy luật", "tiếng Việt", "chính tả",
	"từ đồng nghĩa", "từ trái nghĩa", "dấu câu", "câu hỏi", "trả lời", "bài thơ", "khổ thơ", "ẩn dụ", "so sánh hơn", "lịch sử",
	"địa lí", "bản đồ", "khí hậu", "cây cối", "muông thú", "nước sạch", "năng lượng", "ánh sáng", "âm thanh", "sức khỏe",
}

// searchBenchText is the SQL text of row i (an integer column named i).
func searchBenchText() string {
	arr := make([]string, len(searchBenchPhrases))
	for k, p := range searchBenchPhrases {
		arr[k] = "'" + p + "'"
	}
	bank := "(ARRAY[" + strings.Join(arr, ",") + "])"
	n := len(searchBenchPhrases)
	pick := func(mul int) string { return fmt.Sprintf("%s[1 + (i * %d) %% %d]", bank, mul, n) }
	return "(" + pick(7) + " || ' ' || " + pick(13) + " || ' ' || " + pick(31) + " || ' ' || " + pick(53) +
		" || CASE WHEN i % 100 = 0 THEN ' nhân vật chính' ELSE '' END || CASE WHEN i = 4242 THEN ' kỳ lân' ELSE '' END || ' bài ' || i)"
}

// cloneDocs inserts n items and their version 1 (published) in the tenant of the template version, copying every
// non-generated column of the template rows except the ids, the version pointers and the overridden columns (TEST
// helper under learning_platform; R17 synthetic rows).
func (c *curEnv) cloneDocs(ctx context.Context, t *testing.T, itemTable, itemCol, verTable, verCol, templateVersion, tenant string, n int,
	tag string, verOverrides map[string]string) {
	t.Helper()
	cols := func(table string) []string {
		rows, err := c.platform.QueryContext(ctx, `SELECT column_name FROM information_schema.columns WHERE table_schema = 'content'
			AND table_name = $1 AND is_generated = 'NEVER' ORDER BY ordinal_position`, table)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		var out []string
		for rows.Next() {
			var s string
			_ = rows.Scan(&s)
			out = append(out, s)
		}
		return out
	}
	build := func(table string, over map[string]string) (string, string) {
		var names, exprs []string
		for _, col := range cols(table) {
			names = append(names, col)
			if e, ok := over[col]; ok {
				exprs = append(exprs, e)
			} else {
				exprs = append(exprs, "t."+col)
			}
		}
		return strings.Join(names, ", "), strings.Join(exprs, ", ")
	}
	itemID := fmt.Sprintf("md5('%s:i:' || i)::uuid", tag)
	names, exprs := build(itemTable, map[string]string{itemCol: itemID, "tenant_id": "$2::uuid", "current_version_id": "NULL", "latest_version_no": "1"})
	// tenancyguard:ok TEST helper under learning_platform (synthetic benchmark rows, R17)
	if _, err := c.platform.ExecContext(ctx, `INSERT INTO content.`+itemTable+` (`+names+`) SELECT `+exprs+` FROM content.`+itemTable+` t,
		generate_series(1, $3::int) i WHERE t.`+itemCol+` = (SELECT `+itemCol+` FROM content.`+verTable+` WHERE `+verCol+` = $1)`,
		templateVersion, tenant, n); err != nil {
		t.Fatalf("clone %s: %v", itemTable, err)
	}
	over := map[string]string{verCol: fmt.Sprintf("md5('%s:v:' || i)::uuid", tag), itemCol: itemID, "tenant_id": "$2::uuid", "version_no": "1",
		"status": "'published'"}
	for k, v := range verOverrides {
		over[k] = v
	}
	names, exprs = build(verTable, over)
	// tenancyguard:ok TEST helper under learning_platform (synthetic benchmark rows, R17)
	if _, err := c.platform.ExecContext(ctx, `INSERT INTO content.`+verTable+` (`+names+`) SELECT `+exprs+` FROM content.`+verTable+` t,
		generate_series(1, $3::int) i WHERE t.`+verCol+` = $1`, templateVersion, tenant, n); err != nil {
		t.Fatalf("clone %s: %v", verTable, err)
	}
}

func searchBenchCount(ctx context.Context, t *testing.T, db *sql.DB, q string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(ctx, q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestContentSearchBench100k(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t)
	qc := c.qbSetup(ctx, t)
	c.assign(ctx, t, qc.cur, c.tenantB)
	// Templates through the API: one published question and one published lesson per tenant.
	tplQ := map[string]string{}
	tplL := map[string]string{}
	for tenant, sub := range map[string]string{c.tenantA.String(): qlcmA, c.tenantB.String(): qlcmB} {
		tplQ[tenant] = c.published(ctx, t, sub, qc, map[string]any{"stem": rich("mẫu")})
		lb := lessonBody(qc, map[string]any{"kind": "rich_text", "content": rich("mẫu")})
		lb["title"] = map[string]any{"vi": "Bài mẫu"} // the fixture title holds "nhân vật"
		l := must(t, c.do(t, http.MethodPost, lessonsPath, sub, idem(), lb), http.StatusCreated, "lesson")
		tplL[tenant] = c.publishDoc(ctx, t, "lessons", "lesson_versions", "lesson_id", l.str("content_id"), 1)
	}
	text := searchBenchText()
	start := time.Now()
	for tenant, n := range map[string]int{c.tenantA.String(): searchBenchVersions, c.tenantB.String(): searchBenchOther} {
		tag := "bench-" + tenant
		c.cloneDocs(ctx, t, "questions", "question_id", "question_versions", "question_version_id", tplQ[tenant], tenant, n, tag+"-q",
			map[string]string{"stem": "jsonb_set(t.stem, '{blocks,0,text}', to_jsonb(" + text + "))"})
		c.cloneDocs(ctx, t, "lessons", "lesson_id", "lesson_versions", "lesson_version_id", tplL[tenant], tenant, n, tag+"-l",
			map[string]string{"title": "jsonb_build_object('vi', 'Bài học số ' || i)", "body": "jsonb_set(t.body, '{blocks,0,content,blocks,0,text}', to_jsonb(" + text + "))"})
	}
	// VACUUM ANALYZE as the table owner, the state autovacuum leaves after a bulk insert (visibility map, index
	// statistics): one statement each, VACUUM cannot run in a transaction block.
	for _, tbl := range []string{"questions", "question_versions", "lessons", "lesson_versions"} {
		if _, err := c.migrator.ExecContext(ctx, `VACUUM ANALYZE content.`+tbl); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("seeded %d + %d question versions and lesson versions in %s", searchBenchVersions, searchBenchOther, time.Since(start).Round(time.Second))
	// The generated text reached search_tsv: 1 % of the rows of tenant A hold "nhân vật", one "kỳ lân".
	for _, tbl := range []string{"question_versions", "lesson_versions"} {
		// tenancyguard:ok TEST helper under learning_platform (explicit tenant, live rows)
		got := searchBenchCount(ctx, t, c.platform, `SELECT count(*) FROM content.`+tbl+` WHERE tenant_id = $1 AND deleted_at IS NULL
			AND search_tsv @@ websearch_to_tsquery('simple', content.f_unaccent(lower('nhan vat')))`, c.tenantA)
		if got != searchBenchVersions/100 {
			t.Fatalf("%s: %d rows hold nhân vật, want %d (the text override missed the template shape)", tbl, got, searchBenchVersions/100)
		}
	}
	// EXPLAIN ANALYZE of the question search as the API issues it, before the timed calls.
	for _, q := range []string{"nhan vat", "phep cong", "ky lan"} {
		plan := searchBenchExplain(ctx, t, c.app, c.tenantA.String(), q)
		t.Logf("EXPLAIN %q (learning_app, RLS):\n%s", q, plan)
		// ADR-0113: under RLS the versions are fetched by the ids of content.search_version_ids (GIN), never by a scan
		// of the whole version table.
		if strings.Contains(plan, "Seq Scan on question_versions") || !strings.Contains(plan, "Index Cond: (question_version_id = ANY") {
			t.Errorf("EXPLAIN %q: the question versions are not fetched by the search candidates under RLS", q)
		}
	}
	type query struct{ name, path, q, extra string }
	queries := []query{
		{"questions, 1 % (nhan vat)", "/cms/learning/questions", "nhan vat", ""},
		{"questions, 1 row (ky lan)", "/cms/learning/questions", "ky lan", ""},
		{"questions, ≈ 6,5 % (phep cong)", "/cms/learning/questions", "phep cong", ""},
		{"questions, no hit", "/cms/learning/questions", "khong ton tai", ""},
		{"questions, 1 % + grade 3 + topic", "/cms/learning/questions", "nhan vat", "&grade_level=3&topic_id=" + qc.topic},
		{"questions, 1 % + limit 100", "/cms/learning/questions", "nhan vat", "&limit=100"},
		{"lessons, 1 % (nhan vat)", lessonsPath, "nhan vat", ""},
		{"lessons, 1 row (ky lan)", lessonsPath, "ky lan", ""},
		{"lessons, ≈ 6,5 % (phep cong)", lessonsPath, "phep cong", ""},
		{"lessons, no hit", lessonsPath, "khong ton tai", ""},
	}
	var report []string
	for _, qq := range queries {
		path := qq.path + "?q=" + url.QueryEscape(qq.q) + qq.extra
		// A slow query takes minutes: a fresh test token (5 min, same subject and client) for each one.
		c.tokens[qlcmA] = c.idp.Token(qlcmA, httpxtest.PortalClient, time.Now())
		for range searchBenchWarm {
			must(t, c.do(t, http.MethodGet, path, qlcmA, nil, nil), http.StatusOK, "warm "+qq.name)
		}
		var last resp
		d := make([]time.Duration, searchBenchRuns)
		for i := range d {
			s := time.Now()
			last = must(t, c.do(t, http.MethodGet, path, qlcmA, nil, nil), http.StatusOK, qq.name)
			d[i] = time.Since(s)
		}
		slices.Sort(d)
		p50, p95, maxD := d[len(d)/2], d[(len(d)*95+99)/100-1], d[len(d)-1]
		hits := len(last.items("data"))
		report = append(report, fmt.Sprintf("| %s | %d | %s | %s | %s |", qq.name, hits, p50.Round(100*time.Microsecond), p95.Round(100*time.Microsecond), maxD.Round(100*time.Microsecond)))
		if strings.Contains(qq.q, "ky lan") && hits != 1 {
			t.Errorf("%s: %d hits, want 1 (tenant B holds the other kỳ lân)", qq.name, hits)
		}
		if p95 > searchBenchP95 {
			t.Errorf("%s: p95 %s > %s", qq.name, p95, searchBenchP95)
		}
	}
	t.Logf("\n| Truy vấn | Kết quả trang | p50 | p95 | max |\n|---|---|---|---|---|\n%s", strings.Join(report, "\n"))
}

// searchBenchExplain is the EXPLAIN ANALYZE of the question search of tenant as the API issues it: learning_app with RLS
// (app.tenant_id in a read-only transaction rolled back), the hybrid tenant condition and live rows the ent interceptor
// adds, the newest live version, the full-text with the candidates of content.search_version_ids (ADR-0113), the keyset
// order and a page of 21. Costs are shown: EXPLAIN prints its JIT section only with costs (the T038 plans spent 1–2 s
// in JIT compilation).
func searchBenchExplain(ctx context.Context, t *testing.T, app *sql.DB, tenant, q string) string {
	t.Helper()
	tx, err := app.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenant); err != nil {
		t.Fatal(err)
	}
	// tenancyguard:ok TEST helper: explicit hybrid tenant condition and live rows, as the ent interceptor adds them
	rows, err := tx.QueryContext(ctx, `EXPLAIN (ANALYZE, BUFFERS) SELECT v.* FROM content.question_versions v
		WHERE v.deleted_at IS NULL AND (v.tenant_id = ANY($1::uuid[]) OR (v.tenant_id IS NULL AND EXISTS (
			SELECT 1 FROM infra.tenant_resource_assignments a WHERE a.resource_type = 'question' AND a.resource_id = v.question_id
			AND a.tenant_id = ANY($1::uuid[]) AND a.deleted_at IS NULL)))
		AND v.version_no = (SELECT lq.latest_version_no FROM content.questions lq WHERE lq.question_id = v.question_id
			AND (lq.tenant_id = v.tenant_id OR (lq.tenant_id IS NULL AND v.tenant_id IS NULL)) AND lq.deleted_at IS NULL)
		AND v.search_tsv @@ websearch_to_tsquery('simple', content.f_unaccent(lower($2)))
		AND v.question_version_id = ANY(ARRAY(SELECT content.search_version_ids('question_versions', websearch_to_tsquery('simple', content.f_unaccent(lower($2))))))
		ORDER BY v.question_id LIMIT 21`,
		"{"+tenant+"}", q)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var plan []string
	for rows.Next() {
		var line string
		_ = rows.Scan(&line)
		plan = append(plan, line)
	}
	return strings.Join(plan, "\n")
}
