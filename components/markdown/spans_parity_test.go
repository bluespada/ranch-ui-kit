package markdown

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
)

func TestOutputSpansCarryInlineStyle(t *testing.T) {
	codeColor := ranch.ColorHex("00FF00")
	textColor := ranch.ColorHex("FFFFFF")
	palette := Palette{Code: codeColor, Text: textColor}
	r, err := New(StyleBagFromPalette(palette), MermaidOff, true)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	out := r.RenderOutput("Run `go` and [docs](https://example.com)\n", 60)
	if len(out.Spans) != len(out.Lines) {
		t.Fatalf("spans lines = %d, want %d", len(out.Spans), len(out.Lines))
	}
	var code, plain strings.Builder
	var link string
	for _, span := range out.Spans[0] {
		if span.Text == "go" {
			code.WriteString(span.Text)
			if span.Style.Color != codeColor || !span.Style.Bold {
				t.Fatalf("code span style = %+v, want color %v bold", span.Style, codeColor)
			}
			continue
		}
		if span.Style.Link != "" {
			link = span.Style.Link
			continue
		}
		if span.Style.Color != textColor {
			t.Fatalf("plain span %q style = %+v, want color %v", span.Text, span.Style, textColor)
		}
		plain.WriteString(span.Text)
	}
	if code.String() != "go" {
		t.Fatalf("code span text = %q, want %q", code.String(), "go")
	}
	if !strings.Contains(plain.String(), "Run ") {
		t.Fatalf("plain span text = %q, want the unstyled prose", plain.String())
	}
	if link != "https://example.com" {
		t.Fatalf("link span = %q, want the OSC 8 target", link)
	}
}

func TestOutputSpansFollowFrozenAppend(t *testing.T) {
	r, err := New(StyleBagFromPalette(Palette{}), MermaidOff, false)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	r.PushAndRender("first paragraph\n\n", 80)
	out := r.PushAndRender("second paragraph\n\n", 80)
	if len(out.Spans) != len(out.Lines) {
		t.Fatalf("spans lines = %d, want %d", len(out.Spans), len(out.Lines))
	}
	var joined strings.Builder
	for _, line := range out.Spans {
		for _, span := range line {
			joined.WriteString(span.Text)
		}
		joined.WriteString("\n")
	}
	for _, want := range []string{"first paragraph", "second paragraph"} {
		if !strings.Contains(joined.String(), want) {
			t.Fatalf("joined spans = %q, want %q", joined.String(), want)
		}
	}
}
