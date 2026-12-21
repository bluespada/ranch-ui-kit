package mermaid

// orderRanks reorders the nodes inside each rank to reduce edge
// crossings: alternating barycenter sweeps keep the ordering with the
// fewest crossings between adjacent ranks.
func orderRanks(byRank [][]int, edges []edge, ranks []int) {
	n := len(ranks)
	if len(byRank) < 2 || n < 3 {
		return
	}
	parents := make([][]int, n)
	children := make([][]int, n)
	for _, e := range edges {
		if e.from == e.to || e.from >= n || e.to >= n {
			continue
		}
		if ranks[e.to] > ranks[e.from] {
			parents[e.to] = append(parents[e.to], e.from)
			children[e.from] = append(children[e.from], e.to)
		}
	}
	pos := make([]int, n)
	setPos := func() {
		for _, row := range byRank {
			for i, v := range row {
				pos[v] = i
			}
		}
	}
	setPos()

	best := cloneRows(byRank)
	bestCrossings := countCrossings(edges, ranks, pos)
	if bestCrossings == 0 {
		return
	}
	for it := 0; it < 8; it++ {
		if it%2 == 0 {
			for _, row := range byRank[1:] {
				sortByBarycenter(row, parents, pos)
				for i, v := range row {
					pos[v] = i
				}
			}
		} else {
			for ri := len(byRank) - 2; ri >= 0; ri-- {
				row := byRank[ri]
				sortByBarycenter(row, children, pos)
				for i, v := range row {
					pos[v] = i
				}
			}
		}
		crossings := countCrossings(edges, ranks, pos)
		if crossings < bestCrossings {
			bestCrossings = crossings
			best = cloneRows(byRank)
		}
		if bestCrossings == 0 {
			break
		}
	}
	for i, row := range byRank {
		copy(row, best[i])
	}
}

func cloneRows(rows [][]int) [][]int {
	out := make([][]int, len(rows))
	for i, row := range rows {
		out[i] = append([]int(nil), row...)
	}
	return out
}

// sortByBarycenter orders a rank by the mean position of each node's
// neighbours, keeping a node with no neighbours where it is.
func sortByBarycenter(row []int, neigh [][]int, pos []int) {
	items := make([]keyedItem, 0, len(row))
	for _, v := range row {
		key := float64(pos[v])
		if ns := neigh[v]; len(ns) > 0 {
			sum := 0.0
			for _, u := range ns {
				sum += float64(pos[u])
			}
			key = sum / float64(len(ns))
		}
		items = append(items, keyedItem{key: key, v: v})
	}
	stableSortKeyed(items)
	for i, item := range items {
		row[i] = item.v
	}
}

func stableSortKeyed(items []keyedItem) {
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && items[j].key < items[j-1].key; j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
}

// countCrossings counts the edge pairs between adjacent ranks whose
// order is inverted.
func countCrossings(edges []edge, ranks, pos []int) int {
	type adj struct{ rank, from, to int }
	var adjacent []adj
	for _, e := range edges {
		if e.from == e.to || e.from >= len(ranks) || e.to >= len(ranks) {
			continue
		}
		if ranks[e.to] == ranks[e.from]+1 {
			adjacent = append(adjacent, adj{ranks[e.from], pos[e.from], pos[e.to]})
		}
	}
	crossings := 0
	for i, a := range adjacent {
		for _, b := range adjacent[i+1:] {
			if a.rank != b.rank {
				continue
			}
			if (a.from < b.from && a.to > b.to) || (a.from > b.from && a.to < b.to) {
				crossings++
			}
		}
	}
	return crossings
}

