// This file is the LaTeX pass: the delimiters normalized into the dollar form the parser
// understands, the fences rewritten before the parse, and the checkpoint that says how much
// of a streaming buffer is safe to parse.
package markdown

import (
	"strings"
)

// normalizeLatex rewrites LaTeX delimiters into dollar math before
// the parse. goldmark's dollar math requires flanking rules to hold,
// so the whitespace just inside a delimiter pair is trimmed: that
// trim is load-bearing, not cosmetic.
//
// The transform set is: \( ... \) to $...$; an unmatched \) or \]
// to a lone dollar; \[ ... \], $$ ... $$, and \begin{equation}
// ... \end{equation} (plus the starred forms) to $$...$$ with
// interior newlines joined to spaces; and an unmatched \[, \], or
// lone \begin/\end{equation} to $$. A bare single dollar is left
// alone and an escaped \$ stays literal. A delimiter opens only after
// a single backslash: the first backslash of a longer run is followed
// by another backslash rather than by a delimiter, so every run of two
// or more is copied through and the opener it precedes stays literal
// text.
//
// Content inside fenced code blocks and inline code spans is copied
// verbatim, so LaTeX in backticks never converts. A four-space
// indented code block is NOT treated as code, so math inside one
// still converts. That is a known divergence, rare in model output.
//
// The pass is pure on complete text and idempotent, which is what
// lets the stream run it over the whole source on every chunk: an
// opener whose closer has not arrived simply is not rewritten, so a
// pending math span keeps showing its raw source instead of
// flickering between raw and half-converted. No separate hold-back
// buffer is needed for that rule.
// mermaidBoxInfo marks a fence that has been claimed by the framed
// box renderer. It is not a real language, so chroma never touches
// the body and the info string stays out of the output.
const mermaidBoxInfo = "mermaidbox"

// hasFenceOpener reports whether text holds any fence opener, so the
// render path can skip the mermaid rewrite entirely when there is no
// fence to claim. The scan is one linear pass with no allocation:
// the old Split-per-frame rewrite paid a full slice plus join on
// every delta even when nothing changed.
func hasFenceOpener(text string) bool {
	for i := 0; i+3 <= len(text); i++ {
		if text[i] != '`' && text[i] != '~' {
			continue
		}
		if i+2 < len(text) && text[i+1] == text[i] && text[i+2] == text[i] {
			return true
		}
	}
	return false
}

// rewriteMermaidFences claims mermaid fences for the framed box
// renderer according to the mode. The claim is a rewrite of the
// opening fence's info string, so the closing fence and the body
// survive the parse untouched.
//
// off leaves every fence to the plain code branch. final claims only
// fences that already have a closing line, so an open fence at the
// streaming tail shows its source. streaming claims both, so the box
// grows as chunks arrive. Callers check hasFenceOpener first, so the
// common no-fence frame costs one scan instead of a split and join.
func rewriteMermaidFences(text string, mode MermaidMode) string {
	if mode == MermaidOff || !hasFenceOpener(text) {
		return text
	}
	lines := strings.Split(text, "\n")
	changed := false
	for i := range lines {
		if !isMermaidFence(lines[i]) {
			continue
		}
		if mode == MermaidFinal && !hasClosingFence(lines[i+1:]) {
			continue
		}
		lines[i] = strings.Repeat(" ", indentWidth(lines[i])) + "```" + mermaidBoxInfo
		changed = true
	}
	if !changed {
		return text
	}
	return strings.Join(lines, "\n")
}

// indentWidth counts the leading spaces of a fence so the rewrite
// keeps an indented fence's column.
func indentWidth(line string) int {
	return len(line) - len(strings.TrimLeft(line, " "))
}

// isMermaidFence reports whether a line opens a fence whose FIRST
// info word is mermaid. The match is case-insensitive on that word
// only, so a fence whose info merely contains mermaid mid-string
// is left alone.
func isMermaidFence(line string) bool {
	body := strings.TrimLeft(line, " \t")
	if !strings.HasPrefix(body, "```") {
		return false
	}
	info := strings.TrimSpace(body[len("```"):])
	info = strings.TrimLeft(info, "\t")
	return strings.EqualFold(firstWord(info), "mermaid")
}

// hasClosingFence reports whether a fence was closed after the given
// line.
func hasClosingFence(rest []string) bool {
	for _, line := range rest {
		if body := strings.TrimLeft(line, " \t"); strings.HasPrefix(body, "```") {
			return true
		}
	}
	return false
}

