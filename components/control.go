package components

import "github.com/bluespada/ranch"

// styleOrDefault returns style, or DefaultTextStyle when style is zero.
func styleOrDefault(style TextStyle) TextStyle {
	if style == (TextStyle{}) {
		return DefaultTextStyle()
	}
	return style
}

// controlActive reports whether a controlled widget takes keys: always
// without a focus manager, otherwise only while its ID is active.
func controlActive(focus *ranch.Focus, id string) bool {
	if focus == nil || id == "" {
		return true
	}
	return focus.Active() == id
}

// controlFocused is controlActive for painting: it reads the active ID
// without recording a dependency, so the component holding the focus manager
// reads Focus.Use in its Render to repaint on focus changes.
func controlFocused(focus *ranch.Focus, id string) bool {
	return controlActive(focus, id)
}

// focusControl makes the widget the active focus target when a focus manager
// is attached.
func focusControl(focus *ranch.Focus, id string) {
	if focus != nil && id != "" {
		focus.Set(id)
	}
}

// controlMarkerGap is the fixed cell gap between a checkbox or radio marker
// column and its label.
const controlMarkerGap = 2

// keyPress reports whether key is an unmodified press.
func keyPress(key ranch.Key) bool {
	return key.Kind != ranch.KeyRelease && key.Mods == 0
}

// markerCell returns a fixed one-cell marker column: child when non-nil, and
// an empty cell that still reserves the column otherwise. A lone space in a
// Text measures zero cells, so a blank marker needs a box with a fixed width.
func markerCell(child ranch.Element) ranch.Element {
	cell := ranch.Box{Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Width: 1}}
	if child != nil {
		cell.Children = []ranch.Element{child}
	}
	return cell
}