// assignPositions gives every node a center on the cross axis by
// iterative barycenter relaxation, keeping rank order and a minimum
// separation between boxes.
func assignPositions(byRank [][]int, size []int, sep int, edges []edge, ranks []int) []int {
	n := len(size)
	parents := make([][]int, n)
	children := make([][]int, n)
	for _, e := range edges {
		if e.from == e.to || e.from >= n || e.to >= n {
			continue
		}
		if ranks[e.to] > ranks[e.from] {
			parents[e.to] = append(parents[e.to], e.from)
			children[e.from] = append(children[e.from], e.to)
		}
	}
	pos := make([]float64, n)
	for _, row := range byRank {
		x := 0.0
		for _, v := range row {
			half := float64(size[v]) / 2
			x += half
			pos[v] = x
			x += half + float64(sep)
		}
	}
	for it := 0; it < 10; it++ {
		if it%2 == 0 {
			for _, row := range byRank {
				relaxRank(row, parents, pos, size, sep)
			}
			continue
		}
		for ri := len(byRank) - 1; ri >= 0; ri-- {
			relaxRank(byRank[ri], children, pos, size, sep)
		}
	}
	minLeft := 0.0
	for v := 0; v < n; v++ {
		left := pos[v] - float64(size[v])/2
		if v == 0 || left < minLeft {
			minLeft = left
		}
	}
	out := make([]int, n)
	for v := 0; v < n; v++ {
		out[v] = roundToInt(pos[v] - minLeft)
	}
	return out
}

// relaxRank moves one rank's nodes toward their neighbours while keeping
// order and the minimum separation.
func relaxRank(nodes []int, neigh [][]int, pos []float64, size []int, sep int) {
	n := len(nodes)
	if n == 0 {
		return
	}
	desired := make([]float64, n)
	for i, v := range nodes {
		if ns := neigh[v]; len(ns) > 0 {
			sum := 0.0
			for _, u := range ns {
				sum += pos[u]
			}
			desired[i] = sum / float64(len(ns))
			continue
		}
		desired[i] = pos[v]
	}
	half := func(i int) float64 { return float64(size[nodes[i]]) / 2 }
	left := make([]float64, n)
	right := make([]float64, n)
	for i := 0; i < n; i++ {
		if i == 0 {
			left[i] = desired[i]
			continue
		}
		left[i] = max(desired[i], left[i-1]+half(i-1)+float64(sep)+half(i))
	}
	for i := n - 1; i >= 0; i-- {
		if i == n-1 {
			right[i] = desired[i]
			continue
		}
		right[i] = min(desired[i], right[i+1]-half(i+1)-float64(sep)-half(i))
	}
	for i := 0; i < n; i++ {
		pos[nodes[i]] = (left[i] + right[i]) / 2
	}
	for i := 1; i < n; i++ {
		minPos := pos[nodes[i-1]] + half(i-1) + float64(sep) + half(i)
		if pos[nodes[i]] < minPos {
			pos[nodes[i]] = minPos
		}
	}
}

// computeRanks assigns every node a depth by longest path over the DAG
// the cycle-breaking DFS produces.
func computeRanks(g *graph) []int {
	n := len(g.nodes)
	children := make([][]int, n)
	indeg := make([]int, n)
	for _, e := range g.edges {
		if e.from == e.to || e.from >= n || e.to >= n {
			continue
		}
		children[e.from] = append(children[e.from], e.to)
		indeg[e.to]++
	}
	color := make([]uint8, n)
	dag := make([][]int, n)
	order := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if indeg[i] == 0 {
			dfsDAG(i, children, color, dag, &order)
		}
	}
	for i := 0; i < n; i++ {
		if color[i] == 0 {
			dfsDAG(i, children, color, dag, &order)
		}
	}
	rank := make([]int, n)
	for i := len(order) - 1; i >= 0; i-- {
		u := order[i]
		for _, v := range dag[u] {
			rank[v] = max(rank[v], rank[u]+1)
		}
	}
	return rank
}

// dfsDAG walks the graph depth first, keeping only the edges that lead
// forward so a cycle cannot spin forever. The order slice collects
// nodes in finish order.
func dfsDAG(start int, children [][]int, color []uint8, dag [][]int, order *[]int) {
	type frame struct{ node, next int }
	stack := []frame{{start, 0}}
	color[start] = 1
	for len(stack) > 0 {
		f := &stack[len(stack)-1]
		u := f.node
		kids := children[u]
		if f.next < len(kids) {
			v := kids[f.next]
			f.next++
			if color[v] == 1 {
				continue
			}
			dag[u] = append(dag[u], v)
			if color[v] == 0 {
				color[v] = 1
				stack = append(stack, frame{v, 0})
			}
			continue
		}
		color[u] = 2
		*order = append(*order, u)
		stack = stack[:len(stack)-1]
	}
}
