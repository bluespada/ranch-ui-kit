package main

import (
	"github.com/bluespada/ranch"
	uikit "github.com/bluespada/ranch-ui-kit"
	"github.com/bluespada/ranch-ui-kit/components/markdown"
)

// agyColors is the Antigravity CLI palette read from the pane's ANSI escapes:
// bright black for muted text and rules, blue for the transcript prompt, bright
// blue for the title and inline commands, green/red for tool status bullets,
// and yellow for the Ran/Bash label and the auto mode.
func agyColors() uikit.Colors {
	return uikit.Colors{
		Background:   ranch.Palette(16),
		Surface:      ranch.Palette(236),
		SurfaceAlt:   ranch.Palette(237),
		Foreground:   ranch.Palette(7),
		Muted:        ranch.Palette(8),
		Dim:          ranch.Palette(8),
		Accent:       ranch.Palette(12),
		Secondary:    ranch.Palette(4),
		Danger:       ranch.Palette(1),
		Warning:      ranch.Palette(3),
		Success:      ranch.Palette(2),
		Info:         ranch.Palette(4),
		Border:       ranch.Palette(8),
		BorderActive: ranch.Palette(12),
		BorderSubtle: ranch.Palette(8),
		GlitchA:      ranch.Palette(1),
		GlitchB:      ranch.Palette(12),
		Diff: uikit.DiffColors{
			Added:               ranch.Palette(2),
			Removed:             ranch.Palette(1),
			Context:             ranch.Palette(8),
			HunkHeader:          ranch.Palette(12),
			HighlightAdded:      ranch.Palette(2),
			HighlightRemoved:    ranch.Palette(1),
			AddedBg:             ranch.Palette(22),
			RemovedBg:           ranch.Palette(52),
			ContextBg:           ranch.Palette(236),
			LineNumber:          ranch.Palette(8),
			AddedLineNumberBg:   ranch.Palette(22),
			RemovedLineNumberBg: ranch.Palette(52),
		},
		Markdown: markdown.Palette{
			Headings:        [6]ranch.Color{ranch.Palette(12), ranch.Palette(12), ranch.Palette(12), ranch.Palette(12), ranch.Palette(12), ranch.Palette(12)},
			Link:            ranch.Palette(12),
			LinkURL:         ranch.Palette(8),
			LinkTitle:       ranch.Palette(7),
			Code:            ranch.Palette(12),
			CodeBlock:       ranch.Palette(7),
			CodeBG:          ranch.Palette(236),
			CodeBlockBorder: ranch.Palette(8),
			Quote:           ranch.Palette(8),
			QuoteBorder:     ranch.Palette(8),
			Rule:            ranch.Palette(8),
			ListBullet:      ranch.Palette(7),
			ListEnumeration: ranch.Palette(7),
			TaskChecked:     ranch.Palette(2),
			TaskUnchecked:   ranch.Palette(8),
			Emph:            ranch.Palette(7),
			Strong:          ranch.Palette(7),
			Image:           ranch.Palette(12),
			ImageText:       ranch.Palette(8),
			Text:            ranch.Palette(7),
			Muted:           ranch.Palette(8),
			Dim:             ranch.Palette(8),
			Syntax: markdown.SyntaxPalette{
				Comment:     ranch.Palette(8),
				Keyword:     ranch.Palette(12),
				Function:    ranch.Palette(12),
				Variable:    ranch.Palette(7),
				String:      ranch.Palette(2),
				Number:      ranch.Palette(3),
				Type:        ranch.Palette(12),
				Operator:    ranch.Palette(3),
				Punctuation: ranch.Palette(7),
			},
		},
	}
}

// agyTheme is the Antigravity palette as the default theme of this example.
var agyTheme = uikit.NewTheme("agy", agyColors())
