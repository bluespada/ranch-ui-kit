package mermaid

// item names one layout entry inside a scope: a node, or a subgraph
// that is laid out as a frame.
type item struct {
	group bool
	idx   int
}

// scopeEdge is one edge projected into the scope it is drawn in.
type scopeEdge struct {
	from item
	to   item
	edge int
}

// renderGrouped lays out a graph that declares subgraphs: every group
// becomes a frame around the sub canvas its contents render into, and
// the edges between them draw at the level where they connect.
func renderGrouped(g *graph, styles Styles, limit int) (Art, oversize) {
	proxy := map[int]int{}
	for gi, grp := range g.groups {
		if ni, ok := g.index[grp.id]; ok {
			proxy[ni] = gi
		}
	}
	chain := func(gi int) []int {
		var out []int
		for cur := gi; cur >= 0 && cur < len(g.groups); cur = g.groups[cur].parent {
			out = append(out, cur)
		}
		reverseInts(out)
		return out
	}
	endpoint := func(n int) (item, []int) {
		if gi, ok := proxy[n]; ok {
			return item{group: true, idx: gi}, chain(g.groups[gi].parent)
		}
		return item{idx: n}, chain(g.nodeGroup[n])
	}

	scopeEdges := map[int][]scopeEdge{}
	referenced := make([]bool, len(g.groups))
	for ei, e := range g.edges {
		itemF, chainF := endpoint(e.from)
		itemT, chainT := endpoint(e.to)
		shared := 0
		for shared < len(chainF) && shared < len(chainT) && chainF[shared] == chainT[shared] {
			shared++
		}
		scope := -1
		if shared > 0 {
			scope = chainF[shared-1]
		}
		f, t := itemF, itemT
		if shared < len(chainF) {
			f = item{group: true, idx: chainF[shared]}
		}
		if shared < len(chainT) {
			t = item{group: true, idx: chainT[shared]}
		}
		if f.group {
			referenced[f.idx] = true
		}
		if t.group {
			referenced[t.idx] = true
		}
		scopeEdges[scope] = append(scopeEdges[scope], scopeEdge{from: f, to: t, edge: ei})
	}

	directNodes := map[int][]int{}
	for ni, gi := range g.nodeGroup {
		if _, isProxy := proxy[ni]; isProxy {
			continue
		}
		directNodes[gi] = append(directNodes[gi], ni)
	}
	keep := make([]bool, len(g.groups))
	for gi := len(g.groups) - 1; gi >= 0; gi-- {
		hasChildren := false
		for c := range g.groups {
			if g.groups[c].parent == gi && keep[c] {
				hasChildren = true
				break
			}
		}
		keep[gi] = len(directNodes[gi]) > 0 || hasChildren || referenced[gi]
	}

	c, size := buildScope(g, -1, scopeEdges, directNodes, keep, limit)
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

// buildScope lays out one scope: its direct nodes first, then its kept
// child groups, whose own scopes render into a frame. A nested scope is
// laid out uncapped, because the frame it lands in sizes the outer
// canvas.
func buildScope(g *graph, scope int, scopeEdges map[int][]scopeEdge, directNodes map[int][]int, keep []bool, limit int) (*canvas, oversize) {
	var items []item
	for _, n := range directNodes[scope] {
		items = append(items, item{idx: n})
	}
	for gi := range g.groups {
		if g.groups[gi].parent == scope && keep[gi] {
			items = append(items, item{group: true, idx: gi})
		}
	}
	if len(items) == 0 {
		return newCanvas(1, 1), sizeOK
	}

	indexOf := map[item]int{}
	var nodes []node
	var extras []nodeExtra
	for _, it := range items {
		indexOf[it] = len(nodes)
		if !it.group {
			nd := g.nodes[it.idx]
			nodes = append(nodes, node{label: nd.label, shape: nd.shape})
			extras = append(extras, nodeExtra{kind: extraPlain})
			continue
		}
		sub, size := buildScope(g, it.idx, scopeEdges, directNodes, keep, 0)
		if size != sizeOK {
			return nil, size
		}
		nodes = append(nodes, node{label: g.groups[it.idx].label, shape: shapeRect})
		extras = append(extras, nodeExtra{kind: extraFrame, frame: sub})
	}

	var edges []edge
	for _, se := range scopeEdges[scope] {
		fi, okF := indexOf[se.from]
		ti, okT := indexOf[se.to]
		if !okF || !okT {
			continue
		}
		e := g.edges[se.edge]
		edges = append(edges, edge{
			from: fi, to: ti, label: e.label,
			headTo: e.headTo, headFrom: e.headFrom, line: e.line,
		})
	}
	synth := newGraph(g.dir)
	synth.nodes = nodes
	synth.edges = edges
	return layoutCanvas(synth, extras, limit)
}

// renderClass lays out a class or ER diagram, whose nodes are boxes with
// a stereotype line, attribute rows, and method rows.
func renderClass(g *graph, infos []classInfo, styles Styles, limit int) (Art, oversize) {
	extras := make([]nodeExtra, len(g.nodes))
	for i, nd := range g.nodes {
		var info classInfo
		if i < len(infos) {
			info = infos[i]
		}
		var title []string
		if info.annotation != "" {
			title = append(title, "\u00ab"+info.annotation+"\u00bb")
		}
		title = append(title, displayGenerics(nd.label))
		extras[i] = nodeExtra{
			kind:     extraCompartments,
			sections: [][]string{title, info.attrs, info.methods},
		}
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
