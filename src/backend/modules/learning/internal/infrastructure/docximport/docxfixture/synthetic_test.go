package docxfixture

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// SyntheticDir is the SYNTHETIC sample set of F028-AC-16 (relative to this package).
const SyntheticDir = "../../../../tests/fixtures/docx/synthetic"

// TestWriteSyntheticSet regenerates the .docx files of the synthetic set from their Markdown sources
// (EW_DOCX_SYNTHETIC_WRITE=1 and EW_PANDOC_CMD, e.g. "docker run --rm -i --network none eduworld/media-tools:local
// pandoc"; skipped otherwise). The golden files are not written: they are reviewed by hand (README).
func TestWriteSyntheticSet(t *testing.T) {
	if os.Getenv("EW_DOCX_SYNTHETIC_WRITE") != "1" {
		t.Skip("EW_DOCX_SYNTHETIC_WRITE not set")
	}
	pandoc := strings.Fields(os.Getenv("EW_PANDOC_CMD"))
	if len(pandoc) == 0 {
		pandoc = []string{"pandoc"}
	}
	raw, err := os.ReadFile(filepath.Join(SyntheticDir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Files []struct {
			Name  string `json:"name"`
			Macro bool   `json:"macro"`
		} `json:"files"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	for _, f := range m.Files {
		md, err := os.ReadFile(filepath.Join(SyntheticDir, "src", f.Name+".md"))
		if err != nil {
			t.Fatal(err)
		}
		docx, err := Synthetic(context.Background(), pandoc, md, f.Macro)
		if err != nil {
			t.Fatalf("%s: %v", f.Name, err)
		}
		if err := os.WriteFile(filepath.Join(SyntheticDir, f.Name+".docx"), docx, 0o600); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s.docx: %d bytes", f.Name, len(docx))
	}
}

// The generated pictures are valid and of the types the import expects (PNG/JPEG accepted, GIF refused).
func TestSyntheticImages(t *testing.T) {
	want := map[string]string{"tamgiac.png": "\x89PNG", "mach-dien.png": "\x89PNG", "binh-tam-giac.jpg": "\xff\xd8\xff", "cham.gif": "GIF8"}
	imgs := SyntheticImages()
	for name, magic := range want {
		if !strings.HasPrefix(string(imgs[name]), magic) {
			t.Fatalf("%s: wrong format", name)
		}
	}
	if _, err := inlineImages([]byte("![x][n]\n\n[n]: synthetic:none.png\n")); err == nil {
		t.Fatal("unknown picture accepted")
	}
	got, err := inlineImages([]byte("![x][img]\n\n[img]: synthetic:tamgiac.png\n"))
	if err != nil || !strings.Contains(string(got), "\n[img]: data:image/png;base64,iVBOR") {
		t.Fatalf("reference picture not inlined: %.80q %v", got, err)
	}
}

// minimalDocx is a zip shaped like Pandoc output: one EwOLE run, content types without wmf/bin (TEST FIXTURE).
func minimalDocx(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for _, p := range [][2]string{
		{"[Content_Types].xml", `<?xml version="1.0"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="xml" ContentType="application/xml"/></Types>`},
		{"word/document.xml", `<w:document><w:body><w:p><w:r><w:rPr><w:rStyle w:val="EwOLE"/></w:rPr><w:t>x</w:t></w:r></w:p></w:body></w:document>`},
		{"word/_rels/document.xml.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"></Relationships>`},
	} {
		w, err := zw.Create(p[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(p[1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// The generated zip is reproducible: the same Pandoc output always gives the same bytes (regenerating the set must
// not change committed .docx files). Once the order of the added content types came from a map and changed between runs.
func TestPostProcessDeterministic(t *testing.T) {
	in := minimalDocx(t)
	first, err := postProcess(in, true)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(first), int64(len(first)))
	if err != nil {
		t.Fatal(err)
	}
	var ct string
	for _, f := range zr.File {
		if f.Name == "[Content_Types].xml" {
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			_ = rc.Close()
			ct = string(b)
		}
	}
	if i, j := strings.Index(ct, `Extension="wmf"`), strings.Index(ct, `Extension="bin"`); i < 0 || j < 0 || i > j {
		t.Fatalf("content types not in fixed order wmf, bin: %s", ct)
	}
	for i := 0; i < 50; i++ {
		again, err := postProcess(in, true)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(first, again) {
			t.Fatalf("run %d: output differs", i+2)
		}
	}
}
