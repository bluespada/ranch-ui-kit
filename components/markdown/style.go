// This file is styling: the color bag a renderer resolves once, the resolved
// run styles, and the link styles the emitter draws with.
package markdown

import (
	"image/color"

	"github.com/bluespada/ranch-ui-kit/components/markdown/mermaid"
	"github.com/charmbracelet/x/ansi"
)

// resolvedStyles caches the styles one render needs.
type resolvedStyles struct {
	text, code, codeBlock     ansi.Style
	diagram                   mermaid.Styles
	headings                  [6]ansi.Style
	hr, quoteBar, tableBorder ansi.Style
	listBullet, taskChecked   ansi.Style
	taskUnchecked             ansi.Style
	listEnumeration           ansi.Style
	emph, strong, image       ansi.Style
	syntax                    syntaxStyles
}

// syntaxStyles maps a syntax group name to the run style that paints tokens in
// that group.
type syntaxStyles map[string]ansi.Style

// resolve builds the cached styles from a style bag. Every style is a plain
// x/ansi run rather than a lipgloss style because rendering a transcript
// applies hundreds of small runs, and a slice join is far cheaper than the
// border and margin machinery lipgloss runs per call.
func resolve(bag *StyleBag) resolvedStyles {
	pick := func(color string) ansi.Style {
		return fg(ansi.NewStyle(), color)
	}
	text := pick(bag.md.Text)
	if bag.baseBold {
		text = text.Bold()
	}
	if bag.baseItalic {
		text = text.Italic(true)
	}
	headings := [6]ansi.Style{}
	for i := range headings {
		headings[i] = pick(bag.md.Headings[i]).Bold()
	}
	// The diagram styles mirror the renderer: the rule color for borders and
	// edges, the body text color for node labels, emphasis for edge labels, and
	// strong for the frame title.
	diagram := mermaid.Styles{
		Border:    pick(bag.md.HR),
		NodeText:  text,
		Edge:      pick(bag.md.HR),
		EdgeLabel: text.Italic(true),
		Title:     text.Bold(),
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

// hexColor is the one place a token becomes an x/ansi color, and the reason it
// is a function: an unreadable hex string is not a color, but ansi.HexColor
// reports black for it, so a theme written in a spelling this package cannot
// parse would paint every run black-on-dark instead of leaving it plain. An
// unset or unreadable token reports nil, and fg skips the attribute entirely
// for it.
func hexColor(token string) color.Color {
	h := ansi.HexColor(token)
	if h.Hex() == "" {
		return nil
	}
	return h
}

// fg paints a run with one token's color. A token the theme did not set, or set
// in a spelling this package cannot read, leaves the style untouched:
// ForegroundColor(nil) would emit the default-foreground attribute, and a run
// that asks for no color must carry none so the terminal paints it.
func fg(st ansi.Style, token string) ansi.Style {
	if c := hexColor(token); c != nil {
		return st.ForegroundColor(c)
	}
	return st
}

// linkURLStyle paints the parenthesized URL muted, like the renderer link_url.
func linkURLStyle(color string) ansi.Style {
	return fg(ansi.NewStyle(), color)
}

// linkTitleStyle paints the quoted title in the heading color, like link
// titles.
func linkTitleStyle(color string) ansi.Style {
	return fg(ansi.NewStyle(), color)
}
