package themes

import (
	"github.com/bluespada/ranch"
	uikit "github.com/bluespada/ranch-ui-kit"
)

// BlulocoDarkScheme is the Bluloco Dark scheme.
var BlulocoDarkScheme = uikit.Scheme{
	Name: "bluloco-dark",
	Vars: uikit.Vars{
		"grey":    uikit.RampFrom(ranch.ColorHex("636D83")),
		"primary": uikit.RampFrom(ranch.ColorHex("3691FF")),
		"red":     uikit.RampFrom(ranch.ColorHex("FC2F52")),
		"cyan":    uikit.RampFrom(ranch.ColorHex("10B1FE")),
	},
	Colors: map[string]string{
		uikit.ColorBackground:         "#282C34",
		uikit.ColorSurface:            "#21242B",
		uikit.ColorSurfaceAlt:         "#2D313A",
		uikit.ColorForeground:         "#ABB2BF",
		uikit.ColorMuted:              "#636D83",
		uikit.ColorAccent:             "#3691FF",
		uikit.ColorSecondary:          "#9F7EFE",
		uikit.ColorDanger:             "#FC2F52",
		uikit.ColorWarning:            "#FF936A",
		uikit.ColorSuccess:            "#3FC56B",
		uikit.ColorInfo:               "#10B1FE",
		uikit.ColorBorder:             "#1B1D23",
		uikit.ColorBorderActive:       "#3691FF",
		uikit.ColorGlitchA:            "#FC2F52",
		uikit.ColorGlitchB:            "#10B1FE",
		uikit.ColorSelectedBg:         "#2B405D",
		uikit.ColorSelectedFg:         "#ABB2BF",
		uikit.ColorHoverBg:            "#353942",
		uikit.ColorFocusBg:            "#2E3B4E",
		uikit.ColorSearchMatchBg:      "#644943",
		uikit.ColorSearchMatchFg:      "#ABB2BF",
		uikit.ColorMessageUserBg:      "#2D313A",
		uikit.ColorMessageUserFg:      "#ABB2BF",
		uikit.ColorMessageCustomBg:    "#2E2D40",
		uikit.ColorMessageCustomFg:    "#ABB2BF",
		uikit.ColorMessageCustomLabel: "#9F7EFE",
		uikit.ColorToolPendingBg:      "#2D313A",
		uikit.ColorToolSuccessBg:      "#2C443D",
		uikit.ColorToolErrorBg:        "#4A2C39",
		uikit.ColorToolTitle:          "#ABB2BF",
		uikit.ColorToolOutput:         "#636D83",
		uikit.ColorThinkingFg:         "#636D83",
		uikit.ColorScrollbarTrack:     "#21242B",
		uikit.ColorScrollbarThumb:     "#1B1D23",
		uikit.ColorBgRaised:           "#353942",
		uikit.ColorBgDeep:             "#22252C",
		uikit.ColorBorderStrong:       "#3691FF",
		uikit.ColorBorderFocus:        "#3691FF",
		uikit.ColorBorderInverse:      "#282C34",
		uikit.ColorDangerBg:           "#4E2D39",
		uikit.ColorWarningBg:          "#4F3F3E",
		uikit.ColorSuccessBg:          "#2C483E",
		uikit.ColorInfoBg:             "#244458",
		uikit.ColorAccentFg:           "#282C34",
		uikit.ColorAccentHover:        "#4495F7",
		uikit.ColorTextFaint:          "#545D6F",
		uikit.ColorTextDim:            "#4B5363",
		uikit.ColorTextInverse:        "#282C34",
		uikit.ColorSyntaxComment:      "#636D83",
		uikit.ColorSyntaxKeyword:      "#10B1FE",
		uikit.ColorSyntaxFunction:     "#3FC56B",
		uikit.ColorSyntaxVariable:     "#ABB2BF",
		uikit.ColorSyntaxString:       "#F9C859",
		uikit.ColorSyntaxNumber:       "#FF78F8",
		uikit.ColorSyntaxType:         "#FF6480",
		uikit.ColorSyntaxOperator:     "#7A82DA",
		uikit.ColorSyntaxPunctuation:  "#ABB2BF",
	},
}

// BlulocoDark is BlulocoDarkScheme resolved to terminal colors.
var BlulocoDark = BlulocoDarkScheme.MustResolve()
