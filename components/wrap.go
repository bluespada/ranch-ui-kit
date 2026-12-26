package components

import (
	"github.com/bluespada/ranch"
)

// styledRune is one rune with the style it draws in.
type styledRune struct {
	r     rune
	style ranch.TextStyle
}

// wordWrap draws styled runes wrapped at word boundaries to the width it is
// given. ranch.Spans breaks a line at the cell that overflows, which splits
// words in half; wordWrap keeps words whole and clips a word wider than a full
// line at the line edge.
type wordWrap struct {
	cells []styledRune
	// cache shares the last wrap result between Measure and Paint of the same
	// frame; it is nil for a literal wordWrap, which simply wraps each call.
	cache *wrapCache
}

// wrapCache holds one wrapped result for the width it was wrapped at, plus the
// Spans element built from it, so a steady Paint reuses both.
type wrapCache struct {
	width   int
	lines   [][]styledRune
	ready   bool
	element ranch.Element
}

// wrapped returns the lines wrapped at width, reusing the cached pass when the
// width matches.
func (w wordWrap) wrapped(width int) [][]styledRune {
	if w.cache != nil && w.cache.ready && w.cache.width == width {
		return w.cache.lines
	}
	lines := wrapCells(w.cells, width)
	if w.cache != nil {
		w.cache.width = width
		w.cache.lines = lines
		w.cache.ready = true
		spans := make([][]ranch.Span, len(lines))
		for i, line := range lines {
			spans[i] = spansOf(line)
		}
		w.cache.element = ranch.Spans{Lines: spans}
	}
	return lines
}

// cellsOf flattens spans into styled runes.
func cellsOf(spans []ranch.Span) []styledRune {
	count := 0
	for _, span := range spans {
		count += len([]rune(span.Text))
	}
	cells := make([]styledRune, 0, count)
	for _, span := range spans {
		for _, r := range span.Text {
			cells = append(cells, styledRune{r: r, style: span.Style})
		}
	}
	return cells
}

// Measure implements ranch.Element: wrap at MaxWidth and report the widest line
// and the line count.
func (w wordWrap) Measure(c ranch.Constraints) ranch.Size {
	lines := w.wrapped(c.MaxWidth)
	size := ranch.Size{Height: len(lines)}
	for _, line := range lines {
		size.Width = max(size.Width, lineWidth(line))
	}
	return size
}

// Paint implements ranch.Element: wrap at the rect width and draw the lines.
func (w wordWrap) Paint(p *ranch.Painter) {
	lines := w.wrapped(p.Size().Width)
	rect := ranch.Rect{Width: p.Size().Width, Height: len(lines)}
	if w.cache != nil && w.cache.element != nil {
		p.Child(w.cache.element, rect)
		return
	}
	spans := make([][]ranch.Span, len(lines))
	for i, line := range lines {
		spans[i] = spansOf(line)
	}
	p.Child(ranch.Spans{Lines: spans}, rect)
}

// lineWidth reports the cell width of one wrapped line.
func lineWidth(line []styledRune) int {
	width := 0
	for _, cell := range line {
		width += ranch.RuneWidth(cell.r)
	}
	return width
}

// spansOf merges consecutive cells with the same style back into spans.
func spansOf(line []styledRune) []ranch.Span {
	if len(line) == 0 {
		return nil
	}
	spans := make([]ranch.Span, 0, 4)
	start := 0
	for i := 1; i <= len(line); i++ {
		if i < len(line) && line[i].style == line[start].style {
			continue
		}
		runes := make([]rune, i-start)
		for j := start; j < i; j++ {
			runes[j-start] = line[j].r
		}
		spans = append(spans, ranch.Span{Text: string(runes), Style: line[start].style})
		start = i
	}
	return spans
}

// wrapCells breaks cells into lines no wider than width, keeping words whole
// where they fit. A width of zero or less puts everything on one line.
func wrapCells(cells []styledRune, width int) [][]styledRune {
	if len(cells) == 0 {
		return nil
	}
	if width <= 0 {
		return [][]styledRune{append([]styledRune(nil), cells...)}
	}
	var lines [][]styledRune
	var line []styledRune
	lineUsed := 0
	flush := func() {
		for len(line) > 0 && line[len(line)-1].r == ' ' {
			line = line[:len(line)-1]
		}
		if len(line) > 0 {
			lines = append(lines, line)
		}
		line, lineUsed = nil, 0
	}
	i := 0
	for i < len(cells) {
		if lineUsed == 0 {
			for i < len(cells) && cells[i].r == ' ' {
				i++
			}
			if i >= len(cells) {
				break
			}
		}
		wordStart := i
		wordWidth := 0
		for i < len(cells) && cells[i].r != ' ' {
			wordWidth += ranch.RuneWidth(cells[i].r)
			i++
		}
		spaceStart := i
		spaceWidth := 0
		for i < len(cells) && cells[i].r == ' ' {
			spaceWidth += ranch.RuneWidth(cells[i].r)
			i++
		}
		word := cells[wordStart:spaceStart]
		if lineUsed > 0 && lineUsed+wordWidth > width {
			flush()
		}
		if wordWidth <= width {
			line = append(line, word...)
			line = append(line, cells[spaceStart:i]...)
			lineUsed += wordWidth + spaceWidth
			continue
		}
		// A word wider than the line is clipped at the width instead of split
		// inside the word.
		for _, cell := range word {
			cellWidth := ranch.RuneWidth(cell.r)
			if lineUsed+cellWidth > width {
				break
			}
			line = append(line, cell)
			lineUsed += cellWidth
		}
		flush()
	}
	flush()
	return lines
}
