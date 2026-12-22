package components

import "github.com/bluespada/ranch"

// Grid lays its cells out in rows of equal-width columns. The column count
// adapts to the width the grid is given: it picks the largest count up to
// Columns where every cell stays at least MinWidth cells wide.
type Grid struct {
	// Children are the cells in row-major order.
	Children []ranch.Element
	// MinWidth is the narrowest a cell may be in cells. Zero uses 24.
	MinWidth int
	// Columns caps the columns on a wide grid. Zero uses 4.
	Columns int
	// Gap is the cells between cells in a row and between rows. Zero uses 1.
	Gap int
}

// gridGap reports the gap between cells.
func (g Grid) gridGap() int {
	if g.Gap <= 0 {
		return 1
	}
	return g.Gap
}

// gridColumns reports how many columns fit in width.
func (g Grid) gridColumns(width int) int {
	most := g.Columns
	if most <= 0 {
		most = 4
	}
	if len(g.Children) > 0 {
		most = min(most, len(g.Children))
	}
	minWidth := g.MinWidth
	if minWidth <= 0 {
		minWidth = 24
	}
	gap := g.gridGap()
	cols := max(most, 1)
	for cols > 1 && cols*minWidth+(cols-1)*gap > width {
		cols--
	}
	return cols
}

// Measure implements ranch.Element by measuring the grid at the available
// width.
func (g Grid) Measure(c ranch.Constraints) ranch.Size {
	return g.tree(c.MaxWidth).Measure(c)
}

// Paint implements ranch.Element by painting the grid at the given width.
func (g Grid) Paint(p *ranch.Painter) {
	p.Child(g.tree(p.Size().Width), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree builds the grid rows at width.
func (g Grid) tree(width int) ranch.Element {
	gap := g.gridGap()
	cols := g.gridColumns(width)
	cellWidth := 0
	if cols > 0 && width > 0 {
		cellWidth = max((width-(cols-1)*gap)/cols, 1)
	}
	rows := make([]ranch.Element, 0, (len(g.Children)+cols-1)/max(cols, 1))
	for start := 0; start < len(g.Children); start += cols {
		cells := make([]ranch.Element, 0, cols)
		for i := start; i < len(g.Children) && i < start+cols; i++ {
			style := ranch.BoxStyle{Flex: ranch.StyleFlexCol}
			if cellWidth > 0 {
				style.Width = cellWidth
			}
			cells = append(cells, ranch.Box{
				Style:    style,
				Children: []ranch.Element{g.Children[i]},
			})
		}
		rows = append(rows, ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: gap},
			Children: cells,
		})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol, Gap: gap},
		Children: rows,
	}
}
