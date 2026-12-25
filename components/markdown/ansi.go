// This file converts ANSI-styled lines into ranch spans, so a ranch
// element can draw them without parsing escapes at paint time.
package markdown

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/bluespada/ranch"
)

// Spans converts one ANSI-styled line into ranch spans. It understands the SGR
// subset this package emits (colors, bold, dim, italic, underline, reverse,
// strike) and OSC 8 hyperlinks; any other escape sequence is skipped.
func Spans(line string) []ranch.Span {
	var spans []ranch.Span
	var style ranch.TextStyle
	var text strings.Builder
	flush := func() {
		if text.Len() == 0 {
			return
		}
		spans = append(spans, ranch.Span{Text: text.String(), Style: style})
		text.Reset()
	}
	for i := 0; i < len(line); {
		if line[i] != 0x1b {
			text.WriteByte(line[i])
			i++
			continue
		}
		if i+1 >= len(line) {
			break
		}
		switch line[i+1] {
		case '[':
			// CSI sequence: read until the final byte in 0x40..0x7E.
			j := i + 2
			for j < len(line) && (line[j] < 0x40 || line[j] > 0x7e) {
				j++
			}
			if j < len(line) {
				if line[j] == 'm' {
					flush()
					style = applySGR(style, line[i+2:j])
				}
				i = j + 1
			} else {
				i = j
			}
		case ']':
			// OSC sequence: read until BEL or ST (ESC \).
			j := i + 2
			for j < len(line) && line[j] != 0x07 && !(line[j] == 0x1b && j+1 < len(line) && line[j+1] == '\\') {
				j++
			}
			body := line[i+2 : j]
			if strings.HasPrefix(body, "8;") {
				// OSC 8 hyperlink: params;uri
				parts := strings.SplitN(body, ";", 3)
				uri := ""
				if len(parts) == 3 {
					uri = parts[2]
				}
				flush()
				style.Link = uri
			}
			if j < len(line) && line[j] == 0x1b {
				j++
			}
			i = j + 1
		default:
			i++
		}
	}
	flush()
	return spans
}

// applySGR applies one SGR parameter list (the bytes between ESC [ and m) to
// style.
func applySGR(style ranch.TextStyle, params string) ranch.TextStyle {
	if params == "" {
		return ranch.TextStyle{}
	}
	fields := strings.Split(params, ";")
	for i := 0; i < len(fields); i++ {
		code, err := strconv.Atoi(fields[i])
		if err != nil {
			continue
		}
		switch {
		case code == 0:
			style = ranch.TextStyle{}
		case code == 1:
			style.Bold = true
		case code == 2:
			style.Dim = true
		case code == 3:
			style.Italic = true
		case code == 4:
			style.Underline = true
		case code == 7:
			style.Reverse = true
		case code == 9:
			style.Strike = true
		case code == 22:
			style.Bold, style.Dim = false, false
		case code == 23:
			style.Italic = false
		case code == 24:
			style.Underline = false
		case code == 27:
			style.Reverse = false
		case code == 29:
			style.Strike = false
		case code >= 30 && code <= 37:
			style.Color = ranch.ColorBlack + ranch.Color(code-30)
		case code == 39:
			style.Color = ranch.ColorDefault
		case code >= 40 && code <= 47:
			style.Background = ranch.ColorBlack + ranch.Color(code-40)
		case code == 49:
			style.Background = ranch.ColorDefault
		case code >= 90 && code <= 97:
			style.Color = ranch.ColorBlack + ranch.Color(code-90+8)
		case code >= 100 && code <= 107:
			style.Background = ranch.ColorBlack + ranch.Color(code-100+8)
		case code == 38 || code == 48:
			color, next, ok := extendedColor(fields, i)
			if ok {
				if code == 38 {
					style.Color = color
				} else {
					style.Background = color
				}
				i = next
			}
		}
	}
	return style
}

