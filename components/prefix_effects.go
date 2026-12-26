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
	// cache reuses the offscreen capture frame and painter across the frames
	// of one prefix animation. It is nil for a one-off tinted and the Paint
	// allocates the capture itself.
	cache *tintedCache
}

// tintedCache reuses one offscreen capture frame and painter, so repeated
// frames of a prefix animation allocate nothing.
type tintedCache struct {
	frame   *cellFrame
	painter *element.Painter
}

// capture returns the offscreen frame and painter for size, reusing the cache
// storage when present.
func (t tinted) capture(size ranch.Size, env ranch.Env) (*cellFrame, *element.Painter) {
	rect := ranch.Rect{Width: size.Width, Height: size.Height}
	if t.cache == nil {
		frame := &cellFrame{width: size.Width, height: size.Height, cells: make([]cell, size.Width*size.Height)}
		return frame, element.NewPainterIn(frame, rect, env)
	}
	if t.cache.frame == nil || t.cache.frame.width != size.Width || t.cache.frame.height != size.Height {
		t.cache.frame = &cellFrame{width: size.Width, height: size.Height, cells: make([]cell, size.Width*size.Height)}
	}
	clear(t.cache.frame.cells)
	t.cache.painter = element.ResetPainter(t.cache.painter, t.cache.frame, rect, env)
	return t.cache.frame, t.cache.painter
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
	capture, offscreen := t.capture(size, p.Env())
	rect := ranch.Rect{Width: size.Width, Height: size.Height}
	offscreen.Child(t.child, rect)
	transform := newCellTransform(t, size.Width)
	for y := 0; y < size.Height; y++ {
		for x := 0; x < size.Width; x++ {
			c := capture.cells[y*size.Width+x]
			if c.r == 0 {
				continue
			}
			glyph, fg := transform.apply(c.r, c.st, x)
			st := c.st
			st.Fg = fg
			p.Set(x, y, glyph, st)
		}
	}
}

// transform returns the glyph and foreground color drawn for one captured
// cell at column x of a width-cell prefix.
func (t tinted) transform(r rune, st ranch.Style, x, width int) (rune, ranch.Color) {
	return newCellTransform(t, width).apply(r, st, x)
}

// cellTransform holds the per-Paint values of one effect, resolved once so the
// cell loop does not recompute them per cell.
type cellTransform struct {
	tinted
	widthCells float64
	alpha      float64
	color      ranch.Color
	pos        float64
	denom      float64
	progress   float64
}

// newCellTransform resolves the effect constants for width cells.
func newCellTransform(t tinted, width int) cellTransform {
	c := cellTransform{tinted: t, widthCells: float64(max(width, 1))}
	if c.settled {
		return c
	}
	if t.effect == PrefixPulsating {
		pulse := 0.5 - 0.5*cos2Pi(t.phase)
		c.alpha = 0.25 + 0.75*pulse
	}
	if t.effect == PrefixColorMorph {
		palette := [...]ranch.Color{t.style.Foreground, t.style.Bar, t.style.GlitchB, t.style.GlitchA}
		pos := t.phase * float64(len(palette))
		floor := math.Floor(pos)
		index := int(floor) % len(palette)
		next := (index + 1) % len(palette)
		c.color = blend(palette[index], palette[next], pos-floor)
	}
	if t.effect == PrefixShimmerWave {
		waveWidth := math.Max(float64(width)/3, 1.5)
		c.pos = t.phase*(float64(width)+2*waveWidth) - waveWidth
		c.denom = 2 * waveWidth * waveWidth
	}
	if t.effect == PrefixDashedToSolidMorph {
		c.progress = 1 - math.Abs(2*t.phase-1)
	}
	return c
}

// apply returns the glyph and foreground color for one cell at column x.
func (c cellTransform) apply(r rune, st ranch.Style, x int) (rune, ranch.Color) {
	base := st.Fg
	if base == ranch.ColorDefault {
		base = c.style.Foreground
	}
	if c.settled {
		if c.effect == PrefixDashedToSolidMorph {
			if solid, ok := solidGlyphs[r]; ok {
				return solid, base
			}
		}
		return r, base
	}
	if c.effect == PrefixPulsating {
		return r, blend(c.style.Background, base, c.alpha)
	}
	if c.effect == PrefixColorMorph {
		return r, c.color
	}
	if c.effect == PrefixShimmerWave {
		d := float64(x) - c.pos
		glow := math.Exp(-(d * d) / c.denom)
		return r, blend(base, white, 0.75*glow)
	}
	if c.effect == PrefixDashedToSolidMorph {
		if float64(x+1)/c.widthCells <= c.progress {
			if solid, ok := solidGlyphs[r]; ok {
				return solid, base
			}
			return r, base
		}
		return r, blend(c.style.Background, base, 0.4)
	}
	return r, base
}

// cos2Pi reports the cosine of 2πp.
func cos2Pi(p float64) float64 {
	return math.Cos(2 * math.Pi * p)
}
