package components

import (
	"fmt"
	"strings"

	"github.com/bluespada/ranch"
)

// progressWidth is how many cells a Progress bar spans when Width is zero.
const progressWidth = 24

// Progress draws a determinate bar: filled cells for Value and dim empty cells
// for the rest.
type Progress struct {
	// Value is the progress from 0 to 1. Values outside the range are clamped.
	Value float64
	// Width is the bar width in cells. Zero uses 24.
	Width int
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
	// Label draws the percentage after the bar.
	Label bool
}

// Measure implements ranch.Element by measuring the bar.
func (p Progress) Measure(c ranch.Constraints) ranch.Size {
	return p.tree().Measure(c)
}

// Paint implements ranch.Element by painting the bar.
func (p Progress) Paint(painter *ranch.Painter) {
	painter.Child(p.tree(), ranch.Rect{Width: painter.Size().Width, Height: painter.Size().Height})
}

// tree builds the bar: filled cells in the bar color, empty cells dim.
func (p Progress) tree() ranch.Element {
	style := styleOrDefault(p.Style)
	value := min(max(p.Value, 0), 1)
	width := p.Width
	if width <= 0 {
		width = progressWidth
	}
	filled := int(value*float64(width) + 0.5)
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	children := []ranch.Element{
		ranch.Text{Style: ranch.TextStyle{Color: style.Bar}, Child: bar},
	}
	if p.Label {
		children = append(children, ranch.Text{
			Style: ranch.TextStyle{Color: style.Muted},
			Child: fmt.Sprintf("%d%%", int(value*100+0.5)),
		})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
		Children: children,
	}
}
