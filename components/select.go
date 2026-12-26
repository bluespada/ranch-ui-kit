package components

import "github.com/bluespada/ranch"

// SelectOption is one choice in a Select.
type SelectOption struct {
	// Value is the value OnChange receives.
	Value string
	// Label is the text shown in the field and the list.
	Label string
	// Disabled mutes the option and skips it during keyboard navigation.
	Disabled bool
}

// Select is a controlled dropdown element. Value is the selected option and
// Open is owned by the application and updated through OnOpenChange; the list
// draws inline under the field, so it needs no overlay.
//
// Down/Right/Enter/Space open the list; while it is open Up and Down move the
// selection among enabled options, and Enter, Space, Esc, or Left close it. A
// header click opens or closes the list and an option click selects it.
type Select struct {
	// Options are the choices in display order.
	Options []SelectOption
	// Value is the selected option value.
	Value string
	// Open shows the option list under the field.
	Open bool
	// Disabled mutes the field and ignores keys and clicks.
	Disabled bool
	// Placeholder is drawn when no option is selected. Zero uses "select...".
	Placeholder string
	// Focus and ID connect the select to a focus manager. Nil Focus means the
	// select is always active.
	Focus *ranch.Focus
	ID    string
	// OnChange receives the newly selected value.
	OnChange func(value string)
	// OnOpenChange receives the requested open state.
	OnOpenChange func(open bool)
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the field and open list.
func (s Select) Measure(constraints ranch.Constraints) ranch.Size {
	return s.tree().Measure(constraints)
}

// Paint implements ranch.Element by painting the field and open list.
func (s Select) Paint(p *ranch.Painter) {
	p.Child(s.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// OnKey implements ranch.KeyHandler.
func (s Select) OnKey(key ranch.Key) bool {
	if s.Disabled || !keyPress(key) || !controlActive(s.Focus, s.ID) {
		return false
	}
	if !s.Open {
		if key.Code == ranch.KeyDown || key.Code == ranch.KeyRight || key.Code == ranch.KeyEnter || key.Code == ranch.KeySpace {
			s.setOpen(true)
			return true
		}
		return false
	}
	if key.Code == ranch.KeyUp {
		return s.move(-1)
	}
	if key.Code == ranch.KeyDown {
		return s.move(1)
	}
	if key.Code == ranch.KeyEnter || key.Code == ranch.KeySpace || key.Code == ranch.KeyEsc || key.Code == ranch.KeyLeft {
		s.setOpen(false)
		return true
	}
	return false
}

// setOpen requests open and focuses the select.
func (s Select) setOpen(open bool) {
	focusControl(s.Focus, s.ID)
	if open == s.Open || s.OnOpenChange == nil {
		return
	}
	s.OnOpenChange(open)
}

// move selects the enabled option delta places from the current one, stops at
// the ends, and reports whether the selection moved.
func (s Select) move(delta int) bool {
	selected := -1
	for i, option := range s.Options {
		if option.Value == s.Value {
			selected = i
			break
		}
	}
	for i := selected + delta; i >= 0 && i < len(s.Options); i += delta {
		if !s.Options[i].Disabled {
			s.selectValue(s.Options[i].Value)
			return true
		}
	}
	return false
}

// selectValue requests value and focuses the select.
func (s Select) selectValue(value string) {
	focusControl(s.Focus, s.ID)
	if value == s.Value || s.OnChange == nil {
		return
	}
	s.OnChange(value)
}

// tree draws the field row and, when Open, the option list below it.
func (s Select) tree() ranch.Element {
	style := styleOrDefault(s.Style)
	focused := !s.Disabled && controlFocused(s.Focus, s.ID)
	label, labelColor := s.Placeholder, style.Muted
	if label == "" {
		label = "select..."
	}
	for _, option := range s.Options {
		if option.Value == s.Value {
			label, labelColor = option.Label, style.Foreground
			break
		}
	}
	if s.Disabled {
		labelColor = style.Muted
	}
	arrow := "▾"
	if s.Open {
		arrow = "▴"
	}
	header := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: labelColor, Bold: focused, Underline: focused}, Child: label},
			ranch.Text{Style: ranch.TextStyle{Color: style.Muted}, Child: arrow},
		},
	}
	children := []ranch.Element{header}
	if !s.Disabled {
		header.OnClick = func() { s.setOpen(!s.Open) }
		children[0] = header
	}
	if s.Open {
		rows := make([]ranch.Element, len(s.Options))
		for i, option := range s.Options {
			selected := option.Value == s.Value
			optionColor, bold := style.Foreground, false
			var marker ranch.Element
			if selected {
				marker = ranch.Text{Style: ranch.TextStyle{Color: style.Bar, Bold: true}, Child: "›"}
				optionColor, bold = style.Bar, true
			}
			if option.Disabled {
				optionColor, bold = style.Muted, false
			}
			row := ranch.Box{
				Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
				Children: []ranch.Element{
					markerCell(marker),
					ranch.Text{Style: ranch.TextStyle{Color: optionColor, Bold: bold}, Child: option.Label},
				},
			}
			if !option.Disabled {
				value := option.Value
				row.OnClick = func() {
					s.selectValue(value)
					s.setOpen(false)
				}
			}
			rows[i] = row
		}
		children = append(children, ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Padding: ranch.Padding{Left: 2}},
			Children: rows,
		})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: children,
	}
}
