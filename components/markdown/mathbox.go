package markdown

import "strings"

// mathBox is the two-dimensional layout of one converted span: rows
// of text with an anchor row where horizontal flow attaches. A
// multi-row environment (matrix, cases) attaches as a box anchored
// at its upper-middle row, so a prefix stays on that row and the
// rest of the row flows past the box. Ported from grok MathBox.
type mathBox struct {
	lines  [][]byte
	anchor int
	floor  int
	flat   bool
}

func newMathBox(flat bool) *mathBox {
	return &mathBox{lines: [][]byte{{}}, flat: flat}
}

func (b *mathBox) cur() string {
	if b.anchor < 0 || b.anchor >= len(b.lines) {
		return ""
	}
	return string(b.lines[b.anchor])
}

func (b *mathBox) atLineStart() bool { return b.cur() == "" }

func (b *mathBox) endsWithSpace() bool {
	s := b.cur()
	return len(s) > 0 && s[len(s)-1] == ' '
}

func (b *mathBox) pushByte(c byte) {
	if b.anchor >= 0 && b.anchor < len(b.lines) {
		b.lines[b.anchor] = append(b.lines[b.anchor], c)
	}
}

func (b *mathBox) pushStr(s string) {
	if strings.Contains(s, "\n") {
		b.hcatRows(strings.Split(s, "\n"))
		return
	}
	if b.anchor >= 0 && b.anchor < len(b.lines) {
		b.lines[b.anchor] = append(b.lines[b.anchor], s...)
	}
}

// vbreak ends the current visual line. Flat boxes join rows with
// "; " because inline math cannot break a paragraph.
func (b *mathBox) vbreak() {
	if b.flat {
		if !b.atLineStart() {
			line := b.lines[b.anchor]
			for len(line) > 0 && line[len(line)-1] == ' ' {
				line = line[:len(line)-1]
			}
			b.lines[b.anchor] = append(line, "; "...)
		}
		return
	}
	b.lines = append(b.lines, []byte{})
	b.anchor = len(b.lines) - 1
	b.floor = b.anchor
}

// hcatRows attaches rows as a box at the current flow position,
// anchored at the box upper-middle row (grok MathBox::hcat_rows).
func (b *mathBox) hcatRows(rows []string) {
	if len(rows) == 0 {
		return
	}
	if b.flat || len(rows) == 1 {
		for i, row := range rows {
			if i > 0 {
				b.vbreak()
			}
			if b.anchor >= 0 && b.anchor < len(b.lines) {
				b.lines[b.anchor] = append(b.lines[b.anchor], row...)
			}
		}
		return
	}
	boxAnchor := (len(rows) - 1) / 2
	attachCol := displayWidth(b.cur())
	boxWidth := 0
	for _, r := range rows {
		if w := displayWidth(r); w > boxWidth {
			boxWidth = w
		}
	}
	haveAbove := b.anchor - b.floor
	if boxAnchor > haveAbove {
		add := boxAnchor - haveAbove
		for i := 0; i < add; i++ {
			b.lines = append([][]byte{{}}, b.lines...)
		}
		b.anchor += add
		b.floor += add
	}
	below := len(rows) - boxAnchor - 1
	haveBelow := len(b.lines) - b.anchor - 1
	for i := haveBelow; i < below; i++ {
		b.lines = append(b.lines, []byte{})
	}
	for i, row := range rows {
		target := b.anchor - boxAnchor + i
		if target < 0 || target >= len(b.lines) {
			continue
		}
		line := b.lines[target]
		if w := displayWidth(string(line)); w < attachCol {
			line = append(line, []byte(strings.Repeat(" ", attachCol-w))...)
		}
		b.lines[target] = append(line, row...)
	}
	frontier := attachCol + boxWidth
	if b.anchor >= 0 && b.anchor < len(b.lines) {
		line := b.lines[b.anchor]
		if w := displayWidth(string(line)); w < frontier {
			b.lines[b.anchor] = append(line, []byte(strings.Repeat(" ", frontier-w))...)
		}
	}
}

func (b *mathBox) strings() []string {
	out := make([]string, len(b.lines))
	for i, l := range b.lines {
		out[i] = string(l)
	}
	return out
}
