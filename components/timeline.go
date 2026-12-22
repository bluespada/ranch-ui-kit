package components

import "github.com/bluespada/ranch"

// TimelineItem is one entry in a Timeline.
type TimelineItem struct {
	// Time is the left column text, drawn muted.
	Time string
	// Glyph is the marker drawn between the time and the text. Empty draws "●".
	Glyph string
	// Color colors the marker. Zero uses Style.Bar.
	Color ranch.Color
	// Title is the entry title, drawn in the foreground color.
	Title string
	// Detail is the optional line under the title, drawn muted.
	Detail string
}

// Timeline draws an activity feed: a time column, a marker glyph, and the
// entry text.
type Timeline struct {
	// Items are the entries in display order.
	Items []TimelineItem
	// TimeWidth fixes the time column in cells. Zero fits the widest time.
	TimeWidth int
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// Measure implements ranch.Element by measuring the feed.
func (t Timeline) Measure(c ranch.Constraints) ranch.Size {
	return t.tree().Measure(c)
}

// Paint implements ranch.Element by painting the feed.
func (t Timeline) Paint(p *ranch.Painter) {
	p.Child(t.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree builds the feed rows: time, marker, and title with optional detail.
func (t Timeline) tree() ranch.Element {
	style := styleOrDefault(t.Style)
	timeWidth := t.TimeWidth
	if timeWidth <= 0 {
		for _, item := range t.Items {
			timeWidth = max(timeWidth, ranch.StringWidth(item.Time))
		}
	}
	rows := make([]ranch.Element, len(t.Items))
	for i, item := range t.Items {
		glyph := item.Glyph
		if glyph == "" {
			glyph = "●"
		}
		marker := item.Color
		if marker == ranch.ColorDefault {
			marker = style.Bar
		}
		text := make([]ranch.Element, 0, 2)
		text = append(text, ranch.Text{Style: ranch.TextStyle{Color: style.Foreground}, Child: item.Title})
		if item.Detail != "" {
			text = append(text, ranch.Text{Style: ranch.TextStyle{Color: style.Muted}, Child: item.Detail})
		}
		rows[i] = ranch.Box{
			Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
			Children: []ranch.Element{
				ranch.Box{
					Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Width: timeWidth},
					Children: []ranch.Element{ranch.Text{Style: ranch.TextStyle{Color: style.Muted}, Child: item.Time}},
				},
				ranch.Text{Style: ranch.TextStyle{Color: marker}, Child: glyph},
				ranch.Box{
					Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Grow: 1, Shrink: 1},
					Children: text,
				},
			},
		}
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 1},
		Children: rows,
	}
}
