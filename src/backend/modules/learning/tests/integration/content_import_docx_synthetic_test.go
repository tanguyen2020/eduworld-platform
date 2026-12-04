//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	fx "github.com/tanguyen2020/eduworld-platform/src/backend/modules/learning/internal/infrastructure/docximport/docxfixture"
)

// syntheticDir is the SYNTHETIC sample set of F028-AC-16 (self-made Toán/Vật lý/Hóa học files, owner 2026-12-03).
const syntheticDir = "../fixtures/docx/synthetic"

// AC-16 thresholds (spec F028, CONTENT_PRODUCTION_PLAN §8): ≥ 95% of the Office Math formulas converted with the same
// meaning and renderable, 0 question imported with a wrong answer.
const (
	ac16FormulaThreshold = 0.95
	ac16WrongAnswersMax  = 0
)

type synManifest struct {
	Files []struct {
		Name    string `json:"name"`
		Subject string `json:"subject"`
		Macro   bool   `json:"macro"`
	} `json:"files"`
	Curricula []struct {
		Subject    string `json:"subject"`
		Curriculum string `json:"curriculum"`
		Topics     []struct {
			Code       string   `json:"code"`
			Grade      int      `json:"grade"`
			Objectives []string `json:"objectives"`
		} `json:"topics"`
	} `json:"curricula"`
}

