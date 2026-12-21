package components

import (
	"strings"
	"testing"
	"time"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/rentest"
)

// messageApp renders one MessageContent as the whole screen.
type messageApp struct {
	content MessageContent
}

func (a messageApp) Render() ranch.Element {
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: []ranch.Element{a.content},
	}
}

func renderMessage(t *testing.T, message MessageContent) string {
	t.Helper()
	h := rentest.Render(t, messageApp{content: message}, rentest.Size{Width: 70, Height: 10})
	defer h.Close()
	h.WaitFor(func() bool { return strings.TrimSpace(h.Text()) != "" })
	return h.Text()
}

func TestMessageContentLaysOutPrefixContentSuffixElapsed(t *testing.T) {
	message := MessageContent{
		PrefixStyle: PrefixPulsating,
		Prefix:      ranch.Text{Child: "P"},
		Content:     ranch.Text{Child: "hello"},
		Suffix:      ranch.Text{Child: "ok"},
		Elapsed:     1500 * time.Millisecond,
	}
	text := renderMessage(t, message)
	line := firstRow(t, text, "P")
	order := []string{"P", "hello", "ok", "1.5s"}
	last := -1
	for _, token := range order {
		index := strings.Index(line, token)
		if index <= last {
			t.Fatalf("row = %q, want %q after the previous token", line, token)
		}
		last = index
	}
}

// firstRow returns the first line of screen containing token, trimmed.
func firstRow(t *testing.T, screen, token string) string {
	t.Helper()
	for _, line := range strings.Split(screen, "\n") {
		if strings.Contains(line, token) {
			return strings.TrimSpace(line)
		}
	}
	t.Fatalf("screen = %q, want a row containing %q", screen, token)
	return ""
}

func TestMessageContentWrapsLongContent(t *testing.T) {
	long := strings.Repeat("word ", 40)
	message := MessageContent{
		PrefixStyle: PrefixPulsating,
		Prefix:      ranch.Text{Child: "ai"},
		Content:     ranch.Text{Child: long},
		Suffix:      ranch.Text{Child: "ok"},
		Elapsed:     time.Second,
	}
	text := renderMessage(t, message)
	rows := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "word") {
			rows++
			if width := len(line); width > 72 {
				t.Fatalf("row %d chars wide, want wrapped within the 70 cell screen", width)
			}
		}
	}
	if rows < 2 {
		t.Fatalf("word rows = %d, want the long content wrapped across rows", rows)
	}
}

func TestMessageContentWithoutPrefix(t *testing.T) {
	message := MessageContent{Content: ranch.Text{Child: "only content"}}
	text := renderMessage(t, message)
	if !strings.Contains(text, "only content") {
		t.Fatalf("screen = %q, want the content", text)
	}
	if strings.Contains(text, "ms") || strings.Contains(text, "s ") {
		t.Fatalf("screen = %q, want no elapsed label when Elapsed is zero", text)
	}
}

func TestMessageContentPrefixStyleBuildsAnimate(t *testing.T) {
	message := MessageContent{
		Prefix:      ranch.Text{Child: "P"},
		Content:     ranch.Text{Child: "hello"},
		DurationMs:  900,
		PrefixStyle: PrefixPulsating,
	}
	animate, ok := message.prefixElement(message.style()).(ranch.Animate)
	if !ok {
		t.Fatal("prefixElement() is not a ranch.Animate")
	}
	if animate.DurationMs != 900 {
		t.Fatalf("Animate.DurationMs = %d, want 900", animate.DurationMs)
	}
	if len(animate.Children) != prefixFrameCount {
		t.Fatalf("Animate children = %d, want %d", len(animate.Children), prefixFrameCount)
	}
	if _, ok := animate.Children[1].(tinted); !ok {
		t.Fatalf("child = %T, want tinted", animate.Children[1])
	}
}

func TestCallOutCardFramesAreBorderedCards(t *testing.T) {
	message := MessageContent{Prefix: ranch.Text{Child: "P"}, PrefixStyle: PrefixCallOutCard}
	animate, ok := message.prefixElement(message.style()).(ranch.Animate)
	if !ok {
		t.Fatal("prefixElement() is not a ranch.Animate")
	}
	card, ok := animate.Children[0].(ranch.Box)
	if !ok {
		t.Fatalf("card frame = %T, want ranch.Box", animate.Children[0])
	}
	if _, ok := card.Style.Border.(ranch.BorderOutline); !ok {
		t.Fatalf("card border = %T, want BorderOutline", card.Style.Border)
	}
	first := card.Style.Color
	mid := animate.Children[prefixFrameCount/2].(ranch.Box).Style.Color
	if first == mid {
		t.Fatalf("border color = %v at both phases, want a pulse", first)
	}
	text := renderMessage(t, message)
	if !strings.Contains(text, "╭") || !strings.Contains(text, "P") {
		t.Fatalf("screen = %q, want the callout card around the prefix", text)
	}
}

