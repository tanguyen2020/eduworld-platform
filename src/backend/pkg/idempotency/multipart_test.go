package idempotency_test

import (
	"bytes"
	"mime/multipart"
	"net/textproto"
	"strings"
	"testing"

	"github.com/tanguyen2020/eduworld-platform/src/backend/pkg/idempotency"
)

type part struct {
	name, file, ctype, body string
}

func form(t *testing.T, boundary, preamble string, parts ...part) []byte {
	t.Helper()
	var buf bytes.Buffer
	buf.WriteString(preamble)
	mw := multipart.NewWriter(&buf)
	if err := mw.SetBoundary(boundary); err != nil {
		t.Fatal(err)
	}
	for _, p := range parts {
		h := textproto.MIMEHeader{}
		cd := `form-data; name="` + p.name + `"`
		if p.file != "" {
			cd += `; filename="` + p.file + `"`
		}
		h.Set("Content-Disposition", cd)
		if p.ctype != "" {
			h.Set("Content-Type", p.ctype)
		}
		w, err := mw.CreatePart(h)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(p.body))
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func hashOf(t *testing.T, boundary string, body []byte) [32]byte {
	t.Helper()
	h, err := idempotency.HashMultipart(bytes.NewReader(body), boundary)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// A browser retry of the same form draws a new boundary: the canonical hash must not change (409
// IDEMPOTENCY_KEY_REUSED otherwise); any change of a part name, file name, media type, content or order must.
func TestHashMultipartIgnoresTheBoundary(t *testing.T) {
	csv := strings.Repeat("code,name_vi\nx,TH\n", 1000)
	base := []part{{"file", "schools.csv", "text/csv", csv}, {"dry_run", "", "", "false"}}
	want := hashOf(t, "----WebKitFormBoundaryA1", form(t, "----WebKitFormBoundaryA1", "", base...))
	if got := hashOf(t, "----geckoformboundary9f", form(t, "----geckoformboundary9f", "preamble\r\n", base...)); got != want {
		t.Fatal("another boundary (and a preamble) changed the hash")
	}
	same := []part{{"file", "schools.csv", "Text/CSV", csv}, {"dry_run", "", "", "false"}}
	if got := hashOf(t, "b2", form(t, "b2", "", same...)); got != want {
		t.Fatal("the case of the media type changed the hash")
	}
	differ := map[string][]part{
		"content":   {{"file", "schools.csv", "text/csv", csv + "y,THCS\n"}, {"dry_run", "", "", "false"}},
		"dry_run":   {{"file", "schools.csv", "text/csv", csv}, {"dry_run", "", "", "true"}},
		"file name": {{"file", "other.csv", "text/csv", csv}, {"dry_run", "", "", "false"}},
		"part name": {{"upload", "schools.csv", "text/csv", csv}, {"dry_run", "", "", "false"}},
		"type":      {{"file", "schools.csv", "application/octet-stream", csv}, {"dry_run", "", "", "false"}},
		"order":     {{"dry_run", "", "", "false"}, {"file", "schools.csv", "text/csv", csv}},
		"missing":   {{"file", "schools.csv", "text/csv", csv}},
		"split":     {{"file", "schools.csv", "text/csv", csv[:10]}, {"file", "schools.csv", "text/csv", csv[10:]}, {"dry_run", "", "", "false"}},
	}
	for name, parts := range differ {
		if got := hashOf(t, "b3", form(t, "b3", "", parts...)); got == want {
			t.Errorf("%s: a different form has the same hash", name)
		}
	}
}

func TestHashMultipartRefusesMalformedBodies(t *testing.T) {
	body := form(t, "b1", "", part{"file", "a.csv", "text/csv", "a,b\n"})
	if _, err := idempotency.HashMultipart(bytes.NewReader(body), ""); err == nil {
		t.Error("no boundary accepted")
	}
	if _, err := idempotency.HashMultipart(bytes.NewReader(body[:len(body)-10]), "b1"); err == nil {
		t.Error("truncated body accepted")
	}
	if _, err := idempotency.HashMultipart(strings.NewReader("not multipart at all"), "b1"); err == nil {
		t.Error("a body without any part accepted")
	}
}
