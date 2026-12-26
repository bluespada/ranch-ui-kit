package components

import (
	"fmt"

	"github.com/bluespada/ranch"
)

// sliderWidth is how many cells a Slider track spans when Width is zero.
const sliderWidth = 24

// sliderStep is the normalized step used when Step is zero.
const sliderStep = 0.05

// Slider is a controlled slider element. The application owns Value and updates
// it from OnChange, the same way ranch.Input is controlled by Value and
// OnChange.
//
// Left and Down decrease the value, Right and Up increase it, PageDown and
// PageUp move by ten percent, Home sets zero, and End sets one. Clicking a
// track cell selects that position and focuses the slider. Pass Focus and ID
// when several controls share a Focus manager.
type Slider struct {
	// Value is the slider position from 0 to 1. Values outside the range are
	// clamped.
	Value float64
	// Width is the track width in cells. Zero uses 24.
	Width int
	// Step is the normalized change per arrow key. Zero uses 0.05.
	Step float64
	// Disabled mutes the slider and ignores keys and clicks.
	Disabled bool
	// Focus and ID connect the slider to a focus manager. Nil Focus means the
	// slider is always active.
	Focus *ranch.Focus
	ID    string
	// OnChange receives the requested value.
	OnChange func(value float64)
	// Label draws the percentage after the track.
	Label bool
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the slider.
func (s Slider) Measure(c ranch.Constraints) ranch.Size {
	return s.tree().Measure(c)
}

// Paint implements ranch.Element by painting the slider.
func (s Slider) Paint(p *ranch.Painter) {
	p.Child(s.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// OnKey implements ranch.KeyHandler.
func (s Slider) OnKey(key ranch.Key) bool {
	if s.Disabled || !keyPress(key) || !controlActive(s.Focus, s.ID) {
		return false
	}
	step := s.Step
	if step <= 0 {
		step = sliderStep
	}
	if key.Code == ranch.KeyLeft || key.Code == ranch.KeyDown {
		return s.setValue(s.Value - step)
	}
	if key.Code == ranch.KeyRight || key.Code == ranch.KeyUp {
		return s.setValue(s.Value + step)
	}
	if key.Code == ranch.KeyPgDown {
		return s.setValue(s.Value - 0.1)
	}
	if key.Code == ranch.KeyPgUp {
		return s.setValue(s.Value + 0.1)
	}
	if key.Code == ranch.KeyHome {
		return s.setValue(0)
	}
	if key.Code == ranch.KeyEnd {
		return s.setValue(1)
	}
	return false
}

// setValue requests value clamped to the slider range. It reports whether the
// value changed.
func (s Slider) setValue(value float64) bool {
	value = min(max(value, 0), 1)
	if value == s.Value {
		return false
	}
	focusControl(s.Focus, s.ID)
	if s.OnChange != nil {
		s.OnChange(value)
	}
	return true
}

// tree draws the track and optional percentage label.
func (s Slider) tree() ranch.Element {
	style := styleOrDefault(s.Style)
	focused := !s.Disabled && controlFocused(s.Focus, s.ID)
	value := min(max(s.Value, 0), 1)
	width := s.Width
	if width <= 0 {
		width = sliderWidth
	}
	knob := 0
	if width > 1 {
		knob = int(value*float64(width-1) + 0.5)
	}
	cells := make([]ranch.Element, 0, width)
	for i := 0; i < width; i++ {
		glyph, color := "─", style.Muted
		bold := false
		if i == knob {
			glyph, color, bold = "●", style.Bar, focused
		}
		if i < knob {
			glyph, color = "━", style.Bar
		}
		if s.Disabled {
			color = style.Muted
			bold = false
		}
		cell := ranch.Text{Style: ranch.TextStyle{Color: color, Bold: bold}, Child: glyph}
		if !s.Disabled {
			index := i
			cell.OnClick = func() {
				if width <= 1 {
					return
				}
				s.setValue(float64(index) / float64(width-1))
			}
		}
		cells = append(cells, cell)
	}
	children := []ranch.Element{
		ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow},
			Children: cells,
		},
	}
	if s.Label {
		labelStyle := ranch.TextStyle{Color: style.Muted}
		if focused {
			labelStyle.Bold = true
			labelStyle.Underline = true
		}
		children = append(children, ranch.Text{
			Style: labelStyle,
			Child: fmt.Sprintf("%d%%", int(value*100+0.5)),
		})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
		Children: children,
	}
}
