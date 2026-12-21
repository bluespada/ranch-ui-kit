// This file is the streaming LaTeX delimiter normalizer: the state machine that rewrites
// the backslash delimiter forms, the dollar display form, and the equation environment into
// the canonical dollar forms the parser understands.
package markdown

import "strings"

// maxMathScan caps how far a close-scan looks for its closer before giving up. It is the
// converter's own input cap, so an opener that never closes cannot stall the stream.
const maxMathScan = 4096

// tick is the backtick byte, which opens and closes a code span.
const tick = byte(0x60)

// The environment tokens the pass rewrites. The unstarred begin is not a prefix of the
// starred one, so the longest full match is unambiguous.
const (
	envBegin        = "\\begin{equation}"
	envBeginStarred = "\\begin{equation*}"
	envEnd          = "\\end{equation}"
	envEndStarred   = "\\end{equation*}"
)

// envTokens lists the environment tokens the pass special-cases.
var envTokens = []string{envBegin, envBeginStarred, envEnd, envEndStarred}

// normMode is where the normalizer stands: ordinary text, an inline code span, or a fenced
// code block.
type normMode int

const (
	normText normMode = iota
	normInlineCode
	normFenced
)

// latexNormalizer is the port of a delimiter normalizer: a streaming,
// code-aware, escape-aware rewrite of LaTeX delimiters into the dollar form the parser
// understands.
//
// Chunks are fed in order and it is chunk-split invariant: the same total text produces the
// same output wherever the boundaries fall. Only a bounded ambiguous suffix is held back,
// and flush emits it at end of stream.
type latexNormalizer struct {
	mode      normMode
	inlineRun int
	fenceChar byte
	fenceLen  int
	// atLineStart is true when the next byte begins a new line, with the start of input
	// counting as one. A fence marker is recognized only there.
	atLineStart bool
	// pending holds the raw bytes held back from the last push because they may be the
	// prefix of a construct that needs more input to classify.
	pending string
}

// reset returns the normalizer to its initial state, dropping any held-back bytes.
func (z *latexNormalizer) reset() {
	z.mode = normText
	z.inlineRun = 0
	z.fenceChar = 0
	z.fenceLen = 0
	z.atLineStart = true
	z.pending = ""
}

// push feeds one raw chunk and reports the finalized normalized prefix. A bounded ambiguous
// suffix may be held back and emitted by a later push or by flush.
func (z *latexNormalizer) push(chunk string) string {
	if chunk == "" {
		return ""
	}
	buf := z.pending + chunk
	out, consumed := z.process(buf, false)
	if consumed < 0 {
		consumed = 0
	}
	if consumed > len(buf) {
		consumed = len(buf)
	}
	z.pending = buf[consumed:]
	return out
}

// flush emits any held-back bytes as literal, which is the end of the stream.
func (z *latexNormalizer) flush() string {
	buf := z.pending
	if buf == "" {
		return ""
	}
	out, _ := z.process(buf, true)
	z.pending = ""
	return out
}

