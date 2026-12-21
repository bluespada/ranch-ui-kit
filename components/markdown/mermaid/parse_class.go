package mermaid

import (
	"strings"
	"unicode/utf8"
)

// classOp is one class or ER relation operator.
type classOp struct {
	op       string
	headFrom head
	headTo   head
	line     lineKind
}

// classOps lists the class-diagram relations, longest first so a
// compound operator wins over its prefix.
var classOps = []classOp{
	{"<|--", headTriangle, headNone, lineSolid},
	{"--|>", headNone, headTriangle, lineSolid},
	{"<|..", headTriangle, headNone, lineDotted},
	{"..|>", headNone, headTriangle, lineDotted},
	{"*--", headDiamondFill, headNone, lineSolid},
	{"--*", headNone, headDiamondFill, lineSolid},
	{"o--", headDiamondOpen, headNone, lineSolid},
	{"--o", headNone, headDiamondOpen, lineSolid},
	{"<--", headArrow, headNone, lineSolid},
	{"-->", headNone, headArrow, lineSolid},
	{"<..", headArrow, headNone, lineDotted},
	{"..>", headNone, headArrow, lineDotted},
	{"--", headNone, headNone, lineSolid},
	{"..", headNone, headNone, lineDotted},
}

// classInfo carries what a box shows besides its name: a stereotype
// annotation, attribute rows, and method rows.
type classInfo struct {
	annotation string
	attrs      []string
	methods    []string
}

// parseClass parses a classDiagram block, reporting the box contents
// alongside the graph.
func parseClass(src string) (*graph, []classInfo) {
	statements := allStatements(src)
	if len(statements) == 0 {
		return nil, nil
	}
	if !strings.HasPrefix(strings.ToLower(firstField(statements[0])), "classdiagram") {
		return nil, nil
	}
	g := newGraph(dirDown)
	var infos []classInfo
	curClass := -1
	for _, st := range statements[1:] {
		if curClass >= 0 {
			if st == "}" {
				curClass = -1
			} else if curClass < len(infos) {
				pushMember(&infos[curClass], st)
			}
			continue
		}
		switch strings.ToLower(firstField(st)) {
		case "direction":
			g.dir = dirOfField(st)
			continue
		case "note", "callback", "click", "link", "style", "cssclass", "classdef", "namespace", "}":
			continue
		case "class":
			rest := strings.TrimSpace(st[len("class"):])
			name := rest
			open := false
			if trimmed, ok := strings.CutSuffix(rest, "{"); ok {
				name, open = strings.TrimSpace(trimmed), true
			}
			if name == "" || hasSpace(name) {
				return nil, nil
			}
			idx := g.nodeIndex(name, nil, shapeRect)
			if idx < 0 {
				return nil, nil
			}
			syncInfos(g, &infos)
			if open {
				curClass = idx
			}
			continue
		}
		if ann, ok := strings.CutPrefix(st, "<<"); ok {
			value, rest, found := strings.Cut(ann, ">>")
			if !found {
				return nil, nil
			}
			name := strings.TrimSpace(rest)
			if name == "" || hasSpace(name) {
				return nil, nil
			}
			idx := g.nodeIndex(name, nil, shapeRect)
			if idx < 0 {
				return nil, nil
			}
			syncInfos(g, &infos)
			infos[idx].annotation = strings.TrimSpace(value)
			continue
		}
		if rel, ok := parseClassRelation(st); ok {
			f := g.nodeIndex(rel.from, nil, shapeRect)
			syncInfos(g, &infos)
			t := g.nodeIndex(rel.to, nil, shapeRect)
			syncInfos(g, &infos)
			if f < 0 || t < 0 || len(g.edges) >= maxEdges {
				return nil, nil
			}
			g.edges = append(g.edges, edge{
				from: f, to: t, label: rel.label,
				headTo: rel.headTo, headFrom: rel.headFrom, line: rel.line,
			})
			continue
		}
		if id, member, ok := strings.Cut(st, ":"); ok {
			id = strings.TrimSpace(id)
			member = strings.TrimSpace(member)
			if id == "" || hasSpace(id) || member == "" {
				return nil, nil
			}
			idx := g.nodeIndex(id, nil, shapeRect)
			if idx < 0 {
				return nil, nil
			}
			syncInfos(g, &infos)
			pushMember(&infos[idx], member)
			continue
		}
		return nil, nil
	}
	if len(g.nodes) == 0 {
		return nil, nil
	}
	syncInfos(g, &infos)
	return g, infos
}

