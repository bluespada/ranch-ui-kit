package components

import "github.com/bluespada/ranch"

// Panel draws a bordered panel with an optional title above its content.
type Panel struct {
	// Title is drawn bold at the top of the panel.
	Title string
	// Content is the panel body.
	Content ranch.Element
	// Border is the outline color. Zero uses Style.Muted.
	Border ranch.Color
	// Height fixes the outer height in cells. Zero fits the content.
	Height int
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the panel.
func (p Panel) Measure(c ranch.Constraints) ranch.Size {
	return p.tree().Measure(c)
}

// Paint implements ranch.Element by painting the panel.
func (p Panel) Paint(painter *ranch.Painter) {
	painter.Child(p.tree(), ranch.Rect{Width: painter.Size().Width, Height: painter.Size().Height})
}

// tree builds the panel: an optional title row and the content inside a
// rounded outline.
func (p Panel) tree() ranch.Element {
	style := styleOrDefault(p.Style)
	border := p.Border
	if border == ranch.ColorDefault {
		border = style.Muted
	}
	children := make([]ranch.Element, 0, 2)
	if p.Title != "" {
		children = append(children, ranch.Text{
			Style: ranch.TextStyle{Color: style.Foreground, Bold: true},
			Child: p.Title,
		})
	}
	if p.Content != nil {
		children = append(children, p.Content)
	}
	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:    ranch.StyleFlexCol,
			Border:  ranch.BorderOutline{Variant: ranch.BorderVariantRounded},
			Color:   border,
			Padding: ranch.Padding{Left: 1, Right: 1},
			Height:  p.Height,
		},
		Children: children,
	}
}
