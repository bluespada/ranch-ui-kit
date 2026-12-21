// This file is table cell text: the break points inside one cell, the width
// floors a column needs, and the wrap that folds a cell to its column width.
package markdown

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

// cellBreak is one place a cell may be cut.
//
// It holds the two positions a punctuation mark may take: the mark either
// stays with the word before it, at the mark's own offset, or moves to the
// word after it, at the offset where that word starts. the renderer records
// the same pair and picks the side that leaves the shorter piece.
type cellBreak struct {
	// at is the offset where the next word starts, which keeps the
	// punctuation mark on the word before it.
	at int
	// punct is the offset where the punctuation mark begins, which keeps
	// the mark on the word after it. The two are equal for a break at a
	// space, where there is no mark to place.
	punct int
}

// cellWord is one breakable piece of a cell.
type cellWord struct {
	// text is the word itself.
	text string
	// sep is the separator that follows the word: a space where the source
	// had one, and nothing where the word ended at a punctuation mark. Two
	// words joined by a punctuation mark read as one run, so a space
	// between them would be wrong.
	sep string
	// start and end are the word's byte offsets in the cell's plain text.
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

// isWordRune reports whether a rune counts as a word character for the break
// rules. A letter or a digit does; everything else is a mark that may carry
// a break.
func isCellWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// cellWords splits one cell into the words it wraps by.
//
// The break points come from cellBreaks, minus the ones that fall inside a
// URL: a split address is no longer clickable, so a URL stays one word. Each
// punctuation break then picks the side that leaves the shorter piece, which
// is why a path breaks as foo/ | bar/ | baz rather than as fo | o/bar/baz.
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
//
// The separator that follows the word is the space the source had there.
// A break at a punctuation mark has no space after it, because the mark
// itself already separates the two pieces, so a path reads as one run.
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

// urlTokens lists the URL tokens in a cell. A token is a whitespace-delimited
// run that carries a URL scheme. the renderer validates the whole token as a
// URL; this test is the same rule without the parser.
func urlTokens(text string) []urlToken {
	var out []urlToken
	pos := 0
	for pos < len(text) {
		for pos < len(text) && (text[pos] == ' ' || text[pos] == '	') {
			pos++
		}
		if pos >= len(text) {
			break
		}
		end := pos
		for end < len(text) && text[end] != ' ' && text[end] != '	' {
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
// so a URL or a long token never splits. This is the renderer min_col_widths:
// the floor is a word, not the whole cell, so a cell holding prose still fits
// a narrow column.
func cellMinWidth(text string) int {
	best := 1
	for _, w := range cellWords(ansi.Strip(text)) {
		if width := visibleWidth(w.text); width > best {
			best = width
		}
	}
	return best
}

// wrapCell folds one cell to the column width.
//
// The words fill a line while they fit, and a word wider than the column is
// hard-split on grapheme boundaries, so no content is ever lost. A word that
// ended at a punctuation mark carries no space to the next one, so a path
// reads as one run and not as words with gaps between them.
func wrapCell(text string, w int) []string {
	if w <= 0 {
		return []string{text}
	}
	if visibleWidth(text) <= w {
		return []string{text}
	}
	plain := ansi.Strip(text)
	words := cellWords(plain)
	if len(words) == 0 {
		return []string{text}
	}
	// The words are taken left to right, so one cursor reads the escape state
	// at every cut. Rescanning the cell from its start for each word costs time
	// quadratic in the cell length, which a wide table repeats once per column.
	scan := newStyledScan(text)
	var out []string
	var cur strings.Builder
	curW := 0
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
			curW = 0
		}
	}
	for _, word := range words {
		ww := visibleWidth(word.text)
		if ww > w {
			flush()
			out = append(out, styledCellBreak(scan, text, word, w)...)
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
			cur.WriteString(sep)
			curW += visibleWidth(sep)
		}
		cur.WriteString(styledCellSlice(scan, text, word))
		curW += ww
	}
	flush()
	if len(out) == 0 {
		return []string{text}
	}
	return out
}

// styledCellSlice returns the styled text of one word, carrying the escape
// sequences that surround it.
//
// The word's offsets count bytes of the plain text, so the slice is cut from
// the styled string by walking its visible bytes. The escapes that open a
// style or a hyperlink before the word are written again in front of it, and
// the ones still open after it are closed at its end, so a word taken out of
// the middle of a link is a whole link and a word taken out of the middle of
// a bold run is bold.
//
// Both edges are read from the state, never assumed. A word that starts at the
// cell's first byte needs nothing in front of it even when a sequence opens
// there, because the slice carries that opener itself, and reopening from a
// state read at that byte reported nothing open: atText reads one byte past the
// cut, which inside an opener's parameters is not a terminator, so the scan
// gave up and the cell's first word was left holding an unclosed hyperlink.
//
// The close comes from the state at the word's end rather than at its start, so
// a sequence that closes inside the slice adds no second closer and one that is
// still open at the end gets exactly one. Closing from the opening state was the
// leak: a word that opened a link and ended mid-link closed nothing, and every
// word after it on the row inherited the opener.
func styledCellSlice(scan *styledScan, styled string, word cellWord) string {
	plain := ansi.Strip(styled)
	if word.start == 0 && word.end == len(plain) {
		return styled
	}
	start := styledOffset(styled, word.start)
	end := styledOffset(styled, word.end)
	if start < 0 || end < start || end > len(styled) {
		return word.text
	}
	var open styleState
	if start > 0 {
		open = scan.atText(start)
	}
	closed := scan.at(end)
	if !open.oscOpen && !open.sgrOpen && !closed.oscOpen && !closed.sgrOpen {
		return styled[start:end]
	}
	return open.reopenStyle() + styled[start:end] + closed.closeStyle()
}

// styledCellBreak hard-splits one word that is wider than the column.
//
// The split keeps the hyperlink the word sits in: the pieces are cut from
// the styled text on grapheme boundaries, so the escape sequences inside it
// stay with the text they wrap, and a URL that is too long for its column
// stays one link whose pieces all point at the same address.
func styledCellBreak(scan *styledScan, styled string, word cellWord, w int) []string {
	slice := styledCellSlice(scan, styled, word)
	if visibleWidth(slice) <= w {
		return []string{slice}
	}
	cuts := styledBreakPoints(slice, w)
	if len(cuts) == 0 {
		return []string{slice}
	}
	// Every piece carries the style and the hyperlink that were in force
	// where it starts, because the escape that opened them belongs to the
	// piece before the cut. The state at a cut counts a sequence that ends
	// exactly there, because the text after the cut is inside it.
	piece := newStyledScan(slice)
	var out []string
	prev := 0
	open := piece.at(0)
	for _, c := range cuts {
		closed := piece.atText(c)
		out = append(out, open.reopenStyle()+slice[prev:c]+closed.closeStyle())
		open = closed
		prev = c
	}
	end := piece.at(len(slice))
	out = append(out, open.reopenStyle()+slice[prev:]+end.closeStyle())
	return out
}

// styledBreakPoints returns the byte offsets where a styled string is cut
// to fit a width.
//
// The cut lands on the start of the first grapheme that does not fit, so
// the escape sequences that sit between two graphemes travel with the piece
// that follows them and no piece is left with an unterminated escape.
func styledBreakPoints(styled string, w int) []int {
	clusters := clustersOf(styled)
	var out []int
	cur := 0
	for _, c := range clusters {
		if cur+c.w > w && cur > 0 {
			out = append(out, c.at)
			cur = 0
		}
		cur += c.w
	}
	return out
}

// styledOffset maps a byte offset in the stripped text to the byte offset in
// the styled text that produced it.
//
// The returned offset is the start of the visible byte at plainOffset, and
// the escapes that sit right before it are left out of the slice. A word
// that begins inside a hyperlink therefore starts at the visible byte, and
// the state in force there is what puts the link back.
func styledOffset(styled string, plainOffset int) int {
	plain := 0
	i := 0
	for i < len(styled) && plain < plainOffset {
		if styled[i] == 0x1b {
			i = skipEscape(styled, i)
			continue
		}
		plain++
		i++
	}
	if plain != plainOffset {
		return -1
	}
	return i
}

// skipEscape returns the offset just past the escape sequence starting at i.
func skipEscape(s string, i int) int {
	if i+1 < len(s) && s[i+1] == '[' {
		j := i + 2
		for j < len(s) && s[j] != 'm' && s[j] != 'K' {
			j++
		}
		if j < len(s) {
			return j + 1
		}
		return len(s)
	}
	if i+1 < len(s) && s[i+1] == ']' {
		j := i + 2
		for j < len(s) && s[j] != 0x07 {
			j++
		}
		if j < len(s) {
			return j + 1
		}
		return len(s)
	}
	return i + 1
}
