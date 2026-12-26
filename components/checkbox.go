package components

import "github.com/bluespada/ranch"

// Checkbox is a controlled checkbox element. The application owns Checked and
// updates it from OnChange, the same way ranch.Input is controlled by Value and
// OnChange.
//
// Space and Enter toggle it while it is focused, and a click toggles it and
// focuses it. Pass Focus and ID when several controls share a Focus manager;
// without a focus manager the checkbox takes keys whenever no other element
// handles them.
type Checkbox struct {
	// Label is the text next to the box.
	Label string
	// Checked draws the checked box.
	Checked bool
	// Indeterminate draws the partial box. Checking clears it.
	Indeterminate bool
	// Disabled mutes the box and ignores keys and clicks.
	Disabled bool
	// Focus and ID connect the checkbox to a focus manager. Nil Focus means
	// the checkbox is always active.
	Focus *ranch.Focus
	ID    string
	// OnChange receives the requested checked state.
	OnChange func(checked bool)
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the row.
func (c Checkbox) Measure(constraints ranch.Constraints) ranch.Size {
	return c.tree().Measure(constraints)
}

// Paint implements ranch.Element by painting the row.
func (c Checkbox) Paint(p *ranch.Painter) {
	p.Child(c.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// OnKey implements ranch.KeyHandler.
func (c Checkbox) OnKey(key ranch.Key) bool {
	if c.Disabled || !keyPress(key) || !controlActive(c.Focus, c.ID) {
		return false
	}
	if key.Code == ranch.KeySpace || key.Code == ranch.KeyEnter {
		c.toggle()
		return true
	}
	return false
}

// toggle requests the next checked state.
func (c Checkbox) toggle() {
	if c.Disabled {
		return
	}
	focusControl(c.Focus, c.ID)
	if c.OnChange != nil {
		c.OnChange(!c.Checked)
	}
}

// Checkbox glyphs from the Ballot Box block: empty, checked with a check, and
// a crossed ballot box for the mixed select-all state.
const (
	checkboxOff   = "☐" // U+2610 BALLOT BOX
	checkboxOn    = "☑" // U+2611 BALLOT BOX WITH CHECK
	checkboxMixed = "☒" // U+2612 BALLOT BOX WITH X
)

// tree draws the box glyph and label as one clickable row.
func (c Checkbox) tree() ranch.Element {
	style := styleOrDefault(c.Style)
	focused := !c.Disabled && controlFocused(c.Focus, c.ID)
	glyph, glyphColor := checkboxOff, style.Muted
	if c.Checked {
		glyph, glyphColor = checkboxOn, style.Bar
	}
	if c.Indeterminate {
		glyph, glyphColor = checkboxMixed, style.Bar
	}
	labelColor := style.Foreground
	if c.Disabled {
		labelColor = style.Muted
	}
	row := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: controlMarkerGap},
		Children: []ranch.Element{
			markerCell(ranch.Text{Style: ranch.TextStyle{Color: glyphColor, Bold: true}, Child: glyph}),
			ranch.Text{Style: ranch.TextStyle{Color: labelColor, Bold: focused, Underline: focused}, Child: c.Label},
		},
	}
	if !c.Disabled {
		row.OnClick = c.toggle
	}
	return row
}
