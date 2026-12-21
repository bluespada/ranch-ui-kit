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
		uikit.ColorBackground:        "#23262E",
		uikit.ColorSurface:           "#292E38",
		uikit.ColorSurfaceAlt:        "#333945",
		uikit.ColorForeground:        "#FFCA28",
		uikit.ColorMuted:             "#4F545E",
		uikit.ColorAccent:            "#03D6B8",
		uikit.ColorSecondary:         "#EE5D43",
		uikit.ColorDanger:            "#F0266F",
		uikit.ColorWarning:           "#FFE66D",
		uikit.ColorSuccess:           "#8FD46D",
		uikit.ColorInfo:              "#C74DED",
		uikit.ColorBorder:            "#4F545E",
		uikit.ColorBorderActive:      "#03D6B8",
		uikit.ColorGlitchA:           "#F0266F",
		uikit.ColorGlitchB:           "#03D6B8",
		uikit.ColorSyntaxComment:     "#4F545E",
		uikit.ColorSyntaxKeyword:     "#EE5D43",
		uikit.ColorSyntaxFunction:    "#8FD46D",
		uikit.ColorSyntaxVariable:    "#FFCA28",
		uikit.ColorSyntaxString:      "#FFE66D",
		uikit.ColorSyntaxNumber:      "#03D6B8",
		uikit.ColorSyntaxType:        "#C74DED",
		uikit.ColorSyntaxOperator:    "#F0266F",
		uikit.ColorSyntaxPunctuation: "#FFCA28",
	},
}

// Aurora is AuroraScheme resolved to terminal colors.
var Aurora = AuroraScheme.MustResolve()
