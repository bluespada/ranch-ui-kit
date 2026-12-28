package main

import (
	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit"
)

// swatchEntry is one palette color shown in the swatch row.
type swatchEntry struct {
	name  string
	color ranch.Color
}

// swatches lists every color of the active palette as a colored block, its
// name, and its hex value, wrapping onto as many lines as the width needs.
func swatches(colors uikit.Colors) ranch.Element {
	entries := []swatchEntry{
		{"bg", colors.Background},
		{"surface", colors.Surface},
		{"surface alt", colors.SurfaceAlt},
		{"fg", colors.Foreground},
		{"muted", colors.Muted},
		{"dim", colors.Dim},
		{"accent", colors.Accent},
		{"secondary", colors.Secondary},
		{"danger", colors.Danger},
		{"warning", colors.Warning},
		{"success", colors.Success},
		{"info", colors.Info},
		{"border", colors.Border},
		{"border active", colors.BorderActive},
		{"border subtle", colors.BorderSubtle},
		{"glitch a", colors.GlitchA},
		{"glitch b", colors.GlitchB},
		{"diff added", colors.Diff.Added},
		{"diff removed", colors.Diff.Removed},
		{"diff hunk", colors.Diff.HunkHeader},
	}
	items := make([]ranch.Element, len(entries))
	for i, entry := range entries {
		items[i] = ranch.Box{
			Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
			Children: []ranch.Element{
				ranch.Text{Style: ranch.TextStyle{Color: entry.color}, Child: "██"},
				ranch.Text{Style: ranch.TextStyle{Color: colors.Muted}, Child: entry.name},
				ranch.Text{Style: ranch.TextStyle{Color: colors.Dim}, Child: hexString(entry.color)},
			},
		}
	}
	return ranch.Wrap{Children: items, Gap: 2, LineGap: 1}
}
