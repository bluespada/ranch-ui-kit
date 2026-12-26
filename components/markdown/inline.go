// This file is inline content: how a run of text, a link, an image, and a raw HTML fragment
// are turned into one structured line, and how adjacent text nodes are merged first.
package markdown

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark/ast"
	gtext "github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// inlineString renders a container's inline children into one structured line
// under a fresh markup gate, with every soft line break collapsed to the
// break e.softBreak returns.
//
// The gate runs per text node and carries its state across nodes, because the
// parser splits a tag a model writes into several of them and no single piece
// carries both its opening and its closing angle bracket.
func (e *emitter) inlineString(n ast.Node) styledLine {
	saved := e.gate
	e.gate = gateState{active: true}
	line := e.childInline(n)
	e.gate = saved
	return line
}

// childInline renders all inline children of n into one line under the current
// gate and style state.
func (e *emitter) childInline(n ast.Node) styledLine {
	b := e.newLineBuilder()
	e.writeChildren(n, &b)
	return b.line()
}

// newLineBuilder returns a builder whose spans come from the emitter's
// per-render span storage.
func (e *emitter) newLineBuilder() lineBuilder {
	return lineBuilder{arena: &e.spanBuf}
}

// writeChildren renders every inline child of n into b.
func (e *emitter) writeChildren(n ast.Node, b *lineBuilder) {
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		e.inline(child, b)
	}
}

// inline renders one inline node into the builder. A text node's plain text
// goes through the gate first, so a tag never reaches the style pass.
func (e *emitter) inline(n ast.Node, b *lineBuilder) {
	switch v := n.(type) {
	case *ast.Text:
		if v.IsRaw() {
			b.write(e.currentStyle(), string(v.Segment.Value(e.src)))
			return
		}
		plain := decodeText(v, e.src)
		if e.gate.active {
			plain = e.gate.keep(plain)
		}
		b.write(e.currentStyle(), plain)
		if v.HardLineBreak() {
			b.write(styleRun{}, "\n")
			return
		}
		if v.SoftLineBreak() {
			b.write(e.currentStyle(), e.softBreak(v.Segment))
		}
	case *ast.String:
		value := decodeEntities(string(v.Value))
		if e.gate.active {
			value = e.gate.keep(value)
		}
		b.write(e.baseStyle(), value)
	case *ast.Emphasis:
		// goldmark records emphasis level in the node itself: one wrapper
		// is italic, two is bold.
		attr := attrItalic
		if v.Level >= 2 {
			attr = attrBold
		}
		e.pushAttr(attr)
		e.writeChildren(n, b)
		e.popAttr()
	case *ast.CodeSpan:
		b.write(e.resolved.code, strings.Trim(string(v.Text(e.src)), "`"))
	case *mathNode:
		// Inline math is one line by construction: row separators
		// from a multi-row environment collapse to semicolons so a
		// paragraph never breaks in the middle of a span.
		rows := convertMathRows(string(v.tex.Value(e.src)), v.display)
		for i, row := range rows {
			if i > 0 {
				b.write(e.baseStyle(), "; ")
			}
			b.write(e.baseStyle(), row)
		}
	case *ast.Link:
		e.emitLink(v, b)
	case *ast.AutoLink:
		e.emitAutoLink(v, b)
	case *ast.Image:
		e.emitImage(v, b)
	case *ast.RawHTML:
		e.rawHTML(v, b)
	case *strikeNode:
		e.pushAttr(attrStrike)
		e.writeChildren(n, b)
		e.popAttr()
	default:
		e.writeChildren(n, b)
	}
}

// emitLink renders text plus the URL in parentheses, matching pretty links:
// underlined link text, muted URL.
func (e *emitter) emitLink(v *ast.Link, b *lineBuilder) {
	url := string(v.Destination)
	if url == "" {
		e.writeChildren(v, b)
		return
	}
	// The link's text carries the link color and underline, so the runs inside
	// it are styled with the link open.
	prevIn, prevURL := e.inLink, e.linkURL
	e.inLink = true
	e.linkURL = url
	inner := e.childInline(v)
	e.inLink, e.linkURL = prevIn, prevURL
	b.writeLine(inner)
	e.writeLinkSuffix(b, url, inner.plain)
	if title := string(v.Title); title != "" {
		b.write(e.baseStyle(), " ")
		b.write(linkTitleStyle(e.style.md.LinkTitle), `"`+title+`"`)
	}
}

