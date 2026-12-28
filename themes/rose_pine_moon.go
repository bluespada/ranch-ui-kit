package themes

import (
	"github.com/bluespada/ranch"
	uikit "github.com/bluespada/ranch-ui-kit"
)

// RosePineMoonScheme is the Rosé Pine Moon scheme: the main palette over the
// lighter moon base.
var RosePineMoonScheme = uikit.Scheme{
	Name: "rose-pine-moon",
	Vars: uikit.Vars{
		"grey":    uikit.RampFrom(ranch.ColorHex("6E6A86")),
		"primary": uikit.RampFrom(ranch.ColorHex("9CCFD8")),
		"red":     uikit.RampFrom(ranch.ColorHex("EB6F92")),
		"cyan":    uikit.RampFrom(ranch.ColorHex("9CCFD8")),
	},
	Colors: map[string]string{
		uikit.ColorBackground:         "#232136",
		uikit.ColorSurface:            "#2A273F",
		uikit.ColorSurfaceAlt:         "#393552",
		uikit.ColorForeground:         "#E0DEF4",
		uikit.ColorMuted:              "#6E6A86",
		uikit.ColorAccent:             "#9CCFD8",
		uikit.ColorSecondary:          "#C4A7E7",
		uikit.ColorDanger:             "#EB6F92",
		uikit.ColorWarning:            "#F6C177",
		uikit.ColorSuccess:            "#3E8FB0",
		uikit.ColorInfo:               "#9CCFD8",
		uikit.ColorBorder:             "#44415A",
		uikit.ColorBorderActive:       "#9CCFD8",
		uikit.ColorGlitchA:            "#EB6F92",
		uikit.ColorGlitchB:            "#9CCFD8",
		uikit.ColorSelectedBg:         "#3B4456",
		uikit.ColorSelectedFg:         "#E0DEF4",
		uikit.ColorHoverBg:            "#433F5C",
		uikit.ColorFocusBg:            "#43445F",
		uikit.ColorSearchMatchBg:      "#5E4E48",
		uikit.ColorSearchMatchFg:      "#E0DEF4",
		uikit.ColorMessageUserBg:      "#393552",
		uikit.ColorMessageUserFg:      "#E0DEF4",
		uikit.ColorMessageCustomBg:    "#393450",
		uikit.ColorMessageCustomFg:    "#E0DEF4",
		uikit.ColorMessageCustomLabel: "#C4A7E7",
		uikit.ColorToolPendingBg:      "#393552",
		uikit.ColorToolSuccessBg:      "#27334A",
		uikit.ColorToolErrorBg:        "#432D45",
		uikit.ColorToolTitle:          "#E0DEF4",
		uikit.ColorToolOutput:         "#6E6A86",
		uikit.ColorThinkingFg:         "#6E6A86",
		uikit.ColorScrollbarTrack:     "#2A273F",
		uikit.ColorScrollbarThumb:     "#44415A",
		uikit.ColorBgRaised:           "#433F5C",
		uikit.ColorBgDeep:             "#1E1C2E",
		uikit.ColorBorderStrong:       "#9CCFD8",
		uikit.ColorBorderFocus:        "#9CCFD8",
		uikit.ColorBorderInverse:      "#232136",
		uikit.ColorDangerBg:           "#472F47",
		uikit.ColorWarningBg:          "#493E42",
		uikit.ColorSuccessBg:          "#28354C",
		uikit.ColorInfoBg:             "#394053",
		uikit.ColorAccentFg:           "#232136",
		uikit.ColorAccentHover:        "#A4D1DB",
		uikit.ColorTextFaint:          "#5B5872",
		uikit.ColorTextDim:            "#504D66",
		uikit.ColorTextInverse:        "#232136",
		uikit.ColorSyntaxComment:      "#6E6A86",
		uikit.ColorSyntaxKeyword:      "#3E8FB0",
		uikit.ColorSyntaxFunction:     "#EA9A97",
		uikit.ColorSyntaxVariable:     "#E0DEF4",
		uikit.ColorSyntaxString:       "#F6C177",
		uikit.ColorSyntaxNumber:       "#C4A7E7",
		uikit.ColorSyntaxType:         "#9CCFD8",
		uikit.ColorSyntaxOperator:     "#EA9A97",
		uikit.ColorSyntaxPunctuation:  "#908CAA",
	},
}

// RosePineMoon is RosePineMoonScheme resolved to terminal colors.
var RosePineMoon = RosePineMoonScheme.MustResolve()
