package markdown

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	"github.com/charmbracelet/x/ansi"
)

func TestRenderBasicMarkdown(t *testing.T) {
	r, err := New(StyleBagFromPalette(Palette{}), MermaidOff, false)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	out := r.RenderOutput("# Title\n\nHello **world** and `code`.\n\n- one\n- two\n", 60)
	text := strings.Join(out.Plain, "\n")
	for _, want := range []string{"Title", "Hello world and code.", "one", "two"} {
		if !strings.Contains(text, want) {
			t.Fatalf("plain = %q, want it to contain %q", text, want)
		}
	}
	if strings.Contains(text, "**") || strings.Contains(text, "`") {
		t.Fatalf("plain = %q, want markup removed", text)
	}
}

func TestRenderCodeFenceHighlights(t *testing.T) {
	r, err := New(StyleBagFromPalette(Palette{Syntax: SyntaxPalette{Keyword: ranch.ColorHex("#FF0000")}}), MermaidOff, false)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	out := r.RenderOutput("```go\nfunc main() {}\n```\n", 60)
	joined := strings.Join(out.Lines, "\n")
	if !strings.Contains(joined, "\x1b[") {
		t.Fatalf("lines = %q, want styled output", joined)
	}
	if len(out.Blocks) != 1 || !strings.Contains(out.Blocks[0].Body, "func main()") {
		t.Fatalf("blocks = %+v, want one code block", out.Blocks)
	}
}

func TestRenderWrapsToWidth(t *testing.T) {
	r, err := New(StyleBagFromPalette(Palette{}), MermaidOff, false)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	out := r.RenderOutput(strings.Repeat("word ", 20), 30)
	for _, line := range out.Plain {
		if ansi.StringWidth(line) > 30 {
			t.Fatalf("line %q wider than 30", line)
		}
	}
}

func TestStaticLinesMarkTablesAndDiagrams(t *testing.T) {
	r, err := New(StyleBagFromPalette(Palette{}), MermaidOff, false)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	src := "intro text\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\noutro text\n"
	out := r.RenderOutput(src, 40)
	var staticCount int
	for _, s := range out.Static {
		if s {
			staticCount++
		}
	}
	if staticCount != 5 {
		t.Fatalf("static lines = %d, want the 5 table lines: %q", staticCount, out.Plain)
	}
	if len(out.Static) != len(out.Lines) {
		t.Fatalf("static flags = %d, want one per line (%d)", len(out.Static), len(out.Lines))
	}
	if out.Static[0] {
		t.Fatalf("first line %q marked static, want plain text animated", out.Plain[0])
	}
}
