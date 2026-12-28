package main

import (
	"github.com/bluespada/ranch"
	uikit "github.com/bluespada/ranch-ui-kit"
	"github.com/bluespada/ranch-ui-kit/components/markdown"
)

// claudeColors is the Claude Code dark palette read from the terminal's ANSI
// escapes: salmon 174 for the logo, grey 248 for secondary text, grey 244 for
// the input rules, grey 236 behind the prompt, white 231 for text, blue 153 for
// links and inline code, and pink 211 for the permission mode.
func claudeColors() uikit.Colors {
	logo := ranch.Palette(174)
	muted := ranch.Palette(248)
	rule := ranch.Palette(244)
	surface := ranch.Palette(236)
	text := ranch.Palette(231)
	link := ranch.Palette(153)
	permission := ranch.Palette(211)
	black := ranch.Palette(16)
	green := ranch.Palette(114)
	yellow := ranch.Palette(179)
	red := ranch.Palette(203)
	return uikit.Colors{
		Background:   black,
		Surface:      surface,
		SurfaceAlt:   ranch.Palette(237),
		Foreground:   text,
		Muted:        muted,
		Dim:          rule,
		Accent:       logo,
		Secondary:    permission,
		Danger:       red,
		Warning:      yellow,
		Success:      green,
		Info:         link,
		Border:       rule,
		BorderActive: logo,
		BorderSubtle: rule,
		GlitchA:      logo,
		GlitchB:      link,
		Diff: uikit.DiffColors{
			Added:               green,
			Removed:             red,
			Context:             muted,
			HunkHeader:          link,
			HighlightAdded:      green,
			HighlightRemoved:    red,
			AddedBg:             ranch.Palette(22),
			RemovedBg:           ranch.Palette(52),
			ContextBg:           surface,
			LineNumber:          rule,
			AddedLineNumberBg:   ranch.Palette(22),
			RemovedLineNumberBg: ranch.Palette(52),
		},
		Markdown: markdown.Palette{
			Headings:        [6]ranch.Color{text, text, text, text, text, text},
			Link:            link,
			LinkURL:         muted,
			LinkTitle:       text,
			Code:            link,
			CodeBlock:       text,
			CodeBG:          surface,
			CodeBlockBorder: rule,
			Quote:           muted,
			QuoteBorder:     rule,
			Rule:            rule,
			ListBullet:      text,
			TaskChecked:     link,
			TaskUnchecked:   muted,
			ListEnumeration: text,
			Emph:            muted,
			Strong:          text,
			Image:           link,
			ImageText:       muted,
			Text:            text,
			Muted:           muted,
			Dim:             rule,
			Syntax: markdown.SyntaxPalette{
				Comment:     rule,
				Keyword:     logo,
				Function:    link,
				Variable:    text,
				String:      green,
				Number:      yellow,
				Type:        link,
				Operator:    permission,
				Punctuation: muted,
			},
		},
	}
}

// claudeTheme is the Claude Code palette as the default theme of this example.
var claudeTheme = uikit.NewTheme("claude", claudeColors())
