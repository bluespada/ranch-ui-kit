package mermaid

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// seqHead is the marker a sequence message end draws.
type seqHead int

const (
	seqArrow seqHead = iota
	seqCross
)

// seqOp is one sequence message operator.
type seqOp struct {
	op     string
	dashed bool
	head   seqHead
}

// seqOps lists the message operators, longest first so a compound
// operator wins over its prefix, matching the arrow forms Mermaid
// documents.
var seqOps = []seqOp{
	{"-->>", true, seqArrow},
	{"->>", false, seqArrow},
	{"--x", true, seqCross},
	{"-x", false, seqCross},
	{"--)", true, seqArrow},
	{"-)", false, seqArrow},
	{"-->", true, seqArrow},
	{"->", false, seqArrow},
}

// anchorKind names where a note sits.
type anchorKind int

const (
	anchorOver anchorKind = iota
	anchorLeft
	anchorRight
)

// noteAnchor names the participants a note attaches to.
type noteAnchor struct {
	kind anchorKind
	a, b int
}

// seqItemKind names one sequence row.
type seqItemKind int

const (
	itemMessage seqItemKind = iota
	itemNote
	itemDivider
)

// seqItem is one row of a sequence diagram: a message, a note box, or
// an interaction divider.
type seqItem struct {
	kind    seqItemKind
	from    int
	to      int
	text    string
	hasText bool
	dashed  bool
	head    seqHead
	anchor  noteAnchor
}

// sequence is a parsed sequence diagram: the participants in declaration
// order plus the rows between them.
type sequence struct {
	labels []string
	index  map[string]int
	items  []seqItem
}

// participant returns the index for id, creating it when new. An
// existing participant takes the new label when one is given, and -1
// means the participant cap is reached.
func (s *sequence) participant(id string, label *string) int {
	if i, ok := s.index[id]; ok {
		if label != nil {
			s.labels[i] = *label
		}
		return i
	}
	if len(s.labels) >= maxNodes {
		return -1
	}
	s.index[id] = len(s.labels)
	text := id
	if label != nil {
		text = *label
	}
	s.labels = append(s.labels, text)
	return len(s.labels) - 1
}

// parseSequence parses a sequenceDiagram block, reporting nil for
// another diagram type or an unreadable statement.
func parseSequence(src string) *sequence {
	statements := allStatements(src)
	if len(statements) == 0 {
		return nil
	}
	if !strings.EqualFold(firstField(statements[0]), "sequencediagram") {
		return nil
	}
	seq := &sequence{index: map[string]int{}}
	autonumber := false
	msgCount := 0
	var blocks []bool
	push := func(it seqItem) bool {
		if len(seq.items) >= maxEdges {
			return false
		}
		seq.items = append(seq.items, it)
		return true
	}
	for _, st := range statements[1:] {
		first := firstField(st)
		switch strings.ToLower(first) {
		case "participant", "actor":
			rest := strings.TrimSpace(st[len(first):])
			if rest == "" {
				return nil
			}
			id, label := rest, ""
			hasLabel := false
			if head, tail, ok := strings.Cut(rest, " as "); ok {
				id, label, hasLabel = strings.TrimSpace(head), cleanLabel(tail), true
			}
			var labelPtr *string
			if hasLabel {
				labelPtr = &label
			}
			if seq.participant(id, labelPtr) < 0 {
				return nil
			}
		case "autonumber":
			autonumber = true
		case "activate", "deactivate", "create", "destroy", "title", "acctitle",
			"accdescr", "links", "link", "properties":
		case "note":
			rest := strings.TrimSpace(st[len(first):])
			text, anchor, ok := parseNoteAnchor(rest, seq)
			if !ok {
				return nil
			}
			if !push(seqItem{kind: itemNote, text: text, hasText: text != "", anchor: anchor}) {
				return nil
			}
		case "loop", "alt", "opt", "par", "critical", "break", "else", "and", "option":
			switch strings.ToLower(first) {
			case "else", "and", "option":
				if len(blocks) == 0 || !blocks[len(blocks)-1] {
					continue
				}
			default:
				blocks = append(blocks, true)
			}
			if !push(seqItem{kind: itemDivider, text: decodeHTMLEntities(st)}) {
				return nil
			}
		case "rect", "box":
			blocks = append(blocks, false)
		case "end":
			open := false
			if len(blocks) > 0 {
				open = blocks[len(blocks)-1]
				blocks = blocks[:len(blocks)-1]
			}
			if open && !push(seqItem{kind: itemDivider, text: "end"}) {
				return nil
			}
		default:
			from, to, text, dashed, head, ok := parseSeqMessage(st, seq)
			if !ok {
				return nil
			}
			if autonumber {
				msgCount++
				if text == "" {
					text = fmt.Sprintf("%d.", msgCount)
				} else {
					text = fmt.Sprintf("%d. %s", msgCount, text)
				}
			}
			if !push(seqItem{
				kind: itemMessage, from: from, to: to, text: text,
				hasText: text != "", dashed: dashed, head: head,
			}) {
				return nil
			}
		}
	}
	if len(seq.labels) == 0 {
		return nil
	}
	return seq
}

