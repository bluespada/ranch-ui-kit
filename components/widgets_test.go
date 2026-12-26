package components

import (
	"strings"
	"testing"
	"time"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

func renderWidget(t *testing.T, element ranch.Element, width, height int) *rentest.Handle {
	t.Helper()
	h := rentest.Render(t, element, rentest.Size{Width: width, Height: height})
	t.Cleanup(h.Close)
	return h
}

func TestSpinnerShowsLabelAndSettles(t *testing.T) {
	running := renderWidget(t, Spinner{Label: "working"}, 30, 4)
	if !running.WaitText("working") {
		t.Fatalf("screen = %q, want the spinner label", running.Text())
	}
	done := renderWidget(t, Spinner{Label: "done", Finished: true}, 30, 4)
	if !done.WaitText("✓") || !done.WaitText("done") {
		t.Fatalf("screen = %q, want the settled check and label", done.Text())
	}
}

func TestBadgeDrawsLabel(t *testing.T) {
	h := renderWidget(t, Badge{Text: "ready"}, 20, 3)
	if !h.WaitText("ready") {
		t.Fatalf("screen = %q, want the badge label", h.Text())
	}
}

func TestProgressDrawsFillAndLabel(t *testing.T) {
	h := renderWidget(t, Progress{Value: 0.5, Width: 10, Label: true}, 30, 3)
	if !h.WaitText("█████░░░░░") {
		t.Fatalf("screen = %q, want a half-filled bar", h.Text())
	}
	if !h.WaitText("50%") {
		t.Fatalf("screen = %q, want the percentage label", h.Text())
	}
}

func TestCollapsibleShowsContentOnlyWhenOpen(t *testing.T) {
	content := ranch.Text{Child: "hidden body"}
	closed := renderWidget(t, Collapsible{Title: "Details", Content: content}, 30, 4)
	if !closed.WaitText("▸ Details") {
		t.Fatalf("screen = %q, want the collapsed header", closed.Text())
	}
	if strings.Contains(closed.Text(), "hidden body") {
		t.Fatalf("screen = %q, want no content while collapsed", closed.Text())
	}
	open := renderWidget(t, Collapsible{Title: "Details", Content: content, Open: true}, 30, 4)
	if !open.WaitText("▾ Details") || !open.WaitText("hidden body") {
		t.Fatalf("screen = %q, want the open header and content", open.Text())
	}
}

func TestCodeBlockHighlightsCode(t *testing.T) {
	h := renderWidget(t, CodeBlock{Lang: "go", Code: "func main() {}"}, 40, 4)
	if !h.WaitText("func main() {}") {
		t.Fatalf("screen = %q, want the code text", h.Text())
	}
	time.Sleep(100 * time.Millisecond)
	before := h.Frames()
	time.Sleep(100 * time.Millisecond)
	if after := h.Frames(); after != before {
		t.Fatalf("frames grew from %d to %d, want the cached code block idle", before, after)
	}
}

func TestDiffDrawsEveryLine(t *testing.T) {
	diff := "@@ -1,2 +1,2 @@\n-old line\n+new line\n context\n"
	h := renderWidget(t, Diff{Content: diff}, 40, 8)
	for _, want := range []string{"@@ -1,2 +1,2 @@", "-old line", "+new line", " context"} {
		if !h.WaitText(want) {
			t.Fatalf("screen = %q, want %q", h.Text(), want)
		}
	}
}

func TestToolCallShowsResultWhenDone(t *testing.T) {
	running := renderWidget(t, ToolCall{Name: "grep", Args: "pattern", Running: true}, 50, 4)
	if !running.WaitText("grep") || !running.WaitText("pattern") || !running.WaitText("running") {
		t.Fatalf("screen = %q, want the running tool row", running.Text())
	}
	done := renderWidget(t, ToolCall{Name: "grep", Args: "pattern", Result: "3 matches"}, 50, 6)
	if !done.WaitText("✓ done") || !done.WaitText("→ 3 matches") {
		t.Fatalf("screen = %q, want the done suffix and result", done.Text())
	}
}

func TestEmptyStateAndPanel(t *testing.T) {
	empty := renderWidget(t, EmptyState{Glyph: "∅", Title: "Nothing here", Hint: "pick a file"}, 40, 6)
	for _, want := range []string{"∅", "Nothing here", "pick a file"} {
		if !empty.WaitText(want) {
			t.Fatalf("screen = %q, want %q", empty.Text(), want)
		}
	}
	panel := renderWidget(t, Panel{Title: "Output", Content: ranch.Text{Child: "body"}}, 40, 6)
	for _, want := range []string{"Output", "body"} {
		if !panel.WaitText(want) {
			t.Fatalf("screen = %q, want %q", panel.Text(), want)
		}
	}
}
