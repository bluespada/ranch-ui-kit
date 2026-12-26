package components

import "github.com/bluespada/ranch"

// Button is a focusable action button. Enter, Space, and a click run OnPress.
type Button struct {
	// Label is the button text.
	Label string
	// Primary draws the outline and label in the accent color. Zero uses a
	// muted outline with a foreground label.
	Primary bool
	// Disabled mutes the button and ignores keys and clicks.
	Disabled bool
	// Focus and ID connect the button to a focus manager. Nil Focus means the
	// button is always active.
	Focus *ranch.Focus
	ID    string
	// OnPress runs when the button is pressed.
	OnPress func()
	// Color overrides the accent used for the fill, outline, and focus. Zero
	// uses Style.Bar.
	Color ranch.Color
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the button.
func (b Button) Measure(c ranch.Constraints) ranch.Size {
	return b.tree().Measure(c)
}

// Paint implements ranch.Element by painting the button.
func (b Button) Paint(p *ranch.Painter) {
	p.Child(b.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// OnKey implements ranch.KeyHandler: Enter and Space press the button.
func (b Button) OnKey(key ranch.Key) bool {
	if b.Disabled || !keyPress(key) || !controlActive(b.Focus, b.ID) {
		return false
	}
	if key.Code == ranch.KeyEnter || key.Code == ranch.KeySpace {
		b.press()
		return true
	}
	return false
}

// press runs the press callback and focuses the button.
func (b Button) press() {
	if b.Disabled {
		return
	}
	focusControl(b.Focus, b.ID)
	if b.OnPress != nil {
		b.OnPress()
	}
}

// tree builds the button: a filled chip for Primary and an outlined chip
// otherwise, both with the accent applied when focused.
func (b Button) tree() ranch.Element {
	style := styleOrDefault(b.Style)
	accent := b.Color
	if accent == ranch.ColorDefault {
		accent = style.Bar
	}
	focused := !b.Disabled && controlFocused(b.Focus, b.ID)
	box, text := buttonColors(b.Disabled, b.Primary, focused, style, accent)
	row := ranch.Box{
		Style:    box,
		Children: []ranch.Element{ranch.Text{Style: text, Child: b.Label}},
	}
	if !b.Disabled {
		row.OnClick = b.press
	}
	return row
}

// buttonColors returns the chip and label styles for the button state.
func buttonColors(disabled, primary, focused bool, style TextStyle, accent ranch.Color) (ranch.BoxStyle, ranch.TextStyle) {
	box := ranch.BoxStyle{
		Flex:    ranch.StyleFlexRow,
		Padding: ranch.Padding{Left: 2, Right: 2},
		Border:  ranch.BorderOutline{Variant: ranch.BorderVariantRounded},
	}
	text := ranch.TextStyle{Color: style.Foreground, Bold: focused}
	if disabled {
		box.Color = style.Muted
		return box, ranch.TextStyle{Color: style.Muted}
	}
	if primary {
		box.Color = accent
		return box, ranch.TextStyle{Color: accent, Bold: true}
	}
	box.Color = style.Muted
	if focused {
		box.Color = accent
		text.Color = accent
		text.Bold = true
	}
	return box, text
}
