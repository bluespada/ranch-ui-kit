// This file is table cell text: the break points inside one cell, the width
// floors a column needs, and the wrap that folds a cell to its column width.
package markdown

import (
	"strings"
	"unicode"
)

// cellBreak is one place a cell may be cut.
type cellBreak struct {
	at    int
	punct int
}

// cellWord is one breakable piece of a cell.
type cellWord struct {
	text       string
	sep        string
	start, end int
}

// cellBreaks finds the places one cell may be cut.
//
// A space always breaks. A punctuation mark breaks when a letter follows it,
// and when a digit follows it and a digit came before the mark, unless the
// mark is number formatting. So foo/bar and 555-0101 split, while $145,000
// and 3.14 stay whole.
func cellBreaks(line string) []cellBreak {
	var out []cellBreak
	inSpace := false
	afterMark := false
	prevDigit := false
	digitBefore := false
	lastMark := rune(0)
	markStart := 0
	for idx, r := range line {
		isSpace := r == ' '
		isMark := !isSpace && !isCellWordRune(r)
		shouldBreak := false
		switch {
		case inSpace && !isSpace:
			shouldBreak = true
		case afterMark:
			switch {
			case unicode.IsLetter(r):
				shouldBreak = true
			case r >= '0' && r <= '9' && digitBefore:
				shouldBreak = lastMark != ',' && lastMark != '.'
			}
		}
		if shouldBreak {
			if inSpace {
				out = append(out, cellBreak{at: idx, punct: idx})
			} else {
				out = append(out, cellBreak{at: idx, punct: markStart})
			}
		}
		if isMark {
			markStart = idx
			lastMark = r
			digitBefore = prevDigit
		}
		prevDigit = r >= '0' && r <= '9'
		inSpace = isSpace
		afterMark = isMark
	}
	return out
}

// isCellWordRune reports whether a rune counts as a word character for the break
// rules.
func isCellWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// cellWords splits one cell into the words it wraps by.
func cellWords(text string) []cellWord {
	if text == "" {
		return nil
	}
	breaks := cellBreaks(text)
	if len(breaks) == 0 {
		return []cellWord{{text: text, start: 0, end: len(text)}}
	}
	breaks = dropURLBreaks(text, breaks)
	if len(breaks) == 0 {
		return []cellWord{{text: text, start: 0, end: len(text)}}
	}
	splits := chooseBreakSides(text, breaks)
	var out []cellWord
	pos := 0
	for _, at := range splits {
		if at <= pos || at > len(text) {
			continue
		}
		out = append(out, makeCellWord(text, pos, at))
		pos = at
	}
	if pos < len(text) {
		out = append(out, makeCellWord(text, pos, len(text)))
	}
	if len(out) == 0 {
		return []cellWord{{text: text, start: 0, end: len(text)}}
	}
	return out
}

// makeCellWord builds one word from the text between two break positions.
func makeCellWord(text string, start, end int) cellWord {
	piece := text[start:end]
	trimmed := strings.TrimRight(piece, " ")
	return cellWord{
		text:  trimmed,
		sep:   piece[len(trimmed):],
		start: start,
		end:   start + len(trimmed),
	}
}

// dropURLBreaks removes the break points that fall inside a URL.
func dropURLBreaks(text string, breaks []cellBreak) []cellBreak {
	tokens := urlTokens(text)
	if len(tokens) == 0 {
		return breaks
	}
	var out []cellBreak
	for _, b := range breaks {
		inside := false
		for _, t := range tokens {
			if b.at > t.start && b.at < t.end {
				inside = true
				break
			}
		}
		if inside {
			continue
		}
		out = append(out, b)
	}
	return out
}

// urlToken is one URL's byte range inside a cell.
type urlToken struct {
	start int
	end   int
}

