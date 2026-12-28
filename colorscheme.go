package uikit

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/bluespada/ranch"
	"github.com/bluespada/ranch-ui-kit/components/markdown"
)

// A Scheme declares a theme as data: Vars holds the raw hue scales, and Colors
// maps semantic names onto them. A color value is either a hex color
// ("#7AA2F7") or a reference to a ramp step ("$primary.400"). A reference may
// carry an alpha percent ("$primary.400/20"); terminal cells have no alpha
// channel, so Resolve blends it onto the background color.
//
// Typical use:
//
//	var TokyoNight = uikit.Scheme{
//	    Name: "tokyo-night",
//	    Vars: uikit.Vars{
//	        "grey":    uikit.Ramp{1100: "#1A1B26"},
//	        "primary": uikit.Ramp{400: "#7AA2F7"},
//	    },
//	    Colors: map[string]string{
//	        "background": "$grey.1100",
//	        "accent":     "$primary.400",
//	        "overlay":    "$primary.400/20",
//	    },
//	}
//
//	theme, err := TokyoNight.Resolve()
type Scheme struct {
	// Name is the theme name SetTheme and Options.DefaultTheme match.
	Name string
	// Vars are the hue scales references resolve against, keyed by ramp name.
	Vars Vars
	// Colors are the semantic colors: name to hex color or "$ramp.step"
	// reference with an optional "/percent" alpha suffix.
	Colors map[string]string
}

// Vars maps a ramp name to its steps, e.g. "primary" to its Ramp.
type Vars map[string]Ramp

// Ramp maps a step to a hex color. 100 is the lightest step and 1200 the
// darkest.
type Ramp map[int]string

// Semantic color names that Scheme.Resolve maps onto Colors. A scheme may
// define any other color names for Token lookups. The ones a scheme leaves
// out fall back to the base palette.
const (
	ColorBackground   = "background"
	ColorSurface      = "surface"
	ColorSurfaceAlt   = "surface-alt"
	ColorForeground   = "foreground"
	ColorMuted        = "muted"
	ColorAccent       = "accent"
	ColorSecondary    = "secondary"
	ColorDanger       = "danger"
	ColorWarning      = "warning"
	ColorSuccess      = "success"
	ColorInfo         = "info"
	ColorBorder       = "border"
	ColorBorderActive = "border-active"
	ColorBorderSubtle = "border-subtle"
	ColorGlitchA      = "glitch-a"
	ColorGlitchB      = "glitch-b"
)

// Interaction and surface color names that Scheme.Resolve maps onto Colors.
// A scheme sets any of them; the ones it leaves out fall back to derived
// colors, so an existing theme keeps its look.
const (
	// ColorSelectedBg and ColorSelectedFg paint a selected row's background and
	// text, such as an active list item or a picked option.
	ColorSelectedBg = "selected-bg"
	ColorSelectedFg = "selected-fg"
	// ColorHoverBg paints a hovered row and ColorFocusBg a focused input row.
	ColorHoverBg = "hover-bg"
	ColorFocusBg = "focus-bg"
	// ColorSearchMatchBg and ColorSearchMatchFg paint a transcript search match
	// and its current match.
	ColorSearchMatchBg = "search-match-bg"
	ColorSearchMatchFg = "search-match-fg"
	// ColorMessageUserBg and ColorMessageUserFg paint the user message row,
	// ColorMessageCustomBg and ColorMessageCustomFg a hook-injected row, and
	// ColorMessageCustomLabel that row's type label.
	ColorMessageUserBg      = "message-user-bg"
	ColorMessageUserFg      = "message-user-fg"
	ColorMessageCustomBg    = "message-custom-bg"
	ColorMessageCustomFg    = "message-custom-fg"
	ColorMessageCustomLabel = "message-custom-label"
	// ColorToolPendingBg, ColorToolSuccessBg, and ColorToolErrorBg paint a tool
	// execution box by state, ColorToolTitle its title, and ColorToolOutput its
	// output text.
	ColorToolPendingBg = "tool-pending-bg"
	ColorToolSuccessBg = "tool-success-bg"
	ColorToolErrorBg   = "tool-error-bg"
	ColorToolTitle     = "tool-title"
	ColorToolOutput    = "tool-output"
	// ColorThinkingFg paints thinking block text.
	ColorThinkingFg = "thinking-fg"
	// ColorScrollbarTrack and ColorScrollbarThumb paint the scrollbar track and
	// its thumb.
	ColorScrollbarTrack = "scrollbar-track"
	ColorScrollbarThumb = "scrollbar-thumb"
	// ColorBgRaised paints a raised surface above SurfaceAlt and ColorBgDeep a
	// surface deeper than Background, such as a popover over a dialog.
	ColorBgRaised = "bg-raised"
	ColorBgDeep   = "bg-deep"
	// ColorBorderStrong draws a strong border, ColorBorderFocus the focused
	// outline, and ColorBorderInverse a border that reverses the text color.
	ColorBorderStrong  = "border-strong"
	ColorBorderFocus   = "border-focus"
	ColorBorderInverse = "border-inverse"
	// ColorDangerBg, ColorWarningBg, ColorSuccessBg, and ColorInfoBg paint a
	// status banner background.
	ColorDangerBg  = "danger-bg"
	ColorWarningBg = "warning-bg"
	ColorSuccessBg = "success-bg"
	ColorInfoBg    = "info-bg"
	// ColorAccentFg is text drawn on an accent fill and ColorAccentHover the
	// accent fill while hovered.
	ColorAccentFg    = "accent-fg"
	ColorAccentHover = "accent-hover"
	// ColorTextFaint is text quieter than Muted, ColorTextDim text quieter
	// than TextFaint, and ColorTextInverse text that contrasts with the
	// foreground.
	ColorTextFaint   = "text-faint"
	ColorTextDim     = "text-dim"
	ColorTextInverse = "text-inverse"
)

