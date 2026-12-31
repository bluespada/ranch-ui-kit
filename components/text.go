// Package components holds the reusable ranch UI components for ranch-ui-kit.
//
// Text streams its Content a rune at a time and applies an Effect to the runes
// at the head of the stream: Opacity fades each new rune in from the background
// color, Glitch scrambles each new rune with Unicode noise until it settles.
// Older runes stay in the foreground color, and the text is clean once the
// stream finishes.
package components

import (
	"fmt"
	"strings"

	"github.com/bluespada/ranch"
)

const (
	// DefaultWindow is how many runes at the head of a stream animate at once
	// when Text.Window is zero.
	DefaultWindow = 16
	// DefaultCycleMs is the duration of one stream cycle when Text.CycleMs is
	// zero.
	DefaultCycleMs = 10000
	// DefaultFrameMs is the duration of one prebuilt frame when Text.FrameMs is
	// zero.
	DefaultFrameMs = 33
	barWidth       = 24
)

// defaultSpeeds are the stream rates in runes per second that the speed
// control cycles through.
var defaultSpeeds = []int{45, 450, 1500}

// Effect selects the animation applied to the runes at the head of a stream.
type Effect uint8

const (
	// Opacity fades each new rune in from the background color to the
	// foreground color.
	Opacity Effect = iota
	// Glitch draws each new rune as scrambled Unicode in glitch colors until
	// it settles into the real character.
	Glitch
)

// String returns the effect's name: "opacity" or "glitch".
func (e Effect) String() string {
	if e == Glitch {
		return "glitch"
	}
	return "opacity"
}

// TextStyle is the palette a Text effect paints with.
type TextStyle struct {
	// Foreground is the settled text color and the default control text.
	Foreground ranch.Color
	// Muted is secondary text: descriptions, hints, and disabled controls.
	Muted ranch.Color
	// Background is the color Opacity blends from.
	Background ranch.Color
	// GlitchA and GlitchB are the colors a glitching rune alternates between.
	GlitchA ranch.Color
	GlitchB ranch.Color
	// Bar colors the progress row that Text draws when Progress is set and
	// the active or checked color of form controls.
	Bar ranch.Color
}

// DefaultTextStyle returns a dark terminal palette: warm white text, a muted
// grey for secondary text, a navy background for opacity blending, red and cyan
// glitch accents, and a blue accent bar.
func DefaultTextStyle() TextStyle {
	return TextStyle{
		Foreground: ranch.ColorHex("F5E0DC"),
		Muted:      ranch.ColorHex("565F89"),
		Background: ranch.ColorHex("1A1B26"),
		GlitchA:    ranch.ColorHex("FF4D6D"),
		GlitchB:    ranch.ColorHex("00E5FF"),
		Bar:        ranch.ColorHex("7AA2F7"),
	}
}

// Text streams its Content with an animation over the newest runes. One cycle
// reveals the whole Content at the current speed, holds it clean, then starts
// over. Text is a value: build it once and read Frames or Animate per frame.
type Text struct {
	// Content is the text to stream.
	Content string
	// Style is the palette the effect paints with. Zero colors paint with the
	// terminal default.
	Style TextStyle
	// Effect selects the animation on the newest runes. Zero is Opacity.
	Effect Effect
	// Speeds are the stream rates in runes per second the caller can cycle
	// through. Zero uses 45, 450, and 1500.
	Speeds []int
	// Window is how many runes at the head of the stream animate at once, so
	// their duration scales with the stream rate. Zero uses 16.
	Window int
	// CycleMs is the duration of one stream, hold, and restart cycle. Every
	// speed shares it, so switching speed keeps the animation phase. Zero uses
	// 10000.
	CycleMs int
	// FrameMs is the duration of one prebuilt frame. Zero uses 33.
	FrameMs int
	// Progress adds a progress row with the stream percentage, the speed, and
	// a bar above the text of every frame.
	Progress bool
	// Finished draws the whole Content once as clean foreground text with no
	// animation, so the frame clock goes idle when the stream is done.
	Finished bool
}

// SpeedsOrDefault returns the configured speeds, or the default speeds when
// none are set.
func (t Text) SpeedsOrDefault() []int {
	if len(t.Speeds) == 0 {
		return defaultSpeeds
	}
	return t.Speeds
}