func TestPrefixTransformsByStyle(t *testing.T) {
	style := DefaultTextStyle()
	const width = 8
	state := ranch.Style{Fg: style.Foreground}
	phase := func(effect PrefixStyle, p float64) tinted {
		return tinted{effect: effect, phase: p, style: style}
	}

	t.Run("pulsating", func(t *testing.T) {
		_, zero := phase(PrefixPulsating, 0).transform('P', state, 0, width)
		_, half := phase(PrefixPulsating, 0.5).transform('P', state, 0, width)
		if zero == half {
			t.Fatalf("pulsating color = %v at phase 0 and 0.5, want a pulse", zero)
		}
		if half != style.Foreground {
			t.Fatalf("pulsating at half phase = %v, want the full foreground %v", half, style.Foreground)
		}
	})

	t.Run("color morph", func(t *testing.T) {
		_, a := phase(PrefixColorMorph, 0).transform('P', state, 0, width)
		_, b := phase(PrefixColorMorph, 0.25).transform('P', state, 0, width)
		if a != style.Foreground {
			t.Fatalf("color morph at phase 0 = %v, want foreground %v", a, style.Foreground)
		}
		if b != style.Bar {
			t.Fatalf("color morph at phase 0.25 = %v, want bar color %v", b, style.Bar)
		}
	})

	t.Run("shimmer wave", func(t *testing.T) {
		_, near := phase(PrefixShimmerWave, 0.5).transform('P', state, 4, width)
		_, far := phase(PrefixShimmerWave, 0.5).transform('P', state, 0, width)
		if near == far {
			t.Fatalf("shimmer color = %v at both columns, want a wave", near)
		}
		if near == style.Foreground {
			t.Fatalf("shimmer peak = %v, want a brighter highlight", near)
		}
	})

	t.Run("dashed to solid morph", func(t *testing.T) {
		dashed, dim := phase(PrefixDashedToSolidMorph, 0).transform('┄', state, 0, width)
		solid, full := phase(PrefixDashedToSolidMorph, 0.5).transform('┄', state, 0, width)
		if dashed != '┄' {
			t.Fatalf("dashed glyph = %q, want ┄", dashed)
		}
		if solid != '─' {
			t.Fatalf("solid glyph = %q, want ─", solid)
		}
		if dim == full {
			t.Fatalf("dashed color = %v, want dimmer than solid %v", dim, full)
		}
		if full != style.Foreground {
			t.Fatalf("solid color = %v, want the full foreground %v", full, style.Foreground)
		}
	})
}

func TestFinishedMessageSettlesThePrefix(t *testing.T) {
	style := DefaultTextStyle()
	message := MessageContent{
		PrefixStyle: PrefixDashedToSolidMorph,
		Prefix:      ranch.Text{Child: "┄"},
		Finished:    true,
	}
	prefix := message.prefixElement(style)
	settled, ok := prefix.(tinted)
	if !ok {
		t.Fatalf("prefixElement() with Finished = %T, want a still tinted", prefix)
	}
	if !settled.settled {
		t.Fatal("settled = false, want a still prefix")
	}
	glyph, color := settled.transform('┄', ranch.Style{Fg: style.Foreground}, 0, 1)
	if glyph != '─' {
		t.Fatalf("settled glyph = %q, want the solid glyph ─", glyph)
	}
	if color != style.Foreground {
		t.Fatalf("settled color = %v, want the foreground", color)
	}
	card := MessageContent{
		PrefixStyle: PrefixCallOutCard,
		Prefix:      ranch.Text{Child: "P"},
		Finished:    true,
	}
	if _, ok := card.prefixElement(style).(ranch.Box); !ok {
		t.Fatalf("callout card with Finished = %T, want a still ranch.Box", card.prefixElement(style))
	}
}

func TestFormatElapsed(t *testing.T) {
	cases := []struct {
		elapsed time.Duration
		want    string
	}{
		{500 * time.Millisecond, "500ms"},
		{1500 * time.Millisecond, "1.5s"},
		{65 * time.Second, "1m05s"},
	}
	for _, tc := range cases {
		if got := formatElapsed(tc.elapsed); got != tc.want {
			t.Errorf("formatElapsed(%v) = %q, want %q", tc.elapsed, got, tc.want)
		}
	}
}
