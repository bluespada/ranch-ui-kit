package components

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
)

const lorem = "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do " +
	"eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad " +
	"minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip " +
	"ex ea commodo consequat. Duis aute irure dolor in reprehenderit in " +
	"voluptate velit esse cillum dolore eu fugiat nulla pariatur."

func opacityText() Text {
	return Text{Content: lorem, Style: DefaultTextStyle(), Effect: Opacity}
}

func glitchText() Text {
	return Text{Content: lorem, Style: DefaultTextStyle(), Effect: Glitch}
}

func TestOpacityRuneFadesToFullOpacity(t *testing.T) {
	text := opacityText()
	const speed = 45
	if got := text.opacityLevel(0, 0, speed); got != 0 {
		t.Fatalf("opacityLevel(0, 0) = %d, want 0", got)
	}
	if got := text.opacityLevel(0, text.windowMs(speed), speed); got != fadeLevels {
		t.Fatalf("opacityLevel(0, window) = %d, want %d", got, fadeLevels)
	}
	mid := len([]rune(lorem)) / 2
	if got := text.opacityLevel(mid, 0, speed); got != -1 {
		t.Fatalf("opacityLevel(mid, 0) = %d, want -1 before arrival", got)
	}
}

func TestGlitchRuneSettles(t *testing.T) {
	text := glitchText()
	const speed = 45
	if got := text.glitchIntensity(0, 0, speed); got != 1 {
		t.Fatalf("glitchIntensity(0, 0) = %v, want 1 on arrival", got)
	}
	if got := text.glitchIntensity(0, text.windowMs(speed), speed); got != 0 {
		t.Fatalf("glitchIntensity(0, window) = %v, want 0 settled", got)
	}
	mid := len([]rune(lorem)) / 2
	if got := text.glitchIntensity(mid, 0, speed); got != 0 {
		t.Fatalf("glitchIntensity(mid, 0) = %v, want 0 before arrival", got)
	}
}

func TestWindowScalesWithSpeed(t *testing.T) {
	text := opacityText()
	slow := text.windowMs(45)
	fast := text.windowMs(1500)
	if fast >= slow {
		t.Fatalf("windowMs(1500) = %v, want shorter than windowMs(45) = %v", fast, slow)
	}
	if got, want := text.windowMs(450), 16*1000.0/450; got != want {
		t.Fatalf("windowMs(450) = %v, want %v", got, want)
	}
}

func TestGlitchGlyphsAreSingleCell(t *testing.T) {
	for _, glyph := range glitchRuneset {
		if w := ranch.StringWidth(string(glyph)); w != 1 {
			t.Fatalf("glitch glyph %q width = %d, want 1", glyph, w)
		}
	}
}

func TestOpacityMidStreamFrameHasMixedSpans(t *testing.T) {
	text := opacityText()
	const speed = 45
	tMs := text.arrivalMs(len([]rune(lorem))/2, speed)
	spans := text.spansAt(0, tMs, speed)
	if len(spans) < 2 {
		t.Fatalf("spansAt mid-stream = %d spans, want older and fading runs", len(spans))
	}
	if first := spans[0]; first.Style.Color != text.Style.Foreground {
		t.Fatalf("oldest span color = %v, want fully opaque", first.Style.Color)
	}
	if last := spans[len(spans)-1]; last.Style.Color == text.Style.Foreground {
		t.Fatalf("newest span color = %v, want fading", last.Style.Color)
	}
}

func TestGlitchMidStreamFrameScramblesText(t *testing.T) {
	text := glitchText()
	const speed = 45
	tMs := text.arrivalMs(len([]rune(lorem))/2, speed)
	spans := text.spansAt(100, tMs, speed)
	var out strings.Builder
	glitched := false
	for _, span := range spans {
		out.WriteString(span.Text)
		if span.Style.Color == text.Style.GlitchA || span.Style.Color == text.Style.GlitchB {
			glitched = true
		}
	}
	if !glitched {
		t.Fatal("no glitched color mid-stream")
	}
	if out.String() == string([]rune(lorem)[:len([]rune(out.String()))]) {
		t.Fatal("mid-stream text has no scrambled runes")
	}
}

func TestStreamEndsClean(t *testing.T) {
	for _, text := range []Text{opacityText(), glitchText()} {
		for _, speed := range text.SpeedsOrDefault() {
			end := text.streamEndMs(speed, len([]rune(lorem)))
			for _, frame := range []int{0, 50, 120, 300} {
				if got := cleanText(text, frame, end+1000, speed); got != lorem {
					t.Fatalf("effect %d speed %d frame %d after stream end = %q, want clean text",
						text.Effect, speed, frame, got)
				}
			}
		}
	}
}

// cleanText joins the runs spansAt draws, failing on any color other than the
// foreground so a fading or glitching rune is not mistaken for settled text.
func cleanText(text Text, frame int, tMs float64, speed int) string {
	var out strings.Builder
	for _, span := range text.spansAt(frame, tMs, speed) {
		if span.Style.Color != text.Style.Foreground {
			return ""
		}
		out.WriteString(span.Text)
	}
	return out.String()
}

func TestFramesMatchCycleAndProgress(t *testing.T) {
	text := opacityText()
	text.CycleMs = 1000
	text.FrameMs = 50
	if got := text.FrameCount(); got != 20 {
		t.Fatalf("FrameCount() = %d, want 20", got)
	}
	if got := text.DurationMs(); got != 1000 {
		t.Fatalf("DurationMs() = %d, want 1000", got)
	}
	frames := text.Frames(0)
	if len(frames) != 20 {
		t.Fatalf("Frames(0) = %d frames, want 20", len(frames))
	}
	box, ok := frames[0].(ranch.Box)
	if !ok || len(box.Children) != 1 {
		t.Fatalf("frame without Progress = %#v, want one child", frames[0])
	}
	text.Progress = true
	box, ok = text.Frames(0)[0].(ranch.Box)
	if !ok || len(box.Children) != 2 {
		t.Fatalf("frame with Progress = %#v, want progress row and text", text.Frames(0)[0])
	}
}

func TestFinishedTextDrawsStillContent(t *testing.T) {
	text := opacityText()
	text.Finished = true
	if _, ok := text.Animate(0).(wordWrap); !ok {
		t.Fatalf("Animate() with Finished = %T, want a still wordWrap", text.Animate(0))
	}
	wrap := text.Animate(0).(wordWrap)
	var got strings.Builder
	for _, cell := range wrap.cells {
		got.WriteRune(cell.r)
		if cell.style.Color != text.Style.Foreground {
			t.Fatalf("finished cell color = %v, want the foreground", cell.style.Color)
		}
	}
	if got.String() != lorem {
		t.Fatalf("finished text = %q, want the full content", got.String())
	}
}

func TestAnimateUsesTextDuration(t *testing.T) {
	text := opacityText()
	text.CycleMs = 900
	text.FrameMs = 30
	animate, ok := text.Animate(0).(ranch.Animate)
	if !ok {
		t.Fatal("Animate() is not a ranch.Animate")
	}
	if animate.DurationMs != text.DurationMs() {
		t.Fatalf("Animate.DurationMs = %d, want %d", animate.DurationMs, text.DurationMs())
	}
	if len(animate.Children) != text.FrameCount() {
		t.Fatalf("Animate children = %d, want %d", len(animate.Children), text.FrameCount())
	}
}
