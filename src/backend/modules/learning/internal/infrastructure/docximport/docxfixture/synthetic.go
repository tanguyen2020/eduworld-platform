package docxfixture

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"
)

// SYNTHETIC sample set of F028-AC-16 (owner 2026-12-03: measured on self-made data, re-measured on real files before
// the store release). Synthetic turns one Markdown source of src/backend/modules/learning/tests/fixtures/docx/synthetic/src
// into a Word file the way an author's file looks: Pandoc writes the paragraphs, bold letters and Office Math (OMML)
// equations from the $…$ / $$…$$ LaTeX of the source; this file then adds what Pandoc cannot write — MathType OLE
// objects (a run in the character style EwOLE), a macro part — and makes the zip reproducible (fixed dates).
// Pictures are reference-style images defined as "[ref]: synthetic:<name>" and generated here (no copyrighted
// image); the reference form keeps the sources out of the docs link check.

// oleStyle is the character style (custom-style="EwOLE" in the source) whose runs become MathType OLE objects.
const oleStyle = "EwOLE"

// fixedTime is the date of every zip entry and of the document properties (reproducible output).
var fixedTime = time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)

// SyntheticImages are the generated pictures a source may reference as synthetic:<name> (TEST FIXTURE).
func SyntheticImages() map[string][]byte {
	out := map[string][]byte{}
	// a triangle outline (PNG)
	tri := canvas(96, 96)
	line(tri, 48, 8, 8, 88)
	line(tri, 8, 88, 88, 88)
	line(tri, 88, 88, 48, 8)
	out["tamgiac.png"] = encodePNG(tri)
	// a series circuit: a rectangle loop with two lamp circles (PNG)
	cir := canvas(128, 80)
	line(cir, 10, 10, 118, 10)
	line(cir, 118, 10, 118, 70)
	line(cir, 118, 70, 10, 70)
	line(cir, 10, 70, 10, 10)
	circle(cir, 45, 10, 8)
	circle(cir, 85, 10, 8)
	out["mach-dien.png"] = encodePNG(cir)
	// a flask (JPEG)
	fl := canvas(80, 96)
	line(fl, 32, 8, 32, 40)
	line(fl, 48, 8, 48, 40)
	line(fl, 32, 40, 8, 88)
	line(fl, 48, 40, 72, 88)
	line(fl, 8, 88, 72, 88)
	var jb bytes.Buffer
	if err := jpeg.Encode(&jb, fl, &jpeg.Options{Quality: 80}); err != nil {
		panic(err)
	}
	out["binh-tam-giac.jpg"] = jb.Bytes()
	// a dot (GIF: a type the import refuses)
	dot := image.NewPaletted(image.Rect(0, 0, 16, 16), []color.Color{color.White, color.Black})
	for y := 6; y < 10; y++ {
		for x := 6; x < 10; x++ {
			dot.SetColorIndex(x, y, 1)
		}
	}
	var gb bytes.Buffer
	if err := gif.Encode(&gb, dot, nil); err != nil {
		panic(err)
	}
	out["cham.gif"] = gb.Bytes()
	return out
}

func canvas(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	return img
}

func line(img *image.RGBA, x0, y0, x1, y1 int) {
	steps := max(abs(x1-x0), abs(y1-y0), 1)
	for i := 0; i <= steps; i++ {
		img.Set(x0+(x1-x0)*i/steps, y0+(y1-y0)*i/steps, color.Black)
	}
}

func circle(img *image.RGBA, cx, cy, r int) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if d := x*x + y*y; d <= r*r && d >= (r-1)*(r-1) {
				img.Set(cx+x, cy+y, color.Black)
			}
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func encodePNG(img image.Image) []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		panic(err)
	}
	return b.Bytes()
}

var reSyntheticImage = regexp.MustCompile(`(?m)^(\[[^\]]+\]:[ \t]*)synthetic:([a-z0-9-]+\.(png|jpg|gif))[ \t]*$`)

// inlineImages replaces the target of every "[ref]: synthetic:<name>" definition by a data: URI of the generated
// picture, so Pandoc embeds it without reading a file (it runs with --sandbox on stdin).
func inlineImages(md []byte) ([]byte, error) {
	imgs := SyntheticImages()
	var missing []string
	out := reSyntheticImage.ReplaceAllFunc(md, func(m []byte) []byte {
		sub := reSyntheticImage.FindSubmatch(m)
		name := string(sub[2])
		data, ok := imgs[name]
		if !ok {
			missing = append(missing, name)
			return m
		}
		mime := map[string]string{"png": "image/png", "jpg": "image/jpeg", "gif": "image/gif"}[name[strings.LastIndexByte(name, '.')+1:]]
		return []byte(string(sub[1]) + "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data))
	})
	if len(missing) > 0 {
		return nil, fmt.Errorf("docxfixture: unknown synthetic pictures %v", missing)
	}
	return out, nil
}

// Synthetic converts a Markdown source of the synthetic set into a .docx with Pandoc (pandoc is the program and its
// leading arguments, e.g. a docker run of eduworld/media-tools), then adds the OLE objects and, when macro is set,
// a macro part (TEST FIXTURE, SYNTHETIC).
func Synthetic(ctx context.Context, pandoc []string, md []byte, macro bool) ([]byte, error) {
	if len(pandoc) == 0 {
		return nil, errors.New("docxfixture: no pandoc command")
	}
	src, err := inlineImages(md)
	if err != nil {
		return nil, err
	}
	args := append(append([]string{}, pandoc[1:]...), "--sandbox", "-f", "markdown", "-t", "docx")
	cmd := exec.CommandContext(ctx, pandoc[0], args...) //nolint:gosec // TEST FIXTURE generator, fixed arguments
	cmd.Stdin = bytes.NewReader(src)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("docxfixture: pandoc: %w: %s", err, stderr.String())
	}
	if strings.Contains(stderr.String(), "Could not convert TeX math") {
		return nil, fmt.Errorf("docxfixture: pandoc could not write a formula as OMML: %s", stderr.String())
	}
	return postProcess(out.Bytes(), macro)
}

