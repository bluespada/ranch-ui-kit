package markdown

import (
	"strings"
	"unicode/utf8"
)

// This file is the rendering half of the math converter: the pieces that turn one already-read
// atom into comment-safe text a terminal can show. It is separate from the reader in math.go so
// each file holds one concern, and so a change to how a fraction or a script reads does not have
// to be found in the middle of a TeX scanner.
//
// None of these functions panic: anything unrecognized degrades to something printable.

// applyFont maps an alphabet command over its argument.
func (c *mathConverter) applyFont(font string) string {
	arg := c.readGroup()
	var b strings.Builder
	for _, r := range arg {
		b.WriteRune(mathAlphabet(font, r))
	}
	return b.String()
}

// mathAlphabet maps one rune into an alphabet block, falling back to
// the plain rune when the block has no codepoint for it.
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
	case "bb":
		if !upper || idx > 25 {
			return r
		}
		return '\U0001d538' + idx
	case "cal":
		if !upper || idx > 25 {
			return r
		}
		return '\U0001d49c' + idx
	case "bold":
		if upper {
			return '\U0001d400' + idx
		}
		return '\U0001d41a' + idx
	case "it":
		if !upper && idx > 19 && idx != 20 {
			return r
		}
		if upper {
			return '\U0001d434' + idx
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
	arg := c.readGroup()
	runes := []rune(arg)
	if len(runes) == 0 {
		return ""
	}
	return string(runes[:len(runes)-1]) + string(runes[len(runes)-1]) + mark
}

// mathFraction renders one fraction as a vulgar form when both parts
// are small integers, and as a quotient otherwise.
//
// A part is parenthesized only when it needs to be, which is when it is longer than one rune and
// holds an operator or a space: (dy)/(dx) carries four parentheses nobody needs, while x/(y − z)
// needs its pair to keep the subtraction inside the denominator.
func mathFraction(num, den string) string {
	if info, ok := latexVulgar[num+"/"+den]; ok {
		return info
	}
	if num == "" {
		return den
	}
	return fractionPart(num) + "/" + fractionPart(den)
}

// fractionPart wraps one side of a fraction in parentheses when leaving it bare would change how
// the expression reads.
func fractionPart(s string) string {
	if needsFractionParens(s) {
		return "(" + s + ")"
	}
	return s
}

// needsFractionParens reports whether one side of a fraction has to be parenthesized. A single rune
// never does, and neither does a run of plain letters or digits: only an operator or a space makes
// a bare part ambiguous.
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

// mathRoot renders one root. An index of two or three has a Unicode
// radical sign, so only those collapse; any other index reads in
// front of the radical.
func mathRoot(index, radicand string) string {
	switch index {
	case "", "2":
		return "\u221a" + radicand
	case "3":
		return "\u221b" + radicand
	default:
		return "\u221b[" + index + "]{" + radicand + "}"
	}
}

// delimiter renders the delimiter that follows a sizing command. It skips the whitespace TeX
// allows between the command and its delimiter, keeps a braced or single-character delimiter,
// converts a command delimiter through the symbol table, and renders an invisible delimiter as
// nothing.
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
		return c.command()
	}
	if c.src[c.pos] == '{' {
		return c.readGroup()
	}
	r, size := utf8.DecodeRuneInString(c.src[c.pos:])
	c.pos += size
	return string(r)
}

// isWordlikeScript reports whether a script argument reads as a word rather than as indices.
//
// A run of at least three ASCII letters is a label, and drawing it as subscript letters is
// unreadable in a terminal font: the reference draws the line there for that reason,
// and a text-family wrapper is the author saying so outright.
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