// Diff color names that Scheme.Resolve maps onto Colors.Diff. A scheme may
// set any of them; the ones it leaves out fall back to the status colors and
// the background.
const (
	ColorDiffAdded               = "diff-added"
	ColorDiffRemoved             = "diff-removed"
	ColorDiffContext             = "diff-context"
	ColorDiffHunkHeader          = "diff-hunk-header"
	ColorDiffHighlightAdded      = "diff-highlight-added"
	ColorDiffHighlightRemoved    = "diff-highlight-removed"
	ColorDiffAddedBg             = "diff-added-bg"
	ColorDiffRemovedBg           = "diff-removed-bg"
	ColorDiffContextBg           = "diff-context-bg"
	ColorDiffLineNumber          = "diff-line-number"
	ColorDiffAddedLineNumberBg   = "diff-added-line-number-bg"
	ColorDiffRemovedLineNumberBg = "diff-removed-line-number-bg"
)

// Markdown color names that Scheme.Resolve maps onto Colors.Markdown. A scheme
// may set any of them; the ones it leaves out fall back to the base palette.
const (
	// ColorHeading is the shared heading color; ColorHeading1 through
	// ColorHeading6 override one level.
	ColorHeading  = "md-heading"
	ColorHeading1 = "md-heading-1"
	ColorHeading2 = "md-heading-2"
	ColorHeading3 = "md-heading-3"
	ColorHeading4 = "md-heading-4"
	ColorHeading5 = "md-heading-5"
	ColorHeading6 = "md-heading-6"
	// ColorLink, ColorLinkURL, and ColorLinkTitle style link text, its printed
	// address, and its quoted title.
	ColorLink      = "md-link"
	ColorLinkURL   = "md-link-url"
	ColorLinkTitle = "md-link-title"
	// ColorCode styles inline code, ColorCodeBlock code block body text,
	// ColorCodeBG the code block background, and ColorCodeBlockBorder code
	// block and table borders.
	ColorCode            = "md-code"
	ColorCodeBlock       = "md-code-block"
	ColorCodeBG          = "md-code-bg"
	ColorCodeBlockBorder = "md-code-block-border"
	// ColorQuote styles quoted text and ColorQuoteBorder its left bar.
	ColorQuote       = "md-quote"
	ColorQuoteBorder = "md-quote-border"
	// ColorRule styles thematic breaks, ColorListBullet list markers, and
	// ColorTaskChecked and ColorTaskUnchecked task list boxes.
	ColorRule          = "md-rule"
	ColorListBullet    = "md-list-bullet"
	ColorTaskChecked   = "md-task-checked"
	ColorTaskUnchecked = "md-task-unchecked"
	// ColorListEnumeration styles the number of an ordered list item.
	ColorListEnumeration = "md-list-enumeration"
	// ColorEmph and ColorStrong style emphasized and strong text; ColorImage
	// and ColorImageText style an image's alt text and its URL.
	ColorEmph      = "md-emph"
	ColorStrong    = "md-strong"
	ColorImage     = "md-image"
	ColorImageText = "md-image-text"
	// ColorDim is the dim secondary text color.
	ColorDim = "md-dim"
)

