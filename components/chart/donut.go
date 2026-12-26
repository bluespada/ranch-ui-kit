package chart

import (
	"fmt"
	"math"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit/components"
)

// Slice is one slice of a Donut.
type Slice struct {
	Label string
	Value float64
	Color ranch.Color
}

// Donut draws a ring chart with an optional legend.
type Donut struct {
	Slices []Slice
	Width  int
	Height int
	Legend bool
	Style  components.TextStyle
}

// Measure implements ranch.Element by measuring the chart.
func (c Donut) Measure(constraints ranch.Constraints) ranch.Size {
	return c.tree().Measure(constraints)
}

var brailleBits = [2][4]uint8{
	{0x01, 0x02, 0x04, 0x40},
	{0x08, 0x10, 0x20, 0x80},
}

// brailleGlyphs maps a braille bit mask to its rune string, so a painted cell
// reuses the table instead of allocating a string per glyph.
var brailleGlyphs [256]string

func init() {
	for i := range brailleGlyphs {
		brailleGlyphs[i] = string(rune(0x2800 + i))
	}
}

// Paint implements ranch.Element by painting the chart.
func (c Donut) Paint(p *ranch.Painter) {
	p.Child(c.tree(), ranch.Rect{Width: p.Size().Width, Height: p.Size().Height})
}

func (c Donut) tree() ranch.Element {
	style := styleOrDefault(c.Style)
	total := 0.0
	for _, slice := range c.Slices {
		if slice.Value > 0 {
			total += slice.Value
		}
	}
	if total <= 0 {
		return emptyChart(style)
	}
	width := c.Width
	if width <= 0 {
		width = 12
	}
	height := c.Height
	if height <= 0 {
		height = max(width/2, 3)
	}
	colors := sliceColors(c.Slices, style)
	angles := make([]float64, len(c.Slices))
	accumulated := 0.0
	for i, slice := range c.Slices {
		accumulated += max(slice.Value, 0) / total * 2 * math.Pi
		angles[i] = accumulated
	}
	pixelWidth := width * 2
	pixelHeight := height * 4
	masks := make([][]uint8, height)
	cellColors := make([][]ranch.Color, height)
	for y := range masks {
		masks[y] = make([]uint8, width)
		cellColors[y] = make([]ranch.Color, width)
	}
	for py := 0; py < pixelHeight; py++ {
		for px := 0; px < pixelWidth; px++ {
			nx := (float64(px) + 0.5 - float64(pixelWidth)/2) / (float64(pixelWidth) / 2)
			ny := (float64(py) + 0.5 - float64(pixelHeight)/2) / (float64(pixelHeight) / 2)
			distance := math.Hypot(nx, ny)
			if distance < 0.55 || distance > 1 {
				continue
			}
			angle := math.Atan2(nx, -ny)
			if angle < 0 {
				angle += 2 * math.Pi
			}
			index := len(c.Slices) - 1
			for i, end := range angles {
				if angle <= end {
					index = i
					break
				}
			}
			cellX := px / 2
			cellY := py / 4
			masks[cellY][cellX] |= brailleBits[px%2][py%4]
			if cellColors[cellY][cellX] == ranch.ColorDefault {
				cellColors[cellY][cellX] = colors[index]
			}
		}
	}
	rows := make([]ranch.Element, 0, height+len(c.Slices))
	for y := 0; y < height; y++ {
		var spans []ranch.Span
		for x := 0; x < width; x++ {
			glyph := " "
			if masks[y][x] != 0 {
				glyph = brailleGlyphs[masks[y][x]]
			}
			spans = appendSpan(spans, glyph, cellColors[y][x])
		}
		rows = append(rows, ranch.Spans{Lines: [][]ranch.Span{spans}})
	}
	if c.Legend {
		for i, slice := range c.Slices {
			if slice.Value <= 0 {
				continue
			}
			percent := int(slice.Value/total*100 + 0.5)
			rows = append(rows, ranch.Box{
				Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 1},
				Children: []ranch.Element{
					ranch.Text{Style: ranch.TextStyle{Color: colors[i]}, Child: "■"},
					ranch.Text{Style: ranch.TextStyle{Color: style.Foreground}, Child: slice.Label},
					ranch.Text{Style: ranch.TextStyle{Color: style.Muted}, Child: fmt.Sprintf("%d%%", percent)},
				},
			})
		}
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: rows,
	}
}

func sliceColors(slices []Slice, style components.TextStyle) []ranch.Color {
	fallback := []ranch.Color{style.Bar, style.GlitchB, style.GlitchA, style.Foreground, style.Muted}
	colors := make([]ranch.Color, len(slices))
	for i, slice := range slices {
		if slice.Color != ranch.ColorDefault {
			colors[i] = slice.Color
			continue
		}
		colors[i] = fallback[i%len(fallback)]
	}
	return colors
}

func appendSpan(spans []ranch.Span, text string, colors ...ranch.Color) []ranch.Span {
	if len(spans) > 0 {
		last := &spans[len(spans)-1]
		if len(colors) > 0 && last.Style.Color == colors[0] {
			last.Text += text
			return spans
		}
	}
	span := ranch.Span{Text: text}
	if len(colors) > 0 {
		span.Style.Color = colors[0]
	}
	return append(spans, span)
}
