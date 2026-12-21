// This file is block emission: the walk over the document tree, and one method per block
// kind it dispatches to.
package markdown

import (
	"strings"

	"github.com/yuin/goldmark/ast"
	extensionast "github.com/yuin/goldmark/extension/ast"
	gtext "github.com/yuin/goldmark/text"
)

// emitBlocks renders each child of a block container. One blank line separates two
// blocks when the author wrote one, so the paragraph spacing of the source survives, and
// a blank line the author did not write is not invented. One exception earns a separator
// anyway: a code block, whose hidden fence markers would merge it into the block above.
// This is a renderer rule, applied at the same place its renderer applies it.
func (e *emitter) emitBlocks(parent ast.Node, depth int) {
	var prev ast.Node
	// cursor is the byte offset just past the last block emitted, which is where the
	// gap before the next block starts being measured.
	cursor := 0
	havePrev := false
	// lastStop is where the last block ended, used to answer whether a boundary past
	// every block still falls inside this render.
	lastStop := 0
	for child := parent.FirstChild(); child != nil; child = child.NextSibling() {
		if !isBlockNode(child) {
			continue
		}
		start, stop, haveSpan := blockSpan(child)
		if !haveSpan {
			// A block that carries no source segment of its own, a thematic break
			// among them, still occupies a line. Its start is where its own body
			// begins, found by skipping the blank lines the cursor already stands
			// before, and its end is that line's end. Reading the body rather than
			// the cursor keeps the gap rules honest: the blank lines the author
			// wrote belong to the gap, not to the block.
			start = bodyStart(e.src, cursor)
			stop = lineStop(e.src, start)
			// A fence with no body reports no span of its own, so the line the closing
			// marker would sit on is the one right after its opening marker.
			if _, ok := child.(*ast.FencedCodeBlock); ok {
				if end, ok := fenceMarkerEnd(e.src, stop+1); ok {
					stop = end
				}
			}
		} else if h, ok := child.(*ast.Heading); ok && h.Level <= 2 {
			// A setext heading's underline belongs to the heading: goldmark's span
			// covers only the text, but pulldown's range, which the renderer checkpoints
			// against, runs past the --- or === line. Without the extension a
			// boundary at the underline's end matches no block, and the tail
			// path freezes lines the next delta rewrites.
			if end, ok := setextUnderlineEnd(e.src, stop); ok {
				stop = end
			}
		} else if _, ok := child.(*ast.FencedCodeBlock); ok {
			// A fence's closing marker belongs to the fence the same way a setext
			// underline belongs to its heading: goldmark's span stops at the last body
			// line, but the boundary the walk is asked to mark lands at the end of the
			// marker, which no later delta can change. Without the extension a boundary
			// at a fence's end matches no block, so the head never freezes and a
			// code-heavy answer re-renders its whole document on every delta.
			if end, ok := fenceMarkerEnd(e.src, stop); ok {
				stop = end
			}
		} else if _, ok := child.(*extensionast.Table); ok {
			// A table's span comes from its cells, whose segments stop at the last cell's
			// text rather than at the row's line end. The boundary a finished table marks
			// lands at that line end, so the span is extended to it: without this a
			// completed table at the head of an answer never freezes and the whole table
			// re-renders on every delta.
			stop = lineStop(e.src, stop)
		}
		// The frozen boundary falls at the last byte of a top-level block, so it is
		// marked once that block is emitted: the line count it covers includes the
		// block's own lines. This is the renderer capturing checkpoint_output_lines while
		// it renders, rather than rendering the stable region a second time. The
		// boundary must lie inside the block's own span: a later block merely
		// starts past it, and claiming the walk there would freeze tail lines
		// the next delta rewrites.
		closes := e.bound > 0 && e.boundLines == 0 && start <= e.bound && stop >= e.bound
		if havePrev && e.blockGap(cursor, start, prev, child) {
			e.lines = append(e.lines, "")
		}
		e.emitBlock(child, depth)
		// A block may mark the boundary while it emits, which a list item does when the checkpoint
		// falls between two items: that count is finer than this block's own end, so it wins. A
		// boundary strictly inside a block that marked nothing is not this block's end, so the
		// block's whole line count would freeze rows below the boundary and nothing is marked.
		if closes && e.boundLines == 0 && e.bound >= stop {
			e.boundLines = len(e.lines)
		}
		cursor = stop
		lastStop = stop
		prev, havePrev = child, true
	}
	// A boundary at the very end of the walk freezes the whole walk. The
	// bound must sit past the last block: a bound in the middle of the
	// document belongs to the block that contains it, and claiming the
	// whole walk for it would freeze tail lines the next delta rewrites.
	if e.bound > 0 && e.boundLines == 0 && e.bound > lastStop && lastStop+1 >= e.bound {
		e.boundLines = len(e.lines)
	}
}

