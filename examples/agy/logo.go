package main

import "github.com/bluespada/ranch"

// fgSpan is a styled run with a foreground 256-color index.
func fgSpan(text string, color uint8) ranch.Span {
	return ranch.Span{Text: text, Style: ranch.TextStyle{Color: ranch.Palette(color)}}
}

// fgbgSpan is a styled run with foreground and background 256-color indexes.
func fgbgSpan(text string, fg, bg uint8) ranch.Span {
	return ranch.Span{Text: text, Style: ranch.TextStyle{Color: ranch.Palette(fg), Background: ranch.Palette(bg)}}
}

// agyLogo is the five-row gradient block logo from the Antigravity CLI header.
// The leading spaces center each row in the 14-cell logo column.
var agyLogo = [][]ranch.Span{
	{
		{Text: "      "},
		fgSpan("▄", 179),
		fgbgSpan("▀", 208, 208),
		fgbgSpan("▀", 203, 209),
		fgSpan("▄", 203),
	},
	{
		{Text: "     "},
		fgbgSpan("▀", 149, 113),
		fgbgSpan("▀", 143, 107),
		fgbgSpan("▀", 173, 173),
		fgbgSpan("▀", 209, 209),
		fgbgSpan("▀▀", 203, 167),
	},
	{
		{Text: "    "},
		fgbgSpan("▀", 107, 113),
		fgbgSpan("▀", 71, 72),
		fgbgSpan("▀", 72, 68),
		fgSpan("▀", 67),
		fgSpan("▀", 103),
		fgbgSpan("▀", 98, 68),
		fgbgSpan("▀", 97, 62),
		fgbgSpan("▀", 132, 97),
	},
	{
		{Text: "   "},
		fgSpan("▄", 78),
		fgbgSpan("▀", 78, 74),
		fgbgSpan("▀", 73, 74),
		{Text: "    "},
		fgbgSpan("▀▀", 68, 69),
		fgSpan("▄", 68),
	},
	{
		{Text: "  "},
		fgSpan("▄", 75),
		fgbgSpan("▀", 79, 75),
		fgSpan("▀", 75),
		{Text: "      "},
		fgSpan("▀", 69),
		fgbgSpan("▀", 69, 69),
		fgSpan("▄", 69),
	},
}

// logoLine draws one logo row: the 14-cell logo column, a 4-cell gap, and the
// header text that starts at column 18 like the Antigravity CLI header.
func logoLine(spans []ranch.Span, rest ranch.Element) ranch.Element {
	return ranch.Box{
		Style: ranch.BoxStyle{Flex: ranch.StyleFlexRow, Gap: 4},
		Children: []ranch.Element{
			ranch.Box{
				Style:    ranch.BoxStyle{Width: 14},
				Children: []ranch.Element{ranch.Spans{Lines: [][]ranch.Span{spans}}},
			},
			rest,
		},
	}
}
