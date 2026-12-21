package themes

import (
	"github.com/bluespada/ranch"
	uikit "github.com/bluespada/ranch-ui-kit"
)

// GraphiteScheme is the Graphite scheme.
var GraphiteScheme = uikit.Scheme{
	Name: "graphite",
	Vars: uikit.Vars{
		"grey":    uikit.RampFrom(ranch.ColorHex("7E8590")),
		"primary": uikit.RampFrom(ranch.ColorHex("8DB4D0")),
		"red":     uikit.RampFrom(ranch.ColorHex("E58888")),
		"cyan":    uikit.RampFrom(ranch.ColorHex("A8C6D4")),
	},
	Colors: map[string]string{
		uikit.ColorBackground:        "#1C1E22",
		uikit.ColorSurface:           "#2E333B",
		uikit.ColorSurfaceAlt:        "#383E47",
		uikit.ColorForeground:        "#D2D6DC",
		uikit.ColorMuted:             "#7E8590",
		uikit.ColorAccent:            "#8DB4D0",
		uikit.ColorSecondary:         "#BAABCB",
		uikit.ColorDanger:            "#E58888",
		uikit.ColorWarning:           "#CEC59D",
		uikit.ColorSuccess:           "#A7C59F",
		uikit.ColorInfo:              "#A8C6D4",
		uikit.ColorBorder:            "#434A54",
		uikit.ColorBorderActive:      "#8DB4D0",
		uikit.ColorGlitchA:           "#E58888",
		uikit.ColorGlitchB:           "#A8C6D4",
		uikit.ColorSyntaxComment:     "#7E8590",
		uikit.ColorSyntaxKeyword:     "#BAABCB",
		uikit.ColorSyntaxFunction:    "#8DB4D0",
		uikit.ColorSyntaxVariable:    "#D2D6DC",
		uikit.ColorSyntaxString:      "#A7C59F",
		uikit.ColorSyntaxNumber:      "#CEC59D",
		uikit.ColorSyntaxType:        "#A8C6D4",
		uikit.ColorSyntaxOperator:    "#CCBEDD",
		uikit.ColorSyntaxPunctuation: "#B4B9C0",
	},
}

// Graphite is GraphiteScheme resolved to terminal colors.
var Graphite = GraphiteScheme.MustResolve()
