// This file is the math converter: the inline parser that recognizes a math run, and the
// converter that renders its TeX as Unicode.
package markdown

import (
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	gtext "github.com/yuin/goldmark/text"
)

// mathNode is one inline or display math span. Goldmark has no dollar
// math extension, so the renderer owns the parse and the conversion.
type mathNode struct {
	ast.BaseInline
	tex     gtext.Segment
	display bool
}

// kindMath is this package's node kind for a math span.
var kindMath = ast.NewNodeKind("Math")

// Kind implements ast.Node.
func (n *mathNode) Kind() ast.NodeKind {
	return kindMath
}

// Dump implements ast.Node for debugging.
func (n *mathNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

type mathParser struct{}

// Trigger names the dollar byte that invokes this parser.
func (p *mathParser) Trigger() []byte {
	return []byte{'$'}
}

// Parse scans one math span latex-backends would open here. The span
// opens at a dollar that is not followed by whitespace and closes at
// a dollar that is not preceded by whitespace, which is the
// flanking rule goldmark's own math extension would apply and the
// reason the normalizer trims the delimiters' padding.
func (p *mathParser) Parse(parent ast.Node, block gtext.Reader, pc parser.Context) ast.Node {
	line, segment := block.PeekLine()
	dollars := 0
	for dollars < len(line) && line[dollars] == '$' {
		dollars++
	}
	if dollars == 0 || dollars > 2 {
		return nil
	}
	rest := line[dollars:]
	if len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t' || rest[0] == '\n') {
		return nil
	}
	start := segment.Start + dollars
	for i := 0; i < len(rest); i++ {
		if rest[i] != '$' {
			continue
		}
		if i == 0 || rest[i-1] == ' ' || rest[i-1] == '\t' || rest[i-1] == '\n' {
			continue
		}
		stop := start + i
		block.Advance(dollars + i + dollars)
		return &mathNode{
			tex:     gtext.NewSegment(start, stop),
			display: dollars == 2,
		}
	}
	// No closer in this line, so pending math stays raw source text.
	return nil
}

// CloseBlock satisfies the InlineParser contract: no cleanup.
func (p *mathParser) CloseBlock(parent ast.Node, pc parser.Context) {}

// newMathParser returns the inline parser for dollar math.
func newMathParser() parser.InlineParser {
	return &mathParser{}
}

// maxMathSourceLen caps the TeX one conversion will touch. A span
// larger than this renders as its raw source, which keeps the hot
// path trivial for a long expression rather than paying to convert
// something the reader will scroll past.
const maxMathSourceLen = 4096

// maxMathDepth caps how deep groups nest. A span past this point
// renders the remainder flat instead of recursing, so no input can
// drive the stack further.
const maxMathDepth = 32

// mathMode distinguishes math typography from text fragments:
// the minus and prime substitutions apply in math, never in text
// (grok Mode).
type mathMode int

const (
	mathMath mathMode = iota
	mathText
)

// mathConverter reads one TeX span into a mathBox. It is not a TeX
// engine: unrecognised commands degrade to their bare name, and
// nothing panics. Depth is capped like grok MAX_DEPTH.
type mathConverter struct {
	src   string
	pos   int
	depth int
	mode  mathMode
	flat  bool
}

func (c *mathConverter) sequenceInto(box *mathBox) { c.sequence(box) }

