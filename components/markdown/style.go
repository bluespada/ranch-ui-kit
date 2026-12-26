// This file is styling: the color bag a renderer resolves once, the resolved
// run styles, and the link styles the emitter draws with.
package markdown

import (
	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit/components/markdown/mermaid"
	"github.com/bluespada/ranch/pkg/style"
)

// styleRun is one resolved run style: a ranch.Style, which already knows how
// to draw itself, so the kit carries no attribute table of its own. A run
// writes the SGR sequence before its text and a reset after.
type styleRun struct {
	st ranch.Style
}

// Styled wraps text with the run's SGR sequence and a reset after it. A
// default run returns text unchanged.
func (r styleRun) Styled(text string) string {
	sgr := r.st.SGR()
	if sgr == "" {
		return text
	}
	return sgr + text + "\x1b[m"
}

// Bold adds the bold attribute.
func (r styleRun) Bold() styleRun { r.st.Attrs |= style.Bold; return r }

// Faint adds the dim attribute.
func (r styleRun) Faint() styleRun { r.st.Attrs |= style.Dim; return r }

// Italic adds the italic attribute when v is true.
func (r styleRun) Italic(v bool) styleRun {
	if v {
		r.st.Attrs |= style.Italic
	}
	return r
}

// Underline adds the underline attribute when v is true.
func (r styleRun) Underline(v bool) styleRun {
	if v {
		r.st.Attrs |= style.Underline
	}
	return r
}

// Strikethrough adds the strike attribute when v is true.
func (r styleRun) Strikethrough(v bool) styleRun {
	if v {
		r.st.Attrs |= style.Strike
	}
	return r
}

// Foreground sets the run's foreground color.
func (r styleRun) Foreground(c ranch.Color) styleRun { r.st.Fg = c; return r }

// empty reports whether the run draws nothing.
func (r styleRun) empty() bool { return r.st.IsDefault() }

// ranch returns the underlying ranch.Style.
func (r styleRun) ranch() ranch.Style { return r.st }

// textStyle converts the run to the ranch TextStyle spans paint with.
func (r styleRun) textStyle() ranch.TextStyle {
	ts := ranch.TextStyle{
		Color:      r.st.Fg,
		Background: r.st.Bg,
		Bold:       r.st.Attrs&style.Bold != 0,
		Dim:        r.st.Attrs&style.Dim != 0,
		Italic:     r.st.Attrs&style.Italic != 0,
		Underline:  r.st.Attrs&style.Underline != 0,
		Blink:      r.st.Attrs&style.Blink != 0,
		Reverse:    r.st.Attrs&style.Reverse != 0,
		Strike:     r.st.Attrs&style.Strike != 0,
		Hidden:     r.st.Attrs&style.Hidden != 0,
		Overline:   r.st.Attrs&style.Overline != 0,
		Link:       r.st.Link,
	}
	return ts
}

// styleRunFromTextStyle converts a ranch TextStyle back into a run style.
func styleRunFromTextStyle(ts ranch.TextStyle) styleRun {
	var attrs style.Attrs
	for _, entry := range [...]struct {
		on   bool
		attr style.Attrs
	}{
		{ts.Bold, style.Bold},
		{ts.Dim, style.Dim},
		{ts.Italic, style.Italic},
		{ts.Underline, style.Underline},
		{ts.Blink, style.Blink},
		{ts.Reverse, style.Reverse},
		{ts.Strike, style.Strike},
		{ts.Hidden, style.Hidden},
		{ts.Overline, style.Overline},
	} {
		if entry.on {
			attrs |= entry.attr
		}
	}
	return styleRun{st: ranch.Style{Fg: ts.Color, Bg: ts.Background, Attrs: attrs, Link: ts.Link}}
}

// mergeStyles layers over on base: over's foreground, background, and link win
// when set, and attributes accumulate.
func mergeStyles(base, over styleRun) styleRun {
	out := base
	if over.st.Fg != ranch.ColorDefault {
		out.st.Fg = over.st.Fg
	}
	if over.st.Bg != ranch.ColorDefault {
		out.st.Bg = over.st.Bg
	}
	out.st.Attrs |= over.st.Attrs
	if over.st.Link != "" {
		out.st.Link = over.st.Link
	}
	return out
}

