package themes

import (
	"github.com/bluespada/ranch"
	uikit "github.com/bluespada/ranch-ui-kit"
)

// BrogrammerScheme is the Brogrammer scheme.
var BrogrammerScheme = uikit.Scheme{
	Name: "brogrammer",
	Vars: uikit.Vars{
		"grey":    uikit.RampFrom(ranch.ColorHex("6B7280")),
		"primary": uikit.RampFrom(ranch.ColorHex("2A84D2")),
		"red":     uikit.RampFrom(ranch.ColorHex("F81118")),
		"cyan":    uikit.RampFrom(ranch.ColorHex("1081D6")),
	},
	Colors: map[string]string{
		uikit.ColorBackground:         "#131313",
		uikit.ColorSurface:            "#1F1F1F",
		uikit.ColorSurfaceAlt:         "#262626",
		uikit.ColorForeground:         "#D6DBE5",
		uikit.ColorMuted:              "#6B7280",
		uikit.ColorAccent:             "#2A84D2",
		uikit.ColorSecondary:          "#5350B9",
		uikit.ColorDanger:             "#F81118",
		uikit.ColorWarning:            "#ECBA0F",
		uikit.ColorSuccess:            "#2DC55E",
		uikit.ColorInfo:               "#1081D6",
		uikit.ColorBorder:             "#2A2A2A",
		uikit.ColorBorderActive:       "#2A84D2",
		uikit.ColorGlitchA:            "#F81118",
		uikit.ColorGlitchB:            "#1081D6",
		uikit.ColorSelectedBg:         "#182A39",
		uikit.ColorSelectedFg:         "#D6DBE5",
		uikit.ColorHoverBg:            "#313131",
		uikit.ColorFocusBg:            "#262F37",
		uikit.ColorSearchMatchBg:      "#504212",
		uikit.ColorSearchMatchFg:      "#D6DBE5",
		uikit.ColorMessageUserBg:      "#262626",
		uikit.ColorMessageUserFg:      "#D6DBE5",
		uikit.ColorMessageCustomBg:    "#24242E",
		uikit.ColorMessageCustomFg:    "#D6DBE5",
		uikit.ColorMessageCustomLabel: "#5350B9",
		uikit.ColorToolPendingBg:      "#262626",
		uikit.ColorToolSuccessBg:      "#172F1F",
		uikit.ColorToolErrorBg:        "#381314",
		uikit.ColorToolTitle:          "#D6DBE5",
		uikit.ColorToolOutput:         "#6B7280",
		uikit.ColorThinkingFg:         "#6B7280",
		uikit.ColorScrollbarTrack:     "#1F1F1F",
		uikit.ColorScrollbarThumb:     "#2A2A2A",
		uikit.ColorBgRaised:           "#313131",
		uikit.ColorBgDeep:             "#101010",
		uikit.ColorBorderStrong:       "#2A84D2",
		uikit.ColorBorderFocus:        "#2A84D2",
		uikit.ColorBorderInverse:      "#131313",
		uikit.ColorDangerBg:           "#3C1314",
		uikit.ColorWarningBg:          "#3A3112",
		uikit.ColorSuccessBg:          "#183321",
		uikit.ColorInfoBg:             "#122736",
		uikit.ColorAccentFg:           "#131313",
		uikit.ColorAccentHover:        "#3F8ED4",
		uikit.ColorTextFaint:          "#555A65",
		uikit.ColorTextDim:            "#484C54",
		uikit.ColorTextInverse:        "#131313",
		uikit.ColorSyntaxComment:      "#6B7280",
		uikit.ColorSyntaxKeyword:      "#5350B9",
		uikit.ColorSyntaxFunction:     "#2DC55E",
		uikit.ColorSyntaxVariable:     "#D6DBE5",
		uikit.ColorSyntaxString:       "#ECBA0F",
		uikit.ColorSyntaxNumber:       "#DE352E",
		uikit.ColorSyntaxType:         "#1081D6",
		uikit.ColorSyntaxOperator:     "#4E5AB7",
		uikit.ColorSyntaxPunctuation:  "#D6DBE5",
	},
}

// Brogrammer is BrogrammerScheme resolved to terminal colors.
var Brogrammer = BrogrammerScheme.MustResolve()
