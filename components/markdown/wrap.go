// This file is wrapping: where a styled line may be cut, how a hanging indent
// is measured, and how the plain text of a structured line folds to a width.
package markdown

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// cluster is one grapheme cluster of a plain line: the byte offset it starts
// at, the display cells it occupies, and its first rune for break
// classification. A cluster always occupies at least one cell, because a
// zero-width entry would let a cut loop without advancing.
type cluster struct {
	at int
	w  int
	r  rune
}

// clusterSpan is a half-open range of cluster indexes.
type clusterSpan struct{ start, end int }

// clustersOfPlain returns one entry per display cluster of a plain line.
// Combining marks merge into the cluster before them, wide glyphs stay one
// entry, and clusters that draw no cells are left out.
func clustersOfPlain(text string) []cluster {
	out := make([]cluster, 0, len(text))
	for i := 0; i < len(text); {
		clusterText, w := firstCluster(text[i:])
		if clusterText == "" {
			i++
			continue
		}
		if w > 0 {
			r, _ := utf8.DecodeRuneInString(clusterText)
			out = append(out, cluster{at: i, w: w, r: r})
		}
		i += len(clusterText)
	}
	return out
}

// byteAt maps a cluster index to the byte offset where that cluster starts;
// one past the last cluster maps to the end of the line.
func byteAt(clusters []cluster, text string, i int) int {
	if i >= len(clusters) {
		return len(text)
	}
	return clusters[i].at
}

// indentCells counts the leading cells a line pads with, so a wrapped
// continuation aligns under the first non-space cell.
func indentCells(clusters []cluster) int {
	n := 0
	for _, c := range clusters {
		if c.r != ' ' {
			break
		}
		n += c.w
	}
	return n
}

// bareSpace reports whether one cluster draws a single space and nothing
// else, which is the only shape a fold may drop when it re-indents a
// continuation.
func bareSpace(clusters []cluster, text string, i int) bool {
	if clusters[i].r != ' ' {
		return false
	}
	end := len(text)
	if i+1 < len(clusters) {
		end = clusters[i+1].at
	}
	return text[clusters[i].at:end] == " "
}

// skipSpaces advances past the space run a cut landed on and returns the
// cluster index the next row starts reading at.
func skipSpaces(clusters []cluster, text string, i int) int {
	next := i
	for next < len(clusters) && bareSpace(clusters, text, next) {
		next++
	}
	return next
}

// isWordRune reports the characters a punct break may sit before.
func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// breakAfter reports whether a break may follow a punctuation run when a
// letter comes next, or when a digit comes next and a digit precedes the run,
// unless the punctuation is number formatting or an opening bracket. So
// foo/bar and 555-0101 split, while $145,000 and 3.14 stay whole, and a
// bracket keeps its word.
func breakAfter(next rune, digitBefore bool, lastPunct rune) bool {
	if isOpenBracket(lastPunct) {
		return false
	}
	if unicode.IsLetter(next) {
		return true
	}
	if next >= '0' && next <= '9' && digitBefore {
		return lastPunct != ',' && lastPunct != '.'
	}
	return false
}

func isOpenBracket(r rune) bool {
	switch r {
	case '(', '[', '{', '<':
		return true
	}
	return false
}

// urlSpans lists the cluster ranges holding a URL. A cut inside one is never
// taken, because terminal click detection needs the whole string, so the URL
// moves whole to the next line instead.
func urlSpans(text string, clusters []cluster) []clusterSpan {
	var out []clusterSpan
	for i := 0; i < len(clusters); {
		if clusters[i].r == ' ' {
			i++
			continue
		}
		j := i
		for j < len(clusters) && clusters[j].r != ' ' {
			j++
		}
		raw := text[clusters[i].at:byteAt(clusters, text, j)]
		if !strings.Contains(raw, "://") && !strings.HasPrefix(raw, "www.") {
			i = j
			continue
		}
		if isCellURL(raw) {
			out = append(out, clusterSpan{start: i, end: j})
		}
		i = j
	}
	return out
}

// spanAt returns the URL span a cut would land inside.
func spanAt(spans []clusterSpan, cut int) (clusterSpan, bool) {
	for _, s := range spans {
		if cut > s.start && cut < s.end {
			return s, true
		}
	}
	return clusterSpan{}, false
}

