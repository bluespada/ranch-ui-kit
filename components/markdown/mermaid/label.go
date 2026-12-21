package mermaid

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// charWidth measures one rune in display cells.
func charWidth(r rune) int {
	return ansi.StringWidth(string(r))
}

// labelBreakChars are the characters a too-wide word prefers to break
// after, so a long identifier is not sliced mid-segment. It mirrors
// TOKEN_BREAK_CHARS in the renderer mermaid-to-svg text wrapper.
var labelBreakChars = []rune{'_', '-', '.', '/'}

// labelWidth measures a label in display cells.
func labelWidth(s string) int {
	return ansi.StringWidth(s)
}

// fitLabel truncates a label to inner cells, ending it with an ellipsis.
// A label that already fits returns unchanged.
func fitLabel(label string, inner int) string {
	if labelWidth(label) <= inner {
		return label
	}
	var out strings.Builder
	used := 0
	for _, r := range label {
		cw := charWidth(r)
		if used+cw+1 > inner {
			break
		}
		out.WriteRune(r)
		used += cw
	}
	out.WriteRune('\u2026')
	return out.String()
}

// entityLookahead bounds the window an entity scan searches for its
// terminating semicolon, so a stray ampersand stays literal.
const entityLookahead = 10

// decodeHTMLEntities resolves character references in one label. The
// single pass resumes past each semicolon and never re-scans emitted
// text, so &amp;lt; becomes the literal &lt; rather than <.
func decodeHTMLEntities(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	chars := []rune(s)
	var out strings.Builder
	for i := 0; i < len(chars); {
		if chars[i] != '&' {
			out.WriteRune(chars[i])
			i++
			continue
		}
		hi := min(i+1+entityLookahead, len(chars))
		semi := -1
		for j := i + 1; j < hi; j++ {
			if chars[j] == ';' {
				semi = j
				break
			}
		}
		decoded := rune(0)
		ok := false
		if semi >= 0 {
			decoded, ok = decodeEntityBody(string(chars[i+1 : semi]))
		}
		if !ok {
			out.WriteRune('&')
			i++
			continue
		}
		out.WriteRune(decoded)
		i = semi + 1
	}
	return out.String()
}

// decodeEntityBody resolves one entity body: the named references
// labels use, or a decimal or hexadecimal numeric reference. Control
// characters are rejected because NUL collides with the continuation
// sentinel and ESC would inject ANSI into scrollback.
func decodeEntityBody(body string) (rune, bool) {
	switch body {
	case "lt":
		return '<', true
	case "gt":
		return '>', true
	case "amp":
		return '&', true
	case "quot":
		return '"', true
	case "apos":
		return '\'', true
	}
	num, ok := strings.CutPrefix(body, "#")
	if !ok {
		return 0, false
	}
	base := 10
	if hex, ok := cutAnyPrefix(num, "x", "X"); ok {
		num, base = hex, 16
	}
	code, err := strconv.ParseUint(num, base, 32)
	if err != nil {
		return 0, false
	}
	r := rune(code)
	if !utf8.ValidRune(r) || unicode.IsControl(r) {
		return 0, false
	}
	return r, true
}

// cutAnyPrefix strips the first matching prefix.
func cutAnyPrefix(s string, prefixes ...string) (string, bool) {
	for _, p := range prefixes {
		if rest, ok := strings.CutPrefix(s, p); ok {
			return rest, true
		}
	}
	return s, false
}

// stripMarkdown removes the markdown emphasis a mermaid label may carry
// inside a backtick wrapper, keeping snake_case words intact.
func stripMarkdown(s string) string {
	noCode := strings.Map(func(r rune) rune {
		if r == '`' {
			return -1
		}
		return r
	}, s)
	noStrong := strings.ReplaceAll(strings.ReplaceAll(noCode, "**", ""), "__", "")
	chars := []rune(noStrong)
	var out strings.Builder
	for i, r := range chars {
		if r == '*' || r == '_' {
			prevWord := i > 0 && isWordRune(chars[i-1])
			nextWord := i+1 < len(chars) && isWordRune(chars[i+1])
			if prevWord && nextWord {
				out.WriteRune(r)
			}
			continue
		}
		out.WriteRune(r)
	}
	return strings.TrimSpace(out.String())
}

// htmlFormatTags are the inline tags a label drops without leaving a
// gap. Any other angle-bracketed run, generic type parameters for
// example, stays literal.
var htmlFormatTags = []string{
	"b", "strong", "i", "em", "u", "s", "strike", "del", "ins", "mark",
	"small", "big", "sub", "sup", "code", "kbd", "samp", "var", "tt",
	"span", "font", "q", "abbr", "cite", "pre",
}

