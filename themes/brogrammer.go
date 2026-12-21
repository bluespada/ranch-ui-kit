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
		uikit.ColorBackground:        "#131313",
		uikit.ColorSurface:           "#1F1F1F",
		uikit.ColorSurfaceAlt:        "#262626",
		uikit.ColorForeground:        "#D6DBE5",
		uikit.ColorMuted:             "#6B7280",
		uikit.ColorAccent:            "#2A84D2",
		uikit.ColorSecondary:         "#5350B9",
		uikit.ColorDanger:            "#F81118",
		uikit.ColorWarning:           "#ECBA0F",
		uikit.ColorSuccess:           "#2DC55E",
		uikit.ColorInfo:              "#1081D6",
		uikit.ColorBorder:            "#2A2A2A",
		uikit.ColorBorderActive:      "#2A84D2",
		uikit.ColorGlitchA:           "#F81118",
		uikit.ColorGlitchB:           "#1081D6",
		uikit.ColorSyntaxComment:     "#6B7280",
		uikit.ColorSyntaxKeyword:     "#5350B9",
		uikit.ColorSyntaxFunction:    "#2DC55E",
		uikit.ColorSyntaxVariable:    "#D6DBE5",
		uikit.ColorSyntaxString:      "#ECBA0F",
		uikit.ColorSyntaxNumber:      "#DE352E",
		uikit.ColorSyntaxType:        "#1081D6",
		uikit.ColorSyntaxOperator:    "#4E5AB7",
		uikit.ColorSyntaxPunctuation: "#D6DBE5",
	},
}

// Brogrammer is BrogrammerScheme resolved to terminal colors.
var Brogrammer = BrogrammerScheme.MustResolve()
