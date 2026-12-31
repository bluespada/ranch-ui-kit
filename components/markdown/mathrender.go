package markdown

import (
	"strings"
	"unicode/utf8"
)

// Rendering half of the math converter: fonts, accents, fractions,
// roots, delimiters. None of these panic.

// applyFont maps an old-style alphabet command over its argument.
// These commands are also mathText in grok; the alphabet ranges are
// identical, so this stays a thin wrapper over mathAlphabet via a
// raw group rendered in text mode first.
func (c *mathConverter) applyFont(font string) string {
	raw, ok := c.rawGroup()
	var arg string
	if ok {
		arg = renderAtom(raw, c.depth, mathText, c.flat)
	} else if c.pos < len(c.src) {
		r, size := utf8.DecodeRuneInString(c.src[c.pos:])
		c.pos += size
		arg = string(r)
	}
	var b strings.Builder
	for _, r := range arg {
		b.WriteRune(mathAlphabet(font, r))
	}
	return b.String()
}

// applyFontMapped maps the grok special-case alphabets: mathbb,
// mathcal, mathfrak, mathbf with their reserved codepoints.
func (c *mathConverter) applyFontMapped(font string) string {
	raw, ok := c.rawGroup()
	var arg string
	if ok {
		arg = renderAtom(raw, c.depth, c.mode, c.flat)
	} else if c.pos < len(c.src) && c.src[c.pos] == '\\' {
		c.pos++
		tmp := &mathBox{lines: [][]byte{{}}, flat: c.flat}
		c.command(tmp)
		arg = strings.Join(tmp.strings(), "\n")
	} else if c.pos < len(c.src) {
		r, size := utf8.DecodeRuneInString(c.src[c.pos:])
		c.pos += size
		arg = string(r)
	}
	var b strings.Builder
	for _, r := range arg {
		b.WriteRune(mathAlphabetMapped(font, r))
	}
	return b.String()
}

func mathAlphabetMapped(font string, r rune) rune {
	switch font {
	case "bb":
		switch r {
		case 'C':
			return 'ℂ'
		case 'H':
			return 'ℍ'
		case 'N':
			return 'ℕ'
		case 'P':
			return 'ℙ'
		case 'Q':
			return 'ℚ'
		case 'R':
			return 'ℝ'
		case 'Z':
			return 'ℤ'
		}
		if r >= 'A' && r <= 'Z' {
			return '\U0001d538' + (r - 'A')
		}
		if r >= 'a' && r <= 'z' {
			return '\U0001d552' + (r - 'a')
		}
		if r >= '0' && r <= '9' {
			return '\U0001d7d8' + (r - '0')
		}
		return r
	case "cal":
		switch r {
		case 'B':
			return 'ℬ'
		case 'E':
			return 'ℰ'
		case 'F':
			return 'ℱ'
		case 'H':
			return 'ℋ'
		case 'I':
			return 'ℐ'
		case 'L':
			return 'ℒ'
		case 'M':
			return 'ℳ'
		case 'R':
			return 'ℛ'
		case 'e':
			return 'ℯ'
		case 'g':
			return 'ℊ'
		case 'o':
			return 'ℴ'
		}
		if r >= 'A' && r <= 'Z' {
			return '\U0001d49c' + (r - 'A')
		}
		if r >= 'a' && r <= 'z' {
			return '\U0001d4b6' + (r - 'a')
		}
		return r
	case "frak":
		switch r {
		case 'C':
			return 'ℭ'
		case 'H':
			return 'ℌ'
		case 'I':
			return 'ℑ'
		case 'R':
			return 'ℜ'
		case 'Z':
			return 'ℨ'
		}
		if r >= 'A' && r <= 'Z' {
			return '\U0001d504' + (r - 'A')
		}
		if r >= 'a' && r <= 'z' {
			return '\U0001d51e' + (r - 'a')
		}
		return r
	case "bold":
		if r >= 'A' && r <= 'Z' {
			return '\U0001d400' + (r - 'A')
		}
		if r >= 'a' && r <= 'z' {
			return '\U0001d41a' + (r - 'a')
		}
		if r >= '0' && r <= '9' {
			return '\U0001d7ce' + (r - '0')
		}
		return r
	}
	return r
}

