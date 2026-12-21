package components

import (
	"strings"

	"github.com/bluespada/ranch"
)

// DiffStyle is the palette a Diff paints with. Zero colors leave the terminal's
// own colors in place.
type DiffStyle struct {
	// Added, Removed, and Context are the text colors of the diff lines.
	Added, Removed, Context ranch.Color
	// HunkHeader is the color of hunk headers and file headers.
	HunkHeader ranch.Color
	// AddedBg, RemovedBg, and ContextBg are the row backgrounds.
	AddedBg, RemovedBg, ContextBg ranch.Color
}

// Diff renders a unified diff: hunk and file headers, added lines in the added
// color and background, removed lines in the removed color and background, and
// context lines in the context color.
type Diff struct {
	// Content is the unified diff text.
	Content string
	// Style is the diff palette. Zero leaves the terminal's own colors in
	// place.
	Style DiffStyle
}

// Measure implements ranch.Element by measuring the diff lines.
func (d Diff) Measure(c ranch.Constraints) ranch.Size {
	return d.tree().Measure(c)
}

// Paint implements ranch.Element by painting the diff lines.
func (d Diff) Paint(p *ranch.Painter) {
	p.Child(d.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// tree builds one span line per diff line.
func (d Diff) tree() ranch.Element {
	lines := strings.Split(strings.TrimRight(d.Content, "\n"), "\n")
	children := make([]ranch.Element, 0, len(lines))
	for _, line := range lines {
		span := ranch.Span{Text: line, Style: d.lineStyle(line)}
		children = append(children, ranch.Spans{Lines: [][]ranch.Span{{span}}})
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: children,
	}
}

// lineStyle returns the text style for one diff line.
func (d Diff) lineStyle(line string) ranch.TextStyle {
	switch {
	case strings.HasPrefix(line, "@@"), strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"),
		strings.HasPrefix(line, "diff "), strings.HasPrefix(line, "index "):
		return ranch.TextStyle{Color: d.Style.HunkHeader, Bold: true}
	case strings.HasPrefix(line, "+"):
		return ranch.TextStyle{Color: d.Style.Added, Background: d.Style.AddedBg}
	case strings.HasPrefix(line, "-"):
		return ranch.TextStyle{Color: d.Style.Removed, Background: d.Style.RemovedBg}
	default:
		return ranch.TextStyle{Color: d.Style.Context, Background: d.Style.ContextBg}
	}
}
