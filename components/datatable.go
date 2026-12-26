package components

import (
	"fmt"
	"sort"

	"github.com/bluespada/ranch"
)

// DataTableColumn describes one column of a DataTable.
type DataTableColumn[T any] struct {
	// Title is the column heading. A click on a sortable heading sorts the
	// table by that column.
	Title string
	// Width fixes the content width in cells. Zero fits the widest visible
	// cell and the title.
	Width int
	// Align places cells and the title inside the column.
	Align ranch.TableAlign
	// Cell draws one row's cell.
	Cell func(row T, index int) ranch.Element
	// Less reports whether row a sorts before row b. Nil makes the column
	// unsortable.
	Less func(a, b T) bool
}

// DataTable is a controlled table with clickable, sortable column titles and
// pagination. The application owns the page, sort, and selection state and
// updates it from the callbacks.
//
// When focused, Left and Right change the page and Up and Down move the
// selection within the sorted rows.
type DataTable[T any] struct {
	// Columns are the columns in display order.
	Columns []DataTableColumn[T]
	// Rows are the table rows in source order.
	Rows []T
	// Page is the zero-based page index.
	Page int
	// PageSize is the rows per page. Zero uses 8.
	PageSize int
	// SortColumn is the sorted column, or -1 for source order.
	SortColumn int
	// SortDesc sorts the column in descending order.
	SortDesc bool
	// Selected is the selected row index in the sorted rows, or -1.
	Selected int
	// Focus and ID connect the table to a focus manager. Nil Focus means the
	// table is always active.
	Focus *ranch.Focus
	ID    string
	// OnSort receives the column and direction chosen by a title click.
	OnSort func(column int, desc bool)
	// OnPage receives the requested page.
	OnPage func(page int)
	// OnSelect receives the clicked or selected row index in the sorted rows.
	OnSelect func(index int)
	// Empty is shown when there are no rows. Zero uses "no rows".
	Empty string
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// pageSize reports the rows per page.
func (d DataTable[T]) pageSize() int {
	if d.PageSize <= 0 {
		return 8
	}
	return d.PageSize
}

// Sorted returns the rows in the active sort order.
func (d DataTable[T]) Sorted() []T {
	rows := append([]T(nil), d.Rows...)
	if d.SortColumn < 0 || d.SortColumn >= len(d.Columns) {
		return rows
	}
	less := d.Columns[d.SortColumn].Less
	if less == nil {
		return rows
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if d.SortDesc {
			return less(rows[j], rows[i])
		}
		return less(rows[i], rows[j])
	})
	return rows
}

// pageCount reports the number of pages.
func (d DataTable[T]) pageCount(rows, size int) int {
	return max((rows+size-1)/size, 1)
}

// Measure implements ranch.Element by measuring the table at the available
// width.
func (d DataTable[T]) Measure(c ranch.Constraints) ranch.Size {
	return d.tree(c.MaxWidth).Measure(c)
}

