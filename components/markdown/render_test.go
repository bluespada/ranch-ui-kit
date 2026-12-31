package markdown

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
)

func testRenderer(t *testing.T, p Palette, osc8 bool) *Renderer {
	t.Helper()
	r, err := New(StyleBagFromPalette(p), MermaidOff, osc8)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return r
}

func TestRenderTableCarriesBorderAndCellStyles(t *testing.T) {
	border := ranch.ColorHex("FF0000")
	text := ranch.ColorHex("FFFFFF")
	r := testRenderer(t, Palette{CodeBlockBorder: border, Text: text}, false)
	out := r.RenderOutput("| a | b |\n|---|---|\n| 1 | 2 |\n", 40)
	var sawBorder, sawCell bool
	for _, line := range out.Spans {
		for _, span := range line {
			if strings.ContainsAny(span.Text, "┌┬┐├┼┤└┴┘│─") {
				if span.Style.Color != border {
					t.Fatalf("border span %q style = %+v, want color %v", span.Text, span.Style, border)
				}
				sawBorder = true
			}
			if strings.TrimSpace(span.Text) == "a" {
				if span.Style.Color != text {
					t.Fatalf("cell span %q style = %+v, want color %v", span.Text, span.Style, text)
				}
				sawCell = true
			}
		}
	}
	if !sawBorder {
		t.Fatalf("lines = %q, want a border span", out.Plain)
	}
	if !sawCell {
		t.Fatalf("lines = %q, want a cell text span", out.Plain)
	}
}

func TestRenderWrappedCodeKeepsCodeColorOnEveryLine(t *testing.T) {
	codeColor := ranch.ColorHex("00FF00")
	r := testRenderer(t, Palette{Code: codeColor, Text: ranch.ColorHex("FFFFFF")}, false)
	out := r.RenderOutput("`aaaa bbbb cccc dddd eeee`\n", 10)
	if len(out.Spans) < 2 {
		t.Fatalf("lines = %q, want the code span wrapped across lines", out.Plain)
	}
	for i, line := range out.Spans {
		sawCode := false
		for _, span := range line {
			if span.Text == "" {
				continue
			}
			if span.Style.Color != codeColor {
				t.Fatalf("line %d span %q style = %+v, want code color %v", i, span.Text, span.Style, codeColor)
			}
			sawCode = true
		}
		if !sawCode {
			t.Fatalf("line %d has no styled span", i)
		}
	}
}

func TestRenderCodeFenceSpansCarryKeywordColor(t *testing.T) {
	keyword := ranch.ColorHex("FF0000")
	r := testRenderer(t, Palette{Syntax: SyntaxPalette{Keyword: keyword}}, false)
	out := r.RenderOutput("```go\nfunc main() {}\n```\n", 60)
	var sawKeyword bool
	for _, line := range out.Spans {
		for _, span := range line {
			if strings.TrimSpace(span.Text) == "func" {
				if span.Style.Color != keyword {
					t.Fatalf("keyword span %q style = %+v, want color %v", span.Text, span.Style, keyword)
				}
				sawKeyword = true
			}
		}
	}
	if !sawKeyword {
		t.Fatalf("plain = %q, want a highlighted func keyword span", out.Plain)
	}
}

func TestRenderBlockquoteAndListPrefixes(t *testing.T) {
	quoteBar := ranch.ColorHex("AA0000")
	bullet := ranch.ColorHex("00AA00")
	r := testRenderer(t, Palette{QuoteBorder: quoteBar, ListBullet: bullet, Text: ranch.ColorHex("FFFFFF")}, false)
	out := r.RenderOutput("> quoted\n\n- one\n- two\n", 40)
	joined := strings.Join(out.Plain, "\n")
	for _, want := range []string{"│ quoted", "• one", "• two"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("plain = %q, want %q", joined, want)
		}
	}
	var sawBar, sawBullet bool
	for _, line := range out.Spans {
		for _, span := range line {
			if strings.TrimSpace(span.Text) == "│" && span.Style.Color == quoteBar {
				sawBar = true
			}
			if span.Text == "• " && span.Style.Color == bullet {
				sawBullet = true
			}
		}
	}
	if !sawBar {
		t.Fatalf("spans = %+v, want the quote bar in quoteBar color", out.Spans)
	}
	if !sawBullet {
		t.Fatalf("spans = %+v, want the bullet in listBullet color", out.Spans)
	}
}

