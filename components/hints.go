package components

import "github.com/bluespada/ranch"

// KeyHint is one key binding shown by Hints: the key in a filled cap and the
// action label after it.
type KeyHint struct {
	// Key is the key name drawn in the cap, such as "space" or "q".
	Key string
	// Label is the action the key runs, drawn muted after the cap.
	Label string
}

// Hints draws a row of key binding hints. Each key sits in a filled cap that
// uses the muted color as background with background-colored text, so bindings
// read as a distinct chip row apart from body text.
type Hints struct {
	// Items are the bindings in display order.
	Items []KeyHint
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the hint row.
func (h Hints) Measure(c ranch.Constraints) ranch.Size {
	return h.tree().Measure(c)
}

// Paint implements ranch.Element by painting the hint row.
func (h Hints) Paint(p *ranch.Painter) {
	p.Child(h.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree lays out the caps and labels in one row with a cell gap.
func (h Hints) tree() ranch.Element {
	style := styleOrDefault(h.Style)
	items := make([]ranch.Element, len(h.Items))
	for i, item := range h.Items {
		cap := ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Padding: ranch.Padding{Left: 1, Right: 1}, Background: style.Muted},
			Children: []ranch.Element{ranch.Text{Style: ranch.TextStyle{Color: style.Background}, Child: item.Key}},
		}
		children := []ranch.Element{cap}
		if item.Label != "" {
			children = append(children, ranch.Text{Style: ranch.TextStyle{Color: style.Muted}, Child: item.Label})
		}
		items[i] = ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow},
			Children: children,
		}
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 2},
		Children: items,
	}
}
