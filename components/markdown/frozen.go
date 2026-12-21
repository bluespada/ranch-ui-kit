// This file is the frozen prefix: the head of a streamed document whose output can no
// longer change, and the rule that says when a head may be reused. It is the port of
// a frozen state: a source byte count, a width, and the frozen line counts the
// truncate-and-append path needs. No rendered lines are stored here; the reusable
// frame on the Renderer holds them, so a delta never copies the stable prefix.
package markdown

// frozenState is a frozen state: where to truncate the reusable
// frame before re-rendering the tail.
type frozenState struct {
	// SourceBytes is the byte offset in the accumulated source up to
	// which the output is stable.
	SourceBytes int
	// Width is the wrap width the frozen lines were folded at. The
	// same source wraps differently at another width, so a width
	// change drops the head.
	Width int
	// tailLines is how many lines the last tail render produced, so
	// the next render knows how many trailing lines to discard
	// before appending the fresh tail.
	tailLines int
	// frozenLines is how many leading lines of the reusable frame
	// are stable. The frame is truncated back to this count before
	// the fresh tail is appended.
	frozenLines int
}

// valid reports whether this head still describes the front of text at width,
// which is what lets a render reuse it instead of rendering the whole document.
func (f frozenState) valid(text string, width int) bool {
	if f.Width != width || f.SourceBytes <= 0 || f.SourceBytes > len(text) {
		return false
	}
	return true
}

// tailAfter returns the text following a frozen boundary. When the
// prefix does not end in a newline, the tail's leading newline is the
// block terminator that boundary consumed, so it is dropped to avoid
// a spurious blank line.
func tailAfter(text string, bound int) string {
	if bound <= 0 {
		return text
	}
	if bound > len(text) {
		return ""
	}
	tail := text[bound:]
	if len(text[:bound]) > 0 && text[bound-1] != '\n' {
		if len(tail) > 0 && tail[0] == '\n' {
			return tail[1:]
		}
	}
	return tail
}

// sameLines reports whether two rendered frames are identical.
func sameLines(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// blankLineAt reports whether the source at pos begins a blank line, which is what
// separates the block above the frozen head from the block below it. The newline that ends
// the head's own last line is not a blank line: only a newline followed by an empty line
// is. Treating the former as a separator painted a blank line inside a paragraph mid-stream
// and dropped it again on the next delta, which is the flicker a long thought showed.
func blankLineAt(text string, pos int) bool {
	if pos < 0 || pos >= len(text) || text[pos] != '\n' {
		return false
	}
	i := pos + 1
	for i < len(text) && (text[i] == ' ' || text[i] == '\t' || text[i] == '\r') {
		i++
	}
	return i < len(text) && text[i] == '\n'
}