var (
	reRun       = regexp.MustCompile(`<w:r>(?:<w:rPr>(?:[^<]|<[^/]|</[^w]|</w:[^r])*?</w:rPr>)?<w:t[^>]*>[^<]*</w:t></w:r>`)
	reCoreDate  = regexp.MustCompile(`(<dcterms:(created|modified)[^>]*>)[^<]*(</dcterms:(created|modified)>)`)
	reRelsClose = regexp.MustCompile(`</Relationships>\s*$`)
)

// postProcess rewrites the zip of Pandoc: runs in the style EwOLE become MathType OLE objects (with their WMF
// preview and embedded part), dates are fixed, and a macro part is added when asked.
func postProcess(docx []byte, macro bool) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(docx), int64(len(docx)))
	if err != nil {
		return nil, fmt.Errorf("docxfixture: pandoc output: %w", err)
	}
	parts := map[string][]byte{}
	var order []string
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			return nil, err
		}
		parts[f.Name] = b
		order = append(order, f.Name)
	}
	doc, rels := string(parts["word/document.xml"]), string(parts["word/_rels/document.xml.rels"])
	if doc == "" || rels == "" {
		return nil, errors.New("docxfixture: pandoc output has no document part")
	}
	n := 0
	var newRels []string
	doc = reRun.ReplaceAllStringFunc(doc, func(run string) string {
		if !strings.Contains(run, `w:val="`+oleStyle+`"`) {
			return run
		}
		n++
		name := fmt.Sprintf("ole%d", n)
		img, ole := fmt.Sprintf("rIdEwOleImg%d", n), fmt.Sprintf("rIdEwOle%d", n)
		parts["word/media/"+name+".wmf"] = wmfStub
		parts["word/embeddings/"+name+".bin"] = []byte("SYNTHETIC TEST FIXTURE OLE")
		order = append(order, "word/media/"+name+".wmf", "word/embeddings/"+name+".bin")
		newRels = append(newRels,
			fmt.Sprintf(`<Relationship Id="%s" Type="%s" Target="media/%s.wmf"/>`, img, relImage, name),
			fmt.Sprintf(`<Relationship Id="%s" Type="%s" Target="embeddings/%s.bin"/>`, ole, relOLE, name))
		return fmt.Sprintf(`<w:r><w:object><v:shape xmlns:v="%s" id="_x0000_i%d" type="#_x0000_t75" style="width:30pt;height:15pt">`+
			`<v:imagedata xmlns:o="%s" r:id="%s" o:title=""/></v:shape><o:OLEObject xmlns:o="%s" Type="Embed" ProgID="Equation.DSMT4" `+
			`ShapeID="_x0000_i%d" DrawAspect="Content" ObjectID="_%d" r:id="%s"/></w:object></w:r>`, nsV, 1000+n, nsO, img, nsO, 1000+n, 1000+n, ole)
	})
	if n > 0 {
		rels = reRelsClose.ReplaceAllString(rels, strings.Join(newRels, "")+"</Relationships>")
		ct := string(parts["[Content_Types].xml"])
		// a slice, not a map: the order of the entries must be stable (reproducible zip)
		for _, d := range [][2]string{{"wmf", "image/x-wmf"}, {"bin", "application/vnd.openxmlformats-officedocument.oleObject"}} {
			if !strings.Contains(ct, `Extension="`+d[0]+`"`) {
				ct = strings.Replace(ct, "</Types>", `<Default Extension="`+d[0]+`" ContentType="`+d[1]+`"/></Types>`, 1)
			}
		}
		parts["[Content_Types].xml"] = []byte(ct)
	}
	parts["word/document.xml"], parts["word/_rels/document.xml.rels"] = []byte(doc), []byte(rels)
	if c, ok := parts["docProps/core.xml"]; ok {
		parts["docProps/core.xml"] = reCoreDate.ReplaceAll(c, []byte("${1}"+fixedTime.Format(time.RFC3339)+"${3}"))
	}
	if macro {
		parts["word/vbaProject.bin"] = []byte("SYNTHETIC TEST FIXTURE MACRO")
		order = append(order, "word/vbaProject.bin")
	}
	// [Content_Types].xml first, the other parts in a stable order
	sort.SliceStable(order, func(i, j int) bool {
		if order[i] == "[Content_Types].xml" || order[j] == "[Content_Types].xml" {
			return order[i] == "[Content_Types].xml"
		}
		return order[i] < order[j]
	})
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range order {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: fixedTime})
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(parts[name]); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
