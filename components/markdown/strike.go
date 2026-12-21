// This file is strict strikethrough: the inline parser that accepts only a doubled tilde,
// and the pass that demotes a single tilde back to text.
package markdown

import (
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	gtext "github.com/yuin/goldmark/text"
)

// strikeNode is a strikethrough carrying the matched tilde count.
// Goldmark's own strikethrough extension drops that count once the
// delimiters are consumed, so the strict single-tilde policy records
// it here and demotes the node after parsing.
type strikeNode struct {
	ast.BaseInline
	tildes int
}

// kindStrike is this package's node kind for strikethrough.
var kindStrike = ast.NewNodeKind("Strike")

// Kind implements ast.Node.
func (n *strikeNode) Kind() ast.NodeKind {
	return kindStrike
}

// Dump implements ast.Node for debugging.
func (n *strikeNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

// strikeParser matches single or double tilde runs, leaving longer
// runs and unmatched tildes as literal text.
type strikeParser struct{}

// Trigger names the tilde byte that invokes this parser.
func (p *strikeParser) Trigger() []byte {
	return []byte{'~'}
}

// Parse scans one tilde run and pushes it as a delimiter.
func (p *strikeParser) Parse(parent ast.Node, block gtext.Reader, pc parser.Context) ast.Node {
	before := block.PrecendingCharacter()
	line, segment := block.PeekLine()
	node := parser.ScanDelimiter(line, before, 1, strikeDelimiter)
	if node == nil || node.OriginalLength > 2 || before == '~' {
		return nil
	}
	node.Segment = segment.WithStop(segment.Start + node.OriginalLength)
	block.Advance(node.OriginalLength)
	pc.PushDelimiter(node)
	return node
}

// CloseBlock satisfies the InlineParser contract: no cleanup.
func (p *strikeParser) CloseBlock(parent ast.Node, pc parser.Context) {}

// strikeProcessor pairs tilde runs into a strikeNode. A single tilde
// on either side yields a one-tilde match the demote pass converts
// back to literal text.
type strikeProcessor struct{}

var strikeDelimiter = &strikeProcessor{}

// IsDelimiter reports whether the byte can open or close here.
func (p *strikeProcessor) IsDelimiter(b byte) bool {
	return b == '~'
}

// CanOpenCloser accepts any tilde pair so single-tilde matches still
// form a node worth demoting rather than being left half consumed.
func (p *strikeProcessor) CanOpenCloser(opener, closer *parser.Delimiter) bool {
	return opener.Char == closer.Char
}

// OnMatch builds a strikeNode carrying the consumed tilde count.
func (p *strikeProcessor) OnMatch(consumes int) ast.Node {
	return &strikeNode{tildes: consumes}
}

// newStrikeParser returns the inline parser for strikethrough.
func newStrikeParser() parser.InlineParser {
	return &strikeParser{}
}

// demoteSingleTildeStrikes walks the parsed tree and rewrites every
// one-tilde strikethrough into literal text, so a model emitting
// ~**10%** or ~approx~ never sees its tilde pair collapse into a
// strike. Two-tilde matches keep striking.
func demoteSingleTildeStrikes(doc *ast.Document) {
	var targets []*strikeNode
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			if s, ok := n.(*strikeNode); ok {
				targets = append(targets, s)
			}
		}
		return ast.WalkContinue, nil
	})
	for _, s := range targets {
		if s.tildes != 1 {
			continue
		}
		demoteStrike(s)
	}
}

// demoteStrike replaces one strikethrough node with its children
// flanked by literal tilde Text nodes, restoring the delimiters that
// the delimiter pairing consumed.
func demoteStrike(node *strikeNode) {
	parent := node.Parent()
	if parent == nil {
		return
	}
	var children []ast.Node
	for c := node.FirstChild(); c != nil; c = c.NextSibling() {
		children = append(children, c)
	}
	anchor := node.NextSibling()
	parent.RemoveChild(parent, node)
	if len(children) == 0 {
		return
	}
	first, last := children[0], children[len(children)-1]
	ft, fok := first.(*ast.Text)
	lt, lok := last.(*ast.Text)
	if fok && ft.Segment.Start >= 1 {
		opener := ast.NewText()
		opener.Segment = newTildeSegment(ft.Segment, ft.Segment.Start-1, ft.Segment.Start)
		parent.InsertBefore(parent, anchor, opener)
	}
	for i, child := range children {
		parent.InsertBefore(parent, anchor, child)
		if i != len(children)-1 {
			continue
		}
		if lok && lt.Segment.Padding == 0 {
			closer := ast.NewText()
			closer.Segment = newTildeSegment(lt.Segment, lt.Segment.Stop, lt.Segment.Stop+1)
			parent.InsertBefore(parent, anchor, closer)
		}
	}
}

// newTildeSegment builds a single-character segment for a restored
// tilde, keeping the padding layout of the neighbour it came from.
func newTildeSegment(base gtext.Segment, start, stop int) gtext.Segment {
	if base.Padding == 0 {
		return gtext.NewSegment(start, stop)
	}
	return gtext.NewSegmentPadding(start, stop, base.Padding)
}
