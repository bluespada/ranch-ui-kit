package components

import "github.com/bluespada/ranch"

// Stat is a metric card: a muted label, a bold value, and an optional trend
// line with a glyph and a delta.
type Stat struct {
	// Label is the metric name drawn muted on the first row.
	Label string
	// Value is the metric value drawn bold under the label.
	Value string
	// Trend is the glyph before Delta, such as "▲" or "▼". Empty draws none.
	Trend string
	// Delta is the change text, such as "12.4%". Empty hides the trend line.
	Delta string
	// TrendColor colors the trend line. Zero uses Style.Muted.
	TrendColor ranch.Color
	// ValueColor colors the value. Zero uses Style.Foreground.
	ValueColor ranch.Color
	// Extra is an optional element under the trend line, such as a small chart.
	Extra ranch.Element
	// Width fixes the card width in cells. Zero fits the content.
	Width int
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the card.
func (s Stat) Measure(c ranch.Constraints) ranch.Size {
	return s.tree().Measure(c)
}

// Paint implements ranch.Element by painting the card.
func (s Stat) Paint(p *ranch.Painter) {
	p.Child(s.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree builds the card: label, value, trend line, and optional extra element.
func (s Stat) tree() ranch.Element {
	style := styleOrDefault(s.Style)
	valueColor := s.ValueColor
	if valueColor == ranch.ColorDefault {
		valueColor = style.Foreground
	}
	trendColor := s.TrendColor
	if trendColor == ranch.ColorDefault {
		trendColor = style.Muted
	}
	children := []ranch.Element{
		ranch.Text{Style: ranch.TextStyle{Color: style.Muted}, Child: s.Label},
		ranch.Text{Style: ranch.TextStyle{Color: valueColor, Bold: true}, Child: s.Value},
	}
	if s.Delta != "" {
		trend := make([]ranch.Element, 0, 2)
		if s.Trend != "" {
			trend = append(trend, ranch.Text{
				Style: ranch.TextStyle{Color: trendColor, Bold: true},
				Child: s.Trend,
			})
		}
		trend = append(trend, ranch.Text{
			Style: ranch.TextStyle{Color: trendColor},
			Child: s.Delta,
		})
		children = append(children, ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
			Children: trend,
		})
	}
	if s.Extra != nil {
		children = append(children, s.Extra)
	}
	return ranch.Box{
		Style: ranch.BoxStyle{
			Flex:    ranch.StyleFlexCol,
			Width:   s.Width,
			Padding: ranch.Padding{Left: 1, Right: 1},
		},
		Children: children,
	}
}
