// This file is tables: the row collection, the cell wrapping, and the box drawing, with the
// raw fallback for a table too narrow to draw.
package markdown

import (
	"strings"

	extensionast "github.com/yuin/goldmark/extension/ast"
)

// emitTable renders a GFM table with box-drawing borders, or falls
// back to raw wrapped source lines when the grid cannot fit.
func (e *emitter) emitTable(n *extensionast.Table) {
	data := e.collectTableRows(n)
	if len(data.header) == 0 && len(data.body) == 0 {
		return
	}
	from := len(e.lines)
	e.lines = append(e.lines, e.buildTable(data)...)
	e.markFixed(from)
}

// tableData is a table flattened into rendered cells plus the alignment row.
type tableData struct {
	header [][]styledLine
	body   [][][]styledLine
	align  []extensionast.Alignment
}

// collectTableRows walks a goldmark table into styled cell lines.
func (e *emitter) collectTableRows(n *extensionast.Table) *tableData {
	data := &tableData{}
	for row := n.FirstChild(); row != nil; row = row.NextSibling() {
		_, isHeader := row.(*extensionast.TableHeader)
		// Every span of a header cell paints bold, so the header row reads as
		// a label rather than as body text.
		e.boldRuns = isHeader
		cells := [][]styledLine{}
		var aligns []extensionast.Alignment
		for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
			c, ok := cell.(*extensionast.TableCell)
			if !ok {
				continue
			}
			cells = append(cells, e.cellLines(c))
			aligns = append(aligns, c.Alignment)
		}
		e.boldRuns = false
		if isHeader {
			data.header = cells
			data.align = aligns
			continue
		}
		if _, isRow := row.(*extensionast.TableRow); isRow {
			data.body = append(data.body, cells)
		}
	}
	return data
}

// cellLines renders one cell's inline content into wrapped lines.
func (e *emitter) cellLines(c *extensionast.TableCell) []styledLine {
	line := e.inlineString(c)
	if line.empty() {
		return []styledLine{{}}
	}
	return []styledLine{line}
}

// isCellURL reports whether the field is a URL that must not break.
func isCellURL(field string) bool {
	return strings.HasPrefix(field, "http://") || strings.HasPrefix(field, "https://") ||
		strings.HasPrefix(field, "www.") || strings.Contains(field, "://")
}

// buildTable lays out the grid, shrinking columns toward their
// unbreakable-word floors to fit width, and drops to raw wrapped
// source when even the hard floors cannot fit.
func (e *emitter) buildTable(data *tableData) []styledLine {
	cols := 0
	if len(data.header) > 0 {
		cols = len(data.header)
	}
	for _, row := range data.body {
		if len(row) > cols {
			cols = len(row)
		}
	}
	if cols == 0 {
		return nil
	}
	widths := make([]int, cols)
	aligns := make([]extensionast.Alignment, cols)
	for i := range aligns {
		if i < len(data.align) && data.align[i] != 0 {
			aligns[i] = data.align[i]
		} else {
			aligns[i] = extensionast.AlignLeft
		}
	}
	measure := func(r [][]styledLine) {
		for i, cell := range r {
			if i >= cols {
				break
			}
			for _, ln := range cell {
				if w := ln.width(); w > widths[i] {
					widths[i] = w
				}
			}
		}
	}
	measure(data.header)
	for _, row := range data.body {
		measure(row)
	}
	floors := make([]int, cols)
	floorRow := func(r [][]styledLine) {
		for i, cell := range r {
			if i >= cols {
				break
			}
			for _, ln := range cell {
				if w := cellMinWidth(ln); w > floors[i] {
					floors[i] = w
				}
			}
		}
	}
	floorRow(data.header)
	for _, row := range data.body {
		floorRow(row)
	}
	// The content budget is what the columns share once the borders and the
	// padding around each cell are paid for. MaxWidth caps it below the
	// render width without touching how the rest of the page wraps.
	limit := e.width
	if mw := e.resolved.table.MaxWidth; mw > 0 && mw < limit {
		limit = mw
	}
	pad := e.tablePad()
	usable := limit - (cols*(2*pad+1) + 1)
	if usable < cols {
		return e.rawTableFallback(data, cols)
	}
	floorTotal := 0
	for _, w := range floors {
		floorTotal += w
	}
	total := 0
	for _, w := range widths {
		total += w
	}
	if total > usable {
		if floorTotal > usable {
			hard := hardFloors(data, cols)
			hardTotal := 0
			for _, w := range hard {
				hardTotal += w
			}
			if hardTotal <= usable {
				floors = hard
				floorTotal = hardTotal
			}
		}
		if floorTotal > usable {
			return e.rawTableFallback(data, cols)
		}
		want := make([]int, cols)
		for i := range widths {
			want[i] = widths[i] - floors[i]
			if want[i] < 0 {
				want[i] = 0
			}
		}
		wantTotal := 0
		for _, w := range want {
			wantTotal += w
		}
		extra := usable - floorTotal
		given := 0
		for i := range widths {
			widths[i] = floors[i]
			if wantTotal > 0 && extra > 0 && want[i] > 0 {
				widths[i] += want[i] * extra / wantTotal
			}
			if widths[i] < floors[i] {
				widths[i] = floors[i]
			}
			given += widths[i] - floors[i]
		}
		// Integer division strands the remainder, which left the grid a
		// few cells short of the budget and shifted as cells arrived.
		// Hand it to the columns with the most unmet want, capped at
		// their natural width, like grok's distributor.
		for i := 0; i < cols && given < extra; i++ {
			if widths[i] < floors[i]+want[i] {
				widths[i]++
				given++
			}
		}
	} else if total < usable && e.resolved.table.FillWidth {
		widths = growColumns(widths, usable-total)
	}
	return e.drawTable(data, widths, aligns)
}

