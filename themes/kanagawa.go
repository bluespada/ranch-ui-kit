package themes

import (
	"github.com/bluespada/ranch"
	uikit "github.com/bluespada/ranch-ui-kit"
)

// KanagawaScheme is the Kanagawa (Wave) scheme.
var KanagawaScheme = uikit.Scheme{
	Name: "kanagawa",
	Vars: uikit.Vars{
		"grey":    uikit.RampFrom(ranch.ColorHex("54546D")),
		"primary": uikit.RampFrom(ranch.ColorHex("7E9CD8")),
		"red":     uikit.RampFrom(ranch.ColorHex("E82424")),
		"cyan":    uikit.RampFrom(ranch.ColorHex("7FB4CA")),
	},
	Colors: map[string]string{
		uikit.ColorBackground:         "#1F1F28",
		uikit.ColorSurface:            "#2A2A37",
		uikit.ColorSurfaceAlt:         "#363646",
		uikit.ColorForeground:         "#DCD7BA",
		uikit.ColorMuted:              "#727169",
		uikit.ColorAccent:             "#7E9CD8",
		uikit.ColorSecondary:          "#957FB8",
		uikit.ColorDanger:             "#E82424",
		uikit.ColorWarning:            "#D7A657",
		uikit.ColorSuccess:            "#98BB6C",
		uikit.ColorInfo:               "#7FB4CA",
		uikit.ColorBorder:             "#54546D",
		uikit.ColorBorderActive:       "#7E9CD8",
		uikit.ColorGlitchA:            "#E82424",
		uikit.ColorGlitchB:            "#7FB4CA",
		uikit.ColorSelectedBg:         "#32384B",
		uikit.ColorSelectedFg:         "#DCD7BA",
		uikit.ColorHoverBg:            "#40404D",
		uikit.ColorFocusBg:            "#3D4055",
		uikit.ColorSearchMatchBg:      "#534535",
		uikit.ColorSearchMatchFg:      "#DCD7BA",
		uikit.ColorMessageUserBg:      "#363646",
		uikit.ColorMessageUserFg:      "#DCD7BA",
		uikit.ColorMessageCustomBg:    "#353344",
		uikit.ColorMessageCustomFg:    "#DCD7BA",
		uikit.ColorMessageCustomLabel: "#957FB8",
		uikit.ColorToolPendingBg:      "#363646",
		uikit.ColorToolSuccessBg:      "#323833",
		uikit.ColorToolErrorBg:        "#3F2027",
		uikit.ColorToolTitle:          "#DCD7BA",
		uikit.ColorToolOutput:         "#727169",
		uikit.ColorThinkingFg:         "#727169",
		uikit.ColorScrollbarTrack:     "#2A2A37",
		uikit.ColorScrollbarThumb:     "#54546D",
		uikit.ColorBgRaised:           "#40404D",
		uikit.ColorBgDeep:             "#1A1A22",
		uikit.ColorBorderStrong:       "#7E9CD8",
		uikit.ColorBorderFocus:        "#7E9CD8",
		uikit.ColorBorderInverse:      "#1F1F28",
		uikit.ColorDangerBg:           "#432027",
		uikit.ColorWarningBg:          "#403730",
		uikit.ColorSuccessBg:          "#353B34",
		uikit.ColorInfoBg:             "#303A45",
		uikit.ColorAccentFg:           "#1F1F28",
		uikit.ColorAccentHover:        "#89A3D4",
		uikit.ColorTextFaint:          "#5D5D59",
		uikit.ColorTextDim:            "#51504F",
		uikit.ColorTextInverse:        "#1F1F28",
		uikit.ColorSyntaxComment:      "#727169",
		uikit.ColorSyntaxKeyword:      "#957FB8",
		uikit.ColorSyntaxFunction:     "#7E9CD8",
		uikit.ColorSyntaxVariable:     "#DCD7BA",
		uikit.ColorSyntaxString:       "#98BB6C",
		uikit.ColorSyntaxNumber:       "#D27E99",
		uikit.ColorSyntaxType:         "#7FB4CA",
		uikit.ColorSyntaxOperator:     "#C0A36E",
		uikit.ColorSyntaxPunctuation:  "#C8C093",
	},
}

// Kanagawa is KanagawaScheme resolved to terminal colors.
var Kanagawa = KanagawaScheme.MustResolve()
