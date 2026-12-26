// Package mermaid renders Mermaid diagram source as Unicode box art.
//
// Flowchart, state, class, ER, and sequence diagrams draw as box-drawing
// art with explicit lanes and buses for back edges. A diagram type the parser
// does not know, or one whose canvas would exceed the cell or width caps,
// keeps its source in a framed box labelled with the diagram type.
//
// Everything here is pure: one call parses, lays out, draws into a
// character canvas, and returns lines. Nothing reads a clock, a file,
// or the network, so a diagram renders identically on every frame.
package mermaid

import (
	"strings"

	"github.com/bluespada/ranch"
)

// Styles carries the resolved run styles one diagram paints with. The
// zero value draws uncolored art, which is what the tests use.
type Styles struct {
	Border    ranch.Style
	NodeText  ranch.Style
	Edge      ranch.Style
	EdgeLabel ranch.Style
	Title     ranch.Style
}

// Run is one stretch of text drawn in one style.
type Run struct {
	Text  string
	Style ranch.Style
}

// Art is one rendered diagram: the styled runs for the screen and the
// same lines without styling, which selection and tests read.
type Art struct {
	Lines [][]Run
	Plain []string
}

// appendRun adds text in st to a line, merging with the previous run when the
// style matches so a line holds one run per style change.
func appendRun(runs []Run, st ranch.Style, text string) []Run {
	if text == "" {
		return runs
	}
	if n := len(runs); n > 0 && runs[n-1].Style == st {
		runs[n-1].Text += text
		return runs
	}
	return append(runs, Run{Text: text, Style: st})
}

// Layout caps, all measured in display cells except the counts.
const (
	maxLabel       = 28
	pad            = 1
	gapX           = 3
	gapY           = 2
	wrapWidth      = 24
	maxLines       = 4
	cont           = '\u0000'
	maxNodes       = 128
	maxEdges       = 512
	maxGroups      = 24
	maxGroupDepth  = 6
	maxCanvasCells = 1 << 21
	maxMembers     = 8
	seqGap         = 5
)

// tooWideHint is the note the fallback box appends under a diagram whose
// canvas did not fit the zone width.
const tooWideHint = "This diagram is too wide to display here \u2014 open the image to view it in full."

// Render draws src as a diagram. maxWidth caps the canvas width in
// cells; zero or less leaves it uncapped. A blank source reports false
// and draws nothing. Every other source produces art: a diagram, or the
// source in a framed box.
func Render(src string, styles Styles, maxWidth int) (Art, bool) {
	if strings.TrimSpace(src) == "" {
		return Art{}, false
	}
	limit := maxWidth
	if limit < 0 {
		limit = 0
	}
	art, size, ok := drawDiagram(src, styles, limit)
	switch {
	case ok:
		return art, true
	case size == oversizeWidth:
		return fallback(src, styles, limit, true), true
	default:
		return fallback(src, styles, limit, false), true
	}
}

// oversize names why a layout produced no canvas.
type oversize int

const (
	// sizeOK is a canvas that fit.
	sizeOK oversize = iota
	// oversizeWidth is a canvas wider than the zone.
	oversizeWidth
	// oversizeCells is a canvas past the cell cap, or an empty graph.
	oversizeCells
)

// drawDiagram tries every parser in turn: graph, state, class, ER, then
// sequence. It reports the first parser that claimed the source with its
// layout result.
func drawDiagram(src string, styles Styles, limit int) (Art, oversize, bool) {
	if g := parseGraph(src); g != nil {
		if len(g.groups) == 0 {
			art, size := layoutFlowchart(g, styles, limit)
			return art, size, size == sizeOK
		}
		art, size := renderGrouped(g, styles, limit)
		return art, size, size == sizeOK
	}
	if g := parseState(src); g != nil {
		art, size := layoutFlowchart(g, styles, limit)
		return art, size, size == sizeOK
	}
	if g, infos := parseClass(src); g != nil {
		art, size := renderClass(g, infos, styles, limit)
		return art, size, size == sizeOK
	}
	if g, infos := parseER(src); g != nil {
		art, size := renderClass(g, infos, styles, limit)
		return art, size, size == sizeOK
	}
	if sq := parseSequence(src); sq != nil {
		art, size := layoutSequence(sq, styles, limit)
		return art, size, size == sizeOK
	}
	return Art{}, sizeOK, false
}

// shape is the outline a node draws with.
type shape int

const (
	shapeRect shape = iota
	shapeRound
	shapeDiamond
)

// head is the marker an edge end carries.
type head int

const (
	headNone head = iota
	headArrow
	headCircle
	headCross
	headTriangle
	headDiamondFill
	headDiamondOpen
)

// lineKind is the stroke an edge draws with.
type lineKind int

const (
	lineSolid lineKind = iota
	lineDotted
	lineThick
)

// dir is the reading direction a graph declares.
type dir int

const (
	dirDown dir = iota
	dirUp
	dirRight
	dirLeft
)

// node is one boxed label.
type node struct {
	label string
	shape shape
}

// edge is one connection. An empty label means none, matching the
// parser's non-empty rule.
type edge struct {
	from     int
	to       int
	label    string
	headTo   head
	headFrom head
	line     lineKind
}

// group is one subgraph. parent is -1 at the top level.
type group struct {
	id     string
	label  string
	parent int
}

// graph is the parsed diagram: nodes, edges, and the subgraph tree.
// nodeGroup holds each node's enclosing group, -1 when it has none.
type graph struct {
	nodes     []node
	edges     []edge
	index     map[string]int
	groups    []group
	nodeGroup []int
	curGroup  int
	overCap   bool
	dir       dir
}

// newGraph builds an empty graph reading in d.
func newGraph(d dir) *graph {
	return &graph{index: map[string]int{}, curGroup: -1, dir: d}
}

// nodeIndex returns the index for id, creating it when new. An existing
// node takes the new label and shape when label is not nil, so a later
// declaration refines an earlier reference. It reports -1 once the node
// cap is reached and flags the graph as over cap.
func (g *graph) nodeIndex(id string, label *string, sh shape) int {
	if i, ok := g.index[id]; ok {
		if label != nil && i < len(g.nodes) {
			g.nodes[i].label = *label
			g.nodes[i].shape = sh
		}
		return i
	}
	if len(g.nodes) >= maxNodes {
		g.overCap = true
		return -1
	}
	text := id
	if label != nil {
		text = *label
	}
	g.index[id] = len(g.nodes)
	g.nodes = append(g.nodes, node{label: text, shape: sh})
	g.nodeGroup = append(g.nodeGroup, g.curGroup)
	return len(g.nodes) - 1
}

// nodeLabel names an existing node, creating a rounded one when the id
// is new.
func (g *graph) nodeLabel(id, label string) int {
	if i, ok := g.index[id]; ok {
		if i < len(g.nodes) {
			g.nodes[i].label = label
		}
		return i
	}
	return g.nodeIndex(id, &label, shapeRound)
}
