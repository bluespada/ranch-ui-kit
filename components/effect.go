package components

import (
	"math"

	"github.com/bluespada/ranch"
)

const (
	// fadeLevels buckets opacity so runs of runes merge into spans.
	fadeLevels = 10
	// flickerChunk is how many runes share one settled-text flicker decision,
	// so a flicker hits a short run of text instead of isolated cells.
	flickerChunk = 8
)

// glitchGlyphs replace a rune while it is settling: block and box drawing
// elements, geometric shapes, symbols, Greek, and Cyrillic. Every glyph is one
// cell wide so the text keeps its layout.
const glitchGlyphs = "░▒▓█▄▀■□▪▫◆◇○●★☆※≡≠±¶§¤×÷°·" +
	"αβγδεζηθλμπσφψω" +
	"абвгдежзийклмнопрстуфхцчшщыэюя" +
	"#@%&$?!/\\<>{}[]0123456789"

var glitchRuneset = []rune(glitchGlyphs)

// stream is the timing and palette of a rune stream at one speed: when each
// rune arrives, how long it settles, and the effect drawn while it does. Text
// and Markdown both stream through it, so a rune fades or glitches the same
// way in either.
type stream struct {
	style  TextStyle
	effect Effect
	speed  int
	window int
	frame  int
	tMs    float64
	total  int
}

// arrivalMs reports the time rune j starts to appear at this speed.
func (s stream) arrivalMs(j int) float64 {
	if s.speed <= 0 {
		return 0
	}
	return float64(j) * 1000 / float64(s.speed)
}

// windowMs reports how long one rune animates: the time the stream needs to
// reveal window runes, so the animation scales with the speed.
func (s stream) windowMs() float64 {
	if s.speed <= 0 {
		return 0
	}
	return float64(s.window) * 1000 / float64(s.speed)
}

// streamEndMs reports when the stream finishes and the text is clean again.
// Glitches and opacity changes stop at this point.
func (s stream) streamEndMs() float64 {
	if s.total == 0 {
		return 0
	}
	return s.arrivalMs(s.total-1) + s.windowMs()
}

// shown reports how many runes have arrived by time tMs.
func (s stream) shown() int {
	if s.total <= 0 {
		return 0
	}
	if s.speed <= 0 {
		return s.total
	}
	count := int(math.Floor(s.tMs*float64(s.speed)/1000)) + 1
	count = min(max(count, 0), s.total)
	for count > 0 && s.arrivalMs(count-1) > s.tMs {
		count--
	}
	for count < s.total && s.arrivalMs(count) <= s.tMs {
		count++
	}
	return count
}

// opacityLevel reports how bright rune j is at time tMs, from 0 (invisible) to
// fadeLevels (fully opaque). It returns -1 before the rune arrives.
func (s stream) opacityLevel(j int) int {
	age := s.tMs - s.arrivalMs(j)
	if age < 0 {
		return -1
	}
	if w := s.windowMs(); w <= 0 {
		return fadeLevels
	}
	p := math.Min(age/s.windowMs(), 1)
	return int(math.Round(easeOutCubic(p) * fadeLevels))
}

// glitchIntensity reports how corrupted rune j is at time tMs, from 0 (clean)
// to 1 (fully glitched). It returns 0 before the rune arrives.
func (s stream) glitchIntensity(j int) float64 {
	age := s.tMs - s.arrivalMs(j)
	if age < 0 {
		return 0
	}
	if w := s.windowMs(); w <= 0 {
		return 0
	}
	p := math.Min(age/s.windowMs(), 1)
	return 1 - p
}

// glyph reports the rune and color drawn for rune j, whose settled form is
// base in color. Opacity blends color toward the background; glitch swaps the
// glyph for noise in the glitch colors, flickers settled chunks, and settles to
// base again once the stream ends.
func (s stream) glyph(j int, base rune, color ranch.Color) (rune, ranch.Color) {
	if s.effect == Glitch {
		return s.glitch(j, base, color)
	}
	level := s.opacityLevel(j)
	if level < 0 {
		return base, color
	}
	alpha := float64(level) / fadeLevels
	return base, blend(s.style.Background, color, alpha)
}

// glitch reports the glyph and color drawn at frame for rune j: a glitch glyph
// while the rune settles, an occasional flicker on settled chunks during the
// stream, and the clean character once the stream finishes.
func (s stream) glitch(j int, base rune, color ranch.Color) (rune, ranch.Color) {
	if base == ' ' || s.tMs >= s.streamEndMs() {
		return base, color
	}
	intensity := s.glitchIntensity(j)
	if intensity <= 0 {
		if hash(j/flickerChunk, s.frame, 1)%1000 >= 8 {
			return base, color
		}
		intensity = 0.6
	}
	h := hash(j, s.frame, 0)
	if float64(h%1000)/1000 >= intensity*0.85 {
		return base, color
	}
	glyph := glitchRuneset[(h>>16)%uint64(len(glitchRuneset))]
	colors := [3]ranch.Color{s.style.GlitchA, s.style.GlitchB, color}
	return glyph, colors[(h>>32)%3]
}

// streamAt reports the stream for one Text frame at the speed of speedIndex.
func (t Text) streamAt(frame int, tMs float64, speed int) stream {
	return stream{
		style:  t.Style,
		effect: t.Effect,
		speed:  speed,
		window: t.window(),
		frame:  frame,
		tMs:    tMs,
		total:  len([]rune(t.Content)),
	}
}

