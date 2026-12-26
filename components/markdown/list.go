// This file is list emission: ordered, unordered, and task lists, the nested blocks
// indented under an item, and the markers and hanging indents they lay out with.
package markdown

import (
	"strings"

	"github.com/yuin/goldmark/ast"
	extensionast "github.com/yuin/goldmark/extension/ast"
)

// emitList renders ordered, unordered, and task lists with a
// two-space indent per nesting level. Markers paint in the muted
// list color. Task boxes use the checked color or the dimmed
// unchecked color.
func (e *emitter) emitList(n *ast.List, depth int) {
	index := n.Start
	for item := n.FirstChild(); item != nil; item = item.NextSibling() {
		li, ok := item.(*ast.ListItem)
		if !ok {
			continue
		}
		if depth == 0 {
			e.markBoundBefore(li)
		}
		bullet, task := e.listBullet(n, li, index)
		index++
		prefix := joinStyled(plainStyledLine(strings.Repeat("  ", depth), styleRun{}), bullet)
		e.emitListItem(li, prefix, depth, task)
	}
}

// markBoundBefore records the lines above a top-level item when the frozen boundary sits before that
// item begins. The checkpoint may land between two items of one list, which is inside the list block
// rather than after it, so the stable line count has to come from the item after the boundary: the
// block's own end lies past it and would freeze the half-written item below. An item with no text of
// its own reports no span, and skipping it costs only the freeze, never its correctness.
func (e *emitter) markBoundBefore(li ast.Node) {
	if e.bound <= 0 || e.boundLines != 0 {
		return
	}
	start, _, ok := blockSpan(li)
	if !ok || start <= e.bound {
		return
	}
	e.boundLines = len(e.lines)
}

// pushItem lays out one list item's own text: the marker heads the
// first visual line and the continuation of a wrapped line opens at
// the item's text column. The marker is a glyph rather than
// indentation, so only this call site knows the column to hang on;
// the wrap stage reads the line as it is and would otherwise start
// the overflow at column zero, under the bullet.
func (e *emitter) pushItem(prefix styledLine, body styledLine) {
	hang := prefix.width()
	from := len(e.lines)
	hangPrefix := plainStyledLine(strings.Repeat(" ", hang), styleRun{})
	for i, ln := range splitStyledLines(body) {
		head := hangPrefix
		if i == 0 {
			head = prefix
		}
		e.lines = append(e.lines, wrapOneHang(joinStyled(head, ln), e.width, hang)...)
	}
	e.addDecor(from, hang)
}

// listBullet builds the marker for one item: a task box, a bullet
// glyph, or the running ordered index. The task flag tells the
// item renderer to skip the inline checkbox node.
func (e *emitter) listBullet(n *ast.List, li *ast.ListItem, index int) (styledLine, bool) {
	if box := taskBox(li); box != "" {
		return plainStyledLine(box, styleRun{}), true
	}
	if n.IsOrdered() {
		return plainStyledLine(indexString(n, index), e.resolved.listEnumeration), false
	}
	return plainStyledLine("• ", e.resolved.listBullet), false
}

// taskBox renders the checkbox prefix for a task item, or empty
// when the item carries no checkbox node. Goldmark nests the box
// inside the item's text block, so the search descends one level.
func taskBox(li *ast.ListItem) string {
	if box := findTaskBox(li); box != nil {
		if box.IsChecked {
			return "[x] "
		}
		return "[ ] "
	}
	return ""
}

// indexString renders an ordered marker, padded so wrapped content
// aligns under the item text.
func indexString(n *ast.List, index int) string {
	s := itoa(index)
	if n.IsOrdered() && n.Marker != 0 {
		s += string(rune(n.Marker))
		return s + " "
	}
	return s + ". "
}

// itoa renders a non-negative int without pulling in strconv for one
// call site.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf []byte
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	return string(buf)
}