// bodyStart returns the offset of the first content byte at or after from,
// skipping the newlines and blank lines ahead of it. It is where a block that
// reports no span of its own begins in the source.
func bodyStart(src []byte, from int) int {
	pos := from
	for pos < len(src) {
		if src[pos] != '\n' && !blankBody(src[pos:lineStop(src, pos)]) {
			return pos
		}
		stop := lineStop(src, pos)
		if stop >= len(src) {
			return len(src)
		}
		pos = stop + 1
	}
	return len(src)
}

// lineStop returns the offset of the newline ending the line that starts at pos,
// or the end of the source when the line is unterminated.
func lineStop(src []byte, pos int) int {
	for i := pos; i < len(src); i++ {
		if src[i] == '\n' {
			return i
		}
	}
	return len(src)
}

// blankBody reports whether a line body holds nothing but the markers its
// container writes, which is what a blank line inside a quote or an indented
// block looks like once the markers are set aside.
func blankBody(body []byte) bool {
	for _, b := range body {
		switch b {
		case ' ', '\t', '\n', '>':
		default:
			return false
		}
	}
	return true
}

// blockGap reports whether one blank line belongs between two blocks. It is the port of
// a renderer separator rule, which adds exactly two: the author's own blank line, read from
// the source between the blocks, and one before a code fence whose preceding line is not
// empty. the renderer draws that second one because pretty mode hides the fence markers, so
// without it a list and a code block collapse into each other. A heading earns no
// separator of its own, because its marker is hidden but unpaired.
//
// from and to are the byte offsets just past the previous block and at the start of the
// next, so the author's blank is read from the source between them. A block that reports
// no span of its own still has both offsets by the time this runs, because emitBlocks
// derives them for it.
func (e *emitter) blockGap(from, to int, prev, next ast.Node) bool {
	if gapHasBlankLine(e.src, from, to) {
		return true
	}
	if isCodeBlock(next) {
		return e.linesOpen()
	}
	return false
}

// linesOpen reports whether the frame ends on a rendered line, which is the
// condition the reference checks before it draws the separator a code block
// needs: a block that painted nothing leaves nothing to separate the code from.
func (e *emitter) linesOpen() bool {
	return len(e.lines) > 0 && e.lines[len(e.lines)-1] != ""
}

// blockSpan reports the source byte range one block covers, descending
// into children because a container such as a list or a quote holds no
// lines of its own. An empty node reports false.
func blockSpan(n ast.Node) (start, stop int, ok bool) {
	if segs := n.Lines(); segs != nil && segs.Len() > 0 {
		return segs.At(0).Start, segs.At(segs.Len() - 1).Stop, true
	}
	found := false
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		s, e, ok := blockSpan(child)
		if !ok {
			continue
		}
		if !found || s < start {
			start = s
		}
		if !found || e > stop {
			stop = e
		}
		found = true
	}
	return start, stop, found
}

// setextUnderlineEnd extends a heading's span past its setext underline, reporting the
// underline's last byte. stop is the heading text's last byte; the line right after it
// must read as nothing but = or - to belong to the heading. An ATX heading has no
// underline, so it reports false and the span stands.
func setextUnderlineEnd(src []byte, stop int) (int, bool) {
	if stop < 0 || stop >= len(src) || src[stop] != '\n' {
		return 0, false
	}
	// The underline is the line right after the newline ending the heading text.
	lineStart := stop + 1
	if lineStart >= len(src) {
		return 0, false
	}
	lineEnd := lineStop(src, lineStart)
	if lineEnd <= lineStart {
		return 0, false
	}
	mark := src[lineStart]
	if mark != '=' && mark != '-' {
		return 0, false
	}
	for k := lineStart + 1; k < lineEnd; k++ {
		if src[k] != mark && src[k] != ' ' && src[k] != '\t' {
			return 0, false
		}
	}
	return lineEnd, true
}

