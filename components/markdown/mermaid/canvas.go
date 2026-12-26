package mermaid

import (
	"strings"

	"github.com/bluespada/ranch"
)

// Connection bits a cell collects from the segments crossing it.
const (
	uBit uint8 = 1
	dBit uint8 = 2
	lBit uint8 = 4
	rBit uint8 = 8
)

// cls is what a cell holds, which decides the style its run paints with.
type cls int

const (
	clsEmpty cls = iota
	clsBorder
	clsText
	clsEdge
	clsEdgeLabel
	clsCount
)

// Stroke bits a cell collects, so one junction shows the heaviest
// stroke drawn through it.
const (
	styDot   uint8 = 1
	styThick uint8 = 2
	stySolid uint8 = 4
)

// canvas is the character grid one diagram is drawn into. A cell holds
// its character, its class, the crossing bits an edge left, and the
// stroke it was drawn with.
type canvas struct {
	w, h     int
	ch       []rune
	cellCls  []cls
	mask     []uint8
	style    []uint8
	occupied []bool
	curStyle uint8
}

// newCanvas allocates a blank grid of w by h cells.
func newCanvas(w, h int) *canvas {
	n := max(w, 0) * max(h, 0)
	c := &canvas{
		w: w, h: h,
		ch:       make([]rune, n),
		cellCls:  make([]cls, n),
		mask:     make([]uint8, n),
		style:    make([]uint8, n),
		occupied: make([]bool, n),
		curStyle: stySolid,
	}
	for i := range c.ch {
		c.ch[i] = ' '
	}
	return c
}

// idx flattens a cell coordinate.
func (c *canvas) idx(x, y int) int { return y*c.w + x }

// set writes one cell, ignoring a coordinate outside the canvas.
func (c *canvas) set(x, y int, r rune, class cls) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	i := c.idx(x, y)
	c.ch[i] = r
	c.cellCls[i] = class
}

// addBits records a segment crossing a cell. An occupied cell keeps its
// character, which is how a box border survives an edge drawn into it.
func (c *canvas) addBits(x, y int, bits uint8) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	i := c.idx(x, y)
	if c.occupied[i] {
		return
	}
	c.mask[i] |= bits
	c.style[i] |= c.curStyle
	if c.cellCls[i] != clsBorder {
		c.cellCls[i] = clsEdge
	}
}

// blit copies a sub canvas onto this one at an offset, marking the
// copied cells occupied.
func (c *canvas) blit(sub *canvas, ox, oy int) {
	for sy := 0; sy < sub.h; sy++ {
		for sx := 0; sx < sub.w; sx++ {
			x, y := ox+sx, oy+sy
			if x < 0 || y < 0 || x >= c.w || y >= c.h {
				continue
			}
			si, di := sub.idx(sx, sy), c.idx(x, y)
			c.ch[di] = sub.ch[si]
			c.cellCls[di] = sub.cellCls[si]
			c.style[di] = sub.style[si]
			c.occupied[di] = true
		}
	}
}

// junction records a crossing bit without touching the character, so an
// edge that starts at a box border keeps the border glyph.
func (c *canvas) junction(x, y int, bits uint8) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	i := c.idx(x, y)
	c.mask[i] |= bits
	if c.cellCls[i] != clsBorder {
		c.cellCls[i] = clsEdge
	}
}

// segV draws a vertical segment between two rows.
func (c *canvas) segV(x, y0, y1 int) {
	a, b := min(y0, y1), max(y0, y1)
	for y := a; y <= b; y++ {
		var bits uint8
		if y > a {
			bits |= uBit
		}
		if y < b {
			bits |= dBit
		}
		c.addBits(x, y, bits)
	}
}

// segH draws a horizontal segment between two columns.
func (c *canvas) segH(y, x0, x1 int) {
	a, b := min(x0, x1), max(x0, x1)
	for x := a; x <= b; x++ {
		var bits uint8
		if x > a {
			bits |= lBit
		}
		if x < b {
			bits |= rBit
		}
		c.addBits(x, y, bits)
	}
}