// syncInfos grows the box contents to match the node count.
func syncInfos(g *graph, infos *[]classInfo) {
	for len(*infos) < len(g.nodes) {
		*infos = append(*infos, classInfo{})
	}
}

// pushMember adds one member row, capping the list with an ellipsis row
// so a long class does not grow its box without bound.
func pushMember(info *classInfo, raw string) {
	if ann, ok := strings.CutPrefix(raw, "<<"); ok {
		if value, _, found := strings.Cut(ann, ">>"); found {
			info.annotation = strings.TrimSpace(value)
		}
		return
	}
	member := decodeHTMLEntities(displayGenerics(strings.TrimSpace(raw)))
	list := &info.attrs
	if strings.Contains(member, "(") {
		list = &info.methods
	}
	switch {
	case len(*list) < maxMembers:
		*list = append(*list, member)
	case len(*list) == maxMembers:
		*list = append(*list, "\u2026")
	}
}

// displayGenerics rewrites the `~T~` generic marker a class member uses
// into angle brackets.
func displayGenerics(s string) string {
	var out strings.Builder
	open := false
	for _, r := range s {
		if r == '~' {
			if open {
				out.WriteRune('>')
			} else {
				out.WriteRune('<')
			}
			open = !open
			continue
		}
		out.WriteRune(r)
	}
	return out.String()
}

// classRelation is one parsed relation statement.
type classRelation struct {
	from     string
	to       string
	headFrom head
	headTo   head
	line     lineKind
	label    string
}

// parseClassRelation reads `A <|-- B : label`, including the optional
// cardinality strings an ER diagram uses.
func parseClassRelation(st string) (classRelation, bool) {
	chars := []rune(st)
	pos, op := -1, classOp{}
scan:
	for i := 0; i < len(chars); i++ {
		rest := string(chars[i:])
		for _, candidate := range classOps {
			if !strings.HasPrefix(rest, candidate.op) {
				continue
			}
			if strings.HasPrefix(candidate.op, "o") && i > 0 && isIDChar(chars[i-1]) {
				continue
			}
			if strings.HasSuffix(candidate.op, "o") {
				j := i + utf8.RuneCountInString(candidate.op)
				if j < len(chars) && isIDChar(chars[j]) {
					continue
				}
			}
			pos, op = i, candidate
			break scan
		}
	}
	if pos < 0 {
		return classRelation{}, false
	}
	bytePos := byteAtRune(st, pos)
	lhs := strings.TrimSpace(st[:bytePos])
	rhs := strings.TrimSpace(st[bytePos+len(op.op):])

	lhs, cardFrom := stripCardinalitySuffix(lhs)
	rhs, cardTo := stripCardinalityPrefix(rhs)
	toID := rhs
	relLabel := ""
	if t, l, ok := strings.Cut(rhs, ":"); ok {
		toID = strings.TrimSpace(t)
		relLabel = decodeHTMLEntities(strings.TrimSpace(l))
	}
	if lhs == "" || toID == "" || hasSpace(lhs) || hasSpace(toID) {
		return classRelation{}, false
	}
	var parts []string
	for _, p := range []string{cardFrom, relLabel, cardTo} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return classRelation{
		from: lhs, to: toID, headFrom: op.headFrom, headTo: op.headTo,
		line: op.line, label: strings.Join(parts, " "),
	}, true
}

// byteAtRune maps a rune index to its byte offset, or the string length
// past the end.
func byteAtRune(s string, runeIdx int) int {
	n := 0
	for i := range s {
		if n == runeIdx {
			return i
		}
		n++
	}
	return len(s)
}

// stripCardinalitySuffix peels a trailing `"0..1"` cardinality off a
// class or entity name.
func stripCardinalitySuffix(s string) (string, string) {
	t := strings.TrimRight(s, " \t")
	rest, ok := strings.CutSuffix(t, "\"")
	if !ok {
		return t, ""
	}
	q := strings.LastIndex(rest, "\"")
	if q < 0 {
		return t, ""
	}
	return strings.TrimRight(rest[:q], " \t"), rest[q+1:]
}

// stripCardinalityPrefix peels a leading `"1"` cardinality off a class
// or entity name.
func stripCardinalityPrefix(s string) (string, string) {
	t := strings.TrimLeft(s, " \t")
	rest, ok := strings.CutPrefix(t, "\"")
	if !ok {
		return t, ""
	}
	q := strings.Index(rest, "\"")
	if q < 0 {
		return t, ""
	}
	return strings.TrimLeft(rest[q+1:], " \t"), rest[:q]
}
