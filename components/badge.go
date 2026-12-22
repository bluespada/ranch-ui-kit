package components

import "github.com/bluespada/ranch"

// Badge draws a short status label in a filled chip with one cell of padding
// on each side. A zero Color uses the style background and a zero Background
// uses the style muted color, so a badge reads as a chip apart from body text.
type Badge struct {
	// Text is the badge label.
	Text string
	// Color is the label color. Zero uses Style.Background.
	Color ranch.Color
	// Background is the chip fill. Zero uses Style.Muted.
	Background ranch.Color
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the chip.
func (b Badge) Measure(c ranch.Constraints) ranch.Size {
	return b.tree().Measure(c)
}

// Paint implements ranch.Element by painting the chip.
func (b Badge) Paint(p *ranch.Painter) {
	p.Child(b.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree builds the chip: the label in one padded row.
func (b Badge) tree() ranch.Element {
	style := styleOrDefault(b.Style)
	label, background := b.Color, b.Background
	if label == ranch.ColorDefault {
		label = style.Background
	}
	if background == ranch.ColorDefault {
		background = style.Muted
	}
	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:       ranch.StyleFlexRow,
			Padding:    ranch.Padding{Left: 1, Right: 1},
			Background: background,
		},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: label, Background: background, Bold: true}, Child: b.Text},
		},
	}
}