// Paint implements ranch.Element by painting the table under a foreground
// overlay, so cells that leave their color unset take the palette color.
func (d DataTable[T]) Paint(p *ranch.Painter) {
	style := styleOrDefault(d.Style)
	previous := p.Advanced().Overlay()
	next := previous
	if next.Fg == ranch.ColorDefault {
		next.Fg = style.Foreground
	}
	p.Advanced().SetOverlay(next)
	defer p.Advanced().SetOverlay(previous)
	p.Child(d.tree(p.Size().Width), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// OnKey implements ranch.KeyHandler: Left and Right change the page and Up and
// Down move the selection.
func (d DataTable[T]) OnKey(key ranch.Key) bool {
	if !keyPress(key) || !controlActive(d.Focus, d.ID) {
		return false
	}
	rows := d.Sorted()
	if len(rows) == 0 {
		return false
	}
	size := d.pageSize()
	pages := d.pageCount(len(rows), size)
	if key.Code == ranch.KeyLeft {
		page := min(max(d.Page-1, 0), pages-1)
		if page != d.Page && d.OnPage != nil {
			d.OnPage(page)
		}
		return true
	}
	if key.Code == ranch.KeyRight {
		page := min(max(d.Page+1, 0), pages-1)
		if page != d.Page && d.OnPage != nil {
			d.OnPage(page)
		}
		return true
	}
	if key.Code == ranch.KeyUp {
		next := min(max(d.Selected-1, 0), len(rows)-1)
		if next != d.Selected && d.OnSelect != nil {
			d.OnSelect(next)
		}
		return true
	}
	if key.Code == ranch.KeyDown {
		next := min(max(d.Selected+1, 0), len(rows)-1)
		if next != d.Selected && d.OnSelect != nil {
			d.OnSelect(next)
		}
		return true
	}
	return false
}

// tree builds the header row, the page rows, and the pager footer.
func (d DataTable[T]) tree(width int) ranch.Element {
	style := styleOrDefault(d.Style)
	rows := d.Sorted()
	size := d.pageSize()
	pages := d.pageCount(len(rows), size)
	page := min(max(d.Page, 0), pages-1)
	start := min(page*size, len(rows))
	end := min(start+size, len(rows))
	visible := rows[start:end]

	cells := make([][]ranch.Element, len(visible))
	for i, row := range visible {
		cells[i] = make([]ranch.Element, len(d.Columns))
		for c, column := range d.Columns {
			if column.Cell != nil {
				cells[i][c] = column.Cell(row, start+i)
			}
		}
	}
	widths := d.columnWidths(visible, cells, width)

	header := make([]ranch.Element, len(d.Columns))
	for i, column := range d.Columns {
		header[i] = d.headerCell(i, column, widths[i], style)
	}
	children := []ranch.Element{
		ranch.Box{Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1}, Children: header},
		ranch.Separator{Color: style.Muted},
	}
	if len(visible) == 0 {
		text := d.Empty
		if text == "" {
			text = "no rows"
		}
		children = append(children, ranch.Text{
			Style: ranch.TextStyle{Color: style.Muted},
			Child: text,
		})
	}
	for i := range visible {
		index := start + i
		rowCells := make([]ranch.Element, len(d.Columns))
		for c, column := range d.Columns {
			rowCells[c] = ranch.Box{
				Style: ranch.BoxStyle{
					Flex:    ranch.StyleFlexRow,
					Width:   widths[c],
					Justify: tableJustify(column.Align),
				},
				Children: []ranch.Element{cells[i][c]},
			}
		}
		rowBox := ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
			Children: rowCells,
		}
		rowIndex := index
		rowBox.OnClick = func() {
			if d.OnSelect != nil {
				d.OnSelect(rowIndex)
			}
		}
		var rowElem ranch.Element = rowBox
		if index == d.Selected {
			rowElem = Overlay{
				Style: ranch.Style{Fg: style.Background, Bg: style.Bar},
				Child: rowBox,
			}
		}
		children = append(children, rowElem, ranch.Separator{Color: style.Muted})
	}
	children = append(children, d.pager(len(rows), page, pages, style))
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: 0},
		Children: children,
	}
}

// headerCell draws one clickable title with its sort arrow when sorted.
func (d DataTable[T]) headerCell(index int, column DataTableColumn[T], width int, style TextStyle) ranch.Element {
	label := column.Title
	sorted := d.SortColumn == index && column.Less != nil
	if sorted {
		if d.SortDesc {
			label += " ▼"
		} else {
			label += " ▲"
		}
	}
	color := style.Muted
	if sorted {
		color = style.Bar
	}
	cell := ranch.Box{
		Style: ranch.BoxStyle{
			Flex:    ranch.StyleFlexRow,
			Width:   width,
			Justify: tableJustify(column.Align),
		},
		Children: []ranch.Element{
			ranch.Text{
				Style: ranch.TextStyle{Color: color, Bold: true},
				Child: label,
			},
		},
	}
	if column.Less != nil {
		columnIndex := index
		cell.OnClick = func() {
			if d.OnSort == nil {
				return
			}
			desc := false
			if d.SortColumn == columnIndex {
				desc = !d.SortDesc
			}
			d.OnSort(columnIndex, desc)
		}
	}
	return cell
}

