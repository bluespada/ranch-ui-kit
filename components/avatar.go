package components

import (
	"strings"

	"github.com/bluespada/ranch"
)

// Avatar draws a square identity chip: an image when Source is set, otherwise
// the initials of Name centered on a filled square. The square is not rounded.
type Avatar struct {
	// Name is the full name; Initials derives from it when Initials is empty.
	Name string
	// Initials overrides the initials derived from Name.
	Initials string
	// Source draws a picture in the square instead of initials.
	Source ranch.ImageSource
	// Size is the side of the square in rows. A cell is about twice as tall as
	// it is wide, so the square is Size rows and twice that many columns. Zero
	// uses 2.
	Size int
	// Color fills the square. Zero uses Style.Bar.
	Color ranch.Color
	// Style is the palette. Zero uses DefaultTextStyle.
	Style TextStyle
}

// avatarRows reports the square height in rows.
func (a Avatar) avatarRows() int {
	if a.Size <= 0 {
		return 2
	}
	return a.Size
}

// Measure implements ranch.Element by measuring the square.
func (a Avatar) Measure(c ranch.Constraints) ranch.Size {
	return a.tree().Measure(c)
}

// Paint implements ranch.Element by painting the square.
func (a Avatar) Paint(p *ranch.Painter) {
	p.Child(a.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

// initials returns Initials, or up to two initials of Name.
func (a Avatar) initials() string {
	if a.Initials != "" {
		return a.Initials
	}
	fields := strings.Fields(a.Name)
	out := make([]rune, 0, 2)
	for _, field := range fields {
		runes := []rune(field)
		if len(runes) == 0 {
			continue
		}
		out = append(out, runes[0])
		if len(out) == 2 {
			break
		}
	}
	return strings.ToUpper(string(out))
}

// fitInitials trims initials to the square width.
func fitInitials(initials string, width int) string {
	var out []rune
	used := 0
	for _, r := range initials {
		next := ranch.RuneWidth(r)
		if used+next > width {
			break
		}
		out = append(out, r)
		used += next
	}
	return string(out)
}

// tree builds the square: the image, or the initials on one centered row of
// the filled square.
func (a Avatar) tree() ranch.Element {
	style := styleOrDefault(a.Style)
	color := a.Color
	if color == ranch.ColorDefault {
		color = style.Bar
	}
	rows := a.avatarRows()
	width := rows * 2
	box := ranch.BoxStyle{
		Flex:       ranch.StyleFlexCol,
		Width:      width,
		Height:     rows,
		Background: color,
	}
	if a.Source != nil {
		return ranch.Box{
			Style: box,
			Children: []ranch.Element{
				ranch.Image{
					Source: a.Source,
					Width:  width,
					Height: rows,
					Style:  ranch.ImageStyle{Alignment: ranch.AlignmentCenter | ranch.AlignmentMiddle},
				},
			},
		}
	}
	initials := fitInitials(a.initials(), width)
	childRows := make([]ranch.Element, rows)
	for i := range childRows {
		if i == (rows-1)/2 {
			childRows[i] = ranch.Box{
				Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Width: width, Justify: ranch.JustifyCenter},
				Children: []ranch.Element{
					ranch.Text{
						Style: ranch.TextStyle{
							Color:      style.Background,
							Background: color,
							Bold:       true,
						},
						Child: initials,
					},
				},
			}
			continue
		}
		childRows[i] = ranch.Box{Style: ranch.BoxStyle{Height: 1}}
	}
	return ranch.Box{Style: box, Children: childRows}
}