func (c *mathConverter) sequence(box *mathBox) {
	lastSpace := false
	for c.pos < len(c.src) {
		ch := c.src[c.pos]
		switch {
		case ch == '}':
			return
		case ch == '{':
			c.pos++
			if c.depth >= maxMathDepth {
				box.pushStr(c.skipGroup())
				continue
			}
			c.depth++
			c.sequence(box)
			c.depth--
			if c.pos < len(c.src) && c.src[c.pos] == '}' {
				c.pos++
			}
		case ch == '^' || ch == '_':
			c.pos++
			box.pushStr(c.script(ch))
			lastSpace = false
		case ch == '\\':
			c.pos++
			if c.pos < len(c.src) && c.src[c.pos] == '\\' {
				c.pos++
				if c.flat {
					if !box.atLineStart() {
						for box.endsWithSpace() && !box.atLineStart() {
							line := box.lines[box.anchor]
							box.lines[box.anchor] = line[:len(line)-1]
						}
						box.pushStr("; ")
					}
				} else {
					box.vbreak()
					lastSpace = false
					continue
				}
				lastSpace = false
				continue
			}
			before := box.cur()
			c.command(box)
			if box.cur() != before {
				lastSpace = strings.HasSuffix(box.cur(), " ") && !strings.HasSuffix(box.cur(), "  ")
			}
		case ch == '&':
			// Inside an environment the cell split already consumed
			// alignment markers; a bare & here is a field separator.
			c.pos++
			if !lastSpace {
				box.pushStr(" ")
			}
			lastSpace = true
		case ch == '\n':
			c.pos++
			if !c.flat {
				box.vbreak()
				lastSpace = false
			} else {
				for c.pos < len(c.src) && isMathSpace(c.src[c.pos]) {
					c.pos++
				}
				if !lastSpace && !box.atLineStart() {
					box.pushStr(" ")
				}
				lastSpace = true
			}
		case isMathSpace(ch):
			for c.pos < len(c.src) && isMathSpace(c.src[c.pos]) && c.src[c.pos] != '\n' {
				c.pos++
			}
			if c.pos < len(c.src) && c.src[c.pos] == '\n' && !c.flat {
				continue
			}
			if !lastSpace && !box.atLineStart() {
				box.pushStr(" ")
			}
			lastSpace = true
		case ch == '-' && c.mode == mathMath:
			c.pos++
			box.pushStr("\u2212")
			lastSpace = false
		case ch == '\'' && c.mode == mathMath:
			c.pos++
			box.pushStr("\u2032")
			lastSpace = false
		default:
			r, size := utf8.DecodeRuneInString(c.src[c.pos:])
			if size <= 0 {
				size = 1
			}
			c.pos += size
			box.pushStr(string(r))
			lastSpace = false
		}
	}
}

func (c *mathConverter) skipGroup() string {
	depth := 1
	start := c.pos
	for c.pos < len(c.src) && depth > 0 {
		switch c.src[c.pos] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				s := c.src[start:c.pos]
				c.pos++
				return s
			}
		}
		c.pos++
	}
	return c.src[start:c.pos]
}

// rawGroup returns the raw body of a following braced group
// without rendering, advancing past it. ok false when no group.
func (c *mathConverter) rawGroup() (string, bool) {
	for c.pos < len(c.src) && isMathSpace(c.src[c.pos]) {
		c.pos++
	}
	if c.pos >= len(c.src) || c.src[c.pos] != '{' {
		return "", false
	}
	c.pos++
	depth := 1
	start := c.pos
	for c.pos < len(c.src) {
		if c.src[c.pos] == '{' {
			depth++
		} else if c.src[c.pos] == '}' {
			depth--
			if depth == 0 {
				s := c.src[start:c.pos]
				c.pos++
				return s, true
			}
		}
		c.pos++
	}
	return c.src[start:c.pos], true
}

