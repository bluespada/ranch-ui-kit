package themes

import (
	"github.com/bluespada/ranch"
	uikit "github.com/bluespada/ranch-ui-kit"
)

// GraphiteScheme is the Graphite scheme.
var GraphiteScheme = uikit.Scheme{
	Name: "graphite",
	Vars: uikit.Vars{
		"grey":    uikit.RampFrom(ranch.ColorHex("7E8590")),
		"primary": uikit.RampFrom(ranch.ColorHex("8DB4D0")),
		"red":     uikit.RampFrom(ranch.ColorHex("E58888")),
		"cyan":    uikit.RampFrom(ranch.ColorHex("A8C6D4")),
	},
	Colors: map[string]string{
		uikit.ColorBackground:         "#1C1E22",
		uikit.ColorSurface:            "#2E333B",
		uikit.ColorSurfaceAlt:         "#383E47",
		uikit.ColorForeground:         "#D2D6DC",
		uikit.ColorMuted:              "#7E8590",
		uikit.ColorAccent:             "#8DB4D0",
		uikit.ColorSecondary:          "#BAABCB",
		uikit.ColorDanger:             "#E58888",
		uikit.ColorWarning:            "#CEC59D",
		uikit.ColorSuccess:            "#A7C59F",
		uikit.ColorInfo:               "#A8C6D4",
		uikit.ColorBorder:             "#434A54",
		uikit.ColorBorderActive:       "#8DB4D0",
		uikit.ColorGlitchA:            "#E58888",
		uikit.ColorGlitchB:            "#A8C6D4",
		uikit.ColorSelectedBg:         "#333C45",
		uikit.ColorSelectedFg:         "#D2D6DC",
		uikit.ColorHoverBg:            "#414750",
		uikit.ColorFocusBg:            "#414A55",
		uikit.ColorSearchMatchBg:      "#4E4D44",
		uikit.ColorSearchMatchFg:      "#D2D6DC",
		uikit.ColorMessageUserBg:      "#383E47",
		uikit.ColorMessageUserFg:      "#D2D6DC",
		uikit.ColorMessageCustomBg:    "#3C3F49",
		uikit.ColorMessageCustomFg:    "#D2D6DC",
		uikit.ColorMessageCustomLabel: "#BAABCB",
		uikit.ColorToolPendingBg:      "#383E47",
		uikit.ColorToolSuccessBg:      "#323936",
		uikit.ColorToolErrorBg:        "#3C2F32",
		uikit.ColorToolTitle:          "#D2D6DC",
		uikit.ColorToolOutput:         "#7E8590",
		uikit.ColorThinkingFg:         "#7E8590",
		uikit.ColorScrollbarTrack:     "#2E333B",
		uikit.ColorScrollbarThumb:     "#434A54",
		uikit.ColorBgRaised:           "#414750",
		uikit.ColorBgDeep:             "#181A1D",
		uikit.ColorBorderStrong:       "#8DB4D0",
		uikit.ColorBorderFocus:        "#8DB4D0",
		uikit.ColorBorderInverse:      "#1C1E22",
		uikit.ColorDangerBg:           "#403134",
		uikit.ColorWarningBg:          "#3C3C38",
		uikit.ColorSuccessBg:          "#353C39",
		uikit.ColorInfoBg:             "#353C42",
		uikit.ColorAccentFg:           "#1C1E22",
		uikit.ColorAccentHover:        "#95B8D1",
		uikit.ColorTextFaint:          "#666B75",
		uikit.ColorTextDim:            "#575C64",
		uikit.ColorTextInverse:        "#1C1E22",
		uikit.ColorSyntaxComment:      "#7E8590",
		uikit.ColorSyntaxKeyword:      "#BAABCB",
		uikit.ColorSyntaxFunction:     "#8DB4D0",
		uikit.ColorSyntaxVariable:     "#D2D6DC",
		uikit.ColorSyntaxString:       "#A7C59F",
		uikit.ColorSyntaxNumber:       "#CEC59D",
		uikit.ColorSyntaxType:         "#A8C6D4",
		uikit.ColorSyntaxOperator:     "#CCBEDD",
		uikit.ColorSyntaxPunctuation:  "#B4B9C0",
	},
}

// Graphite is GraphiteScheme resolved to terminal colors.
var Graphite = GraphiteScheme.MustResolve()
