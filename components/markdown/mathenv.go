package markdown

import (
	"strings"
	"unicode/utf8"
)

// Environments: matrices, cases, alignments. Ported from grok
// latex/environments.rs, adapted to the string converter: a cell
// renders through a fresh converter over its source slice.

// commandAt reports whether rest starts with word not followed by
// another ASCII letter, so a longer command is never mistaken for
// begin/end.
func commandAt(rest, word string) bool {
	if !strings.HasPrefix(rest, word) {
		return false
	}
	if len(rest) == len(word) {
		return true
	}
	c := rest[len(word)]
	return !isCommandName(c)
}

// envNameAt reads the braced environment name at pos in src,
// trimmed and unstarred. ok is false when no braced name follows.
func envNameAt(src string, pos int) (name string, next int, ok bool) {
	for pos < len(src) && isMathSpace(src[pos]) {
		pos++
	}
	if pos >= len(src) || src[pos] != '{' {
		return "", pos, false
	}
	pos++
	start := pos
	for pos < len(src) && src[pos] != '}' {
		pos++
	}
	name = strings.TrimRight(strings.TrimSpace(src[start:pos]), "*")
	if pos < len(src) {
		pos++
	}
	return name, pos, true
}

// environmentBody scans from pos (just past the begin argument)
// for the matching end of env, tracking same-name nesting. end is
// the byte offset of the matching backslash, resume what follows
// its argument. No match: body runs to the end of source.
func (c *mathConverter) environmentBody(env string) (body string, end, resume int) {
	search := c.pos
	nest := 0
	end, resume = len(c.src), len(c.src)
	for search < len(c.src) {
		rel := strings.IndexByte(c.src[search:], '\\')
		if rel < 0 {
			break
		}
		bs := search + rel
		if bs+1 >= len(c.src) {
			break
		}
		after := c.src[bs+1:]
		isBegin := false
		kw := 0
		if commandAt(after, "begin") {
			isBegin, kw = true, len("begin")
		} else if commandAt(after, "end") {
			kw = len("end")
		} else {
			search = bs + 2
			continue
		}
		name, next, ok := envNameAt(c.src, bs+1+kw)
		if ok && name == env {
			if isBegin {
				nest++
			} else if nest == 0 {
				return c.src[c.pos:bs], bs, next
			} else {
				nest--
			}
		}
		search = next
		if search <= bs {
			search = bs + 1 + kw
		}
	}
	return c.src[c.pos:], end, resume
}

// renderEnvironment handles one begin command in sequence: reads
// the name, captures the body, lays its rows out on the box. The
// begin name has already been consumed by command dispatch.
func (c *mathConverter) renderEnvironment(box *mathBox, flat bool) {
	env, _, ok := envNameAt(c.src, c.pos)
	if !ok {
		return
	}
	if _, next, ok2 := envNameAt(c.src, c.pos); ok2 {
		c.pos = next
	}
	body, _, resume := c.environmentBody(env)
	c.pos = resume
	if env == "array" || env == "alignat" {
		body = stripArraySpec(body)
	}
	rows := envRows(body, env, flat, c.depth, c.mode)
	box.hcatRows(rows)
}

func stripArraySpec(body string) string {
	i := 0
	for i < len(body) && isMathSpace(body[i]) {
		i++
	}
	if i >= len(body) || body[i] != '{' {
		return body
	}
	depth := 0
	for ; i < len(body); i++ {
		if body[i] == '{' {
			depth++
		} else if body[i] == '}' {
			depth--
			if depth == 0 {
				return body[i+1:]
			}
		}
	}
	return body
}

