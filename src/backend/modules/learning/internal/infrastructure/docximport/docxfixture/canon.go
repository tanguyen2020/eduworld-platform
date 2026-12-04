package docxfixture

import (
	"strings"
	"unicode"
)

// CanonLatex is the comparison form of a formula used to measure the Word import (F028-AC-16, TEST FIXTURE): two
// LaTeX strings with the same canonical form mean the same mathematics. It removes what only changes the layout —
// spaces and spacing commands (\, \; \  \quad), \left/\right sizing, braces that are not an argument, the column
// alignment of an array — and writes synonyms one way (\to → \rightarrow, \le → \leq, \dfrac → \frac, \vec →
// \overrightarrow, \mathrm → \text, Unicode operators → their command, \overset{X}{\rightarrow} → \xrightarrow{X},
// \begin{cases} → \{ \begin{array}, matrix → array). Every argument of a command is written in braces, so \frac{12}{5} and
// \frac{1}{25} stay different. It never makes two different formulas equal on purpose; what it cannot prove equal is
// reviewed by hand in the golden files.
func CanonLatex(s string) string {
	ns, _ := parseNodes(lexLatex(s), 0, false)
	var b strings.Builder
	writeNodes(&b, ns)
	return b.String()
}

// arity of the commands that take arguments (an optional [..] of \sqrt is read apart).
var arity = map[string]int{
	`\frac`: 2, `\overset`: 2, `\underset`: 2, `\binom`: 2,
	`\sqrt`: 1, `\text`: 1, `\mathbb`: 1, `\mathbf`: 1, `\mathcal`: 1, `\mathit`: 1, `\overrightarrow`: 1, `\overline`: 1,
	`\underline`: 1, `\widehat`: 1, `\hat`: 1, `\bar`: 1, `\xrightarrow`: 1, `\operatorname`: 1, `\begin`: 1, `\end`: 1,
	`^`: 1, `_`: 1,
}

// synonyms are written as their canonical token(s).
var synonyms = map[string]string{
	`\to`: `\rightarrow`, `\le`: `\leq`, `\ge`: `\geq`, `\ne`: `\neq`, `\dfrac`: `\frac`, `\tfrac`: `\frac`, `\vec`: `\overrightarrow`,
	`\mathrm`: `\text`, `\textrm`: `\text`, `\textnormal`: `\text`, `\lbrace`: `\{`, `\rbrace`: `\}`, `\gets`: `\leftarrow`,
	`\lt`: `<`, `\gt`: `>`, `\colon`: `:`, `\lvert`: `|`, `\rvert`: `|`, `\vert`: `|`, `\mid`: `|`, `\land`: `\wedge`, `\lor`: `\vee`,
	"−": "-", "×": `\times`, "÷": `\div`, "≤": `\leq`, "≥": `\geq`, "≠": `\neq`, "→": `\rightarrow`, "←": `\leftarrow`,
	"⇒": `\Rightarrow`, "⇔": `\Leftrightarrow`, "±": `\pm`, "·": `\cdot`, "⋅": `\cdot`, "∈": `\in`, "∉": `\notin`, "⊂": `\subset`,
	"∆": `\Delta`, "Δ": `\Delta`, "Ω": `\Omega`, "α": `\alpha`, "β": `\beta`, "π": `\pi`, "≈": `\approx`, "∞": `\infty`,
	"↑": `\uparrow`, "↓": `\downarrow`, "⇌": `\rightleftharpoons`, "□": `\square`, "∠": `\angle`, "⊥": `\perp`, "∥": `\parallel`,
	`\implies`: `\Rightarrow`, `\iff`: `\Leftrightarrow`, `\lbrack`: "[", `\rbrack`: "]",
}

// layout tokens dropped from the comparison.
var dropped = map[string]bool{
	`\,`: true, `\;`: true, `\:`: true, `\!`: true, `\ `: true, `\quad`: true, `\qquad`: true, "~": true,
	`\displaystyle`: true, `\textstyle`: true, `\limits`: true, `\nolimits`: true,
	`\big`: true, `\Big`: true, `\bigg`: true, `\Bigg`: true, `\bigl`: true, `\bigr`: true, `\Bigl`: true, `\Bigr`: true,
}

