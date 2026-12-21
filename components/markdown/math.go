// This file is the math converter: the inline parser that recognizes a math run, and the
// converter that renders its TeX as Unicode.
package markdown

import (
	"strings"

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

// mathConverter reads one TeX span into Unicode. It is deliberately
// not a TeX engine: anything it does not recognise degrades to its
// bare name, and nothing it does panics.
type mathConverter struct {
	src   string
	pos   int
	depth int
}

// convertMath renders one TeX span. The returned string carries
// newlines as row separators, so a display span renders as several
// lines and an inline one collapses into a single line.
//
// A span longer than the cap renders as its raw source: the guard
// keeps the tail's per-chunk re-render cheap and refuses to spend an
// unbounded conversion on something nobody will read.
func convertMath(tex string) string {
	if len(tex) > maxMathSourceLen {
		return tex
	}
	c := &mathConverter{src: strings.TrimSpace(tex)}
	return c.sequence()
}

// convertMathRows renders one math span as display rows. Leading
// whitespace is structural and kept, because the caller aligns a
// display span as a block; only the trailing whitespace of each row
// is trimmed.
func convertMathRows(tex string, display bool) []string {
	if len(tex) > maxMathSourceLen {
		return []string{strings.TrimRight(tex, " \t")}
	}
	rows := strings.Split(convertMath(tex), "\n")
	if !display {
		// An inline span collapses its rows into one line rather
		// than breaking the paragraph it sits in. Row ends are
		// trimmed here too, so the joins do not leave stray spaces
		// from the source's alignment padding.
		var sb strings.Builder
		for i, row := range rows {
			if i > 0 {
				sb.WriteString("; ")
			}
			sb.WriteString(strings.TrimRight(row, " \t"))
		}
		return []string{sb.String()}
	}
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, strings.TrimRight(row, " \t"))
	}
	return out
}

// sequence renders every atom up to the closing brace or the end of
// the span.
func (c *mathConverter) sequence() string {
	var b strings.Builder
	// lastSpace tracks whether the previous atom ended in a space, so a spacing command beside
	// ordinary whitespace does not double it. TeX's own spacing commands are relative to the
	// surrounding glue, and a run of two spaces reads as a gap the author never wrote.
	lastSpace := false
	for c.pos < len(c.src) {
		ch := c.src[c.pos]
		switch {
		case ch == '}':
			return b.String()
		case ch == '{':
			c.pos++
			if c.depth >= maxMathDepth {
				b.WriteString(c.skipGroup())
				continue
			}
			c.depth++
			inner := c.sequence()
			c.depth--
			if c.pos < len(c.src) && c.src[c.pos] == '}' {
				c.pos++
			}
			b.WriteString(inner)
		case ch == '^' || ch == '_':
			c.pos++
			b.WriteString(c.script(ch))
		case ch == '\\':
			c.pos++
			if c.pos < len(c.src) && c.src[c.pos] == '\\' {
				// TeX writes a row break as a double backslash.
				c.pos++
				b.WriteString("\n")
				lastSpace = false
				continue
			}
			out := c.command()
			if isSpaceOnly(out) {
				// A thin space beside an existing gap is the same gap, which is the rule the
				// reference implementation applies; a wide space is a deliberate gap of its own and
				// survives, so \quad keeps its two columns next to ordinary whitespace.
				if len(out) > 1 || !lastSpace {
					b.WriteString(out)
				}
				lastSpace = true
				continue
			}
			b.WriteString(out)
			lastSpace = false
		case ch == '&' || ch == '\n':
			// An alignment column separator inside a multi-row
			// environment separates fields, not words.
			c.pos++
			b.WriteByte(' ')
			lastSpace = true
		case isMathSpace(ch):
			c.pos++
			for c.pos < len(c.src) && isMathSpace(c.src[c.pos]) {
				c.pos++
			}
			// A gap at the start of a line is not a gap: it would shift the whole expression right
			// against the prose around it, which is what an invisible delimiter leaves behind.
			if !lastSpace && b.Len() > 0 {
				b.WriteByte(' ')
			}
			lastSpace = true
		case ch == '-':
			// A hyphen in a formula is a minus sign, and the two have different shapes: a reader who
			// sees a hyphen in "y - z" reads a range or a compound word, not a subtraction.
			c.pos++
			b.WriteString("\u2212")
			lastSpace = false
		case ch == '\'':
			// A prime is the derivative mark TeX writes as an apostrophe.
			c.pos++
			b.WriteString("\u2032")
			lastSpace = false
		default:
			b.WriteByte(ch)
			c.pos++
			lastSpace = false
		}
	}
	return b.String()
}

// skipGroup copies the remainder of a too-deep group verbatim and
// consumes it, so a later atom is not read as part of it.
func (c *mathConverter) skipGroup() string {
	depth := 1
	var b strings.Builder
	for c.pos < len(c.src) && depth > 0 {
		switch c.src[c.pos] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				c.pos++
				return b.String()
			}
		}
		b.WriteByte(c.src[c.pos])
		c.pos++
	}
	return b.String()
}

