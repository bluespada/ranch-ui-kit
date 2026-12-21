package mermaid

// placeTD lays out the top-down reading direction: nodes stack in ranks
// top to bottom, edges between adjacent ranks take a bus row when they
// jog, and edges that skip a rank take a lane on the right.
func placeTD(ranks []int, maxRank int, byRank [][]int, sizes *nodeSizes, g *graph, spots []placed) routePlan {
	centers := assignPositions(byRank, sizes.layW, gapX, g.edges, ranks)

	edgeBus := make([]int, len(g.edges))
	busTracks := make([]int, maxRank+1)
	for r := 0; r < maxRank; r++ {
		spans := busSpansTD(g, ranks, centers, r, false)
		if len(spans) == 0 {
			continue
		}
		assigned, count := assignTracks(spans)
		for _, a := range assigned {
			edgeBus[a.idx] = a.slot
		}
		busTracks[r] = count
	}

	rankH := make([]int, len(byRank))
	for r, row := range byRank {
		h := 0
		for _, i := range row {
			h = max(h, sizes.boxH[i]+sizes.extraH[i])
		}
		if h == 0 {
			h = 3
		}
		rankH[r] = h
	}
	rankY := make([]int, maxRank+1)
	for r := 1; r <= maxRank; r++ {
		gap := max(gapY, busTracks[r-1]+1)
		rankY[r] = rankY[r-1] + rankH[r-1] + gap
	}
	canvasH := rankY[maxRank] + rankH[maxRank]
	bandEnd := make([]int, 0, maxRank+1)
	for r := 0; r <= maxRank; r++ {
		bandEnd = append(bandEnd, rankY[r]+rankH[r])
	}

	diagramW := 1
	for r, row := range byRank {
		for _, idx := range row {
			w, h := sizes.boxW[idx], sizes.boxH[idx]
			cx, extra := centers[idx], sizes.extraH[idx]
			x := max(cx-w/2, 0)
			y := rankY[r] + (rankH[r]-h-extra)/2
			spots[idx] = placed{x: x, y: y, w: w, h: h, cx: cx, cy: y + h/2, rank: r}
			diagramW = max(diagramW, x+w)
			if extra > 0 && sizes.selfLabelW[idx] > 0 {
				diagramW = max(diagramW, x+w+2+sizes.selfLabelW[idx])
			}
		}
	}
	contentW := diagramW
	for _, e := range g.edges {
		if e.from == e.to || e.label == "" {
			continue
		}
		lw := min(labelWidth(e.label), maxLabel)
		if ranks[e.to] == ranks[e.from]+1 {
			contentW = max(contentW, spots[e.to].cx+2+lw)
			continue
		}
		contentW = max(contentW, diagramW+lw+1)
	}

	edgeLane := make([]int, len(g.edges))
	lanes := laneSpans(g, ranks, spots, true)
	canvasW, laneBase := contentW, 0
	if len(lanes) > 0 {
		assigned, count := assignTracks(lanes)
		for _, a := range assigned {
			edgeLane[a.idx] = a.slot
		}
		canvasW = contentW + 1 + count
		laneBase = contentW + 1
	}
	return routePlan{
		canvasW: canvasW, canvasH: canvasH, bandEnd: bandEnd,
		edgeBus: edgeBus, laneBase: laneBase, edgeLane: edgeLane,
	}
}