// stripHTMLTags removes the inline markup a label may carry: a break
// tag becomes one space and a formatting tag disappears.
func stripHTMLTags(s string) string {
	chars := []rune(s)
	var out strings.Builder
	for i := 0; i < len(chars); {
		if chars[i] == '<' {
			if name, end, ok := htmlTagAt(chars, i); ok {
				lower := strings.ToLower(name)
				if lower == "br" {
					out.WriteRune(' ')
					i = end
					continue
				}
				if containsString(htmlFormatTags, lower) {
					i = end
					continue
				}
			}
		}
		out.WriteRune(chars[i])
		i++
	}
	return out.String()
}

// htmlTagAt reads one tag starting at start, reporting its name and the
// index just past the closing bracket.
func htmlTagAt(chars []rune, start int) (string, int, bool) {
	i := start + 1
	if i < len(chars) && chars[i] == '/' {
		i++
	}
	nameStart := i
	for i < len(chars) && isASCIIAlnum(chars[i]) {
		i++
	}
	if i == nameStart {
		return "", 0, false
	}
	name := string(chars[nameStart:i])
	for i < len(chars) && chars[i] != '>' {
		if chars[i] == '<' {
			return "", 0, false
		}
		i++
	}
	if i < len(chars) && chars[i] == '>' {
		return name, i + 1, true
	}
	return "", 0, false
}

// isASCIIAlnum reports an ASCII letter or digit.
func isASCIIAlnum(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

// containsString reports whether xs holds want.
func containsString(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}

// wrapLabel folds a node label into lines of at most width cells and at
// most maxLines lines, truncating the last line with an ellipsis. A
// word too wide for one line breaks after its last identifier boundary
// when it has one, and per character otherwise.
func wrapLabel(label string, width, maxLines int) []string {
	if width < 1 {
		width = 1
	}
	var lines []string
	var cur []rune
	curW := 0
	flush := func() {
		if len(cur) > 0 {
			lines = append(lines, string(cur))
			cur = nil
			curW = 0
		}
	}
	for _, word := range strings.Fields(label) {
		ww := labelWidth(word)
		if ww > width {
			flush()
			var chunk []rune
			chunkW := 0
			for _, r := range word {
				cw := max(charWidth(r), 1)
				if chunkW+cw > width && len(chunk) > 0 {
					head, carry := splitAtBoundary(chunk)
					lines = append(lines, string(head))
					chunk = carry
					chunkW = runesWidth(chunk)
				}
				chunk = append(chunk, r)
				chunkW += cw
			}
			cur = chunk
			curW = chunkW
			continue
		}
		switch {
		case curW == 0:
			cur = append(cur, []rune(word)...)
			curW = ww
		case curW+1+ww <= width:
			cur = append(cur, ' ')
			cur = append(cur, []rune(word)...)
			curW += 1 + ww
		default:
			flush()
			cur = append(cur, []rune(word)...)
			curW = ww
		}
	}
	flush()
	if len(lines) == 0 {
		lines = append(lines, "")
	}
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		last := lines[maxLines-1]
		target := max(width-1, 1)
		var out strings.Builder
		used := 0
		for _, r := range last {
			cw := max(charWidth(r), 1)
			if used+cw > target {
				break
			}
			out.WriteRune(r)
			used += cw
		}
		out.WriteRune('\u2026')
		lines[maxLines-1] = out.String()
	}
	return lines
}

// splitAtBoundary splits a chunk after its last identifier boundary, so
// the tail moves whole to the next line instead of being sliced
// mid-segment. A chunk with no boundary is kept whole.
func splitAtBoundary(chunk []rune) ([]rune, []rune) {
	at := -1
	for i := len(chunk) - 1; i >= 0; i-- {
		if containsRune(labelBreakChars, chunk[i]) {
			at = i
			break
		}
	}
	if at < 0 {
		return chunk, nil
	}
	return chunk[:at+1], append([]rune(nil), chunk[at+1:]...)
}

// runesWidth sums the cell width of a rune run.
func runesWidth(rs []rune) int {
	n := 0
	for _, r := range rs {
		n += max(charWidth(r), 1)
	}
	return n
}

// containsRune reports whether rs holds want.
func containsRune(rs []rune, want rune) bool {
	for _, r := range rs {
		if r == want {
			return true
		}
	}
	return false
}

// isWordRune reports whether r counts as a word character when markdown
// emphasis is stripped.
func isWordRune(r rune) bool {
	return isLetterOrDigit(r)
}