// arrivalMs reports the time rune j starts to appear at this speed.
func (t Text) arrivalMs(j, speed int) float64 {
	return stream{speed: speed}.arrivalMs(j)
}

// windowMs reports how long one rune animates.
func (t Text) windowMs(speed int) float64 {
	return stream{speed: speed, window: t.window()}.windowMs()
}

// streamEndMs reports when the stream finishes and the text is clean again.
func (t Text) streamEndMs(speed, total int) float64 {
	return stream{speed: speed, window: t.window(), total: total}.streamEndMs()
}

// shown reports how many runes have arrived by time tMs.
func (t Text) shown(tMs float64, speed, total int) int {
	return stream{speed: speed, window: t.window(), tMs: tMs, total: total}.shown()
}

// cellsAtRunes builds the styled cells shown at frame and tMs for runes that
// were already decoded. It skips the intermediate spans strings a caller only
// flattens back into cells.
func (t Text) cellsAtRunes(runes []rune, frame int, tMs float64, speed int) []styledRune {
	s := t.streamAt(frame, tMs, speed)
	count := min(len(runes), s.shown())
	cells := make([]styledRune, 0, count)
	for j := 0; j < count; j++ {
		glyph, color := s.glyph(j, runes[j], t.Style.Foreground)
		cells = append(cells, styledRune{r: glyph, style: ranch.TextStyle{Color: color}})
	}
	return cells
}

// spansAt builds the styled runs shown at frame and tMs. Consecutive runes
// with the same style merge into one span.
func (t Text) spansAt(frame int, tMs float64, speed int) []ranch.Span {
	return t.spansAtRunes([]rune(t.Content), frame, tMs, speed)
}

// spansAtRunes builds the styled runs for runes that were already decoded, so a
// caller that paints frames in a loop converts the content once.
func (t Text) spansAtRunes(runes []rune, frame int, tMs float64, speed int) []ranch.Span {
	s := t.streamAt(frame, tMs, speed)
	spans := make([]ranch.Span, 0, 16)
	var run []rune
	var runStyle ranch.TextStyle
	flush := func() {
		if len(run) == 0 {
			return
		}
		spans = append(spans, ranch.Span{Text: string(run), Style: runStyle})
		run = run[:0]
	}
	for j := 0; j < len(runes); j++ {
		if s.arrivalMs(j) > tMs {
			break
		}
		glyph, color := s.glyph(j, runes[j], t.Style.Foreground)
		style := ranch.TextStyle{Color: color}
		if len(run) > 0 && style != runStyle {
			flush()
		}
		runStyle = style
		run = append(run, glyph)
	}
	flush()
	return spans
}

// glyphAt picks the rune and color drawn at frame for rune j.
func (t Text) glyphAt(j, frame int, tMs float64, speed int, runes []rune, total int) (rune, ranch.Color) {
	s := stream{style: t.Style, effect: t.Effect, speed: speed, window: t.window(), frame: frame, tMs: tMs, total: total}
	return s.glyph(j, runes[j], t.Style.Foreground)
}

// opacityLevel reports how bright rune j is at time tMs, from 0 (invisible) to
// fadeLevels (fully opaque). It returns -1 before the rune arrives.
func (t Text) opacityLevel(j int, tMs float64, speed int) int {
	return stream{speed: speed, window: t.window(), tMs: tMs}.opacityLevel(j)
}

// glitchIntensity reports how corrupted rune j is at time tMs, from 0 (clean)
// to 1 (fully glitched). It returns 0 before the rune arrives.
func (t Text) glitchIntensity(j int, tMs float64, speed int) float64 {
	return stream{speed: speed, window: t.window(), tMs: tMs}.glitchIntensity(j)
}

// glitchAt picks the glyph and color drawn at frame for rune j: a glitch glyph
// while the rune settles, an occasional flicker on settled chunks during the
// stream, and the clean character once the stream finishes.
func (t Text) glitchAt(j, frame int, tMs float64, speed int, runes []rune, total int) (rune, ranch.Color) {
	s := stream{style: t.Style, effect: Glitch, speed: speed, window: t.window(), frame: frame, tMs: tMs, total: total}
	return s.glyph(j, runes[j], t.Style.Foreground)
}

// easeOutCubic decelerates progress into its target, so each rune lands softly.
func easeOutCubic(p float64) float64 {
	inv := 1 - p
	return 1 - inv*inv*inv
}

// hash mixes rune, frame, and salt into a repeatable random stream, so every
// frame is deterministic and the animation looks the same on each pass.
func hash(j, frame, salt int) uint64 {
	x := uint64(j)*0x9E3779B97F4A7C15 ^ uint64(frame)*0xBF58476D1CE4E5B9 ^ uint64(salt)*0x94D049BB133111EB
	x ^= x >> 30
	x *= 0xBF58476D1CE4E5B9
	x ^= x >> 27
	x *= 0x94D049BB133111EB
	x ^= x >> 31
	return x
}

// blend mixes base toward fg by alpha, so alpha 0 is the background and alpha 1
// is the full text color. Colors without RGB keep fg.
func blend(base, fg ranch.Color, alpha float64) ranch.Color {
	br, bg, bb, ok := base.RGB()
	if !ok {
		return fg
	}
	fr, fgg, fb, ok := fg.RGB()
	if !ok {
		return fg
	}
	alpha = math.Max(0, math.Min(alpha, 1))
	mix := func(b, f uint8) uint8 {
		return uint8(math.Round(float64(b) + (float64(f)-float64(b))*alpha))
	}
	return ranch.RGB(mix(br, fr), mix(bg, fgg), mix(bb, fb))
}
