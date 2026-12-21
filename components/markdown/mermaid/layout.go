package mermaid

// placed is a box on the canvas: its corner, its size, and its center.
type placed struct {
	x, y, w, h int
	cx, cy     int
	rank       int
}

// nodeSizes carries the measured box and layout size of every node.
type nodeSizes struct {
	boxW, boxH []int
	layW, layH []int
	extraH     []int
	selfLabelW []int
}

// extraKind names what a layout node draws beyond a plain box.
type extraKind int

const (
	extraPlain extraKind = iota
	extraFrame
	extraCompartments
)

// nodeExtra is the drawn form of one layout node: a plain box, a frame
// wrapping a sub canvas, or a box with labelled compartments.
type nodeExtra struct {
	kind     extraKind
	frame    *canvas
	sections [][]string
}

// layoutFlowchart lays out a node and edge graph into art, flipping the
// finished canvas for the bottom-up and right-to-left directions.
func layoutFlowchart(g *graph, styles Styles, limit int) (Art, oversize) {
	extras := make([]nodeExtra, len(g.nodes))
	for i := range extras {
		extras[i] = nodeExtra{kind: extraPlain}
	}
	c, size := layoutCanvas(g, extras, limit)
	if size != sizeOK {
		return Art{}, size
	}
	switch g.dir {
	case dirUp:
		c.flipVertical()
	case dirLeft:
		c.flipHorizontal()
	}
	styled, plain := c.toLines(styles)
	return Art{Styled: styled, Plain: plain}, sizeOK
}

// layoutCanvas ranks, orders, places, and draws every node and edge,
// reporting the caps it hit rather than growing a canvas without bound.
func layoutCanvas(g *graph, extras []nodeExtra, limit int) (*canvas, oversize) {
	n := len(g.nodes)
	if n == 0 {
		return nil, oversizeCells
	}
	ranks := computeRanks(g)
	maxRank := 0
	for _, r := range ranks {
		maxRank = max(maxRank, r)
	}
	byRank := make([][]int, maxRank+1)
	for idx, r := range ranks {
		byRank[r] = append(byRank[r], idx)
	}
	orderRanks(byRank, g.edges, ranks)

	wrapped := make([][]string, n)
	for i, nd := range g.nodes {
		wrapped[i] = wrapLabel(nd.label, wrapWidth, maxLines)
	}
	boxW := make([]int, n)
	boxH := make([]int, n)
	for i := range g.nodes {
		switch extras[i].kind {
		case extraFrame:
			sub := extras[i].frame
			titleW := labelWidth(fitLabel(g.nodes[i].label, wrapWidth))
			boxW[i] = max(sub.w+2, titleW+4)
			boxH[i] = sub.h + 2
		case extraCompartments:
			inner := 1
			for _, section := range extras[i].sections {
				for _, line := range section {
					inner = max(inner, labelWidth(line))
				}
			}
			boxW[i] = inner + 2*pad + 2
			total, filled := 0, 0
			for _, section := range extras[i].sections {
				total += len(section)
				if len(section) > 0 {
					filled++
				}
			}
			boxH[i] = total + max(filled-1, 0) + 2
		default:
			inner := 1
			for _, line := range wrapped[i] {
				inner = max(inner, labelWidth(line))
			}
			boxW[i] = inner + 2*pad + 2
			boxH[i] = len(wrapped[i]) + 2
		}
	}

	extraH := make([]int, n)
	selfLabelW := make([]int, n)
	for _, e := range g.edges {
		if e.from != e.to {
			continue
		}
		extraH[e.from] = 2
		if e.label != "" {
			selfLabelW[e.from] = max(selfLabelW[e.from], min(labelWidth(e.label), maxLabel))
		}
	}
	for i := range boxW {
		if extraH[i] > 0 {
			boxW[i] = max(boxW[i], 7)
		}
	}
	layW := make([]int, n)
	layH := make([]int, n)
	for i := range boxW {
		layW[i] = boxW[i]
		if selfLabelW[i] > 0 {
			layW[i] += 2 * (selfLabelW[i] + 3)
		}
		layH[i] = boxH[i] + extraH[i]
	}
	sizes := nodeSizes{
		boxW: boxW, boxH: boxH, layW: layW, layH: layH,
		extraH: extraH, selfLabelW: selfLabelW,
	}

	placed_ := make([]placed, n)
	vertical := g.dir == dirDown || g.dir == dirUp
	var plan routePlan
	if vertical {
		plan = placeTD(ranks, maxRank, byRank, &sizes, g, placed_)
	} else {
		plan = placeLR(ranks, maxRank, byRank, &sizes, g, placed_)
	}

	if limit > 0 && plan.canvasW > limit {
		return nil, oversizeWidth
	}
	if plan.canvasW*plan.canvasH > maxCanvasCells {
		return nil, oversizeCells
	}

	c := newCanvas(plan.canvasW, plan.canvasH)
	for i, extra := range extras {
		p := placed_[i]
		switch extra.kind {
		case extraFrame:
			drawFrame(c, &p, g.nodes[i].label, extra.frame)
		case extraCompartments:
			drawClassBox(c, &p, extra.sections)
		default:
			drawBox(c, &p, wrapped[i], g.nodes[i].shape)
		}
	}
	for i, e := range g.edges {
		switch e.line {
		case lineDotted:
			c.curStyle = styDot
		case lineThick:
			c.curStyle = styThick
		default:
			c.curStyle = stySolid
		}
		if e.from == e.to {
			routeSelf(c, &placed_[e.from], &e)
			continue
		}
		from, to := &placed_[e.from], &placed_[e.to]
		adjacent := to.rank == from.rank+1
		band := plan.bandEnd[from.rank]
		bus := band + plan.edgeBus[i]
		lane := plan.laneBase + plan.edgeLane[i]
		switch {
		case vertical && adjacent:
			routeForward(c, from, to, &e, bus)
		case vertical:
			routeBack(c, from, to, &e, lane)
		case adjacent:
			routeForwardLR(c, from, to, &e, bus)
		default:
			routeBackLR(c, from, to, &e, lane)
		}
	}
	c.finalizeMask()
	return c, sizeOK
}