// envRows splits body into rows on double-backslash and cells
// on ampersand at brace/env depth zero, renders each cell, then
// lays rows out per environment kind (grok env_rows_to_strings).
func envRows(body, env string, flat bool, depth int, mode mathMode) []string {
	var rows [][]string
	var row []string
	cellStart := 0
	braceDepth, envDepth := 0, 0
	i := 0
	for i < len(body) {
		switch body[i] {
		case '\\':
			if i+1 < len(body) && body[i+1] == '\\' {
				if braceDepth == 0 && envDepth == 0 {
					row = append(row, body[cellStart:i])
					rows = append(rows, row)
					row = nil
					i += 2
					cellStart = i
					continue
				}
				i += 2
				continue
			}
			if i+1 < len(body) && commandAt(body[i+1:], "begin") {
				envDepth++
			} else if i+1 < len(body) && commandAt(body[i+1:], "end") {
				if envDepth > 0 {
					envDepth--
				}
			}
			i++
			if i < len(body) {
				_, size := utf8.DecodeRuneInString(body[i:])
				i += size
			}
			continue
		case '{':
			braceDepth++
		case '}':
			if braceDepth > 0 {
				braceDepth--
			}
		case '&':
			if braceDepth == 0 && envDepth == 0 {
				row = append(row, body[cellStart:i])
				cellStart = i + 1
			}
		}
		i++
	}
	row = append(row, body[cellStart:])
	rows = append(rows, row)

	rendered := make([][]string, 0, len(rows))
	for _, cells := range rows {
		out := make([]string, len(cells))
		empty := true
		for j, cell := range cells {
			out[j] = strings.TrimSpace(renderAtom(strings.TrimSpace(cell), depth, mode, flat))
			if out[j] != "" {
				empty = false
			}
		}
		if !empty {
			rendered = append(rendered, out)
		}
	}
	if len(rendered) == 0 {
		return nil
	}

	nRows := len(rendered)
	switch {
	case isMatrixEnv(env):
		if flat {
			parts := make([]string, len(rendered))
			for i, cells := range rendered {
				parts[i] = strings.Join(cells, "  ")
			}
			inner := strings.Join(parts, "; ")
			l, r := matrixDelims(env, 0, 1)
			s := inner
			if l != ' ' {
				s = string(l) + s
			}
			if r != ' ' {
				s += string(r)
			}
			return []string{s}
		}
		nCols := 0
		for _, cells := range rendered {
			if len(cells) > nCols {
				nCols = len(cells)
			}
		}
		widths := make([]int, nCols)
		for _, cells := range rendered {
			for j, cell := range cells {
				if w := displayWidth(cell); w > widths[j] {
					widths[j] = w
				}
			}
		}
		out := make([]string, nRows)
		for ri, cells := range rendered {
			var sb strings.Builder
			for j, cell := range cells {
				if j > 0 {
					sb.WriteString("  ")
				}
				sb.WriteString(cell)
				if j+1 < len(cells) {
					sb.WriteString(strings.Repeat(" ", widths[j]-displayWidth(cell)))
				}
			}
			l, r := matrixDelims(env, ri, nRows)
			out[ri] = string(l) + sb.String() + string(r)
		}
		return out
	case env == "cases":
		if flat {
			parts := make([]string, len(rendered))
			for i, cells := range rendered {
				parts[i] = strings.Join(cells, "  ")
			}
			return []string{"{" + strings.Join(parts, "; ") + "}"}
		}
		out := make([]string, nRows)
		for ri, cells := range rendered {
			out[ri] = string(casesBrace(ri, nRows)) + " " + strings.Join(cells, "  ")
		}
		return out
	default:
		out := make([]string, nRows)
		for ri, cells := range rendered {
			parts := cells[:0]
			for _, cell := range cells {
				if cell != "" {
					parts = append(parts, cell)
				}
			}
			s := strings.Join(parts, " ")
			for strings.Contains(s, "  ") {
				s = strings.ReplaceAll(s, "  ", " ")
			}
			out[ri] = s
		}
		return out
	}
}

func isMatrixEnv(env string) bool {
	switch env {
	case "matrix", "pmatrix", "bmatrix", "Bmatrix", "vmatrix", "Vmatrix", "smallmatrix", "array":
		return true
	}
	return false
}

func matrixDelims(env string, row, nRows int) (rune, rune) {
	single, first, last := nRows == 1, row == 0, row+1 == nRows
	switch env {
	case "pmatrix":
		if single {
			return '(', ')'
		} else if first {
			return '⎛', '⎞'
		} else if last {
			return '⎝', '⎠'
		}
		return '⎜', '⎟'
	case "bmatrix", "array":
		if single {
			return '[', ']'
		} else if first {
			return '⎡', '⎤'
		} else if last {
			return '⎣', '⎦'
		}
		return '⎢', '⎥'
	case "Bmatrix":
		if single {
			return '{', '}'
		} else if first {
			return '⎧', '⎫'
		} else if last {
			return '⎩', '⎭'
		}
		return '⎨', '⎬'
	case "vmatrix", "Vmatrix":
		return '│', '│'
	}
	return ' ', ' '
}

func casesBrace(row, nRows int) rune {
	if nRows == 1 {
		return '{'
	} else if row == 0 {
		return '⎧'
	} else if row+1 == nRows {
		return '⎩'
	} else if row == nRows/2 {
		return '⎨'
	}
	return '⎪'
}

// renderAtom renders one TeX atom (a cell, an argument) through a
// fresh converter bounded by the same caps as the top level.
func renderAtom(tex string, depth int, mode mathMode, flat bool) string {
	if len(tex) > maxMathSourceLen {
		return tex
	}
	c := &mathConverter{src: tex, depth: depth, mode: mode, flat: flat}
	box := newMathBox(flat)
	c.sequenceInto(box)
	rows := box.strings()
	if flat {
		return strings.Join(rows, "; ")
	}
	return strings.Join(rows, "\n")
}
