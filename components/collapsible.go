package components

import "github.com/bluespada/ranch"

// Collapsible draws a disclosure header and its content. The caller owns the
// Open state: toggle it on a key and pass it back in.
type Collapsible struct {
	// Title is the header text.
	Title string
	// Content is shown under the header while Open is set.
	Content ranch.Element
	// Open draws the content under the header.
	Open bool
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the header and content.
func (c Collapsible) Measure(constraints ranch.Constraints) ranch.Size {
	return c.tree().Measure(constraints)
}

// Paint implements ranch.Element by painting the header and content.
func (c Collapsible) Paint(p *ranch.Painter) {
	p.Child(c.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree builds the header row and, while open, the indented content.
func (c Collapsible) tree() ranch.Element {
	style := styleOrDefault(c.Style)
	marker := "▸"
	if c.Open {
		marker = "▾"
	}
	header := ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: style.Muted}, Child: marker},
			ranch.Text{Style: ranch.TextStyle{Color: style.Foreground, Bold: c.Open}, Child: c.Title},
		},
	}
	children := []ranch.Element{header}
	if c.Open && c.Content != nil {
		children = append(children, ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Padding: ranch.Padding{Left: 2}},
			Children: []ranch.Element{c.Content},
		})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: children,
	}
}
