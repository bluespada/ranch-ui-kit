package components

import "github.com/bluespada/ranch"

// EmptyState draws a placeholder for an empty pane: an optional glyph, a
// title, and an optional hint line.
type EmptyState struct {
	// Glyph is drawn above the title in the bar color.
	Glyph string
	// Title is the main line, drawn bold in the foreground color.
	Title string
	// Hint is the secondary line under the title.
	Hint string
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the placeholder.
func (e EmptyState) Measure(c ranch.Constraints) ranch.Size {
	return e.tree().Measure(c)
}

// Paint implements ranch.Element by painting the placeholder.
func (e EmptyState) Paint(p *ranch.Painter) {
	p.Child(e.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree builds the glyph, title, and hint stacked in a column.
func (e EmptyState) tree() ranch.Element {
	style := styleOrDefault(e.Style)
	children := make([]ranch.Element, 0, 3)
	if e.Glyph != "" {
		children = append(children, ranch.Text{
			Style: ranch.TextStyle{Color: style.Bar},
			Child: e.Glyph,
		})
	}
	if e.Title != "" {
		children = append(children, ranch.Text{
			Style: ranch.TextStyle{Color: style.Foreground, Bold: true},
			Child: e.Title,
		})
	}
	if e.Hint != "" {
		children = append(children, ranch.Text{
			Style: ranch.TextStyle{Color: style.Muted},
			Child: e.Hint,
		})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: children,
	}
}