// fenceMarkerEnd reports the last byte of the closing marker line that starts at from,
// which is one past the offset a fence's body ends at. goldmark's span for a fenced code
// block covers only its body lines, but a checkpoint lands at the end of the closing
// marker, so the span is extended to it the way a setext heading's is extended past its
// underline. A line that is not a marker reports false, which is what an unterminated
// fence and a body with content still below it look like.
func fenceMarkerEnd(src []byte, from int) (int, bool) {
	if from < 0 || from >= len(src) {
		return 0, false
	}
	end := lineStop(src, from)
	body := strings.TrimLeft(string(src[from:end]), " \t")
	if !isFenceLine(body) {
		return 0, false
	}
	return end, true
}

// gapHasBlankLine reports whether the source between two blocks holds a
// line that reads as empty once its container markers are ignored, which
// is what separates the blocks visually. A quote writes its blank line as
// `>`, so a marker-only line counts, and so does a line of indentation.
func gapHasBlankLine(src []byte, from, to int) bool {
	if from < 0 || to > len(src) || from >= to {
		return false
	}
	for i := from; i < to; i++ {
		if src[i] != '\n' {
			continue
		}
		j := i + 1
		for j < to {
			switch src[j] {
			case ' ', '\t', '\r', '>':
				j++
				continue
			}
			break
		}
		if j < to && src[j] == '\n' {
			return true
		}
	}
	return false
}

// isCodeBlock reports a fenced or indented code block. A code block earns a
// separator even when the source wrote none, because its fence markers are
// hidden in the rendered output: without the blank the code glues to the block
// above and reads as part of it. The reference draws the same line before any
// opening fence whose preceding line is not empty, which covers a fence after a
// list, a table, a rule, or a paragraph alike.
func isCodeBlock(n ast.Node) bool {
	switch n.(type) {
	case *ast.FencedCodeBlock, *ast.CodeBlock:
		return true
	}
	return false
}

// isBlockNode reports whether the node is a block rather than an
// inline node or a stray container.
func isBlockNode(n ast.Node) bool {
	switch n.Kind() {
	case ast.KindTextBlock, ast.KindParagraph, ast.KindHeading, ast.KindList,
		ast.KindBlockquote, ast.KindCodeBlock, ast.KindFencedCodeBlock,
		ast.KindThematicBreak, ast.KindHTMLBlock,
		extensionast.KindTable:
		return true
	}
	return false
}

// emitBlock dispatches one block node to its renderer.
func (e *emitter) emitBlock(n ast.Node, depth int) {
	switch v := n.(type) {
	case *ast.Heading:
		e.emitHeading(v)
	case *ast.Paragraph:
		e.emitParagraph(v)
	case *ast.TextBlock:
		e.emitTextBlock(v)
	case *ast.List:
		e.emitList(v, depth)
	case *ast.Blockquote:
		e.emitBlockquote(v, depth)
	case *ast.CodeBlock:
		e.emitIndentedCode(v)
	case *ast.FencedCodeBlock:
		e.emitFencedCode(v)
	case *ast.ThematicBreak:
		e.emitHR()
	case *ast.HTMLBlock:
		e.emitHTML(v)
	case *extensionast.Table:
		e.emitTable(v)
	}
}

// emitHeading renders an ATX heading with the marker hidden and
// the text styled by heading level, like the renderer heading_inner.
func (e *emitter) emitHeading(n *ast.Heading) {
	text := e.inlineString(n)
	if text == "" {
		return
	}
	level := n.Level - 1
	if level < 0 || level >= len(e.resolved.headings) {
		level = 0
	}
	e.lines = append(e.lines, e.resolved.headings[level].Styled(text))
}