// synGolden is the reviewed expectation of one file (README of the set).
type synGolden struct {
	Job struct {
		Status          string `json:"status"`
		ItemsTotal      int    `json:"items_total"`
		ItemsImportable int    `json:"items_importable"`
		FileError       string `json:"file_error"`
	} `json:"job"`
	Questions []struct {
		No       int      `json:"no"`
		Label    string   `json:"label"`
		Status   string   `json:"status"`
		Type     string   `json:"type"`
		Answer   []string `json:"answer"`
		Issues   []string `json:"issues"`
		Formulas []struct {
			Source  string `json:"source"` // LaTeX written by the author in src/*.md
			Latex   string `json:"latex"`  // LaTeX the import stores (regression anchor)
			Display bool   `json:"display"`
			Origin  string `json:"origin"` // text_script: a superscript/subscript text run, not Office Math
			// Review explains why Latex has the meaning of Source when CanonLatex cannot prove it.
			Review string `json:"review"`
		} `json:"formulas"`
	} `json:"questions"`
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// answerLetters reads the correct options of the first answer_key found in v (o_b → B).
func answerLetters(v any) ([]string, bool) {
	switch x := v.(type) {
	case map[string]any:
		if ak, ok := x["answer_key"].(map[string]any); ok {
			var ids []string
			if id, ok := ak["correct_option_id"].(string); ok {
				ids = append(ids, id)
			}
			if arr, ok := ak["correct_option_ids"].([]any); ok {
				for _, a := range arr {
					s, _ := a.(string)
					ids = append(ids, s)
				}
			}
			out := make([]string, 0, len(ids))
			for _, id := range ids {
				out = append(out, strings.ToUpper(strings.TrimPrefix(id, "o_")))
			}
			sort.Strings(out)
			return out, true
		}
		for _, k := range sortedMapKeys(x) {
			if l, ok := answerLetters(x[k]); ok {
				return l, true
			}
		}
	case []any:
		for _, e := range x {
			if l, ok := answerLetters(e); ok {
				return l, true
			}
		}
	}
	return nil, false
}

func sortedMapKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedCopy(s []string) []string {
	out := append([]string{}, s...)
	sort.Strings(out)
	return out
}

type synTally struct{ formulas, correct, importable, created, wrong int }

// F028-AC-16 (T042) on the SYNTHETIC sample set [Confirmed — owner 2026-12-03: dữ liệu tự tạo]: every file of
// tests/fixtures/docx/synthetic goes through the real path — upload, createContentImport lessons_docx, the worker job
// with Pandoc, listContentImportItems, createDraftFromImportItem — and is compared with its reviewed golden file:
// question boundaries, labels, statuses, issue codes, answer keys (analysis and stored draft) and every formula
// (CanonLatex of the import = CanonLatex of the author's LaTeX, or the exact reviewed form). The metric is asserted
// with the thresholds of the spec. Real files are measured again before the store release (quickstart §2.6).
func TestDocxImportSyntheticSet(t *testing.T) {
	ctx := context.Background()
	c := newCurEnv(ctx, t, withMedia)
	c.needPandoc(t)
	var m synManifest
	readJSON(t, filepath.Join(syntheticDir, "manifest.json"), &m)
	subjects := map[string]string{}
	for _, cu := range m.Curricula {
		if _, ok := subjects[cu.Subject]; !ok {
			subjects[cu.Subject] = c.subject(t, cu.Subject)
		}
		cur, version := c.curriculum(t, cmNoidung, cu.Curriculum)
		for _, tp := range cu.Topics {
			topic := c.topic(t, cmNoidung, version, subjects[cu.Subject], tp.Code, tp.Grade, "")
			for _, lo := range tp.Objectives {
				must(t, c.objective(t, cmNoidung, topic, lo, nil), http.StatusCreated, "LO "+lo)
			}
		}
		c.assign(ctx, t, cur, c.tenantA)
	}

	bySubject := map[string]*synTally{}
	total := &synTally{}
	questions := 0
	for _, f := range m.Files {
		var g synGolden
		readJSON(t, filepath.Join(syntheticDir, f.Name+".golden.json"), &g)
		data, err := os.ReadFile(filepath.Join(syntheticDir, f.Name+".docx"))
		if err != nil {
			t.Fatal(err)
		}
		job := c.importFile(ctx, t, qlcmA, "lessons_docx", data, false)
		if job.str("status") != g.Job.Status {
			t.Fatalf("%s: job %s, want %s", f.Name, job.raw, g.Job.Status)
		}
		id := job.str("import_id")
		items := c.allItems(t, qlcmA, id, "", 100)
		if g.Job.Status == "failed" {
			if !strings.Contains(job.raw, g.Job.FileError) || len(items) != 0 {
				t.Errorf("%s: job %s, want %s and no item", f.Name, job.raw, g.Job.FileError)
			}
			continue
		}
		if job.str("result", "items_total") != strconv.Itoa(g.Job.ItemsTotal) || job.str("result", "items_importable") != strconv.Itoa(g.Job.ItemsImportable) {
			t.Errorf("%s: job counts %s", f.Name, job.raw)
		}
		if len(items) != len(g.Questions) {
			t.Fatalf("%s: %d items, golden %d", f.Name, len(items), len(g.Questions))
		}
		tally := bySubject[f.Subject]
		if tally == nil {
			tally = &synTally{}
			bySubject[f.Subject] = tally
		}
		for i, it := range items {
			q := g.Questions[i]
			where := f.Name + " " + q.Label + " (#" + strconv.Itoa(q.No) + ")"
			questions++
			// split boundaries, label, status, type, issues
			gotType, _ := it["question_type"].(string)
			if it["item_no"] != float64(q.No) || it["source_label"] != q.Label || it["status"] != q.Status || gotType != q.Type {
				t.Errorf("%s: item %v/%v %v %q, want %s %s %q", where, it["item_no"], it["source_label"], it["status"], gotType, q.Label, q.Status, q.Type)
			}
			if got := sortedCopy(issueCodes(it)); !slices.Equal(got, sortedCopy(q.Issues)) {
				t.Errorf("%s: issues %v, want %v", where, got, q.Issues)
			}
			importable := q.Status == "ready" || q.Status == "warning"
			if importable {
				tally.importable++
			}
			// answer key of the analysis
			if q.Type != "" {
				got, _ := answerLetters(it["question"])
				if !slices.Equal(got, sortedCopy(q.Answer)) {
					t.Errorf("%s: analysed answer %v, want %v", where, got, q.Answer)
					if importable {
						tally.wrong++
					}
				}
			}
			// formulas
			fs, _ := it["formulas"].([]any)
			if len(fs) != len(q.Formulas) {
				t.Errorf("%s: %d formulas, golden %d", where, len(fs), len(q.Formulas))
			}
			for j, gf := range q.Formulas {
				omml := gf.Origin == ""
				if omml {
					tally.formulas++
				}
				if j >= len(fs) {
					continue
				}
				f0, _ := fs[j].(map[string]any)
				latex, _ := f0["latex"].(string)
				// same meaning as the author's LaTeX: canonical forms equal, or the reviewed exact form
				ok := f0["display"] == gf.Display &&
					(fx.CanonLatex(latex) == fx.CanonLatex(gf.Source) || (gf.Review != "" && latex == gf.Latex))
				switch {
				case ok && omml:
					tally.correct++
				case !ok:
					t.Errorf("%s: formula %d %q (display %v), source %q (display %v)", where, j+1, latex, f0["display"], gf.Source, gf.Display)
				}
				if latex != gf.Latex {
					t.Errorf("%s: formula %d changed from golden: %q, golden %q", where, j+1, latex, gf.Latex)
				}
			}
			if !importable {
				continue
			}
			// the draft stores the analysed answer (0 question imported with a wrong answer)
			r := must(t, c.do(t, http.MethodPost, draftPath(id, q.No), qlcmA, idem(), map[string]any{"math_assets": svgFor(it)}), http.StatusCreated, where+" draft")
			v := must(t, c.do(t, http.MethodGet, "/cms/learning/questions/"+r.str("question_id")+"/versions/1", qlcmA, nil, nil), http.StatusOK, where+" version")
			tally.created++
			if got, _ := answerLetters(v.body); v.str("status") != "draft" || !slices.Equal(got, sortedCopy(q.Answer)) {
				t.Errorf("%s: draft %s answer %v, want %v", where, v.str("status"), got, q.Answer)
				tally.wrong++
			}
		}
	}
	for _, s := range []string{"Toán", "Vật lý", "Hóa học"} {
		x := bySubject[s]
		if x == nil {
			t.Fatalf("no file for %s", s)
		}
		t.Logf("AC-16 %s: formulas %d/%d correct, importable %d, drafts %d, wrong answers %d", s, x.correct, x.formulas, x.importable, x.created, x.wrong)
		total.formulas += x.formulas
		total.correct += x.correct
		total.importable += x.importable
		total.created += x.created
		total.wrong += x.wrong
	}
	rate := float64(total.correct) / float64(total.formulas)
	t.Logf("AC-16 SYNTHETIC set: %d files, %d questions, formulas %d/%d = %.2f%% (threshold %.0f%%), drafts %d/%d, wrong answers %d (max %d)",
		len(m.Files), questions, total.correct, total.formulas, 100*rate, 100*ac16FormulaThreshold, total.created, total.importable, total.wrong, ac16WrongAnswersMax)
	if questions < 60 || total.formulas == 0 {
		t.Fatalf("sample set too small: %d questions, %d formulas", questions, total.formulas)
	}
	if rate < ac16FormulaThreshold || total.wrong > ac16WrongAnswersMax || total.created != total.importable {
		t.Fatalf("F028-AC-16 not met: formulas %.2f%%, wrong answers %d, drafts %d/%d", 100*rate, total.wrong, total.created, total.importable)
	}
	if n := count(ctx, t, c.platform, `SELECT count(*) FROM content.question_versions WHERE tenant_id = $1 AND status = 'published'`, c.tenantA); n != 0 {
		t.Fatalf("published versions %d", n)
	}
}