// findCheckpointText returns the byte offset just past the last top-level block that a
// blank line has already closed, which is where a streamed document can be frozen. A
// boundary is taken at the newline that ends the block, so the separator after it is
// re-rendered with the next chunk. Lines inside a fenced code block, an indented block,
// a blockquote, or a list item are never boundaries because their container can still
// continue with the next chunk. It is a pure function of the tail text, so the
// truncate-and-append path calls it once per render instead of splitting twice.
//
// An unordered list item is the one container line that can end a block: the next sibling
// marker at column zero has already closed the item above it, and the tail then parses as a
// list of its own that draws the same bullets. Without that rule a list never freezes, because
// a list has no blank line between its items, and every delta re-rendered the whole list. An
// ordered list stays out: the tail's first item carries its own number, so a list written as
// 1. 1. 1. would restart at 1 below the boundary while the document above numbered it 2.
func findCheckpointText(text string) int {
	if text == "" {
		return 0
	}
	offset := 0
	best := 0
	inFence := false
	// topLevel tracks whether the block the current line belongs to is one the checkpoint
	// may end at: a block that started at column zero with no container marker. A blank line
	// opens a fresh block, and a container or indented line marks its block non-top-level,
	// which its lazy continuation lines inherit. Without this, a lazy continuation line of a
	// list item reads as a top-level block and a boundary lands inside the list, freezing
	// lines the next parse lays out differently.
	topLevel := true
	// itemEnd is the end of the last top-level unordered item line, which the next item's own
	// marker closes. It is cleared by every line that cannot be a sibling marker, so a boundary
	// is only ever taken between two items of one list and never inside an item that a
	// continuation or a nested block could still extend.
	itemEnd := 0
	lines := strings.Split(text, "\n")
	if strings.HasSuffix(text, "\n") {
		lines = lines[:len(lines)-1]
	}
	for i, line := range lines {
		body := strings.TrimLeft(line, " \t")
		end := offset + len(line)
		terminated := end < len(text) && text[end] == '\n'
		// hasBlankAfter is the renderer has_blank_line_after: the first non-blank byte
		// past the block end must be a newline. A block whose text ends at the
		// buffer end, or whose blank separator has no content after it yet, is
		// not closed: the next delta may still continue it.
		hasBlankAfter := blankAfter(text, end)
		switch {
		case inFence:
			itemEnd = 0
			if isFenceLine(body) {
				// The closing marker ends a complete block, so its line is a boundary
				// when a blank line follows it. Body lines above it never are: the fence
				// can still grow until the marker arrives.
				inFence = false
				if terminated && hasBlankAfter {
					best = end
				}
			}
		case isFenceLine(body):
			inFence = true
			topLevel = false
			itemEnd = 0
		case body == "":
			// A blank line closes the block above and opens a fresh top-level block.
			topLevel = true
			itemEnd = 0
		case line == body && unorderedMarker(body) && itemLineSafe(body):
			// A sibling marker at column zero closed the item above it, so that item is a
			// complete top-level block and the tail below can parse as a list of its own.
			// itemLineSafe keeps the boundary off a line that is still ambiguous, which is a
			// marker with nothing after it yet and the first bytes of a horizontal rule.
			if itemEnd > 0 {
				best = itemEnd
			}
			itemEnd = end
			topLevel = false
		case body[0] == '>' || line != body || isListLine(body):
			// A container or indented line: its block is not top-level, and neither are its
			// lazy continuation lines below, so no boundary may be taken until a blank line
			// opens a new block.
			topLevel = false
			itemEnd = 0
		case terminated && i+1 < len(lines) && lines[i+1] == "" && hasBlankAfter:
			// A top-level line whose block the source already closed, which only a blank
			// line below it proves. The offset is the block's own last byte, before its
			// newline, so the newline and the blank line after it stay in the tail. This is
			// the renderer cp_byte, the block's end and not the start of the next block.
			//
			// A source that ends without a blank line has not closed its last block. The
			// last line of a paragraph mid-stream looks like a complete one, and freezing
			// it would cut the paragraph in two, so the tail's leading text would render as
			// a block of its own and a soft break would show as a blank line until the next
			// delta arrived. That is the flicker a long thought showed.
			if topLevel {
				best = end
			}
		}
		offset = end + 1
	}
	return best
}

// blankAfter is the renderer has_blank_line_after: starting just past the
// block's own trailing newline, the first byte that is not a space or
// tab must be another newline. end is the block's last content byte,
// so the scan starts at end+1 to step over the newline the block
// consumed. It proves a blank line separator follows the block,
// rather than the buffer simply ending there.
func blankAfter(text string, end int) bool {
	i := end + 1
	for i < len(text) && (text[i] == ' ' || text[i] == '\t') {
		i++
	}
	return i < len(text) && text[i] == '\n'
}

// isLatexDelimiter reports the characters that complete a LaTeX math
// delimiter this renderer understands.
func isLatexDelimiter(b byte) bool {
	switch b {
	case '(', ')', '[', ']':
		return true
	}
	return false
}

// isFenceLine reports whether the body opens or closes a fenced code
// block: a run of three or more backticks or tildes, optionally
// followed by an info string.
func isFenceLine(body string) bool {
	if len(body) < 3 {
		return false
	}
	fence := body[0]
	if fence != '`' && fence != '~' {
		return false
	}
	n := 0
	for n < len(body) && body[n] == fence {
		n++
	}
	return n >= 3
}

// itemLineSafe reports whether a marker line already carries a byte a thematic break cannot use, so
// no later delta can turn the line into a horizontal rule. A line of nothing but the marker
// character and spaces is ambiguous: - - is two bytes of an item and two bytes of a rule, and only
// the next byte decides. The parser ends the list at a rule, so a boundary taken above an ambiguous
// line froze a bullet the finished document does not have.
func itemLineSafe(body string) bool {
	for i := 0; i < len(body); i++ {
		switch body[i] {
		case ' ', '	', '-', '*', '_':
			continue
		default:
			return true
		}
	}
	return false
}

// unorderedMarker reports whether a body opens an unordered list item, at any indent; the caller
// decides whether the indent makes it a sibling of the item above. A thematic break is not a
// marker, because its second byte is not a space.
func unorderedMarker(body string) bool {
	return len(body) > 1 && (body[0] == '-' || body[0] == '*' || body[0] == '+') && body[1] == ' '
}

// isListLine reports whether the body starts a list item, which
// keeps that list open across a following blank line.
func isListLine(body string) bool {
	if unorderedMarker(body) {
		return true
	}
	i := 0
	for i < len(body) && body[i] >= '0' && body[i] <= '9' {
		i++
	}
	if i == 0 || i > 9 || i >= len(body) {
		return false
	}
	return (body[i] == '.' || body[i] == ')') && i+1 < len(body) && body[i+1] == ' '
}
