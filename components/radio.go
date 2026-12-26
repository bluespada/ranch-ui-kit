package components

import "github.com/bluespada/ranch"

// RadioOption is one choice in a RadioGroup.
type RadioOption struct {
	// Value is the value OnChange receives.
	Value string
	// Label is the text next to the radio mark.
	Label string
	// Disabled mutes the option and skips it during keyboard navigation.
	Disabled bool
}

// RadioGroup is a controlled radio group: exactly one option from Options is
// selected by Value. Arrow keys move the selection among enabled options and
// call OnChange, and a click selects an option and focuses the group.
//
// The whole group is one focus stop, so key handling uses Focus and ID the
// same way Checkbox does.
type RadioGroup struct {
	// Options are the choices in display order.
	Options []RadioOption
	// Value is the selected option value.
	Value string
	// Focus and ID connect the group to a focus manager. Nil Focus means the
	// group is always active.
	Focus *ranch.Focus
	ID    string
	// OnChange receives the newly selected value.
	OnChange func(value string)
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the column of options.
func (g RadioGroup) Measure(constraints ranch.Constraints) ranch.Size {
	return g.tree().Measure(constraints)
}

// Paint implements ranch.Element by painting the column of options.
func (g RadioGroup) Paint(p *ranch.Painter) {
	p.Child(g.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// OnKey implements ranch.KeyHandler: up/left and down/right select the
// previous and next enabled option.
func (g RadioGroup) OnKey(key ranch.Key) bool {
	if !keyPress(key) || !controlActive(g.Focus, g.ID) {
		return false
	}
	if key.Code == ranch.KeyUp || key.Code == ranch.KeyLeft {
		return g.move(-1)
	}
	if key.Code == ranch.KeyDown || key.Code == ranch.KeyRight {
		return g.move(1)
	}
	return false
}

// move selects the enabled option delta places from the current one and stops
// at the ends. It reports whether the selection moved.
func (g RadioGroup) move(delta int) bool {
	selected := -1
	for i, option := range g.Options {
		if option.Value == g.Value {
			selected = i
			break
		}
	}
	for i := selected + delta; i >= 0 && i < len(g.Options); i += delta {
		if !g.Options[i].Disabled {
			g.selectValue(g.Options[i].Value)
			return true
		}
	}
	return false
}

// selectValue requests value and focuses the group.
func (g RadioGroup) selectValue(value string) {
	focusControl(g.Focus, g.ID)
	if value == g.Value || g.OnChange == nil {
		return
	}
	g.OnChange(value)
}

// Radio glyphs from the same Ballot Box block as Checkbox: empty and checked
// with a check, so radio and checkbox markers stay consistent.
const (
	radioOff = "☐" // U+2610 BALLOT BOX
	radioOn  = "☑" // U+2611 BALLOT BOX WITH CHECK
)

// tree draws one row per option: the radio glyph and a bold accent label on
// the selected option.
func (g RadioGroup) tree() ranch.Element {
	style := styleOrDefault(g.Style)
	focused := controlFocused(g.Focus, g.ID)
	rows := make([]ranch.Element, len(g.Options))
	for i, option := range g.Options {
		selected := option.Value == g.Value
		mark, markColor := radioOff, style.Muted
		labelColor, bold := style.Foreground, false
		if selected {
			mark, markColor, labelColor, bold = radioOn, style.Bar, style.Bar, true
		}
		if option.Disabled {
			markColor, labelColor, bold = style.Muted, style.Muted, false
		}
		row := ranch.Box{
			Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: controlMarkerGap},
			Children: []ranch.Element{
				markerCell(ranch.Text{Style: ranch.TextStyle{Color: markColor, Bold: selected}, Child: mark}),
				ranch.Text{
					Style: ranch.TextStyle{Color: labelColor, Bold: bold, Underline: selected && focused},
					Child: option.Label,
				},
			},
		}
		if !option.Disabled {
			value := option.Value
			row.OnClick = func() { g.selectValue(value) }
		}
		rows[i] = row
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: rows,
	}
}
