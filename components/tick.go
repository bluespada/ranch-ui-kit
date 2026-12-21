package components

import (
	"time"

	"github.com/bluespada/ranch"
)

// tickPump is the one-cell animation that keeps the frame clock active while a
// Tick runs. The tick paints it first so the stream content covers the blank
// cell when it paints the same cell.
var tickPump = ranch.Animate{
	Children:   []ranch.Element{ranch.Text{Child: " "}, ranch.Text{Child: " "}},
	DurationMs: 1,
}

// Tick renders a streaming element on ranch's frame clock. It rebuilds Build at
// the elapsed time on every frame the engine draws and keeps the frame clock
// active while the stream runs, so the application starts no timer: the engine
// draws at MaxFPS while the tick is active and goes idle once UntilMs is
// reached. Measure and Paint build at the current time, so an inline stream
// grows with its content instead of reserving the height of the finished
// document.
type Tick struct {
	// Start is when the stream started, normally time.Now() when the stream
	// begins. A zero Start reports tMs 0 and does not animate.
	Start time.Time
	// UntilMs stops the stream at this many milliseconds after Start. Zero runs
	// for as long as the element is on screen.
	UntilMs int
	// Build returns the element shown at tMs milliseconds after Start.
	Build func(tMs int) ranch.Element

	// frameMs and frame are the time and element of the last build, so Measure
	// and Paint share one build per frame.
	frameMs int
	frame   ranch.Element
}

// elapsed reports the stream time in milliseconds and whether the stream is
// still running.
func (t *Tick) elapsed() (int, bool) {
	if t.Start.IsZero() {
		return 0, false
	}
	ms := int(time.Since(t.Start) / time.Millisecond)
	if ms < 0 {
		ms = 0
	}
	if t.UntilMs > 0 && ms >= t.UntilMs {
		return t.UntilMs, false
	}
	return ms, true
}

// element returns the built element for ms, reusing the last build when the
// millisecond has not advanced.
func (t *Tick) element(ms int) ranch.Element {
	if t.frame == nil || t.frameMs != ms {
		t.frameMs = ms
		if t.Build == nil {
			t.frame = ranch.Spacer{}
		} else {
			t.frame = t.Build(ms)
		}
	}
	return t.frame
}

// Measure implements ranch.Element by measuring the element at the current
// time. While the stream runs the tick reports at least one cell, so the
// engine paints it and the frame clock keeps running even when the stream has
// not revealed a line yet.
func (t *Tick) Measure(c ranch.Constraints) ranch.Size {
	ms, running := t.elapsed()
	size := t.element(ms).Measure(c)
	if running && (size.Width == 0 || size.Height == 0) {
		size.Width = max(size.Width, 1)
		size.Height = max(size.Height, 1)
	}
	return size
}

// Paint implements ranch.Element: paint the element at the current time and,
// while the stream runs, keep the frame clock active so the engine draws the
// next frame.
func (t *Tick) Paint(p *ranch.Painter) {
	ms, running := t.elapsed()
	if running {
		p.Child(tickPump, ranch.Rect{Width: 1, Height: 1})
	}
	size := p.Size()
	p.Child(t.element(ms), ranch.Rect{Width: size.Width, Height: size.Height})
}
