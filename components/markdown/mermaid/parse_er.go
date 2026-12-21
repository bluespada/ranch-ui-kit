package mermaid

import (
	"strings"
	"unicode/utf8"
)

// parseER parses an erDiagram block into a graph plus box attributes.
func parseER(src string) (*graph, []classInfo) {
	statements := allStatements(src)
	if len(statements) == 0 {
		return nil, nil
	}
	if !strings.EqualFold(firstField(statements[0]), "erdiagram") {
		return nil, nil
	}
	g := newGraph(dirDown)
	var infos []classInfo
	curEntity := -1
	for _, st := range statements[1:] {
		if curEntity >= 0 {
			if st == "}" {
				curEntity = -1
			} else if curEntity < len(infos) {
				pushERAttribute(&infos[curEntity], st)
			}
			continue
		}
		if rel, labelPart, ok := splitERRelationship(st); ok {
			tokens := strings.Fields(rel)
			if len(tokens) != 3 {
				return nil, nil
			}
			cardL, cardR, line, ok := parseEROp(tokens[1])
			if !ok {
				return nil, nil
			}
			f := erEntity(g, &infos, tokens[0])
			t := erEntity(g, &infos, tokens[2])
			if f < 0 || t < 0 || len(g.edges) >= maxEdges {
				return nil, nil
			}
			var parts []string
			for _, p := range []string{cardL, cleanLabel(labelPart), cardR} {
				if p != "" {
					parts = append(parts, p)
				}
			}
			g.edges = append(g.edges, edge{
				from: f, to: t, label: strings.Join(parts, " "),
				headTo: headNone, headFrom: headNone, line: line,
			})
			continue
		}
		decl := st
		open := false
		if trimmed, ok := strings.CutSuffix(st, "{"); ok {
			decl, open = strings.TrimSpace(trimmed), true
		}
		if decl == "" || len(strings.Fields(decl)) != 1 {
			return nil, nil
		}
		idx := erEntity(g, &infos, decl)
		if idx < 0 {
			return nil, nil
		}
		if open {
			curEntity = idx
		}
	}
	if len(g.nodes) == 0 {
		return nil, nil
	}
	syncInfos(g, &infos)
	return g, infos
}

// erEntity resolves one entity reference, honouring the `ID[label]`
// form.
func erEntity(g *graph, infos *[]classInfo, token string) int {
	idx := -1
	if open := strings.Index(token, "["); open >= 0 {
		id := token[:open]
		label := cleanLabel(strings.TrimRight(token[open+1:], "]"))
		if id == "" || label == "" {
			return -1
		}
		idx = g.nodeLabel(id, label)
	} else {
		idx = g.nodeIndex(token, nil, shapeRect)
	}
	if idx < 0 {
		return -1
	}
	syncInfos(g, infos)
	return idx
}

// splitERRelationship splits a relationship statement into its operator
// clause and optional label, reporting false when no operator is there.
func splitERRelationship(st string) (string, string, bool) {
	rel := st
	label := ""
	if r, l, ok := strings.Cut(st, ":"); ok {
		rel, label = r, strings.TrimSpace(l)
	}
	for _, tok := range strings.Fields(rel) {
		if _, _, _, ok := parseEROp(tok); ok {
			return rel, label, true
		}
	}
	return "", "", false
}

// parseEROp reads one six-character ER operator, returning the
// cardinality text on each end.
func parseEROp(tok string) (string, string, lineKind, bool) {
	if len(tok) != 6 || !isASCII(tok) {
		return "", "", lineSolid, false
	}
	var line lineKind
	switch tok[2:4] {
	case "--":
		line = lineSolid
	case "..":
		line = lineDotted
	default:
		return "", "", lineSolid, false
	}
	left, okL := erCard(tok[0:2])
	right, okR := erCard(tok[4:6])
	if !okL || !okR {
		return "", "", lineSolid, false
	}
	return left, right, line, true
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// erCard names the cardinality one end of an ER operator declares.
func erCard(tok string) (string, bool) {
	switch tok {
	case "|o", "o|":
		return "0..1", true
	case "||":
		return "1", true
	case "}o", "o{":
		return "0..*", true
	case "}|", "|{":
		return "1..*", true
	}
	return "", false
}

// pushERAttribute adds one attribute row, keeping only the tokens before
// a quoted comment and capping the list like a class box.
func pushERAttribute(info *classInfo, raw string) {
	var parts []string
	for _, tok := range strings.Fields(raw) {
		if strings.HasPrefix(tok, "\"") {
			break
		}
		parts = append(parts, tok)
	}
	if len(parts) == 0 {
		return
	}
	line := decodeHTMLEntities(strings.Join(parts, " "))
	switch {
	case len(info.attrs) < maxMembers:
		info.attrs = append(info.attrs, line)
	case len(info.attrs) == maxMembers:
		info.attrs = append(info.attrs, "\u2026")
	}
}
