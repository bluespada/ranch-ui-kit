// This file is the fence and delimiter scanners behind the streaming LaTeX normalizer: the
// fence markers that guard code, the backslash classification, and the close-scans that bound
// a span.
package markdown

import "strings"

// fenceKind is the outcome of scanning for a fence marker at a line start.
type fenceKind int

const (
	fenceNo fenceKind = iota
	fenceMatch
	// fenceNeedMore reports too little input to decide, so the caller holds back from the
	// line start.
	fenceNeedMore
)

// scanFenceOpen scans for an opening fence at a line start: up to three leading spaces, then
// a run of three or more backticks or tildes, then an optional info string.
func scanFenceOpen(buf string, i int, final bool) (byte, int, int, fenceKind) {
	n := len(buf)
	j, spaces := i, 0
	for j < n && buf[j] == ' ' && spaces < 4 {
		spaces++
		j++
	}
	if spaces >= 4 {
		return 0, 0, 0, fenceNo
	}
	if j >= n {
		if final {
			return 0, 0, 0, fenceNo
		}
		return 0, 0, 0, fenceNeedMore
	}
	ch := buf[j]
	if ch != tick && ch != '~' {
		return 0, 0, 0, fenceNo
	}
	run := countRun(buf, j, ch)
	if j+run == n && !final {
		return 0, 0, 0, fenceNeedMore
	}
	if run < 3 {
		return 0, 0, 0, fenceNo
	}
	return ch, run, j + run, fenceMatch
}

// scanFenceClose scans for a closing fence at a line start: up to three leading spaces, a run
// of at least the opening length, then only whitespace to the end of the line. A line with
// anything else after the run carries an info string, so it is content.
func scanFenceClose(buf string, i int, ch byte, length int, final bool) (int, fenceKind) {
	n := len(buf)
	j, spaces := i, 0
	for j < n && buf[j] == ' ' && spaces < 4 {
		spaces++
		j++
	}
	if spaces >= 4 {
		return 0, fenceNo
	}
	if j >= n {
		if final {
			return 0, fenceNo
		}
		return 0, fenceNeedMore
	}
	if buf[j] != ch {
		return 0, fenceNo
	}
	run := countRun(buf, j, ch)
	if j+run == n && !final {
		return 0, fenceNeedMore
	}
	if run < length {
		return 0, fenceNo
	}
	k := j + run
	for k < n && (buf[k] == ' ' || buf[k] == '\t') {
		k++
	}
	if k == n {
		if final {
			return j + run, fenceMatch
		}
		return 0, fenceNeedMore
	}
	if buf[k] == '\n' {
		return j + run, fenceMatch
	}
	return 0, fenceNo
}

// bsKind classifies a backslash sequence.
type bsKind int

const (
	// bsConvert replaces the sequence with to.
	bsConvert bsKind = iota
	// bsInlineOpen opens an inline span, closed by an unescaped backslash-paren.
	bsInlineOpen
	// bsDisplayOpen opens a display span, closed by a backslash-bracket, a dollar pair, or
	// an equation environment end.
	bsDisplayOpen
	// bsLiteral emits the sequence verbatim, which is how a backslash pair keeps its parity
	// and an unknown escape stays as written.
	bsLiteral
	// bsNeedMore reports too little input to classify, so the caller holds back.
	bsNeedMore
)

// bsResult is one classified backslash sequence.
type bsResult struct {
	kind   bsKind
	to     string
	length int
}

// classifyBackslash classifies the sequence starting at i, where buf[i] is a backslash.
func classifyBackslash(buf string, i int, final bool) bsResult {
	if i+1 >= len(buf) {
		if final {
			return bsResult{kind: bsLiteral, length: 1}
		}
		return bsResult{kind: bsNeedMore}
	}
	switch buf[i+1] {
	case '\\':
		return bsResult{kind: bsLiteral, length: 2}
	case '(':
		return bsResult{kind: bsInlineOpen}
	case ')':
		return bsResult{kind: bsConvert, to: "$", length: 2}
	case '[':
		return bsResult{kind: bsDisplayOpen, length: 2}
	case ']':
		return bsResult{kind: bsConvert, to: "$$", length: 2}
	case 'b', 'e':
		length, kind := matchEnv(buf, i, final)
		switch kind {
		case envConvert:
			if buf[i+1] == 'b' {
				return bsResult{kind: bsDisplayOpen, length: length}
			}
			return bsResult{kind: bsConvert, to: "$$", length: length}
		case envNeedMore:
			return bsResult{kind: bsNeedMore}
		}
		return bsResult{kind: bsLiteral, length: 1}
	}
	return bsResult{kind: bsLiteral, length: 1}
}