// Syntax highlighting color names that Scheme.Resolve maps onto
// Colors.Markdown.Syntax.
const (
	ColorSyntaxComment     = "syntax-comment"
	ColorSyntaxKeyword     = "syntax-keyword"
	ColorSyntaxFunction    = "syntax-function"
	ColorSyntaxVariable    = "syntax-variable"
	ColorSyntaxString      = "syntax-string"
	ColorSyntaxNumber      = "syntax-number"
	ColorSyntaxType        = "syntax-type"
	ColorSyntaxOperator    = "syntax-operator"
	ColorSyntaxPunctuation = "syntax-punctuation"
)

var (
	// ErrBadReference is returned for a color value that is neither a hex
	// color nor a "$ramp.step" reference.
	ErrBadReference = errors.New("uikit: bad color reference")
	// ErrUnknownRamp is returned when a reference names no ramp in Vars.
	ErrUnknownRamp = errors.New("uikit: unknown color ramp")
	// ErrUnknownStep is returned when a reference names no step in its ramp.
	ErrUnknownStep = errors.New("uikit: unknown color ramp step")
	// ErrBadAlpha is returned when a reference's alpha percent is not 0 to 100.
	ErrBadAlpha = errors.New("uikit: alpha percent out of range")
)

// Resolved is a Scheme resolved into concrete terminal colors. It implements
// Theme, so it passes straight into Options.Themes and SetTheme. It wraps an
// internal pointer, so two Resolved values compare equal only when they came
// from the same Resolve call and comparing themes never panics.
type Resolved struct {
	data *resolvedData
}

// resolvedData is the shared state behind a Resolved theme.
type resolvedData struct {
	name   string
	colors Colors
	tokens map[string]ranch.Color
}

// Name implements Theme.
func (r Resolved) Name() string {
	if r.data == nil {
		return ""
	}
	return r.data.name
}

// Colors implements Theme, returning the palette mapped from the semantic
// colors background, surface, foreground, muted, accent, danger, glitch-a, and
// glitch-b. Names the scheme leaves out stay zero.
func (r Resolved) Colors() Colors {
	if r.data == nil {
		return Colors{}
	}
	return r.data.colors
}

// Token reports the resolved color for a semantic color name, including names
// outside the Colors palette.
func (r Resolved) Token(name string) (ranch.Color, bool) {
	if r.data == nil {
		return 0, false
	}
	color, ok := r.data.tokens[name]
	return color, ok
}

// Theme resolves the scheme into a theme for Options.Themes and SetTheme. A
// scheme defined in code has fixed references, so MustResolve panics on an
// invalid scheme, the same way DefaultTheme does.
func (s Scheme) MustResolve() Resolved {
	resolved, err := s.Resolve()
	if err != nil {
		panic(fmt.Sprintf("uikit: invalid scheme %q: %v", s.Name, err))
	}
	return resolved
}

// Resolve turns the scheme's references into colors. Alpha references blend
// onto the scheme's background color, or black when the scheme defines no
// background color.
func (s Scheme) Resolve() (Resolved, error) {
	background := ranch.RGB(0, 0, 0)
	if value, ok := s.Colors[ColorBackground]; ok {
		color, _, err := s.resolveValue(value, background)
		if err != nil {
			return Resolved{}, fmt.Errorf("%s: %w", ColorBackground, err)
		}
		background = color
	}
	tokens := make(map[string]ranch.Color, len(s.Colors))
	for name, value := range s.Colors {
		color, _, err := s.resolveValue(value, background)
		if err != nil {
			return Resolved{}, fmt.Errorf("%s: %w", name, err)
		}
		tokens[name] = color
	}
	colors := Colors{
		Background: tokens[ColorBackground],
		Surface:    tokens[ColorSurface],
		Foreground: tokens[ColorForeground],
		Muted:      tokens[ColorMuted],
		Accent:     tokens[ColorAccent],
		Danger:     tokens[ColorDanger],
		GlitchA:    tokens[ColorGlitchA],
		GlitchB:    tokens[ColorGlitchB],
	}
	colors = resolveRoles(tokens, colors)
	colors.Markdown = resolveMarkdown(tokens, colors)
	return Resolved{data: &resolvedData{name: s.Name, tokens: tokens, colors: colors}}, nil
}