// process walks buf from the start, advancing the internal state. It reports the emitted
// text and how many bytes were consumed; the bytes past consumed are the held-back ambiguous
// suffix, always empty when final is set.
func (z *latexNormalizer) process(buf string, final bool) (string, int) {
	n := len(buf)
	var out strings.Builder
	out.Grow(n + 8)
	i := 0
	for i < n {
		switch z.mode {
		case normText:
			if z.atLineStart {
				ch, run, end, kind := scanFenceOpen(buf, i, final)
				switch kind {
				case fenceNeedMore:
					return out.String(), i
				case fenceMatch:
					out.WriteString(buf[i:end])
					i = end
					z.mode = normFenced
					z.fenceChar, z.fenceLen = ch, run
					z.atLineStart = false
					continue
				}
			}
			switch buf[i] {
			case '\n':
				out.WriteByte('\n')
				i++
				z.atLineStart = true
			case tick:
				run := countRun(buf, i, tick)
				if i+run == n && !final {
					return out.String(), i
				}
				out.WriteString(buf[i : i+run])
				i += run
				z.mode = normInlineCode
				z.inlineRun = run
				z.atLineStart = false
			case '\\':
				held, done := z.consumeBackslash(&out, buf, i, final)
				if !done {
					return out.String(), held
				}
				i = held
				z.atLineStart = false
			case '$':
				run := countRun(buf, i, '$')
				if run == 1 && i+1 == n && !final {
					return out.String(), i
				}
				if run >= 2 {
					// A display opener is exactly two dollars; any further ones are span
					// content for the close-scan. Consuming two keeps emitted spans fixed
					// points, so a second pass over the output is a no-op.
					at, closeLen, kind := findDisplayClose(buf, i+2, final)
					switch kind {
					case closeFound:
						emitDisplaySpan(&out, buf[i+2:at])
						i = at + closeLen
					case closeUnmatched:
						out.WriteString("$$")
						i += 2
					default:
						return out.String(), i
					}
				} else {
					out.WriteByte('$')
					i++
				}
				z.atLineStart = false
			default:
				start := i
				for i < n {
					b := buf[i]
					if b == '\n' || b == tick || b == '\\' || b == '$' {
						break
					}
					i++
				}
				out.WriteString(buf[start:i])
				z.atLineStart = false
			}
		case normInlineCode:
			// A span is single-line: it copies verbatim until a matching-length backtick
			// run closes it, the line ends, or the input does. An unterminated span reverts
			// to ordinary text at the newline, so later math still converts.
			start := i
			handled := false
			for i < n {
				if buf[i] == '\n' {
					i++
					out.WriteString(buf[start:i])
					z.mode = normText
					z.atLineStart = true
					handled = true
					break
				}
				if buf[i] != tick {
					i++
					continue
				}
				r := countRun(buf, i, tick)
				if i+r == n && !final {
					out.WriteString(buf[start:i])
					return out.String(), i
				}
				if r == z.inlineRun {
					i += r
					out.WriteString(buf[start:i])
					z.mode = normText
					z.atLineStart = false
					handled = true
					break
				}
				i += r
			}
			if !handled {
				out.WriteString(buf[start:i])
			}
		case normFenced:
			if z.atLineStart {
				end, kind := scanFenceClose(buf, i, z.fenceChar, z.fenceLen, final)
				switch kind {
				case fenceNeedMore:
					return out.String(), i
				case fenceMatch:
					out.WriteString(buf[i:end])
					i = end
					z.mode = normText
					z.atLineStart = false
					continue
				}
			}
			start := i
			for i < n && buf[i] != '\n' {
				i++
			}
			if i < n {
				i++
				z.atLineStart = true
			} else {
				z.atLineStart = false
			}
			out.WriteString(buf[start:i])
		}
	}
	return out.String(), i
}

// consumeBackslash rewrites the backslash sequence starting at at, advancing past what it
// consumed. It reports the new offset and whether the sequence was consumed; a sequence that
// cannot be classified yet reports false with the offset to hold back from.
func (z *latexNormalizer) consumeBackslash(out *strings.Builder, buf string, at int, final bool) (int, bool) {
	bs := classifyBackslash(buf, at, final)
	switch bs.kind {
	case bsNeedMore:
		return at, false
	case bsConvert:
		out.WriteString(bs.to)
		return at + bs.length, true
	case bsLiteral:
		out.WriteString(buf[at : at+bs.length])
		return at + bs.length, true
	}
	contentStart := at + bs.length
	if bs.kind == bsInlineOpen {
		contentStart = at + 2
	}
	closeAt, closeLen, kind := findSpanClose(bs.kind, buf, contentStart, final)
	switch kind {
	case closeFound:
		emitSpan(out, bs.kind, buf[contentStart:closeAt])
		return closeAt + closeLen, true
	case closeUnmatched:
		if bs.kind == bsInlineOpen {
			out.WriteByte('$')
			return at + 2, true
		}
		out.WriteString("$$")
		return at + bs.length, true
	}
	return at, false
}

// findSpanClose locates the closer of an inline or display span whose content starts at
// contentStart. The inline closer is an unescaped backslash-paren; the display closer is a
// backslash-bracket, a dollar pair, or the end of an equation environment.
func findSpanClose(kind bsKind, buf string, contentStart int, final bool) (int, int, closeKind) {
	if kind == bsInlineOpen {
		at, ck := findInlineClose(buf, contentStart, final)
		return at, 2, ck
	}
	return findDisplayClose(buf, contentStart, final)
}

// emitSpan writes the canonical form of a span. An inline span is trimmed, because the
// parser's dollar-math flanking rule rejects a padded dollar pair. A display span is joined
// onto one line so a block start inside it cannot split it.
func emitSpan(out *strings.Builder, kind bsKind, interior string) {
	if kind != bsInlineOpen {
		emitDisplaySpan(out, interior)
		return
	}
	trimmed := strings.Trim(interior, " \t\n\v\f\r")
	if trimmed == "" {
		// Nothing to separate two dollars with, so the span collapses.
		out.WriteString("$$")
		return
	}
	out.WriteByte('$')
	pushJoinedLines(out, trimmed)
	out.WriteByte('$')
}
