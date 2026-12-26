package components

import (
	"strings"

	"github.com/bluespada/ranch"
)

// TreeItem is one node of a Tree.
type TreeItem struct {
	// ID identifies the node in Expanded, Selected, and the callbacks.
	ID string
	// Label is the node text.
	Label string
	// Children are the child nodes, drawn when the node is expanded.
	Children []TreeItem
	// Disabled mutes the node and skips it during keyboard navigation.
	Disabled bool
}

// Tree is a controlled tree view. The application owns Expanded (open node IDs)
// and Selected (the selected node ID) and updates them from OnToggle and
// OnSelect.
//
// Up and Down move the selection across visible nodes; Right expands a closed
// node or moves to its first child; Left collapses an open node or moves to its
// parent; Enter and Space toggle the selected node. A label click selects a
// node and a marker click toggles it. The tree is one focus stop through Focus
// and ID.
type Tree struct {
	// Items are the root nodes in display order.
	Items []TreeItem
	// Expanded holds the IDs of nodes whose children are shown.
	Expanded map[string]bool
	// Selected is the selected node ID.
	Selected string
	// Focus and ID connect the tree to a focus manager. Nil Focus means the
	// tree is always active.
	Focus *ranch.Focus
	ID    string
	// OnSelect receives the newly selected node ID.
	OnSelect func(id string)
	// OnToggle receives the requested expansion state of a node.
	OnToggle func(id string, expanded bool)
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// treeRow is one visible node: its item, depth, parent, and expansion state.
type treeRow struct {
	item        TreeItem
	depth       int
	parent      string
	hasChildren bool
	expanded    bool
}

// Measure implements ranch.Element by measuring the visible rows.
func (t Tree) Measure(constraints ranch.Constraints) ranch.Size {
	return t.tree().Measure(constraints)
}

// Paint implements ranch.Element by painting the visible rows.
func (t Tree) Paint(p *ranch.Painter) {
	p.Child(t.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// OnKey implements ranch.KeyHandler.
func (t Tree) OnKey(key ranch.Key) bool {
	if !keyPress(key) || !controlActive(t.Focus, t.ID) {
		return false
	}
	rows := t.visibleRows()
	index := t.selectedIndex(rows)
	if key.Code == ranch.KeyDown {
		t.selectRow(rows, nextEnabled(rows, index, 1))
		return true
	}
	if key.Code == ranch.KeyUp {
		t.selectRow(rows, nextEnabled(rows, index, -1))
		return true
	}
	if key.Code == ranch.KeyRight {
		if index < 0 {
			return false
		}
		row := rows[index]
		if !row.hasChildren {
			return false
		}
		if !row.expanded {
			t.toggleRow(row)
			return true
		}
		for i := index + 1; i < len(rows); i++ {
			if rows[i].depth == row.depth+1 && !rows[i].item.Disabled {
				t.selectRow(rows, i)
				break
			}
		}
		return true
	}
	if key.Code == ranch.KeyLeft {
		if index < 0 {
			return false
		}
		row := rows[index]
		if row.expanded {
			t.toggleRow(row)
			return true
		}
		if row.parent != "" {
			for i, candidate := range rows {
				if candidate.item.ID == row.parent {
					t.selectRow(rows, i)
					break
				}
			}
		}
		return true
	}
	if key.Code == ranch.KeyEnter || key.Code == ranch.KeySpace {
		if index < 0 || !rows[index].hasChildren {
			return false
		}
		t.toggleRow(rows[index])
		return true
	}
	return false
}

// visibleRows flattens Items into the displayed rows, descending only into
// expanded nodes.
func (t Tree) visibleRows() []treeRow {
	var rows []treeRow
	var walk func(items []TreeItem, depth int, parent string)
	walk = func(items []TreeItem, depth int, parent string) {
		for _, item := range items {
			hasChildren := len(item.Children) > 0
			expanded := hasChildren && t.Expanded[item.ID]
			rows = append(rows, treeRow{
				item:        item,
				depth:       depth,
				parent:      parent,
				hasChildren: hasChildren,
				expanded:    expanded,
			})
			if expanded {
				walk(item.Children, depth+1, item.ID)
			}
		}
	}
	walk(t.Items, 0, "")
	return rows
}

// selectedIndex reports the index of Selected in rows, or the first enabled
// row when nothing is selected.
func (t Tree) selectedIndex(rows []treeRow) int {
	for i, row := range rows {
		if row.item.ID == t.Selected && !row.item.Disabled {
			return i
		}
	}
	for i, row := range rows {
		if !row.item.Disabled {
			return i
		}
	}
	return -1
}

// nextEnabled reports the nearest enabled row delta places from start, or
// start itself when none is enabled.
func nextEnabled(rows []treeRow, start, delta int) int {
	for i := start + delta; i >= 0 && i < len(rows); i += delta {
		if !rows[i].item.Disabled {
			return i
		}
	}
	return start
}

// selectRow requests the row at index and focuses the tree.
func (t Tree) selectRow(rows []treeRow, index int) {
	if index < 0 || index >= len(rows) {
		return
	}
	focusControl(t.Focus, t.ID)
	if rows[index].item.ID == t.Selected || t.OnSelect == nil {
		return
	}
	t.OnSelect(rows[index].item.ID)
}

// toggleRow requests the opposite expansion state for row and focuses the
// tree.
func (t Tree) toggleRow(row treeRow) {
	focusControl(t.Focus, t.ID)
	if t.OnToggle != nil {
		t.OnToggle(row.item.ID, !row.expanded)
	}
}

// tree draws the visible rows as indent, marker, and label.
func (t Tree) tree() ranch.Element {
	style := styleOrDefault(t.Style)
	focused := controlFocused(t.Focus, t.ID)
	rows := t.visibleRows()
	children := make([]ranch.Element, len(rows))
	for i, row := range rows {
		selected := row.item.ID == t.Selected && !row.item.Disabled
		labelColor, bold := style.Foreground, false
		markerColor, marker := style.Muted, " "
		if row.hasChildren {
			if row.expanded {
				marker = "▾"
			} else {
				marker = "▸"
			}
		}
		if selected {
			labelColor, bold, markerColor = style.Bar, true, style.Bar
		}
		if row.item.Disabled {
			labelColor, markerColor, bold = style.Muted, style.Muted, false
		}
		parts := make([]ranch.Element, 0, 3)
		if row.depth > 0 {
			parts = append(parts, ranch.Text{Child: strings.Repeat("  ", row.depth)})
		}
		var markerChild ranch.Element
		if row.hasChildren {
			markerText := ranch.Text{Style: ranch.TextStyle{Color: markerColor, Bold: true}, Child: marker}
			markerRow := row
			markerText.OnClick = func() { t.toggleRow(markerRow) }
			markerChild = markerText
		}
		labelText := ranch.Text{
			Style: ranch.TextStyle{Color: labelColor, Bold: bold, Underline: selected && focused},
			Child: row.item.Label,
		}
		if !row.item.Disabled {
			target := row
			labelText.OnClick = func() {
				focusControl(t.Focus, t.ID)
				if t.OnSelect != nil && target.item.ID != t.Selected {
					t.OnSelect(target.item.ID)
				}
			}
		}
		parts = append(parts, markerCell(markerChild), labelText)
		children[i] = ranch.Box{
			Style:    ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
			Children: parts,
		}
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: children,
	}
}
