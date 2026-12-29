package components

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit/components/markdown"
	"github.com/bluespada/ranch/pkg/rentest"
)

const markdownSample = "# Title\n\nHello **world** with `code`.\n\n- one\n- two\n"

func TestMarkdownRendersStyledContent(t *testing.T) {
	doc := &Markdown{Content: markdownSample}
	h := rentest.Render(t, doc.Static(60), rentest.Size{Width: 60, Height: 10})
	defer h.Close()
	text := h.Text()
	for _, want := range []string{"Title", "Hello world with code.", "one", "two"} {
		if !strings.Contains(text, want) {
			t.Fatalf("screen = %q, want %q", text, want)
		}
	}
	if strings.Contains(text, "**") || strings.Contains(text, "#") {
		t.Fatalf("screen = %q, want markdown markup removed", text)
	}
}

func TestMarkdownStreamsProgressively(t *testing.T) {
	doc := Markdown{Content: markdownSample}
	first := rentest.Render(t, doc.Frame(60, 0, 45), rentest.Size{Width: 60, Height: 10})
	defer first.Close()
	last := rentest.Render(t, doc.Frame(60, doc.StreamMs(45), 45), rentest.Size{Width: 60, Height: 10})
	defer last.Close()
	if first.Text() == last.Text() {
		t.Fatalf("first frame = %q, want a partial stream before the last frame", first.Text())
	}
	if !strings.Contains(last.Text(), "two") {
		t.Fatalf("last frame = %q, want the whole document", last.Text())
	}
}

func TestMarkdownMeasureGrowsWithTheStream(t *testing.T) {
	doc := Markdown{Content: markdownSample}
	c := ranch.Constraints{MaxWidth: 60, MaxHeight: 20}
	first := doc.Frame(60, 0, 45).Measure(c)
	last := doc.Frame(60, doc.StreamMs(45), 45).Measure(c)
	if first.Height >= last.Height {
		t.Fatalf("first height = %d, last = %d, want the block to grow with the stream", first.Height, last.Height)
	}
	if last.Width == 0 {
		t.Fatal("last frame measured zero width")
	}
}

func TestMarkdownStreamMsCoversTheSettleWindow(t *testing.T) {
	doc := Markdown{Content: markdownSample}
	runes := doc.renderedRunes()
	if got, want := doc.StreamMs(45), (runes+DefaultWindow)*1000/45; got != want {
		t.Fatalf("StreamMs(45) = %d, want %d", got, want)
	}
}

func TestMarkdownStaticKeepsTheWholeDocument(t *testing.T) {
	settled := (&Markdown{Content: markdownSample}).Static(60)
	streaming := (&Markdown{Content: markdownSample}).Frame(60, 0, 45)
	box, ok := settled.(ranch.Box)
	if !ok {
		t.Fatalf("Static() = %T, want a column box", settled)
	}
	start, ok := streaming.(ranch.Box)
	if !ok {
		t.Fatalf("streaming Frame() = %T, want a column box", streaming)
	}
	if len(box.Children) <= len(start.Children) {
		t.Fatalf("static lines = %d, first frame lines = %d, want the whole document", len(box.Children), len(start.Children))
	}
}

func TestMarkdownPushMatchesContentRender(t *testing.T) {
	chunks := &Markdown{}
	chunks.Push("# Title\n\n")
	chunks.Push("Hello **world** with `code`.\n\n- one\n- two\n")
	whole := &Markdown{Content: markdownSample}
	if got, want := renderElement(t, chunks.Static(60)), renderElement(t, whole.Static(60)); got != want {
		t.Fatalf("pushed render = %q, want %q", got, want)
	}
}

type markdownApp struct {
	md *Markdown
}

func (a markdownApp) Render() ranch.Element {
	return a.md.Static(60)
}

func TestMarkdownPushFromWorkerRenders(t *testing.T) {
	md := &Markdown{}
	h := rentest.Render(t, markdownApp{md: md}, rentest.Size{Width: 60, Height: 10})
	defer h.Close()
	ranch.Go(func() { md.Push("# Streamed\n\nHello **world**.\n") })
	if !h.WaitFor(func() bool { return strings.Contains(h.Text(), "Hello world.") }) {
		t.Fatalf("screen = %q, want the pushed document", h.Text())
	}
}

func TestMarkdownEffectSkipsFixedStructure(t *testing.T) {
	palette := markdown.Palette{
		Text:            ranch.ColorHex("FFFFFF"),
		CodeBlockBorder: ranch.ColorHex("FF0000"),
	}
	doc := &Markdown{
		Content: "| a |\n|---|\n| 1 |\n",
		Style:   MarkdownStyle{Palette: palette, Background: ranch.ColorHex("000000")},
	}
	rendered := doc.ensure(40)
	var checked bool
	for tMs := 0; tMs < 20*DefaultFrameMs; tMs += DefaultFrameMs {
		lines := doc.visibleLinesAt(rendered, float64(tMs), 45)
		if len(lines) == 0 {
			continue
		}
		for i, line := range lines {
			if !rendered.isStatic(i) {
				continue
			}
			want := spansOf(cellsOf(rendered.spans[i]))
			if len(line) != len(want) {
				t.Fatalf("static line %d spans = %v, want unchanged %v", i, line, want)
			}
			for j := range line {
				if line[j] != want[j] {
					t.Fatalf("static span %d,%d = %+v, want unchanged %+v", i, j, line[j], want[j])
				}
			}
			checked = true
		}
		if checked {
			break
		}
	}
	if !checked {
		t.Fatal("no static table cell arrived in the early frames")
	}
}