// envKind is the outcome of matching an environment token.
type envKind int

const (
	envNo envKind = iota
	envConvert
	envNeedMore
)

// matchEnv matches the begin or end equation token, starred or not, at i, reporting the
// longest full match and whether a longer one could still arrive.
func matchEnv(buf string, i int, final bool) (int, envKind) {
	rest := buf[i:]
	best := -1
	couldExtend := false
	for _, tok := range envTokens {
		switch {
		case len(rest) >= len(tok) && strings.HasPrefix(rest, tok):
			best = max(best, len(tok))
		case len(rest) < len(tok) && strings.HasPrefix(tok, rest):
			couldExtend = true
		}
	}
	if best >= 0 {
		return best, envConvert
	}
	if couldExtend && !final {
		return 0, envNeedMore
	}
	return 0, envNo
}

// closeKind is the outcome of scanning for a span closer.
type closeKind int

const (
	closeFound closeKind = iota
	// closeUnmatched reports no usable closer: past the look-ahead cap, aborted at a blank
	// line or a blockquote marker, or still open at end of stream.
	closeUnmatched
	// closeNeedMore reports that the input ends without a decision and more may arrive, so
	// the caller holds back from the opener.
	closeNeedMore
)

// findInlineClose scans for the unescaped backslash-paren closing an inline span whose
// content starts at contentStart. The scan is bounded by maxMathScan so an unclosed opener
// cannot stall the stream.
func findInlineClose(buf string, contentStart int, final bool) (int, closeKind) {
	n := len(buf)
	k := contentStart
	for k < n {
		if k-contentStart > maxMathScan {
			return 0, closeUnmatched
		}
		if buf[k] != '\\' {
			k++
			continue
		}
		if k+1 >= n {
			break
		}
		if buf[k+1] == ')' {
			return k, closeFound
		}
		k += 2
	}
	if final {
		return 0, closeUnmatched
	}
	return 0, closeNeedMore
}

// findDisplayClose scans for the token closing a display span whose content starts at
// contentStart, reporting where the closer sits and how long it is.
//
// The scan gives up past maxMathScan, at a blank line, and at a line starting with a
// blockquote marker: two stray openers in prose must not fuse across a paragraph break, and
// a quoted span carries markers that must not be joined into the content.
func findDisplayClose(buf string, contentStart int, final bool) (int, int, closeKind) {
	n := len(buf)
	k := contentStart
scan:
	for k < n {
		if k-contentStart > maxMathScan {
			return 0, 0, closeUnmatched
		}
		switch buf[k] {
		case '\\':
			if k+1 >= n {
				break scan
			}
			switch buf[k+1] {
			case ']':
				return k, 2, closeFound
			case 'e':
				length, kind := matchEnv(buf, k, final)
				switch kind {
				case envConvert:
					return k, length, closeFound
				case envNeedMore:
					return 0, 0, closeNeedMore
				}
				k += 2
			default:
				k += 2
			}
		case '$':
			run := countRun(buf, k, '$')
			if run >= 2 {
				return k, 2, closeFound
			}
			if k+run == n && !final {
				return 0, 0, closeNeedMore
			}
			k += run
		case '\n':
			j := k + 1
			for j < n && (buf[j] == ' ' || buf[j] == '\t') {
				j++
			}
			if j == n {
				break scan
			}
			if buf[j] == '\n' || buf[j] == '>' {
				return 0, 0, closeUnmatched
			}
			k++
		default:
			k++
		}
	}
	if final {
		return 0, 0, closeUnmatched
	}
	return 0, 0, closeNeedMore
}

// emitDisplaySpan writes interior as a canonical display span. A single-line interior passes
// through byte for byte, which keeps the pass idempotent.
func emitDisplaySpan(out *strings.Builder, interior string) {
	out.WriteString("$$")
	pushJoinedLines(out, interior)
	out.WriteString("$$")
}

// pushJoinedLines writes text with each line trimmed and the non-empty ones joined by single
// spaces, so a span wrapped across source lines cannot be re-parsed as block structure. A
// single-line text is written verbatim.
func pushJoinedLines(out *strings.Builder, text string) {
	if !strings.Contains(text, "\n") {
		out.WriteString(text)
		return
	}
	first := true
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.Trim(line, " \t\r")
		if trimmed == "" {
			continue
		}
		if !first {
			out.WriteByte(' ')
		}
		out.WriteString(trimmed)
		first = false
	}
}

// countRun counts the run of byte ch starting at start.
func countRun(buf string, start int, ch byte) int {
	j := start
	for j < len(buf) && buf[j] == ch {
		j++
	}
	return j - start
}