// script renders a superscript or subscript, reading one group when
// the argument is braced and one atom otherwise.
func (c *mathConverter) script(ch byte) string {
	if c.pos < len(c.src) && c.src[c.pos] == '{' {
		c.pos++
		source := c.pos
		raw := c.sequence()
		// The source is kept beside the rendered text because the wordlike rule reads it: a
		// \text wrapper is a statement about the author's intent that survives in the source and
		// not in the rendered run.
		atom := c.src[source:min(c.pos, len(c.src))]
		if c.pos < len(c.src) && c.src[c.pos] == '}' {
			c.pos++
		}
		return c.scriptText(ch, atom, raw)
	}
	var atom, arg string
	if c.pos < len(c.src) && c.src[c.pos] == '\\' {
		// A command is one atom, so \alpha as a script argument
		// takes its converted value rather than the lone
		// backslash that readGroup would return.
		c.pos++
		arg = c.command()
		atom = arg
	} else if runes := []rune(c.src[c.pos:]); len(runes) > 0 {
		r := runes[0]
		c.pos += len(string(r))
		arg = string(r)
		atom = arg
	}
	return c.scriptText(ch, atom, arg)
}

// scriptText maps one argument to its script form. An argument with no per-rune form keeps its
// marker and parenthesizes only when it is longer than one rune, which is the documented fallback.
//
// The marker is load-bearing rather than decorative: without it s^{\alpha(t)} renders as s(α(t)),
// and a Regge pole reads as a function call. That is why the fallback carries the marker the author
// wrote instead of dropping it.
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

// command renders one backslash command. An unknown command degrades
// to its bare name rather than disappearing.
func (c *mathConverter) command() string {
	name := c.readName()
	if name == "" {
		if c.pos >= len(c.src) {
			return ""
		}
		ch := c.src[c.pos]
		c.pos++
		if width, ok := latexSpacingPunct[ch]; ok {
			return strings.Repeat(" ", width)
		}
		if latexSpacingPunctNegative[ch] {
			return ""
		}
		if isMathSpace(ch) {
			return " "
		}
		return string(ch)
	}
	if font, ok := latexFonts[name]; ok {
		return c.applyFont(font)
	}
	if mark, ok := latexAccents[name]; ok {
		return c.accent(mark)
	}
	switch name {
	case "frac", "tfrac", "dfrac":
		num := c.readGroup()
		den := c.readGroup()
		return mathFraction(num, den)
	case "sqrt":
		index := c.readOptional()
		radicand := c.readGroup()
		return mathRoot(index, radicand)
	case "text", "textrm", "textnormal", "mbox", "operatorname":
		return c.readGroup()
	case "begin", "end":
		c.readEnvName()
		return " "
	case "left", "right":
		// The delimiter that follows the command belongs in the output: the command itself only
		// sizes it. A dot means the author asked for an invisible delimiter, so it contributes
		// nothing rather than a stray period.
		return c.delimiter()
	case "big", "Big", "bigg", "Bigg", "bigl", "Bigr", "bigr", "Bigl", "biggl", "Biggl", "biggr", "Biggr", "bigm", "Bigm", "biggm", "Biggm", "middle":
		// A sizing command carries no delimiter of its own when it is written without one.
		return c.delimiter()
	}
	if width, ok := latexSpaceCommands[name]; ok {
		return strings.Repeat(" ", width)
	}
	if sym, ok := latexSymbols[name]; ok {
		return sym
	}
	return name
}

// readName reads the letters of a command name.
func (c *mathConverter) readName() string {
	start := c.pos
	for c.pos < len(c.src) && isCommandName(c.src[c.pos]) {
		c.pos++
	}
	return c.src[start:c.pos]
}

// readGroup reads one braced argument as Unicode. A missing brace
// reads one token, which is what TeX does for a one-letter
// argument.
func (c *mathConverter) readGroup() string {
	if c.pos < len(c.src) && c.src[c.pos] == '{' {
		c.pos++
		c.depth++
		inner := c.sequence()
		c.depth--
		if c.pos < len(c.src) && c.src[c.pos] == '}' {
			c.pos++
		}
		return inner
	}
	if c.pos >= len(c.src) {
		return ""
	}
	ch := c.src[c.pos]
	c.pos++
	if ch == '\\' {
		return c.command()
	}
	return string(ch)
}

// readOptional reads an optional bracket argument, which only sqrt
// uses.
func (c *mathConverter) readOptional() string {
	if c.pos < len(c.src) && c.src[c.pos] == '[' {
		c.pos++
		start := c.pos
		for c.pos < len(c.src) && c.src[c.pos] != ']' {
			c.pos++
		}
		arg := c.src[start:c.pos]
		if c.pos < len(c.src) && c.src[c.pos] == ']' {
			c.pos++
		}
		return arg
	}
	return ""
}

// readEnvName consumes the environment name after \begin or \end.
func (c *mathConverter) readEnvName() {
	if c.pos < len(c.src) && c.src[c.pos] == '{' {
		for c.pos < len(c.src) && c.src[c.pos] != '}' {
			c.pos++
		}
		if c.pos < len(c.src) {
			c.pos++
		}
	}
}

// isSpaceOnly reports whether a rendered atom is nothing but space, which the sequence loop
// uses to collapse a spacing command beside ordinary whitespace into one gap.
func isSpaceOnly(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r != ' ' {
			return false
		}
	}
	return true
}

// isCommandName reports whether a byte can be part of a command
// name.
func isCommandName(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// isMathSpace reports whether a byte is whitespace inside math.
func isMathSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}
