// Package uikit provides the app-level providers for ranch-ui-kit: themes,
// the active theme, and navigation transitions, passed once through MaterialKit
// and read from any component with UseTheme, UseColors, and UseTransition.
package uikit

import (
	"fmt"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit/components"
	"github.com/bluespada/ranch-ui-kit/components/markdown"
)

// Colors is a theme palette. Zero colors leave the terminal's own color in
// place.
type Colors struct {
	// Background is the app background and the color streaming text fades
	// from.
	Background ranch.Color
	// Surface is the color of panels and cards over the background.
	Surface ranch.Color
	// SurfaceAlt is the raised element surface over Surface: inputs, cards,
	// and nested panels.
	SurfaceAlt ranch.Color
	// Foreground is the default text color.
	Foreground ranch.Color
	// Muted is the color of secondary text and hints.
	Muted ranch.Color
	// Accent marks active items, progress bars, and focus.
	Accent ranch.Color
	// Secondary is the second accent, for secondary actions and highlights.
	Secondary ranch.Color
	// Danger marks errors and destructive actions, Warning marks caution, and
	// Success and Info mark positive and neutral status.
	Danger  ranch.Color
	Warning ranch.Color
	Success ranch.Color
	Info    ranch.Color
	// Border draws element outlines, BorderActive draws the focused outline,
	// and BorderSubtle draws dividers and quiet edges.
	Border       ranch.Color
	BorderActive ranch.Color
	BorderSubtle ranch.Color
	// GlitchA and GlitchB are the two glitch animation colors.
	GlitchA ranch.Color
	GlitchB ranch.Color
	// SelectedBg and SelectedFg paint a selected row's background and text.
	SelectedBg, SelectedFg ranch.Color
	// HoverBg paints a hovered row and FocusBg a focused input row.
	HoverBg, FocusBg ranch.Color
	// SearchMatchBg and SearchMatchFg paint a transcript search match.
	SearchMatchBg, SearchMatchFg ranch.Color
	// MessageUserBg and MessageUserFg paint a user message row, MessageCustomBg
	// and MessageCustomFg a hook-injected row, and MessageCustomLabel its label.
	MessageUserBg, MessageUserFg     ranch.Color
	MessageCustomBg, MessageCustomFg ranch.Color
	MessageCustomLabel               ranch.Color
	// ToolPendingBg, ToolSuccessBg, and ToolErrorBg paint a tool execution box
	// by state, ToolTitle its title, and ToolOutput its output text.
	ToolPendingBg, ToolSuccessBg, ToolErrorBg ranch.Color
	ToolTitle, ToolOutput                     ranch.Color
	// ThinkingFg paints thinking block text.
	ThinkingFg ranch.Color
	// ScrollbarTrack and ScrollbarThumb paint the scrollbar.
	ScrollbarTrack, ScrollbarThumb ranch.Color
	// BgRaised paints a raised surface above SurfaceAlt and BgDeep a surface
	// deeper than Background.
	BgRaised, BgDeep ranch.Color
	// BorderStrong draws a strong border, BorderFocus the focused outline, and
	// BorderInverse a border that reverses the text color.
	BorderStrong, BorderFocus, BorderInverse ranch.Color
	// DangerBg, WarningBg, SuccessBg, and InfoBg paint a status banner.
	DangerBg, WarningBg, SuccessBg, InfoBg ranch.Color
	// AccentFg is text on an accent fill and AccentHover the accent fill while
	// hovered.
	AccentFg, AccentHover ranch.Color
	// TextFaint is text quieter than Muted, Dim text quieter than TextFaint,
	// and TextInverse text contrasting with Foreground.
	TextFaint, TextInverse ranch.Color
	Dim                    ranch.Color
	// Diff is the code diff palette.
	Diff DiffColors
	// Markdown is the markdown and syntax highlighting palette.
	Markdown markdown.Palette
}

// DiffColors is the palette for code diffs: the added, removed, and context
// text colors, the hunk header, the highlighted added and removed spans, the
// row backgrounds, the line numbers, and the line number backgrounds.
type DiffColors struct {
	Added, Removed, Context, HunkHeader       ranch.Color
	HighlightAdded, HighlightRemoved          ranch.Color
	AddedBg, RemovedBg, ContextBg, LineNumber ranch.Color
	AddedLineNumberBg, RemovedLineNumberBg    ranch.Color
}

// MarkdownStyle returns the markdown and syntax palette in the form the
// components package renders with, using the theme's background as the fade
// target and its glitch colors for glitching runes.
func (c Colors) MarkdownStyle() components.MarkdownStyle {
	return components.MarkdownStyle{
		Palette:    c.Markdown,
		Background: c.Background,
		GlitchA:    c.GlitchA,
		GlitchB:    c.GlitchB,
	}
}

// StreamStyle returns the palette as the streaming text styles of the
// components package: foreground text, background fade target, glitch accents,
// and the accent progress bar.
func (c Colors) StreamStyle() components.TextStyle {
	return components.TextStyle{
		Foreground: c.Foreground,
		Muted:      c.Muted,
		Background: c.Background,
		GlitchA:    c.GlitchA,
		GlitchB:    c.GlitchB,
		Bar:        c.Accent,
	}
}

