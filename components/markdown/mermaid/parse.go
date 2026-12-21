package mermaid

import (
	"strings"
	"unicode"
)

// splitStatements splits one source line into statements at unquoted
// semicolons, dropping a `%%` comment tail. Quoted text keeps its
// semicolons, so a label may hold one.
func splitStatements(line string, out *[]string) {
	chars := []rune(line)
	inQuotes := false
	var cur strings.Builder
	for i := 0; i < len(chars); i++ {
		c := chars[i]
		if inQuotes {
			if c == '"' {
				inQuotes = false
			}
			cur.WriteRune(c)
			continue
		}
		switch {
		case c == '"':
			inQuotes = true
			cur.WriteRune(c)
		case c == '%' && i+1 < len(chars) && chars[i+1] == '%':
			flushStatement(&cur, out)
			return
		case c == ';':
			flushStatement(&cur, out)
		default:
			cur.WriteRune(c)
		}
	}
	flushStatement(&cur, out)
}

// flushStatement appends the trimmed statement and clears the buffer.
func flushStatement(cur *strings.Builder, out *[]string) {
	if trimmed := strings.TrimSpace(cur.String()); trimmed != "" {
		*out = append(*out, trimmed)
	}
	cur.Reset()
}

// allStatements splits a whole source block into statements.
func allStatements(src string) []string {
	var out []string
	for _, line := range strings.Split(src, "\n") {
		splitStatements(line, &out)
	}
	return out
}

func skipSpaces(chars []rune, i int) int {
	for i < len(chars) && (chars[i] == ' ' || chars[i] == '\t') {
		i++
	}
	return i
}

// isIDChar reports the characters a node or participant id may hold.
func isIDChar(r rune) bool {
	return isLetterOrDigit(r) || r == '_'
}