// urlTokens lists the URL tokens in a cell.
func urlTokens(text string) []urlToken {
	var out []urlToken
	pos := 0
	for pos < len(text) {
		for pos < len(text) && (text[pos] == ' ' || text[pos] == '\t') {
			pos++
		}
		if pos >= len(text) {
			break
		}
		end := pos
		for end < len(text) && text[end] != ' ' && text[end] != '\t' {
			end++
		}
		if isCellURL(text[pos:end]) {
			out = append(out, urlToken{start: pos, end: end})
		}
		pos = end
	}
	return out
}

// chooseBreakSides picks the side each punctuation break attaches to. The
// mark goes to the side that leaves the shorter of the two pieces.
func chooseBreakSides(text string, breaks []cellBreak) []int {
	splits := make([]int, 0, len(breaks))
	for i, b := range breaks {
		if b.punct == b.at {
			splits = append(splits, b.at)
			continue
		}
		segStart := 0
		if i > 0 {
			segStart = splits[i-1]
		}
		segEnd := len(text)
		if i+1 < len(breaks) {
			segEnd = breaks[i+1].at
		}
		if segEnd < segStart {
			segEnd = segStart
		}
		leftWithMark := visibleWidth(text[segStart:b.at])
		rightWithMark := visibleWidth(text[b.at:segEnd])
		leftWithout := visibleWidth(text[segStart:b.punct])
		rightWithout := visibleWidth(text[b.punct:segEnd])
		if max(leftWithout, rightWithout) < max(leftWithMark, rightWithMark) {
			splits = append(splits, b.punct)
			continue
		}
		splits = append(splits, b.at)
	}
	return splits
}

// max reports the larger of two widths.
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// cellMinWidth floors a column at the width of its widest unbreakable word,
// so a URL or a long token never splits.
func cellMinWidth(line styledLine) int {
	best := 1
	for _, w := range cellWords(line.plain) {
		if width := visibleWidth(w.text); width > best {
			best = width
		}
	}
	return best
}

// wrapCell folds one cell to the column width.
//
// The words fill a line while they fit, and a word wider than the column is
// hard-split on grapheme boundaries, so no content is ever lost.
func wrapCell(line styledLine, w int) []styledLine {
	if w <= 0 {
		return []styledLine{line}
	}
	if line.width() <= w {
		return []styledLine{line}
	}
	words := cellWords(line.plain)
	if len(words) == 0 {
		return []styledLine{line}
	}
	var out []styledLine
	var parts []styledLine
	curW := 0
	flush := func() {
		if len(parts) > 0 {
			out = append(out, joinStyled(parts...))
			parts = nil
			curW = 0
		}
	}
	for _, word := range words {
		ww := visibleWidth(word.text)
		if ww > w {
			flush()
			out = append(out, breakStyledLine(line.slice(word.start, word.end), w)...)
			continue
		}
		sep := word.sep
		if curW > 0 && sep == "" {
			sep = " "
		}
		if curW > 0 && curW+visibleWidth(sep)+ww > w {
			flush()
		}
		if curW > 0 {
			parts = append(parts, plainStyledLine(sep, styleRun{}))
			curW += visibleWidth(sep)
		}
		parts = append(parts, line.slice(word.start, word.end))
		curW += ww
	}
	flush()
	if len(out) == 0 {
		return []styledLine{line}
	}
	return out
}

// breakStyledLine hard-splits a styled line that is wider than w, cutting on
// grapheme boundaries so every piece keeps the styles of its cells.
func breakStyledLine(line styledLine, w int) []styledLine {
	if line.width() <= w {
		return []styledLine{line}
	}
	clusters := clustersOfPlain(line.plain)
	if len(clusters) == 0 {
		return []styledLine{line}
	}
	var out []styledLine
	start := 0
	cur := 0
	for i, c := range clusters {
		if cur > 0 && cur+c.w > w {
			out = append(out, line.slice(byteAt(clusters, line.plain, start), c.at))
			start = i
			cur = 0
		}
		cur += c.w
	}
	out = append(out, line.slice(byteAt(clusters, line.plain, start), len(line.plain)))
	return out
}
