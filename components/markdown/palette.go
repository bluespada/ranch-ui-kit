// This file is the palette: the markdown and syntax colors a renderer paints
// with, given as ranch colors so a uikit theme can supply them directly.
package markdown

import (
	"fmt"

	"github.com/bluespada/ranch"
)

// Palette is the markdown color set: every color the renderer paints with. A
// zero color leaves the terminal's own foreground in place, so a partial
// palette looks quiet rather than bright.
type Palette struct {
	// Headings are the colors of the six heading levels, h1 to h6.
	Headings [6]ranch.Color
	// Link, LinkURL, and LinkTitle style link text, the printed address, and
	// the quoted link title.
	Link, LinkURL, LinkTitle ranch.Color
	// Code styles inline code, CodeBlock styles fenced and indented body text,
	// CodeBG fills the code block background, and CodeBlockBorder draws its
	// frame.
	Code, CodeBlock, CodeBG, CodeBlockBorder ranch.Color
	// Quote styles quoted text and QuoteBorder its left bar.
	Quote, QuoteBorder ranch.Color
	// Rule styles the thematic break, ListBullet the list marker, and
	// TaskChecked and TaskUnchecked the task list boxes. ListEnumeration styles
	// the number of an ordered list item.
	Rule, ListBullet, TaskChecked, TaskUnchecked ranch.Color
	ListEnumeration                              ranch.Color
	// Emph and Strong style emphasized and strong text; Image and ImageText
	// style an image's alt text and its URL.
	Emph, Strong, Image, ImageText ranch.Color
	// Text, Muted, and Dim style body text and its secondary shades.
	Text, Muted, Dim ranch.Color
	// Syntax is the syntax highlighting palette for fenced code.
	Syntax SyntaxPalette
	// Table styles rendered tables: border glyphs, padding, width cap.
	// The zero value draws the default box grid.
	Table TableStyle
}

// SyntaxPalette is the syntax highlighting color set for code fences.
type SyntaxPalette struct {
	Comment, Keyword, Function, Variable, String, Number, Type, Operator, Punctuation ranch.Color
}

// StyleBag is the resolved markdown color set. It resolves once at
// construction and on theme switch, never per frame.
type StyleBag struct {
	md     mdColors
	syntax syntaxColors
	table  TableStyle
	// baseBold and baseItalic paint every base text run with the attribute, so
	// one renderer can carry a dimmed-italic family (thinking) while sharing
	// all other colors. Headings, code, syntax, and emphasis keep their own
	// styles: only resolved text folds these in.
	baseBold   bool
	baseItalic bool
}

type mdColors struct {
	Headings                                                                                                                           [6]string
	Link, LinkURL, LinkTitle, Code, CodeBlock, CodeBG, CodeBlockBorder, Quote, QuoteBorder, HR, ListBullet, TaskChecked, TaskUnchecked string
	ListEnumeration                                                                                                                    string
	Emph, Strong, Image, ImageText                                                                                                     string
	Text, Muted, Dim                                                                                                                   string
}

type syntaxColors struct {
	Comment, Keyword, Function, Variable, String, Number, Type, Operator, Punctuation string
}

// hexOf turns a ranch color into the hex token the resolution layer reads, or
// the empty string when the color is unset.
func hexOf(color ranch.Color) string {
	r, g, b, ok := color.RGB()
	if !ok {
		return ""
	}
	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
}

// firstColor returns the first color that is set, or the zero color.
func firstColor(vals ...ranch.Color) ranch.Color {
	for _, v := range vals {
		if v != ranch.ColorDefault {
			return v
		}
	}
	return ranch.ColorDefault
}