// extendedColor parses 38;5;n, 38;2;r;g;b and their 48 equivalents starting at
// index, returning the color and the index of the last consumed field.
func extendedColor(fields []string, index int) (ranch.Color, int, bool) {
	if index+1 >= len(fields) {
		return ranch.ColorDefault, index, false
	}
	mode, err := strconv.Atoi(fields[index+1])
	if err != nil {
		return ranch.ColorDefault, index, false
	}
	switch mode {
	case 5:
		if index+2 >= len(fields) {
			return ranch.ColorDefault, index, false
		}
		n, err := strconv.Atoi(fields[index+2])
		if err != nil {
			return ranch.ColorDefault, index, false
		}
		return ranch.Palette(uint8(n)), index + 2, true
	case 2:
		if index+4 >= len(fields) {
			return ranch.ColorDefault, index, false
		}
		r, err1 := strconv.Atoi(fields[index+2])
		g, err2 := strconv.Atoi(fields[index+3])
		b, err3 := strconv.Atoi(fields[index+4])
		if err1 != nil || err2 != nil || err3 != nil {
			return ranch.ColorDefault, index, false
		}
		return ranch.RGB(uint8(r), uint8(g), uint8(b)), index + 4, true
	}
	return ranch.ColorDefault, index, false
}

// SpansLines converts every ANSI-styled line of out into ranch spans.
func SpansLines(lines []string) [][]ranch.Span {
	spans := make([][]ranch.Span, len(lines))
	for i, line := range lines {
		spans[i] = Spans(line)
	}
	return spans
}

// --- Plain ANSI string helpers: escape stepping, stripping, display width,
// grapheme clusters, and OSC 8 hyperlinks. None of it is styling; run styles
// come from ranch.Style in style.go.

// Escape parser states and actions for nextANSIState.
const (
	ansiGround = iota
	ansiEscape
	ansiEscapeIntermediate
	ansiCsiEntry
	ansiCsiParam
	ansiCsiIntermediate
	ansiDcsEntry
	ansiDcsString
	ansiOscString
	ansiUtf8
)

const (
	ansiNone = iota
	ansiPrint
	ansiExecute
	ansiCollect
	ansiDispatch
)

// ansiStep advances one byte of the escape state machine and reports the next
// state and action. It mirrors the subset of the ANSI parser the wrap pass
// reads: printable ASCII stays in ground, ESC opens a sequence, a CSI runs to
// its final byte in 0x40..0x7E, an OSC runs to BEL or ST, and a multi-byte
// UTF-8 lead opens the UTF-8 state.
func ansiStep(state int, b byte) (int, int) {
	switch state {
	case ansiGround:
		switch {
		case b == 0x1b:
			return ansiEscape, ansiNone
		case b < 0x20 || b == 0x7f:
			return ansiGround, ansiExecute
		case b < 0x7f:
			return ansiGround, ansiPrint
		case b >= 0xc2 && b <= 0xf4:
			return ansiUtf8, ansiCollect
		default:
			return ansiGround, ansiExecute
		}
	case ansiEscape:
		switch {
		case b == '[':
			return ansiCsiEntry, ansiCollect
		case b == ']':
			return ansiOscString, ansiCollect
		case b == 'P' || b == '_' || b == '^':
			return ansiDcsEntry, ansiCollect
		case b == 'X' || b == 0x5c:
			return ansiGround, ansiDispatch
		case b >= 0x20 && b <= 0x2f:
			return ansiEscapeIntermediate, ansiCollect
		case b >= 0x30 && b <= 0x7e:
			return ansiGround, ansiDispatch
		default:
			return ansiGround, ansiExecute
		}
	case ansiEscapeIntermediate:
		if b >= 0x30 && b <= 0x7e {
			return ansiGround, ansiDispatch
		}
		return ansiGround, ansiNone
	case ansiCsiEntry, ansiCsiParam, ansiCsiIntermediate:
		switch {
		case b >= 0x40 && b <= 0x7e:
			return ansiGround, ansiDispatch
		case b >= 0x20 && b <= 0x2f:
			return ansiCsiIntermediate, ansiCollect
		case b >= 0x30 && b <= 0x3f:
			return ansiCsiParam, ansiCollect
		default:
			return ansiGround, ansiNone
		}
	case ansiDcsEntry, ansiDcsString:
		if b == 0x1b {
			return ansiEscape, ansiNone
		}
		if b == 0x9c {
			return ansiGround, ansiDispatch
		}
		return ansiDcsString, ansiNone
	case ansiOscString:
		if b == 0x07 {
			return ansiGround, ansiDispatch
		}
		if b == 0x1b {
			return ansiEscape, ansiNone
		}
		return ansiOscString, ansiNone
	case ansiUtf8:
		return ansiGround, ansiNone
	}
	return ansiGround, ansiNone
}

