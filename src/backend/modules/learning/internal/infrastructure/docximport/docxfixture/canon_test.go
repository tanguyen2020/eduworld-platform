package docxfixture

import "testing"

// CanonLatex makes layout-only differences equal and keeps different mathematics different (F028-AC-16 measure).
func TestCanonLatex(t *testing.T) {
	same := [][2]string{
		{`x^2`, `x^{2}`},
		{`90^\circ`, `90{^\circ}`},
		{`\int_0^1 x^2\,dx`, `\int_{0}^{1}{x^{2}dx}`},
		{`\left( \frac{a}{b} \right)^{2}`, `(\frac{a}{b})^2`},
		{`\xrightarrow{t^\circ}`, `\overset{t^{\circ}}{\rightarrow}`},
		{`\lim_{x \to 0}`, `\lim_{x \rightarrow 0}`},
		{`a \le b`, `a\leq b`},
		{`\vec{F}`, `\overrightarrow{F}`},
		{`\mathrm{H}_2\mathrm{O}`, `\text{H}_{2}\text{O}`},
		{`\text{km}\text{/h}`, `\text{km/h}`},
		{`8 × 7`, `8 \times 7`},
		{`\begin{cases} x \\ y \end{cases}`, `\left\{ \begin{array}{l} x \\ y \end{array} \right.`},
		{`\begin{cases} x \\ y \end{cases}`, `\left\{ \begin{matrix} x \\ y \end{matrix} \right.`},
		{`\sqrt[3]{8}`, `\sqrt[3]8`},
		{`10\ \text{m}`, `10\text{m}`},
	}
	for _, c := range same {
		if a, b := CanonLatex(c[0]), CanonLatex(c[1]); a != b {
			t.Errorf("%q → %q, %q → %q: want equal", c[0], a, c[1], b)
		}
	}
	diff := [][2]string{
		{`\frac{12}{5}`, `\frac{1}{25}`},
		{`x^{2}`, `x_{2}`},
		{`\sqrt[3]{8}`, `\sqrt{8}`},
		{`2^{3+2}`, `2^{3}+2`},
		{`\text{SO}_{4}^{2-}`, `\text{SO}_{4}^{2}-`},
		{`a < b`, `a > b`},
		{`\begin{pmatrix} 1 \end{pmatrix}`, `\begin{matrix} 1 \end{matrix}`},
	}
	for _, c := range diff {
		if CanonLatex(c[0]) == CanonLatex(c[1]) {
			t.Errorf("%q and %q: want different, both %q", c[0], c[1], CanonLatex(c[0]))
		}
	}
}
