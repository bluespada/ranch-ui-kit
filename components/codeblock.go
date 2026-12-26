package components

import (
	"strings"

	"github.com/bluespada/ranch"

	"github.com/bluespada/ranch-ui-kit/components/markdown"
)

// CodeBlock renders one fenced code block with syntax highlighting: a thin
// wrapper over Markdown that fences Code under Lang, so the markdown renderer's
// chroma highlighting and palette apply.
type CodeBlock struct {
	// Code is the code body.
	Code string
	// Lang is the fence language, such as "go" or "python". Empty renders the
	// body verbatim.
	Lang string
	// Style is the markdown palette and colors. Zero leaves the terminal's own
	// colors in place.
	Style MarkdownStyle
}

// fence returns the markdown source of the code block.
func (c CodeBlock) fence() string {
	var b strings.Builder
	b.WriteString("```")
	b.WriteString(c.Lang)
	b.WriteString("\n")
	b.WriteString(strings.TrimRight(c.Code, "\n"))
	b.WriteString("\n```\n")
	return b.String()
}

// codeBlockKey identifies one settled code block render.
type codeBlockKey struct {
	lang  string
	code  string
	width int
	style MarkdownStyle
}

const maxCodeBlockCache = 64

// codeBlockCache keeps the rendered static element for a code block in a
// package store whose map is replaced on write, so readers never see a map
// being mutated. Measure and Paint then neither parse the fence nor start a
// worker on every frame.
var codeBlockCache = ranch.NewStore[map[codeBlockKey]ranch.Element](nil)

// rendered returns the static element for the code block at width.
func (c CodeBlock) rendered(width int) ranch.Element {
	key := codeBlockKey{lang: c.Lang, code: c.Code, width: width, style: c.Style}
	entries := codeBlockCache.Get()
	if elem, ok := entries[key]; ok {
		return elem
	}
	elem := c.render(width)
	next := make(map[codeBlockKey]ranch.Element, len(entries)+1)
	if len(entries) < maxCodeBlockCache {
		for k, v := range entries {
			next[k] = v
		}
	}
	next[key] = elem
	codeBlockCache.Set(next)
	return elem
}

// render parses the fence once with the markdown renderer and returns its
// settled lines as one column.
func (c CodeBlock) render(width int) ranch.Element {
	req := renderRequest{
		content: c.fence(),
		style:   c.Style,
		mermaid: markdown.DefaultMermaidMode,
		width:   width,
	}
	var state renderState
	doc := renderDoc(&state, req)
	lines := make([]ranch.Element, len(doc.cells))
	for i, line := range doc.cells {
		lines[i] = ranch.Spans{Lines: [][]ranch.Span{spansOf(line)}}
	}
	return ranch.Box{
		Style:    ranch.BoxStyle{Flex: ranch.StyleFlexCol},
		Children: lines,
	}
}

// Measure implements ranch.Element by measuring the rendered code at the
// constraint width.
func (c CodeBlock) Measure(constraints ranch.Constraints) ranch.Size {
	width := constraints.MaxWidth
	if width <= 0 {
		width = 80
	}
	return c.rendered(width).Measure(constraints)
}

// Paint implements ranch.Element by painting the rendered code at the painter
// width.
func (c CodeBlock) Paint(p *ranch.Painter) {
	size := p.Size()
	width := size.Width
	if width <= 0 {
		width = 80
	}
	p.Child(c.rendered(width), ranch.Rect{Width: size.Width, Height: size.Height})
}