// resolveRoles fills the extended palette from the tokens a scheme sets and
// falls back to the base colors for the ones it leaves out, so a scheme that
// only defines background, foreground, accent, and danger still gets surface
// levels, status colors, borders, and a diff palette.
func resolveRoles(tokens map[string]ranch.Color, colors Colors) Colors {
	pick := func(name string, fallback ranch.Color) ranch.Color {
		if color, ok := tokens[name]; ok {
			return color
		}
		return fallback
	}
	colors.SurfaceAlt = pick(ColorSurfaceAlt, blendColor(colors.Surface, colors.Foreground, 0.06))
	colors.Secondary = pick(ColorSecondary, colors.Accent)
	colors.Warning = pick(ColorWarning, colors.Danger)
	colors.Success = pick(ColorSuccess, colors.GlitchB)
	colors.Info = pick(ColorInfo, colors.GlitchB)
	colors.Border = pick(ColorBorder, colors.Muted)
	colors.BorderActive = pick(ColorBorderActive, colors.Accent)
	colors.BorderSubtle = pick(ColorBorderSubtle, blendColor(colors.Surface, colors.Muted, 0.45))
	colors.SelectedBg = pick(ColorSelectedBg, blendColor(colors.Accent, colors.Background, 0.20))
	colors.SelectedFg = pick(ColorSelectedFg, colors.Foreground)
	colors.HoverBg = pick(ColorHoverBg, blendColor(colors.SurfaceAlt, colors.Foreground, 0.06))
	colors.FocusBg = pick(ColorFocusBg, blendColor(colors.SurfaceAlt, colors.Accent, 0.08))
	colors.SearchMatchBg = pick(ColorSearchMatchBg, blendColor(colors.Background, colors.Warning, 0.28))
	colors.SearchMatchFg = pick(ColorSearchMatchFg, colors.Foreground)
	colors.MessageUserBg = pick(ColorMessageUserBg, colors.SurfaceAlt)
	colors.MessageUserFg = pick(ColorMessageUserFg, colors.Foreground)
	colors.MessageCustomBg = pick(ColorMessageCustomBg, blendColor(colors.Surface, colors.Secondary, 0.08))
	colors.MessageCustomFg = pick(ColorMessageCustomFg, colors.Foreground)
	colors.MessageCustomLabel = pick(ColorMessageCustomLabel, colors.Secondary)
	colors.ToolPendingBg = pick(ColorToolPendingBg, colors.SurfaceAlt)
	colors.ToolSuccessBg = pick(ColorToolSuccessBg, blendColor(colors.Background, colors.Success, 0.16))
	colors.ToolErrorBg = pick(ColorToolErrorBg, blendColor(colors.Background, colors.Danger, 0.16))
	colors.ToolTitle = pick(ColorToolTitle, colors.Foreground)
	colors.ToolOutput = pick(ColorToolOutput, colors.Muted)
	colors.ThinkingFg = pick(ColorThinkingFg, colors.Muted)
	colors.ScrollbarTrack = pick(ColorScrollbarTrack, colors.Surface)
	colors.ScrollbarThumb = pick(ColorScrollbarThumb, colors.Border)
	colors.BgRaised = pick(ColorBgRaised, blendColor(colors.SurfaceAlt, colors.Foreground, 0.06))
	colors.BgDeep = pick(ColorBgDeep, blendColor(colors.Background, colors.Danger, 0.0))
	colors.BorderStrong = pick(ColorBorderStrong, colors.BorderActive)
	colors.BorderFocus = pick(ColorBorderFocus, colors.Accent)
	colors.BorderInverse = pick(ColorBorderInverse, colors.Background)
	colors.DangerBg = pick(ColorDangerBg, blendColor(colors.Background, colors.Danger, 0.18))
	colors.WarningBg = pick(ColorWarningBg, blendColor(colors.Background, colors.Warning, 0.18))
	colors.SuccessBg = pick(ColorSuccessBg, blendColor(colors.Background, colors.Success, 0.18))
	colors.InfoBg = pick(ColorInfoBg, blendColor(colors.Background, colors.Info, 0.18))
	colors.AccentFg = pick(ColorAccentFg, colors.Background)
	colors.AccentHover = pick(ColorAccentHover, blendColor(colors.Accent, colors.Foreground, 0.12))
	colors.TextFaint = pick(ColorTextFaint, blendColor(colors.Muted, colors.Background, 0.25))
	colors.Dim = pick(ColorTextDim, blendColor(colors.Muted, colors.Background, 0.40))
	colors.TextInverse = pick(ColorTextInverse, colors.Background)
	colors.Diff = DiffColors{
		Added:               pick(ColorDiffAdded, colors.Success),
		Removed:             pick(ColorDiffRemoved, colors.Danger),
		Context:             pick(ColorDiffContext, colors.Muted),
		HunkHeader:          pick(ColorDiffHunkHeader, colors.Accent),
		HighlightAdded:      pick(ColorDiffHighlightAdded, colors.Success),
		HighlightRemoved:    pick(ColorDiffHighlightRemoved, colors.Danger),
		AddedBg:             pick(ColorDiffAddedBg, blendColor(colors.Background, colors.Success, 0.18)),
		RemovedBg:           pick(ColorDiffRemovedBg, blendColor(colors.Background, colors.Danger, 0.18)),
		ContextBg:           pick(ColorDiffContextBg, colors.Surface),
		LineNumber:          pick(ColorDiffLineNumber, colors.Muted),
		AddedLineNumberBg:   pick(ColorDiffAddedLineNumberBg, blendColor(colors.Background, colors.Success, 0.30)),
		RemovedLineNumberBg: pick(ColorDiffRemovedLineNumberBg, blendColor(colors.Background, colors.Danger, 0.30)),
	}
	return colors
}

