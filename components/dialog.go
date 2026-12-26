package components

import "github.com/bluespada/ranch"

// Dialog is a modal popup: a titled bordered panel with a message, an optional
// body element, and a row of actions. Open it with ranch.ShowModal and close it
// with ranch.Pop from OnSelect or OnCancel.
//
// Left, Right, Tab, and Shift+Tab move the selection, Enter and Space confirm
// it, and Esc cancels.
type Dialog struct {
	// Title is the bold heading.
	Title string
	// Message is the body text under the title.
	Message string
	// Content is an optional element under the message.
	Content ranch.Element
	// Actions are the button labels.
	Actions []string
	// Selected is the index of the highlighted action.
	Selected int
	// OnChange receives the new index when the selection moves.
	OnChange func(index int)
	// OnSelect receives the chosen index when Enter or Space confirms it.
	OnSelect func(index int)
	// OnCancel runs on Esc.
	OnCancel func()
	// Accent colors the border, title, and selected action. Zero uses Style.Bar.
	Accent ranch.Color
	// Width is the panel width in cells. Zero uses 46.
	Width int
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the panel.
func (d Dialog) Measure(c ranch.Constraints) ranch.Size {
	return d.tree().Measure(c)
}

// Paint implements ranch.Element by painting the panel.
func (d Dialog) Paint(p *ranch.Painter) {
	p.Child(d.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// OnKey implements ranch.KeyHandler.
func (d Dialog) OnKey(key ranch.Key) bool {
	if key.Kind == ranch.KeyRelease {
		return false
	}
	if key.Code == ranch.KeyLeft || key.Code == ranch.KeyUp {
		if key.Mods != 0 {
			return false
		}
		d.move(-1)
		return true
	}
	if key.Code == ranch.KeyRight || key.Code == ranch.KeyDown {
		if key.Mods != 0 {
			return false
		}
		d.move(1)
		return true
	}
	if key.Code == ranch.KeyTab {
		if key.Mods.Contains(ranch.ModShift) {
			d.move(-1)
		} else {
			d.move(1)
		}
		return true
	}
	if key.Code == ranch.KeyEnter || key.Code == ranch.KeySpace {
		if key.Mods != 0 || len(d.Actions) == 0 {
			return false
		}
		if d.OnSelect != nil {
			d.OnSelect(d.Selected)
		}
		return true
	}
	if key.Code == ranch.KeyEsc {
		if key.Mods != 0 && key.Mods != ranch.ModAlt {
			return false
		}
		if d.OnCancel != nil {
			d.OnCancel()
		}
		return true
	}
	return false
}

// move reports the next action index to OnChange.
func (d Dialog) move(delta int) {
	if len(d.Actions) == 0 {
		return
	}
	next := (d.Selected + delta + len(d.Actions)) % len(d.Actions)
	if d.OnChange != nil {
		d.OnChange(next)
	}
}

// tree builds the titled panel: the heading, message, optional content, and
// the action row.
func (d Dialog) tree() ranch.Element {
	style := styleOrDefault(d.Style)
	accent := d.Accent
	if accent == ranch.ColorDefault {
		accent = style.Bar
	}
	width := d.Width
	if width <= 0 {
		width = 46
	}
	children := make([]ranch.Element, 0, 4)
	if d.Title != "" {
		children = append(children, ranch.Text{
			Style: ranch.TextStyle{Color: accent, Bold: true},
			Child: d.Title,
		})
	}
	if d.Message != "" {
		children = append(children, ranch.Text{
			Style: ranch.TextStyle{Color: style.Foreground},
			Child: d.Message,
		})
	}
	if d.Content != nil {
		children = append(children, d.Content)
	}
	if len(d.Actions) > 0 {
		children = append(children, d.actionRow(style, accent))
	}
	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:       ranch.StyleFlexCol,
			Gap:        1,
			Width:      width,
			Padding:    ranch.Padding{Top: 1, Bottom: 1, Left: 2, Right: 2},
			Border:     ranch.BorderOutline{Variant: ranch.BorderVariantRounded},
			Color:      accent,
			Background: style.Background,
		},
		Children: children,
	}
}

// actionRow draws the actions right aligned, with the selected one reversed.
func (d Dialog) actionRow(style TextStyle, accent ranch.Color) ranch.Element {
	buttons := make([]ranch.Element, 0, len(d.Actions))
	for i, label := range d.Actions {
		textStyle := ranch.TextStyle{Color: style.Muted}
		text := " " + label + " "
		if i == d.Selected {
			textStyle = ranch.TextStyle{Color: style.Background, Background: accent, Bold: true}
		}
		buttons = append(buttons, ranch.Text{Style: textStyle, Child: text})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 2, Justify: ranch.JustifyEnd},
		Children: buttons,
	}
}
