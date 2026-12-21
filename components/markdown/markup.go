// This file is the markup gate: the state machine that keeps a tag a model writes off the screen,
// whether the parser classed it as HTML or read it as prose.
package markdown

import "strings"

// markupGate strips tags from plain text across a run of nodes. The parser splits a tag into several
// text nodes, so the gate carries where it is between calls rather than restarting at every node.
type markupGate struct {
	// open reports that a tag began and its closing angle bracket has not arrived.
	open bool
	// quote is the quote character a tag's attribute is inside, or 0.
	quote byte
}

// gateState is one inline run's gate: whether the run was opened for gating at all, and where the
// gate stands between its nodes.
type gateState struct {
	active bool
	markupGate
}

// keep strips the tags in one text node and reports the text that survives. A tag that never closes
// inside the run takes the rest of it with it, so a live frame never paints a fragment of one. A
// bracket that ends the run is held too: the parser hands over a tag in pieces, and whether that
// bracket opens one depends on bytes the next delta has not delivered yet.
func (g *markupGate) keep(s string) string {
	if !g.open && !strings.ContainsRune(s, '<') {
		return s
	}
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		if g.open {
			if g.step(s[i]) {
				g.open = false
			}
			continue
		}
		if s[i] != '<' {
			sb.WriteByte(s[i])
			continue
		}
		rest := s[i+1:]
		if rest == "" || isTagStart(rest) {
			g.open = true
			g.quote = 0
			continue
		}
		sb.WriteByte(s[i])
	}
	return sb.String()
}

// step consumes one byte inside a tag and reports whether it closed the tag. A quoted attribute may
// hold an angle bracket, so a quote is what keeps it from ending the tag early.
func (g *markupGate) step(b byte) bool {
	switch {
	case g.quote != 0:
		if b == g.quote {
			g.quote = 0
		}
	case b == '"' || b == '\'':
		g.quote = b
	case b == '>':
		g.quote = 0
		return true
	}
	return false
}

// strip runs a whole string through a fresh gate, which is what a block's joined text needs.
func strip(s string) string {
	var g markupGate
	return g.keep(s)
}

// isTagStart reports whether the bytes after an angle bracket open a tag: an optional marker, then a
// name. A bare sign, as in a numeric comparison, is not one, so the words around it keep their
// character. A marker with no name yet is a tag in progress, which is what a live stream shows for
// the deltas before the name arrives.
func isTagStart(rest string) bool {
	end := 0
	if end < len(rest) && (rest[end] == '/' || rest[end] == '!' || rest[end] == '?') {
		end++
	}
	if end == len(rest) {
		return end > 0
	}
	if !isTagLetter(rest[end]) {
		return false
	}
	for end < len(rest) && isTagRune(rest[end]) {
		end++
	}
	return true
}

// isTagRune reports a byte a tag name may carry. CommonMark allows only ASCII letters, digits, and
// hyphens, which is why a name a model writes, such as tool_call or antml:invoke, parses as prose
// and reaches the screen verbatim.
func isTagRune(b byte) bool {
	return isTagLetter(b) || b >= '0' && b <= '9' || b == '-' || b == '_' || b == ':' || b == '.'
}

// isTagLetter reports the byte a tag name has to begin with, which is what separates a tag from a
// bare sign.
func isTagLetter(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// isTagName reports a run that can be a tag name: one that starts with a letter and holds only name
// runes. A bare sign, as in a numeric comparison, fails this, so stripping a tag never eats the
// words around it.
func isTagName(s string) bool {
	if s == "" || !isTagLetter(s[0]) {
		return false
	}
	for i := 1; i < len(s); i++ {
		if !isTagRune(s[i]) {
			return false
		}
	}
	return true
}