// parseNoteAnchor reads a note's anchor and text: `over A,B: text`,
// `left of A: text`, or `right of A: text`.
func parseNoteAnchor(rest string, seq *sequence) (string, noteAnchor, bool) {
	lower := strings.ToLower(rest)
	kind := anchorOver
	var idsAndText string
	switch {
	case strings.HasPrefix(lower, "over "):
		idsAndText = rest[len("over "):]
	case strings.HasPrefix(lower, "left of "):
		kind = anchorLeft
		idsAndText = rest[len("left of "):]
	case strings.HasPrefix(lower, "right of "):
		kind = anchorRight
		idsAndText = rest[len("right of "):]
	default:
		return "", noteAnchor{}, false
	}
	ids, text, ok := strings.Cut(idsAndText, ":")
	if !ok {
		return "", noteAnchor{}, false
	}
	text = decodeHTMLEntities(strings.TrimSpace(text))
	var parts []string
	for _, part := range strings.Split(ids, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	if len(parts) == 0 {
		return "", noteAnchor{}, false
	}
	a := seq.participant(parts[0], nil)
	if a < 0 {
		return "", noteAnchor{}, false
	}
	anchor := noteAnchor{kind: kind, a: a, b: a}
	if kind == anchorOver && len(parts) > 1 {
		b := seq.participant(parts[1], nil)
		if b < 0 {
			return "", noteAnchor{}, false
		}
		anchor.a, anchor.b = min(a, b), max(a, b)
	}
	return text, anchor, true
}

// parseSeqMessage reads one `A->>B: text` message. Activation markers
// after the arrow are decoration, so they are stripped.
func parseSeqMessage(st string, seq *sequence) (int, int, string, bool, seqHead, bool) {
	pos, op, found := -1, seqOp{}, false
	for i := 0; i < len(st) && !found; i++ {
		for _, cand := range seqOps {
			if strings.HasPrefix(st[i:], cand.op) {
				pos, op, found = i, cand, true
				break
			}
		}
	}
	if !found {
		return 0, 0, "", false, seqArrow, false
	}
	fromID := strings.TrimSpace(st[:pos])
	if fromID == "" {
		return 0, 0, "", false, seqArrow, false
	}
	rest := strings.TrimLeftFunc(st[pos+len(op.op):], unicode.IsSpace)
	rest = strings.TrimLeft(rest, "+-")
	toID := rest
	text := ""
	if to, t, ok := strings.Cut(rest, ":"); ok {
		toID, text = strings.TrimSpace(to), decodeHTMLEntities(strings.TrimSpace(t))
	} else {
		toID = strings.TrimSpace(rest)
	}
	if toID == "" {
		return 0, 0, "", false, seqArrow, false
	}
	from := seq.participant(fromID, nil)
	to := seq.participant(toID, nil)
	if from < 0 || to < 0 {
		return 0, 0, "", false, seqArrow, false
	}
	return from, to, text, op.dashed, op.head, true
}

// noteGeometry places one note box: over a span of participants it
// centres between them, and beside one it sits to that side.
func noteGeometry(xs []int, anchor noteAnchor, textW int) (int, int, bool) {
	switch anchor.kind {
	case anchorOver:
		if anchor.a >= len(xs) || anchor.b >= len(xs) {
			return 0, 0, false
		}
		xl, xr := xs[anchor.a], xs[anchor.b]
		center := (xl + xr) / 2
		w := max(xr-xl+5, textW+2*pad+2)
		return max(center-w/2, 0), w, true
	case anchorLeft:
		if anchor.a >= len(xs) {
			return 0, 0, false
		}
		w := textW + 2*pad + 2
		return max(xs[anchor.a]-(2+w-1), 0), w, true
	default:
		if anchor.a >= len(xs) {
			return 0, 0, false
		}
		return xs[anchor.a] + 2, textW + 2*pad + 2, true
	}
}

// layoutSequence draws a sequence diagram: a box per participant at the
// top and bottom, a lifeline between them, and one row per message,
// note, or divider.
func layoutSequence(seq *sequence, styles Styles, limit int) (Art, oversize) {
	n := len(seq.labels)
	labels := make([]string, n)
	boxW := make([]int, n)
	for i, label := range seq.labels {
		labels[i] = fitLabel(label, wrapWidth)
		boxW[i] = max(labelWidth(labels[i]), 1) + 2*pad + 2
	}
	const boxH = 3

	gaps := make([]int, max(n-1, 0))
	for i := 0; i+1 < n; i++ {
		gaps[i] = max(seqGap, ceilDiv(boxW[i], 2)+ceilDiv(boxW[i+1], 2)+1)
	}

	type request struct{ l, r, need int }
	var reqs []request
	for _, it := range seq.items {
		switch it.kind {
		case itemMessage:
			tw := 0
			if it.hasText {
				tw = labelWidth(it.text)
			}
			if it.from != it.to {
				reqs = append(reqs, request{min(it.from, it.to), max(it.from, it.to), max(tw+2, 4)})
			} else if it.from+1 < n {
				reqs = append(reqs, request{it.from, it.from + 1, 5 + tw + 2})
			}
		case itemNote:
			tw := labelWidth(it.text)
			switch it.anchor.kind {
			case anchorOver:
				if it.anchor.a < it.anchor.b {
					reqs = append(reqs, request{it.anchor.a, it.anchor.b, max(tw-1, 0)})
					break
				}
				half := ceilDiv(tw+4, 2) + 2
				if it.anchor.a > 0 {
					reqs = append(reqs, request{it.anchor.a - 1, it.anchor.a, half})
				}
				if it.anchor.a+1 < n {
					reqs = append(reqs, request{it.anchor.a, it.anchor.a + 1, half})
				}
			case anchorLeft:
				if it.anchor.a > 0 {
					reqs = append(reqs, request{it.anchor.a - 1, it.anchor.a, tw + 7})
				}
			case anchorRight:
				if it.anchor.a+1 < n {
					reqs = append(reqs, request{it.anchor.a, it.anchor.a + 1, tw + 7})
				}
			}
		}
	}
	sort.SliceStable(reqs, func(i, j int) bool { return reqs[i].r-reqs[i].l < reqs[j].r-reqs[j].l })
	for _, q := range reqs {
		if q.l < 0 || q.r > len(gaps) {
			continue
		}
		cur := 0
		for _, g := range gaps[q.l:q.r] {
			cur += g
		}
		if cur < q.need && q.r-1 >= 0 && q.r-1 < len(gaps) {
			gaps[q.r-1] += q.need - cur
		}
	}

	xs := make([]int, n)
	if n > 0 {
		xs[0] = boxW[0] / 2
	}
	for i := 1; i < n; i++ {
		xs[i] = xs[i-1] + gaps[i-1]
	}

	canvasW := 1
	if n > 0 {
		canvasW = xs[n-1] + ceilDiv(boxW[n-1], 2) + 1
	}
	textWidth := func(it seqItem) int {
		if !it.hasText {
			return 0
		}
		return labelWidth(it.text)
	}
	for _, it := range seq.items {
		switch {
		case it.kind == itemMessage && it.from == it.to:
			canvasW = max(canvasW, xs[it.from]+5+textWidth(it)+1)
		case it.kind == itemNote:
			if x, w, ok := noteGeometry(xs, it.anchor, labelWidth(it.text)); ok {
				canvasW = max(canvasW, x+w+1)
			}
		case it.kind == itemDivider:
			canvasW = max(canvasW, labelWidth(it.text)+4)
		}
	}

	rows := make([]int, 0, len(seq.items))
	y := boxH + 1
	for _, it := range seq.items {
		rows = append(rows, y)
		switch {
		case it.kind == itemMessage && it.from == it.to:
			y += 4
		case it.kind == itemMessage && it.hasText:
			y += 3
		case it.kind == itemMessage:
			y += 2
		case it.kind == itemNote:
			y += 4
		default:
			y += 2
		}
	}
	bottomTop := y
	canvasH := bottomTop + boxH

	if limit > 0 && canvasW > limit {
		return Art{}, oversizeWidth
	}
	if canvasW*canvasH > maxCanvasCells {
		return Art{}, oversizeCells
	}

	c := newCanvas(canvasW, canvasH)
	for i := 0; i < n; i++ {
		for _, by := range []int{0, bottomTop} {
			p := placed{
				x: max(xs[i]-boxW[i]/2, 0), y: by, w: boxW[i], h: boxH,
				cx: xs[i], cy: by + 1,
			}
			drawBox(c, &p, []string{labels[i]}, shapeRect)
		}
	}
	for i, it := range seq.items {
		if it.kind != itemNote {
			continue
		}
		x, w, ok := noteGeometry(xs, it.anchor, labelWidth(it.text))
		if !ok {
			continue
		}
		p := placed{x: x, y: rows[i], w: w, h: 3, cx: x + w/2, cy: rows[i] + 1}
		drawBox(c, &p, []string{it.text}, shapeRect)
	}
	for _, x := range xs {
		c.junction(x, boxH-1, dBit)
		c.segV(x, boxH, bottomTop-1)
		c.junction(x, bottomTop, uBit)
	}

	for i, it := range seq.items {
		r := rows[i]
		switch it.kind {
		case itemMessage:
			line := '─'
			if it.dashed {
				line = '╌'
			}
			if it.from == it.to {
				x := xs[it.from]
				c.junction(x, r, rBit)
				c.set(x+1, r, line, clsEdge)
				c.set(x+2, r, line, clsEdge)
				c.set(x+3, r, '╮', clsEdge)
				c.set(x+3, r+1, '│', clsEdge)
				headRune := '◄'
				if it.head == seqCross {
					headRune = '×'
				}
				c.set(x+1, r+2, headRune, clsEdge)
				c.set(x+2, r+2, line, clsEdge)
				c.set(x+3, r+2, '╯', clsEdge)
				if it.hasText {
					drawSeqText(c, it.text, x+5, r+1, clsText)
				}
				continue
			}
			x0, x1 := xs[it.from], xs[it.to]
			rightward := x1 > x0
			arrowRow := r
			if it.hasText {
				arrowRow = r + 1
			}
			lo, hi := min(x0, x1), max(x0, x1)
			junction := lBit
			if rightward {
				junction = rBit
			}
			c.junction(x0, arrowRow, junction)
			for x := lo + 1; x < hi; x++ {
				c.set(x, arrowRow, line, clsEdge)
			}
			headRune := '◄'
			switch {
			case it.head == seqCross:
				headRune = '×'
			case rightward:
				headRune = '▶'
			}
			headX := x1 + 1
			if rightward {
				headX = x1 - 1
			}
			c.set(headX, arrowRow, headRune, clsEdge)
			if it.hasText {
				span := hi - lo - 1
				text := fitLabel(it.text, max(span, 1))
				tx := lo + 1 + max(span-labelWidth(text), 0)/2
				drawSeqText(c, text, tx, r, clsText)
			}
		case itemNote:
		default:
			for x := 0; x < canvasW; x++ {
				c.set(x, r, '─', clsEdge)
			}
			text := fitLabel(it.text, max(canvasW-4, 0))
			drawSeqText(c, " "+text+" ", 2, r, clsEdgeLabel)
		}
	}

	c.finalizeMask()
	styled, plain := c.toLines(styles)
	return Art{Styled: styled, Plain: plain}, sizeOK
}