// resolveMarkdown builds the markdown and syntax palette from the resolved
// tokens, falling back to the base palette for every name the scheme leaves
// out so a theme that only sets background and accent still renders markdown.
func resolveMarkdown(tokens map[string]ranch.Color, colors Colors) markdown.Palette {
	pick := func(name string, fallback ranch.Color) ranch.Color {
		if color, ok := tokens[name]; ok {
			return color
		}
		return fallback
	}
	heading := pick(ColorHeading, colors.Accent)
	headingLevel := func(level int, name string) ranch.Color {
		return pick(name, heading)
	}
	link := pick(ColorLink, colors.Accent)
	code := pick(ColorCode, colors.GlitchB)
	quote := pick(ColorQuote, colors.Muted)
	rule := pick(ColorRule, colors.Muted)
	return markdown.Palette{
		Headings: [6]ranch.Color{
			headingLevel(1, ColorHeading1),
			headingLevel(2, ColorHeading2),
			headingLevel(3, ColorHeading3),
			headingLevel(4, ColorHeading4),
			headingLevel(5, ColorHeading5),
			headingLevel(6, ColorHeading6),
		},
		Link:            link,
		LinkURL:         pick(ColorLinkURL, colors.Muted),
		LinkTitle:       pick(ColorLinkTitle, heading),
		Code:            code,
		CodeBlock:       pick(ColorCodeBlock, colors.Foreground),
		CodeBG:          pick(ColorCodeBG, colors.Surface),
		CodeBlockBorder: pick(ColorCodeBlockBorder, colors.Muted),
		Quote:           quote,
		QuoteBorder:     pick(ColorQuoteBorder, colors.Accent),
		Rule:            rule,
		ListBullet:      pick(ColorListBullet, colors.Accent),
		ListEnumeration: pick(ColorListEnumeration, pick(ColorListBullet, colors.Accent)),
		TaskChecked:     pick(ColorTaskChecked, colors.GlitchB),
		TaskUnchecked:   pick(ColorTaskUnchecked, colors.Muted),
		Emph:            pick(ColorEmph, colors.Muted),
		Strong:          pick(ColorStrong, colors.Foreground),
		Image:           pick(ColorImage, link),
		ImageText:       pick(ColorImageText, colors.Muted),
		Text:            colors.Foreground,
		Muted:           colors.Muted,
		Dim:             pick(ColorDim, colors.Dim),
		Syntax: markdown.SyntaxPalette{
			Comment:     pick(ColorSyntaxComment, colors.Muted),
			Keyword:     pick(ColorSyntaxKeyword, colors.Accent),
			Function:    pick(ColorSyntaxFunction, colors.GlitchB),
			Variable:    pick(ColorSyntaxVariable, colors.Foreground),
			String:      pick(ColorSyntaxString, colors.GlitchB),
			Number:      pick(ColorSyntaxNumber, colors.Danger),
			Type:        pick(ColorSyntaxType, colors.Accent),
			Operator:    pick(ColorSyntaxOperator, colors.Danger),
			Punctuation: pick(ColorSyntaxPunctuation, colors.Muted),
		},
	}
}