// command renders one backslash command into box. Unknown names
// degrade to the bare name.
func (c *mathConverter) command(box *mathBox) {
	name := c.readName()
	if name == "" {
		if c.pos >= len(c.src) {
			return
		}
		ch := c.src[c.pos]
		c.pos++
		if _, ok := latexSpacingPunct[ch]; ok {
			box.pushStr(" ")
			return
		}
		if latexSpacingPunctNegative[ch] {
			return
		}
		if isMathSpace(ch) {
			box.pushStr(" ")
			return
		}
		box.pushStr(string(ch))
		return
	}
	switch name {
	case "begin":
		c.renderEnvironment(box, c.flat)
		return
	case "end":
		c.readEnvNameRaw()
		return
	case "frac", "tfrac", "dfrac", "cfrac":
		num := c.readGroupRendered(box)
		den := c.readGroupRendered(box)
		box.pushStr(mathFraction(num, den))
		return
	case "binom", "tbinom", "dbinom":
		n := c.readGroupRendered(box)
		k := c.readGroupRendered(box)
		if n != "" || k != "" {
			box.pushStr("C(" + n + ", " + k + ")")
		}
		return
	case "sqrt":
		c.sqrt(box)
		return
	case "boxed":
		box.pushStr(c.readGroupRenderedMode(box, c.mode))
		return
	case "fbox", "framebox":
		boxStr := c.readGroupRenderedMode(box, mathText)
		box.pushStr(boxStr)
		return
	case "text", "textrm", "textit", "textbf", "textsf", "texttt", "textnormal", "mbox", "hbox":
		box.pushStr(c.readGroupRenderedMode(box, mathText))
		return
	case "mathrm", "operatorname", "mathit", "mathsf", "mathtt", "mathnormal":
		box.pushStr(c.readGroupRenderedMode(box, mathText))
		return
	case "mathbb":
		box.pushStr(c.applyFontMapped("bb"))
		return
	case "mathcal", "mathscr":
		box.pushStr(c.applyFontMapped("cal"))
		return
	case "mathfrak":
		box.pushStr(c.applyFontMapped("frak"))
		return
	case "mathbf", "boldsymbol", "bm", "bold":
		box.pushStr(c.applyFontMapped("bold"))
		return
	case "limits", "nolimits", "displaystyle", "textstyle", "scriptstyle", "scriptscriptstyle", "mathstrut", "strut", "allowbreak", "nonumber", "notag", "mathopen", "mathclose", "mathbin", "mathrel", "mathord", "mathpunct", "mathinner", "mathop", "ensuremath":
		return
	case "label", "tag":
		c.rawGroup()
		return
	case "not":
		c.negate(box)
		return
	case "overset", "stackrel":
		over := c.readGroupRendered(box)
		base := c.readGroupRendered(box)
		box.pushStr(base)
		box.pushStr(superscriptString(over))
		return
	case "underset":
		under := c.readGroupRendered(box)
		base := c.readGroupRendered(box)
		box.pushStr(base)
		box.pushStr(subscriptString(under))
		return
	case "pmod":
		arg, ok := c.rawGroup()
		if ok {
			if !box.atLineStart() && !box.endsWithSpace() {
				box.pushStr(" ")
			}
			box.pushStr("(mod " + renderAtom(arg, c.depth, c.mode, c.flat) + ")")
		}
		return
	case "bmod":
		if !box.atLineStart() && !box.endsWithSpace() {
			box.pushStr(" ")
		}
		box.pushStr("mod ")
		return
	case "left", "right", "big", "Big", "bigg", "Bigg", "bigl", "Bigl", "biggl", "Biggl", "bigr", "Bigr", "biggr", "Biggr", "bigm", "Bigm", "biggm", "Biggm", "middle":
		box.pushStr(c.delimiter())
		return
	}
	if font, ok := latexFonts[name]; ok {
		box.pushStr(c.applyFont(font))
		return
	}
	if mark, ok := latexAccents[name]; ok {
		box.pushStr(c.accent(mark))
		return
	}
	if width, ok := latexSpaceCommands[name]; ok {
		if width == 2 {
			box.pushStr("  ")
		} else if width == 4 {
			box.pushStr("    ")
		} else if width > 0 {
			box.pushStr(" ")
		}
		return
	}
	if sym, ok := latexSymbols[name]; ok {
		box.pushStr(sym)
		return
	}
	box.pushStr(name)
}

func (c *mathConverter) readEnvNameRaw() {
	_, next, _ := envNameAt(c.src, c.pos)
	c.pos = next
}

