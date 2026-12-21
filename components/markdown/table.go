// This file is tables: the row collection, the cell wrapping, and the box drawing, with the
// raw fallback for a table too narrow to draw.
package markdown

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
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

// collectTableRows flattens a table node into rendered cells plus the
// alignment row.
type tableData struct {
	header [][]string
	body   [][][]string
	align  []extensionast.Alignment
}

// collectTableRows walks a goldmark table into plain cell strings.
func (e *emitter) collectTableRows(n *extensionast.Table) *tableData {
	data := &tableData{}
	for row := n.FirstChild(); row != nil; row = row.NextSibling() {
		_, isHeader := row.(*extensionast.TableHeader)
		// the renderer paints every span of a header cell bold, so the
		// header row reads as a label rather than as body text.
		e.boldRuns = isHeader
		cells := [][]string{}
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
//
// The cell is measured by its visible cells and broken at the cell's own
// break points, so a link or a bold run inside the cell keeps its styling
// across the wrap. the renderer splits the cell into styled spans for the
// same reason: a table rebuilds its cells from the spans, so the styling
// has to survive the rebuild.
func (e *emitter) cellLines(c *extensionast.TableCell) []string {
	text := e.inlineString(c)
	if text == "" {
		return []string{""}
	}
	return []string{text}
}

// isCellURL reports whether the field is a URL that must not break.
func isCellURL(field string) bool {
	return strings.HasPrefix(field, "http://") || strings.HasPrefix(field, "https://") ||
		strings.HasPrefix(field, "www.") || strings.Contains(field, "://")
}

// buildTable lays out the grid, shrinking columns toward their
// unbreakable-word floors to fit width, and drops to raw wrapped
// source when even the hard floors cannot fit.
func (e *emitter) buildTable(data *tableData) []string {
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
	measure := func(r [][]string) {
		for i, cell := range r {
			if i >= cols {
				break
			}
			for _, ln := range cell {
				if w := visibleWidth(ln); w > widths[i] {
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
	floorRow := func(r [][]string) {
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
	// padding around each cell are paid for.
	usable := e.width - (3*cols + 1)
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
		// The word floors are the width a column needs to keep every word
		// whole. When they fit, the leftover cells go to the columns that
		// want them most, so a column holding prose grows before one
		// holding a short label.
		if floorTotal > usable {
			// The word floors do not fit either. Fall back to the grapheme
			// floors, the narrowest width at which the cell text can still
			// reflow, and let the cells wrap inside them. the renderer does
			// the same, and keeps the word floors only when even the
			// grapheme floors cannot fit.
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
		for i := range widths {
			widths[i] = floors[i]
			if wantTotal > 0 && extra > 0 && want[i] > 0 {
				widths[i] += want[i] * extra / wantTotal
			}
			if widths[i] < floors[i] {
				widths[i] = floors[i]
			}
		}
	} else if total < usable {
		// The grid came out narrower than the frame. The columns keep what their
		// content asked for and share the slack in proportion to it, so a column
		// carrying prose grows more than one holding a single letter, and the
		// table spans the frame instead of shrinking to its content. Without
		// this the same table is nine cells wide in a forty-cell frame and a
		// hundred-cell frame alike.
		widths = growColumns(widths, usable-total)
	}
	return e.drawTable(data, widths, aligns)
}

// growColumns spreads slack over the columns in proportion to what each already
// holds, so the grid fills the frame while keeping the shape its content gave it.
//
// The integer division leaves a remainder, and the last column takes it rather than
// an earlier one, because a trailing column is the one a reader already expects to
// absorb raggedness. Columns with no content at all share the slack evenly when
// every column is empty, so an empty table still draws a grid the width of the
// frame instead of a grid of no cells.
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
// column. It is the renderer hard_floors, the second floor the layout falls
// back to when the word floors do not fit.
func hardFloors(data *tableData, cols int) []int {
	floors := make([]int, cols)
	row := func(r [][]string) {
		for i, cell := range r {
			if i >= cols {
				break
			}
			for _, ln := range cell {
				if w := widestGrapheme(ln); w > floors[i] {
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

// widestGrapheme measures the widest single grapheme in a cell.
func widestGrapheme(text string) int {
	best := 0
	for _, g := range ansi.Strip(text) {
		if w := ansi.StringWidth(string(g)); w > best {
			best = w
		}
	}
	if best == 0 {
		return 1
	}
	return best
}

// rawTableFallback emits the pipe-delimited source lines wrapped to
// width, dropping the grid entirely for a table that cannot fit.
// URLs overflow whole so click detection keeps working.
func (e *emitter) rawTableFallback(data *tableData, cols int) []string {
	var out []string
	border := e.resolved.tableBorder
	rowLines := func(r [][]string) {
		var line strings.Builder
		for i := 0; i < cols; i++ {
			cell := ""
			if i < len(r) && len(r[i]) > 0 {
				cell = r[i][0]
			}
			lead := "| "
			if i > 0 {
				lead = " | "
			}
			line.WriteString(border.Styled(lead))
			line.WriteString(e.cellRun(cell))
		}
		line.WriteString(border.Styled(" |"))
		out = append(out, wrapOne(line.String(), e.width)...)
	}
	rowLines(data.header)
	for _, row := range data.body {
		rowLines(row)
	}
	return out
}

// drawTable builds the box-drawing grid with a header divider and
// dividers between body rows, like the renderer. Cells wrap to their
// column width with inline styling preserved per line.
func (e *emitter) drawTable(data *tableData, widths []int, aligns []extensionast.Alignment) []string {
	var out []string
	border := e.resolved.tableBorder
	line := func(l, m, r string) string {
		var raw strings.Builder
		raw.WriteString(l)
		for i, w := range widths {
			if i > 0 {
				raw.WriteString(m)
			}
			raw.WriteString(strings.Repeat("─", w+2))
		}
		raw.WriteString(r)
		return border.Styled(raw.String())
	}
	wrapped := func(row [][]string) [][][]string {
		cols := len(widths)
		cells := make([][]string, cols)
		height := 1
		for i := 0; i < cols; i++ {
			text := ""
			if i < len(row) && len(row[i]) > 0 {
				text = row[i][0]
			}
			cells[i] = wrapCell(text, widths[i])
			if len(cells[i]) > height {
				height = len(cells[i])
			}
		}
		rows := make([][][]string, height)
		for h := 0; h < height; h++ {
			rows[h] = make([][]string, cols)
			for i := 0; i < cols; i++ {
				if h < len(cells[i]) {
					rows[h][i] = []string{cells[i][h]}
				} else {
					rows[h][i] = []string{""}
				}
			}
		}
		return rows
	}
	out = append(out, line("┌", "┬", "┐"))
	for _, visual := range wrapped(data.header) {
		out = append(out, e.bodyLine(visual, widths, aligns, border))
	}
	out = append(out, line("├", "┼", "┤"))
	for i, row := range data.body {
		for _, visual := range wrapped(row) {
			out = append(out, e.bodyLine(visual, widths, aligns, border))
		}
		if i < len(data.body)-1 {
			out = append(out, line("├", "┼", "┤"))
		}
	}
	out = append(out, line("└", "┴", "┘"))
	return out
}

// bodyLine renders one content row: vertical bars as one styled run,
// cells as plain padded text.
// bodyLine renders one visual row of the grid. Each border glyph and the
// padding around a cell carry the border color on their own run, and a
// cell's text keeps whatever color its own runs asked for. Styling the
// whole line as a single run instead would let an inline style inside a
// cell end with a reset that strips the color off every border glyph and
// space after it, which is what left the grid looking half painted.
func (e *emitter) bodyLine(row [][]string, widths []int, aligns []extensionast.Alignment, bar ansi.Style) string {
	var sb strings.Builder
	for i, w := range widths {
		sb.WriteString(bar.Styled("│"))
		text := ""
		if i < len(row) && len(row[i]) > 0 {
			text = row[i][0]
		}
		text = truncatePlain(text, w)
		lead, trail := cellPadding(text, w, aligns[i])
		sb.WriteString(lead)
		sb.WriteString(e.cellRun(text))
		sb.WriteString(trail)
	}
	sb.WriteString(bar.Styled("│"))
	return sb.String()
}

// cellRun returns one cell's text under the body text color, so a cell
// with no markup of its own never borrows the border color. Text that
// already holds runs is left alone, because every run the emitter built
// re-opens the color it wants.
func (e *emitter) cellRun(text string) string {
	if text == "" || strings.ContainsRune(text, 0x1b) {
		return text
	}
	return e.resolved.text.Styled(text)
}

// cellPadding reports the blank run on each side of one cell's text: the
// alignment picks the side that takes the slack, and each side keeps the
// single space that separates the text from the border.
func cellPadding(text string, w int, a extensionast.Alignment) (lead, trail string) {
	pad := max(w-visibleWidth(text), 0)
	switch a {
	case extensionast.AlignRight:
		return strings.Repeat(" ", pad+1), " "
	case extensionast.AlignCenter:
		left := pad / 2
		return strings.Repeat(" ", left+1), strings.Repeat(" ", pad-left+1)
	default:
		return " ", strings.Repeat(" ", pad+1)
	}
}

// truncatePlain shortens one cell to its column width, cutting on a
// grapheme boundary and marking the cut with an ellipsis. The cell was
// already wrapped to the column width, so this fires only on a cell whose
// content the wrap could not break. A cell that overflows its column
// pushes the whole row past the frame width, where the terminal lays it
// out as two rows and every row below it shifts down.
func truncatePlain(text string, w int) string {
	if visibleWidth(text) <= w {
		return text
	}
	if w <= 1 {
		return "…"
	}
	var sb strings.Builder
	cur := 0
	for _, g := range ansi.Strip(text) {
		gw := ansi.StringWidth(string(g))
		if cur+gw > w-1 {
			break
		}
		sb.WriteRune(g)
		cur += gw
	}
	return sb.String() + "…"
}

// visibleWidth measures a line in terminal cells, ignoring ANSI
// escape codes and counting wide glyphs correctly. Printable ASCII
// is one cell per byte, which is every plain line in a transcript,
// so that path skips the grapheme walk.
func visibleWidth(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7e {
			return ansi.StringWidth(s)
		}
	}
	return len(s)
}
