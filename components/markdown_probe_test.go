package components

import (
	"math"
	"strings"
	"testing"

	"github.com/bluespada/ranch"
	md "github.com/bluespada/ranch-ui-kit/components/markdown"
)

// Probe 1: buildDoc snapshot must be independent of the renderer's arena.
// The renderer reuses one spanArena across renders (see project) and
// truncates it to the frozen-head span count before appending a tail.
// Render unrelated text through the SAME renderer, then check the first
// snapshot built from its first Output.
func TestProbeBuildDocAliasing(t *testing.T) {
	r, err := md.New(md.StyleBag{}, md.MermaidOff, false)
	if err != nil {
		t.Fatal(err)
	}
	out1 := r.RenderOutput("alpha\n", 80)
	doc := buildDoc(out1)
	if len(doc.spans) == 0 || len(doc.spans[0]) == 0 {
		t.Fatalf("doc spans empty: %v", doc.spans)
	}
	orig := doc.spans[0][0].Text
	origCount := doc.textCount[0]
	t.Logf("snapshot line0 span0=%q textCount=%d totalAnim=%d", orig, origCount, doc.totalAnim)

	// Second, unrelated render through the same renderer: this is the
	// path PushAndRender/RenderOutput(stream) takes per delta.
	_ = r.RenderOutput("zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz\n\nsecond line here\n", 80)

	after := doc.spans[0][0].Text
	t.Logf("after 2nd render snapshot line0 span0=%q (want %q)", after, orig)
	if after != orig {
		t.Errorf("BUG: snapshot span mutated by later render: before=%q after=%q", orig, after)
	}
	// Independent check: totalAnim/textCount were computed from the first
	// text; count runes still present in the snapshot's first line.
	n := 0
	for _, sp := range doc.spans[0] {
		n += len([]rune(sp.Text))
	}
	t.Logf("snapshot line0 now has %d runes, doc.textCount[0]=%d", n, origCount)
	if n != origCount {
		t.Logf("note: rune count drifted from textCount (mask mismatch class)")
	}
}

// Probe 1b: does a snapshot's text change when the SAME renderer streams
// (PushAndRender) rather than whole-document RenderOutput?
func TestProbeBuildDocAliasingStream(t *testing.T) {
	r, err := md.New(md.StyleBag{}, md.MermaidOff, false)
	if err != nil {
		t.Fatal(err)
	}
	out1 := r.PushAndRender("alpha beta\n", 80)
	doc := buildDoc(out1)
	orig := ""
	if len(doc.spans) > 0 && len(doc.spans[0]) > 0 {
		orig = doc.spans[0][0].Text
	}
	t.Logf("stream snapshot line0 span0=%q textCount=%d", orig, doc.textCount[0])
	_ = r.PushAndRender("gamma delta epsilon zeta\n", 80)
	after := ""
	if len(doc.spans) > 0 && len(doc.spans[0]) > 0 {
		after = doc.spans[0][0].Text
	}
	t.Logf("after stream delta snapshot line0 span0=%q", after)
	if after != orig {
		t.Errorf("BUG(stream): snapshot mutated: before=%q after=%q", orig, after)
	}
}

// Probe 2: speed==0 through public entry points.
// Documented contract in text.go/markdown.go: zero speed is handled by
// defaults at the Speed()/SpeedsOrDefault layer, but Frame(tMs, speed)
// takes a raw speed. Probe what actually happens.
func TestProbeSpeedZero(t *testing.T) {
	st := stream{speed: 0, window: 16, total: 10, tMs: 100000}
	t.Logf("arrivalMs(1)=%v windowMs=%v streamEndMs=%v shown=%d",
		st.arrivalMs(1), st.windowMs(), st.streamEndMs(), st.shown())
	if math.IsInf(st.windowMs(), 1) {
		t.Logf("windowMs is +Inf at speed 0")
	}
	lvl := st.opacityLevel(0)
	gi := st.glitchIntensity(0)
	t.Logf("opacityLevel(0)=%d glitchIntensity(0)=%v at tMs=100000 speed=0", lvl, gi)
	if lvl != fadeLevels {
		t.Errorf("BUG: rune 0 never settles at speed 0: opacityLevel=%d want %d", lvl, fadeLevels)
	}
	if gi != 0 {
		t.Errorf("BUG: glitchIntensity stuck at %v at speed 0 (want 0 after settle)", gi)
	}

	// Public surface, Markdown.Frame with speed 0: what do we get?
	m := &Markdown{Content: "hello world this is a probe line\n", Effect: Opacity}
	el := m.Frame(80, 100000, 0)
	t.Logf("Markdown.Frame(speed=0) element type %T", el)
	txt := probeElementText(el)
	t.Logf("Markdown.Frame(speed=0) text=%q", txt)
	if !strings.Contains(txt, "hello") {
		t.Errorf("BUG: Markdown.Frame at speed 0 does not show settled text: %q", txt)
	}

	// Text.Frame with speed 0.
	tx := Text{Content: "hello world", Effect: Opacity}
	el2 := tx.Frame(100000, 0)
	t.Logf("Text.Frame(speed=0) text=%q", probeElementText(el2))

	// Text with Speeds containing 0 (user-supplied list).
	tx2 := Text{Content: "hello world", Effect: Opacity, Speeds: []int{0}}
	el3 := tx2.Frame(100000, tx2.Speed(0))
	t.Logf("Text.Speed(0)=%d Frame text=%q", tx2.Speed(0), probeElementText(el3))
}

func probeElementText(el ranch.Element) string {
	var sb strings.Builder
	var walk func(ranch.Element)
	walk = func(e ranch.Element) {
		switch v := e.(type) {
		case ranch.Text:
			sb.WriteString(v.Child)
			sb.WriteString("\n")
		case ranch.Spans:
			for _, line := range v.Lines {
				for _, sp := range line {
					sb.WriteString(sp.Text)
				}
				sb.WriteString("\n")
			}
		case ranch.Box:
			for _, c := range v.Children {
				walk(c)
			}
		case wordWrap:
			for _, cell := range v.cells {
				sb.WriteRune(cell.r)
			}
			sb.WriteString("\n")
		default:
			sb.WriteString("<other>")
		}
	}
	walk(el)
	return sb.String()
}