// tablePad is the blank cells on each side of a cell. Zero or negative
// in the style means the default single cell.
func (e *emitter) tablePad() int {
	if p := e.resolved.table.Padding; p > 0 {
		return p
	}
	return 1
}

// tableBorders is the resolved glyph set: unset glyphs fall back to box.
func (e *emitter) tableBorders() TableBorders {
	return e.resolved.table.Borders.filled()
}

// growColumns spreads slack over the columns in proportion to what each already
// holds, so the grid fills the frame while keeping the shape its content gave it.
func growColumns(widths []int, slack int) []int {
	if slack <= 0 || len(widths) == 0 {
		return widths
	}
	total := 0
	for _, w := range widths {
		total += w
	}
	out := make([]int, len(widths))
	if total == 0 {
		share := slack / len(widths)
		for i := range out {
			out[i] = widths[i] + share
		}
		out[len(out)-1] += slack - share*len(out)
		return out
	}
	given := 0
	last := len(widths) - 1
	for i, w := range widths {
		added := slack * w / total
		out[i] = w + added
		given += added
	}
	out[last] += slack - given
	return out
}

// hardFloors reports the narrowest width at which each column's text can
// still reflow without losing content: the widest single grapheme in the
// column.
func hardFloors(data *tableData, cols int) []int {
	floors := make([]int, cols)
	row := func(r [][]styledLine) {
		for i, cell := range r {
			if i >= cols {
				break
			}
			for _, ln := range cell {
				if w := widestGrapheme(ln.plain); w > floors[i] {
					floors[i] = w
				}
			}
		}
	}
	row(data.header)
	for _, r := range data.body {
		row(r)
	}
	return floors
}

// widestGrapheme measures the widest single grapheme in a plain line.
func widestGrapheme(text string) int {
	best := 0
	for _, c := range clustersOfPlain(text) {
		if c.w > best {
			best = c.w
		}
	}
	if best == 0 {
		return 1
	}
	return best
}

// rawTableFallback emits the pipe-delimited source lines wrapped to
// width, dropping the grid entirely for a table that cannot fit.
func (e *emitter) rawTableFallback(data *tableData, cols int) []styledLine {
	var out []styledLine
	border := e.resolved.tableBorder
	rowLines := func(r [][]styledLine) {
		b := e.newLineBuilder()
		for i := 0; i < cols; i++ {
			cell := styledLine{}
			if i < len(r) && len(r[i]) > 0 {
				cell = r[i][0]
			}
			lead := "| "
			if i > 0 {
				lead = " | "
			}
			b.write(border, lead)
			b.writeLine(cell)
		}
		b.write(border, " |")
		out = appendWrap(out, b.line(), e.width)
	}
	rowLines(data.header)
	for _, row := range data.body {
		rowLines(row)
	}
	return out
}