// lexLatex cuts a formula into tokens: \command (letters), \x (one other character), one character; spaces dropped.
// \left and \right are dropped with a following "." (an empty delimiter).
func lexLatex(s string) []string {
	rs := []rune(s)
	var out []string
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		if unicode.IsSpace(r) {
			continue
		}
		tok := string(r)
		if r == '\\' && i+1 < len(rs) {
			j := i + 1
			if unicode.IsLetter(rs[j]) {
				for j < len(rs) && unicode.IsLetter(rs[j]) {
					j++
				}
				tok = string(rs[i:j])
				i = j - 1
			} else {
				tok = string(rs[i : j+1])
				i = j
			}
		}
		if tok == `\left` || tok == `\right` {
			// skip the delimiter "." of a one-sided pair
			k := i + 1
			for k < len(rs) && unicode.IsSpace(rs[k]) {
				k++
			}
			if k < len(rs) && rs[k] == '.' {
				i = k
			}
			continue
		}
		if v, ok := synonyms[tok]; ok {
			tok = v
		}
		if dropped[tok] {
			continue
		}
		out = append(out, tok)
	}
	return out
}

// node is a token or a {group}.
type node struct {
	tok   string
	group []node
	isGrp bool
}

func parseNodes(ts []string, i int, inGroup bool) ([]node, int) {
	var out []node
	for i < len(ts) {
		t := ts[i]
		switch t {
		case "{":
			sub, j := parseNodes(ts, i+1, true)
			out = append(out, node{group: sub, isGrp: true})
			i = j
			continue
		case "}":
			if inGroup {
				return out, i + 1
			}
		}
		out = append(out, node{tok: t})
		i++
	}
	return out, i
}

// arg returns the nodes of the argument at ns[i] (a group's content or one node) and the next index.
func arg(ns []node, i int) ([]node, int) {
	if i >= len(ns) {
		return nil, i
	}
	if ns[i].isGrp {
		return ns[i].group, i + 1
	}
	return ns[i : i+1], i + 1
}

func canonOf(ns []node) string {
	var b strings.Builder
	writeNodes(&b, ns)
	return b.String()
}

func writeNodes(b *strings.Builder, ns []node) {
	for i := 0; i < len(ns); {
		n := ns[i]
		if n.isGrp { // a group that is not an argument only groups: flatten
			writeNodes(b, n.group)
			i++
			continue
		}
		k, ok := arity[n.tok]
		if !ok {
			b.WriteString(n.tok)
			if strings.HasPrefix(n.tok, `\`) {
				b.WriteByte(' ')
			}
			i++
			continue
		}
		i++
		switch n.tok {
		case `\sqrt`:
			// optional degree [..]
			if i < len(ns) && !ns[i].isGrp && ns[i].tok == "[" {
				j := i + 1
				var deg []node
				for j < len(ns) && (ns[j].isGrp || ns[j].tok != "]") {
					deg = append(deg, ns[j])
					j++
				}
				b.WriteString(`\sqrt[` + canonOf(deg) + `]`)
				i = j + 1
				a, next := arg(ns, i)
				b.WriteString("{" + canonOf(a) + "}")
				i = next
				continue
			}
		case `\text`:
			// adjacent \text{a}\text{b} read as \text{ab}
			a, next := arg(ns, i)
			txt := canonOf(a)
			for next < len(ns) && !ns[next].isGrp && ns[next].tok == `\text` {
				var more []node
				more, next = arg(ns, next+1)
				txt += canonOf(more)
			}
			b.WriteString(`\text{` + txt + "}")
			i = next
			continue
		case `\overset`:
			top, next := arg(ns, i)
			base, next2 := arg(ns, next)
			if c := canonOf(base); c == `\rightarrow ` {
				b.WriteString(`\xrightarrow{` + canonOf(top) + "}")
			} else {
				b.WriteString(`\overset{` + canonOf(top) + "}{" + c + "}")
			}
			i = next2
			continue
		case `\begin`, `\end`:
			a, next := arg(ns, i)
			env := canonOf(a)
			i = next
			if n.tok == `\begin` && env == "array" {
				_, i = arg(ns, i) // column alignment is layout
			}
			if env == "matrix" { // a bare grid, like array without its alignment
				env = "array"
			}
			if env == "cases" {
				if n.tok == `\begin` {
					b.WriteString(`\{ `)
				}
				env = "array"
			}
			b.WriteString(n.tok + "{" + env + "}")
			continue
		}
		b.WriteString(n.tok)
		for range k {
			a, next := arg(ns, i)
			b.WriteString("{" + canonOf(a) + "}")
			i = next
		}
	}
}
