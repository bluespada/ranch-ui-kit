package components

import "github.com/bluespada/ranch"

// Spans draws styled text runs wrapped at word boundaries to the width it is
// given. ranch.Spans breaks a line at the cell that overflows, which splits
// words in half; Spans keeps each word whole and moves it to the next line
// when it does not fit, clipping a word wider than the line at the edge.
type Spans struct {
	// Lines are the runs in display order. Each line is one paragraph.
	Lines [][]ranch.Span
}

// wrap returns the lines of the spans wrapped at width.
func (s Spans) wrap(width int) [][]ranch.Span {
	lines := make([][]ranch.Span, 0, len(s.Lines))
	for _, line := range s.Lines {
		for _, wrapped := range wrapCells(cellsOf(line), width) {
			lines = append(lines, spansOf(wrapped))
		}
	}
	return lines
}

// Measure implements ranch.Element by wrapping at the maximum width.
func (s Spans) Measure(c ranch.Constraints) ranch.Size {
	lines := s.wrap(c.MaxWidth)
	size := ranch.Size{Height: len(lines)}
	for _, line := range lines {
		width := 0
		for _, span := range line {
			width += ranch.StringWidth(span.Text)
		}
		size.Width = max(size.Width, width)
	}
	return size
}

// Paint implements ranch.Element by wrapping at the rect width.
func (s Spans) Paint(p *ranch.Painter) {
	lines := s.wrap(p.Size().Width)
	p.Child(ranch.Spans{Lines: lines}, ranch.Rect{Width: p.Size().Width, Height: len(lines)})
}
