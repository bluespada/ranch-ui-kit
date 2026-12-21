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
		uikit.ColorBackground:        "#282C34",
		uikit.ColorSurface:           "#21242B",
		uikit.ColorSurfaceAlt:        "#2D313A",
		uikit.ColorForeground:        "#ABB2BF",
		uikit.ColorMuted:             "#636D83",
		uikit.ColorAccent:            "#3691FF",
		uikit.ColorSecondary:         "#9F7EFE",
		uikit.ColorDanger:            "#FC2F52",
		uikit.ColorWarning:           "#FF936A",
		uikit.ColorSuccess:           "#3FC56B",
		uikit.ColorInfo:              "#10B1FE",
		uikit.ColorBorder:            "#1B1D23",
		uikit.ColorBorderActive:      "#3691FF",
		uikit.ColorGlitchA:           "#FC2F52",
		uikit.ColorGlitchB:           "#10B1FE",
		uikit.ColorSyntaxComment:     "#636D83",
		uikit.ColorSyntaxKeyword:     "#10B1FE",
		uikit.ColorSyntaxFunction:    "#3FC56B",
		uikit.ColorSyntaxVariable:    "#ABB2BF",
		uikit.ColorSyntaxString:      "#F9C859",
		uikit.ColorSyntaxNumber:      "#FF78F8",
		uikit.ColorSyntaxType:        "#FF6480",
		uikit.ColorSyntaxOperator:    "#7A82DA",
		uikit.ColorSyntaxPunctuation: "#ABB2BF",
	},
}

// BlulocoDark is BlulocoDarkScheme resolved to terminal colors.
var BlulocoDark = BlulocoDarkScheme.MustResolve()
