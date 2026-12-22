package chart

import (
	"fmt"
	"strings"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit/components"
)

// Bar is one labeled value in a BarChart.
type Bar struct {
	Label string
	Value float64
}

// BarChart draws one horizontal bar per entry.
type BarChart struct {
	Bars  []Bar
	Width int
	Max   float64
	Label bool
	Style components.TextStyle
}

// Measure implements ranch.Element by measuring the chart.
func (c BarChart) Measure(constraints ranch.Constraints) ranch.Size {
	return c.tree().Measure(constraints)
}

// Paint implements ranch.Element by painting the chart.
func (c BarChart) Paint(p *ranch.Painter) {
	p.Child(c.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

func (c BarChart) tree() ranch.Element {
	style := styleOrDefault(c.Style)
	if len(c.Bars) == 0 {
		return emptyChart(style)
	}
	width := c.Width
	if width <= 0 {
		width = 24
	}
	maximum := c.Max
	if maximum <= 0 {
		for _, bar := range c.Bars {
			if bar.Value > maximum {
				maximum = bar.Value
			}
		}
	}
	if maximum <= 0 {
		maximum = 1
	}
	labelWidth := 0
	for _, bar := range c.Bars {
		labelWidth = max(labelWidth, ranch.StringWidth(bar.Label))
	}
	rows := make([]ranch.Element, 0, len(c.Bars))
	for _, bar := range c.Bars {
		filled := int(clamp(bar.Value/maximum, 0, 1)*float64(width) + 0.5)
		spans := []ranch.Span{
			{Text: strings.Repeat("█", filled), Style: ranch.TextStyle{Color: style.Bar}},
			{Text: strings.Repeat("░", width-filled), Style: ranch.TextStyle{Color: style.Muted}},
		}
		children := make([]ranch.Element, 0, 3)
		if labelWidth > 0 {
			padded := bar.Label + strings.Repeat(" ", max(labelWidth-ranch.StringWidth(bar.Label), 0))
			children = append(children, ranch.Box{
				Style:    ranch.BoxStyle{Width: labelWidth},
				Children: []ranch.Element{ranch.Text{Style: ranch.TextStyle{Color: style.Foreground}, Child: padded}},
			})
		}
		children = append(children, ranch.Spans{Lines: [][]ranch.Span{spans}})
		if c.Label {
			children = append(children, ranch.Text{
				Style: ranch.TextStyle{Color: style.Muted},
				Child: fmt.Sprintf("%g", bar.Value),
			})
		}
		rows = append(rows, ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
			Children: children,
		})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: rows,
	}
}