// segmentEnd returns the exclusive cluster index the next line displays and the
// exclusive cluster index the next line starts reading after. The line packs
// words greedily: when the cell limit lands at a word boundary the line simply
// fills, and when it lands mid-word the cut backs up to the last boundary that
// fits, which is what makes a path split at a slash instead of at an arbitrary
// cell. A URL moves whole to the next line only while it fits that line's
// budget. A token with no boundary inside the limit is clipped at the limit
// instead of split mid-word, and the rest of the token is consumed with it.
func segmentEnd(clusters []cluster, urls []clusterSpan, start, limit int) (int, int) {
	w := 0
	i := start
	for i < len(clusters) {
		cw := clusters[i].w
		if cw > 0 && w+cw > limit {
			break
		}
		w += cw
		i++
	}
	hard := i
	if hard <= start {
		return start + 1, start + 1
	}
	if hard >= len(clusters) {
		return len(clusters), len(clusters)
	}
	for _, u := range urls {
		if u.start >= start && u.start < hard && u.end > hard {
			if urlFits(u, start, limit) {
				return u.end, u.end
			}
			return hard, u.end
		}
	}
	spaceCut, punctCut := -1, -1
	seenWord := false
	punctEnd := -1
	prevPunct := rune(0)
	digitBefore := false
	for j := start; j < len(clusters) && j <= hard; j++ {
		r := clusters[j].r
		switch {
		case r == ' ':
			if seenWord && (j == start || clusters[j-1].r != ' ') {
				spaceCut = j
			}
			punctEnd, prevPunct, digitBefore = -1, 0, false
		case isWordRune(r):
			if punctEnd == j && breakAfter(r, digitBefore, prevPunct) {
				punctCut = j
			}
			punctEnd, prevPunct, digitBefore = -1, 0, false
			seenWord = true
		default:
			if punctEnd == -1 {
				digitBefore = j > 0 && unicode.IsDigit(clusters[j-1].r)
			}
			punctEnd = j + 1
			prevPunct = r
			seenWord = true
		}
	}
	best := spaceCut
	if punctCut > best {
		best = punctCut
	}
	if best > start {
		if _, inURL := spanAt(urls, best); !inURL {
			if best >= hard {
				return hard, hard
			}
			return best, best
		}
	}
	if u, inURL := spanAt(urls, hard); inURL && urlFits(u, start, limit) {
		return u.end, u.end
	}
	if clusters[hard].r != ' ' && clusters[hard-1].r != ' ' {
		// A token wider than the line is clipped at the limit, and the rest of
		// the token is dropped so it is never split across lines.
		return hard, nextBoundary(clusters, hard)
	}
	return hard, hard
}

// nextBoundary returns the first cluster index at or after from where a line
// may break: a space, or a punctuation boundary that breakAfter allows.
func nextBoundary(clusters []cluster, from int) int {
	punctEnd, prevPunct, digitBefore := -1, rune(0), false
	for j := from; j < len(clusters); j++ {
		r := clusters[j].r
		switch {
		case r == ' ':
			return j
		case isWordRune(r):
			if punctEnd == j && breakAfter(r, digitBefore, prevPunct) {
				return j
			}
			punctEnd, prevPunct, digitBefore = -1, 0, false
		default:
			if punctEnd == -1 {
				digitBefore = j > 0 && unicode.IsDigit(clusters[j-1].r)
			}
			punctEnd = j + 1
			prevPunct = r
		}
	}
	return len(clusters)
}

// urlFits reports whether the part of a URL at or after start fits the line's
// cell budget, which is what keeps a breakable URL from spilling past the
// frame.
func urlFits(u clusterSpan, start, limit int) bool {
	from := max(u.start, start)
	return u.end-from <= limit-(from-start)
}

// wrapOne folds a single styled line to width cells, hanging the continuation
// lines at the leading indent the line itself carries.
func wrapOne(line styledLine, width int) []styledLine {
	return wrapHang(line, width, -1)
}

// wrapOneHang folds a line whose continuation lines hang at an explicit
// column. A list item's marker is a glyph rather than indentation, so the wrap
// cannot read the column off the line: the caller knows it.
func wrapOneHang(line styledLine, width, hang int) []styledLine {
	return wrapHang(line, width, hang)
}

// wrapHang folds one styled line to width cells. A negative hang derives the
// indent from the line's own leading spaces, which is what a wrapped paragraph
// needs; a list item passes its marker width instead.
func wrapHang(line styledLine, width, hang int) []styledLine {
	if width <= 0 || line.width() <= width {
		return []styledLine{line}
	}
	text := line.plain
	clusters := clustersOfPlain(text)
	if len(clusters) == 0 {
		return []styledLine{line}
	}
	urls := urlSpans(text, clusters)
	indent := hang
	if indent < 0 {
		indent = indentCells(clusters)
	}
	indentPrefix := plainStyledLine(strings.Repeat(" ", indent), styleRun{})
	var out []styledLine
	start := 0
	first := true
	for start < len(clusters) {
		limit := width
		if !first {
			limit -= indent
		}
		if limit < 1 {
			limit = 1
		}
		end, consumed := segmentEnd(clusters, urls, start, limit)
		begin := byteAt(clusters, text, start)
		cut := byteAt(clusters, text, end)
		head := line.slice(begin, cut)
		if !first {
			head = joinStyled(indentPrefix, head)
		}
		out = append(out, head)
		first = false
		next := skipSpaces(clusters, text, consumed)
		if next <= start {
			break
		}
		start = next
	}
	if len(out) == 0 {
		return []styledLine{line}
	}
	return out
}

// tabStop is the spaces one tab becomes. A tab is four spaces regardless of
// the column it sits at.
const tabStop = 4

// ExpandTabs replaces every tab with tabStop spaces. It expands text before it
// is measured because the width pipeline drops a cluster holding a control
// character, so a tab left in the text is deleted rather than drawn, and every
// width measurement counts a tab as no width at all. Expanding before the wrap
// keeps tab-indented code, the shape gofmt writes, at the columns it was
// written at, so an overflowing line folds under its indentation rather than
// back to column zero.
func ExpandTabs(s string) string {
	if !strings.ContainsRune(s, '\t') {
		return s
	}
	return strings.ReplaceAll(s, "\t", strings.Repeat(" ", tabStop))
}

// expandTabsAll applies ExpandTabs to every line of a block body, which is where a
// code block's indentation is expanded: the recorded body keeps the source tabs so a
// copy pastes the indentation character it was written with, while the displayed rows
// carry the spaces the tab stands for.
func expandTabsAll(lines []string) []string {
	out := make([]string, len(lines))
	for i, ln := range lines {
		out[i] = ExpandTabs(ln)
	}
	return out
}
