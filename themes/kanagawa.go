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
		uikit.ColorBackground:        "#1F1F28",
		uikit.ColorSurface:           "#2A2A37",
		uikit.ColorSurfaceAlt:        "#363646",
		uikit.ColorForeground:        "#DCD7BA",
		uikit.ColorMuted:             "#727169",
		uikit.ColorAccent:            "#7E9CD8",
		uikit.ColorSecondary:         "#957FB8",
		uikit.ColorDanger:            "#E82424",
		uikit.ColorWarning:           "#D7A657",
		uikit.ColorSuccess:           "#98BB6C",
		uikit.ColorInfo:              "#7FB4CA",
		uikit.ColorBorder:            "#54546D",
		uikit.ColorBorderActive:      "#7E9CD8",
		uikit.ColorGlitchA:           "#E82424",
		uikit.ColorGlitchB:           "#7FB4CA",
		uikit.ColorSyntaxComment:     "#727169",
		uikit.ColorSyntaxKeyword:     "#957FB8",
		uikit.ColorSyntaxFunction:    "#7E9CD8",
		uikit.ColorSyntaxVariable:    "#DCD7BA",
		uikit.ColorSyntaxString:      "#98BB6C",
		uikit.ColorSyntaxNumber:      "#D27E99",
		uikit.ColorSyntaxType:        "#7FB4CA",
		uikit.ColorSyntaxOperator:    "#C0A36E",
		uikit.ColorSyntaxPunctuation: "#C8C093",
	},
}

// Kanagawa is KanagawaScheme resolved to terminal colors.
var Kanagawa = KanagawaScheme.MustResolve()
