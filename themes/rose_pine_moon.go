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
		uikit.ColorBackground:        "#232136",
		uikit.ColorSurface:           "#2A273F",
		uikit.ColorSurfaceAlt:        "#393552",
		uikit.ColorForeground:        "#E0DEF4",
		uikit.ColorMuted:             "#6E6A86",
		uikit.ColorAccent:            "#9CCFD8",
		uikit.ColorSecondary:         "#C4A7E7",
		uikit.ColorDanger:            "#EB6F92",
		uikit.ColorWarning:           "#F6C177",
		uikit.ColorSuccess:           "#3E8FB0",
		uikit.ColorInfo:              "#9CCFD8",
		uikit.ColorBorder:            "#44415A",
		uikit.ColorBorderActive:      "#9CCFD8",
		uikit.ColorGlitchA:           "#EB6F92",
		uikit.ColorGlitchB:           "#9CCFD8",
		uikit.ColorSyntaxComment:     "#6E6A86",
		uikit.ColorSyntaxKeyword:     "#3E8FB0",
		uikit.ColorSyntaxFunction:    "#EA9A97",
		uikit.ColorSyntaxVariable:    "#E0DEF4",
		uikit.ColorSyntaxString:      "#F6C177",
		uikit.ColorSyntaxNumber:      "#C4A7E7",
		uikit.ColorSyntaxType:        "#9CCFD8",
		uikit.ColorSyntaxOperator:    "#EA9A97",
		uikit.ColorSyntaxPunctuation: "#908CAA",
	},
}

// RosePineMoon is RosePineMoonScheme resolved to terminal colors.
var RosePineMoon = RosePineMoonScheme.MustResolve()