func isLetterOrDigit(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// isLinkChar reports the characters a link operator is built from.
func isLinkChar(r rune) bool {
	switch r {
	case '-', '.', '=', '<', '>':
		return true
	}
	return false
}

func hasSpace(s string) bool {
	return strings.ContainsFunc(s, unicode.IsSpace)
}

// firstWordDiag names the diagram type of a source block for the
// fallback box title, defaulting to "diagram" for a blank body.
func firstWordDiag(src string) string {
	fields := strings.Fields(src)
	if len(fields) == 0 {
		return "diagram"
	}
	return fields[0]
}

// parseGraph parses a graph or flowchart block. It reports nil when the
// header is another diagram type, when a statement cannot be read, or
// when the node, edge, group, or depth cap is reached.
func parseGraph(src string) *graph {
	statements := allStatements(src)
	if len(statements) == 0 {
		return nil
	}
	header := strings.Fields(statements[0])
	if len(header) == 0 {
		return nil
	}
	kind := strings.ToLower(header[0])
	if kind != "graph" && kind != "flowchart" {
		return nil
	}
	d := dirDown
	if len(header) > 1 {
		switch strings.ToUpper(header[1]) {
		case "LR":
			d = dirRight
		case "RL":
			d = dirLeft
		case "BT":
			d = dirUp
		}
	}
	g := newGraph(d)
	var stack []int
	for _, st := range statements[1:] {
		first := strings.ToLower(firstField(st))
		switch first {
		case "subgraph":
			if len(g.groups) >= maxGroups || len(stack) >= maxGroupDepth {
				return nil
			}
			if len(st) < len("subgraph") {
				continue
			}
			id, label := parseSubgraphDecl(strings.TrimSpace(st[len("subgraph"):]))
			parent := -1
			if len(stack) > 0 {
				parent = stack[len(stack)-1]
			}
			g.groups = append(g.groups, group{id: id, label: label, parent: parent})
			stack = append(stack, len(g.groups)-1)
			g.curGroup = stack[len(stack)-1]
			continue
		case "end":
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			g.curGroup = -1
			if len(stack) > 0 {
				g.curGroup = stack[len(stack)-1]
			}
			continue
		case "classdef", "class", "style", "linkstyle", "click", "direction":
			continue
		}
		parseStatement(st, g)
		if g.overCap {
			return nil
		}
	}
	if len(g.nodes) == 0 {
		return nil
	}
	return g
}

// firstField returns the first whitespace-delimited field, or "".
func firstField(s string) string {
	if fields := strings.Fields(s); len(fields) > 0 {
		return fields[0]
	}
	return ""
}

// parseSubgraphDecl reads a subgraph declaration into its id and label:
// `"label"` uses the label for both, `ID[label]` splits them, and
// anything else repeats the text.
func parseSubgraphDecl(rest string) (string, string) {
	if q, ok := strings.CutPrefix(rest, "\""); ok {
		if label, _, found := strings.Cut(q, "\""); found {
			return label, decodeHTMLEntities(label)
		}
	}
	if open := strings.Index(rest, "["); open >= 0 {
		id := strings.TrimSpace(rest[:open])
		label := cleanLabel(strings.TrimSpace(strings.TrimRight(rest[open+1:], "]")))
		if id != "" && label != "" {
			return id, label
		}
	}
	return rest, rest
}

// parseStatement reads one `a --> b` statement, including link chains
// and `&` node groups, and appends its edges.
func parseStatement(st string, g *graph) {
	chars := []rune(st)
	prev, i, ok := parseNodeGroup(chars, 0, g)
	if !ok {
		return
	}
	for {
		i = skipSpaces(chars, i)
		if i >= len(chars) {
			return
		}
		left, right, line, label, ni, ok := parseLink(chars, i)
		if !ok {
			return
		}
		i = skipSpaces(chars, ni)
		next, ni, ok := parseNodeGroup(chars, i, g)
		if !ok {
			return
		}
		i = ni
		for _, f := range prev {
			for _, t := range next {
				if len(g.edges) >= maxEdges {
					g.overCap = true
					return
				}
				from, to, headTo, headFrom := f, t, right, left
				if left == headArrow && right != headArrow {
					from, to, headTo, headFrom = t, f, headArrow, right
				}
				g.edges = append(g.edges, edge{
					from: from, to: to, label: label,
					headTo: headTo, headFrom: headFrom, line: line,
				})
			}
		}
		prev = next
	}
}

// parseNodeGroup reads one node or an `a & b` group of them.
func parseNodeGroup(chars []rune, start int, g *graph) ([]int, int, bool) {
	first, i, ok := parseNode(chars, start, g)
	if !ok {
		return nil, 0, false
	}
	group := []int{first}
	for {
		j := skipSpaces(chars, i)
		if j >= len(chars) || chars[j] != '&' {
			break
		}
		next, k, ok := parseNode(chars, j+1, g)
		if !ok {
			return nil, 0, false
		}
		group = append(group, next)
		i = k
	}
	return group, i, true
}

// parseNode reads one node reference with its optional bracketed label.
func parseNode(chars []rune, start int, g *graph) (int, int, bool) {
	i := skipSpaces(chars, start)
	idStart := i
	for i < len(chars) && isIDChar(chars[i]) {
		i++
	}
	if i == idStart {
		return 0, 0, false
	}
	id := string(chars[idStart:i])

	sh := shapeRect
	var label *string
	after := i
	if i < len(chars) {
		switch chars[i] {
		case '[':
			switch {
			case i+1 < len(chars) && chars[i+1] == '[':
				sh, label, after = readShape(chars, i+2, "]]", shapeRect)
			case i+1 < len(chars) && chars[i+1] == '(':
				sh, label, after = readShape(chars, i+2, ")]", shapeRound)
			default:
				sh, label, after = readShape(chars, i+1, "]", shapeRect)
			}
		case '(':
			switch {
			case i+1 < len(chars) && chars[i+1] == '(':
				sh, label, after = readShape(chars, i+2, "))", shapeRound)
			case i+1 < len(chars) && chars[i+1] == '[':
				sh, label, after = readShape(chars, i+2, "])", shapeRound)
			default:
				sh, label, after = readShape(chars, i+1, ")", shapeRound)
			}
		case '{':
			if i+1 < len(chars) && chars[i+1] == '{' {
				sh, label, after = readShape(chars, i+2, "}}", shapeDiamond)
			} else {
				sh, label, after = readShape(chars, i+1, "}", shapeDiamond)
			}
		case '>':
			sh, label, after = readShape(chars, i+1, "]", shapeRect)
		}
	}
	idx := g.nodeIndex(id, label, sh)
	if idx < 0 {
		return 0, 0, false
	}
	return idx, after, true
}

// readShape reads a bracketed label up to its closer. A quoted label
// keeps its inner brackets.
func readShape(chars []rune, start int, closer string, sh shape) (shape, *string, int) {
	closerRunes := []rune(closer)
	quoted := false
	for j := start; j < len(chars); j++ {
		if chars[j] == ' ' || chars[j] == '\t' {
			continue
		}
		quoted = chars[j] == '"'
		break
	}
	var text strings.Builder
	inQuotes := false
	for i := start; i < len(chars); i++ {
		c := chars[i]
		if quoted && c == '"' {
			inQuotes = !inQuotes
			text.WriteRune(c)
			continue
		}
		if !inQuotes && startsWithRunes(chars[i:], closerRunes) {
			label := cleanLabel(text.String())
			return sh, &label, i + len(closerRunes)
		}
		text.WriteRune(c)
	}
	label := cleanLabel(text.String())
	return sh, &label, len(chars)
}

// startsWithRunes reports whether want is a prefix of chars.
func startsWithRunes(chars, want []rune) bool {
	if len(chars) < len(want) {
		return false
	}
	for i, r := range want {
		if chars[i] != r {
			return false
		}
	}
	return true
}

// cleanLabel normalizes a bracketed label: it drops markup, unwraps
// quotes, strips markdown inside a backtick wrapper, and resolves
// entities last so `&lt;b&gt;` survives as a literal `<b>`.
func cleanLabel(raw string) string {
	stripped := stripHTMLTags(strings.TrimSpace(raw))
	trimmed := strings.TrimSpace(stripped)
	unquoted := trimQuotes(trimmed)
	text := unquoted
	if inner, ok := cutBoth(unquoted, "`", "`"); ok {
		text = stripMarkdown(strings.TrimSpace(inner))
	}
	return decodeHTMLEntities(text)
}

func trimQuotes(s string) string {
	if inner, ok := cutBoth(s, "\"", "\""); ok {
		return strings.TrimSpace(inner)
	}
	if inner, ok := cutBoth(s, "'", "'"); ok {
		return strings.TrimSpace(inner)
	}
	return s
}

// cutBoth strips prefix and suffix when both are present.
func cutBoth(s, prefix, suffix string) (string, bool) {
	inner, ok := strings.CutPrefix(s, prefix)
	if !ok {
		return s, false
	}
	inner, ok = strings.CutSuffix(inner, suffix)
	if !ok {
		return s, false
	}
	return inner, true
}

// parseLink reads one link operator with its optional label, returning
// the heads on each end, the stroke, the label, and the next index.
func parseLink(chars []rune, start int) (head, head, lineKind, string, int, bool) {
	i := skipSpaces(chars, start)
	left := headNone
	if i < len(chars) && (chars[i] == 'o' || chars[i] == 'x') &&
		i+1 < len(chars) && (chars[i+1] == '-' || chars[i+1] == '.' || chars[i+1] == '=') {
		if chars[i] == 'o' {
			left = headCircle
		} else {
			left = headCross
		}
		i++
	}
	opStart := i
	for i < len(chars) && isLinkChar(chars[i]) {
		i++
	}
	if i == opStart {
		return headNone, headNone, lineSolid, "", 0, false
	}
	op1 := string(chars[opStart:i])
	if left == headNone && strings.HasPrefix(op1, "<") {
		left = headArrow
	}
	line := lineKindOf(op1)
	right := headNone
	if strings.Contains(op1, ">") {
		right = headArrow
	}
	if right == headNone {
		if h, ni, ok := trailingHead(chars, i); ok {
			right = h
			i = ni
		}
	}
	if i < len(chars) && chars[i] == '|' {
		i++
		labelStart := i
		for i < len(chars) && chars[i] != '|' {
			i++
		}
		label := cleanLabel(string(chars[labelStart:i]))
		if i < len(chars) && chars[i] == '|' {
			i++
		}
		return left, right, line, label, i, true
	}
	if right == headNone {
		textStart := skipSpaces(chars, i)
		j := textStart
		for j < len(chars) && !isLinkChar(chars[j]) {
			j++
		}
		if j < len(chars) && j > textStart &&
			(chars[j] == '-' || chars[j] == '.' || chars[j] == '=' || chars[j] == '>') {
			text := string(chars[textStart:j])
			op2Start := j
			for j < len(chars) && isLinkChar(chars[j]) {
				j++
			}
			op2 := string(chars[op2Start:j])
			switch {
			case strings.Contains(op2, ">"):
				right = headArrow
			default:
				if h, nj, ok := trailingHead(chars, j); ok {
					j = nj
					right = h
				}
			}
			if line == lineSolid {
				line = lineKindOf(op2)
			}
			return left, right, line, cleanLabel(text), j, true
		}
	}
	return left, right, line, "", i, true
}

// lineKindOf names the stroke an operator declares.
func lineKindOf(op string) lineKind {
	switch {
	case strings.Contains(op, "="):
		return lineThick
	case strings.Contains(op, "."):
		return lineDotted
	default:
		return lineSolid
	}
}

// trailingHead reads a head glyph that ends an operator, which needs a
// delimiter after it so the letter in `no exit` is not read as one.
func trailingHead(chars []rune, i int) (head, int, bool) {
	var h head
	switch {
	case i < len(chars) && chars[i] == 'o':
		h = headCircle
	case i < len(chars) && chars[i] == 'x':
		h = headCross
	default:
		return headNone, i, false
	}
	if i+1 == len(chars) {
		return h, i + 1, true
	}
	switch chars[i+1] {
	case ' ', '\t', '|', '&', ';':
		return h, i + 1, true
	}
	return headNone, i, false
}