func (c *mathConverter) readGroupRendered(box *mathBox) string {
	return c.readGroupRenderedMode(box, c.mode)
}

// readGroupRenderedMode renders a following braced group (or one
// atom) under mode, returning the rendered string. Multi-line
// results join with "; " in flat mode, newline otherwise.
func (c *mathConverter) readGroupRenderedMode(box *mathBox, mode mathMode) string {
	raw, ok := c.rawGroup()
	if !ok {
		if c.pos < len(c.src) && c.src[c.pos] == '\\' {
			c.pos++
			sub := &mathBox{lines: [][]byte{{}}, flat: c.flat}
			c.command(sub)
			c.mode = mode
			rows := sub.strings()
			if c.flat {
				return strings.Join(rows, "; ")
			}
			return strings.Join(rows, "\n")
		}
		if c.pos < len(c.src) {
			r, size := utf8.DecodeRuneInString(c.src[c.pos:])
			c.pos += size
			return string(r)
		}
		return ""
	}
	_ = box
	return renderAtom(raw, c.depth, mode, c.flat)
}

func (c *mathConverter) readName() string {
	start := c.pos
	for c.pos < len(c.src) && isCommandName(c.src[c.pos]) {
		c.pos++
	}
	return c.src[start:c.pos]
}

// readAtomSource reads one atom source (braced group body or one
// token), for negation and similar one-atom commands.
func (c *mathConverter) readAtomSource() (string, bool) { return c.rawGroup() }

func (c *mathConverter) negate(box *mathBox) {
	raw, ok := c.rawGroup()
	var rendered string
	if ok {
		rendered = renderAtom(raw, c.depth, c.mode, c.flat)
	} else {
		// One atom: a command or a single rune.
		if c.pos < len(c.src) && c.src[c.pos] == '\\' {
			c.pos++
			tmp := &mathBox{lines: [][]byte{{}}, flat: c.flat}
			c.command(tmp)
			rendered = strings.Join(tmp.strings(), "\n")
		} else if c.pos < len(c.src) {
			r, size := utf8.DecodeRuneInString(c.src[c.pos:])
			c.pos += size
			rendered = string(r)
		}
	}
	switch rendered {
	case "∈":
		box.pushStr("∉")
	case "=":
		box.pushStr("≠")
	case "<":
		box.pushStr("≮")
	case ">":
		box.pushStr("≯")
	case "≡":
		box.pushStr("≢")
	case "⊂":
		box.pushStr("⊄")
	case "⊆":
		box.pushStr("⊈")
	case "∃":
		box.pushStr("∄")
	default:
		box.pushStr(rendered)
		if rendered != "" {
			box.pushStr("\u0338")
		}
	}
}

func (c *mathConverter) sqrt(box *mathBox) {
	for c.pos < len(c.src) && isMathSpace(c.src[c.pos]) {
		c.pos++
	}
	index := ""
	hasIndex := false
	if c.pos < len(c.src) && c.src[c.pos] == '[' {
		c.pos++
		start := c.pos
		for c.pos < len(c.src) && c.src[c.pos] != ']' {
			c.pos++
		}
		index = renderAtom(c.src[start:c.pos], c.depth, c.mode, c.flat)
		hasIndex = true
		if c.pos < len(c.src) {
			c.pos++
		}
	}
	radicand, ok := c.rawGroup()
	if !ok {
		radicand = ""
		if c.pos < len(c.src) {
			r, size := utf8.DecodeRuneInString(c.src[c.pos:])
			if c.src[c.pos] == '\\' {
				c.pos++
				tmp := &mathBox{lines: [][]byte{{}}, flat: c.flat}
				c.command(tmp)
				radicand = strings.Join(tmp.strings(), "\n")
			} else {
				c.pos += size
				radicand = string(r)
			}
		}
	}
	if ok {
		radicand = renderAtom(radicand, c.depth, c.mode, c.flat)
	}
	box.pushStr(mathRoot(index, hasIndex, radicand))
}

