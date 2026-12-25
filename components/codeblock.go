package components

import (
	"strings"

	"github.com/bluespada/ranch"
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

// block returns the markdown component for the fence.
func (c CodeBlock) block() *Markdown {
	return &Markdown{Content: c.fence(), Style: c.Style}
}

// Measure implements ranch.Element by measuring the rendered code at the
// constraint width.
func (c CodeBlock) Measure(constraints ranch.Constraints) ranch.Size {
	width := constraints.MaxWidth
	if width <= 0 {
		width = 80
	}
	return c.block().Static(width).Measure(constraints)
}

// Paint implements ranch.Element by painting the rendered code at the painter
// width.
func (c CodeBlock) Paint(p *ranch.Painter) {
	size := p.Size()
	width := size.Width
	if width <= 0 {
		width = 80
	}
	p.Child(c.block().Static(width), ranch.Rect{Width: size.Width, Height: size.Height})
}