func TestRenderTaskListBoxes(t *testing.T) {
	r := testRenderer(t, Palette{}, false)
	out := r.RenderOutput("- [x] done\n- [ ] todo\n", 40)
	joined := strings.Join(out.Plain, "\n")
	for _, want := range []string{"[x] done", "[ ] todo"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("plain = %q, want %q", joined, want)
		}
	}
}

func TestRenderTableWrapsWithinWidth(t *testing.T) {
	r := testRenderer(t, Palette{}, false)
	out := r.RenderOutput("| a very long cell text that wraps | b |\n|---|---|\n| 1 | 2 |\n", 30)
	for _, line := range out.Plain {
		if visibleWidth(line) > 30 {
			t.Fatalf("line %q width = %d, want at most 30", line, visibleWidth(line))
		}
	}
}

func TestTruncateStyledLineCutsAtWidthWithEllipsis(t *testing.T) {
	cell := plainStyledLine("abcdefgh", styleRun{})
	got := truncateStyledLine(cell, 5, styleRun{})
	if got.plain != "abcd…" {
		t.Fatalf("truncated plain = %q, want %q", got.plain, "abcd…")
	}
	if got.width() != 5 {
		t.Fatalf("truncated width = %d, want 5", got.width())
	}
}

func TestRenderWrappedLinkKeepsLinkOnEveryLine(t *testing.T) {
	r := testRenderer(t, Palette{}, true)
	out := r.RenderOutput("[alpha beta gamma delta](https://example.com)\n", 12)
	if len(out.Spans) < 2 {
		t.Fatalf("lines = %q, want the link wrapped across lines", out.Plain)
	}
	for i, line := range out.Spans {
		for _, span := range line {
			if strings.TrimSpace(span.Text) == "" {
				continue
			}
			if span.Style.Link != "https://example.com" {
				t.Fatalf("line %d span %q link = %q, want the wrapped link target", i, span.Text, span.Style.Link)
			}
		}
	}
}

func TestRenderInlineMathSpan(t *testing.T) {
	r := testRenderer(t, Palette{}, false)
	out := r.RenderOutput("value $x^2$ end\n", 40)
	if got := strings.Join(out.Plain, "\n"); !strings.Contains(got, "x\u00b2") {
		t.Fatalf("plain = %q, want the math rendered", got)
	}
}

func TestRenderMermaidFenceCarriesDiagramStyles(t *testing.T) {
	border := ranch.ColorHex("FF0000")
	node := ranch.ColorHex("00FF00")
	r, err := New(StyleBagFromPalette(Palette{Rule: border, Text: node}), MermaidFinal, false)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	out := r.RenderOutput("```mermaid\nflowchart LR\n    A[Input] --> B[Parse]\n```\n", 80)
	var sawBorder, sawNode bool
	for _, line := range out.Spans {
		for _, span := range line {
			if strings.Contains(span.Text, "\x1b") {
				t.Fatalf("span text %q carries an escape sequence", span.Text)
			}
			if span.Style.Color == border && strings.ContainsAny(span.Text, "┌┐└┘─│╭╮╰╯") {
				sawBorder = true
			}
			if span.Style.Color == node && strings.Contains(span.Text, "Input") {
				sawNode = true
			}
		}
	}
	if !sawBorder {
		t.Fatalf("plain = %q, want a border-styled diagram span", out.Plain)
	}
	if !sawNode {
		t.Fatalf("plain = %q, want a node-text-styled diagram span", out.Plain)
	}
}

const mdTableSrc = "| a | b |\n|---|---|\n| 1 | 2 |\n| 3 | 4 |\n"

func styledTable(t *testing.T, s TableStyle) []string {
	t.Helper()
	r := testRenderer(t, Palette{}, false).SetTableStyle(s)
	return r.RenderOutput(mdTableSrc, 40).Plain
}

