package markdown

import (
	"strings"
	"testing"
)

func TestResetClearsRenderedCache(t *testing.T) {
	r, err := New(StyleBagFromPalette(Palette{}), MermaidOff, false)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if got := len(r.RenderOutput("# Title\n\nHello.\n", 60).Lines); got != 3 {
		t.Fatalf("first render lines = %d, want 3", got)
	}
	r.Reset()
	if got := len(r.RenderOutput("# Title\n\nHello.\n", 60).Lines); got != 3 {
		t.Fatalf("after Reset lines = %d, want the document rendered again", got)
	}
}

func TestStreamedBoundIsReported(t *testing.T) {
	r, err := New(StyleBagFromPalette(Palette{}), MermaidOff, false)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	out := r.RenderOutput("# Title\n\nHello.\n\n", 60)
	if out.Bound == 0 {
		t.Fatalf("Bound = 0, want the closed block boundary reported")
	}
}

func TestChunkedStreamMatchesOneShot(t *testing.T) {
	doc := "# Title\n\nHello **world**.\n\n- one\n- two\n\n```go\nfunc main() {}\n```\n\nfinal para.\n"
	one, err := New(StyleBagFromPalette(Palette{}), MermaidOff, false)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	want := one.RenderOutput(doc, 40)
	r, err := New(StyleBagFromPalette(Palette{}), MermaidOff, false)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	var last Output
	for i := 0; i < len(doc); i += 7 {
		last = r.PushAndRender(doc[i:min(i+7, len(doc))], 40)
	}
	if strings.Join(last.Lines, "\n") != strings.Join(want.Lines, "\n") {
		t.Fatalf("chunked lines = %q, want %q", last.Plain, want.Plain)
	}
}

func TestStableGrowsAcrossDeltas(t *testing.T) {
	r, err := New(StyleBagFromPalette(Palette{}), MermaidOff, false)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	first := r.PushAndRender("# Title\n\n", 60)
	if first.Stable != 1 {
		t.Fatalf("Stable after closed heading = %d, want 1", first.Stable)
	}
	second := r.PushAndRender("Hello.\n\n", 60)
	if second.Stable <= first.Stable {
		t.Fatalf("Stable after second block = %d, want it above %d", second.Stable, first.Stable)
	}
}
