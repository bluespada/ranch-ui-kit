package components

import "github.com/bluespada/ranch"

// SegmentedControl is a controlled compact switch: one highlighted segment in
// a row of labels. Left and Right select the neighbour, and a click selects
// the segment pressed.
type SegmentedControl struct {
	// Options are the segment labels in display order.
	Options []string
	// Selected is the highlighted segment index.
	Selected int
	// Focus and ID connect the control to a focus manager. Nil Focus means the
	// control is always active.
	Focus *ranch.Focus
	ID    string
	// OnChange receives the newly selected index.
	OnChange func(index int)
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the segment row.
func (s SegmentedControl) Measure(c ranch.Constraints) ranch.Size {
	return s.tree().Measure(c)
}

// Paint implements ranch.Element by painting the segment row.
func (s SegmentedControl) Paint(p *ranch.Painter) {
	p.Child(s.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// OnKey implements ranch.KeyHandler: Left and Right step the selection and
// Enter and Space focus the control.
func (s SegmentedControl) OnKey(key ranch.Key) bool {
	if !keyPress(key) || !controlActive(s.Focus, s.ID) {
		return false
	}
	if key.Code == ranch.KeyLeft {
		return s.move(-1)
	}
	if key.Code == ranch.KeyRight {
		return s.move(1)
	}
	if key.Code == ranch.KeyEnter || key.Code == ranch.KeySpace {
		focusControl(s.Focus, s.ID)
		return true
	}
	return false
}

// move selects the segment delta places away and reports whether it changed.
func (s SegmentedControl) move(delta int) bool {
	if len(s.Options) == 0 {
		return false
	}
	next := min(max(s.Selected+delta, 0), len(s.Options)-1)
	focusControl(s.Focus, s.ID)
	if next == s.Selected {
		return false
	}
	if s.OnChange != nil {
		s.OnChange(next)
	}
	return true
}

// tree builds the segment row: the selected segment is filled with the accent
// color and the others draw muted labels.
func (s SegmentedControl) tree() ranch.Element {
	style := styleOrDefault(s.Style)
	focused := controlFocused(s.Focus, s.ID)
	segments := make([]ranch.Element, len(s.Options))
	for i, option := range s.Options {
		box := ranch.BoxStyle{
			Flex:    ranch.StyleFlexRow,
			Padding: ranch.Padding{Left: 1, Right: 1},
		}
		text := ranch.TextStyle{Color: style.Muted}
		if i == s.Selected {
			box.Background = style.Bar
			text = ranch.TextStyle{Color: style.Background, Background: style.Bar, Bold: true}
		}
		if focused && i != s.Selected {
			text.Color = style.Foreground
		}
		segment := ranch.Box{
			Style:    box,
			Children: []ranch.Element{ranch.Text{Style: text, Child: option}},
		}
		index := i
		segment.OnClick = func() {
			focusControl(s.Focus, s.ID)
			if index != s.Selected && s.OnChange != nil {
				s.OnChange(index)
			}
		}
		segments[i] = segment
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow},
		Children: segments,
	}
}
