package mermaid

import "strings"

// parseState parses a stateDiagram block. It reports nil on an
// unreadable statement or once a cap is reached.
func parseState(src string) *graph {
	statements := allStatements(src)
	if len(statements) == 0 {
		return nil
	}
	if !strings.HasPrefix(strings.ToLower(firstField(statements[0])), "statediagram") {
		return nil
	}
	g := newGraph(dirDown)
	inNote := false
	for _, st := range statements[1:] {
		if inNote {
			if strings.EqualFold(st, "end note") {
				inNote = false
			}
			continue
		}
		switch strings.ToLower(firstField(st)) {
		case "direction":
			g.dir = dirOfField(st)
		case "note":
			if !strings.Contains(st, ":") {
				inNote = true
			}
		case "state":
			if !parseStateDecl(st, g) {
				return nil
			}
		case "classdef", "class", "hide", "scale", "}", "--":
		default:
			if strings.Contains(st, "-->") {
				if !parseTransition(st, g) {
					return nil
				}
			} else if !parseStateDesc(st, g) {
				return nil
			}
		}
		if g.overCap {
			return nil
		}
	}
	if len(g.nodes) == 0 {
		return nil
	}
	return g
}

// dirOfField reads the direction a `direction XX` statement declares.
func dirOfField(st string) dir {
	fields := strings.Fields(st)
	if len(fields) > 1 {
		switch strings.ToUpper(fields[1]) {
		case "LR":
			return dirRight
		case "RL":
			return dirLeft
		case "BT":
			return dirUp
		}
	}
	return dirDown
}

// parseStateDecl reads one state declaration: an alias, an id with an
// optional stereotype, or a bare id. It reports false only for a
// declaration it cannot read.
func parseStateDecl(st string, g *graph) bool {
	if len(st) < len("state") {
		return false
	}
	rest := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(st[len("state"):]), "{"))
	if rest == "" {
		return true
	}
	if q, ok := strings.CutPrefix(rest, "\""); ok {
		label, after, found := strings.Cut(q, "\"")
		if !found {
			return false
		}
		id := label
		if trimmed, ok := strings.CutPrefix(strings.TrimSpace(after), "as"); ok {
			id = strings.TrimSpace(trimmed)
		}
		return g.nodeLabel(id, decodeHTMLEntities(label)) >= 0
	}
	sh := shapeRound
	id := rest
	stereotyped := false
	if pos := strings.Index(rest, "<<"); pos >= 0 {
		stereo := trimRepeatedSuffix(strings.TrimSpace(rest[pos+2:]), ">>")
		if stereo == "choice" {
			sh = shapeDiamond
		}
		id = strings.TrimSpace(rest[:pos])
		stereotyped = true
	}
	if id == "" || hasSpace(id) {
		return false
	}
	var label *string
	if stereotyped {
		label = &id
	}
	return g.nodeIndex(id, label, sh) >= 0
}

// trimRepeatedSuffix removes every trailing copy of suffix.
func trimRepeatedSuffix(s, suffix string) string {
	for strings.HasSuffix(s, suffix) {
		s = strings.TrimSuffix(s, suffix)
	}
	return strings.TrimSpace(s)
}

// parseTransition reads a `-->` chain, reusing the previous target as
// the next source. It reports false on a chain it cannot read.
func parseTransition(st string, g *graph) bool {
	rest := st
	prev := -1
	for {
		lhs, rhs, found := strings.Cut(rest, "-->")
		if !found {
			break
		}
		fromID := strings.TrimSpace(strings.TrimRight(strings.TrimRight(lhs, " \t"), "-"))
		var from int
		switch {
		case prev >= 0:
			if fromID != "" {
				return false
			}
			from = prev
		default:
			if fromID == "" {
				return false
			}
			idx := stateEndpoint(g, fromID, true)
			if idx < 0 {
				return false
			}
			from = idx
		}
		toPart, tail := rhs, ""
		if head, after, ok := strings.Cut(rhs, "-->"); ok {
			toPart = head
			tail = "-->" + after
		}
		label := ""
		if t, l, ok := strings.Cut(toPart, ":"); ok {
			toPart = t
			label = decodeHTMLEntities(strings.TrimSpace(l))
		}
		toID := trimArrowParts(toPart, ">", "-")
		if toID == "" {
			return false
		}
		to := stateEndpoint(g, toID, false)
		if to < 0 {
			return false
		}
		if len(g.edges) >= maxEdges {
			g.overCap = true
			return true
		}
		g.edges = append(g.edges, edge{
			from: from, to: to, label: label,
			headTo: headArrow, headFrom: headNone, line: lineSolid,
		})
		prev = to
		rest = tail
	}
	return true
}

// trimArrowParts strips the arrow decoration around an endpoint.
func trimArrowParts(s, left, right string) string {
	out := strings.TrimSpace(s)
	out = strings.TrimLeft(out, left)
	out = strings.TrimSpace(out)
	out = strings.TrimRight(out, right)
	return strings.TrimSpace(out)
}

// stateEndpoint resolves an endpoint id, mapping the start and end
// markers onto their own round nodes.
func stateEndpoint(g *graph, id string, isSource bool) int {
	if id == "[*]" {
		key := "[*]end"
		if isSource {
			key = "[*]start"
		}
		label := "\u25cf"
		return g.nodeIndex(key, &label, shapeRound)
	}
	return g.nodeIndex(id, nil, shapeRound)
}

// parseStateDesc reads `id : description` or a bare id line.
func parseStateDesc(st string, g *graph) bool {
	if id, desc, ok := strings.Cut(st, ":"); ok {
		id = strings.TrimSpace(id)
		desc = strings.TrimSpace(desc)
		if id == "" || hasSpace(id) || desc == "" {
			return false
		}
		return g.nodeLabel(id, decodeHTMLEntities(desc)) >= 0
	}
	if hasSpace(st) {
		return false
	}
	return g.nodeIndex(st, nil, shapeRound) >= 0
}