// placeLR lays out the left-to-right reading direction: nodes stack in
// columns, the gap between columns widens for edge labels, and edges
// that skip a rank take a lane under the diagram.
func placeLR(ranks []int, maxRank int, byRank [][]int, sizes *nodeSizes, g *graph, spots []placed) routePlan {
	colW := make([]int, len(byRank))
	for r, row := range byRank {
		w := 0
		for _, i := range row {
			w = max(w, sizes.boxW[i])
		}
		colW[r] = w
	}
	maxLabelW := 0
	for _, e := range g.edges {
		self := e.from == e.to
		if !self && ranks[e.to] != ranks[e.from]+1 {
			continue
		}
		if e.label != "" {
			maxLabelW = max(maxLabelW, min(labelWidth(e.label), maxLabel))
		}
	}
	baseGap := max(gapX+1, maxLabelW+3)

	centers := assignPositions(byRank, sizes.layH, 1, g.edges, ranks)

	edgeBus := make([]int, len(g.edges))
	busTracks := make([]int, maxRank+1)
	for r := 0; r < maxRank; r++ {
		spans := busSpansTD(g, ranks, centers, r, true)
		if len(spans) == 0 {
			continue
		}
		assigned, count := assignTracks(spans)
		for _, a := range assigned {
			edgeBus[a.idx] = a.slot
		}
		busTracks[r] = count
	}

	rankX := make([]int, maxRank+1)
	for r := 1; r <= maxRank; r++ {
		gap := max(baseGap, busTracks[r-1]+1)
		rankX[r] = rankX[r-1] + colW[r-1] + gap
	}
	extraRight := 0
	for _, i := range byRank[maxRank] {
		if sizes.extraH[i] > 0 && sizes.selfLabelW[i] > 0 {
			extraRight = max(extraRight, 2+sizes.selfLabelW[i])
		}
	}
	canvasW := rankX[maxRank] + colW[maxRank] + extraRight
	bandEnd := make([]int, 0, maxRank+1)
	for r := 0; r <= maxRank; r++ {
		bandEnd = append(bandEnd, rankX[r]+colW[r])
	}

	diagramH := 1
	for r, row := range byRank {
		x := rankX[r]
		for _, idx := range row {
			w, h := sizes.boxW[idx], sizes.boxH[idx]
			cy, extra := centers[idx], sizes.extraH[idx]
			y := max(cy-(h+extra)/2, 0)
			spots[idx] = placed{x: x, y: y, w: w, h: h, cx: x + w/2, cy: cy, rank: r}
			diagramH = max(diagramH, y+h+extra)
		}
	}

	edgeLane := make([]int, len(g.edges))
	lanes := laneSpans(g, ranks, spots, false)
	canvasH, laneBase := diagramH, 0
	if len(lanes) > 0 {
		assigned, count := assignTracks(lanes)
		for _, a := range assigned {
			edgeLane[a.idx] = a.slot
		}
		canvasH = diagramH + 1 + count
		laneBase = diagramH + 1
	}
	return routePlan{
		canvasW: canvasW, canvasH: canvasH, bandEnd: bandEnd,
		edgeBus: edgeBus, laneBase: laneBase, edgeLane: edgeLane,
	}
}

// drawBox draws one node box: its corners, its borders, and its centred
// label lines. The whole box counts as occupied, so an edge never draws
// through it.
func drawBox(c *canvas, p *placed, lines []string, sh shape) {
	x, y, w, h := p.x, p.y, p.w, p.h
	right, bottom := x+w-1, y+h-1
	tl, tr, bl, br := '┌', '┐', '└', '┘'
	if sh == shapeRound || sh == shapeDiamond {
		tl, tr, bl, br = '╭', '╮', '╰', '╯'
	}
	c.set(x, y, tl, clsBorder)
	c.set(right, y, tr, clsBorder)
	c.set(x, bottom, bl, clsBorder)
	c.set(right, bottom, br, clsBorder)
	for cx := x + 1; cx < right; cx++ {
		c.addBits(cx, y, lBit|rBit)
		c.addBits(cx, bottom, lBit|rBit)
	}
	for cy := y + 1; cy < bottom; cy++ {
		c.addBits(x, cy, uBit|dBit)
		c.addBits(right, cy, uBit|dBit)
	}
	for cy := y; cy <= bottom; cy++ {
		for cx := x; cx <= right; cx++ {
			if cx < 0 || cy < 0 || cx >= c.w || cy >= c.h {
				continue
			}
			c.occupied[c.idx(cx, cy)] = true
		}
	}
	inner := max(w-2*pad-2, 1)
	for li, line := range lines {
		row := y + 1 + li
		text := fitLabel(line, inner)
		cur := x + 1 + pad + max(inner-labelWidth(text), 0)/2
		for _, r := range text {
			cw := max(charWidth(r), 1)
			c.set(cur, row, r, clsText)
			for k := 1; k < cw; k++ {
				c.set(cur+k, row, cont, clsText)
			}
			cur += cw
		}
	}
}