// emitListItem renders one list item: a leading marker line plus any
// nested blocks indented under the item content, in the order the source
// wrote them. A task item paints its box checked or dimmed-unchecked and
// skips the inline node.
func (e *emitter) emitListItem(li *ast.ListItem, prefix styledLine, depth int, task bool) {
	if task {
		style := e.resolved.taskUnchecked
		if taskChecked(li) {
			style = e.resolved.taskChecked
		}
		box := plainStyledLine(plainPrefix(prefix.plain, depth), style)
		prefix = joinStyled(plainStyledLine(strings.Repeat("  ", depth), styleRun{}), box)
	}
	hang := prefix.width()
	// The text blocks and the nested blocks are walked together rather than gathered
	// apart. A fenced block written between two paragraphs has to render where the
	// source put it, and taking every paragraph first lifts the one written below the
	// block up above it. A run of text flushes at each block, and the marker line is
	// owed by whichever of the two comes first.
	var run []styledLine
	marked := false
	indentPrefix := plainStyledLine(strings.Repeat(" ", hang), styleRun{})
	flushRun := func() {
		if len(run) == 0 {
			return
		}
		body := joinWithNewline(run)
		run = nil
		if !marked {
			marked = true
			e.pushItem(prefix, body)
			return
		}
		for _, ln := range splitStyledLines(body) {
			e.lines = append(e.lines, wrapOneHang(joinStyled(indentPrefix, ln), e.width, hang)...)
		}
	}
	markOnly := func() {
		if marked {
			return
		}
		marked = true
		e.lines = append(e.lines, prefix)
	}
	for child := li.FirstChild(); child != nil; child = child.NextSibling() {
		switch child.(type) {
		case *ast.TextBlock, *ast.Paragraph:
			run = append(run, e.itemTextString(child, task))
			continue
		}
		if !isBlockNode(child) {
			continue
		}
		flushRun()
		markOnly()
		e.emitNested(child, depth+1)
	}
	flushRun()
	markOnly()
}

// itemTextString renders one item text container into a structured line,
// skipping a nested checkbox node on task items.
func (e *emitter) itemTextString(n ast.Node, task bool) styledLine {
	saved := e.gate
	e.gate = gateState{active: true}
	var b lineBuilder
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		if task {
			if _, ok := child.(*extensionast.TaskCheckBox); ok {
				continue
			}
		}
		e.inline(child, &b)
	}
	e.gate = saved
	return b.line()
}

// taskChecked reports whether the item's checkbox is checked.
func taskChecked(li *ast.ListItem) bool {
	if box := findTaskBox(li); box != nil {
		return box.IsChecked
	}
	return false
}

// findTaskBox locates the checkbox node inside an item's text.
func findTaskBox(li *ast.ListItem) *extensionast.TaskCheckBox {
	for child := li.FirstChild(); child != nil; child = child.NextSibling() {
		if box, ok := child.(*extensionast.TaskCheckBox); ok {
			return box
		}
		switch child.(type) {
		case *ast.TextBlock, *ast.Paragraph:
			for n := child.FirstChild(); n != nil; n = n.NextSibling() {
				if box, ok := n.(*extensionast.TaskCheckBox); ok {
					return box
				}
			}
		}
	}
	return nil
}

// plainPrefix strips the depth indent so the marker alone styles.
func plainPrefix(prefix string, depth int) string {
	return strings.TrimPrefix(prefix, strings.Repeat("  ", depth))
}

// emitNested renders a block nested inside a list item. A nested list
// indents through its own depth prefix and a code block renders at the
// body column with no leftover indentation. Every other block indents by
// two spaces per depth and wraps its content to the cells that indent
// leaves, so the padded line still fits the frame.
func (e *emitter) emitNested(n ast.Node, depth int) {
	// A nested code block keeps the separator the top-level path gives it: its
	// fence markers are hidden too, so without the blank the code reads as part
	// of the item text above it.
	if isCodeBlock(n) && len(e.lines) > 0 && !e.lines[len(e.lines)-1].empty() {
		e.lines = append(e.lines, styledLine{})
	}
	before := len(e.lines)
	var pad styledLine
	switch n.(type) {
	case *ast.List, *ast.CodeBlock, *ast.FencedCodeBlock:
	default:
		pad = plainStyledLine(strings.Repeat("  ", depth), styleRun{})
	}
	e.withWidth(pad.width(), func() { e.emitBlock(n, depth) })
	if pad.empty() {
		return
	}
	for i := before; i < len(e.lines); i++ {
		if e.lines[i].empty() {
			continue
		}
		e.lines[i] = joinStyled(pad, e.lines[i])
	}
}
