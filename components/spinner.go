package components

import "github.com/bluespada/ranch"

// spinnerFrames are the braille frames of Spinner.
var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Spinner draws a braille spinner and an optional label on the frame clock.
// While running it returns a ranch.Animate over the spinner frames, so the
// engine keeps drawing and the application starts no timer; when Finished is
// set it draws a settled check glyph and the frame clock goes idle.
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
	return s.tree().Measure(c)
}

// Paint implements ranch.Element by painting the spinner row.
func (s Spinner) Paint(p *ranch.Painter) {
	p.Child(s.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree builds the spinner row: the animated glyph or settled check, then the
// label in the muted color.
func (s Spinner) tree() ranch.Element {
	style := styleOrDefault(s.Style)
	var glyph ranch.Element
	if s.Finished {
		glyph = ranch.Text{Style: ranch.TextStyle{Color: style.Bar}, Child: "✓"}
	} else {
		frames := make([]ranch.Element, len(spinnerFrames))
		for i, frame := range spinnerFrames {
			frames[i] = ranch.Text{Style: ranch.TextStyle{Color: style.Bar}, Child: frame}
		}
		duration := s.DurationMs
		if duration <= 0 {
			duration = 800
		}
		glyph = ranch.Animate{
			Children:   frames,
			DurationMs: duration,
			Transition: ranch.TransitionTween,
			Ease:       ranch.EaseLinear,
		}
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