// TableStyle returns the theme's table palette: a bold header, the accent
// selection, muted footer and rules, and the horizontal variant.
func (c Colors) TableStyle() ranch.TableStyle {
	return ranch.TableStyle{
		Variant:            ranch.TableVariantHorizontal,
		BorderColor:        c.BorderSubtle,
		HeaderColor:        c.Foreground,
		HeaderBold:         true,
		SelectedColor:      c.Background,
		SelectedBackground: c.Accent,
		FooterColor:        c.Muted,
		SeparatorColor:     c.BorderSubtle,
		Responsive:         true,
	}
}

// DiffStyle returns the theme's diff palette in the form components.Diff
// paints with.
func (c Colors) DiffStyle() components.DiffStyle {
	return components.DiffStyle{
		Added:      c.Diff.Added,
		Removed:    c.Diff.Removed,
		Context:    c.Diff.Context,
		HunkHeader: c.Diff.HunkHeader,
		AddedBg:    c.Diff.AddedBg,
		RemovedBg:  c.Diff.RemovedBg,
		ContextBg:  c.Diff.ContextBg,
	}
}

// Theme is a named Colors palette. A custom theme implements Name and Colors,
// so an application can pass pointers or value types of its own.
type Theme interface {
	// Name is the unique theme name that Options.DefaultTheme and SetTheme
	// look up.
	Name() string
	// Colors returns the theme palette.
	Colors() Colors
}

// SimpleTheme is a Theme built from a name and a palette.
type SimpleTheme struct {
	// ThemeName is the name SetTheme and Options.DefaultTheme match.
	ThemeName string
	// Palette is the theme's colors.
	Palette Colors
}

// Name implements Theme.
func (t SimpleTheme) Name() string { return t.ThemeName }

// Colors implements Theme.
func (t SimpleTheme) Colors() Colors { return t.Palette }

// NewTheme returns a SimpleTheme with the given name and palette.
func NewTheme(name string, colors Colors) SimpleTheme {
	return SimpleTheme{ThemeName: name, Palette: colors}
}

// DefaultScheme is the built-in dark colorscheme in the Scheme format: a
// Tokyo Night navy background with warm white text, a blue accent, red danger
// and glitch color, a cyan glitch color, and an overlay at 20% alpha.
func DefaultScheme() Scheme {
	return Scheme{
		Name: "default",
		Vars: Vars{
			"grey": Ramp{
				100:  "#F5E0DC",
				200:  "#D5C9C8",
				300:  "#B4ACB2",
				400:  "#8E8A99",
				500:  "#6E6C85",
				600:  "#565F89",
				700:  "#3D4459",
				800:  "#2E3347",
				900:  "#24283B",
				1000: "#1E2030",
				1100: "#1A1B26",
				1200: "#16161E",
			},
			"primary": Ramp{
				100:  "#D6E2FF",
				200:  "#BFCFFF",
				300:  "#A6BFFC",
				400:  "#7AA2F7",
				500:  "#6486D4",
				600:  "#4E6BB0",
				700:  "#3B5189",
				800:  "#2A3A66",
				900:  "#1D2848",
				1000: "#141C33",
				1100: "#0D1222",
				1200: "#070A13",
			},
			"red": Ramp{
				100:  "#FFD9E0",
				200:  "#FFB3C1",
				300:  "#FF8DA1",
				400:  "#FF4D6D",
				500:  "#E03F5C",
				600:  "#B8324A",
				700:  "#8F2739",
				800:  "#661C29",
				900:  "#42121A",
				1000: "#2B0C11",
				1100: "#1A070A",
				1200: "#0D0305",
			},
			"cyan": Ramp{
				100:  "#CCF7FF",
				200:  "#99EFFF",
				300:  "#66E7FF",
				400:  "#00E5FF",
				500:  "#00BACC",
				600:  "#008F9E",
				700:  "#006670",
				800:  "#004048",
				900:  "#002429",
				1000: "#001418",
				1100: "#000A0C",
				1200: "#000405",
			},
		},
		Colors: map[string]string{
			ColorBackground:        "$grey.1100",
			ColorSurface:           "$grey.900",
			ColorSurfaceAlt:        "#292E42",
			ColorForeground:        "$grey.100",
			ColorMuted:             "$grey.600",
			ColorAccent:            "$primary.400",
			ColorSecondary:         "#BB9AF7",
			ColorDanger:            "$red.400",
			ColorWarning:           "#E0AF68",
			ColorSuccess:           "#9ECE6A",
			ColorInfo:              "#7DCFFF",
			ColorBorder:            "#3B4261",
			ColorBorderActive:      "$primary.400",
			ColorGlitchA:           "$red.400",
			ColorGlitchB:           "$cyan.400",
			ColorTextDim:           "#3E4461",
			"overlay":              "$primary.400/20",
			ColorSyntaxComment:     "#565F89",
			ColorSyntaxKeyword:     "#BB9AF7",
			ColorSyntaxFunction:    "#7AA2F7",
			ColorSyntaxVariable:    "#C0CAF5",
			ColorSyntaxString:      "#9ECE6A",
			ColorSyntaxNumber:      "#FF9E64",
			ColorSyntaxType:        "#7DCFFF",
			ColorSyntaxOperator:    "#89DDFF",
			ColorSyntaxPunctuation: "#9AA5CE",
		},
	}
}

// DefaultTheme is DefaultScheme resolved to terminal colors.
var DefaultTheme Theme = mustResolve(DefaultScheme())

// mustResolve resolves scheme or panics, for schemes defined in code.
func mustResolve(scheme Scheme) Resolved {
	resolved, err := scheme.Resolve()
	if err != nil {
		panic(fmt.Sprintf("uikit: invalid scheme %q: %v", scheme.Name, err))
	}
	return resolved
}