// resolvedStyles caches the styles one render needs.
type resolvedStyles struct {
	text, code, codeBlock     styleRun
	diagram                   mermaid.Styles
	headings                  [6]styleRun
	hr, quoteBar, tableBorder styleRun
	listBullet, taskChecked   styleRun
	taskUnchecked             styleRun
	listEnumeration           styleRun
	emph, strong, image       styleRun
	syntax                    syntaxStyles
}

// syntaxStyles maps a syntax group name to the run style that paints tokens in
// that group.
type syntaxStyles map[string]styleRun

// resolve builds the cached styles from a style bag. Every style is a plain
// styleRun because rendering a transcript applies hundreds of small runs, and a
// slice join is cheaper than constructing border and margin objects per call.
func resolve(bag *StyleBag) resolvedStyles {
	pick := func(color string) styleRun {
		return fg(styleRun{}, color)
	}
	text := pick(bag.md.Text)
	if bag.baseBold {
		text = text.Bold()
	}
	if bag.baseItalic {
		text = text.Italic(true)
	}
	headings := [6]styleRun{}
	for i := range headings {
		headings[i] = pick(bag.md.Headings[i]).Bold()
	}
	// The diagram styles use the rule color for borders and edges, the body
	// text color for node labels, emphasis for edge labels, and strong for the
	// frame title.
	diagram := mermaid.Styles{
		Border:    pick(bag.md.HR).ranch(),
		NodeText:  text.ranch(),
		Edge:      pick(bag.md.HR).ranch(),
		EdgeLabel: text.Italic(true).ranch(),
		Title:     text.Bold().ranch(),
	}
	listEnum := bag.md.ListEnumeration
	if listEnum == "" {
		listEnum = bag.md.ListBullet
	}
	out := resolvedStyles{
		text:            text,
		diagram:         diagram,
		code:            pick(bag.md.Code).Bold(),
		codeBlock:       pick(bag.md.CodeBlock),
		hr:              pick(bag.md.HR),
		quoteBar:        pick(bag.md.QuoteBorder),
		tableBorder:     pick(bag.md.CodeBlockBorder),
		listBullet:      pick(bag.md.ListBullet),
		listEnumeration: pick(listEnum),
		emph:            pick(bag.md.Emph),
		strong:          pick(bag.md.Strong),
		image:           pick(bag.md.Image),
		taskChecked:     pick(bag.md.TaskChecked),
		taskUnchecked:   pick(bag.md.TaskUnchecked).Faint(),
		syntax: syntaxStyles{
			"comment":     pick(bag.syntax.Comment),
			"keyword":     pick(bag.syntax.Keyword),
			"function":    pick(bag.syntax.Function),
			"variable":    pick(bag.syntax.Variable),
			"string":      pick(bag.syntax.String),
			"number":      pick(bag.syntax.Number),
			"type":        pick(bag.syntax.Type),
			"operator":    pick(bag.syntax.Operator),
			"punctuation": pick(bag.syntax.Punctuation),
			"code":        pick(bag.md.CodeBlock),
		},
	}
	out.headings = headings
	return out
}

// fg paints a run with one token's color. An unreadable or unset token leaves
// the run untouched: ranch.ColorHex reports Default for a spelling it cannot
// parse, and a run that asks for no color must carry none so the terminal
// paints it.
func fg(st styleRun, token string) styleRun {
	color := ranch.ColorHex(token)
	if color == ranch.ColorDefault {
		return st
	}
	return st.Foreground(color)
}

// linkURLStyle paints the parenthesized URL muted.
func linkURLStyle(color string) styleRun {
	return fg(styleRun{}, color)
}

// linkTitleStyle paints the quoted title in the heading color, like link
// titles.
func linkTitleStyle(color string) styleRun {
	return fg(styleRun{}, color)
}