// stripANSI removes ANSI escape sequences from s and returns the printable
// text that remains.
func stripANSI(s string) string {
	if !strings.ContainsRune(s, 0x1b) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	state := ansiGround
	for i := 0; i < len(s); i++ {
		c := s[i]
		if state != ansiGround {
			state, _ = ansiStep(state, c)
			continue
		}
		if c == 0x1b {
			state, _ = ansiStep(state, c)
			continue
		}
		if c < 0x20 || c == 0x7f {
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// displayWidth reports the cells s occupies when drawn. Escape sequences
// carry no cells, and clusters are measured through ranch's width table so the
// layout agrees with the painter.
func displayWidth(s string) int {
	if s == "" {
		return 0
	}
	width := 0
	state := ansiGround
	for i := 0; i < len(s); {
		c := s[i]
		next, action := ansiStep(state, c)
		if next == ansiUtf8 {
			text, w := firstCluster(s[i:])
			if text == "" {
				i++
				state = ansiGround
				continue
			}
			width += w
			i += len(text)
			state = ansiGround
			continue
		}
		if action == ansiPrint {
			width++
		}
		i++
		state = next
	}
	return width
}

// firstCluster returns the first grapheme cluster in s and its cell width,
// measured through ranch's width table. Combining marks and variation
// selectors join the base rune; a cluster that draws no cells reports width 0.
func firstCluster(s string) (string, int) {
	if s == "" {
		return "", 0
	}
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError && size == 1 {
		return s[:1], 0
	}
	if r < 0x20 || (r >= 0x7f && r < 0xa0) {
		return s[:size], 0
	}
	end := size
	width := ranch.RuneWidth(r)
	for end < len(s) {
		nr, nsize := utf8.DecodeRuneInString(s[end:])
		if nr == utf8.RuneError && nsize == 1 {
			break
		}
		if !isClusterExtend(nr) {
			break
		}
		marks := s[size : end+nsize]
		width = ranchClusterWidth(r, marks)
		end += nsize
	}
	return s[:end], width
}

// isClusterExtend reports whether r continues the grapheme cluster before it:
// combining marks, variation selectors, ZWJ, skin tone modifiers, and the
// keycap joiner.
func isClusterExtend(r rune) bool {
	switch {
	case r == 0x200d:
		return true
	case r >= 0xfe00 && r <= 0xfe0f:
		return true
	case r >= 0xe0100 && r <= 0xe01ef:
		return true
	case r == 0x20e3:
		return true
	case r >= 0x1f3fb && r <= 0x1f3ff:
		return true
	case r >= 0x0300 && r <= 0x036f:
		return true
	}
	return false
}

// ranchClusterWidth measures a base rune plus its marks through ranch's
// cluster width, which already folds a variation selector or keycap into the
// cluster.
func ranchClusterWidth(base rune, marks string) int {
	if strings.ContainsRune(marks, 0xfe0f) || strings.ContainsRune(marks, 0x20e3) {
		return 2
	}
	return ranch.RuneWidth(base)
}

// setHyperlink returns the OSC 8 sequence that opens a hyperlink to uri.
func setHyperlink(uri string, params ...string) string {
	p := ""
	if len(params) > 0 {
		p = strings.Join(params, ":")
	}
	return "\x1b]8;" + p + ";" + uri + "\x07"
}

// resetHyperlink returns the OSC 8 sequence that closes a hyperlink.
func resetHyperlink(params ...string) string {
	return setHyperlink("", params...)
}
