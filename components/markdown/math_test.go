package markdown

import (
	"strings"
	"testing"
)

func inlineMath(t *testing.T, src string) string {
	t.Helper()
	rows := convertMathRows(src, false)
	if len(rows) != 1 {
		t.Fatalf("inline %q rows=%q", src, rows)
	}
	return rows[0]
}
func displayMath(t *testing.T, src string) []string {
	t.Helper()
	return convertMathRows(src, true)
}
func TestShouldMapSuperscriptsToUnicodeWhenMappable(t *testing.T) {
	if got := inlineMath(t, "E = mc^2"); got != "E = mc²" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, "x^{10}"); got != "x¹⁰" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, "e^{-x}"); got != "e⁻ˣ" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, "x^T"); got != "xᵀ" {
		t.Fatalf("got %q", got)
	}
}
func TestShouldMapSubscriptsToUnicodeWhenMappable(t *testing.T) {
	if got := inlineMath(t, "a_1 + a_2"); got != "a₁ + a₂" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, "x_{ij}"); got != "xᵢⱼ" {
		t.Fatalf("got %q", got)
	}
}
func TestShouldFallBackToParensWhenScriptHasNoUnicodeForm(t *testing.T) {
	if got := inlineMath(t, `x^{\alpha\beta}`); got != "x^(αβ)" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `x^\alpha`); got != "x^α" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, "a_q"); got != "a_q" {
		t.Fatalf("got %q", got)
	}
}
func TestShouldFallBackForWordlikeScriptsButKeepIndexlike(t *testing.T) {
	if got := inlineMath(t, `p_{\text{torso}}`); got != "p_(torso)" {
		t.Fatalf("wordlike got %q", got)
	}
	if got := inlineMath(t, "x_{max}"); got != "x_(max)" {
		t.Fatalf("wordlike got %q", got)
	}
	if got := inlineMath(t, "T_{i+1}"); got != "Tᵢ₊₁" {
		t.Fatalf("indexlike got %q", got)
	}
	if got := inlineMath(t, "n^{th}"); got != "nᵗʰ" {
		t.Fatalf("indexlike got %q", got)
	}
}
func TestShouldRenderBoxedContentWithoutFrame(t *testing.T) {
	if got := inlineMath(t, `\boxed{x = 1}`); got != "x = 1" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `\boxed{a - b}`); got != "a − b" {
		t.Fatalf("boxed math got %q", got)
	}
	if got := inlineMath(t, `\fbox{a-b}`); got != "a-b" {
		t.Fatalf("fbox text got %q", got)
	}
}
func TestShouldMapGreekAndRelations(t *testing.T) {
	if got := inlineMath(t, `\alpha + \beta = \Gamma`); got != "α + β = Γ" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `a \le b \ne c \times d`); got != "a ≤ b ≠ c × d" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `x \in A \cup B`); got != "x ∈ A ∪ B" {
		t.Fatalf("got %q", got)
	}
}
func TestShouldRenderFractionsAndRoots(t *testing.T) {
	if got := inlineMath(t, `\frac{1}{2}`); got != "½" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `\frac{a+b}{c}`); got != "(a+b)/c" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `\sqrt[3]{x}`); got != "∛x" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `\sqrt[n]{x}`); got != "ⁿ√x" {
		t.Fatalf("got %q", got)
	}
}
func TestShouldKeepHyphenInTextModeButMinusInMathMode(t *testing.T) {
	if got := inlineMath(t, `\text{x-ray}`); got != "x-ray" {
		t.Fatalf("text got %q", got)
	}
	if got := inlineMath(t, "a - b"); got != "a − b" {
		t.Fatalf("math got %q", got)
	}
	if got := inlineMath(t, `\text{if } x > 0`); got != "if x > 0" {
		t.Fatalf("got %q", got)
	}
}
func TestShouldMapSpecialAlphabetLetters(t *testing.T) {
	if got := inlineMath(t, `\mathbb{R}^n`); got != "ℝⁿ" {
		t.Fatalf("bb got %q", got)
	}
	if got := inlineMath(t, `\mathbb{N} \mathbb{Z} \mathbb{Q}`); got != "ℕ ℤ ℚ" {
		t.Fatalf("bb got %q", got)
	}
	if got := inlineMath(t, `\mathcal{L}`); got != "ℒ" {
		t.Fatalf("cal got %q", got)
	}
	if got := inlineMath(t, `\mathfrak{g}`); got != "𝔤" {
		t.Fatalf("frak got %q", got)
	}
	if got := inlineMath(t, `\mathbf{v}`); got != "𝐯" {
		t.Fatalf("bold got %q", got)
	}
}
func TestShouldApplyAccentsAsCombiningMarks(t *testing.T) {
	if got := inlineMath(t, `\hat{x}`); got != "x̂" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `\vec{v}`); got != "v⃗" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `\tilde\theta`); got != "θ̃" {
		t.Fatalf("got %q", got)
	}
}
func TestShouldNegateKnownRelationsWithNot(t *testing.T) {
	if got := inlineMath(t, `a \not= b`); got != "a ≠ b" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `a \not\in S`); got != "a ∉ S" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `a \not\sim b`); got != "a ≁ b" {
		t.Fatalf("got %q", got)
	}
}
func TestShouldRenderBinomialAndMod(t *testing.T) {
	if got := inlineMath(t, `\binom{n}{k}`); got != "C(n, k)" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `a \equiv b \pmod{m}`); got != "a ≡ b (mod m)" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `a \bmod b`); got != "a mod b" {
		t.Fatalf("got %q", got)
	}
}
func TestShouldRenderOversetAsBasePlusSuperscript(t *testing.T) {
	if got := inlineMath(t, `a \overset{!}{=} b`); got != "a = b" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `a \overset{n}{=} b`); got != "a =ⁿ b" {
		t.Fatalf("got %q", got)
	}
}
func TestShouldKeepUnknownCommandName(t *testing.T) {
	if got := inlineMath(t, `\foobar x`); got != "foobar x" {
		t.Fatalf("got %q", got)
	}
}
func TestShouldRenderEscapedLiterals(t *testing.T) {
	if got := inlineMath(t, `100\%`); got != "100%" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `\$5`); got != "$5" {
		t.Fatalf("got %q", got)
	}
}
func TestShouldPassOversizedSpanThroughRawWhenOverCap(t *testing.T) {
	src := strings.Repeat("x", maxMathSourceLen+1)
	if got := inlineMath(t, src); got != src {
		t.Fatalf("oversized not raw, len got=%d want=%d", len(got), len(src))
	}
}
func TestShouldNotPanicOnMalformedInput(t *testing.T) {
	inputs := []string{"", "{", "}", `\`, `\frac{a}`, `\frac`, `\sqrt[`, `\begin{aligned} x`, `\begin`, `\end{x}`, "^", "_", "^{", "a^", "{{{{{{", `\left`, `\not`, "$$$", "&&&&"}
	for _, src := range inputs {
		_ = convertMathRows(src, false)
		_ = convertMathRows(src, true)
	}
}
func TestShouldRenderPmatrixDisplayWithPaddedColumns(t *testing.T) {
	got := displayMath(t, `\begin{pmatrix} 1 & 22 \\ 333 & 4 \end{pmatrix}`)
	want := []string{"⎛1    22⎞", "⎝333  4⎠"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %q want %q", got, want)
	}
}
func TestShouldRenderBmatrixSingleRowFlat(t *testing.T) {
	got := displayMath(t, `\begin{bmatrix} a & b \end{bmatrix}`)
	if len(got) != 1 || got[0] != "[a  b]" {
		t.Fatalf("got %q", got)
	}
}
func TestShouldRenderVmatrixWithBars(t *testing.T) {
	got := displayMath(t, `\begin{vmatrix} a & b \\ c & d \end{vmatrix}`)
	want := []string{"│a  b│", "│c  d│"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %q want %q", got, want)
	}
}
func TestShouldAnchorMatrixOnMiddleRowInDisplay(t *testing.T) {
	got := displayMath(t, `A = \begin{pmatrix} 1 & 2 \\ 3 & 4 \end{pmatrix}`)
	want := []string{"A = ⎛1  2⎞", "    ⎝3  4⎠"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %q want %q", got, want)
	}
}
func TestShouldAnchorThreeRowMatrixOnMiddleRow(t *testing.T) {
	got := displayMath(t, `v = \begin{pmatrix} 1 \\ 2 \\ 3 \end{pmatrix} x`)
	want := []string{"    ⎛1⎞", "v = ⎜2⎟ x", "    ⎝3⎠"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %q want %q", got, want)
	}
}
func TestShouldRenderCasesWithBraceColumn(t *testing.T) {
	got := displayMath(t, `f(x) = \begin{cases} x & x > 0 \\ 0 & \text{otherwise} \end{cases}`)
	if len(got) != 2 {
		t.Fatalf("got %q", got)
	}
	if !strings.HasPrefix(got[0], "f(x) = ⎧ x") {
		t.Fatalf("first %q", got[0])
	}
	if !strings.HasPrefix(strings.TrimLeft(got[1], " "), "⎩ 0") {
		t.Fatalf("second %q", got[1])
	}
}
func TestShouldStripAlignedMarkersInDisplay(t *testing.T) {
	got := displayMath(t, `\begin{aligned} x &= y + 1 \\ y &= 2 \end{aligned}`)
	want := []string{"x = y + 1", "y = 2"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %q want %q", got, want)
	}
}
func TestShouldRenderInlineMatrixFlat(t *testing.T) {
	if got := inlineMath(t, `\begin{pmatrix} 1 & 2 \\ 3 & 4 \end{pmatrix}`); got != "(1  2; 3  4)" {
		t.Fatalf("got %q", got)
	}
	if got := inlineMath(t, `\begin{cases} x & x > 0 \\ 0 & e \end{cases}`); got != "{x  x > 0; 0  e}" {
		t.Fatalf("got %q", got)
	}
}
func TestShouldRenderUnknownEnvironmentAsRows(t *testing.T) {
	got := displayMath(t, `\begin{foo} a \\ b \end{foo}`)
	want := []string{"a", "b"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %q want %q", got, want)
	}
}
func TestShouldResolveNestedEnvironmentEnd(t *testing.T) {
	got := displayMath(t, `\begin{aligned} A &= \begin{pmatrix} 1 \end{pmatrix} \\ B &= 2 \end{aligned}`)
	want := []string{"A = (1)", "B = 2"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestShouldConvertMtpLossEquationWhenRenderedInline(t *testing.T) {
	src := `\boxed{
\mathcal{L}_{\text{MTP}}
=
\sum_{i=0}^{2}
\gamma^{i}\,
\mathbb{E}_{\text{positions, mask}}
\Big[
\mathrm{KL}\big(
  \mathrm{softmax}(z_{\text{torso}}^{(s_i)})
  \;\big\|\;
  \mathrm{softmax}(z_{\text{draft}}^{(i)})
\big)
\Big]
}`
	got := inlineMath(t, src)
	for _, want := range []string{"ℒ_(MTP)", "∑ᵢ₌₀²", "𝔼_(positions, mask)", "softmax(z_(torso)", "‖"} {
		if !strings.Contains(got, want) {
			t.Fatalf("got %q, want substring %q", got, want)
		}
	}
	if strings.Contains(got, "boxed") {
		t.Fatalf("got %q, boxed leaked as bare name", got)
	}
	if strings.Contains(got, "\\") {
		t.Fatalf("got %q, backslash leaked", got)
	}
}
func TestShouldShareRowsForTwoMatricesOnOneLineWhenDisplay(t *testing.T) {
	got := displayMath(t, `\begin{pmatrix} 1 \\ 2 \end{pmatrix} + \begin{pmatrix} 3 \\ 4 \end{pmatrix}`)
	want := []string{"⎛1⎞ + ⎛3⎞", "⎝2⎠   ⎝4⎠"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %q want %q", got, want)
	}
}