// writeLinkSuffix writes the address a link points at, for a reader who has no
// other way to reach it.
func (e *emitter) writeLinkSuffix(b *lineBuilder, url, label string) {
	if label == "" {
		e.writeLink(b, url, e.style.md.LinkURL, url)
		return
	}
	if e.osc8 || spellsAddress(label, url) {
		return
	}
	b.write(e.baseStyle(), " (")
	e.writeLink(b, url, e.style.md.LinkURL, url)
	b.write(e.baseStyle(), ")")
}

// writeLink writes text styled as a link whose target is url. When the renderer
// was built without OSC 8 capability the text is written without a link target.
func (e *emitter) writeLink(b *lineBuilder, url, colorToken, text string) {
	st := linkURLStyle(colorToken)
	if e.osc8 && url != "" {
		st.st.Link = url
	}
	b.write(st, text)
}

// spellsAddress reports whether a link's own text already reads as the address
// it points at, which is what makes a trailing copy of the address redundant. A
// mail link drops its scheme for the comparison, because the text of a mailto
// link is the address without it.
func spellsAddress(label, url string) bool {
	return label == url || label == strings.TrimPrefix(url, "mailto:")
}

// emitAutoLink renders an autolink: the address itself, underlined.
func (e *emitter) emitAutoLink(v *ast.AutoLink, b *lineBuilder) {
	url := string(v.URL(e.src))
	if v.AutoLinkType == ast.AutoLinkEmail {
		// An scp-style remote is not an email address. The parser
		// stopped at the colon, so the rest of the path is left as text
		// and the address is left plain rather than turned into a mail
		// link that opens the wrong thing.
		if scpRemote(e.src, string(v.Label(e.src))) {
			b.write(e.currentStyle(), string(v.Label(e.src)))
			return
		}
		url = "mailto:" + url
	}
	if v.AutoLinkType == ast.AutoLinkURL && isTagName(string(v.Label(e.src))) {
		return
	}
	// The angle brackets of an autolink are part of the source text and
	// stay visible, so the link wraps the address between them.
	label := autoLinkLabel(e.src, v)
	prevIn, prevURL := e.inLink, e.linkURL
	e.inLink = true
	e.linkURL = url
	b.write(e.currentStyle(), label)
	e.inLink, e.linkURL = prevIn, prevURL
}

// emitImage renders an image as its alt text, linked to the address when the
// terminal follows hyperlinks. The URL is never fetched. The alt text carries
// the link style, so an image reads as something the reader can follow.
func (e *emitter) emitImage(v *ast.Image, b *lineBuilder) {
	alt := e.childInline(v)
	url := string(v.Destination)
	if url == "" {
		b.writeLine(alt)
		return
	}
	urlStyle := e.style.md.LinkURL
	if e.style.md.ImageText != "" {
		urlStyle = e.style.md.ImageText
	}
	if alt.empty() {
		e.writeLink(b, url, urlStyle, url)
		return
	}
	styledAlt := alt
	if !e.resolved.image.empty() {
		styledAlt = alt.applyBase(e.resolved.image)
	} else {
		prevIn, prevURL := e.inLink, e.linkURL
		e.inLink = true
		e.linkURL = url
		styledAlt = alt.applyBase(e.currentStyle())
		e.inLink, e.linkURL = prevIn, prevURL
	}
	if e.osc8 && url != "" {
		styledAlt = styledAlt.withLink(url)
	}
	b.writeLine(styledAlt)
	e.writeLinkSuffix(b, url, alt.plain)
}

// autoLinkLabel returns the text an autolink shows, brackets included.
func autoLinkLabel(src []byte, v *ast.AutoLink) string {
	label := string(v.Label(src))
	if label == "" {
		return label
	}
	// The address sits between the angle brackets in the source, so the
	// brackets are the bytes around it.
	idx := bytes.Index(src, []byte(label))
	if idx < 0 {
		return label
	}
	end := idx + len(label)
	if idx > 0 && end < len(src) && src[idx-1] == '<' && src[end] == '>' {
		return "<" + label + ">"
	}
	return label
}

