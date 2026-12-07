package read

import (
	"strings"
	"testing"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/application/port/read"
)

// ADR-0113 (F024 T042): under the RLS of a TenantScope transaction every version table with search_tsv narrows the
// full-text by the candidates of content.search_version_ids (same closed list as the SQL function) and keeps the @@
// predicate; without RLS (platform role) the query is unchanged.
func TestDocFiltersSearchCandidates(t *testing.T) {
	for table, idCol := range searchIDColumn {
		build := func(rls bool) string {
			s := entsql.Dialect("postgres").Select("*").From(entsql.Table(table).Schema("content"))
			for _, p := range docFiltersRLS[func(*entsql.Selector)](rls, read.DocFilter{Q: "nhan vat"}) {
				p(s)
			}
			q, _ := s.Query()
			return q
		}
		with, without := build(true), build(false)
		want := `"` + table + `"."` + idCol + `" = ANY(ARRAY(SELECT content.search_version_ids('` + table + `', websearch_to_tsquery('simple', content.f_unaccent(lower($`
		if !strings.Contains(with, want) {
			t.Errorf("%s under RLS: no candidates predicate in %s", table, with)
		}
		for _, q := range []string{with, without} {
			if !strings.Contains(q, `"search_tsv" @@ websearch_to_tsquery`) {
				t.Errorf("%s: the @@ predicate is missing in %s", table, q)
			}
		}
		if strings.Contains(without, "search_version_ids") {
			t.Errorf("%s without RLS: candidates predicate in %s", table, without)
		}
	}
	if len(searchIDColumn) != 6 {
		t.Fatalf("%d searchable version tables, want the 6 of content.search_version_ids", len(searchIDColumn))
	}
	// No full-text, no candidates.
	s := entsql.Dialect("postgres").Select("*").From(entsql.Table("question_versions").Schema("content"))
	for _, p := range docFiltersRLS[func(*entsql.Selector)](true, read.DocFilter{}) {
		p(s)
	}
	if q, _ := s.Query(); strings.Contains(q, "search_version_ids") {
		t.Fatalf("candidates without q: %s", q)
	}
}