// mathAlphabet maps one rune into an old-style alphabet block.
func mathAlphabet(font string, r rune) rune {
	upper := r >= 'A' && r <= 'Z'
	idx := r - 'A'
	if !upper {
		if r < 'a' || r > 'z' {
			return r
		}
		idx = r - 'a'
	}
	switch font {
	case "bb", "cal":
		return mathAlphabetMapped(font, r)
	case "bold":
		if upper {
			return '\U0001d400' + idx
		}
		return '\U0001d41a' + idx
	case "it":
		if upper {
			return '\U0001d434' + idx
		}
		// Mathematical italic small h has no codepoint in its block;
		// grok old path also left it plain through the range guard.
		if r == 'h' {
			return r
		}
		return '\U0001d44e' + idx
	case "sf":
		if upper {
			return '\U0001d5a0' + idx
		}
		return '\U0001d5ba' + idx
	case "rm", "tt":
		return r
	}
	return r
}

// accent applies a combining mark to the last rune of its argument.
func (c *mathConverter) accent(mark string) string {
	raw, ok := c.rawGroup()
	var arg string
	if ok {
		arg = renderAtom(raw, c.depth, c.mode, c.flat)
	} else if c.pos < len(c.src) && c.src[c.pos] == '\\' {
		c.pos++
		tmp := &mathBox{lines: [][]byte{{}}, flat: c.flat}
		c.command(tmp)
		arg = strings.Join(tmp.strings(), "\n")
	} else if c.pos < len(c.src) {
		r, size := utf8.DecodeRuneInString(c.src[c.pos:])
		c.pos += size
		arg = string(r)
	}
	runes := []rune(arg)
	if len(runes) == 0 {
		return ""
	}
	return string(runes[:len(runes)-1]) + string(runes[len(runes)-1]) + mark
}

func mathFraction(num, den string) string {
	if info, ok := latexVulgar[num+"/"+den]; ok {
		return info
	}
	if num == "" {
		return den
	}
	return fractionPart(num) + "/" + fractionPart(den)
}

func fractionPart(s string) string {
	if needsFractionParens(s) {
		return "(" + s + ")"
	}
	return s
}

func needsFractionParens(s string) bool {
	if len([]rune(s)) <= 1 {
		return false
	}
	for _, r := range s {
		switch r {
		case ' ', '+', '\u2212', '-', '=', '/':
			return true
		}
	}
	return false
}

// mathRoot renders one root. Index 2/3/4 collapse to a radical;
// other indices read as a superscript prefix (grok) instead of
// leaking the bracket form the old code produced.
func mathRoot(index string, hasIndex bool, radicand string) string {
	if !hasIndex {
		return "\u221a" + radicand
	}
	switch index {
	case "2":
		return "\u221a" + radicand
	case "3":
		return "\u221b" + radicand
	case "4":
		return "\u221c" + radicand
	}
	if sup := superscriptString(index); sup != "" {
		return sup + "\u221a" + radicand
	}
	return "(" + index + ")" + "\u221a" + radicand
}

// delimiter renders the delimiter after a sizing command.
func (c *mathConverter) delimiter() string {
	for c.pos < len(c.src) && isMathSpace(c.src[c.pos]) {
		c.pos++
	}
	if c.pos >= len(c.src) {
		return ""
	}
	if c.src[c.pos] == '.' {
		c.pos++
		return ""
	}
	if c.src[c.pos] == '\\' {
		c.pos++
		// \| is the double vertical bar, never an escaped single bar.
		if c.pos < len(c.src) && c.src[c.pos] == '|' {
			c.pos++
			return "\u2016"
		}
		tmp := &mathBox{lines: [][]byte{{}}, flat: c.flat}
		c.command(tmp)
		return strings.Join(tmp.strings(), "\n")
	}
	raw, ok := c.rawGroup()
	if ok {
		return renderAtom(raw, c.depth, c.mode, c.flat)
	}
	r, size := utf8.DecodeRuneInString(c.src[c.pos:])
	c.pos += size
	return string(r)
}

func isWordlikeScript(atom, rendered string) bool {
	for _, marker := range []string{"\\text", "\\mathrm", "\\mathsf", "\\mathtt", "\\mathit", "\\operatorname", "\\mbox", "\\hbox"} {
		if strings.Contains(atom, marker) {
			return true
		}
	}
	run := 0
	for _, r := range rendered {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			run++
			if run >= 3 {
				return true
			}
			continue
		}
		run = 0
	}
	return false
}
