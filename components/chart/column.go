package chart

import (
	"strings"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit/components"
)

// ColumnChart draws one vertical bar per entry.
type ColumnChart struct {
	Columns  []Bar
	Height   int
	BarWidth int
	Gap      int
	Max      float64
	Style    components.TextStyle
}

// Measure implements ranch.Element by measuring the chart.
func (c ColumnChart) Measure(constraints ranch.Constraints) ranch.Size {
	return c.tree().Measure(constraints)
}

// Paint implements ranch.Element by painting the chart.
func (c ColumnChart) Paint(p *ranch.Painter) {
	p.Child(c.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

var columnBlocks = [...]rune{' ', '▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

func (c ColumnChart) tree() ranch.Element {
	style := styleOrDefault(c.Style)
	if len(c.Columns) == 0 {
		return emptyChart(style)
	}
	height := c.Height
	if height <= 0 {
		height = 6
	}
	barWidth := c.BarWidth
	if barWidth <= 0 {
		barWidth = 1
	}
	gap := c.Gap
	if gap <= 0 {
		gap = 1
	}
	maximum := c.Max
	if maximum <= 0 {
		for _, column := range c.Columns {
			if column.Value > maximum {
				maximum = column.Value
			}
		}
	}
	if maximum <= 0 {
		maximum = 1
	}
	rows := make([]ranch.Element, 0, height+1)
	for row := 0; row < height; row++ {
		fromBottom := height - 1 - row
		var spans []ranch.Span
		for i, column := range c.Columns {
			if i > 0 {
				spans = appendSpan(spans, strings.Repeat(" ", gap))
			}
			total := int(clamp(column.Value/maximum, 0, 1)*float64(height*8) + 0.5)
			level := min(max(total-fromBottom*8, 0), 8)
			glyph := " "
			if level > 0 {
				glyph = string(columnBlocks[level])
			}
			spans = appendSpan(spans, strings.Repeat(glyph, barWidth), style.Bar)
		}
		rows = append(rows, ranch.Spans{Lines: [][]ranch.Span{spans}})
	}
	hasLabels := false
	for _, column := range c.Columns {
		if column.Label != "" {
			hasLabels = true
			break
		}
	}
	if hasLabels {
		var spans []ranch.Span
		for i, column := range c.Columns {
			if i > 0 {
				spans = appendSpan(spans, strings.Repeat(" ", gap))
			}
			spans = appendSpan(spans, fitLabel(column.Label, barWidth), style.Muted)
		}
		rows = append(rows, ranch.Spans{Lines: [][]ranch.Span{spans}})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: rows,
	}
}

func fitLabel(label string, width int) string {
	if width <= 0 {
		return ""
	}
	runes := []rune(label)
	if len(runes) > width {
		return string(runes[:width])
	}
	padding := width - len(runes)
	left := padding / 2
	right := padding - left
	return strings.Repeat(" ", left) + label + strings.Repeat(" ", right)
}
