// This file is inline content: how a run of text, a link, an image, and a raw HTML fragment
// are turned into a string, and how adjacent text nodes are merged first.
package markdown

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/yuin/goldmark/ast"
	gtext "github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// inlineString renders a container's inline children into one string where every soft line break
// becomes a newline, with the markup gate reading the plain text before any escape is written.
//
// The gate cannot run on the finished string, because that string already holds the escapes a tag
// cut would land inside. It runs per text node and carries its state across nodes, because the
// parser splits a tag a model writes into several of them and no single piece carries both its
// opening and its closing angle bracket.
func (e *emitter) inlineString(n ast.Node) string {
	saved := e.gate
	e.gate = gateState{active: true}
	body := e.childInline(n)
	e.gate = saved
	return ExpandTabs(body)
}

// inline renders one inline node into the buffer. A text node's plain text goes through the gate
// first, so a tag never reaches the style pass and no escape ever holds one.
func (e *emitter) inline(n ast.Node, sb *strings.Builder) {
	switch v := n.(type) {
	case *ast.Text:
		if v.IsRaw() {
			sb.WriteString(e.textRun(string(v.Segment.Value(e.src))))
			break
		}
		plain := decodeText(v, e.src)
		if e.gate.active {
			plain = e.gate.keep(plain)
		}
		sb.WriteString(e.textRun(plain))
		switch {
		case v.HardLineBreak():
			sb.WriteString("\n")
		case v.SoftLineBreak():
			sb.WriteString(e.softBreak(v.Segment))
		}
	case *ast.String:
		value := decodeEntities(string(v.Value))
		if e.gate.active {
			value = e.gate.keep(value)
		}
		sb.WriteString(e.baseRun(value))
		// goldmark records emphasis level in the node itself: one wrapper
		// is italic, two is bold.
	case *ast.Emphasis:
		attr := attrItalic
		if v.Level >= 2 {
			attr = attrBold
		}
		e.pushAttr(attr)
		sb.WriteString(e.childInline(n))
		e.popAttr()
	case *ast.CodeSpan:
		sb.WriteString(e.resolved.code.Styled(strings.Trim(string(v.Text(e.src)), "`")))
	case *mathNode:
		// Inline math is one line by construction: row separators
		// from a multi-row environment collapse to semicolons so a
		// paragraph never breaks in the middle of a span.
		rows := convertMathRows(string(v.tex.Value(e.src)), v.display)
		for i, row := range rows {
			if i > 0 {
				sb.WriteString("; ")
			}
			sb.WriteString(e.baseRun(row))
		}
	case *ast.Link:
		e.emitLink(v, sb)
	case *ast.AutoLink:
		e.emitAutoLink(v, sb)
	case *ast.Image:
		sb.WriteString(e.emitImage(v))
	case *ast.RawHTML:
		sb.WriteString(e.rawHTML(v))
	case *strikeNode:
		e.pushAttr(attrStrike)
		sb.WriteString(e.childInline(n))
		e.popAttr()
	default:
		sb.WriteString(e.childInline(n))
	}
}

// emitLink renders text plus the URL in parentheses, matching
// pretty links: underlined link text, muted URL.
//
// The link text carries the link style and the emphasis its ancestors
// asked for. The style is applied to the text as one run rather than
// wrapped around it, because a nested run re-opens the body color and
// the underline underneath it, which left every link reading as plain
// body text.
func (e *emitter) emitLink(v *ast.Link, sb *strings.Builder) {
	url := string(v.Destination)
	if url == "" {
		sb.WriteString(e.childInline(v))
		return
	}
	// The link's text carries the link color and underline, so the runs
	// inside it are styled with the link open.
	e.inLink = true
	inner := e.childInline(v)
	e.inLink = false
	sb.WriteString(e.hyperlink(url, inner))
	e.writeLinkSuffix(sb, url, ansi.Strip(inner))
	if title := string(v.Title); title != "" {
		sb.WriteString(e.baseRun(" "))
		sb.WriteString(linkTitleStyle(e.style.md.LinkTitle).Styled("\"" + title + "\""))
	}
}

// writeLinkSuffix writes the address a link points at, for a reader who has no
// other way to reach it.
//
// A terminal that follows OSC 8 turns the link text into the link, so the
// address printed beside it is a second copy of what a click already carries,
// and the label alone is what the reader wants. The address comes back when the
// renderer was built without that capability, because then the text is the only
// thing on screen and the target would otherwise be lost, and it is still left
// off when the label itself spells the address out: reading a URL twice teaches
// nothing. A link with no text keeps its address in both cases, since an empty
// run would leave nothing to click or copy.
func (e *emitter) writeLinkSuffix(sb *strings.Builder, url, label string) {
	if label == "" {
		sb.WriteString(e.hyperlink(url, linkURLStyle(e.style.md.LinkURL).Styled(url)))
		return
	}
	if e.osc8 || spellsAddress(label, url) {
		return
	}
	sb.WriteString(e.baseRun(" ("))
	sb.WriteString(e.hyperlink(url, linkURLStyle(e.style.md.LinkURL).Styled(url)))
	sb.WriteString(e.baseRun(")"))
}

