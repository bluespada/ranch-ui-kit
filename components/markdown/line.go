// This file is the structured line model: plain text split into styled runs.
// Layout reads the plain text and its byte offsets, and cuts slice the runs
// directly, so no SGR escape is parsed back out of the text.
package markdown

import (
	"strings"

	"github.com/bluespada/ranch"
)

// lineSpan is one run of plain text carrying one resolved style.
type lineSpan struct {
	text  string
	style styleRun
}

// styledLine is one rendered line: its plain text and the styled runs it is
// split into. plain is always the concatenation of the span texts.
type styledLine struct {
	spans []lineSpan
	plain string
}

// lineBuilder assembles one styledLine from styled writes, expanding tabs the
// way the display pipeline always did. plain only holds bytes once a line has
// more than one span, so the common one-run line allocates no byte buffer.
type lineBuilder struct {
	spans []lineSpan
	plain []byte
	// arena, when set, is the emitter's per-render span storage. Spans are
	// appended there so a render allocates one backing array for all its lines
	// instead of one slice per line.
	arena *[]lineSpan
	start int
}

// write appends text in one style. Tabs expand to spaces so the width pipeline
// never drops them.
func (b *lineBuilder) write(st styleRun, text string) {
	if text == "" {
		return
	}
	text = ExpandTabs(text)
	b.appendSpan(lineSpan{text: text, style: st})
}

// appendSpan adds one span, filling plain from the first span the moment a
// second span arrives.
func (b *lineBuilder) appendSpan(sp lineSpan) {
	if n := len(b.spans); n == 1 {
		b.plain = append(b.plain, b.spans[0].text...)
		b.plain = append(b.plain, sp.text...)
	} else if n > 1 {
		b.plain = append(b.plain, sp.text...)
	}
	if b.arena == nil {
		b.spans = append(b.spans, sp)
		return
	}
	if len(b.spans) == 0 {
		b.start = len(*b.arena)
	}
	*b.arena = append(*b.arena, sp)
	b.spans = (*b.arena)[b.start:len(*b.arena):len(*b.arena)]
}

// writeLine appends an already structured line.
func (b *lineBuilder) writeLine(l styledLine) {
	if len(l.spans) == 0 {
		return
	}
	for _, sp := range l.spans {
		b.appendSpan(sp)
	}
}

// line returns the assembled line. A single span shares its string as the
// plain text, so the common one-run line copies nothing.
func (b *lineBuilder) line() styledLine {
	if len(b.spans) == 0 {
		return styledLine{}
	}
	if len(b.spans) == 1 {
		return styledLine{spans: b.spans, plain: b.spans[0].text}
	}
	return styledLine{spans: b.spans, plain: string(b.plain)}
}

// plainStyledLine returns a one-run line of text in st.
func plainStyledLine(text string, st styleRun) styledLine {
	if text == "" {
		return styledLine{}
	}
	return styledLine{spans: []lineSpan{{text: text, style: st}}, plain: text}
}

// empty reports whether the line draws nothing.
func (l styledLine) empty() bool { return l.plain == "" }

// width reports the display cells the line occupies.
func (l styledLine) width() int { return visibleWidth(l.plain) }

// slice returns the part of the line covering the plain byte range [start, end).
func (l styledLine) slice(start, end int) styledLine {
	if start < 0 {
		start = 0
	}
	if end > len(l.plain) {
		end = len(l.plain)
	}
	if start >= end {
		return styledLine{}
	}
	if start == 0 && end == len(l.plain) {
		return l
	}
	spans := make([]lineSpan, 0, len(l.spans))
	pos := 0
	for _, sp := range l.spans {
		next := pos + len(sp.text)
		if next <= start {
			pos = next
			continue
		}
		if pos >= end {
			break
		}
		a := max(start-pos, 0)
		b := min(end-pos, len(sp.text))
		spans = append(spans, lineSpan{text: sp.text[a:b], style: sp.style})
		pos = next
	}
	return styledLine{spans: spans, plain: l.plain[start:end]}
}

