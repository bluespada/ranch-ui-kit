package components

import "github.com/bluespada/ranch"

// Gutter is a role glyph prefix for MessageContent.Prefix: the glyph drawn
// bold in Color. Assign it to Prefix and let PrefixStyle animate it:
//
//	components.MessageContent{
//	    PrefixStyle: components.PrefixShimmerWave,
//	    Prefix:      components.Gutter{Glyph: "•", Color: colors.Accent},
//	    ...
//	}
type Gutter struct {
	// Glyph is the role glyph, such as "›" for user or "•" for assistant.
	// Prefer plain narrow glyphs: star and gear symbols can render double
	// width in some terminal fonts and push the gutter out of its column.
	Glyph string
	// Color is the glyph color.
	Color ranch.Color
}

// Measure implements ranch.Element by measuring the glyph.
func (g Gutter) Measure(c ranch.Constraints) ranch.Size {
	return g.text().Measure(c)
}

// Paint implements ranch.Element by drawing the glyph.
func (g Gutter) Paint(p *ranch.Painter) {
	p.Child(g.text(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// text returns the glyph as a bold Text in the gutter color.
func (g Gutter) text() ranch.Text {
	return ranch.Text{
		Style: ranch.TextStyle{Bold: true, Color: g.Color},
		Child: g.Glyph,
	}
}