// drawClassBox draws a compartmented box: the name centred in the first
// section, the rest left aligned, with a divider row between sections.
func drawClassBox(c *canvas, p *placed, sections [][]string) {
	drawBox(c, p, nil, shapeRect)
	inner := max(p.w-2*pad-2, 1)
	row := p.y + 1
	first := true
	for si, section := range sections {
		if len(section) == 0 {
			continue
		}
		if !first {
			c.set(p.x, row, '├', clsBorder)
			for x := p.x + 1; x < p.x+p.w-1; x++ {
				c.set(x, row, '─', clsBorder)
			}
			c.set(p.x+p.w-1, row, '┤', clsBorder)
			row++
		}
		first = false
		for _, line := range section {
			text := fitLabel(line, inner)
			tx := p.x + 1 + pad
			if si == 0 {
				tx += max(inner-labelWidth(text), 0) / 2
			}
			drawSeqText(c, text, tx, row, clsText)
			row++
		}
	}
}

// drawFrame draws a subgraph: a box with its label on the top border
// and the sub canvas centred inside.
func drawFrame(c *canvas, p *placed, title string, sub *canvas) {
	drawBox(c, p, nil, shapeRect)
	text := fitLabel(title, max(p.w-4, 0))
	drawSeqText(c, " "+text+" ", p.x+1, p.y, clsText)
	ox := p.x + 1 + (p.w-2-sub.w)/2
	oy := p.y + 1 + (p.h-2-sub.h)/2
	c.blit(sub, ox, oy)
}

// routeForward draws an edge between adjacent ranks in the top-down
// direction, jogging across one bus row when the centers differ.
func routeForward(c *canvas, from, to *placed, e *edge, bus int) {
	tx := to.cx
	bx := from.cx
	if abs(from.cx-tx) <= 1 {
		bx = tx
	}
	by := from.y + from.h - 1
	headRow := to.y - 1

	c.junction(bx, by, dBit)
	c.segV(bx, by, bus)
	if bx == tx {
		c.segV(bx, bus, headRow)
	} else {
		c.segH(bus, bx, tx)
		c.segV(tx, bus, headRow)
	}
	if e.headTo == headNone {
		c.addBits(tx, headRow, uBit)
	} else {
		c.set(tx, headRow, headGlyph(e.headTo, '▼'), clsEdge)
	}
	if e.headFrom != headNone {
		c.set(bx, by, headGlyph(e.headFrom, '▲'), clsEdge)
	}
	if e.label != "" {
		placeLabel(c, e.label, headRow, tx+1)
	}
}

// headGlyph names the glyph one edge end draws, defaulting to the arrow
// for the direction the router took.
func headGlyph(h head, arrow rune) rune {
	switch h {
	case headCircle:
		return 'o'
	case headCross:
		return '×'
	case headDiamondFill:
		return '◆'
	case headDiamondOpen:
		return '◇'
	case headTriangle:
		switch arrow {
		case '▼':
			return '▽'
		case '▲':
			return '△'
		case '◄':
			return '◁'
		case '▶':
			return '▷'
		}
	}
	return arrow
}

// routeSelf draws an edge from a box back to itself: out of the bottom,
// around a lane two rows below, and back up into the box.
func routeSelf(c *canvas, p *placed, e *edge) {
	bottom := p.y + p.h - 1
	exitX := p.cx + 1
	retX := p.x + p.w - 2
	if retX <= exitX || bottom+2 >= c.h {
		return
	}
	v, h, bl, br := '│', '─', '╰', '╯'
	switch e.line {
	case lineDotted:
		v, h, bl, br = '╎', '╌', '╰', '╯'
	case lineThick:
		v, h, bl, br = '┃', '━', '┗', '┛'
	}
	c.junction(exitX, bottom, dBit)
	c.set(exitX, bottom+1, v, clsEdge)
	c.set(exitX, bottom+2, bl, clsEdge)
	for x := exitX + 1; x < retX; x++ {
		c.set(x, bottom+2, h, clsEdge)
	}
	c.set(retX, bottom+2, br, clsEdge)
	c.set(retX, bottom+1, headGlyph(e.headTo, '▲'), clsEdge)
	if e.label != "" {
		placeLabel(c, e.label, bottom+1, p.x+p.w+1)
	}
}