// routePlan carries the canvas size and the bus, lane, and band
// coordinates the edge router reads.
type routePlan struct {
	canvasW, canvasH int
	bandEnd          []int
	edgeBus          []int
	laneBase         int
	edgeLane         []int
}

// span is one edge track request: the range it crosses plus the nodes it
// connects and its index in the edge list.
type span struct {
	start, end int
	from, to   int
	idx        int
}

// busSpansTD lists the edges between rank r and r+1 that jog, which
// makes them need their own bus row.
func busSpansTD(g *graph, ranks, centers []int, r int, exact bool) []span {
	var out []span
	for i, e := range g.edges {
		if e.from == e.to {
			continue
		}
		if e.from >= len(centers) || e.to >= len(centers) ||
			e.from >= len(ranks) || e.to >= len(ranks) {
			continue
		}
		cf, ct := centers[e.from], centers[e.to]
		jogs := abs(cf-ct) > 1
		if exact {
			jogs = cf != ct
		}
		if ranks[e.from] != r || ranks[e.to] != r+1 || !jogs {
			continue
		}
		out = append(out, span{start: min(cf, ct), end: max(cf, ct), from: e.from, to: e.to, idx: i})
	}
	return out
}

// laneSpans lists the edges that skip a rank, which makes them need a
// lane beside the diagram.
func laneSpans(g *graph, ranks []int, placed_ []placed, vertical bool) []span {
	var out []span
	for i, e := range g.edges {
		if e.from == e.to || e.from >= len(ranks) || e.to >= len(ranks) {
			continue
		}
		if ranks[e.to] == ranks[e.from]+1 {
			continue
		}
		pf, pt := placed_[e.from], placed_[e.to]
		a, b := pf.cy, pt.cy
		if !vertical {
			a, b = pf.cx, pt.cx
		}
		out = append(out, span{start: min(a, b), end: max(a, b), from: e.from, to: e.to, idx: i})
	}
	return out
}

// assignTracks packs overlapping spans into tracks: two spans share one
// when they do not overlap horizontally, or when they touch the same
// node.
func assignTracks(spans []span) ([]trackSlot, int) {
	sorted := append([]span(nil), spans...)
	stableSortSpans(sorted)
	var tracks [][]span
	out := make([]trackSlot, 0, len(sorted))
	for _, s := range sorted {
		slot := -1
		for ti, members := range tracks {
			compatible := true
			for _, m := range members {
				if !(m.end+2 <= s.start || s.end+2 <= m.start || m.from == s.from || m.to == s.to) {
					compatible = false
					break
				}
			}
			if compatible {
				slot = ti
				break
			}
		}
		if slot < 0 {
			tracks = append(tracks, nil)
			slot = len(tracks) - 1
		}
		tracks[slot] = append(tracks[slot], s)
		out = append(out, trackSlot{idx: s.idx, slot: slot})
	}
	return out, len(tracks)
}

// stableSortSpans orders spans by their whole tuple, so the track
// assignment is deterministic.
func stableSortSpans(spans []span) {
	for i := 1; i < len(spans); i++ {
		for j := i; j > 0 && lessSpan(spans[j], spans[j-1]); j-- {
			spans[j], spans[j-1] = spans[j-1], spans[j]
		}
	}
}

func lessSpan(a, b span) bool {
	switch {
	case a.start != b.start:
		return a.start < b.start
	case a.end != b.end:
		return a.end < b.end
	case a.from != b.from:
		return a.from < b.from
	case a.to != b.to:
		return a.to < b.to
	default:
		return a.idx < b.idx
	}
}