// emitParagraph renders one paragraph, emitting every soft line
// break as the newline the author typed.
func (e *emitter) emitParagraph(n *ast.Paragraph) {
	e.pushLines(e.inlineString(n))
}

// emitTextBlock renders a tight list item's inline content.
func (e *emitter) emitTextBlock(n *ast.TextBlock) {
	e.pushLines(e.inlineString(n))
}

// pushLines appends one inline run, splitting it at embedded breaks so
// a paragraph holding a br tag or a soft line break becomes several
// display lines instead of one string carrying a newline into the
// frame.
func (e *emitter) pushLines(text string) {
	if text == "" {
		return
	}
	parts := strings.Split(text, "\n")
	if parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	e.lines = append(e.lines, parts...)
}

// softBreak renders the break the author typed at the end of one text node. The default is
// the renderer: a soft break collapses to a space, so a hard-wrapped source line flows into one
// paragraph instead of becoming a display line of its own. A renderer built with
// SetSoftBreak(true) keeps the newline, which is what a user message or a plan preview
// needs when each source line must stay its own display line.
func (e *emitter) softBreak(_ gtext.Segment) string {
	if e.keepSoftBreak {
		return "\n"
	}
	return " "
}

// emitBlockquote renders a quote with a stacked border bar on every
// line, matching the renderer: the bar glyph paints dimmed-muted and
// the text inherits the muted quote color. The bar reserves its cells
// while the body renders, so a quote nests inside another quote or a
// narrow frame without a line overflowing by one bar per level.
func (e *emitter) emitBlockquote(n *ast.Blockquote, depth int) {
	before := len(e.lines)
	bar := e.resolved.quoteBar.Faint().Styled("│ ")
	barWidth := visibleWidth(bar)
	e.withWidth(barWidth, func() { e.emitBlocks(n, depth+1) })
	for i := before; i < len(e.lines); i++ {
		if e.lines[i] == "" {
			e.lines[i] = bar
			continue
		}
		e.lines[i] = bar + e.lines[i]
	}
	e.addDecor(before, barWidth)
}

// withWidth runs fn with the body width reduced by cells, so a block
// that decorates every line with a marker wraps its content to what is
// left of the frame. An unset width stays unset: the wrap stages are
// pass-through there, and inventing one would fold text the caller
// never asked to fold.
func (e *emitter) withWidth(cells int, fn func()) {
	if cells <= 0 || e.width <= 0 {
		fn()
		return
	}
	prev := e.width
	e.width = max(prev-cells, 1)
	fn()
	e.width = prev
}

// emitHR renders a thematic break as a full-width rule.
func (e *emitter) emitHR() {
	width := e.width
	if width <= 0 {
		width = 80
	}
	from := len(e.lines)
	e.lines = append(e.lines, e.resolved.hr.Styled(strings.Repeat("─", width)))
	e.markFixed(from)
}

// emitHTML renders a raw HTML block as the text between its tags.
// Markup never reaches the screen and nothing is executed; a block
// holding no text contributes nothing, like the renderer. A literal-markup
// renderer writes the block through, so a prompt that names a tag reads as the
// tag it typed instead of a blank row.
func (e *emitter) emitHTML(n *ast.HTMLBlock) {
	lines := htmlLines(n, e.src)
	if e.literalMarkup {
		e.pushLines(strings.TrimRight(strings.Join(lines, "\n"), "\n"))
		return
	}
	text := strings.Join(strings.Fields(strip(strings.Join(lines, "\n"))), " ")
	if text == "" {
		return
	}
	e.pushLines(text)
}

// htmlLines lists the text an HTML block covers: its own lines and the continuation a tag left open
// when the block ended. The lines stay separate so a literal block keeps the shape its author typed.
func htmlLines(n *ast.HTMLBlock, src []byte) []string {
	lines := make([]string, 0, n.Lines().Len()+1)
	for i := 0; i < n.Lines().Len(); i++ {
		lines = append(lines, codeLine(n.Lines().At(i), src))
	}
	if n.HasClosure() {
		lines = append(lines, codeLine(n.ClosureLine, src))
	}
	return lines
}