// pager draws the row count and the page controls.
func (d DataTable[T]) pager(total, page, pages int, style TextStyle) ranch.Element {
	left := fmt.Sprintf("%d rows", total)
	if total > 0 {
		first := page*d.pageSize() + 1
		last := min(first+d.pageSize()-1, total)
		left = fmt.Sprintf("%d-%d of %d", first, last, total)
	}
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1, Justify: ranch.JustifySpaceBetween},
		Children: []ranch.Element{
			ranch.Text{Style: ranch.TextStyle{Color: style.Muted}, Child: left},
			ranch.Box{
				Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
				Children: []ranch.Element{
					d.pageButton("‹", page-1, page > 0, style),
					ranch.Text{
						Style: ranch.TextStyle{Color: style.Foreground},
						Child: fmt.Sprintf("%d / %d", page+1, pages),
					},
					d.pageButton("›", page+1, page < pages-1, style),
				},
			},
		},
	}
}

// pageButton draws one pager control, highlighted and clickable when enabled.
func (d DataTable[T]) pageButton(glyph string, target int, enabled bool, style TextStyle) ranch.Element {
	if !enabled {
		return ranch.Text{Style: ranch.TextStyle{Color: style.Muted}, Child: glyph}
	}
	box := ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow},
		Children: []ranch.Element{ranch.Text{Style: ranch.TextStyle{Color: style.Bar, Bold: true}, Child: glyph}},
	}
	box.OnClick = func() {
		if d.OnPage != nil {
			d.OnPage(target)
		}
	}
	return box
}

// columnWidths fits the column widths to the available width. A column never
// goes below its title width, and a fixed column never goes below Width.
func (d DataTable[T]) columnWidths(visible []T, cells [][]ranch.Element, width int) []int {
	const minimum = 3
	const capWidth = 48
	n := len(d.Columns)
	if n == 0 {
		return nil
	}
	natural := make([]int, n)
	lower := make([]int, n)
	for i, column := range d.Columns {
		titleWidth := ranch.StringWidth(column.Title)
		if column.Less != nil {
			titleWidth += 2
		}
		lower[i] = max(titleWidth, minimum)
		w := titleWidth
		if column.Width > 0 {
			w = max(w, column.Width)
			lower[i] = max(lower[i], column.Width)
		} else {
			constraints := ranch.Constraints{MaxWidth: capWidth}
			for r := range visible {
				if cells[r][i] == nil {
					continue
				}
				w = max(w, cells[r][i].Measure(constraints).Width)
			}
		}
		natural[i] = max(w, lower[i])
	}
	if width <= 0 {
		return natural
	}
	space := max(width-(n-1), n)
	total := 0
	for _, w := range natural {
		total += w
	}
	if total <= space {
		out := make([]int, n)
		copy(out, natural)
		extra := space - total
		for i := range out {
			out[i] += extra * natural[i] / total
		}
		used := 0
		for _, w := range out {
			used += w
		}
		for i := 0; used < space && i < n; i++ {
			out[i]++
			used++
		}
		return out
	}
	out := make([]int, n)
	copy(out, lower)
	used := 0
	weight := 0
	for i := range out {
		used += out[i]
		weight += natural[i] - out[i]
	}
	remaining := space - used
	if remaining <= 0 || weight <= 0 {
		return out
	}
	allocated := 0
	for i := range out {
		add := remaining * (natural[i] - out[i]) / weight
		out[i] += add
		allocated += add
	}
	for i := 0; allocated < remaining && i < n; i++ {
		if out[i] < natural[i] {
			out[i]++
			allocated++
		}
	}
	return out
}

// tableJustify maps a table alignment to a row justify value.
func tableJustify(align ranch.TableAlign) ranch.Justify {
	if align == ranch.TableAlignRight {
		return ranch.JustifyEnd
	}
	if align == ranch.TableAlignCenter {
		return ranch.JustifyCenter
	}
	return ranch.JustifyStart
}