func TestTableVariantGlyphs(t *testing.T) {
	cases := []struct {
		name string
		s    TableStyle
		want []string
	}{
		{"box", TableStyle{}, []string{"┌───┬───┐", "├───┼───┤", "└───┴───┘"}},
		{"ascii", TableStyle{Borders: TableASCII}, []string{"+---+---+", "| a | b |"}},
		{"double", TableStyle{Borders: TableDouble}, []string{"╔═══╦═══╗", "╠═══╬═══╣", "╚═══╩═══╝"}},
		{"rounded", TableStyle{Borders: TableRounded}, []string{"╭───┬───╮", "╰───┴───╯"}},
		{"partial-custom", TableStyle{Borders: TableBorders{TopLeft: 'X'}}, []string{"X───┬───┐"}},
	}
	for _, c := range cases {
		lines := styledTable(t, c.s)
		joined := strings.Join(lines, "\n")
		t.Run(c.name, func(t *testing.T) {
			for _, w := range c.want {
				if len(c.want) == 1 {
					if !strings.Contains(joined, w) {
						t.Fatalf("plain = %q, want %q", lines, w)
					}
					return
				}
				if !strings.Contains(joined, w) {
					t.Fatalf("plain = %q, want %q", lines, w)
				}
			}
		})
	}
}

func TestTableStyleOptions(t *testing.T) {
	plain := styledTable(t, TableStyle{Padding: 2})
	if got := visibleWidth(plain[0]); got != 13 {
		t.Fatalf("padding 2 top width = %d, want 13: %q", got, plain[0])
	}
	if !strings.Contains(plain[1], "  a  ") {
		t.Fatalf("padded header = %q, want two-space cell padding", plain[1])
	}
	noDiv := styledTable(t, TableStyle{HideRowDividers: true})
	dividers := 0
	for _, l := range noDiv {
		if strings.HasPrefix(l, "├") {
			dividers++
		}
	}
	if len(noDiv) != 6 || dividers != 1 {
		t.Fatalf("no-divider lines = %d (%q), want 6 lines with only the header divider", len(noDiv), noDiv)
	}
	filled := styledTable(t, TableStyle{FillWidth: true})
	if got := visibleWidth(filled[0]); got != 40 {
		t.Fatalf("fill top width = %d, want 40: %q", got, filled[0])
	}
	natural := styledTable(t, TableStyle{})
	if got := visibleWidth(natural[0]); got != 9 {
		t.Fatalf("natural top width = %d, want 9: %q", got, natural[0])
	}
	capped := testRenderer(t, Palette{}, false).SetTableStyle(TableStyle{MaxWidth: 12}).
		RenderOutput("| a very long cell text | b |\n|---|---|\n| 1 | 2 |\n", 40).Plain
	for _, l := range capped {
		if visibleWidth(l) > 12 {
			t.Fatalf("capped line %q width %d > 12", l, visibleWidth(l))
		}
	}
}

func TestTableBorderColorOverride(t *testing.T) {
	red := ranch.ColorHex("FF0000")
	r := testRenderer(t, Palette{CodeBlockBorder: ranch.ColorHex("00FF00")}, false).
		SetTableStyle(TableStyle{BorderColor: red})
	out := r.RenderOutput(mdTableSrc, 40)
	saw := false
	for _, line := range out.Spans {
		for _, span := range line {
			if strings.ContainsAny(span.Text, "┌┬┐") {
				if span.Style.Color != red {
					t.Fatalf("border span %q color = %+v, want red override", span.Text, span.Style.Color)
				}
				saw = true
			}
		}
	}
	if !saw {
		t.Fatalf("plain = %q, want a border span", out.Plain)
	}
}

func TestStreamedTableStaysGridAndWidthMonotonic(t *testing.T) {
	r := testRenderer(t, Palette{}, false)
	chunks := []string{"| a | b |\n", "|---|---|\n", "| 1 |", " 2 |\n", "| 3 | 4 |\n"}
	prevWidth := 0
	for i, chunk := range chunks {
		out := r.PushAndRender(chunk, 40)
		joined := strings.Join(out.Plain, "\n")
		if i >= 1 && !strings.Contains(joined, "┌") {
			t.Fatalf("chunk %d: plain = %q, want a drawn table from the first complete grid", i, out.Plain)
		}
		for _, l := range out.Plain {
			if w := visibleWidth(l); w < prevWidth && strings.Contains(l, "│") {
				// border lines only: content lines share the same grid
				if strings.ContainsAny(l, "┌┬┐├┼┤└┴┘│─") && w < prevWidth {
					t.Fatalf("chunk %d: table width shrank %d -> %d: %q", i, prevWidth, w, out.Plain)
				}
			}
		}
		if len(out.Plain) > 0 {
			w := visibleWidth(out.Plain[0])
			if w < prevWidth {
				t.Fatalf("chunk %d: top width shrank %d -> %d", i, prevWidth, w)
			}
			prevWidth = w
		}
	}
}