// resolveValue turns one color value into a color. alpha reports whether the
// value carried an alpha percent.
func (s Scheme) resolveValue(value string, background ranch.Color) (ranch.Color, bool, error) {
	if strings.HasPrefix(value, "#") {
		color, alpha, err := parseHex(value)
		if err != nil {
			return 0, false, err
		}
		return blendColor(background, color, alpha), alpha < 1, nil
	}
	if !strings.HasPrefix(value, "$") {
		return 0, false, fmt.Errorf("%w: %q", ErrBadReference, value)
	}
	ref := strings.TrimPrefix(value, "$")
	alphaPercent := 100.0
	if slash := strings.IndexByte(ref, '/'); slash >= 0 {
		parsed, err := strconv.ParseFloat(ref[slash+1:], 64)
		if err != nil || parsed < 0 || parsed > 100 {
			return 0, false, fmt.Errorf("%w: %q", ErrBadAlpha, value)
		}
		alphaPercent = parsed
		ref = ref[:slash]
	}
	dot := strings.LastIndexByte(ref, '.')
	if dot <= 0 || dot == len(ref)-1 {
		return 0, false, fmt.Errorf("%w: %q", ErrBadReference, value)
	}
	rampName, stepText := ref[:dot], ref[dot+1:]
	step, err := strconv.Atoi(stepText)
	if err != nil {
		return 0, false, fmt.Errorf("%w: %q", ErrUnknownStep, value)
	}
	ramp, ok := s.Vars[rampName]
	if !ok {
		return 0, false, fmt.Errorf("%w: %q", ErrUnknownRamp, rampName)
	}
	hex, ok := ramp[step]
	if !ok {
		return 0, false, fmt.Errorf("%w: %q", ErrUnknownStep, value)
	}
	color, hexAlpha, err := parseHex(hex)
	if err != nil {
		return 0, false, err
	}
	// The reference alpha multiplies any alpha written in the ramp's hex.
	alpha := alphaPercent / 100 * hexAlpha
	return blendColor(background, color, alpha), alpha < 1, nil
}

// parseHex parses "#RGB", "#RRGGBB", or "#RRGGBBAA" and returns the color and
// its alpha from 0 to 1.
func parseHex(value string) (ranch.Color, float64, error) {
	digits := strings.TrimPrefix(value, "#")
	switch len(digits) {
	case 3, 6:
		color := ranch.ColorHex(value)
		if color == ranch.ColorDefault {
			return 0, 0, fmt.Errorf("%w: %q", ErrBadReference, value)
		}
		return color, 1, nil
	case 8:
		color := ranch.ColorHex("#" + digits[:6])
		if color == ranch.ColorDefault {
			return 0, 0, fmt.Errorf("%w: %q", ErrBadReference, value)
		}
		alphaByte, err := strconv.ParseUint(digits[6:], 16, 8)
		if err != nil {
			return 0, 0, fmt.Errorf("%w: %q", ErrBadReference, value)
		}
		return color, float64(alphaByte) / 255, nil
	default:
		return 0, 0, fmt.Errorf("%w: %q", ErrBadReference, value)
	}
}

// blendColor mixes base toward fg by alpha, so alpha 0 is the base and alpha 1
// is the full fg color. Colors without RGB channels keep fg.
func blendColor(base, fg ranch.Color, alpha float64) ranch.Color {
	br, bg, bb, ok := base.RGB()
	if !ok {
		return fg
	}
	fr, fgg, fb, ok := fg.RGB()
	if !ok {
		return fg
	}
	alpha = math.Max(0, math.Min(alpha, 1))
	mix := func(b, f uint8) uint8 {
		return uint8(math.Round(float64(b) + (float64(f)-float64(b))*alpha))
	}
	return ranch.RGB(mix(br, fr), mix(bg, fgg), mix(bb, fb))
}