// finalizeMask turns the crossing bits of every blank cell into the
// box-drawing glyph they spell, in the stroke that drew them.
func (c *canvas) finalizeMask() {
	for i := range c.ch {
		mask := c.mask[i]
		if mask == 0 || c.ch[i] != ' ' {
			continue
		}
		glyph := maskChar(mask)
		switch c.style[i] {
		case styDot:
			glyph = dottedChar(glyph)
		case styThick:
			glyph = thickChar(glyph)
		}
		c.ch[i] = glyph
	}
}

// flipVertical mirrors the canvas top to bottom, for a bottom-up
// reading direction. Rows move whole, so labels stay readable.
func (c *canvas) flipVertical() {
	for y := 0; y < c.h/2; y++ {
		y2 := c.h - 1 - y
		for x := 0; x < c.w; x++ {
			i, j := c.idx(x, y), c.idx(x, y2)
			c.ch[i], c.ch[j] = c.ch[j], c.ch[i]
			c.cellCls[i], c.cellCls[j] = c.cellCls[j], c.cellCls[i]
		}
	}
	for i := range c.ch {
		c.ch[i] = flipGlyphV(c.ch[i])
	}
}

// flipHorizontal mirrors the canvas left to right, for a right-to-left
// reading direction. Mirroring reverses every row, so each text and
// label run is reversed back into reading order afterwards.
func (c *canvas) flipHorizontal() {
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w/2; x++ {
			x2 := c.w - 1 - x
			i, j := c.idx(x, y), c.idx(x2, y)
			c.ch[i], c.ch[j] = c.ch[j], c.ch[i]
			c.cellCls[i], c.cellCls[j] = c.cellCls[j], c.cellCls[i]
		}
	}
	for i := range c.ch {
		c.ch[i] = flipGlyphH(c.ch[i])
	}
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w; {
			class := c.cellCls[c.idx(x, y)]
			if class != clsText && class != clsEdgeLabel {
				x++
				continue
			}
			start := c.idx(x, y)
			for x < c.w && c.cellCls[c.idx(x, y)] == class {
				x++
			}
			reverseRunes(c.ch[start:c.idx(x, y)])
		}
	}
}

// reverseRunes reverses a run of cells in place.
func reverseRunes(rs []rune) {
	for i, j := 0, len(rs)-1; i < j; i, j = i+1, j-1 {
		rs[i], rs[j] = rs[j], rs[i]
	}
}

// toLines renders the canvas into styled runs per line plus the same lines
// without styling. Trailing blanks drop, and a continuation cell is never
// emitted, so a wide glyph counts once.
func (c *canvas) toLines(styles Styles) ([][]Run, []string) {
	set := newStyleSet(styles)
	lines := make([][]Run, 0, c.h)
	plain := make([]string, 0, c.h)
	for y := 0; y < c.h; y++ {
		last := 0
		for x := c.w - 1; x >= 0; x-- {
			r := c.ch[c.idx(x, y)]
			if r != ' ' && r != cont {
				last = x + 1
				break
			}
		}
		var runs []Run
		var run, text strings.Builder
		runCls := clsEmpty
		for x := 0; x < last; x++ {
			i := c.idx(x, y)
			r := c.ch[i]
			if r == cont {
				continue
			}
			text.WriteRune(r)
			if c.cellCls[i] != runCls && run.Len() > 0 {
				runs = append(runs, Run{Text: run.String(), Style: set.style(runCls)})
				run.Reset()
			}
			runCls = c.cellCls[i]
			run.WriteRune(r)
		}
		if run.Len() > 0 {
			runs = append(runs, Run{Text: run.String(), Style: set.style(runCls)})
		}
		lines = append(lines, runs)
		plain = append(plain, strings.TrimRight(text.String(), " "))
	}
	return lines, plain
}

// styleSet resolves one ansi style per cell class.
type styleSet [clsCount]ranch.Style

// newStyleSet resolves the theme styles into per class runs.
func newStyleSet(s Styles) styleSet {
	return styleSet{
		clsEmpty:     ranch.Style{},
		clsBorder:    s.Border,
		clsText:      s.NodeText,
		clsEdge:      s.Edge,
		clsEdgeLabel: s.EdgeLabel,
	}
}

