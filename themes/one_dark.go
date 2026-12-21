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
		uikit.ColorBackground:        "#282C34",
		uikit.ColorSurface:           "#21252B",
		uikit.ColorSurfaceAlt:        "#353B45",
		uikit.ColorForeground:        "#ABB2BF",
		uikit.ColorMuted:             "#5C6370",
		uikit.ColorAccent:            "#61AFEF",
		uikit.ColorSecondary:         "#C678DD",
		uikit.ColorDanger:            "#E06C75",
		uikit.ColorWarning:           "#E5C07B",
		uikit.ColorSuccess:           "#98C379",
		uikit.ColorInfo:              "#56B6C2",
		uikit.ColorBorder:            "#393F4A",
		uikit.ColorBorderActive:      "#61AFEF",
		uikit.ColorGlitchA:           "#E06C75",
		uikit.ColorGlitchB:           "#56B6C2",
		uikit.ColorSyntaxComment:     "#5C6370",
		uikit.ColorSyntaxKeyword:     "#C678DD",
		uikit.ColorSyntaxFunction:    "#61AFEF",
		uikit.ColorSyntaxVariable:    "#E06C75",
		uikit.ColorSyntaxString:      "#98C379",
		uikit.ColorSyntaxNumber:      "#D19A66",
		uikit.ColorSyntaxType:        "#E5C07B",
		uikit.ColorSyntaxOperator:    "#56B6C2",
		uikit.ColorSyntaxPunctuation: "#ABB2BF",
	},
}

// OneDark is OneDarkScheme resolved to terminal colors.
var OneDark = OneDarkScheme.MustResolve()