// routeBack draws an edge that skips a rank in the top-down direction,
// leaving the right side of the diagram into its own lane column.
func routeBack(c *canvas, from, to *placed, e *edge, laneX int) {
	sx := from.x + from.w - 1
	sy := from.cy
	tx := to.x + to.w - 1
	tyc := to.cy

	c.junction(sx, sy, rBit)
	c.segH(sy, sx, laneX)
	c.segV(laneX, sy, tyc)
	c.segH(tyc, tx+1, laneX)

	if e.headTo == headNone {
		c.addBits(tx+1, tyc, rBit)
	} else {
		c.set(tx+1, tyc, headGlyph(e.headTo, '◄'), clsEdge)
	}
	if e.headFrom != headNone {
		c.set(sx, sy, headGlyph(e.headFrom, '◄'), clsEdge)
	}
	if e.label != "" {
		placeLabel(c, e.label, max(tyc-1, 0), max(laneX-(labelWidth(e.label)+1), 0))
	}
}

// routeForwardLR draws an edge between adjacent ranks in the
// left-to-right direction.
func routeForwardLR(c *canvas, from, to *placed, e *edge, bus int) {
	rx := from.x + from.w - 1
	ry := from.cy
	ly := to.cy
	headCol := to.x - 1

	c.junction(rx, ry, rBit)
	c.segH(ry, rx, bus)
	if ry == ly {
		c.segH(ry, bus, headCol)
	} else {
		c.segV(bus, ry, ly)
		c.segH(ly, bus, headCol)
	}
	if e.headTo == headNone {
		c.addBits(headCol, ly, rBit)
	} else {
		c.set(headCol, ly, headGlyph(e.headTo, '▶'), clsEdge)
	}
	if e.headFrom != headNone {
		c.set(rx, ry, headGlyph(e.headFrom, '◄'), clsEdge)
	}
	if e.label != "" {
		placeLabel(c, e.label, max(ly-1, 0), bus+1)
	}
}

// routeBackLR draws an edge that skips a rank in the left-to-right
// direction, dropping below the diagram into its own lane row.
func routeBackLR(c *canvas, from, to *placed, e *edge, laneY int) {
	sx := from.cx
	sy := from.y + from.h - 1
	tx := to.cx
	ty := to.y + to.h - 1

	c.junction(sx, sy, dBit)
	c.segV(sx, sy, laneY)
	c.segH(laneY, sx, tx)
	c.segV(tx, laneY, ty+1)

	if e.headTo == headNone {
		c.addBits(tx, ty+1, dBit)
	} else {
		c.set(tx, ty+1, headGlyph(e.headTo, '▲'), clsEdge)
	}
	if e.headFrom != headNone {
		c.set(sx, sy, headGlyph(e.headFrom, '▲'), clsEdge)
	}
	if e.label != "" {
		placeLabel(c, e.label, max(laneY-1, 0), (sx+tx)/2)
	}
}

// placeLabel writes an edge label on a row, stopping at the first cell
// that already holds something so a label never overwrites a drawing.
func placeLabel(c *canvas, label string, row, startX int) {
	if row < 0 || row >= c.h {
		return
	}
	text := fitLabel(label, maxLabel)
	x := startX
	for _, r := range text {
		cw := max(charWidth(r), 1)
		if x+cw > c.w {
			break
		}
		blocked := false
		for k := 0; k < cw; k++ {
			if x+k < 0 || x+k >= c.w {
				blocked = true
				break
			}
			i := c.idx(x+k, row)
			if c.ch[i] != ' ' || c.mask[i] != 0 || c.occupied[i] {
				blocked = true
				break
			}
		}
		if blocked {
			break
		}
		c.set(x, row, r, clsEdgeLabel)
		for k := 1; k < cw; k++ {
			c.set(x+k, row, cont, clsEdgeLabel)
		}
		x += cw
	}
}