// style names the run style for one class.
func (s styleSet) style(class cls) ranch.Style {
	if class < 0 || class >= clsCount {
		return ranch.Style{}
	}
	return s[class]
}

// drawSeqText writes text at a position with a class, clearing any
// pending segment mask so the glyph is not overwritten by a junction.
// Wide glyphs mark their trailing cell as a continuation.
func drawSeqText(c *canvas, text string, x, y int, class cls) {
	cur := x
	for _, r := range text {
		cw := max(charWidth(r), 1)
		for k := 0; k < cw; k++ {
			if cur+k < c.w && y < c.h {
				c.mask[c.idx(cur+k, y)] = 0
			}
			cell := r
			if k > 0 {
				cell = cont
			}
			c.set(cur+k, y, cell, class)
		}
		cur += cw
	}
}

// maskChar picks the box-drawing glyph a set of crossing bits spells.
func maskChar(mask uint8) rune {
	switch mask {
	case 0:
		return ' '
	case uBit, dBit, uBit | dBit:
		return '│'
	case lBit, rBit, lBit | rBit:
		return '─'
	case dBit | rBit:
		return '┌'
	case dBit | lBit:
		return '┐'
	case uBit | rBit:
		return '└'
	case uBit | lBit:
		return '┘'
	case uBit | dBit | rBit:
		return '├'
	case uBit | dBit | lBit:
		return '┤'
	case dBit | lBit | rBit:
		return '┬'
	case uBit | lBit | rBit:
		return '┴'
	default:
		return '┼'
	}
}

// dottedChar thins a glyph to its dotted form.
func dottedChar(r rune) rune {
	switch r {
	case '─':
		return '╌'
	case '│':
		return '╎'
	}
	return r
}

// thickChar thickens a glyph to its heavy form.
func thickChar(r rune) rune {
	switch r {
	case '─':
		return '━'
	case '│':
		return '┃'
	case '┌':
		return '┏'
	case '┐':
		return '┓'
	case '└':
		return '┗'
	case '┘':
		return '┛'
	case '├':
		return '┣'
	case '┤':
		return '┫'
	case '┬':
		return '┳'
	case '┴':
		return '┻'
	case '┼':
		return '╋'
	}
	return r
}

// flipGlyphV mirrors a glyph top to bottom.
func flipGlyphV(r rune) rune {
	switch r {
	case '┌':
		return '└'
	case '└':
		return '┌'
	case '┐':
		return '┘'
	case '┘':
		return '┐'
	case '┏':
		return '┗'
	case '┗':
		return '┏'
	case '┓':
		return '┛'
	case '┛':
		return '┓'
	case '╭':
		return '╰'
	case '╰':
		return '╭'
	case '╮':
		return '╯'
	case '╯':
		return '╮'
	case '┬':
		return '┴'
	case '┴':
		return '┬'
	case '┳':
		return '┻'
	case '┻':
		return '┳'
	case '▼':
		return '▲'
	case '▲':
		return '▼'
	case '▽':
		return '△'
	case '△':
		return '▽'
	}
	return r
}

// flipGlyphH mirrors a glyph left to right.
func flipGlyphH(r rune) rune {
	switch r {
	case '┌':
		return '┐'
	case '┐':
		return '┌'
	case '└':
		return '┘'
	case '┘':
		return '└'
	case '┏':
		return '┓'
	case '┓':
		return '┏'
	case '┗':
		return '┛'
	case '┛':
		return '┗'
	case '╭':
		return '╮'
	case '╮':
		return '╭'
	case '╰':
		return '╯'
	case '╯':
		return '╰'
	case '├':
		return '┤'
	case '┤':
		return '├'
	case '┣':
		return '┫'
	case '┫':
		return '┣'
	case '▶':
		return '◄'
	case '◄':
		return '▶'
	case '▷':
		return '◁'
	case '◁':
		return '▷'
	}
	return r
}