func superscriptString(s string) string {
	var b strings.Builder
	for _, r := range s {
		if m, ok := latexSuperscript[r]; ok {
			b.WriteRune(m)
		} else {
			return ""
		}
	}
	return b.String()
}

func subscriptString(s string) string {
	var b strings.Builder
	for _, r := range s {
		if m, ok := latexSubscript[r]; ok {
			b.WriteRune(m)
		} else {
			return ""
		}
	}
	return b.String()
}

func isSpaceOnly(s string) bool {
	for _, r := range s {
		if r != ' ' {
			return false
		}
	}
	return len(s) > 0
}

func isCommandName(b byte) bool { return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }

func isMathSpace(b byte) bool     { return b == ' ' || b == '\t' || b == '\n' || b == '\r' }
func isMathSpaceRune(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' }

// convertMathRows is the entry point inline.go uses.
func convertMathRows(tex string, display bool) []string {
	if len(tex) > maxMathSourceLen {
		return []string{strings.TrimRight(tex, " \t")}
	}
	flat := !display
	trimmed := strings.TrimSpace(tex)
	c := &mathConverter{src: trimmed, mode: mathMath, flat: flat}
	box := newMathBox(flat)
	c.sequence(box)
	rows := box.strings()
	if flat {
		joined := ""
		for i, row := range rows {
			if i > 0 {
				joined += "; "
			}
			joined += strings.TrimRight(row, " \t")
		}
		return []string{joined}
	}
	// Display: grok trims trailing only; leading is box structure.
	// Our sequence already suppresses leading gaps at line start,
	// and convertMathRows historically trimmed right per row.
	out := rows[:0]
	for _, row := range rows {
		row = strings.TrimRight(row, " \t")
		if strings.TrimSpace(row) == "" {
			continue
		}
		_ = out
		out = append(out, row)
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

func convertMath(tex string) string {
	trimmed := strings.TrimSpace(tex)
	rows := convertMathRows(trimmed, false)
	if len(rows) == 0 {
		return ""
	}
	return rows[0]
}

// script renders ^ or _ argument. Follows grok fallback rules in
// scriptText; wordlike detection reads the raw atom source.
func (c *mathConverter) script(ch byte) string {
	if c.pos < len(c.src) && c.src[c.pos] == '{' {
		raw, _ := c.rawGroup()
		rendered := renderAtom(raw, c.depth, c.mode, c.flat)
		return c.scriptText(ch, raw, rendered)
	}
	var atom, arg string
	if c.pos < len(c.src) && c.src[c.pos] == '\\' {
		start := c.pos
		c.pos++
		tmp := &mathBox{lines: [][]byte{{}}, flat: c.flat}
		c.command(tmp)
		arg = strings.Join(tmp.strings(), "\n")
		atom = c.src[start:c.pos]
		_ = atom
		atom = arg
	} else if c.pos < len(c.src) {
		r, size := utf8.DecodeRuneInString(c.src[c.pos:])
		c.pos += size
		arg = string(r)
		atom = arg
	}
	return c.scriptText(ch, atom, arg)
}

func (c *mathConverter) scriptText(ch byte, atom, arg string) string {
	table := latexSubscript
	if ch == '^' {
		table = latexSuperscript
	}
	if isWordlikeScript(atom, arg) {
		return string(ch) + "(" + arg + ")"
	}
	runes := []rune(arg)
	mapAll := len(runes) > 0
	for _, r := range runes {
		if _, ok := table[r]; !ok {
			mapAll = false
			break
		}
	}
	if !mapAll {
		if len(runes) > 1 {
			return string(ch) + "(" + arg + ")"
		}
		return string(ch) + arg
	}
	var b strings.Builder
	for _, r := range runes {
		b.WriteRune(table[r])
	}
	return b.String()
}