// StyleBagFromPalette resolves a Palette into a StyleBag. A heading level with
// no color falls back to the base text color and so on, like a theme that only
// sets the colors it cares about.
func StyleBagFromPalette(p Palette) StyleBag {
	text := p.Text
	headingFallback := firstColor(text, p.Headings[0])
	headings := [6]ranch.Color{}
	for i := range headings {
		headings[i] = firstColor(p.Headings[i], headingFallback)
	}
	return StyleBag{
		table: p.Table,
		md: mdColors{
			Headings: [6]string{
				hexOf(headings[0]), hexOf(headings[1]), hexOf(headings[2]),
				hexOf(headings[3]), hexOf(headings[4]), hexOf(headings[5]),
			},
			Link:            hexOf(p.Link),
			LinkURL:         hexOf(p.LinkURL),
			LinkTitle:       hexOf(firstColor(p.LinkTitle, headingFallback)),
			Code:            hexOf(p.Code),
			CodeBlock:       hexOf(p.CodeBlock),
			CodeBG:          hexOf(p.CodeBG),
			CodeBlockBorder: hexOf(p.CodeBlockBorder),
			Quote:           hexOf(p.Quote),
			QuoteBorder:     hexOf(p.QuoteBorder),
			HR:              hexOf(p.Rule),
			ListBullet:      hexOf(p.ListBullet),
			ListEnumeration: hexOf(p.ListEnumeration),
			TaskChecked:     hexOf(p.TaskChecked),
			TaskUnchecked:   hexOf(p.TaskUnchecked),
			Emph:            hexOf(p.Emph),
			Strong:          hexOf(p.Strong),
			Image:           hexOf(p.Image),
			ImageText:       hexOf(p.ImageText),
			Text:            hexOf(text),
			Muted:           hexOf(p.Muted),
			Dim:             hexOf(p.Dim),
		},
		syntax: syntaxColors{
			Comment:     hexOf(p.Syntax.Comment),
			Keyword:     hexOf(p.Syntax.Keyword),
			Function:    hexOf(p.Syntax.Function),
			Variable:    hexOf(p.Syntax.Variable),
			String:      hexOf(p.Syntax.String),
			Number:      hexOf(p.Syntax.Number),
			Type:        hexOf(p.Syntax.Type),
			Operator:    hexOf(p.Syntax.Operator),
			Punctuation: hexOf(p.Syntax.Punctuation),
		},
	}
}

// TableBorders is the set of glyphs a table grid is drawn with. A zero
// glyph falls back to the matching glyph of TableBox, so a custom set
// only names the glyphs it changes.
type TableBorders struct {
	Horizontal, Vertical                       rune
	TopLeft, TopRight, BottomLeft, BottomRight rune
	TopT, BottomT, LeftT, RightT, Cross        rune
}

// The preset border sets. TableBox is the default.
var (
	TableBox     = TableBorders{'─', '│', '┌', '┐', '└', '┘', '┬', '┴', '├', '┤', '┼'}
	TableASCII   = TableBorders{'-', '|', '+', '+', '+', '+', '+', '+', '+', '+', '+'}
	TableDouble  = TableBorders{'═', '║', '╔', '╗', '╚', '╝', '╦', '╩', '╠', '╣', '╬'}
	TableRounded = TableBorders{'─', '│', '╭', '╮', '╰', '╯', '┬', '┴', '├', '┤', '┼'}
)

// filled returns the set with every unset glyph replaced by its box glyph.
func (b TableBorders) filled() TableBorders {
	out := b
	pick := func(got, box rune) rune {
		if got != 0 {
			return got
		}
		return box
	}
	out.Horizontal = pick(b.Horizontal, TableBox.Horizontal)
	out.Vertical = pick(b.Vertical, TableBox.Vertical)
	out.TopLeft = pick(b.TopLeft, TableBox.TopLeft)
	out.TopRight = pick(b.TopRight, TableBox.TopRight)
	out.BottomLeft = pick(b.BottomLeft, TableBox.BottomLeft)
	out.BottomRight = pick(b.BottomRight, TableBox.BottomRight)
	out.TopT = pick(b.TopT, TableBox.TopT)
	out.BottomT = pick(b.BottomT, TableBox.BottomT)
	out.LeftT = pick(b.LeftT, TableBox.LeftT)
	out.RightT = pick(b.RightT, TableBox.RightT)
	out.Cross = pick(b.Cross, TableBox.Cross)
	return out
}

// TableStyle configures how a table renders. The zero value is the
// default: box borders, one cell of padding, dividers between rows,
// natural column widths capped by the render width.
type TableStyle struct {
	// Borders is the glyph set. Zero glyphs fall back to TableBox.
	Borders TableBorders
	// BorderColor paints the grid. Unset falls back to
	// Palette.CodeBlockBorder.
	BorderColor ranch.Color
	// MaxWidth caps the table width in cells. Zero means the render
	// width.
	MaxWidth int
	// Padding is the blank cells between cell text and its borders.
	// Zero means one.
	Padding int
	// HideRowDividers drops the divider line between body rows. The
	// header divider always stays.
	HideRowDividers bool
	// FillWidth spreads slack over the columns so the grid fills the
	// available width. Off keeps natural widths, which only grow as
	// longer cells stream in.
	FillWidth bool
}

// WithTable returns the bag with its table style replaced.
func (b StyleBag) WithTable(s TableStyle) StyleBag {
	b.table = s
	return b
}

// Thinking returns the palette restyled for a thinking row: the base text runs
// in thinking with italic, while code fences, syntax, and headings keep their
// normal colors so a thought that quotes code still scans.
func (b StyleBag) Thinking(thinking ranch.Color) StyleBag {
	b.md.Text = hexOf(thinking)
	b.baseItalic = true
	return b
}

// firstSet returns the first token a theme actually set, or the empty string
// when it set none of them. The empty string is an answer rather than a gap: it
// paints in the terminal's own foreground, which is what a theme that omits a
// token asks for.
func firstSet(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
