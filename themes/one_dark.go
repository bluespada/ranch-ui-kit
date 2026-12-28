package themes

import (
	"github.com/bluespada/ranch"
	uikit "github.com/bluespada/ranch-ui-kit"
)

// OneDarkScheme is the One Dark scheme.
var OneDarkScheme = uikit.Scheme{
	Name: "one-dark",
	Vars: uikit.Vars{
		"grey":    uikit.RampFrom(ranch.ColorHex("5C6370")),
		"primary": uikit.RampFrom(ranch.ColorHex("61AFEF")),
		"red":     uikit.RampFrom(ranch.ColorHex("E06C75")),
		"cyan":    uikit.RampFrom(ranch.ColorHex("56B6C2")),
	},
	Colors: map[string]string{
		uikit.ColorBackground:         "#282C34",
		uikit.ColorSurface:            "#21252B",
		uikit.ColorSurfaceAlt:         "#353B45",
		uikit.ColorForeground:         "#ABB2BF",
		uikit.ColorMuted:              "#5C6370",
		uikit.ColorAccent:             "#61AFEF",
		uikit.ColorSecondary:          "#C678DD",
		uikit.ColorDanger:             "#E06C75",
		uikit.ColorWarning:            "#E5C07B",
		uikit.ColorSuccess:            "#98C379",
		uikit.ColorInfo:               "#56B6C2",
		uikit.ColorBorder:             "#393F4A",
		uikit.ColorBorderActive:       "#61AFEF",
		uikit.ColorGlitchA:            "#E06C75",
		uikit.ColorGlitchB:            "#56B6C2",
		uikit.ColorSelectedBg:         "#334659",
		uikit.ColorSelectedFg:         "#ABB2BF",
		uikit.ColorHoverBg:            "#3C424C",
		uikit.ColorFocusBg:            "#394756",
		uikit.ColorSearchMatchBg:      "#5D5548",
		uikit.ColorSearchMatchFg:      "#ABB2BF",
		uikit.ColorMessageUserBg:      "#353B45",
		uikit.ColorMessageUserFg:      "#ABB2BF",
		uikit.ColorMessageCustomBg:    "#322D3D",
		uikit.ColorMessageCustomFg:    "#ABB2BF",
		uikit.ColorMessageCustomLabel: "#C678DD",
		uikit.ColorToolPendingBg:      "#353B45",
		uikit.ColorToolSuccessBg:      "#3A443F",
		uikit.ColorToolErrorBg:        "#45363E",
		uikit.ColorToolTitle:          "#ABB2BF",
		uikit.ColorToolOutput:         "#5C6370",
		uikit.ColorThinkingFg:         "#5C6370",
		uikit.ColorScrollbarTrack:     "#21252B",
		uikit.ColorScrollbarThumb:     "#393F4A",
		uikit.ColorBgRaised:           "#3C424C",
		uikit.ColorBgDeep:             "#22252C",
		uikit.ColorBorderStrong:       "#61AFEF",
		uikit.ColorBorderFocus:        "#61AFEF",
		uikit.ColorBorderInverse:      "#282C34",
		uikit.ColorDangerBg:           "#493840",
		uikit.ColorWarningBg:          "#4A4741",
		uikit.ColorSuccessBg:          "#3C4740",
		uikit.ColorInfoBg:             "#30454E",
		uikit.ColorAccentFg:           "#282C34",
		uikit.ColorAccentHover:        "#6AAFE9",
		uikit.ColorTextFaint:          "#4F5561",
		uikit.ColorTextDim:            "#474D58",
		uikit.ColorTextInverse:        "#282C34",
		uikit.ColorSyntaxComment:      "#5C6370",
		uikit.ColorSyntaxKeyword:      "#C678DD",
		uikit.ColorSyntaxFunction:     "#61AFEF",
		uikit.ColorSyntaxVariable:     "#E06C75",
		uikit.ColorSyntaxString:       "#98C379",
		uikit.ColorSyntaxNumber:       "#D19A66",
		uikit.ColorSyntaxType:         "#E5C07B",
		uikit.ColorSyntaxOperator:     "#56B6C2",
		uikit.ColorSyntaxPunctuation:  "#ABB2BF",
	},
}

// OneDark is OneDarkScheme resolved to terminal colors.
var OneDark = OneDarkScheme.MustResolve()
