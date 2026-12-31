package components

import (
	"sort"
	"strings"

	"github.com/bluespada/ranch"
)

// spinnerFrames are the braille frames of Spinner.
var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Spinner draws a braille spinner and an optional label on the frame clock.
// While running it cycles its frames there; Finished draws a settled check.
type Spinner struct {
	// Label is the text drawn after the spinner glyph.
	Label string
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
	// Finished draws the settled check glyph instead of the animation.
	Finished bool
	// DurationMs is the time one pass of the frames takes. Zero uses 800.
	DurationMs int
}

// Measure implements ranch.Element by measuring the spinner row.
func (s Spinner) Measure(c ranch.Constraints) ranch.Size {
	size := ranch.Size{Width: 1, Height: 1}
	if s.Label != "" {
		// No gap cell at MaxWidth 1: Box gave the label the whole row.
		if c.MaxWidth != 1 {
			size.Width++
		}
		label := ranch.Text{Child: s.Label}.Measure(c)
		size.Width += label.Width
		size.Height = label.Height
	}
	if c.MaxWidth > 0 && size.Width > c.MaxWidth {
		size.Width = c.MaxWidth
	}
	if c.MaxHeight > 0 && size.Height > c.MaxHeight {
		size.Height = c.MaxHeight
	}
	return size
}

// Paint implements ranch.Element by painting the spinner row.
// Glyph at column 0, label at column 2; the painter clips both.
func (s Spinner) Paint(p *ranch.Painter) {
	size := p.Size()
	if size.Width <= 0 || size.Height <= 0 {
		return
	}
	style := styleOrDefault(s.Style)
	if s.Finished {
		p.Set(0, 0, '✓', ranch.Style{Fg: style.Bar})
	} else {
		p.Child(spinnerAnimate(style.Bar, s.durationMs()), ranch.Rect{Width: 1, Height: 1})
	}
	if size.Width > 2 && s.Label != "" {
		width := size.Width - 2
		if ranch.StringWidth(s.Label) <= width && !strings.Contains(s.Label, "\n") {
			p.Text(2, 0, s.Label, ranch.Style{Fg: style.Muted})
		} else {
			// Overflow: let ranch.Text wrap in the label rect.
			p.Child(ranch.Text{Child: s.Label, Style: ranch.TextStyle{Color: style.Muted}}, ranch.Rect{X: 2, Width: width, Height: size.Height})
		}
	}
}

// durationMs reports the time one pass of the frames takes.
func (s Spinner) durationMs() int {
	if s.DurationMs <= 0 {
		return 800
	}
	return s.DurationMs
}

// spinnerAnimKey identifies one cached glyph animation.
type spinnerAnimKey struct {
	color      ranch.Color
	durationMs int
}

// spinnerAnimCache is the published value of spinnerAnimsStore.
// Writers publish a fresh copy; readers never see a mutation.
type spinnerAnimCache struct {
	keys  []spinnerAnimKey
	elems []ranch.Element
}

// spinnerAnimsStore caches glyph animations by color and duration.
// It keeps the 32 smallest keys; colder keys build without publishing.
var spinnerAnimsStore = ranch.NewStore(spinnerAnimCache{})

const spinnerAnimLimit = 32

// spinnerAnimate returns the cached glyph animation for color and
// duration, publishing a fresh cache copy on a miss while it has room.
func spinnerAnimate(color ranch.Color, durationMs int) ranch.Element {
	key := spinnerAnimKey{color: color, durationMs: durationMs}
	cache := spinnerAnimsStore.Get()
	if i := sort.Search(len(cache.keys), func(i int) bool {
		return !spinnerAnimBefore(cache.keys[i], key)
	}); i < len(cache.keys) && cache.keys[i] == key {
		return cache.elems[i]
	}
	elem := buildSpinnerAnimate(color, durationMs)
	spinnerAnimsStore.Update(func(next *spinnerAnimCache) {
		if len(next.keys) >= spinnerAnimLimit {
			return
		}
		if i := sort.Search(len(next.keys), func(i int) bool {
			return !spinnerAnimBefore(next.keys[i], key)
		}); i < len(next.keys) && next.keys[i] == key {
			return
		}
		i := sort.Search(len(next.keys), func(i int) bool {
			return spinnerAnimBefore(key, next.keys[i])
		})
		keys := make([]spinnerAnimKey, len(next.keys)+1)
		copy(keys, next.keys[:i])
		keys[i] = key
		copy(keys[i+1:], next.keys[i:])
		elems := make([]ranch.Element, len(next.elems)+1)
		copy(elems, next.elems[:i])
		elems[i] = elem
		copy(elems[i+1:], next.elems[i:])
		next.keys = keys
		next.elems = elems
	})
	return elem
}

func spinnerAnimBefore(a, b spinnerAnimKey) bool {
	if a.color != b.color {
		return a.color < b.color
	}
	return a.durationMs < b.durationMs
}

// buildSpinnerAnimate builds one glyph animation.
func buildSpinnerAnimate(color ranch.Color, durationMs int) ranch.Element {
	frames := make([]ranch.Element, len(spinnerFrames))
	for i, frame := range spinnerFrames {
		frames[i] = ranch.Text{Style: ranch.TextStyle{Color: color}, Child: frame}
	}
	return ranch.Animate{
		Children:   frames,
		DurationMs: durationMs,
		Transition: ranch.TransitionTween,
		Ease:       ranch.EaseLinear,
	}
}

// tree builds the spinner row: the animated glyph or settled check, then the
// label in the muted color.
func (s Spinner) tree() ranch.Element {
	style := styleOrDefault(s.Style)
	var glyph ranch.Element
	if s.Finished {
		glyph = ranch.Text{Style: ranch.TextStyle{Color: style.Bar}, Child: "✓"}
	} else {
		glyph = buildSpinnerAnimate(style.Bar, s.durationMs())
	}
	children := []ranch.Element{glyph}
	if s.Label != "" {
		children = append(children, ranch.Text{Style: ranch.TextStyle{Color: style.Muted}, Child: s.Label})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
		Children: children,
	}
}
