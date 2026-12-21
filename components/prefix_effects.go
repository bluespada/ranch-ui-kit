package components

import (
	"math"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch/pkg/element"
)

// white is the shimmer highlight color.
var white = ranch.RGB(0xFF, 0xFF, 0xFF)

// solidGlyphs maps dashed and single-line box drawing runes to their solid or
// heavy variant for PrefixDashedToSolidMorph.
var solidGlyphs = map[rune]rune{
	'┄': '─', '┅': '━', '┆': '│', '┇': '┃',
	'┈': '─', '┉': '━', '┊': '│', '┋': '┃',
	'╌': '─', '╍': '━', '╎': '│', '╏': '┃',
	'┌': '┏', '┐': '┓', '└': '┗', '┘': '┛',
	'├': '┣', '┤': '┫', '┬': '┳', '┴': '┻', '┼': '╋',
}

// cell is one captured cell of a child painted offscreen.
type cell struct {
	r  rune
	st ranch.Style
}

// cellFrame is an offscreen frame that records the cells painted into it, so a
// prefix element can be repainted with an effect applied.
type cellFrame struct {
	width, height int
	cells         []cell
}

// Set implements ranch.Frame.
func (f *cellFrame) Set(x, y int, r rune, st ranch.Style) {
	if x < 0 || y < 0 || x >= f.width || y >= f.height {
		return
	}
	f.cells[y*f.width+x] = cell{r: r, st: st}
}

// Size implements ranch.Frame.
func (f *cellFrame) Size() ranch.Size {
	return ranch.Size{Width: f.width, Height: f.height}
}

// tinted paints a child through an offscreen frame and redraws its cells with
// the prefix effect applied at phase.
type tinted struct {
	child  ranch.Element
	effect PrefixStyle
	phase  float64
	style  TextStyle
	// settled draws the finished look with no animation: full foreground and
	// solid glyphs.
	settled bool
}

// Measure implements ranch.Element by measuring the child.
func (t tinted) Measure(c ranch.Constraints) ranch.Size {
	return t.child.Measure(c)
}

// Paint implements ranch.Element: paint the child into an offscreen frame, then
// emit each written cell with the effect's glyph and foreground color.
func (t tinted) Paint(p *ranch.Painter) {
	size := p.Size()
	if size.Width <= 0 || size.Height <= 0 {
		return
	}
	capture := &cellFrame{
		width:  size.Width,
		height: size.Height,
		cells:  make([]cell, size.Width*size.Height),
	}
	rect := ranch.Rect{Width: size.Width, Height: size.Height}
	offscreen := element.NewPainterIn(capture, rect, p.Env())
	offscreen.Child(t.child, rect)
	for y := 0; y < size.Height; y++ {
		for x := 0; x < size.Width; x++ {
			c := capture.cells[y*size.Width+x]
			if c.r == 0 {
				continue
			}
			glyph, fg := t.transform(c.r, c.st, x, size.Width)
			st := c.st
			st.Fg = fg
			p.Set(x, y, glyph, st)
		}
	}
}

// transform returns the glyph and foreground color drawn for one captured
// cell at column x of a width-cell prefix.
func (t tinted) transform(r rune, st ranch.Style, x, width int) (rune, ranch.Color) {
	base := st.Fg
	if base == ranch.ColorDefault {
		base = t.style.Foreground
	}
	if t.settled {
		if t.effect == PrefixDashedToSolidMorph {
			if solid, ok := solidGlyphs[r]; ok {
				return solid, base
			}
		}
		return r, base
	}
	switch t.effect {
	case PrefixPulsating:
		pulse := 0.5 - 0.5*cos2Pi(t.phase)
		return r, blend(t.style.Background, base, 0.25+0.75*pulse)
	case PrefixColorMorph:
		palette := [...]ranch.Color{t.style.Foreground, t.style.Bar, t.style.GlitchB, t.style.GlitchA}
		pos := t.phase * float64(len(palette))
		index := int(math.Floor(pos)) % len(palette)
		next := (index + 1) % len(palette)
		return r, blend(palette[index], palette[next], pos-math.Floor(pos))
	case PrefixShimmerWave:
		waveWidth := math.Max(float64(width)/3, 1.5)
		pos := t.phase*(float64(width)+2*waveWidth) - waveWidth
		d := float64(x) - pos
		glow := math.Exp(-(d * d) / (2 * waveWidth * waveWidth))
		return r, blend(base, white, 0.75*glow)
	case PrefixDashedToSolidMorph:
		progress := 1 - math.Abs(2*t.phase-1)
		if float64(x+1)/float64(max(width, 1)) <= progress {
			if solid, ok := solidGlyphs[r]; ok {
				return solid, base
			}
			return r, base
		}
		return r, blend(t.style.Background, base, 0.4)
	default:
		return r, base
	}
}

// cos2Pi reports the cosine of 2πp.
func cos2Pi(p float64) float64 {
	return math.Cos(2 * math.Pi * p)
}