// joinStyled concatenates lines into one.
func joinStyled(parts ...styledLine) styledLine {
	spans := 0
	plainLen := 0
	for _, p := range parts {
		spans += len(p.spans)
		plainLen += len(p.plain)
	}
	if spans == 0 {
		return styledLine{}
	}
	out := styledLine{spans: make([]lineSpan, 0, spans)}
	if spans == len(parts) && spans > 0 {
		// Every part is a single span: plain joins from the span texts.
		var b strings.Builder
		b.Grow(plainLen)
		for _, p := range parts {
			if len(p.spans) == 0 {
				continue
			}
			out.spans = append(out.spans, p.spans...)
			b.WriteString(p.spans[0].text)
		}
		out.plain = b.String()
		return out
	}
	var b strings.Builder
	b.Grow(plainLen)
	for _, p := range parts {
		if len(p.spans) == 0 {
			continue
		}
		out.spans = append(out.spans, p.spans...)
		b.WriteString(p.plain)
	}
	out.plain = b.String()
	return out
}

// applyBase merges base under every span's own style.
func (l styledLine) applyBase(base styleRun) styledLine {
	if len(l.spans) == 0 || base.empty() {
		return l
	}
	spans := make([]lineSpan, len(l.spans))
	for i, sp := range l.spans {
		spans[i] = lineSpan{text: sp.text, style: mergeStyles(base, sp.style)}
	}
	return styledLine{spans: spans, plain: l.plain}
}

// withLink sets the link target on every span.
func (l styledLine) withLink(url string) styledLine {
	if len(l.spans) == 0 || url == "" {
		return l
	}
	spans := make([]lineSpan, len(l.spans))
	for i, sp := range l.spans {
		sp.style.st.Link = url
		spans[i] = sp
	}
	return styledLine{spans: spans, plain: l.plain}
}

// splitStyledLines splits a line at embedded newlines, keeping every piece
// including an empty trailing piece when the line ends in a newline.
func splitStyledLines(l styledLine) []styledLine {
	if len(l.plain) == 0 {
		return []styledLine{{}}
	}
	var out []styledLine
	start := 0
	for i := 0; i < len(l.plain); i++ {
		if l.plain[i] != '\n' {
			continue
		}
		out = append(out, l.slice(start, i))
		start = i + 1
	}
	out = append(out, l.slice(start, len(l.plain)))
	return out
}

// joinWithNewline joins lines with a newline between them, the structured form
// of strings.Join.
func joinWithNewline(lines []styledLine) styledLine {
	if len(lines) == 0 {
		return styledLine{}
	}
	parts := make([]styledLine, 0, len(lines)*2-1)
	for i, l := range lines {
		if i > 0 {
			parts = append(parts, plainStyledLine("\n", styleRun{}))
		}
		parts = append(parts, l)
	}
	return joinStyled(parts...)
}

// ranchSpans returns the line as ranch spans for rendering. Adjacent spans of
// the same style merge so the element carries one run per style change.
func (l styledLine) ranchSpans() []ranch.Span {
	_, out := l.appendRanchSpans(make([]ranch.Span, 0, len(l.spans)))
	return out
}

// appendRanchSpans appends this line's coalesced spans to arena and
// returns the grown arena and the sub-slice for this line. Merging
// adjacent equal styles can only extend the last appended span, which
// sits at the arena tail for this line, so no published span of an
// earlier line is ever rewritten.
func (l styledLine) appendRanchSpans(arena []ranch.Span) ([]ranch.Span, []ranch.Span) {
	start := len(arena)
	for _, sp := range l.spans {
		ts := sp.style.textStyle()
		if len(arena) > start && arena[len(arena)-1].Style == ts {
			arena[len(arena)-1].Text += sp.text
			continue
		}
		arena = append(arena, ranch.Span{Text: sp.text, Style: ts})
	}
	return arena, arena[start:]
}

// ansi projects the line back to the SGR string form callers and tests read.
func (l styledLine) ansi() string {
	if len(l.spans) == 0 {
		return ""
	}
	if len(l.spans) == 1 && l.spans[0].style.empty() {
		return l.spans[0].text
	}
	var b strings.Builder
	for _, sp := range l.spans {
		b.WriteString(sp.style.Styled(sp.text))
	}
	return b.String()
}
