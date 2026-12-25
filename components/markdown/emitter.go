// This file is the emitter: the buffer one render pass fills, the indentation it carries,
// and the base and emphasis runs every line is drawn with.
package markdown

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/bluespada/ranch"
	"github.com/yuin/goldmark/ast"
)

// The emphasis attributes one inline run can carry. They identify strong,
// emphasis, and strikethrough.
const (
	attrBold = iota + 1
	attrItalic
	attrStrike
)

// emitter accumulates rendered lines plus the link targets the
// inline pass records. It owns no state beyond one render, so the
// renderer stays loop-ownable.
type emitter struct {
	style    *StyleBag
	resolved resolvedStyles
	codes    map[string][]string
	src      []byte
	lines    []string
	// blocks records the code blocks this render produced, in document
	// order, so a copy can hand back the body as written.
	blocks []CodeBlock
	// boldRuns carries the header weight while a table header's cells are
	// emitted, which the renderer applies to every header span.
	boldRuns bool
	// linkID counts the links the inline pass stamps on its OSC 8
	// sequences. The id groups the fragments of one link that wraps across
	// lines, so the terminal treats them as one hover unit.
	linkID uint32
	// attrs is the stack of emphasis levels the inline pass is inside. A
	// run inside a link inside a bold run carries both, and the stack is
	// what tells the two apart.
	attrs []int
	// inLink reports whether the inline pass is inside a link, whose color
	// and underline every run it holds carries.
	inLink bool
	osc8   bool
	width  int
	lexers func(string) chroma.Lexer
	// open is the renderer's memo for the fence currently streaming. It lives
	// on the renderer rather than the emitter because one render builds a fresh
	// emitter, while a streamed fence spans many renders.
	open *fenceMemo
	// bound is the byte offset in src where the frozen boundary falls, or 0 when
	// this render has no boundary to mark. The walk records the line count it
	// covers in boundLines, so the boundary's line count comes from the same pass
	// that produced the lines rather than a second render of the stable region.
	// This is a checkpoint output line count, captured while rendering.
	bound      int
	boundLines int
	// keepSoftBreak keeps the author's newline inside a paragraph, which the renderer
	// that built this emitter chose through SetSoftBreak.
	keepSoftBreak bool
	// gate is the markup gate one inline run threads through its text nodes. It is a value
	// rather than a set of fields because a container opens a fresh one and no other pass
	// reads it.
	gate gateState
	// literalMarkup shows raw HTML as written, which is what a prompt does with a tag the operator
	// typed.
	literalMarkup bool
	// fixed records the rendered line ranges that hold fixed structure (tables
	// and mermaid diagrams) rather than flowing text, so a stream effect can
	// leave them alone.
	fixed []lineRange
	// decor records, per rendered line, how many leading cells are decoration
	// (list markers, quote bars) rather than text.
	decor []int
}

// addDecor records cells leading decoration cells on the lines from index from
// to the render's current end.
func (e *emitter) addDecor(from, cells int) {
	if cells <= 0 {
		return
	}
	for len(e.decor) < len(e.lines) {
		e.decor = append(e.decor, 0)
	}
	for i := max(from, 0); i < len(e.decor); i++ {
		e.decor[i] += cells
	}
}

// decorFlags reports, per rendered line, the leading decoration cells.
func (e *emitter) decorFlags() []int {
	out := make([]int, len(e.lines))
	copy(out, e.decor)
	return out
}

// lineRange is a half-open rendered line range.
type lineRange struct{ from, to int }

// markFixed records that the lines from from to the render's current end are
// fixed structure.
func (e *emitter) markFixed(from int) {
	if to := len(e.lines); to > from {
		e.fixed = append(e.fixed, lineRange{from, to})
	}
}

// staticFlags reports, per rendered line, whether the line is fixed structure.
func (e *emitter) staticFlags() []bool {
	if len(e.fixed) == 0 {
		return make([]bool, len(e.lines))
	}
	flags := make([]bool, len(e.lines))
	for _, r := range e.fixed {
		for i := max(r.from, 0); i < min(r.to, len(flags)); i++ {
			flags[i] = true
		}
	}
	return flags
}

// renderLines walks the parsed document and emits one display line per
// string, applying StyleBag colors inline, and reports the code blocks
// it found. src is the exact transformed text doc was parsed from, so
// inline nodes can slice their bytes back out without a lookup.
func (r *Renderer) renderLines(doc *ast.Document, src []byte, width int, bound int) Output {
	if doc == nil {
		return Output{}
	}
	e := &emitter{
		style:    &r.style,
		resolved: r.resolved,
		codes:    r.codeCache,
		osc8:     r.osc8,
		width:    width,
		lexers:   r.lexerFor,
		open:     &r.fenceMemo,
		src:      src,
	}
	e.bound = bound
	e.keepSoftBreak = r.softBreak
	e.literalMarkup = r.literalMarkup
	e.emitBlocks(doc, 0)
	return Output{Lines: e.lines, Blocks: e.blocks, Bound: e.boundLines, Static: e.staticFlags(), Decor: e.decorFlags()}
}

// baseRun wraps a span in the body text color, inheriting the terminal
// default when the token is empty.
//
// The base run carries no emphasis and no link color: it is for the
// structural text around a link, like the parentheses around its URL.
func (e *emitter) baseRun(text string) string {
	if text == "" {
		return ""
	}
	return e.resolved.text.Styled(text)
}

// textRun styles one run of inline text.
//
// The run carries the emphasis its ancestors asked for and the color of
// the innermost link, or the body color when no link is open. A color and
// an attribute are separate categories in the terminal, so they do not
// fight: a link inside a bold run stays bold and keeps the link's own
// color.
func (e *emitter) textRun(text string) string {
	if text == "" {
		return ""
	}
	return e.currentStyle().Styled(text)
}

// currentStyle is the style one inline run carries: the emphasis attributes
// the ancestors asked for, then the color of the innermost link or the body
// text.
func (e *emitter) currentStyle() styleRun {
	st := styleRun{}
	for _, attr := range e.attrs {
		switch attr {
		case attrBold:
			st = mergeRun(st, e.resolved.strong)
		case attrItalic:
			st = mergeRun(st, e.resolved.emph)
		case attrStrike:
			st = st.Strikethrough(true)
		}
	}
	if e.inLink {
		return fg(st, e.style.md.Link).Underline(true)
	}
	if e.boldRuns {
		st = st.Bold()
	}
	return mergeRun(st, e.resolved.text)
}

// mergeRun layers overlay's color and attributes onto base, so an emphasis run
// keeps the body color's other attributes while taking the overlay's emphasis.
func mergeRun(base, overlay styleRun) styleRun {
	if overlay.st.Fg != ranch.ColorDefault {
		base.st.Fg = overlay.st.Fg
	}
	base.st.Attrs |= overlay.st.Attrs
	return base
}

// pushAttr opens one emphasis level.
func (e *emitter) pushAttr(attr int) {
	e.attrs = append(e.attrs, attr)
}

// popAttr closes the innermost emphasis level.
func (e *emitter) popAttr() {
	if len(e.attrs) == 0 {
		return
	}
	e.attrs = e.attrs[:len(e.attrs)-1]
}