// spellsAddress reports whether a link's own text already reads as the address
// it points at, which is what makes a trailing copy of the address redundant. A
// mail link drops its scheme for the comparison, because the text of a mailto
// link is the address without it.
func spellsAddress(label, url string) bool {
	return label == url || label == strings.TrimPrefix(url, "mailto:")
}

// emitAutoLink renders an autolink: the address itself, underlined.
//
// An email address points at a mailto, and a host that carries no scheme points at the http scheme,
// which is what the link parser inferred when it found them. A link-shaped run that is really a tag a
// model wrote, such as <antml:invoke>, is markup rather than an address: the angle brackets of an
// autolink stay visible, so painting it would put a tag on screen.
func (e *emitter) emitAutoLink(v *ast.AutoLink, sb *strings.Builder) {
	url := string(v.URL(e.src))
	if v.AutoLinkType == ast.AutoLinkEmail {
		// An scp-style remote is not an email address. The parser
		// stopped at the colon, so the rest of the path is left as text
		// and the address is left plain rather than turned into a mail
		// link that opens the wrong thing.
		if scpRemote(e.src, string(v.Label(e.src))) {
			sb.WriteString(e.textRun(string(v.Label(e.src))))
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
	e.inLink = true
	styled := e.currentStyle().Styled(label)
	e.inLink = false
	sb.WriteString(e.hyperlink(url, styled))
}

// emitImage renders an image as its alt text, linked to the address when the
// terminal follows hyperlinks. The URL is never fetched. The alt text carries
// the link style, so an image reads as something the reader can follow.
func (e *emitter) emitImage(v *ast.Image) string {
	alt := e.childInline(v)
	url := string(v.Destination)
	if url == "" {
		return alt
	}
	urlStyle := e.style.md.LinkURL
	if e.style.md.ImageText != "" {
		urlStyle = e.style.md.ImageText
	}
	if alt == "" {
		return e.hyperlink(url, linkURLStyle(urlStyle).Styled(url))
	}
	var styledAlt string
	if len(e.resolved.image) > 0 {
		styledAlt = e.resolved.image.Styled(alt)
	} else {
		e.inLink = true
		styledAlt = e.currentStyle().Styled(alt)
		e.inLink = false
	}
	var sb strings.Builder
	sb.WriteString(e.hyperlink(url, styledAlt))
	e.writeLinkSuffix(&sb, url, ansi.Strip(alt))
	return sb.String()
}

// hyperlink wraps one run in an OSC 8 sequence. When the renderer was built
// without OSC 8 capability the run is returned unchanged, so no escape bytes
// are emitted at all.
//
// The sequence carries the link id as an id parameter, which is what groups
// the fragments of one link that wraps across lines into a single hover unit
// in the terminal.
func (e *emitter) hyperlink(url, run string) string {
	if !e.osc8 || url == "" || run == "" {
		return run
	}
	id := e.linkID
	e.linkID++
	return ansi.SetHyperlink(url, fmt.Sprintf("id=%d", id)) + run + ansi.ResetHyperlink()
}

// childInline renders all inline children of a node into a string.
func (e *emitter) childInline(n ast.Node) string {
	var sb strings.Builder
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		e.inline(child, &sb)
	}
	return sb.String()
}

// autoLinkLabel returns the text an autolink shows, brackets included.
//
// The parser hands over the address alone, but the source wrote the
// address between angle brackets and the reader expects to see them, so
// they are read back from the source around the address.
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
//
// The parser stops the address at the colon, so the source is searched for
// the colon that follows it. A remote like git@host:org/repo is not a
// mail address, and turning it into a mailto opens the wrong thing.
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
// single Text node with a widened segment. A node that ends a line is
// never folded, neither as the anchor nor as the sibling: the merged
// node keeps the anchor's flags, so folding would drop the break
// marker the renderer reads to fold a paragraph back into one space.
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
// here and the character references are resolved after, in the order the
// library's own renderer uses. A raw segment is written through, because
// it is literal by construction. Unescaping only touches ASCII
// punctuation, so a literal backslash-n stays the two characters the
// author typed.
func decodeText(n *ast.Text, src []byte) string {
	value := n.Value(src)
	if n.IsRaw() {
		return string(value)
	}
	return decodeEntities(unescapeText(string(value)))
}

// unescapeText resolves the CommonMark backslash escapes of one text
// segment. The LaTeX delimiters this renderer treats as math keep their
// backslash: an opener whose closer has not arrived is shown as pending
// source, and stripping the backslash there would hide that it is a math
// opener at all.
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
// entity renders as its character instead of leaking source bytes,
// matching the renderer entity pass. A code span never takes this path.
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
func (e *emitter) rawHTML(n *ast.RawHTML) string {
	if e.literalMarkup {
		return e.textRun(rawSegments(n, e.src))
	}
	var sb strings.Builder
	for i := 0; i < n.Segments.Len(); i++ {
		if isBreakTag(segmentText(n.Segments.At(i), e.src)) {
			sb.WriteString("\n")
		}
	}
	return sb.String()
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
