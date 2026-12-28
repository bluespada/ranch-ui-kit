package themes

import (
	"github.com/bluespada/ranch"
	uikit "github.com/bluespada/ranch-ui-kit"
)

// AuroraScheme is the Aurora scheme.
var AuroraScheme = uikit.Scheme{
	Name: "aurora",
	Vars: uikit.Vars{
		"grey":    uikit.RampFrom(ranch.ColorHex("4F545E")),
		"primary": uikit.RampFrom(ranch.ColorHex("03D6B8")),
		"red":     uikit.RampFrom(ranch.ColorHex("F0266F")),
		"cyan":    uikit.RampFrom(ranch.ColorHex("03D6B8")),
	},
	Colors: map[string]string{
		uikit.ColorBackground:         "#23262E",
		uikit.ColorSurface:            "#292E38",
		uikit.ColorSurfaceAlt:         "#333945",
		uikit.ColorForeground:         "#FFCA28",
		uikit.ColorMuted:              "#4F545E",
		uikit.ColorAccent:             "#03D6B8",
		uikit.ColorSecondary:          "#EE5D43",
		uikit.ColorDanger:             "#F0266F",
		uikit.ColorWarning:            "#FFE66D",
		uikit.ColorSuccess:            "#8FD46D",
		uikit.ColorInfo:               "#C74DED",
		uikit.ColorBorder:             "#4F545E",
		uikit.ColorBorderActive:       "#03D6B8",
		uikit.ColorGlitchA:            "#F0266F",
		uikit.ColorGlitchB:            "#03D6B8",
		uikit.ColorSelectedBg:         "#1D494A",
		uikit.ColorSelectedFg:         "#FFCA28",
		uikit.ColorHoverBg:            "#3F4243",
		uikit.ColorFocusBg:            "#2E4951",
		uikit.ColorSearchMatchBg:      "#615C40",
		uikit.ColorSearchMatchFg:      "#FFCA28",
		uikit.ColorMessageUserBg:      "#333945",
		uikit.ColorMessageUserFg:      "#FFCA28",
		uikit.ColorMessageCustomBg:    "#3D3339",
		uikit.ColorMessageCustomFg:    "#FFCA28",
		uikit.ColorMessageCustomLabel: "#EE5D43",
		uikit.ColorToolPendingBg:      "#333945",
		uikit.ColorToolSuccessBg:      "#344238",
		uikit.ColorToolErrorBg:        "#442638",
		uikit.ColorToolTitle:          "#FFCA28",
		uikit.ColorToolOutput:         "#4F545E",
		uikit.ColorThinkingFg:         "#4F545E",
		uikit.ColorScrollbarTrack:     "#292E38",
		uikit.ColorScrollbarThumb:     "#4F545E",
		uikit.ColorBgRaised:           "#3F4243",
		uikit.ColorBgDeep:             "#1E2027",
		uikit.ColorBorderStrong:       "#03D6B8",
		uikit.ColorBorderFocus:        "#03D6B8",
		uikit.ColorBorderInverse:      "#23262E",
		uikit.ColorDangerBg:           "#48263A",
		uikit.ColorWarningBg:          "#4B4939",
		uikit.ColorSuccessBg:          "#364539",
		uikit.ColorInfoBg:             "#412D50",
		uikit.ColorAccentFg:           "#23262E",
		uikit.ColorAccentHover:        "#21D5A7",
		uikit.ColorTextFaint:          "#444952",
		uikit.ColorTextDim:            "#3D424B",
		uikit.ColorTextInverse:        "#23262E",
		uikit.ColorSyntaxComment:      "#4F545E",
		uikit.ColorSyntaxKeyword:      "#EE5D43",
		uikit.ColorSyntaxFunction:     "#8FD46D",
		uikit.ColorSyntaxVariable:     "#FFCA28",
		uikit.ColorSyntaxString:       "#FFE66D",
		uikit.ColorSyntaxNumber:       "#03D6B8",
		uikit.ColorSyntaxType:         "#C74DED",
		uikit.ColorSyntaxOperator:     "#F0266F",
		uikit.ColorSyntaxPunctuation:  "#FFCA28",
	},
}

// Aurora is AuroraScheme resolved to terminal colors.
var Aurora = AuroraScheme.MustResolve()