// SpeedCount reports how many speeds the caller can cycle through.
func (t Text) SpeedCount() int { return len(t.SpeedsOrDefault()) }

// Speed reports the stream rate in runes per second at index. An index outside
// the speed list is clamped.
func (t Text) Speed(index int) int {
	speeds := t.SpeedsOrDefault()
	index = min(max(index, 0), len(speeds)-1)
	if speeds[index] <= 0 {
		return defaultSpeeds[0]
	}
	return speeds[index]
}

func (t Text) window() int {
	if t.Window <= 0 {
		return DefaultWindow
	}
	return t.Window
}

func (t Text) cycleMs() int {
	if t.CycleMs <= 0 {
		return DefaultCycleMs
	}
	return t.CycleMs
}

func (t Text) frameMs() int {
	if t.FrameMs <= 0 {
		return DefaultFrameMs
	}
	return t.FrameMs
}

// FrameCount reports how many frames one cycle has.
func (t Text) FrameCount() int {
	return max(t.cycleMs()/t.frameMs(), 1)
}

// DurationMs reports how long one cycle takes, matching the Animate duration
// the frames are built for.
func (t Text) DurationMs() int {
	return t.FrameCount() * t.frameMs()
}

// Frames builds the Animate children for the speed at speedIndex. Each frame is
// one painted step of the cycle: the streamed text, plus the progress row when
// Progress is set.
func (t Text) Frames(speedIndex int) []ranch.Element {
	speed := t.Speed(speedIndex)
	runes := []rune(t.Content)
	count := t.FrameCount()
	out := make([]ranch.Element, count)
	for i := range out {
		tMs := float64(i * t.frameMs())
		children := make([]ranch.Element, 0, 2)
		if t.Progress {
			children = append(children, t.progressRow(tMs, speed, len(runes)))
		}
		children = append(children, wordWrap{cells: t.cellsAtRunes(runes, i, tMs, speed), cache: &wrapCache{}})
		out[i] = ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
			Children: children,
		}
	}
	return out
}

// Frame returns the text after tMs milliseconds of the stream at speed, in
// runes per second: the runes that have arrived, with the effect on the newest
// ones. It is the per-frame form of Frames for a caller that drives the clock
// itself, such as a timeline worker. When Finished is set the whole Content is
// returned with no animation.
func (t Text) Frame(tMs, speed int) ranch.Element {
	if t.Finished {
		return t.still()
	}
	runes := []rune(t.Content)
	children := make([]ranch.Element, 0, 2)
	if t.Progress {
		children = append(children, t.progressRow(float64(tMs), speed, len(runes)))
	}
	children = append(children, wordWrap{cells: t.cellsAtRunes(runes, tMs/t.frameMs(), float64(tMs), speed), cache: &wrapCache{}})
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: children,
	}
}

// Animate returns the animated block for the speed at speedIndex: a linear
// ranch.Animate over Frames that runs on the frame clock, so the application
// starts no timer. When Finished is set it returns the settled text instead,
// which draws no animation and lets the frame clock stop.
func (t Text) Animate(speedIndex int) ranch.Element {
	if t.Finished {
		return t.still()
	}
	return ranch.Animate{
		Children:   t.Frames(speedIndex),
		DurationMs: t.DurationMs(),
		Transition: ranch.TransitionTween,
		Ease:       ranch.EaseLinear,
	}
}

// still draws the whole Content as one word-wrapped run in the foreground
// color, with no animation.
func (t Text) still() ranch.Element {
	runes := []rune(t.Content)
	cells := make([]styledRune, len(runes))
	style := ranch.TextStyle{Color: t.Style.Foreground}
	for i, r := range runes {
		cells[i] = styledRune{r: r, style: style}
	}
	return wordWrap{cells: cells, cache: &wrapCache{}}
}

// progressRow draws the stream percentage, the speed, and a bar.
func (t Text) progressRow(tMs float64, speed, total int) ranch.Element {
	percent := 0
	if total > 0 {
		percent = t.shown(tMs, speed, total) * 100 / total
	}
	filled := percent * barWidth / 100
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
	return ranch.Text{
		Style: ranch.TextStyle{Color: t.Style.Bar},
		Child: fmt.Sprintf("stream %3d%% · %4d t/s %s", percent, speed, bar),
	}
}
