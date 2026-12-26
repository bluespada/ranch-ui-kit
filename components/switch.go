package components

import "github.com/bluespada/ranch"

// Switch is a controlled on/off switch element, the boolean sibling of
// Checkbox. The application owns On and updates it from OnChange.
//
// Space and Enter toggle it while focused, and a click toggles and focuses it.
type Switch struct {
	// Label is the text next to the switch.
	Label string
	// On draws the switch on.
	On bool
	// Disabled mutes the switch and ignores keys and clicks.
	Disabled bool
	// Focus and ID connect the switch to a focus manager. Nil Focus means
	// the switch is always active.
	Focus *ranch.Focus
	ID    string
	// OnChange receives the requested state.
	OnChange func(on bool)
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the row.
func (s Switch) Measure(constraints ranch.Constraints) ranch.Size {
	return s.tree().Measure(constraints)
}

// Paint implements ranch.Element by painting the row.
func (s Switch) Paint(p *ranch.Painter) {
	p.Child(s.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// OnKey implements ranch.KeyHandler.
func (s Switch) OnKey(key ranch.Key) bool {
	if s.Disabled || !keyPress(key) || !controlActive(s.Focus, s.ID) {
		return false
	}
	if key.Code == ranch.KeySpace || key.Code == ranch.KeyEnter {
		s.toggle()
		return true
	}
	return false
}

// toggle requests the next state.
func (s Switch) toggle() {
	if s.Disabled {
		return
	}
	focusControl(s.Focus, s.ID)
	if s.OnChange != nil {
		s.OnChange(!s.On)
	}
}

// tree draws the switch glyph and label as one clickable row.
func (s Switch) tree() ranch.Element {
	style := styleOrDefault(s.Style)
	focused := !s.Disabled && controlFocused(s.Focus, s.ID)
	glyph, glyphColor := "○", style.Muted
	if s.On {
		glyph, glyphColor = "●", style.Bar
	}
	labelColor := style.Foreground
	if s.Disabled {
		labelColor = style.Muted
	}
	row := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: glyphColor, Bold: true}, Child: glyph},
			ranch.Text{Style: ranch.TextStyle{Color: labelColor, Bold: focused, Underline: focused}, Child: s.Label},
		},
	}
	if !s.Disabled {
		row.OnClick = s.toggle
	}
	return row
}
