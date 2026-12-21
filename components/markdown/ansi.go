// This file converts the renderer's ANSI-styled lines into ranch spans, so a
// ranch element can draw them without parsing escapes at paint time.
package markdown

import (
	"strconv"
	"strings"

	"github.com/bluespada/ranch"
)

// Spans converts one ANSI-styled line into ranch spans. It understands the SGR
// subset the renderer emits (colors, bold, dim, italic, underline, reverse,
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