// drawTable builds the box-drawing grid with a header divider and
// dividers between body rows. Cells wrap to their column width with
// inline styling preserved per line.
func (e *emitter) drawTable(data *tableData, widths []int, aligns []extensionast.Alignment) []styledLine {
	var out []styledLine
	border := e.resolved.tableBorder
	g := e.tableBorders()
	pad := e.tablePad()
	line := func(l, m, r rune) styledLine {
		var raw strings.Builder
		raw.WriteRune(l)
		for i, w := range widths {
			if i > 0 {
				raw.WriteRune(m)
			}
			raw.WriteString(strings.Repeat(string(g.Horizontal), w+2*pad))
		}
		raw.WriteRune(r)
		return plainStyledLine(raw.String(), border)
	}
	wrapped := func(row [][]styledLine) [][][]styledLine {
		cols := len(widths)
		cells := make([][]styledLine, cols)
		height := 1
		for i := 0; i < cols; i++ {
			cell := styledLine{}
			if i < len(row) && len(row[i]) > 0 {
				cell = row[i][0]
			}
			cells[i] = wrapCell(cell, widths[i])
			if len(cells[i]) > height {
				height = len(cells[i])
			}
		}
		rows := make([][][]styledLine, height)
		for h := 0; h < height; h++ {
			rows[h] = make([][]styledLine, cols)
			for i := 0; i < cols; i++ {
				if h < len(cells[i]) {
					rows[h][i] = []styledLine{cells[i][h]}
				} else {
					rows[h][i] = []styledLine{{}}
				}
			}
		}
		return rows
	}
	out = append(out, line(g.TopLeft, g.TopT, g.TopRight))
	for _, visual := range wrapped(data.header) {
		out = append(out, e.bodyLine(visual, widths, aligns, border))
	}
	out = append(out, line(g.LeftT, g.Cross, g.RightT))
	for i, row := range data.body {
		for _, visual := range wrapped(row) {
			out = append(out, e.bodyLine(visual, widths, aligns, border))
		}
		if i < len(data.body)-1 && !e.resolved.table.HideRowDividers {
			out = append(out, line(g.LeftT, g.Cross, g.RightT))
		}
	}
	out = append(out, line(g.BottomLeft, g.BottomT, g.BottomRight))
	return out
}

// bodyLine renders one visual row of the grid. Each border glyph and the
// padding around a cell carry the border color on their own run, and a
// cell's text keeps whatever color its own runs asked for.
func (e *emitter) bodyLine(row [][]styledLine, widths []int, aligns []extensionast.Alignment, bar styleRun) styledLine {
	b := e.newLineBuilder()
	v := string(e.tableBorders().Vertical)
	for i, w := range widths {
		b.write(bar, v)
		cell := styledLine{}
		if i < len(row) && len(row[i]) > 0 {
			cell = row[i][0]
		}
		cell = truncateStyledLine(cell, w, e.resolved.text)
		lead, trail := cellPaddingCounts(cell.width(), w, aligns[i], e.tablePad())
		b.write(styleRun{}, strings.Repeat(" ", lead))
		b.writeLine(cell)
		b.write(styleRun{}, strings.Repeat(" ", trail))
	}
	b.write(bar, v)
	return b.line()
}

// cellPaddingCounts reports the blank cells on each side of one cell's text:
// the alignment picks the side that takes the slack, and each side keeps the
// single space that separates the text from the border.
func cellPaddingCounts(cellWidth, w int, a extensionast.Alignment, pad int) (lead, trail int) {
	slack := max(w-cellWidth, 0)
	switch a {
	case extensionast.AlignRight:
		return slack + pad, pad
	case extensionast.AlignCenter:
		left := slack / 2
		return left + pad, slack - left + pad
	default:
		return pad, slack + pad
	}
}

// truncateStyledLine shortens one cell to its column width, cutting on a
// grapheme boundary and marking the cut with an ellipsis.
func truncateStyledLine(cell styledLine, w int, base styleRun) styledLine {
	if cell.width() <= w {
		return cell
	}
	if w <= 1 {
		return plainStyledLine("…", base)
	}
	clusters := clustersOfPlain(cell.plain)
	cur := 0
	cut := 0
	for i, c := range clusters {
		if cur+c.w > w-1 {
			cut = i
			break
		}
		cur += c.w
		cut = i + 1
	}
	endByte := byteAt(clusters, cell.plain, cut)
	return joinStyled(cell.slice(0, endByte), plainStyledLine("…", base))
}

// visibleWidth measures a plain line in terminal cells, counting wide glyphs
// correctly. Printable ASCII is one cell per byte, which is every plain line
// in a transcript, so that path skips the grapheme walk.
func visibleWidth(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7e {
			return displayWidth(s)
		}
	}
	return len(s)
}
