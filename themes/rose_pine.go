package themes

import (
	"github.com/bluespada/ranch"
	uikit "github.com/bluespada/ranch-ui-kit"
)

// RosePineScheme is the Rosé Pine (main dark) scheme.
var RosePineScheme = uikit.Scheme{
	Name: "rose-pine",
	Vars: uikit.Vars{
		"grey":    uikit.RampFrom(ranch.ColorHex("6E6A86")),
		"primary": uikit.RampFrom(ranch.ColorHex("9CCFD8")),
		"red":     uikit.RampFrom(ranch.ColorHex("EB6F92")),
		"cyan":    uikit.RampFrom(ranch.ColorHex("9CCFD8")),
	},
	Colors: map[string]string{
		uikit.ColorBackground:        "#191724",
		uikit.ColorSurface:           "#1F1D2E",
		uikit.ColorSurfaceAlt:        "#26233A",
		uikit.ColorForeground:        "#E0DEF4",
		uikit.ColorMuted:             "#6E6A86",
		uikit.ColorAccent:            "#9CCFD8",
		uikit.ColorSecondary:         "#C4A7E7",
		uikit.ColorDanger:            "#EB6F92",
		uikit.ColorWarning:           "#F6C177",
		uikit.ColorSuccess:           "#31748F",
		uikit.ColorInfo:              "#9CCFD8",
		uikit.ColorBorder:            "#403D52",
		uikit.ColorBorderActive:      "#9CCFD8",
		uikit.ColorGlitchA:           "#EB6F92",
		uikit.ColorGlitchB:           "#9CCFD8",
		uikit.ColorSyntaxComment:     "#6E6A86",
		uikit.ColorSyntaxKeyword:     "#31748F",
		uikit.ColorSyntaxFunction:    "#EBBCBA",
		uikit.ColorSyntaxVariable:    "#E0DEF4",
		uikit.ColorSyntaxString:      "#F6C177",
		uikit.ColorSyntaxNumber:      "#C4A7E7",
		uikit.ColorSyntaxType:        "#9CCFD8",
		uikit.ColorSyntaxOperator:    "#EBBCBA",
		uikit.ColorSyntaxPunctuation: "#908CAA",
	},
}

// RosePine is RosePineScheme resolved to terminal colors.
var RosePine = RosePineScheme.MustResolve()
