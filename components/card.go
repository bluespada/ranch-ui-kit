package components

import "github.com/bluespada/ranch"

// CardShape selects the corner style of a Card border.
type CardShape uint8

// Card shapes.
const (
	// CardShapeRounded draws rounded corners.
	CardShapeRounded CardShape = iota
	// CardShapeSquare draws square corners.
	CardShapeSquare
)

// Card is the bordered container. Its children stack inside it without a gap,
// like CardHeader, CardBody, and CardFooter. The sections bring their own
// padding, so a header divider spans the full inner width.
type Card struct {
	// Children are the card sections in display order.
	Children []ranch.Element
	// Shape selects rounded or square corners.
	Shape CardShape
	// Selected draws the border in the accent color.
	Selected bool
	// Width fixes the card width in cells. Zero fits the content.
	Width int
	// Height fixes the outer height in cells. Zero fits the content.
	Height int
	// Border is the outline color. Zero uses Style.Muted.
	Border ranch.Color
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the card.
func (c Card) Measure(constraints ranch.Constraints) ranch.Size {
	return c.tree().Measure(constraints)
}

// Paint implements ranch.Element by painting the card.
func (c Card) Paint(p *ranch.Painter) {
	p.Child(c.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree builds the bordered card around its children.
func (c Card) tree() ranch.Element {
	style := styleOrDefault(c.Style)
	variant := ranch.BorderVariantRounded
	if c.Shape == CardShapeSquare {
		variant = ranch.BorderVariantSquare
	}
	border := c.Border
	if border == ranch.ColorDefault {
		border = style.Muted
	}
	if c.Selected {
		border = style.Bar
	}
	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:   ranch.StyleFlexCol,
			Width:  c.Width,
			Height: c.Height,
			Border: ranch.BorderOutline{Variant: variant},
			Color:  border,
		},
		Children: c.Children,
	}
}

// CardHeader draws a card heading: a bold title, an optional muted description
// under it, an optional muted meta label right aligned on the title row, and a
// divider across the full width of the card under the heading.
type CardHeader struct {
	// Title is drawn bold in the foreground color.
	Title string
	// Description is drawn muted under the title when set.
	Description string
	// Meta is drawn muted on the title row, right aligned.
	Meta string
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the heading and its divider.
func (h CardHeader) Measure(c ranch.Constraints) ranch.Size {
	return h.tree().Measure(c)
}

// Paint implements ranch.Element by painting the heading.
func (h CardHeader) Paint(p *ranch.Painter) {
	p.Child(h.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree builds the padded heading and the full-width divider row.
func (h CardHeader) tree() ranch.Element {
	style := styleOrDefault(h.Style)
	children := make([]ranch.Element, 0, 3)
	if h.Title != "" || h.Meta != "" {
		row := make([]ranch.Element, 0, 2)
		if h.Title != "" {
			row = append(row, ranch.Text{
				Style: ranch.TextStyle{Color: style.Foreground, Bold: true},
				Child: h.Title,
			})
		}
		if h.Meta != "" {
			row = append(row, ranch.Text{
				Style: ranch.TextStyle{Color: style.Muted},
				Child: h.Meta,
			})
		}
		children = append(children, ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1, Justify: ranch.JustifySpaceBetween},
			Children: row,
		})
	}
	if h.Description != "" {
		children = append(children, ranch.Text{
			Style: ranch.TextStyle{Color: style.Muted},
			Child: h.Description,
		})
	}
	if len(children) == 0 {
		return ranch.Separator{Color: style.Muted}
	}
	padded := ranch.Box{
		Style: ranch.BoxStyle{
			Flex:    ranch.StyleFlexCol,
			Padding: ranch.Padding{Top: 1, Bottom: 1, Left: 1, Right: 1},
		},
		Children: children,
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: []ranch.Element{padded, ranch.Separator{Color: style.Muted}},
	}
}

// CardBody holds the card content between the header and the footer with one
// cell of padding on each side.
type CardBody struct {
	// Content is the body element.
	Content ranch.Element
}

// Measure implements ranch.Element by measuring the padded body.
func (b CardBody) Measure(c ranch.Constraints) ranch.Size {
	return b.tree().Measure(c)
}

// Paint implements ranch.Element by painting the padded body.
func (b CardBody) Paint(p *ranch.Painter) {
	p.Child(b.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree builds the padded body around the content.
func (b CardBody) tree() ranch.Element {
	if b.Content == nil {
		return ranch.Box{Style: ranch.BoxStyle{Flex: ranch.StyleFlexCol}}
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Padding: ranch.Padding{Top: 1, Bottom: 1, Left: 1, Right: 1}},
		Children: []ranch.Element{b.Content},
	}
}

// CardFooter draws the muted footer line of a card, with an optional
// right-aligned meta label.
type CardFooter struct {
	// Text is the muted footer text on the left.
	Text string
	// Meta is the muted footer text on the right.
	Meta string
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the footer.
func (f CardFooter) Measure(c ranch.Constraints) ranch.Size {
	return f.tree().Measure(c)
}

// Paint implements ranch.Element by painting the footer.
func (f CardFooter) Paint(p *ranch.Painter) {
	p.Child(f.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree builds the padded footer row.
func (f CardFooter) tree() ranch.Element {
	style := styleOrDefault(f.Style)
	muted := ranch.TextStyle{Color: style.Muted}
	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:    ranch.StyleFlexRow,
			Gap:     1,
			Justify: ranch.JustifySpaceBetween,
			Padding: ranch.Padding{Bottom: 1, Left: 1, Right: 1},
		},
		Children: []ranch.Element{
			ranch.Text{Style: muted, Child: f.Text},
			ranch.Text{Style: muted, Child: f.Meta},
		},
	}
}