// scpRemote reports whether an address the parser read as an email is
// really an scp-style remote, where the path follows a colon.
func scpRemote(src []byte, label string) bool {
	if !strings.Contains(label, "@") {
		return false
	}
	idx := strings.Index(string(src), label)
	if idx < 0 {
		return false
	}
	end := idx + len(label)
	if end >= len(src) {
		return false
	}
	return src[end] == ':'
}

// mergeAdjacentText coalesces runs of Text siblings that share a
// contiguous source range into one node. The link parser splits its
// label into per-character Text nodes, and without this pass styling
// would be re-opened for every single glyph.
func mergeAdjacentText(n ast.Node) {
	mergeTextChildren(n)
	for child := n.FirstChild(); child != nil; {
		next := child.NextSibling()
		mergeAdjacentText(child)
		child = next
	}
}

// mergeTextChildren folds adjacent Text children of one node into a
// single Text node with a widened segment.
func mergeTextChildren(parent ast.Node) {
	for child := parent.FirstChild(); child != nil; {
		anchor, ok := child.(*ast.Text)
		if !ok {
			child = child.NextSibling()
			continue
		}
		for s := anchor.NextSibling(); s != nil; {
			next := s.NextSibling()
			t, ok := s.(*ast.Text)
			if !ok || t.Segment.Padding != 0 || t.Segment.ForceNewline ||
				anchor.Segment.Stop != t.Segment.Start ||
				anchor.SoftLineBreak() || anchor.HardLineBreak() ||
				t.SoftLineBreak() || t.HardLineBreak() ||
				t.IsRaw() != anchor.IsRaw() {
				break
			}
			anchor.Segment = anchor.Segment.WithStop(t.Segment.Stop)
			parent.RemoveChild(parent, s)
			s = next
		}
		child = anchor.NextSibling()
	}
}

// segmentText extracts the raw bytes of a source segment.
func segmentText(seg gtext.Segment, src []byte) string {
	return string(seg.Value(src))
}

// decodeText resolves one text node's source segment: goldmark hands the
// raw bytes, so the backslash escapes CommonMark defines are unescaped
// here and the character references are resolved after.
func decodeText(n *ast.Text, src []byte) string {
	value := n.Value(src)
	if n.IsRaw() {
		return string(value)
	}
	return decodeEntities(unescapeText(string(value)))
}

// unescapeText resolves the CommonMark backslash escapes of one text
// segment. The LaTeX delimiters this renderer treats as math keep their
// backslash.
func unescapeText(s string) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != 0x5c || i+1 >= len(s) || !util.IsPunct(s[i+1]) || isLatexDelimiter(s[i+1]) {
			out.WriteByte(s[i])
			continue
		}
		i++
		out.WriteByte(s[i])
	}
	return out.String()
}

// decodeEntities resolves character references in one text run so an
// entity renders as its character instead of leaking source bytes. A code
// span never takes this path.
func decodeEntities(s string) string {
	if !strings.ContainsRune(s, '&') {
		return s
	}
	b := util.ResolveNumericReferences([]byte(s))
	return string(util.ResolveEntityNames(b))
}

// rawHTML folds one inline HTML run into text: a break tag opens a new
// line and every other tag disappears, so no markup reaches the screen.
// A literal-markup renderer writes the tag through as the author typed it.
func (e *emitter) rawHTML(n *ast.RawHTML, b *lineBuilder) {
	if e.literalMarkup {
		b.write(e.currentStyle(), rawSegments(n, e.src))
		return
	}
	for i := 0; i < n.Segments.Len(); i++ {
		if isBreakTag(segmentText(n.Segments.At(i), e.src)) {
			b.write(styleRun{}, "\n")
		}
	}
}

// rawSegments joins the source bytes of one raw HTML run, which is the tag as written.
func rawSegments(n *ast.RawHTML, src []byte) string {
	var sb strings.Builder
	for i := 0; i < n.Segments.Len(); i++ {
		sb.WriteString(segmentText(n.Segments.At(i), src))
	}
	return sb.String()
}

// isBreakTag reports a br tag, the one inline tag that opens a new
// visual line instead of disappearing.
func isBreakTag(tag string) bool {
	t := strings.ToLower(strings.TrimSpace(tag))
	t = strings.TrimSuffix(strings.TrimPrefix(t, "<"), ">")
	t = strings.TrimSuffix(t, "/")
	return t == "br"
}
